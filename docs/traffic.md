# How traffic metering works

ssh does not report how much a forward carries. The service therefore sits between the forwarded port and ssh, on the local machine, and counts bytes as it passes them on:

- **`-L`**: the service listens on the tunnel's address and hands each connection to ssh, which listens on an internal loopback port.
- **`-R`**: ssh hands connections from the server to a loopback port of the service, which connects to the target.

The port is only open while the tunnel runs. The command preview in the web UI shows the plain `-L`/`-R` command, without this detour.

"Up" is traffic sent towards the forwarded service, "down" is traffic coming back from it, for both directions.

## Turning it off

A tunnel with `direct: true` (`--direct`, or "Measure traffic" switched off) lets ssh hold the port itself. It shows no traffic. Extra forwards in `ssh_options` are never measured.

## What is kept

Speeds are sampled every second, and the last five minutes stay in memory for the live chart. Totals survive reconnects, renames and restarts; they are saved in `data/traffic.json` in the data directory:

| Detail | Kept for |
| --- | --- |
| per minute | 24 hours |
| per hour | 32 days |
| per day | 400 days |

The file is written at most once a minute and on shutdown, so a crash can lose up to a minute. "Today" and "this month" follow the machine's local time. Traffic of a deleted tunnel stays in the overall total. If the file cannot be read, it is renamed to `traffic.json.corrupt` and counting starts again.

## Reading it

- `ssh-tunnel top`: live table; `--once` for one frame, `--json` for one snapshot, `--json --history` with the last five minutes
- `ssh-tunnel usage`: today, this month and in total; `--json`
- [HTTP API](api.md#traffic)
