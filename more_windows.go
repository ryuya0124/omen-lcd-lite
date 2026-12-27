package main

import (
	"math"
	"slices"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Further values for the monitoring panels. Each read takes microseconds,
// except for the list of programs. The PCI Express traffic is left out, because
// the driver measures it for 20 ms.

var (
	nvmlPState    = nvmlDLL.NewProc("nvmlDeviceGetPerformanceState")
	nvmlLinkGen   = nvmlDLL.NewProc("nvmlDeviceGetCurrPcieLinkGeneration")
	nvmlLinkWidth = nvmlDLL.NewProc("nvmlDeviceGetCurrPcieLinkWidth")
	nvmlEncoder   = nvmlDLL.NewProc("nvmlDeviceGetEncoderUtilization")
	nvmlDecoder   = nvmlDLL.NewProc("nvmlDeviceGetDecoderUtilization")
	nvmlThrottle  = nvmlDLL.NewProc("nvmlDeviceGetCurrentClocksThrottleReasons")

	pdh          = windows.NewLazySystemDLL("pdh.dll")
	pdhOpen      = pdh.NewProc("PdhOpenQueryW")
	pdhAdd       = pdh.NewProc("PdhAddEnglishCounterW")
	pdhCollect   = pdh.NewProc("PdhCollectQueryData")
	pdhValue     = pdh.NewProc("PdhGetFormattedCounterValue")
	pdhClose     = pdh.NewProc("PdhCloseQuery")
	powerInfo    = windows.NewLazySystemDLL("powrprof.dll").NewProc("CallNtPowerInformation")
	powerCPUInfo = 11
)

func (r *factReader) moreGPU(gpu uintptr, f *facts) {
	one := func(k fact, p *windows.LazyProc, args ...uintptr) {
		var v, period uint32
		if !r.wants(k) || p.Find() != nil {
			return
		}
		args = append(append([]uintptr{gpu}, args...), uintptr(unsafe.Pointer(&v)))
		if k == factEncoder || k == factDecoder {
			args = append(args, uintptr(unsafe.Pointer(&period)))
		}
		if rc, _, _ := p.Call(args...); rc == 0 {
			f[k] = float64(v)
		}
	}
	one(factMemClock, nvmlClock, 2)
	one(factVideoClock, nvmlClock, 3)
	one(factPState, nvmlPState)
	one(factLinkGen, nvmlLinkGen)
	one(factLinkWidth, nvmlLinkWidth)
	one(factEncoder, nvmlEncoder)
	one(factDecoder, nvmlDecoder)
	if r.wants(factMemLoad) {
		var u struct{ gpu, memory uint32 }
		if rc, _, _ := nvmlUtilization.Call(gpu, uintptr(unsafe.Pointer(&u))); rc == 0 {
			f[factMemLoad] = float64(u.memory)
		}
	}
	if r.wants(factThrottle) && nvmlThrottle.Find() == nil {
		var bits uint64
		if rc, _, _ := nvmlThrottle.Call(gpu, uintptr(unsafe.Pointer(&bits))); rc == 0 {
			f[factThrottle] = float64(bits)
		}
	}
}

type diskCounters struct {
	read, written, readTime, writeTime, idle int64
	reads, writes, queue, _                  uint32
	at                                       int64
	_                                        [24]byte
}

type moreFacts struct {
	drive      windows.Handle
	tried      bool
	disk       diskCounters
	temp       float64
	switches   [2]uint32
	switchesAt time.Time
	query, cpu uintptr
	base       float64
}

func (m *moreFacts) read(r *factReader, now time.Time, slow bool, f *facts) {
	if r.wants(factRead, factWrite, factIOPS, factBusy, factQueue, factDiskTemp) {
		m.readDrive(r, slow, f)
	}
	if r.wants(factSwitches, factCalls) {
		var b [128]uint32 // SYSTEM_PERFORMANCE_INFORMATION
		if n := uint32(0); windows.NtQuerySystemInformation(windows.SystemPerformanceInformation, unsafe.Pointer(&b), uint32(len(b)*4), &n) == nil && n >= 312 {
			next := [2]uint32{b[74], b[77]}
			if s := now.Sub(m.switchesAt).Seconds(); !m.switchesAt.IsZero() && s > 0 {
				f[factSwitches], f[factCalls] = math.Round(float64(next[0]-m.switches[0])/s), math.Round(float64(next[1]-m.switches[1])/s)
			}
			m.switches, m.switchesAt = next, now
		}
	}
	if r.wants(factCommit, factCommitLimit, factCached, factHandles) {
		var p struct {
			size                                          uint32
			total, limit, peak, all, free, cache, _, _, _ uintptr
			page                                          uintptr
			handles, processes, threads                   uint32
		}
		p.size = uint32(unsafe.Sizeof(p))
		if ok, _, _ := performanceInfo.Call(uintptr(unsafe.Pointer(&p)), uintptr(p.size)); ok != 0 {
			g := func(pages uintptr) float64 { return round1(float64(pages) * float64(p.page) / gigabyte) }
			f[factCommit], f[factCommitLimit], f[factCached], f[factHandles] = g(p.total), g(p.limit), g(p.cache), float64(p.handles)
		}
	}
	if r.wants(factCPUClock) {
		f[factCPUClock] = m.clock()
	}
}

// clock is the average speed of the cores; the counter is relative to the
// nominal speed.
func (m *moreFacts) clock() float64 {
	if m.base == 0 {
		m.base = -1
		var info [maxCores][6]uint32
		if rc, _, _ := powerInfo.Call(uintptr(powerCPUInfo), 0, 0, uintptr(unsafe.Pointer(&info)), unsafe.Sizeof(info)); rc == 0 && info[0][1] > 0 {
			name, _ := windows.UTF16PtrFromString(`\Processor Information(_Total)\% Processor Performance`)
			if rc, _, _ := pdhOpen.Call(0, 0, uintptr(unsafe.Pointer(&m.query))); rc == 0 {
				if rc, _, _ = pdhAdd.Call(m.query, uintptr(unsafe.Pointer(name)), 0, uintptr(unsafe.Pointer(&m.cpu))); rc == 0 {
					m.base = float64(info[0][1])
				}
			}
		}
	}
	if m.base < 0 {
		return -1
	}
	const asDouble = 0x200
	var v struct {
		status uint32
		value  float64
	}
	pdhCollect.Call(m.query)
	if rc, _, _ := pdhValue.Call(m.cpu, asDouble, 0, uintptr(unsafe.Pointer(&v))); rc != 0 || v.value <= 0 {
		return -1
	}
	return math.Round(m.base*v.value/1000) * 10
}

// readDrive asks the drive with Windows for its counters. Opening it without
// access rights needs no administrator.
func (m *moreFacts) readDrive(r *factReader, slow bool, f *facts) {
	control := func(h windows.Handle, code uint32, in, out unsafe.Pointer, inSize, outSize uintptr) bool {
		var n uint32
		return windows.DeviceIoControl(h, code, (*byte)(in), uint32(inSize), (*byte)(out), uint32(outSize), &n, nil) == nil
	}
	open := func(path string) windows.Handle {
		h, err := windows.CreateFile(windows.StringToUTF16Ptr(path), 0, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, 0, 0)
		if err != nil {
			return 0
		}
		return h
	}
	const deviceNumber, performance, queryProperty = 0x2D1080, 0x70020, 0x2D1400
	if !m.tried {
		m.tried, m.temp = true, -1
		if dir, err := windows.GetWindowsDirectory(); err == nil && len(dir) > 2 {
			if volume := open(`\\.\` + dir[:2]); volume != 0 {
				var n [3]uint32
				if control(volume, deviceNumber, nil, unsafe.Pointer(&n), 0, unsafe.Sizeof(n)) {
					m.drive = open(`\\.\PhysicalDrive` + number(float64(n[1]), ""))
				}
				windows.CloseHandle(volume)
			}
		}
	}
	if m.drive == 0 {
		return
	}
	var d diskCounters
	if control(m.drive, performance, nil, unsafe.Pointer(&d), 0, unsafe.Sizeof(d)) {
		if t := float64(d.at - m.disk.at); m.disk.at > 0 && t > 0 {
			s := t / 1e7
			f[factRead], f[factWrite] = math.Round(float64(d.read-m.disk.read)/s), math.Round(float64(d.written-m.disk.written)/s)
			f[factIOPS] = math.Round(float64(d.reads-m.disk.reads+d.writes-m.disk.writes) / s)
			f[factBusy] = math.Round(100 * min(max(1-float64(d.idle-m.disk.idle)/t, 0), 1))
			f[factQueue] = float64(d.queue)
		}
		m.disk = d
	}
	if slow && r.wants(factDiskTemp) {
		const deviceTemperature = 52
		in := [3]uint32{deviceTemperature}
		var out [64]int16
		m.temp = -1
		if control(m.drive, queryProperty, unsafe.Pointer(&in), unsafe.Pointer(&out), unsafe.Sizeof(in), unsafe.Sizeof(out)) && out[6] > 0 && out[13] > 0 && out[13] < 120 {
			m.temp = float64(out[13])
		}
	}
	f[factDiskTemp] = m.temp
}

func (r *factReader) close() {
	if r.more.drive != 0 {
		windows.CloseHandle(r.more.drive)
	}
	if r.more.query != 0 {
		pdhClose.Call(r.more.query)
	}
}

// topEvery is how often the programs are compared; it takes about 2 ms.
const topEvery = 2 * time.Second

type topReader struct {
	wanted bool
	at     time.Time
	times  map[uintptr]int64
	top    [topCount]process
	buffer []uint64
}

func (r *topReader) read(now time.Time, out *reading) {
	if !r.wanted {
		return
	}
	defer func() { out.top = r.top }()
	s := now.Sub(r.at).Seconds()
	if s < topEvery.Seconds()-0.1 && (len(r.times) == 0 || r.top[0].name != "" || s < 0.2) {
		return
	}
	times := make(map[uintptr]int64, len(r.times)+16)
	var all []process
	r.buffer = eachProcessInfo(r.buffer, func(p *windows.SYSTEM_PROCESS_INFORMATION) {
		if p.UniqueProcessID == 0 {
			return // idle
		}
		used := p.UserTime + p.KernelTime
		times[p.UniqueProcessID] = used
		if before, ok := r.times[p.UniqueProcessID]; ok && used > before {
			all = append(all, process{p.ImageName.String(), float64(used-before) / 1e5 / s, float64(p.PrivatePageCount) / gigabyte})
		}
	})
	if r.times != nil {
		// Programs with many processes count as one.
		byName := map[string]int{}
		n := 0
		for _, p := range all {
			if i, ok := byName[p.name]; ok {
				all[i].cpu += p.cpu
				all[i].memory += p.memory
				continue
			}
			byName[p.name] = n
			all[n] = p
			n++
		}
		all = all[:n]
		slices.SortFunc(all, func(a, b process) int {
			if a.cpu != b.cpu {
				if a.cpu > b.cpu {
					return -1
				}
				return 1
			}
			return strings.Compare(a.name, b.name)
		})
		r.top = [topCount]process{}
		for i := range min(topCount, len(all)) {
			all[i].cpu, all[i].memory = math.Round(all[i].cpu), round1(all[i].memory)
			r.top[i] = all[i]
		}
	}
	r.times, r.at = times, now
}

// eachProcessInfo visits all processes with a single system call. It returns
// the buffer for the next time.
func eachProcessInfo(b []uint64, f func(*windows.SYSTEM_PROCESS_INFORMATION)) []uint64 {
	size := uint32(max(len(b)*8, 1<<20))
	for range 5 {
		if len(b)*8 < int(size) {
			b = make([]uint64, size/8+1)
		}
		err := windows.NtQuerySystemInformation(windows.SystemProcessInformation, unsafe.Pointer(&b[0]), uint32(len(b)*8), &size)
		if err == windows.STATUS_INFO_LENGTH_MISMATCH {
			size += 1 << 17 // new threads may appear meanwhile
			continue
		}
		if err != nil {
			return b
		}
		for at := unsafe.Pointer(&b[0]); ; {
			p := (*windows.SYSTEM_PROCESS_INFORMATION)(at)
			f(p)
			if p.NextEntryOffset == 0 {
				return b
			}
			at = unsafe.Add(at, p.NextEntryOffset)
		}
	}
	return b
}
