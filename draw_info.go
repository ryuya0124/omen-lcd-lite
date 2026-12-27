package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

var (
	ramColor  = rgb(255, 204, 92)
	vramColor = rgb(148, 220, 128)
)

// number formats a fact, or a dash when it is missing.
func number(v float64, unit string) string {
	if v < 0 {
		return "--"
	}
	return strconv.FormatFloat(v, 'f', -1, 64) + unit
}

// gb keeps one decimal, so that the width does not jump.
func gb(v float64) string {
	if v < 0 {
		return "--"
	}
	return strconv.FormatFloat(v, 'f', 1, 64)
}

// speed splits bytes per second into a number and a unit.
func speed(v float64) (string, string) {
	switch {
	case v < 0:
		return "--", ""
	case v >= 1e9:
		return fmt.Sprintf("%.1f", v/1e9), "GB/s"
	case v >= 100e6:
		return fmt.Sprintf("%.0f", v/1e6), "MB/s"
	case v >= 1e6:
		return fmt.Sprintf("%.1f", v/1e6), "MB/s"
	}
	return fmt.Sprintf("%.0f", v/1e3), "KB/s"
}

func (v *view) part(f fact) int { return int(10 * min(max(v.smooth[f], 0), 100)) }

func (v *view) ratio(f, limit fact) int {
	if v.smooth[f] < 0 || v.facts[limit] <= 0 {
		return 0
	}
	return int(1000 * min(v.smooth[f]/v.facts[limit], 1))
}

func (v *view) uptime() string {
	m := int(v.facts[factUptime])
	switch {
	case m < 0:
		return "--"
	case m >= 24*60:
		return fmt.Sprintf("%dd %dh", m/1440, m/60%24)
	}
	return fmt.Sprintf("%dh %02dm", m/60, m%60)
}

// span writes a number and its unit as one centered group.
func (c *canvas) span(x, y, size int, w weight, col rgba, value, unit string) {
	small := max(size/2, unitText)
	n, gap := c.measure(w, size, value), size/8
	left := x - (n+gap+c.measure(regular, small, unit))/2
	if unit == "" {
		left = x - n/2
	}
	c.live(spot{x, y, size, 0}, left, y, size, w, col, value)
	c.live(spot{x, y, size, 1}, left+n+gap, y, small, regular, gray, unit)
}

func (c *canvas) textRight(x, y, size int, w weight, col rgba, s string) {
	c.live(spot{x, y, size, 0}, x-c.measure(w, size, s), y, size, w, col, s)
}

// meter is one of the four usages that several templates show.
type meter struct {
	name, value, detail string
	level               int
	col                 rgba
}

func (c *canvas) meters(v *view) [4]meter {
	s := c.sides(v)
	memory := func(name string, percent, used, total fact, col rgba) meter {
		m := meter{name, number(v.facts[percent], "%"), "", v.part(percent), col}
		if v.facts[used] >= 0 {
			m.detail = gb(v.facts[used]) + " / " + number(v.facts[total], " GB")
		}
		return m
	}
	return [4]meter{
		{"CPU", orDash(v.cpuLoad), v.cpuTemp, v.cpuLoadLevel, s[0].col},
		{"GPU", orDash(v.gpuLoad), v.gpuTemp, v.gpuLoadLevel, s[1].col},
		memory("RAM", factRAM, factRAMUsed, factRAMTotal, ramColor),
		memory("VRAM", factVRAM, factVRAMUsed, factVRAMTotal, vramColor),
	}
}

func drawOverview(c *canvas, v *view) {
	for i, m := range c.meters(v) {
		y := 114 + 88*i
		inset := []int{78, 44, 44, 78}[i]
		value := m.value
		if v.page%2 == 1 && m.detail != "" { // the amount instead of the part
			value, _, _ = strings.Cut(m.detail, " / ")
			if i > 1 {
				value += "G"
			}
		}
		c.textAt(inset, y, 44, bold, m.col, m.name)
		c.textRight(lcdSize-inset, y, 60, bold, white, value)
		c.bar(inset, y+13, lcdSize-2*inset, 14, m.level, m.col)
	}
}

