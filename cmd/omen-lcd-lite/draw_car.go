package main

import (
	"math"
	"strconv"
	"strings"
)

// Instruments of cars, and a few more animated templates.

const cars = "車のメーター"

var carTemplates = []template{
	{"car-sport", cars, "スポーツタコ", "赤い針がCPU、外側の弧がGPUの使用率", usesBoth, 0, dialSport(false)},
	{"car-white", cars, "ホワイトメーター", "白い文字盤に赤い針のタコメーター", usesBoth, 0, dialSport(true)},
	{"car-classic", cars, "クラシックメーター", "メッキの縁のメーター。CPUとGPUを交互に表示", usesBoth | pages, 0, drawCarClassic},
	{"car-digital", cars, "デジタルダッシュ", "80年代風の光るバーとデジタル数字", usesBoth, 0, drawCarDigital},
	{"car-ev", cars, "EVメーター", "電力を大きく示す、電気自動車風の計器", usesBoth | animated, factMask(factPower, factPowerLimit), drawCarEV},
	{"car-twin", cars, "2連メーター", "CPUとGPUの大きなメーターを左右に並べた計器盤", usesBoth, 0, drawCarTwin},
	{"car-triple", cars, "3連メーター", "温度2つと電力の追加メーター", usesBoth, factMask(factPower, factPowerLimit), drawCarTriple},
	{"car-night", cars, "ナイトドライブ", "夕日へ走る道。忙しいほど速い", usesBoth | animated, 0, drawCarNight},
	{"car-hyper", cars, "ハイパーカー", "左がCPU、右がGPUの光る羽根", usesBoth, 0, drawCarHyper},
	{"car-engine", cars, "エンジン", "4気筒が動く。忙しいほど回転が上がる", usesBoth | animated, ramFacts, drawCarEngine},
	{"car-retro", cars, "横長スピードメーター", "60年代風の横に伸びる目盛り", usesBoth, 0, drawCarRetro},
	{"eclipse", cool, "日食", "忙しいほどコロナが燃え上がる", usesBoth | animated, 0, drawEclipse},
	{"thunder", cool, "稲妻", "輪を走る稲妻", usesBoth | animated, 0, drawThunder},
	{"galaxy", cool, "銀河", "ゆっくり回る渦巻銀河", usesBoth | animated, 0, drawGalaxy},
	{"stealth", cool, "ステルス", "面の縁が光る黒い装甲", usesBoth | animated, 0, drawStealth},
}

// marks draws the scale of a dial: n steps with numerals and small ones between.
type marks struct {
	cx, cy       int
	r            float64
	start, sweep float64
	n, minor     int
	hot          int // the first step that is red
	ink, red     rgba
	size         int     // of the numerals, 0 for none
	inset        float64 // of the numerals
	w            weight
	name         func(i int) string
}

func (c *canvas) marks(m marks) {
	for i := range m.n*m.minor + 1 {
		a := m.start + m.sweep*float64(i)/float64(m.n*m.minor)
		long, width, col := 0.055*m.r, 2.5, m.ink
		if i >= m.hot*m.minor {
			col = m.red
		}
		if i%m.minor == 0 {
			long, width = 0.12*m.r, 6
		}
		x0, y0 := polar(m.cx, m.cy, m.r, a)
		x1, y1 := polar(m.cx, m.cy, m.r-long, a)
		c.stick(x0, y0, x1, y1, width, width*0.7, col)
		if i%m.minor == 0 && m.size > 0 {
			x, y := polar(m.cx, m.cy, m.r-m.inset, a)
			c.text(int(x), int(y)+m.size*35/100, m.size, m.w, col, m.name(i/m.minor))
		}
	}
}

