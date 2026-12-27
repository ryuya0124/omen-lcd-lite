package main

import (
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"fmt"
	"image/jpeg"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

func TestPackets(t *testing.T) {
	for _, n := range []int{1, payloadSize - 1, payloadSize, payloadSize + 1, 17948} {
		src := make([]byte, n)
		for i := range src {
			src[i] = byte(i*7 + 1)
		}
		var got []byte
		for i := range packetCount(n) {
			var b [reportSize]byte
			fillPacket(&b, src, i)
			if b[0] != 2 || b[1] != 0x6e || int(binary.BigEndian.Uint32(b[2:])) != n || int(b[6])<<16|int(b[7])<<8|int(b[8]) != i {
				t.Fatalf("n=%d packet %d header % x", n, i, b[:headerSize])
			}
			got = append(got, b[headerSize:headerSize+int(binary.BigEndian.Uint16(b[9:]))]...)
		}
		if !bytes.Equal(got, src) {
			t.Fatalf("n=%d payload differs", n)
		}
	}
}

func testRenderer(t testing.TB, args ...string) *renderer {
	o, err := parseOptions("run", append([]string{"--config", os.DevNull}, args...))
	if err != nil {
		t.Fatal(err)
	}
	r, err := newRenderer(o)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestTemplates(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	for i := range len(templates) + 80 { // the rest are the other colors
		tpl, variant := templates[i%len(templates)], "1"
		if i >= len(templates) {
			more := slices.DeleteFunc(slices.Clone(templates), func(t template) bool { return variants[t.ID] == nil })
			tpl, variant = more[i%len(more)], strconv.Itoa(2+i%7)
		}
		r := testRenderer(t, "--template", tpl.ID, "--fps", "0", "--variant", variant)
		full := demoReading()
		full.sensors = sensors{95, 100, 90, 100}
		full.push()
		for _, s := range []*reading{&full, {sensors: noSensors(), facts: noFacts()}} {
			b, err := r.frame(s, now, true)
			if err != nil {
				t.Fatal(err)
			}
			if c, err := jpeg.DecodeConfig(bytes.NewReader(b)); err != nil || c.Width != lcdSize || c.Height != lcdSize {
				t.Fatalf("%s: config=%+v err=%v", tpl.ID, c, err)
			}
			if b, _ = r.frame(s, now, false); b != nil {
				t.Errorf("%s: unchanged picture was encoded again", tpl.ID)
			}
		}
	}
}

func TestAnimation(t *testing.T) {
	r := testRenderer(t, "--template", "neon")
	now, s := time.Unix(1_800_000_000, 0), demoReading()
	s.sensors = noSensors() // the first moments after the start
	for i := range 30 {
		if i == 10 {
			s.sensors = sensors{50, 40, 50, 60}
		}
		if b, err := r.frame(&s, now.Add(time.Duration(i)*time.Second/30), false); b == nil || err != nil {
			t.Fatalf("picture %d: nothing new, %v", i, err)
		}
	}
	if !(r.spin[0] > 0 && r.spin[1] > r.spin[0]) {
		t.Errorf("spin %v", r.spin)
	}
	ids := map[string]bool{}
	for _, tpl := range templates {
		if ids[tpl.ID] || tpl.Category == "" || tpl.Name == "" {
			t.Errorf("bad entry %q", tpl.ID)
		}
		ids[tpl.ID] = true
	}
	for id, names := range variants {
		if !ids[id] || len(names) < 2 {
			t.Errorf("bad colors of %q", id)
		}
	}
}

func TestWithoutLCD(t *testing.T) {
	o, err := parseOptions("run", []string{"--config", os.DevNull})
	if err != nil {
		t.Fatal(err)
	}
	o.device = "ffff:ffff" // does not exist
	if a := (&app{o: o}); a.present(0) || a.helper != nil {
		t.Error("must do nothing without the LCD")
	}
	for _, id := range []string{"046d:c52b", "zz"} {
		if _, err := parseOptions("run", []string{"--config", os.DevNull, "--device", id}); err == nil {
			t.Errorf("accepted the unknown device %s", id)
		}
	}
}

func TestNumbersChangeSmoothly(t *testing.T) {
	r := testRenderer(t, "--template", "dual")
	now, s := time.Unix(1_800_000_000, 0), reading{sensors: sensors{50, 20, 40, 20}, facts: noFacts()}
	pictures := map[int]string{}
	for i := range 60 {
		if i == 20 {
			s.cpuTemp = 51 // moves no gauge
		}
		b, err := r.frame(&s, now.Add(time.Duration(i)*time.Second/30), false)
		if err != nil {
			t.Fatal(err)
		}
		if b != nil {
			pictures[i] = string(b)
		}
	}
	different := map[string]bool{}
	for i, p := range pictures {
		if i >= 20 {
			different[p] = true
		}
	}
	if len(different) < 8 || pictures[45] != "" {
		t.Errorf("%d different pictures for one digit", len(different))
	}
}

func TestFadeOption(t *testing.T) {
	count := func(args ...string) (n int) {
		r := testRenderer(t, append([]string{"--template", "dual", "--fps", "60"}, args...)...)
		now, s := time.Unix(1_800_000_000, 0), reading{sensors: sensors{50, 20, 40, 20}, facts: noFacts()}
		_, _ = r.frame(&s, now, true)
		s.cpuTemp = 51
		r.shown.cpuTemp = 51 // leaves only the number to change
		for i := range 90 {
			if b, _ := r.frame(&s, now.Add(time.Duration(i+1)*time.Second/60), false); b != nil {
				n++
			}
		}
		return n
	}
	none, normal, slow := count("--fade", "0"), count(), count("--fade", "1s")
	if none != 1 || normal < 20 || normal > 30 || slow < 50 || slow > 62 {
		t.Errorf("pictures: none %d, normal %d, slow %d", none, normal, slow)
	}
}

func TestFacts(t *testing.T) {
	o, err := parseOptions("run", []string{"--config", os.DevNull, "--template", "system"})
	if err != nil {
		t.Fatal(err)
	}
	r := sample(o, false)
	for _, f := range []fact{factRAM, factRAMUsed, factRAMTotal, factDisk, factDiskFree} {
		if r.facts[f] <= 0 {
			t.Errorf("fact %d: %v", f, r.facts[f])
		}
	}
	if r.facts[factPower] != -1 {
		t.Error("read a value that the template does not show")
	}
	o.template = "telemetry"
	r = sample(o, false)
	for _, f := range []fact{factCPUClock, factCommit, factHandles, factThreads, factUptime, factProcesses} {
		if r.facts[f] <= 0 {
			t.Errorf("fact %d: %v", f, r.facts[f])
		}
	}
	for _, f := range []fact{factSwitches, factCalls, factInterrupts, factKernel, factWrite} {
		if r.facts[f] < 0 {
			t.Errorf("fact %d is missing", f)
		}
	}
	o.template = "processes"
	// An idle computer may have no busy program at all, so this one works a little.
	done := make(chan struct{})
	go func() {
		for x := 0; ; x++ {
			select {
			case <-done:
				return
			default:
			}
		}
	}()
	r = sample(o, false)
	close(done)
	if r.top[0].name == "" || r.top[0].cpu < r.top[1].cpu {
		t.Error("no list of programs")
	}
	o.template = "cores"
	if r = sample(o, false); r.threads == 0 {
		t.Error("no cores")
	}
}

func TestEasingSettles(t *testing.T) {
	r := testRenderer(t, "--template", "dual", "--fps", "30")
	now := time.Unix(1_800_000_000, 0)
	frames := 0
	for i := range 120 {
		target := sensors{50, 20, 40, 20}
		if i >= 10 {
			target.cpuLoad = 80
		}
		b, err := r.frame(&reading{sensors: target}, now.Add(time.Duration(i)*time.Second/30), false)
		if err != nil {
			t.Fatal(err)
		}
		if b != nil {
			frames++
		}
	}
	if frames < 10 || frames > 60 {
		t.Errorf("%d pictures for one change", frames)
	}
}
func sharedMemory(names []string, gpus ...string) []byte {
	const size, gpuSize = 1324, 1304
	b := make([]byte, 32+size*len(names)+gpuSize*len(gpus))
	for i, v := range []uint32{mahmSignature, 0x20000, 32, uint32(len(names)), size, 0, uint32(len(gpus)), gpuSize} {
		binary.LittleEndian.PutUint32(b[4*i:], v)
	}
	for i, n := range names {
		copy(b[32+i*size:], n)
	}
	for i, n := range gpus {
		copy(b[32+len(names)*size+i*gpuSize+520:], n)
	}
	return b
}

func TestLocate(t *testing.T) {
	two := []string{"GPU1 temperature", "GPU2 temperature", "GPU1 usage", "GPU2 usage", "CPU temperature", "CPU usage"}
	at := func(i int) int { return 32 + i*1324 + mahmValue }
	for _, c := range []struct {
		b      []byte
		gpu    string
		picked string
		want   [4]int
	}{
		{sharedMemory(two, "AMD Radeon(TM) Graphics", "NVIDIA GeForce RTX 5080"), "auto", "GPU2", [4]int{at(4), at(5), at(1), at(3)}},
		{sharedMemory(two, "AMD Radeon RX 7900 XTX", "Intel(R) UHD Graphics 770"), "auto", "GPU1", [4]int{at(4), at(5), at(0), at(2)}},
		{sharedMemory(two, "AMD Radeon(TM) Graphics", "NVIDIA GeForce RTX 5080"), "GPU1", "GPU1", [4]int{at(4), at(5), at(0), at(2)}},
		{sharedMemory([]string{"GPU temperature", "GPU usage"}, "NVIDIA GeForce RTX 5080"), "auto", "GPU", [4]int{0, 0, at(0), at(1)}},
	} {
		got, picked, err := locate(c.b, c.gpu)
		if err != nil || picked != c.picked || got != c.want {
			t.Errorf("got %v %q %v, want %v %q", got, picked, err, c.want, c.picked)
		}
	}
	if _, _, err := locate(sharedMemory(two)[:500], "auto"); err == nil {
		t.Error("truncated data accepted")
	}
}

func TestAudioGuard(t *testing.T) {
	g := &audioGuard{limit: 2}
	for i, x := range []struct {
		s    audioState
		stop bool
	}{
		{audioState{100, 63, 63}, false},
		{audioState{105, 64, 63}, false},
		{audioState{3, 0, 0}, false}, // restarted: new baseline
		{audioState{8, 1, 1}, true},
	} {
		if got := g.observe(x.s) != ""; got != x.stop {
			t.Errorf("step %d stop=%v", i, got)
		}
	}
}

func TestHelperWatch(t *testing.T) {
	t0 := time.Unix(1_800_000_000, 0)
	w := &helperWatch{quiet: 3 * time.Second}
	for i, x := range []struct {
		sec    int
		cycles map[uint32]uint64
		busy   bool
	}{
		{0, nil, false},
		{2, map[uint32]uint64{1: 10}, true},  // started later
		{4, map[uint32]uint64{1: 10}, true},  // idle, but not long enough
		{6, map[uint32]uint64{1: 10}, false}, // suspended
		{8, map[uint32]uint64{1: 11}, true},  // resumed
		{20, map[uint32]uint64{1: 0}, true},  // cannot be inspected
		{22, nil, false},                     // gone
	} {
		if got := w.observe(x.cycles, t0.Add(time.Duration(x.sec)*time.Second)); got != x.busy {
			t.Errorf("step %d busy=%v", i, got)
		}
	}
}

func TestOptions(t *testing.T) {
	p := filepath.Join(t.TempDir(), "c.json")
	write := func(s string) {
		if err := os.WriteFile(p, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(`{"interval":"10s","quality":70,"on-helper":"exit","template":"clock"}`)
	o, err := parseOptions("run", []string{"--config", p, "--quality", "90"})
	if err != nil || o.interval != 10*time.Second || o.quality != 90 || o.onHelper != onHelperExit || o.template != "clock" {
		t.Fatalf("%+v %v", o, err)
	}
	for _, bad := range []string{`{"nope":1}`, `{"interval":"1ms"}`, `{"on-helper":"x"}`, `{"device":"zz"}`, `{"fps":61}`, `{"template":"x"}`, `{`} {
		write(bad)
		if _, err := parseOptions("run", []string{"--config", p}); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}

func TestDefaultRate(t *testing.T) {
	for _, c := range []struct {
		args []string
		want time.Duration
	}{{nil, time.Second / 30}, {[]string{"--interval", "5s"}, 5 * time.Second}, {[]string{"--interval", "5s", "--fps", "15"}, time.Second / 15}, {[]string{"--fps", "0"}, 10 * time.Second}} {
		o, err := parseOptions("run", append([]string{"--config", os.DevNull}, c.args...))
		if err != nil || o.period() != c.want {
			t.Errorf("%v: %v %v", c.args, o.period(), err)
		}
	}
}

func BenchmarkFrame(b *testing.B) {
	for _, tpl := range templates {
		b.Run(tpl.ID, func(b *testing.B) {
			r := testRenderer(b, "--template", tpl.ID)
			s, now, size := demoReading(), time.Unix(1_800_000_000, 0), 0
			for b.Loop() {
				now = now.Add(time.Second / 30)
				p, _ := r.frame(&s, now, true)
				size = max(size, len(p))
			}
			b.ReportMetric(float64(size)/1000, "kB")
		})
	}
}
func TestQuietCore(t *testing.T) {
	if m := quietCore([]cpuCore{{0x3, 0}, {0xC, 0}, {0xC000, 0}}); m != 0xC000 {
		t.Errorf("desktop: %x", m)
	}
	if m := quietCore([]cpuCore{{0x3, 1}, {0x10, 0}, {0x20, 0}, {0xC00, 1}}); m != 0x20 {
		t.Errorf("hybrid: %x", m)
	}
	cores := []cpuCore{{0x3, 0}, {0x3000, 0}, {0xC000, 0}}
	for audio, want := range map[uint64]uint64{0: 0xC000, 1 << 14: 0x3000, 1<<14 | 1<<13: 0x3, 0xFFFF: 0xC000} {
		if m := pickCore(cores, audio); m != want {
			t.Errorf("audio on %x: %x, want %x", audio, m, want)
		}
	}
	if quietCore(nil) != 0 {
		t.Error("no cores")
	}
}

func TestSensorFallback(t *testing.T) {
	a := noSensors()
	a.cpuLoad = 10
	if s := a.or(sensors{60, 99, 40, 50}); s != (sensors{60, 10, 40, 50}) {
		t.Errorf("%+v", s)
	}
}

func TestPauseHelper(t *testing.T) {
	c := exec.Command("ping", "-n", "30", "127.0.0.1")
	if err := c.Start(); err != nil {
		t.Skip(err)
	}
	defer func() { _ = c.Process.Kill(); _ = c.Wait() }()
	pid := uint32(c.Process.Pid)
	idle := func() bool {
		time.Sleep(300 * time.Millisecond)
		a := processCycles(pid)
		time.Sleep(1300 * time.Millisecond)
		return a != 0 && a == processCycles(pid)
	}
	w := &helperWatch{running: map[uint32]bool{pid: true}, cycles: map[uint32]uint64{pid: 0}}
	if w.pause(); !idle() {
		t.Error("helper still runs after pause")
	}
	w.pause() // must not suspend twice
	if w.resume(); idle() {
		t.Error("helper did not continue after resume")
	}
}

func TestSuspensionEndsWithHandle(t *testing.T) {
	if ntCreateStateChange.Find() != nil {
		t.Skip("needs Windows 11")
	}
	c := exec.Command("ping", "-n", "30", "127.0.0.1")
	if err := c.Start(); err != nil {
		t.Skip(err)
	}
	defer func() { _ = c.Process.Kill(); _ = c.Wait() }()
	s, err := suspend(uint32(c.Process.Pid))
	if err != nil {
		t.Fatal(err)
	}
	defer s.end()
	if s.change == 0 {
		t.Error("the fallback was used, a crash would leave the helper suspended")
	}
}

func TestOffline(t *testing.T) {
	var l offline
	now := time.Now()
	for i := range offlineTries {
		if !l.start(now, errNoLCD) {
			t.Fatalf("gave up after %d tries", i)
		}
		if d := l.until.Sub(now); d < offlineFirst || d > offlineMost {
			t.Errorf("try %d waits %v", i, d)
		}
	}
	if l.start(now, errNoLCD) {
		t.Error("must give up")
	}
}

func TestMissingBackgroundIsNotFatal(t *testing.T) {
	r := testRenderer(t, "--template", "image", "--background", `C:\does\not\exist.png`)
	if r.warning == "" {
		t.Error("no warning")
	}
}

func TestTaskDefinition(t *testing.T) {
	b, err := taskDefinition("S-1-5-32-545", `C:\A & B\omen-lcd-lite.exe`, `C:\D\status.txt`)
	if err != nil || b[0] != 0xFF || b[1] != 0xFE {
		t.Fatal(err, "no UTF-16 mark")
	}
	u := make([]uint16, len(b)/2-1)
	for i := range u {
		u[i] = uint16(b[2*i+2]) | uint16(b[2*i+3])<<8
	}
	s := strings.Replace(string(utf16.Decode(u)), `encoding="UTF-16"`, `encoding="UTF-8"`, 1)
	var task struct {
		Command string `xml:"Actions>Exec>Command"`
		User    string `xml:"Triggers>LogonTrigger>UserId"`
	}
	if err := xml.Unmarshal([]byte(s), &task); err != nil {
		t.Fatal(err)
	}
	if task.Command != `C:\A & B\omen-lcd-lite.exe` || task.User != "S-1-5-32-545" {
		t.Errorf("got %+v", task)
	}
}

func TestRestoreHelpers(t *testing.T) {
	src, err := exec.LookPath("ping")
	if err != nil {
		t.Skip(err)
	}
	b, err := os.ReadFile(src)
	if err != nil {
		t.Skip(err)
	}
	name := fmt.Sprintf("lcdlite-restore-%d.exe", os.Getpid())
	exe := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(exe, b, 0o755); err != nil {
		t.Fatal(err)
	}
	c := exec.Command(exe, "-n", "30", "127.0.0.1")
	if err := c.Start(); err != nil {
		t.Skip(err)
	}
	defer func() { _ = c.Process.Kill(); _ = c.Wait() }()
	pid := uint32(c.Process.Pid)
	time.Sleep(300 * time.Millisecond)
	if isSuspended(pid) || restoreHelpers([]string{name}) != 0 {
		t.Error("a running helper must not be touched")
	}
	h, err := windows.OpenProcess(windows.PROCESS_SUSPEND_RESUME, false, pid)
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(h)
	ntSuspend.Call(uintptr(h))
	ntSuspend.Call(uintptr(h))
	time.Sleep(200 * time.Millisecond)
	if !isSuspended(pid) {
		t.Fatal("not recognized as suspended")
	}
	if n := restoreHelpers([]string{name}); n != 1 || isSuspended(pid) {
		t.Errorf("restored %d, still suspended %v", n, isSuspended(pid))
	}
}

func TestBrightnessPacket(t *testing.T) {
	var b [reportSize]byte
	fillBrightness(&b, 100)
	want := []byte{2, 0x6C, 0, 0, 0, 1, 0, 0, 1, 0, 8, 4, 100, 0, 0, 0, 0, 0, 25, 0}
	if !bytes.Equal(b[:len(want)], want) {
		t.Errorf("got % x", b[:len(want)])
	}
}

func TestGamepadNoise(t *testing.T) {
	for _, c := range []struct {
		g    gamepad
		want bool
	}{{gamepad{thumbs: [4]int16{3000, -5000}}, false}, {gamepad{packet: 9}, false}, {gamepad{buttons: 1}, true}, {gamepad{rightTrig: 200}, true}, {gamepad{thumbs: [4]int16{0, 0, -32768}}, true}} {
		if c.g.inUse() != c.want {
			t.Errorf("%+v: want %v", c.g, c.want)
		}
	}
	if unsafe.Sizeof(gamepad{}) != 16 {
		t.Error("wrong XINPUT_STATE layout")
	}
	if d := new(idleWatch).idle(time.Now()); d < 0 || d > 60*24*time.Hour {
		t.Errorf("idle %v", d)
	}
}

// TestIdleOnDevice turns the real LCD off and on. It runs only on request.
func TestIdleOnDevice(t *testing.T) {
	if os.Getenv("OMEN_LCD_DEVICE_TEST") == "" {
		t.Skip("needs the LCD")
	}
	o, err := parseOptions("run", []string{"--config", os.DevNull, "--on-helper", "force", "--idle-off", "10s", "--interval", "1s", "--max-time", "18s"})
	if err != nil {
		t.Fatal(err)
	}
	var log []string
	begin := time.Now()
	a := &app{o: o, begin: begin, status: func(s string) {
		log = append(log, fmt.Sprintf("%4.1fs %s", time.Since(begin).Seconds(), strings.Fields(s)[0]))
	}, idle: func(now time.Time) time.Duration {
		if s := now.Sub(begin); s > 4*time.Second && s < 12*time.Second {
			return time.Minute
		}
		return 0
	}}
	_, err = a.run()
	t.Log(log, a.stats, err)
	if err != nil || len(log) != 3 || a.stats.darkened != 1 {
		t.Error("expected RUN, DARK, RUN")
	}
}
