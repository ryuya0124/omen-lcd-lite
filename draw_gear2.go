package main

import (
	"fmt"
	"math"
	"strconv"
)

func drawCommand(c *canvas, v *view) {
	s := c.sides(v)
	line := scale(c.gpu, 45, 100)
	c.liveText(240, 48, 28, tech, white, v.clock)
	name, col := v.alert()
	c.liveText(240, 72, 17, tech, col, name)
	for i := range 2 {
		x := 62 + 182*i
		c.rect(x, 86, 174, 112, hex(0x0B0F16))
		c.plot(x, 130, 174, 68, v.line(lineCPU+i), historySize, s[i].col)
		c.brackets(x, 86, 174, 112, 14, line)
		c.textAt(x+10, 110, 19, tech, s[i].col, s[i].name)
		c.textRight(x+110, 114, 27, tech, s[i].heat(), orDash(s[i].temp))
		c.textRight(x+166, 114, 24, tech, white, orDash(s[i].load))
	}
	c.rect(20, 206, 440, 88, hex(0x0B0F16))
	c.brackets(20, 206, 440, 88, 14, line)
	for i, f := range []fact{factCPUClock, factClock, factMemClock, factPower, factFanRPM, factDiskTemp, factSwitches, factIOPS, factKernel} {
		x := 34 + 140*(i%3)
		c.fact(v, x, x+128, 230+26*(i/3), 17, tech, gray, f)
	}
	for i, k := range []int{lineDown, lineRead} {
		x := 62 + 182*i
		c.rect(x, 302, 174, 84, hex(0x0B0F16))
		c.plot(x, 350, 174, 36, v.line(k), historySize, []rgba{c.gpu, amber}[i])
		c.brackets(x, 302, 174, 84, 14, line)
		c.fact(v, x+10, x+164, 322, 17, tech, gray, []fact{factDown, factRead}[i])
		c.fact(v, x+10, x+164, 342, 17, tech, gray, []fact{factUp, factWrite}[i])
	}
	for i, f := range []fact{factRAM, factVRAM} {
		y := 396 + 22*i
		half := chord(y+14) - 20
		c.textAt(240-half, y+14, 16, tech, gray, []string{"RAM", "VRAM"}[i])
		c.leds(240-half+46, y+2, 2*half-100, 12, 30-6*i, v.part(f), traffic)
		c.textRight(240+half, y+15, 18, tech, white, number(v.facts[f], "%"))
	}
}

func drawCyber(c *canvas, v *view) {
	s := c.sides(v)
	slab := func(x, y, w, h float64, col rgba) {
		c.at(x, y, 1, 0).poly(16, 0, w, 0, w-16, h, 0, h).fill(col)
	}
	c.wash(hex(0x080410), hex(0x04101A))
	for i := range 2 {
		y := 74 + 86*float64(i)
		slab(60-26*float64(i), y, 366+40*float64(i), 78, scale(s[i].col, 17, 100))
		w := (366 + 40*float64(i)) * s[i].part()
		if w > 34 {
			slab(60-26*float64(i), y+64, w, 14, s[i].col)
		}
		x := 88 - 26*i
		c.textAt(x, int(y)+32, 24, tech, s[i].col, s[i].name)
		c.left(x-4, int(y)+54, 16, tech, gray, ghz([]float64{v.facts[factCPUClock], v.facts[factClock]}[i])+" GHz")
		c.value(218, int(y)+52, 52, tech, s[i].heat(), orDash(s[i].temp))
		c.value(340, int(y)+52, 52, tech, white, orDash(s[i].load))
	}
	for i, f := range []fact{factPower, factRAMUsed, factVRAMUsed, factFanRPM, factDown, factUp, factRead, factWrite, factDiskTemp} {
		w := []int{138, 132, 120}[i/3]
		x, y := 240-3*w/2+w*(i%3), 250+46*(i/3)
		slab(float64(x), float64(y), float64(w-4), 40, []rgba{hex(0x181426), hex(0x10202C)}[(i+i/3)%2])
		name, value, unit := v.tell(f)
		c.textAt(x+18, y+15, 12, tech, []rgba{c.cpu, c.gpu}[i%2], name)
		c.span(x+w/2, y+35, 22, tech, white, value, unit)
	}
	name, col := v.alert()
	c.liveText(240, 418, 20, tech, col, name)
	c.liveText(240, 440, 15, tech, gray, "PCIe "+v.link()+"  P"+number(v.facts[factPState], ""))
	c.liveText(240, 54, 15, tech, gray, "UP "+v.uptime())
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
			c.arc(240, 240, 234, 6, a+18*float64(k), 14, scale(s[i].col, 100-28*k, 100))
		}
	}
}