// pointer is a needle with a light around it and a cap.
func (c *canvas) pointer(cx, cy int, length, width, angle float64, col rgba, shine float64) {
	fx, fy := float64(cx), float64(cy)
	if shine > 0 {
		x0, y0 := polar(cx, cy, length*0.3, angle)
		x1, y1 := polar(cx, cy, length, angle)
		c.stick(x0, y0, x1, y1, width*2.6, width*2, fade(col, 0.22*shine))
	}
	x0, y0 := polar(cx, cy, -length*0.16, angle)
	x1, y1 := polar(cx, cy, length, angle)
	c.stick(x0, y0, x1, y1, width*1.3, width*0.45, col)
	c.disc(fx, fy, width*2.3, hex(0x3A3E46))
	c.disc(fx, fy, width*1.9, hex(0x14161A))
}

func dialSport(light bool) func(*canvas, *view) {
	face, ink, redInk, rim := hex(0x08090B), white, red, hex(0x30343C)
	if light {
		face, ink, redInk, rim = hex(0xECEDEF), hex(0x16181C), hex(0xD01420), hex(0x9A9EA6)
	}
	return func(c *canvas, v *view) {
		s := c.sides(v)
		c.still(func() {
			c.disc(240, 240, 240, rim)
			c.disc(240, 240, 234, face)
			c.arc(240, 240, 205, 9, -135+225*0.8, 225*0.2, redInk)
			c.marks(marks{240, 240, 210, -135, 225, 10, 5, 8, ink, redInk, 46, 50, tech, strconv.Itoa})
		})
		c.arc(240, 240, 224, 11, -135, 225, scale(rim, 60, 100))
		if s[1].loadLevel > 0 {
			c.arc(240, 240, 224, 11, -135, 0.225*float64(s[1].loadLevel), s[1].col)
		}
		c.unit = mix(ink, face, 0.35)
		// the open quarter holds the CPU, the place below the hub the GPU
		hot := func(s *side) rgba {
			if s.tempLevel >= 750 {
				return redInk
			}
			return ink
		}
		text := orDash(s[0].temp)
		c.text(344, 300, 40, tech, redInk, "CPU")
		c.value(340, 372, c.fit(88, 154, tech, text), tech, hot(&s[0]), text)
		text = orDash(s[1].temp)
		c.text(214, 368, 40, tech, mix(s[1].col, ink, 0.25), "GPU")
		c.value(222, 432, c.fit(72, 128, tech, text), tech, hot(&s[1]), text)
		c.pointer(240, 240, 176, 11, -135+0.225*float64(s[0].loadLevel), hex(0xFF2A2A), float64(s[0].loadLevel)/1000)
	}
}

func drawCarClassic(c *canvas, v *view) {
	cream := hex(0xF2E6C4)
	c.still(func() {
		c.halo(240, 240, 228, 24, func(at float64) rgba {
			k := 0.5 + 0.5*math.Cos(4*math.Pi*at+0.7)
			return mix(hex(0x55585E), hex(0xF4F6FA), k*k)
		})
		c.disc(240, 240, 215, hex(0x14110D))
		c.disc(240, 240, 211, hex(0x0C1512))
		c.marks(marks{240, 240, 204, -135, 270, 5, 4, 4, cream, hex(0xF0583A), 46, 52, regular, func(i int) string { return strconv.Itoa(20 * i) }})
		c.round(168, 318, 144, 78, 10, hex(0x77705C))
		c.round(171, 321, 138, 72, 8, hex(0x050605))
	})
	s := c.sides(v)[v.page%2]
	c.liveText(240, 174, 48, regular, mix(s.col, cream, 0.3), s.name)
	c.unit = scale(cream, 70, 100)
	text, col := orDash(s.temp), s.heat()
	if col == white {
		col = cream
	}
	c.value(236, 380, c.fit(70, 124, bold, text), bold, col, text)
	at := c.ease(spot{0, 0, 0, 60}, float64(s.loadLevel)/1000)
	c.pointer(240, 240, 158, 9, -135+270*at, hex(0xFF7A30), 0)
}

