package main

import (
	"bufio"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"math"
	"os"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

const lcdSize = 480

type faceSet struct{ name, value, load, foot font.Face }

var faces = sync.OnceValues(func() (faceSet, error) {
	var s faceSet
	for _, f := range []struct {
		dst  *font.Face
		ttf  []byte
		size float64
	}{{&s.name, gobold.TTF, 30}, {&s.value, gobold.TTF, 72}, {&s.load, goregular.TTF, 32}, {&s.foot, goregular.TTF, 28}} {
		p, err := opentype.Parse(f.ttf)
		if err != nil {
			return s, err
		}
		if *f.dst, err = opentype.NewFace(p, &opentype.FaceOptions{Size: f.size, DPI: 72, Hinting: font.HintingFull}); err != nil {
			return s, err
		}
	}
	return s, nil
})

func format(v float64, unit string) string {
	if math.IsNaN(v) {
		return "--"
	}
	return fmt.Sprintf("%.0f%s", v, unit)
}

func text(dst draw.Image, f font.Face, c color.Color, center, baseline int, s string) {
	d := font.Drawer{Dst: dst, Src: image.NewUniform(c), Face: f}
	d.Dot = fixed.Point26_6{X: fixed.I(center) - d.MeasureString(s)/2, Y: fixed.I(baseline)}
	d.DrawString(s)
}

func render(s sensors, foot string) (image.Image, error) {
	f, err := faces()
	if err != nil {
		return nil, err
	}
	img := image.NewRGBA(image.Rect(0, 0, lcdSize, lcdSize))
	draw.Draw(img, img.Bounds(), image.Black, image.Point{}, draw.Src)
	half := func(x int, name string, temp, load float64, c color.RGBA) {
		text(img, f.name, c, x, 150, name)
		text(img, f.value, color.White, x, 232, format(temp, "°"))
		text(img, f.load, color.Gray{0xd0}, x, 284, format(load, "%"))
		bar := image.Rect(x-75, 302, x+75, 314)
		draw.Draw(img, bar, image.NewUniform(color.RGBA{45, 48, 56, 255}), image.Point{}, draw.Src)
		if !math.IsNaN(load) {
			bar.Max.X = bar.Min.X + int(150*min(load, 100)/100)
			draw.Draw(img, bar, image.NewUniform(c), image.Point{}, draw.Src)
		}
	}
	half(140, "CPU", s.cpuTemp, s.cpuLoad, color.RGBA{255, 90, 60, 255})
	half(340, "GPU", s.gpuTemp, s.gpuLoad, color.RGBA{70, 190, 255, 255})
	text(img, f.foot, color.Gray{0x90}, lcdSize/2, 380, foot)
	return img, nil
}

func renderFile(path string, s sensors, foot string) (err error) {
	img, err := render(s, foot)
	if err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		if e := f.Close(); err == nil {
			err = e
		}
	}()
	w := bufio.NewWriter(f)
	if err = jpeg.Encode(w, img, &jpeg.Options{Quality: 90}); err != nil {
		return err
	}
	return w.Flush()
}