func drawTelemetry(c *canvas, v *view) {
	s := c.sides(v)
	c.text(240, 38, 16, tech, amber, "TELEMETRY")
	for i := range 2 {
		x := 162 + 156*i
		c.liveText(x, 68, 21, tech, s[i].col, s[i].name+" "+orDash(s[i].temp)+" "+orDash(s[i].load))
	}
	list := []fact{
		factCPUClock, factClock, factKernel, factMemClock, factSwitches, factVideoClock, factInterrupts, factPower, factThreads, factFanRPM, factHandles, factMemLoad,
		factRAMUsed, factVRAMUsed, factCommit, factEncoder, factRead, factDown, factWrite, factUp, factIOPS, factDiskTemp,
	}
	for i, f := range list {
		row := i / 2
		y := 98 + 30*row
		half := min(chord(y+4), 218) - 6
		x0, x1, col := 240-half, 232, s[0].col
		if i%2 == 1 {
			x0, x1, col = 248, 240+half, s[1].col
		}
		if row%2 == 0 {
			c.rect(x0-4, y-20, x1-x0+8, 27, hex(0x12151C))
		}
		c.fact(v, x0, x1, y, 19, tech, scale(col, 85, 100), f)
	}
	name, col := v.alert()
	c.liveText(240, 438, 19, tech, col, name)
}

func drawTimeline(c *canvas, v *view) {
	s := c.sides(v)
	rows := []struct {
		name, value string
		line        int
		col         rgba
	}{
		{"CPU", orDash(v.cpuLoad), lineCPU, s[0].col}, {"CPU °C", orDash(v.cpuTemp), lineCPUTemp, s[0].col}, {"GPU", orDash(v.gpuLoad), lineGPU, s[1].col}, {"GPU °C", orDash(v.gpuTemp), lineGPUTemp, s[1].col},
		{"WATT", number(v.facts[factPower], ""), linePower, amber}, {"VRAM", number(v.facts[factVRAM], "%"), lineVRAM, vramColor}, {"NET", "", lineDown, hex(0xC08CFF)}, {"DISK", "", lineRead, hex(0x9AA6BC)},
	}
	for i, r := range rows {
		y := 40 + 50*i
		half := min(chord(y), chord(y+46)) - 4
		x := 240 - half
		c.rect(x, y, 2*half, 46, hex(0x0D1015))
		c.plot(x+66, y+2, 2*half-132, 44, v.line(r.line), historySize, r.col)
		c.rect(x, y, 3, 46, r.col)
		c.textAt(x+9, y+29, 16, tech, r.col, r.name)
		value, unit := r.value, ""
		if r.line == lineDown {
			value, unit = speed(v.facts[factDown])
		}
		if r.line == lineRead {
			value, unit = speed(v.facts[factRead])
		}
		c.textRight(240+half-6, y+[]int{31, 25}[min(len(unit), 1)], 23, tech, white, value)
		if unit != "" {
			c.textRight(240+half-6, y+41, 13, tech, gray, unit)
		}
	}
}

func drawLabScope(c *canvas, v *view) {
	const x, y, w, h = 58, 98, 364, 250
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
		c.trace(x+2, y+6, w-4, h-12, 2.6, cols[3-i], v.line(k))
	}
	list := [4][2]string{{"CH1 CPU", orDash(s[0].load)}, {"CH2 GPU", orDash(s[1].load)}, {"CH3 GPU T", orDash(s[1].temp)}, {"CH4 POWER", number(v.facts[factPower], "W")}}
	for i, l := range list {
		cx, cy := 116+82*i, 372
		c.round(cx-39, cy-14, 78, 44, 5, scale(cols[i], 22, 100))
		c.text(cx, cy, 13, tech, cols[i], l[0])
		c.liveText(cx, cy+23, 23, tech, white, l[1])
	}
	c.text(240, 38, 14, tech, gray, "RUN   AUTO   4 CH")
	c.liveText(240, 66, 24, tech, white, "GPU "+ghz(v.facts[factClock])+" GHz   MEM "+ghz(v.facts[factMemClock]))
	c.liveText(240, 88, 16, tech, gray, "CPU "+orDash(s[0].temp)+"   FAN "+number(v.facts[factFan], "%")+"   PCIe "+v.link())
	c.liveText(240, 430, 17, tech, gray, "ENC "+number(v.facts[factEncoder], "%")+"   DEC "+number(v.facts[factDecoder], "%"))
}

