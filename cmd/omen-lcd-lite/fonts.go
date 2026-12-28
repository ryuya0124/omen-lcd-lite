package main

import (
	"bytes"
	"image"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
	"golang.org/x/sys/windows"
)

const (
	maxFontSize  = 32 << 20
	customPrefix = "custom:"
)

type fontItem struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Kind string `json:"kind"`
	Path string `json:"path,omitempty"`
}

type fontPreset struct {
	id, name, normal, light, bold string
}

var windowsPresets = []fontPreset{
	{"segoe", "Segoe UI", "segoeui.ttf", "segoeuil.ttf", "segoeuib.ttf"},
	{"bahnschrift", "Bahnschrift", "bahnschrift.ttf", "", ""},
	{"consolas", "Consolas", "consola.ttf", "", "consolab.ttf"},
	{"impact", "Impact", "impact.ttf", "", ""},
	{"georgia", "Georgia", "georgia.ttf", "", "georgiab.ttf"},
	{"comic", "Comic Sans", "comic.ttf", "", "comicbd.ttf"},
	{"yugothic", "游ゴシック UI", "YuGothM.ttc", "YuGothR.ttc", "YuGothB.ttc"},
	{"meiryo", "メイリオ", "meiryo.ttc", "", "meiryob.ttc"},
}

func customFontDirs() []string {
	dirs := []string{appFile(os.UserConfigDir, "fonts")}
	if exe, err := os.Executable(); err == nil {
		dirs = append(dirs, filepath.Join(filepath.Dir(exe), "fonts"))
	}
	return dirs
}

func fontExtension(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".ttf", ".otf", ".ttc":
		return true
	}
	return false
}

func validFontName(name string) bool {
	return filepath.IsLocal(name) && !strings.ContainsAny(name, "/\\:") && !strings.Contains(name, "..") && fontExtension(name)
}

