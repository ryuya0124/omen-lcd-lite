package main

import (
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	helperExe  = "OMENLCDDisplayHelper.exe"
	helperBusy = 30 * time.Millisecond
)

// helperWatch detects whether HP's helper is consuming CPU. A suspended helper
// does not, so it can stay suspended while this tool owns the display.
type helperWatch struct{ cpu map[uint32]time.Duration }

func newHelperWatch() *helperWatch { return &helperWatch{cpu: helperCPU()} }

func (w *helperWatch) active() bool {
	now := helperCPU()
	defer func() { w.cpu = now }()
	return helperMoved(w.cpu, now)
}

func helperMoved(before, now map[uint32]time.Duration) bool {
	for pid, t := range now {
		if old, ok := before[pid]; !ok || t-old >= helperBusy {
			return true
		}
	}
	return false
}

func helperCPU() map[uint32]time.Duration {
	out := map[uint32]time.Duration{}
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return out
	}
	defer windows.CloseHandle(snap)
	var e windows.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	for err = windows.Process32First(snap, &e); err == nil; err = windows.Process32Next(snap, &e) {
		if !strings.EqualFold(windows.UTF16ToString(e.ExeFile[:]), helperExe) {
			continue
		}
		h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, e.ProcessID)
		if err != nil {
			continue
		}
		var created, exited, kernel, user windows.Filetime
		if windows.GetProcessTimes(h, &created, &exited, &kernel, &user) == nil {
			// These two are durations in 100 ns units, not dates.
			ticks := func(f windows.Filetime) int64 { return int64(f.HighDateTime)<<32 | int64(f.LowDateTime) }
			out[e.ProcessID] = time.Duration((ticks(kernel) + ticks(user)) * 100)
		}
		windows.CloseHandle(h)
	}
	return out
}
