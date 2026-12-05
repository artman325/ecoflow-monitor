package main

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	"github.com/artman325/ecoflow-monitor/internal/ecoflow"
)

func TestCalculatePause(t *testing.T) {

	type inputStruct struct {
		interval time.Duration
		failures int
	}

	tests := []struct {
		name       string
		input      inputStruct
		wantOutput time.Duration
	}{
		{
			name:       "Interval:60s, failures:0",
			input:      inputStruct{60 * time.Second, 0},
			wantOutput: 60 * time.Second,
		},
		{
			name:       "Interval:60s, failures:1",
			input:      inputStruct{60 * time.Second, 1},
			wantOutput: 1 * time.Minute,
		},
		{
			name:       "Interval:60s, failures:2",
			input:      inputStruct{60 * time.Second, 2},
			wantOutput: 2 * time.Minute,
		},
		{
			name:       "Interval:60s, failures:3",
			input:      inputStruct{60 * time.Second, 3},
			wantOutput: 3 * time.Minute,
		},
		{
			name:       "Interval:60s, failures:4",
			input:      inputStruct{60 * time.Second, 4},
			wantOutput: 5 * time.Minute,
		},
		{
			name:       "Interval:60s, failures:10",
			input:      inputStruct{60 * time.Second, 10},
			wantOutput: 5 * time.Minute,
		},
		{
			name:       "Interval:600s, failures:0",
			input:      inputStruct{600 * time.Second, 0},
			wantOutput: 10 * time.Minute,
		},
		{
			name:       "Interval:600s, failures:1",
			input:      inputStruct{600 * time.Second, 1},
			wantOutput: 10 * time.Minute,
		},
		{
			name:       "Interval:600s, failures:2",
			input:      inputStruct{600 * time.Second, 2},
			wantOutput: 10 * time.Minute,
		},
		{
			name:       "Interval:600s, failures:3",
			input:      inputStruct{600 * time.Second, 3},
			wantOutput: 10 * time.Minute,
		},
		{
			name:       "Interval:600s, failures:4",
			input:      inputStruct{600 * time.Second, 4},
			wantOutput: 10 * time.Minute,
		},
		{
			name:       "Interval:600s, failures:10",
			input:      inputStruct{600 * time.Second, 10},
			wantOutput: 10 * time.Minute,
		},
	}

	for _, tc := range tests {

		t.Run(tc.name, func(t *testing.T) {

			d := calculatePause(tc.input.interval, tc.input.failures)

			if d != tc.wantOutput {
				t.Fatalf("got = %v, expected %v", d, tc.wantOutput)
			}

		})
	}

}

func TestNeedTelemetry(t *testing.T) {

	tests := []struct {
		name       string
		base       refreshState
		input      bool
		wantOutput bool
	}{
		{
			name:       "program just started. no telemetry yet. station offline",
			base:       refreshState{},
			input:      false,
			wantOutput: true,
		},
		{
			name:       "program just started. no telemetry yet. station online",
			base:       refreshState{},
			input:      true,
			wantOutput: true,
		},
		{
			name:       "telemetry present. station online",
			base:       refreshState{lastTelemetry: &ecoflow.Telemetry{}},
			input:      true,
			wantOutput: true,
		},
		{
			name:       "telemetry present. station offline",
			base:       refreshState{lastTelemetry: &ecoflow.Telemetry{}},
			input:      false,
			wantOutput: false,
		},
	}

	for _, tc := range tests {

		t.Run(tc.name, func(t *testing.T) {

			got := tc.base.needTelemetry(tc.input)

			if got != tc.wantOutput {
				t.Fatalf("got = %v, expected %v", got, tc.wantOutput)
			}

		})
	}
}

