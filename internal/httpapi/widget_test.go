package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestFillStationSections(t *testing.T) {
	body := []byte(`{"time":"2026-12-11T00:00:00.601974952+02:00","online":true,"data":{"pd.iconWifiMode":1,"mppt.faultCode":0,"ems.minDsgSoc":0,"pd.iconOverloadState":0,"bmsMaster.totalDsgCap":4294967295,"ems.emsIsNormalFlag":1,"inv.cfgAcOutVoltage":230000,"bmsMaster.bmsHeartbeatVer":259,"pd.iconGasGenMode":0,"pd.iconBmsParallelMode":0,"pd.iconCoGasState":0,"bmsMaster.chgDsgState":2,"inv.invOutFreq":50,"inv.cfgFastChgWatts":2200,"bmsMaster.bqSysStatReg":128,"mppt.inAmp":0,"bmsMaster.errCode":0,"pd.usb1Watts":0,"inv.cfgAcXboost":0,"inv.outTemp":37,"bmsMaster.balanceState":64,"bmsMaster.ecloudOcv":65535,"pd.chgPowerDc":5,"mppt.dcdc12vAmp":0,"pd.iconUsbState":0,"ems.dsgCmd":1,"bmsMaster.remainTime":0,"inv.inputWatts":1162,"bmsMaster.fullCap":34905,"pd.iconBtMode":0,"bmsMaster.maxVolDiff":103,"pd.typec2Temp":26,"pd.typec1Watts":0,"bmsMaster.hwEdition":[86,48,46,48,46,48],"pd.soc":68,"pd.iconFactoryState":0,"inv.invOutAmp":820,"pd.iconChgStationState":0,"ems.chgAmp":34500,"ems.bms2Online":0,"bmsMaster.remainCap":23864,"ems.paraVolMax":55997,"pd.iconCarState":0,"inv.dcInAmp":0,"mppt.carOutAmp":40,"bmsMaster.vol":56273,"bmsMaster.cellSeriesNum":14,"pd.iconWifiState":0,"bmsMaster.type":1,"inv.cfgAcEnabled":1,"bmsMaster.sysState":2,"mppt.chgType":0,"bmsMaster.mosState":3,"pd.iconBmsErrState":0,"mppt.cfgChgType":0,"pd.iconBmsErrMode":0,"inv.acPassByAutoEn":0,"pd.iconEcoState":0,"inv.dischargeType":0,"pd.carState":0,"pd.invUsedTime":28685337,"pd.iconAcFreqMode":0,"ems.f32LcdShowSoc":68.35983,"mppt.carTemp":0,"pd.chgPowerAc":963537,"mppt.outWatts":16,"pd.beepState":1,"pd.iconPackHeaterState":0,"pd.wifiAutoRcvy":0,"pd.remainTime":41,"bmsMaster.maxCellTemp":37,"ems.maxChargeSoc":100,"mppt.outAmp":2,"mppt.chgPauseFlag":0,"inv.chargerType":1,"pd.chgSunPower":0,"pd.lcdBrightness":100,"pd.iconRechgTimeState":0,"bmsMaster.maxMosTemp":35,"pd.lcdOffSec":300,"pd.iconTransSwState":0,"pd.iconTypecMode":0,"inv.acInVol":208724,"ems.openUpsFlag":0,"pd.sysVer":17106525,"pd.iconOverloadMode":0,"mppt.dc24vTemp":26,"ems.bmsWarningState":0,"bmsMaster.cellVol":[4007,4013,4018,4012,4019,3917,4020,4020,3940,4016,4018,4014,4020,4018],"mppt.xt60ChgType":0,"bmsMaster.cellNtcNum":2,"pd.iconFactoryMode":0,"ems.bms0Online":3,"inv.cfgAcOutFreq":1,"pd.iconFanMode":1,"inv.errCode":0,"mppt.dcdc12vWatts":0,"pd.dcOutState":0,"mppt.cfgDcChgCurrent":0,"ems.dsgRemainTime":7158,"bmsMaster.openBmsIdx":1,"pd.mpptUsedTime":0,"ems.maxAvailableNum":1,"bmsMaster.realSoh":0.0,"mppt.mpptTemp":22,"pd.iconWirelessChgMode":0,"pd.wifiRssi":0,"ems.bms1Online":0,"bmsMaster.productType":13,"ems.bmsModel":1,"pd.iconSolarBracketState":0,"kit.maxKitNum":2,"bmsMaster.minCellVol":3917,"pd.iconCoGasMode":0,"pd.iconChgStationMode":0,"pd.iconGasGenState":0,"pd.usb2Watts":0,"pd.iconRcMode":0,"inv.cfgSlowChgWatts":1000,"bmsMaster.f32ShowSoc":68.369484,"mppt.dc24vState":0,"pd.wattsInSum":1159,"pd.wifiVer":0,"pd.iconLowTempMode":0,"inv.cfgAcWorkMode":0,"bmsMaster.bmsFault":0,"bmsMaster.diffSoc":9.198685,"pd.iconInvParallelState":0,"pd.typec2Watts":0,"pd.iconTypecState":0,"pd.iconCarMode":1,"inv.outputWatts":176,"bmsMaster.soh":87,"pd.iconRcState":0,"bmsMaster.calendarSch":0.0,"kit.availableDataLen":83,"kit.productInfoDetails":[{"protocolAvaiFlag":0,"sn":"","productType":0,"productDetail":0,"procedureState":0,"appVersion":0,"loaderVersion":0,"curPower":0,"f32Soc":0.0,"soc":0},{"protocolAvaiFlag":0,"sn":"","productType":0,"productDetail":0,"procedureState":0,"appVersion":0,"loaderVersion":0,"curPower":0,"f32Soc":0.0,"soc":0}],"bmsMaster.soc":68,"bmsMaster.num":0,"pd.iconHiTempState":0,"mppt.inVol":2,"pd.iconHiTempMode":0,"pd.iconEcoMode":0,"inv.fanState":1,"pd.standByMode":60,"bmsMaster.cellTemp":[36,37],"ems.chgVol":58273,"pd.dsgPowerDc":3900,"bmsMaster.inputWatts":0,"pd.typccUsedTime":695753,"inv.invOutVol":208359,"ems.chgState":1,"pd.carUsedTime":571108,"inv.acInFreq":50,"inv.chgPauseFlag":0,"ems.fanLevel":0,"pd.iconBmsParallelState":0,"pd.wirelessWatts":0,"mppt.carOutVol":129,"pd.iconSocUpsMode":0,"inv.dcInVol":0,"pd.iconSolarBracketMode":0,"ems.minOpenOilEbSoc":0,"bmsMaster.packSn":[48,48,48,48,48,48,48,48,48,48,48,48,48,48,48,48],"ems.paraVolMin":54897,"inv.dcInTemp":47,"mppt.dcdc12vVol":0,"bmsMaster.amp":16306,"pd.wattsOutSum":179,"pd.iconWindGenMode":0,"bmsMaster.cycleSoh":0.0,"mppt.carOutWatts":51,"mppt.outVol":541,"pd.iconUsbMode":0,"inv.acDipSwitch":2,"bmsMaster.totalChgCap":4294967295,"pd.iconWindGenState":0,"pd.iconBtState":0,"bmsMaster.cellId":1,"bmsMaster.allErrCode":0,"mppt.chgState":0,"bmsMaster.productDetail":2,"bmsMaster.targetSoc":68.365906,"mppt.carState":1,"bmsMaster.designCap":40000,"pd.typec1Temp":25,"bmsMaster.allBmsFault":0,"pd.dsgPowerAc":815026,"pd.dcInUsedTime":34,"pd.iconLowTempState":0,"pd.model":1,"bmsMaster.actSoc":68.0,"inv.cfgStandbyMin":360,"ems.openBmsIdx":1,"pd.iconFanState":0,"bmsMaster.sysVer":16844068,"pd.carTemp":0,"inv.acInAmp":5588,"pd.qcUsb2Watts":0,"bmsMaster.maxCellVol":4020,"bmsMaster.minMosTemp":35,"pd.iconRechgTimeMode":0,"bmsMaster.cycles":152,"kit.protocolVersion":1,"pd.sysChgDsgState":2,"pd.iconInvParallelMode":0,"ems.chgCmd":1,"pd.qcUsb1Watts":0,"bmsMaster.temp":37,"pd.iconTransSwMode":0,"ems.lcdShowSoc":68,"pd.kit0":0,"pd.kit1":0,"pd.kit2":0,"mppt.swVer":50397726,"ems.chgRemainTime":41,"pd.usbqcUsedTime":324517,"mppt.inWatts":0,"bmsMaster.outputWatts":0,"pd.usbUsedTime":44208,"bmsMaster.minCellTemp":36,"bmsMaster.tagChgAmp":18000,"pd.iconSolarPanelState":0,"bmsMaster.sysLoaderVer":16843277,"inv.invType":8,"pd.iconSocUpsState":0,"pd.errCode":0,"pd.iconPackHeaterMode":0,"ems.maxCloseOilEbSoc":95,"pd.carWatts":0,"pd.iconAcFreqState":0,"pd.iconWirelessChgState":0,"pd.iconSolarPanelMode":0,"inv.sysVer":16843557}}`)

	var view widgetView
	var rec record

	err := json.Unmarshal(body, &rec)
	if err != nil {
		t.Fatal(err)
	}
	fillStationSections(&view, rec.Data)

	if !view.Charging {
		t.Errorf("Charging: got %t, want %t", view.Charging, true)
	}
	if view.Discharging {
		t.Errorf("Discharging: got %t, want %t", view.Discharging, false)
	}
	if !view.HasRemain {
		t.Errorf("HasRemain: got %t, want %t", view.HasRemain, true)
	}
	if !view.Balancing {
		t.Errorf("Balancing: got %t, want %t", view.Balancing, true)
	}
	if len(view.Cells) != 14 {
		t.Fatalf("len(view.Cells): got %d, want %d", len(view.Cells), 14)
	}
	if !view.Cells[5].Lowest {
		t.Errorf("Cells[5].Lowest: got %t, want %t", view.Cells[5].Lowest, true)
	}
	if view.RemainHours != 0 {
		t.Errorf("RemainHours: got %d, want %d", view.RemainHours, 0)
	}
	if view.RemainMinutes != 41 {
		t.Errorf("RemainMinutes: got %d, want %d", view.RemainMinutes, 41)
	}
	if view.Cells[5].Index != 6 {
		t.Errorf("Cells[5].Index: got %d, want %d", view.Cells[5].Index, 6)
	}
	if view.LowestCell != 6 {
		t.Errorf("LowestCell: got %d, want %d", view.LowestCell, 6)
	}
	if view.GridVolts != 209 {
		t.Errorf("GridVolts: got %d, want %d", view.GridVolts, 209)
	}
	if view.USBOutWatts != 0 {
		t.Errorf("USBOutWatts: got %d, want %d", view.USBOutWatts, 0)
	}
	if view.DC12OutWatts != 5 {
		t.Errorf("DC12OutWatts: got %d, want %d", view.DC12OutWatts, 5)
	}
	if view.PackVolts != 56.273 {
		t.Errorf("PackVolts: got %v, want %v", view.PackVolts, 56.273)
	}
	if view.PackAmps != 16.306 {
		t.Errorf("PackAmps: got %v, want %v", view.PackAmps, 16.306)
	}
}

