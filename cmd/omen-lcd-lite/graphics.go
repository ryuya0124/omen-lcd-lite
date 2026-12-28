package main

import (
	"encoding/binary"
	"image"
	"image/draw"
	"math"

	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"
)

// Drawing tools for the animated templates. Everything runs on the CPU, because
// work on the GPU would compete with the game.

// mix goes from a (0) to b (1).
func mix(a, b rgba, t float64) rgba {
	t = min(max(t, 0), 1)
	f := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t) }
	return rgb(f(a.R, b.R), f(a.G, b.G), f(a.B, b.B))
}

// fade makes a color translucent. Only pen.fill understands such colors.
func fade(col rgba, a float64) rgba {
	a = min(max(a, 0), 1)
	f := func(v uint8) uint8 { return uint8(float64(v) * a) }
	return rgba{R: f(col.R), G: f(col.G), B: f(col.B), A: uint8(255 * a)}
}

// hue returns a color of the color wheel; sat and val are 0-1.
func hue(deg, sat, val float64) rgba {
	f := func(n float64) uint8 {
		k := math.Mod(n+6*frac(deg/360), 6)
		return uint8(255 * (val - val*sat*max(0, min(k, 4-k, 1))))
	}
	return rgb(f(5), f(3), f(1))
}

// rnd returns a fixed pseudo-random number of 0-1 for a particle.
func rnd(i, salt int) float64 {
	h := uint32(i)*0x9E3779B1 ^ uint32(salt)*0x85EBCA77
	h = (h ^ h>>15) * 0x2C1B3C6D
	h = (h ^ h>>12) * 0x297A2D39
	return float64(h^h>>15) / (1 << 32)
}

// frac returns the part after the decimal point, also for negative numbers.
func frac(x float64) float64 { return x - math.Floor(x) }

func wave(x float64) float64 { return math.Sin(2 * math.Pi * x) }

// wash fills the screen with a vertical gradient.
func (c *canvas) wash(top, bottom rgba) {
	for y := range lcdSize {
		col := mix(top, bottom, float64(y)/(lcdSize-1))
		row := c.img.Pix[y*c.img.Stride : (y+1)*c.img.Stride]
		row[0], row[1], row[2], row[3] = col.R, col.G, col.B, 255
		for n := 4; n < len(row); n *= 2 {
			copy(row[n:], row[:n])
		}
	}
}

// still draws the part that never changes. It becomes the background of all later
// pictures of this canvas.
func (c *canvas) still(draw func()) {
	if !c.settled {
		draw()
		copy(c.background.Pix, c.img.Pix)
		c.settled = true
	}
}

// falloff is the brightness of a glow by the squared distance.
var falloff = func() (t [257]uint32) {
	for i := range t {
		d := 1 - float64(i)/256
		t[i] = uint32(256 * d * d)
	}
	return t
}()

// glow adds light around a point.
func (c *canvas) glow(x, y, radius float64, col rgba, strength float64) {
	if radius < 1 || strength <= 0 {
		return
	}
	r, g, b := uint32(float64(col.R)*strength), uint32(float64(col.G)*strength), uint32(float64(col.B)*strength)
	k := 256 / (radius * radius)
	for py := max(0, int(y-radius)); py <= min(lcdSize-1, int(y+radius)); py++ {
		dy := float64(py) + 0.5 - y
		half := radius*radius - dy*dy
		if half <= 0 {
			continue
		}
		half = math.Sqrt(half)
		x0, x1 := max(0, int(x-half)), min(lcdSize-1, int(x+half))
		row := c.img.Pix[py*c.img.Stride:]
		var a uint32
		for px := x0; px <= x1; px++ {
			if px&3 == 0 || px == x0 || radius < 40 { // large glows are smooth enough
				dx := float64(px) + 0.5 - x
				if radius >= 40 {
					dx += 1.5
				}
				a = falloff[min(int((dx*dx+dy*dy)*k), 256)]
			}
			d := row[px*4 : px*4+3 : px*4+3]
			d[0] = uint8(min(255, uint32(d[0])+r*a>>8))
			d[1] = uint8(min(255, uint32(d[1])+g*a>>8))
			d[2] = uint8(min(255, uint32(d[2])+b*a>>8))
		}
	}
}

