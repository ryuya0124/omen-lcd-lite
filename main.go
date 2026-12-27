// Command omen-lcd-lite shows CPU/GPU load on an HP OMEN LCD at a low refresh rate.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"sync/atomic"
	"time"

	"golang.org/x/sys/windows"
)

const (
	mutexName = `Local\OmenLcdLite`
	stopName  = `Local\OmenLcdLiteStop`

	exitFailure = 1
	exitUsage   = 2
	exitRunning = 3
	exitHelper  = 4
	exitDevice  = 8
	exitAudio   = 10

	maxConsecutiveErrors = 3
	hidCallTimeout       = 5 * time.Second
)

type options struct {
	interval, keepalive, maxTime time.Duration
	sdk, gpu, workDir, audio     string
	audioLimit                   int
}

type stopError struct {
	code   int
	reason string
}

func (e stopError) Error() string { return e.reason }

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: omen-lcd-lite run|once|render|stop [flags]")
		os.Exit(exitUsage)
	}
	mode := os.Args[1]
	var o options
	fs := flag.NewFlagSet(mode, flag.ExitOnError)
	fs.DurationVar(&o.interval, "interval", 5*time.Second, "image refresh interval (5s-60s)")
	fs.DurationVar(&o.keepalive, "keepalive", 500*time.Millisecond, "handshake interval, 0 disables it")
	fs.DurationVar(&o.maxTime, "max-time", 0, "stop after this time, 0 means no limit")
	fs.StringVar(&o.sdk, "sdk", defaultSDK, "path of the witmodSdkOther.dll installed by HP")
	fs.StringVar(&o.gpu, "gpu", "GPU1", "GPU name prefix used by MSI Afterburner")
	fs.StringVar(&o.workDir, "work-dir", filepath.Join(os.TempDir(), "omen-lcd-lite"), "folder for frame.jpg and status.txt")
	fs.StringVar(&o.audio, "audio-state", "", "optional LineInputLowLatency state.json to guard")
	fs.IntVar(&o.audioLimit, "audio-limit", 1, "stop when late+resync grows by this many")
	_ = fs.Parse(os.Args[2:])
	if o.interval < 5*time.Second || o.interval > time.Minute || o.audioLimit < 1 ||
		(o.keepalive != 0 && (o.keepalive < 100*time.Millisecond || o.keepalive > 5*time.Second)) {
		fmt.Fprintln(os.Stderr, "flag value out of range")
		os.Exit(exitUsage)
	}

	if mode == "stop" {
		if err := signalStop(); err != nil {
			os.Exit(exitFailure)
		}
		return
	}
	if mode != "run" && mode != "once" && mode != "render" {
		os.Exit(exitUsage)
	}
	if err := os.MkdirAll(o.workDir, 0o755); err != nil {
		os.Exit(exitFailure)
	}
	status := func(s string) {
		_ = os.WriteFile(filepath.Join(o.workDir, "status.txt"), []byte(time.Now().Format("2006-01-02T15:04:05 ")+s+"\r\n"), 0o644)
	}
	if mode == "render" {
		if err := renderFile(filepath.Join(o.workDir, "frame.jpg"), readSensors(o.gpu), time.Now().Format("15:04:05")); err != nil {
			status("STOP " + err.Error())
			os.Exit(exitFailure)
		}
		return
	}

	mutex, err := windows.CreateMutex(nil, true, windows.StringToUTF16Ptr(mutexName))
	if err != nil { // includes ERROR_ALREADY_EXISTS
		os.Exit(exitRunning)
	}
	defer windows.CloseHandle(mutex)
	reason, err := drive(mode, o, status)
	code := 0
	if err != nil {
		code = exitFailure
		reason = err.Error()
		var stop stopError
		if errors.As(err, &stop) {
			code = stop.code
		}
	}
	status("STOP " + reason)
	os.Exit(code)
}

