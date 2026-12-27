package main

import (
	"math"
	"strconv"
)

func (s *side) part() float64 { return float64(s.loadLevel) / 1000 }

// pair writes the headline of a side with its name above.
func (c *canvas) pair(s *side, x, y, size int, w weight) {
	big, small, col := s.headline()
	room := 2*max(x-240, 240-x) - 4
	c.text(x, y-size*7/8, max(size*2/5, 26), w, s.col, s.name)
	c.value(x, y, c.fit(size, room, w, big), w, col, big)
	if small != "" {
		low := max(size/2, 34)
		c.value(x, y+low*7/8+4, c.fit(low, room, w, small), w, white, small)
	}
}

func drawNeon(c *canvas, v *view) {
	for i, s := range c.sides(v) {
		radius, part := 212-40*i, s.part()
		at := frac(v.spin[i])
		if i == 1 {
			at = 1 - at
		}
		c.halo(240, 240, radius, 22, func(p float64) rgba {
			d := math.Abs(p - at)
			d = min(d, 1-d)
			k := max(0, 1-d*9)
			if p > part {
				return scale(s.col, 12+int(26*k*k), 100)
			}
			return mix(scale(s.col, 78, 100), white, 0.75*k*k)
		})
		x, y := polar(240, 240, float64(radius), 360*at)
		c.glow(x, y, 58, s.col, 0.8)
		if part > 0 && part < 1 {
			ex, ey := polar(240, 240, float64(radius), 360*part)
			c.glow(ex, ey, 34, s.col, 0.9)
		}
		c.pair(&s, 172+136*i, 260, 84, tech)
	}
}

func drawHUD(c *canvas, v *view) {
	line := scale(c.gpu, 45, 100)
	for i := range 3 {
		c.arc(240, 240, 232, 4, 360*frac(v.t*0.02)+float64(i*120), 82, line)
	}
	for i := range 40 {
		a := float64(i*9) - 360*frac(v.t*0.011)
		x0, y0 := polar(240, 240, 214, a)
		x1, y1 := polar(240, 240, [2]float64{221, 225}[i%2], a)
		c.stick(x0, y0, x1, y1, 2, 2, line)
	}
	for i, s := range c.sides(v) {
		sign := float64(2*i - 1)
		const n = 22
		for k := range n {
			col := scale(s.col, 16, 100)
			if float64(k) < s.part()*n {
				col = s.col
			}
			c.arc(240, 240, 194, 20, sign*(152-float64(k)*5.9)-2, 4, col)
		}
		c.arc(240, 240, 172, 3, sign*360*frac(v.spin[i]), 50, s.col)
		c.pair(&s, 240+int(sign)*76, 260, 84, tech)
	}
	c.stick(240, 188, 240, 292, 1.5, 1.5, line)
	for i := range 4 {
		x, y := polar(240, 240, 150, float64(45+90*i))
		dx, dy := polar(0, 0, 14, float64(45+90*i+180))
		c.stick(x, y, x+dx, y+dy, 3, 3, white)
	}
	b := 0.45 + 0.4*wave(v.t*0.6)
	c.disc(240, 108, 4, mix(line, red, b))
}

// needle points to an angle from the center of a gauge.
func (c *canvas) needle(cx, cy, length, width, angle float64, col rgba) {
	x, y := cx+length*math.Sin(angle*math.Pi/180), cy-length*math.Cos(angle*math.Pi/180)
	bx, by := cx-0.16*length*math.Sin(angle*math.Pi/180), cy+0.16*length*math.Cos(angle*math.Pi/180)
	c.stick(bx, by, x, y, width, width/4, col)
}

func drawSpeed(c *canvas, v *view) {
	s := c.sides(v)
	c.still(c.speedDial)
	c.ring(ringKey{240, 240, 128, 10, 225, 270}, s[1].loadLevel, s[1].col)
	c.needle(240, 240, 196, 13, 225+0.27*float64(s[0].loadLevel), s[0].col)
	c.disc(240, 240, 74, rgb(26, 28, 34))
	c.disc(240, 240, 70, rgb(10, 11, 14))
	c.text(240, 204, 28, tech, s[0].col, "CPU")
	c.value(240, 254, 56, tech, s[0].heat(), orDash(s[0].temp))
	c.value(240, 292, 38, tech, white, orDash(s[0].load))
	c.text(240, 358, 30, tech, s[1].col, "GPU")
	c.value(186, 406, 46, tech, s[1].heat(), orDash(s[1].temp))
	c.value(292, 406, 46, tech, white, orDash(s[1].load))
}