func drawQuadRings(c *canvas, v *view) {
	for i, m := range c.meters(v) {
		c.ring(ringKey{240, 240, 224 - 26*i, 19, 0, 360}, m.level, m.col)
		if i/2 == v.page%2 { // two at a time
			y := 226 + 78*(i%2)
			c.text(168, y-6, 42, bold, m.col, m.name)
			c.value(303, y, c.fit(68, 130, bold, m.value), bold, white, m.value)
		}
	}
}

func drawTiles(c *canvas, v *view) {
	m := c.meters(v)
	down, downUnit := speed(v.facts[factDown])
	tile := func(i int, name string, col rgba, level int, write func(x, y int)) {
		x, y := 54+190*(i%2), 66+118*(i/2)
		c.round(x, y, 182, 112, 20, rgb(24, 27, 34))
		c.textAt(x+20, y+40, 38, bold, col, name)
		write(x+91, y+91)
		if level >= 0 {
			c.bar(x+18, y+98, 146, 8, level, col)
		}
	}
	for i := range m {
		tile(i, m[i].name, m[i].col, m[i].level, func(x, y int) { c.value(x, y, 60, bold, white, m[i].value) })
	}
	tile(4, "NET", c.gpu, -1, func(x, y int) { c.span(x, y, 48, bold, white, down, downUnit) })
	tile(5, "POWER", c.cpu, -1, func(x, y int) { c.span(x, y, 60, bold, white, number(v.facts[factPower], ""), "W") })
}

func drawQuarters(c *canvas, v *view) {
	c.rect(239, 40, 2, 400, dim)
	c.rect(40, 239, 400, 2, dim)
	for i, s := range c.sides(v) {
		x := 142 + 196*i
		sign := 2*i - 1
		c.ring(ringKey{240, 240, 228, 14, 90 * sign, -78 * sign}, s.tempLevel, s.col)
		c.ring(ringKey{240, 240, 228, 14, 168 * sign, -78 * sign}, s.loadLevel, s.col)
		c.text(x+12-24*i, 108, 44, bold, s.col, s.name)
		c.value(x, 200, 90, bold, s.heat(), orDash(s.temp))
		c.value(x, 330, 80, bold, white, orDash(s.load))
		c.text(x+12-24*i, 392, 44, bold, s.col, s.name)
	}
}

// row is a line of a list, with the name on the left and the value on the right.
func (c *canvas) row(y, inset int, name, value string) {
	c.textAt(inset, y, 40, regular, gray, name)
	c.textRight(lcdSize-inset, y, 46, bold, white, value)
	c.rect(inset, y+12, lcdSize-2*inset, 1, dim)
}

func drawGPUDetail(c *canvas, v *view) {
	s := c.sides(v)[1]
	c.ring(ringKey{240, 240, 226, 16, 225, 270}, s.loadLevel, s.col)
	c.text(240, 71, 42, bold, s.col, "GPU")
	c.value(162, 142, 76, bold, s.heat(), orDash(s.temp))
	c.value(316, 142, 68, bold, white, orDash(s.load))
	c.row(198, 60, "Power", number(v.facts[factPower], " W"))
	c.row(248, 44, "Clock", number(v.facts[factClock], " MHz"))
	c.row(298, 50, "Fan", number(v.facts[factFan], "%"))
	c.row(348, 76, "VRAM", gb(v.facts[factVRAMUsed])+" GB")
	c.bar(140, 384, 200, 14, v.part(factVRAM), vramColor)
}

