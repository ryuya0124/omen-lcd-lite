package main

import (
	"math"
	"strings"
)

// Every value of the PC as a needle or a filled bar. Numbers only support them.

// logPart places a value between two powers of ten, 0-1.
func logPart(x, low, high float64) float64 {
	if x <= low {
		return 0
	}
	return min(math.Log10(x/low)/math.Log10(high/low), 1)
}

// level is how full the gauge of a fact is, 0-1000.
func (v *view) level(f fact) int {
	x := v.facts[f]
	if x < 0 {
		return 0
	}
	part := 0.0
	switch f {
	case factPower:
		return v.ratio(f, factPowerLimit)
	case factRAMUsed:
		return v.part(factRAM)
	case factVRAMUsed:
		return v.part(factVRAM)
	case factCommit:
		return v.ratio(f, factCommitLimit)
	case factCached:
		return v.ratio(f, factRAMTotal)
	case factFanRPM:
		return v.part(factFan)
	case factCPUClock:
		part = v.smooth[f] / 6000
	case factClock:
		part = v.smooth[f] / 3300
	case factVideoClock:
		part = x / 3300
	case factMemClock:
		part = x / 18000
	case factDiskTemp:
		part = (x - 20) / 80
	case factDown, factUp:
		part = logPart(x, 1e3, 1e9)
	case factRead, factWrite:
		part = logPart(x, 1e4, 1e10)
	case factReceived, factSent:
		part = logPart(x, 1e7, 1e13)
	case factIOPS:
		part = logPart(x, 10, 1e6)
	case factSwitches, factInterrupts:
		part = logPart(x, 1e3, 1e6)
	case factCalls:
		part = logPart(x, 1e4, 1e7)
	case factHandles:
		part = x / 400e3
	case factThreads:
		part = x / 12e3
	case factProcesses:
		part = x / 800
	default:
		return v.part(f)
	}
	return int(1000 * min(max(part, 0), 1))
}

// meter is a half dial with a needle. The number and the name are below the hub.
func (c *canvas) meter(x, y int, r float64, level int, col rgba, name, value, unit string) {
	fx, fy := float64(x), float64(y)
	at := c.ease(spot{x, y, 0, 70}, float64(level)/1000)
	const start, sweep = -100.0, 200.0
	c.arc(fx, fy, r-6, 12, start, sweep, scale(col, 17, 100))
	c.arc(fx, fy, r-6, 12, start+sweep*0.86, sweep*0.14, scale(red, 45, 100))
	if at > 0.005 {
		c.arc(fx, fy, r-6, 12, start, sweep*at, col)
	}
	for i := range 6 {
		a := start + sweep*float64(i)/5
		x0, y0 := polar(x, y, r-16, a)
		x1, y1 := polar(x, y, r-24, a)
		c.stick(x0, y0, x1, y1, 3, 3, gray)
	}
	c.needle(fx, fy, r-16, 9, start+sweep*at, white)
	c.disc(fx, fy, 9, col)
	size := max(int(r*0.64), 46)
	c.say(x, y+14+size*7/10, size, int(2*r)-6, tech, col, "", value, unit)
	c.text(x, y+14+size*7/10+36, smallText, tech, mix(col, white, 0.2), name)
}

func (c *canvas) factMeter(v *view, x, y int, r float64, f fact, col rgba) {
	name, value, unit := v.tell(f)
	c.meter(x, y, r, v.level(f), col, name, value, unit)
}

// filled is a wide bar with the name and the number on it.
func (c *canvas) filled(x, y, w, h, level int, col rgba, f weight, name, value, unit string) {
	on := int(float64(w) * c.ease(spot{x, y, w, 71}, float64(level)/1000))
	c.rect(x, y, w, h, scale(col, 15, 100))
	c.rect(x, y, on, h, scale(col, 50, 100))
	if on > 5 {
		c.rect(x+on-5, y, 5, h, col)
	}
	size := min(h*9/10, 64)
	small := max(size*6/10, unitText)
	right := x + w - 12
	if unit != "" {
		right -= c.measure(f, small, unit)
	}
	nameSize, size := c.fitRow(right-x-26, f, name, min(max(size*8/10, smallText), 46), value, size)
	base := y + (h+size*7/10)/2
	if unit != "" {
		c.live(spot{x, y, 0, 72}, right, base, small, f, scale(white, 80, 100), unit)
		right -= 6
	}
	c.live(spot{x, y, size, 73}, right-c.measure(f, size, value), base, size, f, white, value)
	c.live(spot{x, y, nameSize, 74}, x+12, base, nameSize, f, mix(col, white, 0.55), name)
}

