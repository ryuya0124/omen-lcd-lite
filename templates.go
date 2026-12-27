package main

import (
	"fmt"
	"math"
	"time"
)

// What a template shows. Changes in anything else do not cause a new picture.
const (
	usesTemp = 1 << iota
	usesLoad
	usesClock
	usesSeconds
	usesHistory
)

const historySize = 96

// view is everything a template can draw. Equal views give equal pictures.
type view struct {
	cpuTemp, cpuLoad, gpuTemp, gpuLoad string
	// Gauge positions, 0-1000. Temperatures map 20-100 degrees.
	cpuTempLevel, cpuLoadLevel, gpuTempLevel, gpuLoadLevel int
	clock, date                                            string
	seconds                                                int
	history                                                *[historySize][2]uint8 // replaced on every sample
}

type template struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	uses        int
	draw        func(*canvas, *view)
}

var templates = []template{
	{"dual", "CPU / GPU", "温度と使用率を左右に並べる標準表示", usesTemp | usesLoad, drawDual},
	{"temperature", "温度中心", "CPUとGPUの温度を大きく表示", usesTemp, drawTemperature},
	{"usage", "使用率中心", "CPUとGPUの使用率を大きく表示", usesLoad, drawUsage},
	{"rings", "二重リング", "使用率のリングと温度", usesTemp | usesLoad, drawRings},
	{"gauges", "メーター", "上下に並んだ半円メーター", usesTemp | usesLoad, drawGauges},
	{"bars", "縦バー", "4本の縦バーで温度と使用率を比較", usesTemp | usesLoad, drawBars},
	{"graph", "グラフ", "使用率の推移をグラフで表示", usesLoad | usesHistory, drawGraph},
	{"clock", "時計", "大きな時刻と日付、秒のリング", usesClock | usesSeconds, drawClock},
	{"clock-stats", "時計 + 数値", "時刻の下に温度と使用率", usesClock | usesTemp | usesLoad, drawClockStats},
	{"image", "画像 + 数値", "好きな画像の上に数値を表示", usesTemp | usesLoad, drawImage},
	{"minimal", "ミニマル", "使用率だけの静かな表示", usesLoad, drawMinimal},
}

func findTemplate(id string) *template {
	for i := range templates {
		if templates[i].ID == id {
			return &templates[i]
		}
	}
	return nil
}

func label(v float64, unit string) string {
	if math.IsNaN(v) {
		return ""
	}
	return fmt.Sprintf("%.0f%s", v, unit)
}

func level(v, lo, hi float64) int {
	if math.IsNaN(v) {
		return 0
	}
	return int(1000 * min(max((v-lo)/(hi-lo), 0), 1))
}

func (t *template) view(target, shown sensors, now time.Time, history *[historySize][2]uint8) (v view) {
	if t.uses&usesTemp != 0 {
		v.cpuTemp, v.gpuTemp = label(target.cpuTemp, "°"), label(target.gpuTemp, "°")
		v.cpuTempLevel, v.gpuTempLevel = level(shown.cpuTemp, 20, 100), level(shown.gpuTemp, 20, 100)
	}
	if t.uses&usesLoad != 0 {
		v.cpuLoad, v.gpuLoad = label(target.cpuLoad, "%"), label(target.gpuLoad, "%")
		v.cpuLoadLevel, v.gpuLoadLevel = level(shown.cpuLoad, 0, 100), level(shown.gpuLoad, 0, 100)
	}
	if t.uses&usesClock != 0 {
		v.clock, v.date = now.Format("15:04"), now.Format("01/02 Mon")
	}
	if t.uses&usesSeconds != 0 {
		v.seconds = now.Second()
	}
	if t.uses&usesHistory != 0 {
		v.history = history
	}
	return v
}

// headline prefers the temperature and falls back to the load, because CPU
// temperature is not available without a driver on many PCs.
func headline(temp, load string) (string, string) {
	switch {
	case temp != "":
		return temp, load
	case load != "":
		return load, ""
	}
	return "--", ""
}

func orDash(s string) string {
	if s == "" {
		return "--"
	}
	return s
}

func drawDual(c *canvas, v *view) {
	half := func(x int, name, temp, load string, lv int, col rgba) {
		big, small := headline(temp, load)
		c.text(x, 150, 30, true, col, name)
		c.text(x, 232, 72, true, white, big)
		c.text(x, 284, 32, false, gray, small)
		c.bar(x-75, 302, 150, 12, lv, col)
	}
	half(140, "CPU", v.cpuTemp, v.cpuLoad, v.cpuLoadLevel, cpuColor)
	half(340, "GPU", v.gpuTemp, v.gpuLoad, v.gpuLoadLevel, gpuColor)
}

func drawTemperature(c *canvas, v *view) {
	c.text(240, 95, 28, true, cpuColor, "CPU")
	c.text(240, 210, 120, true, white, orDash(v.cpuTemp))
	c.rect(120, 240, 240, 2, dim)
	c.text(240, 365, 120, true, white, orDash(v.gpuTemp))
	c.text(240, 410, 28, true, gpuColor, "GPU")
}

