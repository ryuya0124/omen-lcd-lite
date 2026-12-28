package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"golang.org/x/sys/windows"
)

const hpHelper = "OMENLCDDisplayHelper.exe"

const (
	onHelperWait    = "wait"
	onHelperExit    = "exit"
	onHelperForce   = "force"
	onHelperSuspend = "suspend"
)

type options struct {
	config, onHelper, helpers, device, gpu, cpus, audioPrograms, audio, status, trace, out string
	cpuTempURL, cpuTempKey                                                                 string
	backdrop, template, colors, font, background, packetGap                                string
	interval, refresh, helperCheck, helperQuiet, maxTime, sensorInterval, idleOff, fade    time.Duration
	quality, loadStep, audioLimit, fps, brightness, variant                                int
	afterburner, everyFrame, demo                                                          bool
}

// elevated reports administrator rights. The config file belongs to the user,
// so it must not choose files to write or processes to suspend in that case.
func elevated() bool { return windows.GetCurrentProcessToken().IsElevated() }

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
	fs.StringVar(&o.onHelper, "on-helper", onHelperWait, "when HP's helper is active: wait, suspend, exit or force")
	fs.StringVar(&o.helpers, "helper-exe", hpHelper, "comma separated programs to avoid")
	fs.DurationVar(&o.helperCheck, "helper-check", 5*time.Second, "how often to look for the helper")
	fs.DurationVar(&o.helperQuiet, "helper-quiet", 4*time.Second, "how long the helper must be idle before sending")
	fs.StringVar(&o.device, "device", "auto", "vendor:product of a known LCD, or auto")
	fs.StringVar(&o.gpu, "gpu", "auto", "GPU name prefix for the optional Afterburner values, or auto")
	fs.BoolVar(&o.afterburner, "afterburner", true, "use MSI Afterburner, if running, for missing values")
	fs.StringVar(&o.cpuTempURL, "cpu-temp-url", "", "JSON page of a monitoring program on this PC that knows the CPU temperature")
	fs.StringVar(&o.cpuTempKey, "cpu-temp-key", "cpuTemperature", "top level key of the temperature in that JSON")
	fs.StringVar(&o.cpus, "cpus", "auto", "auto (last core without audio), all, or a mask such as 0xC000")
	fs.StringVar(&o.audioPrograms, "audio-programs", "AudioEngine.exe,LineInputLowLatency.exe,audiodg.exe", "comma separated programs whose cores auto avoids")
	fs.StringVar(&o.packetGap, "packet-gap", "auto", "pause between USB reports: auto or 0-50ms")
	fs.StringVar(&o.trace, "trace", "", "write the timing of every frame to this CSV when stopping")
	fs.DurationVar(&o.interval, "interval", 10*time.Second, "time between two pictures (1s-10m), used without fps")
	fs.DurationVar(&o.refresh, "refresh", time.Minute, "resend an unchanged image after this time, 0 never")
	fs.IntVar(&o.loadStep, "load-step", 5, "round usage to this many percent")
	fs.IntVar(&o.quality, "quality", 80, "JPEG quality (30-100)")
	fs.DurationVar(&o.idleOff, "idle-off", 5*time.Minute, "turn the screen off when nobody uses the PC for this time (10s-24h), 0 never")
	fs.IntVar(&o.brightness, "brightness", 80, "screen brightness in percent (10-100)")
	fs.StringVar(&o.template, "template", "dual", "display template, see the templates command")
	fs.StringVar(&o.colors, "colors", schemes[0].ID, "accent colors, see the colors command")
	fs.StringVar(&o.font, "font", "auto", "全テンプレートのフォント（fonts のIDまたはファイルパス）")
	fs.IntVar(&o.variant, "variant", 1, "color variant of templates that have their own colors")
	fs.StringVar(&o.backdrop, "backdrop", backdropColor, "dark areas: color hides the gray glow of the LCD, black leaves them")
	fs.StringVar(&o.background, "background", "", "PNG or JPEG for the image template")
	fs.IntVar(&o.fps, "fps", 30, "pictures per second (5-60), 0 uses interval")
	fs.DurationVar(&o.sensorInterval, "sensor-interval", time.Second, "how often to read the sensors at most (500ms-1m)")
	fs.DurationVar(&o.fade, "fade", 400*time.Millisecond, "how long a number takes to turn into the next one (0-1s), 0 at once")
	fs.BoolVar(&o.everyFrame, "every-frame", false, "send unchanged pictures too (load test)")
	fs.BoolVar(&o.demo, "demo", false, "render with sample values")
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
	// Settings that name only an interval mean it, although fps has a default.
	set := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { set[f.Name] = true })
	if set["interval"] && !set["fps"] {
		o.fps = 0
	}
	return o, o.validate()
}

