# Autoline Assist: Windows service setup

## Decisions

| Topic | Decision | Reason |
|---|---|---|
| Service | Built into the exe with `golang.org/x/sys/windows/svc`, no wrapper such as NSSM | Nothing else to install on the server |
| Account | Virtual account `NT SERVICE\AutolineAssist` | No password, no administrator rights |
| Start | Automatic (delayed), restart after a failure: 5 s, 1 min, then every 5 min | The network is up before the service starts |
| Files | The service reads `autolineassist.toml` next to the exe | Windows starts services in `System32` |
| Address | `http://SERVER:8080/AutolineAssist/`, the API is below `/AutolineAssist/api` | Can share a host name with other applications behind a reverse proxy |
| Integrator account | `[edoc]` section of `autolineassist.toml` | One configuration file |
| Wrong Autoline password | One login attempt, then none until the restart | Repeated attempts could lock the Autoline account |
| Important events | Windows event log, collected by Grafana Alloy and sent to Loki | Alarms; service crashes are in the same place |
| Details | Local file with every SQL query, not sent to Loki | A question about an earlier request can be answered without repeating it. The queries would fill the event log |

### What is logged where

| Entry | Level | Event log (Loki) | File |
|---|---|---|---|
| Server started (with version), service stopped | Info | yes | yes |
| Query of 5 seconds or longer, with its SQL | Warning | yes | yes |
| Autoline, integrator and program errors | Error | yes | yes |
| Every SQL query and HTTP request | Debug | no | yes |

The file is `logs\autolineassist.log` next to the exe. At 20 MB it is renamed to
`autolineassist.log.old`, which replaces the previous one, so the logs use at
most 40 MB. If the file cannot be written, the service works without it and
writes a warning to the event log.

`log_level="info"` in `autolineassist.toml`, above `[edoc]`, leaves the debug
entries out of the file. Restart the service after the change.

Started by hand (`go run ./cmd` or the exe without arguments), the program logs
to the console only, with the same `log_level`.

## Before the installation

### 1. ODBC DSN

A service does not see a *User DSN*. The DSN in `AutolineDS` must be a
*System DSN*:

```powershell
Get-OdbcDsn -Name Autoline64 | Select-Object Name, DsnType, Platform
```

If `DsnType` is `User`, create it again on the "System DSN" tab of the ODBC
administrator:

- 64-bit: `C:\Windows\System32\odbcad32.exe`
- 32-bit: `C:\Windows\SysWOW64\odbcad32.exe`

### 2. 32-bit or 64-bit exe

The exe must have the same platform as the DSN. The Makefile builds a 32-bit exe
(`GOARCH := 386`). For a 64-bit DSN use `GOARCH := amd64`.

### 3. Files

Put these two files in one folder, for example `C:\AutolineAssist`:

- `AutolineAssist.exe`
- `autolineassist.toml` (template: `autolineassist.toml.new`)

`[edoc]` must stay the last section. Keys written below it belong to it.

## Installation

In PowerShell, as administrator:

```powershell
cd C:\AutolineAssist
.\AutolineAssist.exe install

# autolineassist.toml contains passwords: only administrators and the service may read it
mkdir logs
icacls C:\AutolineAssist /inheritance:r /grant "*S-1-5-32-544:(OI)(CI)F" "*S-1-5-18:(OI)(CI)F" "NT SERVICE\AutolineAssist:(OI)(CI)RX"
icacls C:\AutolineAssist\logs /grant "NT SERVICE\AutolineAssist:(OI)(CI)M"

.\AutolineAssist.exe start
```

`S-1-5-32-544` is the Administrators group and `S-1-5-18` is SYSTEM. The numbers
work in every Windows language.

If other computers use the application, open the port. The application has no
login, so limit the rule to the company network:

```powershell
New-NetFirewallRule -DisplayName "Autoline Assist" -Direction Inbound -Protocol TCP -LocalPort 8080 -Profile Domain -Action Allow
```

Open `http://SERVER:8080/AutolineAssist/` in the browser. `/` redirects there.

A reverse proxy must forward the path unchanged, without removing
`/AutolineAssist`.

## Operation

| Task | Command (as administrator) |
|---|---|
| Start, stop | `.\AutolineAssist.exe start`, `.\AutolineAssist.exe stop` |
| New version | `stop`, replace the exe, `start` |
| Remove | `.\AutolineAssist.exe uninstall` (files stay) |

Show the last events:

```powershell
Get-WinEvent -FilterHashtable @{LogName='Application'; ProviderName='AutolineAssist'} -MaxEvents 20 | Format-List TimeCreated, LevelDisplayName, Message
```

Search the log file, for example for a goods receipt number:

```powershell
Select-String -Path C:\AutolineAssist\logs\autolineassist.log* -Pattern "485753"
```

The file contains the values of the queries, but no passwords.

### Wrong Autoline password

After Autoline rejects the user or password once, the program does not log in
again. The event log gets one error "Autoline rejected the user or password" with
the text from the ODBC driver, and the user sees the reason on the screen. Correct `AutolineDS` in
`autolineassist.toml` and restart the service. Other connection errors, for
example a network failure, are tried again with the next request.

## Loki

Events are written as logfmt, for example:

```
level=warning msg="slow SQL: select ..." args= ms=6120 rows=84
```

### Alloy configuration

Add to `config.alloy` on the server and set the Loki address:

```alloy
loki.source.windowsevent "autolineassist" {
  eventlog_name = "Application"
  xpath_query   = "*[System[Provider[@Name='AutolineAssist']]]"
  labels        = { app = "autolineassist", host = constants.hostname }
  forward_to    = [loki.write.default.receiver]
}

// Failed starts and crashes of all services on this server
loki.source.windowsevent "services" {
  eventlog_name = "System"
  xpath_query   = "*[System[Provider[@Name='Service Control Manager'] and (Level=1 or Level=2 or Level=3)]]"
  labels        = { app = "windows-services", host = constants.hostname }
  forward_to    = [loki.write.default.receiver]
}

loki.write "default" {
  endpoint {
    url = "http://LOKI_ADDRESS:3100/loki/api/v1/push"
  }
}
```

Do not use goods receipt numbers, invoice numbers or SQL as labels. They create
too many streams.

### Queries

```logql
# Errors
{app="autolineassist"} |= "level=error"

# Wrong Autoline password
{app="autolineassist"} |= "rejected the user or password"

# Slow Autoline queries, with their duration in ms
{app="autolineassist"} |= "slow SQL" | json | line_format "{{.message}}" | logfmt

# Starts and versions
{app="autolineassist"} |= "server started"

# Service crashes and failed starts
{app="windows-services"} |= "Autoline"
```

### Alarms

```logql
# More than 3 errors in 5 minutes
sum(count_over_time({app="autolineassist"} |= "level=error" [5m])) > 3

# More than 5 slow queries in 15 minutes
sum(count_over_time({app="autolineassist"} |= "slow SQL" [15m])) > 5

# The service failed
sum(count_over_time({app="windows-services"} |= "Autoline" [5m])) > 0
```
