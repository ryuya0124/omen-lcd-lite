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
	{"cockpit", gear, "コックピット", "4つの針の計器と警告灯、時刻", usesBoth | usesClock | pages, allFacts, drawCockpit},
	{"fighter", gear, "戦闘機HUD", "左右の枠がCPUとGPUのクロック。傾きは負荷の差", usesBoth | animated | pages, watched | cpuMore | gpuMore, drawFighter},
	{"race", gear, "レーシングダッシュ", "回転灯がCPU、ギアがGPUの電力状態", usesBoth | pages, allFacts, drawRace},
	{"tacho", gear, "タコメーター", "針がCPUの実クロック。温度と使用率を交互に表示", usesBoth | pages, cpuMore | gpuMore, drawTacho},
	{"titan", gear, "重装リング", "6項目の太い目盛りと中央の温度", usesBoth | pages, allFacts, drawTitan},
	{"core-reactor", gear, "炉心", "4本のリングが光る炉心", usesBoth | animated | pages, allFacts, drawCoreReactor},
	{"panel-meters", gear, "工業用メーター", "白い文字盤の大きな針メーター2つ", usesBoth | pages, allFacts, drawPanelMeters},
	{"nixie", gear, "ニキシー管", "放電管の数字で温度と使用率", usesBoth | animated | pages, factMask(factCPUClock, factPower, factClock), drawNixie},
	{"led-wall", gear, "LEDウォール", "5項目のLEDバー", usesBoth | pages, allFacts, drawLEDWall},
	{"annunciator", gear, "警告灯パネル", "高温・電力制限・メモリ不足などを9個の灯で警告", usesBoth | pages, watched, drawAnnunciator},
	{"command", gear, "司令室", "2つのグラフと、切り替わる2つの針", usesBoth | usesHistory | usesClock | pages, allFacts, drawCommand},
	{"cyber", gear, "サイバーHUD", "斜めのゲージ4本と走査線", usesBoth | animated | pages, allFacts, drawCyber},
	{"telemetry", gear, "テレメトリー", "20項目を太いバー5本ずつで表示", usesBoth | pages, allFacts, drawTelemetry},
	{"timeline", gear, "積層タイムライン", "使用率と温度の推移を4段で表示", usesBoth | usesHistory | pages, allFacts, drawTimeline},
	{"lab-scope", gear, "4現象オシロ", "使用率・温度・電力の4本の波形", usesBoth | usesHistory | pages, gpuMore, drawLabScope},
	{"vitals", gear, "バイタルモニター", "心電図のような波形。忙しいほど脈が速い", usesBoth | animated | pages, allFacts, drawVitals},
	{"terminal", gear, "ターミナル", "スレッド別のバーと動いているプログラム", usesBoth | usesCores | usesTop | pages, memMore | cpuMore, drawTerminal},
	{"console", gear, "コンソール", "CPU・GPUのグラフとプログラムのバー", usesBoth | usesHistory | usesTop | pages, allFacts, drawConsole},
	{"processes", gear, "プログラム順位", "CPUをよく使うプログラム上位4つ", usesBoth | usesTop | pages, cpuMore | ramFacts, drawProcesses},
	{"spider", gear, "6軸チャート", "CPU・GPU・メモリ・VRAM・電力・ドライブの偏り", usesBoth | pages, allFacts, drawSpider},
	{"sonar", gear, "ソナー", "スレッドごとの負荷を走査線が照らす", usesBoth | usesCores | animated | pages, cpuMore, drawSonar},
	{"honeycomb", gear, "ハニカムコア", "スレッドごとの六角形が熱を帯びる", usesBoth | usesCores | pages, memMore, drawHoneycomb},
	{"core-map", gear, "コアのヒートマップ", "スレッド別の使用率を時間の流れで表示", usesBoth | usesHistory | usesCores | pages, cpuMore, drawCoreMap},
	{"core-tower", gear, "コアタワー", "スレッドごとのLEDの塔", usesBoth | usesCores | pages, cpuMore, drawCoreTower},
	{"cpu-lab", gear, "CPU解析", "グラフと2つの針。割り込みや切り替え回数まで", usesBoth | usesHistory | pages, cpuMore | memMore, drawCPULab},
	{"gpu-lab", gear, "GPU解析", "グラフと2つの針。電力・VRAM・動画処理まで", usesBoth | usesHistory | pages, gpuMore | vramFacts, drawGPULab},
	{"memory-map", gear, "メモリマップ", "使用中・キャッシュ・空きをマス目で表示", pages, memMore | factMask(factMemLoad), drawMemoryMap},
	{"storage", gear, "ストレージ監視", "読み書きの速さ・回数・待ち・温度", usesHistory | pages, ioFacts | diskFacts | driveFacts, drawStorage},
	{"net-ops", gear, "通信監視", "送受信の推移・累計・回線速度", usesHistory | pages, netMore, drawNetOps},
	{"circuit", gear, "基板", "配線を流れる光が通信や読み書きを表す", usesBoth | animated | pages, allFacts, drawCircuit},
	{"plant", gear, "発電所", "電力と熱の流れを配管図で表示", usesBoth | animated | pages, allFacts, drawPlant},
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

