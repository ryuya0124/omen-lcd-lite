package main

import (
	"math"
	"strconv"
	"strings"
)

func drawCommand(c *canvas, v *view) {
	s := c.sides(v)
	line := scale(c.gpu, 45, 100)
	c.liveText(240, 46, 30, tech, white, v.clock)
	name, col := v.alert()
	c.liveText(240, 76, 24, tech, col, name)
	for i := range 2 {
		x := 56 + 188*i
		c.rect(x, 88, 180, 112, hex(0x0B0F16))
		c.plot(x, 144, 180, 56, v.line(lineCPU+i), historySize, s[i].col)
		c.brackets(x, 88, 180, 112, 14, line)
		c.textAt(x+8, 146, 22, tech, s[i].col, s[i].name)
		c.textRight(x+82, 120, 32, tech, s[i].heat(), orDash(s[i].temp))
		c.textRight(x+172, 120, 32, tech, white, orDash(s[i].load))
	}
	c.rect(16, 206, 448, 94, hex(0x0B0F16))
	c.brackets(16, 206, 448, 94, 14, line)
	for i, f := range []fact{factCPUClock, factClock, factPower, factFanRPM, factDiskTemp, factIOPS} {
		x := 26 + 220*(i%2)
		c.fact(v, x, x+208, 231+29*(i/2), 24, tech, gray, f)
	}
	for i, k := range []int{lineDown, lineRead} {
		x := 52 + 192*i
		c.rect(x, 306, 184, 70, hex(0x0B0F16))
		c.plot(x, 336, 184, 40, v.line(k), historySize, []rgba{c.gpu, amber}[i])
		c.brackets(x, 306, 184, 70, 14, line)
		c.fact(v, x+8, x+176, 331, 23, tech, gray, []fact{factDown, factRead}[i])
	}
	for i, f := range []fact{factRAM, factVRAM} {
		y := 382 + 30*i
		half := chord(y+24) - 4
		c.textAt(240-half, y+21, 24, tech, gray, []string{"RAM", "VRAM"}[i])
		c.leds(240-half+70, y+3, 2*half-138, 19, 20-7*i, v.part(f), traffic)
		c.textRight(240+half, y+22, 26, tech, white, number(v.facts[f], "%"))
	}
}

func drawCyber(c *canvas, v *view) {
	s := c.sides(v)
	slab := func(x, y, w, h float64, col rgba) {
		c.at(x, y, 1, 0).poly(16, 0, w, 0, w-16, h, 0, h).fill(col)
	}
	c.wash(hex(0x080410), hex(0x04101A))
	for i := range 2 {
		y := 64 + 92*float64(i)
		x := 58 - 36*i
		wide := 364 + 72*float64(i)
		slab(float64(x), y, wide, 84, scale(s[i].col, 17, 100))
		if w := wide * s[i].part(); w > 34 {
			slab(float64(x), y+70, w, 14, s[i].col)
		}
		c.textAt(x+28, int(y)+32, 30, tech, s[i].col, s[i].name)
		c.left(x+22, int(y)+60, 25, tech, gray, ghz([]float64{v.facts[factCPUClock], v.facts[factClock]}[i])+"G")
		c.value(210, int(y)+57, 60, tech, s[i].heat(), orDash(s[i].temp))
		c.value(342, int(y)+57, 58, tech, white, orDash(s[i].load))
	}
	for i, f := range []fact{factDown, factRead, factRAMUsed, factVRAMUsed, factPower, factFanRPM} {
		row := i / 2
		w := []int{222, 214, 194}[row]
		x, y := 240-w+w*(i%2), 250+44*row
		slab(float64(x), float64(y), float64(w-4), 40, []rgba{hex(0x181426), hex(0x10202C)}[(i+row)%2])
		name, value, unit := v.tell(f)
		c.entry(x+18, x+w-16, y+29, 25, tech, []rgba{c.cpu, c.gpu}[i%2], name, value, unit)
	}
	name, col := v.alert()
	c.liveText(240, 412, 26, tech, col, name)
	c.liveText(240, 442, 22, tech, gray, "UP "+v.uptime())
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
	s := c.sides(v)
	for i := range 2 {
		c.liveText(240, 50+36*i, 32, tech, s[i].col, s[i].name+" "+orDash(s[i].temp)+" "+orDash(s[i].load))
	}
	list := []fact{
		factCPUClock, factClock, factSwitches, factMemClock, factInterrupts, factPower, factThreads, factFanRPM, factKernel, factMemLoad,
		factRAMUsed, factVRAMUsed, factRead, factDown, factWrite, factUp, factIOPS, factDiskTemp,
	}
	for i, f := range list {
		row := i / 2
		y := 118 + 34*row
		half := min(chord(y-18), chord(y+4), 226) - 4
		x0, x1, col := 240-half, 234, s[0].col
		if i%2 == 1 {
			x0, x1, col = 246, 240+half, s[1].col
		}
		if row%2 == 0 {
			c.rect(x0-3, y-23, x1-x0+6, 31, hex(0x12151C))
		}
		c.fact(v, x0, x1, y, 24, tech, scale(col, 85, 100), f)
	}
	name, col := v.alert()
	c.liveText(240, 428, 24, tech, col, name)
}