func drawVitals(c *canvas, v *view) {
	s := c.sides(v)
	bump := func(p, at, width, high float64) float64 {
		d := (p - at) / width
		return high * math.Exp(-d*d)
	}
	const x0, x1 = 34, 312
	cols := [4]rgba{hex(0x40FF70), hex(0x48D8FF), hex(0xFFE050), hex(0xFF70B0)}
	waves := [4]func(p float64) float64{
		func(p float64) float64 { // the heart
			return bump(p, 0.2, 0.03, 0.14) - bump(p, 0.29, 0.012, 0.16) + bump(p, 0.32, 0.014, 1) - bump(p, 0.35, 0.014, 0.26) + bump(p, 0.55, 0.05, 0.24)
		},
		func(p float64) float64 { return bump(p, 0.3, 0.11, 0.9) + bump(p, 0.55, 0.1, 0.42) },
		func(p float64) float64 { return 0.45 + 0.4*wave(p) },
		func(p float64) float64 { return bump(p, 0.35, 0.05, 0.8) - bump(p, 0.5, 0.06, 0.3) + 0.15 },
	}
	turns := [4]float64{v.spin[0] * 2, v.spin[1] * 2, v.t * 0.25, v.t * 0.5}
	turns[2], turns[3] = frac(turns[2]), frac(turns[3])
	names := [4]string{"CPU", "GPU", "PWR", "I/O"}
	big := [4]string{orDash(s[0].temp), orDash(s[1].temp), number(v.facts[factPower], ""), number(v.facts[factBusy], "")}
	small := [4]string{orDash(s[0].load), orDash(s[1].load), "W", "%"}
	for i := range waves {
		y := 66 + 80*i
		inset := max(240-chord(y), 240-chord(y+76)) + 2
		if i > 0 {
			c.rect(inset, y-3, 480-2*inset, 1, hex(0x20262E))
		}
		amp := 58.0
		if i == 2 {
			amp = 58 * float64(v.ratio(factPower, factPowerLimit)) / 1000
		}
		if i == 3 {
			amp = 12 + 46*float64(v.part(factBusy))/1000
		}
		c.curve(max(x0, inset), x1, 2.6, cols[i], func(px int) float64 {
			p := frac(float64(px-x0)/140 + turns[i])
			return float64(y) + 66 - amp*waves[i](p)
		})
		c.textAt(max(x0, inset)+4, y+14, 14, tech, cols[i], names[i])
		c.live(spot{i, 0, 0, 20}, 322, y+54, 48, tech, cols[i], big[i])
		c.live(spot{i, 0, 0, 21}, 324, y+16, 17, tech, white, small[i])
	}
	c.liveText(240, 50, 17, tech, gray, "CPU "+ghz(v.facts[factCPUClock])+"  GPU "+ghz(v.facts[factClock])+" GHz")
	c.fact(v, 98, 230, 406, 18, tech, gray, factRAMUsed)
	c.fact(v, 250, 382, 406, 18, tech, gray, factVRAMUsed)
	name, col := v.alert()
	c.liveText(240, 436, 20, tech, col, name)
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
	low := scale(col, 55, 100)
	lanes := v.lanes(16)
	c.liveText(240, 42, 15, mono, low, "up "+v.uptime())
	for i, load := range lanes {
		x, y := 62+182*(i%2), 64+18*(i/2)
		if i/2 == 0 {
			x += 14 - 14*(i%2)
		}
		w := 174 - 14*max(1-i/2, 0)
		c.textAt(x, y+10, 13, mono, low, fmt.Sprintf("%2d", i))
		c.rect(x+20, y, w-20-36, 12, scale(col, 10, 100))
		c.rect(x+20, y, (w-56)*int(load)/100, 12, scale(col, 55+int(load)*45/100, 100))
		c.textRight(x+w, y+11, 14, mono, col, strconv.Itoa(int(load)))
	}
	for i, m := range []struct {
		name  string
		level int
		text  string
	}{{"Mem", v.part(factRAM), gb(v.facts[factRAMUsed]) + "G"}, {"Cmt", v.ratio(factCommit, factCommitLimit), gb(v.facts[factCommit]) + "G"}, {"Gpu", v.gpuLoadLevel, orDash(v.gpuLoad)}} {
		y := 214 + 19*i
		c.textAt(24, y+11, 16, mono, low, m.name)
		c.leds(62, y, 304, 13, 50, m.level, plainColor(col))
		c.textRight(456, y+12, 17, mono, col, m.text)
	}
	c.rect(20, 276, 440, 20, scale(col, 70, 100))
	black := rgb(0, 0, 0)
	c.textAt(30, 291, 16, mono, black, "PROGRAM")
	c.textAt(258, 291, 16, mono, black, "CPU%")
	c.textAt(356, 291, 16, mono, black, "MEM GB")
	for i, p := range v.top {
		y := 314 + 20*i
		half := chord(y+3) - 8
		if i > 5 || p.name == "" || half < 100 {
			continue
		}
		c.left(max(240-half, 30), y, 17, mono, col, cut(p.name, 19-2*max(i-2, 0)))
		c.textRight(300, y, 17, mono, white, number(p.cpu, ""))
		c.textRight(min(420, 240+half), y, 17, mono, col, gb(p.memory))
	}
	c.liveText(240, 440, 16, mono, low, "cpu "+orDash(v.cpuTemp)+" gpu "+orDash(v.gpuTemp))
}

