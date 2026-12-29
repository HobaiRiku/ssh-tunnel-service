# ssh-tunnel command reference

Complete CLI surface. `ssh-tunnel <command> --help` is authoritative for the
installed build; this file is the contract to construct commands from.

## Instance selection

Resource commands talk to a **running** service over its loopback REST API, so
they never need elevation and never edit the config file behind the service's
back. The target instance is resolved in this order:

1. `--home <path>` flag — one-shot, targets that data root directly
2. `SSH_TUNNEL_HOME` environment variable — one-shot
3. persisted context set by `connect`
4. auto-discovery (a running user instance is preferred over the system one)

Every resource command prints `[ssh-tunnel @ <scope> · <addr>]` to **stderr**;
stdout stays clean, so `--json` output can be piped straight into a parser.

| Command | Purpose |
| --- | --- |
| `connect` | interactively pick system / user / last custom |
| `connect system` \| `connect user` \| `connect <home-path>` | pin the context |
| `connect --show` | print the active context and its health |
| `connect --clear` | reset to automatic discovery |

`connect` validates the target over `/api/health` before saving it. A pinned
context that later becomes unreachable falls back to auto-discovery with a
notice on stderr.

## status

```bash
ssh-tunnel status [--json]
```

Read-only, over the API — no elevation. JSON fields:

```json
{
  "running": true,
  "scope": "system",
  "address": "127.0.0.1:2222",
  "home": "/Library/Application Support/ssh-tunnel-service",
  "pid": 40384,
  "version": "0.0.9",
  "uptime_seconds": 3831.74
}
```

## remote

A remote is a reusable SSH target (`user@host:port`) that tunnels reference by
name.

| Command | Flags |
| --- | --- |
| `remote list [--json]` | — |
| `remote add` | `--name` (required), `--host` (required), `--port` (default 22), `--user`, `--key`, `--description` |
| `remote update <name>` | `--name` (rename), `--host`, `--port`, `--user`, `--key` (empty string clears), `--description` |
| `remote rm <name>` | — |

`--key` names a managed key from `key list`; leaving it empty means "unbound"
(see *Key resolution* below). Renaming a remote cascades to every tunnel that
references it. Removing a remote that a tunnel still references is rejected —
delete or repoint the tunnels first. Updating a field restarts the running
tunnels that depend on it.

`remote list --json`:

```json
[{ "name": "prod-db", "host": "10.0.0.5", "port": 22, "user": "deploy", "key": "deploy" }]
```

## key

Managed private keys live in the instance's own key store (`<home>/keys/`), not
in `~/.ssh`. Each one materialises a `.pub` alongside it.

| Command | Flags |
| --- | --- |
| `key list [--json]` | — |
| `key add` | `--name` (required), `--source <path>` (copy an existing private key file) or `--private-key <content>`, `--file-name` (stored file name override), `--description` |
| `key update <name>` | `--name` (rename), `--source`, `--private-key`, `--file-name`, `--description` |
| `key rm <name>` | — |
| `key pub <name>` | prints the `authorized_keys` line |
| `key set-default <name>` | designate the system default key for unbound tunnels |

`key rm` refuses to remove the key currently designated as the system default —
point `key set-default` elsewhere first. Renaming a key cascades to the remotes
that bind it.

`key list --json`:

```json
[{ "name": "deploy", "file": "deploy", "description": "Imported from ~/.ssh/id_ed25519", "public_key": "ssh-ed25519 AAAA… host", "system_default": true }]
```

`system_default` is present (and `true`) only on the key designated by
`key set-default`.

The private key itself is never returned by the API or printed.

## tunnel

| Command | Flags |
| --- | --- |
| `tunnel list [--json]` | — |
| `tunnel add` | `--name` (required), `--remote` (required), `--direction` (`-L` default, or `-R`), `--bind-addr` (default `127.0.0.1`), `--bind-port` (required), `--target-host` (required), `--target-port` (required), `--auto-start`, `--direct`, `--description` |
| `tunnel update <name>` | `--name` (rename), `--remote`, `--direction`, `--bind-addr`, `--bind-port`, `--target-host`, `--target-port`, `--auto-start`, `--direct`, `--clear-ssh-options`, `--description` |
| `tunnel rm <name>` | — |
| `tunnel start <name>` | — |
| `tunnel stop <name>` | — |
| `tunnel restart <name>` | stop if running, then start |

