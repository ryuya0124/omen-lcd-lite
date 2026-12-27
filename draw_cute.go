package main

import (
	"math"
)

var (
	ink   = rgb(92, 70, 74) // outlines and text on light backgrounds
	blush = rgb(255, 160, 170)
	black = rgb(0, 0, 0)
)

type mood int

const (
	sleepy mood = iota
	fine
	busy
	hot
)

func feeling(v *view) mood {
	load, temp := max(v.cpuLoadLevel, v.gpuLoadLevel), max(v.cpuTempLevel, v.gpuTempLevel)
	switch {
	case temp >= 750: // 80 degrees
		return hot
	case load >= 700:
		return busy
	case load < 120:
		return sleepy
	}
	return fine
}

// notes writes the values in a soft font at the bottom of a cute picture.
func (c *canvas) notes(v *view, y int, col rgba) {
	c.unit = col
	for i, s := range c.sides(v) {
		x := 158 + 164*i
		big, small, heat := s.headline()
		if heat == white {
			heat = col
		} else {
			heat = rgb(224, 48, 48)
			if col == white {
				heat = rgb(255, 136, 136)
			}
		}
		c.text(x, y-44, 28, comic, col, s.name)
		if small == "" {
			c.value(x, y, 54, comic, heat, big)
			continue
		}
		size := 52
		n, m := c.width(size, comic, big), c.width(size*7/10, comic, small)
		const gap = 9
		for n+m+gap > 158 {
			size--
			n, m = c.width(size, comic, big), c.width(size*7/10, comic, small)
		}
		c.value(x-(m+gap)/2, y, size, comic, heat, big)
		c.value(x+(n+gap)/2, y, size*7/10, comic, col, small)
	}
}

type animal struct {
	top, bottom, fur, inner rgba
	kind                    string
}

var (
	cat     = animal{rgb(255, 238, 214), rgb(255, 208, 190), rgb(255, 184, 108), rgb(255, 214, 200), "cat"}
	dog     = animal{rgb(222, 240, 255), rgb(178, 214, 246), rgb(236, 200, 156), rgb(150, 100, 70), "dog"}
	rabbit  = animal{rgb(255, 230, 240), rgb(250, 196, 220), rgb(255, 255, 255), rgb(255, 190, 206), "rabbit"}
	bear    = animal{rgb(236, 246, 220), rgb(196, 224, 176), rgb(186, 130, 92), rgb(232, 194, 160), "bear"}
	panda   = animal{rgb(224, 244, 226), rgb(168, 216, 180), rgb(255, 255, 255), rgb(58, 56, 66), "panda"}
	fox     = animal{rgb(255, 240, 210), rgb(246, 206, 150), rgb(244, 138, 66), rgb(255, 250, 242), "fox"}
	penguin = animal{rgb(220, 240, 255), rgb(160, 204, 240), rgb(64, 78, 112), rgb(255, 255, 255), "penguin"}
	chick   = animal{rgb(226, 246, 255), rgb(190, 228, 200), rgb(255, 222, 92), rgb(255, 160, 60), "chick"}
	frog    = animal{rgb(214, 232, 244), rgb(168, 206, 214), rgb(140, 204, 104), rgb(222, 240, 176), "frog"}
)

func face(a animal) func(*canvas, *view) {
	return func(c *canvas, v *view) {
		c.wash(a.top, a.bottom)
		if a.kind == "frog" {
			for i := range 16 {
				x, y := 480*rnd(i, 1), 520*frac(v.t*(0.5+0.3*rnd(i, 2))+rnd(i, 3))-20
				c.stick(x, y, x, y+14, 2, 3, rgb(130, 170, 206))
			}
		}
		a.draw(c, v, 240, 206, 1)
		c.notes(v, 410, ink)
	}
}

