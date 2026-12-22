package ecoflow

import (
	"encoding/json"
	"maps"
	"strings"
	"testing"
)

func TestTelemetryFloatValues(t *testing.T) {
	var telemetry Telemetry
	raw := `{"ems.lcdShowSoc":61,"bmsMaster.actSoc":57.0,"pd.wattsInSum":312,"pd.wattsOutSum":148,"pd.remainTime":580,"inv.inputWatts":296,"inv.outputWatts":137,"bmsMaster.temp":26,"pd.sysChgDsgState":1}`

	if err := json.Unmarshal([]byte(raw), &telemetry); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}

	if telemetry.BatteryPercent != 61 {
		t.Errorf("BatteryPercent: got %d, expected 61", telemetry.BatteryPercent)
	}
	if telemetry.BmsBatteryPercent != 57.0 {
		t.Errorf("BmsBatteryPercent: got %v, expected 57.0", telemetry.BmsBatteryPercent)
	}
	if telemetry.TotalInWatts != 312 {
		t.Errorf("TotalInWatts: got %d, expected 312", telemetry.TotalInWatts)
	}

}

func TestFlatten(t *testing.T) {
	tests := []struct {
		name          string
		input         map[string]any
		wantOutput    map[string]string
		wantErrString string
	}{
		{
			name:          "flat map",
			input:         map[string]any{"sn": "ABC", "moduleType": 3},
			wantOutput:    map[string]string{"sn": "ABC", "moduleType": "3"},
			wantErrString: "",
		},
		{
			name:          "AC cmdSet",
			input:         map[string]any{"id": 100000001, "moduleType": 3, "operateType": "TCP", "params": map[string]any{"cmdSet": 32, "enabled": 1, "id": 66}, "sn": "ABC123"},
			wantOutput:    map[string]string{"id": "100000001", "moduleType": "3", "operateType": "TCP", "params.cmdSet": "32", "params.enabled": "1", "params.id": "66", "sn": "ABC123"},
			wantErrString: "",
		},
		{
			name:          "two nested levels",
			input:         map[string]any{"a": map[string]any{"b": map[string]any{"c": 1}}},
			wantOutput:    map[string]string{"a.b.c": "1"},
			wantErrString: "",
		},
		{
			name:          "empty (w/o error)",
			input:         map[string]any{},
			wantOutput:    map[string]string{},
			wantErrString: "",
		},
		{
			name:          "empty nested",
			input:         map[string]any{"sn": "ABC", "params": map[string]any{}},
			wantOutput:    map[string]string{"sn": "ABC"},
			wantErrString: "",
		},
		{
			name:          "negative numbers",
			input:         map[string]any{"x": -5},
			wantOutput:    map[string]string{"x": "-5"},
			wantErrString: "",
		},
		{
			name:          "special symbols",
			input:         map[string]any{"s": "b&c=d"},
			wantOutput:    map[string]string{"s": "b&c=d"},
			wantErrString: "",
		},
		{
			name:          "bool",
			input:         map[string]any{"enabled": true},
			wantErrString: "enabled",
		},
		{
			name:          "float64",
			input:         map[string]any{"x": 1.5},
			wantErrString: `key "x"`,
		},
		{
			name:          "slice",
			input:         map[string]any{"quotas": []any{"a"}},
			wantErrString: `key "quotas"`,
		},
		{
			name:          "error in nested",
			input:         map[string]any{"params": map[string]any{"on": true}},
			wantErrString: `key "params.on"`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out, err := flatten(tc.input, "")
			if err == nil {
				if tc.wantErrString == "" {
					if !maps.Equal(tc.wantOutput, out) {
						t.Fatalf("got = %v, want %v", out, tc.wantOutput)
					}
				} else {
					t.Fatalf("want err substr %q", tc.wantErrString)
				}
			} else {
				if tc.wantErrString == "" {
					t.Fatalf("unexpected err %v", err)
				} else if !strings.Contains(err.Error(), tc.wantErrString) {
					t.Fatalf("err = %v, want substr %q", err, tc.wantErrString)
				}
			}
		})
	}
}
