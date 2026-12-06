package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"sync/atomic"
	"time"

	"github.com/artman325/ecoflow-monitor/internal/config"
	"github.com/artman325/ecoflow-monitor/internal/ecoflow"
	"github.com/artman325/ecoflow-monitor/internal/httpapi"
	"github.com/artman325/ecoflow-monitor/internal/output"
)

type refreshResult struct {
	device       *ecoflow.DeviceInfo
	telemetry    *ecoflow.Telemetry
	rawTelemetry json.RawMessage
	err          error
}

type refreshState struct {
	lastTelemetry *ecoflow.Telemetry
	lastRecord    json.RawMessage
	lastUpdate    time.Time
	failures      int
}

type rawRecord struct {
	Time   time.Time       `json:"time"`
	Online bool            `json:"online"`
	Data   json.RawMessage `json:"data"`
}

const (
	categoryInternal = "internal"
	categoryOffline  = "offline"
	textOffline      = "station is offline"
)

func encodeRawRecord(t time.Time, online bool, data json.RawMessage) ([]byte, error) {
	return json.Marshal(rawRecord{Time: t, Online: online, Data: data})
}

// version is set at build time: -ldflags "-X main.version=v0.1.0"
var version = "dev"

// minutes
var backoffSteps = []int{0, 1, 2, 3, 5}

func (st *refreshState) update(rr *refreshResult, now time.Time) {
	if rr.err != nil {
		st.failures++
	} else {
		st.failures = 0
	}
	if rr.err == nil && rr.telemetry != nil {
		st.lastTelemetry = rr.telemetry
	}
	if rr.err == nil && rr.telemetry != nil && rr.device.IsOnline() {
		st.lastUpdate = now
	}
}

func (st *refreshState) needTelemetry(online bool) bool {
	return st.lastTelemetry == nil || online
}

func main() {
	var httpResp atomic.Pointer[[]byte]
	loading := httpapi.BuildLoading()
	httpResp.Store(&loading)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	e, err := os.Executable()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	envPath := flag.String("env", filepath.Join(filepath.Dir(e), ".env"), "path to env file")
	noRegistry := flag.Bool("no-registry", false, "do not write to the registry (for a second copy that only prints to the console)")
	logPath := flag.String("log", "", "path to log file")
	rawPath := flag.String("raw", "", "path to raw API data file (JSON lines)")
	httpAddr := flag.String("http", "", "serve the HTTP API on this address, e.g. 192.168.0.1:8080 (default: off)")
	flag.Parse()

	if !*noRegistry {
		if err := output.ResetRegistry(); err != nil {
			fmt.Fprintf(os.Stderr, "registry: %v\n", err)
			os.Exit(1)
		}
	}

	var outWriter io.Writer = os.Stdout
	var errWriter io.Writer = os.Stderr
	var rawWriter io.Writer = io.Discard
	if *logPath != "" {
		fLog, err := os.OpenFile(*logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			fmt.Fprintf(os.Stderr, "fopen log: %v\n", err)
			os.Exit(1)
		}
		defer fLog.Close()
		outWriter = io.MultiWriter(os.Stdout, fLog)
		errWriter = io.MultiWriter(os.Stderr, fLog)
	}

	if *rawPath != "" {
		fRaw, err := os.OpenFile(*rawPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			fmt.Fprintf(os.Stderr, "fopen raw: %v\n", err)
			os.Exit(1)
		}
		defer fRaw.Close()
		rawWriter = fRaw
	}

	fmt.Fprintf(outWriter, "started %s\n", version)

	var httpServer *http.Server

	if *httpAddr != "" {
		mux := httpapi.NewHandler(&httpResp)

		httpServer = &http.Server{
			Handler: mux,
		}

		listener, err := net.Listen("tcp", *httpAddr)
		if err != nil {
			fmt.Fprintf(errWriter, "http: listen: %v\n", err)
			os.Exit(1)
		}
		go func() {
			err := httpServer.Serve(listener)
			if !errors.Is(err, http.ErrServerClosed) {
				fmt.Fprintf(errWriter, "http: %v\n", err)
			}
		}()
	}

	run(ctx, *envPath, *noRegistry, &httpResp, outWriter, errWriter, rawWriter)

	if httpServer != nil {
		httpServerCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		err = httpServer.Shutdown(httpServerCtx)
		if err != nil {
			fmt.Fprintf(errWriter, "http: shutdown: %v\n", err)
		}
	}

	fmt.Fprintf(outWriter, "exited cleanly\n")
}

func writeSnapshot(snap *output.Snapshot, noRegistry bool, outWriter, errWriter io.Writer) {
	if err := snap.WriteText(outWriter); err != nil {
		fmt.Fprintf(errWriter, "stdout: %v\n", err)
	}
	if !noRegistry {
		if err := snap.WriteRegistry(); err != nil {
			fmt.Fprintf(errWriter, "registry: %v\n", err)
		}
	}
}

// waitOrCancel waits for pause and reports whether it was cancelled by Ctrl+C.
func waitOrCancel(ctx context.Context, pause time.Duration, outWriter io.Writer) bool {
	select {
	case <-ctx.Done():
		fmt.Fprintf(outWriter, "stopping... %s\n", ctx.Err())
		return true
	case <-time.After(pause):

	}
	return false
}