func drawConsole(c *canvas, v *view) {
	s := c.sides(v)
	frame := func(x, y, w, h int, col rgba, title string) {
		c.box(x, y, w, h, scale(col, 65, 100))
		n := c.measure(mono, 14, title)
		c.rect(x+10, y-1, n+8, 3, rgb(0, 0, 0))
		c.textAt(x+14, y+5, 14, mono, col, title)
	}
	frame(98, 60, 284, 94, s[0].col, "cpu")
	c.plot(100, 82, 174, 70, v.line(lineCPU), historySize, s[0].col)
	c.entry(282, 374, 82, 18, mono, gray, "T", orDash(s[0].temp), "")
	c.entry(282, 374, 103, 18, mono, gray, "U", orDash(s[0].load), "")
	c.entry(282, 374, 124, 18, mono, gray, "F", ghz(v.facts[factCPUClock]), "G")
	c.entry(282, 374, 145, 18, mono, gray, "irq", short(max(v.facts[factInterrupts], 0)), "")
	frame(34, 164, 202, 116, s[1].col, "gpu")
	c.plot(36, 224, 198, 54, v.line(lineGPU), historySize, s[1].col)
	c.liveText(135, 190, 18, mono, white, orDash(s[1].temp)+" "+orDash(s[1].load)+" "+number(v.facts[factPower], "W"))
	c.liveText(135, 212, 16, mono, gray, ghz(v.facts[factClock])+"G / "+ghz(v.facts[factMemClock])+"G")
	frame(244, 164, 202, 116, ramColor, "mem")
	for i, f := range []fact{factRAM, factVRAM, factDisk} {
		y := 188 + 32*i
		c.textAt(254, y, 15, mono, gray, []string{"ram", "vram", "disk"}[i])
		c.textRight(436, y, 16, mono, white, number(v.facts[f], "%"))
		c.leds(254, y+6, 182, 9, 26, v.part(f), traffic)
	}
	purple := hex(0xC08CFF)
	frame(62, 290, 136, 102, purple, "net")
	c.plot(64, 350, 132, 40, v.line(lineDown), historySize, purple)
	c.fact(v, 70, 192, 318, 14, mono, gray, factDown)
	c.fact(v, 70, 192, 338, 14, mono, gray, factUp)
	frame(206, 290, 212, 102, hex(0x5CE08A), "proc")
	for i, p := range v.top[:5] {
		if p.name == "" {
			break
		}
		y := 314 + 18*i
		c.left(214, y, 14, mono, white, cut(p.name, 14))
		c.textRight(366, y, 14, mono, hex(0x5CE08A), number(p.cpu, ""))
		c.textRight(410, y, 14, mono, gray, gb(p.memory))
	}
	c.fact(v, 124, 236, 416, 14, mono, gray, factRead)
	c.fact(v, 246, 358, 416, 14, mono, gray, factWrite)
}

func drawProcesses(c *canvas, v *view) {
	s := c.sides(v)[0]
	c.text(240, 46, 17, tech, s.col, "TOP PROCESSES")
	c.liveText(240, 78, 26, tech, white, "CPU "+orDash(s.load)+"  "+orDash(s.temp)+"  "+ghz(v.facts[factCPUClock])+" GHz")
	most := max(v.top[0].cpu, 1)
	for i, p := range v.top {
		y := 94 + 51*i
		half := min(chord(y), chord(y+46), 214) - 4
		x := 240 - half
		c.rect(x, y, 2*half, 46, hex(0x101319))
		if p.name == "" {
			continue
		}
		part := c.ease(spot{i, 0, 0, 30}, math.Sqrt(p.cpu/most))
		c.rect(x, y+40, int(float64(2*half)*part), 6, mix(c.gpu, s.col, part))
		c.text(x+17, y+30, 26, tech, scale(s.col, 100-11*i, 100), strconv.Itoa(i+1))
		c.left(x+36, y+28, 21, tech, white, cut(p.name, 15))
		c.textRight(240+half-76, y+29, 25, tech, white, number(p.cpu, ""))
		c.textRight(240+half-8, y+28, 18, tech, gray, gb(p.memory)+" G")
	}
	c.fact(v, 122, 236, 420, 17, tech, gray, factProcesses)
	c.fact(v, 246, 358, 420, 17, tech, gray, factThreads)
	c.fact(v, 184, 296, 442, 17, tech, gray, factRAMUsed)
}

func drawSpider(c *canvas, v *view) {
	s := c.sides(v)
	axes := [6]struct {
		name, value string
		level       int
	}{
		{"CPU", orDash(v.cpuLoad), v.cpuLoadLevel}, {"GPU", orDash(v.gpuLoad), v.gpuLoadLevel}, {"POWER", number(v.facts[factPower], "W"), v.ratio(factPower, factPowerLimit)},
		{"VRAM", number(v.facts[factVRAM], "%"), v.part(factVRAM)}, {"RAM", number(v.facts[factRAM], "%"), v.part(factRAM)}, {"DISK", number(v.facts[factBusy], "%"), v.part(factBusy)},
	}
	const r = 148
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
		c.stick(x, y, 240+points[n], 240+points[n+1], 3, 3, col)
		c.disc(x, y, 5.5, white)
		tx, ty := polar(240, 240, 190, 60*float64(k)-30)
		c.text(int(tx), int(ty)-4, 17, tech, col, a.name)
		c.liveText(int(tx), int(ty)+22, 28, tech, white, a.value)
	}
	for i := range 2 {
		c.value(240, 218+62*i, 40, tech, s[i].heat(), orDash(s[i].temp))
	}
	c.liveText(240, 40, 19, tech, gray, ghz(v.facts[factCPUClock])+" / "+ghz(v.facts[factClock])+" GHz")
	c.liveText(240, 452, 19, tech, gray, number(v.facts[factFanRPM], " rpm"))
}

