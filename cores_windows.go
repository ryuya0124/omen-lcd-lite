package main

import (
	"fmt"
	"math/bits"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var getIdealProcessor = kernel32.NewProc("GetThreadIdealProcessorEx")

// coreCheck is how often the cores of the audio programs are looked up again.
const coreCheck = time.Minute

// realtime is the lowest priority of the realtime class. Audio threads get it
// from Windows (MMCSS).
const realtime = 16

// audioCPUs returns the processors that the realtime threads of the programs
// prefer. It only reads; threads that may not be read are left out.
func audioCPUs(names []string) (mask uint64) {
	pids := map[uint32]bool{}
	eachProcess(names, func(pid uint32) { pids[pid] = true })
	if len(pids) == 0 {
		return 0
	}
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPTHREAD, 0)
	if err != nil {
		return 0
	}
	defer windows.CloseHandle(snap)
	e := windows.ThreadEntry32{}
	e.Size = uint32(unsafe.Sizeof(e))
	for err = windows.Thread32First(snap, &e); err == nil; err = windows.Thread32Next(snap, &e) {
		if !pids[e.OwnerProcessID] || e.BasePri < realtime {
			continue
		}
		h, err := windows.OpenThread(windows.THREAD_QUERY_LIMITED_INFORMATION, false, e.ThreadID)
		if err != nil {
			continue
		}
		var p struct {
			group     uint16
			number, _ uint8
		}
		if ok, _, _ := getIdealProcessor.Call(uintptr(h), uintptr(unsafe.Pointer(&p))); ok != 0 && p.group == 0 && p.number < 64 {
			mask |= 1 << p.number
		}
		windows.CloseHandle(h)
	}
	return mask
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
func placeOnCore(o options) uint64 {
	mask, _ := parseCPUs(o.cpus)
	if o.cpus == "auto" {
		mask = pickCore(cpuCores(), audioCPUs(strings.Split(o.audioPrograms, ",")))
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
