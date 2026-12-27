package main

import (
	"errors"
	"fmt"
	"runtime"
	"time"
)

// job travels sensor -> render -> USB. Each stage has its own OS thread, so a
// slow driver call never blocks the others. Only one job is in flight.
type job struct {
	start  time.Time
	force  bool // send even if the picture is the same
	footer string

	view      view
	unchanged bool
	jpg       []byte
	err       error

	sensorTime, renderTime, sendTime time.Duration
}

type pipeline struct {
	sensor, render, usb chan *job
	done                chan *job
	release, released   chan struct{}
}

func stage(in <-chan *job, out chan<- *job, work func(*job)) {
	runtime.LockOSThread()
	for j := range in {
		if j.err == nil && !j.unchanged {
			work(j)
		}
		out <- j
	}
	close(out)
}

func newPipeline(o options, r *renderer) *pipeline {
	p := &pipeline{
		sensor: make(chan *job, 1), render: make(chan *job, 1), usb: make(chan *job, 1), done: make(chan *job, 1),
		release: make(chan struct{}), released: make(chan struct{}),
	}
	go func() {
		s := newSensorReader(o.gpu, o.afterburner)
		defer s.close()
		stage(p.sensor, p.render, func(j *job) {
			t := time.Now()
			j.view = newView(s.read(j.start), o.loadStep, j.footer)
			j.sensorTime = time.Since(t)
		})
	}()
	go func() {
		var last view
		stage(p.render, p.usb, func(j *job) {
			if j.unchanged = !j.force && j.view == last; j.unchanged {
				return
			}
			t := time.Now()
			j.jpg, j.err = r.jpeg(j.view)
			j.renderTime = time.Since(t)
			last = j.view
		})
	}()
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
		case <-p.release:
			drop()
			p.released <- struct{}{}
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
					if j.err = lcd.show(j.jpg, o.packetGap); j.err != nil {
						drop()
					}
				}
				j.sendTime = time.Since(t)
			}
			p.done <- j
		}
	}
}

// yield closes the LCD so that another program can own it.
func (p *pipeline) yield() {
	p.release <- struct{}{}
	<-p.released
}
