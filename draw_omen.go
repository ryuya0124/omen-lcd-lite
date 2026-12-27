package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Templates in the manner of the themes of HP's own program: the same layouts
// and values, drawn anew. No picture, logo or font of HP is used.

var (
	fanFacts   = factMask(factFan, factFanRPM)
	usage      = factMask(factRAM, factDisk)
	driveFacts = factMask(factDriveC, factDriveD, factDriveE, factDriveF)
)

var omenTemplates = []template{
	{"omen-classic", omen, "クラシック", "上下の細い弧が使用率。CPUとGPUを上下に表示", usesBoth, 0, drawClassic},
	{"omen-classic-drives", omen, "クラシック・ドライブ", "ドライブC〜Fの使用量とGPUファン", usesLoad | animated, driveFacts | fanFacts, drawClassicDrives},
	{"omen-scale", omen, "グラデーション目盛り", "左から上下へ色が変わる目盛り", usesBoth, 0, drawScale},
	{"omen-scale-fan", omen, "グラデーション目盛り・ファン", "CPUとGPUファンの回転数", usesBoth | animated, fanFacts, drawScaleFan},
	{"omen-lcd", omen, "液晶", "液晶風の四角い目盛り", usesBoth, 0, drawOldLCD},
	{"omen-arc", omen, "太い弧", "上下の太い弧と太い数字", usesBoth, 0, drawArcs},

	{"omen-rings", omen, "リングバー", "CPU・GPU・メモリ・ストレージの4本のリング", usesLoad, usage, circular(0, false)},
	{"omen-rings-fan", omen, "リングバー・ファン", "3本のリングとGPUファン", usesLoad | animated, usage | fanFacts, circular(0, true)},
	{"omen-steps", omen, "リング目盛り", "細かい目盛りの4本のリング", usesLoad, usage, circular(1, false)},
	{"omen-steps-fan", omen, "リング目盛り・ファン", "細かい目盛りのリングとGPUファン", usesLoad | animated, usage | fanFacts, circular(1, true)},
	{"omen-color", omen, "カラーリング", "色つきの面に明るいリング", usesLoad, usage, circular(2, false)},
	{"omen-color-fan", omen, "カラーリング・ファン", "色つきの面にリングとGPUファン", usesLoad | animated, usage | fanFacts, circular(2, true)},
	{"omen-plain", omen, "単色リング", "濃い灰色に単色のリング", usesLoad, usage, circular(3, false)},
	{"omen-plain-fan", omen, "単色リング・ファン", "濃い灰色に単色のリングとGPUファン", usesLoad | animated, usage | fanFacts, circular(3, true)},

	{"omen-tank-cpu", omen, "タンク CPU", "使用率の高さまで色が満ちる", usesBoth, 0, tank(0)},
	{"omen-tank-gpu", omen, "タンク GPU", "使用率の高さまで色が満ちる", usesBoth, 0, tank(1)},
	{"omen-orb-cpu", omen, "ガラス玉 CPU", "金属枠のガラス玉に液体が満ちる", usesBoth | animated, 0, orb(0)},
	{"omen-orb-gpu", omen, "ガラス玉 GPU", "金属枠のガラス玉に液体が満ちる", usesBoth | animated, 0, orb(1)},
	{"omen-bubble-dark", omen, "バブル・暗", "ふちが光る3つの泡", usesBoth | animated, factMask(factRAM), bubbles(false)},
	{"omen-bubble", omen, "バブル", "つやのある3つの泡", usesBoth | animated, factMask(factRAM), bubbles(true)},

	{"omen-list", omen, "リスト・明", "5項目を順に送って表示", usesBoth | animated, usage | fanFacts, list(false)},
	{"omen-list-dark", omen, "リスト・暗", "黒い画面に5項目を順に表示", usesBoth | animated, usage | fanFacts, list(true)},
	{"omen-temp", omen, "温度リスト", "太い輪の中にCPUとGPUの温度", usesBoth, 0, drawOmenTemp},

	{"omen-board-gpu", omen, "ボード GPU", "使用率・温度・ファン・ストレージ・時刻", usesBoth | usesClock | usesSeconds, usage | fanFacts, board(1, false)},
	{"omen-board-cpu", omen, "ボード CPU", "使用率・温度・メモリ・ストレージ・時刻", usesBoth | usesClock | usesSeconds, usage, board(0, false)},
	{"omen-board-date-gpu", omen, "ボード GPU・日付", "日付・使用率・ストレージ・時刻", usesBoth | usesClock | usesSeconds, usage, board(1, true)},
	{"omen-board-date-cpu", omen, "ボード CPU・日付", "日付・使用率・ストレージ・時刻", usesBoth | usesClock | usesSeconds, usage, board(0, true)},

	{"omen-one-classic", omen, "1項目ずつ・クラシック", "CPU・GPU・メモリ・ストレージを5秒ごとに切り替え", usesBoth | usesClock | usesSeconds, usage, single(0)},
	{"omen-one-scale", omen, "1項目ずつ・目盛り", "目盛りの輪で5秒ごとに切り替え", usesBoth | usesClock | usesSeconds, usage, single(1)},
	{"omen-one-blur", omen, "1項目ずつ・ぼかし光", "ぼけた光の上で5秒ごとに切り替え", usesBoth | usesClock | usesSeconds, usage, single(2)},

	{"omen-clock", omen, "時計 デジタル", "夕焼け色の面に角張った時刻", usesClock, 0, drawOmenClock},
	{"omen-clock-lcd", omen, "時計 液晶", "白い液晶数字の時刻", usesClock | usesSeconds, 0, drawOmenLCDClock},
	{"omen-clock-classic", omen, "時計 アナログ", "数字のある文字盤", usesClock | usesSeconds | animated, 0, omenAnalog(0)},
	{"omen-clock-blur", omen, "時計 ぼかし光", "ぼけた光の文字盤", usesClock | usesSeconds | animated, 0, omenAnalog(1)},
	{"omen-clock-simple", omen, "時計 シンプル", "目盛りだけの文字盤", usesClock | usesSeconds | animated, 0, omenAnalog(2)},

	{"omen-gem", omen, "光る宝石", "ゆっくり明滅する宝石。数値なし", animated, 0, drawGem},
	{"omen-cube", omen, "回るキューブ", "グラデーションの立方体が回る。数値なし", animated, 0, drawCube},
	{"omen-tunnel", omen, "素材のトンネル", "溶岩・森・石・氷の四角い奥行き。数値なし", animated, 0, drawTunnel},
}

