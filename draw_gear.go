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
	{"cockpit", gear, "コックピット", "4つの針の計器と警告灯、時刻", usesBoth | usesClock, allFacts, drawCockpit},
	{"fighter", gear, "戦闘機HUD", "左右のテープがCPUとGPUのクロック。傾きは負荷の差", usesBoth | animated, watched | cpuMore | gpuMore, drawFighter},
	{"race", gear, "レーシングダッシュ", "回転灯がCPU、ギアがGPUの電力状態", usesBoth, allFacts, drawRace},
	{"tacho", gear, "タコメーター", "針がCPUの実クロック。内側にGPUの計器", usesBoth, cpuMore | gpuMore, drawTacho},
	{"titan", gear, "重装リング", "6項目の太い目盛りと7個の値", usesBoth, allFacts, drawTitan},
	{"core-reactor", gear, "炉心", "5本のリングが光る炉心", usesBoth | animated, allFacts, drawCoreReactor},
	{"panel-meters", gear, "工業用メーター", "白い文字盤の針メーター4つ", usesBoth, allFacts, drawPanelMeters},
	{"nixie", gear, "ニキシー管", "放電管の数字で温度・使用率・クロック・電力", usesBoth | animated, factMask(factCPUClock, factPower), drawNixie},
	{"led-wall", gear, "LEDウォール", "8項目のLEDバー", usesBoth, allFacts, drawLEDWall},
	{"annunciator", gear, "警告灯パネル", "高温・電力制限・メモリ不足などを16個の灯で警告", usesBoth, watched, drawAnnunciator},
	{"command", gear, "司令室", "グラフと数値を並べた監視画面", usesBoth | usesHistory | usesClock, allFacts, drawCommand},
	{"cyber", gear, "サイバーHUD", "斜めのパネルと走査線", usesBoth | animated, allFacts, drawCyber},
	{"telemetry", gear, "テレメトリー", "20個以上の値を一覧", usesBoth, allFacts, drawTelemetry},
	{"timeline", gear, "積層タイムライン", "6項目の推移を重ねて表示", usesBoth | usesHistory, allFacts, drawTimeline},
	{"lab-scope", gear, "4現象オシロ", "使用率・温度・電力の4本の波形", usesBoth | usesHistory, gpuMore, drawLabScope},
	{"vitals", gear, "バイタルモニター", "心電図のような波形。忙しいほど脈が速い", usesBoth | animated, allFacts, drawVitals},
	{"terminal", gear, "ターミナル", "スレッド別のバーと動いているプログラム", usesBoth | usesCores | usesTop, memMore | cpuMore, drawTerminal},
	{"console", gear, "コンソール", "枠で区切ったCPU・メモリ・通信・プログラム", usesBoth | usesHistory | usesTop, allFacts, drawConsole},
	{"processes", gear, "プログラム順位", "CPUをよく使うプログラム上位5つ", usesBoth | usesTop, cpuMore | ramFacts, drawProcesses},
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
	factPower: {"POWER", "W", plain}, factClock: {"GPU", "GHz", clockRate}, factFan: {"FAN", "%", plain}, factFanRPM: {"FAN", "rpm", plain},
	factDown: {"DOWN", "", perSecond}, factUp: {"UP", "", perSecond}, factDisk: {"DISK", "%", plain}, factDiskFree: {"FREE", "GB", plain},
	factProcesses: {"PROC", "", plain}, factThreads: {"THR", "", plain}, factCPUClock: {"CPU", "GHz", clockRate},
	factCommit: {"COMMIT", "GB", gigabytes}, factCached: {"CACHE", "GB", gigabytes}, factHandles: {"HANDLES", "", thousands},
	factSwitches: {"SWITCH", "/s", thousands}, factCalls: {"CALLS", "/s", thousands}, factInterrupts: {"IRQ", "/s", thousands},
	factKernel: {"DPC", "%", plain}, factRead: {"READ", "", perSecond}, factWrite: {"WRITE", "", perSecond}, factIOPS: {"IOPS", "", thousands},
	factBusy: {"BUSY", "%", plain}, factQueue: {"QUEUE", "", plain}, factDiskTemp: {"SSD", "°C", plain},
	factMemClock: {"MEM", "GHz", clockRate}, factVideoClock: {"VIDEO", "GHz", clockRate}, factPState: {"P-STATE", "", plain},
	factEncoder: {"ENC", "%", plain}, factDecoder: {"DEC", "%", plain}, factMemLoad: {"BUS", "%", plain},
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
// The unit is left out when the place is too narrow.
func (c *canvas) entry(x0, x1, y, size int, w weight, name rgba, n, value, unit string) {
	small := max(size*3/4, 18)
	if unit != "" && c.measure(w, size, n+value)+c.measure(w, small, unit)+9 > x1-x0 {
		unit = ""
	}
	c.textAt(x0, y, size, w, name, n)
	if unit != "" {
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
		at("SSD HOT", v.facts[factDiskTemp], 60, 70), flag("HEAT LIMIT", reasons&0x68 != 0, 2),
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
		x0, y0 := polar(x, y, fr-6, a)
		x1, y1 := polar(x, y, fr-17+float64(i%2)*5, a)
		shade := gray
		if i >= 9 {
			shade = red
		}
		c.stick(x0, y0, x1, y1, 3, 3, shade)
	}
	c.text(x, y-r/3, 24, tech, col, name)
}