func (c *canvas) speedDial() {
	c.arc(240, 240, 230, 6, 225, 216, scale(white, 30, 100))
	c.arc(240, 240, 230, 6, 441, 54, red)
	for i := range 51 {
		a := 225 + float64(i)*5.4
		long, w, col := 10.0, 2.0, gray
		if i%5 == 0 {
			long, w, col = 22, 4, white
		}
		if i >= 40 {
			col = red
		}
		x0, y0 := polar(240, 240, 220, a)
		x1, y1 := polar(240, 240, 220-long, a)
		c.stick(x0, y0, x1, y1, w, w, col)
		if i%10 == 0 {
			x, y := polar(240, 240, 172, a)
			c.text(int(x), int(y)+10, 30, tech, col, strconv.Itoa(i*2))
		}
	}
}

func (c *canvas) twinDials() {
	for i := range 2 {
		x := 128 + 224*i
		c.arc(float64(x), 220, 104, 3, 225, 270, gray)
		for k := range 11 {
			a := 225 + 27*float64(k)
			x0, y0 := polar(x, 220, 98, a)
			x1, y1 := polar(x, 220, 84, a)
			col := white
			if k >= 8 {
				col = red
			}
			c.stick(x0, y0, x1, y1, 4, 4, col)
			if k%5 == 0 {
				tx, ty := polar(x, 220, 64, a)
				c.text(int(tx), int(ty)+8, 22, tech, gray, strconv.Itoa(k*10))
			}
		}
	}
}

func drawTwin(c *canvas, v *view) {
	c.still(c.twinDials)
	for i, s := range c.sides(v) {
		x := 128 + 224*i
		fx := float64(x)
		c.needle(fx, 220, 88, 9, 225+0.27*float64(s.loadLevel), s.col)
		c.disc(fx, 220, 13, s.col)
		c.disc(fx, 220, 6, rgb(10, 11, 14))
		c.text(x, 300, 32, tech, s.col, s.name)
		big, small, col := s.headline()
		c.value(x+22-44*i, 360, 64, tech, col, big)
		c.value(x+46-92*i, 406, 44, tech, white, small)
	}
}

func drawReactor(c *canvas, v *view) {
	s := c.sides(v)
	beat := 0.5 + 0.5*wave(v.spin[0]*2)
	power := 0.35 + 0.45*s[0].part() + 0.2*beat
	c.glow(240, 240, 236, s[1].col, 0.22+0.25*s[1].part())
	c.glow(240, 240, 150, s[0].col, power)
	for i := range 10 {
		c.arc(240, 240, 208, 34, 360*frac(v.spin[1])+float64(i*36), 27, mix(scale(s[1].col, 22, 100), s[1].col, s[1].part()*1.4-float64(i)*0.05))
	}
	c.arc(240, 240, 180, 3, 0, 360, s[1].col)
	for i := range 3 {
		c.arc(240, 240, 158, 14, -360*frac(v.spin[0]*2)+float64(i*120), 78, s[0].col)
	}
	c.arc(240, 240, 138, 2, 0, 360, scale(s[0].col, 60, 100))
	c.disc(240, 240, 126, rgb(12, 13, 18))
	c.rect(239, 188, 2, 104, dim)
	for i := range s {
		c.pair(&s[i], 180+120*i, 256, 66, tech)
	}
}

func drawTurbine(c *canvas, v *view) {
	s := c.sides(v)
	const blades = 14
	for i := range blades {
		a := 360 * (frac(v.spin[0]) + float64(i)/blades)
		shade := 0.35 + 0.3*(0.5+0.5*math.Cos((a-40)*math.Pi/180))
		c.at(240, 240, 1, a).move(-6, -88).quad(8, -150, 46, -196).quad(26, -204, -4, -202).quad(-26, -140, -24, -88).
			fill(mix(rgb(24, 27, 34), s[0].col, shade))
	}
	c.ring(ringKey{240, 240, 224, 18, 0, 360}, s[1].loadLevel, s[1].col)
	c.disc(240, 240, 112, rgb(30, 33, 40))
	c.disc(240, 240, 107, rgb(10, 11, 14))
	c.rect(239, 196, 2, 92, dim)
	for i := range s {
		c.pair(&s[i], 186+108*i, 256, 58, tech)
	}
}

