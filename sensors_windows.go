package main

import (
	"math"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	kernel32       = windows.NewLazySystemDLL("kernel32.dll")
	getSystemTimes = kernel32.NewProc("GetSystemTimes")

	nvmlDLL         = windows.NewLazySystemDLL("nvml.dll")
	nvmlInit        = nvmlDLL.NewProc("nvmlInit_v2")
	nvmlShutdown    = nvmlDLL.NewProc("nvmlShutdown")
	nvmlHandle      = nvmlDLL.NewProc("nvmlDeviceGetHandleByIndex_v2")
	nvmlTemperature = nvmlDLL.NewProc("nvmlDeviceGetTemperature")
	nvmlUtilization = nvmlDLL.NewProc("nvmlDeviceGetUtilizationRates")
)

// sensorReader needs only Windows and the GPU driver. MSI Afterburner is used,
// if it happens to run, for values that are still missing.
type sensorReader struct {
	idle, total uint64
	nvml        bool
	gpu         uintptr
	extra       *mahm
	feed        *tempFeed
	facts       factReader
}

func newSensorReader(o options, afterburner bool) *sensorReader {
	r := &sensorReader{}
	if t := findTemplate(o.template); t != nil {
		r.facts.wanted, r.facts.cores = t.facts, t.is(usesCores)
		r.facts.top.wanted = t.is(usesTop)
	}
	r.cpuLoad() // the first call only sets the baseline
	if nvmlInit.Find() == nil {
		if rc, _, _ := nvmlInit.Call(); rc == 0 {
			rc, _, _ = nvmlHandle.Call(0, uintptr(unsafe.Pointer(&r.gpu)))
			r.nvml = rc == 0
		}
	}
	if afterburner {
		r.extra = &mahm{gpu: o.gpu}
	}
	if o.cpuTempURL != "" {
		r.feed = newTempFeed(o.cpuTempURL, o.cpuTempKey)
	}
	return r
}

func (r *sensorReader) close() {
	r.facts.close()
	if r.feed != nil {
		r.feed.close()
	}
	if r.nvml {
		nvmlShutdown.Call()
	}
	if r.extra != nil {
		r.extra.close()
	}
}

func (r *sensorReader) read(now time.Time) sensors {
	s := noSensors()
	s.cpuLoad = r.cpuLoad()
	if r.nvml {
		var t uint32
		if rc, _, _ := nvmlTemperature.Call(r.gpu, 0, uintptr(unsafe.Pointer(&t))); rc == 0 {
			s.gpuTemp = float64(t)
		}
		var u struct{ gpu, memory uint32 }
		if rc, _, _ := nvmlUtilization.Call(r.gpu, uintptr(unsafe.Pointer(&u))); rc == 0 {
			s.gpuLoad = float64(u.gpu)
		}
	}
	if r.feed != nil {
		s.cpuTemp = r.feed.read(now)
	}
	if r.extra != nil {
		s = s.or(r.extra.read(now))
	}
	return s
}

// cpuLoad returns the average load since the previous call.
func (r *sensorReader) cpuLoad() float64 {
	var idle, kernel, user uint64 // FILETIME; kernel includes idle
	if ok, _, _ := getSystemTimes.Call(uintptr(unsafe.Pointer(&idle)), uintptr(unsafe.Pointer(&kernel)), uintptr(unsafe.Pointer(&user))); ok == 0 {
		return math.NaN()
	}
	total := kernel + user
	di, dt := idle-r.idle, total-r.total
	first := r.total == 0
	r.idle, r.total = idle, total
	if first || dt == 0 {
		return math.NaN()
	}
	return 100 * (1 - float64(di)/float64(dt))
}
