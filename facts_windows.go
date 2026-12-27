package main

import (
	"math"
	"runtime"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	globalMemory    = kernel32.NewProc("GlobalMemoryStatusEx")
	performanceInfo = kernel32.NewProc("K32GetPerformanceInfo")

	nvmlMemory     = nvmlDLL.NewProc("nvmlDeviceGetMemoryInfo")
	nvmlPower      = nvmlDLL.NewProc("nvmlDeviceGetPowerUsage")
	nvmlPowerLimit = nvmlDLL.NewProc("nvmlDeviceGetEnforcedPowerLimit")
	nvmlClock      = nvmlDLL.NewProc("nvmlDeviceGetClockInfo")
	nvmlFan        = nvmlDLL.NewProc("nvmlDeviceGetFanSpeed")
	nvmlFanRPM     = nvmlDLL.NewProc("nvmlDeviceGetFanSpeedRPM") // newer drivers only
)

const (
	gigabyte  = 1 << 30
	slowFacts = 30 * time.Second // disk size and network adapter
)

type coreTimes struct {
	idle, kernel, user, dpc, isr int64
	interrupts, _                uint32
}

// factReader reads only what the template shows.
type factReader struct {
	wanted fact // bit mask
	cores  bool

	slowAt  time.Time
	disk    [3]float64
	drives  [4]float64
	adapter uint32
	in, out uint64
	netAt   time.Time
	coresAt time.Time
	last    []coreTimes
	more    moreFacts
	top     topReader
}

func (r *factReader) wants(list ...fact) bool {
	for _, f := range list {
		if r.wanted&(1<<f) != 0 {
			return true
		}
	}
	return false
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }

