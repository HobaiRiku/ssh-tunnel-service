# Choosing an instance

The system service, your user service (or `ssh-tunnel run`) and any instance started with `--home` can run at the same time. Each has its own data directory, servers, keys and tunnels. The CLI talks to one of them.

Every resource command prints the one it used to stderr, so JSON on stdout stays clean:

```text
[ssh-tunnel @ system · 127.0.0.1:2222]
```

## How the CLI picks one

The first match wins:

1. the `--home <path>` flag, for this command only
2. the `SSH_TUNNEL_HOME` environment variable
3. the instance saved with `connect`
4. automatic discovery: a running user instance, otherwise the system service

If the saved instance is not reachable, the CLI says so and falls back to discovery.

## Saving a choice

```bash
ssh-tunnel connect system          # the system service
ssh-tunnel connect user            # your user instance
ssh-tunnel connect /path/to/home   # an instance started with --home
ssh-tunnel connect                 # pick from a list
ssh-tunnel connect --show          # what is saved, and is it reachable
ssh-tunnel connect --clear         # back to automatic discovery
```

The choice is stored in `~/.ssh-tunnel-service/context.json`. `connect` checks that the target answers before saving it.

## Commands that do not use this choice

`install`, `uninstall`, `start`, `stop` and `update` act on the installed service: the system one, or yours with `--user`.

`config show`, `config edit`, `config path` and `config known-hosts-path` work on a data directory. Without `--home` that is your own; under `sudo` it is the system service's.

## Files

The [README](../README.md#configuration-and-data) lists the data directories. They are readable by their owner only, with one exception: on macOS the system service's directory belongs to the `admin` group, so administrators can read it and edit `config.yaml` without `sudo`. The token and private keys stay private there too.
