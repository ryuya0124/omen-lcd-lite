package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Dense panels for watching the whole PC. Parts that never change are drawn
// once with still.

const gear = "イカつい計器"

var (
	cpuMore  = factMask(factCPUClock, factProcesses, factThreads, factHandles, factSwitches, factCalls, factInterrupts, factKernel, factUptime)
	gpuMore  = factMask(factPower, factPowerLimit, factClock, factMemClock, factVideoClock, factPState, factLinkGen, factLinkWidth, factEncoder, factDecoder, factMemLoad, factThrottle) | fanFacts
	ioFacts  = factMask(factRead, factWrite, factIOPS, factBusy, factQueue, factDiskTemp)
	netMore  = netFacts | factMask(factReceived, factSent, factLinkSpeed)
	memMore  = ramFacts | vramFacts | factMask(factCommit, factCommitLimit, factCached)
	allFacts = cpuMore | gpuMore | ioFacts | netMore | memMore | diskFacts | driveFacts
	watched  = memMore | ioFacts | factMask(factDisk, factThrottle, factPower, factPowerLimit, factKernel, factFan) // by alarms
)

var gearTemplates = []template{
	{"cockpit", gear, "コックピット", "6つの針の計器と警告灯、時刻", usesBoth | usesClock, allFacts, drawCockpit},
	{"fighter", gear, "戦闘機HUD", "左右のテープがCPUとGPUのクロック。傾きは負荷の差", usesBoth | animated, watched | cpuMore | gpuMore, drawFighter},
	{"race", gear, "レーシングダッシュ", "回転灯がCPU、ギアがGPUの電力状態", usesBoth, allFacts, drawRace},
	{"tacho", gear, "タコメーター", "針がCPUの実クロック。内側にGPUの計器", usesBoth, cpuMore | gpuMore, drawTacho},
	{"titan", gear, "重装リング", "6項目の太い目盛りと12個の値", usesBoth, allFacts, drawTitan},
	{"core-reactor", gear, "炉心", "8本のリングが回る炉心", usesBoth | animated, allFacts, drawCoreReactor},
	{"panel-meters", gear, "工業用メーター", "白い文字盤の針メーター4つ", usesBoth, allFacts, drawPanelMeters},
	{"nixie", gear, "ニキシー管", "放電管の数字で温度・使用率・クロック・電力", usesBoth | animated, factMask(factCPUClock, factPower), drawNixie},
	{"led-wall", gear, "LEDウォール", "10項目のLEDバー", usesBoth, allFacts, drawLEDWall},
	{"annunciator", gear, "警告灯パネル", "高温・電力制限・メモリ不足などを16個の灯で警告", usesBoth, watched, drawAnnunciator},
	{"command", gear, "司令室", "グラフと数値を並べた監視画面", usesBoth | usesHistory | usesClock, allFacts, drawCommand},
	{"cyber", gear, "サイバーHUD", "斜めのパネルと走査線", usesBoth | animated, allFacts, drawCyber},
	{"telemetry", gear, "テレメトリー", "22個の値を一覧", usesBoth, allFacts, drawTelemetry},
	{"timeline", gear, "積層タイムライン", "8項目の推移を重ねて表示", usesBoth | usesHistory, allFacts, drawTimeline},
	{"lab-scope", gear, "4現象オシロ", "使用率・温度・電力の4本の波形", usesBoth | usesHistory, gpuMore, drawLabScope},
	{"vitals", gear, "バイタルモニター", "心電図のような波形。忙しいほど脈が速い", usesBoth | animated, allFacts, drawVitals},
	{"terminal", gear, "ターミナル", "スレッド別のバーと動いているプログラム", usesBoth | usesCores | usesTop, memMore | cpuMore, drawTerminal},
	{"console", gear, "コンソール", "枠で区切ったCPU・メモリ・通信・プログラム", usesBoth | usesHistory | usesTop, allFacts, drawConsole},
	{"processes", gear, "プログラム順位", "CPUをよく使うプログラム上位6つ", usesBoth | usesTop, cpuMore | ramFacts, drawProcesses},
	{"spider", gear, "6軸チャート", "CPU・GPU・メモリ・VRAM・電力・ドライブの偏り", usesBoth, allFacts, drawSpider},
	{"sonar", gear, "ソナー", "スレッドごとの負荷を走査線が照らす", usesBoth | usesCores | animated, cpuMore, drawSonar},
	{"honeycomb", gear, "ハニカムコア", "スレッドごとの六角形が熱を帯びる", usesBoth | usesCores, memMore, drawHoneycomb},
	{"core-map", gear, "コアのヒートマップ", "スレッド別の使用率を時間の流れで表示", usesBoth | usesHistory | usesCores, cpuMore, drawCoreMap},
	{"core-tower", gear, "コアタワー", "スレッドごとのLEDの塔", usesBoth | usesCores, cpuMore, drawCoreTower},
	{"cpu-lab", gear, "CPU解析", "実クロック・割り込み・切り替え回数まで", usesBoth | usesHistory, cpuMore | memMore, drawCPULab},
	{"gpu-lab", gear, "GPU解析", "3種のクロック・電力・PCIe・動画処理まで", usesBoth | usesHistory, gpuMore | vramFacts, drawGPULab},
	{"memory-map", gear, "メモリマップ", "使用中・キャッシュ・空きをマス目で表示", 0, memMore | factMask(factMemLoad), drawMemoryMap},
	{"storage", gear, "ストレージ監視", "読み書きの速さ・回数・待ち・温度", usesHistory, ioFacts | diskFacts | driveFacts, drawStorage},
	{"net-ops", gear, "通信監視", "送受信の推移・累計・回線速度", usesHistory, netMore, drawNetOps},
	{"circuit", gear, "基板", "配線を流れる光が通信や読み書きを表す", usesBoth | animated, allFacts, drawCircuit},
	{"plant", gear, "発電所", "電力と熱の流れを配管図で表示", usesBoth | animated, allFacts, drawPlant},
}