func drawTimeline(c *canvas, v *view) {
	s := c.sides(v)
	rows := []struct {
		name, value string
		line        int
		col         rgba
	}{
		{"CPU", orDash(v.cpuLoad), lineCPU, s[0].col}, {"CPU", orDash(v.cpuTemp), lineCPUTemp, s[0].col}, {"GPU", orDash(v.gpuLoad), lineGPU, s[1].col}, {"GPU", orDash(v.gpuTemp), lineGPUTemp, s[1].col},
		{"PWR", number(v.facts[factPower], "W"), linePower, amber}, {"NET", "", lineDown, hex(0xC08CFF)},
	}
	for i, r := range rows {
		y := 48 + 65*i
		half := min(chord(y), chord(y+60)) - 2
		x := 240 - half
		c.rect(x, y, 2*half, 60, hex(0x0D1015))
		c.plot(x+72, y+2, 2*half-164, 58, v.line(r.line), historySize, r.col)
		c.rect(x, y, 4, 60, r.col)
		c.textAt(x+11, y+39, 26, tech, r.col, r.name)
		if r.line == lineDown {
			value, unit := speed(v.facts[factDown])
			c.textRight(240+half-6, y+32, 34, tech, white, value)
			c.textRight(240+half-6, y+54, 22, tech, gray, unit)
			continue
		}
		c.textRight(240+half-6, y+43, 38, tech, white, r.value)
	}
}

func drawLabScope(c *canvas, v *view) {
	const x, y, w, h = 58, 98, 364, 240
	c.still(func() {
		c.rect(x, y, w, h, hex(0x04100C))
		for i := range 11 {
			c.rect(x+w*i/10, y, 1, h, hex(0x17302A))
		}
		for i := range 9 {
			c.rect(x, y+h*i/8, w, 1, hex(0x17302A))
		}
		for i := range 51 {
			c.rect(x+w*i/50, y+h/2-3, 1, 7, hex(0x2A5046))
		}
		c.box(x-1, y-1, w+2, h+2, hex(0x50605C))
	})
	s := c.sides(v)
	cols := [4]rgba{hex(0xFFE04A), hex(0x40E8FF), hex(0xFF62C8), hex(0x5CFF7A)}
	for i, k := range []int{linePower, lineGPUTemp, lineGPU, lineCPU} {
		c.trace(x+2, y+6, w-4, h-12, 3.2, cols[3-i], v.line(k))
	}
	list := [4][2]string{{"CPU", orDash(s[0].load)}, {"GPU", orDash(s[1].load)}, {"GPU", orDash(s[1].temp)}, {"PWR", number(v.facts[factPower], "W")}}
	for i, l := range list {
		cx, cy := 105+90*i, 366
		c.round(cx-43, cy-20, 86, 60, 6, scale(cols[i], 22, 100))
		c.text(cx, cy+2, 24, tech, cols[i], l[0])
		c.liveText(cx, cy+33, 32, tech, white, l[1])
	}
	c.liveText(240, 54, 28, tech, white, "GPU "+ghz(v.facts[factClock])+" GHz")
	c.liveText(240, 86, 26, tech, gray, "CPU "+orDash(s[0].temp)+"   FAN "+number(v.facts[factFan], "%"))
	c.liveText(240, 438, 24, tech, gray, "PCIe "+v.link())
}

func drawVitals(c *canvas, v *view) {
	s := c.sides(v)
	bump := func(p, at, width, high float64) float64 {
		d := (p - at) / width
		return high * math.Exp(-d*d)
	}
	const x0, x1 = 26, 296
	cols := [4]rgba{hex(0x40FF70), hex(0x48D8FF), hex(0xFFE050), hex(0xFF70B0)}
	waves := [4]func(p float64) float64{
		func(p float64) float64 { // the heart
			return bump(p, 0.2, 0.03, 0.14) - bump(p, 0.29, 0.012, 0.16) + bump(p, 0.32, 0.014, 1) - bump(p, 0.35, 0.014, 0.26) + bump(p, 0.55, 0.05, 0.24)
		},
		func(p float64) float64 { return bump(p, 0.3, 0.11, 0.9) + bump(p, 0.55, 0.1, 0.42) },
		func(p float64) float64 { return 0.45 + 0.4*wave(p) },
		func(p float64) float64 { return bump(p, 0.35, 0.05, 0.8) - bump(p, 0.5, 0.06, 0.3) + 0.15 },
	}
	turns := [4]float64{v.spin[0] * 2, v.spin[1] * 2, frac(v.t * 0.25), frac(v.t * 0.5)}
	names := [4]string{"CPU " + orDash(s[0].load), "GPU " + orDash(s[1].load), "GPU W", "DISK %"}
	big := [4]string{orDash(s[0].temp), orDash(s[1].temp), number(v.facts[factPower], ""), number(v.facts[factBusy], "")}
	for i := range waves {
		y := 34 + 88*i
		inset := max(240-chord(y), 240-chord(y+84)) + 2
		if i > 0 {
			c.rect(inset, y, 480-2*inset, 1, hex(0x20262E))
		}
		amp := 50.0
		if i == 2 {
			amp = 50 * float64(v.ratio(factPower, factPowerLimit)) / 1000
		}
		if i == 3 {
			amp = 12 + 38*float64(v.part(factBusy))/1000
		}
		c.curve(max(x0, inset), x1, 3.2, cols[i], func(px int) float64 {
			p := frac(float64(px-x0)/135 + turns[i])
			return float64(y) + 74 - amp*waves[i](p)
		})
		at := max(x0, inset)
		if i == 0 {
			at = 162
		}
		c.live(spot{i, 0, 0, 21}, at+2, y+24, 24, tech, cols[i], names[i])
		c.live(spot{i, 0, 0, 20}, 304-16*(1-min(i, 1)), y+66, 58, tech, cols[i], big[i])
	}
	c.fact(v, 76, 232, 412, 24, tech, gray, factRAM)
	c.fact(v, 248, 392, 412, 24, tech, gray, factVRAM)
	name, col := v.alert()
	c.liveText(240, 442, 24, tech, col, name)
}

