package main

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"time"
)

// What a template shows. Changes in anything else do not cause a new picture.
const (
	usesTemp = 1 << iota
	usesLoad
	usesClock
	usesSeconds
	usesHistory
	usesCores
	usesTop  // the busiest programs
	animated // moves all the time when the rate allows it
	pages    // shows other values every few seconds
	photo    // draws on the picture of the user

	usesBoth = usesTemp | usesLoad
)

const historySize = 96

// pageSeconds is how long a value stays where several take turns.
const pageSeconds = 4

// view is everything a template can draw. Equal views give equal pictures.
type view struct {
	cpuTemp, cpuLoad, gpuTemp, gpuLoad string
	// Gauge positions, 0-1000. Temperatures map 20-100 degrees.
	cpuTempLevel, cpuLoadLevel, gpuTempLevel, gpuLoadLevel int

	clock, date string
	day         time.Time // midnight
	seconds     float64   // of the day, with a fraction in animated templates

	facts, smooth facts // smooth ones follow slowly
	cores         [maxCores]uint8
	threads       int
	top           [topCount]process
	history       *history

	variant int // of the colors, from 0
	page    int // counts up every few seconds

	t    float64    // seconds, for animation
	spin [2]float64 // turns that go faster with the load of the CPU and the GPU
}

type template struct {
	ID          string
	Category    string
	Name        string
	Description string
	uses        int
	facts       fact // bit mask
	draw        func(*canvas, *view)
}

func (t *template) is(flag int) bool { return t.uses&flag != 0 }

// MarshalJSON describes the template for the settings window.
func (t template) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]any{
		"id": t.ID, "category": t.Category, "name": t.Name, "description": t.Description,
		"animated": t.is(animated), "photo": t.is(photo), "variants": variants[t.ID],
	})
}

const (
	cool   = "かっこいい"
	cute   = "かわいい"
	info   = "情報たっぷり"
	clocks = "時計"
	simple = "シンプル"
	photos = "画像"
	omen   = "純正風"
)

func factMask(list ...fact) (m fact) {
	for _, f := range list {
		m |= 1 << f
	}
	return m
}

var (
	ramFacts  = factMask(factRAM, factRAMUsed, factRAMTotal)
	vramFacts = factMask(factVRAM, factVRAMUsed, factVRAMTotal)
	netFacts  = factMask(factDown, factUp)
	diskFacts = factMask(factDisk, factDiskFree, factDiskTotal)

	// gauged facts move gauges, which follow slowly. The others change at once,
	// so that they cause a single new picture.
	gauged = driveFacts | factMask(factRAM, factRAMUsed, factVRAM, factVRAMUsed, factPower, factClock, factFan, factDisk, factCPUClock, factCommit, factBusy, factMemLoad)
)

var templates = slices.Concat(ownTemplates, carTemplates, gearTemplates, omenTemplates)