var phosphors = [4]rgba{hex(0x3CFF78), hex(0xFFB22E), hex(0x58C8FF), hex(0xE8ECF2)}

// how a fact is written
const (
	plain = iota
	gigabytes
	perSecond
	thousands
	bytesTotal
	linkBits
	clockRate
)

var factLooks = map[fact]struct {
	name, unit string
	how        int
}{
	factRAM: {"RAM", "%", plain}, factRAMUsed: {"RAM", "GB", gigabytes}, factVRAM: {"VRAM", "%", plain}, factVRAMUsed: {"VRAM", "GB", gigabytes},
	factPower: {"POWER", "W", plain}, factClock: {"GPU CLK", "GHz", clockRate}, factFan: {"FAN", "%", plain}, factFanRPM: {"FAN", "rpm", plain},
	factDown: {"DOWN", "", perSecond}, factUp: {"UP", "", perSecond}, factDisk: {"DISK", "%", plain}, factDiskFree: {"FREE", "GB", plain},
	factProcesses: {"PROC", "", plain}, factThreads: {"THREADS", "", plain}, factCPUClock: {"CPU CLK", "GHz", clockRate},
	factCommit: {"COMMIT", "GB", gigabytes}, factCached: {"CACHED", "GB", gigabytes}, factHandles: {"HANDLES", "", thousands},
	factSwitches: {"SWITCH", "/s", thousands}, factCalls: {"SYSCALL", "/s", thousands}, factInterrupts: {"IRQ", "/s", thousands},
	factKernel: {"DPC+ISR", "%", plain}, factRead: {"READ", "", perSecond}, factWrite: {"WRITE", "", perSecond}, factIOPS: {"IOPS", "", thousands},
	factBusy: {"BUSY", "%", plain}, factQueue: {"QUEUE", "", plain}, factDiskTemp: {"SSD", "°C", plain},
	factMemClock: {"MEM CLK", "GHz", clockRate}, factVideoClock: {"VID CLK", "GHz", clockRate}, factPState: {"P-STATE", "", plain},
	factEncoder: {"ENCODE", "%", plain}, factDecoder: {"DECODE", "%", plain}, factMemLoad: {"MEM BUS", "%", plain},
	factReceived: {"RX SUM", "", bytesTotal}, factSent: {"TX SUM", "", bytesTotal}, factLinkSpeed: {"LINK", "", linkBits},
}

// tell writes a fact in words: its name, the number and the unit.
func (v *view) tell(f fact) (name, value, unit string) {
	l, x := factLooks[f], v.facts[f]
	if x < 0 {
		return l.name, "--", ""
	}
	value, unit = number(x, ""), l.unit
	switch l.how {
	case clockRate:
		value = ghz(x)
	case gigabytes:
		value = gb(x)
	case perSecond:
		value, unit = speed(x)
	case thousands:
		value = short(x)
	case bytesTotal:
		value, unit = fmt.Sprintf("%.1f", x/1e9), "GB"
		if x >= 1e12 {
			value, unit = fmt.Sprintf("%.2f", x/1e12), "TB"
		}
	case linkBits:
		value, unit = short(x), "bps"
	}
	return l.name, value, unit
}

// short keeps three digits: 950, 9.50k, 95.0k, 2.50M.
func short(x float64) string {
	unit := ""
	for _, u := range []string{"k", "M", "G"} {
		if x < 999.5 {
			break
		}
		x, unit = x/1000, u
	}
	if unit == "" || x >= 100 {
		return fmt.Sprintf("%.0f%s", x, unit)
	}
	if x >= 10 {
		return fmt.Sprintf("%.1f%s", x, unit)
	}
	return fmt.Sprintf("%.2f%s", x, unit)
}

func ghz(x float64) string {
	if x < 0 {
		return "--"
	}
	return fmt.Sprintf("%.2f", x/1000)
}

// link describes the PCI Express connection.
func (v *view) link() string {
	if v.facts[factLinkGen] < 0 || v.facts[factLinkWidth] < 0 {
		return "--"
	}
	return fmt.Sprintf("%.0f x%.0f", v.facts[factLinkGen], v.facts[factLinkWidth])
}

// chord is half the visible width of the round screen at a height.
func chord(y int) int {
	d := float64(y - 240)
	return int(math.Sqrt(max(232*232-d*d, 0)))
}

func (c *canvas) left(x, y, size int, w weight, col rgba, s string) {
	c.live(spot{x, y, size, 5}, x, y, size, w, col, s)
}

// entry is a line with a name on the left and a value with its unit on the right.
// It gets smaller when the place is too narrow.
func (c *canvas) entry(x0, x1, y, size int, w weight, name rgba, n, value, unit string) {
	for size > 11 && c.measure(w, size, n+value)+c.measure(w, size*3/4, unit)+9 > x1-x0 {
		size--
	}
	c.textAt(x0, y, size, w, name, n)
	if unit != "" {
		small := size * 3 / 4
		c.live(spot{x1, y, size, 7}, x1-c.measure(w, small, unit), y, small, w, gray, unit)
		x1 -= c.measure(w, small, unit) + 3
	}
	c.live(spot{x0, y, size, 6}, x1-c.measure(w, size, value), y, size, w, white, value)
}