func cut(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return s
}

func drawTerminal(c *canvas, v *view) {
	col := pick(v, phosphors[:]...)
	low := scale(col, 65, 100)
	for i, s := range c.sides(v) {
		c.liveText(240, 52+28*i, 28, mono, []rgba{col, low}[i], []string{"cpu ", "gpu "}[i]+orDash(s.temp)+" "+orDash(s.load))
	}
	lanes := v.lanes(16)
	step := 344 / max(len(lanes), 1)
	for i, load := range lanes {
		h := 58 * int(load) / 100
		x := 240 - step*len(lanes)/2 + step*i
		c.rect(x+1, 94, step-3, 58, scale(col, 12, 100))
		c.rect(x+1, 152-h, step-3, h, scale(col, 55+int(load)*45/100, 100))
	}
	for i, m := range []struct {
		name  string
		level int
		text  string
	}{{"Mem", v.part(factRAM), gb(v.facts[factRAMUsed]) + "G"}, {"Gpu", v.part(factVRAM), gb(v.facts[factVRAMUsed]) + "G"}} {
		y := 160 + 29*i
		half := chord(y) - 8
		c.textAt(240-half, y+20, 25, mono, low, m.name)
		c.leds(240-half+52, y+2, 2*half-148, 20, 30, m.level, plainColor(col))
		c.textRight(240+half, y+21, 25, mono, col, m.text)
	}
	c.rect(10, 220, 460, 30, scale(col, 70, 100))
	black := rgb(0, 0, 0)
	c.textAt(28, 243, 25, mono, black, "PROGRAM")
	c.textAt(264, 243, 25, mono, black, "CPU%")
	c.textAt(374, 243, 25, mono, black, "GB")
	for i, p := range v.top[:5] {
		y := 278 + 31*i
		half := chord(y+3) - 6
		if p.name == "" {
			continue
		}
		x := max(240-half, 28)
		c.left(x, y, 26, mono, col, cut(p.name, (258-x)/15))
		c.textRight(320, y, 26, mono, white, number(p.cpu, ""))
		c.textRight(min(414, 240+half), y, 26, mono, col, gb(p.memory))
	}
	c.liveText(240, 440, 25, mono, low, "up "+v.uptime())
}

func drawConsole(c *canvas, v *view) {
	s := c.sides(v)
	frame := func(x, y, w, h int, col rgba, title string) {
		c.box(x, y, w, h, scale(col, 65, 100))
		n := c.measure(mono, 22, title)
		c.rect(x+10, y-1, n+8, 3, rgb(0, 0, 0))
		c.textAt(x+14, y+7, 22, mono, col, title)
	}
	frame(100, 56, 280, 96, s[0].col, "cpu")
	c.plot(102, 84, 130, 66, v.line(lineCPU), historySize, s[0].col)
	c.entry(240, 372, 88, 26, mono, gray, "T", orDash(s[0].temp), "")
	c.entry(240, 372, 114, 26, mono, gray, "U", orDash(s[0].load), "")
	c.entry(240, 372, 140, 26, mono, gray, "F", ghz(v.facts[factCPUClock]), "G")
	frame(26, 166, 210, 106, s[1].col, "gpu")
	c.plot(28, 214, 206, 56, v.line(lineGPU), historySize, s[1].col)
	c.liveText(131, 205, 28, mono, white, orDash(s[1].temp)+" "+orDash(s[1].load))
	frame(244, 166, 210, 106, ramColor, "mem")
	for i, f := range []fact{factRAM, factVRAM} {
		y := 199 + 42*i
		c.textAt(254, y, 24, mono, gray, []string{"ram", "vram"}[i])
		c.textRight(444, y, 26, mono, white, number(v.facts[f], "%"))
		c.leds(254, y+7, 190, 12, 26, v.part(f), traffic)
	}
	purple := hex(0xC08CFF)
	frame(42, 286, 132, 98, purple, "net")
	c.plot(44, 346, 128, 36, v.line(lineDown), historySize, purple)
	_, value, unit := v.tell(factDown)
	c.entry(50, 168, 319, 26, mono, gray, "", value, "")
	c.liveText(108, 342, 22, mono, gray, unit)
	frame(182, 286, 250, 124, hex(0x5CE08A), "proc")
	for i, p := range v.top[:4] {
		if p.name == "" {
			break
		}
		y := 317 + 28*i
		c.left(192, y, 24, mono, white, cut(p.name, 12))
		c.textRight(min(424, 238+chord(y)), y, 24, mono, hex(0x5CE08A), number(p.cpu, ""))
	}
	c.liveText(240, 442, 24, mono, gray, number(v.facts[factPower], "W")+" "+number(v.facts[factFan], "%"))
}