func drawCPUDetail(c *canvas, v *view) {
	s := c.sides(v)[0]
	c.ring(ringKey{240, 240, 226, 16, 225, 270}, s.loadLevel, s.col)
	c.text(240, 71, 42, bold, s.col, "CPU")
	c.value(162, 146, 76, bold, s.heat(), orDash(s.temp))
	c.value(316, 146, 68, bold, white, orDash(s.load))
	c.row(212, 52, "Processes", number(v.facts[factProcesses], ""))
	c.row(270, 46, "Threads", number(v.facts[factThreads], ""))
	c.row(328, 62, "RAM", gb(v.facts[factRAMUsed])+" GB")
	c.bar(140, 370, 200, 14, v.part(factRAM), ramColor)
}

func drawCores(c *canvas, v *view) {
	s := c.sides(v)[0]
	n := max(v.threads, 1)
	step := 360 / float64(n)
	for i := range v.threads {
		load := c.ease(spot{i, 0, 0, 0}, float64(v.cores[i])/100)
		a := step*float64(i) + step*0.09
		c.arc(240, 240, 176, 98, a, step*0.82, rgb(24, 27, 34))
		if load > 0 {
			c.arc(240, 240, 127+49*load, 98*load, a, step*0.82, mix(scale(s.col, 60, 100), mix(s.col, white, 0.3), load))
		}
	}
	c.text(240, 180, 42, bold, s.col, "CPU")
	c.usage(&s, 240, 252, 78, 216, bold)
	c.value(240, 318, 64, bold, s.heat(), orDash(s.temp))
}

func drawMemory(c *canvas, v *view) {
	m := c.meters(v)
	c.rect(110, 239, 260, 2, dim)
	for i, x := range m[2:] {
		c.ring(ringKey{240, 240, 224, 22, -82 + 180*i, 164}, x.level, x.col)
		used := v.facts[[]fact{factRAMUsed, factVRAMUsed}[i]]
		total := v.facts[[]fact{factRAMTotal, factVRAMTotal}[i]]
		y := 174 + 154*i
		c.text(240, y+(-68*(1-i)+82*i), 40, bold, x.col, x.name)
		c.span(240, y+8*(1-i)+14*i, 78, bold, white, gb(used), "GB")
		if total > 0 {
			c.liveText(240, y+46*(1-i)-44*i-6*i, 38, regular, gray, "/ "+number(total, " GB")+"  ·  "+x.value)
		}
	}
}

func drawNetwork(c *canvas, v *view) {
	cols := [2]rgba{c.gpu, c.cpu}
	for i := range 2 {
		value, unit := speed(v.facts[factDown+fact(i)])
		y := 128 + 288*i
		c.at(142, float64(y)-14, 13, float64(180*(1-i))).poly(0, -1, 1, 0.1, 0.35, 0.1, 0.35, 1, -0.35, 1, -0.35, 0.1, -1, 0.1).fill(cols[i])
		c.span(262, y, 66, bold, white, value, unit)
	}
	const x, w, h = 50, 380, 94
	if v.history == nil {
		return
	}
	for i := range 2 {
		y := 144 + 98*i
		c.round(x, y, w, h, 12, panel)
		most := float32(100e3) // smaller traffic stays small
		for _, m := range v.history {
			most = max(most, m.net[i])
		}
		c.plot(x, y, w, h, func(k int) uint8 { return uint8(100 * v.history[k].net[i] / most) }, historySize, cols[i])
	}
}

func drawPower(c *canvas, v *view) {
	s := c.sides(v)[1]
	c.ring(ringKey{240, 240, 212, 32, 225, 270}, v.ratio(factPower, factPowerLimit), s.col)
	c.text(240, 122, 38, bold, s.col, "GPU POWER")
	c.span(240, 236, 124, bold, white, number(v.facts[factPower], ""), "W")
	if v.facts[factPowerLimit] > 0 {
		c.liveText(240, 282, 40, regular, gray, "/ "+number(v.facts[factPowerLimit], " W"))
	}
	c.value(166, 348, 62, bold, s.heat(), orDash(s.temp))
	c.value(316, 348, 58, bold, white, orDash(s.load))
	c.liveText(240, 408, 40, regular, gray, number(v.facts[factClock], " MHz"))
}