func signalStop() error {
	h, err := windows.OpenEvent(windows.EVENT_MODIFY_STATE, false, windows.StringToUTF16Ptr(stopName))
	if err != nil {
		return err
	}
	defer windows.CloseHandle(h)
	return windows.SetEvent(h)
}

func lowerPriority() {
	p := windows.CurrentProcess()
	_ = windows.SetPriorityClass(p, windows.BELOW_NORMAL_PRIORITY_CLASS)
	runtime.GOMAXPROCS(2)
	debug.SetMemoryLimit(32 << 20)
}

func drive(mode string, o options, status func(string)) (string, error) {
	lowerPriority()
	stop, err := windows.CreateEvent(nil, 1, 0, windows.StringToUTF16Ptr(stopName))
	if err != nil {
		return "", err
	}
	defer windows.CloseHandle(stop)

	helper := newHelperWatch()
	time.Sleep(700 * time.Millisecond)
	if helper.active() {
		return "", stopError{exitHelper, "HP helper is active"}
	}

	// A stuck HID call must not leave a process behind.
	var callStart atomic.Int64
	go func() {
		for range time.Tick(time.Second) {
			if s := callStart.Load(); s != 0 && time.Since(time.Unix(0, s)) > hidCallTimeout {
				status("STOP HID call timed out")
				os.Exit(exitDevice)
			}
		}
	}()
	guard := func(f func() error) error {
		callStart.Store(time.Now().UnixNano())
		defer callStart.Store(0)
		return f()
	}

	var lcd *lcdDevice
	if err := guard(func() (e error) { lcd, e = openLCD(o.sdk); return }); err != nil {
		return "", stopError{exitDevice, err.Error()}
	}
	defer func() { _ = guard(lcd.close) }()

	frame := filepath.Join(o.workDir, "frame.jpg")
	send := func(label string) error {
		if err := renderFile(frame, readSensors(o.gpu), label); err != nil {
			return err
		}
		return guard(func() error { return lcd.show(frame) })
	}
	if mode == "once" {
		shake := guard(lcd.handshake)
		begin := time.Now()
		if err := send("ONCE " + time.Now().Format("15:04:05")); err != nil {
			return "", stopError{exitDevice, err.Error()}
		}
		return fmt.Sprintf("once ok handshake=%v result=%d took=%s", shake == nil, lcd.lastResult, time.Since(begin).Round(time.Millisecond)), nil
	}

	audio := newAudioGuard(o.audio, o.audioLimit)
	status(fmt.Sprintf("RUN pid=%d interval=%s keepalive=%s", os.Getpid(), o.interval, o.keepalive))
	begin, next := time.Now(), time.Now()
	sent, fails := 0, 0
	for {
		var err error
		if now := time.Now(); !now.Before(next) {
			next = now.Add(o.interval)
			if reason := audio.check(); reason != "" {
				return "", stopError{exitAudio, fmt.Sprintf("%s sent=%d", reason, sent)}
			}
			if sent%6 == 5 && helper.active() {
				return "", stopError{exitHelper, fmt.Sprintf("HP helper became active sent=%d", sent)}
			}
			if err = send(now.Format("15:04:05")); err == nil {
				sent++
			}
		} else if o.keepalive > 0 {
			err = guard(lcd.handshake)
		}
		if err == nil {
			fails = 0
		} else if fails++; fails >= maxConsecutiveErrors {
			return "", stopError{exitDevice, fmt.Sprintf("%d consecutive errors: %v sent=%d", fails, err, sent)}
		}
		if o.maxTime > 0 && time.Since(begin) >= o.maxTime {
			return fmt.Sprintf("max-time reached sent=%d", sent), nil
		}
		wait := time.Until(next)
		if o.keepalive > 0 {
			wait = min(wait, o.keepalive)
		}
		ev, err := windows.WaitForSingleObject(stop, uint32(max(wait, 10*time.Millisecond)/time.Millisecond))
		if err != nil {
			return "", err
		}
		if ev == windows.WAIT_OBJECT_0 {
			return fmt.Sprintf("stop requested sent=%d", sent), nil
		}
	}
}
