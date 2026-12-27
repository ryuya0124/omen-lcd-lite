// Command icon draws the program icon: ui/app.ico, the picture of the
// installer and docs/icon.png. Run it from the root of the repository.
package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"
	"math"
	"os"

	"golang.org/x/image/vector"
)

type point struct{ x, y float64 }

type picture struct {
	*image.NRGBA
	size float64
}

// fill paints outlines given in units of the picture. The color can change
// from the top to the bottom.
func (p picture) fill(top, bottom color.NRGBA, outlines ...[]point) {
	n := p.Bounds().Dx()
	z := vector.NewRasterizer(n, n)
	for _, o := range outlines {
		for i, q := range o {
			x, y := float32(q.x*p.size), float32(q.y*p.size)
			if i == 0 {
				z.MoveTo(x, y)
			} else {
				z.LineTo(x, y)
			}
		}
		z.ClosePath()
	}
	shades := image.NewNRGBA(p.Bounds())
	for y := range n {
		t := float64(y) / float64(n-1)
		f := func(a, b uint8) uint8 { return uint8(float64(a) + (float64(b)-float64(a))*t) }
		for x := range n {
			shades.SetNRGBA(x, y, color.NRGBA{f(top.R, bottom.R), f(top.G, bottom.G), f(top.B, bottom.B), f(top.A, bottom.A)})
		}
	}
	z.Draw(p, p.Bounds(), shades, image.Point{})
}

// arc is a part of a ring with round ends; angles are in degrees from the top.
func arc(r, width, from, to float64) (out []point) {
	at := func(r, a float64) point {
		s, k := math.Sincos(a * math.Pi / 180)
		return point{0.5 + r*s, 0.5 - r*k}
	}
	const n = 90
	for i := range n + 1 {
		out = append(out, at(r+width/2, from+(to-from)*float64(i)/n))
	}
	end := func(a, first float64) {
		if to-from >= 360 {
			return
		}
		c := at(r, a)
		for i := 1; i < 16; i++ {
			s, k := math.Sincos((first + 180*float64(i)/16) * math.Pi / 180)
			out = append(out, point{c.x + width/2*s, c.y - width/2*k})
		}
	}
	end(to, to)
	for i := n; i >= 0; i-- {
		out = append(out, at(r-width/2, from+(to-from)*float64(i)/n))
	}
	end(from, from+180)
	return out
}

// line is a stroke through the points, one outline for each piece.
func line(width float64, points ...point) (out [][]point) {
	for i, a := range points {
		dot := make([]point, 24)
		for k := range dot {
			s, c := math.Sincos(2 * math.Pi * float64(k) / 24)
			dot[k] = point{a.x + width/2*c, a.y + width/2*s}
		}
		out = append(out, dot)
		if i == 0 {
			continue
		}
		b := points[i-1]
		d := math.Hypot(a.x-b.x, a.y-b.y)
		nx, ny := (b.y-a.y)/d*width/2, (a.x-b.x)/d*width/2
		out = append(out, []point{{b.x - nx, b.y - ny}, {a.x - nx, a.y - ny}, {a.x + nx, a.y + ny}, {b.x + nx, b.y + ny}})
	}
	return out
}

func rgb(n uint32) color.NRGBA {
	return color.NRGBA{uint8(n >> 16), uint8(n >> 8), uint8(n), 255}
}

