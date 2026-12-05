package output

import (
	"strconv"
	"time"
)

// Registry value names, equal to the Snapshot field names.
// Rainmeter skins read them, so renaming a field breaks the skins;
// TestSnapshotFields catches it.
const (
	valHasTelemetry      = "HasTelemetry"
	valBatteryPercent    = "BatteryPercent"
	valBmsBatteryPercent = "BmsBatteryPercent"
	valTotalInWatts      = "TotalInWatts"
	valTotalOutWatts     = "TotalOutWatts"
	valRemainMinutes     = "RemainMinutes"
	valACInWatts         = "ACInWatts"
	valACOutWatts        = "ACOutWatts"
	valBatteryTemp       = "BatteryTemp"
	valChargeState       = "ChargeState"

	valHasDevice = "HasDevice"
	valOnline    = "Online"

	valLastUpdate = "LastUpdate"
	valHeartbeat  = "Heartbeat"

	valHasError      = "HasError"
	valErrorCategory = "ErrorCategory"
	valErrorText     = "ErrorText"
)

// windowsToUnixEpochDiff is the number of seconds between 1601-01-01 and 1970-01-01.
const windowsToUnixEpochDiff = 11644473600

func boolToStr(b bool) string {
	if b {
		return "1"
	}
	return "0"
}

// toLocalSecondsSince1601 returns t as local seconds since 1601-01-01,
// the format Rainmeter's Time measure expects.
// It does not handle the zero time; check t.IsZero() before calling.
func toLocalSecondsSince1601(t time.Time) string {
	_, offset := t.Zone()
	seconds := t.Unix() + int64(offset) + windowsToUnixEpochDiff
	return strconv.FormatInt(seconds, 10)
}

// snapshotValues returns the registry values that need to be written
// for this snapshot, as name -> data. Groups without new data are skipped,
// so the registry keeps the last known values. HasError, ErrorCategory and
// ErrorText are always returned, so a fixed error gets cleared.
func snapshotValues(snap *Snapshot) map[string]string {
	values := make(map[string]string)

	if !snap.Heartbeat.IsZero() {
		values[valHeartbeat] = toLocalSecondsSince1601(snap.Heartbeat)
	}

	if snap.HasDevice {
		values[valOnline] = boolToStr(snap.Online)
		values[valHasDevice] = boolToStr(snap.HasDevice)
	}

	if snap.HasTelemetry {
		values[valBatteryPercent] = strconv.Itoa(snap.BatteryPercent)
		values[valBmsBatteryPercent] = strconv.Itoa(snap.BmsBatteryPercent)
		values[valTotalInWatts] = strconv.Itoa(snap.TotalInWatts)
		values[valTotalOutWatts] = strconv.Itoa(snap.TotalOutWatts)
		values[valRemainMinutes] = strconv.Itoa(snap.RemainMinutes)
		values[valBatteryTemp] = strconv.Itoa(snap.BatteryTemp)
		values[valACInWatts] = strconv.Itoa(snap.ACInWatts)
		values[valACOutWatts] = strconv.Itoa(snap.ACOutWatts)
		values[valChargeState] = strconv.Itoa(snap.ChargeState)
		values[valHasTelemetry] = boolToStr(snap.HasTelemetry)
		if !snap.LastUpdate.IsZero() {
			values[valLastUpdate] = toLocalSecondsSince1601(snap.LastUpdate)
		}
	}

	values[valHasError] = boolToStr(snap.HasError)
	values[valErrorText] = snap.ErrorText
	values[valErrorCategory] = snap.ErrorCategory

	return values
}

// resetValues returns the values written on startup: zeros, and empty error fields.
func resetValues() map[string]string {
	return map[string]string{
		valHeartbeat:         "0",
		valOnline:            "0",
		valHasDevice:         "0",
		valBatteryPercent:    "0",
		valBmsBatteryPercent: "0",
		valTotalInWatts:      "0",
		valTotalOutWatts:     "0",
		valRemainMinutes:     "0",
		valBatteryTemp:       "0",
		valACInWatts:         "0",
		valACOutWatts:        "0",
		valChargeState:       "0",
		valHasTelemetry:      "0",
		valLastUpdate:        "0",
		valHasError:          "0",
		valErrorText:         "",
		valErrorCategory:     "",
	}
}
