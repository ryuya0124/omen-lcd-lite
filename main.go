// Command omen-lcd-lite shows CPU/GPU load on an HP OMEN LCD at a low refresh rate.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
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
)

type stopError struct {
	code   int
	reason string
}

func (e stopError) Error() string { return e.reason }

func main() {
	out := console()
	mode, args := "run", os.Args[1:]
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		mode, args = args[0], args[1:]
	}
	o, err := parseOptions(mode, args)
	if err != nil {
		if !errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(out, err)
		}
		os.Exit(exitUsage)
	}
	switch mode {
	case "stop":
		err = signalStop()
	case "detect":
		err = detect(o, out)
	case "render":
		err = renderPreview(o)
	case "run", "once":
		os.Exit(runLocked(mode == "once", o))
	default:
		fmt.Fprintln(out, "commands: run (default), once, detect, render, stop")
		os.Exit(exitUsage)
	}
	if err != nil {
		fmt.Fprintln(out, err)
		os.Exit(exitFailure)
	}
}

// console returns a writer that works although this is a GUI program.
func console() io.Writer {
	if t, err := windows.GetFileType(windows.Handle(os.Stdout.Fd())); err == nil && t != windows.FILE_TYPE_UNKNOWN {
		return os.Stdout
	}
	if r, _, _ := kernel32.NewProc("AttachConsole").Call(uintptr(^uint32(0))); r != 0 {
		if f, err := os.OpenFile("CONOUT$", os.O_WRONLY, 0); err == nil {
			return f
		}
	}
	return io.Discard
}

func signalStop() error {
	h, err := windows.OpenEvent(windows.EVENT_MODIFY_STATE, false, windows.StringToUTF16Ptr(stopName))
	if err != nil {
		return errors.New("not running")
	}
	defer windows.CloseHandle(h)
	return windows.SetEvent(h)
}

// detect reports what would be used. It sends nothing to the LCD.
func detect(o options, w io.Writer) error {
	path, err := findLCD(o.deviceIDs())
	if err == nil {
		fmt.Fprintf(w, "LCD: %s\n", pathID(path))
	} else {
		fmt.Fprintf(w, "LCD: %v\n", err)
	}
	h := newHelperWatch(strings.Split(o.helpers, ","), o.helperQuiet, time.Now())
	time.Sleep(o.helperQuiet)
	busy := h.active(time.Now())
	fmt.Fprintf(w, "HP helper: processes=%d active=%v\n", len(h.cycles), busy)
	for _, extra := range []bool{false, true} {
		v := newView(sample(o, extra), 1, "")
		fmt.Fprintf(w, "sensors (Afterburner %v): CPU %s %s, GPU %s %s\n", extra, v.cpuTemp, v.cpuLoad, v.gpuTemp, v.gpuLoad)
	}
	fmt.Fprintf(w, "CPU mask: 0x%X\n", stayOutOfTheWay(o.cpus))
	return err
}

func renderPreview(o options) error {
	r, err := newRenderer(o.quality)
	if err != nil {
		return err
	}
	b, err := r.jpeg(newView(sample(o, o.afterburner), o.loadStep, footer(o, time.Now())))
	if err != nil {
		return err
	}
	return os.WriteFile(o.out, b, 0o644)
}

// sample takes one reading; CPU load needs two points in time.
func sample(o options, afterburner bool) sensors {
	s := newSensorReader(o.gpu, afterburner)
	defer s.close()
	time.Sleep(500 * time.Millisecond)
	return s.read(time.Now())
}

func footer(o options, now time.Time) string {
	if o.clock {
		return now.Format("15:04")
	}
	return ""
}

func runLocked(once bool, o options) int {
	mutex, err := windows.CreateMutex(nil, true, windows.StringToUTF16Ptr(mutexName))
	if err != nil { // includes ERROR_ALREADY_EXISTS
		return exitRunning
	}
	defer windows.CloseHandle(mutex)
	_ = os.MkdirAll(filepath.Dir(o.status), 0o755)
	status := func(s string) {
		_ = os.WriteFile(o.status, []byte(time.Now().Format("2006-01-02T15:04:05 ")+s+"\r\n"), 0o644)
	}
	a := &app{o: o, once: once, status: status}
	reason, err := a.run()
	code := 0
	if err != nil {
		code, reason = exitFailure, err.Error()
		var stop stopError
		if errors.As(err, &stop) {
			code = stop.code
		}
	}
	status(fmt.Sprintf("STOP %s; %s", reason, a.stats))
	if o.trace != "" {
		_ = os.WriteFile(o.trace, []byte(a.trace.String()), 0o644)
	}
	return code
}

type stats struct {
	samples, frames, unchanged, packets, jpegBytes, yields int
	maxSensor, maxRender, maxSend                          time.Duration
}