func drawSonar(c *canvas, v *view) {
	col := pick(v, phosphors[:]...)
	c.still(func() {
		c.disc(240, 240, 238, scale(col, 8, 100))
		for i := range 4 {
			c.halo(240, 240, 226-52*i, 2, plainColor(scale(col, 32, 100)))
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
		x, y := polar(240, 240, 208-116*k, 360*a)
		seen := 0.3 + 0.7*math.Pow(1-frac(at-a), 2)
		c.glow(x, y, 18+16*k, col, seen*(0.4+0.6*k))
		c.disc(x, y, 3+5*k, mix(scale(col, 40, 100), white, seen*(0.4+0.5*k)))
		tx, ty := polar(240, 240, 208-116*k-19, 360*a)
		c.text(int(tx), int(ty)+5, 13, tech, scale(col, 45+int(50*seen), 100), strconv.Itoa(i))
	}
	c.disc(240, 240, 62, scale(col, 7, 100))
	c.halo(240, 240, 62, 2, plainColor(scale(col, 60, 100)))
	c.value(240, 230, 40, tech, white, orDash(v.cpuLoad))
	c.liveText(240, 256, 22, tech, col, orDash(v.cpuTemp)+" "+ghz(v.facts[factCPUClock]))
	c.liveText(240, 278, 16, tech, col, "GPU "+orDash(v.gpuTemp))
}

func drawHoneycomb(c *canvas, v *view) {
	const r = 49.0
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
			c.liveText(240, 232, 24, tech, c.cpu, orDash(v.cpuLoad))
			c.liveText(240, 260, 24, tech, white, orDash(v.cpuTemp))
			continue
		}
		name, value, k := "", "", 0.0
		switch n := i - 1; {
		case n < len(lanes):
			name, value, k = "T"+strconv.Itoa(n), strconv.Itoa(int(lanes[n])), float64(lanes[n])/100
		case n == 16:
			name, value, k = "RAM", number(v.facts[factRAM], ""), float64(v.part(factRAM))/1000
		case n == 17:
			name, value, k = "GPU", orDash(v.gpuTemp), float64(v.gpuLoadLevel)/1000
		}
		if name == "" {
			hex6(x, y, r-2, hex(0x101319))
			continue
		}
		k = c.ease(spot{i, 0, 0, 32}, k)
		col := c.thermal(k)
		hex6(x, y, r-2, mix(col, white, 0.25))
		hex6(x, y, r-5, scale(col, 72, 100))
		text := white
		c.text(int(x), int(y)-10, 14, tech, mix(col, white, 0.75), name)
		c.liveText(int(x), int(y)+17, 29, tech, text, value)
	}
}

func drawCoreMap(c *canvas, v *view) {
	const cols, w = 88, 4
	n := min(max(v.threads, 1), 16)
	h := 224 / n
	x0, y0 := 74, 122
	var shades [101]rgba
	for i := range shades {
		shades[i] = c.thermal(float64(i) / 100)
	}
	join := max((v.threads+n-1)/n, 1)
	for row := range n {
		y := y0 + row*h
		c.textRight(x0-6, y+h-2, 13, tech, gray, strconv.Itoa(row*join))
		for k := range cols {
			load := uint8(0)
			if v.history != nil {
				for j := row * join; j < min(row*join+join, v.threads); j++ {
					load = max(load, v.history[historySize-cols+k].cores[j])
				}
			}
			c.rect(x0+w*k, y, w, h-1, shades[min(load, 100)])
		}
		if row < v.threads {
			c.left(x0+w*cols+6, y+h-2, 14, tech, white, strconv.Itoa(int(v.cores[row*join%maxCores])))
		}
	}
	for i := range 101 {
		c.rect(139+2*i, 354, 2, 8, shades[i])
	}
	s := c.sides(v)[0]
	c.text(240, 46, 17, tech, s.col, "CORE HEATMAP")
	c.liveText(240, 82, 34, tech, white, orDash(s.load)+"  "+orDash(s.temp))
	c.liveText(240, 108, 19, tech, gray, ghz(v.facts[factCPUClock])+" GHz")
	c.textAt(122, 363, 14, tech, gray, "0")
	c.textAt(346, 363, 14, tech, gray, "100")
	c.fact(v, 112, 234, 388, 17, tech, gray, factSwitches)
	c.fact(v, 246, 368, 388, 17, tech, gray, factInterrupts)
	c.fact(v, 120, 234, 412, 17, tech, gray, factKernel)
	c.fact(v, 246, 360, 412, 17, tech, gray, factThreads)
	c.liveText(240, 438, 17, tech, gray, "UP "+v.uptime())
}

