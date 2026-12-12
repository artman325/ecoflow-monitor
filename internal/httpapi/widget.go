package httpapi

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"time"
)

//go:embed templates/widget.html.tmpl
var widgetFS embed.FS
var widgetTmpl = template.Must(template.ParseFS(widgetFS, "templates/widget.html.tmpl"))

const (
	noRemainEstimate = 5999 // 99h 59m
	staleThreshold   = 7 * time.Minute
)

type record struct {
	Time   time.Time  `json:"time"`   // record time
	Online bool       `json:"online"` //
	Data   widgetData `json:"data"`   //
}

type widgetView struct {
	widgetState
	widgetMain
	widgetBattery
	widgetCells
	widgetTemperature
	widgetPower
}

type widgetState struct {
	Loading     bool      // no poll has finished yet (error category "loading"); the page shows only "loading"
	HasRecord   bool      // a record exists; false while loading or after an error before the first success
	ErrCategory string    // error category, "" when there is no error
	ErrText     string    // error text, "" when there is no error
	Offline     bool      // the record says the station is offline
	Updated     time.Time // record time
	AgeSeconds  int       // seconds since Updated, at the moment of the request
	Stale       bool      // AgeSeconds at or over the threshold, or an error, or offline: grey out the page
}

type widgetData struct {
	BmsMasterActSoc       float64 `json:"bmsMaster.actSoc"`       // sent as 79.0
	BmsMasterAmp          int     `json:"bmsMaster.amp"`          // mA, negative = discharging
	BmsMasterBalanceState int     `json:"bmsMaster.balanceState"` //
	BmsMasterCellVol      []int   `json:"bmsMaster.cellVol"`      // mV, 14 values
	BmsMasterCycles       int     `json:"bmsMaster.cycles"`       //
	BmsMasterDesignCap    int     `json:"bmsMaster.designCap"`    // mAh
	BmsMasterFullCap      int     `json:"bmsMaster.fullCap"`      // mAh
	BmsMasterMaxVolDiff   int     `json:"bmsMaster.maxVolDiff"`   // mV
	BmsMasterSoh          int     `json:"bmsMaster.soh"`          //
	BmsMasterTemp         int     `json:"bmsMaster.temp"`         //
	BmsMasterRemainCap    int     `json:"bmsMaster.remainCap"`    // mAh
	BmsMasterVol          int     `json:"bmsMaster.vol"`          // mV
	EmsMaxChargeSoc       int     `json:"ems.maxChargeSoc"`       //
	EmsMinDsgSoc          int     `json:"ems.minDsgSoc"`          //
	EmsLcdShowSoc         int     `json:"ems.lcdShowSoc"`         //
	InvAcInVol            int     `json:"inv.acInVol"`            // mV
	InvCfgSlowChgWatts    int     `json:"inv.cfgSlowChgWatts"`    //
	InvDcInTemp           int     `json:"inv.dcInTemp"`           //
	InvInputWatts         int     `json:"inv.inputWatts"`         //
	InvOutputWatts        int     `json:"inv.outputWatts"`        //
	InvOutTemp            int     `json:"inv.outTemp"`            //
	MpptCarOutWatts       int     `json:"mppt.carOutWatts"`       // tenths of a watt (inferred: carOutVol × carOutAmp)
	MpptInWatts           int     `json:"mppt.inWatts"`           //
	MpptMpptTemp          int     `json:"mppt.mpptTemp"`          //
	PdSysChgDsgState      int     `json:"pd.sysChgDsgState"`      // 2 = charging
	PdRemainTime          int     `json:"pd.remainTime"`          // minutes; 5999 = nothing to estimate
	PdQcUsb1Watts         int     `json:"pd.qcUsb1Watts"`         //
	PdQcUsb2Watts         int     `json:"pd.qcUsb2Watts"`         //
	PdUsb1Watts           int     `json:"pd.usb1Watts"`           //
	PdUsb2Watts           int     `json:"pd.usb2Watts"`           //
	PdTypec1Watts         int     `json:"pd.typec1Watts"`         //
	PdTypec2Watts         int     `json:"pd.typec2Watts"`         //
	PdWattsInSum          int     `json:"pd.wattsInSum"`          //
	PdWattsOutSum         int     `json:"pd.wattsOutSum"`         //
}

type widgetMain struct {
	ScreenPercent int  // ems.lcdShowSoc
	BMSPercent    int  // bmsMaster.actSoc, fraction dropped
	InWatts       int  // pd.wattsInSum
	OutWatts      int  // pd.wattsOutSum
	Charging      bool // pd.sysChgDsgState == 2
	Discharging   bool // not charging and out > in
	HasRemain     bool // pd.remainTime != 5999
	RemainHours   int  // pd.remainTime split into h and m
	RemainMinutes int  // pd.remainTime split into h and m
	BatteryTemp   int  // bmsMaster.temp
	Balancing     bool // bmsMaster.balanceState != 0
}

type widgetBattery struct {
	PackVolts    float64 // bmsMaster.vol / 1000
	PackAmps     float64 // bmsMaster.amp / 1000 (negative = discharging)
	SOH          int     // bmsMaster.soh
	Cycles       int     // bmsMaster.cycles
	RemainCapMAh int     // bmsMaster.remainCap
	FullCapMAh   int     // bmsMaster.fullCap
	DesignCapMAh int     // bmsMaster.designCap
}

type widgetCell struct {
	Index      int  // 1-based position (the template starts the second row at 8)
	MilliVolts int  // the value
	Lowest     bool // true for the lowest cell
}

