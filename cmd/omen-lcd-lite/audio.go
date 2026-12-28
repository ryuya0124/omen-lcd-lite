package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type audioState struct {
	Uptime int `json:"uptimeSeconds"`
	Late   int `json:"lateOutput"`
	Resync int `json:"resyncs"`
}

// audioGuard asks the caller to stop when audio faults increase.
type audioGuard struct {
	file       string
	limit      int
	known      bool
	base, last audioState
}

func newAudioGuard(file string, limit int) *audioGuard {
	g := &audioGuard{file: file, limit: limit}
	g.check()
	return g
}

func (g *audioGuard) check() string {
	if g.file == "" {
		return ""
	}
	b, err := os.ReadFile(g.file)
	if err != nil {
		return "" // The file is replaced several times a second.
	}
	var s audioState
	if json.Unmarshal(b, &s) != nil {
		return ""
	}
	return g.observe(s)
}

func (g *audioGuard) observe(s audioState) string {
	if !g.known || s.Uptime < g.last.Uptime {
		g.known, g.base = true, s // first sample, or the audio engine restarted
	}
	g.last = s
	late, resync := s.Late-g.base.Late, s.Resync-g.base.Resync
	if late+resync >= g.limit {
		return fmt.Sprintf("audio faults late+%d resync+%d", late, resync)
	}
	return ""
}