func drawUsage(c *canvas, v *view) {
	c.text(240, 80, 26, true, cpuColor, "CPU")
	c.text(240, 175, 96, true, white, orDash(v.cpuLoad))
	c.bar(90, 200, 300, 18, v.cpuLoadLevel, cpuColor)
	c.bar(90, 262, 300, 18, v.gpuLoadLevel, gpuColor)
	c.text(240, 375, 96, true, white, orDash(v.gpuLoad))
	c.text(240, 415, 26, true, gpuColor, "GPU")
}

func drawRings(c *canvas, v *view) {
	c.ring(ringKey{240, 240, 215, 26, 0, 360}, v.cpuLoadLevel, cpuColor)
	c.ring(ringKey{240, 240, 180, 26, 0, 360}, v.gpuLoadLevel, gpuColor)
	cpu, _ := headline(v.cpuTemp, v.cpuLoad)
	gpu, _ := headline(v.gpuTemp, v.gpuLoad)
	c.text(240, 160, 24, true, cpuColor, "CPU")
	c.text(240, 226, 64, true, white, cpu)
	c.text(240, 308, 64, true, white, gpu)
	c.text(240, 342, 24, true, gpuColor, "GPU")
}

func drawGauges(c *canvas, v *view) {
	half := func(x int, name, temp, load string, lv int, col rgba) {
		big, small := headline(temp, load)
		c.ring(ringKey{x, 240, 92, 18, 225, 270}, lv, col)
		c.text(x, 256, 46, true, white, big)
		c.text(x, 292, 24, false, gray, small)
		c.text(x, 328, 24, true, col, name)
	}
	half(130, "CPU", v.cpuTemp, v.cpuLoad, v.cpuLoadLevel, cpuColor)
	half(350, "GPU", v.gpuTemp, v.gpuLoad, v.gpuLoadLevel, gpuColor)
}

func drawBars(c *canvas, v *view) {
	col := func(x int, top, name string, lv int, col rgba) {
		c.text(x, 110, 28, true, white, orDash(top))
		c.column(x-24, 130, 48, 220, lv, col)
		c.text(x, 380, 20, false, gray, name)
	}
	col(105, v.cpuTemp, "TEMP", v.cpuTempLevel, cpuColor)
	col(185, v.cpuLoad, "LOAD", v.cpuLoadLevel, cpuColor)
	col(295, v.gpuTemp, "TEMP", v.gpuTempLevel, gpuColor)
	col(375, v.gpuLoad, "LOAD", v.gpuLoadLevel, gpuColor)
	c.text(145, 415, 26, true, cpuColor, "CPU")
	c.text(335, 415, 26, true, gpuColor, "GPU")
}

func drawGraph(c *canvas, v *view) {
	c.text(150, 105, 34, true, cpuColor, "CPU "+orDash(v.cpuLoad))
	c.text(330, 105, 34, true, gpuColor, "GPU "+orDash(v.gpuLoad))
	plot := func(top, which int, col rgba) {
		const w, h, step = 384, 120, 384 / historySize
		c.rect(48, top, w, h, rgba{R: 18, G: 20, B: 24, A: 255})
		for i := range historySize {
			if v.history == nil {
				break
			}
			n := int(v.history[i][which]) * h / 100
			c.rect(48+i*step, top+h-n, step, n, rgba{R: col.R / 3, G: col.G / 3, B: col.B / 3, A: 255})
			c.rect(48+i*step, top+h-max(n, 2), step, 3, col)
		}
	}
	plot(130, 0, cpuColor)
	plot(265, 1, gpuColor)
}

func drawClock(c *canvas, v *view) {
	c.ring(ringKey{240, 240, 222, 10, 0, 360}, (v.seconds+1)*1000/60, gpuColor)
	c.text(240, 270, 132, true, white, v.clock)
	c.text(240, 330, 34, false, gray, v.date)
}

func drawClockStats(c *canvas, v *view) {
	c.text(240, 200, 118, true, white, v.clock)
	c.text(240, 245, 28, false, gray, v.date)
	c.text(150, 315, 26, true, cpuColor, "CPU")
	c.text(330, 315, 26, true, gpuColor, "GPU")
	cb, cs := headline(v.cpuTemp, v.cpuLoad)
	gb, gs := headline(v.gpuTemp, v.gpuLoad)
	c.text(150, 362, 44, true, white, cb)
	c.text(330, 362, 44, true, white, gb)
	c.text(150, 395, 24, false, gray, cs)
	c.text(330, 395, 24, false, gray, gs)
}

func drawImage(c *canvas, v *view) {
	half := func(x int, name, temp, load string, lv int, col rgba) {
		big, small := headline(temp, load)
		c.text(x, 330, 24, true, col, name)
		c.text(x, 382, 52, true, white, big)
		c.text(x, 412, 24, false, white, small)
		c.bar(x-60, 424, 120, 8, lv, col)
	}
	half(160, "CPU", v.cpuTemp, v.cpuLoad, v.cpuLoadLevel, cpuColor)
	half(320, "GPU", v.gpuTemp, v.gpuLoad, v.gpuLoadLevel, gpuColor)
}

func drawMinimal(c *canvas, v *view) {
	c.text(150, 262, 64, false, white, orDash(v.cpuLoad))
	c.text(330, 262, 64, false, white, orDash(v.gpuLoad))
	c.bar(100, 290, 100, 3, v.cpuLoadLevel, cpuColor)
	c.bar(280, 290, 100, 3, v.gpuLoadLevel, gpuColor)
}