func run(ctx context.Context, envPath string, noRegistry bool, httpResp *atomic.Pointer[[]byte], outWriter, errWriter, rawWriter io.Writer) {
	var cfg *config.Config
	var err error

	store := func(resp []byte, buildErr error) {
		if buildErr == nil {
			httpResp.Store(&resp)
		} else {
			fmt.Fprintf(errWriter, "http: %v\n", buildErr)
		}
	}

	for { // runs until Ctrl+C
		for { // reading mode: retry loading .env until it succeeds
			cfg, err = config.Load(envPath)

			if err != nil {
				errCat := errorCategory(err)
				fmt.Fprintln(errWriter, err)
				fmt.Fprintln(errWriter, errCat)

				snap := &output.Snapshot{}
				snap.HasError = true
				snap.ErrorText = err.Error()
				snap.ErrorCategory = errCat
				snap.Heartbeat = time.Now()

				writeSnapshot(snap, noRegistry, outWriter, errWriter)

				store(httpapi.BuildError(errCat, err.Error(), nil))
			} else {
				break
			}

			pause := time.Minute

			if cancelled := waitOrCancel(ctx, pause, outWriter); cancelled {
				return
			}
		}
		var st refreshState
		c := ecoflow.NewClient(cfg.Host, cfg.AccessKey, cfg.SecretKey)

		for { // polling mode: leaves on errors that need a .env fix
			needReReadConfig := false
			res := refresh(c, cfg.SN, &st)

			if res.err != nil {
				errCat := errorCategory(res.err)
				fmt.Fprintln(errWriter, res.err)
				fmt.Fprintln(errWriter, errCat)

				if errors.Is(res.err, ecoflow.ErrMultipleDevices) {
					fmt.Fprintln(errWriter, "hint: set EF_SN in .env to one of the SNs above")
				}

				if errCat == "credentials" || errCat == "device" {
					needReReadConfig = true
				}
			}

			now := time.Now()

			var lastRecordError error
			if res.rawTelemetry != nil {
				raw, err := encodeRawRecord(now, res.device.IsOnline(), res.rawTelemetry)
				if err == nil {
					fmt.Fprintf(rawWriter, "%s\n", raw)
					st.lastRecord = raw
				} else {
					fmt.Fprintf(errWriter, "raw: encode: %v\n", err)
					lastRecordError = err
				}
			}

			st.update(&res, now)

			snap := buildSnapshot(st, res, now)

			writeSnapshot(snap, noRegistry, outWriter, errWriter)

			switch {
			case lastRecordError != nil:
				store(httpapi.BuildError(categoryInternal, lastRecordError.Error(), st.lastRecord))
			case res.err != nil:
				store(httpapi.BuildError(errorCategory(res.err), res.err.Error(), st.lastRecord))
			case !res.device.IsOnline():
				store(httpapi.BuildError(categoryOffline, textOffline, st.lastRecord))
			default:
				store(httpapi.BuildRecord(st.lastRecord))
			}

			pause := calculatePause(cfg.Interval, st.failures)

			if cancelled := waitOrCancel(ctx, pause, outWriter); cancelled {
				return
			}

			if needReReadConfig {
				break
			}
		}
	}
}

func buildSnapshot(st refreshState, rr refreshResult, now time.Time) *output.Snapshot {
	out := output.Snapshot{}
	if rr.device != nil {
		out.HasDevice = true
		out.Online = rr.device.IsOnline()
	}
	if rr.telemetry != nil {
		out.HasTelemetry = true
		out.ACInWatts = rr.telemetry.ACInWatts
		out.ACOutWatts = rr.telemetry.ACOutWatts
		out.BatteryPercent = rr.telemetry.BatteryPercent
		out.BmsBatteryPercent = int(rr.telemetry.BmsBatteryPercent) // truncate: shown as a whole percent like BatteryPercent
		out.BatteryTemp = rr.telemetry.BatteryTemp
		out.ChargeState = rr.telemetry.ChargeState
		out.RemainMinutes = rr.telemetry.RemainMinutes
		out.TotalInWatts = rr.telemetry.TotalInWatts
		out.TotalOutWatts = rr.telemetry.TotalOutWatts
		out.LastUpdate = st.lastUpdate
	}

	if rr.err != nil {
		out.HasError = true
		out.ErrorText = rr.err.Error()
		out.ErrorCategory = errorCategory(rr.err)
	}

	out.Heartbeat = now

	return &out
}

// calculatePause returns the delay before the next poll.
// After consecutive failures it backs off to 1, 2, 3 and then 5 minutes,
// but never polls more often than the configured interval:
// the backoff only exists to stop hammering the API, so if the interval
// is already longer than the current step, the interval is used as is.
func calculatePause(interval time.Duration, failures int) time.Duration {
	if failures < 0 {
		failures = 0
	}
	idx := failures
	if idx >= len(backoffSteps) {
		idx = len(backoffSteps) - 1
	}

	return max(interval, (time.Minute * time.Duration(backoffSteps[idx])))
}

func refresh(c *ecoflow.Client, sn string, st *refreshState) refreshResult {
	var res refreshResult
	var devices []ecoflow.DeviceInfo

	devices, res.err = c.DeviceList()
	if res.err != nil {
		return res
	}

	res.device, res.err = ecoflow.SelectDevice(devices, sn)

	if res.err != nil {
		return res
	}

	if st.needTelemetry(res.device.IsOnline()) {
		res.telemetry, res.rawTelemetry, res.err = c.DeviceTelemetry(res.device.SN)
	}
	return res
}

func errorCategory(err error) string {
	if err == nil {
		return ""
	}

	var apiErr *ecoflow.APIError
	if errors.As(err, &apiErr) {
		if apiErr.IsCredentialsError() {
			return "credentials"
		} else {
			return "api"
		}
	} else if ecoflow.IsDeviceError(err) {
		return "device"
	} else if config.IsConfigError(err) {
		return "config"
	}
	return "connection"
}
