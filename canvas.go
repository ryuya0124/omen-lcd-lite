package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/jpeg" // background images
	_ "image/png"
	"math"
	"os"
	"path/filepath"
	"strings"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/sys/windows"
)

const lcdSize = 480

type rgba = color.RGBA

func rgb(r, g, b uint8) rgba { return rgba{R: r, G: g, B: b, A: 255} }

var (
	white = rgb(255, 255, 255)
	gray  = rgb(0xa8, 0xae, 0xb8)
	dim   = rgb(38, 41, 49)
	panel = rgb(16, 18, 22)
	amber = rgb(255, 190, 60)
	red   = rgb(255, 72, 72)
)

// scheme is a pair of accent colors.
type scheme struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	cpu  rgba
	gpu  rgba
}

var schemes = []scheme{
	{"ember", "オレンジ / ブルー", rgb(255, 98, 64), rgb(64, 184, 255)},
	{"aurora", "グリーン / パープル", rgb(64, 224, 160), rgb(168, 128, 255)},
	{"omen", "レッド / ピンク", rgb(255, 52, 72), rgb(255, 128, 176)},
	{"gold", "ゴールド / ティール", rgb(255, 192, 72), rgb(48, 208, 208)},
	{"mono", "ホワイト / グレー", rgb(240, 242, 246), rgb(140, 148, 162)},
}

func findScheme(id string) *scheme {
	for i := range schemes {
		if schemes[i].ID == id {
			return &schemes[i]
		}
	}
	return nil
}

type weight int

const (
	light weight = iota
	regular
	bold
	tech // narrow and technical
	mono
	comic
	square // drawn by this program, see square.go
)

// fontFiles are the Windows fonts for each weight. They are read from the PC,
// not distributed. The built-in Go fonts replace missing ones.
var fontFiles = [...]string{light: "segoeuil.ttf", regular: "segoeui.ttf", bold: "seguisb.ttf",
	tech: "bahnschrift.ttf", mono: "consolab.ttf", comic: "comicbd.ttf"}

type faceKey struct {
	weight weight
	size   int
}

// ringKey describes an arc. Angles are in degrees, clockwise from the top; a
// negative sweep runs counterclockwise.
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
	cpu, gpu        rgba
	faces           map[faceKey]font.Face
	rings           map[ringKey][]ringPixel
	unit            rgba // of the small signs behind numbers
	surface
}

func newCanvas(s *scheme) (*canvas, error) {
	c := &canvas{cpu: s.cpu, gpu: s.gpu, faces: map[faceKey]font.Face{}, rings: map[ringKey][]ringPixel{}, unit: gray}
	c.glyphs, c.texts, c.levels = map[glyphKey]*glyph{}, map[spot]*shownText{}, map[spot]*shownLevel{}
	bounds := image.Rect(0, 0, lcdSize, lcdSize)
	c.img, c.background = image.NewRGBA(bounds), image.NewRGBA(bounds)
	draw.Draw(c.background, bounds, image.Black, image.Point{}, draw.Src)
	return c, nil
}

// fonts are parsed once for all canvases.
var fonts [len(fontFiles)]*opentype.Font

func loadFont(w weight) *opentype.Font {
	if fonts[w] != nil {
		return fonts[w]
	}
	if dir, err := windows.GetWindowsDirectory(); err == nil {
		if b, err := os.ReadFile(filepath.Join(dir, "Fonts", fontFiles[w])); err == nil {
			fonts[w], _ = opentype.Parse(b)
		}
	}
	if fonts[w] == nil {
		data := goregular.TTF
		if w != light && w != regular {
			data = gobold.TTF
		}
		f, err := opentype.Parse(data)
		if err != nil {
			panic(err) // the fonts are built in
		}
		fonts[w] = f
	}
	return fonts[w]
}

// gradientBackground is shown by the image template without a picture.
func (c *canvas) gradientBackground() {
	for y := range lcdSize {
		for x := range lcdSize {
			t := max(0, 1-math.Hypot(float64(x-150), float64(y-60))/420)
			u := max(0, 1-math.Hypot(float64(x-420), float64(y-160))/360)
			mix := func(a, b uint8) uint8 { return uint8(min(255, 0.45*(t*float64(a)+u*float64(b)))) }
			c.background.SetRGBA(x, y, rgb(mix(c.cpu.R, c.gpu.R), mix(c.cpu.G, c.gpu.G), mix(c.cpu.B, c.gpu.B)))
		}
	}
}

// loadBackground crops the picture to a square and darkens it, mostly at the
// bottom, where the image template shows its values.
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
	for y := range lcdSize {
		keep := 230 - 170*max(y-200, 0)/(lcdSize-200) // of 256
		row := c.background.Pix[y*lcdSize*4 : (y+1)*lcdSize*4]
		for i := 0; i < len(row); i += 4 {
			for k := range 3 {
				row[i+k] = uint8(int(row[i+k]) * keep / 256)
			}
			row[i+3] = 255
		}
	}
	return nil
}

