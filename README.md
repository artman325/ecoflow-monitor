# ecoflow-monitor

Shows the charge of an EcoFlow power station on the Windows desktop
through a Rainmeter skin. Showing it in games through HWiNFO and RTSS
is planned.

It polls the official EcoFlow Open API and writes the state to the
Windows registry, where Rainmeter reads it. It can also serve the data over
HTTP, so the monitor can run on another machine, such as a router, and
a second skin reads it from there. The same server has a web page for
checking the station from a phone on the local network.
Tested with a DELTA Max 2000.

This is mostly a project for learning Go.

## Setup

1. Get an Access Key and a Secret Key in the EcoFlow developer portal
   for your account's region.
2. Put `ecoflow-monitor.exe` and a `.env` file in the same folder:

       EF_ACCESS_KEY=your-access-key
       EF_SECRET_KEY=your-secret-key
       # Optional:
       # EF_SN=serial number, needed only if the account has several devices
       # EF_HOST=https://api-e.ecoflow.com
       # EF_INTERVAL_SECONDS=60

   Comments must be on their own line: text after a value, `#` included,
   becomes part of the value.

3. Run `ecoflow-monitor.exe`. A status line is printed on every poll.
4. Copy `rainmeter/EcoFlow` to `Documents\Rainmeter\Skins`, then in
   Rainmeter choose Refresh all and load `EcoFlow\EcoFlow.ini`.

To start it with Windows, put a shortcut to the exe in `shell:startup`
and set Run to Minimized in the shortcut properties.

### Skin over HTTP

`rainmeter/EcoFlowHttp` reads the monitor's HTTP API instead of the
registry, so the monitor can run anywhere on the local network.

1. Start the monitor with `-http`, for example `-http 192.168.0.1:8090`
   (see HTTP API).
2. Copy `rainmeter/EcoFlowHttp` to `Documents\Rainmeter\Skins`.
3. Open `EcoFlowHttp.ini` and set `Url` in `[Variables]` to
   `http://<address>/raw`.
4. In Rainmeter choose Refresh all and load `EcoFlowHttp\EcoFlowHttp.ini`.

It shows the same as the registry skin, plus:

- ⚖ next to the arrow while the BMS balances the cells;
- `+` at the end of the bottom line opens details: pack voltage and current,
  health and cycles, capacity, every cell voltage with the lowest marked `*`,
  temperatures, grid voltage, output by port, and charge limits.

The data is fetched every 10 seconds. The widget turns grey when the monitor
is unreachable, reports an error, or the record has not changed for
`StaleAfter` seconds (7 minutes by default).

Both skins can run at the same time: they are separate Rainmeter configs.

## Usage

    ecoflow-monitor.exe [-env path] [-no-registry] [-log path] [-raw path] [-http address]
    ecoflow-monitor.exe [-env path] [-log path] -ac on|off

- `-env` path to the `.env` file (default: next to the executable)
- `-no-registry` print to the console only, do not touch the registry
- `-log` also write the console output (status lines and errors) to a file
- `-raw` write the full `quota/all` data of every poll to a file,
  one JSON object per line
- `-http` serve the latest data over HTTP on this address, for example
  `192.168.0.1:8080` or `:8080` (all interfaces). Off by default.
  See HTTP API.
- `-ac on|off` switch the AC output and exit, see Switching the AC output.

Relative paths for `-log` and `-raw` are resolved from the working
directory, not from the folder of the executable.

## Switching the AC output

    ecoflow-monitor -ac on
    ecoflow-monitor -ac off

Sends one command through the Open API and exits. The program does not
poll the station, does not touch the registry, the `-raw` file or the HTTP
server in this mode. Keys and `EF_SN` come from the same `.env`; with
`-log`, the result and errors are also written to the log file.

- Exit code `0`: the API accepted the command. `1`: an error, printed to
  stderr, or the station is offline (the command is not sent then).
- The value is case-insensitive (`ON` works too).
- Repeating a command is safe: switching on an output that is already on
  changes nothing.
- "Accepted" means the cloud took the command, not that the station
  carried it out. Check `inv.cfgAcEnabled` in the next poll.

Example: switch the AC output on every day at 8:00 with cron:

    0 8 * * * /path/to/ecoflow-monitor -env /path/to/.env -ac on

The command format is documented for the DELTA Max; other models may
need different values (see Known API quirks).