func TestFillStationSectionsEmptyCells(t *testing.T) {
	var view widgetView

	fillStationSections(&view, widgetData{})
	if len(view.Cells) != 0 {
		t.Errorf("len(view.Cells): got %d, want %d", len(view.Cells), 0)
	}
	if view.LowestCell != 0 {
		t.Errorf("LowestCell: got %d, want %d", view.LowestCell, 0)
	}
}

func TestFillState(t *testing.T) {
	zone := time.FixedZone("test", 3*3600)
	now := time.Now().In(zone)

	fresh := now.Add(-10 * time.Second)
	stale := now.Add(-8 * time.Minute)
	boundary := now.Add(-7 * time.Minute)
	tests := []struct {
		name      string
		resp      response
		rec       record
		hasRecord bool
		want      widgetState
	}{
		{
			name:      "loading",
			resp:      response{Error: &responseError{Text: "…", Category: "loading"}},
			hasRecord: false,
			want:      widgetState{Loading: true, ErrCategory: "loading", ErrText: "…", Stale: true},
		},
		{
			name:      "API error without record",
			resp:      response{Error: &responseError{Text: "…", Category: "credentials"}},
			hasRecord: false,
			want:      widgetState{Loading: false, ErrCategory: "credentials", ErrText: "…", Stale: true},
		},
		{
			name:      "fresh record",
			resp:      response{},
			rec:       record{Online: true, Time: fresh},
			hasRecord: true,
			want:      widgetState{HasRecord: true, Updated: fresh.Local(), AgeSeconds: 10, Stale: false},
		},
		{
			name:      "stale record",
			resp:      response{},
			rec:       record{Online: true, Time: stale},
			hasRecord: true,
			want:      widgetState{HasRecord: true, Updated: stale.Local(), AgeSeconds: 480, Stale: true},
		},
		{
			name:      "boundary record",
			resp:      response{},
			rec:       record{Online: true, Time: boundary},
			hasRecord: true,
			want:      widgetState{HasRecord: true, Updated: boundary.Local(), AgeSeconds: 420, Stale: true},
		},
		{
			name:      "error over fresh record",
			resp:      response{Error: &responseError{Text: "…", Category: "connection"}},
			rec:       record{Online: true, Time: fresh},
			hasRecord: true,
			want:      widgetState{HasRecord: true, Updated: fresh.Local(), AgeSeconds: 10, Stale: true, ErrCategory: "connection", ErrText: "…"},
		},
		{
			name:      "offline",
			resp:      response{},
			rec:       record{Online: false, Time: fresh},
			hasRecord: true,
			want:      widgetState{HasRecord: true, Updated: fresh.Local(), AgeSeconds: 10, Offline: true, Stale: true},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var view widgetView
			fillState(&view, tc.resp, tc.rec, tc.hasRecord, now)

			if view.widgetState != tc.want {
				t.Fatalf("\ngot %+v, \nwant %+v", view.widgetState, tc.want)
			}
		})
	}
}