// numerals writes digits of light segments around x.
func (c *canvas) numerals(x, y int, h float64, room int, col rgba, s string) {
	s = strings.TrimRight(s, "°%")
	if strings.Trim(s, "0123456789") != "" || s == "" {
		c.liveText(x, y+int(h*0.7), int(h), tech, col, "--")
		return
	}
	w := h * 0.5
	gap := h * 0.27
	if total := float64(len(s))*(w+gap) - gap; total > float64(room) {
		k := float64(room) / total
		w, gap = w*k, gap*k
	}
	left := float64(x) - (float64(len(s))*(w+gap)-gap)/2
	for i := range len(s) {
		c.segment(left+float64(i)*(w+gap), float64(y), w, h, h*0.14, s[i], col)
	}
}

func drawCarDigital(c *canvas, v *view) {
	c.wash(hex(0x02060A), hex(0x040C10))
	s := c.sides(v)
	cyan, green := hex(0x3CF0E0), hex(0x5CFF7A)
	const n = 26
	for i := range n {
		at := float64(i) / (n - 1)
		h := 26 + int(86*at*at)
		x := 58 + 14*i
		col := gradient(cyan, green, amber, red)(at)
		if i*1000 >= s[0].loadLevel*n {
			col = scale(col, 14, 100)
		}
		top := 172 - h - int(34*math.Sin(math.Pi*at))
		c.rect(x, top, 10, h, col)
	}
	for i := range s {
		x := 138 + 204*i
		col := cyan
		if s[i].tempLevel >= 875 {
			col = red
		} else if s[i].tempLevel >= 750 {
			col = amber
		}
		c.text(x, 222, 42, tech, []rgba{cyan, green}[i], s[i].name)
		c.numerals(x, 242, 100, 168, col, orDash(s[i].temp))
	}
	c.rect(239, 200, 2, 146, hex(0x12343A))
	c.leds(98, 364, 284, 26, 26, s[1].loadLevel, traffic)
	load := orDash(s[1].load)
	labelSize, valueSize := c.fitRow(2*chord(442)-14, tech, "GPU", 40, load, 60)
	c.parts(240, 442, 14, part{labelSize, tech, green, "GPU"}, part{valueSize, tech, white, load})
}

func drawCarEV(c *canvas, v *view) {
	s := c.sides(v)
	level, text, unit := v.ratio(factPower, factPowerLimit), number(v.facts[factPower], ""), "W"
	if v.facts[factPower] < 0 {
		level, text, unit = s[0].loadLevel, strings.TrimSuffix(orDash(s[0].load), "%"), "%"
	}
	c.wash(hex(0x05070C), hex(0x0A1020))
	cold, warm := hex(0x20E0FF), hex(0x9A5CFF)
	c.gauge(ringKey{240, 240, 214, 30, -120, 240}, level, hex(0x161C2A), true, gradient(cold, warm, hex(0xFF4C9A)))
	if level > 0 {
		a := -120 + 0.24*float64(level)
		x, y := polar(240, 240, 214, a)
		c.glow(x, y, 48, mix(cold, warm, float64(level)/700), 0.75+0.2*wave(v.t*0.5))
	}
	// light flows along the inner rim
	for i := range 3 {
		a := -120 + 240*frac(v.t*0.12+float64(i)/3)
		c.arc(240, 240, 188, 3, a, min(22, 120-a), scale(cold, 60, 100))
	}
	c.liveText(240, 218, 142, light, white, text)
	c.text(240, 262, 40, regular, gray, unit)
	for i := range s {
		x := 162 + 156*i
		c.text(x, 322, 40, regular, []rgba{cold, warm}[i], s[i].name)
		c.temperature(&s[i], x, 386, 76, 146, regular)
	}
}