// variants are the names of the colors for templates that bring their own.
var variants = func() map[string][]string {
	m := map[string][]string{}
	set := func(names string, ids ...string) {
		for _, id := range ids {
			m["omen-"+id] = strings.Split(names, "|")
		}
	}
	set("パープル / グリーン|オレンジ|パープル / レッド|ミント / シアン|ピンク|ホワイト", "classic", "classic-drives")
	set("ブルー / イエロー|ブルー / パープル|ライム / イエロー|レッド", "scale", "scale-fan")
	set("液晶グリーン|グリーン|ブルー|パープル|黒地に白|白地に黒", "lcd")
	set("オレンジ|グリーン|ブルー|レッド|パープル|ホワイト", "arc")
	set("オレンジ|グリーン|ブルー|ピンク|オレンジ（白地）|グリーン（白地）|ブルー（白地）|ピンク（白地）", "rings", "rings-fan")
	set("ブルー|グリーン|ピンク|オレンジ|ホワイト", "steps", "steps-fan")
	set("パープル|ブルー|ティール|オリーブ|レッド|グレー", "color", "color-fan")
	set("グリーン|パープル|ブルー|オレンジ|レッド|ホワイト", "plain", "plain-fan")
	set("レッド|パープル|グリーン|シアン", "tank-cpu", "tank-gpu")
	set("レッド|パープル|グリーン|ブルー", "orb-cpu", "orb-gpu")
	set("黒地|白地", "bubble", "bubble-dark")
	set("ティール|グレー|レッド|ブルー / ベージュ|チャコール / ベージュ|黒 / 白", "list")
	set("グリーン|イエロー|レッド|ブルー|シアン|ホワイト", "list-dark")
	set("ピンク / ブルー|シアン / レッド|オレンジ / ライム|ブルー / グリーン|ピンク / イエロー|レッド", "temp")
	set("ライム|ブルー|イエロー|ライム（点線）|ブルー（点線）|イエロー（点線）", "board-gpu", "board-cpu", "board-date-gpu", "board-date-cpu")
	set("溶岩|森|石|氷", "tunnel")
	m["terminal"] = strings.Split("グリーン|アンバー|ブルー|ホワイト", "|")
	m["sonar"] = m["terminal"]
	return m
}()

func hex(n uint32) rgba { return rgb(uint8(n>>16), uint8(n>>8), uint8(n)) }

func pick[T any](v *view, list ...T) T { return list[min(v.variant, len(list)-1)] }

// disk fills a circle with colors by the offset from its center.
func (c *canvas) disk(x, y, r float64, shade func(dx, dy float64) rgba) {
	for py := max(0, int(y-r)); py <= min(lcdSize-1, int(y+r)); py++ {
		dy := float64(py) + 0.5 - y
		row := c.img.Pix[py*c.img.Stride:]
		for px := max(0, int(x-r)); px <= min(lcdSize-1, int(x+r)); px++ {
			dx := float64(px) + 0.5 - x
			q := dx*dx + dy*dy
			if q >= (r+0.5)*(r+0.5) {
				continue
			}
			a := uint32(255)
			if q > (r-0.5)*(r-0.5) {
				a = uint32(255 * (r + 0.5 - math.Sqrt(q)))
			}
			blend(row[4*px:], shade(dx, dy), a)
		}
	}
}

// gauge is a ring in given colors; round adds round ends.
func (c *canvas) gauge(k ringKey, level int, off rgba, round bool, on func(at float64) rgba) {
	px, ok := c.rings[k]
	if !ok {
		px = ringPixels(k)
		c.rings[k] = px
	}
	end := func(level int, col rgba) {
		if round {
			x, y := polar(k.cx, k.cy, float64(k.radius), float64(k.start)+float64(k.sweep*level)/1000)
			c.disc(x, y, float64(k.width)/2, col)
		}
	}
	end(0, off)
	end(1000, off)
	var shades [1001]rgba
	for i := range shades {
		shades[i] = off
		if i < level {
			shades[i] = on(float64(i) / 1000)
		}
	}
	for _, p := range px {
		blend(c.img.Pix[p.offset:], shades[p.pos], uint32(p.alpha))
	}
	if level > 0 {
		end(0, on(0))
		end(level, on(float64(level)/1000))
	}
}

func plainColor(col rgba) func(float64) rgba { return func(float64) rgba { return col } }

func gradient(cols ...rgba) func(float64) rgba {
	return func(at float64) rgba {
		x := min(max(at, 0), 1) * float64(len(cols)-1)
		i := min(int(x), len(cols)-2)
		return mix(cols[i], cols[i+1], x-float64(i))
	}
}

// fan draws a wheel with eight curved blades.
func (c *canvas) fan(x, y, r, turns float64, col, back rgba) {
	for i := range 8 {
		c.at(x, y, r, 360*turns+45*float64(i)).move(-0.1, -0.26).
			cube([6]float64{-0.02, -0.52, -0.2, -0.72, 0.04, -0.98}).
			cube([6]float64{0.16, -1.02, 0.42, -0.94, 0.4, -0.8}).
			cube([6]float64{0.24, -0.62, 0.3, -0.42, 0.12, -0.2}).fill(col)
	}
	c.disc(x, y, 0.24*r, back)
	c.disc(x, y, 0.15*r, col)
}

func (v *view) fanSpeed() (string, string) {
	if rpm := v.facts[factFanRPM]; rpm >= 0 {
		return strconv.Itoa(int(rpm)), "RPM"
	}
	if p := v.facts[factFan]; p >= 0 {
		return strconv.Itoa(int(p)), "%"
	}
	return "--", ""
}

func celsius(s string) string {
	if s == "" {
		return ""
	}
	return s + "C"
}

// parts writes pieces of text in different looks as one centered line.
type part struct {
	size int
	w    weight
	col  rgba
	s    string
}

func (c *canvas) parts(x, y, gap int, list ...part) {
	width := -gap
	for _, p := range list {
		width += c.measure(p.w, p.size, p.s) + gap
	}
	left := x - width/2
	for i, p := range list {
		c.live(spot{x, y, p.size, 10 + i}, left, y, p.size, p.w, p.col, p.s)
		left += c.measure(p.w, p.size, p.s) + gap
	}
}

// half writes a name with its temperature and the load below.
func (c *canvas) half(s *side, y int, w weight, name, temp, load rgba) {
	list := []part{{38, w, name, s.name}}
	if s.temp != "" {
		list = append(list, part{38, w, temp, celsius(s.temp)})
	}
	size := 76
	if w == bold {
		size = 82
	}
	c.parts(240, y, 12, list...)
	c.liveText(240, y+88, size, w, load, orDash(s.load))
}