// halo draws a full ring whose color depends on the angle; at is 0-1 clockwise
// from the top.
func (c *canvas) halo(cx, cy, radius, width int, shade func(at float64) rgba) {
	k := ringKey{cx, cy, radius, width, 0, 360}
	px, ok := c.rings[k]
	if !ok {
		px = ringPixels(k)
		c.rings[k] = px
	}
	var shades [1001]rgba
	for i := range shades {
		shades[i] = shade(float64(i) / 1000)
	}
	for _, p := range px {
		blend(c.img.Pix[p.offset:], shades[p.pos], uint32(p.alpha))
	}
}

// beam lights a disc by the angle; strength is 0-1.
func (c *canvas) beam(cx, cy, radius int, col rgba, strength func(at float64) float64) {
	k := ringKey{cx, cy, radius / 2, radius, 0, 360}
	px, ok := c.rings[k]
	if !ok {
		px = ringPixels(k)
		c.rings[k] = px
	}
	var alpha [1001]uint32
	for i := range alpha {
		alpha[i] = uint32(255 * strength(float64(i)/1000))
	}
	for _, p := range px {
		if a := alpha[p.pos]; a > 0 {
			blend(c.img.Pix[p.offset:], col, a*uint32(p.alpha)/255)
		}
	}
}

// pen collects an outline in its own coordinates and fills it.
type pen struct {
	c              *canvas
	x, y           float64
	sx, sy         float64
	sin, cos       float64
	ops            []stroke
	x0, y0, x1, y1 float64
}

type stroke struct {
	points int // 0 begins a new outline
	p      [3][2]float64
}

// at places the pen: scale is the size of one unit, deg turns clockwise.
func (c *canvas) at(x, y, scale, deg float64) *pen { return c.squash(x, y, scale, scale, deg) }

func (c *canvas) squash(x, y, sx, sy, deg float64) *pen {
	s, k := math.Sincos(deg * math.Pi / 180)
	p := &c.shared
	*p = pen{c: c, x: x, y: y, sx: sx, sy: sy, sin: s, cos: k, ops: p.ops[:0]}
	p.clear()
	return p
}

func (p *pen) clear() {
	p.ops = p.ops[:0]
	p.x0, p.y0, p.x1, p.y1 = 1e9, 1e9, -1e9, -1e9
}

func (p *pen) add(points int, xy ...float64) *pen {
	s := stroke{points: points}
	for i := 0; i < len(xy); i += 2 {
		x, y := xy[i]*p.sx, xy[i+1]*p.sy
		x, y = p.x+x*p.cos-y*p.sin, p.y+x*p.sin+y*p.cos
		s.p[i/2] = [2]float64{x, y}
		p.x0, p.y0, p.x1, p.y1 = min(p.x0, x), min(p.y0, y), max(p.x1, x), max(p.y1, y)
	}
	p.ops = append(p.ops, s)
	return p
}

func (p *pen) move(x, y float64) *pen         { return p.add(0, x, y) }
func (p *pen) to(x, y float64) *pen           { return p.add(1, x, y) }
func (p *pen) quad(bx, by, x, y float64) *pen { return p.add(2, bx, by, x, y) }
func (p *pen) cube(xy [6]float64) *pen        { return p.add(3, xy[:]...) }
func (p *pen) circle(x, y, r float64) *pen    { return p.oval(x, y, r, r) }

func (p *pen) oval(x, y, rx, ry float64) *pen {
	const k = 0.5523
	return p.move(x+rx, y).
		cube([6]float64{x + rx, y + k*ry, x + k*rx, y + ry, x, y + ry}).
		cube([6]float64{x - k*rx, y + ry, x - rx, y + k*ry, x - rx, y}).
		cube([6]float64{x - rx, y - k*ry, x - k*rx, y - ry, x, y - ry}).
		cube([6]float64{x + k*rx, y - ry, x + rx, y - k*ry, x + rx, y})
}

func (p *pen) poly(xy ...float64) *pen {
	for i := 0; i+1 < len(xy); i += 2 {
		p.add(min(i, 1), xy[i], xy[i+1])
	}
	return p
}

// orbit is the outline of an oval.
func (p *pen) orbit(rx, ry, width float64) *pen {
	const n = 72
	for side := range 2 {
		d := width * (0.5 - float64(side))
		for i := range n {
			s, k := math.Sincos(2 * math.Pi * float64(i*(1-2*side)) / n)
			p.add(min(i, 1), (rx+d)*k, (ry+d)*s)
		}
	}
	return p
}