func drawCoreTower(c *canvas, v *view) {
	lanes := v.lanes(32)
	n := max(len(lanes), 1)
	step := 352 / n
	x0 := 240 - step*n/2
	for i, load := range lanes {
		x := x0 + step*i
		const top, bottom = 128, 348
		level := int(1000 * c.ease(spot{i, 0, 0, 33}, float64(load)/100))
		c.leds(x+2, top, step-4, bottom-top, 20, level, traffic)
		if n <= 16 {
			c.text(x+step/2, bottom+15, 13, tech, gray, strconv.Itoa(i))
		}
	}
	s := c.sides(v)[0]
	c.text(240, 44, 17, tech, s.col, "CPU THREADS")
	c.liveText(240, 84, 40, tech, white, orDash(s.load)+"  "+orDash(s.temp))
	c.liveText(240, 112, 21, tech, gray, ghz(v.facts[factCPUClock])+" GHz")
	c.fact(v, 100, 234, 390, 17, tech, gray, factSwitches)
	c.fact(v, 246, 380, 390, 17, tech, gray, factCalls)
	c.fact(v, 128, 234, 414, 17, tech, gray, factProcesses)
	c.fact(v, 246, 364, 414, 17, tech, gray, factThreads)
	c.fact(v, 184, 296, 438, 17, tech, gray, factKernel)
}

// lab is the common frame of the two analysis panels.
func (c *canvas) lab(v *view, s side, lines [2]int, clock fact, list []fact) {
	c.ring(ringKey{240, 240, 230, 10, 225, 270}, s.loadLevel, s.col)
	c.text(240, 48, 19, tech, s.col, s.name+" ANALYSIS")
	c.value(146, 100, 46, tech, s.heat(), orDash(s.temp))
	c.value(240, 100, 46, tech, white, orDash(s.load))
	c.liveText(338, 92, 34, tech, white, ghz(v.facts[clock]))
	c.text(338, 108, 14, tech, gray, "GHz")
	c.rect(54, 118, 372, 86, hex(0x0D1015))
	for i := range 3 {
		c.rect(54, 118+86*(i+1)/4, 372, 1, hex(0x20252E))
	}
	c.plot(54, 118, 372, 86, v.line(lines[0]), historySize, s.col)
	c.trace(54, 122, 372, 78, 2, amber, v.line(lines[1]))
	for i, f := range list {
		y := 228 + 25*(i/2)
		half := min(chord(y), 206) - 12
		if i%2 == 0 {
			c.fact(v, 240-half, 232, y, 18, tech, gray, f)
		} else {
			c.fact(v, 248, 240+half, y, 18, tech, gray, f)
		}
		c.rect(240-half, y+6, 2*half, 1, hex(0x20252E))
	}
}

func drawCPULab(c *canvas, v *view) {
	c.lab(v, c.sides(v)[0], [2]int{lineCPU, lineCPUTemp}, factCPUClock,
		[]fact{factProcesses, factThreads, factHandles, factKernel, factSwitches, factInterrupts, factCalls, factCached, factRAMUsed, factCommit})
	c.leds(120, 344, 240, 14, 34, v.part(factRAM), traffic)
	c.text(240, 380, 16, tech, gray, "RAM "+number(v.facts[factRAM], "%"))
	c.liveText(240, 408, 20, tech, white, "UP "+v.uptime())
}

func drawGPULab(c *canvas, v *view) {
	s := c.sides(v)[1]
	c.lab(v, s, [2]int{lineGPU, linePower}, factClock,
		[]fact{factPower, factFanRPM, factMemClock, factVideoClock, factVRAMUsed, factMemLoad, factEncoder, factDecoder, factPState, factFan})
	c.leds(120, 344, 240, 14, 34, v.part(factVRAM), traffic)
	c.liveText(240, 380, 18, tech, gray, "VRAM "+number(v.facts[factVRAM], "%")+"   PCIe "+v.link())
	reasons, text, col := int64(max(v.facts[factThrottle], 0)), "NO LIMIT", hex(0x3CE07A)
	switch {
	case reasons&0x68 != 0:
		text, col = "THERMAL LIMIT", red
	case reasons&0x84 != 0:
		text, col = "POWER LIMIT", amber
	case reasons&1 != 0:
		text, col = "IDLE", gray
	}
	c.liveText(240, 408, 20, tech, col, text)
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
	blocks(100, 7, used, min(cached, 1-used), ramColor)
	blocks(276, 7, float64(v.part(factVRAM))/1000, 0, vramColor)
	c.text(240, 46, 17, tech, ramColor, "MEMORY")
	c.liveText(240, 84, 34, tech, white, gb(v.facts[factRAMUsed])+" / "+number(total, " GB"))
	c.fact(v, 28, 160, 228, 17, tech, gray, factCached)
	c.fact(v, 174, 306, 228, 17, tech, gray, factCommit)
	c.entry(320, 452, 228, 17, tech, gray, "LIMIT", gb(v.facts[factCommitLimit]), "GB")
	c.text(82, 262, 17, tech, vramColor, "VRAM")
	c.liveText(240, 264, 27, tech, white, gb(v.facts[factVRAMUsed])+" / "+number(v.facts[factVRAMTotal], " GB"))
	c.liveText(392, 262, 17, tech, gray, "BUS "+number(v.facts[factMemLoad], "%"))
	c.liveText(240, 414, 26, tech, white, "RAM "+number(v.facts[factRAM], "%")+"   VRAM "+number(v.facts[factVRAM], "%"))
}