// draw paints the head around a point. Units are pixels at scale 1.
func (a *animal) draw(c *canvas, v *view, x, y, scale float64) {
	m := feeling(v)
	pace := []float64{0.25, 0.5, 1.2, 0.8}[m]
	y += scale * 4 * wave(v.t*pace)
	wiggle := 5 * wave(v.t*pace) * max(0, wave(v.t*0.13))
	head := func() *pen { return c.at(x, y, scale, 1.5*wave(v.t*pace/2)) }
	const rx, ry = 134.0, 112.0

	switch a.kind { // behind the head
	case "cat", "fox":
		for _, k := range []float64{-1, 1} {
			tall := -172.0
			if a.kind == "fox" {
				tall = -184
			}
			ear := func(shrink float64) *pen {
				p := head()
				return p.move(k*(118-shrink), -40).quad(k*(124-shrink), tall*0.75, k*(104+wiggle), tall+shrink*1.7).quad(k*70, tall*0.8+shrink, k*(26+shrink), -90)
			}
			ear(0).fill(a.fur)
			if a.kind == "fox" {
				p := head()
				p.poly(k*(104+wiggle), tall+2, k*117, tall+46, k*82, tall+30).fill(ink)
			}
			ear(20).fill(a.inner)
		}
	case "rabbit":
		for _, k := range []float64{-1, 1} {
			p := c.at(x+k*52*scale, y-80*scale, scale, k*(10+2*wiggle))
			p.oval(0, -54, 30, 76).fill(a.fur).oval(0, -50, 15, 56).fill(a.inner)
		}
	case "bear", "panda":
		col := a.fur
		if a.kind == "panda" {
			col = a.inner
		}
		for _, k := range []float64{-1, 1} {
			head().circle(k*98, -84+wiggle/2, 38).fill(col)
			if a.kind == "bear" {
				head().circle(k*98, -84+wiggle/2, 20).fill(a.inner)
			}
		}
	case "frog":
		for _, k := range []float64{-1, 1} {
			head().circle(k*68, -86, 42).fill(a.fur)
		}
	case "chick":
		for i := range 3 {
			c.at(x, y-104*scale, scale, float64(i-1)*26+2*wiggle).oval(0, -20, 8, 24).fill(a.fur)
		}
	}
	head().oval(0, 0, rx, ry).fill(a.fur)

	switch a.kind { // on the head
	case "cat":
		for i := range 3 {
			head().oval(float64(i-1)*26, -92, 7, 22-6*math.Abs(float64(i-1))).fill(rgb(226, 138, 66))
		}
		head().oval(0, 38, 50, 34).fill(rgb(255, 236, 214))
	case "dog":
		for _, k := range []float64{-1, 1} {
			c.at(x+k*112*scale, y-66*scale, scale, k*(-16+2*wiggle)).oval(0, 48, 34, 74).fill(a.inner)
		}
		head().oval(0, 40, 58, 44).fill(rgb(255, 246, 232))
	case "bear":
		head().oval(0, 38, 52, 38).fill(a.inner)
	case "panda":
		for _, k := range []float64{-1, 1} {
			c.at(x+k*54*scale, y-4*scale, scale, k*28).oval(0, 0, 28, 36).fill(a.inner)
		}
	case "fox":
		for _, k := range []float64{-1, 1} {
			head().move(0, 104).quad(k*60, 108, k*108, 60).quad(k*126, 34, k*131, 8).quad(k*66, 0, 0, 50).fill(a.inner)
		}
	case "penguin":
		head().circle(-46, -6, 56).fill(a.inner)
		head().circle(46, -6, 56).fill(a.inner)
		head().oval(0, 40, 92, 56).fill(a.inner)
	case "frog":
		head().oval(0, 52, 96, 44).fill(a.inner)
	}

	eyeX, eyeY := 54.0, -6.0
	if a.kind == "frog" {
		eyeX, eyeY = 68, -86
		for _, k := range []float64{-1, 1} {
			head().circle(k*eyeX, eyeY, 28).fill(white)
		}
	}
	for _, k := range []float64{-1, 1} {
		head().oval(k*92, 34, 20, 13).fill(blush)
	}
	a.eyes(c, head, v, m, eyeX, eyeY)
	a.mouth(c, head, v, m)
	if m == hot {
		for i := range 2 {
			life := frac(v.t*0.5 + 0.5*float64(i))
			sx, sy := 110-230*float64(i), -60+70*life
			p := head()
			p.move(sx, sy-20).quad(sx+15, sy+4, sx, sy+12).quad(sx-15, sy+4, sx, sy-20).fill(fade(rgb(92, 184, 255), min(3*(1-life), 1)))
		}
	}
	if m == sleepy {
		for i := range 3 {
			life := frac(v.t*0.22 + float64(i)/3)
			c.text(int(x+scale*(112+44*life)), int(y-scale*(70+70*life)), int(18+16*life), comic, mix(ink, a.top, life*0.9), "z")
		}
	}
}