func (c *canvas) fact(v *view, x0, x1, y, size int, w weight, name rgba, f fact) {
	n, value, unit := v.tell(f)
	c.entry(x0, x1, y, size, w, name, n, value, unit)
}

// traffic is green, then amber, then red.
func traffic(at float64) rgba {
	switch {
	case at >= 0.88:
		return red
	case at >= 0.7:
		return amber
	}
	return hex(0x3CE07A)
}

// leds is a bar of n lamps, from the left or, when h is larger, from below.
func (c *canvas) leds(x, y, w, h, n, level int, col func(at float64) rgba) {
	for i := range n {
		at := float64(i) / float64(max(n-1, 1))
		shade := col(at)
		if i*1000 >= level*n {
			shade = scale(shade, 15, 100)
		}
		if h > w {
			a, b := h*i/n, h*(i+1)/n
			c.rect(x, y+h-b, w, max(b-a-2, 1), shade)
		} else {
			a, b := w*i/n, w*(i+1)/n
			c.rect(x+a, y, max(b-a-2, 1), h, shade)
		}
	}
}

func (c *canvas) box(x, y, w, h int, col rgba) {
	c.rect(x, y, w, 1, col)
	c.rect(x, y+h-1, w, 1, col)
	c.rect(x, y, 1, h, col)
	c.rect(x+w-1, y, 1, h, col)
}

// brackets marks only the corners of a box.
func (c *canvas) brackets(x, y, w, h, n int, col rgba) {
	for _, p := range [4][2]int{{x, y}, {x + w - n, y}, {x, y + h - 2}, {x + w - n, y + h - 2}} {
		c.rect(p[0], p[1], n, 2, col)
	}
	for _, p := range [4][2]int{{x, y}, {x + w - 2, y}, {x, y + h - n}, {x + w - 2, y + h - n}} {
		c.rect(p[0], p[1], 2, n, col)
	}
}

// The lines of the history, in percent.
const (
	lineCPU = iota
	lineGPU
	lineCPUTemp
	lineGPUTemp
	lineRAM
	lineVRAM
	linePower
	lineBusy
	lineDown
	lineUp
	lineRead
	lineWrite
)

func (v *view) line(k int) func(i int) uint8 {
	h := v.history
	switch {
	case h == nil:
		return func(int) uint8 { return 0 }
	case k <= lineGPU:
		return func(i int) uint8 { return h[i].load[k] }
	case k <= lineGPUTemp:
		return func(i int) uint8 { return h[i].temp[k-lineCPUTemp] }
	case k <= lineBusy:
		return func(i int) uint8 { return h[i].more[k-lineRAM] }
	}
	at := func(i int) float32 { return h[i].net[(k-lineDown)&1] }
	most := float32(100e3) // smaller traffic stays small
	if k >= lineRead {
		at = func(i int) float32 { return h[i].disk[k-lineRead] }
		most = 5e6
	}
	for i := range h {
		most = max(most, at(i))
	}
	return func(i int) uint8 { return uint8(100 * at(i) / most) }
}

// trace draws a line of the history without an area.
func (c *canvas) trace(x, y, w, h int, thick float64, col rgba, f func(i int) uint8) {
	c.curve(x, x+w, thick, col, func(px int) float64 {
		at := float64(max(px-x, 0)) * (historySize - 1) / float64(w-1)
		k := min(int(at), historySize-2)
		a, b := float64(f(k)), float64(f(k+1))
		return float64(y+h) - (a+(b-a)*(at-float64(k)))*float64(h)/100
	})
}

// lanes are the loads of the threads, joined when there are more than n.
func (v *view) lanes(n int) []uint8 {
	if v.threads <= n {
		return v.cores[:v.threads]
	}
	out := make([]uint8, n)
	for i := range v.threads {
		k := i * n / v.threads
		out[k] = max(out[k], v.cores[i])
	}
	return out
}

func (c *canvas) thermal(at float64) rgba {
	return gradient(hex(0x101830), scale(c.gpu, 55, 100), c.gpu, amber, red)(at)
}

type alarm struct {
	name  string
	state int // 1 amber, 2 red
}

func (v *view) alarms() [16]alarm {
	at := func(name string, x, warn, bad float64) alarm {
		switch {
		case x >= bad:
			return alarm{name, 2}
		case x >= warn:
			return alarm{name, 1}
		}
		return alarm{name, 0}
	}
	reasons := int64(max(v.facts[factThrottle], 0))
	flag := func(name string, on bool, state int) alarm {
		if !on {
			state = 0
		}
		return alarm{name, state}
	}
	return [16]alarm{
		at("CPU HOT", float64(v.cpuTempLevel), 750, 875), at("GPU HOT", float64(v.gpuTempLevel), 750, 875),
		at("SSD HOT", v.facts[factDiskTemp], 60, 70), flag("THERMAL", reasons&0x68 != 0, 2),
		at("CPU MAX", float64(v.cpuLoadLevel), 850, 960), at("GPU MAX", float64(v.gpuLoadLevel), 900, 980),
		at("PWR HIGH", float64(v.ratio(factPower, factPowerLimit)), 850, 980), flag("PWR CAP", reasons&0x84 != 0, 1),
		at("RAM", v.facts[factRAM], 80, 92), at("VRAM", v.facts[factVRAM], 85, 95),
		at("COMMIT", float64(v.ratio(factCommit, factCommitLimit)), 800, 920), at("FAN MAX", v.facts[factFan], 80, 95),
		at("DISK FULL", v.facts[factDisk], 85, 95), at("DISK BUSY", v.facts[factBusy], 70, 95),
		at("IO QUEUE", v.facts[factQueue], 8, 32), at("DPC LOAD", v.facts[factKernel], 8, 20),
	}
}