func drawCarTwin(c *canvas, v *view) {
	s := c.sides(v)
	const r, start, sweep = 117, -120.0, 240.0
	c.still(func() {
		c.wash(hex(0x1A1D23), hex(0x08090B))
		for i := range s {
			x := 121 + 238*i
			fx := float64(x)
			c.halo(x, 240, r-5, 10, func(at float64) rgba { // the metal rim
				k := 0.5 + 0.5*math.Cos(4*math.Pi*at+0.7)
				return mix(hex(0x3A3E46), hex(0xE6EAF0), k*k)
			})
			c.disc(fx, 240, r-10, hex(0x050608))
			c.arc(fx, 240, r-31, 5, start+sweep*0.8, sweep*0.2, red)
			c.marks(marks{x, 240, r - 27, start, sweep, 5, 4, 4, white, red, 38, 33, tech, func(i int) string { return strconv.Itoa(2 * i) }})
			c.text(134+212*i, 104, 44, tech, s[i].col, s[i].name)
		}
	})
	// shift lights for the busier one
	const n = 13
	most := max(s[0].loadLevel, s[1].loadLevel)
	for i := range n {
		at := float64(i) / (n - 1)
		x, y := polar(240, 240, 222, -36+72*at)
		col := traffic(at)
		if i*1000 < most*n {
			c.glow(x, y, 18, col, 0.5)
			c.disc(x, y, 7, col)
		} else {
			c.disc(x, y, 7, scale(col, 18, 100))
		}
	}
	for i := range s {
		x := 121 + 238*i
		c.arc(float64(x), 240, r-17, 9, start, sweep, scale(s[i].col, 18, 100))
		if s[i].loadLevel > 0 {
			c.arc(float64(x), 240, r-17, 9, start, sweep*s[i].part(), s[i].col)
		}
		c.temperature(&s[i], x-3, 330, 62, 104, tech)
		c.usage(&s[i], 142+196*i, 408, 54, 124, tech)
		c.pointer(x, 240, 86, 8, start+sweep*s[i].part(), hex(0xFF3020), 1)
	}
}

func drawCarTriple(c *canvas, v *view) {
	s := c.sides(v)
	places := [3][2]int{{130, 160}, {350, 160}, {240, 352}}
	const r = 104
	glow := hex(0xFF9A3C)
	c.still(func() {
		c.disc(240, 240, 240, hex(0x15171B))
		for y := 0; y < lcdSize; y += 12 { // carbon
			for x := (y / 12 % 2) * 12; x < lcdSize; x += 24 {
				c.rect(x, y, 12, 12, hex(0x1B1E23))
			}
		}
		for i, p := range places {
			fx, fy := float64(p[0]), float64(p[1])
			c.disc(fx, fy, r, hex(0x5A606A))
			c.disc(fx, fy, r-4, hex(0x060708))
			c.marks(marks{p[0], p[1], r - 9, -135, 270, 8, 2, 7, glow, red, 0, 0, tech, nil})
			c.text(p[0], p[1]-20, 40, tech, []rgba{s[0].col, s[1].col, amber}[i], []string{"CPU", "GPU", "WATT"}[i])
		}
	})
	texts := [3]string{orDash(s[0].temp), orDash(s[1].temp), number(v.facts[factPower], "")}
	levels := [3]int{s[0].tempLevel, s[1].tempLevel, v.ratio(factPower, factPowerLimit)}
	cols := [3]rgba{s[0].heat(), s[1].heat(), white}
	for i, p := range places {
		c.value(p[0], p[1]+72, c.fit(68, 122, tech, texts[i]), tech, cols[i], texts[i])
		c.pointer(p[0], p[1], r-20, 7, -135+0.27*float64(levels[i]), hex(0xFF3020), 1)
	}
}

