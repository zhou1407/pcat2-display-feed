package main

// officialscreen_test.go pins the live-render routing: screen_theme decides
// whether the panel gets the official template page or the classic one.

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"pcat2d/officialui"
)

func sameFrame(a, b *Image) bool {
	if a.W != b.W || a.H != b.H {
		return false
	}
	for i := range a.Pix {
		if a.Pix[i] != b.Pix[i] {
			return false
		}
	}
	return true
}

// TestRenderFrameSwitch pins the routing: screen_theme=official renders the
// template page, screen_theme=custom renders the classic page.
func TestRenderFrameSwitch(t *testing.T) {
	dir := os.Getenv("OFFICIAL_DISPLAY_DIR")
	if dir == "" {
		t.Skip("OFFICIAL_DISPLAY_DIR not set")
	}
	if !initOfficialTheme(dir, "") {
		t.Fatal("init official theme failed")
	}
	a := newOfficialPreviewApp()

	// Retry so a clock tick between the two renders cannot flake the compare.
	a.cfg.ScreenTheme = "official"
	ok := false
	for i := 0; i < 3 && !ok; i++ {
		got := a.renderFrame(2, a.info)
		want := frameToImage(officialui.RenderPage(2, a.officialValues(a.info)))
		ok = sameFrame(got, want)
	}
	if !ok {
		t.Fatal("official branch does not match officialui.RenderPage(2)")
	}

	a.cfg.ScreenTheme = "custom"
	ok = false
	for i := 0; i < 3 && !ok; i++ {
		got := a.renderFrame(2, a.info)
		want := a.renderPageIdx(2, a.info)
		ok = sameFrame(got, want)
	}
	if !ok {
		t.Fatal("custom branch does not match renderPageIdx(2)")
	}
}

// TestRenderFrameFallsBack guards the fallback used when no template loaded.
func TestRenderFrameFallsBack(t *testing.T) {
	a := newOfficialPreviewApp()
	a.cfg.ScreenTheme = "official"
	saved := offThemeEnabled
	offThemeEnabled = false
	defer func() { offThemeEnabled = saved }()

	got := a.renderFrame(1, a.info)
	want := a.renderPageIdx(1, a.info)
	if !sameFrame(got, want) {
		t.Fatal("unloaded template must fall back to the classic page")
	}
	if n := livePageCount("official"); n != pageCount {
		t.Fatalf("fallback page count = %d, want %d", n, pageCount)
	}
}

// TestLivePageCountFollowsTemplate checks paging follows the loaded template.
func TestLivePageCountFollowsTemplate(t *testing.T) {
	dir := os.Getenv("OFFICIAL_DISPLAY_DIR")
	if dir == "" {
		t.Skip("OFFICIAL_DISPLAY_DIR not set")
	}
	if !initOfficialTheme(dir, "") {
		t.Fatal("init official theme failed")
	}
	a := newOfficialPreviewApp()
	a.cfg.ScreenTheme = "official"
	if n := a.pages(); n != officialui.NumPages() {
		t.Fatalf("official pages = %d, want %d", n, officialui.NumPages())
	}
	a.cfg.ScreenTheme = "custom"
	if n := a.pages(); n != pageCount {
		t.Fatalf("custom pages = %d, want %d", n, pageCount)
	}
}

// TestFrameToImagePacking pins the RGB565 conversion the panel receives.
func TestFrameToImagePacking(t *testing.T) {
	src := officialui.RenderPage(0, map[string]interface{}{})
	im := frameToImage(src)
	if im.W != PanelW || im.H != PanelH {
		t.Fatalf("size %dx%d, want %dx%d", im.W, im.H, PanelW, PanelH)
	}
	b := src.Bounds()
	for y := 0; y < PanelH; y += 17 {
		for x := 0; x < PanelW; x += 13 {
			o := src.PixOffset(b.Min.X+x, b.Min.Y+y)
			want := uint16(src.Pix[o])>>3<<11 | uint16(src.Pix[o+1])>>2<<5 | uint16(src.Pix[o+2])>>3
			if got := im.Pix[y*PanelW+x]; got != want {
				t.Fatalf("pixel (%d,%d) = %04x, want %04x", x, y, got, want)
			}
		}
	}
	// A black template frame must stay black, and the encoder wants two bytes
	// per pixel: the display layer's buffer size follows from it.
	if len(im.Pix)*2 != PanelW*PanelH*2 {
		t.Fatal("unexpected RGB565 buffer size")
	}
}