// applyConfig fills options that were not given on the command line. The
// installer puts defaults next to the program; the file of the user wins.
func applyConfig(fs *flag.FlagSet, o *options) error {
	given := map[string]bool{"config": true}
	fs.Visit(func(f *flag.Flag) { given[f.Name] = true })
	if o.config != "" {
		return applyFile(fs, given, o.config, true)
	}
	if exe, err := os.Executable(); err == nil {
		if err := applyFile(fs, given, filepath.Join(filepath.Dir(exe), "defaults.json"), false); err != nil {
			return err
		}
	}
	return applyFile(fs, given, appFile(os.UserConfigDir, "config.json"), false)
}

func applyFile(fs *flag.FlagSet, given map[string]bool, path string, required bool) error {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) && !required {
		return nil
	}
	if err != nil {
		return err
	}
	if len(b) == 0 {
		return nil
	}
	var values map[string]any
	if err := json.Unmarshal(b, &values); err != nil {
		return fmt.Errorf("config: %w", err)
	}
	for k, v := range values {
		if elevated() && slices.Contains([]string{"status-file", "trace", "out", "helper-exe"}, k) {
			return fmt.Errorf("config: %q is not allowed when running as administrator", k)
		}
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
	if o.cpuTempURL != "" {
		if err := validateFeedURL(o.cpuTempURL); err != nil {
			return err
		}
	}
	if o.packetGap != "auto" {
		if g, err := time.ParseDuration(o.packetGap); err != nil || g < 0 || g > 50*time.Millisecond {
			return errors.New("packet-gap must be auto or 0-50ms")
		}
	}
	switch {
	case !slices.Contains([]string{onHelperWait, onHelperSuspend, onHelperExit, onHelperForce}, o.onHelper):
		return errors.New("on-helper must be wait, suspend, exit or force")
	case !between(o.interval, time.Second, 10*time.Minute):
		return errors.New("interval must be 1s-10m")
	case !between(o.helperCheck, 500*time.Millisecond, 10*time.Second) || !between(o.helperQuiet, 2*time.Second, time.Minute):
		return errors.New("helper-check must be 500ms-10s and helper-quiet 2s-1m")
	case o.fps != 0 && (o.fps < 5 || o.fps > 60):
		return errors.New("fps must be 0 or 5-60")
	case !between(o.sensorInterval, 500*time.Millisecond, time.Minute):
		return errors.New("sensor-interval must be 500ms-1m")
	case !between(o.fade, 0, time.Second):
		return errors.New("fade must be 0-1s")
	case findTemplate(o.template) == nil:
		return fmt.Errorf("unknown template %q", o.template)
	case o.idleOff != 0 && !between(o.idleOff, 10*time.Second, 24*time.Hour):
		return errors.New("idle-off must be 0 or 10s-24h")
	case o.brightness < 10 || o.brightness > 100:
		return errors.New("brightness must be 10-100")
	case o.backdrop != backdropColor && o.backdrop != backdropBlack:
		return errors.New("backdrop must be color or black")
	case findScheme(o.colors) == nil:
		return fmt.Errorf("unknown colors %q", o.colors)
	case o.variant < 1 || o.variant > 99:
		return errors.New("variant must be 1 or more")
	case o.refresh < 0 || o.maxTime < 0:
		return errors.New("times must not be negative")
	case o.quality < 30 || o.quality > 100 || o.loadStep < 1 || o.loadStep > 25 || o.audioLimit < 1:
		return errors.New("quality 30-100, load-step 1-25, audio-limit 1 or more")
	case o.device != "auto" && !slices.Contains(knownLCDs, strings.ToLower(o.device)):
		return errors.New("device must be auto or one of " + strings.Join(knownLCDs, ", "))
	}
	return nil
}

func (o options) deviceIDs() []string {
	if o.device == "auto" {
		return testedLCDs
	}
	return []string{strings.ToLower(o.device)}
}

// period is the time between two pictures.
func (o options) period() time.Duration {
	if o.fps > 0 {
		return time.Second / time.Duration(o.fps)
	}
	return o.interval
}

// gap spreads the reports of one picture over at most a third of the period.
func (o options) gap(size int) time.Duration {
	if o.packetGap != "auto" {
		g, _ := time.ParseDuration(o.packetGap)
		return g
	}
	g := min(o.period()/3/time.Duration(max(packetCount(size), 1)), 5*time.Millisecond)
	if g < time.Millisecond {
		return 0 // shorter than the timer resolution
	}
	return g
}