// halves are the arcs around the upper and the lower half; both start left.
func halves(radius, width, gap int) [2]ringKey {
	return [2]ringKey{{240, 240, radius, width, 270 + gap, 180 - 2*gap}, {240, 240, radius, width, 270 - gap, 2*gap - 180}}
}

func classicColors(v *view) (line, temp rgba) {
	p := pick(v, [2]uint32{0xA833FF, 0x00E068}, [2]uint32{0xFFAE00, 0xFF9A38}, [2]uint32{0xA060FF, 0xFF3838},
		[2]uint32{0x38FFC0, 0x38FFF8}, [2]uint32{0xFF4860, 0xFF4888}, [2]uint32{0xFFFFFF, 0xFFFFFF})
	return hex(p[0]), hex(p[1])
}

func drawClassic(c *canvas, v *view) {
	line, temp := classicColors(v)
	c.rect(8, 239, 464, 2, hex(0x5A5A5E))
	for i, s := range c.sides(v) {
		c.gauge(halves(231, 8, 2)[i], s.loadLevel, hex(0x68686C), false, plainColor(line))
		c.half(&s, 116+180*i, square, white, temp, white)
	}
}

func drawClassicDrives(c *canvas, v *view) {
	line, col := classicColors(v)
	c.rect(8, 239, 464, 2, hex(0x5A5A5E))
	for i, s := range c.sides(v) {
		c.gauge(halves(231, 8, 2)[i], s.loadLevel, hex(0x68686C), false, plainColor(line))
	}
	n := 0
	for i := range 4 {
		if v.facts[factDriveC+fact(i)] >= 0 {
			n++
		}
	}
	y := 140 - 20*max(n-1, 0)
	for i := range 4 {
		f := factDriveC + fact(i)
		if v.facts[f] < 0 {
			continue
		}
		c.textAt(122, y+14, 38, square, white, string(rune('C'+i)))
		c.rect(168, y-9, 170, 19, col)
		c.rect(170, y-7, 166, 15, black)
		c.rect(170, y-7, 166*v.part(f)/1000, 15, col)
		y += 40
	}
	if n == 0 {
		c.text(240, 160, 40, square, white, "--")
	}
	speed, unit := v.fanSpeed()
	c.parts(240, 300, 6, part{60, square, white, speed}, part{34, square, white, unit})
	c.fan(240, 382, 56, v.spin[1], col, black)
}

// scalePalettes are the first and the last lit mark and the labels.
var scalePalettes = [][3]rgba{
	{hex(0x0A9CFF), hex(0xFFC400), hex(0x47B5FF)},
	{hex(0x0A78FF), hex(0xB050FF), hex(0x479AFF)},
	{hex(0xD8FF08), hex(0xFFE818), hex(0xE2FF46)},
	{hex(0xFF6868), hex(0xFF3030), hex(0xFF3535)},
}

var scaleWhite = hex(0xEDEDED)

// scaleHalves draws 46 marks around the edge. The two at the sides belong to
// no half and stay gray.
func (c *canvas) scaleHalves(v *view) (label, to rgba) {
	p := pick(v, scalePalettes...)
	const n, step = 22, 360.0 / 46
	mark := func(a float64, col rgba) {
		x0, y0 := polar(240, 240, 217, a)
		x1, y1 := polar(240, 240, 233, a)
		c.stick(x0, y0, x1, y1, 8, 8, col)
	}
	off := hex(0x5A5B5B)
	c.still(func() {
		c.disk(240, 240, 240, func(dx, dy float64) rgba {
			d := math.Hypot(dx, dy)
			if d < 229 {
				return black
			}
			return mix(black, p[0], 0.17+0.10*(d-229)/11)
		})
		c.rect(60, 239, 360, 3, hex(0x999999))
		mark(90, off)
		mark(270, off)
	})
	for i, s := range c.sides(v) {
		for k := 1; k <= n; k++ {
			col := off
			if k*1000 <= s.loadLevel*n {
				col = mix(p[0], p[1], float64(k-1)/(n-1))
			}
			mark(270+float64(1-2*i)*step*float64(k), col)
		}
	}
	return p[2], p[1]
}

func drawScale(c *canvas, v *view) {
	label, _ := c.scaleHalves(v)
	for i, s := range c.sides(v) {
		c.half(&s, 113+193*i, square, label, label, scaleWhite)
	}
}

func drawScaleFan(c *canvas, v *view) {
	label, to := c.scaleHalves(v)
	s := c.sides(v)[0]
	c.half(&s, 113, square, label, label, scaleWhite)
	speed, unit := v.fanSpeed()
	c.parts(240, 298, 6, part{60, square, scaleWhite, speed}, part{34, square, scaleWhite, unit})
	c.fan(240, 366, 42, v.spin[1], to, black)
}

func drawOldLCD(c *canvas, v *view) {
	p := pick(v, [2]uint32{0xB8D28C, 0x303030}, [2]uint32{0x80FF38, 0x103810}, [2]uint32{0x88C8FF, 0x0C1478},
		[2]uint32{0x7058D8, 0xFFFFFF}, [2]uint32{0x28262C, 0xFFFFFF}, [2]uint32{0xFFFFFF, 0x000000})
	back, ink := hex(p[0]), hex(p[1])
	c.still(func() {
		c.wash(back, back)
		c.rect(30, 239, 420, 2, mix(back, ink, 0.45))
	})
	for i, s := range c.sides(v) {
		const n = 28
		for k := range n {
			a := float64(270 + (1-2*i)*(3+k*174/(n-1)))
			x, y := polar(240, 240, 222, a)
			const h = 7
			c.at(x, y, 1, a).poly(-h, -h, h, -h, h, h, -h, h).fill(ink)
			if k*1000 >= s.loadLevel*n {
				c.at(x, y, 1, a).poly(2-h, 2-h, h-2, 2-h, h-2, h-2, 2-h, h-2).fill(back)
			}
		}
		soft := mix(back, ink, 0.75)
		c.half(&s, 118+178*i, square, soft, soft, ink)
	}
}

