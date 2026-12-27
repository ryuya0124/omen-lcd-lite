package main

import (
	"fmt"
	"math"
	"os"
	"strings"
	"testing"
	"time"
)

// smallest is the smallest text that is easy to read on the LCD, which shows
// 9 pixels per millimeter.
const smallest = smallText

// units may be a little smaller than the numbers beside them.
var units = map[string]bool{"%": true, "W": true, "G": true, "GB": true, "TB": true, "GHz": true, "rpm": true, "/s": true, "°C": true, "KB/s": true, "MB/s": true, "GB/s": true}

// moving lists the templates whose lines pass through the picture.
var moving = map[string]bool{"matrix": true, "omen-list": true, "omen-list-dark": true}

type box struct {
	x0, y0, x1, y1 float64
	size           int
	s              string
}

// texts lists what a template writes, with the area of the letters.
func texts(t testing.TB, tpl template, s *reading) (out []box) {
	r := testRenderer(t, "--template", tpl.ID, "--fps", "0")
	r.canvas.watch = func(x, y, size int, w weight, s string) {
		if strings.TrimSpace(s) == "" {
			return
		}
		high := 0.7 * float64(size)
		if w == square {
			high = float64(size) * 0.72
		}
		b := box{float64(x), float64(y) - high, float64(x + r.canvas.measure(w, size, s)), float64(y), size, s}
		if s == "°" || s == "°C" && size < 20 {
			return // small signs beside numbers
		}
		out = append(out, b)
	}
	if _, err := r.frame(s, time.Unix(1_800_000_000, 0), true); err != nil {
		t.Fatal(err)
	}
	return out
}

func problems(list []box) (out []string) {
	for i, b := range list {
		if b.size < smallest && !(b.size >= 18 && units[b.s]) {
			out = append(out, fmt.Sprintf("small %d %q", b.size, b.s))
		}
		far := 0.0
		for _, p := range [4][2]float64{{b.x0, b.y0}, {b.x1, b.y0}, {b.x0, b.y1}, {b.x1, b.y1}} {
			far = max(far, math.Hypot(p[0]-240, p[1]-240))
		}
		if far > 240 {
			out = append(out, fmt.Sprintf("outside %.0f %q", far, b.s))
		}
		for _, o := range list[:i] {
			w, h := min(b.x1, o.x1)-max(b.x0, o.x0), min(b.y1, o.y1)-max(b.y0, o.y0)
			if w > 2 && h > 2 && b.s != o.s {
				out = append(out, fmt.Sprintf("overlap %q %q", o.s, b.s))
			}
		}
	}
	return out
}

func TestReadableTexts(t *testing.T) {
	for _, tpl := range templates {
		seen := map[string]bool{}
		normal, full := demoReading(), fullReading()
		for _, s := range []*reading{&normal, &full} {
			for _, p := range problems(texts(t, tpl, s)) {
				if strings.HasPrefix(p, "outside") && moving[tpl.ID] {
					continue
				}
				if !seen[p] {
					seen[p] = true
					if os.Getenv("LCD_TEXTS") != "" {
						fmt.Println(tpl.ID, p)
					} else {
						t.Errorf("%s: %s", tpl.ID, p)
					}
				}
			}
		}
	}
}

// fullReading holds the widest values.
func fullReading() reading {
	r := demoReading()
	r.sensors = sensors{100, 100, 95, 100}
	r.facts = facts{factRAM: 100, factRAMUsed: 127.9, factRAMTotal: 128, factVRAM: 100, factVRAMUsed: 31.9, factVRAMTotal: 32, factPower: 575, factPowerLimit: 575,
		factClock: 3105, factFan: 100, factFanRPM: 3400, factDown: 312e6, factUp: 118e6, factDisk: 99, factDiskFree: 3714, factDiskTotal: 3726, factDriveC: 99, factDriveD: 100, factDriveE: 88, factDriveF: 77,
		factUptime: 60000, factProcesses: 1286, factThreads: 14310, factCPUClock: 5712, factCommit: 141.6, factCommitLimit: 142, factCached: 101.2, factHandles: 1148200, factSwitches: 941200, factCalls: 5.61e6, factInterrupts: 418400,
		factKernel: 22.4, factRead: 12480e6, factWrite: 9126e6, factIOPS: 984000, factBusy: 100, factQueue: 128, factDiskTemp: 104, factMemClock: 15001, factVideoClock: 2280,
		factPState: 8, factLinkGen: 5, factLinkWidth: 16, factEncoder: 100, factDecoder: 100, factMemLoad: 100, factThrottle: 0x4c, factReceived: 9818.4e9, factSent: 512.1e9, factLinkSpeed: 10e9}
	for i := range r.cores {
		r.cores[i] = 100
	}
	for i := range r.top {
		r.top[i] = process{fmt.Sprintf("%dVeryLongProgramName-Win64.exe", i), 1600, 28.4}
	}
	r.push()
	return r
}