type widgetCells struct {
	Cells      []widgetCell
	LowestCell int // 1-based index of the lowest cell
	CellDiffMV int // bmsMaster.maxVolDiff
}

type widgetTemperature struct {
	InverterTemp int // inv.outTemp
	DCInTemp     int // inv.dcInTemp
	MPPTTemp     int // mppt.mpptTemp
}

type widgetPower struct {
	GridVolts           int // inv.acInVol / 1000, rounded
	GridWatts           int // inv.inputWatts
	SolarWatts          int // mppt.inWatts
	ACOutWatts          int // inv.outputWatts
	USBOutWatts         int // sum of pd.usb1Watts, pd.usb2Watts, pd.qcUsb1Watts, pd.qcUsb2Watts, pd.typec1Watts, pd.typec2Watts
	DC12OutWatts        int // mppt.carOutWatts / 10, rounded (tenths of a watt)
	MaxChargePercent    int // ems.maxChargeSoc
	MinDischargePercent int // ems.minDsgSoc
	ACChargeWatts       int // inv.cfgSlowChgWatts
}

func buildHTMLWidget(now time.Time, body []byte) ([]byte, error) {
	view, err := buildWidgetView(now, body)
	if err != nil {
		return nil, fmt.Errorf("build widget view: %w", err)
	}

	var buf bytes.Buffer
	if err := widgetTmpl.Execute(&buf, view); err != nil {
		return nil, fmt.Errorf("template execute: %w", err)
	}

	return buf.Bytes(), nil
}

func buildWidgetView(now time.Time, body []byte) (widgetView, error) {
	var view widgetView

	var resp response
	if err := json.Unmarshal(body, &resp); err != nil {
		return view, fmt.Errorf("decode response: %w", err)
	}

	var rec record
	hasRecord := len(resp.Record) > 0
	if hasRecord {
		if err := json.Unmarshal(resp.Record, &rec); err != nil {
			return view, fmt.Errorf("decode record: %w", err)
		}
		fillStationSections(&view, rec.Data)
	}

	fillState(&view, resp, rec, hasRecord, now)

	return view, nil
}

func fillStationSections(view *widgetView, recData widgetData) {
	// common
	view.ScreenPercent = recData.EmsLcdShowSoc
	view.BMSPercent = int(recData.BmsMasterActSoc)
	view.InWatts = recData.PdWattsInSum
	view.OutWatts = recData.PdWattsOutSum
	view.Charging = recData.PdSysChgDsgState == 2
	view.Discharging = !view.Charging && view.InWatts < view.OutWatts
	view.HasRemain = recData.PdRemainTime != noRemainEstimate
	view.RemainHours = recData.PdRemainTime / 60
	view.RemainMinutes = recData.PdRemainTime % 60
	view.BatteryTemp = recData.BmsMasterTemp
	view.Balancing = recData.BmsMasterBalanceState != 0
	// battery
	view.PackVolts = float64(recData.BmsMasterVol) / 1000
	view.PackAmps = float64(recData.BmsMasterAmp) / 1000
	view.SOH = recData.BmsMasterSoh
	view.Cycles = recData.BmsMasterCycles
	view.RemainCapMAh = recData.BmsMasterRemainCap
	view.FullCapMAh = recData.BmsMasterFullCap
	view.DesignCapMAh = recData.BmsMasterDesignCap
	// Cells
	var lowestCellIndex int
	view.Cells = make([]widgetCell, len(recData.BmsMasterCellVol))
	for i, v := range recData.BmsMasterCellVol {
		view.Cells[i].Index = i + 1
		view.Cells[i].MilliVolts = v
		if v < recData.BmsMasterCellVol[lowestCellIndex] {
			lowestCellIndex = i
		}
	}
	if len(recData.BmsMasterCellVol) > 0 {
		view.Cells[lowestCellIndex].Lowest = true
		view.LowestCell = lowestCellIndex + 1
	}
	view.CellDiffMV = recData.BmsMasterMaxVolDiff
	// temperature
	view.InverterTemp = recData.InvOutTemp
	view.DCInTemp = recData.InvDcInTemp
	view.MPPTTemp = recData.MpptMpptTemp
	// power
	view.GridVolts = (recData.InvAcInVol + 500) / 1000
	view.GridWatts = recData.InvInputWatts
	view.SolarWatts = recData.MpptInWatts
	view.ACOutWatts = recData.InvOutputWatts
	view.USBOutWatts = recData.PdQcUsb1Watts + recData.PdQcUsb2Watts + recData.PdTypec1Watts +
		recData.PdTypec2Watts + recData.PdUsb1Watts + recData.PdUsb2Watts
	view.DC12OutWatts = (recData.MpptCarOutWatts + 5) / 10
	view.MaxChargePercent = recData.EmsMaxChargeSoc
	view.MinDischargePercent = recData.EmsMinDsgSoc
	view.ACChargeWatts = recData.InvCfgSlowChgWatts
}

func fillState(view *widgetView, resp response, rec record, hasRecord bool, now time.Time) {
	view.HasRecord = hasRecord
	if resp.Error != nil {
		view.ErrCategory = resp.Error.Category
		view.ErrText = resp.Error.Text
		view.Loading = resp.Error.Category == categoryLoading
	}
	view.Offline = hasRecord && !rec.Online
	if hasRecord {
		view.Updated = rec.Time.Local()
		view.AgeSeconds = int(now.Sub(rec.Time).Seconds())
	}
	view.Stale = rec.Time.IsZero() || now.Sub(rec.Time) >= staleThreshold || resp.Error != nil || view.Offline
}
