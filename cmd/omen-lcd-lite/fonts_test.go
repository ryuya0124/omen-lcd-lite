package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/math/fixed"
)

func testFontDir(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	t.Setenv("APPDATA", root)
	t.Setenv("HOME", root)
	dir := appFile(os.UserConfigDir, "fonts")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	return dir
}

func writeTestFont(t *testing.T, dir, name string, data []byte) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// テスト用の単一書体のTTCを作る。各テーブルの位置はファイルの先頭から数える。
func testCollection() []byte {
	data := append([]byte("ttcf\x00\x01\x00\x00\x00\x00\x00\x01\x00\x00\x00\x10"), goregular.TTF...)
	for i := range int(binary.BigEndian.Uint16(data[20:])) {
		offset := data[16+12+16*i+8:]
		binary.BigEndian.PutUint32(offset, binary.BigEndian.Uint32(offset)+16)
	}
	return data
}

func TestCustomFonts(t *testing.T) {
	dir := testFontDir(t)
	expected := map[string][]byte{"標準.ttf": goregular.TTF, "Bold.TTF": gobold.TTF, "Collection.ttc": testCollection()}
	for name, data := range expected {
		writeTestFont(t, dir, name, data)
	}
	got := make(map[string]fontItem)
	for _, item := range listFonts() {
		if _, exists := got[item.ID]; exists {
			t.Errorf("IDが重複しています: %q", item.ID)
		}
		got[item.ID] = item
	}
	if got["auto"].Kind != "auto" || got["auto"].Name != "標準（テンプレートごと）" || got["square"].Kind != "preset" || got["gofont"].Kind != "preset" {
		t.Fatal("標準または内蔵フォントがありません")
	}
	for name := range expected {
		id := "custom:" + name
		item := got[id]
		if item.Kind != "custom" || !strings.HasPrefix(item.Name, "Go") || !strings.HasSuffix(item.Name, "（追加フォント）") || item.Path != filepath.Join(dir, name) {
			t.Fatalf("%s の一覧項目が不正です: %+v", name, item)
		}
		for _, value := range []string{id, item.Path} {
			selected := selectFont(value)
			if selected == nil || selected.normal == nil || fontFamily(selected.normal)+"（追加フォント）" != item.Name {
				t.Fatalf("%q から書体を取得できません", value)
			}
		}
	}
}

func TestInvalidFonts(t *testing.T) {
	dir := testFontDir(t)
	writeTestFont(t, filepath.Dir(dir), "evil.ttf", goregular.TTF)
	bad := writeTestFont(t, dir, "broken.ttf", []byte("invalid"))
	writeTestFont(t, dir, "bad.ttc", []byte("ttcf"))
	writeTestFont(t, dir, "two..dots.otf", goregular.TTF)
	writeTestFont(t, dir, "wrong.txt", goregular.TTF)
	large := writeTestFont(t, dir, "large.ttf", goregular.TTF)
	if err := os.Truncate(large, maxFontSize+1); err != nil {
		t.Fatal(err)
	}
	for _, item := range listFonts() {
		if filepath.Dir(item.Path) == dir {
			t.Errorf("無効なフォントを列挙しました: %+v", item)
		}
	}
	for _, name := range []string{"../evil.ttf", `..\evil.ttf`, "two..dots.otf", "sub/font.ttf", `sub\font.ttf`, "C:evil.ttf", "wrong.txt"} {
		if validFontName(name) || selectFont("custom:"+name) != nil {
			t.Errorf("不正な名前を受け付けました: %q", name)
		}
	}
	for _, id := range []string{"custom:broken.ttf", "custom:bad.ttc", "custom:missing.otf", "custom:large.ttf", "custom:../evil.ttf", bad, large} {
		if selected := selectFont(id); selected != nil {
			t.Errorf("標準に戻りません: %q", id)
		}
	}
}