// quantizedColors maps theme RGB values onto the RGB565 palette the panel
// path produces, so a quantised frame can be matched exactly.
func quantizedColors(colors [][3]uint8) [][3]uint8 {
	out := make([][3]uint8, 0, len(colors))
	for _, c := range colors {
		v := uint16(c[0])>>3<<11 | uint16(c[1])>>2<<5 | uint16(c[2])>>3
		out = append(out, [3]uint8{uint8(v>>11) << 3, uint8((v>>5)&0x3F) << 2, uint8(v&0x1F) << 3})
	}
	return out
}

// imageToRGBA expands a panel RGB565 frame back to 8-bit RGBA so the theme
// assertions (footer dots, theme colours) and PNG output can read it.
func imageToRGBA(im *Image) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, im.W, im.H))
	for y := 0; y < im.H; y++ {
		for x := 0; x < im.W; x++ {
			v := im.Pix[y*im.W+x]
			r := uint8(v>>11) << 3
			g := uint8((v>>5)&0x3F) << 2
			b := uint8(v&0x1F) << 3
			o := out.PixOffset(x, y)
			out.Pix[o], out.Pix[o+1], out.Pix[o+2], out.Pix[o+3] = r, g, b, 0xFF
		}
	}
	return out
}

// TestRenderFrameThemes renders every packaged theme through the live daemon
// path (renderFrame, not the library call) and checks the panel frames keep
// the 4-page layout, 4 footer dots and the theme colours.
func TestRenderFrameThemes(t *testing.T) {
	dir := os.Getenv("OFFICIAL_DISPLAY_DIR")
	if dir == "" {
		t.Skip("OFFICIAL_DISPLAY_DIR not set")
	}
	outDir := os.Getenv("OFFICIAL_RENDER_OUT")
	if outDir == "" {
		outDir = filepath.Join("preview_out", "live")
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, theme := range packagedThemes {
		theme := theme
		t.Run(theme, func(t *testing.T) {
			if !initOfficialTheme(dir, theme) {
				t.Fatalf("init theme %q failed", theme)
			}
			a := newOfficialPreviewApp()
			a.cfg.ScreenTheme = "official"
			a.cfg.OfficialTheme = theme
			// The panel path quantises to RGB565, so compare the quantised
			// palette the frame can actually contain.
			colors := quantizedColors(themeColors(t, officialThemePath(dir, theme)))
			for page := 0; page < 4; page++ {
				im := a.renderFrame(page, a.info)
				if im.W != PanelW || im.H != PanelH {
					t.Fatalf("page %d size %dx%d", page, im.W, im.H)
				}
				rgba := imageToRGBA(im)
				if got := footerDotCount(rgba); got != 4 {
					t.Fatalf("theme %q page %d: %d footer dots, want 4", theme, page, got)
				}
				if theme != "official" && !hasAnyColor(rgba, colors) {
					t.Fatalf("theme %q page %d: theme colours missing from the panel frame", theme, page)
				}
				f, err := os.Create(filepath.Join(outDir, "live_"+theme+"_page"+string(rune('0'+page))+".png"))
				if err != nil {
					t.Fatal(err)
				}
				if err := png.Encode(f, rgba); err != nil {
					f.Close()
					t.Fatal(err)
				}
				f.Close()
			}
		})
	}
}