func drawDisk(c *canvas, v *view) {
	c.ring(ringKey{240, 240, 212, 36, 0, 360}, v.part(factDisk), c.gpu)
	free, unit := v.facts[factDiskFree], "GB"
	value := number(free, "")
	if free >= 1000 {
		value, unit = fmt.Sprintf("%.2f", free/1024), "TB"
	}
	c.text(240, 150, 44, bold, c.gpu, "FREE")
	c.span(240, 258, 104, bold, white, value, unit)
	c.liveText(240, 312, 42, regular, gray, "/ "+number(v.facts[factDiskTotal], " GB"))
	c.value(240, 374, 60, bold, white, number(v.facts[factDisk], "%"))
}

func drawSystem(c *canvas, v *view) {
	for i, s := range c.sides(v) {
		y := 104 + 60*i
		inset := 90 - 46*i
		c.textAt(inset, y-3, 42, regular, s.col, s.name)
		c.textRight(278, y, c.fit(60, 106, bold, orDash(s.temp)), bold, s.heat(), orDash(s.temp))
		c.textRight(lcdSize-inset, y, c.fit(60, 176-inset, bold, orDash(s.load)), bold, white, orDash(s.load))
	}
	down, unit := speed(v.facts[factDown])
	c.row(224, 26, "RAM", gb(v.facts[factRAMUsed])+" / "+number(v.facts[factRAMTotal], " GB"))
	c.row(280, 28, "Disk free", number(v.facts[factDiskFree], " GB"))
	c.row(336, 46, "Net", down+" "+unit)
	c.row(392, 84, "Up", v.uptime())
}

func drawTempGraph(c *canvas, v *view) {
	for i, s := range c.sides(v) {
		const w, h = 372, 122
		x, y := 240-w/2, 112+134*i
		c.round(x, y, w, h, 12, panel)
		c.rect(x, y+h/2, w, 1, dim)
		if v.history != nil {
			c.plot(x, y, w, h, func(k int) uint8 { return v.history[k].temp[i] }, historySize, s.col)
		}
		c.parts(240, 92+334*i, 12, part{42, bold, s.col, s.name}, part{60, bold, s.heat(), orDash(s.temp)})
	}
}

// Clocks.

func (c *canvas) hand(length, width, turns float64, col rgba) {
	x, y := polar(240, 240, length, 360*turns)
	bx, by := polar(240, 240, -length*0.14, 360*turns)
	c.stick(bx, by, x, y, width, width*0.55, col)
}

func (c *canvas) dial(numbers bool) {
	for i := range 60 {
		long, w, col := 8.0, 2.0, gray
		if i%5 == 0 {
			long, w, col = 20, 6, white
		}
		x0, y0 := polar(240, 240, 230, float64(6*i))
		x1, y1 := polar(240, 240, 230-long, float64(6*i))
		c.stick(x0, y0, x1, y1, w, w, col)
		if numbers && i%5 == 0 {
			x, y := polar(240, 240, 182, float64(6*i))
			c.text(int(x), int(y)+15, 42, light, white, strconv.Itoa((i/5+11)%12+1))
		}
	}
}

func (c *canvas) hands(v *view) {
	c.hand(112, 13, v.seconds/43200, white)
	c.hand(170, 9, v.seconds/3600, white)
	c.hand(200, 4, v.seconds/60, c.cpu)
	c.disc(240, 240, 11, c.cpu)
	c.disc(240, 240, 4, rgb(0, 0, 0))
}

func drawAnalog(c *canvas, v *view) {
	c.still(func() { c.dial(true) })
	c.liveText(240, 344, 40, regular, gray, v.date)
	c.hands(v)
}

func drawAnalogStats(c *canvas, v *view) {
	c.still(func() { c.dial(false) })
	for i, s := range c.sides(v) {
		x := 140 + 200*i
		c.ring(ringKey{x, 240, 78, 9, 0, 360}, s.loadLevel, s.col)
		c.text(x, 218, 40, bold, s.col, s.name)
		big, _, col := s.headline()
		c.value(x, 276, c.fit(66, 118, bold, big), bold, col, big)
	}
	c.liveText(240, 378, 42, regular, gray, v.date)
	c.hands(v)
}

