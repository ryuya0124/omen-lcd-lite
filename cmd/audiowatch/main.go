// Command audiowatch records what the PC was doing when audio output stalled.
// It reads the state file of LineInputLowLatency and needs no elevation.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"runtime"
	"sort"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

type audio struct {
	Late   int     `json:"lateOutput"`
	Resync int     `json:"resyncs"`
	Queue  float64 `json:"queueMs"`
}

type cpuTimes struct {
	idle, kernel, user, dpc, isr int64
	interrupts                   uint32
	_                            uint32
}

type sample struct {
	at    time.Time
	cpus  []cpuTimes
	procs map[uint32]proc
}

type proc struct {
	name    string
	cpu     int64
	written int64
	faults  uint32
}

func query(class int32, buf []byte) []byte {
	var n uint32
	if windows.NtQuerySystemInformation(class, unsafe.Pointer(&buf[0]), uint32(len(buf)), &n) != nil {
		return nil
	}
	return buf[:n]
}

func take(buf []byte) sample {
	s := sample{at: time.Now(), procs: map[uint32]proc{}}
	// The length must be a multiple of the entry size.
	if b := query(windows.SystemProcessorPerformanceInformation, buf[:runtime.NumCPU()*int(unsafe.Sizeof(cpuTimes{}))]); len(b) > 0 {
		s.cpus = append(s.cpus, unsafe.Slice((*cpuTimes)(unsafe.Pointer(&b[0])), len(b)/int(unsafe.Sizeof(cpuTimes{})))...)
	}
	b := query(windows.SystemProcessInformation, buf)
	for off := 0; b != nil; {
		p := (*windows.SYSTEM_PROCESS_INFORMATION)(unsafe.Pointer(&b[off]))
		s.procs[uint32(p.UniqueProcessID)] = proc{p.ImageName.String(), p.UserTime + p.KernelTime, p.WriteTransferCount, p.HardFaultCount}
		if p.NextEntryOffset == 0 {
			break
		}
		off += int(p.NextEntryOffset)
	}
	return s
}

func describe(a, b sample) string {
	span := float64(b.at.Sub(a.at)) / 100 // 100 ns units
	var out strings.Builder
	for i := range min(len(a.cpus), len(b.cpus)) {
		x, y := a.cpus[i], b.cpus[i]
		busy, dpc, isr := 100-100*float64(y.idle-x.idle)/span, 100*float64(y.dpc-x.dpc)/span, 100*float64(y.isr-x.isr)/span
		if busy > 70 || dpc+isr > 5 {
			fmt.Fprintf(&out, " cpu%d=%.0f%%(dpc %.0f isr %.0f)", i, busy, dpc, isr)
		}
	}
	type row struct {
		name     string
		cpu, mbs float64
		faults   int64
	}
	sum := map[string]*row{}
	for id, p := range b.procs {
		old := a.procs[id] // zero for new processes
		r := sum[p.name]
		if r == nil {
			r = &row{name: p.name}
			sum[p.name] = r
		}
		r.cpu += 100 * float64(p.cpu-old.cpu) / span
		if _, known := a.procs[id]; known {
			r.mbs += float64(p.written-old.written) / 1e6 / (span / 1e7)
			r.faults += int64(p.faults - old.faults)
		} else if id != 0 {
			r.name = p.name + "(new)"
		}
	}
	rows := make([]*row, 0, len(sum))
	for name, r := range sum {
		if name != "" { // the idle process has no name
			rows = append(rows, r)
		}
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].cpu > rows[j].cpu })
	out.WriteString(" |")
	for _, r := range rows[:min(8, len(rows))] {
		fmt.Fprintf(&out, " %s=%.0f%%", r.name, r.cpu)
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].mbs > rows[j].mbs })
	out.WriteString(" | write")
	for _, r := range rows[:min(4, len(rows))] {
		fmt.Fprintf(&out, " %s=%.1fMB/s", r.name, r.mbs)
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].faults > rows[j].faults })
	out.WriteString(" | hard faults")
	for _, r := range rows[:min(4, len(rows))] {
		fmt.Fprintf(&out, " %s=%d", r.name, r.faults)
	}
	return out.String()
}

func main() {
	state := flag.String("state", os.ExpandEnv(`${LOCALAPPDATA}\LineInputLowLatency\state.json`), "state file")
	out := flag.String("out", "audiowatch.log", "log, written only on events")
	jump := flag.Float64("jump", 12, "queue growth in ms that counts as a stall")
	limit := flag.Duration("time", time.Hour, "how long to watch")
	flag.Parse()
	log := func(s string) {
		if f, err := os.OpenFile(*out, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
			fmt.Fprintf(f, "%s %s\n", time.Now().Format("15:04:05.0"), s)
			f.Close()
		}
	}
	_ = windows.SetPriorityClass(windows.CurrentProcess(), windows.BELOW_NORMAL_PRIORITY_CLASS)
	buf := make([]byte, 8<<20)
	prev := take(buf)
	var last audio
	known, events := false, 0
	log("START")
	for begin, i := time.Now(), 1; time.Since(begin) < *limit; i++ {
		time.Sleep(250 * time.Millisecond)
		b, err := os.ReadFile(*state)
		var a audio
		if err != nil || json.Unmarshal(b, &a) != nil {
			continue
		}
		stalled := known && (a.Queue-last.Queue > *jump || a.Late > last.Late || a.Resync > last.Resync)
		if stalled {
			now := take(buf)
			events++
			log(fmt.Sprintf("STALL queue %.0f->%.0f late+%d resync+%d over %.1fs:%s", last.Queue, a.Queue, a.Late-last.Late, a.Resync-last.Resync, now.at.Sub(prev.at).Seconds(), describe(prev, now)))
			prev = now
		} else if i%2 == 0 {
			now := take(buf)
			if i%480 == 0 {
				log("BASE" + describe(prev, now))
			}
			prev = now
		}
		last, known = a, true
	}
	log(fmt.Sprintf("END events=%d", events))
}