func TestFontConfigReload(t *testing.T) {
	dir := testFontDir(t)
	path := writeTestFont(t, dir, "sample.ttf", goregular.TTF)
	config, err := json.Marshal(map[string]string{"font": path})
	if err != nil {
		t.Fatal(err)
	}
	settings := writeTestFont(t, filepath.Dir(dir), "config.json", config)
	out := filepath.Join(t.TempDir(), "preview.jpg")
	o, err := parseOptions("render", []string{"-config", settings, "--template", "omen-clock", "--demo", "--out", out})
	if err != nil || o.font != path {
		t.Fatalf("設定ファイル: %q %v", o.font, err)
	}
	override, err := parseOptions("render", []string{"--config", settings, "-font", "square"})
	if err != nil || override.font != "square" {
		t.Fatalf("上書き: %q %v", override.font, err)
	}
	preview := func() []byte {
		t.Helper()
		if err := renderPreview(o); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	custom := preview()
	writeTestFont(t, dir, "sample.ttf", []byte("invalid"))
	broken := preview()
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	missing := preview()
	o.font = "auto"
	original := preview()
	if bytes.Equal(custom, original) || !bytes.Equal(broken, original) || !bytes.Equal(missing, original) {
		t.Error("再読み込み後の書体が正しくありません")
	}
}

func TestFontFallbackAndCache(t *testing.T) {
	c := testRenderer(t, "--font", "square").canvas
	f := c.face(regular, 42).(*compositeFace)
	if _, ok := f.letter('1').face.(squareFace); !ok {
		t.Fatal("選択した書体が使われていません")
	}
	for _, r := range "+°%日" {
		if r == '+' && f.letter(r).face == f.Face {
			t.Error("スクエアにない記号を補完できません")
		}
		advance, ok := f.GlyphAdvance(r)
		_, offset, boundsOK := f.GlyphBounds(r)
		_, _, _, width, glyphOK := f.Glyph(fixed.Point26_6{}, r)
		if !ok || !boundsOK || !glyphOK || advance <= 0 || offset != advance || width != advance {
			t.Errorf("%q の描画と幅の不一致", r)
		}
	}
	if f.Kern('1', '+') != 0 {
		t.Error("異なる書体にカーニングが適用されました")
	}
	draw := func() { c.text(240, 100, 42, regular, white, "1+2°%日") }
	draw()
	if allocs := testing.AllocsPerRun(100, draw); allocs != 0 {
		t.Errorf("キャッシュ済みの文字の描画で %v 回の割り当て", allocs)
	}
}

func TestFontTemplates(t *testing.T) {
	now := time.Date(2026, 1, 2, 10, 9, 36, 0, time.Local)
	sample := demoReading()
	for _, id := range []string{"gofont", "square"} {
		t.Run(id, func(t *testing.T) {
			for _, tpl := range templates {
				r := testRenderer(t, "--font", id, "--template", tpl.ID, "--fps", "0")
				data, err := r.frame(&sample, now, true)
				if err != nil || len(data) == 0 {
					t.Fatalf("%s の描画に失敗しました: %v", tpl.ID, err)
				}
				if r.canvas.selection == nil {
					t.Fatalf("%s で書体が選択されていません", tpl.ID)
				}
				switch tpl.ID {
				case "image-only", "omen-clock-simple", "omen-gem", "omen-cube", "omen-tunnel":
					continue // 文字のないテンプレート
				}
				if len(r.canvas.glyphs) == 0 {
					t.Fatalf("%s で文字が描画されていません", tpl.ID)
				}
				for key := range r.canvas.glyphs {
					face, ok := key.face.(*compositeFace)
					if !ok {
						t.Fatalf("%s で選択した書体が反映されていません", tpl.ID)
					}
					if _, square := face.Face.(squareFace); square != (id == "square") {
						t.Fatalf("%s の書体が違います", tpl.ID)
					}
				}
			}
		})
	}
}
