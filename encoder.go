package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/jpeg"
	"math"
	"math/bits"
)

// encoder writes baseline JPEG pictures of the LCD size with 4:2:0 colors. It
// is much faster than image/jpeg for a series of similar pictures: a tile of
// 16x16 pixels that did not change keeps its coefficients, and tiles outside
// the round screen are left out. The headers and tables come from image/jpeg.
type encoder struct {
	head   []byte
	quant  [2][64]uint32 // reciprocals by zigzag position
	half   [2][64]uint32
	dc, ac [2][256]huffman
	before []byte // the pixels of the previous picture
	under  []byte // the backdrop, or nothing
	lifted []byte // tiles together with the backdrop
	tiles  [tilesPerRow * tilesPerRow]tile
	ready  bool

	changed int // tiles that were computed for the last picture
}

const (
	tileSize    = 16
	tilesPerRow = lcdSize / tileSize
	visible     = lcdSize/2 + 6 // radius of the round screen with a margin
)

type huffman struct {
	code uint32
	n    uint32
}

// tile holds four brightness blocks and two color blocks.
type tile struct {
	hidden bool
	blocks [6]block
}

// block keeps the coded AC coefficients. Only the DC part of the stream depends
// on the neighbors.
type block struct {
	dc   int32
	ac   []uint64
	last uint64 // the lowest n bits follow ac
	n    uint32
}

func newEncoder(quality int) (*encoder, error) {
	var b bytes.Buffer
	if err := jpeg.Encode(&b, image.NewRGBA(image.Rect(0, 0, lcdSize, lcdSize)), &jpeg.Options{Quality: quality}); err != nil {
		return nil, err
	}
	e := &encoder{before: make([]byte, 4*lcdSize*lcdSize)}
	if err := e.readTables(b.Bytes()); err != nil {
		return nil, err
	}
	for i := range e.tiles {
		near := func(at int) float64 { // distance of the nearest edge from the middle
			return max(float64(at*tileSize-lcdSize/2), float64(lcdSize/2-(at+1)*tileSize), 0)
		}
		e.tiles[i].hidden = math.Hypot(near(i%tilesPerRow), near(i/tilesPerRow)) > visible
	}
	return e, nil
}

func (e *encoder) readTables(b []byte) error {
	for at := 2; at+4 <= len(b); {
		n := int(binary.BigEndian.Uint16(b[at+2:]))
		body := b[at+4 : at+2+n]
		switch b[at+1] {
		case 0xDB:
			for ; len(body) >= 65; body = body[65:] {
				for k, q := range body[1:65] {
					d := 8 * uint32(q) // the transform scales by 8
					e.quant[body[0]&1][k] = uint32((1<<32 + uint64(d) - 1) / uint64(d))
					e.half[body[0]&1][k] = d / 2
				}
			}
		case 0xC4:
			for len(body) >= 17 {
				table := &e.dc[body[0]&1]
				if body[0]&0x10 != 0 {
					table = &e.ac[body[0]&1]
				}
				code, next := uint32(0), 17
				for i := range uint32(16) {
					for range body[1+i] {
						table[body[next]] = huffman{code, i + 1}
						code++
						next++
					}
					code <<= 1
				}
				body = body[next:]
			}
		case 0xDA:
			e.head = bytes.Clone(b[:at+2+n])
			return nil
		}
		at += 2 + n
	}
	return fmt.Errorf("unexpected JPEG header")
}

// encode appends the picture to out.
func (e *encoder) encode(out []byte, img *image.RGBA) []byte {
	w := bitWriter{out: append(out, e.head...)}
	var previous [3]int32
	e.changed = 0
	for i := range e.tiles {
		t := &e.tiles[i]
		if !t.hidden {
			at := i/tilesPerRow*tileSize*img.Stride + i%tilesPerRow*tileSize*4
			if e.differs(img.Pix, at) || !e.ready {
				e.changed++
				pix := img.Pix[at:]
				if e.under != nil {
					lift(e.lifted[at:], pix, e.under[at:])
					pix = e.lifted[at:]
				}
				e.compute(t, pix)
			}
		}
		for k := range t.blocks {
			b := &t.blocks[k]
			color, table := max(k-3, 0), min(k/4, 1)
			d := int32(0)
			if !t.hidden {
				d = b.dc - previous[color]
				previous[color] = b.dc
			}
			size, low := magnitude(d)
			h := e.dc[table][size]
			w.put(uint64(h.code)<<size|low, h.n+size)
			if t.hidden {
				h = e.ac[table][0]
				w.put(uint64(h.code), h.n)
				continue
			}
			for _, v := range b.ac {
				w.put(v, 64)
			}
			w.put(b.last, b.n)
		}
	}
	e.ready = true
	w.put(0x7F, 7) // fills the last byte with ones
	for n := w.n &^ 7; n > 0; n -= 8 {
		w.byte(byte(w.bits >> (w.n - 8)))
		w.n -= 8
	}
	return append(w.out, 0xFF, 0xD9)
}