// band is a filled bar as wide as the round screen is there.
func (c *canvas) band(y, h, level int, col rgba, f weight, name, value, unit string) {
	half := min(chord(y), chord(y+h), 214) - 2
	c.filled(240-half, y, 2*half, h, level, col, f, name, value, unit)
}

func (c *canvas) factBand(v *view, y, h int, f fact, col rgba) {
	name, value, unit := v.tell(f)
	c.band(y, h, v.level(f), col, tech, name, value, unit)
}

// warn writes the worst alarm, and nothing while everything is normal.
func (c *canvas) warn(v *view, y, size int) {
	if text, col := v.alert(); text != "" {
		if c.measure(tech, size, text) > tellable(y, size) {
			text, _, _ = strings.Cut(text, " ")
		}
		c.liveText(240, y, size, tech, col, text)
	}
}

func drawCommand(c *canvas, v *view) {
	line := scale(c.gpu, 45, 100)
	c.liveText(240, 62, 46, tech, white, v.clock)
	for i, s := range c.sides(v) {
		x := 38 + 206*i
		c.rect(x, 78, 198, 164, hex(0x0B0F16))
		for k := range 3 {
			c.rect(x, 158+21*(k+1), 198, 1, hex(0x1C2430))
		}
		c.plot(x, 152, 198, 90, v.line(lineCPU+i), historySize, s.col)
		c.brackets(x, 78, 198, 164, 16, line)
		c.textAt(x+12, 126, 38, tech, s.col, s.name)
		c.temperature(&s, x+140, 144, 66, 104, tech)
	}
	left := []fact{factCPUClock, factRAM, factDown, factInterrupts}
	right := []fact{factPower, factVRAM, factRead, factFanRPM}
	c.factMeter(v, 160, 334, 78, left[v.page%4], c.cpu)
	c.factMeter(v, 320, 334, 78, right[v.page%4], c.gpu)
	c.warn(v, 464, 38)
}

func drawCyber(c *canvas, v *view) {
	s := c.sides(v)
	c.wash(hex(0x080410), hex(0x04101A))
	// four slanted gauges made of slabs
	lower := [2]fact{factRAM, factPower}
	if v.page%2 == 1 {
		lower = [2]fact{factVRAM, factCPUClock}
	}
	for i := range 4 {
		y, h := 46+106*i, 98.0
		if i > 1 {
			y, h = 258+82*(i-2), 74
		}
		half := min(chord(y+10), chord(y+int(h)-10)) - 4
		x, w := float64(240-half), float64(2*half)
		col, level := s[i%2].col, 0
		if i < 2 {
			level = s[i].loadLevel
		} else {
			col = []rgba{hex(0xB45CFF), hex(0x2CE8B0)}[i-2]
			level = v.level(lower[i-2])
		}
		const n = 18
		pitch := (w - 20) / n
		for k := range n {
			shade := scale(col, 16, 100)
			if k*1000 < level*n {
				shade = scale(col, 38+34*k/n, 100)
			}
			c.at(x+pitch*float64(k), float64(y), 1, 0).poly(20, 0, 20+pitch-3, 0, pitch-3, h, 0, h).fill(shade)
		}
		base := y + int(h)/2
		if i < 2 {
			c.textAt(240-half+30, base+18, 52, tech, mix(col, white, 0.6), s[i].name)
			c.temperature(&s[i], 310, base+30, 88, 150, tech)
			continue
		}
		name, value, unit := v.tell(lower[i-2])
		c.say(240, base+20, 54, 2*half-60, tech, mix(col, white, 0.6), name, value, unit)
	}
	c.warn(v, 464, 38)
	// the scan line, and a rim of light
	y := int(480 * frac(v.t*0.14))
	for i := range 22 {
		row := y - i
		if row < 0 {
			continue
		}
		pix := c.img.Pix[row*c.img.Stride : (row+1)*c.img.Stride]
		add := uint8(34 - 34*i/22)
		for k := 1; k < len(pix); k += 4 {
			pix[k] = uint8(min(int(pix[k])+int(add), 255))
			pix[k+1] = uint8(min(int(pix[k+1])+int(add), 255))
		}
	}
	for i := range 2 {
		a := 360*frac(v.t*0.05) + 180*float64(i)
		for k := range 3 {
			c.arc(240, 240, 235, 6, a+18*float64(k), 14, scale(s[i].col, 100-28*k, 100))
		}
	}
}