// flows draws two graphs with large numbers, one above and one below.
func (c *canvas) flows(v *view, names [2]fact, lines [2]int, cols [2]rgba) {
	for i, f := range names {
		y := 66 + 90*i
		half := min(chord(y), chord(y+82)) - 8
		c.rect(240-half, y, 2*half, 82, hex(0x0D1015))
		c.plot(240-half, y+42, 2*half, 40, v.line(lines[i]), historySize, cols[i])
		c.rect(240-half, y, 3, 82, cols[i])
		name, value, unit := v.tell(f)
		c.textAt(240-half+12, y+24, 18, tech, cols[i], name)
		c.live(spot{i, 0, 0, 40}, 240+half-c.measure(tech, 34, value)-56, y+36, 34, tech, white, value)
		c.live(spot{i, 0, 0, 41}, 240+half-50, y+36, 17, tech, gray, unit)
	}
}

func drawStorage(c *canvas, v *view) {
	c.text(240, 46, 18, tech, amber, "STORAGE")
	c.flows(v, [2]fact{factRead, factWrite}, [2]int{lineRead, lineWrite}, [2]rgba{c.gpu, c.cpu})
	for i, f := range []fact{factIOPS, factBusy, factQueue, factDiskTemp} {
		x := 34 + 105*i
		name, value, unit := v.tell(f)
		c.rect(x, 252, 98, 54, hex(0x12151C))
		c.text(x+49, 270, 15, tech, gray, name)
		c.span(x+49, 297, 26, tech, white, value, unit)
	}
	row := 0
	for i := range 4 {
		f := factDriveC + fact(i)
		if v.facts[f] < 0 && i > 0 {
			continue
		}
		y := 316 + 25*row
		half := min(chord(y+20)-14, 180)
		c.textAt(240-half, y+16, 19, tech, white, string(rune('C'+i))+":")
		c.leds(240-half+30, y+2, 2*half-90, 14, 32-4*row, v.part(f), traffic)
		c.textRight(240+half, y+17, 20, tech, white, number(v.facts[f], "%"))
		row++
	}
	c.liveText(240, 436, 18, tech, gray, "FREE "+number(v.facts[factDiskFree], " GB"))
}