// segment digits: top, upper left, upper right, middle, lower left, lower
// right, bottom.
var segments = [10]uint8{0b1110111, 0b0010010, 0b1011101, 0b1011011, 0b0111010, 0b1101011, 0b1101111, 0b1010010, 0b1111111, 0b1111011}

func (c *canvas) segment(x, y, w, h, thick float64, digit byte, col rgba) {
	bar := func(on, x0, y0, x1, y1 float64) {
		shade := mix(scale(col, 9, 100), col, on)
		dx, dy := x1-x0, y1-y0
		n := math.Hypot(dx, dy)
		ux, uy, t := dx/n*thick/2, dy/n*thick/2, 1.0
		c.at(0, 0, 1, 0).poly(x0+ux*0.2, y0+uy*0.2, x0+ux+uy*t, y0+uy+ux*t, x1-ux+uy*t, y1-uy+ux*t, x1-ux*0.2, y1-uy*0.2, x1-ux-uy*t, y1-uy-ux*t, x0+ux-uy*t, y0+uy-ux*t).fill(shade)
	}
	m := segments[digit-'0']
	ends := [7][4]float64{{0, 0, w, 0}, {0, 0, 0, h / 2}, {w, 0, w, h / 2}, {0, h / 2, w, h / 2}, {0, h / 2, 0, h}, {w, h / 2, w, h}, {0, h, w, h}}
	for i, e := range ends {
		on := c.ease(spot{int(x), int(y), i, 3}, float64(m>>(6-i)&1))
		bar(on, x+e[0], y+e[1], x+e[2], y+e[3])
	}
}

func drawSegments(c *canvas, v *view) {
	xs := [5]float64{54, 146, 0, 260, 352}
	for i := range 5 {
		if i == 2 {
			on := mix(c.cpu, scale(c.cpu, 12, 100), c.ease(spot{}, float64(int(v.seconds)%2)))
			c.disc(240, 200, 8, on)
			c.disc(240, 258, 8, on)
			continue
		}
		c.segment(xs[i], 166, 66, 126, 17, v.clock[i], c.cpu)
	}
	sec := fmt.Sprintf("%02d", int(v.seconds)%60)
	c.segment(208, 338, 24, 46, 7, sec[0], c.gpu)
	c.segment(250, 338, 24, 46, 7, sec[1], c.gpu)
	c.liveText(240, 118, 44, regular, gray, v.date)
}

func drawFlip(c *canvas, v *view) {
	for i, s := range []string{v.clock[:2], v.clock[3:]} {
		x := 38 + 208*i
		c.round(x, 142, 196, 188, 22, rgb(34, 37, 45))
		c.round(x, 142, 196, 93, 22, rgb(44, 48, 58))
		c.rect(x, 214, 196, 22, rgb(44, 48, 58))
		c.liveText(x+98, 296, 164, bold, white, s)
		c.rect(x, 234, 196, 4, rgb(8, 9, 12))
		for _, e := range []int{x, x + 186} {
			c.rect(e, 224, 10, 24, rgb(70, 76, 90))
		}
	}
	c.liveText(240, 112, 44, regular, gray, v.date)
	c.bar(130, 368, 220, 10, int(1000*c.ease(spot{}, float64(int(v.seconds)%60)/59)), c.gpu)
}