func drawRadar(c *canvas, v *view) {
	green := mix(c.cpu, c.gpu, 0.5)
	turn := frac(v.t / 4)
	c.still(func() {
		for r := 60; r <= 228; r += 56 {
			c.arc(240, 240, float64(r), 1.5, 0, 360, scale(green, 40, 100))
		}
		for i := range 12 {
			x0, y0 := polar(240, 240, 60, float64(30*i))
			x1, y1 := polar(240, 240, 228, float64(30*i))
			c.stick(x0, y0, x1, y1, 1, 1, scale(green, 22, 100))
		}
	})
	c.beam(240, 240, 228, green, func(at float64) float64 {
		k := max(1-frac(turn-at)*4, 0)
		return 0.55 * k * k
	})
	x, y := polar(240, 240, 228, 360*turn)
	c.stick(240, 240, x, y, 3, 3, green)
	for i, s := range c.sides(v) {
		at := []float64{0.86, 0.32}[i]
		age := frac(turn - at)
		x, y := polar(240, 240, 60+160*s.part(), 360*at)
		c.glow(x, y, 40, s.col, 1.2*(1-age)*(1-age))
		c.disc(x, y, 9, mix(scale(s.col, 60, 100), white, (1-age)*(1-age)))
		tx := 140 + 200*i
		c.text(tx, 250, 30, tech, s.col, s.name)
		big, small, col := s.headline()
		c.value(tx, 308, 62, tech, col, big)
		c.value(tx, 348, 40, tech, white, small)
	}
}

func drawMatrix(c *canvas, v *view) {
	const cell, signs = 24, "0123456789ABCDEFXYZ+-*<>=#$%"
	for col := range lcdSize / cell {
		speed := 5 + 9*rnd(col, 1)
		const length = 13
		head := frac(v.t*speed/40+rnd(col, 2)) * 40
		s := c.cpu
		if col >= lcdSize/cell/2 {
			s = c.gpu
		}
		for i := range length {
			row := int(head) - i
			if row < 0 || row >= lcdSize/cell+1 {
				continue
			}
			x, y := col*cell+5, row*cell+20
			if math.Hypot(float64(x-233), float64(y-247)) > 246 || (y > 178 && y < 330 && x > 60 && x < 410) {
				continue
			}
			shade := mix(s, rgb(0, 0, 0), float64(i)/length)
			if i == 0 {
				shade = white
			}
			n := int(rnd(col*64+row, int(v.t*2+4*rnd(col+row*7, 3))) * float64(len(signs)))
			c.textAt(x, y, 22, mono, shade, signs[n:n+1])
		}
	}
	for i, s := range c.sides(v) {
		c.pair(&s, 152+176*i, 264, 88, mono)
	}
}

func drawWarp(c *canvas, v *view) {
	c.glow(240, 240, 230, mix(c.cpu, c.gpu, 0.7), 0.2)
	for i := range 150 {
		side, load, col := i%2, float64(v.cpuLoadLevel), c.cpu
		if side == 1 {
			load, col = float64(v.gpuLoadLevel), c.gpu
		}
		z := 1 - frac(v.spin[side]*0.5+rnd(i, 1))
		angle, radius := 360*rnd(i, 2), 12+34*rnd(i, 3)
		near, far := radius/(z+0.05), radius/(z+0.05+0.03+0.05*load/1000)
		if far > 240 || near < 74 {
			continue
		}
		x0, y0 := polar(240, 240, far, angle)
		x1, y1 := polar(240, 240, min(near, 242), angle)
		w := 1 + 3.5*(1-z)
		c.stick(x0, y0, x1, y1, w/2, w, mix(rgb(0, 0, 0), mix(col, white, 0.45), (1-z*0.8)*min((near-70)/110, 1)))
	}
	for i, s := range c.sides(v) {
		c.pair(&s, 158+164*i, 260, 90, tech)
	}
}