// star has n points; inner is the radius between them.
func (p *pen) star(n int, outer, inner float64) *pen {
	for i := range 2 * n {
		r := outer
		if i%2 == 1 {
			r = inner
		}
		s, k := math.Sincos(math.Pi * float64(i) / float64(n))
		p.add(min(i, 1), r*s, -r*k)
	}
	return p
}

// heart is 2 units wide.
func (p *pen) heart() *pen {
	return p.move(0, 0.95).
		cube([6]float64{-0.25, 0.7, -1, 0.25, -1, -0.32}).
		cube([6]float64{-1, -0.95, -0.2, -1.05, 0, -0.45}).
		cube([6]float64{0.2, -1.05, 1, -0.95, 1, -0.32}).
		cube([6]float64{1, 0.25, 0.25, 0.7, 0, 0.95})
}

// fill paints the outline and forgets it, so that the pen can go on.
func (p *pen) fill(col rgba) *pen {
	x0, y0 := max(0, int(math.Floor(p.x0))), max(0, int(math.Floor(p.y0)))
	x1, y1 := min(lcdSize, int(math.Ceil(p.x1))+1), min(lcdSize, int(math.Ceil(p.y1))+1)
	if x0 < x1 && y0 < y1 {
		z := &p.c.raster
		z.Reset(x1-x0, y1-y0)
		f := func(q [2]float64) (float32, float32) { return float32(q[0] - float64(x0)), float32(q[1] - float64(y0)) }
		for i, s := range p.ops {
			ax, ay := f(s.p[0])
			switch s.points {
			case 0:
				if i > 0 {
					z.ClosePath()
				}
				z.MoveTo(ax, ay)
			case 1:
				z.LineTo(ax, ay)
			case 2:
				bx, by := f(s.p[1])
				z.QuadTo(ax, ay, bx, by)
			case 3:
				bx, by := f(s.p[1])
				ex, ey := f(s.p[2])
				z.CubeTo(ax, ay, bx, by, ex, ey)
			}
		}
		z.ClosePath()
		w, h := x1-x0, y1-y0
		if len(p.c.mask) < w*h {
			p.c.mask = make([]uint8, lcdSize*lcdSize)
		}
		m := image.Alpha{Pix: p.c.mask[:w*h], Stride: w, Rect: image.Rect(0, 0, w, h)}
		z.DrawOp = draw.Src
		z.Draw(&m, m.Rect, image.Opaque, image.Point{})
		for y := range h {
			paint(p.c.img.Pix[(y0+y)*p.c.img.Stride+4*x0:], m.Pix[y*w:(y+1)*w], col)
		}
	}
	p.clear()
	return p
}

// paint lays a color over a row where the mask says so. Most of a mask is
// either empty or full, so it looks at eight pixels at a time.
func paint(d, mask []uint8, col rgba) {
	d = d[:4*len(mask)]
	full := uint64(col.R) | uint64(col.G)<<8 | uint64(col.B)<<16 | 255<<24
	full |= full << 32
	for i := 0; i < len(mask); {
		if i+8 <= len(mask) {
			switch m := binary.LittleEndian.Uint64(mask[i:]); {
			case m == 0:
				i += 8
				continue
			case m == math.MaxUint64 && col.A == 255:
				for k := range 4 {
					binary.LittleEndian.PutUint64(d[4*i+8*k:], full)
				}
				i += 8
				continue
			}
		}
		for end := min(i+8, len(mask)); i < end; i++ {
			a := uint32(mask[i])
			if a == 0 {
				continue
			}
			p := d[4*i : 4*i+3 : 4*i+3]
			keep := 255 - uint32(col.A)*a/255
			p[0] = uint8((uint32(col.R)*a + uint32(p[0])*keep) / 255)
			p[1] = uint8((uint32(col.G)*a + uint32(p[1])*keep) / 255)
			p[2] = uint8((uint32(col.B)*a + uint32(p[2])*keep) / 255)
		}
	}
}

func (c *canvas) disc(x, y, r float64, col rgba) { c.at(x, y, 1, 0).circle(0, 0, r).fill(col) }

