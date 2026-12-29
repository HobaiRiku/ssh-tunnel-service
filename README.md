# ssh-tunnel-service

**English** · [简体中文](README.zh-CN.md)

Keep SSH port forwards running in the background, and manage them from a web page or the command line.

![Overview page: a live map of running tunnels above one card per tunnel](docs/images/overview.png)

`ssh -L` and `ssh -R` stop when the terminal closes or the network drops. ssh-tunnel-service runs them as a service instead: it reconnects dropped tunnels, starts them again after a reboot, and tells you in plain words why one failed.

## What it does

- **Reach a remote service** (`-L`): open a database or internal page behind a server as if it ran on your machine.
- **Publish a local service** (`-R`): let others reach your dev server through a public server.
- **Stay connected**: tunnels marked auto-start reconnect after drops and come back with the service.
- **Explain failures**: a rejected key, an unknown host or a busy port each comes with the matching next step.
- **Show traffic**: live speed, plus today, this month and all time per tunnel.
- **Work from anywhere you do**: web UI (English and Chinese, light and dark, phone-friendly), CLI with JSON output, HTTP API, and a skill for AI coding agents.

It uses the `ssh` program already on your machine, and only key-based logins. A server that accepts nothing but passwords cannot be used.

## Install

You need an OpenSSH client (`ssh -V` should print a version). macOS, most Linux distributions and current Windows versions have one.

**Homebrew (macOS, Linux)**

```bash
brew install HobaiRiku/tap/ssh-tunnel-service
```

**Linux and macOS binaries**