func (a *animal) eyes(c *canvas, head func() *pen, v *view, m mood, ex, ey float64) {
	col := ink
	if a.kind == "panda" {
		col = white
	}
	blink := frac(v.t/4.3) < 0.035 || (frac(v.t/9.1) > 0.5 && frac(v.t/9.1) < 0.517)
	for _, k := range []float64{-1, 1} {
		switch {
		case m == hot:
			p := head()
			p.poly(k*(ex+14), ey-15, k*(ex-14), ey-2, k*(ex-14), ey+2, k*(ex+14), ey+15, k*(ex+16), ey+9, k*(ex-3), ey, k*(ex+16), ey-9).fill(col)
		case m == sleepy || blink:
			head().move(k*ex-17, ey).quad(k*ex, ey+17, k*ex+17, ey).quad(k*ex, ey+8, k*ex-17, ey).fill(col)
		case a.kind == "panda":
			head().circle(k*(ex-4), ey, 14).fill(white).circle(k*(ex-3), ey+1, 10).fill(rgb(30, 28, 36)).circle(k*(ex-3)-3, ey-4, 4).fill(white)
		default:
			head().oval(k*ex, ey, 13, 16).fill(col).circle(k*ex-4, ey-6, 5).fill(white).circle(k*ex+4, ey+6, 2.5).fill(white)
		}
	}
}

func (a *animal) mouth(c *canvas, head func() *pen, v *view, m mood) {
	pink := rgb(240, 120, 130)
	open := 0.0
	if m >= busy {
		open = 14 + 5*wave(v.t*2)
	}
	switch a.kind {
	case "penguin", "chick":
		head().move(-20, 20).quad(0, 6, 20, 20).quad(0, 34+open, -20, 20).fill(rgb(255, 160, 60))
		if open > 0 {
			head().move(-13, 21).quad(0, 25+open*0.8, 13, 21).fill(rgb(200, 84, 70))
		}
		return
	case "frog":
		head().move(-58, 32).quad(0, 72+open, 58, 32).quad(0, 62, -58, 32).fill(ink)
		if open > 0 {
			head().move(-40, 45).quad(0, 72+open*1.6, 40, 45).quad(0, 60, -40, 45).fill(pink)
		}
		return
	}
	nose := pink
	size := 1.0
	if a.kind != "cat" && a.kind != "rabbit" {
		nose, size = ink, 1.35
	}
	if open > 0 {
		head().move(-20, 38).quad(0, 44, 20, 38).quad(16, 48+2*open, 0, 48+2*open).quad(-16, 48+2*open, -20, 38).fill(rgb(170, 70, 80))
		head().oval(0, 44+1.6*open, 11, 8).fill(pink)
	}
	for _, k := range []float64{-1, 1} {
		head().move(0, 34).quad(k*2, 48, k*14, 47).quad(k*25, 46, k*27, 34).quad(k*25, 52, k*13, 52).quad(k*2, 52, 0, 42).fill(ink)
	}
	head().move(-11*size, 20).quad(0, 14, 11*size, 20).quad(8*size, 32, 0, 35).quad(-8*size, 32, -11*size, 20).fill(nose)
	if a.kind == "cat" || a.kind == "fox" {
		for _, k := range []float64{-1, 1} {
			for i := range 2 {
				y := 22 + 16*float64(i)
				head().poly(k*104, y, k*150, y-6+12*float64(i), k*150, y-3+12*float64(i), k*104, y+3).fill(ink)
			}
		}
	}
}

func drawCatClock(c *canvas, v *view) {
	c.wash(rgb(226, 222, 255), rgb(255, 214, 226))
	cat.draw(c, v, 240, 164, 0.74)
	c.liveText(240, 370, 104, comic, ink, v.clock)
	c.liveText(240, 418, 34, comic, ink, v.date)
}