// chord is half the visible width of the round screen at a height.
func chord(y int) int {
	d := float64(y - 240)
	return int(math.Sqrt(max(232*232-d*d, 0)))
}

func (c *canvas) left(x, y, size int, w weight, col rgba, s string) {
	c.live(spot{x, y, size, 5}, x, y, size, w, col, s)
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

// alert is the worst alarm in words, or nothing.
func (v *view) alert() (string, rgba) {
	worst := alarm{}
	for _, a := range v.alarms() {
		if a.state > worst.state {
			worst = a
		}
	}
	return worst.name, worst.color()
}

// tellable is the width of the round screen that a line of text can use.
func tellable(y, size int) int { return 2*min(chord(y), chord(y-size*7/10)) - 6 }

// say writes a name, a number and its unit as one centered line.
func (c *canvas) say(x, y, size, room int, w weight, name rgba, n, value, unit string) {
	small, gap := 0, 0
	for ; ; size-- {
		small, gap = max(size*6/10, unitText), size/5
		width := c.measure(w, size, value)
		if n != "" {
			width += c.measure(w, size, n) + gap
		}
		if unit != "" {
			width += c.measure(w, small, unit) + gap
		}
		if width <= room {
			break
		}
		if size <= smallText {
			if unit == "" {
				break
			}
			unit = ""
			size++
		}
	}
	list := make([]part, 0, 3)
	if n != "" {
		list = append(list, part{size, w, name, n})
	}
	list = append(list, part{size, w, white, value})
	if unit != "" {
		list = append(list, part{small, w, gray, unit})
	}
	c.parts(x, y, gap, list...)
}

// ticker shows one of the facts, and another one every few seconds. That keeps
// the letters large enough to read from a distance.
func (c *canvas) ticker(v *view, y, size int, name rgba, list ...fact) {
	n, value, unit := v.tell(list[v.page%len(list)])
	c.say(240, y, size, tellable(y, size), tech, name, n, value, unit)
}

// status shows the worst alarm, or facts while everything is normal.
func (c *canvas) status(v *view, y, size int, name rgba, list ...fact) {
	text, col := v.alert()
	if text == "" {
		c.ticker(v, y, size, name, list...)
		return
	}
	if c.measure(tech, size, text) > tellable(y, size) {
		text, _, _ = strings.Cut(text, " ")
	}
	c.liveText(240, y, size, tech, col, text)
}

// temperature and usage write the number of a side, smaller where it is narrow.
func (c *canvas) temperature(s *side, x, y, size, room int, w weight) {
	t := orDash(s.temp)
	c.value(x, y, c.fit(size, room, w, t), w, s.heat(), t)
}

func (c *canvas) usage(s *side, x, y, size, room int, w weight) {
	t := orDash(s.load)
	c.value(x, y, c.fit(size, room, w, t), w, white, t)
}

// short text that fits into a width
func (c *canvas) clip(w weight, size, room int, s string) string {
	r := []rune(s)
	for n := len(r); n > 1; n-- {
		if t := cut(s, n); c.measure(w, size, t) <= room {
			return t
		}
	}
	if c.selection != nil && len(r) > 1 {
		return "…"
	}
	return s
}

func cut(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return s
}

func drawCockpit(c *canvas, v *view) {
	places := [4][2]int{{138, 146}, {342, 146}, {138, 336}, {342, 336}}
	cols := [4]rgba{c.cpu, c.gpu, ramColor, amber}
	const r = 92
	c.still(func() {
		c.disc(240, 240, 240, hex(0x14171D))
		for i, p := range places {
			fx, fy := float64(p[0]), float64(p[1])
			c.disc(fx, fy, r, hex(0x3A404C))
			c.disc(fx, fy, r-3, hex(0x0C0E13))
			for k := range 11 {
				a := -135 + 27*float64(k)
				x0, y0 := polar(p[0], p[1], r-6, a)
				x1, y1 := polar(p[0], p[1], r-18+float64(k%2)*5, a)
				shade := gray
				if k >= 9 {
					shade = red
				}
				c.stick(x0, y0, x1, y1, 4, 4, shade)
			}
			c.text(p[0], p[1]-18, 38, tech, cols[i], []string{"CPU", "GPU", "RAM", "PWR"}[i])
		}
	})
	levels := [4]int{v.cpuLoadLevel, v.gpuLoadLevel, v.part(factRAM), v.ratio(factPower, factPowerLimit)}
	texts := [4]string{orDash(v.cpuTemp), orDash(v.gpuTemp), number(v.facts[factRAM], "%"), number(v.facts[factPower], "")}
	for i, p := range places {
		c.value(p[0], p[1]+62, c.fit(62, 116, tech, texts[i]), tech, white, texts[i])
		c.needle(float64(p[0]), float64(p[1]), r-14, 8, -135+0.27*float64(levels[i]), cols[i])
		c.disc(float64(p[0]), float64(p[1]), 8, hex(0x8890A0))
	}
	c.liveText(240, 50, 40, tech, white, v.clock)
	c.status(v, 460, 38, gray, factDiskTemp)
	for i, a := range v.alarms() { // lamps between the instruments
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

func drawFighter(c *canvas, v *view) {
	green := mix(c.gpu, hex(0x3CFF78), 0.55)
	tilt := float64(v.cpuLoadLevel-v.gpuLoadLevel) / 1000 * 32
	c.wash(hex(0x07131E), hex(0x101208))
	climb := 14 * wave(v.t*0.05)
	c.at(240, 240+climb, 1, tilt).poly(-340, 0, 340, 0, 340, 400, -340, 400).fill(hex(0x161309))
	c.at(240, 240+climb, 1, tilt).poly(-84, -1, -34, -1, -34, 2, -84, 2).poly(34, -1, 84, -1, 84, 2, 34, 2).fill(green)
	for i := -1; i <= 1; i += 2 {
		y := float64(38 * i)
		c.at(240, 240+climb, 1, tilt).poly(-58, y, -26, y, -26, y+2, -58, y+2).poly(26, y, 58, y, 58, y+2, 26, y+2).fill(scale(green, 55, 100))
	}
	c.at(240, 240, 1, 0).poly(-26, 0, -9, 0, 0, 11, 9, 0, 26, 0, 26, 3, 10, 3, 0, 15, -10, 3, -26, 3).fill(white)
	for i, f := range [2]fact{factCPUClock, factClock} {
		x, bx, dir := []int{26, 454}[i], []int{26, 336}[i], 1-2*i
		c.rect(x, 172, 2, 136, scale(green, 40, 100))
		// the scale moves behind the box with the value
		if value := v.smooth[f]; value >= 0 {
			for k := -3; k <= 3; k++ {
				y := 240 + int(22*(float64(k)+frac(value/200)))
				c.rect(min(x, x+dir*20), y, 20, 3, scale(green, 70, 100))
			}
		}
		c.rect(bx, 212, 118, 56, hex(0x040806))
		c.box(bx, 212, 118, 56, green)
		c.liveText(bx+59, 257, 48, tech, white, ghz(v.facts[f]))
	}
	for i, s := range c.sides(v) {
		x := []int{158, 322}[i]
		c.temperature(&s, x, 104, 74, 150, tech)
		c.text(x-40, 154, 38, tech, green, s.name)
		c.leds(x-2, 128, 72, 26, 9, s.loadLevel, plainColor(green))
	}
	c.at(240, 40, 1, 0).poly(-10, 0, 10, 0, 0, 13).fill(green)
	c.leds(100, 336, 280, 26, 28, v.level(factPower), plainColor(green))
	c.status(v, 412, 54, green, factPower, factVRAM, factFanRPM, factDiskTemp)
}

func drawRace(c *canvas, v *view) {
	n := 17
	for i := range n {
		at := float64(i) / float64(n-1)
		x, y := polar(240, 240, 222, -66+132*at)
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
	state := "N"
	if v.facts[factPState] >= 0 {
		state = number(v.facts[factPState], "")
	}
	c.round(190, 54, 100, 150, 14, hex(0x15181F))
	c.liveText(240, 178, 138, tech, white, state)
	for i, s := range c.sides(v) {
		x := []int{122, 358}[i]
		c.text(x, 128, 40, tech, s.col, s.name)
		c.temperature(&s, x, 192, 70, 126, tech)
	}
	c.rect(20, 212, 440, 2, hex(0x303642))
	for i, b := range [2]struct {
		name, value string
		level       int
	}{{"GPU", orDash(v.gpuLoad), v.gpuLoadLevel}, {"PWR", number(v.facts[factPower], "W"), v.ratio(factPower, factPowerLimit)}} {
		y := 224 + 56*i
		c.textAt(18+4*i, y+36, 40, tech, gray, b.name)
		c.leds(118, y, 214, 44, 20, b.level, traffic)
		c.textRight(462-6*i, y+38, 48, tech, white, b.value)
	}
	c.textAt(48, 336+36, 40, tech, gray, "RAM")
	c.leds(138, 336, 186, 44, 17, v.part(factRAM), traffic)
	c.textRight(436, 336+38, 48, tech, white, number(v.facts[factRAM], "%"))
	c.ticker(v, 432, 48, amber, factCPUClock, factClock, factFanRPM)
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
				x, y := polar(240, 240, 174, a)
				c.text(int(x), int(y)+16, 48, tech, white, strconv.Itoa(i/10))
			}
		}
		c.text(240, 134, 38, tech, gray, "GHz")
	})
	c.liveText(240, 204, 80, tech, white, ghz(v.facts[factCPUClock]))
	for i, s := range c.sides(v) {
		y := 324 + 58*i
		text := orDash(s.temp)
		if v.page%2 == 1 {
			text = orDash(s.load)
		}
		c.textAt(150, y-6, 40, tech, s.col, s.name)
		c.value(282, y, c.fit(62, 108, tech, text), tech, []rgba{s.heat(), white}[v.page%2], text)
	}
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
			c.arc(240, 240, 226, 22, start+4.5*float64(k), 3.6, col)
		}
		x, y := polar(240, 240, 158, start+27)
		c.text(int(x), int(y)-6, 38, tech, m.col, m.name)
		c.liveText(int(x), int(y)+30, 44, tech, white, m.value)
	}
	for i, col := range []rgba{hex(0x2A2F3A), hex(0x0B0D11)} {
		c.at(240, 240, 88-3*float64(i), 0).poly(-0.5, -0.866, 0.5, -0.866, 1, 0, 0.5, 0.866, -0.5, 0.866, -1, 0).fill(col)
	}
	for i := range s {
		c.temperature(&s[i], 240, 232+58*i, 62, 116, tech)
		c.rect(190, 236+2*i, 100, 2, s[i].col)
	}
}