// differs compares a tile with the previous picture and remembers it.
func (e *encoder) differs(pix []byte, at int) bool {
	const row = 4 * tileSize
	for y := range tileSize {
		o := at + y*4*lcdSize
		if *(*[row]byte)(pix[o:]) != *(*[row]byte)(e.before[o:]) {
			for ; y < tileSize; y++ {
				o := at + y*4*lcdSize
				copy(e.before[o:o+row], pix[o:o+row])
			}
			return true
		}
	}
	return false
}

func (e *encoder) compute(t *tile, pix []byte) {
	const stride = 4 * lcdSize
	first := (*[4 * tileSize]byte)(pix)
	flat := bytes.Equal(first[4:], first[:len(first)-4])
	for y := 1; flat && y < tileSize; y++ {
		flat = *(*[4 * tileSize]byte)(pix[y*stride:]) == *first
	}
	if flat {
		r, g, b := int32(pix[0]), int32(pix[1]), int32(pix[2])
		for k, v := range [6]int32{0: luma(r, g, b), 4: blueness(4*r, 4*g, 4*b), 5: redness(4*r, 4*g, 4*b)} {
			if k > 0 && k < 4 {
				v = luma(r, g, b)
			}
			table := min(k/4, 1)
			eob := e.ac[table][0]
			t.blocks[k] = block{dc: e.divide(table, 0, 64*v), ac: t.blocks[k].ac[:0], last: uint64(eob.code), n: eob.n}
		}
		return
	}
	var samples [6][64]int32
	for y := 0; y < tileSize; y += 2 {
		upper, lower := (*[4 * tileSize]byte)(pix[y*stride:]), (*[4 * tileSize]byte)(pix[(y+1)*stride:])
		for x := 0; x < tileSize; x += 2 {
			light := &samples[y>>3*2+x>>3]
			o := y&7*8 + x&7
			r0, g0, b0 := int32(upper[4*x]), int32(upper[4*x+1]), int32(upper[4*x+2])
			r1, g1, b1 := int32(upper[4*x+4]), int32(upper[4*x+5]), int32(upper[4*x+6])
			r2, g2, b2 := int32(lower[4*x]), int32(lower[4*x+1]), int32(lower[4*x+2])
			r3, g3, b3 := int32(lower[4*x+4]), int32(lower[4*x+5]), int32(lower[4*x+6])
			light[o&63] = luma(r0, g0, b0)
			light[(o+1)&63] = luma(r1, g1, b1)
			light[(o+8)&63] = luma(r2, g2, b2)
			light[(o+9)&63] = luma(r3, g3, b3)
			r, g, b := r0+r1+r2+r3, g0+g1+g2+g3, b0+b1+b2+b3
			c := y>>1*8 + x>>1
			samples[4][c&63] = blueness(r, g, b)
			samples[5][c&63] = redness(r, g, b)
		}
	}
	for k := range samples {
		transform(&samples[k])
		e.code(&t.blocks[k], min(k/4, 1), &samples[k])
	}
}

// Brightness and colors around zero. The colors take the sum of four pixels.
func luma(r, g, b int32) int32     { return (19595*r+38470*g+7471*b+1<<15)>>16 - 128 }
func blueness(r, g, b int32) int32 { return (-11059*r - 21709*g + 32768*b + 1<<17) >> 18 }
func redness(r, g, b int32) int32  { return (32768*r - 27439*g - 5329*b + 1<<17) >> 18 }

func (e *encoder) divide(table, k int, v int32) int32 {
	sign := v >> 31
	a := uint32((v ^ sign) - sign)
	q := int32(uint64(a+e.half[table][k]) * uint64(e.quant[table][k]) >> 32)
	return (q ^ sign) - sign
}

var zigzag = [64]uint8{
	0, 1, 8, 16, 9, 2, 3, 10, 17, 24, 32, 25, 18, 11, 4, 5, 12, 19, 26, 33, 40, 48, 41, 34, 27, 20, 13, 6, 7, 14, 21, 28,
	35, 42, 49, 56, 57, 50, 43, 36, 29, 22, 15, 23, 30, 37, 44, 51, 58, 59, 52, 45, 38, 31, 39, 46, 53, 60, 61, 54, 47, 55, 62, 63,
}

// magnitude returns the JPEG size class and the bits of a number.
func magnitude(v int32) (uint32, uint64) {
	sign := v >> 31
	n := uint32(bits.Len32(uint32((v ^ sign) - sign)))
	return n, uint64(uint32(v+sign)) & (1<<n - 1)
}