func drawProcesses(c *canvas, v *view) {
	s := c.sides(v)[0]
	c.text(240, 46, 24, tech, s.col, "TOP CPU")
	c.liveText(240, 84, 34, tech, white, orDash(s.load)+"  "+orDash(s.temp)+"  "+ghz(v.facts[factCPUClock])+"G")
	most := max(v.top[0].cpu, 1)
	for i, p := range v.top[:5] {
		y := 98 + 61*i
		half := min(chord(y), chord(y+56), 222) - 2
		x := 240 - half
		c.rect(x, y, 2*half, 56, hex(0x101319))
		if p.name == "" {
			continue
		}
		part := c.ease(spot{i, 0, 0, 30}, math.Sqrt(p.cpu/most))
		c.rect(x, y+49, int(float64(2*half)*part), 7, mix(c.gpu, s.col, part))
		c.text(x+18, y+37, 34, tech, scale(s.col, 100-11*i, 100), strconv.Itoa(i+1))
		c.left(x+38, y+35, 27, tech, white, cut(p.name, 2*half/28))
		c.textRight(240+half-74, y+36, 32, tech, white, number(p.cpu, ""))
		c.textRight(240+half-6, y+35, 25, tech, gray, gb(p.memory)+"G")
	}
	c.fact(v, 92, 232, 426, 24, tech, gray, factProcesses)
	c.fact(v, 248, 388, 426, 24, tech, gray, factRAM)
}

func drawSpider(c *canvas, v *view) {
	s := c.sides(v)
	axes := [6]struct {
		name, value string
		level       int
	}{
		{"CPU", orDash(v.cpuLoad), v.cpuLoadLevel}, {"GPU", orDash(v.gpuLoad), v.gpuLoadLevel}, {"PWR", number(v.facts[factPower], "W"), v.ratio(factPower, factPowerLimit)},
		{"VRAM", number(v.facts[factVRAM], "%"), v.part(factVRAM)}, {"RAM", number(v.facts[factRAM], "%"), v.part(factRAM)}, {"DISK", number(v.facts[factBusy], "%"), v.part(factBusy)},
	}
	const r = 142
	c.still(func() {
		for i := 5; i > 0; i-- {
			for _, inner := range [2]float64{0, 1.6} {
				p := c.at(240, 240, 1, 0)
				for k := range 6 {
					x, y := polar(0, 0, float64(r*i)/5-inner, 60*float64(k)-30)
					p.add(min(k, 1), x, y)
				}
				p.fill([]rgba{hex(0x3A4250), hex(0x0A0C10 + uint32(i%2)*0x040507)}[int(min(inner, 1))])
			}
		}
		for k := range 6 {
			x, y := polar(240, 240, r, 60*float64(k)-30)
			c.stick(240, 240, x, y, 1.5, 1.5, hex(0x3A4250))
		}
	})
	points := make([]float64, 0, 12)
	for k, a := range axes {
		x, y := polar(0, 0, 8+(r-8)*float64(a.level)/1000, 60*float64(k)-30)
		points = append(points, x, y)
	}
	c.at(240, 240, 1, 0).poly(points...).fill(fade(mix(s[0].col, s[1].col, 0.5), 0.42))
	for k, a := range axes {
		n := (k*2 + 2) % 12
		x, y := 240+points[2*k], 240+points[2*k+1]
		col := mix(s[0].col, s[1].col, float64(k%3)/2)
		c.stick(x, y, 240+points[n], 240+points[n+1], 4, 4, col)
		c.disc(x, y, 6, white)
		tx, ty := polar(240, 240, 190, 60*float64(k)-30)
		c.text(int(tx), int(ty)-6, 26, tech, col, a.name)
		c.liveText(int(tx), int(ty)+28, 36, tech, white, a.value)
	}
	for i := range 2 {
		c.value(240, 226+68*i, 54, tech, s[i].heat(), orDash(s[i].temp))
	}
	c.liveText(240, 48, 28, tech, gray, ghz(v.facts[factCPUClock])+" GHz")
	c.liveText(240, 448, 28, tech, gray, ghz(v.facts[factClock])+" GHz")
}

func drawSonar(c *canvas, v *view) {
	col := pick(v, phosphors[:]...)
	c.still(func() {
		c.disc(240, 240, 238, scale(col, 8, 100))
		for i := range 4 {
			c.halo(240, 240, 226-46*i, 2, plainColor(scale(col, 32, 100)))
		}
		for i := range 36 {
			x0, y0 := polar(240, 240, 238, 10*float64(i))
			x1, y1 := polar(240, 240, 228-float64(1-min(i%3, 1))*6, 10*float64(i))
			c.stick(x0, y0, x1, y1, 2, 2, scale(col, 60, 100))
		}
		c.rect(14, 239, 452, 1, scale(col, 25, 100))
		c.rect(239, 14, 1, 452, scale(col, 25, 100))
	})
	at := frac(v.t * 0.25)
	c.beam(240, 240, 226, col, func(p float64) float64 {
		d := frac(at - p)
		return 0.45 * max(0, 1-d*4) * max(0, 1-d*4)
	})
	x, y := polar(240, 240, 226, 360*at)
	c.stick(240, 240, x, y, 2.5, 2.5, col)
	lanes := v.lanes(16)
	for i, load := range lanes {
		a := (float64(i) + 0.5) / float64(len(lanes))
		// busier threads are closer
		k := c.ease(spot{i, 0, 0, 31}, float64(load)/100)
		x, y := polar(240, 240, 212-92*k, 360*a)
		seen := 0.3 + 0.7*math.Pow(1-frac(at-a), 2)
		c.glow(x, y, 20+18*k, col, seen*(0.4+0.6*k))
		c.disc(x, y, 4+6*k, mix(scale(col, 40, 100), white, seen*(0.4+0.5*k)))
	}
	c.disc(240, 240, 96, scale(col, 7, 100))
	c.halo(240, 240, 96, 2, plainColor(scale(col, 60, 100)))
	c.value(240, 216, 58, tech, white, orDash(v.cpuLoad))
	c.liveText(240, 256, 38, tech, col, orDash(v.cpuTemp))
	c.liveText(240, 286, 27, tech, col, ghz(v.facts[factCPUClock])+" GHz")
	c.liveText(240, 315, 24, tech, scale(col, 75, 100), "GPU "+orDash(v.gpuTemp))
}