func drawCoreReactor(c *canvas, v *view) {
	s := c.sides(v)
	for i, m := range [4]struct {
		name  string
		level int
		col   rgba
	}{
		{"CPU", v.cpuLoadLevel, s[0].col}, {"GPU", v.gpuLoadLevel, s[1].col}, {"RAM", v.part(factRAM), ramColor}, {"PWR", v.ratio(factPower, factPowerLimit), amber},
	} {
		r := float64(213 - 33*i)
		c.gauge(ringKey{240, 240, int(r), 25, 0, 270}, m.level, scale(m.col, 14, 100), false, func(at float64) rgba {
			return scale(m.col, 55+int(45*at*1000/float64(max(m.level, 1))), 100)
		})
		// a spark runs along the lit part
		at := frac(v.spin[i%2]*(0.5+0.125*float64(i)) + rnd(i, 3))
		if m.level > 20 {
			x, y := polar(240, 240, r, 270*at*float64(m.level)/1000)
			c.glow(x, y, 26, m.col, 0.9)
			c.disc(x, y, 6, white)
		}
		base := 240 - int(r) + 14
		if c.selection != nil {
			base += 5
		}
		c.textRight(236, base, 38, tech, m.col, m.name)
	}
	heat := float64(v.gpuLoadLevel+v.cpuLoadLevel) / 2000
	c.glow(240, 240, 104, mix(c.gpu, c.cpu, heat), 0.35+0.4*heat+0.08*wave(v.t*0.8))
	for i := range s {
		c.temperature(&s[i], 244, 234+62*i, 68, 150, tech)
	}
	// the open quarter holds the numbers
	name, value, _ := v.tell([]fact{factCPUClock, factClock, factPower, factDiskTemp}[v.page%4])
	c.liveText(92, 182, 38, tech, gray, name)
	c.liveText(92, 228, 52, tech, white, value)
}

