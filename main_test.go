package main

import (
	"encoding/binary"
	"image/jpeg"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRenderFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "frame.jpg")
	for _, s := range []sensors{{57, 30, 41, 100}, noSensors()} {
		if err := renderFile(p, s, "12:34:56"); err != nil {
			t.Fatal(err)
		}
		f, err := os.Open(p)
		if err != nil {
			t.Fatal(err)
		}
		c, err := jpeg.DecodeConfig(f)
		f.Close()
		if err != nil || c.Width != lcdSize || c.Height != lcdSize {
			t.Fatalf("config=%+v err=%v", c, err)
		}
	}
}

func sharedMemory(now time.Time, entries map[string]float32) []byte {
	const size = 1324
	b := make([]byte, 32+size*len(entries))
	le := binary.LittleEndian
	le.PutUint32(b, 0x4D41484D)
	le.PutUint32(b[8:], 32)
	le.PutUint32(b[12:], uint32(len(entries)))
	le.PutUint32(b[16:], size)
	le.PutUint32(b[20:], uint32(now.Unix()))
	at := 32
	for k, v := range entries {
		copy(b[at:], k)
		le.PutUint32(b[at+1300:], math.Float32bits(v))
		at += size
	}
	return b
}

func TestParseSensors(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	b := sharedMemory(now, map[string]float32{"CPU temperature": 57, "CPU usage": 30, "GPU1 temperature": 40, "GPU2 temperature": 41, "GPU2 usage": math.MaxFloat32})
	s := parseSensors(b, "GPU2", now)
	if s.cpuTemp != 57 || s.cpuLoad != 30 || s.gpuTemp != 41 || !math.IsNaN(s.gpuLoad) {
		t.Fatalf("unexpected %+v", s)
	}
	for name, got := range map[string]sensors{
		"stale":     parseSensors(b, "GPU2", now.Add(time.Minute)),
		"truncated": parseSensors(b[:100], "GPU2", now),
		"empty":     parseSensors(nil, "GPU2", now),
	} {
		if !math.IsNaN(got.cpuTemp) {
			t.Errorf("%s: %+v", name, got)
		}
	}
}

func TestAudioGuard(t *testing.T) {
	g := &audioGuard{limit: 2}
	steps := []struct {
		s    audioState
		stop bool
	}{
		{audioState{100, 63, 63}, false},
		{audioState{105, 64, 63}, false},
		{audioState{3, 0, 0}, false}, // restarted: new baseline
		{audioState{8, 1, 1}, true},
	}
	for i, x := range steps {
		if got := g.observe(x.s) != ""; got != x.stop {
			t.Errorf("step %d stop=%v", i, got)
		}
	}
}

func TestHelperMoved(t *testing.T) {
	a := map[uint32]time.Duration{1: time.Second}
	if helperMoved(a, map[uint32]time.Duration{1: time.Second}) || helperMoved(a, nil) {
		t.Error("suspended or missing helper reported as active")
	}
	if !helperMoved(a, map[uint32]time.Duration{1: 2 * time.Second}) || !helperMoved(a, map[uint32]time.Duration{2: 0}) {
		t.Error("running or new helper not reported")
	}
}
