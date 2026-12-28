package main

import (
	"math"
	"strconv"
)

func drawTimeline(c *canvas, v *view) {
	s := c.sides(v)
	for i, r := range [4]struct {
		name, value string
		line        int
		col         rgba
	}{
		{"CPU", orDash(v.cpuLoad), lineCPU, s[0].col}, {"CPU", orDash(v.cpuTemp), lineCPUTemp, s[0].col}, {"GPU", orDash(v.gpuLoad), lineGPU, s[1].col}, {"GPU", orDash(v.gpuTemp), lineGPUTemp, s[1].col},
	} {
		y := 54 + 94*i
		half := min(chord(y), chord(y+88)) - 2
		x := 240 - half
		c.rect(x, y, 2*half, 88, hex(0x0D1015))
		c.plot(x, y+2, 2*half, 86, v.line(r.line), historySize, scale(r.col, 62, 100))
		c.rect(x, y, 5, 88, r.col)
		labelSize, valueSize := c.fitRow(2*half-36, tech, r.name, 44, r.value, 72)
		c.textAt(x+16, y+58, labelSize, tech, mix(r.col, white, 0.3), r.name)
		c.textRight(240+half-10, y+66, valueSize, tech, white, r.value)
	}
	c.status(v, 457, 38, gray, factDiskTemp)
}

func drawLabScope(c *canvas, v *view) {
	const h = 246
	c.still(func() {
		c.rect(0, 0, 480, h, hex(0x04100C))
		for i := range 9 {
			c.rect(60*i, 0, 1, h, hex(0x17302A))
		}
		for i := range 5 {
			c.rect(0, 5+60*i, 480, 1, hex(0x17302A))
		}
		for i := range 49 {
			c.rect(10*i, 122, 1, 7, hex(0x2A5046))
		}
		c.rect(0, h, 480, 2, hex(0x50605C))
	})
	s := c.sides(v)
	cols := [4]rgba{hex(0xFFE04A), hex(0x40E8FF), hex(0xFF62C8), hex(0x5CFF7A)}
	for i, k := range []int{linePower, lineGPUTemp, lineGPU, lineCPU} {
		c.trace(2, 44, 476, h-54, 4, cols[3-i], v.line(k))
	}
	for i, l := range [4][2]string{{"CPU", orDash(s[0].load)}, {"GPU", orDash(s[1].load)}, {"GPU", orDash(s[1].temp)}, {"PWR", number(v.facts[factPower], "")}} {
		x, y := 132+216*(i%2), 304+66*(i/2)
		if i > 1 {
			x = 148 + 184*(i%2)
		}
		size := 62
		for c.measure(tech, size, l[1])+c.measure(tech, 40, l[0])+10 > 200-24*(i/2) {
			size--
		}
		c.parts(x, y, 10, part{40, tech, cols[i], l[0]}, part{size, tech, white, l[1]})
	}
	c.status(v, 430, 44, gray, factClock, factFan)
}

func drawVitals(c *canvas, v *view) {
	s := c.sides(v)
	bump := func(p, at, width, high float64) float64 {
		d := (p - at) / width
		return high * math.Exp(-d*d)
	}
	const x0, x1 = 22, 296
	cols := [3]rgba{hex(0x40FF70), hex(0x48D8FF), hex(0xFFE050)}
	waves := [3]func(p float64) float64{
		func(p float64) float64 { // the heart
			return bump(p, 0.2, 0.03, 0.14) - bump(p, 0.29, 0.012, 0.16) + bump(p, 0.32, 0.014, 1) - bump(p, 0.35, 0.014, 0.26) + bump(p, 0.55, 0.05, 0.24)
		},
		func(p float64) float64 { return bump(p, 0.3, 0.11, 0.9) + bump(p, 0.55, 0.1, 0.42) },
		func(p float64) float64 { return 0.45 + 0.4*wave(p) },
	}
	turns := [3]float64{v.spin[0] * 2, v.spin[1] * 2, frac(v.t * 0.25)}
	names := [3]string{"CPU", "GPU", "PWR"}
	big := [3]string{orDash(s[0].temp), orDash(s[1].temp), number(v.facts[factPower], "")}
	for i := range waves {
		y := 48 + 116*i
		inset := max(240-chord(y), 240-chord(y+112)) + 2
		if i > 0 {
			c.rect(inset, y, 480-2*inset, 2, hex(0x20262E))
		}
		amp := 58.0
		if i == 2 {
			amp = 58 * float64(v.ratio(factPower, factPowerLimit)) / 1000
		}
		c.curve(max(x0, inset), x1-24*(1-min(i, 1)), 4, cols[i], func(px int) float64 {
			p := frac(float64(px-x0)/150 + turns[i])
			return float64(y) + 104 - amp*waves[i](p)
		})
		at := max(x0, inset) + 4
		if i == 0 {
			at = 150
		}
		c.textAt(at, y+38, 40, tech, cols[i], names[i])
		size := 88 - 10*(1-min(i, 1))
		left := x1 + 6 - 24*(1-min(i, 1))
		for c.measure(tech, size, big[i]) > 236+min(chord(y+90), chord(y+30))-left {
			size--
		}
		c.live(spot{i, 0, 0, 20}, left, y+90, size, tech, cols[i], big[i])
	}
	c.status(v, 440, 46, gray, factRAM, factVRAM, factBusy)
}