`tunnel add --auto-start` starts the tunnel immediately; a following
`tunnel start` fails with "already running" (exit code 1). Without `--auto-start`
it only defines the tunnel, and you start it with `tunnel start`. `tunnel rm`
refuses a running tunnel — stop it first. `tunnel update` on a
running tunnel restarts it so the change takes effect.

Reach a remote-only Postgres at `localhost:5432` on the server, as `localhost:15432` here:

```bash
ssh-tunnel tunnel add --name prod-pg --remote prod-db --direction -L \
  --bind-addr 127.0.0.1 --bind-port 15432 \
  --target-host 127.0.0.1 --target-port 5432 --auto-start
```

Publish the local dev server on port 3000 as port 8080 on the remote:

```bash
ssh-tunnel tunnel add --name dev-preview --remote prod-db --direction -R \
  --bind-addr 0.0.0.0 --bind-port 8080 \
  --target-host 127.0.0.1 --target-port 3000 --auto-start
```

Move a tunnel to a different local port, then confirm:

```bash
ssh-tunnel tunnel update prod-pg --bind-port 15433
ssh-tunnel tunnel list --json
```

`tunnel list --json` returns the definition plus live runtime state:

```json
[{
  "name": "prod-pg",
  "remote": "prod-db",
  "direction": "-L",
  "bind_address": "127.0.0.1",
  "bind_port": 15432,
  "target_host": "127.0.0.1",
  "target_port": 5432,
  "auto_start": true,
  "state": "running",
  "pid": 53293,
  "traffic": {
    "up_bytes": 18230, "down_bytes": 5120044,
    "up_rate": 0, "down_rate": 204800,
    "active_conns": 1, "total_conns": 7
  }
}]
```

`state` is one of `running`, `stopped`, `error`. Empty optional fields
(`description`, `ssh_options`, `pid`, `error`, `direct`, `traffic`) are omitted rather than sent as
empty values, so read them defensively. `error` is already a plain-language
diagnosis, not raw ssh stderr:

```json
{ "name": "prod-pg", "remote": "prod-db", "state": "error",
  "error": "ssh connection refused; verify the remote host, port, and sshd availability",
  "error_kind": "refused" }
```

`error_kind` classifies the failure when the cause is recognised: `auth` (key
rejected), `password_only` (server only offers password auth), `host_key_unknown`,
`host_key_changed`, `dns`, `refused`, `network`, `port_unavailable` (bind port in
use or not permitted, on either side), `not_allowed` (the definition contains an
ssh option or address the service refuses; `error` names it). For `auth`/`password_only`, `error_key`
names the managed key that was offered — `ssh-tunnel key pub <error_key>` prints
the line to add to the server's `authorized_keys`. An unrecognised failure has
no `error_kind`; read `error`.

`ssh_options` (extra ssh arguments per tunnel) can only be added through the
REST API: `PUT /api/tunnels/<name>` with the complete tunnel object. The web UI
can edit or clear options a tunnel already has, and the CLI can clear them
(`tunnel update <name> --clear-ssh-options`). It is rarely needed: keepalives are
already applied to every tunnel. Only an allow-list is accepted — connection
tuning (`ConnectTimeout`, `Compression`, `ServerAliveInterval`…), algorithm
selection (`Ciphers`, `KexAlgorithms`, `HostKeyAlgorithms`…) and extra TCP
forwards (`-L`, `-R`, `-D`). Options that run commands, load files or change the
destination (`ProxyCommand`, `ProxyJump`/`-J`, `IdentityFile`/`-i`, `-F`…) are
refused; set host, port, user and key on the remote. So are options that loosen
host-key checking for one tunnel (`StrictHostKeyChecking=no`, `HostKeyAlias`,
`GlobalKnownHostsFile`, `VerifyHostKeyDNS=yes`…); that is the instance-wide
`app.ssh_host_key_policy`.