func drawGhost(c *canvas, v *view) {
	c.wash(rgb(46, 40, 84), rgb(104, 78, 146))
	for i := range 26 {
		x, y := polar(240, 240, 232*math.Sqrt(rnd(i, 1)), 360*rnd(i, 2))
		c.disc(x, y, 1+2*rnd(i, 3)*(1+0.6*wave(v.t*0.4+rnd(i, 4))), rgb(255, 236, 170))
	}
	m := feeling(v)
	bob := 10 * wave(v.t*0.35)
	x := 240 + 12*wave(v.t*0.17)
	c.glow(x, 200+bob, 190, rgb(170, 160, 255), 0.4)
	p := c.at(x, 200+bob, 1, 3*wave(v.t*0.17))
	p.move(-94, 100).cube([6]float64{-104, -40, -76, -128, 0, -128}).cube([6]float64{76, -128, 104, -40, 94, 100})
	for i := range 4 {
		x := 94 - 47*float64(i)
		lift := 10 * wave(v.t*0.6+float64(i)*0.25)
		p.quad(x-10, 132+lift, x-23.5, 106).quad(x-36, 82+lift, x-47, 100)
	}
	p.fill(rgb(248, 246, 255))
	for _, k := range []float64{-1, 1} {
		p.oval(k*36, -40, 13, []float64{4, 18, 18, 9}[m]).fill(ink)
		if m == fine || m == busy {
			p.circle(k*36-4, -48, 5).fill(white)
		}
		p.oval(k*62, -8, 15, 9).fill(blush)
		p.oval(k*104, 6+8*wave(v.t*0.6+k), 20, 13).fill(rgb(248, 246, 255))
	}
	size := []float64{5, 9, 17, 20}[m]
	p.oval(0, -2, size, size*1.1).fill(rgb(210, 92, 110))
	c.notes(v, 410, white)
}

func drawMochi(c *canvas, v *view) {
	c.wash(rgb(255, 240, 246), rgb(212, 232, 250))
	for i := range 12 {
		x, y := polar(240, 200, 60+160*rnd(i, 1), 270+180*rnd(i, 2))
		c.at(x, y+5*wave(v.t*0.2+rnd(i, 3)), 5+5*rnd(i, 4), 20*wave(v.t*0.15+rnd(i, 5))).star(5, 1.1, 0.6).fill([]rgba{rgb(255, 214, 224), rgb(255, 236, 178), rgb(196, 222, 255)}[i%3])
	}
	c.at(240, 326, 1, 0).oval(0, 0, 196, 26).fill(rgb(186, 206, 232))
	for i, s := range c.sides(v) {
		x := 152 + 176*float64(i)
		beat := math.Abs(wave(v.spin[i] * 1.5))
		jump := beat * (8 + 88*s.part())
		squash := 1 + 0.16*(1-min(beat*3, 1))
		fur := mix(s.col, white, 0.72)
		p := c.squash(x, 324-jump, squash, 1/squash, 0)
		p.move(-82, -48).cube([6]float64{-82, -160, 82, -160, 82, -48}).cube([6]float64{82, 14, -82, 14, -82, -48}).fill(fur)
		p.oval(-34, -98, 16, 8).fill(fade(white, 0.7))
		for _, k := range []float64{-1, 1} {
			if s.loadLevel < 120 {
				p.move(k*26-10, -52).quad(k*26, -42, k*26+10, -52).quad(k*26, -47, k*26-10, -52).fill(ink)
			} else {
				p.oval(k*26, -54, 7, 9).fill(ink).circle(k*26-2, -57, 3).fill(white)
			}
			p.oval(k*46, -36, 11, 7).fill(blush)
		}
		p.move(-10, -40).quad(0, -28-8*s.part(), 10, -40).quad(0, -36, -10, -40).fill(ink)
	}
	c.notes(v, 410, ink)
}