func (c *canvas) clockNeedle(x, y, r, level int, col rgba, value string) {
	c.liveText(x, y+r*2/3, 34, tech, white, value)
	c.needle(float64(x), float64(y), float64(r-14), 7, -135+0.27*float64(level), col)
	c.disc(float64(x), float64(y), 7, hex(0x8890A0))
}

func drawCockpit(c *canvas, v *view) {
	places := [4][2]int{{133, 152}, {347, 152}, {133, 332}, {347, 332}}
	names := [4]string{"CPU", "GPU", "RAM", "WATT"}
	const r = 88
	c.still(func() {
		c.disc(240, 240, 240, hex(0x14171D))
		for i, p := range places {
			c.clockFace(p[0], p[1], r, []rgba{c.cpu, c.gpu, ramColor, amber}[i], names[i])
		}
	})
	levels := [4]int{v.cpuLoadLevel, v.gpuLoadLevel, v.part(factRAM), v.ratio(factPower, factPowerLimit)}
	texts := [4]string{orDash(v.cpuTemp), orDash(v.gpuTemp), number(v.facts[factRAM], "%"), number(v.facts[factPower], "")}
	for i, p := range places {
		c.clockNeedle(p[0], p[1], r, levels[i], []rgba{c.cpu, c.gpu, ramColor, amber}[i], texts[i])
	}
	c.liveText(240, 54, 38, tech, white, v.clock)
	name, col := v.alert()
	c.liveText(240, 444, 24, tech, col, name)
	// lamps between the instruments
	for i, a := range v.alarms() {
		at := -28.0 + 56*float64(i%8)/7 + 90
		if i >= 8 {
			at += 180
		}
		x, y := polar(240, 240, 231, at)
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
	const gap = 38.0
	first := math.Floor(value/step) - 3
	for i := range 8 {
		n := first + float64(i)
		py := float64(y) - (n-value/step)*gap
		d := math.Abs(py-float64(y)) / float64(h)
		if d > 1 || n < 0 {
			continue
		}
		shade := scale(col, int(100*(1-0.6*d)), 100)
		dir := 1
		if right {
			dir = -1
		}
		c.rect(min(x, x+dir*14), int(py), 14, 3, shade)
		if math.Abs(py-float64(y)) < 28 {
			continue
		}
		s := fmt.Sprintf("%.1f", n*step/1000)
		tx := x + 20
		if right {
			tx = x - 20 - c.measure(tech, 22, s)
		}
		c.textAt(tx, int(py)+9, 22, tech, shade, s)
	}
}

func drawFighter(c *canvas, v *view) {
	green := mix(c.gpu, hex(0x3CFF78), 0.55)
	tilt := float64(v.cpuLoadLevel-v.gpuLoadLevel) / 1000 * 32
	c.wash(hex(0x07131E), hex(0x101208))
	climb := 14 * wave(v.t*0.05)
	c.at(240, 240+climb, 1, tilt).poly(-340, 0, 340, 0, 340, 400, -340, 400).fill(hex(0x161309))
	c.at(240, 240+climb, 1, tilt).poly(-108, -1, -34, -1, -34, 2, -108, 2).poly(34, -1, 108, -1, 108, 2, 34, 2).fill(green)
	for i := -2; i <= 2; i++ {
		if i == 0 {
			continue
		}
		y, n := float64(42*i), 62.0
		p := c.at(240, 240+climb, 1, tilt)
		p.poly(-n, y, -26, y, -26, y+2, -n, y+2).poly(26, y, n, y, n, y+2, 26, y+2)
		p.fill(scale(green, 55, 100))
	}
	c.at(240, 240, 1, 0).poly(-26, 0, -9, 0, 0, 11, 9, 0, 26, 0, 26, 3, 10, 3, 0, 15, -10, 3, -26, 3).fill(white)
	for i, f := range [2]fact{factCPUClock, factClock} {
		x := []int{50, 430}[i]
		c.rect(x, 144, 2, 192, scale(green, 40, 100))
		c.tape(x, 240, 88, v.smooth[f], 200, i == 1, green)
		bx := []int{36, 354}[i]
		c.rect(bx, 220, 90, 40, hex(0x040806))
		c.box(bx, 220, 90, 40, green)
		c.liveText(bx+45, 252, 34, tech, white, ghz(v.facts[f]))
		c.text([]int{118, 362}[i], 372, 22, tech, green, []string{"CPU GHz", "GPU GHz"}[i])
	}
	for i, s := range c.sides(v) {
		x := []int{164, 316}[i]
		c.value(x, 96, 48, tech, s.heat(), orDash(s.temp))
		c.liveText(x, 126, 26, tech, green, s.name+" "+orDash(s.load))
	}
	// heading: the power
	c.liveText(240, 46, 26, tech, white, number(v.facts[factPower], " W"))
	c.at(240, 54, 1, 0).poly(-8, 0, 8, 0, 0, 10).fill(green)
	name, col := v.alert()
	c.liveText(240, 350, 22, tech, col, name)
	c.fact(v, 96, 230, 408, 24, tech, green, factRAM)
	c.fact(v, 250, 384, 408, 24, tech, green, factVRAM)
	c.fact(v, 172, 308, 440, 24, tech, green, factFanRPM)
}

func drawRace(c *canvas, v *view) {
	n := 17
	for i := range n {
		at := float64(i) / float64(n-1)
		x, y := polar(240, 240, 220, -66+132*at)
		col := hex(0x34E070)
		if at > 0.45 {
			col = red
		}
		if at > 0.8 {
			col = hex(0x4A7CFF)
		}
		if i*1000 < v.cpuLoadLevel*n {
			c.glow(x, y, 24, col, 0.55)
			c.disc(x, y, 11, col)
		} else {
			c.disc(x, y, 11, scale(col, 16, 100))
		}
	}
	state := number(v.facts[factPState], "")
	if v.facts[factPState] < 0 {
		state = "N"
	}
	c.round(188, 62, 104, 146, 14, hex(0x15181F))
	c.liveText(240, 166, 112, tech, white, state)
	c.text(240, 198, 24, tech, gray, "P-ST")
	s := c.sides(v)
	for i := range 2 {
		x := []int{124, 356}[i]
		c.text(x, 114, 26, tech, s[i].col, s[i].name)
		c.value(x, 164, 54, tech, s[i].heat(), orDash(s[i].temp))
		c.span(x, 202, 32, tech, white, []string{ghz(v.facts[factCPUClock]), ghz(v.facts[factClock])}[i], "")
	}
	c.rect(20, 218, 440, 2, hex(0x303642))
	bars := [2]struct {
		name, value string
		level       int
	}{{"GPU", orDash(v.gpuLoad), v.gpuLoadLevel}, {"PWR", number(v.facts[factPower], "W"), v.ratio(factPower, factPowerLimit)}}
	for i, b := range bars {
		y := 230 + 36*i
		c.textAt(26, y+23, 26, tech, gray, b.name)
		c.leds(88, y, 284, 28, 30, b.level, traffic)
		c.textRight(456, y+24, 30, tech, white, b.value)
	}
	c.rect(30, 304, 420, 2, hex(0x303642))
	for i, f := range []fact{factRAMUsed, factVRAMUsed, factFanRPM, factDiskTemp} {
		x, y := 100+140*i, 330
		if i == 3 {
			x, y = 240, 394
		}
		name, value, unit := v.tell(f)
		c.text(x, y, 22, tech, []rgba{c.cpu, c.gpu, amber}[i%3], name)
		c.span(x, y+34, 36, tech, white, value, unit)
	}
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
				c.text(int(x), int(y)+15, 44, tech, white, strconv.Itoa(i/10))
			}
		}
		c.text(240, 124, 22, tech, gray, "CPU GHz")
	})
	c.ring(ringKey{146, 220, 46, 8, -135, 270}, v.gpuLoadLevel, c.gpu)
	c.ring(ringKey{334, 220, 46, 8, -135, 270}, v.ratio(factPower, factPowerLimit), amber)
	c.text(146, 212, 22, tech, c.gpu, "GPU")
	c.text(334, 212, 22, tech, amber, "W")
	c.liveText(146, 240, 30, tech, white, strings.TrimSuffix(orDash(v.gpuLoad), "%"))
	c.liveText(334, 240, 30, tech, white, number(v.facts[factPower], ""))
	s := c.sides(v)
	c.liveText(240, 172, 50, tech, white, ghz(v.facts[factCPUClock]))
	for i := range 2 {
		c.entry(136, 344, 318+36*i, 32, tech, s[i].col, s[i].name, orDash(s[i].temp)+" "+orDash(s[i].load), "")
	}
	c.fact(v, 156, 324, 394, 24, tech, gray, factClock)
	c.fact(v, 172, 308, 424, 24, tech, gray, factFanRPM)
	c.needle(240, 240, 186, 10, -135+270*min(max(v.smooth[factCPUClock], 0)/most, 1), c.cpu)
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
		start := -27 + 60*float64(i)
		const n = 12
		for k := range n {
			col := m.col
			if k*1000 >= m.level*n {
				col = scale(col, 15, 100)
			}
			c.arc(240, 240, 222, 26, start+4.5*float64(k), 3.6, col)
		}
		x, y := polar(240, 240, 164, start+27)
		c.text(int(x), int(y)-4, 23, tech, m.col, m.name)
		c.liveText(int(x), int(y)+26, 32, tech, white, m.value)
	}
	for i, col := range []rgba{hex(0x2A2F3A), hex(0x0B0D11)} {
		c.at(240, 240, 122-3*float64(i), 0).poly(-0.5, -0.866, 0.5, -0.866, 1, 0, 0.5, 0.866, -0.5, 0.866, -1, 0).fill(col)
	}
	for i := range 2 {
		x := 200 + 78*i
		c.value(x, 182, 42, tech, s[i].heat(), orDash(s[i].temp))
	}
	for i, f := range []fact{factCPUClock, factClock, factDown, factFanRPM, factDiskTemp} {
		w := []int{90, 106, 102, 84, 62}[i]
		y := 214 + 29*i
		name, value, unit := v.tell(f)
		c.entry(240-w, 240+w, y, 23, tech, []rgba{s[0].col, s[1].col, gray}[min(i, 2)], name, value, unit)
	}
}