var ownTemplates = []template{
	{"dual", simple, "CPU / GPU", "温度と使用率を左右に並べる標準表示", usesBoth, 0, drawDual},
	{"minimal", simple, "ミニマル", "使用率だけの静かな表示", usesLoad, 0, drawMinimal},
	{"rings", simple, "二重リング", "使用率のリングと温度", usesBoth, 0, drawRings},
	{"thin", simple, "細い弧", "細い弧と細い数字", usesBoth, 0, drawThin},
	{"dots", simple, "ドット", "10個の点で使用率を表示", usesBoth, 0, drawDots},
	{"big-temp", simple, "温度を大きく", "CPUとGPUの温度だけを大きく表示", usesTemp, 0, drawBigTemp},
	{"focus-cpu", simple, "CPUだけ", "CPUを1つの大きなメーターで表示", usesBoth, 0, drawFocusCPU},
	{"focus-gpu", simple, "GPUだけ", "GPUを1つの大きなメーターで表示", usesBoth, 0, drawFocusGPU},
	{"text", simple, "文字だけ", "4つの値を文字だけで表示", usesBoth, 0, drawText},

	{"neon", cool, "ネオン", "光が走る二重のリング", usesBoth | animated, 0, drawNeon},
	{"hud", cool, "HUD", "回転する照準と計器", usesBoth | animated, 0, drawHUD},
	{"speed", cool, "スピードメーター", "針がCPU、内側の弧がGPU", usesBoth, 0, drawSpeed},
	{"twin", cool, "ツインメーター", "CPUとGPUの針を並べた計器盤", usesBoth, 0, drawTwin},
	{"reactor", cool, "リアクター", "使用率が高いほど速く回り、強く光る", usesBoth | animated, 0, drawReactor},
	{"turbine", cool, "タービン", "CPU使用率で羽根が速く回る", usesBoth | animated, 0, drawTurbine},
	{"radar", cool, "レーダー", "走査線が使用率の点を照らす", usesBoth | animated, 0, drawRadar},
	{"matrix", cool, "デジタルレイン", "流れ落ちる文字と数値", usesBoth | animated, 0, drawMatrix},
	{"warp", cool, "ワープ", "使用率が高いほど速く進む星空", usesBoth | animated, 0, drawWarp},
	{"orbit", cool, "オービット", "使用率で速さが変わる2つの惑星", usesBoth | animated, 0, drawOrbit},
	{"equalizer", cool, "イコライザー", "円形に並んで踊るバー", usesBoth | animated, 0, drawEqualizer},
	{"scope", cool, "オシロスコープ", "使用率で振れ幅が変わる波形", usesBoth | animated, 0, drawScope},
	{"hex", cool, "ヘックス", "使用率の分だけ六角形が光る", usesBoth | animated, 0, drawHex},
	{"flame", cool, "ファイア", "温度が高いほど大きくなる炎", usesBoth | animated, 0, drawFlame},
	{"liquid", cool, "リキッド", "使用率の高さまで満ちる液体", usesBoth | animated, 0, drawLiquid},
	{"rainbow", cool, "レインボー", "色が回るリング", usesBoth | animated, 0, drawRainbow},
	{"ticks", cool, "目盛りメーター", "左右の目盛りが使用率、中央が温度", usesBoth, 0, drawTicks},

	{"cat", cute, "ねこ", "まばたきするねこ。熱いと汗をかく", usesBoth | pages | animated, 0, face(cat)},
	{"dog", cute, "いぬ", "たれ耳のいぬ。忙しいと舌を出す", usesBoth | pages | animated, 0, face(dog)},
	{"rabbit", cute, "うさぎ", "耳がゆれるうさぎ", usesBoth | pages | animated, 0, face(rabbit)},
	{"bear", cute, "くま", "のんびりしたくま", usesBoth | pages | animated, 0, face(bear)},
	{"panda", cute, "パンダ", "白黒のパンダ", usesBoth | pages | animated, 0, face(panda)},
	{"fox", cute, "きつね", "ほっぺの白いきつね", usesBoth | pages | animated, 0, face(fox)},
	{"penguin", cute, "ペンギン", "涼しげなペンギン", usesBoth | pages | animated, 0, face(penguin)},
	{"chick", cute, "ひよこ", "黄色いひよこ", usesBoth | pages | animated, 0, face(chick)},
	{"frog", cute, "かえる", "雨の日のかえる", usesBoth | pages | animated, 0, face(frog)},
	{"ghost", cute, "おばけ", "ふわふわ浮かぶおばけ", usesBoth | pages | animated, 0, drawGhost},
	{"mochi", cute, "もち", "忙しいほどよくはねるもち", usesBoth | pages | animated, 0, drawMochi},
	{"hearts", cute, "ハート", "使用率の分だけ満ちて、鼓動するハート", usesBoth | pages | animated, 0, drawHearts},
	{"moon", cute, "おやすみムーン", "星がまたたく夜空と月", usesBoth | pages | animated, 0, drawMoon},
	{"aquarium", cute, "すいそう", "使用率で水位が変わり、魚が泳ぐ", usesBoth | pages | animated, 0, drawAquarium},
	{"sakura", cute, "さくら", "花びらが舞う", usesBoth | animated, 0, drawSakura},
	{"flower", cute, "おはな", "使用率の分だけ花びらが色づく", usesBoth | pages | animated, 0, drawFlower},
	{"cafe", cute, "カフェ", "温度が高いほど湯気が出るカップ", usesBoth | pages | animated, 0, drawCafe},
	{"snowman", cute, "ゆきだるま", "雪の中のゆきだるま", usesBoth | pages | animated, 0, drawSnowman},
	{"pastel", cute, "にじ", "パステルカラーの虹がメーター", usesBoth | pages, 0, drawPastel},

	{"overview", info, "4項目", "CPU・GPU・メモリ・VRAMの使用率", usesBoth | pages, ramFacts | vramFacts, drawOverview},
	{"quad-rings", info, "4連リング", "CPU・GPU・メモリ・VRAMのリング", usesLoad | pages, ramFacts | vramFacts, drawQuadRings},
	{"tiles", info, "タイル", "6枚のタイルが値の高さまで満ちる", usesBoth, ramFacts | vramFacts | netFacts | factMask(factPower, factPowerLimit), drawTiles},
	{"quarters", info, "4分割", "4つの扇が温度と使用率で広がる", usesBoth, 0, drawQuarters},
	{"gpu-detail", info, "GPUの詳細", "使用率・温度・電力・クロック・VRAM", usesBoth, vramFacts | factMask(factPower, factPowerLimit, factClock, factFan), drawGPUDetail},
	{"cpu-detail", info, "CPUの詳細", "使用率・温度・実クロック・スレッド数・メモリ", usesBoth, ramFacts | factMask(factCPUClock, factThreads), drawCPUDetail},
	{"cores", info, "CPUコア別", "スレッドごとの使用率", usesBoth | usesCores, 0, drawCores},
	{"memory", info, "メモリ", "メモリとVRAMの使用量", 0, ramFacts | vramFacts, drawMemory},
	{"network", info, "ネットワーク", "受信と送信の速さと推移", usesHistory, netFacts, drawNetwork},
	{"power", info, "GPUの電力", "消費電力と上限", usesBoth, factMask(factPower, factPowerLimit, factClock, factFan), drawPower},
	{"disk", info, "ディスク", "Windowsのドライブの空き", 0, diskFacts, drawDisk},
	{"system", info, "システム一覧", "ドライブ・CPU・GPU・メモリ・受信を太いバーで表示", usesBoth, ramFacts | diskFacts | netFacts, drawSystem},
	{"graph", info, "使用率グラフ", "使用率の推移", usesLoad | usesHistory, 0, drawGraph},
	{"temp-graph", info, "温度グラフ", "温度の推移", usesTemp | usesHistory, 0, drawTempGraph},
	{"temperature", info, "温度中心", "温度を大きく表示。左右の弧も温度", usesTemp, 0, drawTemperature},
	{"usage", info, "使用率中心", "使用率を大きく表示", usesLoad, 0, drawUsage},
	{"bars", info, "縦バー", "4本の縦バーで温度と使用率を比較", usesBoth, 0, drawBars},
	{"gauges", info, "メーター", "左右に並んだ丸いメーター", usesBoth, 0, drawGauges},

	{"clock", clocks, "デジタル", "時刻と日付。周囲の点が秒", usesClock | usesSeconds, 0, drawClock},
	{"analog", clocks, "アナログ", "秒針がなめらかに動く時計", usesClock | usesSeconds | animated, 0, drawAnalog},
	{"analog-stats", clocks, "アナログ + 数値", "針の時計に温度を添える", usesClock | usesSeconds | usesBoth, 0, drawAnalogStats},
	{"segments", clocks, "7セグメント", "電卓のような数字", usesClock | usesSeconds, 0, drawSegments},
	{"flip", clocks, "フリップ", "パタパタ時計風の数字", usesClock | usesSeconds, 0, drawFlip},
	{"sky", clocks, "空の時計", "時刻で空の色と太陽や月が変わる", usesClock | animated, 0, drawSky},
	{"calendar", clocks, "カレンダー", "今月のカレンダーと時刻", usesClock, 0, drawCalendar},
	{"day-rings", clocks, "時・分・秒のリング", "3つのリングが時、分、秒", usesClock | usesSeconds | animated, 0, drawDayRings},
	{"binary", clocks, "2進時計", "光の点で時刻を表す", usesClock | usesSeconds, 0, drawBinary},
	{"cat-clock", clocks, "ねこ時計", "ねこと時刻", usesClock | usesBoth | animated, 0, drawCatClock},
	{"clock-stats", clocks, "時計 + 数値", "時刻の下に温度と使用率", usesClock | usesBoth, 0, drawClockStats},
	{"clock-rings", clocks, "時計 + リング", "時刻の周りに使用率のリング", usesClock | usesBoth, 0, drawClockRings},

	{"image", photos, "画像 + 数値", "好きな画像の上に数値を表示", usesBoth | photo, 0, drawImage},
	{"image-clock", photos, "画像 + 時計", "好きな画像の上に時刻を表示", usesClock | photo, 0, drawImageClock},
	{"image-rings", photos, "画像 + リング", "好きな画像の周りに使用率のリング", usesBoth | photo, 0, drawImageRings},
	{"image-only", photos, "画像だけ", "好きな画像だけを表示", photo, 0, func(*canvas, *view) {}},
}