func drawOrbit(c *canvas, v *view) {
	for i := range 60 {
		x, y := polar(240, 240, 236*math.Sqrt(rnd(i, 1)), 360*rnd(i, 2))
		k := 0.3 + 0.3*wave(v.t*0.3+rnd(i, 3))
		c.rect(int(x), int(y), 2, 2, scale(white, int(100*max(k, 0.05)), 100))
	}
	sides := c.sides(v)
	planets := func(front bool) {
		for i, s := range sides {
			rx, ry := 208.0, 112.0
			tilt := []float64{-24, 24}[i]
			a := 2 * math.Pi * frac(v.spin[i])
			if (math.Sin(a) > 0) != front {
				continue
			}
			for k := 25; k >= 0; k-- { // the head covers its tail
				b := a - float64(k)*0.055
				p := c.at(240, 240, 1, tilt)
				x, y := rx*math.Cos(b), ry*math.Sin(b)
				px, py := p.x+x*p.cos-y*p.sin, p.y+x*p.sin+y*p.cos
				size := (13 + 4*math.Sin(a)) * (1 - float64(k)/28)
				if k == 0 {
					c.glow(px, py, 44, s.col, 0.8)
					c.disc(px, py, size+3, mix(s.col, white, 0.5))
				} else {
					c.disc(px, py, size*0.6, scale(s.col, 60-2*k, 100))
				}
			}
		}
	}
	for i, s := range sides {
		tilt := []float64{-24, 24}[i]
		c.at(240, 240, 1, tilt).orbit(208, 112, 2).fill(scale(s.col, 40, 100))
	}
	planets(false)
	c.glow(240, 240, 130, mix(c.cpu, c.gpu, 0.5), 0.35)
	c.disc(240, 240, 80, rgb(20, 22, 32))
	for i := range sides {
		big, _, col := sides[i].headline()
		c.text(240, 190+124*i, 26, tech, sides[i].col, sides[i].name)
		c.value(240, 235+49*i, 52, tech, col, big)
	}
	planets(true)
	for i := range sides {
		c.value(240, 94+320*i, 46, tech, white, orDash(sides[i].load))
	}
}

func drawEqualizer(c *canvas, v *view) {
	const n = 60
	for i := range n {
		k := float64(i) / n
		load, col := float64(v.gpuLoadLevel)/1000, c.gpu
		if i >= n/2 {
			load, col = float64(v.cpuLoadLevel)/1000, c.cpu
		}
		dance := 0.5 + 0.28*wave(v.t*(0.7+rnd(i, 1))+rnd(i, 2)) + 0.22*wave(v.t*1.7+k*5)
		h := 6 + 92*min(load*1.1+0.08, 1)*(0.25+0.75*dance)
		x0, y0 := polar(240, 240, 136, 360*(k+0.5/n))
		x1, y1 := polar(240, 240, 136+h, 360*(k+0.5/n))
		c.stick(x0, y0, x1, y1, 8, 8, mix(scale(col, 65, 100), white, h/98*0.45))
	}
	for i, s := range c.sides(v) {
		c.pair(&s, 178+124*i, 256, 70, tech)
	}
}

func drawScope(c *canvas, v *view) {
	grid := rgb(22, 27, 34)
	c.still(func() {
		for i := 0; i <= lcdSize; i += 40 {
			c.rect(i, 0, 1, lcdSize, grid)
			c.rect(0, i, lcdSize, 1, grid)
		}
	})
	for i, s := range c.sides(v) {
		mid, size := float64(172+136*i), 6+50*s.part()
		k := 1.5 + 2.5*s.part()
		f := func(x int) float64 {
			p := float64(x) / lcdSize
			return mid + size*math.Sin(math.Pi*p)*(0.7*wave(p*k-v.t*0.5)+0.3*wave(p*k*2.7+v.t*0.8+float64(i)))
		}
		c.curve(0, lcdSize, 14, scale(s.col, 22, 100), f)
		c.curve(0, lcdSize, 7, scale(s.col, 50, 100), f)
		c.curve(0, lcdSize, 3, mix(s.col, white, 0.35), f)
		y := 84 + 340*i
		c.text(142, y, 34, tech, s.col, s.name)
		c.value(222, y, 50, tech, s.heat(), orDash(s.temp))
		c.value(326, y, 44, tech, white, orDash(s.load))
	}
}

func drawHex(c *canvas, v *view) {
	const size = 27.0
	sides := c.sides(v)
	for row := -5; row <= 5; row++ {
		for col := -5; col <= 5; col++ {
			x, y := 240+size*1.74*(float64(col)+0.5*float64(row&1)), 240+size*1.51*float64(row)
			d := math.Hypot(x-240, y-240)
			if d > 226 || (math.Abs(y-240) < 60 && math.Abs(x-240) < 150) {
				continue
			}
			i := 0
			if x > 240 {
				i = 1
			}
			id := row*32 + col + 400
			base := scale(sides[i].col, 14, 100)
			if rank := (y + 240 - 14) / lcdSize; 1.5-rank < sides[i].part()+0.01 {
				base = scale(sides[i].col, 55+int(22*wave(v.t*(0.25+0.3*rnd(id, 1))+rnd(id, 2))), 100)
			}
			ripple := max(0, 1-math.Abs(d-260*frac(v.t*0.35))/26)
			p := c.at(x, y, size-2.5, 0)
			for k := range 6 {
				s, q := math.Sincos(float64(k) * math.Pi / 3)
				p.add(min(k, 1), s, -q)
			}
			p.fill(mix(base, white, 0.28*ripple))
		}
	}
	for i := range sides {
		big, small, col := sides[i].headline()
		x := 166 + 148*i
		c.text(x, 204, 28, tech, sides[i].col, sides[i].name)
		c.value(x, 258, 66, tech, col, big)
		c.value(x, 294, 36, tech, white, small)
	}
}

