package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"regexp"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	openFileMapping = kernel32.NewProc("OpenFileMappingW")
	integratedGPU   = regexp.MustCompile(`(?i)Radeon(\(TM\))?( RX)? (Vega \d+ )?Graphics$|UHD|Iris|HD Graphics|Intel.*\bGraphics$`)
)

const (
	mahmSignature = 0x4D41484D
	mahmString    = 260
	mahmValue     = 5 * mahmString
	mahmMaxAge    = 30 * time.Second
)

// mahm reads the shared memory published by MSI Afterburner. The mapping and
// the positions of the four values are kept between samples.
type mahm struct {
	gpu    string // "auto" or a prefix such as GPU2
	picked string
	addr   uintptr
	size   int
	layout [5]uint32
	at     [4]int
	buf    []byte
}

func (m *mahm) close() {
	if m.addr != 0 {
		_ = windows.UnmapViewOfFile(m.addr)
	}
	m.addr, m.layout = 0, [5]uint32{}
}

func (m *mahm) copyAt(off, n int) []byte {
	if off < 0 || off+n > m.size {
		return nil
	}
	if cap(m.buf) < n {
		m.buf = make([]byte, n)
	}
	b := m.buf[:n]
	var got uintptr
	if windows.ReadProcessMemory(windows.CurrentProcess(), m.addr+uintptr(off), &b[0], uintptr(n), &got) != nil {
		return nil
	}
	return b[:got]
}

func (m *mahm) open() error {
	h, _, err := openFileMapping.Call(windows.FILE_MAP_READ, 0, uintptr(unsafe.Pointer(windows.StringToUTF16Ptr("MAHMSharedMemory"))))
	if h == 0 {
		return err
	}
	defer windows.CloseHandle(windows.Handle(h))
	if m.addr, err = windows.MapViewOfFile(windows.Handle(h), windows.FILE_MAP_READ, 0, 0, 0); err != nil {
		return err
	}
	var info windows.MemoryBasicInformation
	if err = windows.VirtualQuery(m.addr, &info, unsafe.Sizeof(info)); err != nil || info.RegionSize > 16<<20 {
		m.close()
		return errors.New("unexpected shared memory")
	}
	m.size = int(info.RegionSize)
	return nil
}

func (m *mahm) read(now time.Time) sensors {
	if m.addr == 0 && m.open() != nil {
		return noSensors()
	}
	le := binary.LittleEndian
	h := m.copyAt(0, 32)
	if len(h) < 32 || le.Uint32(h) != mahmSignature || now.Sub(time.Unix(int64(le.Uint32(h[20:])), 0)) > mahmMaxAge {
		m.close() // Afterburner stopped; look for a new mapping next time.
		return noSensors()
	}
	layout := [5]uint32{le.Uint32(h[8:]), le.Uint32(h[12:]), le.Uint32(h[16:]), le.Uint32(h[24:]), le.Uint32(h[28:])}
	if layout != m.layout {
		at, gpu, err := locate(m.copyAt(0, m.size), m.gpu)
		if err != nil {
			m.close()
			return noSensors()
		}
		m.layout, m.at, m.picked = layout, at, gpu
	}
	var v [4]float64
	for i, off := range m.at {
		v[i] = math.NaN()
		if off == 0 {
			continue
		}
		if b := m.copyAt(off, 4); len(b) == 4 {
			if x := float64(math.Float32frombits(le.Uint32(b))); x >= 0 && x <= 200 {
				v[i] = x
			}
		}
	}
	return sensors{v[0], v[1], v[2], v[3]}
}

// locate finds the offsets of CPU/GPU temperature and usage.
func locate(b []byte, gpu string) (at [4]int, picked string, err error) {
	le := binary.LittleEndian
	bad := errors.New("unsupported shared memory layout")
	if len(b) < 32 || le.Uint32(b) != mahmSignature {
		return at, "", bad
	}
	head, count, size := int(le.Uint32(b[8:])), int(le.Uint32(b[12:])), int(le.Uint32(b[16:]))
	gpus, gpuSize := int(le.Uint32(b[24:])), int(le.Uint32(b[28:]))
	if size < mahmValue+4 || count > 1024 || size > 1<<16 || head+count*size > len(b) {
		return at, "", bad
	}
	str := func(off int) string {
		s, _, _ := bytes.Cut(b[off:off+mahmString], []byte{0})
		return string(s)
	}
	names := make(map[string]int, count)
	for i := range count {
		off := head + i*size
		if _, dup := names[str(off)]; !dup {
			names[str(off)] = off + mahmValue
		}
	}
	if picked = gpu; gpu == "auto" {
		picked = "GPU1"
		base := head + count*size
		if gpus <= 16 && gpuSize >= 3*mahmString && gpuSize < 1<<16 && base+gpus*gpuSize <= len(b) {
			for i := range gpus { // the first GPU that is not integrated
				if n := str(base + i*gpuSize + 2*mahmString); n != "" && !integratedGPU.MatchString(n) {
					picked = fmt.Sprintf("GPU%d", i+1)
					break
				}
			}
		}
		if names[picked+" temperature"] == 0 && names[picked+" usage"] == 0 {
			picked = "GPU" // systems with one GPU have no number
		}
	}
	for i, n := range []string{"CPU temperature", "CPU usage", picked + " temperature", picked + " usage"} {
		at[i] = names[n]
	}
	return at, picked, nil
}