func (c *canvas) clear() {
	copy(c.img.Pix, c.background.Pix)
	c.unit = gray
	c.moving = false
}

func (c *canvas) face(w weight, size int) font.Face {
	k := faceKey{w, size}
	if f := c.faces[k]; f != nil {
		return f
	}
	if w == square {
		c.faces[k] = squareFace{float64(size)}
		return c.faces[k]
	}
	f, err := opentype.NewFace(loadFont(w), &opentype.FaceOptions{Size: float64(size), DPI: 72, Hinting: font.HintingNone})
	if err != nil {
		panic(err) // only for invalid options
	}
	c.faces[k] = f
	return f
}

func (c *canvas) measure(w weight, size int, s string) int {
	return font.MeasureString(c.face(w, size), s).Round()
}

// text draws s centered on x.
func (c *canvas) text(x, y, size int, w weight, col rgba, s string) {
	c.textAt(x-c.measure(w, size, s)/2, y, size, w, col, s)
}

// value draws a number with a quiet unit. A degree sign hangs outside, so that
// the digits stay centered.
func (c *canvas) value(x, y, size int, w weight, col rgba, s string) {
	digits, unit := s, ""
	for _, u := range []string{"°", "%"} {
		if n := len(s) - len(u); n > 0 && s[n:] == u {
			digits, unit = s[:n], u
		}
	}
	n := c.measure(w, size, digits)
	switch unit {
	case "%":
		small := max(size*11/20, unitText)
		left := x - (n+c.measure(regular, small, unit)+size/20)/2
		c.live(spot{x, y, size, 0}, left, y, size, w, col, digits)
		c.live(spot{x, y, size, 1}, left+n+size/20, y, small, regular, c.unit, unit)
	default:
		c.live(spot{x, y, size, 0}, x-n/2, y, size, w, col, digits)
		c.live(spot{x, y, size, 2}, x-n/2+n+size/40, y-size*26/100, size*64/100, regular, c.unit, unit)
	}
}

// width is the space that value needs.
func (c *canvas) width(size int, w weight, s string) int {
	if n := len(s) - 1; n > 0 && s[n] == '%' {
		return c.measure(w, size, s[:n]) + size/20 + c.measure(regular, max(size*11/20, unitText), "%")
	}
	n := strings.TrimSuffix(s, "°")
	if n == s {
		return c.measure(w, size, s)
	}
	// The sign hangs over on the right only.
	return c.measure(w, size, n) + 2*c.measure(regular, size*64/100, "°")
}

// fit makes a value smaller when the room is too narrow for it.
func (c *canvas) fit(size, room int, w weight, s string) int {
	for size > smallText && c.width(size, w, s) > room {
		size--
	}
	return size
}

// Sizes for reading from one meter. The LCD is 53.3 mm wide, 9 pixels per
// millimeter, and capitals are 0.7 of the size. 60 is 16 minutes of arc, which
// is comfortable; 38 is 10, twice what an eye with normal sight can resolve.
const (
	mainText  = 60
	smallText = 38
	unitText  = 26 // beside a number
)

func blend(d []uint8, col rgba, a uint32) {
	d = d[:3:3]
	d[0] = uint8((uint32(col.R)*a + uint32(d[0])*(255-a)) / 255)
	d[1] = uint8((uint32(col.G)*a + uint32(d[1])*(255-a)) / 255)
	d[2] = uint8((uint32(col.B)*a + uint32(d[2])*(255-a)) / 255)
}

func scale(col rgba, part, whole int) rgba {
	f := func(v uint8) uint8 { return uint8(int(v) * part / whole) }
	return rgb(f(col.R), f(col.G), f(col.B))
}

func (c *canvas) rect(x, y, w, h int, col rgba) {
	draw.Draw(c.img, image.Rect(x, y, x+w, y+h), image.NewUniform(col), image.Point{}, draw.Src)
}

// line draws a round-ended stroke; a line without length is a disc.
func (c *canvas) line(x0, y0, x1, y1, width float64, col rgba) {
	r := width/2 + 1
	dx, dy := x1-x0, y1-y0
	length := dx*dx + dy*dy
	for y := max(0, int(min(y0, y1)-r)); y <= min(lcdSize-1, int(max(y0, y1)+r)); y++ {
		for x := max(0, int(min(x0, x1)-r)); x <= min(lcdSize-1, int(max(x0, x1)+r)); x++ {
			px, py := float64(x)+0.5-x0, float64(y)+0.5-y0
			t := 0.0
			if length > 0 {
				t = min(max((px*dx+py*dy)/length, 0), 1)
			}
			if cover := width/2 + 0.5 - math.Hypot(px-t*dx, py-t*dy); cover > 0 {
				blend(c.img.Pix[y*c.img.Stride+x*4:], col, uint32(255*min(cover, 1)))
			}
		}
	}
}