func drawTelemetry(c *canvas, v *view) {
	for i, s := range c.sides(v) {
		c.temperature(&s, 164+152*i, 92, 72, 142, tech)
		c.bar(112+152*i, 100, 104, 8, s.loadLevel, s.col)
	}
	pages := [4][5]fact{
		{factCPUClock, factSwitches, factInterrupts, factThreads, factKernel}, {factClock, factMemClock, factPower, factFanRPM, factMemLoad},
		{factRAMUsed, factVRAMUsed, factCommit, factCached, factHandles}, {factRead, factWrite, factDown, factUp, factIOPS},
	}
	for i, f := range pages[v.page%4] {
		c.factBand(v, 118+60*i, 54, f, []rgba{c.cpu, c.gpu, ramColor, vramColor}[v.page%4])
	}
	c.warn(v, 456, 38)
}

func drawTerminal(c *canvas, v *view) {
	col := pick(v, phosphors[:]...)
	lanes := v.lanes(16)
	step := 304 / max(len(lanes), 1)
	for i, load := range lanes {
		const top, high = 38, 72
		x := 240 - step*len(lanes)/2 + step*i
		h := int(high * c.ease(spot{i, 0, 0, 75}, float64(load)/100))
		c.rect(x+1, top, step-3, high, scale(col, 12, 100))
		c.rect(x+1, top+high-h, step-3, h, scale(col, 55+int(load)*45/100, 100))
	}
	for i, s := range c.sides(v) {
		c.band(116+72*i, 68, s.loadLevel, col, mono, strings.ToLower(s.name)+" "+orDash(s.temp), orDash(s.load), "")
	}
	c.rect(30, 257, 420, 3, scale(col, 60, 100))
	most := max(v.top[0].cpu, 1)
	for i, p := range v.top[:4] {
		if p.name == "" {
			break
		}
		y, h := 264+47*i, 43
		half := min(chord(y), chord(y+h), 210) - 2
		value := number(p.cpu, "")
		name := c.clip(mono, 38, 2*half-c.measure(mono, 38, value)-40, p.name)
		c.filled(240-half, y, 2*half, h, int(1000*math.Sqrt(p.cpu/most)), scale(col, 75, 100), mono, name, value, "")
	}
}

func drawConsole(c *canvas, v *view) {
	frame := func(x, y, w, h int, col rgba, title string) {
		c.box(x, y, w, h, scale(col, 65, 100))
		c.box(x+1, y+1, w-2, h-2, scale(col, 65, 100))
		c.rect(x+12, y-1, c.measure(mono, 38, title)+8, 4, rgb(0, 0, 0))
		c.textAt(x+16, y+13, 38, mono, col, title)
	}
	for i, s := range c.sides(v) {
		x, y := 90-64*i, 58+122*i
		w := 480 - 2*x
		c.plot(x+2, y+20, w-4, 88, v.line(lineCPU+i), historySize, scale(s.col, 75, 100))
		frame(x, y, w, 110, s.col, []string{"cpu", "gpu"}[i])
		c.textRight(x+w-14, y+68, c.fit(72, 138, mono, orDash(s.temp)), mono, s.heat(), orDash(s.temp))
	}
	green := hex(0x5CE08A)
	most := max(v.top[0].cpu, 1)
	for i, p := range v.top[:3] {
		if p.name == "" {
			break
		}
		y, h := 304+48*i, 44
		half := min(chord(y), chord(y+h), 206) - 2
		value := number(p.cpu, "")
		name := c.clip(mono, 38, 2*half-c.measure(mono, 39, value)-40, p.name)
		c.filled(240-half, y, 2*half, h, int(1000*math.Sqrt(p.cpu/most)), green, mono, name, value, "")
	}
}

func drawProcesses(c *canvas, v *view) {
	s := c.sides(v)[0]
	c.temperature(&s, 170, 92, 66, 140, tech)
	c.usage(&s, 312, 92, 64, 140, tech)
	most := max(v.top[0].cpu, 1)
	for i, p := range v.top[:4] {
		if p.name == "" {
			break
		}
		y, h := 106+82*i, 76
		half := min(chord(y), chord(y+h), 222) - 2
		// a race of bars
		part := math.Sqrt(p.cpu / most)
		value := number(p.cpu, "")
		name := c.clip(tech, 46, 2*half-c.measure(tech, 64, value)-40, p.name)
		c.filled(240-half, y, 2*half, h, int(1000*part), mix(c.gpu, s.col, part), tech, name, value, "")
	}
}