func drawHoneycomb(c *canvas, v *view) {
	const r = 51.0
	hex6 := func(x, y, size float64, col rgba) {
		p := c.at(x, y, size, 0)
		for k := range 6 {
			px, py := polar(0, 0, 1, 60*float64(k))
			p.add(min(k, 1), px, py)
		}
		p.fill(col)
	}
	places := make([][2]float64, 0, 19)
	for ring := range 3 {
		if ring == 0 {
			places = append(places, [2]float64{240, 240})
			continue
		}
		for k := range 6 * ring {
			ax, ay := polar(0, 0, 1.732*r*float64(ring), 30+60*float64(k/ring))
			bx, by := polar(0, 0, 1.732*r*float64(ring), 90+60*float64(k/ring))
			t := float64(k%ring) / float64(ring)
			places = append(places, [2]float64{240 + ax + (bx-ax)*t, 240 + ay + (by-ay)*t})
		}
	}
	lanes := v.lanes(16)
	for i, p := range places {
		x, y := p[0], p[1]
		if i == 0 {
			hex6(x, y, r-2, hex(0x2A2F3A))
			hex6(x, y, r-5, hex(0x08090C))
			c.liveText(240, 236, 30, tech, c.cpu, orDash(v.cpuLoad))
			c.liveText(240, 268, 30, tech, white, orDash(v.cpuTemp))
			continue
		}
		name, value, k := "", "", -1.0
		switch n := i - 1; {
		case n < len(lanes):
			value, k = strconv.Itoa(int(lanes[n])), float64(lanes[n])/100
		case n == 16:
			name, value, k = "RAM", number(v.facts[factRAM], ""), float64(v.part(factRAM))/1000
		case n == 17:
			name, value, k = "GPU", orDash(v.gpuTemp), float64(v.gpuLoadLevel)/1000
		}
		if k < 0 {
			hex6(x, y, r-2, hex(0x101319))
			continue
		}
		k = c.ease(spot{i, 0, 0, 32}, k)
		col := c.thermal(k)
		hex6(x, y, r-2, mix(col, white, 0.25))
		hex6(x, y, r-5, scale(col, 72, 100))
		if name == "" {
			c.liveText(int(x), int(y)+15, 42, tech, white, value)
			continue
		}
		c.text(int(x), int(y)-6, 23, tech, mix(col, white, 0.75), name)
		c.liveText(int(x), int(y)+27, 34, tech, white, value)
	}
}

func drawCoreMap(c *canvas, v *view) {
	const cols, w = 88, 4
	n := min(max(v.threads, 1), 16)
	h := 224 / n
	x0, y0 := 72, 126
	var shades [101]rgba
	for i := range shades {
		shades[i] = c.thermal(float64(i) / 100)
	}
	join := max((v.threads+n-1)/n, 1)
	for row := range n {
		y := y0 + row*h
		if row%4 == 0 {
			c.textRight(x0-8, y+20, 24, tech, gray, strconv.Itoa(row*join))
		}
		for k := range cols {
			load := uint8(0)
			if v.history != nil {
				for j := row * join; j < min(row*join+join, v.threads); j++ {
					load = max(load, v.history[historySize-cols+k].cores[j])
				}
			}
			c.rect(x0+w*k, y, w, h-1, shades[min(load, 100)])
		}
	}
	s := c.sides(v)[0]
	c.text(240, 46, 24, tech, s.col, "CPU THREADS")
	c.liveText(240, 98, 48, tech, white, orDash(s.load)+"  "+orDash(s.temp))
	c.fact(v, 76, 234, 382, 24, tech, gray, factCPUClock)
	c.fact(v, 246, 404, 382, 24, tech, gray, factSwitches)
	c.fact(v, 104, 234, 413, 24, tech, gray, factKernel)
	c.fact(v, 246, 382, 413, 24, tech, gray, factThreads)
	c.liveText(240, 444, 24, tech, gray, "UP "+v.uptime())
}

func drawCoreTower(c *canvas, v *view) {
	lanes := v.lanes(32)
	n := max(len(lanes), 1)
	step := 368 / n
	x0 := 240 - step*n/2
	for i, load := range lanes {
		x := x0 + step*i
		const top, bottom = 122, 342
		level := int(1000 * c.ease(spot{i, 0, 0, 33}, float64(load)/100))
		c.leds(x+1, top, step-3, bottom-top, 18, level, traffic)
		if i%max(n/4, 1) == 0 {
			c.textAt(x+1, bottom+23, 24, tech, gray, strconv.Itoa(i))
		}
	}
	s := c.sides(v)[0]
	c.text(240, 46, 24, tech, s.col, "CPU THREADS")
	c.liveText(240, 98, 50, tech, white, orDash(s.load)+"  "+orDash(s.temp))
	c.fact(v, 88, 234, 396, 24, tech, gray, factCPUClock)
	c.fact(v, 246, 392, 396, 24, tech, gray, factThreads)
	c.fact(v, 160, 320, 430, 24, tech, gray, factSwitches)
}