func drawArcs(c *canvas, v *view) {
	p := pick(v, [2]uint32{0xFFB414, 0xF02830}, [2]uint32{0x90D898, 0x289C30}, [2]uint32{0x18F0FF, 0x4878FF},
		[2]uint32{0xF88080, 0xFF0808}, [2]uint32{0xC060FF, 0x9808FF}, [2]uint32{0xFFFFFF, 0xC0C0C0})
	from, to := hex(p[0]), hex(p[1])
	c.still(func() {
		for r := 200.0; r > 90; r -= 6 {
			c.arc(240, 240, r, 1.2, 0, 360, hex(0x222224))
		}
		c.rect(136, 239, 208, 2, hex(0x5A5A5E))
	})
	for i, s := range c.sides(v) {
		c.gauge(halves(224, 20, 5)[i], s.loadLevel, hex(0x464648), true, gradient(from, mix(from, to, 0.5), to))
		c.half(&s, 118+178*i, bold, from, from, mix(from, white, 0.55))
	}
}

// circular shows up to four rings that begin at the top.
func circular(style int, fan bool) func(*canvas, *view) {
	return func(c *canvas, v *view) {
		var back, off, ink, center rgba
		on := func(ring int) rgba { return ink }
		switch style {
		case 0, 1:
			p := pick(v, [2]uint32{0xFF4A12, 0xF8D800}, [2]uint32{0x00C8F8, 0x00E848}, [2]uint32{0x8A20FF, 0x3C78FF}, [2]uint32{0xF04860, 0xD050F0},
				[2]uint32{0xFF4A12, 0xF8D800}, [2]uint32{0x00C8F8, 0x00E848}, [2]uint32{0x8A20FF, 0x3C78FF}, [2]uint32{0xF04860, 0xD050F0})
			if style == 1 {
				p = pick(v, [2]uint32{0x18F0FF, 0x0880FF}, [2]uint32{0xF8F060, 0x30B820}, [2]uint32{0xD850F0, 0xF05060}, [2]uint32{0xFFD000, 0xFF4810}, [2]uint32{0xFFFFFF, 0x909090})
			}
			back, off, ink = black, hex(0x222222), white
			if style == 0 && v.variant >= 4 {
				back, off, ink = white, hex(0xDCDCE0), hex(0x202024)
			}
			on = func(ring int) rgba { return mix(hex(p[0]), hex(p[1]), float64(ring)/3) }
			center = on(2)
		case 2:
			p := pick(v, [2]uint32{0xC8A8F8, 0x702CE0}, [2]uint32{0xA8C0F8, 0x2860E0}, [2]uint32{0xA4D4D0, 0x188C80},
				[2]uint32{0xBEC4B4, 0x5A6848}, [2]uint32{0xD4B4B0, 0x903C3C}, [2]uint32{0xBCBCBC, 0x404040})
			back, ink = hex(p[1]), hex(p[0])
			off, center = scale(back, 80, 100), ink
			on = func(int) rgba { return ink }
			ink = mix(ink, white, 0.6)
		default:
			col := hex(pick[uint32](v, 0x54BE60, 0xB054BC, 0x4C88F4, 0xDCA050, 0xE84C4C, 0xEAEAEA))
			back, off, ink, center = hex(0x2C2C2E), hex(0x4A4A4C), white, col
			on = func(int) rgba { return col }
		}
		s := c.sides(v)
		rows := []meter{{name: "CPU", level: s[0].loadLevel}, {name: "GPU", level: s[1].loadLevel}, {name: "RAM", level: v.part(factRAM)}, {name: "STORAGE", level: v.part(factDisk)}}
		if fan {
			rows = rows[:3]
		}
		w := bold
		if style == 1 || style == 2 {
			w = square
		}
		c.still(func() {
			c.wash(back, back)
			for i, m := range rows {
				c.textAt(234-c.measure(w, 38, m.name), 42+37*i+3*(1-min(i, 1)), 38, w, ink, m.name)
				if style == 1 {
					c.dashes(211-37*float64(i), 0, 100, off)
				}
			}
		})
		for i, m := range rows {
			k := ringKey{240, 240, 211 - 37*i, 21, 0, 270}
			switch style {
			case 1:
				c.dashes(211-37*float64(i), 0, (m.level+5)/10, on(i))
			case 2:
				c.gauge(k, m.level, off, false, plainColor(on(i)))
			default:
				c.gauge(k, m.level, off, true, plainColor(on(i)))
			}
		}
		if fan {
			speed, unit := v.fanSpeed()
			c.fan(240, 214, 50, v.spin[1], center, back)
			c.parts(240, 316, 4, part{48, square, ink, speed}, part{26, square, ink, unit})
		}
	}
}

// dashes draws the strokes from a to b out of 100 on three quarters of a circle.
func (c *canvas) dashes(radius float64, a, b int, col rgba) {
	for i := a; i < b; i++ {
		c.arc(240, 240, radius, 20, 0.5+2.7*float64(i), 1.5, col)
	}
}

func tank(which int) func(*canvas, *view) {
	return func(c *canvas, v *view) {
		s := c.sides(v)[which]
		col := hex(pick[uint32](v, 0xF02030, 0x7828E0, 0x28D850, 0x50F0F0))
		// The color grows out of the dark; its middle stands at the load.
		top := 480 - 0.48*float64(s.loadLevel) - 80
		for y := range lcdSize {
			at := min(max((float64(y)-top)/200, 0), 1)
			if s.loadLevel == 0 {
				at = 0
			}
			c.rect(0, y, lcdSize, 1, mix(black, col, at*at*(3-2*at)))
		}
		c.arc(240, 240, 237, 3, 0, 360, mix(col, white, 0.35))
		c.tankText(&s, white)
	}
}

func (c *canvas) tankText(s *side, col rgba) {
	list := []part{{46, bold, col, s.name}, {46, bold, col, orDash(s.load)}}
	if s.temp != "" {
		list = append(list, part{46, bold, col, celsius(s.temp)})
	}
	c.parts(240, 253, 12, list...)
}

