package main

import (
	"bytes"
	"image"
	"image/jpeg"
	"math"
	"testing"
	"time"
)

// distance is the root mean square difference inside the round screen.
func distance(t *testing.T, data []byte, want *image.RGBA) float64 {
	got, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	sum, n := 0.0, 0
	for y := range lcdSize {
		for x := range lcdSize {
			if math.Hypot(float64(x-240), float64(y-240)) > 239 {
				continue
			}
			r, g, b, _ := got.At(x, y).RGBA()
			p := want.Pix[y*want.Stride+x*4:]
			for k, v := range [3]uint32{r, g, b} {
				d := float64(v>>8) - float64(p[k])
				sum += d * d
				n++
			}
		}
	}
	return math.Sqrt(sum / float64(n))
}

func TestEncoder(t *testing.T) {
	// Every pattern: noise uses all code lengths, the templates the usual ones.
	noise := image.NewRGBA(image.Rect(0, 0, lcdSize, lcdSize))
	for i := range noise.Pix {
		noise.Pix[i] = uint8(256 * rnd(i, 1))
	}
	pictures := map[string]*image.RGBA{"noise": noise}
	for _, id := range []string{"dual", "neon", "cat", "liquid", "image", "sakura"} {
		r := testRenderer(t, "--template", id)
		s := demoReading()
		if _, err := r.frame(&s, time.Unix(1_800_000_000, 0), true); err != nil {
			t.Fatal(err)
		}
		pictures[id] = r.canvas.img
	}
	for _, quality := range []int{30, 80, 100} {
		for id, img := range pictures {
			e, err := newEncoder(quality)
			if err != nil {
				t.Fatal(err)
			}
			mine := e.encode(nil, img)
			var b bytes.Buffer
			if err := jpeg.Encode(&b, img, &jpeg.Options{Quality: quality}); err != nil {
				t.Fatal(err)
			}
			if a, b := distance(t, mine, img), distance(t, b.Bytes(), img); a > b*1.03+0.05 {
				t.Errorf("%s at %d: distance %.3f, image/jpeg %.3f", id, quality, a, b)
			}
			if len(mine) > b.Len()*103/100 {
				t.Errorf("%s at %d: %d bytes, image/jpeg %d", id, quality, len(mine), b.Len())
			}
			if again := e.encode(nil, img); !bytes.Equal(again, mine) || e.changed != 0 {
				t.Errorf("%s at %d: the same picture differs, %d tiles", id, quality, e.changed)
			}
		}
	}
}

func TestEncoderKeepsUp(t *testing.T) {
	r := testRenderer(t, "--template", "warp")
	now, s := time.Unix(1_800_000_000, 0), demoReading()
	for i := range 40 {
		b, err := r.frame(&s, now.Add(time.Duration(i)*time.Second/60), true)
		if err != nil {
			t.Fatal(err)
		}
		fresh, _ := newEncoder(80)
		if !bytes.Equal(b, fresh.encode(nil, r.canvas.img)) {
			t.Fatalf("picture %d differs from one without memory", i)
		}
	}
}

// BenchmarkEncoder compares whole pictures: image/jpeg, this encoder without
// memory, and with memory in an animated series.
func BenchmarkEncoder(b *testing.B) {
	r := testRenderer(b, "--template", "reactor")
	s, now := demoReading(), time.Unix(1_800_000_000, 0)
	if _, err := r.frame(&s, now, true); err != nil {
		b.Fatal(err)
	}
	b.Run("standard", func(b *testing.B) {
		var buf bytes.Buffer
		for b.Loop() {
			buf.Reset()
			_ = jpeg.Encode(&buf, r.canvas.img, &jpeg.Options{Quality: 80})
		}
	})
	b.Run("whole", func(b *testing.B) {
		var out []byte
		for b.Loop() {
			r.encoder.ready = false
			out = r.encoder.encode(out[:0], r.canvas.img)
		}
	})
	b.Run("same", func(b *testing.B) {
		var out []byte
		for b.Loop() {
			out = r.encoder.encode(out[:0], r.canvas.img)
		}
	})
}