## Registry

Values are written to `HKEY_CURRENT_USER\Software\ecoflow-monitor`,
all as `REG_SZ`. Rainmeter reads numeric strings as numbers.

- `HasTelemetry`, `HasDevice`, `HasError`: `1` or `0`.
- `BatteryPercent`, `TotalInWatts`, `TotalOutWatts`, `ACInWatts`,
  `ACOutWatts`, `RemainMinutes`, `BatteryTemp`, `ChargeState`, `Online`.
- `BmsBatteryPercent`: the BMS charge estimate, whole percent
  (see Known API quirks).
- `LastUpdate`, `Heartbeat`: local time as seconds since 1601-01-01,
  the format Rainmeter's Time measure expects.
- `ErrorCategory`, `ErrorText`: empty when there is no error. Check
  `HasError` instead of the text: Rainmeter reads an empty string as `0`.

A poll without new data leaves the previous values in place. All values
are reset on startup.

## HTTP API

With `-http`, the monitor serves two endpoints: `GET /raw` with the data
as JSON and `GET /widget` with a web page (see below).

### GET /raw

It always answers `200` with `Content-Type: application/json`; the state
is in the body. `HEAD /raw` works too; other paths get `404`,
other methods `405`.

    {"ok":true,"record":{...}}
    {"ok":false,"record":{...},"error":{"category":"connection","text":"..."}}
    {"ok":false,"error":{"category":"loading","text":"waiting for the first poll"}}

- `ok` is `true` only when the last poll succeeded and the station is online.
- `record` is the same object as a line of the `-raw` file: `time`, `online`
  and the full `data`. It is missing until the first successful poll,
  and again after `.env` is reloaded.
  After an error it holds the last successful record; check `time` to see
  how old it is.
- `error.category`: the same categories as `ErrorCategory` in the registry
  (`credentials`, `api`, `device`, `config`, `connection`), plus:
  - `loading` — no poll has finished yet;
  - `offline` — the station is offline, `record` holds the last data;
  - `internal` — the monitor could not encode the record.

Example:

    curl http://192.168.0.1:8080/raw

If the address is taken or invalid, the monitor exits on startup.
On Ctrl+C it waits up to 10 seconds for requests in progress.

### GET /widget

A read-only HTML page with the latest station state, for checking the station
from a phone or any browser on the local network:

    http://192.168.0.1:8080/widget

The page is rendered on the server, has no JavaScript and does not refresh
itself: reload it to get new data. It shows:

- charge level (screen and BMS), input and output power, remaining time;
- pack voltage and current, SOH, cycles and capacity;
- cell voltages with the lowest cell highlighted, and the balancing state;
- temperatures;
- grid, solar and per-output power, charge and discharge limits.

States:

- **loading**: no poll has finished yet;
- **no data yet**: polls fail and there is no successful record yet;
- **error**: the last poll failed; the last known data is shown greyed out;
- **stale**: the data is 7 minutes old or older, or the station is offline;
  the data is greyed out.

It answers `200` with `Content-Type: text/html`. If the page cannot be
built, it answers `500` and the error is printed. `HEAD` works too,
other methods get `405`.

Times are shown in the local time zone of the process. On systems without
a time zone database (for example OpenWrt), build with `-tags timetzdata`
(see Build) and set `TZ` for the process, for example `TZ=Europe/Kyiv`.

### Security

There is no authentication and no TLS. Listen on a local address only and
do not forward the port to the internet; use a VPN for remote access.

## Polling

Polls every `EF_INTERVAL_SECONDS` (default 60, min 10).
On errors it backs off to 1, 2, 3, 5 minutes and stays at 5 until a request
succeeds. If `EF_INTERVAL_SECONDS` is longer, it is used as is.

## Log files

Both files are opened for appending, so a restart adds to them.
There is no rotation: the files grow until you delete them.
If a file cannot be opened on startup, the monitor exits.
If a write fails later, the error is printed and polling goes on.

`-raw` writes one line per poll that fetched telemetry:

    {"time":"2026-12-03T17:01:05.123+02:00","online":true,"data":{...}}

- `data` is the `data` object of the `quota/all` response as is,
  hundreds of keys, a few KB per line.
- `online` comes from `device/list`. `false` means the values are
  the station's last cached ones (see Known API quirks).
- While the station stays offline, telemetry is not requested,
  so no lines are written.

