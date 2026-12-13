package officialui

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

// TestHBarLabel reproduces the memory bar label to inspect glyph rendering
// (e.g. whether the decimal point in "1.4/4GB" shows up).
func TestHBarLabel(t *testing.T) {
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
	fill := color.RGBA{255, 229, 0, 255}
	img := image.NewRGBA(image.Rect(0, 0, 200, 90))
	for y := 0; y < 90; y++ {
		for x := 0; x < 200; x++ {
			img.Set(x, y, color.RGBA{0, 0, 0, 255})
		}
	}
	drawHBar(img, 10, 6, 136, 24, 40, "1.4/4GB", fill)
	drawHBar(img, 10, 36, 136, 24, 40, "1.4/16GB", fill)
	face, _, err := getFontFace("unit")
	if err == nil {
		drawTextWithAura(img, "1.4/4GB 1.4/16GB", 100, 76, face, color.RGBA{255, 255, 255, 255}, color.RGBA{0, 0, 0, 255})
	}
	out := os.Getenv("OFFICIAL_RENDER_OUT")
	if out == "" {
		out = "."
	}
	f, err := os.Create(filepath.Join(out, "hbarlabel.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}
