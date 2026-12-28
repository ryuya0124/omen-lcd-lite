package main

import (
	"image"
	"math"
	"unicode"

	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

// squareFace is a wide, angular typeface made of strokes. It is drawn here, so
// no font file is needed.
type squareFace struct{ size float64 }

// Strokes on a grid whose capitals are 6 units high, from the top. Every row is
// one connected line of x, y pairs.
var squareGlyphs = map[rune][][]float64{
	'0': {{0, 0, 4, 0, 4, 6, 0, 6, 0, 0}},
	'1': {{0, 0, 1.6, 0, 1.6, 6}},
	'2': {{0, 0, 4, 0, 4, 3, 0, 3, 0, 6, 4, 6}},
	'3': {{0, 0, 4, 0, 4, 6, 0, 6}, {0.9, 3, 4, 3}},
	'4': {{0, 0, 0, 3.4, 4, 3.4}, {4, 0, 4, 6}},
	'5': {{4, 0, 0, 0, 0, 3, 4, 3, 4, 6, 0, 6}},
	'6': {{4, 0, 0, 0, 0, 6, 4, 6, 4, 3, 0, 3}},
	'7': {{0, 0, 4, 0, 4, 6}},
	'8': {{0, 0, 4, 0, 4, 6, 0, 6, 0, 0}, {0, 3, 4, 3}},
	'9': {{4, 3, 0, 3, 0, 0, 4, 0, 4, 6, 0, 6}},
	'A': {{0, 6, 0, 0, 4, 0, 4, 6}, {0, 3.6, 4, 3.6}},
	'B': {{0, 0, 3.4, 0, 3.4, 3}, {0, 3, 4, 3, 4, 6, 0, 6, 0, 0}},
	'C': {{4, 0, 0, 0, 0, 6, 4, 6}},
	'D': {{0, 0, 3, 0, 4, 1, 4, 5, 3, 6, 0, 6, 0, 0}},
	'E': {{4, 0, 0, 0, 0, 6, 4, 6}, {0, 3, 3.4, 3}},
	'F': {{4, 0, 0, 0, 0, 6}, {0, 3, 3.4, 3}},
	'G': {{4, 0, 0, 0, 0, 6, 4, 6, 4, 3, 2.2, 3}},
	'H': {{0, 0, 0, 6}, {4, 0, 4, 6}, {0, 3, 4, 3}},
	'I': {{0, 0, 0, 6}},
	'J': {{4, 0, 4, 6, 0, 6, 0, 4.4}},
	'K': {{0, 0, 0, 6}, {3.8, 0, 0.6, 3, 4, 6}},
	'L': {{0, 0, 0, 6, 4, 6}},
	'M': {{0, 6, 0, 0, 5, 0, 5, 6}, {2.5, 0, 2.5, 3.6}},
	'N': {{0, 6, 0, 0, 4, 6, 4, 0}},
	'O': {{0, 0, 4, 0, 4, 6, 0, 6, 0, 0}},
	'P': {{0, 6, 0, 0, 4, 0, 4, 3.6, 0, 3.6}},
	'Q': {{0, 0, 4, 0, 4, 6, 0, 6, 0, 0}, {2.6, 4.2, 4.4, 6.6}},
	'R': {{0, 6, 0, 0, 4, 0, 4, 3.4, 0, 3.4}, {2, 3.4, 4, 6}},
	'S': {{4, 0, 0, 0, 0, 3, 4, 3, 4, 6, 0, 6}},
	'T': {{0, 0, 4.4, 0}, {2.2, 0, 2.2, 6}},
	'U': {{0, 0, 0, 6, 4, 6, 4, 0}},
	'V': {{0, 0, 2.2, 6, 4.4, 0}},
	'W': {{0, 0, 0, 6, 5, 6, 5, 0}, {2.5, 2.4, 2.5, 6}},
	'X': {{0, 0, 4, 6}, {4, 0, 0, 6}},
	'Y': {{0, 0, 0, 3, 4, 3, 4, 0}, {2, 3, 2, 6}},
	'Z': {{0, 0, 4, 0, 0, 6, 4, 6}},
	'%': {{0, 0, 1.75, 0, 1.75, 2, 0, 2, 0, 0}, {4.6, 0, 1.2, 6}, {4, 4, 5.75, 4, 5.75, 6, 4, 6, 4, 4}},
	'°': {{0, 0, 1.6, 0, 1.6, 1.8, 0, 1.8, 0, 0}},
	':': {{0, 1.6, 0, 1.6}, {0, 4.6, 0, 4.6}},
	'.': {{0, 6, 0, 6}},
	'/': {{0, 6, 2.4, 0}},
	'-': {{0, 3, 2.6, 3}},
	' ': {},
}

const (
	squareX, squareY = 0.122, 0.105 // of the size, for one unit
	squarePen        = 0.108
	squareGap        = 0.1
)

func squareStrokes(r rune) ([][]float64, bool) {
	s, ok := squareGlyphs[unicode.ToUpper(r)]
	return s, ok
}

func (f squareFace) width(r rune) float64 {
	s, ok := squareStrokes(r)
	if !ok || r == ' ' {
		return 0.3 * f.size
	}
	w := 0.0
	for _, line := range s {
		for i := 0; i < len(line); i += 2 {
			w = max(w, line[i])
		}
	}
	return (w*squareX + squarePen + squareGap) * f.size
}

func (f squareFace) GlyphAdvance(r rune) (fixed.Int26_6, bool) {
	return fixed.Int26_6(math.Round(f.width(r) * 64)), true
}

func (f squareFace) Glyph(dot fixed.Point26_6, r rune) (image.Rectangle, image.Image, image.Point, fixed.Int26_6, bool) {
	advance, _ := f.GlyphAdvance(r)
	strokes, _ := squareStrokes(r)
	half := squarePen / 2 * f.size
	ox, oy := float64(dot.X)/64+half+squareGap/2*f.size, float64(dot.Y)/64-half-6*squareY*f.size
	at := image.Rect(dot.X.Floor(), int(math.Floor(oy-half))-1, (dot.X + advance).Ceil(), int(math.Ceil(float64(dot.Y)/64+0.1*f.size))+1)
	m := image.NewAlpha(at)
	if len(strokes) == 0 {
		return at, m, at.Min, advance, true
	}
	for y := at.Min.Y; y < at.Max.Y; y++ {
		for x := at.Min.X; x < at.Max.X; x++ {
			d := 1e9
			for _, line := range strokes {
				for i := 0; i+3 < len(line); i += 2 {
					x0, y0 := ox+line[i]*squareX*f.size, oy+line[i+1]*squareY*f.size
					x1, y1 := ox+line[i+2]*squareX*f.size, oy+line[i+3]*squareY*f.size
					px, py := float64(x)+0.5-x0, float64(y)+0.5-y0
					dx, dy := x1-x0, y1-y0
					if dx == 0 || dy == 0 { // straight strokes have square ends
						d = min(d, max(math.Abs(px-dx/2)-math.Abs(dx)/2, math.Abs(py-dy/2)-math.Abs(dy)/2)-half)
						continue
					}
					t := min(max((px*dx+py*dy)/(dx*dx+dy*dy), 0), 1)
					d = min(d, math.Hypot(px-t*dx, py-t*dy)-half)
				}
			}
			m.Pix[m.PixOffset(x, y)] = uint8(255 * min(max(0.5-d, 0), 1))
		}
	}
	return at, m, at.Min, advance, true
}

func (f squareFace) GlyphBounds(r rune) (fixed.Rectangle26_6, fixed.Int26_6, bool) {
	advance, _ := f.GlyphAdvance(r)
	return fixed.Rectangle26_6{Min: fixed.Point26_6{Y: -fixed.I(int(f.size))}, Max: fixed.Point26_6{X: advance}}, advance, true
}

func (f squareFace) Kern(_, _ rune) fixed.Int26_6 { return 0 }
func (f squareFace) Close() error                 { return nil }

func (f squareFace) Metrics() font.Metrics {
	return font.Metrics{Height: fixed.I(int(f.size)), Ascent: fixed.I(int(f.size * 0.75)), CapHeight: fixed.I(int(f.size * 0.74))}
}