func drawCarNight(c *canvas, v *view) {
	s := c.sides(v)
	const horizon = 262
	c.still(func() {
		for y := range horizon {
			c.rect(0, y, lcdSize, 1, gradient(hex(0x12062E), hex(0x4A1060), hex(0xD8386C), hex(0xFFA04C))(float64(y)/horizon))
		}
		for y := 150; y < horizon; y++ { // the sun, in stripes
			d := float64(y - 250)
			if w := int(math.Sqrt(max(98*98-d*d, 0))); (y-150)%16 > (y-150)/14 {
				c.rect(240-w, y, 2*w, 1, mix(hex(0xFFE27A), hex(0xFF4C7C), float64(y-150)/112))
			}
		}
		for i := range 40 {
			h := 8 + int(34*rnd(i, 5))
			if i > 14 && i < 25 {
				h = h / 3
			}
			c.rect(12*i, horizon-h, 12, h, hex(0x180A2C))
		}
		c.rect(0, horizon, lcdSize, lcdSize-horizon, hex(0x140A22))
		c.at(0, 0, 1, 0).poly(222, horizon, 258, horizon, 470, 480, 10, 480).fill(hex(0x1C1A28))
	})
	// marks on the road come closer
	turn := frac(v.spin[0] * 2)
	for i := range 6 {
		z0 := (float64(i) + turn) / 6
		z1 := z0 + 0.07
		y := func(z float64) float64 { return horizon + 218*z*z }
		w := func(z float64) float64 { return 1 + 9*z*z }
		c.at(0, 0, 1, 0).poly(240-w(z0), y(z0), 240+w(z0), y(z0), 240+w(z1), y(z1), 240-w(z1), y(z1)).fill(hex(0xFFE9B0))
		for side := -1.0; side <= 1; side += 2 {
			x := func(z float64) float64 { return 240 + side*(20+216*z*z) }
			c.stick(x(z0), y(z0), x(z1), y(z1), 2+5*z0, 2+5*z1, []rgba{s[0].col, s[1].col}[int(side+1)/2])
		}
	}
	for i := range s {
		x := 158 + 164*i
		c.text(x, 80, 42, tech, mix(s[i].col, white, 0.35), s[i].name)
		c.unit = white
		c.temperature(&s[i], x, 150, 84, 152, tech)
		// the sides of the screen show the loads
		sign := float64(2*i - 1)
		c.arc(240, 240, 228, 14, sign*165, -sign*110, fade(rgb(0, 0, 0), 0.45))
		if s[i].loadLevel > 0 {
			c.arc(240, 240, 228, 14, sign*165, -sign*110*s[i].part(), s[i].col)
		}
	}
}

func drawCarHyper(c *canvas, v *view) {
	s := c.sides(v)
	const n = 22
	for i := range s {
		sign := float64(2*i - 1)
		shade := gradient(scale(s[i].col, 60, 100), s[i].col, mix(s[i].col, white, 0.45))
		for k := range n {
			at := float64(k) / (n - 1)
			col := shade(at)
			if k*1000 >= s[i].loadLevel*n {
				col = scale(s[i].col, 13, 100)
			}
			a := sign * (166 - 152*at)
			long := 22 + 46*math.Pow(at, 1.4)
			x0, y0 := polar(240, 240, 234, a)
			x1, y1 := polar(240, 240, 234-long, a+sign*9)
			c.stick(x0, y0, x1, y1, 13, 5, col)
		}
	}
	for i := range s {
		c.temperature(&s[i], 240, 232+92*i, 104, 210, tech)
		c.text(240, 142+232*i, 42, tech, s[i].col, s[i].name)
	}
	c.rect(180, 240, 120, 3, hex(0x3A3E48))
}

func drawCarEngine(c *canvas, v *view) {
	s := c.sides(v)
	c.wash(hex(0x0A0C10), hex(0x14181E))
	for i := range s {
		x := 164 + 152*i
		c.text(x, 78, 42, tech, s[i].col, s[i].name)
		c.temperature(&s[i], x, 148, 82, 146, tech)
	}
	const top, crank = 172.0, 376.0
	steel, dark := hex(0xAEB6C2), hex(0x2A303A)
	turn := v.spin[0] * 2
	for i := range 4 {
		x := 114 + 84*float64(i)
		phase := frac(turn + []float64{0, 0.5, 0.5, 0}[i])
		sn, cs := math.Sincos(2 * math.Pi * phase)
		y := top + 52 - 32*cs // the head of the piston
		px, py := x+20*sn, crank-32*cs
		c.rect(int(x)-38, top, 76, 150, dark)
		c.rect(int(x)-31, top+6, 62, 144, hex(0x0C0E12))
		// it burns after the highest point, in two cylinders of four
		if burn := max(0, 1-phase*3); frac((turn+[]float64{0, 1.5, 0.5, 1}[i])/2) < 0.5 && burn > 0 {
			c.glow(x, top+16, 52, []rgba{s[0].col, s[1].col}[i%2], burn*(0.5+0.5*s[i%2].part()))
			c.disc(x, top+12, 10*burn, hex(0xFFF0C0))
		}
		c.stick(x, y+24, px, py, 13, 17, hex(0x79828F))
		c.round(int(x)-29, int(y), 58, 44, 6, steel)
		for k := range 2 {
			c.rect(int(x)-29, int(y)+8+9*k, 58, 3, hex(0x545C68))
		}
		c.disc(px, py, 13, steel)
		c.disc(px, py, 6, dark)
	}
	c.rect(64, int(crank)-3, 352, 6, hex(0x545C68))
	c.parts(240, 454, 10, part{42, tech, gray, "RAM"}, part{48, tech, white, number(v.facts[factRAM], "")})
}

