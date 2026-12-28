package main

import (
	"fmt"
	"math"
	"time"
)

// easing is the time constant of moving gauges.
const easing = 180 * time.Millisecond

// spinTurns is where the turns of a view start over. Templates may multiply
// them by fractions of this number without a jump.
const spinTurns = 1000

// renderer turns samples into JPEG pictures. It alternates between two output
// buffers, so one picture can be sent while the next one is encoded.
type renderer struct {
	canvas   *canvas
	template *template
	animate  bool
	variant  int    // from 0
	warning  string // something optional did not work

	shown   sensors
	smooth  facts
	spin    [2]float64
	shownAt time.Time
	last    view
	encoder *encoder
	out     [2][]byte
	next    int
}

func newRenderer(o options) (*renderer, error) {
	return newRendererWithFont(o, selectFont(o.font))
}

// 一括プレビューでは解析済みのフォントを全テンプレートで共有する。
func newRendererWithFont(o options, selection *fontSelection) (*renderer, error) {
	c, err := newCanvas(findScheme(o.colors))
	if err != nil {
		return nil, err
	}
	c.selection = selection
	e, err := newEncoder(o.quality)
	if err != nil {
		return nil, err
	}
	r := &renderer{canvas: c, encoder: e, template: findTemplate(o.template), animate: o.period() <= 200*time.Millisecond, shown: noSensors(), smooth: noFacts()}
	r.variant = min(o.variant, max(len(variants[o.template]), 1)) - 1
	if r.animate {
		// A change must end before the next reading starts another one.
		c.fade = min(o.fade, o.sensorInterval-50*time.Millisecond)
	}
	if r.template.is(photo) {
		if o.background != "" {
			if err := c.loadBackground(o.background); err != nil {
				r.warning = fmt.Sprintf(" background error: %v", err)
			}
		}
		if o.background == "" || r.warning != "" {
			c.gradientBackground()
		}
	}
	// A picture of the user keeps its own colors.
	if o.backdrop == backdropColor && !(r.template.is(photo) && o.background != "" && r.warning == "") {
		e.lifted = make([]byte, 4*lcdSize*lcdSize)
		if o.template == "omen-scale" || o.template == "omen-scale-fan" {
			e.under = ownBackdrop(scalePalettes[r.variant][0])
		} else {
			e.under = newBackdrop(findScheme(o.colors))
		}
	}
	return r, nil
}

// ease moves the gauges towards the target and stops there exactly, so a
// settled display produces no further pictures.
func (r *renderer) ease(target *reading, now time.Time) {
	k := 1.0
	if r.animate && !r.shownAt.IsZero() {
		s := min(now.Sub(r.shownAt).Seconds(), 0.2)
		for i, load := range [2]float64{r.shown.cpuLoad, r.shown.gpuLoad} {
			if math.IsNaN(load) {
				load = 0
			}
			r.spin[i] = frac((r.spin[i]+s*(0.05+0.006*load))/spinTurns) * spinTurns
		}
		k = 1 - math.Exp(-float64(now.Sub(r.shownAt))/float64(easing))
	}
	step := func(from *float64, to float64) {
		if math.IsNaN(*from) || math.IsNaN(to) || math.Abs(to-*from) < 0.4 {
			*from = to
			return
		}
		*from += (to - *from) * k
	}
	step(&r.shown.cpuTemp, target.cpuTemp)
	step(&r.shown.cpuLoad, target.cpuLoad)
	step(&r.shown.gpuTemp, target.gpuTemp)
	step(&r.shown.gpuLoad, target.gpuLoad)
	for i, to := range target.facts {
		if from := r.smooth[i]; from < 0 || to < 0 || math.Abs(to-from) < max(0.4, to/100) {
			r.smooth[i] = to
		} else {
			r.smooth[i] = from + (to-from)*k
		}
	}
	r.shownAt = now
}

// frame returns nil when the picture would be the same as the previous one.
// The slice stays valid until the call after the next one.
func (r *renderer) frame(target *reading, now time.Time, force bool) ([]byte, error) {
	r.ease(target, now)
	v := r.template.view(r, target, now)
	if v == r.last && !force && !r.canvas.moving {
		return nil, nil
	}
	r.canvas.clear()
	r.canvas.clock = now
	r.template.draw(r.canvas, &v)
	b := r.encoder.encode(r.out[r.next][:0], r.canvas.img)
	r.out[r.next] = b
	r.next ^= 1
	r.last = v
	return b, nil
}
