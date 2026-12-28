// Command omen-lcd-lite shows CPU/GPU load on an HP OMEN LCD at a low refresh rate.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	mutexName  = `Local\OmenLcdLite`
	stopName   = `Local\OmenLcdLiteStop`
	reloadName = `Local\OmenLcdLiteReload`

	exitFailure = 1
	exitUsage   = 2
	exitRunning = 3
	exitHelper  = 4
	exitDevice  = 8
	exitAudio   = 10

	maxConsecutiveErrors = 3
)

// version is set by the release build.
var version = "dev"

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
	var special func() error // commands that work without a valid config file
	switch mode {
	case "check":
		if _, err := findLCD(testedLCDs); err != nil {
			fmt.Fprintln(out, err)
			os.Exit(exitDevice)
		}
		return
	case "version":
		special = func() error { _, err := fmt.Fprintln(out, version); return err }
	case "setup":
		special = setup
	case "unsetup":
		special = func() error { return unsetup([]string{hpHelper}) }
	}
	if special != nil {
		if err := special(); err != nil {
			fmt.Fprintln(out, err)
			os.Exit(exitFailure)
		}
		return
	}
	o, err := parseOptions(mode, args)
	if err != nil {
		if !errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(out, err)
			if mode == "run" && o.status != "" { // otherwise nobody sees why it did not start
				writeStatus(o.status, "STOP "+err.Error())
			}
		}
		os.Exit(exitUsage)
	}
	switch mode {
	case "stop":
		err = signal(stopName)
	case "reload":
		err = signal(reloadName)
	case "templates":
		err = json.NewEncoder(out).Encode(templates)
	case "colors":
		err = json.NewEncoder(out).Encode(schemes)
	case "fonts":
		err = json.NewEncoder(out).Encode(listFonts())
	case "cores":
		err = json.NewEncoder(out).Encode(coreNames())
	case "detect":
		err = detect(o, out)
	case "render":
		err = renderPreview(o)
	case "run", "once":
		os.Exit(runLocked(mode, args, o))
	default:
		fmt.Fprintln(out, "commands: run (default), once, check, detect, templates, colors, fonts, cores, render, reload, stop, version, setup, unsetup")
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

func signal(name string) error {
	h, err := windows.OpenEvent(windows.EVENT_MODIFY_STATE, false, windows.StringToUTF16Ptr(name))
	if err != nil {
		return errors.New("not running")
	}
	defer windows.CloseHandle(h)
	return windows.SetEvent(h)
}

// userAccess lets the same user open an object without elevation, even when
// this process runs as administrator.
func userAccess() (*windows.SecurityAttributes, error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil, err
	}
	sd, err := windows.SecurityDescriptorFromString("D:P(A;;GA;;;SY)(A;;GA;;;BA)(A;;GA;;;" + user.User.Sid.String() + ")S:(ML;;NW;;;ME)")
	if err != nil {
		return nil, err
	}
	sa := &windows.SecurityAttributes{SecurityDescriptor: sd}
	sa.Length = uint32(unsafe.Sizeof(*sa))
	return sa, nil
}

// newSignal returns a channel that receives when the named event is set.
func newSignal(name string) (<-chan struct{}, error) {
	sa, err := userAccess()
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateEvent(sa, 0, 0, windows.StringToUTF16Ptr(name))
	if err != nil {
		return nil, err
	}
	c := make(chan struct{}, 1)
	go func() {
		for {
			if _, err := windows.WaitForSingleObject(h, windows.INFINITE); err != nil {
				return
			}
			select {
			case c <- struct{}{}:
			default:
			}
		}
	}()
	return c, nil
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
		s := sample(o, extra)
		fmt.Fprintf(w, "sensors (Afterburner %v): CPU %s %s, GPU %s %s\n", extra, orDash(label(s.cpuTemp, "C")), orDash(label(s.cpuLoad, "%")), orDash(label(s.gpuTemp, "C")), orDash(label(s.gpuLoad, "%")))
	}
	stayOutOfTheWay()
	sound := newAudioWatch(o.audioPrograms)
	defer sound.close()
	fmt.Fprintf(w, "CPUs: audio prefers 0x%X, this program uses 0x%X\n", sound.cpus(time.Now()), placeOnCore(o, sound))
	return err
}