func drawIcon(n int) *image.NRGBA {
	p := picture{image.NewNRGBA(image.Rect(0, 0, n, n)), float64(n)}
	small := n < 40
	p.fill(rgb(0x59616F), rgb(0x1E2229), arc(0.245, 0.49, 0, 360))
	p.fill(rgb(0x1A1E26), rgb(0x07080B), arc(0.225, 0.45, 0, 360))
	radius, width, pulse := 0.36, 0.09, 0.05
	if small {
		radius, width, pulse = 0.36, 0.125, 0.085
	}
	track := rgb(0x2B303A)
	p.fill(track, track, arc(radius, width, -157, -23))
	p.fill(track, track, arc(radius, width, 23, 157))
	p.fill(rgb(0xFF8A4C), rgb(0xFF4A32), arc(radius, width, -157, -45))
	p.fill(rgb(0x58D0FF), rgb(0x2E8CFF), arc(radius, width, 75, 157))
	wave := []point{{0.27, 0.53}, {0.385, 0.53}, {0.45, 0.35}, {0.545, 0.68}, {0.61, 0.53}, {0.73, 0.53}}
	if small {
		wave = []point{{0.32, 0.57}, {0.42, 0.57}, {0.5, 0.36}, {0.58, 0.57}, {0.68, 0.57}}
	}
	for _, o := range line(pulse, wave...) {
		p.fill(rgb(0xFFFFFF), rgb(0xFFFFFF), o)
	}
	return p.NRGBA
}

// bitmap is a picture of 32 bits, from the bottom to the top.
func bitmap(m *image.NRGBA) []byte {
	var b bytes.Buffer
	size := m.Bounds().Size()
	for y := size.Y - 1; y >= 0; y-- {
		for x := range size.X {
			c := m.NRGBAAt(x, y)
			b.Write([]byte{c.B, c.G, c.R, c.A})
		}
	}
	return b.Bytes()
}

func header(w, h, size int) []byte {
	var b bytes.Buffer
	binary.Write(&b, binary.LittleEndian, struct {
		Size          uint32
		W, H          int32
		Planes, Bits  uint16
		Packed, Bytes uint32
		_             [16]byte
	}{Size: 40, W: int32(w), H: int32(h), Planes: 1, Bits: 32, Bytes: uint32(size)})
	return b.Bytes()
}

func main() {
	write := func(name string, data []byte) {
		if err := os.WriteFile(name, data, 0o644); err != nil {
			log.Fatal(err)
		}
	}
	encode := func(m image.Image) []byte {
		var b bytes.Buffer
		if err := png.Encode(&b, m); err != nil {
			log.Fatal(err)
		}
		return b.Bytes()
	}
	sizes := []int{16, 20, 24, 32, 40, 48, 64, 128, 256}
	var head, body bytes.Buffer
	binary.Write(&head, binary.LittleEndian, [3]uint16{0, 1, uint16(len(sizes))})
	for _, n := range sizes {
		m := drawIcon(n)
		data := encode(m)
		if n < 256 { // old programs read only bitmaps in the small sizes
			mask := (n + 31) / 32 * 4 * n
			pixels := bitmap(m)
			data = append(append(header(n, 2*n, len(pixels)+mask), pixels...), make([]byte, mask)...)
		}
		head.Write([]byte{byte(n), byte(n), 0, 0})
		binary.Write(&head, binary.LittleEndian, [2]uint16{1, 32})
		binary.Write(&head, binary.LittleEndian, [2]uint32{uint32(len(data)), uint32(6 + 16*len(sizes) + body.Len())})
		body.Write(data)
	}
	write("ui/app.ico", append(head.Bytes(), body.Bytes()...))
	write("docs/icon.png", encode(drawIcon(256)))

	// The installer shows this on its white title bar.
	m := image.NewNRGBA(image.Rect(0, 0, 138, 140))
	draw.Draw(m, m.Bounds(), image.White, image.Point{}, draw.Src)
	draw.Draw(m, image.Rect(5, 6, 133, 134), drawIcon(128), image.Point{}, draw.Over)
	pixels := bitmap(m)
	var file bytes.Buffer
	file.WriteString("BM")
	binary.Write(&file, binary.LittleEndian, [3]uint32{uint32(54 + len(pixels)), 0, 54})
	file.Write(header(138, 140, len(pixels)))
	file.Write(pixels)
	write("installer/wizard.bmp", file.Bytes())
}