func drawSky(c *canvas, v *view) {
	night, dawn, noon := [2]rgba{rgb(14, 18, 48), rgb(48, 52, 104)}, [2]rgba{rgb(84, 88, 160), rgb(255, 170, 120)}, [2]rgba{rgb(72, 156, 232), rgb(178, 224, 250)}
	h := v.seconds / 3600
	sun := math.Sin((h - 6) / 12 * math.Pi) // height, -1 to 1
	a, b, k := night, dawn, min(max((sun+0.3)/0.3, 0), 1)
	if sun > 0 {
		a, b, k = dawn, noon, min(sun/0.4, 1)
	}
	c.wash(mix(a[0], b[0], k), mix(a[1], b[1], k))
	if sun < 0.05 {
		for i := range 36 {
			x, y := polar(240, 200, 236*math.Sqrt(rnd(i, 1)), 360*rnd(i, 2))
			k := (0.55 + 0.45*wave(v.t*(0.2+0.3*rnd(i, 4))+rnd(i, 5))) * min(-sun*4+0.2, 1)
			c.glow(x, y, 3+4*rnd(i, 3), white, k)
		}
	}
	place := func(at float64) (float64, float64) {
		return 240 - 176*math.Cos(at*math.Pi), 250 - 170*math.Sin(at*math.Pi)
	}
	if sun >= -0.05 {
		x, y := place((h - 6) / 12)
		c.glow(x, y, 96+5*wave(v.t*0.3), rgb(255, 220, 130), 0.6)
		c.disc(x, y, 32, rgb(255, 236, 160))
	} else {
		x, y := place(frac((h-18)/24) * 2)
		c.glow(x, y, 80, rgb(200, 210, 255), 0.4)
		c.disc(x, y, 28, rgb(246, 244, 224))
		c.disc(x-8, y-6, 6, rgb(224, 222, 204))
		c.disc(x+9, y+8, 4, rgb(224, 222, 204))
	}
	for i := range 3 {
		x := 640*frac(v.t*0.006*(1+0.5*float64(i))+rnd(i, 8)) - 80
		p := c.at(x, 130+56*float64(i), 0.7+0.25*float64(i), 0)
		p.oval(0, 0, 60, 18).circle(-18, -12, 22).circle(16, -16, 26).fill(fade(white, 0.12+0.5*max(sun, 0)))
	}
	c.at(150, 500, 1, 0).oval(0, 0, 300, 128).fill(mix(rgb(22, 34, 48), rgb(88, 160, 100), max(sun, 0)*1.5))
	c.at(400, 520, 1, 0).oval(0, 0, 260, 120).fill(mix(rgb(16, 26, 40), rgb(70, 140, 90), max(sun, 0)*1.5))
	c.liveText(242, 318, 116, bold, scale(mix(a[0], b[0], k), 50, 100), v.clock)
	c.liveText(240, 316, 116, bold, white, v.clock)
	c.liveText(240, 434, 42, bold, white, v.date)
}

func drawCalendar(c *canvas, v *view) {
	c.liveText(240, 72, 62, light, white, v.clock)
	c.text(240, 114, 38, bold, c.gpu, v.day.Format("January 2006"))
	first := v.day.AddDate(0, 0, 1-v.day.Day())
	days := first.AddDate(0, 1, -1).Day()
	const x0, y0, w = 84, 156, 52
	h := 44
	if int(first.Weekday())+days > 35 { // six weeks
		h = 38
	}
	for i := range 7 {
		c.text(x0+w*i, y0, 38, bold, gray, "SMTWTFS"[i:i+1])
	}
	for d := 1; d <= days; d++ {
		at := int(first.Weekday()) + d - 1
		x, y := x0+w*(at%7), y0+42+h*(at/7)
		col := white
		if at%7 == 0 {
			col = c.cpu
		}
		if d == v.day.Day() {
			c.disc(float64(x), float64(y)-13, 22, c.gpu)
			col = rgb(0, 0, 0)
		}
		c.text(x, y, 38, regular, col, strconv.Itoa(d))
	}
}