func orb(which int) func(*canvas, *view) {
	return func(c *canvas, v *view) {
		s := c.sides(v)[which]
		col := hex(pick[uint32](v, 0xE01828, 0x7C30D0, 0x28B83C, 0x2C98E8))
		const r = 178.0
		c.still(func() {
			metal := gradient(hex(0xD8CDB0), hex(0x6A5A48), hex(0x9C8C70), hex(0x3C342C), hex(0xB8A888), hex(0x5A4C3E), hex(0xD8CDB0))
			c.halo(240, 240, 224, 32, func(at float64) rgba { return scale(metal(at), 45, 100) })
			c.halo(240, 240, 200, 14, metal)
			c.halo(240, 240, 238, 4, metal)
			for i := range 24 {
				x, y := polar(240, 240, 224, float64(15*i))
				c.at(x, y, 6, float64(15*i)).poly(0, -1, 0.7, 0, 0, 1, -0.7, 0).fill(hex(0x8C7C62))
			}
			for i := range 4 { // clasps
				x, y := polar(240, 240, 216, float64(90*i))
				c.at(x, y, 22, float64(90*i)).poly(0, -1, 0.8, 0, 0, 1, -0.8, 0).fill(hex(0xE4D8B8))
				c.at(x, y, 12, float64(90*i)).poly(0, -1, 0.8, 0, 0, 1, -0.8, 0).fill(hex(0x4A4036))
			}
			c.disc(240, 240, 193, hex(0x0C0B0A))
			c.disk(240, 240, r, func(dx, dy float64) rgba {
				return mix(hex(0x5C5C60), hex(0x141416), min(math.Hypot(dx, dy+60)/200, 1))
			})
		})
		y := r - 2*r*float64(s.loadLevel)/1000 // the surface, from the center
		if s.loadLevel > 0 {
			var top [2*178 + 2]float64
			for i := range top {
				x := float64(i) / 180
				top[i] = y + 4*wave(x+0.4*v.t) + 1.5*wave(1.7*x-0.55*v.t)
			}
			deep, light := scale(col, 38, 100), mix(col, white, 0.22)
			var column [2*178 + 2]rgba // colors by height
			for i := range column {
				column[i] = mix(light, deep, min(max((float64(i)-r-y)/(r-y+1), 0), 1))
			}
			reach := math.Sqrt(max(r*r-y*y, 0))
			c.disk(240, 240, r, func(dx, dy float64) rgba {
				if dy < top[int(dx+r)] {
					// The far edge of the surface, seen a little from above.
					if e := reach*reach - dx*dx; e > 0 && dy > y-0.14*math.Sqrt(e) {
						return mix(col, white, 0.34)
					}
					return mix(hex(0x5C5C60), hex(0x141416), min(math.Hypot(dx, dy+60)/200, 1))
				}
				return column[int(dy+r)]
			})
		}
		// Reflections on the glass.
		c.at(240, 240, 1, 0).move(-150, -40).cube([6]float64{-140, -110, -90, -150, -40, -158}).
			cube([6]float64{-90, -128, -122, -90, -132, -36}).fill(fade(white, 0.32))
		c.at(240, 240, 1, 0).move(152, 20).cube([6]float64{140, 90, 100, 136, 50, 152}).
			cube([6]float64{100, 116, 128, 74, 138, 20}).fill(fade(white, 0.26))
		c.tankText(&s, hex(0xFFF4C0))
	}
}

func bubbles(glossy bool) func(*canvas, *view) {
	return func(c *canvas, v *view) {
		light := v.variant == 1
		if light {
			c.still(func() { c.wash(white, white) })
		}
		s := c.sides(v)
		for i, b := range []struct {
			x, y, r    float64
			name, load string
			top, low   uint32
			size       int
		}{
			{105, 216, 100, strings.TrimSpace("GPU " + celsius(s[1].temp)), orDash(s[1].load), 0x7060FF, 0x3C90E8, 62},
			{342, 198, 124, strings.TrimSpace("CPU " + celsius(s[0].temp)), orDash(s[0].load), 0x9020D0, 0xFF38F0, 72},
			{222, 380, 88, "RAM", number(v.facts[factRAM], "%"), 0xE04018, 0xFF5088, 62},
		} {
			x, y := b.x, b.y+4*wave(v.t/4+0.37*float64(i))
			top, low := hex(b.top), hex(b.low)
			ink := white
			if glossy {
				c.disk(x, y, b.r, func(_, dy float64) rgba { return mix(top, low, (dy/b.r+0.4)/1.4) })
				c.squash(x, y-0.36*b.r, 0.8*b.r, 0.5*b.r, 0).circle(0, 0, 1).fill(fade(white, 0.24))
			} else {
				back := black
				if light {
					back = white
				}
				ink = mix(top, low, 0.4)
				if !light {
					ink = mix(ink, white, 0.2)
				}
				c.disk(x, y, b.r, func(dx, dy float64) rgba {
					d := (dx*dx + dy*dy) / (b.r * b.r)
					return mix(back, mix(top, low, (dy/b.r+1)/2), 0.12+0.45*d*d)
				})
				c.arc(x, y, b.r-1.5, 3, 0, 360, mix(top, low, 0.5))
			}
			// The place moves, so the spots have names of their own.
			for k, p := range []part{{max(b.size*9/20, smallText), bold, ink, b.name}, {b.size, bold, ink, b.load}} {
				c.live(spot{i, k, 0, -1}, int(x)-c.measure(p.w, p.size, p.s)/2, int(math.Round(y))+[]int{-b.size / 4, b.size * 3 / 4}[k], p.size, p.w, p.col, p.s)
			}
		}
	}
}

func (c *canvas) chip(x, y, r float64, col, back rgba) {
	for i := range 3 {
		d := (float64(i) - 1) * 0.42 * r
		for turn := range 4 {
			c.at(x, y, 1, float64(90*turn)).poly(d-0.08*r, -r, d+0.08*r, -r, d+0.08*r, -0.6*r, d-0.08*r, -0.6*r).fill(col)
		}
	}
	box := func(h float64, col rgba) { c.at(x, y, h*r, 0).poly(-1, -1, 1, -1, 1, 1, -1, 1).fill(col) }
	box(0.72, col)
	box(0.57, back)
	box(0.32, col)
	box(0.16, back)
}

func (c *canvas) card(x, y, r float64, col, back rgba) {
	shape := func(k float64, col rgba) {
		c.at(x, y, k*r, 0).poly(-0.8, -1, 0.3, -1, 0.8, -0.5, 0.8, 1, -0.8, 1).fill(col)
	}
	shape(1, col)
	shape(0.82, back)
	for i := range 4 {
		d := (float64(i) - 1.5) * 0.32
		c.at(x, y, r, 0).poly(d-0.07, 0.3, d+0.07, 0.3, d+0.07, 0.66, d-0.07, 0.66).fill(col)
	}
}

func (c *canvas) drive(x, y, r float64, col, back rgba) {
	for i := range 2 {
		d := y + (float64(i)-0.5)*0.96*r
		c.at(x, d, r, 0).poly(-1, -0.4, 1, -0.4, 1, 0.4, -1, 0.4).fill(col)
		c.at(x, d, r, 0).poly(-0.86, -0.26, 0.86, -0.26, 0.86, 0.26, -0.86, 0.26).fill(back)
		c.disc(x+0.55*r, d, 0.12*r, col)
	}
}

