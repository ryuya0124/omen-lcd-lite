package main

import (
	"bytes"
	"encoding/binary"
	"math"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	kernel32        = windows.NewLazySystemDLL("kernel32.dll")
	openFileMapping = kernel32.NewProc("OpenFileMappingW")
)

// sensors holds one sample. NaN means that no value is available.
type sensors struct{ cpuTemp, cpuLoad, gpuTemp, gpuLoad float64 }

func noSensors() sensors {
	n := math.NaN()
	return sensors{n, n, n, n}
}

// readSensors reads the shared memory published by MSI Afterburner.
func readSensors(gpu string) sensors {
	name := windows.StringToUTF16Ptr("MAHMSharedMemory")
	h, _, _ := openFileMapping.Call(windows.FILE_MAP_READ, 0, uintptr(unsafe.Pointer(name)))
	if h == 0 {
		return noSensors()
	}
	defer windows.CloseHandle(windows.Handle(h))
	addr, err := windows.MapViewOfFile(windows.Handle(h), windows.FILE_MAP_READ, 0, 0, 0)
	if err != nil {
		return noSensors()
	}
	defer windows.UnmapViewOfFile(addr)
	var info windows.MemoryBasicInformation
	if windows.VirtualQuery(addr, &info, unsafe.Sizeof(info)) != nil || info.RegionSize > 16<<20 {
		return noSensors()
	}
	buf := make([]byte, info.RegionSize)
	var n uintptr
	if windows.ReadProcessMemory(windows.CurrentProcess(), addr, &buf[0], uintptr(len(buf)), &n) != nil {
		return noSensors()
	}
	return parseSensors(buf[:n], gpu, time.Now())
}

func parseSensors(b []byte, gpu string, now time.Time) sensors {
	const (
		signature = 0x4D41484D // "MAHM"
		nameSize  = 260
		dataAt    = 5 * nameSize
	)
	s := noSensors()
	le := binary.LittleEndian
	if len(b) < 32 || le.Uint32(b) != signature {
		return s
	}
	header, count, size := uint64(le.Uint32(b[8:])), uint64(le.Uint32(b[12:])), uint64(le.Uint32(b[16:]))
	if size < dataAt+4 || count > 1024 || header+count*size > uint64(len(b)) {
		return s
	}
	if now.Sub(time.Unix(int64(le.Uint32(b[20:])), 0)) > 30*time.Second {
		return s // Afterburner stopped updating.
	}
	for i := uint64(0); i < count; i++ {
		e := b[header+i*size:]
		name, _, _ := bytes.Cut(e[:nameSize], []byte{0})
		v := float64(math.Float32frombits(le.Uint32(e[dataAt:])))
		if !(v >= 0 && v <= 200) {
			continue
		}
		switch string(name) {
		case "CPU temperature":
			s.cpuTemp = v
		case "CPU usage":
			s.cpuLoad = v
		case gpu + " temperature":
			s.gpuTemp = v
		case gpu + " usage":
			s.gpuLoad = v
		}
	}
	return s
}