func drawHearts(c *canvas, v *view) {
	c.wash(rgb(255, 236, 242), rgb(255, 200, 220))
	for i := range 14 {
		life := frac(v.t*(0.05+0.07*rnd(i, 1)) + rnd(i, 2))
		c.at(480*rnd(i, 3), 500-520*life, 7+9*rnd(i, 4), 20*wave(v.t*0.3+rnd(i, 5))).heart().fill(rgb(255, 176, 200))
	}
	for i, s := range c.sides(v) {
		x := 138 + 204*float64(i)
		beat := math.Pow(max(0, wave(v.spin[i]*1.5)), 6)
		size := 88 + 9*beat
		c.at(x, 212, size+7, 0).heart().fill(white)
		c.at(x, 212, size, 0).heart().fill(mix(s.col, white, 0.7))
		c.fillBelow(x, 212, size, s.part(), v.t, s.col)
		c.at(x-0.52*size, 212-0.42*size, 1, -36).oval(0, 0, 14, 8).fill(fade(white, 0.7))
		c.unit = ink
		c.value(int(x), 222, 52, comic, ink, orDash(s.load))
	}
	c.notes(v, 400, ink)
}

// fillBelow paints the lower part of a heart, with a wave as its surface.
func (c *canvas) fillBelow(x, y, size, part, t float64, col rgba) {
	if part <= 0 {
		return
	}
	dst := c.img
	top := y + size*(0.95-1.75*part)
	// Draw the heart into a copy and take only the pixels below the surface.
	copy(c.spare().Pix, dst.Pix)
	c.at(x, y, size, 0).heart().fill(col)
	for py := max(0, int(y-1.1*size)); py < min(lcdSize, int(y+size)); py++ {
		for px := max(0, int(x-size)); px < min(lcdSize, int(x+size)+1); px++ {
			if float64(py) < top+4*wave(float64(px)/60+t*0.7) {
				o := py*dst.Stride + px*4
				copy(dst.Pix[o:o+3], c.extra.Pix[o:o+3])
			}
		}
	}
}

func drawMoon(c *canvas, v *view) {
	c.wash(rgb(28, 32, 78), rgb(94, 84, 150))
	for i := range 34 {
		x, y := polar(240, 240, 234*math.Sqrt(rnd(i, 1)), 360*rnd(i, 2))
		k := 0.5 + 0.5*wave(v.t*(0.2+0.3*rnd(i, 3))+rnd(i, 4))
		c.at(x, y, (3+6*rnd(i, 5))*(0.5+0.5*k), 15*rnd(i, 6)).star(5, 1, 0.5).fill(mix(rgb(120, 120, 180), rgb(255, 240, 176), k))
	}
	sway := 3 * wave(v.t*0.15)
	c.glow(228, 190, 190, rgb(255, 226, 140), 0.35)
	p := c.at(240, 190, 1, sway-12)
	p.move(40, -112).cube([6]float64{-60, -128, -128, -50, -112, 30}).cube([6]float64{-96, 108, 0, 142, 76, 82}).
		cube([6]float64{0, 80, -40, 40, -36, -20}).cube([6]float64{-34, -60, -4, -96, 40, -112}).fill(rgb(255, 226, 132))
	p.move(-78, 4).quad(-66, 14, -54, 4).quad(-66, 9, -78, 4).fill(ink)
	p.oval(-74, 30, 13, 8).fill(blush)
	p.move(-52, 38).quad(-44, 48, -34, 42).quad(-44, 43, -52, 38).fill(ink)
	for i, s := range c.sides(v) {
		x, y := 306+58*float64(i), 142+72*float64(i)+4*wave(v.t*0.2+0.5*float64(i))
		c.stick(x, y-150, x, y-30, 1.5, 1.5, rgb(150, 146, 200))
		c.at(x, y, 34, 4*wave(v.t*0.2)).star(5, 1.1, 0.62).fill(mix(rgb(110, 108, 160), s.col, 0.25+0.75*s.part()))
	}
	c.notes(v, 410, white)
}