// list shows five rows and moves on by one every four seconds.
func list(dark bool) func(*canvas, *view) {
	return func(c *canvas, v *view) {
		p := pick(v, [2]uint32{0x08A080, 0x202020}, [2]uint32{0xCCCCCC, 0x000000}, [2]uint32{0xFF7878, 0x282828},
			[2]uint32{0x005C9C, 0xFFDFB4}, [2]uint32{0x302F2D, 0xFFD090}, [2]uint32{0x000000, 0xFFFFFF})
		back, ink := hex(p[0]), hex(p[1])
		if dark {
			back, ink = black, hex(pick[uint32](v, 0x54BE60, 0xFFE45C, 0xFF4848, 0x4C9CFF, 0x44FFFA, 0xFFFFFF))
		}
		c.still(func() { c.wash(back, back) })
		s := c.sides(v)
		speed, unit := v.fanSpeed()
		at, k := math.Floor(v.t/4), min(max((frac(v.t/4)-0.85)/0.15, 0), 1)
		at += k * k * (3 - 2*k)
		const pitch = 98
		for i := range 6 {
			n := int(math.Floor(at)) + i
			y := int(math.Round(240 + pitch*(float64(n)-at-2)))
			row := n % 5
			text := func(part, x, y, size int, s string) { c.live(spot{row, part, 1, -2}, x, y, size, square, ink, s) }
			right := func(s string) { text(2, 446-c.measure(square, 58, s), y+22, 58, s) }
			bar := func(level int) {
				c.rect(142, y+8, 130, 20, ink)
				c.rect(144, y+10, 126, 16, back)
				c.rect(144, y+10, 126*level/1000, 16, ink)
			}
			switch row {
			case 0, 1:
				c.chip(82, float64(y), 32, ink, back)
				text(0, 142, y-9, 38, s[row].name)
				text(1, 142, y+32, 46, orDash(celsius(s[row].temp)))
				right(orDash(s[row].load))
			case 2:
				c.card(82, float64(y), 27, ink, back)
				text(0, 142, y-9, 38, "RAM")
				bar(v.part(factRAM))
				right(number(v.facts[factRAM], "%"))
			case 3:
				c.disc(82, float64(y), 29, ink)
				c.disc(82, float64(y), 26, back)
				c.fan(82, float64(y), 22, v.spin[1], ink, back)
				text(0, 142, y-9, 38, "GPU FAN")
				text(1, 142, y+32, 46, speed+unit)
			case 4:
				c.drive(82, float64(y), 28, ink, back)
				text(0, 142, y-9, 38, "DISK")
				bar(v.part(factDisk))
				right(number(v.facts[factDisk], "%"))
			}
			line := y + pitch/2
			if dark {
				for x := 4; x < 480; x += 9 {
					c.rect(x, line-1, 6, 2, ink)
				}
			} else {
				c.rect(0, line-1, lcdSize, 2, ink)
				reach := int(math.Sqrt(max(232*232-math.Pow(float64(line-240), 2), 0)))
				c.disc(float64(240-reach+8), float64(line), 5, ink)
				c.disc(float64(240+reach-8), float64(line), 5, ink)
			}
		}
	}
}

func drawOmenTemp(c *canvas, v *view) {
	p := pick(v, [2]uint32{0xFF10F0, 0x00C4FF}, [2]uint32{0x40E0F4, 0xFF4060}, [2]uint32{0xFF6A30, 0xE0FF30},
		[2]uint32{0x30B8F4, 0x3CFF60}, [2]uint32{0xFF2080, 0xFFD030}, [2]uint32{0xFF3038, 0xB00000})
	top, low := hex(p[0]), hex(p[1])
	c.still(func() {
		c.wash(top, low)
		c.disc(240, 240, 200, black)
		for x := 138; x < 342; x++ {
			c.rect(x, 239, 1, 2, mix(low, top, float64(x-138)/204))
		}
	})
	for i, s := range c.sides(v) {
		y := 220 + 142*i
		text, unit := s.temp, "°C"
		if text == "" { // the load is better than nothing
			text, unit = s.load, ""
		}
		c.textAt(148, y-78, 38, square, white, s.name)
		c.live(spot{148, y, 92, 0}, 148, y, 92, square, white, orDash(strings.TrimSuffix(text, "°")))
		if unit != "" {
			x := max(304, 156+c.measure(square, 92, strings.TrimSuffix(text, "°")))
			c.textAt(x, y-48, 34, square, white, "°")
			c.textAt(x, y, 50, square, white, "C")
		}
	}
}

func board(which int, date bool) func(*canvas, *view) {
	return func(c *canvas, v *view) {
		p := pick(v, [5]uint32{0x40D4C8, 0x58C468, 0xCCE850, 0xFF9420, 0xFF4418}, [5]uint32{0x58D858, 0x3CF0D8, 0x58B4FF, 0xA820FF, 0xFF1820}, [5]uint32{0xFF9800, 0xFFC800, 0xFFEC40, 0xDC20F4, 0x6828FF},
			[5]uint32{0x40D4C8, 0x58C468, 0xCCE850, 0xFF9420, 0xFF4418}, [5]uint32{0x58D858, 0x3CF0D8, 0x58B4FF, 0xA820FF, 0xFF1820}, [5]uint32{0xFF9800, 0xFFC800, 0xFFEC40, 0xDC20F4, 0x6828FF})
		var cols [5]rgba
		for i := range cols {
			cols[i] = hex(p[i])
		}
		around, main := gradient(cols[:]...), cols[2]
		track := mix(black, main, 0.2)
		s := c.sides(v)[which]
		ink := scale(main, 8, 100)
		c.still(func() {
			c.disk(240, 240, 214, func(_, dy float64) rgba {
				switch y := dy + 240; {
				case y < 102:
					return mix(hex(0x303030), main, 0.22)
				case y >= 106 && y < 226:
					return main
				case y >= 230 && y < 307:
					return mix(black, main, 0.74)
				case y >= 311 && y < 374:
					return mix(black, main, 0.52)
				case y >= 378:
					return mix(hex(0x303030), main, 0.22)
				}
				return hex(0x181818)
			})
			c.disc(376, 250, 88, black)
			if !date {
				w := c.measure(square, 42, s.name)
				c.chip(float64(240-w/2-12), 72, 17, main, mix(hex(0x303030), main, 0.22))
				c.textAt(240-w/2+14, 87, 42, square, main, s.name)
			}
			c.textAt(358, 312, 38, square, main, "C:")
		})
		if v.variant < 3 {
			c.gauge(ringKey{240, 240, 231, 9, 0, 360}, s.loadLevel, track, true, around)
		} else {
			for i := range 72 {
				col := track
				if i*1000 < s.loadLevel*72 {
					col = around(float64(i) / 71)
				}
				c.arc(240, 240, 231, 9, 5*float64(i)+1, 3, col)
			}
		}
		n := c.measure(square, 92, strings.TrimSuffix(s.load, "%"))
		c.live(spot{84, 200, 92, 0}, 84, 200, 92, square, ink, orDash(strings.TrimSuffix(s.load, "%")))
		if s.load != "" {
			c.textAt(84+n+8, 200, 44, square, ink, "%")
		}
		switch {
		case date:
			c.liveText(240, 88, 40, square, mix(main, white, 0.2), v.day.Format("2006/01/02"))
			c.textAt(96, 294, 62, square, ink, s.name)
			c.chip(150, 342, 20, ink, mix(black, main, 0.52))
		default:
			n = c.measure(square, 66, strings.TrimSuffix(s.temp, "°"))
			c.live(spot{88, 294, 66, 0}, 88, 294, 66, square, ink, orDash(strings.TrimSuffix(s.temp, "°")))
			if s.temp != "" {
				c.textAt(88+n+6, 294, 40, square, ink, "°C")
			}
			value, unit := v.fanSpeed()
			if which == 0 {
				value, unit = number(v.facts[factRAM], ""), "% RAM"
			}
			n = c.measure(square, 48, value)
			c.live(spot{96, 361, 48, 0}, 96, 361, 48, square, ink, value)
			c.textAt(96+n+6, 361, 38, square, ink, unit)
		}
		c.gauge(ringKey{376, 250, 71, 12, 225, 270}, v.part(factDisk), track, true, gradient(cols[0], cols[1], cols[3]))
		c.liveText(376, 266, 50, square, white, number(v.facts[factDisk], ""))
		clock := fmt.Sprintf("%s:%02d", v.clock, int(v.seconds)%60)
		left := 240 - c.measure(square, 42, clock)/2
		for i, r := range clock {
			c.live(spot{i, 424, 42, -3}, left, 424, 42, square, mix(cols[0], cols[3], float64(i)/7), string(r))
			left += c.measure(square, 42, string(r))
		}
	}
}