func drawSpider(c *canvas, v *view) {
	s := c.sides(v)
	axes := [6]struct {
		name, value string
		level       int
		col         rgba
	}{
		{"CPU", orDash(v.cpuLoad), v.cpuLoadLevel, s[0].col}, {"GPU", orDash(v.gpuLoad), v.gpuLoadLevel, s[1].col}, {"PWR", number(v.facts[factPower], ""), v.ratio(factPower, factPowerLimit), amber},
		{"VRAM", number(v.facts[factVRAM], ""), v.part(factVRAM), vramColor}, {"RAM", number(v.facts[factRAM], ""), v.part(factRAM), ramColor}, {"DISK", number(v.facts[factBusy], ""), v.part(factBusy), hex(0xC08CFF)},
	}
	const r = 122
	c.still(func() {
		for i := 4; i > 0; i-- {
			for _, inner := range [2]float64{0, 1.6} {
				p := c.at(240, 240, 1, 0)
				for k := range 6 {
					x, y := polar(0, 0, float64(r*i)/4-inner, 60*float64(k)-30)
					p.add(min(k, 1), x, y)
				}
				p.fill([]rgba{hex(0x4A5466), hex(0x0A0C10 + uint32(i%2)*0x060709)}[int(min(inner, 1))])
			}
		}
		for k := range 6 {
			x, y := polar(240, 240, r, 60*float64(k)-30)
			c.stick(240, 240, x, y, 1.5, 1.5, hex(0x4A5466))
		}
	})
	points := make([]float64, 0, 12)
	for k, a := range axes {
		at := c.ease(spot{k, 0, 0, 76}, float64(a.level)/1000)
		x, y := polar(0, 0, 8+(r-8)*at, 60*float64(k)-30)
		points = append(points, x, y)
	}
	// each part of the area has the colors of its two axes
	for k, a := range axes {
		n := (k*2 + 2) % 12
		c.at(240, 240, 1, 0).poly(0, 0, points[2*k], points[2*k+1], points[n], points[n+1]).fill(fade(mix(a.col, axes[(k+1)%6].col, 0.5), 0.55))
	}
	for k, a := range axes {
		n := (k*2 + 2) % 12
		x, y := 240+points[2*k], 240+points[2*k+1]
		c.stick(x, y, 240+points[n], 240+points[n+1], 5, 5, mix(a.col, axes[(k+1)%6].col, 0.5))
		c.glow(x, y, 20, a.col, 0.7)
		c.disc(x, y, 7, white)
	}
	labelRadius := 180.0
	if c.selection != nil {
		labelRadius = 172
	}
	for k, a := range axes {
		tx, ty := polar(240, 240, labelRadius, 60*float64(k)-30)
		x, name, value := int(tx), int(ty)-19, int(ty)+26
		if k > 2 && k < 5 {
			name, value = int(ty)+38, int(ty)+1
		}
		text := strings.TrimSuffix(a.value, "%")
		c.text(x, name, 38, tech, a.col, a.name)
		c.liveText(x, value, c.fit(60, 104, tech, text), tech, white, text)
	}
}

// lab is the common frame of the two analysis panels: a ring, a graph, and two
// needles that change their subject.
func (c *canvas) lab(v *view, s side, lines [2]int, pages ...[2]fact) {
	c.ring(ringKey{240, 240, 231, 10, 235, 250}, s.loadLevel, s.col)
	c.text(240, 60, 44, tech, s.col, s.name)
	c.temperature(&s, 154, 134, 82, 160, tech)
	c.usage(&s, 318, 134, 72, 160, tech)
	c.rect(40, 146, 400, 100, hex(0x0D1015))
	for i := range 3 {
		c.rect(40, 146+25*(i+1), 400, 1, hex(0x20252E))
	}
	c.plot(40, 146, 400, 100, v.line(lines[0]), historySize, s.col)
	c.trace(40, 150, 400, 92, 4, amber, v.line(lines[1]))
	now := pages[v.page%len(pages)]
	c.factMeter(v, 156, 336, 76, now[0], s.col)
	c.factMeter(v, 324, 336, 76, now[1], amber)
	c.warn(v, 464, 38)
}

func drawCPULab(c *canvas, v *view) {
	c.lab(v, c.sides(v)[0], [2]int{lineCPU, lineCPUTemp},
		[2]fact{factCPUClock, factInterrupts}, [2]fact{factSwitches, factCalls}, [2]fact{factRAMUsed, factCommit}, [2]fact{factThreads, factKernel})
}

func drawGPULab(c *canvas, v *view) {
	c.lab(v, c.sides(v)[1], [2]int{lineGPU, linePower},
		[2]fact{factClock, factPower}, [2]fact{factVRAMUsed, factFanRPM}, [2]fact{factMemClock, factMemLoad}, [2]fact{factEncoder, factDecoder})
}