func drawDayRings(c *canvas, v *view) {
	h, m, s := v.seconds/43200, v.seconds/3600, v.seconds/60
	for i, r := range []struct {
		at  float64
		col rgba
	}{{h, c.cpu}, {m, c.gpu}, {s, mix(c.cpu, c.gpu, 0.5)}} {
		at := frac(r.at)
		radius := 214 - 34*i
		c.halo(240, 240, radius, 26, func(p float64) rgba {
			if p > at {
				return dim
			}
			return scale(r.col, 35+int(65*p/max(at, 0.01)), 100)
		})
		x, y := polar(240, 240, float64(radius), 360*at)
		c.disc(x, y, 13, r.col)
		c.disc(x, y, 5, white)
	}
	c.liveText(240, 256, 76, light, white, v.clock)
	c.liveText(240, 302, 40, regular, gray, v.date)
}

func drawBinary(c *canvas, v *view) {
	sec := int(v.seconds)
	digits := fmt.Sprintf("%02d%02d%02d", sec/3600, sec/60%60, sec%60)
	for i := range digits {
		x := float64(80 + 58*i + 14*(i/2))
		col := []rgba{c.cpu, c.gpu, white}[i/2]
		n := digits[i] - '0'
		for b := range []int{2, 4, 3, 4, 3, 4}[i] {
			y := 316 - 58*float64(b)
			on := c.ease(spot{i, b, 0, 0}, float64(n>>b&1))
			c.glow(x, y, 38, col, 0.5*on)
			c.disc(x, y, 19, mix(rgb(26, 29, 36), col, on))
		}
		c.liveText(int(x), 388, 60, mono, gray, digits[i:i+1])
	}
	c.liveText(240, 434, 40, regular, gray, v.date)
}

// Simple templates.

func drawThin(c *canvas, v *view) {
	for i, s := range c.sides(v) {
		sign := 2*i - 1
		c.ring(ringKey{240, 240, 230, 5, 180 - 12*sign, -156 * sign}, s.loadLevel, s.col)
		x := 240 + 88*sign
		big, small, col := s.headline()
		c.text(x, 160, 42, regular, s.col, s.name)
		c.value(x, 262, c.fit(106, 170, light, big), light, col, big)
		c.value(x, 320, 54, light, white, small)
	}
}

func drawDots(c *canvas, v *view) {
	for i, s := range c.sides(v) {
		y := 176 + 150*i
		big, small, col := s.headline()
		c.textAt(84, y, 42, bold, s.col, s.name)
		c.value(238, y, 66, bold, col, big)
		c.value(354, y, 44, regular, white, small)
		for k := range 10 {
			on := min(max(float64(s.loadLevel)/100-float64(k), 0), 1)
			c.disc(float64(92+33*k), float64(y+38), 11, mix(dim, s.col, on))
		}
	}
}

func drawBigTemp(c *canvas, v *view) {
	for i, s := range c.sides(v) {
		c.temperature(&s, 196, 206+176*i, 176, 276, bold)
		c.text(389, 200+176*i, 44, bold, s.col, s.name)
	}
	c.rect(100, 232, 280, 2, dim)
}

func drawText(c *canvas, v *view) {
	for i, s := range c.sides(v) {
		y := 212 + 100*i
		c.textAt(50, y, 50, light, s.col, s.name)
		c.value(230, y, c.fit(82, 146, light, orDash(s.temp)), light, s.heat(), orDash(s.temp))
		c.value(370, y, c.fit(66, 126, light, orDash(s.load)), light, white, orDash(s.load))
	}
}

// Templates on the picture of the user.

func drawImageClock(c *canvas, v *view) {
	c.liveText(242, 372, 112, bold, rgb(0, 0, 0), v.clock)
	c.liveText(240, 370, 112, bold, white, v.clock)
	c.liveText(240, 422, 42, bold, white, v.date)
}

func drawImageRings(c *canvas, v *view) {
	for i, s := range c.sides(v) {
		sign := 2*i - 1
		c.ring(ringKey{240, 240, 226, 16, 180 - 10*sign, -160 * sign}, s.loadLevel, s.col)
		big, _, col := s.headline()
		x := 240 + 74*sign
		c.text(x, 344, 42, bold, s.col, s.name)
		c.value(x, 410, 70, bold, col, big)
	}
}
