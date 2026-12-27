package main

import (
	"encoding/binary"
	"fmt"
	"math/bits"
	"runtime"
	"runtime/debug"
	"strconv"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	setAffinity    = kernel32.NewProc("SetProcessAffinityMask")
	getAffinity    = kernel32.NewProc("GetProcessAffinityMask")
	setProcessInfo = kernel32.NewProc("SetProcessInformation")
	getCores       = kernel32.NewProc("GetLogicalProcessorInformationEx")
)

type cpuCore struct {
	mask       uint64
	efficiency byte
}

// quietCore picks the last core of the lowest performance class. Windows puts
// most interrupts and DPCs on the first cores.
func quietCore(cores []cpuCore) uint64 {
	var best cpuCore
	for _, c := range cores {
		if best.mask == 0 || c.efficiency < best.efficiency ||
			(c.efficiency == best.efficiency && bits.Len64(c.mask) > bits.Len64(best.mask)) {
			best = c
		}
	}
	return best.mask
}

func cpuCores() (out []cpuCore) {
	const relationCore = 0
	var n uint32
	getCores.Call(relationCore, 0, uintptr(unsafe.Pointer(&n)))
	if n == 0 {
		return nil
	}
	b := make([]byte, n)
	if ok, _, _ := getCores.Call(relationCore, uintptr(unsafe.Pointer(&b[0])), uintptr(unsafe.Pointer(&n))); ok == 0 {
		return nil
	}
	// Relationship u32, Size u32, Flags u8, EfficiencyClass u8, 20 reserved,
	// GroupCount u16, then GROUP_AFFINITY {Mask u64, Group u16, ...}.
	for len(b) >= 48 {
		size := binary.LittleEndian.Uint32(b[4:])
		if size < 48 || int(size) > len(b) {
			break
		}
		if binary.LittleEndian.Uint16(b[40:]) == 0 {
			out = append(out, cpuCore{binary.LittleEndian.Uint64(b[32:]), b[9]})
		}
		b = b[size:]
	}
	return out
}

func parseCPUs(s string) (uint64, error) {
	switch s {
	case "auto", "all":
		return 0, nil
	}
	m, err := strconv.ParseUint(s, 0, 64)
	if err != nil || m == 0 {
		return 0, fmt.Errorf("cpus must be auto, all or a mask such as 0xC000")
	}
	return m, nil
}

// stayOutOfTheWay makes this process yield to games and audio.
func stayOutOfTheWay(cpus string) uint64 {
	runtime.GOMAXPROCS(2)
	debug.SetMemoryLimit(24 << 20)
	p := uintptr(windows.CurrentProcess())
	_ = windows.SetPriorityClass(windows.CurrentProcess(), windows.IDLE_PRIORITY_CLASS)
	eco := struct{ version, control, state uint32 }{1, 1, 1} // EcoQoS
	setProcessInfo.Call(p, 4, uintptr(unsafe.Pointer(&eco)), unsafe.Sizeof(eco))
	mask, _ := parseCPUs(cpus)
	if cpus == "auto" {
		mask = quietCore(cpuCores())
	}
	var own, system uint64
	getAffinity.Call(p, uintptr(unsafe.Pointer(&own)), uintptr(unsafe.Pointer(&system)))
	if mask &= system; mask != 0 {
		setAffinity.Call(p, uintptr(mask))
	}
	getAffinity.Call(p, uintptr(unsafe.Pointer(&own)), uintptr(unsafe.Pointer(&system)))
	return own
}