func drawNetOps(c *canvas, v *view) {
	c.text(240, 46, 18, tech, c.gpu, "NETWORK")
	c.flows(v, [2]fact{factDown, factUp}, [2]int{lineDown, lineUp}, [2]rgba{c.gpu, c.cpu})
	for i, f := range []fact{factReceived, factSent} {
		x := 40 + 204*i
		name, value, unit := v.tell(f)
		c.rect(x, 252, 196, 66, hex(0x12151C))
		c.rect(x, 252, 196, 3, []rgba{c.gpu, c.cpu}[i])
		c.text(x+98, 275, 16, tech, gray, name)
		c.span(x+98, 307, 32, tech, white, value, unit)
	}
	// logarithmic, from 1 KB/s to 1 GB/s
	for i, f := range []fact{factDown, factUp} {
		y := 330 + 26*i
		level := 0
		if x := v.smooth[f]; x > 1000 {
			level = int(1000 * min(math.Log10(x/1000)/6, 1))
		}
		c.textAt(70+16*i, y+14, 16, tech, gray, []string{"RX", "TX"}[i])
		c.leds(100+8*i, y, 280-16*i, 16, 36, level, plainColor([]rgba{c.gpu, c.cpu}[i]))
	}
	for i, n := range []string{"1K", "10K", "100K", "1M", "10M", "100M", "1G"} {
		c.text(110+43*i, 394, 13, tech, gray, n)
	}
	name, value, unit := v.tell(factLinkSpeed)
	c.liveText(240, 428, 22, tech, white, name+" "+value+unit)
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
		{186, 210, 166, 190, 166, 118}, {294, 196, 352, 196},
		{240, 262, 240, 306}, {186, 240, 128, 240}, {270, 262, 270, 284, 352, 284, 352, 300},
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
			c.pipe(p, 9, hex(0x123A2C))
			c.pipe(p, 3, hex(0x2A7A5C))
		}
	})
	busy := frac(v.t * 0.5)
	c.pulse(paths[0], 1+v.part(factRAM)/250, v.spin[0]*2, 4, ramColor)
	c.pulse(paths[1], 1+v.gpuLoadLevel/250, v.spin[1]*2, 4, c.gpu)
	c.pulse(paths[2], amount(v.facts[factRead]+v.facts[factWrite]), busy, 4, amber)
	c.pulse(paths[3], amount(v.facts[factDown]+v.facts[factUp]), busy, 4, hex(0xC08CFF))
	c.pulse(paths[4], 1+v.ratio(factPower, factPowerLimit)/250, busy, 4, red)
	part := func(x, y, w, h int, col rgba, name string) {
		c.round(x, y, w, h, 7, scale(col, 70, 100))
		c.round(x+2, y+2, w-4, h-4, 6, hex(0x0B0E12))
		c.textAt(x+10, y+20, 16, tech, col, name)
	}
	s := c.sides(v)
	for i := range 7 {
		c.rect(198+14*i, 172, 6, 94, hex(0xA08850))
	}
	part(182, 178, 116, 82, s[0].col, "CPU")
	c.textRight(290, 199, 19, tech, white, ghz(v.facts[factCPUClock]))
	c.value(214, 242, 34, tech, s[0].heat(), orDash(s[0].temp))
	c.liveText(270, 241, 23, tech, white, orDash(s[0].load))
	part(338, 146, 114, 112, s[1].col, "GPU")
	c.textRight(444, 167, 18, tech, white, ghz(v.facts[factClock]))
	c.value(370, 204, 32, tech, s[1].heat(), orDash(s[1].temp))
	c.liveText(424, 203, 22, tech, white, orDash(s[1].load))
	c.liveText(395, 228, 17, tech, gray, "VRAM "+gb(v.facts[factVRAMUsed]))
	c.liveText(395, 248, 17, tech, gray, number(v.facts[factFanRPM], " rpm"))
	part(110, 60, 190, 60, ramColor, "RAM")
	c.span(230, 88, 27, tech, white, gb(v.facts[factRAMUsed]), "GB")
	c.leds(122, 98, 166, 12, 16, v.part(factRAM), plainColor(ramColor))
	part(26, 190, 104, 100, hex(0xC08CFF), "NET")
	for i, f := range []fact{factDown, factUp} {
		_, value, unit := v.tell(f)
		c.entry(36, 122, 242+36*i, 19, tech, gray, "", value, unit)
		c.textAt(36, 226+34*i, 12, tech, gray, []string{"DOWN", "UP"}[i])
	}
	part(140, 304, 160, 112, amber, "SSD")
	c.textRight(290, 325, 18, tech, white, number(v.facts[factDiskTemp], "°"))
	c.fact(v, 152, 288, 350, 17, tech, gray, factRead)
	c.fact(v, 152, 288, 373, 17, tech, gray, factWrite)
	c.fact(v, 152, 288, 396, 17, tech, gray, factIOPS)
	part(316, 300, 96, 70, red, "POWER")
	c.span(364, 354, 30, tech, white, number(v.facts[factPower], ""), "W")
}

func drawPlant(c *canvas, v *view) {
	s := c.sides(v)
	hot, cold := hex(0xFF5A3C), hex(0x3CA8FF)
	supply := [][]float64{{240, 98, 240, 140, 122, 140, 122, 178}, {240, 98, 240, 140, 358, 140, 358, 178}}
	heat := [][]float64{{122, 298, 122, 340, 196, 340}, {358, 298, 358, 340, 284, 340}}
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
	unit(158, 38, 164, 64, amber)
	c.text(240, 62, 16, tech, amber, "GPU POWER")
	c.span(240, 92, 30, tech, white, number(v.facts[factPower], ""), "W")
	for i := range 2 {
		x := 44 + 236*i
		unit(x, 176, 156, 124, s[i].col)
		// the boiler fills with the load
		h := 104 * s[i].loadLevel / 1000
		c.rect(x+8, 292-h, 26, h, s[i].col)
		c.box(x+8, 188, 26, 104, hex(0x4A5362))
		c.textAt(x+44, 202, 18, tech, s[i].col, s[i].name)
		c.textRight(x+146, 203, 20, tech, white, orDash(s[i].load))
		c.value(x+94, 250, 42, tech, s[i].heat(), orDash(s[i].temp))
		c.span(x+94, 282, 24, tech, white, ghz([]float64{v.facts[factCPUClock], v.facts[factClock]}[i]), "GHz")
	}
	unit(204, 188, 72, 100, hex(0x9AA6BC))
	for i, f := range []fact{factRAM, factVRAM} {
		x := 213 + 28*i
		c.leds(x, 196, 24, 64, 12, v.part(f), traffic)
		c.text(x+12, 277, 11, tech, gray, []string{"RAM", "VRAM"}[i])
	}
	c.disc(240, 340, 50, hex(0x4A5362))
	c.disc(240, 340, 46, hex(0x12161D))
	c.fan(240, 340, 42, v.spin[1], hex(0x7E8CA4), hex(0x12161D))
	n, u := v.fanSpeed()
	c.liveText(240, 412, 22, tech, white, "FAN "+n+" "+u)
	c.fact(v, 88, 178, 384, 16, tech, gray, factDiskTemp)
	c.fact(v, 302, 392, 384, 16, tech, gray, factPState)
	name, col := v.alert()
	c.liveText(240, 440, 19, tech, col, name)
}