func (a *alarm) color() rgba { return [3]rgba{hex(0x3CE07A), amber, red}[a.state] }

// alert is the worst alarm in words.
func (v *view) alert() (string, rgba) {
	worst := alarm{"ALL NORMAL", 0}
	for _, a := range v.alarms() {
		if a.state > worst.state {
			worst = a
		}
	}
	return worst.name, worst.color()
}

// clockFace is the still part of a small round instrument.
func (c *canvas) clockFace(x, y, r int, col rgba, name string) {
	fx, fy, fr := float64(x), float64(y), float64(r)
	c.disc(fx, fy, fr, hex(0x3A404C))
	c.disc(fx, fy, fr-3, hex(0x0C0E13))
	for i := range 11 {
		a := -135 + 27*float64(i)
		x0, y0 := polar(x, y, fr-7, a)
		x1, y1 := polar(x, y, fr-15+float64(i%2)*4, a)
		shade := gray
		if i >= 9 {
			shade = red
		}
		c.stick(x0, y0, x1, y1, 2, 2, shade)
	}
	c.text(x, y-r/4, 14, tech, col, name)
}

func (c *canvas) clockNeedle(x, y, r, level int, col rgba, value string) {
	c.liveText(x, y+r*2/3, 20, tech, white, value)
	c.needle(float64(x), float64(y), float64(r-12), 5, -135+0.27*float64(level), col)
	c.disc(float64(x), float64(y), 5, hex(0x8890A0))
}

func drawCockpit(c *canvas, v *view) {
	power := v.ratio(factPower, factPowerLimit)
	places := [6][2]int{{104, 166}, {240, 100}, {376, 166}, {104, 314}, {240, 380}, {376, 314}}
	names := [6]string{"CPU %", "GPU %", "WATT", "RAM %", "VRAM %", "FAN %"}
	const r = 68
	c.still(func() {
		c.disc(240, 240, 240, hex(0x14171D))
		for i, p := range places {
			c.clockFace(p[0], p[1], r, []rgba{c.cpu, c.gpu}[i%2], names[i])
		}
		c.round(170, 184, 140, 112, 8, hex(0x08090C))
	})
	levels := [6]int{v.cpuLoadLevel, v.gpuLoadLevel, power, v.part(factRAM), v.part(factVRAM), v.part(factFan)}
	texts := [6]string{orDash(v.cpuTemp), orDash(v.gpuTemp), number(v.facts[factPower], "W"), gb(v.facts[factRAMUsed]), gb(v.facts[factVRAMUsed]), number(v.facts[factFanRPM], "")}
	for i, p := range places {
		c.clockNeedle(p[0], p[1], r, levels[i], c.sides(v)[i%2].col, texts[i])
	}
	c.liveText(240, 216, 30, tech, white, v.clock)
	c.entry(180, 300, 238, 16, tech, gray, "CPU", ghz(v.facts[factCPUClock]), "GHz")
	c.entry(180, 300, 257, 16, tech, gray, "GPU", ghz(v.facts[factClock]), "GHz")
	name, col := v.alert()
	c.rect(176, 268, 128, 22, scale(col, 26, 100))
	c.liveText(240, 285, 16, tech, col, name)
	// lamps between the instruments
	for i, a := range v.alarms() {
		at := -28.0 + 56*float64(i%8)/7 + 90
		if i >= 8 {
			at += 180
		}
		x, y := polar(240, 240, 226, at)
		shade := a.color()
		if a.state == 0 {
			shade = scale(shade, 35, 100)
		}
		c.disc(x, y, 5, shade)
	}
}

// tape is a moving scale; the value is at the middle.
func (c *canvas) tape(x, y, h int, value, step float64, right bool, col rgba) {
	if value < 0 {
		return
	}
	const gap = 26.0
	first := math.Floor(value/step) - 4
	for i := range 10 {
		n := first + float64(i)
		py := float64(y) - (n-value/step)*gap
		d := math.Abs(py-float64(y)) / float64(h)
		if d > 1 || n < 0 {
			continue
		}
		shade := scale(col, int(100*(1-0.75*d)), 100)
		dir := 1
		if right {
			dir = -1
		}
		c.rect(min(x, x+dir*12), int(py), 12, 2, shade)
		if d < 0.15 {
			continue
		}
		s := fmt.Sprintf("%.1f", n*step/1000)
		tx := x + 18
		if right {
			tx = x - 18 - c.measure(tech, 15, s)
		}
		c.textAt(tx, int(py)+6, 15, tech, shade, s)
	}
}