// stick draws a straight stroke with round ends; it is faster than line.
func (c *canvas) stick(x0, y0, x1, y1, w0, w1 float64, col rgba) {
	n := math.Hypot(x1-x0, y1-y0)
	c.at(x0, y0, 1, math.Atan2(y1-y0, x1-x0)*180/math.Pi).
		poly(0, -w0/2, n, -w1/2, n, w1/2, 0, w0/2).fill(col)
	for _, e := range [2][3]float64{{x0, y0, w0}, {x1, y1, w1}} {
		if e[2] > 2 {
			c.disc(e[0], e[1], e[2]/2, col)
		}
	}
}

// arc draws a part of a ring with straight ends at any angle.
func (c *canvas) arc(cx, cy, radius, width, start, sweep float64, col rgba) {
	n := max(int(math.Abs(sweep)/4), 1)
	p := c.at(cx, cy, 1, 0)
	for i := range 2 * (n + 1) {
		r, k := radius+width/2, i
		if i > n {
			r, k = radius-width/2, 2*n+1-i
		}
		s, q := math.Sincos((start + sweep*float64(k)/float64(n)) * math.Pi / 180)
		p.add(min(i, 1), r*s, -r*q)
	}
	p.fill(col)
}

// curve draws y = f(x) from x0 to x1 with the given thickness.
func (c *canvas) curve(x0, x1 int, thick float64, col rgba, f func(x int) float64) {
	before := f(x0 - 1)
	for x := max(x0, 0); x < min(x1, lcdSize); x++ {
		y := f(x)
		top, bottom := min(before, y)-thick/2, max(before, y)+thick/2
		before = y
		for j := max(0, int(top)); j <= min(lcdSize-1, int(bottom)); j++ {
			if cover := min(float64(j)+1, bottom) - max(float64(j), top); cover > 0 {
				blend(c.img.Pix[j*c.img.Stride+x*4:], col, uint32(255*min(cover, 1)))
			}
		}
	}
}

// Letters are drawn once and kept, because animated templates repeat them.
type glyphKey struct {
	face font.Face
	r    rune
	sub  uint8 // quarter pixels
}

type glyph struct {
	mask []uint8
	at   image.Rectangle // relative to the baseline
}

func (c *canvas) glyph(f font.Face, size int, r rune, x fixed.Int26_6) (*glyph, int) {
	sub := uint8(x & 63 / 16)
	if size > 60 {
		sub = 0
	}
	k := glyphKey{f, r, sub}
	g := c.glyphs[k]
	if g == nil {
		g = &glyph{}
		if at, mask, mp, _, ok := f.Glyph(fixed.Point26_6{X: fixed.Int26_6(sub) * 16}, r); ok {
			g.at = at
			g.mask = make([]uint8, at.Dx()*at.Dy())
			for y := range at.Dy() {
				for i := range at.Dx() {
					_, _, _, a := mask.At(mp.X+i, mp.Y+y).RGBA()
					g.mask[y*at.Dx()+i] = uint8(a >> 8)
				}
			}
		}
		c.glyphs[k] = g
	}
	return g, x.Floor()
}

// textAt draws s from x with its baseline at y.
func (c *canvas) textAt(x, y, size int, w weight, col rgba, s string) {
	if c.watch != nil {
		c.watch(x, y, size, w, s)
	}
	f := c.face(w, size)
	c.letters = layout(c.letters, f, x, s)
	for _, l := range c.letters {
		c.letter(f, size, l.r, l.x, y, col, 255)
	}
}

func (c *canvas) letter(f font.Face, size int, r rune, x fixed.Int26_6, y int, col rgba, alpha uint32) {
	g, left := c.glyph(f, size, r, x)
	at := g.at.Add(image.Pt(left, y))
	clip := at.Intersect(c.img.Rect)
	for py := clip.Min.Y; py < clip.Max.Y; py++ {
		row := g.mask[(py-at.Min.Y)*at.Dx():]
		for px := clip.Min.X; px < clip.Max.X; px++ {
			if a := row[px-at.Min.X]; a > 0 {
				blend(c.img.Pix[py*c.img.Stride+px*4:], col, uint32(a)*alpha/255)
			}
		}
	}
}

type surface struct {
	watch   func(x, y, size int, w weight, s string) // for tests: sees every text
	raster  vector.Rasterizer
	shared  pen
	glyphs  map[glyphKey]*glyph
	letters []letter
	extra   *image.RGBA
	mask    []uint8

	settled bool

	transitions
}

// spare is a second picture for work in between.
func (c *canvas) spare() *image.RGBA {
	if c.extra == nil {
		c.extra = image.NewRGBA(c.img.Rect)
	}
	return c.extra
}
