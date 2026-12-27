package main

import (
	"math"
	"time"

	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

// change is how long a number takes to turn into the next one. It must be
// shorter than the sensor interval.
const change = 400 * time.Millisecond

// spot names a text by where it is drawn. The place given by the template
// counts, not the computed one, because that moves with the number of digits.
type spot struct{ x, y, size, part int }

type letter struct {
	r rune
	x fixed.Int26_6
}

// shownText is what a spot shows and what it showed before.
type shownText struct {
	text     string
	col      rgba
	now, old []letter
	oldCol   rgba
	since    time.Time
}

// transitions belong to one canvas. Without smooth, everything changes at once.
type transitions struct {
	smooth bool
	clock  time.Time // of the picture
	moving bool      // the next picture differs even if the values stay
	texts  map[spot]*shownText
	levels map[spot]*shownLevel
}

type shownLevel struct {
	from, to float64
	since    time.Time
}

// progress eases from 0 to 1 and notes whether there is more to come.
func (c *canvas) progress(since time.Time) float64 {
	p := 1.0
	if c.smooth {
		p = min(max(float64(c.clock.Sub(since))/float64(change), 0), 1)
	}
	if p < 1 {
		c.moving = true
	}
	return p * p * (3 - 2*p)
}

// ease lets a value of 0-1 follow its target.
func (c *canvas) ease(k spot, target float64) float64 {
	l := c.levels[k]
	if l == nil {
		l = &shownLevel{from: target, to: target}
		c.levels[k] = l
	}
	if l.to != target {
		l.from, l.to, l.since = l.from+(l.to-l.from)*c.progress(l.since), target, c.clock
	}
	return l.from + (l.to-l.from)*c.progress(l.since)
}

func layout(f font.Face, x int, s string) (out []letter) {
	dot, before := fixed.I(x), rune(-1)
	for _, r := range s {
		if before >= 0 {
			dot += f.Kern(before, r)
		}
		out = append(out, letter{r, dot})
		if n, ok := f.GlyphAdvance(r); ok {
			dot += n
		}
		before = r
	}
	return out
}

// live draws a text that changes, from left with its baseline at y. Letters
// that stay glide to their new place; the others roll over and fade.
func (c *canvas) live(k spot, left, y, size int, w weight, col rgba, s string) {
	f := c.face(w, size)
	t := c.texts[k]
	switch {
	case t == nil:
		t = &shownText{text: s, col: col, oldCol: col, now: layout(f, left, s)}
		t.old = t.now
		c.texts[k] = t
	case t.text != s:
		t.old, t.oldCol = t.now, t.col
		t.text, t.col, t.now, t.since = s, col, layout(f, left, s), c.clock
	default:
		t.col = col
	}
	p := c.progress(t.since)
	if p == 1 {
		for _, l := range t.now {
			c.letter(f, size, l.r, l.x, y, col, 255)
		}
		return
	}
	shade := mix(t.oldCol, col, p)
	roll := float64(size) * 0.4
	// Digits are compared from the right, so that 99 and 100 match by place.
	for i := 1; i <= max(len(t.old), len(t.now)); i++ {
		var a, b *letter
		if i <= len(t.old) {
			a = &t.old[len(t.old)-i]
		}
		if i <= len(t.now) {
			b = &t.now[len(t.now)-i]
		}
		if a != nil && b != nil && a.r == b.r {
			c.letter(f, size, b.r, a.x+fixed.Int26_6(float64(b.x-a.x)*p), y, shade, 255)
			continue
		}
		if a != nil {
			c.letter(f, size, a.r, a.x, y-int(math.Round(roll*p)), shade, uint32(255*(1-p)*(1-p)))
		}
		if b != nil {
			c.letter(f, size, b.r, b.x, y+int(math.Round(roll*(1-p))), shade, uint32(255*p*p))
		}
	}
}

// liveText draws a changing text centered on x.
func (c *canvas) liveText(x, y, size int, w weight, col rgba, s string) {
	c.live(spot{x, y, size, 0}, x-c.measure(w, size, s)/2, y, size, w, col, s)
}