// sample takes one reading; CPU load needs two points in time.
func sample(o options, afterburner bool) (r reading) {
	s := newSensorReader(o, afterburner)
	defer s.close()
	now := time.Now()
	s.facts.read(now, s.gpu, s.nvml, &r) // the first call sets the baseline of rates
	time.Sleep(500 * time.Millisecond)
	now = time.Now()
	r.sensors = s.read(now)
	s.facts.read(now, s.gpu, s.nvml, &r)
	return r
}

// demoReading holds plausible values for previews.
func demoReading() reading {
	r := reading{sensors: sensors{58, 35, 44, 62}, threads: 16}
	r.facts = facts{
		factRAM: 46, factRAMUsed: 14.7, factRAMTotal: 32, factVRAM: 58, factVRAMUsed: 9.3, factVRAMTotal: 16,
		factPower: 214, factPowerLimit: 360, factClock: 2610, factFan: 42, factFanRPM: 1500, factDriveC: 63, factDriveD: 48, factDriveE: 31, factDriveF: -1, factDown: 12.4e6, factUp: 1.8e6,
		factDisk: 63, factDiskFree: 689, factDiskTotal: 1863, factUptime: 324, factProcesses: 286, factThreads: 4310,
		factCPUClock: 5210, factCommit: 24.6, factCommitLimit: 41, factCached: 9.8, factHandles: 148200, factSwitches: 41200, factCalls: 312000, factInterrupts: 18400,
		factKernel: 2.4, factRead: 48.2e6, factWrite: 12.6e6, factIOPS: 1840, factBusy: 21, factQueue: 2, factDiskTemp: 46, factMemClock: 15001, factVideoClock: 2280,
		factPState: 0, factLinkGen: 5, factLinkWidth: 16, factEncoder: 12, factDecoder: 4, factMemLoad: 38, factThrottle: 0, factReceived: 18.4e9, factSent: 2.1e9, factLinkSpeed: 2.5e9,
	}
	r.top = [topCount]process{{"game.exe", 412, 9.8}, {"dwm.exe", 38, 0.3}, {"browser.exe", 21, 2.4}, {"voicechat.exe", 14, 0.6}, {"System", 9, 0.1}, {"music.exe", 4, 0.2}}
	h := new(history)
	for i := range h {
		x := float64(i)
		h[i] = moment{
			[2]uint8{uint8(35 + 15*math.Sin(x/7)), uint8(60 + 20*math.Sin(x/11+1))},
			[2]uint8{uint8(58 + 8*math.Sin(x/9)), uint8(44 + 5*math.Sin(x/14))},
			[2]float32{float32(8e6 + 6e6*math.Sin(x/6)*math.Sin(x/17)), float32(1.2e6 + 0.9e6*math.Sin(x/8))},
			[2]float32{float32(max(0, 9e7*math.Sin(x/5)*math.Sin(x/13))), float32(max(0, 4e7*math.Sin(x/7+2)))},
			[4]uint8{uint8(44 + i/40), uint8(56 + 3*math.Sin(x/12)), uint8(58 + 16*math.Sin(x/10)), uint8(max(0, 50*math.Sin(x/5)*math.Sin(x/13)))},
			[maxCores]uint8{},
		}
		for k := range r.threads {
			h[i].cores[k] = uint8(20 + 70*rnd(k, 5)*(0.7+0.3*math.Sin(x/6+float64(k))))
		}
	}
	r.history = h
	for i := range r.threads {
		r.cores[i] = uint8(20 + 70*rnd(i, 5))
	}
	return r
}