func findTemplate(id string) *template {
	for i := range templates {
		if templates[i].ID == id {
			return &templates[i]
		}
	}
	return nil
}

func label(v float64, unit string) string {
	if math.IsNaN(v) {
		return ""
	}
	return fmt.Sprintf("%.0f%s", v, unit)
}

func level(v, lo, hi float64) int {
	if math.IsNaN(v) {
		return 0
	}
	return int(1000 * min(max((v-lo)/(hi-lo), 0), 1))
}

// view picks what the template shows; the rest stays empty.
func (t *template) view(r *renderer, now *reading, at time.Time) (v view) {
	v.variant = r.variant
	if t.is(usesTemp) {
		v.cpuTemp, v.gpuTemp = label(now.cpuTemp, "°"), label(now.gpuTemp, "°")
		v.cpuTempLevel, v.gpuTempLevel = level(r.shown.cpuTemp, 20, 100), level(r.shown.gpuTemp, 20, 100)
	}
	if t.is(usesLoad) {
		v.cpuLoad, v.gpuLoad = label(now.cpuLoad, "%"), label(now.gpuLoad, "%")
		v.cpuLoadLevel, v.gpuLoadLevel = level(r.shown.cpuLoad, 0, 100), level(r.shown.gpuLoad, 0, 100)
	}
	if t.is(usesClock) {
		v.clock, v.date = at.Format("15:04"), at.Format("1/2 Mon")
		v.day = time.Date(at.Year(), at.Month(), at.Day(), 0, 0, 0, 0, time.UTC)
		v.seconds = float64(at.Hour()*3600 + at.Minute()*60)
	}
	if t.is(usesSeconds) {
		v.seconds += float64(at.Second())
		if t.is(animated) && r.animate {
			v.seconds += float64(at.Nanosecond()/1e6) / 1000
		}
	}
	if t.is(pages) {
		v.page = int(at.Unix() / pageSeconds % 27720) // divides by all small numbers
	}
	v.facts, v.smooth = noFacts(), noFacts()
	for i := range factCount {
		if t.facts&(1<<i) != 0 {
			v.facts[i], v.smooth[i] = now.facts[i], now.facts[i]
			if gauged&(1<<i) != 0 {
				v.smooth[i] = r.smooth[i]
			}
		}
	}
	if t.is(usesCores) {
		v.cores, v.threads = now.cores, now.threads
	}
	if t.is(usesTop) {
		v.top = now.top
	}
	if t.is(usesHistory) {
		v.history = now.history
	}
	if t.is(animated) {
		v.t, v.spin = 1.4, [2]float64{0.08, 0.36} // a pose for pictures that do not move
		if r.animate {
			v.t, v.spin = float64(at.UnixMilli()%3_600_000)/1000, r.spin
		}
	}
	return v
}
func orDash(s string) string {
	if s == "" {
		return "--"
	}
	return s
}