func drawTiles(c *canvas, v *view) {
	m := c.meters(v)
	down, unit := speed(v.facts[factDown])
	for i := range 6 {
		x, y := 50+194*(i%2), 58+124*(i/2)
		name, value, sign, col, level := "NET", down, unit, hex(0xC08CFF), v.level(factDown)
		if i < 4 {
			name, value, sign, col, level = m[i].name, m[i].value, "", m[i].col, m[i].level
		} else if i == 5 {
			name, value, sign, col, level = "POWER", number(v.facts[factPower], ""), "W", hex(0xFF8CB8), v.level(factPower)
		}
		// the tile fills from below
		h := int(118 * c.ease(spot{i, 0, 0, 77}, float64(level)/1000))
		c.rect(x, y, 186, 118, scale(col, 15, 100))
		c.rect(x, y+118-h, 186, h, scale(col, 48, 100))
		if h > 4 {
			c.rect(x, y+118-h, 186, 4, col)
		}
		size := 60
		if i == 4 {
			size = 46
		}
		label := y + 44
		base := y + 102 - 4*(i/4)
		// 最下段では幅の広い書体の単位が円の端にかからないようにする。
		if c.selection != nil && i >= 4 {
			label -= 6
			base -= 10
		}
		c.text(x+93, label, 40, bold, mix(col, white, 0.5), name)
		c.say(x+93, base, size, 172, bold, white, "", value, sign)
	}
}

func drawQuarters(c *canvas, v *view) {
	// each quarter grows from the center
	for i, s := range c.sides(v) {
		for k, level := range [2]int{s.tempLevel, s.loadLevel} {
			start := []float64{270, 0, 180, 90}[2*k+i]
			col := []rgba{mix(s.col, white, 0.12), s.col}[k]
			c.arc(240, 240, 117, 234, start, 90, scale(col, 15, 100))
			r := 234 * math.Sqrt(c.ease(spot{i, k, 0, 78}, float64(level)/1000))
			if r > 2 {
				c.arc(240, 240, r/2, r, start, 90, scale(col, 48, 100))
				c.arc(240, 240, r-3, min(6, r), start, 90, col)
			}
		}
	}
	c.rect(237, 0, 6, 480, rgb(0, 0, 0))
	c.rect(0, 237, 480, 6, rgb(0, 0, 0))
	for i, s := range c.sides(v) {
		x := 142 + 196*i
		c.unit = white
		c.text(x+12-24*i, 108, 44, bold, mix(s.col, white, 0.6), s.name)
		c.value(x, 200, 90, bold, white, orDash(s.temp))
		c.value(x, 330, 80, bold, white, orDash(s.load))
		c.text(x+12-24*i, 392, 44, bold, mix(s.col, white, 0.6), s.name)
	}
}

// detail is one processor with a ring, two needles and a bar.
func (c *canvas) detail(v *view, s side, facts [2]fact, below fact, name string, col rgba) {
	c.ring(ringKey{240, 240, 226, 16, 235, 250}, s.loadLevel, s.col)
	c.text(240, 71, 42, bold, s.col, s.name)
	c.value(162, 142, 76, bold, s.heat(), orDash(s.temp))
	c.value(316, 142, 68, bold, white, orDash(s.load))
	c.factMeter(v, 142, 254, 88, facts[0], s.col)
	c.factMeter(v, 338, 254, 88, facts[1], amber)
	_, value, unit := v.tell(below)
	c.band(364, 58, v.level(below), col, tech, name, value, unit)
}

func drawGPUDetail(c *canvas, v *view) {
	c.detail(v, c.sides(v)[1], [2]fact{factPower, factClock}, factVRAMUsed, "VRAM", vramColor)
}

func drawCPUDetail(c *canvas, v *view) {
	c.detail(v, c.sides(v)[0], [2]fact{factCPUClock, factThreads}, factRAMUsed, "RAM", ramColor)
}

func drawSystem(c *canvas, v *view) {
	c.band(48, 70, v.part(factDisk), hex(0x8CA0FF), tech, "DISK", number(v.facts[factDisk], "%"), "")
	for i, s := range c.sides(v) {
		c.band(124+76*i, 70, s.loadLevel, s.col, tech, s.name+" "+orDash(s.temp), orDash(s.load), "")
	}
	c.band(276, 70, v.part(factRAM), ramColor, tech, "RAM", number(v.facts[factRAM], "%"), "")
	_, value, unit := v.tell(factDown)
	c.band(352, 60, v.level(factDown), hex(0xC08CFF), tech, "NET", value, unit)
}
