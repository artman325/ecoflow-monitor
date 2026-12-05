package output

import (
	"maps"
	"reflect"
	"testing"
	"time"
)

func TestSecondsSince1601(t *testing.T) {
	epoch := time.Unix(0, 0).UTC() // 1970-01-01 00:00 UTC
	loc1 := time.FixedZone("UTC+2", 2*60*60)
	loc2 := time.FixedZone("UTC-2", -2*60*60)

	tests := []struct {
		name     string
		input    time.Time
		expected string
	}{
		{
			name:     "UTC",
			input:    epoch,
			expected: "11644473600",
		},
		{
			name:     "UTC+2",
			input:    epoch.In(loc1),
			expected: "11644480800",
		},
		{
			name:     "UTC-2",
			input:    epoch.In(loc2),
			expected: "11644466400",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := toLocalSecondsSince1601(tc.input)
			if tc.expected != got {
				t.Errorf("got %q, expected %q", got, tc.expected)
			}
		})
	}
}

func TestRegistryValues(t *testing.T) {
	epoch := time.Unix(0, 0).UTC() // 1970-01-01 00:00 UTC
	loc1 := time.FixedZone("UTC+2", 2*60*60)
	tests := []struct {
		name     string
		input    Snapshot
		expected map[string]string
	}{
		{
			name:     "empty",
			input:    Snapshot{},
			expected: map[string]string{"ErrorCategory": "", "ErrorText": "", "HasError": "0"},
		},
		{
			name:     "device only - offline",
			input:    Snapshot{HasDevice: true, Online: false},
			expected: map[string]string{"HasDevice": "1", "Online": "0", "ErrorCategory": "", "ErrorText": "", "HasError": "0"},
		},
		{
			name:     "device only - online",
			input:    Snapshot{HasDevice: true, Online: true},
			expected: map[string]string{"HasDevice": "1", "Online": "1", "ErrorCategory": "", "ErrorText": "", "HasError": "0"},
		},
		{
			name: "telemetry with zero lastUpdate",
			input: Snapshot{
				HasTelemetry:      true,
				ACInWatts:         11,
				ACOutWatts:        12,
				BatteryPercent:    13,
				BmsBatteryPercent: 23,
				BatteryTemp:       14,
				ChargeState:       1,
				RemainMinutes:     15,
				TotalInWatts:      16,
				TotalOutWatts:     17,
				HasDevice:         true,
				Online:            true,
			},
			expected: map[string]string{
				"ACInWatts":         "11",
				"ACOutWatts":        "12",
				"BatteryPercent":    "13",
				"BmsBatteryPercent": "23",
				"BatteryTemp":       "14",
				"ChargeState":       "1",
				"RemainMinutes":     "15",
				"TotalInWatts":      "16",
				"TotalOutWatts":     "17",
				"HasDevice":         "1", "Online": "1", "HasTelemetry": "1",
				"ErrorCategory": "", "ErrorText": "", "HasError": "0"},
		},
		{
			name: "full telemetry",
			input: Snapshot{
				HasTelemetry:      true,
				ACInWatts:         11,
				ACOutWatts:        12,
				BatteryPercent:    13,
				BmsBatteryPercent: 23,
				BatteryTemp:       14,
				ChargeState:       1,
				RemainMinutes:     15,
				TotalInWatts:      16,
				TotalOutWatts:     17,
				HasDevice:         true,
				Online:            true,
				LastUpdate:        epoch,
				Heartbeat:         epoch.In(loc1),
			},
			expected: map[string]string{
				"ACInWatts":         "11",
				"ACOutWatts":        "12",
				"BatteryPercent":    "13",
				"BmsBatteryPercent": "23",
				"BatteryTemp":       "14",
				"ChargeState":       "1",
				"RemainMinutes":     "15",
				"TotalInWatts":      "16",
				"TotalOutWatts":     "17",
				"HasDevice":         "1", "Online": "1", "HasTelemetry": "1",
				"LastUpdate":    "11644473600",
				"Heartbeat":     "11644480800",
				"ErrorCategory": "", "ErrorText": "", "HasError": "0"},
		},
		{
			name:     "telemetry failed",
			input:    Snapshot{HasDevice: true, Online: true, ErrorCategory: "connection", ErrorText: "device telemetry: decode response: bla bla bla", HasError: true},
			expected: map[string]string{"HasDevice": "1", "Online": "1", "ErrorCategory": "connection", "ErrorText": "device telemetry: decode response: bla bla bla", "HasError": "1"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := snapshotValues(&tc.input)
			if !maps.Equal(tc.expected, got) {
				t.Errorf("got %q, expected %q", got, tc.expected)
			}
		})
	}
}

func TestSnapshotFields(t *testing.T) {
	resetVals := resetValues()
	snapshotType := reflect.TypeFor[Snapshot]()
	if len(resetVals) != snapshotType.NumField() {
		t.Errorf("map length (%d) does not match struct field count (%d)", len(resetVals), snapshotType.NumField())
	}
	for f := range snapshotType.Fields() {
		val, ok := resetVals[f.Name]
		if ok {
			expected := "0"
			if f.Name == "ErrorText" || f.Name == "ErrorCategory" {
				expected = ""
			}

			if val != expected {
				t.Errorf("%q: reset value %q, want %q", f.Name, val, expected)
			}
		} else {
			t.Errorf("%q has no value in resetValues()", f.Name)

		}
	}
}
