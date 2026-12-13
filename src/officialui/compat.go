package officialui

import (
	"encoding/json"
	"image"
	"image/color"
	"sync"
	"time"
)

// Constants copied from upstream main.go (HEAD a13b0fa).
const (
	RST_PIN              = "GPIO122"
	DC_PIN               = "GPIO121"
	CS_PIN               = "GPIO13"
	BL_PIN               = "GPIO13"
	PCAT2_LCD_WIDTH      = 172
	PCAT2_LCD_HEIGHT     = 320
	PCAT2_X_OFFSET       = 34
	PCAT2_L_MARGIN       = 8
	PCAT2_R_MARGIN       = 7
	PCAT2_T_MARGIN       = 10
	PCAT2_B_MARGIN       = 7
	PCAT2_TOP_BAR_HEIGHT = 32
	PCAT2_FOOTER_HEIGHT  = 22

	STATE_UNKNOWN  = -1
	STATE_IDLE     = 0
	STATE_ACTIVE   = 1
	STATE_FADE_IN  = 2
	STATE_FADE_OUT = 3
	STATE_OFF      = 4

	DEFAULT_FPS              = 3
	SCROLL_FPS               = 30
	DEFAULT_IDLE_TIMEOUT     = 60 * time.Second
	ON_CHARGING_IDLE_TIMEOUT = 365 * 86400 * time.Second
	KEYBOARD_DEBOUNCE_TIME   = 40 * time.Millisecond
	ZERO_BACKLIGHT_DELAY     = 5 * time.Second
	OFF_TIMEOUT              = 3 * time.Second

	INTERVAL_DATA_COLLECT = 60 * time.Second

	ETC_USER_CONFIG_PATH   = "/etc/pcat2_mini_display-user_config.json"
	ETC_CONFIG_PATH        = "/etc/pcat2_mini_display-config.json"
	ETC_DEBIAN_CONFIG_PATH = "/etc/pcat2_mini_display-config_debian.json"
	WELCOME_MARKER_PATH    = "/tmp/pcat2_mini_display.welcomed"
)

// CustomMetricsConfig is part of Config in upstream; the theme renderer never
// reads it, so an empty placeholder keeps the JSON contract compiling.
type CustomMetricsConfig struct{}

// WiFiInterface mirrors upstream processData.go.
type WiFiInterface struct {
	Band              string `json:"band"`
	Device            string `json:"device"`
	DeviceType        string `json:"device_type"`
	Enabled           bool   `json:"enabled"`
	Encryption        string `json:"encryption"`
	Exist             bool   `json:"exist"`
	Hidden            string `json:"hidden"`
	Htmode            string `json:"htmode"`
	Password          string `json:"password,omitempty"`
	SSID              string `json:"ssid"`
	Frequency         string `json:"frequency,omitempty"`
	WiFiWan           bool   `json:"wifi_wan,omitempty"`
	WiFiWanSSID       string `json:"wifi_wan_ssid,omitempty"`
	WiFiWanAssociated bool   `json:"wifi_wan_associated,omitempty"`
}

var (
	PCAT_YELLOW = color.RGBA{255, 229, 0, 255}
	PCAT_WHITE  = color.RGBA{255, 255, 255, 255}
	PCAT_RED    = color.RGBA{226, 72, 38, 255}
	PCAT_GREY   = color.RGBA{98, 116, 130, 255}
	PCAT_GREEN  = color.RGBA{70, 235, 145, 255}
	PCAT_BLACK  = color.RGBA{0, 0, 0, 255}

	svgCache = make(map[string]*image.RGBA)

	wanInterface = "null"

	frameMutex   sync.RWMutex
	dataMutex    sync.RWMutex
	dynamicData  map[string]string
	imageCache   = make(map[string]*image.RGBA)
	imageCacheMu sync.RWMutex
	cfg          Config
	dftCfg       Config
	userCfg      Config
	currPageIdx  int
	fonts        map[string]FontConfig
	assetsPrefix = "."
	globalData   sync.Map

	// Renderer support globals normally defined in main.go.
	easingLookup     []int

	smsPagesImages []*image.RGBA

	lastActivity   = time.Now()
	lastActivityMu sync.Mutex

	numIntermediatePages = 15
	maxBacklight        = 100
	idleTimeout         = 60 * time.Second
	idleState           = STATE_ACTIVE

	battChargingStatus = false
	battSOC            = 0

	cfgNumPages    = 5
	configMutex    sync.RWMutex
	wifiInterfaces []WiFiInterface
)

// DisplayWrapper is the on-device DMA path; nil for offline rendering.
type DisplayWrapper struct{}

func (d *DisplayWrapper) FillRectangleWithImageOptimized(x, y, w, h int16, img *image.RGBA) error {
	return nil
}

var displayWrapper *DisplayWrapper

func isOpenWRT() bool { return true }

// wifi live/QR seams (wifiRadioLive.go upstream).
func refreshWifiLive() {}

// Store / hardware seams unused by offline rendering.
func setBacklight(brightness int) {}
func displayAsleep() bool         { return false }
func mergeConfigs() error         { return nil }

func secureUnmarshal(data []byte, v any) error { return json.Unmarshal(data, v) }

// Small seams that upstream provides from HTTP/collector files.
func isErrorSentinel(value string) bool                       { return false }
func getUserAgent() string                                    { return "pcat2d-theme" }
func rememberWebRegion(kind string, frame *image.RGBA)        {}
func tryPublishWebSnapshot()                                  {}
func displayNow() (time.Time, bool)                           { return time.Now(), true }
func durationToMs(d time.Duration) int                        { return int(d.Milliseconds()) }
func weAreRunning() bool                                      { return true }
func easingLookupFn(name string) func(float64) float64        { return func(t float64) float64 { return t } }

var (
	middleFrameWidth  = PCAT2_LCD_WIDTH
	middleFrameHeight = PCAT2_LCD_HEIGHT - PCAT2_TOP_BAR_HEIGHT - PCAT2_FOOTER_HEIGHT
)

// Ping / GPS / welcome / QR seams outside P1 scope.
const welcomeAnimDur = 7.0

func pingSiteDisplay(site, ptype string) string { return site }
func normalizePingType(t string) string         { return t }
func collapsePingLabel(label string) string     { return label }
func wifiQrFooterLine(pageIdx int) string       { return "" }

func drawGpsCompass(frame *image.RGBA, x0, y0, w, h int, course float64, hasFix bool, fill color.RGBA) {}

func welcomeAnimFrameInto(buf *image.RGBA, t float64, width, height int) (*image.RGBA, error) {
	return buf, nil
}

var (
	totalNumPages           int
	lenSmsPagesImages       int
	httpChangePageTriggered bool
	forceTopBarRedraw       bool
)