func drawCoreReactor(c *canvas, v *view) {
	s := c.sides(v)
	list := [5]struct {
		name  string
		level int
		col   rgba
	}{
		{"CPU", v.cpuLoadLevel, s[0].col}, {"GPU", v.gpuLoadLevel, s[1].col}, {"RAM", v.part(factRAM), ramColor}, {"VRAM", v.part(factVRAM), vramColor},
		{"PWR", v.ratio(factPower, factPowerLimit), amber},
	}
	for i, m := range list {
		r := float64(224 - 25*i)
		k := ringKey{240, 240, int(r), 18, 0, 270}
		c.gauge(k, m.level, scale(m.col, 14, 100), false, func(at float64) rgba {
			return scale(m.col, 55+int(45*at*1000/float64(max(m.level, 1))), 100)
		})
		// a spark runs along the lit part
		at := frac(v.spin[i%2]*(0.5+0.125*float64(i)) + rnd(i, 3))
		if m.level > 20 {
			x, y := polar(240, 240, r, 270*at*float64(m.level)/1000)
			c.glow(x, y, 22, m.col, 0.9)
			c.disc(x, y, 5, white)
		}
		c.textRight(234, 240-int(r)+9, 24, tech, m.col, m.name)
	}
	heat := float64(v.gpuLoadLevel+v.cpuLoadLevel) / 2000
	c.glow(240, 240, 112, mix(c.gpu, c.cpu, heat), 0.35+0.4*heat+0.08*wave(v.t*0.8))
	for i := range 2 {
		c.value(240, 232+58*i, 56, tech, s[i].heat(), orDash(s[i].temp))
	}
	// the open quarter holds the numbers
	c.entry(34, 172, 160, 24, tech, s[0].col, "CPU", ghz(v.facts[factCPUClock]), "GHz")
	c.entry(24, 162, 192, 24, tech, s[1].col, "GPU", ghz(v.facts[factClock]), "GHz")
	c.fact(v, 18, 152, 224, 24, tech, gray, factPower)
}