func drawAquarium(c *canvas, v *view) {
	c.rect(0, 0, lcdSize, lcdSize, rgb(236, 248, 252))
	level := float64(max(v.cpuLoadLevel, v.gpuLoadLevel)) / 1000
	top := 210 - 150*level
	for y := int(top) - 8; y < lcdSize; y++ {
		col := mix(rgb(128, 216, 240), rgb(48, 128, 200), (float64(y)-top)/300)
		if y > int(top)+8 {
			c.rect(0, y, lcdSize, 1, col)
			continue
		}
		for x := range lcdSize {
			if a := float64(y) - top - 5*wave(float64(x)/170+v.t*0.4); a > 0 {
				blend(c.img.Pix[y*c.img.Stride+x*4:], col, uint32(255*min(a, 1)))
			}
		}
	}
	c.at(240, 480, 1, 0).oval(0, 0, 260, 62).fill(rgb(246, 222, 166))
	for i := range 5 {
		x := []float64{70, 100, 374, 402, 426}[i]
		for k := range 6 {
			c.disc(x+(4+2*float64(k))*wave(v.t*0.25+0.12*float64(k)+rnd(i, 1)), 424-18*float64(k), 9-float64(k), rgb(72, 178, 128))
		}
	}
	for i := range 12 {
		life := frac(v.t*(0.1+0.15*rnd(i, 1)) + rnd(i, 2))
		if y := 430 - 400*life; y > top+12 {
			c.disc(60+360*rnd(i, 3)+6*wave(v.t*0.5+rnd(i, 4)), y, 3+4*rnd(i, 5), rgb(206, 240, 252))
		}
	}
	for i, s := range c.sides(v) {
		at := frac(v.spin[i]*0.35 + 0.1 + 0.3*float64(i))
		dir, x := 1.0, 90+300*(2*at)
		if at > 0.5 {
			dir, x = -1, 90+300*(2-2*at)
		}
		y := 262 + 52*float64(i) + 8*wave(v.t*0.4+0.4*float64(i))
		p := c.squash(x, y, dir, 1, 0)
		flap := 8 * wave(v.spin[i]*4)
		p.move(-30, 0).quad(-52, -30+flap, -62, -26+flap).quad(-52, 0, -62, 26+flap).quad(-50, 26+flap, -30, 0).fill(scale(s.col, 82, 100))
		p.move(-14, -20).quad(0, -40, 20, -18).fill(scale(s.col, 82, 100))
		p.oval(0, 0, 42, 25).fill(s.col).oval(4, 9, 28, 12).fill(mix(s.col, white, 0.45))
		p.circle(20, -5, 7).fill(white).circle(22, -5, 4).fill(ink).oval(14, 8, 6, 4).fill(blush)
	}
	c.round(72, 338, 336, 88, 36, rgb(255, 255, 255))
	c.notes(v, 412, ink)
}

func drawSakura(c *canvas, v *view) {
	c.wash(rgb(206, 230, 250), rgb(255, 232, 240))
	branch := rgb(120, 84, 80)
	c.stick(-10, 60, 180, 96, 22, 10, branch)
	c.stick(120, 84, 300, 60, 10, 4, branch)
	c.stick(60, 74, 130, 150, 9, 3, branch)
	for i, xy := range [][2]float64{{70, 62}, {116, 100}, {176, 76}, {216, 86}, {252, 56}, {300, 62}, {128, 148}, {88, 112}, {150, 40}, {212, 40}} {
		c.blossom(xy[0], xy[1]+2*wave(v.t*0.2+rnd(i, 1)), 22+8*rnd(i, 2), 72*rnd(i, 3)+3*wave(v.t*0.2))
	}
	for i := range 26 {
		life := frac(v.t*(0.06+0.06*rnd(i, 1)) + rnd(i, 2))
		x := 520*frac(rnd(i, 3)+life*0.4) - 20 + 16*wave(v.t*0.25+rnd(i, 4))
		p := c.squash(x, 520*life-20, 9*(0.4+0.6*math.Abs(wave(v.t*0.3+rnd(i, 5)))), 11, 360*rnd(i, 6)+90*wave(v.t*0.15+rnd(i, 7)))
		p.petal().fill(rgb(255, 178, 200))
	}
	for i, s := range c.sides(v) {
		x := 152 + 176*i
		c.disc(float64(x), 262, 74, rgb(255, 250, 252))
		c.ring(ringKey{x, 262, 72, 10, 0, 360}, s.loadLevel, s.col)
		big, small, col := s.headline()
		if col == white {
			col = ink
		} else {
			col = rgb(224, 48, 48)
		}
		c.unit = ink
		c.text(x, 228, 26, comic, ink, s.name)
		c.value(x, 278, 56, comic, col, big)
		c.value(x, 312, 34, comic, ink, small)
	}
}