// side is the CPU or the GPU half of a view.
type side struct {
	name, temp, load     string
	tempLevel, loadLevel int
	col                  rgba
}

func (c *canvas) sides(v *view) [2]side {
	return [2]side{
		{"CPU", v.cpuTemp, v.cpuLoad, v.cpuTempLevel, v.cpuLoadLevel, c.cpu},
		{"GPU", v.gpuTemp, v.gpuLoad, v.gpuTempLevel, v.gpuLoadLevel, c.gpu},
	}
}

// headline prefers the temperature and falls back to the load, because the CPU
// temperature is not available on every PC.
func (s *side) headline() (big, small string, col rgba) {
	if s.temp != "" {
		return s.temp, s.load, s.heat()
	}
	return orDash(s.load), "", white
}

// heat turns the number amber from 80 and red from 90 degrees.
func (s *side) heat() rgba {
	switch {
	case s.tempLevel >= 875:
		return red
	case s.tempLevel >= 750:
		return amber
	}
	return white
}

func drawDual(c *canvas, v *view) {
	c.rect(239, 150, 2, 180, dim)
	for i, s := range c.sides(v) {
		x := 132 + 216*i
		big, small, col := s.headline()
		c.text(x, 144, 38, bold, s.col, s.name)
		c.value(x, 248, 104, bold, col, big)
		c.value(x, 306, 52, regular, white, small)
		c.bar(x-70, 322, 140, 14, s.loadLevel, s.col)
	}
}