// single shows one value at a time for five seconds each.
func single(style int) func(*canvas, *view) {
	return func(c *canvas, v *view) {
		s := c.sides(v)
		rows := [4]meter{
			{"CPU", orDash(s[0].load), celsius(s[0].temp), s[0].loadLevel, black}, {"GPU", orDash(s[1].load), celsius(s[1].temp), s[1].loadLevel, black},
			{"RAM", number(v.facts[factRAM], "%"), "", v.part(factRAM), black}, {"STORAGE", number(v.facts[factDisk], "%"), "", v.part(factDisk), black},
		}
		m := rows[int(v.seconds)/5%4]
		w, green := square, hex(0x10D868)
		level := int(1000 * c.ease(spot{0, 0, 0, -4}, float64(m.level)/1000))
		switch style {
		case 0:
			c.gauge(ringKey{240, 240, 232, 9, 0, 360}, level, hex(0x68686C), false, gradient(hex(0x8038FF), hex(0xB428F0)))
		case 1:
			for i := range 60 {
				col := hex(0x303234)
				if i*1000 < level*60 {
					col = mix(hex(0x10A8FF), hex(0xF8C810), float64(i)/28)
				}
				x0, y0 := polar(240, 240, 202, float64(6*i))
				x1, y1 := polar(240, 240, 220, float64(6*i))
				c.stick(x0, y0, x1, y1, 7, 7, col)
			}
		case 2:
			w, green = bold, white
			c.still(func() {
				c.glow(20, 160, 150, hex(0x18A048), 0.9)
				c.glow(380, 90, 190, hex(0x1058C0), 0.9)
				c.glow(330, 420, 150, hex(0x30A0B0), 0.9)
				c.arc(240, 240, 238, 2, 0, 360, hex(0x707078))
			})
		}
		list := []part{{46, w, white, m.name}}
		if m.detail != "" {
			list = append(list, part{46, w, green, m.detail})
		}
		c.parts(240, 176, 16, list...)
		c.liveText(240, 314, 108, square, white, m.value)
	}
}

func drawOmenClock(c *canvas, v *view) {
	c.still(func() {
		sky := gradient(hex(0xFFB010), hex(0xF82028), hex(0xF85098))
		for y := range lcdSize {
			c.rect(0, y, lcdSize, 1, sky(float64(y)/479))
		}
	})
	c.liveText(240, 278, 116, square, white, v.clock)
}

func drawOmenLCDClock(c *canvas, v *view) {
	c.still(func() {
		c.disk(240, 240, 240, func(dx, dy float64) rgba {
			d := max(math.Hypot(dx, dy)/240-0.86, 0) / 0.14
			return mix(black, hex(0x505054), d*d)
		})
	})
	for i, x := range [5]float64{64, 154, 0, 272, 362} {
		if i == 2 {
			on := mix(white, scale(white, 14, 100), c.ease(spot{}, float64(int(v.seconds)%2)))
			c.rect(234, 212, 12, 12, on)
			c.rect(234, 260, 12, 12, on)
			continue
		}
		c.segment(x, 194, 54, 92, 11, v.clock[i], white)
	}
}

func omenAnalog(style int) func(*canvas, *view) {
	return func(c *canvas, v *view) {
		c.still(func() {
			if style == 0 {
				c.wash(hex(0x343434), hex(0x343434))
			}
			if style == 1 {
				c.glow(40, 150, 130, hex(0xB01820), 0.95)
				c.glow(390, 90, 180, hex(0x902868), 0.95)
				c.glow(330, 430, 150, hex(0xB08010), 0.95)
			}
			if style == 2 {
				c.disk(240, 240, 214, func(dx, dy float64) rgba {
					d := max(math.Hypot(dx, dy)/214-0.8, 0) / 0.2
					return mix(black, hex(0x4A4A4E), d*d)
				})
			}
			c.arc(240, 240, 238, 2, 0, 360, hex(0x707074))
			for i := range 12 {
				a := float64(30 * i)
				switch {
				case style == 2:
					x0, y0 := polar(240, 240, 216, a)
					x1, y1 := polar(240, 240, 234, a)
					c.stick(x0, y0, x1, y1, 5, 5, white)
				case style == 1 && i%3 != 0:
					x, y := polar(240, 240, 194, a)
					c.disc(x, y, 5, white)
				default:
					x, y := polar(240, 240, 190, a)
					c.text(int(x), int(y)+14, 40, regular, white, strconv.Itoa((i+11)%12+1))
				}
			}
		})
		h, m, s := v.seconds/43200, v.seconds/3600, v.seconds/60
		if style == 2 {
			c.hand(140, 20, h, hex(0xB0B0B4))
			c.hand(172, 11, m, white)
			c.hand(202, 5, s, white)
			c.disc(240, 240, 17, white)
			c.disc(240, 240, 9, black)
			return
		}
		c.hand(98, 11, h, white)
		c.hand(154, 8, m, white)
		// The second hand turns orange towards its tip.
		from, to := hex(0xF83068), hex(0xFFA020)
		for i := range 6 {
			x0, y0 := polar(240, 240, -40+36*float64(i), 360*s)
			x1, y1 := polar(240, 240, -4+36*float64(i), 360*s)
			c.stick(x0, y0, x1, y1, 4, 4, mix(from, to, float64(i)/5))
		}
		c.disc(240, 240, 17, from)
		c.disc(240, 240, 9, white)
	}
}

