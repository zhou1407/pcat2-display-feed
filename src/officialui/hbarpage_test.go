package officialui

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

// TestHBarPage draws the memory bar at the exact page2 geometry so the output
// can be diffed against official_real_page2.png.
func TestHBarPage(t *testing.T) {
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
	img := image.NewRGBA(image.Rect(0, 0, 172, 320))
	for y := 0; y < 320; y++ {
		for x := 0; x < 172; x++ {
			img.Set(x, y, color.RGBA{0, 0, 0, 255})
		}
	}
	drawHBar(img, 28, 66, 136, 24, 37.2, "1.4/4GB", fill)
	out := os.Getenv("OFFICIAL_RENDER_OUT")
	if out == "" {
		out = "."
	}
	f, err := os.Create(filepath.Join(out, "hbar_page.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}