func drawRings(c *canvas, v *view) {
	for i, s := range c.sides(v) {
		c.ring(ringKey{240, 240, 221 - 33*i, 24, 0, 360}, s.loadLevel, s.col)
		big, _, col := s.headline()
		c.text(240, 148+222*i, 42, bold, s.col, s.name)
		c.value(240, 226+94*i, 84, bold, col, big)
	}
}

func drawTicks(c *canvas, v *view) {
	for i, s := range c.sides(v) {
		sign := 2*i - 1
		c.ticks(ringKey{240, 240, 228, 30, 180 - 14*sign, -152 * sign}, 28, s.loadLevel, s.col)
		x := 240 + 82*sign
		big, small, col := s.headline()
		c.text(x, 170, 42, bold, s.col, s.name)
		c.value(x, 260, c.fit(94, 158, bold, big), bold, col, big)
		c.value(x, 316, 54, regular, white, small)
	}
}

func drawGauges(c *canvas, v *view) {
	for i, s := range c.sides(v) {
		x := 126 + 228*i
		big, small, col := s.headline()
		c.ring(ringKey{x, 240, 94, 20, 225, 270}, s.loadLevel, s.col)
		c.value(x, 250, c.fit(74, 150, bold, big), bold, col, big)
		c.value(x, 302, 48, regular, white, small)
		c.text(x, 352, 44, bold, s.col, s.name)
	}
}

func drawFocusCPU(c *canvas, v *view) { drawFocus(c, c.sides(v)[0]) }
func drawFocusGPU(c *canvas, v *view) { drawFocus(c, c.sides(v)[1]) }

func drawFocus(c *canvas, s side) {
	big, small, col := s.headline()
	c.ring(ringKey{240, 240, 212, 30, 225, 270}, s.loadLevel, s.col)
	c.value(240, 280, 176, bold, col, big)
	c.value(240, 350, 54, regular, white, small)
	c.text(240, 424, 46, bold, s.col, s.name)
}

func drawTemperature(c *canvas, v *view) {
	c.rect(130, 239, 220, 2, dim)
	for i, s := range c.sides(v) {
		sign := 2*i - 1
		c.ring(ringKey{240, 240, 224, 18, 180 - 38*sign, -104 * sign}, s.tempLevel, s.col)
		c.text(240, 88+336*i, 42, bold, s.col, s.name)
		c.value(240, 210+154*i, 134, bold, s.heat(), orDash(s.temp))
	}
}

