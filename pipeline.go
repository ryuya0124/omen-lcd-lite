package main

import (
	"errors"
	"fmt"
	"math"
	"runtime"
	"time"
)

// maxInFlight lets one picture be encoded while the previous one is sent.
const maxInFlight = 2

// job travels sensor -> render -> USB. Each stage has its own OS thread, so a
// slow driver call never blocks the others.
type job struct {
	start time.Time
	force bool // send even if the picture is the same

	target    sensors
	history   *[historySize][2]uint8
	jpg       []byte
	unchanged bool
	err       error

	sensorTime, renderTime, sendTime time.Duration
}

type pipeline struct {
	sensor, render, usb, done chan *job
	release                   chan handover
	released                  chan error
}

// handover says how to leave the LCD when it is closed.
type handover int

const (
	asIs handover = iota
	screenOff
	screenOn
)

func stage(in <-chan *job, out chan<- *job, work func(*job)) {
	runtime.LockOSThread()
	defer close(out)
	for j := range in {
		if j.err == nil {
			work(j)
		}
		out <- j
	}
}

func roundTo(v float64, step int) float64 {
	return math.Round(v/float64(step)) * float64(step)
}

// sampler reads the sensors at most once per interval, whatever the frame rate.
func sampler(o options) func(*job) {
	var s *sensorReader
	var last sensors
	var lastAt time.Time
	history := new([historySize][2]uint8)
	return func(j *job) {
		if s == nil {
			s = newSensorReader(o, o.afterburner)
			time.Sleep(300 * time.Millisecond) // CPU load needs two readings
		}
		if lastAt.IsZero() || j.start.Sub(lastAt) >= o.sensorInterval {
			t := time.Now()
			last, lastAt = s.read(j.start), j.start
			last.cpuLoad, last.gpuLoad = roundTo(last.cpuLoad, o.loadStep), roundTo(last.gpuLoad, o.loadStep)
			h := new([historySize][2]uint8)
			copy(h[:], history[1:])
			h[historySize-1] = [2]uint8{uint8(level(last.cpuLoad, 0, 100) / 10), uint8(level(last.gpuLoad, 0, 100) / 10)}
			history = h
			j.sensorTime = time.Since(t)
		}
		j.target, j.history = last, history
	}
}

func newPipeline(o options, r *renderer) *pipeline {
	c := func() chan *job { return make(chan *job, maxInFlight) }
	p := &pipeline{sensor: c(), render: c(), usb: c(), done: c(), release: make(chan handover), released: make(chan error)}
	go stage(p.sensor, p.render, sampler(o))
	go stage(p.render, p.usb, func(j *job) {
		t := time.Now()
		j.jpg, j.err = r.frame(j.target, j.start, j.history, j.force || o.everyFrame)
		j.unchanged = j.err == nil && j.jpg == nil
		j.renderTime = time.Since(t)
	})
	go p.runUSB(o)
	return p
}

func (p *pipeline) runUSB(o options) {
	runtime.LockOSThread()
	var lcd *lcdDevice
	drop := func() { lcd.close(); lcd = nil }
	defer close(p.done)
	defer drop()
	for {
		select {
		case how := <-p.release:
			var err error
			if how != asIs {
				if lcd == nil {
					lcd, err = openLCD(o.deviceIDs())
				}
				if err == nil {
					err = lcd.setBrightness(map[handover]int{screenOff: 0, screenOn: o.brightness}[how])
				}
			}
			drop()
			p.released <- err
		case j, ok := <-p.usb:
			if !ok {
				return
			}
			if j.err == nil && !j.unchanged {
				t := time.Now()
				if lcd == nil {
					if lcd, j.err = openLCD(o.deviceIDs()); j.err != nil && !errors.Is(j.err, errNoLCD) {
						j.err = fmt.Errorf("%w: %w", errNoLCD, j.err)
					}
				}
				if j.err == nil {
					if j.err = lcd.light(o.brightness); j.err == nil {
						j.err = lcd.show(j.jpg, o.gap(len(j.jpg)))
					}
					if j.err != nil {
						drop()
					}
				}
				j.sendTime = time.Since(t)
			}
			p.done <- j
		}
	}
}

// yield closes the LCD, so that another program can own it or because nothing
// is shown. The next picture opens it again and sets the brightness.
func (p *pipeline) yield(how handover) error {
	p.release <- how
	return <-p.released
}

// stop drains the workers and closes the LCD between two pictures.
func (p *pipeline) stop() {
	close(p.sensor)
	limit := time.After(3 * time.Second)
	for {
		select {
		case _, ok := <-p.done:
			if !ok {
				return
			}
		case <-limit:
			return
		}
	}
}
