package output

import "time"

// Snapshot is the state written on each poll; Has* flags say which fields are valid.
type Snapshot struct {
	HasTelemetry   bool
	BatteryPercent int
	TotalInWatts   int
	TotalOutWatts  int
	RemainMinutes  int
	ACInWatts      int
	ACOutWatts     int
	BatteryTemp    int
	ChargeState    int

	HasDevice bool
	Online    bool

	LastUpdate    time.Time
	Heartbeat     time.Time
	ErrorCategory string
	ErrorText     string
}
