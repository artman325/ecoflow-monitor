package ecoflow

import (
	"encoding/json"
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
