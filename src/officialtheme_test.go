package main

// officialtheme_test.go renders the official template pages with pcat2d's
// mapped board data (offline preview for the P2 data mapping).

import (
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"pcat2d/officialui"
)

func TestRenderOfficialWithBoardData(t *testing.T) {
	dir := os.Getenv("OFFICIAL_DISPLAY_DIR")
	if dir == "" {
		t.Skip("OFFICIAL_DISPLAY_DIR not set")
	}
	if !initOfficialTheme(dir, "") {
		t.Fatal("init official theme failed")
	}
	outDir := os.Getenv("OFFICIAL_RENDER_OUT")
	if outDir == "" {
		outDir = filepath.Join("preview_out", "official_real")
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}

	a := newOfficialPreviewApp()
	vals := a.officialValues(a.info)
	t.Logf("MemUsage=%q OSVersion=%q", vals["MemUsage"], vals["OSVersion"])
	for page := 0; page <= 3; page++ {
		img := officialui.RenderPage(page, vals)
		path := filepath.Join(outDir, "official_real_page"+strconv.Itoa(page)+".png")
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, img); err != nil {
			f.Close()
			t.Fatal(err)
		}
		f.Close()
		t.Logf("wrote %s", path)
	}
}