func TestHandlerWidget(t *testing.T) {
	tests := []struct {
		name            string
		data            []byte
		method          string
		wantStatus      int
		wantContentType string
		wantBody        string
		wantLog         string
	}{
		{
			name:            "record",
			data:            []byte(`{"ok":true,"record":{"time":"2026-12-06T20:44:44.834214444Z","online":true,"data":{"bmsMaster.actSoc":77}}}`),
			method:          "GET",
			wantStatus:      http.StatusOK,
			wantContentType: "text/html; charset=utf-8",
			wantBody:        "BMS 77%",
		},
		{
			name:            "loading",
			data:            BuildLoading(),
			method:          "GET",
			wantStatus:      http.StatusOK,
			wantContentType: "text/html; charset=utf-8",
			wantBody:        "loading",
		},
		{
			name:            "not an object",
			data:            []byte(`"AAA{BBB{VVVV}CCCC"`),
			method:          "GET",
			wantStatus:      http.StatusInternalServerError,
			wantContentType: "text/plain; charset=utf-8",
			wantBody:        "internal server error",
			wantLog:         "http: widget:",
		},
		{
			name:            "POST not allowed",
			data:            []byte(`{"ok":true,"record":{"time":"2026-12-06T20:44:44.834214444Z","online":true,"data":{"bmsMaster.actSoc":77}}}`),
			method:          "POST",
			wantStatus:      http.StatusMethodNotAllowed,
			wantContentType: "text/plain; charset=utf-8",
			wantBody:        http.StatusText(http.StatusMethodNotAllowed),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var httpResp atomic.Pointer[[]byte]

			httpResp.Store(&tc.data)
			var buf bytes.Buffer
			h := NewHandler(&httpResp, &buf)

			req := httptest.NewRequest(tc.method, "/widget", nil)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Errorf("status: got %d, want %d", rec.Code, tc.wantStatus)
			}
			ct := rec.Header().Get("Content-Type")
			if ct != tc.wantContentType {
				t.Errorf("Content-Type: got %q, want %q", ct, tc.wantContentType)
			}
			if !strings.Contains(rec.Body.String(), tc.wantBody) {
				t.Errorf("body: missing %q", tc.wantBody)
			}
			if tc.wantLog == "" {
				if buf.Len() != 0 {
					t.Errorf("errWriter = %q, want empty", buf.String())
				}
			} else {
				if !strings.Contains(buf.String(), tc.wantLog) {
					t.Errorf("errWriter: missing %q", tc.wantLog)
				}
			}
		})
	}
}