func drawSonar(c *canvas, v *view) {
	col := pick(v, phosphors[:]...)
	c.still(func() {
		c.disc(240, 240, 238, scale(col, 8, 100))
		for i := range 3 {
			c.halo(240, 240, 226-40*i, 2, plainColor(scale(col, 32, 100)))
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
		x, y := polar(240, 240, 214-66*k, 360*a)
		seen := 0.3 + 0.7*math.Pow(1-frac(at-a), 2)
		c.glow(x, y, 20+18*k, col, seen*(0.4+0.6*k))
		c.disc(x, y, 4+6*k, mix(scale(col, 40, 100), white, seen*(0.4+0.5*k)))
	}
	c.disc(240, 240, 124, scale(col, 7, 100))
	c.halo(240, 240, 124, 2, plainColor(scale(col, 60, 100)))
	c.text(240, 168, 40, tech, col, "CPU")
	c.value(240, 238, c.fit(84, 200, tech, orDash(v.cpuLoad)), tech, white, orDash(v.cpuLoad))
	c.liveText(240, 298, 66, tech, col, orDash(v.cpuTemp))
	c.liveText(240, 340, 38, tech, scale(col, 85, 100), ghz(v.facts[factCPUClock]))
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
			c.liveText(int(x), int(y)+16, 46, tech, white, value)
			continue
		}
		c.text(int(x), int(y)-5, 38, tech, mix(col, white, 0.75), name)
		c.liveText(int(x), int(y)+31, 38, tech, white, value)
	}
	// the temperature is larger than its cell
	hex6(240, 240, r+13, hex(0x2A2F3A))
	hex6(240, 240, r+9, hex(0x08090C))
	s := c.sides(v)[0]
	c.temperature(&s, 238, 264, 68, 104, tech)
}

// cores writes the headline of the two templates about the threads.
func (c *canvas) headThreads(v *view) {
	s := c.sides(v)[0]
	c.usage(&s, 168, 98, 72, 144, tech)
	c.temperature(&s, 316, 98, 72, 140, tech)
	c.ticker(v, 392, 48, c.cpu, factCPUClock, factSwitches, factInterrupts)
	c.status(v, 442, 42, gray, factKernel, factThreads, factProcesses)
}