// lab is the common frame of the two analysis panels.
func (c *canvas) lab(v *view, s side, lines [2]int, clock fact, list []fact) {
	c.ring(ringKey{240, 240, 231, 10, 225, 270}, s.loadLevel, s.col)
	c.text(240, 46, 26, tech, s.col, s.name)
	c.value(126, 104, 56, tech, s.heat(), orDash(s.temp))
	c.value(238, 104, 54, tech, white, orDash(s.load))
	c.liveText(352, 104, 42, tech, white, ghz(v.facts[clock]))
	c.rect(50, 116, 380, 80, hex(0x0D1015))
	for i := range 3 {
		c.rect(50, 116+80*(i+1)/4, 380, 1, hex(0x20252E))
	}
	c.plot(50, 116, 380, 80, v.line(lines[0]), historySize, s.col)
	c.trace(50, 120, 380, 72, 3, amber, v.line(lines[1]))
	for i, f := range list {
		y := 224 + 32*(i/2)
		half := min(chord(y), 216) - 12
		if i%2 == 0 {
			c.fact(v, 240-half, 234, y, 24, tech, gray, f)
		} else {
			c.fact(v, 246, 240+half, y, 24, tech, gray, f)
		}
		c.rect(240-half, y+7, 2*half, 1, hex(0x20252E))
	}
}

func drawCPULab(c *canvas, v *view) {
	c.lab(v, c.sides(v)[0], [2]int{lineCPU, lineCPUTemp}, factCPUClock,
		[]fact{factProcesses, factThreads, factSwitches, factInterrupts, factCalls, factKernel, factRAMUsed, factCommit})
	c.leds(110, 338, 260, 20, 26, v.part(factRAM), traffic)
	c.liveText(240, 390, 26, tech, white, "RAM "+number(v.facts[factRAM], "%"))
	c.liveText(240, 424, 26, tech, gray, "UP "+v.uptime())
}

func drawGPULab(c *canvas, v *view) {
	s := c.sides(v)[1]
	c.lab(v, s, [2]int{lineGPU, linePower}, factClock,
		[]fact{factPower, factFanRPM, factMemClock, factVideoClock, factVRAMUsed, factMemLoad, factEncoder, factDecoder})
	c.leds(110, 338, 260, 20, 26, v.part(factVRAM), traffic)
	c.liveText(240, 390, 25, tech, white, "VRAM "+number(v.facts[factVRAM], "%"))
	reasons, text, col := int64(max(v.facts[factThrottle], 0)), "PCIe "+v.link(), gray
	switch {
	case reasons&0x68 != 0:
		text, col = "HEAT LIMIT", red
	case reasons&0x84 != 0:
		text, col = "PWR LIMIT", amber
	}
	c.liveText(240, 424, 26, tech, col, text)
}

func drawMemoryMap(c *canvas, v *view) {
	blocks := func(y, rows int, used, cached float64, col rgba) {
		total, n := 0, 0
		for r := range rows {
			total += 2 * ((min(chord(y+15*r), chord(y+15*r+13)) - 12) / 15)
		}
		for r := range rows {
			half := (min(chord(y+15*r), chord(y+15*r+13)) - 12) / 15
			for k := range 2 * half {
				at := (float64(n) + 0.5) / float64(total)
				shade := scale(col, 13, 100)
				if at < used {
					shade = scale(col, 72+int(28*rnd(n, 7)), 100)
				} else if at < used+cached {
					shade = scale(col, 36, 100)
				}
				c.rect(240-15*half+15*k, y+15*r, 13, 13, shade)
				n++
			}
		}
	}
	total := v.facts[factRAMTotal]
	cached := 0.0
	if total > 0 {
		cached = max(v.facts[factCached], 0) / total
	}
	used := float64(v.part(factRAM)) / 1000
	blocks(106, 6, used, min(cached, 1-used), ramColor)
	blocks(284, 6, float64(v.part(factVRAM))/1000, 0, vramColor)
	c.liveText(240, 54, 32, tech, ramColor, "RAM "+number(v.facts[factRAM], "%"))
	c.liveText(240, 94, 38, tech, white, gb(v.facts[factRAMUsed])+" / "+number(total, " GB"))
	c.fact(v, 20, 232, 224, 25, tech, gray, factCached)
	c.fact(v, 248, 460, 224, 25, tech, gray, factCommit)
	c.liveText(240, 270, 36, tech, white, gb(v.facts[factVRAMUsed])+" / "+number(v.facts[factVRAMTotal], " GB"))
	c.liveText(240, 410, 32, tech, vramColor, "VRAM "+number(v.facts[factVRAM], "%"))
	c.liveText(240, 442, 24, tech, gray, "BUS "+number(v.facts[factMemLoad], "%"))
}

// flows draws two graphs with large numbers, one above and one below.
func (c *canvas) flows(v *view, names [2]fact, lines [2]int, cols [2]rgba) {
	for i, f := range names {
		y := 36 + 98*i
		half := min(chord(y), chord(y+92)) - 2
		if i == 0 {
			half = chord(y+16) - 2
		}
		c.rect(240-half, y+16*(1-i), 2*half, 92-16*(1-i), hex(0x0D1015))
		c.plot(240-half, y+52, 2*half, 40, v.line(lines[i]), historySize, cols[i])
		c.rect(240-half, y+16*(1-i), 4, 92-16*(1-i), cols[i])
		name, value, unit := v.tell(f)
		c.textAt(240-half+12, y+46, 28, tech, cols[i], name)
		small := c.measure(tech, 24, unit)
		c.live(spot{i, 0, 0, 40}, 240+half-c.measure(tech, 42, value)-small-12, y+47, 42, tech, white, value)
		c.live(spot{i, 0, 0, 41}, 240+half-small-6, y+47, 24, tech, gray, unit)
	}
}