func drawUsage(c *canvas, v *view) {
	for i, s := range c.sides(v) {
		c.text(240, 86+338*i, 42, bold, s.col, s.name)
		c.value(240, 186+188*i, 112, bold, white, orDash(s.load))
		c.bar(90, 208+44*i, 300, 20, s.loadLevel, s.col)
	}
}

func drawBars(c *canvas, v *view) {
	for i, s := range c.sides(v) {
		x := 144 + 192*i
		c.temperature(&s, x, 124, 74, 160, bold)
		c.column(x-62, 140, 54, 172, s.tempLevel, scale(s.col, 6, 10))
		c.column(x+8, 140, 54, 172, s.loadLevel, s.col)
		c.usage(&s, x, 364, 58, 160, bold)
		c.text(x+16-32*i, 412, 42, bold, s.col, s.name)
	}
}

func drawGraph(c *canvas, v *view) {
	for i, s := range c.sides(v) {
		const w, h = 372, 122
		x, y := 240-w/2, 112+134*i
		c.round(x, y, w, h, 12, panel)
		c.rect(x, y+h/2, w, 1, dim)
		if v.history != nil {
			c.plot(x, y, w, h, func(k int) uint8 { return v.history[k].load[i] }, historySize, s.col)
		}
		c.parts(240, 92+334*i, 12, part{42, bold, s.col, s.name}, part{60, bold, white, orDash(s.load)})
	}
}

func drawClock(c *canvas, v *view) {
	for i := range 60 {
		x, y := polar(240, 240, 222, float64(i*6))
		size, col := 6.0, dim
		if i%5 == 0 {
			size = 10
		}
		if s := int(v.seconds) % 60; i <= s {
			col = scale(c.gpu, 40+60*i/max(s, 1), 100)
		}
		c.line(x, y, x, y, size, col)
	}
	c.liveText(240, 276, 144, light, white, v.clock)
	c.liveText(240, 340, 42, regular, gray, v.date)
}

func drawClockStats(c *canvas, v *view) {
	c.liveText(240, 166, 124, light, white, v.clock)
	c.liveText(240, 212, 40, regular, gray, v.date)
	c.rect(120, 228, 240, 2, dim)
	for i, s := range c.sides(v) {
		x := 152 + 176*i
		big, small, col := s.headline()
		c.text(x, 272, 42, bold, s.col, s.name)
		c.value(x, 338, 76, bold, col, big)
		c.value(x, 394, 52, regular, white, small)
	}
}

func drawClockRings(c *canvas, v *view) {
	c.liveText(240, 262, 118, light, white, v.clock)
	c.liveText(240, 160, 42, regular, gray, v.date)
	for i, s := range c.sides(v) {
		c.ring(ringKey{240, 240, 226 - 22*i, 14, 0, 360}, s.loadLevel, s.col)
		big, _, col := s.headline()
		x := 178 + 124*i
		c.value(x, 330, 66, bold, col, big)
		c.text(x, 370, 40, bold, s.col, s.name)
	}
}

func drawImage(c *canvas, v *view) {
	for i, s := range c.sides(v) {
		x := 158 + 164*i
		big, small, col := s.headline()
		c.text(x, 300, 42, bold, s.col, s.name)
		c.value(x, 362, c.fit(74, 150, bold, big), bold, col, big)
		if small != "" {
			c.value(x, 412, 48, regular, white, small)
		}
		c.bar(x-50, 422, 100, 10, s.loadLevel, s.col)
	}
}

func drawMinimal(c *canvas, v *view) {
	for i, s := range c.sides(v) {
		x := 136 + 208*i
		c.value(x, 260, c.fit(116, 196, light, orDash(s.load)), light, white, orDash(s.load))
		c.bar(x-70, 296, 140, 6, s.loadLevel, s.col)
	}
}
