package main

import "math"

// The LCD cannot show black: its light shines through, and black areas look
// like a gray disc in a dark case. The backdrop therefore fills dark areas with
// a deep color, which looks intended. Bright parts keep their colors.

const (
	backdropColor = "color"
	backdropBlack = "black"
)

// newBackdrop is warm on the side of the CPU and cool on the side of the GPU.
func newBackdrop(s *scheme) []byte {
	pix := make([]byte, 4*lcdSize*lcdSize)
	deep := func(col rgba, most float64) (out [3]float64) { // the same hue, but dark and strong
		low := float64(min(col.R, col.G, col.B)) * 0.9
		k := most / max(float64(max(col.R, col.G, col.B))-low, 1)
		return [3]float64{(float64(col.R) - low) * k, (float64(col.G) - low) * k, (float64(col.B) - low) * k}
	}
	warm, cool := deep(s.cpu, 58), deep(s.gpu, 72)
	base := [3]float64{9, 10, 38}
	for y := range lcdSize {
		for x := range lcdSize {
			t := max(0, 1-math.Hypot(float64(x-20), float64(y-150))/330)
			u := max(0, 1-math.Hypot(float64(x-430), float64(y-220))/430)
			o := 4 * (y*lcdSize + x)
			for k := range 3 {
				pix[o+k] = uint8(min(base[k]+t*warm[k]+u*cool[k], 110))
			}
			pix[o+3] = 255
		}
	}
	return pix
}

// ownBackdrop has one hue, for templates whose colors do not come from the
// scheme. It is darker in the middle, so the picture still reads as black.
func ownBackdrop(col rgba) []byte {
	pix := make([]byte, 4*lcdSize*lcdSize)
	low := float64(min(col.R, col.G, col.B)) * 0.85
	k := 1 / max(float64(max(col.R, col.G, col.B))-low, 1)
	for y := range lcdSize {
		for x := range lcdSize {
			d := min(math.Hypot(float64(x)-239.5, float64(y)-239.5)/240, 1)
			most := 20 + 20*d*d
			o := 4 * (y*lcdSize + x)
			pix[o] = uint8((float64(col.R) - low) * k * most)
			pix[o+1] = uint8((float64(col.G) - low) * k * most)
			pix[o+2] = uint8((float64(col.B) - low) * k * most)
			pix[o+3] = 255
		}
	}
	return pix
}

// lift adds the backdrop to the dark parts of a tile.
func lift(out, pix, under []byte) {
	for y := range tileSize {
		o := 4 * lcdSize * y
		d, p, b := (*[4 * tileSize]byte)(out[o:]), (*[4 * tileSize]byte)(pix[o:]), (*[4 * tileSize]byte)(under[o:])
		for i := 0; i < 4*tileSize; i += 4 {
			// nothing is added from half brightness on
			room := 512 * (128 - min(uint32(max(p[i], p[i+1], p[i+2])), 128))
			d[i] = p[i] + uint8(uint32(b[i])*room>>16)
			d[i+1] = p[i+1] + uint8(uint32(b[i+1])*room>>16)
			d[i+2] = p[i+2] + uint8(uint32(b[i+2])*room>>16)
			d[i+3] = 255
		}
	}
}