func drawStorage(c *canvas, v *view) {
	c.flows(v, [2]fact{factRead, factWrite}, [2]int{lineRead, lineWrite}, [2]rgba{c.gpu, c.cpu})
	for i, f := range []fact{factIOPS, factBusy, factDiskTemp} {
		x := 16 + 151*i
		name, value, unit := v.tell(f)
		c.rect(x, 232, 146, 70, hex(0x12151C))
		c.text(x+73, 257, 24, tech, gray, name)
		c.span(x+73, 292, 36, tech, white, value, unit)
	}
	row := 0
	for i := range 4 {
		f := factDriveC + fact(i)
		if v.facts[f] < 0 && i > 0 || row > 2 {
			continue
		}
		y := 310 + 34*row
		half := chord(y+28) - 6
		c.textAt(240-half, y+25, 28, tech, white, string(rune('C'+i)))
		c.leds(240-half+28, y+3, 2*half-108, 24, 26-4*row, v.part(f), traffic)
		c.textRight(240+half, y+26, 30, tech, white, number(v.facts[f], "%"))
		row++
	}
	c.liveText(240, 442, 26, tech, gray, "FREE "+number(v.facts[factDiskFree], "G"))
}

func drawNetOps(c *canvas, v *view) {
	c.flows(v, [2]fact{factDown, factUp}, [2]int{lineDown, lineUp}, [2]rgba{c.gpu, c.cpu})
	for i, f := range []fact{factReceived, factSent} {
		x := 20 + 222*i
		name, value, unit := v.tell(f)
		c.rect(x, 232, 218, 78, hex(0x12151C))
		c.rect(x, 232, 218, 4, []rgba{c.gpu, c.cpu}[i])
		c.text(x+109, 262, 25, tech, gray, name)
		c.span(x+109, 301, 42, tech, white, value, unit)
	}
	// logarithmic, from 1 KB/s to 1 GB/s
	for i, f := range []fact{factDown, factUp} {
		y := 320 + 30*i
		level := 0
		if x := v.facts[f]; x > 1000 {
			level = int(1000 * min(math.Log10(x/1000)/6, 1))
		}
		c.textAt(56+14*i, y+22, 26, tech, gray, []string{"RX", "TX"}[i])
		c.leds(96+8*i, y+2, 320-24*i, 24, 32, level, plainColor([]rgba{c.gpu, c.cpu}[i]))
	}
	for i, n := range []string{"1K", "1M", "1G"} {
		c.text(116+124*i, 402, 24, tech, gray, n)
	}
	name, value, unit := v.tell(factLinkSpeed)
	c.liveText(240, 438, 27, tech, white, name+" "+value+unit)
}

// pulse moves lights along a path with corners.
func (c *canvas) pulse(path []float64, n int, turns float64, size float64, col rgba) {
	length := 0.0
	for i := 0; i+3 < len(path); i += 2 {
		length += math.Hypot(path[i+2]-path[i], path[i+3]-path[i+1])
	}
	n = min(n, int(length/20))
	for k := range n {
		at := frac(turns+float64(k)/float64(n)) * length
		for i := 0; i+3 < len(path); i += 2 {
			dx, dy := path[i+2]-path[i], path[i+3]-path[i+1]
			d := math.Hypot(dx, dy)
			if at > d {
				at -= d
				continue
			}
			x, y := path[i]+dx*at/d, path[i+1]+dy*at/d
			c.glow(x, y, 3.4*size, col, 0.7)
			c.disc(x, y, size, mix(col, white, 0.6))
			break
		}
	}
}

func (c *canvas) pipe(path []float64, width float64, col rgba) {
	for i := 0; i+3 < len(path); i += 2 {
		c.stick(path[i], path[i+1], path[i+2], path[i+3], width, width, col)
	}
}

// amount is how many lights show a flow of bytes, from 0 to 5.
func amount(x float64) int {
	if x < 1e3 {
		return 0
	}
	return min(int(math.Log10(x/1e3)), 4) + 1
}