Download the archive for your platform from the [releases page](https://github.com/HobaiRiku/ssh-tunnel-service/releases), then:

```bash
tar -xzf ssh-tunnel-service_*_linux_amd64.tar.gz
./ssh-tunnel version
```

There is no need to copy it anywhere: `install` in the next section does that.

**Windows**

Download the `windows` zip, then in PowerShell:

```powershell
Expand-Archive .\ssh-tunnel-service_*_windows_amd64.zip -DestinationPath .\ssh-tunnel-service
.\ssh-tunnel-service\ssh-tunnel.exe version
```

**OpenWrt**

Use the Linux archive for your router's CPU (`arm64`, `armv7`, `mips`, `mipsle`, …), and install an OpenSSH client such as the `openssh-client` package. `ssh-tunnel install` registers a procd service there; `--user` is not available.

## Get started

**1. Install and start the service.**

```bash
ssh-tunnel install
ssh-tunnel start
```

This is the system-wide service. It asks for administrator rights, starts at boot, and offers to import keys from your `~/.ssh`. To run it as yourself without administrator rights, add `--user` to both commands (not on Windows or OpenWrt). [Which one should I pick?](#system-or-user-service)

**2. Open <http://127.0.0.1:2222>.**

If port 2222 was taken, the service chose another one; `ssh-tunnel status` prints the address.

**3. Add a server, then create a tunnel.** The web page guides you through both.

The same from the command line, for a PostgreSQL that only listens on the server itself:

```bash
ssh-tunnel remote add --name prod --host bastion.example.com --user deploy
ssh-tunnel tunnel add --name prod-pg --remote prod \
  --bind-port 15432 --target-host 127.0.0.1 --target-port 5432 --auto-start
ssh-tunnel tunnel list
```

`--auto-start` starts the tunnel right away and keeps it running. Once the state is `running`, connect to `127.0.0.1:15432`.

If the state is `error` because the key was rejected, the server does not know the service's key yet. For the system service, print the default key's public half and add that line to `~/.ssh/authorized_keys` of the login user on the server:

```bash
ssh-tunnel key pub system-default
```

**Publishing a local port** works the same way with `-R`. This opens port 8080 on the server and leads back to port 3000 on your machine:

```bash
ssh-tunnel tunnel add --name preview --remote prod --direction -R \
  --bind-addr 0.0.0.0 --bind-port 8080 \
  --target-host 127.0.0.1 --target-port 3000 --auto-start
```

For anyone but the server itself to reach port 8080, its `sshd_config` needs `GatewayPorts yes` or `clientspecified`.

## Upgrade and uninstall

`install` copies the program to a fixed place, so upgrading the package alone changes nothing. Run `update` with the new version afterwards:

```bash
brew upgrade ssh-tunnel-service
ssh-tunnel update
```

`update` shows both versions, asks, replaces the installed copy and restarts the service. Running tunnels drop briefly; auto-start ones reconnect. Add `--user` for a user service, `-y` to skip the question.

If `update` says it is already up to date although you just upgraded, your shell found the old copy first. Call the new one by its full path, for example `/opt/homebrew/bin/ssh-tunnel update`. With a downloaded archive, run `./ssh-tunnel update` from the extracted folder.

To remove the service:

```bash
ssh-tunnel stop
ssh-tunnel uninstall
```

This leaves the [data directory](#configuration-and-data) in place; delete it yourself if you no longer need the settings and keys.

## System or user service

| | System service (default) | User service (`--user`) |
| --- | --- | --- |
| Starts | at boot | when you log in ¹ |
| Needs administrator rights | to install, update, start, stop | never |
| Logs in with | a key you chose for the server, otherwise its own default key | a key you chose for the server, otherwise your usual ssh keys and agent |
| Available on | macOS, Linux, Windows, OpenWrt | macOS, Linux |

¹ On Linux, `sudo loginctl enable-linger "$USER"` starts it at boot.

The two are separate, each with its own servers, keys and tunnels. If you run both, see [choosing an instance](docs/instances.md).

A system service cannot use your ssh agent or `~/.ssh`. Give it a key when installing, or later:

```bash
ssh-tunnel key add --name deploy --source ~/.ssh/id_ed25519
ssh-tunnel remote update prod --key deploy
```

To try things without installing anything, `ssh-tunnel run` starts the service in the foreground as you.

## Common commands

| Task | Command |
| --- | --- |
| Is it running, and where? | `ssh-tunnel status` |
| List tunnels and their state | `ssh-tunnel tunnel list` |
| Start, stop, restart one | `ssh-tunnel tunnel start <name>` (`stop`, `restart`) |
| Change or rename one | `ssh-tunnel tunnel update <name> --bind-port 15433` (`--name <new>`) |
| Delete one (stop it first) | `ssh-tunnel tunnel rm <name>` |
| Servers and keys | `ssh-tunnel remote list`, `ssh-tunnel key list` |
| Live traffic, totals | `ssh-tunnel top`, `ssh-tunnel usage` |
| Follow the log | `ssh-tunnel tail` |

`status`, `top`, `usage` and all `list` commands accept `--json`. `ssh-tunnel <command> --help` lists every flag; the [full command reference](internal/skill/plugin/skills/ssh-tunnel/reference.md) also describes the JSON output.

## Traffic metering

To count traffic, the service passes each tunnel's connections through itself on this machine. This is on by default. ssh still encrypts everything that leaves the machine.

To let ssh hold the port directly, turn off "Measure traffic" for the tunnel in the web UI, or:

```bash
ssh-tunnel tunnel update prod-pg --direct
```

`--direct=false` turns it back on. [How metering works](docs/traffic.md)

## Configuration and data

Servers, keys and tunnels are managed through the web UI or the CLI. Do not edit them in `config.yaml`: the running service overwrites the file.

| | System service | User service, `ssh-tunnel run` |
| --- | --- | --- |
| Linux | `/etc/ssh-tunnel-service` | `~/.ssh-tunnel-service` |
| OpenWrt | `/etc/ssh-tunnel-service` | same directory, since you are root |
| macOS | `/Library/Application Support/ssh-tunnel-service` | `~/.ssh-tunnel-service` |
| Windows | `%ProgramData%\ssh-tunnel-service` | `%USERPROFILE%\.ssh-tunnel-service` |

The directory holds `config.yaml`, the API `token`, `known_hosts`, `keys/`, `logs/` and `data/traffic.json`. `--home <path>` or `SSH_TUNNEL_HOME` selects another one.

A few settings exist only in the `app:` section of `config.yaml`. Stop the service, edit, start it again. Before editing, `config path` prints the file that will open; check that it is in the right directory from the table above.

System service:

```bash
ssh-tunnel stop
sudo ssh-tunnel config path
sudo ssh-tunnel config edit
ssh-tunnel start
```

User service. Naming the directory makes sure a system service on the same machine is not picked instead:

```bash
ssh-tunnel stop --user
ssh-tunnel --home ~/.ssh-tunnel-service config path
ssh-tunnel --home ~/.ssh-tunnel-service config edit
ssh-tunnel start --user
```

| Setting | Meaning | Default |
| --- | --- | --- |
| `http_listen` | Address of the web UI and API | `127.0.0.1:2222` |
| `allowed_hosts` | Extra host names the web UI may be opened by | none |
| `ssh_host_key_policy` | `accept-new`: trust a new server once, refuse it if its key changes · `strict`: only servers already in `known_hosts` · `insecure`: no check | `accept-new` |
| `log_max_size_mb`, `log_max_backups`, `log_max_age_days`, `log_compress` | Log rotation | 20, 10, 14, `false` |
| `log_console` | Also print the log to the terminal | `false` |

On OpenWrt, leave out `sudo` in the commands above. Two more things matter on a router:

- **Storage.** Logs go to the router's flash and may grow to about 220 MB by default. On a small device, set `log_max_size_mb: 1` and `log_max_backups: 1`.
- **Firmware upgrades.** To keep your servers, keys and tunnels, add the line `/etc/ssh-tunnel-service/` to `/etc/sysupgrade.conf`. After the upgrade, set the program up again: install the OpenSSH client, download `ssh-tunnel`, then run its `install` and `start` commands.

## Security

- **Access.** The web UI and API listen on this machine only. Every API call needs the token, which the CLI and a browser opened at `localhost` or `127.0.0.1` on the same machine get by themselves. Anyone who can log in to the machine can therefore manage the tunnels.
- **Opening it from another device.** Set `http_listen` to `0.0.0.0:2222` or a LAN address. A browser on another device asks for the token once; copy it from the `token` file in the data directory. Traffic is plain HTTP, so do this only on a network you trust, or put an HTTPS reverse proxy with its own login in front.
- **Reverse proxies.** A browser that comes through a proxy is asked for the token as well, even if the proxy runs on this machine. The service recognises a proxy by a public host name or by headers such as `X-Forwarded-For`. One that sends a local `Host` and none of these headers looks like a local browser, and its visitors get in without the token. So always give the proxy its own login; HTTP Basic does not work for this, because the web UI needs the `Authorization` header for the token.
- **Host names.** The service answers to `localhost`, IP addresses and the host in `http_listen`. Add other names, such as `nas.local` or a proxy's public name, to `allowed_hosts`.
- **Keys.** Private keys are stored readable by the service's account only, and are never shown again.
- **Extra ssh options.** `ssh_options` accepts common connection, algorithm and forwarding options such as `ConnectTimeout`. Others are refused, and only the tunnel that uses them fails. [List of accepted options](docs/api.md#ssh_options)

## Troubleshooting

`ssh-tunnel tunnel list` shows the state; the tunnel's card in the web UI shows the cause and a fix. `ssh-tunnel tunnel list --json` contains the same text.

| What you see | What to do |
| --- | --- |
| The key was rejected | Add the key from `ssh-tunnel key pub <name>` to the server's `authorized_keys`, or choose another key for the server |
| It works with `ssh`, but not here | The system service does not use your own keys. See [System or user service](#system-or-user-service) |
| The server only accepts passwords | Set up a key login on the server |
| The server's identity changed | Find out why first. If it was reinstalled, remove its line from the file printed by `sudo ssh-tunnel config known-hosts-path` |
| The port is not available | Something else uses it; choose another `--bind-port` |
| A setting is not allowed | Edit the tunnel in the web UI, or remove its options with `ssh-tunnel tunnel update <name> --clear-ssh-options` |
| "host … is not allowed" in the browser | Open the page by IP address, or add the name to `allowed_hosts` |
| "no service is running" | `ssh-tunnel start`, then `ssh-tunnel status` |

## AI agents

The program includes a skill that teaches coding agents such as Claude Code and Codex to use this CLI:

```bash
ssh-tunnel skill install
```

It installs into every supported agent it finds; run it again after an upgrade, and without `sudo`. `ssh-tunnel skill install --help` covers single projects, other agents and `AGENTS.md`.

## Development

Building needs Go (version in `go.mod`), Node.js 22 and pnpm.

```bash
make build      # program with web UI, in build/bin/
make test
make run        # foreground, with its data in this folder
make ui-dev     # web UI dev server; proxies /api to port 2222
```

`go install` is not supported, and `ssh-tunnel install` needs a built program rather than `go run`. Further reading: [HTTP API](docs/api.md), [traffic metering](docs/traffic.md), [instances](docs/instances.md), architecture notes in [CLAUDE.md](CLAUDE.md).

Pushing a `v*` tag publishes a release: GitHub Actions runs GoReleaser, which builds the archives and updates the Homebrew formula.

## License

[MIT](LICENSE)
