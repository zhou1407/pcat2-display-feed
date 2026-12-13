package officialui

import (
	"fmt"
	"image"
	"image/color"
	"log"
	"math"
	"os"
	"strings"
	"sync"
	"time"
	"unicode"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
)

// Font caches and render helpers extracted verbatim from upstream utils.go.
var (
	fontCache = make(map[string]struct {
		face       font.Face
		fontHeight int
	})
	fontCacheMu sync.Mutex

	// Parsed font files keyed by path, so the multiple size variants of one
	// file (and especially the ~37MB CJK collection) are read and parsed once.
	parsedFontCache   = make(map[string]*opentype.Font)
	parsedFontCacheMu sync.Mutex
)

// parseFontFile reads and parses a TTF/OTF/TTC file, caching the result by path.
func parseFontFile(fontPath string) (*opentype.Font, error) {
	parsedFontCacheMu.Lock()
	if f, ok := parsedFontCache[fontPath]; ok {
		parsedFontCacheMu.Unlock()
		return f, nil
	}
	parsedFontCacheMu.Unlock()

	fontBytes, err := os.ReadFile(fontPath)
	if err != nil {
		return nil, fmt.Errorf("error reading font file: %v", err)
	}

	var ttfFont *opentype.Font
	// Handle TrueType Collections (.ttc files)
	if strings.HasSuffix(fontPath, ".ttc") {
		collection, err := opentype.ParseCollection(fontBytes)
		if err != nil {
			return nil, fmt.Errorf("error parsing font collection: %v", err)
		}
		// Get the first font from the collection
		ttfFont, err = collection.Font(0)
		if err != nil {
			return nil, fmt.Errorf("error getting font from collection: %v", err)
		}
	} else {
		// Handle single font files (.ttf, .otf)
		ttfFont, err = opentype.Parse(fontBytes)
		if err != nil {
			return nil, fmt.Errorf("error parsing font: %v", err)
		}
	}

	parsedFontCacheMu.Lock()
	parsedFontCache[fontPath] = ttfFont
	parsedFontCacheMu.Unlock()
	return ttfFont, nil
}

// preloadFonts warms every configured font face so the first render that
// needs one (e.g. CJK text arriving from the modem or an SMS) never pays the
// file read + parse cost inside the frame loop. Run it in a goroutine.
func preloadFonts() {
	start := time.Now()
	for name := range fonts {
		if _, _, err := getFontFace(name); err != nil {
			log.Printf("preloadFonts: %s: %v", name, err)
		}
	}
	log.Printf("Fonts preloaded in %dms", durationToMs(time.Since(start)))
}

// getFontFace loads (or returns cached) font.Face + its height.
func getFontFace(fontName string) (font.Face, int, error) {
	// 1) Check cache
	fontCacheMu.Lock()
	if entry, ok := fontCache[fontName]; ok {
		fontCacheMu.Unlock()
		return entry.face, entry.fontHeight, nil
	}
	fontCacheMu.Unlock()

	// 2) Not cached: load config
	cfg, ok := fonts[fontName]
	if !ok {
		return nil, 0, fmt.Errorf("font %s not found in mapping", fontName)
	}

	// 3) Read & parse the TTF/TTC (cached by path)
	ttfFont, err := parseFontFile(cfg.FontPath)
	if err != nil {
		return nil, 0, err
	}

	// 4) Create the face
	// HintingNone: softest glyph edges (max AA fringe). golang.org/x/image
	// has no HintingSlight — only None / Vertical / Full.
	face, err := opentype.NewFace(ttfFont, &opentype.FaceOptions{
		Size:    cfg.FontSize,
		DPI:     72,
		Hinting: font.HintingNone,
	})
	if err != nil {
		return nil, 0, err
	}

	// 5) Measure height
	metrics := face.Metrics()
	fontHeight := metrics.Ascent.Round() + metrics.Descent.Round()

	// 6) Store in cache
	fontCacheMu.Lock()
	fontCache[fontName] = struct {
		face       font.Face
		fontHeight int
	}{face: face, fontHeight: fontHeight}
	fontCacheMu.Unlock()

	return face, fontHeight, nil
}

// containsChinese checks if a string contains Chinese characters
func containsChinese(text string) bool {
	for _, r := range text {
		if unicode.In(r, unicode.Han) {
			return true
		}
	}
	return false
}

// getFontFaceForText returns the appropriate font face based on text content
func getFontFaceForText(baseFontName string, text string) (font.Face, int, error) {
	if containsChinese(text) {
		// Use Chinese font variant if available
		cjkFontName := baseFontName + "_cjk"
		return getFontFace(cjkFontName)
	}
	// Use regular font for non-Chinese text
	return getFontFace(baseFontName)
}

// Pre-allocated clear buffer for efficient frame clearing
var clearBuffer []uint8
var clearBufferColor color.RGBA = PCAT_BLACK

// screenBgColor is the background frames are cleared to. Defaults to black;
// set from display_template.bg_color on every config (re)merge.
var screenBgColor color.RGBA = PCAT_BLACK

// setScreenBgColor updates the clear color used by clearFrame. Accepts an
// [R,G,B] slice from the config; anything else resets to black. A change
// invalidates the top bar / footer frame caches — their content strings don't
// cover the background, so without this they would keep their old-color
// frames until the clock or page happened to change.
func setScreenBgColor(rgb []int) {
	c := PCAT_BLACK
	if len(rgb) >= 3 {
		c = color.RGBA{uint8(rgb[0]), uint8(rgb[1]), uint8(rgb[2]), 255}
	}
	if c != screenBgColor {
		screenBgColor = c
		cacheTopBarStr = ""
		cacheFooterStr = ""
	}
}

func clearFrame(frame *image.RGBA, width int, height int) {
	pixelsNeeded := width * height * 4

	// (Re)initialize the clear buffer when it is too small or the background
	// color changed since it was filled.
	if len(clearBuffer) < pixelsNeeded || clearBufferColor != screenBgColor {
		// Allocate larger buffer to handle future larger frames
		bufferSize := max(pixelsNeeded, PCAT2_LCD_WIDTH*PCAT2_LCD_HEIGHT*4)
		clearBuffer = make([]uint8, bufferSize)
		pattern := []uint8{screenBgColor.R, screenBgColor.G, screenBgColor.B, 255}
		for i := 0; i < len(clearBuffer); i += 4 {
			copy(clearBuffer[i:i+4], pattern)
		}
		clearBufferColor = screenBgColor
	}

	// Ensure frame buffer is correct size
	if len(frame.Pix) < pixelsNeeded {
		frame.Pix = make([]uint8, pixelsNeeded)
	}

	// Fast bulk copy instead of pixel-by-pixel clearing
	copy(frame.Pix[:pixelsNeeded], clearBuffer[:pixelsNeeded])
}

// Helper function for max since Go doesn't have built-in max for int

// preCalculateEasing pre-computes easing values to avoid math.Pow during transitions
func preCalculateEasing(numFrames int, frameWidth int) []int {
	if len(easingLookup) != numFrames {
		easingLookup = make([]int, numFrames)
		for i := 0; i < numFrames; i++ {
			t := float64(i) / float64(numFrames)
			et3 := 1 - math.Pow(1-t, 4) // Quartic easing
			easingLookup[i] = int(et3 * float64(frameWidth))
		}
	}
	return easingLookup
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