func drawCircuit(c *canvas, v *view) {
	paths := [][]float64{
		{236, 124, 236, 178}, {302, 196, 332, 196},
		{236, 268, 236, 310}, {174, 236, 144, 236}, {288, 268, 288, 284, 372, 284, 372, 298},
	}
	c.still(func() {
		c.disc(240, 240, 240, hex(0x06140F))
		for i := range 26 { // the other wires of the board
			x, y := 30+420*rnd(i, 1), 30+420*rnd(i, 2)
			n := 24 + 70*rnd(i, 3)
			d := 45 * math.Floor(8*rnd(i, 4))
			x1, y1 := polar(int(x), int(y), n, d)
			c.pipe([]float64{x, y, x1, y1, x1 + n*0.7, y1}, 2, hex(0x0E2C22))
			c.disc(x, y, 4, hex(0x0E2C22))
		}
		for _, p := range paths {
			c.pipe(p, 11, hex(0x123A2C))
			c.pipe(p, 4, hex(0x2A7A5C))
		}
	})
	busy := frac(v.t * 0.5)
	c.pulse(paths[0], 1+v.part(factRAM)/250, v.spin[0]*2, 4, ramColor)
	c.pulse(paths[1], 1, v.spin[1]*2, 4, c.gpu)
	c.pulse(paths[2], amount(v.facts[factRead]+v.facts[factWrite]), busy, 4, amber)
	c.pulse(paths[3], amount(v.facts[factDown]+v.facts[factUp]), busy, 4, hex(0xC08CFF))
	c.pulse(paths[4], 1+v.ratio(factPower, factPowerLimit)/250, busy, 4, red)
	part := func(x, y, w, h int, col rgba, name string) {
		c.round(x, y, w, h, 7, scale(col, 70, 100))
		c.round(x+2, y+2, w-4, h-4, 6, hex(0x0B0E12))
		c.textAt(x+9, y+26, 24, tech, col, name)
	}
	s := c.sides(v)
	for i := range 8 {
		c.rect(182+15*i, 168, 7, 110, hex(0xA08850))
	}
	part(170, 174, 136, 98, s[0].col, "CPU")
	c.textRight(298, 200, 26, tech, white, ghz(v.facts[factCPUClock]))
	c.value(202, 254, 38, tech, s[0].heat(), orDash(s[0].temp))
	c.textRight(302, 253, 28, tech, white, orDash(s[0].load))
	part(330, 128, 134, 130, s[1].col, "GPU")
	c.textRight(456, 154, 26, tech, white, ghz(v.facts[factClock]))
	c.value(362, 208, 38, tech, s[1].heat(), orDash(s[1].temp))
	c.textRight(461, 207, 28, tech, white, orDash(s[1].load))
	c.fact(v, 339, 457, 245, 24, tech, gray, factVRAMUsed)
	part(114, 48, 204, 76, ramColor, "RAM")
	c.span(248, 88, 38, tech, white, gb(v.facts[factRAMUsed]), "GB")
	c.leds(124, 98, 184, 16, 16, v.part(factRAM), plainColor(ramColor))
	part(16, 184, 130, 108, hex(0xC08CFF), "NET")
	for i, f := range []fact{factDown, factUp} {
		_, value, unit := v.tell(f)
		c.entry(24, 138, 244+34*i, 27, tech, gray, "", value, unit)
	}
	part(120, 306, 190, 112, amber, "SSD")
	c.textRight(300, 332, 27, tech, white, number(v.facts[factDiskTemp], "°"))
	c.fact(v, 130, 301, 367, 25, tech, gray, factRead)
	c.fact(v, 130, 301, 402, 25, tech, gray, factWrite)
	part(318, 296, 112, 84, red, "POWER")
	c.span(374, 364, 38, tech, white, number(v.facts[factPower], ""), "W")
}

func drawPlant(c *canvas, v *view) {
	s := c.sides(v)
	hot, cold := hex(0xFF5A3C), hex(0x3CA8FF)
	supply := [][]float64{{240, 98, 240, 134, 110, 134, 110, 172}, {240, 98, 240, 134, 370, 134, 370, 172}}
	heat := [][]float64{{110, 298, 110, 338, 196, 338}, {370, 298, 370, 338, 284, 338}}
	c.still(func() {
		c.disc(240, 240, 240, hex(0x0B0E13))
		for _, p := range append(supply, heat...) {
			c.pipe(p, 15, hex(0x39414E))
			c.pipe(p, 9, hex(0x10141A))
		}
	})
	turn := frac(v.t * 0.4)
	c.pulse(supply[0], 1+v.cpuLoadLevel/200, v.spin[0], 4.5, amber)
	c.pulse(supply[1], 1+v.gpuLoadLevel/200, v.spin[1], 4.5, amber)
	c.pulse(heat[0], 3, turn, 4.5, mix(cold, hot, float64(v.cpuTempLevel)/900))
	c.pulse(heat[1], 3, turn, 4.5, mix(cold, hot, float64(v.gpuTempLevel)/900))
	unit := func(x, y, w, h int, col rgba) {
		c.round(x, y, w, h, 10, hex(0x4A5362))
		c.round(x+3, y+3, w-6, h-6, 8, hex(0x12161D))
		c.rect(x+14, y, w-28, 3, col)
	}
	unit(154, 26, 172, 80, amber)
	c.text(240, 54, 24, tech, amber, "GPU POWER")
	c.span(240, 95, 42, tech, white, number(v.facts[factPower], ""), "W")
	for i := range 2 {
		x := 22 + 264*i
		unit(x, 168, 172, 132, s[i].col)
		// the boiler fills with the load
		h := 112 * s[i].loadLevel / 1000
		c.rect(x+8, 292-h, 20, h, s[i].col)
		c.box(x+8, 180, 20, 112, hex(0x4A5362))
		c.textAt(x+36, 200, 27, tech, s[i].col, s[i].name)
		c.textRight(x+164, 201, 30, tech, white, orDash(s[i].load))
		c.value(x+98, 254, 56, tech, s[i].heat(), orDash(s[i].temp))
		c.span(x+100, 287, 29, tech, white, ghz([]float64{v.facts[factCPUClock], v.facts[factClock]}[i]), "GHz")
	}
	unit(200, 180, 80, 104, hex(0x9AA6BC))
	c.leds(211, 191, 58, 60, 12, v.part(factRAM), traffic)
	c.text(240, 276, 24, tech, gray, "RAM")
	c.disc(240, 338, 50, hex(0x4A5362))
	c.disc(240, 338, 46, hex(0x12161D))
	c.fan(240, 338, 42, v.spin[1], hex(0x7E8CA4), hex(0x12161D))
	n, u := v.fanSpeed()
	c.liveText(240, 413, 26, tech, white, n+" "+strings.ToLower(u))
	c.fact(v, 66, 178, 382, 24, tech, gray, factDiskTemp)
	c.fact(v, 298, 418, 382, 24, tech, gray, factVRAM)
	name, col := v.alert()
	c.liveText(240, 444, 24, tech, col, name)
}