// 追加フォントは指定フォルダの中だけで開く。直接指定したパスにも同じ容量制限と検証を適用する。
func readFont(dir, name string, preferUI bool) (parsed *opentype.Font) {
	if !fontExtension(name) {
		return nil
	}
	var file *os.File
	var err error
	if dir == "" {
		file, err = os.Open(name)
	} else {
		if !validFontName(name) {
			return nil
		}
		file, err = os.OpenInRoot(dir, name)
	}
	if err != nil {
		return nil
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > maxFontSize {
		return nil
	}
	data := make([]byte, info.Size())
	if _, err := io.ReadFull(file, data); err != nil {
		return nil
	}
	// 壊れたテーブルで解析が中断しても他のフォントを使えるようにする。
	defer func() {
		if recover() != nil {
			parsed = nil
		}
	}()
	if !bytes.HasPrefix(data, []byte("ttcf")) {
		parsed, err = opentype.Parse(data)
	} else {
		collection, parseErr := opentype.ParseCollection(data)
		if parseErr != nil || collection.NumFonts() == 0 {
			return nil
		}
		parsed, err = collection.Font(0)
		// 游ゴシックのコレクションでは同梱された UI 書体を優先する。
		if preferUI {
			for i := range collection.NumFonts() {
				if f, fontErr := collection.Font(i); fontErr == nil && f.NumGlyphs() > 0 && strings.Contains(fontFamily(f), " UI") {
					return f
				}
			}
		}
	}
	if err != nil || parsed.NumGlyphs() == 0 {
		return nil
	}
	return parsed
}

func fontFamily(f *opentype.Font) (family string) {
	defer func() {
		if recover() != nil {
			family = ""
		}
	}()
	for _, id := range []sfnt.NameID{sfnt.NameIDFamily, sfnt.NameIDTypographicFamily} {
		if name, err := f.Name(nil, id); err == nil && strings.TrimSpace(name) != "" {
			return strings.TrimSpace(name)
		}
	}
	return ""
}

func windowsFont(name string) *opentype.Font {
	if name == "" {
		return nil
	}
	dir, err := windows.GetWindowsDirectory()
	if err != nil {
		return nil
	}
	return readFont(filepath.Join(dir, "Fonts"), name, strings.HasPrefix(name, "YuGoth"))
}

func (p fontPreset) regularFont() *opentype.Font {
	f := windowsFont(p.normal)
	if f == nil && p.id == "yugothic" {
		f = windowsFont("YuGothR.ttc")
	}
	return f
}

func listFonts() []fontItem {
	items := []fontItem{{ID: "auto", Name: "標準（テンプレートごと）", Kind: "auto"}}
	for _, p := range windowsPresets {
		if p.regularFont() != nil {
			items = append(items, fontItem{ID: p.id, Name: p.name, Kind: "preset"})
		}
	}
	items = append(items,
		fontItem{ID: "square", Name: "スクエア計器・自前描画", Kind: "preset"},
		fontItem{ID: "gofont", Name: "Go Font・内蔵", Kind: "preset"})
	seen := make(map[string]bool)
	for _, dir := range customFontDirs() {
		entries, _ := os.ReadDir(dir)
		for _, entry := range entries {
			name := entry.Name()
			key := strings.ToLower(name)
			if !entry.Type().IsRegular() || !validFontName(name) || seen[key] {
				continue
			}
			f := readFont(dir, name, false)
			if f == nil {
				continue
			}
			seen[key] = true
			family := fontFamily(f)
			if family == "" {
				family = strings.TrimSuffix(name, filepath.Ext(name))
			}
			items = append(items, fontItem{customPrefix + name, family + "（追加フォント）", "custom", filepath.Join(dir, name)})
		}
	}
	return items
}

// 標準書体と内蔵フォントはプロセス内で一度だけ解析する。
var (
	goRegular = sync.OnceValue(func() *opentype.Font { f, _ := opentype.Parse(goregular.TTF); return f })
	goBold    = sync.OnceValue(func() *opentype.Font { f, _ := opentype.Parse(gobold.TTF); return f })
	fontFiles = [...]string{light: "segoeuil.ttf", regular: "segoeui.ttf", bold: "seguisb.ttf",
		tech: "bahnschrift.ttf", mono: "consolab.ttf", comic: "comicbd.ttf"}
	defaultFonts [len(fontFiles)]struct {
		once sync.Once
		font *opentype.Font
	}
	japaneseFont = sync.OnceValue(func() *opentype.Font {
		for _, name := range []string{"YuGothM.ttc", "YuGothR.ttc", "meiryo.ttc", "msgothic.ttc"} {
			if f := windowsFont(name); f != nil {
				return f
			}
		}
		return nil
	})
)

func goFont(w weight) *opentype.Font {
	if w == regular || w == light {
		return goRegular()
	}
	return goBold()
}

func openFace(f *opentype.Font, size int) font.Face {
	face, _ := opentype.NewFace(f, &opentype.FaceOptions{Size: float64(size), DPI: 72, Hinting: font.HintingNone})
	return face
}

func defaultFace(w weight, size int) font.Face {
	if w == square {
		return squareFace{float64(size)}
	}
	entry := &defaultFonts[w]
	entry.once.Do(func() {
		entry.font = windowsFont(fontFiles[w])
		if entry.font == nil {
			entry.font = goFont(w)
		}
	})
	return openFace(entry.font, size)
}

// nil はテンプレート標準、normal が nil の選択は自前のスクエア字体を表す。
type fontSelection struct {
	normal, lighter, heavier *opentype.Font
}

func selectFont(id string) *fontSelection {
	switch id {
	case "", "auto":
		return nil
	case "square":
		return &fontSelection{}
	case "gofont":
		return &fontSelection{normal: goRegular(), heavier: goBold()}
	}
	for _, p := range windowsPresets {
		if id == p.id {
			f := p.regularFont()
			if f == nil {
				return nil
			}
			return &fontSelection{normal: f, lighter: windowsFont(p.light), heavier: windowsFont(p.bold)}
		}
	}
	if name, custom := strings.CutPrefix(id, customPrefix); custom {
		for _, dir := range customFontDirs() {
			if f := readFont(dir, name, false); f != nil {
				return &fontSelection{normal: f}
			}
		}
	} else if f := readFont("", id, false); f != nil {
		return &fontSelection{normal: f}
	}
	return nil
}

func (s *fontSelection) face(w weight, size int) font.Face {
	f := s.normal
	switch {
	case w == light && s.lighter != nil:
		f = s.lighter
	case w != light && w != regular && s.heavier != nil:
		f = s.heavier
	}
	var primary font.Face
	if f == nil {
		primary = squareFace{float64(size)}
	} else {
		primary = openFace(f, size)
	}
	return &compositeFace{Face: primary, weight: w, size: size, letters: make(map[rune]fontLetter)}
}

// 文字の幅、輪郭、カーニングに同じ書体を使う。画像は従来どおり canvas.glyph が
// 合成した書体と文字、サブピクセル位置をキーに保持する。
type compositeFace struct {
	font.Face
	weight                      weight
	size                        int
	fallback, builtin, japanese font.Face
	letters                     map[rune]fontLetter
	digitWidth                  int
}

type fontLetter struct {
	face    font.Face
	char    rune
	bounds  fixed.Rectangle26_6
	advance fixed.Int26_6
}

// 解析時に読まれない輪郭データも検証し、異常に大きなマスクの生成を防ぐ。
func lookupLetter(face font.Face, r rune) (letter fontLetter) {
	defer func() {
		if recover() != nil {
			letter = fontLetter{}
		}
	}()
	if _, square := face.(squareFace); square {
		if _, ok := squareStrokes(r); !ok {
			return fontLetter{}
		}
	}
	bounds, advance, ok := face.GlyphBounds(r)
	const limit = fixed.Int26_6(lcdSize * 2 * 64)
	if !ok || advance < 0 || advance > limit || bounds.Min.X < -limit || bounds.Min.Y < -limit ||
		bounds.Max.X > limit || bounds.Max.Y > limit {
		return fontLetter{}
	}
	return fontLetter{face, r, bounds, advance}
}

func (f *compositeFace) letter(r rune) fontLetter {
	if letter, ok := f.letters[r]; ok {
		return letter
	}
	letter := lookupLetter(f.Face, r)
	if letter.face == nil {
		letter = f.fallbackLetter(r)
	}
	f.letters[r] = letter
	return letter
}

func (f *compositeFace) fallbackLetter(r rune) fontLetter {
	if f.fallback == nil {
		f.fallback = defaultFace(f.weight, f.size)
	}
	if letter := lookupLetter(f.fallback, r); letter.face != nil {
		return letter
	}
	if f.builtin == nil {
		f.builtin = openFace(goFont(f.weight), f.size)
	}
	if letter := lookupLetter(f.builtin, r); letter.face != nil {
		return letter
	}
	if f.japanese == nil && japaneseFont() != nil {
		f.japanese = openFace(japaneseFont(), f.size)
	}
	if f.japanese != nil {
		if letter := lookupLetter(f.japanese, r); letter.face != nil {
			return letter
		}
	}
	return lookupLetter(f.builtin, '?')
}

func (f *compositeFace) GlyphAdvance(r rune) (fixed.Int26_6, bool) {
	letter := f.letter(r)
	return letter.advance, letter.face != nil
}

func (f *compositeFace) GlyphBounds(r rune) (fixed.Rectangle26_6, fixed.Int26_6, bool) {
	letter := f.letter(r)
	return letter.bounds, letter.advance, letter.face != nil
}

func (letter fontLetter) glyph(dot fixed.Point26_6) (bounds image.Rectangle, mask image.Image, origin image.Point, advance fixed.Int26_6, ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()
	return letter.face.Glyph(dot, letter.char)
}

func (f *compositeFace) Glyph(dot fixed.Point26_6, r rune) (image.Rectangle, image.Image, image.Point, fixed.Int26_6, bool) {
	letter := f.letter(r)
	bounds, mask, origin, advance, ok := letter.glyph(dot)
	if !ok && letter.face == f.Face {
		letter = f.fallbackLetter(r)
		f.letters[r] = letter
		return letter.glyph(dot)
	}
	return bounds, mask, origin, advance, ok
}

func (f *compositeFace) Kern(left, right rune) (kern fixed.Int26_6) {
	a, b := f.letter(left), f.letter(right)
	if a.face != b.face {
		return 0
	}
	defer func() {
		if recover() != nil {
			kern = 0
		}
	}()
	return a.face.Kern(a.char, b.char)
}
