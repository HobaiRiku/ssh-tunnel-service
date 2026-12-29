# HTTP API

The web UI and the CLI use this API; anything they do can be scripted. It listens on `http_listen` (`127.0.0.1:2222` by default). Bodies are JSON, and errors look like `{"error": "…"}`.

## Authentication

Send the token from the `token` file in the data directory with every request:

```bash
curl -H "Authorization: Bearer $TOKEN" http://127.0.0.1:2222/api/tunnels
```

Two endpoints need no token: `/api/health`, and `/api/bootstrap`. The latter returns the token, but only to a request made directly on the same machine: it must come from a loopback address, be addressed to `localhost` or a loopback IP, and carry no proxy header (`Forwarded`, `X-Forwarded-*`, `X-Real-IP`, `Via` and similar). Others get `403`.

A reverse proxy on the same machine that sets `Host` to a local address and adds none of these headers cannot be told apart from a local client, and its visitors get the token. Give such a proxy its own login, other than HTTP Basic: the web UI uses the `Authorization` header for the token.

Browsers cannot set headers on a WebSocket. They pass the token as a subprotocol instead: `ssh-tunnel` and `bearer.<token>`.

Requests must be addressed to `localhost`, an IP address, the host in `http_listen`, or a name in `allowed_hosts`; others get `403`. A WebSocket opened by a web page must come from the service's own address or a name in `allowed_hosts`. Behind a reverse proxy that rewrites `Host`, add the public name.

## Endpoints

Servers are called "remotes" here. Names in paths are URL-encoded. `PUT` replaces the whole object, so read it first; a different `name` in the body renames it.

| Method and path | Purpose |
| --- | --- |
| `GET /api/instance` | Scope, data directory, address, process id, version, uptime |
| `GET /api/version` | Version details |
| `GET`, `POST /api/keys` | List or add keys |
| `GET`, `PUT`, `DELETE /api/keys/:name` | One key; private keys are never returned |
| `PUT /api/keys/:name/default` | Make it the system default key |
| `GET`, `POST /api/remotes` | List or add servers |
| `GET`, `PUT`, `DELETE /api/remotes/:name` | One server |
| `GET`, `POST /api/tunnels` | List tunnels with live state, or add one |
| `GET`, `PUT`, `DELETE /api/tunnels/:name` | One tunnel |
| `GET /api/tunnels/:name/command` | Equivalent ssh command |
| `POST /api/tunnels/:name/start`, `/stop`, `/restart` | Control a tunnel |
| `GET /api/ports/free?from=N` | First usable local port from `N` upwards |
| `GET /api/logs/stream` | Service log (WebSocket) |

The fields, states and error kinds are described in the [command reference](../internal/skill/plugin/skills/ssh-tunnel/reference.md); `--json` prints the same objects.

## Traffic

| Path | Returns |
| --- | --- |
| `GET /api/traffic` | Current counters and speeds; `?history=true` adds the last five minutes |
| `GET /api/traffic/stream` | One snapshot per second (WebSocket) |
| `GET /api/traffic/usage` | Today, this month and all time, per tunnel and in total |
| `GET /api/traffic/history?range=24h` | `[start, up, down]` per minute; `30d` per hour, `1y` per day; `&tunnel=<name>` for one tunnel |

## ssh_options

A tunnel's `ssh_options` is a list of extra ssh arguments, one per entry:

```json
{ "ssh_options": ["-o", "ServerAliveInterval=30", "-4"] }
```

Accepted are:

- **flags** `-4 -6 -C -T -N -a -g -k -n -q -v -x`
- **flags with a value** `-B -b -c -m -D -L -R`
- **connection** `AddressFamily`, `BindAddress`, `BindInterface`, `Compression`, `ConnectionAttempts`, `ConnectTimeout`, `ExitOnForwardFailure`, `GatewayPorts`, `IPQoS`, `LogLevel`, `RekeyLimit`, `ServerAliveCountMax`, `ServerAliveInterval`, `TCPKeepAlive`, `BatchMode`, `NumberOfPasswordPrompts`
- **algorithms** `CASignatureAlgorithms`, `Ciphers`, `FingerprintHash`, `HostKeyAlgorithms`, `KexAlgorithms`, `MACs`, `PubkeyAcceptedAlgorithms`, `PubkeyAcceptedKeyTypes`, `RequiredRSASize`
- **login and host keys** `HashKnownHosts`, `IdentitiesOnly`, `KbdInteractiveAuthentication`, `ChallengeResponseAuthentication`, `PasswordAuthentication`, `PreferredAuthentications`, `PubkeyAuthentication`
- **only stricter host-key checks** `StrictHostKeyChecking=yes`, `CheckHostIP=yes`, `UpdateHostKeys=no`, `VerifyHostKeyDNS=no`
- **only switched off** `GSSAPIAuthentication=no`, `ControlMaster=no`, `ControlPath=none`, `UserKnownHostsFile` as `/dev/null` or `none`
- **more TCP forwards** `LocalForward`, `RemoteForward`, `DynamicForward`

Trust in servers is configured once for all tunnels, with `ssh_host_key_policy`. That is why options that would loosen it for one tunnel, such as `StrictHostKeyChecking=no`, `HostKeyAlias` or `GlobalKnownHostsFile`, are not accepted.

Anything else is refused when a tunnel is saved. A tunnel that already has such an option in `config.yaml` is not started and reports `"error_kind": "not_allowed"`; the other tunnels are unaffected.

The service sets some options itself, and ssh uses the first value it sees. Your value has no effect for `BatchMode`, `PasswordAuthentication`, `KbdInteractiveAuthentication`, `NumberOfPasswordPrompts`, `ExitOnForwardFailure`, `ServerAliveInterval` (15), `ServerAliveCountMax` (3), `TCPKeepAlive`, `StrictHostKeyChecking` and `UserKnownHostsFile`. Choose the key and port on the server entry instead of here.