Size: one line × polls per day. With `EF_INTERVAL_SECONDS=10` that is
8640 lines a day. Check the real line size with `wc -lc raw.jsonl`.

Typical use: run with `-raw` through a full discharge, stop the monitor,
and analyse the file with a script.

## Config reload

`.env` is read on startup. If it is missing or invalid, the monitor retries
every minute instead of exiting. After a credentials or device error
(wrong key, wrong `EF_SN`), it reads `.env` again, so a fix is picked up
without a restart. Other changes, like `EF_INTERVAL_SECONDS`, need a restart.

## Running more than one copy

There is no single-instance check. Every copy polls the API on its own.

To watch the console while the autostarted copy is running, start
a second one with `-no-registry`. It prints to the console and leaves
the registry alone. It still sends its own API requests, so close it
when you are done.

Without the flag, a second copy also writes to the registry:

- it clears the registry values on startup, so the widgets go blank
  until its first update;
- the copies overwrite each other's values, and the last write wins.

## Known API quirks

Found by testing a DELTA Max 2000 against the official Open API (EU host).
Mostly not in the public documentation; some points were later confirmed
by the EcoFlow IoT Open Platform team.

- `quota/all` has no timestamp. When the station goes offline, the API keeps
  returning the last cached values with `code: "0"`.
- `online` in `device/list` lags 5–8 minutes behind the real state: the
  cloud marks a device offline only after its session times out, and this
  is not configurable. During that window the monitor keeps showing the
  cached values as fresh, and `LastUpdate` keeps moving. Exact timing and
  faster online/offline status are only available over MQTT.
- `pd.remainTime` is always positive: minutes to full while charging,
  minutes to empty while discharging. `5999` = 99:59, the display cap
  (seen when the battery is barely discharging).
- `pd.sysChgDsgState`: `0` = idle, `1` = discharging, `2` = charging.
  Passthrough (grid powers the outputs, the battery is full) also reports
  `1`, so use input/output watts to tell it from real discharging.
- `bmsMaster.actSoc` is the BMS's own charge estimate, sent as `46.0`.
  It differs from the percentage on the station's screen (`ems.lcdShowSoc`),
  sometimes by 15–20 points, and can exceed 100.
- Battery health is reported too: `bmsMaster.soh` (%),
  `bmsMaster.designCap` and `bmsMaster.fullCap` (mAh), `bmsMaster.cycles`.
  The HTTP skin details and the `/widget` page show them.
- Device commands (`PUT /iot-open/sign/device/quota`) for the DELTA Max
  use `moduleType` plus `params` with `cmdSet: 32` and a command `id`.
  AC output: `moduleType` 3, `id` 66, `enabled` 1/0. USB (PD DC) output:
  `moduleType` 1, `id` 34. The body's top-level `id` is a message number.
  The signature covers the body with nested keys flattened
  (`params.cmdSet=32&params.enabled=1&...`), sorted like query parameters.
- Error codes (the public documentation has no full list):
  - `1006` invalid parameters, or the device is not allowed to read
  - `8512` no permission (seen for an SN not bound to the account)
  - `8513` accessKey is invalid, also when it does not match the region
    (use `api-e.ecoflow.com` for the EU)
  - `8515` device not bound
  - `8516` device offline
  - `8517` certificate not found
  - `8518` unsupported `cmdSet`
  - `8519` unsupported quota
  - `8521` signature is wrong: wrong secret, timestamp not in
    milliseconds, clock skew, or `Content-Type` set on a GET
  - `8524` invalid parameters
  - `8526` device info not found

## Build

    GOOS=windows GOARCH=amd64 go build -o bin/ecoflow-monitor.exe -ldflags "-X main.version=$(git describe --tags --always --dirty)" ./cmd/ecoflow-monitor

For a router or another Linux machine without a time zone database,
for example linux/arm64:

    GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags timetzdata -o bin/ecoflow-monitor-arm64 -ldflags "-s -w -X main.version=$(git describe --tags --always --dirty)" ./cmd/ecoflow-monitor

`-tags timetzdata` embeds the time zone database (about 450 KB), so `TZ`
works without one on the system.

The skin `.ini` files are saved as UTF-16 LE: Rainmeter needs it for the
non-ASCII characters (▲ ▼ ◐ ° ⚖). `ecoflow.lua` is kept ASCII-only.