func (c *canvas) meterFace(x, y, w, h int, name, unit string, marks [3]string) {
	c.round(x, y, w, h, 8, hex(0x23262D))
	c.round(x+5, y+5, w-10, h-37, 4, hex(0xEFE9D8))
	cx, cy := x+w/2, y+h-16
	black := hex(0x1C1C1C)
	r := float64(h) - 58
	c.arc(float64(cx), float64(cy), r, 2, -50, 100, black)
	c.arc(float64(cx), float64(cy), r+4, 6, 30, 20, red)
	for i := range 21 {
		a := -50 + 5*float64(i)
		long := 6.0
		if i%5 == 0 {
			long = 12
		}
		x0, y0 := polar(cx, cy, r, a)
		x1, y1 := polar(cx, cy, r+long, a)
		c.stick(x0, y0, x1, y1, 2, 2, black)
	}
	c.textAt(x+12, cy-28, 22, tech, black, marks[0])
	c.text(cx, y+28, 22, tech, black, marks[1])
	c.textAt(x+w-10-c.measure(tech, 22, marks[2]), cy-28, 22, tech, black, marks[2])
	c.text(cx, cy-40, 22, tech, black, unit)
	c.textAt(x+10, y+h-9, 23, tech, hex(0xD8D2C0), name)
}

