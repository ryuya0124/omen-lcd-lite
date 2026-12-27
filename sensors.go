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
