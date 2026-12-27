package main

import (
	"fmt"
	"math/bits"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	getIdealProcessor = kernel32.NewProc("GetThreadIdealProcessorEx")
	getExitCodeThread = kernel32.NewProc("GetExitCodeThread")
)

// coreCheck is how often the cores of the audio programs are looked up again.
const coreCheck = time.Minute

// realtime is the lowest priority of the realtime class. Audio threads get it
// from Windows (MMCSS).
const realtime = 16

// fullScan is how often all threads of the PC are searched while the known
// audio threads live. A search takes milliseconds, a look at them microseconds.
const fullScan = 10 * time.Minute

// audioWatch knows the realtime threads of the audio programs. It only reads.
type audioWatch struct {
	names   map[string]bool
	threads []windows.Handle
	scanAt  time.Time
	scans   int
}

func newAudioWatch(programs string) *audioWatch {
	w := &audioWatch{names: map[string]bool{}}
	for _, n := range strings.Split(programs, ",") {
		w.names[strings.ToLower(strings.TrimSpace(n))] = true
	}
	return w
}

func (w *audioWatch) close() {
	for _, h := range w.threads {
		windows.CloseHandle(h)
	}
	w.threads = nil
}

// cpus returns the processors that the audio threads prefer.
func (w *audioWatch) cpus(now time.Time) uint64 {
	mask, ok := w.preferred()
	if !ok || !now.Before(w.scanAt) {
		w.scan()
		w.scanAt = now.Add(fullScan)
		mask, _ = w.preferred()
	}
	return mask
}

// preferred asks the known threads; ok is false when one has ended or none is known.
func (w *audioWatch) preferred() (mask uint64, ok bool) {
	const stillActive = 259
	for _, h := range w.threads {
		var code uint32
		if r, _, _ := getExitCodeThread.Call(uintptr(h), uintptr(unsafe.Pointer(&code))); r == 0 || code != stillActive {
			return mask, false
		}
		var p struct {
			group     uint16
			number, _ uint8
		}
		if r, _, _ := getIdealProcessor.Call(uintptr(h), uintptr(unsafe.Pointer(&p))); r != 0 && p.group == 0 && p.number < 64 {
			mask |= 1 << p.number
		}
	}
	return mask, len(w.threads) > 0
}

// threadInfo is SYSTEM_THREAD_INFORMATION.
type threadInfo struct {
	_              [3]int64
	_              uint32
	_              uintptr
	pid, tid       uintptr
	priority, base int32
	_, _, _        uint32
}

// scan searches all threads with a single system call. Threads that may not be
// read are left out.
func (w *audioWatch) scan() {
	w.close()
	w.scans++
	var b []uint64
	size := uint32(1 << 20)
	for range 5 {
		b = make([]uint64, size/8+1)
		err := windows.NtQuerySystemInformation(windows.SystemProcessInformation, unsafe.Pointer(&b[0]), uint32(len(b)*8), &size)
		if err == nil {
			break
		}
		if err != windows.STATUS_INFO_LENGTH_MISMATCH {
			return
		}
		size += 1 << 17 // new threads may appear meanwhile
		b = nil
	}
	if b == nil {
		return
	}
	for at := unsafe.Pointer(&b[0]); ; {
		p := (*windows.SYSTEM_PROCESS_INFORMATION)(at)
		if p.ImageName.Buffer != nil && w.names[strings.ToLower(p.ImageName.String())] {
			for _, t := range unsafe.Slice((*threadInfo)(unsafe.Add(at, unsafe.Sizeof(*p))), p.NumberOfThreads) {
				if t.base < realtime {
					continue
				}
				if h, err := windows.OpenThread(windows.THREAD_QUERY_LIMITED_INFORMATION, false, uint32(t.tid)); err == nil {
					w.threads = append(w.threads, h)
				}
			}
		}
		if p.NextEntryOffset == 0 {
			return
		}
		at = unsafe.Add(at, p.NextEntryOffset)
	}
}

// pickCore is the quiet core away from the audio. When the audio is on every
// core, it does not matter.
func pickCore(cores []cpuCore, audio uint64) uint64 {
	var free []cpuCore
	for _, c := range cores {
		if c.mask&audio == 0 {
			free = append(free, c)
		}
	}
	if len(free) == 0 {
		free = cores
	}
	return quietCore(free)
}

// placeOnCore moves this process to the chosen core and returns its mask.
func placeOnCore(o options, w *audioWatch) uint64 {
	mask, _ := parseCPUs(o.cpus)
	if o.cpus == "auto" {
		mask = pickCore(cpuCores(), w.cpus(time.Now()))
	}
	p := uintptr(windows.CurrentProcess())
	var own, system uint64
	getAffinity.Call(p, uintptr(unsafe.Pointer(&own)), uintptr(unsafe.Pointer(&system)))
	if mask &= system; mask == 0 {
		mask = system
	}
	if mask != own {
		setAffinity.Call(p, uintptr(mask))
		getAffinity.Call(p, uintptr(unsafe.Pointer(&own)), uintptr(unsafe.Pointer(&system)))
	}
	return own
}

// coreNames describes the cores for the settings window.
func coreNames() (out []map[string]string) {
	for i, c := range cpuCores() {
		var cpus []string
		for m := c.mask; m != 0; m &= m - 1 {
			cpus = append(cpus, fmt.Sprint(bits.TrailingZeros64(m)))
		}
		out = append(out, map[string]string{"id": fmt.Sprintf("0x%X", c.mask), "name": fmt.Sprintf("コア%d（CPU %s）", i+1, strings.Join(cpus, "・"))})
	}
	return out
}

// followAudio looks after the cores next to the main loop, so that pictures
// never wait for it. It reports every change.
func followAudio(o options, w *audioWatch, mask uint64, moved chan<- uint64, ended <-chan struct{}) {
	defer w.close()
	if o.cpus != "auto" {
		return
	}
	tick := time.NewTicker(coreCheck)
	defer tick.Stop()
	for {
		select {
		case <-ended:
			return
		case <-tick.C:
		}
		if m := placeOnCore(o, w); m != mask {
			mask = m
			select {
			case moved <- m:
			case <-ended:
				return
			}
		}
	}
}