`traffic` is present once a metered tunnel has run (it is absent for a
`direct` tunnel or one never started). "up" is bytes sent towards the forwarded
service, "down" bytes coming back from it — for `-L` and `-R` alike. Rates are
bytes/s over the last second; byte and connection totals are cumulative since
the tunnel was first metered and survive reconnects, renames and service
restarts (the service saves them to disk).

## Traffic

```bash
ssh-tunnel top                    # live table, refreshed every second
ssh-tunnel top --once             # one frame
ssh-tunnel top --json [--history] # one /api/traffic snapshot (+ 5 min of 1 s samples)
ssh-tunnel usage [--json]         # per tunnel: today, this month, total
```

`usage --json` returns `{at, total, tunnels: {<name>: {today, month, all}}}`,
each period being `{up_bytes, down_bytes}`. "Today" and "this month" follow the
service machine's local time. Longer history is served by
`GET /api/traffic/history?range=24h|30d|1y[&tunnel=<name>]` as
`points: [[start_unix_seconds, up_bytes, down_bytes], …]` in per-minute,
per-hour or per-day buckets; slots without traffic are omitted.

`top --json` returns `{at, interval_ms, total, tunnels: {<name>: {...}}, history?}`
where `total` and each tunnel entry use the same fields as `traffic` above.
A tunnel added with `--direct` lets ssh own the port itself; it is not metered
and shows `direct` in the tables. Forwards added through `ssh_options` are never
metered.

## Forward semantics

Both directions build the ssh spec `bind_address:bind_port:target_host:target_port`.

- `-L` — the **service machine** listens on `bind_address:bind_port`; connections
  are forwarded and `target_host:target_port` is resolved **from the remote
  server**.
- `-R` — the **remote server** listens on `bind_address:bind_port`; connections
  come back and `target_host:target_port` is resolved **from the service
  machine**. A non-loopback `bind_address` requires `GatewayPorts yes` in the
  remote sshd config.

## How the ssh process is built

Every tunnel runs `ssh -N` with these fixed options, in this order:

```
-o BatchMode=yes -o PasswordAuthentication=no -o KbdInteractiveAuthentication=no
-o NumberOfPasswordPrompts=0 -o ExitOnForwardFailure=yes
-o ServerAliveInterval=15 -o ServerAliveCountMax=3 -o TCPKeepAlive=yes
<host key policy options> [-i <key> -o IdentitiesOnly=yes]
<direction> <forward spec> <tunnel ssh_options…> -p <port> <user>@<host>
```

Unless the tunnel is `direct`, the forward spec ssh receives points at the
service's metering relay rather than at the user-facing port: for `-L` ssh
listens on an internal loopback port while the service owns
`bind_address:bind_port`; for `-R` the remote port is forwarded to a loopback
port the service owns, which then dials `target_host:target_port`. The
equivalent-command preview always shows the tunnel's own spec.

Consequences worth knowing:

- Password and keyboard-interactive auth are impossible by design. A remote that
  only accepts a password fails fast with a diagnostic; do not look for an
  interactive fallback.
- `ExitOnForwardFailure=yes` means a bind port already in use is a hard start
  failure, not a silent half-open tunnel.
- Keepalives are already configured; per-tunnel `ServerAliveInterval` options
  are redundant.
- `auto_start` tunnels are supervised: unexpected exits are retried with backoff
  until the tunnel is stopped or removed.

Host key policy comes from `app.ssh_host_key_policy`:

| Policy | Behaviour |
| --- | --- |
| `accept-new` (default) | trust an unknown host on first contact, refuse a changed one |
| `strict` | only hosts already in the managed `known_hosts` |
| `insecure` | no host key checking (`UserKnownHostsFile=/dev/null`) |

The managed `known_hosts` lives under the instance home, never `~/.ssh/known_hosts`.

## Key resolution

| Situation | Identity used |
| --- | --- |
| remote binds a key (`--key`) | that key, with `IdentitiesOnly=yes` |
| unbound remote, **system** service | the managed default key (`app.system_default_key`) |
| unbound remote, **user** service | no `-i`; ssh picks its own identities (`~/.ssh`, agent) |