func (r *factReader) read(now time.Time, gpu uintptr, nvml bool, out *reading) {
	out.facts = noFacts()
	f := &out.facts
	slow := r.slowAt.IsZero() || now.Sub(r.slowAt) >= slowFacts
	if slow {
		r.slowAt = now
	}
	if r.wants(factRAM, factRAMUsed, factRAMTotal) {
		m := struct {
			size, load    uint32
			total, free   uint64
			_, _, _, _, _ uint64
		}{size: 64}
		if ok, _, _ := globalMemory.Call(uintptr(unsafe.Pointer(&m))); ok != 0 && m.total > 0 {
			f[factRAM] = math.Round(100 * float64(m.total-m.free) / float64(m.total))
			f[factRAMUsed], f[factRAMTotal] = round1(float64(m.total-m.free)/gigabyte), math.Round(float64(m.total)/gigabyte)
		}
	}
	if nvml {
		r.gpuFacts(gpu, f)
		r.moreGPU(gpu, f)
	}
	if r.wants(factDown, factUp, factReceived, factSent, factLinkSpeed) {
		r.network(now, slow, f)
	}
	if r.wants(factDisk, factDiskFree, factDiskTotal) {
		if slow {
			r.disk = [3]float64{-1, -1, -1}
			var free, total, all uint64
			if dir, err := windows.GetWindowsDirectory(); err == nil && len(dir) > 2 &&
				windows.GetDiskFreeSpaceEx(windows.StringToUTF16Ptr(dir[:2]+`\`), &free, &total, &all) == nil && total > 0 {
				r.disk = [3]float64{math.Round(100 * float64(total-free) / float64(total)), math.Round(float64(free) / gigabyte), math.Round(float64(total) / gigabyte)}
			}
		}
		f[factDisk], f[factDiskFree], f[factDiskTotal] = r.disk[0], r.disk[1], r.disk[2]
	}
	if r.wants(factDriveC, factDriveD, factDriveE, factDriveF) {
		if slow {
			for i := range r.drives {
				r.drives[i] = -1
				root := windows.StringToUTF16Ptr(string(rune('C'+i)) + `:\`)
				var free, total, all uint64
				if windows.GetDriveType(root) == windows.DRIVE_FIXED && windows.GetDiskFreeSpaceEx(root, &free, &total, &all) == nil && total > 0 {
					r.drives[i] = math.Round(100 * float64(total-free) / float64(total))
				}
			}
		}
		copy(f[factDriveC:], r.drives[:])
	}
	if r.wants(factUptime) {
		f[factUptime] = math.Floor(windows.DurationSinceBoot().Minutes())
	}
	if r.wants(factProcesses, factThreads) {
		var p struct {
			size                        uint32
			_                           [10]uintptr
			handles, processes, threads uint32
		}
		p.size = uint32(unsafe.Sizeof(p))
		if ok, _, _ := performanceInfo.Call(uintptr(unsafe.Pointer(&p)), uintptr(p.size)); ok != 0 {
			f[factProcesses], f[factThreads] = float64(p.processes), float64(p.threads)
		}
	}
	if r.cores || r.wants(factInterrupts, factKernel) {
		r.coreLoads(now, out)
	}
	r.more.read(r, now, slow, f)
	r.top.read(now, out)
}

func (r *factReader) gpuFacts(gpu uintptr, f *facts) {
	number := func(p *windows.LazyProc, args ...uintptr) float64 {
		var v uint32
		if p.Find() != nil {
			return -1
		}
		if rc, _, _ := p.Call(append(append([]uintptr{gpu}, args...), uintptr(unsafe.Pointer(&v)))...); rc != 0 {
			return -1
		}
		return float64(v)
	}
	if r.wants(factVRAM, factVRAMUsed, factVRAMTotal) && nvmlMemory.Find() == nil {
		var m struct{ total, free, used uint64 }
		if rc, _, _ := nvmlMemory.Call(gpu, uintptr(unsafe.Pointer(&m))); rc == 0 && m.total > 0 {
			f[factVRAM] = math.Round(100 * float64(m.used) / float64(m.total))
			f[factVRAMUsed], f[factVRAMTotal] = round1(float64(m.used)/gigabyte), math.Round(float64(m.total)/gigabyte)
		}
	}
	if r.wants(factPower) {
		if v := number(nvmlPower); v >= 0 {
			f[factPower] = math.Round(v / 1000)
		}
	}
	if r.wants(factPowerLimit) {
		if v := number(nvmlPowerLimit); v >= 0 {
			f[factPowerLimit] = math.Round(v / 1000)
		}
	}
	if r.wants(factClock) {
		f[factClock] = number(nvmlClock, 0)
	}
	if r.wants(factFan) {
		f[factFan] = number(nvmlFan)
	}
	if r.wants(factFanRPM) && nvmlFanRPM.Find() == nil {
		m := struct{ version, fan, speed uint32 }{version: 12 | 1<<24}
		if rc, _, _ := nvmlFanRPM.Call(gpu, uintptr(unsafe.Pointer(&m))); rc == 0 {
			f[factFanRPM] = float64(m.speed / 10 * 10)
		}
	}
}

// network measures the adapter that leads to the internet. Asking for the route
// sends nothing.
func (r *factReader) network(now time.Time, slow bool, f *facts) {
	if slow {
		var n uint32
		if windows.GetBestInterfaceEx(&windows.SockaddrInet4{Addr: [4]byte{1, 1, 1, 1}}, &n) != nil {
			n = 0
		}
		if n != r.adapter {
			r.adapter, r.netAt = n, time.Time{}
		}
	}
	if r.adapter == 0 {
		return
	}
	row := windows.MibIfRow2{InterfaceIndex: r.adapter}
	if windows.GetIfEntry2Ex(windows.MibIfEntryNormal, &row) != nil {
		return
	}
	f[factReceived], f[factSent], f[factLinkSpeed] = float64(row.InOctets), float64(row.OutOctets), float64(row.ReceiveLinkSpeed)
	if s := now.Sub(r.netAt).Seconds(); !r.netAt.IsZero() && s > 0 && row.InOctets >= r.in && row.OutOctets >= r.out {
		f[factDown], f[factUp] = math.Round(float64(row.InOctets-r.in)/s), math.Round(float64(row.OutOctets-r.out)/s)
	}
	r.in, r.out, r.netAt = row.InOctets, row.OutOctets, now
}

func (r *factReader) coreLoads(now time.Time, out *reading) {
	n := min(runtime.NumCPU(), maxCores)
	next := make([]coreTimes, n)
	size := uint32(n) * uint32(unsafe.Sizeof(coreTimes{}))
	if windows.NtQuerySystemInformation(windows.SystemProcessorPerformanceInformation, unsafe.Pointer(&next[0]), size, &size) != nil {
		return
	}
	if r.last != nil {
		out.threads = n
		var all, quiet int64
		var interrupts uint32
		for i := range n {
			a, b := r.last[i], next[i]
			all += b.kernel + b.user - a.kernel - a.user
			quiet += b.dpc + b.isr - a.dpc - a.isr
			interrupts += b.interrupts - a.interrupts
		}
		if all > 0 {
			out.facts[factKernel] = round1(100 * float64(quiet) / float64(all))
		}
		if s := now.Sub(r.coresAt).Seconds(); s > 0 {
			out.facts[factInterrupts] = math.Round(float64(interrupts) / s)
		}
		for i := range n {
			a, b := r.last[i], next[i]
			if all := b.kernel + b.user - a.kernel - a.user; all > 0 { // kernel includes idle
				out.cores[i] = uint8(min(max(100-100*(b.idle-a.idle)/all, 0), 100) / 4 * 4)
			}
		}
	}
	r.last, r.coresAt = next, now
}
