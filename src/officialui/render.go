package officialui

// render.go exposes the vendored official renderer to the rest of pcat2d.

import (
	"encoding/json"
	"image"
	"image/color"
	"image/draw"
	"strconv"
	"strings"
	"sync"
)

var (
	loadedMu sync.RWMutex
	loaded   bool
)

// Init loads the official template config and initialises fonts and assets.
// prefix is the directory containing the official assets/ tree.
func Init(prefix string, cfgJSON []byte) error {
	assetsPrefix = prefix
	fonts = buildFontTable(prefix)
	conf := Config{}
	if len(cfgJSON) > 0 {
		if err := json.Unmarshal(cfgJSON, &conf); err != nil {
			return err
		}
	}
	// The page count follows the shipped template instead of a fixed default:
	// pcat2d's 4-page config (no GPS page) must render 4 footer dots and wrap
	// paging at page 4, not keep a blank fifth page.
	pages := countTemplatePages(conf.DisplayTemplate.Elements)
	if pages == 0 {
		pages = cfgNumPages
	}
	loadedMu.Lock()
	cfg = conf
	cfgNumPages = pages
	totalNumPages = pages
	// A new template invalidates the section caches the vendored renderer
	// keeps between frames (top bar and footer fingerprints).
	configVersion++
	cacheTopBarStr = ""
	cacheFooterStr = ""
	loaded = true
	loadedMu.Unlock()
	if len(conf.DisplayTemplate.BgColor) >= 3 {
		setScreenBgColor(conf.DisplayTemplate.BgColor)
	}
	return nil
}

// countTemplatePages counts the "pageN" element lists of a display template.
func countTemplatePages(elements map[string][]DisplayElement) int {
	n := 0
	for key := range elements {
		if !strings.HasPrefix(key, "page") {
			continue
		}
		if _, err := strconv.Atoi(strings.TrimPrefix(key, "page")); err != nil {
			continue
		}
		n++
	}
	return n
}

// NumPages returns the number of template pages in the loaded config.
func NumPages() int { return cfgNumPages }

func blackFrame(w, h int) *image.RGBA {
	f := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(f, f.Bounds(), image.NewUniform(color.RGBA{0, 0, 0, 255}), image.Point{}, draw.Src)
	return f
}

// RenderPage renders template page pageIdx (0-based) into a fresh 172x320 RGBA
// frame using the supplied data values (official globalData key space). The
// official renderer draws the three regions into separate framebuffers, which
// mirrors how the daemon composites them onto the panel.
func RenderPage(pageIdx int, values map[string]interface{}) *image.RGBA {
	frame := blackFrame(PCAT2_LCD_WIDTH, PCAT2_LCD_HEIGHT)
	loadedMu.RLock()
	ready := loaded
	c := cfg
	loadedMu.RUnlock()
	if !ready {
		return frame
	}
	for k, v := range values {
		globalData.Store(k, v)
	}
	// Clamp instead of drawing an empty frame: paging past the last template
	// page would otherwise leave a blank screen.
	if pageIdx < 0 || pageIdx >= cfgNumPages {
		pageIdx = 0
	}
	// Every call composes a complete, independent frame, so the vendored
	// section caches must not skip drawing into the fresh buffers (a skipped
	// footer would otherwise show up as a black band with no page dots).
	cacheTopBarStr = ""
	cacheFooterStr = ""

	top := blackFrame(PCAT2_LCD_WIDTH, PCAT2_TOP_BAR_HEIGHT)
	if renderTopBar(top) {
		// keep the composed frame; the caller draws it regardless
	}
	middle := blackFrame(PCAT2_LCD_WIDTH, PCAT2_LCD_HEIGHT-PCAT2_TOP_BAR_HEIGHT-PCAT2_FOOTER_HEIGHT)
	renderMiddle(middle, &c, false, pageIdx)
	footer := blackFrame(PCAT2_LCD_WIDTH, PCAT2_FOOTER_HEIGHT)
	renderFooter(footer, pageIdx, cfgNumPages, false)

	draw.Draw(frame, image.Rect(0, 0, PCAT2_LCD_WIDTH, PCAT2_TOP_BAR_HEIGHT), top, image.Point{}, draw.Src)
	draw.Draw(frame, image.Rect(0, PCAT2_TOP_BAR_HEIGHT, PCAT2_LCD_WIDTH, PCAT2_LCD_HEIGHT-PCAT2_FOOTER_HEIGHT), middle, image.Point{}, draw.Src)
	draw.Draw(frame, image.Rect(0, PCAT2_LCD_HEIGHT-PCAT2_FOOTER_HEIGHT, PCAT2_LCD_WIDTH, PCAT2_LCD_HEIGHT), footer, image.Point{}, draw.Src)
	return frame
}
