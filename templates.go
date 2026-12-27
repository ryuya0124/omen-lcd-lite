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
	{"rings", "二重リング", "使用率のリングと温度", usesTemp | usesLoad, drawRings},
	{"ticks", "目盛りメーター", "左右の目盛りが使用率、中央が温度", usesTemp | usesLoad, drawTicks},
	{"gauges", "メーター", "左右に並んだ丸いメーター", usesTemp | usesLoad, drawGauges},
	{"focus-cpu", "CPUだけ", "CPUを1つの大きなメーターで表示", usesTemp | usesLoad, drawFocusCPU},
	{"focus-gpu", "GPUだけ", "GPUを1つの大きなメーターで表示", usesTemp | usesLoad, drawFocusGPU},
	{"temperature", "温度中心", "温度を大きく表示。左右の弧も温度", usesTemp, drawTemperature},
	{"usage", "使用率中心", "使用率を大きく表示", usesLoad, drawUsage},
	{"bars", "縦バー", "4本の縦バーで温度と使用率を比較", usesTemp | usesLoad, drawBars},
	{"graph", "グラフ", "使用率の推移", usesLoad | usesHistory, drawGraph},
	{"clock", "時計", "時刻と日付。周囲の点が秒", usesClock | usesSeconds, drawClock},
	{"clock-stats", "時計 + 数値", "時刻の下に温度と使用率", usesClock | usesTemp | usesLoad, drawClockStats},
	{"clock-rings", "時計 + リング", "時刻の周りに使用率のリング", usesClock | usesTemp | usesLoad, drawClockRings},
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
		v.clock, v.date = now.Format("15:04"), now.Format("1/2 Mon")
	}
	if t.uses&usesSeconds != 0 {
		v.seconds = now.Second()
	}
	if t.uses&usesHistory != 0 {
		v.history = history
	}
	return v
}

func orDash(s string) string {
	if s == "" {
		return "--"
	}
	return s
}

// side is the CPU or the GPU half of a view.
type side struct {
	name, temp, load     string
	tempLevel, loadLevel int
	col                  rgba
}

func (c *canvas) sides(v *view) [2]side {
	return [2]side{
		{"CPU", v.cpuTemp, v.cpuLoad, v.cpuTempLevel, v.cpuLoadLevel, c.cpu},
		{"GPU", v.gpuTemp, v.gpuLoad, v.gpuTempLevel, v.gpuLoadLevel, c.gpu},
	}
}

// headline prefers the temperature and falls back to the load, because the CPU
// temperature is not available on every PC.
func (s *side) headline() (big, small string, col rgba) {
	if s.temp != "" {
		return s.temp, s.load, s.heat()
	}
	return orDash(s.load), "", white
}

// heat turns the number amber from 80 and red from 90 degrees.
func (s *side) heat() rgba {
	switch {
	case s.tempLevel >= 875:
		return red
	case s.tempLevel >= 750:
		return amber
	}
	return white
}

func drawDual(c *canvas, v *view) {
	c.rect(239, 150, 2, 180, dim)
	for i, s := range c.sides(v) {
		x := 132 + 216*i
		big, small, col := s.headline()
		c.text(x, 146, 30, bold, s.col, s.name)
		c.value(x, 248, 104, bold, col, big)
		c.value(x, 300, 40, regular, white, small)
		c.bar(x-70, 322, 140, 14, s.loadLevel, s.col)
	}
}

func drawRings(c *canvas, v *view) {
	for i, s := range c.sides(v) {
		c.ring(ringKey{240, 240, 221 - 33*i, 24, 0, 360}, s.loadLevel, s.col)
		big, _, col := s.headline()
		c.text(240, 148+216*i, 26, bold, s.col, s.name)
		c.value(240, 226+94*i, 84, bold, col, big)
	}
}

func drawTicks(c *canvas, v *view) {
	for i, s := range c.sides(v) {
		sign := 2*i - 1
		c.ticks(ringKey{240, 240, 228, 30, 180 - 14*sign, -152 * sign}, 28, s.loadLevel, s.col)
		x := 240 + 82*sign
		big, small, col := s.headline()
		c.text(x, 176, 26, bold, s.col, s.name)
		c.value(x, 260, 84, bold, col, big)
		c.value(x, 308, 34, regular, white, small)
	}
}

func drawGauges(c *canvas, v *view) {
	for i, s := range c.sides(v) {
		x := 126 + 228*i
		big, small, col := s.headline()
		c.ring(ringKey{x, 240, 94, 20, 225, 270}, s.loadLevel, s.col)
		c.value(x, 256, 64, bold, col, big)
		c.value(x, 292, 28, regular, white, small)
		c.text(x, 336, 26, bold, s.col, s.name)
	}
}

func drawFocusCPU(c *canvas, v *view) { drawFocus(c, c.sides(v)[0]) }
func drawFocusGPU(c *canvas, v *view) { drawFocus(c, c.sides(v)[1]) }

