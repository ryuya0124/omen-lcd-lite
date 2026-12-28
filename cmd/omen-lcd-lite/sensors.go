package main

import "math"

// sensors holds one sample. NaN means that no value is available.
type sensors struct{ cpuTemp, cpuLoad, gpuTemp, gpuLoad float64 }

func noSensors() sensors {
	n := math.NaN()
	return sensors{n, n, n, n}
}

// or fills missing values from b.
func (s sensors) or(b sensors) sensors {
	pick := func(x, y float64) float64 {
		if math.IsNaN(x) {
			return y
		}
		return x
	}
	return sensors{pick(s.cpuTemp, b.cpuTemp), pick(s.cpuLoad, b.cpuLoad), pick(s.gpuTemp, b.gpuTemp), pick(s.gpuLoad, b.gpuLoad)}
}

// fact is a further value that only some templates show.
type fact int

const (
	factRAM     fact = iota // percent
	factRAMUsed             // GB
	factRAMTotal
	factVRAM
	factVRAMUsed
	factVRAMTotal
	factPower // GPU, watts
	factPowerLimit
	factClock // GPU, MHz
	factFan   // GPU, percent
	factFanRPM
	factDown // bytes per second
	factUp
	factDisk // system drive, percent used
	factDiskFree
	factDiskTotal
	factDriveC // percent used, also of the next three
	factDriveD
	factDriveE
	factDriveF
	factUptime // minutes
	factProcesses
	factThreads
	factCPUClock // MHz
	factCommit   // GB, like the next two
	factCommitLimit
	factCached
	factHandles
	factSwitches // per second, like the next two
	factCalls
	factInterrupts
	factKernel // percent of the CPU time in interrupts and DPCs
	factRead   // system drive, bytes per second
	factWrite
	factIOPS
	factBusy // percent
	factQueue
	factDiskTemp
	factMemClock // GPU, MHz
	factVideoClock
	factPState
	factLinkGen // PCI Express
	factLinkWidth
	factEncoder // percent
	factDecoder
	factMemLoad
	factThrottle // reasons of NVML
	factReceived // bytes since the start of Windows
	factSent
	factLinkSpeed // bits per second
	factCount
)

const maxCores = 64

// facts are the values by fact, negative when missing. Unlike NaN, they can be
// compared.
type facts [factCount]float64

func noFacts() (f facts) {
	for i := range f {
		f[i] = -1
	}
	return f
}

// moment is one point of the history. Loads and temperatures are 0-100.
type moment struct {
	load, temp [2]uint8
	net, disk  [2]float32
	more       [4]uint8 // RAM, VRAM, power, busy drive, in percent
	cores      [maxCores]uint8
}

// process is one of the busiest programs.
type process struct {
	name   string
	cpu    float64 // percent of one thread
	memory float64 // GB
}

const topCount = 6

type history [historySize]moment

// reading is everything that is known about the PC.
type reading struct {
	sensors
	facts   facts
	cores   [maxCores]uint8 // load in percent
	threads int             // used entries of cores
	top     [topCount]process
	history *history // replaced by every new reading
}

// push appends the reading to a copy of its history.
func (r *reading) push() {
	h := new(history)
	if r.history != nil {
		copy(h[:], r.history[1:])
	}
	percent := func(v float64) uint8 { return uint8(level(v, 0, 100) / 10) }
	h[historySize-1] = moment{
		[2]uint8{percent(r.cpuLoad), percent(r.gpuLoad)}, [2]uint8{percent(r.cpuTemp), percent(r.gpuTemp)},
		[2]float32{float32(max(r.facts[factDown], 0)), float32(max(r.facts[factUp], 0))},
		[2]float32{float32(max(r.facts[factRead], 0)), float32(max(r.facts[factWrite], 0))},
		[4]uint8{percent(r.facts[factRAM]), percent(r.facts[factVRAM]), percent(100 * r.facts[factPower] / max(r.facts[factPowerLimit], 1)), percent(r.facts[factBusy])},
		r.cores,
	}
	r.history = h
}
