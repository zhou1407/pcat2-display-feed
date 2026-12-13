package officialui

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/image/font"
)

// TestFontDot renders a small text sample with the "unit" font to check
// glyph coverage (e.g. the decimal point rendered inside the memory label).
func TestFontDot(t *testing.T) {
	dir := os.Getenv("OFFICIAL_DISPLAY_DIR")
	if dir == "" {
		t.Skip("OFFICIAL_DISPLAY_DIR not set")
	}
	cfg, err := os.ReadFile(filepath.Join(dir, "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := Init(dir, cfg); err != nil {
		t.Fatal(err)
	}
	face, _, err := getFontFace("unit")
	if err != nil {
		t.Fatal(err)
	}
	d := &font.Drawer{Face: face}
	for _, s := range []string{"r43172 / bb268df2", "r43172 / bb268d", "r43172 / 4765b65", "R26.04.1 / r7842", "r43172"} {
		t.Logf("width(%q) = %d", s, d.MeasureString(s).Round())
	}
	img := image.NewRGBA(image.Rect(0, 0, 200, 40))
	for y := 0; y < 40; y++ {
		for x := 0; x < 200; x++ {
			img.Set(x, y, color.RGBA{0, 0, 0, 255})
		}
	}
	samples := []string{"1.4/4", "3.2/16", "7.95v", "18.7w"}
	x := 4
	for _, s := range samples {
		drawTextWithAura(img, s, x+40, 20, face, color.RGBA{255, 255, 255, 255}, color.RGBA{0, 0, 0, 255})
		x += 48
	}
	out := os.Getenv("OFFICIAL_RENDER_OUT")
	if out == "" {
		out = "."
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(out, "fontdot.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}