func drawCarRetro(c *canvas, v *view) {
	cream := hex(0xF4EAD0)
	s := c.sides(v)
	const w = 372
	c.still(func() {
		c.disc(240, 240, 240, hex(0x5A1410))
		c.disc(240, 240, 233, hex(0x7A1C16))
		c.rect(0, 238, lcdSize, 5, hex(0xC8CCD4))
		for i := range 2 {
			y := 150 + 112*i
			c.round(240-w/2-9, y-9, w+18, 78, 14, hex(0xD4D8E0))
			c.round(240-w/2-4, y-4, w+8, 68, 10, hex(0x12100E))
		}
	})
	for i := range s {
		y := 150 + 112*i
		x := 240 - w/2
		on := w * s[i].loadLevel / 1000
		c.rect(x, y, on, 60, []rgba{hex(0xE8481E), hex(0x2C8CC8)}[i])
		for k := range 21 {
			long := 14
			if k%5 == 0 {
				long = 26
			}
			c.rect(x+6+(w-14)*k/20, y+60-long, 3, long, cream)
		}
		c.rect(x+max(on-3, 0), y-2, 6, 64, white)
		c.unit = cream
		at := []int{122, 402}[i]
		text, col := orDash(s[i].temp), s[i].heat()
		if col == white {
			col = cream
		}
		c.text(166, at-4, 44, bold, cream, s[i].name)
		c.value(286, at, c.fit(80, 144, bold, text), bold, col, text)
	}
}

func drawEclipse(c *canvas, v *view) {
	s := c.sides(v)
	heat := 0.25 + 0.75*max(s[0].part(), s[1].part())
	c.glow(240, 240, 240, mix(s[0].col, s[1].col, 0.5+0.5*wave(v.t*0.05)), 0.45+0.3*heat)
	const n = 72
	for i := range n {
		k := 0.5 + 0.5*wave(v.t*(0.12+0.2*rnd(i, 1))+rnd(i, 2))
		long := 14 + (18+58*heat)*k*(0.4+0.6*rnd(i, 3))
		a := 360*float64(i)/n + 6*wave(v.t*0.07+rnd(i, 4))
		col := s[0].col
		if i < n/2 {
			col = s[1].col
		}
		x0, y0 := polar(240, 240, 152, a)
		x1, y1 := polar(240, 240, 156+long, a+3)
		c.stick(x0, y0, x1, y1, 13, 1, fade(mix(col, white, 0.25+0.3*k), 0.35+0.4*k))
	}
	c.disc(240, 240, 160, mix(s[0].col, white, 0.75))
	c.disc(241, 241, 157, rgb(4, 4, 7))
	x, y := polar(240, 240, 156, 48)
	c.glow(x, y, 36+3*wave(v.t*0.3), white, 0.9)
	for i := range s {
		c.pair(&s[i], 172+136*i, 262, 84, tech)
	}
}

