package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	onHelperWait  = "wait"
	onHelperExit  = "exit"
	onHelperForce = "force"
)

type options struct {
	config, onHelper, helpers, device, gpu, cpus, audio, status, trace, out string
	interval, refresh, helperCheck, helperQuiet, maxTime, packetGap         time.Duration
	quality, loadStep, audioLimit                                           int
	clock, afterburner                                                      bool
}

func appFile(root func() (string, error), name string) string {
	dir, err := root()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "omen-lcd-lite", name)
}

func parseOptions(mode string, args []string) (o options, err error) {
	fs := flag.NewFlagSet(mode, flag.ContinueOnError)
	fs.StringVar(&o.config, "config", "", "JSON file with option names as keys")
	fs.StringVar(&o.onHelper, "on-helper", onHelperWait, "when HP's helper is active: wait, exit or force")
	fs.StringVar(&o.helpers, "helper-exe", "OMENLCDDisplayHelper.exe", "comma separated programs to avoid")
	fs.DurationVar(&o.helperCheck, "helper-check", 5*time.Second, "how often to look for the helper")
	fs.DurationVar(&o.helperQuiet, "helper-quiet", 4*time.Second, "how long the helper must be idle before sending")
	fs.StringVar(&o.device, "device", "auto", "vendor:product of the LCD, or auto")
	fs.StringVar(&o.gpu, "gpu", "auto", "GPU name prefix for the optional Afterburner values, or auto")
	fs.BoolVar(&o.afterburner, "afterburner", true, "use MSI Afterburner, if running, for missing values")
	fs.StringVar(&o.cpus, "cpus", "auto", "auto (last core), all, or a mask such as 0xC000")
	fs.DurationVar(&o.packetGap, "packet-gap", 5*time.Millisecond, "pause between USB reports (0-50ms)")
	fs.StringVar(&o.trace, "trace", "", "write the timing of every frame to this CSV when stopping")
	fs.DurationVar(&o.interval, "interval", 10*time.Second, "sensor interval (1s-10m)")
	fs.DurationVar(&o.refresh, "refresh", time.Minute, "resend an unchanged image after this time, 0 never")
	fs.IntVar(&o.loadStep, "load-step", 5, "round usage to this many percent")
	fs.IntVar(&o.quality, "quality", 80, "JPEG quality (30-100)")
	fs.BoolVar(&o.clock, "clock", false, "show HH:MM")
	fs.DurationVar(&o.maxTime, "max-time", 0, "stop after this time, 0 means no limit")
	fs.StringVar(&o.audio, "audio-state", "", "optional LineInputLowLatency state.json to guard")
	fs.IntVar(&o.audioLimit, "audio-limit", 1, "stop when late+resync grows by this many")
	fs.StringVar(&o.status, "status-file", appFile(os.UserCacheDir, "status.txt"), "state file, written only on changes")
	fs.StringVar(&o.out, "out", "preview.jpg", "output of the render command")
	if err = fs.Parse(args); err != nil {
		return o, err
	}
	if fs.NArg() > 0 {
		return o, fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}
	if err = applyConfig(fs, &o); err != nil {
		return o, err
	}
	return o, o.validate()
}

// applyConfig fills options that were not given on the command line.
func applyConfig(fs *flag.FlagSet, o *options) error {
	path, required := o.config, o.config != ""
	if !required {
		path = appFile(os.UserConfigDir, "config.json")
	}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) && !required {
		return nil
	}
	if err != nil {
		return err
	}
	var values map[string]any
	if err := json.Unmarshal(b, &values); err != nil {
		return fmt.Errorf("config: %w", err)
	}
	given := map[string]bool{"config": true}
	fs.Visit(func(f *flag.Flag) { given[f.Name] = true })
	for k, v := range values {
		if fs.Lookup(k) == nil {
			return fmt.Errorf("config: unknown option %q", k)
		}
		if !given[k] {
			if err := fs.Set(k, fmt.Sprint(v)); err != nil {
				return fmt.Errorf("config: %s: %w", k, err)
			}
		}
	}
	return nil
}

func (o options) validate() error {
	between := func(v, lo, hi time.Duration) bool { return v >= lo && v <= hi }
	if _, err := parseCPUs(o.cpus); err != nil {
		return err
	}
	switch {
	case o.onHelper != onHelperWait && o.onHelper != onHelperExit && o.onHelper != onHelperForce:
		return errors.New("on-helper must be wait, exit or force")
	case !between(o.interval, time.Second, 10*time.Minute):
		return errors.New("interval must be 1s-10m")
	case !between(o.helperCheck, 500*time.Millisecond, 10*time.Second) || !between(o.helperQuiet, 2*time.Second, time.Minute):
		return errors.New("helper-check must be 500ms-10s and helper-quiet 2s-1m")
	case !between(o.packetGap, 0, 50*time.Millisecond):
		return errors.New("packet-gap must be 0-50ms")
	case o.refresh < 0 || o.maxTime < 0:
		return errors.New("times must not be negative")
	case o.quality < 30 || o.quality > 100 || o.loadStep < 1 || o.loadStep > 25 || o.audioLimit < 1:
		return errors.New("quality 30-100, load-step 1-25, audio-limit 1 or more")
	case o.device != "auto" && pathID("vid_"+strings.Replace(strings.ToLower(o.device), ":", "&pid_", 1)) == "":
		return errors.New("device must be auto or like 03f0:7397")
	}
	return nil
}

func (o options) deviceIDs() []string {
	if o.device == "auto" {
		return knownLCDs
	}
	return []string{strings.ToLower(o.device)}
}