func drawFighter(c *canvas, v *view) {
	green := mix(c.gpu, hex(0x3CFF78), 0.55)
	tilt := float64(v.cpuLoadLevel-v.gpuLoadLevel) / 1000 * 32
	c.wash(hex(0x07131E), hex(0x101208))
	climb := 14 * wave(v.t*0.05)
	c.at(240, 240+climb, 1, tilt).poly(-340, 0, 340, 0, 340, 400, -340, 400).fill(hex(0x161309))
	c.at(240, 240+climb, 1, tilt).poly(-126, -1, -34, -1, -34, 1, -126, 1).poly(34, -1, 126, -1, 126, 1, 34, 1).fill(green)
	for i := -2; i <= 2; i++ {
		if i == 0 {
			continue
		}
		y, n := float64(46*i), 62.0
		p := c.at(240, 240+climb, 1, tilt)
		p.poly(-n, y, -26, y, -26, y+2, -n, y+2).poly(26, y, n, y, n, y+2, 26, y+2)
		p.fill(scale(green, 55, 100))
	}
	c.at(240, 240, 1, 0).poly(-26, 0, -9, 0, 0, 11, 9, 0, 26, 0, 26, 3, 10, 3, 0, 15, -10, 3, -26, 3).fill(white)
	for i, f := range [2]fact{factCPUClock, factClock} {
		x := []int{62, 418}[i]
		c.rect(x, 128, 1, 224, scale(green, 40, 100))
		c.tape(x, 240, 116, v.smooth[f], 200, i == 1, green)
		bx := []int{54, 354}[i]
		c.rect(bx, 226, 72, 29, hex(0x040806))
		c.box(bx, 226, 72, 29, green)
		c.liveText(bx+36, 249, 24, tech, white, ghz(v.facts[f]))
		c.text(bx+36, 118, 15, tech, green, []string{"CPU GHz", "GPU GHz"}[i])
	}
	for i, s := range c.sides(v) {
		x := []int{166, 314}[i]
		c.value(x, 88, 38, tech, s.heat(), orDash(s.temp))
		c.liveText(x, 112, 20, tech, green, s.name+" "+orDash(s.load))
	}
	// heading: the power
	c.at(240, 48, 1, 0).poly(-7, 0, 7, 0, 0, 9).fill(green)
	c.liveText(240, 42, 22, tech, white, number(v.facts[factPower], " W"))
	name, col := v.alert()
	c.liveText(240, 366, 18, tech, col, name)
	c.fact(v, 128, 232, 392, 16, tech, green, factRAMUsed)
	c.fact(v, 250, 354, 392, 16, tech, green, factVRAMUsed)
	c.fact(v, 150, 232, 415, 16, tech, green, factFan)
	c.fact(v, 250, 332, 415, 16, tech, green, factDiskTemp)
	c.entry(196, 284, 438, 16, tech, green, "PCIe", v.link(), "")
}

func drawRace(c *canvas, v *view) {
	n := 17
	for i := range n {
		at := float64(i) / float64(n-1)
		x, y := polar(240, 240, 218, -66+132*at)
		col := hex(0x34E070)
		if at > 0.45 {
			col = red
		}
		if at > 0.8 {
			col = hex(0x4A7CFF)
		}
		if i*1000 < v.cpuLoadLevel*n {
			c.glow(x, y, 24, col, 0.55)
			c.disc(x, y, 10, col)
		} else {
			c.disc(x, y, 10, scale(col, 16, 100))
		}
	}
	gearName := "P" + number(v.facts[factPState], "")
	if v.facts[factPState] < 0 {
		gearName = "N"
	}
	c.round(184, 84, 112, 140, 14, hex(0x15181F))
	c.liveText(240, 192, 116, tech, white, strings.TrimPrefix(gearName, "P"))
	c.text(240, 215, 15, tech, gray, "P-STATE")
	s := c.sides(v)
	for i := range 2 {
		x := []int{122, 358}[i]
		c.text(x, 122, 19, tech, s[i].col, s[i].name)
		c.value(x, 164, 46, tech, s[i].heat(), orDash(s[i].temp))
		c.liveText(x, 196, 26, tech, white, []string{ghz(v.facts[factCPUClock]), ghz(v.facts[factClock])}[i])
		c.text(x, 214, 14, tech, gray, "GHz")
	}
	c.rect(20, 230, 440, 2, hex(0x303642))
	bars := [2]struct {
		name  string
		level int
	}{{"GPU", v.gpuLoadLevel}, {"PWR", v.ratio(factPower, factPowerLimit)}}
	for i, b := range bars {
		y := 243 + 28*i
		c.textAt(46, y+16, 18, tech, gray, b.name)
		c.leds(90, y, 270, 20, 30, b.level, traffic)
		c.textRight(434, y+17, 21, tech, white, []string{orDash(v.gpuLoad), number(v.facts[factPower], "W")}[i])
	}
	c.rect(30, 302, 420, 2, hex(0x303642))
	for i, f := range []fact{factRAMUsed, factVRAMUsed, factFanRPM, factDiskTemp, factDown, factRead} {
		x, y := 72+122*(i%3), 326+46*(i/3)
		if i >= 3 {
			x = 100 + 100*(i%3)
		}
		name, value, unit := v.tell(f)
		c.text(x+46, y, 14, tech, []rgba{c.cpu, c.gpu, amber}[i%3], name)
		c.span(x+46, y+24, 26, tech, white, value, unit)
	}
	name, col := v.alert()
	c.liveText(240, 434, 19, tech, col, name)
}

