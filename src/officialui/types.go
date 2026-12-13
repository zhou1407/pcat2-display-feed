package officialui

// Position defines X and Y coordinates.
type Position struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// Size defines width and height.
type Size struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

// DisplayElement represents one UI element to render.
type DisplayElement struct {
	Type        string       `json:"type"`
	Label       string       `json:"label"`
	Position    Position     `json:"position"`
	Font        string       `json:"font,omitempty"`
	Color       []int        `json:"color,omitempty"`
	Units       string       `json:"units,omitempty"`
	DataKey     string       `json:"data_key,omitempty"`
	// LabelDataKey, when set on an hbar, loads a string (e.g. MemUsage "3.2/16")
	// drawn centered over the bar; Units is appended if present ("GB" → "3.2/16GB").
	LabelDataKey string       `json:"label_data_key,omitempty"`
	UnitsFont    string       `json:"units_font,omitempty"`
	// UnitsDy nudges the units text vertically off wherever it would otherwise
	// land (negative = up, positive = down). A fine-tuning knob; for stacking
	// the unit under the value use UnitsBelow.
	UnitsDy      int          `json:"units_dy,omitempty"`
	// UnitsBelow, when > 0, moves the units onto their own line under the
	// value's left edge, with exactly this many pixels of clear space between
	// the two inks. Trailing units share the value's baseline 1px past its
	// advance width, which reads well at body sizes but not at display sizes:
	// against the GPS page's 62px speed digits the 12px "km/h" ends up nested
	// in the digits' bottom-right corner, and the panel has no spare width to
	// push it further right. 0 (the default) keeps the trailing placement.
	UnitsBelow   int          `json:"units_below,omitempty"`
	IconPath     string       `json:"icon_path,omitempty"`
	Enable       int          `json:"enable,omitempty"`
	Size         *Size        `json:"size,omitempty"`         // for icons, if provided
	Size2        *Size        `json:"_size,omitempty"`        // sometimes provided as _size
	GraphConfig  *GraphConfig `json:"graph_config,omitempty"` // for graph elements
	// AnchorAfterDataKey, when set on an icon, positions the icon immediately to
	// the right of the named text data_key's rendered value (Position.X is then
	// the text's start x, and the icon is offset by the measured text width plus
	// AnchorGap). This lets a trailing icon "stick" to variable-width text like
	// the battery remaining-time ("0:10" vs "12:30") instead of a fixed x.
	AnchorAfterDataKey string `json:"anchor_after_data_key,omitempty"`
	AnchorFont         string `json:"anchor_font,omitempty"` // font of the anchored text (defaults to "reg")
	AnchorGap          int    `json:"anchor_gap,omitempty"`  // extra px between text and icon
	// Align, when "center" on a text element, treats Position.X as the
	// horizontal center of the rendered value instead of its left edge
	// (e.g. the GPS speed centered on the panel regardless of digit count).
	Align string `json:"align,omitempty"`
}

// GraphConfig holds configuration for graph elements
type GraphConfig struct {
	GraphType     string `json:"graph_type"`      // e.g., "power"
	TimeFrameMins int    `json:"time_frame_mins"` // time frame in minutes
}

// DisplayTemplate holds pages of elements.
type DisplayTemplate struct {
	Elements map[string][]DisplayElement `json:"elements"`
	// BgColor is an optional [R,G,B] background for the whole screen. When
	// absent or invalid the background stays black.
	BgColor []int `json:"bg_color,omitempty"`
}

// Config represents the overall config JSON.
type Config struct {
	ScreenDimmerTimeOnBatterySeconds int                 `json:"screen_dimmer_time_on_battery_seconds"`
	ScreenDimmerTimeOnDCSeconds      int                 `json:"screen_dimmer_time_on_dc_seconds"`
	ScreenMaxBrightness              int                 `json:"screen_max_brightness"`
	ScreenMinBrightness              int                 `json:"screen_min_brightness"`
	PingSite0                        string              `json:"ping_site0"`
	PingSite1                        string              `json:"ping_site1"`
	// PingType0/1 select each row's probe: "icmp" (default), "tcp" (one TCP
	// handshake to host[:port], port 443 when omitted), "http" or "https"
	// (one GET, gen_204 style — any HTTP response counts; https times the
	// TLS handshake too). See pingModes.go.
	PingType0 string `json:"ping_type0,omitempty"`
	PingType1 string `json:"ping_type1,omitempty"`
	// ConfigVersion is the schema/feature version of the SHIPPED config.json;
	// it is bumped whenever a release adds config-driven features so the web
	// UI (and support) can tell what this firmware understands. mergeConfigs
	// forces the shipped value, so a stale copy in user_config never wins.
	// History: 100 = pre-versioned scheme, 101 = ping_type0/1 (tcp/http
	// ping), 102 = "https" ping type, 103 = show_wifi_qr (Wi-Fi QR pages).
	ConfigVersion int `json:"config_version,omitempty"`
	DisplayTemplate                  DisplayTemplate     `json:"display_template"`
	ShowSms                          bool                `json:"show_sms"`
	// ShowWifiQr shows one "scan to join" QR page per access point. A pointer
	// so "absent" (every user_config written before this existed) stays
	// distinct from false and inherits the shipped default, which is on.
	ShowWifiQr *bool `json:"show_wifi_qr,omitempty"`
	SmsLimitForScreen                int                 `json:"sms_limit_for_screen"`
	CustomMetrics                    CustomMetricsConfig `json:"custom_metrics,omitempty"`
	PublicIPLookup                   PublicIPLookup      `json:"public_ip_lookup,omitempty"`
	// ColorTheme is the name of the color theme the web UI last applied. The
	// firmware only round-trips it so the UI can highlight the active theme.
	ColorTheme string `json:"color_theme,omitempty"`
}

// PublicIPSource is one configurable endpoint used to resolve the public IP.
// Parser reuses the custom-metrics parser syntax: "stdout" (default, the whole
// trimmed body), "json:path.to.key", "regex:pattern", or "line:N". This lets
// users point at services that return plain text (icanhazip.com, ident.me) or
// JSON (ip-api.com) when the default photonicat.com endpoints are blocked.
type PublicIPSource struct {
	URL    string `json:"url"`
	Parser string `json:"parser,omitempty"`
}

// PublicIPLookup configures how the LCD's PUBLIC IP field is resolved. Sources
// are tried in order and the first one that returns a valid IP of the right
// family wins, so listing several gives automatic fallback. UserAgent, when
// non-empty, overrides the default request User-Agent (some services vary their
// output by client).
type PublicIPLookup struct {
	UserAgent string           `json:"user_agent,omitempty"`
	IPv4      []PublicIPSource `json:"ipv4,omitempty"`
	IPv6      []PublicIPSource `json:"ipv6,omitempty"`
}

// FontConfig holds parameters for a font.
type FontConfig struct {
	FontPath string  // path to TTF file
	FontSize float64 // in points
}

