// Package output writes snapshots to the console and, on Windows,
// to the registry for Rainmeter and HWiNFO.
package output

import "time"

// Snapshot is the state written on each poll; Has* flags say which fields are valid.
type Snapshot struct {
	HasTelemetry      bool
	BatteryPercent    int
	BmsBatteryPercent int
	TotalInWatts      int
	TotalOutWatts     int
	RemainMinutes     int
	ACInWatts         int
	ACOutWatts        int
	BatteryTemp       int
	ChargeState       int

	HasDevice bool
	Online    bool

	LastUpdate time.Time
	Heartbeat  time.Time

	HasError      bool
	ErrorCategory string
	ErrorText     string
}
