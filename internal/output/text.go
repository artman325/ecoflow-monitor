package output

import (
	"fmt"
	"io"
	"time"
)

// WriteText writes the snapshot to w as a single line, for example:
// 2026-12-03 15:14:18 online   94% (95%) in  184W out  184W remain 5999m 28°C updated 15:14:18
func (snap *Snapshot) WriteText(w io.Writer) error {
	var heartbeatStr string
	var onlineStr string
	var batteryPercentStr string
	var bmsBatteryPercentStr string
	var totalInWattsStr string
	var totalOutWattsStr string
	var remainMinutesStr string
	var batteryTempStr string
	var lastUpdateStr string
	// ACInWatts, ACOutWatts and ChargeState are intentionally not shown in the console.

	if snap.Heartbeat.IsZero() {
		heartbeatStr = "--:--:--"
	} else {
		heartbeatStr = snap.Heartbeat.Format(time.DateTime)
	}

	if snap.HasDevice {
		if snap.Online {
			onlineStr = "online"
		} else {
			onlineStr = "offline"
		}
	} else {
		onlineStr = "-"
	}

	if snap.HasTelemetry {
		batteryPercentStr = fmt.Sprintf("%d%%", snap.BatteryPercent)
		bmsBatteryPercentStr = fmt.Sprintf("%d%%", snap.BmsBatteryPercent)
		totalInWattsStr = fmt.Sprintf("%dW", snap.TotalInWatts)
		totalOutWattsStr = fmt.Sprintf("%dW", snap.TotalOutWatts)
		remainMinutesStr = fmt.Sprintf("%dm", snap.RemainMinutes)
		batteryTempStr = fmt.Sprintf("%d°C", snap.BatteryTemp)
		if snap.LastUpdate.IsZero() {
			lastUpdateStr = "--:--:--"
		} else {
			lastUpdateStr = snap.LastUpdate.Format(time.TimeOnly)
		}
	} else {
		batteryPercentStr = "-"
		bmsBatteryPercentStr = "-"
		totalInWattsStr = "-"
		totalOutWattsStr = "-"
		remainMinutesStr = "-"
		batteryTempStr = "-"
		lastUpdateStr = "--:--:--"
	}

	pattern := "%19s %-8s %3s (%3s) in %5s out %5s remain %5s %4s updated %8s\n"
	args := []any{
		heartbeatStr,
		onlineStr,
		batteryPercentStr,
		bmsBatteryPercentStr,
		totalInWattsStr,
		totalOutWattsStr,
		remainMinutesStr,
		batteryTempStr,
		lastUpdateStr,
	}

	_, err := fmt.Fprintf(w, pattern, args...)

	return err
}