// renderPreview writes one picture, or one per template when out is a folder.
func renderPreview(o options) error {
	var r reading
	now := time.Now()
	if o.demo {
		r = demoReading()
		now = time.Date(2026, 1, 2, 10, 9, 36, 0, time.Local)
	} else {
		r = sample(o, o.afterburner)
		r.push()
	}
	o.fps = 0 // still pictures
	list, folder := []template{*findTemplate(o.template)}, false
	chosen, variant := o.template, o.variant
	if i, err := os.Stat(o.out); err == nil && i.IsDir() {
		list, folder = templates, true
	}
	selection := selectFont(o.font)
	for _, t := range list {
		o.template, o.variant = t.ID, 1
		if t.ID == chosen {
			o.variant = variant
		}
		p, err := newRendererWithFont(o, selection)
		if err != nil {
			return err
		}
		b, err := p.frame(&r, now, true)
		if p.warning != "" {
			err = errors.New(p.warning)
		}
		if err != nil {
			return err
		}
		file := o.out
		if folder {
			file = filepath.Join(o.out, t.ID+".jpg")
		}
		if err := os.WriteFile(file, b, 0o644); err != nil {
			return err
		}
	}
	return nil
}

func writeStatus(file, s string) {
	_ = os.MkdirAll(filepath.Dir(file), 0o755)
	_ = os.WriteFile(file, []byte(time.Now().Format("2006-01-02T15:04:05 ")+s+"\r\n"), 0o644)
}

func runLocked(mode string, args []string, o options) int {
	sa, err := userAccess()
	if err != nil {
		return exitFailure
	}
	mutex, err := windows.CreateMutex(sa, true, windows.StringToUTF16Ptr(mutexName))
	if err != nil { // includes ERROR_ALREADY_EXISTS
		return exitRunning
	}
	defer windows.CloseHandle(mutex)
	status := func(s string) { writeStatus(o.status, s) }
	a := &app{o: o, once: mode == "once", status: status, begin: time.Now(), idle: new(idleWatch).idle}
	if a.stop, err = newSignal(stopName); err == nil {
		a.reload, err = newSignal(reloadName)
	}
	defer func() { a.helper.resume() }()
	if err == nil && !a.present(lcdPatience) {
		status("STOP " + reasonNoLCD)
		return exitDevice
	}
	var reason string
	for err == nil {
		if reason, err = a.run(); reason != reasonReload {
			break
		}
		if n, e := parseOptions(mode, args); e == nil { // keep the old options on errors
			n.status, n.trace = o.status, o.trace
			a.o = n
		} else {
			a.note = " config error: " + e.Error()
		}
	}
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

// idleCheck waits long while the screen is on, and briefly when a touch should
// bring it back. Controllers are only seen when they are looked at.
func idleCheck(dark bool, left time.Duration) time.Duration {
	if dark {
		return 300 * time.Millisecond
	}
	return min(max(left, 200*time.Millisecond), 5*time.Second)
}

const (
	reasonReload = "reload"
	reasonNoLCD  = "no supported LCD on this PC"

	// lcdPatience covers USB devices that appear late after the logon.
	lcdPatience = 20 * time.Second
)

// present looks for the LCD before anything else happens: no sensor is read and
// no other program is touched on a PC without it. It only lists devices.
func (a *app) present(patience time.Duration) bool {
	for begin := time.Now(); ; {
		if _, err := findLCD(a.o.deviceIDs()); err == nil {
			return true
		}
		if a.once || time.Since(begin) >= patience {
			return false
		}
		select {
		case <-a.stop:
			return false
		case <-time.After(min(5*time.Second, patience)):
		}
	}
}

type stats struct {
	samples, frames, unchanged, late, packets, jpegBytes, yields, pauses, darkened int
	sensor, render, send, maxSensor, maxRender, maxSend                            time.Duration
}

func (s stats) String() string {
	us := func(d time.Duration) time.Duration { return d.Round(10 * time.Microsecond) }
	n := time.Duration(max(s.frames, 1))
	return fmt.Sprintf("samples=%d frames=%d unchanged=%d skipped=%d packets=%d jpegBytes=%d yields=%d pauses=%d darkened=%d avgRender=%s avgSend=%s maxSensor=%s maxRender=%s maxSend=%s",
		s.samples, s.frames, s.unchanged, s.late, s.packets, s.jpegBytes, s.yields, s.pauses, s.darkened, us(s.render/n), us(s.send/n), us(s.maxSensor), us(s.maxRender), us(s.maxSend))
}

// offline spaces out attempts to reach an LCD that is gone, for example after
// the PC slept. The zero value means that the LCD works.
type offline struct {
	err   error
	until time.Time
	tries int
}

const (
	offlineFirst = 15 * time.Second
	offlineMost  = 5 * time.Minute
	offlineTries = 15 // about an hour
)

// start returns false when it is time to give up.
func (l *offline) start(now time.Time, err error) bool {
	l.err = err
	l.until = now.Add(min(offlineFirst<<min(l.tries, 8), offlineMost))
	l.tries++
	return l.tries <= offlineTries
}

type app struct {
	o            options
	once         bool
	status       func(string)
	stop, reload <-chan struct{}
	helper       *helperWatch
	begin        time.Time
	note         string
	stats        stats
	trace        strings.Builder
	idle         func(time.Time) time.Duration // how long nobody has used the PC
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
		s.render += j.renderTime
		s.send += j.sendTime
		s.packets += packetCount(len(j.jpg))
		s.jpegBytes += len(j.jpg)
	}
	if a.o.trace != "" && a.trace.Len() < 1<<20 {
		fmt.Fprintf(&a.trace, "%s,%d,%d,%d,%d\n", j.start.Format("15:04:05.000"), len(j.jpg),
			j.sensorTime.Microseconds(), j.renderTime.Microseconds(), j.sendTime.Microseconds())
	}
}

