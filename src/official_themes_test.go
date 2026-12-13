package main

// official_themes_test.go verifies the packaged display themes (P3): each theme
// file must load, keep the 4-page layout, render exactly 4 footer dots (the GPS
// page was dropped) and actually recolour the page it is applied to.

import (
	"encoding/json"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pcat2d/officialui"
)

var packagedThemes = []string{"official", "aurora", "neon_cyber", "sunset_synth", "mono_classic"}

// footerDotCount counts the page dots in the footer band by grouping the
// non-black pixel columns. Solid dots are 8 px wide and the selected page is a
// 16 px ring, with a 10 px gutter between slots, so a run ends after 3 dark
// columns.
func footerDotCount(img *image.RGBA) int {
	b := img.Bounds()
	y0, y1 := b.Max.Y-18, b.Max.Y
	count, inRun, gap := 0, false, 0
	for x := b.Min.X; x < b.Max.X; x++ {
		on := false
		for y := y0; y < y1; y++ {
			r, g, bl, _ := img.At(x, y).RGBA()
			if r > 0x0800 || g > 0x0800 || bl > 0x0800 {
				on = true
				break
			}
		}
		if on {
			if !inRun {
				count++
				inRun = true
			}
			gap = 0
		} else if inRun {
			gap++
			if gap >= 3 {
				inRun = false
			}
		}
	}
	return count
}

// themeColors collects the exact RGB values a theme file assigns to elements.
func themeColors(t *testing.T, path string) [][3]uint8 {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var doc struct {
		DisplayTemplate struct {
			Elements map[string][]struct {
				Color []uint8 `json:"color"`
			} `json:"elements"`
		} `json:"display_template"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	var out [][3]uint8
	for _, els := range doc.DisplayTemplate.Elements {
		for _, el := range els {
			if len(el.Color) == 3 {
				out = append(out, [3]uint8{el.Color[0], el.Color[1], el.Color[2]})
			}
		}
	}
	return out
}

// hasAnyColor reports whether one of the theme colours was actually painted.
func hasAnyColor(img *image.RGBA, colors [][3]uint8) bool {
	want := make(map[[3]uint8]bool, len(colors))
	for _, c := range colors {
		want[c] = true
	}
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, _ := img.At(x, y).RGBA()
			if want[[3]uint8{uint8(r >> 8), uint8(g >> 8), uint8(bl >> 8)}] {
				return true
			}
		}
	}
	return false
}

func TestPackagedThemes(t *testing.T) {
	dir := os.Getenv("OFFICIAL_DISPLAY_DIR")
	if dir == "" {
		t.Skip("OFFICIAL_DISPLAY_DIR not set")
	}
	outDir := os.Getenv("OFFICIAL_RENDER_OUT")
	if outDir == "" {
		outDir = filepath.Join("preview_out", "themes")
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}

	for _, theme := range packagedThemes {
		theme := theme
		t.Run(theme, func(t *testing.T) {
			cfgPath := officialThemePath(dir, theme)
			if theme == "official" {
				if !strings.HasSuffix(cfgPath, "config.json") {
					t.Fatalf("theme %q resolved to %s, want <dir>/config.json", theme, cfgPath)
				}
			} else if !strings.HasSuffix(cfgPath, filepath.Join("themes", theme+".json")) {
				t.Fatalf("theme %q resolved to %s, want <dir>/themes/%s.json", theme, cfgPath, theme)
			}
			if !initOfficialTheme(dir, theme) {
				t.Fatalf("init theme %q from %s failed", theme, dir)
			}
			if n := officialui.NumPages(); n != 4 {
				t.Fatalf("theme %q reports %d pages, want 4", theme, n)
			}
			colors := themeColors(t, cfgPath)
			if theme != "official" && len(colors) == 0 {
				t.Fatalf("theme %q defines no colours", theme)
			}
			a := newOfficialPreviewApp()
			vals := a.officialValues(a.info)
			for page := 0; page < 4; page++ {
				img := officialui.RenderPage(page, vals)
				if got := footerDotCount(img); got != 4 {
					t.Fatalf("theme %q page %d: %d footer dots, want 4", theme, page, got)
				}
				if theme != "official" && !hasAnyColor(img, colors) {
					t.Fatalf("theme %q page %d: none of the %d theme colours were drawn", theme, page, len(colors))
				}
				name := "theme_" + theme + "_page" + string(rune('0'+page)) + ".png"
				f, err := os.Create(filepath.Join(outDir, name))
				if err != nil {
					t.Fatal(err)
				}
				if err := png.Encode(f, img); err != nil {
					f.Close()
					t.Fatal(err)
				}
				f.Close()
			}
		})
	}
}

func TestOfficialThemeFallback(t *testing.T) {
	dir := t.TempDir()
	if got := officialThemePath(dir, ""); got != filepath.Join(dir, "config.json") {
		t.Fatalf("empty theme resolved to %s", got)
	}
	if got := officialThemePath(dir, "does_not_exist"); got != filepath.Join(dir, "config.json") {
		t.Fatalf("missing theme resolved to %s", got)
	}
	if got := officialThemePath(dir, "../etc/passwd"); got != filepath.Join(dir, "config.json") {
		t.Fatalf("traversal theme resolved to %s", got)
	}
	if got := officialThemePath(dir, "Aurora"); got != filepath.Join(dir, "config.json") {
		t.Fatalf("uppercase theme resolved to %s", got)
	}
}