func drawThunder(c *canvas, v *view) {
	s := c.sides(v)
	c.glow(240, 240, 238, mix(s[1].col, hex(0x3040FF), 0.5), 0.3)
	c.halo(240, 240, 196, 4, plainColor(hex(0x2A3050)))
	step := math.Floor(v.t * 12) // bolts change twelve times a second
	for i := range s {
		bolts := 1 + int(4*s[i].part())
		for b := range bolts {
			id := int(step)*7 + b*13 + i*101
			start := 360 * rnd(id/3, 11+i)
			sweep := 50 + 70*rnd(id, 12)
			const n = 14
			px, py := 0.0, 0.0
			for k := range n + 1 {
				off := (rnd(id*31+k, 13) - 0.5) * 44 * math.Sin(math.Pi*float64(k)/n)
				x, y := polar(240, 240, 196+off, start+sweep*float64(k)/n)
				if k > 0 {
					c.stick(px, py, x, y, 9, 9, fade(s[i].col, 0.35))
					c.stick(px, py, x, y, 3.5, 3.5, mix(s[i].col, white, 0.7))
				}
				px, py = x, y
			}
			c.glow(px, py, 30, s[i].col, 0.8)
		}
		c.pair(&s[i], 172+136*i, 262, 86, tech)
	}
}

func drawGalaxy(c *canvas, v *view) {
	s := c.sides(v)
	c.glow(240, 240, 236, hex(0x30206A), 0.6)
	turn := 360 * frac(v.t*0.02)
	for i := range 220 { // two arms, and a few stars between them
		at := frac(float64(i) * 0.61803)
		r := 40 + 195*at
		off := 2*rnd(i, 2) - 1
		a := turn + 180*float64(i%2) + 330*math.Sqrt(at) + 80*off*off*off
		x, y := polar(240, 240, r, a)
		col := mix(s[i%2].col, white, 0.15+0.5*rnd(i, 3))
		if i%6 < 2 {
			c.glow(x, y, 18+16*rnd(i, 5), s[i%2].col, 0.3+0.25*s[i%2].part())
		}
		c.disc(x, y, 1.4+2.6*rnd(i, 4), scale(col, 50+int(50*rnd(i, 6)), 100))
	}
	c.disc(240, 240, 132, fade(rgb(5, 4, 14), 0.6))
	for i := range s {
		c.pair(&s[i], 174+132*i, 262, 82, tech)
	}
}

func drawStealth(c *canvas, v *view) {
	s := c.sides(v)
	const n = 10
	c.still(func() { c.disc(240, 240, 240, hex(0x090A0D)) })
	for i := range n {
		a0, a1 := 360*float64(i)/n, 360*float64(i+1)/n
		mid := (a0 + a1) / 2
		side := &s[1]
		if mid > 180 {
			side = &s[0]
		}
		x0, y0 := polar(240, 240, 236, a0)
		x1, y1 := polar(240, 240, 236, a1)
		x2, y2 := polar(240, 240, 158, mid)
		x3, y3 := polar(240, 240, 158, a0-180/n)
		shine := 0.5 + 0.5*wave(v.t*0.12+float64(i)/n)
		c.at(0, 0, 1, 0).poly(x0, y0, x1, y1, x2, y2).fill(mix(hex(0x14171D), hex(0x353B47), shine))
		c.at(0, 0, 1, 0).poly(x0, y0, x2, y2, x3, y3).fill(mix(hex(0x0E1014), hex(0x23272F), 1-shine))
		up := mid // the edges light up from below with the load
		if up > 180 {
			up = 360 - up
		}
		edge := scale(side.col, 22, 100)
		if 180-up < 180*side.part()+1 {
			edge = mix(side.col, white, 0.35*shine)
			c.stick(x0, y0, x2, y2, 11, 11, fade(side.col, 0.25))
			c.stick(x2, y2, x1, y1, 11, 11, fade(side.col, 0.25))
		}
		c.stick(x0, y0, x2, y2, 3.5, 3.5, edge)
		c.stick(x2, y2, x1, y1, 3.5, 3.5, edge)
	}
	for i := range s {
		c.pair(&s[i], 172+136*i, 262, 84, tech)
	}
}