func (s stats) String() string {
	return fmt.Sprintf("samples=%d frames=%d unchanged=%d packets=%d jpegBytes=%d yields=%d maxSensor=%s maxRender=%s maxSend=%s",
		s.samples, s.frames, s.unchanged, s.packets, s.jpegBytes, s.yields,
		s.maxSensor.Round(10*time.Microsecond), s.maxRender.Round(10*time.Microsecond), s.maxSend.Round(10*time.Microsecond))
}

type app struct {
	o      options
	once   bool
	status func(string)
	stats  stats
	trace  strings.Builder
}

func (a *app) record(j *job) {
	s := &a.stats
	s.samples++
	s.maxSensor = max(s.maxSensor, j.sensorTime)
	s.maxRender = max(s.maxRender, j.renderTime)
	s.maxSend = max(s.maxSend, j.sendTime)
	if j.unchanged {
		s.unchanged++
	} else if j.err == nil {
		s.frames++
		s.packets += packetCount(len(j.jpg))
		s.jpegBytes += len(j.jpg)
	}
	if a.o.trace != "" && a.trace.Len() < 1<<20 {
		fmt.Fprintf(&a.trace, "%s,%d,%d,%d,%d\n", j.start.Format("15:04:05.000"), len(j.jpg),
			j.sensorTime.Microseconds(), j.renderTime.Microseconds(), j.sendTime.Microseconds())
	}
}

func (a *app) run() (string, error) {
	mask := stayOutOfTheWay(a.o.cpus)
	event, err := windows.CreateEvent(nil, 1, 0, windows.StringToUTF16Ptr(stopName))
	if err != nil {
		return "", err
	}
	stop := make(chan struct{})
	go func() {
		_, _ = windows.WaitForSingleObject(event, windows.INFINITE)
		close(stop)
	}()
	r, err := newRenderer(a.o.quality)
	if err != nil {
		return "", err
	}
	pipe := newPipeline(a.o, r)
	audio := newAudioGuard(a.o.audio, a.o.audioLimit)
	var helper *helperWatch
	if a.o.onHelper != onHelperForce {
		helper = newHelperWatch(strings.Split(a.o.helpers, ","), a.o.helperQuiet, time.Now())
	}

	begin := time.Now()
	nextCheck, nextSample := begin, begin.Add(time.Second)
	var shownAt time.Time // zero: the screen content is unknown
	var flying *job
	busy, wasBusy := helper != nil && len(helper.cycles) > 0, false
	state, fails := "", 0
	timer := time.NewTimer(0)
	finish := func() { // leave the LCD between two pictures, never inside one
		if flying != nil {
			select {
			case <-pipe.done:
			case <-time.After(3 * time.Second):
			}
		}
	}
	for {
		select {
		case <-stop:
			finish()
			return "stop requested", nil
		case j := <-pipe.done:
			flying = nil
			a.record(j)
			switch {
			case j.err == nil:
				fails = 0
				if !j.unchanged {
					shownAt = j.start
				}
				if a.once {
					return "once ok", nil
				}
			default:
				shownAt = time.Time{}
				if fails++; a.once || errors.Is(j.err, errNoLCD) || fails >= maxConsecutiveErrors {
					return "", stopError{exitDevice, j.err.Error()}
				}
			}
		case <-timer.C:
		}

		now := time.Now()
		if helper != nil && !now.Before(nextCheck) {
			nextCheck = now.Add(a.o.helperCheck)
			busy = helper.active(now)
			if busy && a.o.onHelper == onHelperExit && now.Sub(begin) > a.o.helperQuiet {
				finish()
				return "", stopError{exitHelper, "HP helper is active"}
			}
		}
		if busy && !wasBusy && flying == nil {
			if state != "" {
				a.stats.yields++
			}
			pipe.yield()
			shownAt, wasBusy = time.Time{}, true
		}
		if !busy && wasBusy {
			nextSample, wasBusy = now, false
		}
		if s := map[bool]string{true: "WAIT HP helper is active", false: "RUN"}[busy]; s != state {
			state = s
			a.status(fmt.Sprintf("%s pid=%d cpus=0x%X", s, os.Getpid(), mask))
		}
		if flying != nil && now.Sub(flying.start) > 15*time.Second {
			return "", stopError{exitDevice, "a worker is stuck"}
		}
		if !busy && flying == nil && !now.Before(nextSample) {
			nextSample = now.Add(a.o.interval)
			if reason := audio.check(); reason != "" {
				return "", stopError{exitAudio, reason}
			}
			flying = &job{start: now, footer: footer(a.o, now),
				force: shownAt.IsZero() || (a.o.refresh > 0 && now.Sub(shownAt) >= a.o.refresh)}
			pipe.sensor <- flying
		}
		if a.o.maxTime > 0 && now.Sub(begin) >= a.o.maxTime {
			finish()
			return "max-time reached", nil
		}
		wake := nextSample
		if helper != nil && (busy || nextCheck.Before(wake)) {
			wake = nextCheck
		}
		timer.Reset(max(time.Until(wake), 20*time.Millisecond))
	}
}
