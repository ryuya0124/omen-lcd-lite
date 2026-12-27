package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"math"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

const lcdSize = 480

var (
	cpuColor = color.RGBA{255, 90, 60, 255}
	gpuColor = color.RGBA{70, 190, 255, 255}
	barColor = color.RGBA{45, 48, 56, 255}
)

// view is what the screen shows. Equal views need no new image.
type view struct{ cpuTemp, cpuLoad, gpuTemp, gpuLoad, foot string }

func newView(s sensors, loadStep int, foot string) view {
	step := func(v float64) float64 { return math.Round(v/float64(loadStep)) * float64(loadStep) }
	return view{format(s.cpuTemp, "°"), format(step(s.cpuLoad), "%"), format(s.gpuTemp, "°"), format(step(s.gpuLoad), "%"), foot}
}

func format(v float64, unit string) string {
	if math.IsNaN(v) {
		return "--"
	}
	return fmt.Sprintf("%.0f%s", v, unit)
}

// renderer reuses its image, fonts and output buffer.
type renderer struct {
	quality                 int
	name, value, load, foot font.Face
	background, img         *image.RGBA
	out                     bytes.Buffer
}

func newRenderer(quality int) (*renderer, error) {
	r := &renderer{quality: quality}
	bold, err := opentype.Parse(gobold.TTF)
	if err != nil {
		return nil, err
	}
	regular, err := opentype.Parse(goregular.TTF)
	if err != nil {
		return nil, err
	}
	for _, f := range []struct {
		dst  *font.Face
		font *opentype.Font
		size float64
	}{{&r.name, bold, 30}, {&r.value, bold, 72}, {&r.load, regular, 32}, {&r.foot, regular, 28}} {
		if *f.dst, err = opentype.NewFace(f.font, &opentype.FaceOptions{Size: f.size, DPI: 72, Hinting: font.HintingFull}); err != nil {
			return nil, err
		}
	}
	bounds := image.Rect(0, 0, lcdSize, lcdSize)
	r.background, r.img = image.NewRGBA(bounds), image.NewRGBA(bounds)
	draw.Draw(r.background, bounds, image.Black, image.Point{}, draw.Src)
	text(r.background, r.name, cpuColor, 140, 150, "CPU")
	text(r.background, r.name, gpuColor, 340, 150, "GPU")
	return r, nil
}

func text(dst draw.Image, f font.Face, c color.Color, center, baseline int, s string) {
	d := font.Drawer{Dst: dst, Src: image.NewUniform(c), Face: f}
	d.Dot = fixed.Point26_6{X: fixed.I(center) - d.MeasureString(s)/2, Y: fixed.I(baseline)}
	d.DrawString(s)
}

// jpeg returns the encoded view. The slice is valid until the next call.
func (r *renderer) jpeg(v view) ([]byte, error) {
	copy(r.img.Pix, r.background.Pix)
	half := func(x int, temp, load string, c color.RGBA) {
		text(r.img, r.value, color.White, x, 232, temp)
		text(r.img, r.load, color.Gray{0xd0}, x, 284, load)
		bar := image.Rect(x-75, 302, x+75, 314)
		draw.Draw(r.img, bar, image.NewUniform(barColor), image.Point{}, draw.Src)
		var pct int
		if _, err := fmt.Sscanf(load, "%d%%", &pct); err == nil {
			bar.Max.X = bar.Min.X + 150*min(pct, 100)/100
			draw.Draw(r.img, bar, image.NewUniform(c), image.Point{}, draw.Src)
		}
	}
	half(140, v.cpuTemp, v.cpuLoad, cpuColor)
	half(340, v.gpuTemp, v.gpuLoad, gpuColor)
	text(r.img, r.foot, color.Gray{0x90}, lcdSize/2, 380, v.foot)
	r.out.Reset()
	err := jpeg.Encode(&r.out, r.img, &jpeg.Options{Quality: r.quality})
	return r.out.Bytes(), err
}