// drawGem and the two below take the place of the pictures and animations that
// HP ships. They show other motifs, because those are logos.
func drawGem(c *canvas, v *view) {
	pulse := 0.5 + 0.5*wave(v.t/5)
	col := gradient(hex(0xF05098), hex(0xF82838), hex(0xFFA020))
	c.glow(240, 240, 232, hex(0xF03040), 0.35+0.4*pulse)
	for i := range 6 {
		a0, a1 := float64(60*i), float64(60*(i+1))
		x0, y0 := polar(0, 0, 150, a0)
		x1, y1 := polar(0, 0, 150, a1)
		u0, w0 := polar(0, 0, 82, a0)
		u1, w1 := polar(0, 0, 82, a1)
		base := col((x0 + x1 + 300) / 600)
		light := 0.18 + 0.18*wave(v.t/6+float64(i)/6)
		c.at(240, 240, 1, 0).poly(x0, y0, x1, y1, u1, w1, u0, w0).fill(mix(scale(base, 78, 100), white, max(light, 0)))
		c.at(240, 240, 1, 0).poly(0, 0, u0, w0, u1, w1).fill(mix(base, white, 0.1+0.6*max(light, 0)))
	}
}

func drawCube(c *canvas, v *view) {
	c.still(func() { c.wash(hex(0x08080C), hex(0x14101C)) })
	turn, tilt := 2*math.Pi*v.t/8, -0.5+0.12*wave(v.t/11)
	sinA, cosA := math.Sincos(turn)
	sinB, cosB := math.Sincos(tilt)
	view := func(p [3]float64) (x, y, z float64) {
		x, z = p[0]*cosA+p[2]*sinA, -p[0]*sinA+p[2]*cosA
		return x, p[1]*cosB - z*sinB, p[1]*sinB + z*cosB
	}
	for i, f := range [6][3][3]float64{ // center, right, down
		{{0, 0, 1}, {1, 0, 0}, {0, 1, 0}}, {{1, 0, 0}, {0, 0, -1}, {0, 1, 0}}, {{0, 0, -1}, {-1, 0, 0}, {0, 1, 0}},
		{{-1, 0, 0}, {0, 0, 1}, {0, 1, 0}}, {{0, -1, 0}, {1, 0, 0}, {0, 0, 1}}, {{0, 1, 0}, {1, 0, 0}, {0, 0, -1}},
	} {
		if _, _, z := view(f[0]); z <= 0.01 {
			continue
		}
		at := func(u, w float64) (float64, float64) {
			var p [3]float64
			for k := range p {
				p[k] = f[0][k] + u*f[1][k] + w*f[2][k]
			}
			x, y, _ := view(p)
			return 240 + 122*x, 240 + 122*y
		}
		quad := func(u0, w0, u1, w1 float64, col rgba) {
			ax, ay := at(u0, w0)
			bx, by := at(u1, w0)
			cx, cy := at(u1, w1)
			dx, dy := at(u0, w1)
			c.at(0, 0, 1, 0).poly(ax, ay, bx, by, cx, cy, dx, dy).fill(col)
		}
		from := [6]rgba{hex(0xFFA838), hex(0x18A068), hex(0x7848F0), hex(0xF03878), hex(0x1878C8), hex(0x303038)}[i]
		to := [6]rgba{hex(0xF03030), hex(0x1848A8), hex(0xD840C0), hex(0xFFB040), hex(0x30D0C0), hex(0x18181C)}[i]
		const n = 14
		for k := range n {
			w0, w1 := -1+2*float64(k)/n, -1+2*float64(k+1)/n+0.02
			quad(-1, w0, 1, min(w1, 1), mix(from, to, float64(k)/(n-1)))
		}
		var star []float64
		for k := range 8 {
			r := []float64{0.55, 0.17}[k%2]
			s, q := math.Sincos(math.Pi * float64(k) / 4)
			x, y := at(r*s, -r*q)
			star = append(star, x, y)
		}
		c.at(0, 0, 1, 0).poly(star...).fill(mix(to, white, 0.88))
	}
}

func drawTunnel(c *canvas, v *view) {
	p := pick(v, [3]uint32{0x181414, 0x5A2010, 0xFF9020}, [3]uint32{0x08180C, 0x204820, 0x80C860}, [3]uint32{0x585048, 0x988C7C, 0xE8DCC8}, [3]uint32{0x103040, 0x3C7890, 0xC8F0FF})
	const n = 9
	step := v.t / 5
	c.glow(240, 240, 238, hex(p[2]), 0.18)
	for i := range n {
		size := 236 * (1 - (float64(i)+1-frac(step))/n)
		if size < 4 {
			continue
		}
		id := i - int(math.Floor(step))
		for side := range 4 {
			for k := range 5 { // stones along the side
				a, b := -1+2*float64(k)/5, -1+2*float64(k+1)/5
				h := rnd(((id%720)+720)*20+side*5+k, 7)
				col := mix(hex(p[0]), hex(p[1]), h)
				if h > 0.82 {
					col = mix(col, hex(p[2]), 0.45+0.4*wave(v.t/3+h*9))
				}
				col = mix(black, col, min(0.35+0.75*size/236, 1))
				inner := size - 236.0/n
				inner = max(inner, 0)
				r := math.Sqrt2 / 2
				c.at(240, 240, r, float64(45+90*side)).poly(a*size, -size, b*size, -size, b*inner, -inner, a*inner, -inner).fill(col)
			}
		}
		for side := range 4 {
			c.at(240, 240, math.Sqrt2/2*size, float64(45+90*side)).poly(-1, -1, 1, -1, 1, -0.985, -1, -0.985).fill(scale(hex(p[2]), 70, 100))
		}
	}
}