func drawPanelMeters(c *canvas, v *view) {
	const x, w, h, r = 92, 296, 190, 100.0
	black := hex(0x1C1C1C)
	c.still(func() {
		c.disc(240, 240, 240, hex(0x4A5058))
		c.disc(240, 240, 234, hex(0x565D66))
		for i := range 2 {
			y := 44 + 202*i
			c.round(x, y, w, h, 12, hex(0x23262D))
			c.round(x+7, y+7, w-14, 122, 6, hex(0xEFE9D8))
			cx, cy := 240, y+122
			c.arc(240, float64(cy), r, 3, -60, 120, black)
			c.arc(240, float64(cy), r-6, 9, 36, 24, red)
			for k := range 21 {
				a := -60 + 6*float64(k)
				long := 7.0
				if k%5 == 0 {
					long = 14
				}
				x0, y0 := polar(cx, cy, r, a)
				x1, y1 := polar(cx, cy, r-long, a)
				c.stick(x0, y0, x1, y1, 3, 3, black)
			}
		}
	})
	for i, s := range c.sides(v) {
		y := 44 + 202*i
		level, what, value := s.loadLevel, "LOAD", orDash(s.load)
		switch v.page % 3 {
		case 1:
			level, what, value = 0, "TEMP", orDash(s.temp)
			if s.temp != "" {
				level = 200 + s.tempLevel*8/10
			}
		case 2:
			level, what, value = int(max(v.smooth[factCPUClock], 0)/6), "GHz", ghz(v.facts[factCPUClock])
			if i == 1 {
				level, what, value = v.ratio(factPower, factPowerLimit), "WATT", number(v.facts[factPower], "")
			}
		}
		c.liveText(240, y+98, 38, tech, black, what)
		a := -60 + 120*c.ease(spot{i, 0, 0, 43}, float64(min(level, 1000))/1000)
		x0, y0 := polar(240, y+122, 14, a)
		x1, y1 := polar(240, y+122, r-3, a)
		c.stick(x0, y0, x1, y1, 7, 3, hex(0xB01818))
		labelSize, valueSize := c.fitRow(w-46, tech, s.name, 48, value, 64)
		c.textAt(x+18, y+178, labelSize, tech, s.col, s.name)
		c.textRight(x+w-18, y+181, valueSize, tech, white, value)
	}
}

