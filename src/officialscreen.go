package main

// officialscreen.go wires the official template renderer into the live panel
// path. screen_theme=official renders the template pages through
// officialui.RenderPage; screen_theme=custom keeps the classic pages.go UI as a
// fallback, so a missing or rejected template never leaves a blank screen.

import (
	"image"

	"pcat2d/officialui"
)

// themeOfficial reports whether theme selects the official template renderer.
func themeOfficial(theme string) bool { return theme == "official" && offThemeEnabled }

// livePageCount reports how many pages the active renderer shows. The classic
// UI has a fixed pageCount; the template counts its own pages from the shipped
// config (4 in ours, because the GPS page is dropped).
func livePageCount(theme string) int {
	if themeOfficial(theme) {
		if n := officialui.NumPages(); n > 0 {
			return n
		}
	}
	return pageCount
}

// renderFrame renders page through the renderer selected by screen_theme.
func (a *App) renderFrame(page int, s SysInfo) *Image {
	a.mu.Lock()
	theme := a.cfg.ScreenTheme
	a.mu.Unlock()
	if themeOfficial(theme) {
		if im := a.renderOfficialPage(page, s); im != nil {
			return im
		}
	}
	return a.renderPageIdx(page, s)
}

// renderOfficialPage renders one template page and converts it to the panel
// framebuffer. It returns nil while no template is loaded.
func (a *App) renderOfficialPage(page int, s SysInfo) *Image {
	if !offThemeEnabled {
		return nil
	}
	if n := officialui.NumPages(); n > 0 && page >= n {
		page = 0
	}
	return frameToImage(officialui.RenderPage(page, a.officialValues(s)))
}

// frameToImage converts a 172x320 RGBA template frame into the big-endian
// RGB565 pixels the GC9307 receives, using the same bit packing as
// BufToRGB565.
func frameToImage(src *image.RGBA) *Image {
	im := NewImage(PanelW, PanelH)
	b := src.Bounds()
	for y := 0; y < PanelH && y < b.Dy(); y++ {
		for x := 0; x < PanelW && x < b.Dx(); x++ {
			o := src.PixOffset(b.Min.X+x, b.Min.Y+y)
			r := uint16(src.Pix[o]) >> 3
			g := uint16(src.Pix[o+1]) >> 2
			bl := uint16(src.Pix[o+2]) >> 3
			im.Pix[y*PanelW+x] = r<<11 | g<<5 | bl
		}
	}
	return im
}

// pages reports the page count of the active renderer; callers that already
// hold a.mu must use livePageCount(theme) instead.
func (a *App) pages() int {
	a.mu.Lock()
	theme := a.cfg.ScreenTheme
	a.mu.Unlock()
	return livePageCount(theme)
}
