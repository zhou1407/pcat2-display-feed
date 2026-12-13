package main

// official_values.go maps pcat2d's collected data onto the data keys used by
// the vendored official display template (officialui) and runs the collectors
// that template needs (dual ping, IPs/SSIDs, disk presence).

import (
	"context"
	"fmt"
	"log"
	"math"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"pcat2d/officialui"
)

const (
	officialAssetsDir = "/usr/share/pcat2d"
	// officialThemesDir holds the selectable color themes: one
	// <name>.json per theme, sharing the assets/ tree of the base dir.
	officialThemesDir = "themes"
	offPingSite0      = "1.1.1.1"
	offPingSite1      = "photonicat.com"
	offPingWindow     = 20
)

var (
	offThemeEnabled bool
	offThemePrefix  string
	offLoopsOnce    sync.Once
	offPingTimeRe   = regexp.MustCompile(`time=([0-9]+(?:\.[0-9]+)?)`)
	offIPAddrRe     = regexp.MustCompile(`\binet ([0-9.]+)/`)
	offIPv4Re       = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+$`)
)

type offPingState struct {
	mu     sync.RWMutex
	p0, p1 int64 // last ping: ms >= 0, -2 timeout, -1 unknown
	ok0    int
	ok1    int
	n0     int
	n1     int
}

type offPingValues struct {
	p0, p1 int64
	r0, r1 int
}

type offNetState struct {
	mu                  sync.RWMutex
	lanIP, wanIP        string
	publicIP            string
	ssidBoard, ssidPcie string
}

type offNetValues struct {
	lanIP, wanIP        string
	publicIP            string
	ssidBoard, ssidPcie string
}

type offDiskState struct {
	mu             sync.RWMutex
	nvme, sd       bool
	nvmePct, sdPct int
}

type offDiskValues struct {
	nvme, sd       bool
	nvmePct, sdPct int
}

// officialThemePath resolves a theme name to its config.json inside dir.
// "" / "official" / "default" select the shipped default config.json; any other
// name selects themes/<name>.json. An unknown or unsafe name logs and falls
// back to the default theme instead of failing the whole display.
func officialThemePath(dir, theme string) string {
	def := filepath.Join(dir, "config.json")
	name := strings.TrimSpace(theme)
	if name == "" || name == "official" || name == "default" {
		return def
	}
	for _, r := range name {
		if r == '_' || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			continue
		}
		log.Printf("pcat2d: invalid official theme name %q; using default theme", theme)
		return def
	}
	p := filepath.Join(dir, officialThemesDir, name+".json")
	if _, err := os.Stat(p); err != nil {
		log.Printf("pcat2d: official theme %q unavailable (%v); using default theme", name, err)
		return def
	}
	return p
}

// initOfficialTheme loads the official template config and assets. dir must
// contain config.json and an assets/ tree (default /usr/share/pcat2d); theme
// picks themes/<theme>.json instead of config.json when it is not ""/"official".
func initOfficialTheme(dir, theme string) bool {
	if v := os.Getenv("PCAT2D_OFFICIAL_DIR"); v != "" {
		dir = v
	}
	if dir == "" {
		dir = officialAssetsDir
	}
	cfgPath := officialThemePath(dir, theme)
	b, err := os.ReadFile(cfgPath)
	if err != nil {
		log.Printf("pcat2d: official theme unavailable: %v", err)
		return false
	}
	if err := officialui.Init(dir, b); err != nil {
		log.Printf("pcat2d: official theme init: %v", err)
		return false
	}
	offThemePrefix = dir
	offThemeEnabled = true
	log.Printf("pcat2d: official theme loaded from %s (%d pages)", cfgPath, officialui.NumPages())
	return true
}

func (a *App) startOfficialLoops() {
	if !offThemeEnabled {
		return
	}
	offLoopsOnce.Do(func() {
		go a.pingLoop()
		go a.netLoop()
		go a.diskLoop()
	})
}

func (a *App) pingLoop() {
	t := time.NewTicker(2 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-t.C:
			p0 := offPing(offPingSite0)
			p1 := offPing(offPingSite1)
			a.offPing.mu.Lock()
			a.offPing.p0, a.offPing.p1 = p0, p1
			a.offPing.n0++
			a.offPing.n1++
			if p0 >= 0 {
				a.offPing.ok0++
			}
			if p1 >= 0 {
				a.offPing.ok1++
			}
			if a.offPing.n0 > offPingWindow {
				a.offPing.n0 = offPingWindow
				if a.offPing.ok0 > offPingWindow {
					a.offPing.ok0 = offPingWindow
				}
			}
			if a.offPing.n1 > offPingWindow {
				a.offPing.n1 = offPingWindow
				if a.offPing.ok1 > offPingWindow {
					a.offPing.ok1 = offPingWindow
				}
			}
			a.offPing.mu.Unlock()
		case <-a.stop:
			return
		}
	}
}

func offPing(site string) int64 {
	if site == "" || site == "-" {
		return -1
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "ping", "-c", "1", "-W", "1", site).Output()
	if err != nil {
		return -2
	}
	if m := offPingTimeRe.FindStringSubmatch(string(out)); len(m) == 2 {
		if f, err := strconv.ParseFloat(m[1], 64); err == nil {
			return int64(math.Round(f))
		}
	}
	return -1
}

func (a *App) offPingSnapshot() offPingValues {
	a.offPing.mu.RLock()
	defer a.offPing.mu.RUnlock()
	rate := func(ok, n int) int {
		if n <= 0 {
			return 0
		}
		return ok * 100 / n
	}
	return offPingValues{
		p0: a.offPing.p0, p1: a.offPing.p1,
		r0: rate(a.offPing.ok0, a.offPing.n0),
		r1: rate(a.offPing.ok1, a.offPing.n1),
	}
}

func (a *App) netLoop() {
	t := time.NewTicker(10 * time.Second)
	defer t.Stop()
	iter := 0
	for {
		select {
		case <-t.C:
			a.pollNetInfo()
			iter++
			if iter%6 == 0 {
				a.pollPublicIP()
			}
		case <-a.stop:
			return
		}
	}
}

func (a *App) pollNetInfo() {
	ifaces := map[string]string{}
	if out, err := exec.Command("ip", "-4", "-o", "addr", "show").Output(); err == nil {
		for _, line := range strings.Split(string(out), "\n") {
			fields := strings.Fields(line)
			if len(fields) < 4 {
				continue
			}
			iface := strings.TrimSuffix(fields[1], ":")
			if m := offIPAddrRe.FindStringSubmatch(line); len(m) == 2 {
				ifaces[iface] = m[1]
			}
		}
	}
	wanIface := ""
	if out, err := exec.Command("ip", "route", "show", "default").Output(); err == nil {
		fields := strings.Fields(string(out))
		for i := 0; i < len(fields)-1; i++ {
			if fields[i] == "dev" {
				wanIface = fields[i+1]
				break
			}
		}
	}
	board, pcie := wifiSSIDs()
	a.offNet.mu.Lock()
	a.offNet.lanIP = ifaces["br-lan"]
	a.offNet.wanIP = ifaces[wanIface]
	if board != "" {
		a.offNet.ssidBoard = board
	}
	if pcie != "" {
		a.offNet.ssidPcie = pcie
	}
	a.offNet.mu.Unlock()
}

func (a *App) pollPublicIP() {
	a.offNet.mu.RLock()
	wan := a.offNet.wanIP
	a.offNet.mu.RUnlock()
	if wan == "" {
		return
	}
	urls := []string{"https://4.photonicat.com/ip.php", "https://api.ipify.org", "https://ifconfig.me/ip"}
	client := &http.Client{Timeout: 4 * time.Second}
	for _, u := range urls {
		resp, err := client.Get(u)
		if err != nil {
			continue
		}
		body := make([]byte, 64)
		n, _ := resp.Body.Read(body)
		resp.Body.Close()
		ip := strings.TrimSpace(string(body[:n]))
		if offIPv4Re.MatchString(ip) {
			a.offNet.mu.Lock()
			a.offNet.publicIP = ip
			a.offNet.mu.Unlock()
			return
		}
	}
}

func (a *App) offNetSnapshot() offNetValues {
	a.offNet.mu.RLock()
	defer a.offNet.mu.RUnlock()
	return offNetValues{
		lanIP: a.offNet.lanIP, wanIP: a.offNet.wanIP, publicIP: a.offNet.publicIP,
		ssidBoard: a.offNet.ssidBoard, ssidPcie: a.offNet.ssidPcie,
	}
}

// wifiSSIDs returns the onboard (USB) and PCIe AP SSIDs from the wireless uci
// config. The device path decides which radio is which.
func wifiSSIDs() (board, pcie string) {
	for i := 0; i < 4; i++ {
		path, _ := exec.Command("uci", "-q", "get", "wireless.radio"+strconv.Itoa(i)+".path").Output()
		ssid, _ := exec.Command("uci", "-q", "get", "wireless.default_radio"+strconv.Itoa(i)+".ssid").Output()
		p := strings.TrimSpace(string(path))
		s := strings.TrimSpace(string(ssid))
		if s == "" {
			continue
		}
		if strings.Contains(p, "usb") {
			if board == "" {
				board = s
			}
		} else if strings.Contains(p, "pcie") || strings.Contains(p, "pci") {
			if pcie == "" {
				pcie = s
			}
		}
	}
	return board, pcie
}

func (a *App) diskLoop() {
	a.pollDisk()
	t := time.NewTicker(60 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-t.C:
			a.pollDisk()
		case <-a.stop:
			return
		}
	}
}

func (a *App) pollDisk() {
	nvme, sd := false, false
	if ents, err := os.ReadDir("/sys/block"); err == nil {
		for _, e := range ents {
			name := e.Name()
			if strings.HasPrefix(name, "nvme") {
				nvme = true
			}
			if name == "mmcblk1" || strings.HasPrefix(name, "sd") {
				sd = true
			}
		}
	}
	a.offDisk.mu.Lock()
	a.offDisk.nvme, a.offDisk.sd = nvme, sd
	a.offDisk.mu.Unlock()
}

func (a *App) offDiskSnapshot() offDiskValues {
	a.offDisk.mu.RLock()
	defer a.offDisk.mu.RUnlock()
	return offDiskValues{nvme: a.offDisk.nvme, sd: a.offDisk.sd, nvmePct: a.offDisk.nvmePct, sdPct: a.offDisk.sdPct}
}

// officialValues builds the data-key map consumed by officialui.RenderPage.
func (a *App) officialValues(s SysInfo) map[string]interface{} {
	a.mu.Lock()
	modemOnline := a.modemOnline
	modemSignal := a.modemSignal
	modemRAT := a.modemRAT
	modemCarrier := a.modemCarrier
	modemModule := a.modemModule
	modemRx := a.modemRxBps
	modemTx := a.modemTxBps
	devCount := len(a.devices)
	usage := a.usage
	a.mu.Unlock()

	ping := a.offPingSnapshot()
	net := a.offNetSnapshot()
	disk := a.offDiskSnapshot()

	vals := map[string]interface{}{}

	vals["BatterySoc"] = s.BatteryPct
	charg := 0
	if s.Charging {
		charg = 1
	}
	vals["BatteryCharging"] = charg
	if modemOnline {
		vals["ActiveEgress"] = "mobile"
		vals["GatewayDevice"] = "mobile"
		vals["CellGeneration"] = ratGeneration(modemRAT)
		vals["ModemSignalStrength"] = signalPercent(modemSignal)
	} else if s.WANHasIP {
		vals["ActiveEgress"] = "wan"
		vals["GatewayDevice"] = "wired"
	}

	rxBytes, txBytes := float64(s.WANRxBps), float64(s.WANTxBps)
	if modemOnline {
		rxBytes, txBytes = modemRx, modemTx
	}
	vals["WanUP"] = fmt.Sprintf("%.2f", rxBytes*8/1e6)
	vals["WanDOWN"] = fmt.Sprintf("%.2f", txBytes*8/1e6)

	dayGB, monthGB := 0.0, 0.0
	if usage != nil {
		dayGB = float64(usage.DayBytes()) / 1e9
		monthGB = float64(usage.MonthBytes()) / 1e9
	}
	vals["DailyDataUsage"] = fmt.Sprintf("%.2f", dayGB)
	vals["MonthlyDataUsage"] = fmt.Sprintf("%.2f", monthGB)

	vals["BatteryVoltage"] = fmt.Sprintf("%.2f", float64(s.BatteryMV)/1000)
	vals["BatteryWattage"] = fmt.Sprintf("%.1f", math.Abs(s.PowerW))
	dcVolt := 0.0
	if s.ChargerOnline {
		dcVolt = float64(s.ChargerMV) / 1000
	}
	vals["DCVoltage"] = fmt.Sprintf("%.1f", dcVolt)
	vals["RemainingTime"] = remainingHM(s)

	vals["Ping0"] = ping.p0
	vals["Ping0Rate"] = strconv.Itoa(ping.r0)
	vals["Ping1"] = ping.p1
	vals["Ping1Rate"] = strconv.Itoa(ping.r1)
	vals["LAN_IP"] = net.lanIP
	vals["WAN_IP"] = net.wanIP
	vals["PUBLIC_IP"] = net.publicIP
	vals["SSID"] = net.ssidBoard
	vals["SSID2"] = net.ssidPcie

	cpu := make([]float64, len(s.CPU))
	for i, v := range s.CPU {
		cpu[i] = float64(v)
	}
	vals["CpuUsages"] = cpu
	memPct := 0.0
	if s.MemTotalKB > 0 {
		memPct = float64(s.MemTotalKB-s.MemAvailableKB) * 100 / float64(s.MemTotalKB)
	}
	vals["MemUsagePercent"] = memPct
	usedGB := float64(s.MemTotalKB-s.MemAvailableKB) / 1048576
	totalGB := float64(s.MemTotalKB) / 1048576
	vals["MemUsage"] = fmt.Sprintf("%.1f/%.0f", usedGB, totalGB)
	vals["DiskUsagePercent"] = float64(s.DiskPct)
	vals["DiskNvmePresent"] = disk.nvme
	vals["DiskNvmePercent"] = float64(disk.nvmePct)
	vals["DiskSDPresent"] = disk.sd
	vals["DiskSDPercent"] = float64(disk.sdPct)
	vals["Uptime"] = formatUptime(s.UptimeSec)
	vals["OSVersion"] = shortOSVersion(s.OSVersion)
	vals["SN"] = s.SN

	vals["ISPName"] = modemCarrier
	vals["ModemNetworkInfo"] = modemRAT
	vals["SimNumber"] = ""
	vals["ModemModel"] = modemModule
	vals["NetworkModeLabel"] = networkModeLabel(modemOnline, s)
	sim := "No"
	if modemOnline {
		sim = "Yes"
	}
	vals["SimState"] = sim
	vals["WiFiClientsCount"] = s.WifiBoard + s.WifiPcie
	vals["DHCPClientsCount"] = devCount
	sdState := "No"
	if disk.sd {
		sdState = "Yes"
	}
	vals["SdState"] = sdState
	vals["FanRPM"] = s.FanRPM
	vals["BoardTemperature"] = s.BoardTempC
	return vals
}

func ratGeneration(rat string) string {
	switch {
	case strings.HasPrefix(rat, "5"):
		return "5"
	case strings.HasPrefix(rat, "4"):
		return "4"
	case strings.HasPrefix(rat, "3"):
		return "3"
	}
	return "c"
}

func signalPercent(bars int) int {
	switch {
	case bars >= 4:
		return 100
	case bars == 3:
		return 75
	case bars == 2:
		return 50
	case bars == 1:
		return 25
	}
	return 0
}

func remainingHM(s SysInfo) string {
	if s.RemainSec <= 0 {
		return ""
	}
	h := s.RemainSec / 3600
	m := (s.RemainSec % 3600) / 60
	return fmt.Sprintf("%d:%02d", h, m)
}

func formatUptime(sec int64) string {
	if sec < 0 {
		sec = 0
	}
	d := sec / 86400
	h := (sec % 86400) / 3600
	m := (sec % 3600) / 60
	ss := sec % 60
	switch {
	case d > 0:
		return fmt.Sprintf("%dd %dh %dm", d, h, m)
	case h > 0:
		return fmt.Sprintf("%dh %dm %ds", h, m, ss)
	default:
		return fmt.Sprintf("%dm %ds", m, ss)
	}
}

func shortOSVersion(s string) string {
	s = strings.TrimPrefix(s, "ImmortalWrt SNAPSHOT ")
	s = strings.TrimPrefix(s, "ImmortalWrt ")
	s = strings.TrimSpace(s)
	// Official page fits something like "R26.04.1 / r7842"; compact ours to
	// "r43172 / bb268df2" so it is not clipped by the element width.
	if i := strings.IndexByte(s, '-'); i > 0 {
		rev := s[i+1:]
		if len(rev) > 6 {
			rev = rev[:6]
		}
		return s[:i] + " / " + rev
	}
	return s
}

func networkModeLabel(modemOnline bool, s SysInfo) string {
	parts := []string{}
	if s.WANHasIP {
		parts = append(parts, "Eth")
	}
	if s.WifiBoardUp || s.WifiPcieUp {
		parts = append(parts, "WiFi")
	}
	if modemOnline {
		parts = append(parts, "5G")
	}
	return strings.Join(parts, "/")
}
