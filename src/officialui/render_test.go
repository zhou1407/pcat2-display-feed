package officialui

// render_test.go renders the official template pages offline for visual checks.

import (
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func TestRenderOfficialPages(t *testing.T) {
	dir := os.Getenv("OFFICIAL_DISPLAY_DIR")
	if dir == "" {
		t.Skip("OFFICIAL_DISPLAY_DIR not set")
	}
	outDir := os.Getenv("OFFICIAL_RENDER_OUT")
	if outDir == "" {
		outDir = filepath.Join(dir, "render_out")
	}
	b, err := os.ReadFile(filepath.Join(dir, "config.json"))
	if err != nil {
		t.Fatalf("read config: %v", err)
	}
	if err := Init(dir, b); err != nil {
		t.Fatalf("init: %v", err)
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatalf("mkdir out: %v", err)
	}

	values := map[string]interface{}{
		"ActiveEgress": "wan", "GatewayDevice": "wired", "CellGeneration": "5",
		"ModemSignalStrength": 80, "BatterySoc": 65, "BatteryCharging": 1,

		"WanUP": "0.02", "WanDOWN": "0.02", "DailyDataUsage": "0.18", "MonthlyDataUsage": "6.42",
		"BatteryVoltage": "7.68v", "BatteryWattage": "-4.7w", "DCVoltage": "0.0v", "RemainingTime": "7:10",

		"Ping0": int64(72), "Ping1": int64(203), "Ping0Rate": "100", "Ping1Rate": "82",
		"LAN_IP": "172.16.0.1", "WAN_IP": "192.168.29.43", "PUBLIC_IP": "",
		"SSID": "photonicat2-46a4d89f", "SSID2": "[hai Novotech WiFi]_5G",

		"CpuUsages": []float64{35, 42, 18, 51, 30, 25, 47, 38},
		"MemUsagePercent": float64(42), "MemUsage": "3.2/16",
		"DiskUsagePercent": float64(31), "DiskNvmePercent": float64(5),
		"DiskNvmePresent": true, "DiskSDPercent": float64(60), "DiskSDPresent": true,
		"Uptime": "32m 38s", "OSVersion": "R26.04.1 / r7842", "SN": "0x1234ABCD",

		"ISPName": "China Unicom", "ModemNetworkInfo": "E-UTRA", "SimNumber": "",
		"ModemModel": "FM350-GL", "NetworkModeLabel": "Eth/WiFi/5G", "SimState": "Yes",
		"WiFiClientsCount": 0, "DHCPClientsCount": 1, "SdState": "No",
		"FanRPM": 0, "BoardTemperature": 41,
	}

	for page := 0; page <= 3; page++ {
		img := RenderPage(page, values)
		path := filepath.Join(outDir, "official_page"+strconv.Itoa(page)+".png")
		f, err := os.Create(path)
		if err != nil {
			t.Fatalf("create %s: %v", path, err)
		}
		if err := png.Encode(f, img); err != nil {
			f.Close()
			t.Fatalf("encode %s: %v", path, err)
		}
		if err := f.Close(); err != nil {
			t.Fatalf("close %s: %v", path, err)
		}
		t.Logf("wrote %s", path)
	}
}
