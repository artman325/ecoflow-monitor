# ecoflow-monitor
EcoFlow station charge on Windows desktop (Rainmeter) and in-game OSD (RTSS). Learning Go.

## Known API quirks

Found by testing a DELTA Max 2000 against the official Open API (EU host).
Not documented by EcoFlow.

- `quota/all` has no timestamp. When the station goes offline, the API keeps
  returning the last cached values with `code: "0"`.
- `online` in `device/list` lags 5–8 minutes behind the real state.
  During that window the monitor keeps showing the cached values as fresh,
  and `LastUpdate` keeps moving.
- `pd.remainTime` is always positive: minutes to full while charging,
  minutes to empty while discharging. `5999` = 99:59, the display cap (seen when the battery is barely discharging).
- `pd.sysChgDsgState`: `2` = charging, `1` = not charging
  (both discharging and passthrough). Use input/output watts to tell them apart.
- Error codes seen so far:
  - `8512` no permission to do it (SN not bound to the account)
  - `8513` accessKey is invalid
  - `8521` signature is wrong

## Usage

    ecoflow-monitor.exe [-env path] [-no-registry]

- `-env` path to the `.env` file (default: next to the executable)
- `-no-registry` print to the console only, do not touch the registry

## Polling

Polls every `EF_INTERVAL_SECONDS` (default 60, min 10).
On errors it backs off to 1, 2, 3, 5 minutes and stays at 5 until a request
succeeds. If `EF_INTERVAL_SECONDS` is longer, it is used as is.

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

## Config reload

`.env` is read on startup. If it is missing or invalid, the monitor retries
every minute instead of exiting. After a credentials or device error
(wrong key, wrong `EF_SN`), it reads `.env` again, so a fix is picked up
without a restart. Other changes, like `EF_INTERVAL_SECONDS`, need a restart.