func drawNixie(c *canvas, v *view) {
	c.wash(hex(0x0C0806), hex(0x1A100A))
	glow := hex(0xFF7A2A)
	size := c.digitSize(84, 44, light)
	tube := func(x, y int, d byte) {
		c.round(x-25, y-82, 50, 106, 23, hex(0x3A3028))
		c.round(x-23, y-80, 46, 102, 21, hex(0x140D0A))
		for i := range 6 {
			c.rect(x-19, y-66+15*i, 38, 1, hex(0x2A1E17))
		}
		flicker := 0.36 + 0.05*wave(v.t*0.9+rnd(x, y))
		if d == ' ' || d == '-' {
			flicker = 0.08
		}
		c.glow(float64(x), float64(y)-30, 46, glow, flicker)
		c.live(spot{x, y, size, 0}, x-c.measure(light, size, string(d))/2, y-(84-size)*7/20, size, light, hex(0xFFD8A0), string(d))
		c.rect(x-15, y+22, 30, 7, hex(0x5A4A3A))
	}
	digits := func(s string) string {
		s = strings.TrimRight(s, "°%")
		return strings.Repeat(" ", max(2-len(s), 0)) + s
	}
	for i, s := range c.sides(v) {
		y := 170 + 130*i
		temp := digits(orDash(s.temp))
		for k, d := range []byte(temp) {
			tube(174-52*(len(temp)-1-k), y, d)
		}
		for k, d := range []byte(digits(orDash(s.load))) {
			tube(306+52*k, y, d)
		}
		c.text(240, y-38, 38, tech, glow, s.name)
		c.textAt(206, y-2, 28, tech, gray, "°C")
		c.textAt(252, y-2, 28, tech, gray, "%")
	}
	c.ticker(v, 392, 58, glow, factCPUClock, factPower, factClock)
}