func drawFlame(c *canvas, v *view) {
	for i, s := range c.sides(v) {
		heat := float64(s.tempLevel) / 1000
		if s.temp == "" {
			heat = s.part()
		}
		cx := float64(150 + 180*i)
		height := 110 + 250*heat
		c.glow(cx, 400, 130, s.col, 0.35)
		for k := range 34 {
			life := frac(v.t*(0.5+0.35*rnd(k, i+1)) + rnd(k, i+3))
			x := cx + (rnd(k, i+5)-0.5)*110*(1-life*0.8) + 10*wave(v.t*0.7+rnd(k, 9)+life)
			y := 440 - height*life
			col := mix(rgb(255, 236, 170), s.col, life*2.2)
			c.glow(x, y, 12+44*(1-life), col, 0.62*(1-life)*min(life*8, 1))
		}
		big, small, col := s.headline()
		x := 152 + 176*i
		c.text(x, 146, 34, tech, s.col, s.name)
		c.value(x, 222, 88, tech, col, big)
		c.value(x, 270, 48, tech, white, small)
	}
}

func drawLiquid(c *canvas, v *view) {
	c.rect(0, 0, lcdSize, lcdSize, rgb(8, 10, 16))
	for i, s := range c.sides(v) {
		x0, x1 := 240*i, 240+240*i
		top := 440 - 400*s.part()
		for layer := range 2 {
			base := top + float64(12*layer)
			col := scale(s.col, 38+30*layer, 100)
			deep := scale(col, 45, 100)
			var surface [240]float64
			for k := range surface {
				x := float64(x0 + k)
				surface[k] = base + 7*wave(x/190+v.t*(0.35-0.6*float64(layer))) + 4*wave(x/80-v.t*0.5)
			}
			calm := int(base) + 12 // no wave reaches below
			for y := max(int(base)-12, 0); y < lcdSize; y++ {
				shade := mix(col, deep, (float64(y)-base)/300)
				if y > calm {
					if layer == 1 {
						c.rect(x0, y, x1-x0, 1, shade)
					}
					continue
				}
				for k, at := range surface {
					if a := float64(y) + 1 - at; a > 0 {
						blend(c.img.Pix[y*c.img.Stride+(x0+k)*4:], shade, uint32(255*min(a, 1)))
					}
				}
			}
			if layer == 0 { // the front layer begins 12 lines lower
				for y := calm + 1; y < min(calm+13, lcdSize); y++ {
					c.rect(x0, y, x1-x0, 1, mix(col, deep, (float64(y)-base)/300))
				}
			}
		}
		for k := range 9 {
			life := frac(v.t*(0.12+0.2*rnd(k, i+1)) + rnd(k, i+2))
			y := lcdSize - (lcdSize-top-14)*life
			x := float64(x0) + 40 + 170*rnd(k, i+3) + 5*wave(v.t*0.6+rnd(k, 4))
			c.disc(x, y, 2+4*rnd(k, i+5), mix(s.col, white, 0.45))
		}
	}
	c.rect(238, 0, 4, lcdSize, rgb(8, 10, 16))
	c.arc(240, 240, 234, 12, 0, 360, rgb(40, 44, 54))
	c.unit = rgb(214, 220, 230)
	for i, s := range c.sides(v) {
		x := 138 + 204*i
		big, small, col := s.headline()
		c.text(x, 180, 36, tech, white, s.name)
		c.value(x, 264, 94, tech, col, big)
		c.value(x, 318, 52, tech, white, small)
	}
}

func drawRainbow(c *canvas, v *view) {
	for i, s := range c.sides(v) {
		part, turn := s.part(), v.t*0.08*float64(1-2*i)
		c.halo(240, 240, 216-42*i, 30, func(p float64) rgba {
			if p > part {
				return hue(360*(p+turn), 0.7, 0.16)
			}
			return hue(360*(p+turn), 0.75, 1)
		})
		c.pair(&s, 176+128*i, 258, 74, bold)
	}
}