func TestStateUpdateFailures(t *testing.T) {
	lastUpdate := time.Now().Add(time.Duration(-10) * time.Minute)
	now := time.Now()
	st := refreshState{
		lastTelemetry: &ecoflow.Telemetry{TotalInWatts: 111},
		lastUpdate:    lastUpdate,
		failures:      0,
	}
	res := refreshResult{
		device:    nil,
		telemetry: &ecoflow.Telemetry{TotalInWatts: 222},
		err:       ecoflow.ErrDeviceNotFound,
	}

	st.update(&res, now)

	expectedFailures := 1
	gotFailures := st.failures

	if gotFailures != expectedFailures {
		t.Fatalf("got = %v, expected %v", gotFailures, expectedFailures)
	}

	expectedWattsInSum := 111
	gotWattsInSum := st.lastTelemetry.TotalInWatts
	if gotWattsInSum != expectedWattsInSum {
		t.Fatalf("got = %v, expected %v", gotWattsInSum, expectedWattsInSum)
	}

	expectedLastUpdate := lastUpdate
	gotLastUpdate := st.lastUpdate
	if !gotLastUpdate.Equal(expectedLastUpdate) {
		t.Fatalf("got = %v, expected %v", gotLastUpdate, expectedLastUpdate)
	}

}

func TestStateUpdateFailuresReset(t *testing.T) {

	st := refreshState{
		failures: 5,
	}
	res := refreshResult{
		device: &ecoflow.DeviceInfo{},
		err:    nil,
	}

	st.update(&res, time.Now())

	expectedFailures := 0
	gotFailures := st.failures

	if gotFailures != expectedFailures {
		t.Fatalf("got = %v, expected %v", gotFailures, expectedFailures)
	}

}

func TestStateUpdateTelemetryWhenOnline(t *testing.T) {
	lastUpdate := time.Now().Add(time.Duration(-10) * time.Minute)
	now := time.Now()

	st := refreshState{
		lastTelemetry: &ecoflow.Telemetry{TotalInWatts: 111},
		lastUpdate:    lastUpdate,
		failures:      0,
	}
	res := refreshResult{
		device:    &ecoflow.DeviceInfo{Online: 1},
		telemetry: &ecoflow.Telemetry{TotalInWatts: 222},
		err:       nil,
	}

	st.update(&res, now)

	expected := 222
	got := st.lastTelemetry.TotalInWatts

	if got != expected {
		t.Fatalf("got = %v, expected %v", got, expected)
	}

	expectedLastUpdate := now
	gotLastUpdate := st.lastUpdate
	if !gotLastUpdate.Equal(expectedLastUpdate) {
		t.Fatalf("got = %v, expected %v", gotLastUpdate, expectedLastUpdate)
	}

}

func TestStateUpdateTelemetryWhenOffline(t *testing.T) {
	lastUpdate := time.Now().Add(time.Duration(-10) * time.Minute)
	now := time.Now()

	st := refreshState{
		lastTelemetry: &ecoflow.Telemetry{TotalInWatts: 111},
		lastUpdate:    lastUpdate,
		failures:      0,
	}
	res := refreshResult{
		device:    &ecoflow.DeviceInfo{Online: 0},
		telemetry: &ecoflow.Telemetry{TotalInWatts: 222},
		err:       nil,
	}

	st.update(&res, now)

	expectedFailures := 0
	gotFailures := st.failures

	if gotFailures != expectedFailures {
		t.Fatalf("got = %v, expected %v", gotFailures, expectedFailures)
	}

	expectedWattsInSum := 222
	gotWattsInSum := st.lastTelemetry.TotalInWatts
	if gotWattsInSum != expectedWattsInSum {
		t.Fatalf("got = %v, expected %v", gotWattsInSum, expectedWattsInSum)
	}

	expectedLastUpdate := lastUpdate
	gotLastUpdate := st.lastUpdate
	if !gotLastUpdate.Equal(expectedLastUpdate) {
		t.Fatalf("got = %v, expected %v", gotLastUpdate, expectedLastUpdate)
	}

}

func TestStateUpdateKeepsTelemetryWhenOffline(t *testing.T) {
	lastUpdate := time.Now().Add(time.Duration(-10) * time.Minute)
	now := time.Now()

	st := refreshState{
		lastTelemetry: &ecoflow.Telemetry{TotalInWatts: 111},
		lastUpdate:    lastUpdate,
		failures:      0,
	}
	res := refreshResult{
		device:    &ecoflow.DeviceInfo{Online: 0},
		telemetry: nil,
		err:       nil,
	}

	st.update(&res, now)

	expectedFailures := 0
	gotFailures := st.failures

	if gotFailures != expectedFailures {
		t.Fatalf("got = %v, expected %v", gotFailures, expectedFailures)
	}

	expectedWattsInSum := 111
	gotWattsInSum := st.lastTelemetry.TotalInWatts
	if gotWattsInSum != expectedWattsInSum {
		t.Fatalf("got = %v, expected %v", gotWattsInSum, expectedWattsInSum)
	}

	expectedLastUpdate := lastUpdate
	gotLastUpdate := st.lastUpdate
	if !gotLastUpdate.Equal(expectedLastUpdate) {
		t.Fatalf("got = %v, expected %v", gotLastUpdate, expectedLastUpdate)
	}
}