func (c *canvas) meterNeedle(x, y, w, h, level int, value string) {
	cx, cy := x+w/2, y+h-16
	r := float64(h) - 54
	a := -50 + 0.1*float64(level)
	x1, y1 := polar(cx, cy, r, a)
	x0, y0 := polar(cx, cy, 22, a)
	c.stick(x0, y0, x1, y1, 4, 2, hex(0xB01818))
	c.textRight(x+w-10, y+h-8, 26, tech, white, value)
}

func drawPanelMeters(c *canvas, v *view) {
	const w, h = 176, 138
	names, units := [4]string{"CPU", "GPU", "CPU", "GPU"}, [4]string{"LOAD", "LOAD", "TEMP", "WATT"}
	percent := [3]string{"0", "50", "100"}
	watts := percent
	if most := int(v.facts[factPowerLimit]); most > 0 {
		watts = [3]string{"0", strconv.Itoa(most / 2), strconv.Itoa(most)}
	}
	place := func(i int) (int, int) { return 60 + 184*(i%2), 98 + 144*(i/2) }
	c.still(func() {
		c.disc(240, 240, 240, hex(0x4A5058))
		c.disc(240, 240, 234, hex(0x565D66))
		for i := range names {
			x, y := place(i)
			c.meterFace(x, y, w, h, names[i], units[i], [4][3]string{percent, percent, percent, watts}[i])
		}
		c.round(124, 34, 232, 58, 6, hex(0x14171B))
		c.round(124, 388, 232, 58, 6, hex(0x14171B))
	})
	temp := 0
	if v.cpuTemp != "" {
		temp = 200 + v.cpuTempLevel*8/10
	}
	levels := [4]int{v.cpuLoadLevel, v.gpuLoadLevel, temp, v.ratio(factPower, factPowerLimit)}
	values := [4]string{orDash(v.cpuLoad), orDash(v.gpuLoad), orDash(v.cpuTemp), number(v.facts[factPower], "W")}
	for i := range names {
		x, y := place(i)
		c.meterNeedle(x, y, w, h, levels[i], values[i])
	}
	led := hex(0xFF5A3C)
	c.entry(140, 340, 57, 24, tech, led, "CPU", ghz(v.facts[factCPUClock]), "GHz")
	c.entry(134, 346, 84, 24, tech, led, "GPU", orDash(v.gpuTemp)+"  "+ghz(v.facts[factClock]), "GHz")
	c.fact(v, 134, 346, 414, 24, tech, led, factRAMUsed)
	c.fact(v, 140, 340, 440, 24, tech, led, factVRAMUsed)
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
		c.text(240, y-26, 26, tech, glow, s.name)
		c.textAt(211, y+8, 24, tech, gray, "°C")
		c.textAt(250, y+8, 24, tech, gray, "%")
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
	c.text(150, 424, 26, tech, glow, "GHz")
	c.text(336, 424, 26, tech, glow, "WATT")
}