func drawLEDWall(c *canvas, v *view) {
	for i, r := range [5]struct {
		name, value string
		level       int
	}{
		{"CPU", orDash(v.cpuLoad), v.cpuLoadLevel}, {"CPU", orDash(v.cpuTemp), v.cpuTempLevel},
		{"GPU", orDash(v.gpuLoad), v.gpuLoadLevel}, {"GPU", orDash(v.gpuTemp), v.gpuTempLevel},
		{"PWR", number(v.facts[factPower], "W"), v.ratio(factPower, factPowerLimit)},
	} {
		y := 58 + 76*i
		half := min(chord(y), chord(y+50)) - 2
		x := 240 - half
		c.textAt(x, y+40, 42, tech, gray, r.name)
		value := c.measure(tech, 60, r.value)
		c.textRight(240+half, y+46, 60, tech, white, r.value)
		if w := 2*half - 96 - max(value, 104) - 12; w > 20 {
			c.leds(x+94, y+2, w, 48, max(w/11, 3), r.level, traffic)
		}
	}
	c.status(v, 456, 38, gray, factDiskTemp)
}

func drawAnnunciator(c *canvas, v *view) {
	alarms := v.alarms()
	for i, g := range [9]struct {
		name string
		from []int
	}{
		{"CPU", []int{0, 4}}, {"GPU", []int{1, 5}}, {"HEAT", []int{3}},
		{"PWR", []int{6, 7}}, {"RAM", []int{8, 10}}, {"VRAM", []int{9}},
		{"FAN", []int{11}}, {"DISK", []int{2, 12, 13, 14}}, {"DPC", []int{15}},
	} {
		const w, h = 134, 72
		x, y := 36+137*(i%3), 116+76*(i/3)
		worst := alarm{}
		for _, k := range g.from {
			worst.state = max(worst.state, alarms[k].state)
		}
		col := worst.color()
		back, text := scale(col, 11, 100), scale(col, 75, 100)
		if worst.state > 0 {
			back, text = col, rgb(12, 12, 12)
			c.glow(float64(x+w/2), float64(y+h/2), 84, col, 0.4)
		}
		c.round(x, y, w, h, 6, hex(0x343A44))
		c.round(x+2, y+2, w-4, h-4, 5, back)
		c.text(x+w/2, y+53, 48, tech, text, g.name)
	}
	if text, col := v.alert(); text == "" {
		c.text(240, 94, 48, tech, hex(0x3CE07A), "NORMAL")
	} else {
		c.liveText(240, 94, 48, tech, col, text)
	}
	for i, s := range c.sides(v) {
		c.temperature(&s, 166+148*i, 408, 70, 130, tech)
		c.rect(126+148*i, 418, 80, 4, s.col)
	}
}