// petal is one unit high with a notch at its tip.
func (p *pen) petal() *pen {
	return p.move(0, 1).quad(-1, 0, -0.5, -0.9).to(0, -0.6).to(0.5, -0.9).quad(1, 0, 0, 1)
}

func (c *canvas) blossom(x, y, size, deg float64) {
	for i := range 5 {
		s, k := math.Sincos((deg + 72*float64(i)) * math.Pi / 180)
		c.squash(x+0.55*size*s, y-0.55*size*k, 0.52*size, 0.55*size, deg+72*float64(i)).petal().fill(rgb(255, 196, 214))
	}
	c.disc(x, y, size*0.2, rgb(240, 120, 150))
}

func drawFlower(c *canvas, v *view) {
	c.wash(rgb(204, 236, 255), rgb(224, 246, 214))
	c.at(240, 500, 1, 0).oval(0, 0, 300, 190).fill(rgb(150, 208, 128))
	for i, s := range c.sides(v) {
		x := 146 + 188*float64(i)
		lean := 4 * wave(v.t*0.2+0.3*float64(i))
		c.stick(x, 340, x+lean, 200, 9, 7, rgb(92, 168, 92))
		c.at(x+4, 306, 1, 24).oval(24, 0, 26, 11).fill(rgb(110, 188, 104))
		c.at(x-4, 316, 1, -24).oval(-24, 0, 26, 11).fill(rgb(110, 188, 104))
		const petals = 10
		for k := range petals {
			a := 36*float64(k) + 2*lean
			col := white
			if lit := s.part()*petals - float64(k); lit > 0 {
				col = mix(white, mix(s.col, white, 0.15), lit)
			}
			c.at(x+lean, 184, 1, a).oval(0, -54, 17, 30).fill(col)
		}
		c.disc(x+lean, 184, 34, rgb(255, 214, 92))
		p := c.at(x+lean, 184, 1, lean)
		for _, k := range []float64{-1, 1} {
			p.oval(k*12, -4, 4, 5).fill(ink)
			p.oval(k*20, 6, 6, 4).fill(blush)
		}
		p.move(-7, 6).quad(0, 15, 7, 6).quad(0, 10, -7, 6).fill(ink)
	}
	c.notes(v, 412, rgb(52, 78, 52))
}

func drawCafe(c *canvas, v *view) {
	c.wash(rgb(255, 244, 228), rgb(240, 210, 180))
	c.at(240, 332, 1, 0).oval(0, 0, 172, 24).fill(rgb(255, 252, 246)).oval(0, 0, 118, 13).fill(rgb(226, 206, 186))
	heat := float64(max(v.cpuTempLevel, v.gpuTempLevel)) / 1000
	if heat == 0 {
		heat = float64(max(v.cpuLoadLevel, v.gpuLoadLevel)) / 1000
	}
	for i := range 3 {
		x := 190 + 50*float64(i)
		for k := range 12 {
			life := frac(v.t*0.16 + float64(k)/12 + 0.3*float64(i))
			size := (6 + 12*life) * (0.4 + 0.9*heat)
			c.at(x+14*wave(life*1.2+0.3*float64(i)+v.t*0.05), 176-(50+90*heat)*life, 1, 0).circle(0, 0, size).fill(fade(white, 0.55*(1-life)))
		}
	}
	cup := rgb(255, 255, 255)
	p := c.at(240, 250, 1, 0)
	p.circle(116, 4, 38).fill(cup).circle(114, 4, 22).fill(mix(rgb(255, 244, 228), rgb(240, 210, 180), 0.5))
	p.move(-112, -60).cube([6]float64{-112, 40, -80, 78, -46, 78}).to(46, 78).cube([6]float64{80, 78, 112, 40, 112, -60}).fill(cup)
	p.oval(0, -60, 112, 22).fill(rgb(236, 226, 216)).oval(0, -58, 102, 17).fill(rgb(140, 90, 62))
	c.at(240, 193, 14, 0).heart().fill(rgb(244, 220, 190))
	p = c.at(240, 250, 1, 0) // the canvas has only one pen
	for _, k := range []float64{-1, 1} {
		if frac(v.t/4.1) < 0.04 {
			p.oval(k*34, -2, 9, 2).fill(ink)
		} else {
			p.oval(k*34, -2, 8, 10).fill(ink).circle(k*34-3, -6, 3).fill(white)
		}
		p.oval(k*58, 16, 14, 9).fill(blush)
	}
	p.move(-12, 12).quad(0, 28, 12, 12).quad(0, 20, -12, 12).fill(ink)
	c.notes(v, 416, ink)
}