// code divides the coefficients and packs all but the first.
func (e *encoder) code(b *block, table int, s *[64]int32) {
	b.dc = e.divide(table, 0, s[0])
	quant, half, codes := &e.quant[table], &e.half[table], &e.ac[table]
	w := bitPacker{words: b.ac[:0]}
	run := uint32(0)
	for k := 1; k < 64; k++ {
		v := s[zigzag[k]&63]
		sign := v >> 31
		q := int32(uint64(uint32((v^sign)-sign)+half[k]) * uint64(quant[k]) >> 32)
		if q == 0 {
			run++
			continue
		}
		for ; run >= 16; run -= 16 {
			w.put(uint64(codes[0xF0].code), codes[0xF0].n)
		}
		size, low := magnitude((q ^ sign) - sign)
		h := codes[(run<<4|size)&255]
		w.put(uint64(h.code)<<size|low, h.n+size)
		run = 0
	}
	if run > 0 {
		w.put(uint64(codes[0].code), codes[0].n)
	}
	b.ac, b.last, b.n = w.words, w.bits, w.n
}

// bitPacker collects bits in words. Bits above n are garbage.
type bitPacker struct {
	words []uint64
	bits  uint64
	n     uint32
}

func (w *bitPacker) put(v uint64, n uint32) {
	free := 64 - w.n
	if n < free {
		w.bits, w.n = w.bits<<n|v, w.n+n
		return
	}
	w.words = append(w.words, w.bits<<free|v>>(n-free))
	w.bits, w.n = v, n-free
}

// bitWriter writes the stream, in which a zero follows every 0xFF.
type bitWriter struct {
	out  []byte
	bits uint64
	n    uint32
}

func (w *bitWriter) put(v uint64, n uint32) {
	v &= 1<<n - 1 // a shift by 64 gives 0, and all bits stay
	free := 64 - w.n
	if n < free {
		w.bits, w.n = w.bits<<n|v, w.n+n
		return
	}
	word := w.bits<<free | v>>(n-free)
	w.bits, w.n = v, n-free
	if (^word-0x0101010101010101)&word&0x8080808080808080 == 0 {
		w.out = binary.BigEndian.AppendUint64(w.out, word)
		return
	}
	for shift := 56; shift >= 0; shift -= 8 {
		w.byte(byte(word >> shift))
	}
}

func (w *bitWriter) byte(b byte) {
	if w.out = append(w.out, b); b == 0xFF {
		w.out = append(w.out, 0)
	}
}

// transform is the discrete cosine transform of Loeffler, Ligtenberg and
// Moschytz in whole numbers. The results are 8 times too large.
func transform(s *[64]int32) {
	const (
		fix0298 = 2446
		fix0390 = 3196
		fix0541 = 4433
		fix0765 = 6270
		fix0899 = 7373
		fix1175 = 9633
		fix1501 = 12299
		fix1847 = 15137
		fix1961 = 16069
		fix2053 = 16819
		fix2562 = 20995
		fix3072 = 25172
	)
	pass := func(p *[64]int32, o, d int, up, down uint) {
		at := func(k int) int32 { return p[(o+k*d)&63] }
		a0, a7 := at(0)+at(7), at(0)-at(7)
		a1, a6 := at(1)+at(6), at(1)-at(6)
		a2, a5 := at(2)+at(5), at(2)-at(5)
		a3, a4 := at(3)+at(4), at(3)-at(4)
		b0, b3 := a0+a3, a0-a3
		b1, b2 := a1+a2, a1-a2
		round := int32(1) << down >> 1
		even := func(v int32) int32 {
			if up > 0 {
				return v << up
			}
			return (v + 2) >> 2
		}
		p[o&63], p[(o+4*d)&63] = even(b0+b1), even(b0-b1)
		z := (b2+b3)*fix0541 + round
		p[(o+2*d)&63], p[(o+6*d)&63] = (z+b3*fix0765)>>down, (z-b2*fix1847)>>down

		z1, z2, z3, z4 := a4+a7, a5+a6, a4+a6, a5+a7
		z5 := (z3+z4)*fix1175 + round
		z1, z2 = -z1*fix0899, -z2*fix2562
		z3, z4 = z5-z3*fix1961, z5-z4*fix0390
		p[(o+7*d)&63] = (a4*fix0298 + z1 + z3) >> down
		p[(o+5*d)&63] = (a5*fix2053 + z2 + z4) >> down
		p[(o+3*d)&63] = (a6*fix3072 + z2 + z3) >> down
		p[(o+d)&63] = (a7*fix1501 + z1 + z4) >> down
	}
	for i := range 8 {
		pass(s, 8*i, 1, 2, 11)
	}
	for i := range 8 {
		pass(s, i, 8, 0, 15)
	}
}