func drawTacho(c *canvas, v *view) {
	const most = 6000.0
	c.still(func() {
		c.disc(240, 240, 240, hex(0x2C313B))
		c.disc(240, 240, 233, hex(0x090A0D))
		c.arc(240, 240, 216, 12, 90, 45, red)
		for i := range 61 {
			a := -135 + 4.5*float64(i)
			long, w, col := 10.0, 2.0, gray
			if i%5 == 0 {
				long, w = 16, 3
			}
			if i%10 == 0 {
				long, w, col = 26, 6, white
			}
			x0, y0 := polar(240, 240, 224, a)
			x1, y1 := polar(240, 240, 224-long, a)
			c.stick(x0, y0, x1, y1, w, w, col)
			if i%10 == 0 {
				x, y := polar(240, 240, 176, a)
				c.text(int(x), int(y)+14, 40, tech, white, strconv.Itoa(i/10))
			}
		}
		c.text(240, 132, 17, tech, gray, "CPU GHz")
		for i, x := range []int{160, 320} {
			c.ring(ringKey{x, 204, 40, 6, -135, 270}, 0, dim)
			c.text(x, 192, 12, tech, []rgba{c.gpu, amber}[i], []string{"GPU %", "WATT"}[i])
		}
	})
	c.ring(ringKey{160, 204, 40, 6, -135, 270}, v.gpuLoadLevel, c.gpu)
	c.ring(ringKey{320, 204, 40, 6, -135, 270}, v.ratio(factPower, factPowerLimit), amber)
	c.liveText(160, 215, 24, tech, white, strings.TrimSuffix(orDash(v.gpuLoad), "%"))
	c.liveText(320, 215, 24, tech, white, number(v.facts[factPower], ""))
	s := c.sides(v)
	c.liveText(240, 176, 36, tech, white, ghz(v.facts[factCPUClock]))
	for i := range 2 {
		c.entry(160, 320, 312+27*i, 23, tech, s[i].col, s[i].name, orDash(s[i].temp)+" "+orDash(s[i].load), "")
	}
	c.fact(v, 170, 310, 384, 18, tech, gray, factClock)
	c.fact(v, 182, 298, 406, 18, tech, gray, factFanRPM)
	c.fact(v, 190, 290, 428, 18, tech, gray, factPState)
	c.needle(240, 240, 186, 9, -135+270*min(max(v.smooth[factCPUClock], 0)/most, 1), c.cpu)
	c.disc(240, 240, 19, hex(0x343A46))
	c.disc(240, 240, 9, hex(0x12141A))
}

func drawTitan(c *canvas, v *view) {
	s := c.sides(v)
	list := [6]struct {
		name, value string
		level       int
		col         rgba
	}{
		{"CPU", orDash(v.cpuLoad), v.cpuLoadLevel, s[0].col}, {"GPU", orDash(v.gpuLoad), v.gpuLoadLevel, s[1].col}, {"PWR", number(v.facts[factPower], "W"), v.ratio(factPower, factPowerLimit), amber},
		{"VRAM", number(v.facts[factVRAM], "%"), v.part(factVRAM), vramColor}, {"RAM", number(v.facts[factRAM], "%"), v.part(factRAM), ramColor}, {"FAN", number(v.facts[factFan], "%"), v.part(factFan), hex(0x9AA6BC)},
	}
	for i, m := range list {
		start := -57 + 60*float64(i) + 30
		const n = 12
		for k := range n {
			col := m.col
			if k*1000 >= m.level*n {
				col = scale(col, 15, 100)
			}
			c.arc(240, 240, 216, 34, start+4.5*float64(k), 3.6, col)
		}
		x, y := polar(240, 240, 166, start+27)
		c.text(int(x), int(y)-2, 15, tech, m.col, m.name)
		c.liveText(int(x), int(y)+20, 23, tech, white, m.value)
	}
	c.at(240, 240, 136, 0).poly(-0.5, -0.866, 0.5, -0.866, 1, 0, 0.5, 0.866, -0.5, 0.866, -1, 0).fill(hex(0x2A2F3A))
	c.at(240, 240, 133, 0).poly(-0.5, -0.866, 0.5, -0.866, 1, 0, 0.5, 0.866, -0.5, 0.866, -1, 0).fill(hex(0x0B0D11))
	for i := range 2 {
		x := 206 + 68*i
		c.text(x, 152, 15, tech, s[i].col, s[i].name)
		c.value(x, 184, 34, tech, s[i].heat(), orDash(s[i].temp))
	}
	for i, f := range []fact{factCPUClock, factClock, factMemClock, factDown, factRead, factDiskTemp, factSwitches} {
		w := []int{92, 106, 112, 118, 110, 100, 88}[i] - 8
		c.fact(v, 240-w, 240+w, 210+20*i, 17, tech, gray, f)
	}
}