// round fills a rectangle with rounded corners.
func (c *canvas) round(x, y, w, h, r int, col rgba) {
	if w <= 0 || h <= 0 {
		return
	}
	r = min(r, w/2, h/2)
	c.rect(x, y+r, w, h-2*r, col)
	c.rect(x+r, y, w-2*r, r, col)
	c.rect(x+r, y+h-r, w-2*r, r, col)
	for j := range r {
		for i := range r {
			cover := float64(r) + 0.5 - math.Hypot(float64(r-i)-0.5, float64(r-j)-0.5)
			if cover <= 0 {
				continue
			}
			a := uint32(255 * min(cover, 1))
			for _, p := range [4][2]int{{x + i, y + j}, {x + w - 1 - i, y + j}, {x + i, y + h - 1 - j}, {x + w - 1 - i, y + h - 1 - j}} {
				blend(c.img.Pix[p[1]*c.img.Stride+p[0]*4:], col, a)
			}
		}
	}
}

func (c *canvas) bar(x, y, w, h, level int, col rgba) {
	c.round(x, y, w, h, h/2, dim)
	if level > 0 {
		c.round(x, y, max(w*level/1000, h), h, h/2, col)
	}
}

func (c *canvas) column(x, y, w, h, level int, col rgba) {
	const r = 10
	c.round(x, y, w, h, r, dim)
	if level > 0 {
		n := max(h*level/1000, 2*r)
		c.round(x, y+h-n, w, n, r, col)
	}
}

// polar returns the point at an angle in degrees, clockwise from the top.
func polar(cx, cy int, radius, angle float64) (float64, float64) {
	s, k := math.Sincos(angle * math.Pi / 180)
	return float64(cx) + radius*s, float64(cy) - radius*k
}

// ring draws a gauge with round ends. The fill gets brighter towards its tip.
func (c *canvas) ring(k ringKey, level int, col rgba) {
	px, ok := c.rings[k]
	if !ok {
		px = ringPixels(k)
		c.rings[k] = px
	}
	end := func(level int, col rgba) {
		x, y := polar(k.cx, k.cy, float64(k.radius), float64(k.start)+float64(k.sweep*level)/1000)
		c.line(x, y, x, y, float64(k.width), col)
	}
	if k.sweep > -360 && k.sweep < 360 {
		end(0, dim)
		end(1000, dim)
	}
	var shades [1001]rgba
	for i := range min(level, 1000) + 1 {
		shades[i] = scale(col, 60*level+40*i, 100*max(level, 1))
	}
	for _, p := range px {
		src := dim
		if int(p.pos) < level {
			src = shades[p.pos]
		}
		blend(c.img.Pix[p.offset:], src, uint32(p.alpha))
	}
	if level > 0 {
		end(0, shades[0])
		end(level, col)
	}
}

func ringPixels(k ringKey) (out []ringPixel) {
	reach := k.radius + k.width
	sweep, sign := float64(k.sweep), 1.0
	if sweep < 0 {
		sweep, sign = -sweep, -1
	}
	for y := max(0, k.cy-reach); y < min(lcdSize, k.cy+reach); y++ {
		for x := max(0, k.cx-reach); x < min(lcdSize, k.cx+reach); x++ {
			dx, dy := float64(x-k.cx)+0.5, float64(y-k.cy)+0.5
			cover := float64(k.width)/2 - math.Abs(math.Hypot(dx, dy)-float64(k.radius)) + 0.5
			if cover <= 0 {
				continue
			}
			angle := math.Mod(sign*(math.Atan2(dx, -dy)*180/math.Pi-float64(k.start))+1080, 360)
			if angle > sweep {
				continue
			}
			out = append(out, ringPixel{int32(y*lcdSize*4 + x*4), int16(angle / sweep * 1000), uint8(255 * min(cover, 1))})
		}
	}
	return out
}

// ticks draws a gauge made of n strokes.
func (c *canvas) ticks(k ringKey, n, level int, col rgba) {
	for i := range n {
		src := dim
		if i*1000 < level*n {
			src = scale(col, 55+45*i/n, 100)
		}
		angle := float64(k.start) + float64(k.sweep*i)/float64(n-1)
		x0, y0 := polar(k.cx, k.cy, float64(k.radius-k.width), angle)
		x1, y1 := polar(k.cx, k.cy, float64(k.radius), angle)
		c.stick(x0, y0, x1, y1, 6, 6, src)
	}
}

// plot draws values of 0-100 as a line with a filled area below it.
func (c *canvas) plot(x, y, w, h int, value func(i int) uint8, n int, col rgba) {
	area := scale(col, 1, 4)
	const thick = 3.0
	for i := range w {
		at := float64(i) * float64(n-1) / float64(w-1)
		k := min(int(at), n-2)
		v := float64(value(k)) + (at-float64(k))*(float64(value(k+1))-float64(value(k)))
		top := float64(h) - thick - v*(float64(h)-2*thick)/100
		for j := int(top); j < h; j++ {
			d := c.img.Pix[(y+j)*c.img.Stride+(x+i)*4:]
			if float64(j) > top {
				blend(d, area, 255)
			}
			cover := min(float64(j)+1, top+thick) - max(float64(j), top)
			if cover > 0 {
				blend(d, col, uint32(255*min(cover, 1)))
			}
		}
	}
}