func drawSnowman(c *canvas, v *view) {
	c.wash(rgb(92, 128, 190), rgb(196, 220, 246))
	c.at(240, 480, 1, 0).oval(0, 0, 320, 160).fill(rgb(246, 250, 255))
	snow := func(from, to int) {
		for i := from; i < to; i++ {
			life := frac(v.t*(0.06+0.1*rnd(i, 1)) + rnd(i, 2))
			c.disc(480*rnd(i, 3)+14*wave(v.t*0.2+rnd(i, 4)), 500*life-10, 2+4*rnd(i, 5), white)
		}
	}
	snow(0, 26)
	tilt := 2 * wave(v.t*0.3)
	shade := rgb(226, 236, 250)
	c.disc(240, 272, 78, shade)
	c.disc(236, 268, 76, white)
	p := c.at(240, 156, 1, tilt)
	p.circle(0, 0, 62).fill(shade).circle(-3, -3, 60).fill(white)
	sides := c.sides(v)
	p.move(-62, 40).quad(0, 74, 62, 40).to(66, 58).quad(0, 94, -66, 58).fill(sides[0].col)
	p.poly(34, 62, 60, 56, 66, 112, 42, 116).fill(sides[0].col)
	hat := sides[1].col
	p.poly(-40, -104, 40, -104, 46, -48, -46, -48).fill(hat).oval(0, -48, 66, 10).fill(hat).poly(-45, -66, 45, -66, 46, -54, -46, -54).fill(white)
	for _, k := range []float64{-1, 1} {
		if frac(v.t/4.7) < 0.035 {
			p.oval(k*22, -10, 8, 2).fill(ink)
		} else {
			p.circle(k*22, -10, 7).fill(ink).circle(k*22-2, -13, 2.5).fill(white)
		}
		p.oval(k*38, 10, 11, 7).fill(blush)
	}
	p.move(-4, 0).quad(20, 2, 34, 10).quad(14, 14, -2, 10).fill(rgb(255, 150, 60))
	for i := range 3 {
		c.disc(240, 250+26*float64(i), 6, ink)
	}
	c.stick(170, 250, 110, 214+6*wave(v.t*0.3), 7, 4, rgb(120, 84, 70))
	c.stick(310, 250, 370, 214-6*wave(v.t*0.3), 7, 4, rgb(120, 84, 70))
	snow(26, 40)
	c.notes(v, 412, ink)
}

func drawPastel(c *canvas, v *view) {
	c.wash(rgb(206, 232, 255), rgb(255, 238, 246))
	bands := []struct {
		level int
		col   rgba
	}{{v.cpuTempLevel, rgb(255, 150, 150)}, {v.cpuLoadLevel, rgb(255, 196, 120)}, {v.gpuTempLevel, rgb(130, 206, 160)}, {v.gpuLoadLevel, rgb(140, 170, 244)}}
	for i, b := range bands {
		r := 196 - 32*float64(i)
		c.arc(240, 286, r, 26, -90, 180, mix(b.col, white, 0.72))
		if b.level > 0 {
			c.arc(240, 286, r, 26, -90, 0.18*float64(b.level), b.col)
		}
	}
	for _, x := range []float64{92, 388} {
		c.at(x, 296, 1, 0).oval(0, 0, 66, 28).circle(-24, -14, 28).circle(18, -20, 34).fill(white)
	}
	names := []string{"CPU", "GPU"}
	c.unit = ink
	for i := range 2 {
		x := 144 + 192*i
		c.text(x, 354, 28, comic, ink, names[i])
		value := orDash([]string{v.cpuTemp, v.gpuTemp}[i])
		c.value(x-40, 396, c.fit(44, 88, comic, value), comic, scale(bands[2*i].col, 62, 100), value)
		value = orDash([]string{v.cpuLoad, v.gpuLoad}[i])
		c.value(x+42, 396, c.fit(36, 72, comic, value), comic, scale(bands[2*i+1].col, 62, 100), value)
	}
}
