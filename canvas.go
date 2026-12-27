package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	_ "image/png" // background images
	"math"
	"os"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

const lcdSize = 480

var (
	white    = color.RGBA{255, 255, 255, 255}
	gray     = color.RGBA{0xb0, 0xb4, 0xbc, 255}
	dim      = color.RGBA{45, 48, 56, 255}
	cpuColor = color.RGBA{255, 90, 60, 255}
	gpuColor = color.RGBA{70, 190, 255, 255}
)

type faceKey struct {
	bold bool
	size int
}

type ringKey struct{ cx, cy, radius, width, start, sweep int }

type ringPixel struct {
	offset int32
	pos    int16 // 0-1000 along the ring
	alpha  uint8
}

// canvas is a CPU-only drawing surface. Fonts, ring shapes and the background
// are computed once.
type canvas struct {
	img, background *image.RGBA
	regular, bold   *opentype.Font
	faces           map[faceKey]font.Face
	rings           map[ringKey][]ringPixel
}

func newCanvas() (*canvas, error) {
	c := &canvas{faces: map[faceKey]font.Face{}, rings: map[ringKey][]ringPixel{}}
	var err error
	if c.regular, err = opentype.Parse(goregular.TTF); err != nil {
		return nil, err
	}
	if c.bold, err = opentype.Parse(gobold.TTF); err != nil {
		return nil, err
	}
	bounds := image.Rect(0, 0, lcdSize, lcdSize)
	c.img, c.background = image.NewRGBA(bounds), image.NewRGBA(bounds)
	draw.Draw(c.background, bounds, image.Black, image.Point{}, draw.Src)
	return c, nil
}

// loadBackground crops the picture to a square and darkens it for legibility.
func (c *canvas) loadBackground(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	cfg, _, err := image.DecodeConfig(f)
	if err != nil {
		return err
	}
	if cfg.Width > 8192 || cfg.Height > 8192 {
		return fmt.Errorf("background is larger than 8192 pixels")
	}
	if _, err = f.Seek(0, 0); err != nil {
		return err
	}
	src, _, err := image.Decode(f)
	if err != nil {
		return err
	}
	b := src.Bounds()
	side := min(b.Dx(), b.Dy())
	at := image.Pt(b.Min.X+(b.Dx()-side)/2, b.Min.Y+(b.Dy()-side)/2)
	xdraw.ApproxBiLinear.Scale(c.background, c.background.Bounds(), src, image.Rectangle{Min: at, Max: at.Add(image.Pt(side, side))}, draw.Src, nil)
	for i := 0; i < len(c.background.Pix); i += 4 {
		p := c.background.Pix[i : i+4]
		p[0], p[1], p[2], p[3] = p[0]/2, p[1]/2, p[2]/2, 255
	}
	return nil
}

func (c *canvas) clear() { copy(c.img.Pix, c.background.Pix) }

func (c *canvas) face(bold bool, size int) font.Face {
	k := faceKey{bold, size}
	if f := c.faces[k]; f != nil {
		return f
	}
	src := c.regular
	if bold {
		src = c.bold
	}
	f, err := opentype.NewFace(src, &opentype.FaceOptions{Size: float64(size), DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		panic(err) // the fonts are built in
	}
	c.faces[k] = f
	return f
}

// text draws s centered on x with its baseline at y.
func (c *canvas) text(x, y, size int, bold bool, col color.RGBA, s string) {
	d := font.Drawer{Dst: c.img, Src: image.NewUniform(col), Face: c.face(bold, size)}
	d.Dot = fixed.Point26_6{X: fixed.I(x) - d.MeasureString(s)/2, Y: fixed.I(y)}
	d.DrawString(s)
}

func (c *canvas) rect(x, y, w, h int, col color.RGBA) {
	draw.Draw(c.img, image.Rect(x, y, x+w, y+h), image.NewUniform(col), image.Point{}, draw.Src)
}

func (c *canvas) bar(x, y, w, h, level int, col color.RGBA) {
	c.rect(x, y, w, h, dim)
	c.rect(x, y, w*level/1000, h, col)
}

func (c *canvas) column(x, y, w, h, level int, col color.RGBA) {
	c.rect(x, y, w, h, dim)
	n := h * level / 1000
	c.rect(x, y+h-n, w, n, col)
}

// ring draws a gauge. Angles are in degrees, clockwise from the top.
func (c *canvas) ring(k ringKey, level int, col color.RGBA) {
	px, ok := c.rings[k]
	if !ok {
		px = ringPixels(k)
		c.rings[k] = px
	}
	for _, p := range px {
		src := dim
		if int(p.pos) < level {
			src = col
		}
		d := c.img.Pix[p.offset : p.offset+3 : p.offset+3]
		a := uint32(p.alpha)
		d[0] = uint8((uint32(src.R)*a + uint32(d[0])*(255-a)) / 255)
		d[1] = uint8((uint32(src.G)*a + uint32(d[1])*(255-a)) / 255)
		d[2] = uint8((uint32(src.B)*a + uint32(d[2])*(255-a)) / 255)
	}
}

func ringPixels(k ringKey) (out []ringPixel) {
	reach := k.radius + k.width
	for y := max(0, k.cy-reach); y < min(lcdSize, k.cy+reach); y++ {
		for x := max(0, k.cx-reach); x < min(lcdSize, k.cx+reach); x++ {
			dx, dy := float64(x-k.cx)+0.5, float64(y-k.cy)+0.5
			cover := float64(k.width)/2 - math.Abs(math.Hypot(dx, dy)-float64(k.radius)) + 0.5
			if cover <= 0 {
				continue
			}
			angle := math.Mod(math.Atan2(dx, -dy)*180/math.Pi-float64(k.start)+720, 360)
			if angle > float64(k.sweep) {
				continue
			}
			out = append(out, ringPixel{int32(y*lcdSize*4 + x*4), int16(angle / float64(k.sweep) * 1000), uint8(255 * min(cover, 1))})
		}
	}
	return out
}

func (c *canvas) encode(buf *bytes.Buffer, quality int) ([]byte, error) {
	buf.Reset()
	err := jpeg.Encode(buf, c.img, &jpeg.Options{Quality: quality})
	return buf.Bytes(), err
}