func drawCoreReactor(c *canvas, v *view) {
	s := c.sides(v)
	list := [8]struct {
		name  string
		level int
		col   rgba
	}{
		{"CPU", v.cpuLoadLevel, s[0].col}, {"GPU", v.gpuLoadLevel, s[1].col}, {"RAM", v.part(factRAM), ramColor}, {"VRAM", v.part(factVRAM), vramColor},
		{"PWR", v.ratio(factPower, factPowerLimit), amber}, {"FAN", v.part(factFan), hex(0x9AA6BC)}, {"BUS", v.part(factMemLoad), s[1].col}, {"DISK", v.part(factBusy), s[0].col},
	}
	for i, m := range list {
		r := float64(226 - 15*i)
		k := ringKey{240, 240, int(r), 10, 0, 270}
		c.gauge(k, m.level, scale(m.col, 14, 100), false, func(at float64) rgba {
			return scale(m.col, 55+int(45*at*1000/float64(max(m.level, 1))), 100)
		})
		// a spark runs along the lit part
		at := frac(v.spin[i%2]*(0.5+0.125*float64(i)) + rnd(i, 3))
		if m.level > 20 {
			x, y := polar(240, 240, r, 270*at*float64(m.level)/1000)
			c.glow(x, y, 17, m.col, 0.9)
			c.disc(x, y, 3.5, white)
		}
		c.textRight(236, 240-int(r)+6, 14, tech, m.col, m.name)
	}
	heat := float64(v.gpuLoadLevel+v.cpuLoadLevel) / 2000
	c.glow(240, 240, 104, mix(c.gpu, c.cpu, heat), 0.35+0.4*heat+0.08*wave(v.t*0.8))
	for i := range 2 {
		y := 228 + 46*i
		c.value(240, y, 42, tech, s[i].heat(), orDash(s[i].temp))
	}
	c.text(240, 192, 14, tech, gray, "CORE TEMP")
	// the open quarter holds the numbers
	for i, f := range []fact{factPower, factCPUClock, factClock, factFanRPM, factDown} {
		y := 122 + 27*i
		c.fact(v, 240-chord(y)+6, 194, y, 17, tech, gray, f)
	}
}

func (c *canvas) meterFace(x, y, w, h int, name, unit string, marks [6]string) {
	c.round(x, y, w, h, 8, hex(0x23262D))
	c.round(x+5, y+5, w-10, h-34, 4, hex(0xEFE9D8))
	cx, cy := x+w/2, y+h-24
	black := hex(0x1C1C1C)
	r := float64(h) - 62
	c.arc(float64(cx), float64(cy), r, 2, -50, 100, black)
	c.arc(float64(cx), float64(cy), r+4, 5, 30, 20, red)
	for i := range 26 {
		a := -50 + 4*float64(i)
		long := 5.0
		if i%5 == 0 {
			long = 11
			tx, ty := polar(cx, cy, r+19, a)
			c.text(int(tx), int(ty)+5, 13, tech, black, marks[i/5])
		}
		x0, y0 := polar(cx, cy, r, a)
		x1, y1 := polar(cx, cy, r+long, a)
		c.stick(x0, y0, x1, y1, 1.5, 1.5, black)
	}
	c.text(cx, y+h-54, 15, tech, black, unit)
	c.textAt(x+12, y+h-9, 17, tech, hex(0xD8D2C0), name)
}

func (c *canvas) meterNeedle(x, y, w, h, level int, value string) {
	cx, cy := x+w/2, y+h-30
	r := float64(h) - 58
	a := -50 + 0.1*float64(level)
	x1, y1 := polar(cx, cy, r, a)
	x0, y0 := polar(cx, cy, 6, a)
	c.stick(x0, y0, x1, y1, 3.5, 1.5, hex(0xB01818))
	c.at(float64(cx), float64(cy), 1, 0).move(-15, 1).cube([6]float64{-15, -19, 15, -19, 15, 1}).fill(hex(0x23262D))
	c.textRight(x+w-12, y+h-8, 19, tech, white, value)
}

func drawPanelMeters(c *canvas, v *view) {
	const w, h = 170, 134
	names, units := [4]string{"CPU LOAD", "GPU LOAD", "CPU TEMP", "GPU PWR"}, [4]string{"%", "%", "°C", "W"}
	percent := [6]string{"0", "20", "40", "60", "80", "100"}
	most := v.facts[factPowerLimit]
	watts := percent
	if most > 0 {
		for i := range watts {
			watts[i] = strconv.Itoa(int(most) * i / 5)
		}
	}
	place := func(i int) (int, int) { return 66 + 178*(i%2), 102 + 142*(i/2) }
	c.still(func() {
		c.disc(240, 240, 240, hex(0x4A5058))
		c.disc(240, 240, 234, hex(0x565D66))
		for i := range names {
			x, y := place(i)
			c.meterFace(x, y, w, h, names[i], units[i], [4][6]string{percent, percent, percent, watts}[i])
		}
		c.round(126, 38, 228, 54, 6, hex(0x14171B))
		c.round(126, 388, 228, 54, 6, hex(0x14171B))
	})
	temp := 0
	if v.cpuTemp != "" {
		temp = 200 + v.cpuTempLevel*8/10
	}
	levels := [4]int{v.cpuLoadLevel, v.gpuLoadLevel, temp, v.ratio(factPower, factPowerLimit)}
	values := [4]string{orDash(v.cpuLoad), orDash(v.gpuLoad), orDash(v.cpuTemp), number(v.facts[factPower], "")}
	for i := range names {
		x, y := place(i)
		c.meterNeedle(x, y, w, h, levels[i], values[i])
	}
	led := hex(0xFF5A3C)
	c.entry(142, 338, 61, 19, tech, led, "GPU", orDash(v.gpuTemp)+"  "+ghz(v.facts[factClock]), "GHz")
	c.entry(142, 338, 83, 19, tech, led, "CPU", ghz(v.facts[factCPUClock]), "GHz")
	c.fact(v, 142, 338, 411, 19, tech, led, factRAMUsed)
	c.fact(v, 142, 338, 433, 19, tech, led, factVRAMUsed)
}