func (a *app) run() (string, error) {
	stayOutOfTheWay()
	sound := newAudioWatch(a.o.audioPrograms)
	mask, moved, ended := placeOnCore(a.o, sound), make(chan uint64), make(chan struct{})
	defer close(ended)
	go followAudio(a.o, sound, mask, moved, ended)
	r, err := newRenderer(a.o)
	if err != nil {
		return "", err
	}
	a.note += r.warning
	pipe := newPipeline(a.o, r)
	defer pipe.stop()
	audio := newAudioGuard(a.o.audio, a.o.audioLimit)
	if a.o.onHelper != onHelperSuspend { // the option may have changed on reload
		a.helper.resume()
	}
	if a.o.onHelper == onHelperForce {
		a.helper = nil
	} else if a.helper == nil {
		a.helper = newHelperWatch(strings.Split(a.o.helpers, ","), a.o.helperQuiet, time.Now())
	}
	helper, period := a.helper, a.o.period()

	started := time.Now()
	nextCheck, nextSample := started, started
	var shownAt time.Time // zero: the screen content is unknown
	flying := 0
	var lastStart time.Time
	busy, wasBusy := false, false
	dark, nextIdle := false, started
	defer func() {
		if dark && !busy {
			_ = pipe.yield(screenOn) // do not leave a dark screen behind
		}
	}()
	state, fails, moves := "", 0, false
	var link offline
	var stuck time.Time
	timer := time.NewTimer(0)
	for {
		select {
		case <-a.stop:
			return "stop requested", nil
		case <-a.reload:
			return reasonReload, nil
		case j := <-pipe.done:
			flying--
			a.record(j)
			if j.err == nil {
				fails, link = 0, offline{}
				if !j.unchanged {
					shownAt = j.start
				}
				if a.once {
					return "once ok", nil
				}
			} else {
				shownAt = time.Time{}
				fails++
				if a.once {
					return "", stopError{exitDevice, j.err.Error()}
				}
				if (errors.Is(j.err, errNoLCD) || fails >= maxConsecutiveErrors) && !link.start(time.Now(), j.err) {
					return "", stopError{exitDevice, j.err.Error()}
				}
				if link.err != nil {
					a.helper.resume() // nothing to protect without the LCD
				}
			}
		case mask = <-moved:
			moves = true
		case <-timer.C:
		}

		now := time.Now()
		if helper != nil && (busy || link.err == nil) && !now.Before(nextCheck) {
			nextCheck = now.Add(a.o.helperCheck)
			busy = helper.active(now)
			if busy && a.o.onHelper == onHelperSuspend && helper.pause() {
				_ = pipe.yield(asIs) // reopen: the helper may have turned the screen off
				busy, dark, shownAt, nextIdle = false, false, time.Time{}, now
				a.stats.pauses++
				nextSample = now.Add(300 * time.Millisecond)
			}
			if busy && a.o.onHelper == onHelperExit && now.Sub(started) > a.o.helperQuiet {
				return "", stopError{exitHelper, "HP helper is active"}
			}
			if busy && a.o.onHelper == onHelperSuspend {
				nextCheck = now.Add(500 * time.Millisecond) // catch it soon
			}
			if !busy && wasBusy {
				nextSample, wasBusy = now, false
			}
			if reason := audio.check(); reason != "" {
				return "", stopError{exitAudio, reason}
			}
		}
		if busy && !wasBusy && flying == 0 {
			if state != "" {
				a.stats.yields++
			}
			_ = pipe.yield(asIs)
			shownAt, wasBusy, dark = time.Time{}, true, false
		}
		if a.o.idleOff > 0 && !a.once && !busy && link.err == nil && !now.Before(nextIdle) {
			unused := a.idle(now)
			switch {
			case unused < a.o.idleOff && dark:
				dark, shownAt, nextSample = false, time.Time{}, now
			case unused >= a.o.idleOff && !dark && flying == 0:
				if err := pipe.yield(screenOff); err == nil {
					dark = true
					a.stats.darkened++
				}
			}
			nextIdle = now.Add(idleCheck(dark, a.o.idleOff-unused))
		}
		s := "RUN"
		if dark {
			s = "DARK nobody uses the PC;"
		} else if busy {
			s = "WAIT HP helper is active"
		} else if link.err != nil {
			s = "OFFLINE " + link.err.Error() + ";"
		}
		if s != state || moves {
			state, moves = s, false
			a.status(fmt.Sprintf("%s pid=%d cpus=0x%X template=%s period=%s%s", s, os.Getpid(), mask, a.o.template, period, a.note))
			a.note = ""
		}
		// Seen twice, because the clock also jumps when the PC wakes up.
		if flying == 0 || now.Sub(lastStart) < 15*time.Second {
			stuck = time.Time{}
		} else if stuck.IsZero() {
			stuck = now
		} else if now.Sub(stuck) > 10*time.Second {
			return "", stopError{exitDevice, "a worker is stuck"}
		}
		if nextSample.Before(link.until) {
			nextSample = link.until
		}
		if dark {
			nextSample = nextIdle
		}
		if !busy && !dark && !now.Before(nextSample) {
			if flying < maxInFlight {
				pipe.sensor <- &job{start: now, force: shownAt.IsZero() || (a.o.refresh > 0 && now.Sub(shownAt) >= a.o.refresh)}
				flying++
				lastStart = now
			} else {
				a.stats.late++ // drop pictures instead of queueing them
			}
			// A late wakeup is made up for, but never by more than one picture.
			if nextSample = nextSample.Add(period); now.Sub(nextSample) > period {
				nextSample = now
			}
		}
		if a.o.maxTime > 0 && now.Sub(a.begin) >= a.o.maxTime {
			return "max-time reached", nil
		}
		wake := nextSample
		if busy || (helper != nil && link.err == nil && nextCheck.Before(wake)) {
			wake = nextCheck
		}
		if a.o.idleOff > 0 && !busy && nextIdle.Before(wake) {
			wake = nextIdle
		}
		timer.Reset(max(time.Until(wake), 0))
	}
}
