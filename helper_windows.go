package main

import (
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	queryCycles = kernel32.NewProc("QueryProcessCycleTime")
	ntdll       = windows.NewLazySystemDLL("ntdll.dll")
	ntSuspend   = ntdll.NewProc("NtSuspendProcess")
	ntResume    = ntdll.NewProc("NtResumeProcess")
)

// helperWatch tells whether a competing display program is running. CPU cycles
// are compared, so a suspended helper counts as inactive.
type helperWatch struct {
	names    []string
	quiet    time.Duration
	cycles   map[uint32]uint64
	lastBusy time.Time
	running  map[uint32]bool // helpers that used CPU since the previous check
	paused   map[uint32]windows.Handle
}

func newHelperWatch(names []string, quiet time.Duration, now time.Time) *helperWatch {
	w := &helperWatch{names: names, quiet: quiet}
	w.observe(w.sample(), now)
	return w
}

// active is true until every helper has been idle for the quiet period.
func (w *helperWatch) active(now time.Time) bool { return w.observe(w.sample(), now) }

func (w *helperWatch) observe(cycles map[uint32]uint64, now time.Time) bool {
	w.running = map[uint32]bool{}
	for pid, c := range cycles {
		if old, ok := w.cycles[pid]; !ok || c == 0 || c != old {
			w.lastBusy = now
			w.running[pid] = true
		}
	}
	w.cycles = cycles
	return len(cycles) > 0 && now.Sub(w.lastBusy) < w.quiet
}

func (w *helperWatch) sample() map[uint32]uint64 {
	out := map[uint32]uint64{}
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return out
	}
	defer windows.CloseHandle(snap)
	var e windows.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	for err = windows.Process32First(snap, &e); err == nil; err = windows.Process32Next(snap, &e) {
		exe := windows.UTF16ToString(e.ExeFile[:])
		for _, n := range w.names {
			if strings.EqualFold(exe, n) {
				out[e.ProcessID] = processCycles(e.ProcessID)
			}
		}
	}
	return out
}

// processCycles returns 0 when the process cannot be inspected, which observe
// treats as busy.
func processCycles(pid uint32) (c uint64) {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return 0
	}
	defer windows.CloseHandle(h)
	if r, _, _ := queryCycles.Call(uintptr(h), uintptr(unsafe.Pointer(&c))); r == 0 {
		return 0
	}
	return c
}

// pause suspends the helpers that are running. Helpers that were already
// suspended by someone else are left alone, also by resume.
func (w *helperWatch) pause() {
	for pid := range w.running {
		if _, done := w.paused[pid]; done {
			continue
		}
		const suspendResume = 0x0800
		h, err := windows.OpenProcess(suspendResume, false, pid)
		if err != nil {
			continue
		}
		if r, _, _ := ntSuspend.Call(uintptr(h)); int32(r) < 0 {
			windows.CloseHandle(h)
			continue
		}
		if w.paused == nil {
			w.paused = map[uint32]windows.Handle{}
		}
		w.paused[pid] = h
	}
}

// resume undoes pause.
func (w *helperWatch) resume() {
	if w == nil {
		return
	}
	for pid, h := range w.paused {
		ntResume.Call(uintptr(h))
		windows.CloseHandle(h)
		delete(w.paused, pid)
	}
}