func drawNixie(c *canvas, v *view) {
	c.wash(hex(0x0C0806), hex(0x1A100A))
	glow := hex(0xFF7A2A)
	tube := func(x, y int, d byte) {
		c.round(x-24, y-68, 48, 88, 22, hex(0x3A3028))
		c.round(x-22, y-66, 44, 84, 20, hex(0x140D0A))
		for i := range 5 {
			c.rect(x-18, y-52+14*i, 36, 1, hex(0x2A1E17))
		}
		flicker := 0.36 + 0.05*wave(v.t*0.9+rnd(x, y))
		if d == ' ' || d == '-' {
			flicker = 0.08
		}
		c.glow(float64(x), float64(y)-24, 40, glow, flicker)
		c.live(spot{x, y, 66, 0}, x-c.measure(light, 66, string(d))/2, y, 66, light, hex(0xFFD8A0), string(d))
		c.rect(x-14, y+18, 28, 7, hex(0x5A4A3A))
	}
	digits := func(s string, n int) string {
		s = strings.TrimRight(s, "°%")
		return strings.Repeat(" ", max(n-len(s), 0)) + s
	}
	for i, s := range c.sides(v) {
		y := 122 + 116*i
		temp := digits(orDash(s.temp), 2)
		for k, d := range []byte(temp) {
			tube(184-52*(len(temp)-1-k), y+16, d)
		}
		for k, d := range []byte(digits(orDash(s.load), 2)) {
			tube(296+52*k, y+16, d)
		}
		c.text(240, y-26, 18, tech, glow, s.name)
		c.textAt(212, y+8, 20, tech, gray, "°C")
		c.textAt(252, y+8, 20, tech, gray, "%")
	}
	for k, d := range []byte(digits(strings.Replace(ghz(v.facts[factCPUClock]), "--", "-.--", 1), 4))[:4] {
		if x := []int{94, 124, 154, 206}[k]; d == '.' {
			c.glow(float64(x), 366, 14, glow, 0.6)
			c.disc(float64(x), 366, 4, hex(0xFFD8A0))
		} else {
			tube(x, 370, d)
		}
	}
	for k, d := range []byte(digits(number(v.facts[factPower], ""), 3))[:3] {
		tube(284+52*k, 370, d)
	}
	c.text(150, 418, 18, tech, glow, "CPU GHz")
	c.text(336, 418, 18, tech, glow, "GPU W")
}

func drawLEDWall(c *canvas, v *view) {
	rows := []struct {
		name, value string
		level       int
	}{
		{"CPU", orDash(v.cpuLoad), v.cpuLoadLevel}, {"CPU T", orDash(v.cpuTemp), v.cpuTempLevel}, {"GPU", orDash(v.gpuLoad), v.gpuLoadLevel}, {"GPU T", orDash(v.gpuTemp), v.gpuTempLevel},
		{"PWR", number(v.facts[factPower], "W"), v.ratio(factPower, factPowerLimit)}, {"RAM", number(v.facts[factRAM], "%"), v.part(factRAM)}, {"VRAM", number(v.facts[factVRAM], "%"), v.part(factVRAM)},
		{"BUS", number(v.facts[factMemLoad], "%"), v.part(factMemLoad)}, {"FAN", number(v.facts[factFan], "%"), v.part(factFan)}, {"DISK", number(v.facts[factBusy], "%"), v.part(factBusy)},
	}
	for i, r := range rows {
		y := 58 + 37*i
		half := min(chord(y), chord(y+28)) - 6
		x := 240 - half
		c.textAt(x, y+21, 19, tech, gray, r.name)
		c.textRight(240+half, y+22, 23, tech, white, r.value)
		w := 2*half - 54 - 58
		c.leds(x+54, y+2, w, 24, w/9, r.level, traffic)
	}
}

func drawAnnunciator(c *canvas, v *view) {
	alarms := v.alarms()
	for i, a := range alarms {
		const w, h = 88, 58
		x, y := 60+w*(i%4)+2*(i%4), 118+62*(i/4)
		col := a.color()
		back, text := scale(col, 11, 100), scale(col, 50, 100)
		if a.state > 0 {
			back, text = col, rgb(12, 12, 12)
			c.glow(float64(x+w/2), float64(y+h/2), 74, col, 0.4)
		}
		c.round(x, y, w, h, 5, hex(0x343A44))
		c.round(x+2, y+2, w-4, h-4, 4, back)
		first, second, two := strings.Cut(a.name, " ")
		if two {
			c.text(x+w/2, y+26, 19, tech, text, first)
			c.text(x+w/2, y+46, 19, tech, text, second)
		} else {
			c.text(x+w/2, y+36, 18, tech, text, first)
		}
	}
	name, col := v.alert()
	c.liveText(240, 60, 26, tech, col, name)
	for i, s := range c.sides(v) {
		c.liveText(150+180*i, 100, 22, tech, s.col, s.name+" "+orDash(s.temp)+" "+orDash(s.load))
	}
	c.fact(v, 116, 230, 390, 18, tech, gray, factRAM)
	c.fact(v, 250, 364, 390, 18, tech, gray, factVRAM)
	c.fact(v, 124, 230, 414, 18, tech, gray, factPower)
	c.fact(v, 250, 356, 414, 18, tech, gray, factDiskTemp)
	c.fact(v, 178, 302, 438, 18, tech, gray, factKernel)
}