func TestEncodeRawRecord(t *testing.T) {
	r := rawRecord{Time: time.Now(), Online: true, Data: json.RawMessage(`{"ems.lcdShowSoc":63}`)}

	encoded, err := encodeRawRecord(r.Time, r.Online, r.Data)
	if err != nil {
		t.Fatalf("encode error %v", err)
	}

	var data map[string]any
	err = json.Unmarshal(encoded, &data)
	if err != nil {
		t.Fatalf("json unmarshal error %v", err)
	}

	if _, ok := data["time"]; !ok {
		t.Fatalf("key \"time\" not found")
	}
	if _, ok := data["online"]; !ok {
		t.Fatalf("key \"online\" not found")
	}
	if _, ok := data["data"]; !ok {
		t.Fatalf("key \"data\" not found")
	}

	rawMap, ok := data["data"].(map[string]any)
	if !ok {
		t.Fatalf("data is not an object: %T", data["data"])
	}

	if _, ok := rawMap["ems.lcdShowSoc"]; !ok {
		t.Fatalf("test key data[\"ems.lcdShowSoc\"] not found")
	}

	if rawMap["ems.lcdShowSoc"] != 63.0 {
		t.Fatalf("ems.lcdShowSoc = %v; expected: %v", rawMap["ems.lcdShowSoc"], 63.0)
	}

	if bytes.Contains(encoded, []byte("\n")) {
		t.Fatalf("encoded record contains a newline")
	}
}

func TestBuildSnapshotFromJSON(t *testing.T) {
	var telemetry ecoflow.Telemetry
	raw := `{
	"ems.lcdShowSoc":61,
	"bmsMaster.actSoc":57.0,
	"pd.wattsInSum":312,
	"pd.wattsOutSum":148,
	"pd.remainTime":580,
	"inv.inputWatts":296,
	"inv.outputWatts":137,
	"bmsMaster.temp":26,
	"pd.sysChgDsgState":1
	}`

	if err := json.Unmarshal([]byte(raw), &telemetry); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}

	now := time.Now()
	lastUpdate := now.Add(time.Duration(-10) * time.Minute)

	st := refreshState{
		lastTelemetry: &telemetry,
		lastUpdate:    lastUpdate,
	}
	res := refreshResult{
		device:    &ecoflow.DeviceInfo{Online: 1},
		telemetry: &telemetry,
	}

	snap := buildSnapshot(st, res, now)

	if snap.BatteryPercent != 61 {
		t.Errorf("BatteryPercent: got %d, expected 61", snap.BatteryPercent)
	}
	if snap.BmsBatteryPercent != 57 {
		t.Errorf("BmsBatteryPercent: got %d, expected 57", snap.BmsBatteryPercent)
	}
	if snap.TotalInWatts != 312 {
		t.Errorf("TotalInWatts: got %d, expected 312", snap.TotalInWatts)
	}
	if snap.TotalOutWatts != 148 {
		t.Errorf("TotalOutWatts: got %d, expected 148", snap.TotalOutWatts)
	}
	if snap.RemainMinutes != 580 {
		t.Errorf("RemainMinutes: got %d, expected 580", snap.RemainMinutes)
	}
	if snap.ACInWatts != 296 {
		t.Errorf("ACInWatts: got %d, expected 296", snap.ACInWatts)
	}
	if snap.ACOutWatts != 137 {
		t.Errorf("ACOutWatts: got %d, expected 137", snap.ACOutWatts)
	}
	if snap.BatteryTemp != 26 {
		t.Errorf("BatteryTemp: got %d, expected 26", snap.BatteryTemp)
	}
	if snap.ChargeState != 1 {
		t.Errorf("ChargeState: got %d, expected 1", snap.ChargeState)
	}
}
