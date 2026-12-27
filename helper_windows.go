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
	// Windows 11 undoes a state change when its handle is closed, so the helper
	// continues even if this program is killed.
	ntCreateStateChange = ntdll.NewProc("NtCreateProcessStateChange")
	ntChangeState       = ntdll.NewProc("NtChangeProcessState")
)

// pauseSlack is a few milliseconds of CPU time. A display program needs more
// than that between two checks.
const pauseSlack = 20_000_000

// suspension keeps a process suspended until it is ended.
type suspension struct {
	process windows.Handle
	change  windows.Handle // 0 on older Windows
}

func suspend(pid uint32) (s suspension, err error) {
	const access = windows.PROCESS_SUSPEND_RESUME | windows.PROCESS_SET_INFORMATION
	if s.process, err = windows.OpenProcess(access, false, pid); err != nil {
		return s, err
	}
	if ntCreateStateChange.Find() == nil && ntChangeState.Find() == nil {
		const allAccess = windows.STANDARD_RIGHTS_REQUIRED | 1
		if r, _, _ := ntCreateStateChange.Call(uintptr(unsafe.Pointer(&s.change)), allAccess, 0, uintptr(s.process), 0); int32(r) >= 0 {
			if r, _, _ = ntChangeState.Call(uintptr(s.change), uintptr(s.process), 0, 0, 0, 0); int32(r) >= 0 {
				return s, nil
			}
			windows.CloseHandle(s.change)
		}
		s.change = 0
	}
	if r, _, _ := ntSuspend.Call(uintptr(s.process)); int32(r) < 0 {
		windows.CloseHandle(s.process)
		return s, windows.NTStatus(r)
	}
	return s, nil
}

func (s suspension) end() {
	if s.change != 0 {
		windows.CloseHandle(s.change)
	} else {
		ntResume.Call(uintptr(s.process))
	}
	windows.CloseHandle(s.process)
}

// helperWatch tells whether a competing display program is running. CPU cycles
// are compared, so a suspended helper counts as inactive.
type helperWatch struct {
	names    []string
	quiet    time.Duration
	cycles   map[uint32]uint64
	lastBusy time.Time
	running  map[uint32]bool // helpers that used CPU since the previous check
	paused   map[uint32]suspension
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
		// Threads that were inside the kernel run on briefly until they stop.
		if _, ok := w.paused[pid]; ok && c-w.cycles[pid] < pauseSlack {
			continue
		}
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
	eachProcess(w.names, func(pid uint32) { out[pid] = processCycles(pid) })
	return out
}

// eachProcess calls f for every process with one of the names.
func eachProcess(names []string, f func(pid uint32)) {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return
	}
	defer windows.CloseHandle(snap)
	var e windows.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	for err = windows.Process32First(snap, &e); err == nil; err = windows.Process32Next(snap, &e) {
		exe := windows.UTF16ToString(e.ExeFile[:])
		for _, n := range names {
			if strings.EqualFold(exe, n) {
				f(e.ProcessID)
			}
		}
	}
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

// pause suspends the helpers that are running and reports whether all of them
// are now paused. Helpers that were already suspended by someone else are left
// alone, also by resume.
func (w *helperWatch) pause() bool {
	all := true
	for pid := range w.running {
		if _, done := w.paused[pid]; done {
			all = false // someone else resumed it, do not fight
			continue
		}
		s, err := suspend(pid)
		if err != nil {
			all = false
			continue
		}
		if w.paused == nil {
			w.paused = map[uint32]suspension{}
		}
		w.paused[pid] = s
		w.cycles[pid] = processCycles(pid)
	}
	for pid, s := range w.paused { // helpers that have ended
		if _, ok := w.cycles[pid]; !ok {
			s.end()
			delete(w.paused, pid)
		}
	}
	all = all && len(w.running) > 0 // idle so far: not known yet
	if all {
		w.lastBusy = time.Time{}
	}
	return all
}

// resume undoes pause.
func (w *helperWatch) resume() {
	if w == nil {
		return
	}
	for pid, s := range w.paused {
		s.end()
		delete(w.paused, pid)
	}
}