func drawCoreMap(c *canvas, v *view) {
	const cols, w = 82, 5
	n := min(max(v.threads, 1), 16)
	h := 232 / n
	x0, y0 := 240-cols*w/2, 114
	var shades [101]rgba
	for i := range shades {
		shades[i] = c.thermal(float64(i) / 100)
	}
	join := max((v.threads+n-1)/n, 1)
	for row := range n {
		y := y0 + row*h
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
	c.headThreads(v)
}

func drawCoreTower(c *canvas, v *view) {
	lanes := v.lanes(32)
	n := max(len(lanes), 1)
	step := 400 / n
	x0 := 240 - step*n/2
	for i, load := range lanes {
		const top, bottom = 118, 344
		level := int(1000 * c.ease(spot{i, 0, 0, 33}, float64(load)/100))
		c.leds(x0+step*i+1, top, step-3, bottom-top, 18, level, traffic)
	}
	c.headThreads(v)
}

func drawMemoryMap(c *canvas, v *view) {
	const cell, rows = 20, 4
	blocks := func(y int, used, cached float64, col rgba) {
		width := func(r int) int { return (min(chord(y+cell*r), chord(y+cell*r+18)) - 12) / cell }
		total, n := 0, 0
		for r := range rows {
			total += 2 * width(r)
		}
		for r := range rows {
			half := width(r)
			for k := range 2 * half {
				at := (float64(n) + 0.5) / float64(total)
				shade := scale(col, 13, 100)
				if at < used {
					shade = scale(col, 72+int(28*rnd(n, 7)), 100)
				} else if at < used+cached {
					shade = scale(col, 36, 100)
				}
				c.rect(240-cell*half+cell*k, y+cell*r, cell-2, cell-2, shade)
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
	blocks(112, used, min(cached, 1-used), ramColor)
	blocks(294, float64(v.part(factVRAM))/1000, 0, vramColor)
	c.say(240, 98, 66, tellable(98, 66), tech, ramColor, "RAM", number(v.facts[factRAM], ""), "%")
	c.ticker(v, 232, 48, ramColor, factRAMUsed, factCached, factCommit)
	c.ticker(v, 282, 48, vramColor, factVRAMUsed, factMemLoad, factVRAMUsed)
	c.say(240, 428, 62, tellable(428, 62), tech, vramColor, "VRAM", number(v.facts[factVRAM], ""), "%")
}

// flows draws two graphs with large numbers, one above and one below.
func (c *canvas) flows(v *view, names [2]fact, lines [2]int, cols [2]rgba) {
	for i, f := range names {
		y := 46 + 112*i
		half := min(chord(y+12), chord(y+106)) - 2
		c.rect(240-half, y, 2*half, 106, hex(0x0D1015))
		c.plot(240-half, y+36, 2*half, 70, v.line(lines[i]), historySize, scale(cols[i], 60, 100))
		c.rect(240-half, y, 5, 106, cols[i])
		name, value, unit := v.tell(f)
		c.live(spot{i, 0, 0, 42}, 240-half+14, y+38, 40, tech, mix(cols[i], white, 0.25), name)
		small := c.measure(tech, 34, unit)
		c.live(spot{i, 0, 0, 41}, 240+half-small-8, y+96, 34, tech, scale(white, 80, 100), unit)
		c.live(spot{i, 0, 0, 40}, 240+half-small-16-c.measure(tech, 62, value), y+96, 62, tech, white, value)
	}
}

func drawStorage(c *canvas, v *view) {
	c.flows(v, [2]fact{factRead, factWrite}, [2]int{lineRead, lineWrite}, [2]rgba{c.gpu, c.cpu})
	c.ticker(v, 318, 54, amber, factIOPS, factBusy, factDiskTemp, factDiskFree)
	drives := make([]int, 0, 4)
	for i := range 4 {
		if v.facts[factDriveC+fact(i)] >= 0 || i == 0 {
			drives = append(drives, i)
		}
	}
	for row := range min(2, len(drives)) {
		i := drives[(row+2*(v.page/2%((len(drives)+1)/2)))%len(drives)]
		f := factDriveC + fact(i)
		y := 332 + 50*row
		half := tellable(y+38, 48)/2 - 2
		value := number(v.facts[f], "%")
		c.left(240-half, y+38, 48, tech, white, string(rune('C'+i)))
		w := 2*half - 46 - c.measure(tech, 48, value) - 10
		c.leds(240-half+42, y+2, w, 38, max(w/11, 1), v.part(f), traffic)
		c.textRight(240+half, y+38, 48, tech, white, value)
	}
}

func drawNetOps(c *canvas, v *view) {
	c.flows(v, [2]fact{factDown, factUp}, [2]int{lineDown, lineUp}, [2]rgba{c.gpu, c.cpu})
	c.ticker(v, 324, 54, amber, factReceived, factSent, factLinkSpeed)
	// logarithmic, from 1 KB/s to 1 GB/s
	for i, f := range []fact{factDown, factUp} {
		y := 342 + 46*i
		level := 0
		if x := v.facts[f]; x > 1000 {
			level = int(1000 * min(math.Log10(x/1000)/6, 1))
		}
		half := chord(y+36) - 8
		c.leds(240-half, y, 2*half, 36, half/7, level, plainColor([]rgba{c.gpu, c.cpu}[i]))
	}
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
		{176, 126, 176, 168}, {304, 126, 304, 168}, {228, 236, 252, 236}, {176, 304, 176, 346}, {304, 304, 304, 346},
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
			c.pipe(p, 14, hex(0x123A2C))
			c.pipe(p, 5, hex(0x2A7A5C))
		}
		for i := range 11 {
			for side := range 2 {
				c.rect(34+226*side+16*i, 162, 8, 148, hex(0xA08850))
			}
		}
	})
	busy := frac(v.t * 0.5)
	c.pulse(paths[0], 1+v.part(factRAM)/250, v.spin[0]*2, 5, ramColor)
	c.pulse(paths[1], 1+v.part(factVRAM)/250, v.spin[1]*2, 5, vramColor)
	c.pulse(paths[2], 1, v.spin[1]*2, 5, c.gpu)
	c.pulse(paths[3], amount(v.facts[factRead]+v.facts[factWrite]), busy, 5, amber)
	c.pulse(paths[4], amount(v.facts[factDown]+v.facts[factUp]), busy, 5, hex(0xC08CFF))
	part := func(x, y, w, h int, col rgba) {
		c.round(x, y, w, h, 9, scale(col, 70, 100))
		c.round(x+3, y+3, w-6, h-6, 7, hex(0x0B0E12))
	}
	part(118, 50, 244, 76, ramColor)
	c.rect(124, 56, 232*v.part([]fact{factRAM, factVRAM}[v.page%2])/1000, 64, scale(ramColor, 38, 100))
	c.say(240, 104, 50, 222, tech, mix(ramColor, white, 0.3), []string{"RAM", "VRAM"}[v.page%2], number(v.facts[[]fact{factRAM, factVRAM}[v.page%2]], ""), "%")
	for i, s := range c.sides(v) {
		x := 22 + 230*i
		part(x, 168, 206, 136, s.col)
		// the chip fills with the load
		h := int(130 * c.ease(spot{i, 0, 0, 79}, s.part()))
		c.rect(x+6, 301-h, 194, h, scale(s.col, 38, 100))
		c.rect(x+6, 301-h, 194, 4, s.col)
		c.text(x+103, 212, 44, tech, mix(s.col, white, 0.3), s.name)
		c.temperature(&s, x+103, 288, 88, 190, tech)
	}
	part(90, 346, 300, 76, amber)
	c.status(v, 399, 42, amber, factRead, factDown, factPower, factDiskTemp)
}

func drawPlant(c *canvas, v *view) {
	s := c.sides(v)
	hot, cold := hex(0xFF5A3C), hex(0x3CA8FF)
	supply := [][]float64{{240, 98, 240, 136, 118, 136, 118, 160}, {240, 98, 240, 136, 362, 136, 362, 160}}
	heat := [][]float64{{118, 306, 118, 350, 196, 350}, {362, 306, 362, 350, 284, 350}}
	c.still(func() {
		c.disc(240, 240, 240, hex(0x0B0E13))
		for _, p := range append(supply, heat...) {
			c.pipe(p, 17, hex(0x39414E))
			c.pipe(p, 11, hex(0x10141A))
		}
	})
	turn := frac(v.t * 0.4)
	c.pulse(supply[0], 1+v.cpuLoadLevel/200, v.spin[0], 5, amber)
	c.pulse(supply[1], 1+v.gpuLoadLevel/200, v.spin[1], 5, amber)
	c.pulse(heat[0], 3, turn, 5, mix(cold, hot, float64(v.cpuTempLevel)/900))
	c.pulse(heat[1], 3, turn, 5, mix(cold, hot, float64(v.gpuTempLevel)/900))
	unit := func(x, y, w, h int, col rgba) {
		c.round(x, y, w, h, 10, hex(0x4A5362))
		c.round(x+3, y+3, w-6, h-6, 8, hex(0x12161D))
		c.rect(x+14, y, w-28, 4, col)
	}
	unit(140, 36, 200, 74, amber)
	c.say(240, 95, 64, 184, tech, amber, "", number(v.facts[factPower], ""), "W")
	for i := range 2 {
		x := 18 + 226*i
		unit(x, 156, 218, 150, s[i].col)
		// the boiler fills with the load
		h := 126 * s[i].loadLevel / 1000
		c.rect(x+10, 296-h, 22, h, s[i].col)
		c.box(x+10, 170, 22, 126, hex(0x4A5362))
		value := orDash(s[i].load)
		labelSize, valueSize := c.fitRow(166, tech, s[i].name, 38, value, c.fit(46, 98, tech, value))
		c.textAt(x+38, 206, labelSize, tech, s[i].col, s[i].name)
		c.textRight(x+212, 207, valueSize, tech, white, value)
		c.temperature(&s[i], x+122, 288, 86, 172, tech)
	}
	c.disc(240, 350, 46, hex(0x4A5362))
	c.disc(240, 350, 42, hex(0x12161D))
	c.fan(240, 350, 38, v.spin[1], hex(0x7E8CA4), hex(0x12161D))
	c.status(v, 438, 46, gray, factFanRPM, factDiskTemp, factRAM, factVRAM)
}
