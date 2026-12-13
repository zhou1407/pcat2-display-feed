package main

// official_fixture_test.go builds the fixed board data set the offline official
// renders use, so the P2 data-mapping preview and the P3 theme previews show
// the same numbers.

import (
	"time"
)

func newOfficialPreviewApp() *App {
	a := &App{cfg: defaultConfig(), usage: NewUsageStore()}
	a.info = SysInfo{
		BatteryPct: 89, BatteryMV: 7953, BatteryMA: -2943, Charging: false, ChargerOnline: false,
		BoardTempC: 40, FanRPM: 0,
		CPU:            []int{12, 31, 22, 47, 19, 9, 33, 26},
		MemTotalKB:     3900000,
		MemAvailableKB: 2450000,
		DiskPct:        31,
		UptimeSec:      8420,
		OSVersion:      "ImmortalWrt SNAPSHOT r43172-bb268df233",
		Kernel:         "6.18.60",
		WANRxBps:       51200,
		WANTxBps:       8192,
		PowerW:         -18.7,
		RemainSec:      2*3600 + 35*60,
		WANHasIP:       true,
		WANUp:          true,
		LANUp:          true,
		WifiBoard:      2,
		WifiPcie:       1,
		WifiBoardUp:    true,
		WifiPcieUp:     true,
		SN:             "ARAZWO9C",
	}
	a.modemOnline = true
	a.modemRAT = "5G"
	a.modemCarrier = "中国联通"
	a.modemModule = "RM500Q-CN"
	a.modemSignal = 3
	a.modemRxBps = 2.4e6
	a.modemTxBps = 0.3e6
	a.devices = []Device{{Name: "LYC-SERVER"}, {Name: "iPhone-15"}, {Name: "NAS-01"}}

	now := time.Now()
	a.usage.data = usageFile{
		DayKey: dayKey(now), MonthKey: monthKey(now),
		DayRx: 1_800_000_000, DayTx: 120_000_000,
		MonthRx: 22_000_000_000, MonthTx: 1_500_000_000,
	}
	a.offPing.p0, a.offPing.p1 = 28, 46
	a.offPing.ok0, a.offPing.n0 = 20, 20
	a.offPing.ok1, a.offPing.n1 = 19, 20
	a.offNet.lanIP = "192.168.2.1"
	a.offNet.wanIP = "10.93.241.248"
	a.offNet.publicIP = "117.136.58.12"
	a.offNet.ssidBoard = "ImmortalWrt"
	a.offNet.ssidPcie = "ImmortalWrt-5G"
	return a
}