The system service has no login session or agent, which is why it needs a
managed key. Moving tunnels from a user-scope instance to a system-scope one
therefore changes which key authenticates — bind the remotes to an imported key,
or authorize the system default key on the servers.

## Service lifecycle

These act on the OS service manager, not the API.

| Command | Scope | Privilege |
| --- | --- | --- |
| `install [--import-key <path>…]` | system service (boot start) | root; elevates automatically |
| `install --user` | per-user service | no root; rejected under sudo |
| `uninstall [--user]` | matching scope | root for system |
| `start [--user]` / `stop [--user]` | matching scope | root for system |
| `update [--user] [-y]` | matching scope | root for system |
| `run` | foreground, no service manager | — |

`update` makes an upgraded binary take effect: it copies the binary you invoke
over the installed one and restarts the service, so running tunnels drop and
auto-start ones reconnect. Upgrading the package alone does not change the
running service. It asks for confirmation; without a terminal it needs `-y`. If
it reports "Already up to date" right after a package upgrade, the old copy came
first on `PATH` — call the new binary by its full path, for example
`/opt/homebrew/bin/ssh-tunnel update`.

`--import-key` is repeatable and copies private keys from the invoking user's
`~/.ssh` into the system key store (read before elevating, so root's home is not
used by mistake). A managed default key is always generated on system install.
`--user` is unsupported on Windows.

## Logs

```bash
ssh-tunnel tail [-n <lines>] [-f]
```

Streams the service log over the API (WebSocket): `-n` is how many recent lines
to print first (default 50), `-f` follows appends (default true). No filesystem
access to the data root is needed, so it works against the root-owned system
service as a normal user.

## Config

```bash
ssh-tunnel config show               # effective configuration as YAML
ssh-tunnel config path               # config file path
ssh-tunnel config edit               # open in $EDITOR
ssh-tunnel config known-hosts-path   # effective managed known_hosts path
```

These read the file directly rather than going through the API, so they can need
read access to the instance home. Do not use `config edit` to change remotes,
keys or tunnels while the service runs — the service owns that state in memory
and will overwrite the file.

App-level fields:

| Field | Meaning |
| --- | --- |
| `http_listen` | API/UI listen address (default `127.0.0.1:2222`) |
| `allowed_hosts` | extra host names the API/UI may be opened by, besides localhost, IP addresses and the `http_listen` host |
| `log_console` | mirror the log to stderr; the log level itself is fixed |
| `log_max_size_mb`, `log_max_backups`, `log_max_age_days`, `log_compress` | rotation |
| `ssh_host_key_policy` | `accept-new` \| `strict` \| `insecure` |
| `ssh_known_hosts_file` | absolute path to the managed known_hosts |
| `system_default_key` | key name injected for unbound remotes under the system service |

## Validation rules

- Names: non-empty, valid UTF-8, at most 64 characters, no leading or trailing
  whitespace, no `/` or `\`, no control characters. Non-ASCII names are allowed.
- Names are unique per kind, and are the reference between resources
  (`tunnel.remote` → remote name, `remote.key` → key name).
- Ports: 1–65535 for `port`, `bind_port`, `target_port`.
- `direction` must be exactly `-L` or `-R`.
- `host`, `user` and `target_host` are required and non-empty.
- `host`, `user`, `bind_address` and `target_host` must not start with `-` or
  contain whitespace or shell metacharacters.

## Skill maintenance

```bash
ssh-tunnel skill install                       # into every detected client
ssh-tunnel skill install --target claude,codex # regardless of detection
ssh-tunnel skill install --project             # into the current repository
ssh-tunnel skill install --dir <path> [--plugin]
ssh-tunnel skill install --agents-md           # inject a block into the repo AGENTS.md
ssh-tunnel skill uninstall
ssh-tunnel skill print [--reference]
```

Installs are idempotent and report `installed` / `updated` / `up to date`. A
destination this tool did not write, or one edited by hand, is refused unless
`--force`; `--dry-run` shows the plan. Re-run after upgrading the binary so the
skill matches the CLI it documents. Never run `skill install` under `sudo` — it
would install into root's home.