func drawLEDWall(c *canvas, v *view) {
	rows := []struct {
		name, value string
		level       int
	}{
		{"CPU", orDash(v.cpuLoad), v.cpuLoadLevel}, {"GPU", orDash(v.gpuLoad), v.gpuLoadLevel}, {"CPU", orDash(v.cpuTemp), v.cpuTempLevel}, {"GPU", orDash(v.gpuTemp), v.gpuTempLevel},
		{"PWR", number(v.facts[factPower], "W"), v.ratio(factPower, factPowerLimit)}, {"RAM", number(v.facts[factRAM], "%"), v.part(factRAM)}, {"VRAM", number(v.facts[factVRAM], "%"), v.part(factVRAM)},
		{"DISK", number(v.facts[factBusy], "%"), v.part(factBusy)},
	}
	for i, r := range rows {
		y := 52 + 48*i
		half := min(chord(y), chord(y+34)) - 2
		x := 240 - half
		c.textAt(x, y+27, 26, tech, gray, r.name)
		c.textRight(240+half, y+29, 32, tech, white, r.value)
		w := 2*half - 68 - 80
		c.leds(x+68, y+1, w, 32, w/10, r.level, traffic)
	}
}

func drawAnnunciator(c *canvas, v *view) {
	alarms := v.alarms()
	for i, a := range alarms {
		const w, h = 94, 60
		x, y := 49+96*(i%4), 116+62*(i/4)
		col := a.color()
		back, text := scale(col, 11, 100), scale(col, 60, 100)
		if a.state > 0 {
			back, text = col, rgb(12, 12, 12)
			c.glow(float64(x+w/2), float64(y+h/2), 74, col, 0.4)
		}
		c.round(x, y, w, h, 5, hex(0x343A44))
		c.round(x+2, y+2, w-4, h-4, 4, back)
		first, second, two := strings.Cut(a.name, " ")
		if two {
			c.text(x+w/2, y+26, 24, tech, text, first)
			c.text(x+w/2, y+50, 24, tech, text, second)
		} else {
			c.text(x+w/2, y+39, 24, tech, text, first)
		}
	}
	name, col := v.alert()
	c.liveText(240, 58, 30, tech, col, name)
	for i, s := range c.sides(v) {
		c.liveText(150+180*i, 100, 25, tech, s.col, s.name+" "+orDash(s.temp)+" "+orDash(s.load))
	}
	c.fact(v, 90, 230, 396, 24, tech, gray, factRAM)
	c.fact(v, 250, 390, 396, 24, tech, gray, factVRAM)
	c.fact(v, 170, 310, 430, 24, tech, gray, factPower)
}