func drawFocus(c *canvas, s side) {
	big, small, col := s.headline()
	c.ring(ringKey{240, 240, 212, 30, 225, 270}, s.loadLevel, s.col)
	c.value(240, 280, 176, bold, col, big)
	c.value(240, 350, 54, regular, white, small)
	c.text(240, 420, 34, bold, s.col, s.name)
}

func drawTemperature(c *canvas, v *view) {
	c.rect(130, 239, 220, 2, dim)
	for i, s := range c.sides(v) {
		sign := 2*i - 1
		c.ring(ringKey{240, 240, 224, 18, 180 - 38*sign, -104 * sign}, s.tempLevel, s.col)
		c.text(240, 88+330*i, 28, bold, s.col, s.name)
		c.value(240, 210+154*i, 134, bold, s.heat(), orDash(s.temp))
	}
}

func drawUsage(c *canvas, v *view) {
	for i, s := range c.sides(v) {
		c.text(240, 86+332*i, 28, bold, s.col, s.name)
		c.value(240, 186+188*i, 112, bold, white, orDash(s.load))
		c.bar(90, 208+44*i, 300, 20, s.loadLevel, s.col)
	}
}

func drawBars(c *canvas, v *view) {
	for i, s := range c.sides(v) {
		x := 144 + 192*i
		c.value(x-40, 122, 32, bold, s.heat(), orDash(s.temp))
		c.value(x+40, 122, 32, bold, white, orDash(s.load))
		c.column(x-62, 140, 44, 206, s.tempLevel, scale(s.col, 6, 10))
		c.column(x+18, 140, 44, 206, s.loadLevel, s.col)
		c.text(x-40, 372, 18, regular, gray, "TEMP")
		c.text(x+40, 372, 18, regular, gray, "LOAD")
		c.text(x, 412, 28, bold, s.col, s.name)
	}
}

func drawGraph(c *canvas, v *view) {
	for i, s := range c.sides(v) {
		const w, h = 372, 122
		x, y := 240-w/2, 112+134*i
		c.round(x, y, w, h, 12, panel)
		c.rect(x, y+h/2, w, 1, dim)
		if v.history != nil {
			c.plot(x, y, w, h, func(k int) uint8 { return v.history[k][i] }, historySize, s.col)
		}
		c.text(180+120*i, 84+332*i, 28, bold, s.col, s.name)
		c.value(180+120*i+[2]int{76, -76}[i], 84+332*i, 34, bold, white, orDash(s.load))
	}
}

func drawClock(c *canvas, v *view) {
	for i := range 60 {
		x, y := polar(240, 240, 222, float64(i*6))
		size, col := 6.0, dim
		if i%5 == 0 {
			size = 10
		}
		if i <= v.seconds {
			col = scale(c.gpu, 40+60*i/max(v.seconds, 1), 100)
		}
		c.line(x, y, x, y, size, col)
	}
	c.text(240, 276, 144, light, white, v.clock)
	c.text(240, 336, 36, regular, gray, v.date)
}

func drawClockStats(c *canvas, v *view) {
	c.text(240, 190, 130, light, white, v.clock)
	c.text(240, 234, 30, regular, gray, v.date)
	c.rect(120, 262, 240, 2, dim)
	for i, s := range c.sides(v) {
		x := 152 + 176*i
		big, small, col := s.headline()
		c.text(x, 304, 24, bold, s.col, s.name)
		c.value(x, 362, 60, bold, col, big)
		c.value(x, 400, 30, regular, white, small)
	}
}

func drawClockRings(c *canvas, v *view) {
	c.text(240, 262, 118, light, white, v.clock)
	c.text(240, 164, 28, regular, gray, v.date)
	for i, s := range c.sides(v) {
		c.ring(ringKey{240, 240, 226 - 22*i, 14, 0, 360}, s.loadLevel, s.col)
		big, _, col := s.headline()
		x := 186 + 108*i
		c.value(x, 332, 46, bold, col, big)
		c.text(x, 362, 20, bold, s.col, s.name)
	}
}

func drawImage(c *canvas, v *view) {
	for i, s := range c.sides(v) {
		x := 158 + 164*i
		big, small, col := s.headline()
		c.text(x, 318, 24, bold, s.col, s.name)
		c.value(x-26, 378, 64, bold, col, big)
		if small != "" {
			c.value(x+50, 378, 28, regular, white, small)
		}
		c.bar(x-66, 396, 132, 10, s.loadLevel, s.col)
	}
}

func drawMinimal(c *canvas, v *view) {
	for i, s := range c.sides(v) {
		x := 136 + 208*i
		c.value(x, 258, 92, light, white, orDash(s.load))
		c.bar(x-60, 292, 120, 4, s.loadLevel, s.col)
	}
}
