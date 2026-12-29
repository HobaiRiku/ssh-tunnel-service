# ssh-tunnel-service

[English](README.md) · **简体中文**

让 SSH 端口转发一直在后台运行，用网页或命令行管理。

![概览页：上方是运行中隧道的实时地图，下方每条隧道一张卡片](docs/images/overview.zh-CN.png)

直接用 `ssh -L`、`ssh -R`，关掉终端或网络一断，转发就没了。ssh-tunnel-service 把它们作为服务来运行：断线自动重连，重启电脑后自动恢复，连不上时用大白话告诉你原因。

## 能做什么

- **访问远程服务**（`-L`）：服务器后面的数据库、内部网页，像在本机一样打开。
- **发布本机服务**（`-R`）：让别人通过一台公网服务器访问你本机的开发服务。
- **保持连接**：设为自动启动的隧道，断线会重连，服务启动时也会一起启动。
- **说明失败原因**：密钥被拒、服务器不受信任、端口被占用，都会给出对应的处理办法。
- **统计流量**：每条隧道的实时速度，以及今日、本月和累计流量。
- **多种用法**：网页（中英文、深浅色、适配手机）、可输出 JSON 的命令行、HTTP API，以及给 AI 编程助手用的 skill。

它调用你机器上已有的 `ssh` 程序，并且只支持密钥登录。只接受密码的服务器无法使用。

## 安装

需要先有 OpenSSH 客户端（运行 `ssh -V` 能看到版本号）。macOS、多数 Linux 发行版和较新的 Windows 都自带。

**Homebrew（macOS、Linux）**

```bash
brew install HobaiRiku/tap/ssh-tunnel-service
```

**Linux、macOS 安装包**

从[发布页](https://github.com/HobaiRiku/ssh-tunnel-service/releases)下载对应平台的压缩包，然后：

```bash
tar -xzf ssh-tunnel-service_*_linux_amd64.tar.gz
./ssh-tunnel version
```

不需要手动把它复制到别处，下一节的 `install` 会处理。

**Windows**

下载 `windows` 压缩包，在 PowerShell 中运行：

```powershell
Expand-Archive .\ssh-tunnel-service_*_windows_amd64.zip -DestinationPath .\ssh-tunnel-service
.\ssh-tunnel-service\ssh-tunnel.exe version
```

**OpenWrt**

下载与路由器 CPU 对应的 Linux 压缩包（`arm64`、`armv7`、`mips`、`mipsle` 等），并安装 OpenSSH 客户端，例如 `openssh-client` 软件包。`ssh-tunnel install` 会注册为 procd 服务，不支持 `--user`。

## 快速开始

**1. 安装并启动服务。**

```bash
ssh-tunnel install
ssh-tunnel start
```

这样装的是系统服务：需要管理员权限，开机自动启动，安装时可以选择导入 `~/.ssh` 里的密钥。如果想以自己的身份运行、不用管理员权限，两条命令都加上 `--user`（Windows 和 OpenWrt 不支持）。[该选哪一种？](#系统服务还是用户服务)

**2. 打开 <http://127.0.0.1:2222>。**

如果 2222 端口已被占用，服务会换一个端口，用 `ssh-tunnel status` 可以查看地址。

**3. 添加服务器，再新建隧道。** 网页上都有引导。

也可以用命令行完成。以一个只监听服务器本机的 PostgreSQL 为例：

```bash
ssh-tunnel remote add --name prod --host bastion.example.com --user deploy
ssh-tunnel tunnel add --name prod-pg --remote prod \
  --bind-port 15432 --target-host 127.0.0.1 --target-port 5432 --auto-start
ssh-tunnel tunnel list
```

`--auto-start` 会立即启动隧道并保持运行。状态变成 `running` 后，连接 `127.0.0.1:15432` 即可。

如果状态是 `error`，原因是密钥被拒绝，说明服务器还不认识这个服务的密钥。使用系统服务时，打印默认密钥的公钥，把这一行加到服务器上登录用户的 `~/.ssh/authorized_keys` 中：

```bash
ssh-tunnel key pub system-default
```

**发布本机端口**用 `-R`，做法相同。下面的命令在服务器上打开 8080 端口，连回本机的 3000 端口：

```bash
ssh-tunnel tunnel add --name preview --remote prod --direction -R \
  --bind-addr 0.0.0.0 --bind-port 8080 \
  --target-host 127.0.0.1 --target-port 3000 --auto-start
```

要让服务器以外的人也能访问 8080 端口，服务器的 `sshd_config` 需要设置 `GatewayPorts yes` 或 `clientspecified`。

## 升级与卸载

`install` 会把程序复制到固定位置，所以只升级软件包不会生效，还要用新版本运行一次 `update`：

```bash
brew upgrade ssh-tunnel-service
ssh-tunnel update
```

`update` 会显示新旧版本，确认后替换已安装的程序并重启服务。运行中的隧道会短暂断开，自动启动的隧道会重新连上。用户服务请加 `--user`；加 `-y` 可以跳过确认。

如果刚升级完，`update` 却提示已是最新，说明终端先找到了旧程序。请用完整路径运行新程序，例如 `/opt/homebrew/bin/ssh-tunnel update`。如果用的是下载的压缩包，在解压目录中运行 `./ssh-tunnel update`。

卸载服务：

```bash
ssh-tunnel stop
ssh-tunnel uninstall
```

[数据目录](#配置与数据)会保留。如果不再需要其中的设置和密钥，请自行删除。

## 系统服务还是用户服务

| | 系统服务（默认） | 用户服务（`--user`） |
| --- | --- | --- |
| 何时启动 | 开机时 | 你登录时 ¹ |
| 管理员权限 | 安装、更新、启动、停止时需要 | 不需要 |
| 用什么登录服务器 | 你为服务器指定的密钥，没有指定则用服务自己的默认密钥 | 你为服务器指定的密钥，没有指定则用你平时的 ssh 密钥和 agent |
| 支持的平台 | macOS、Linux、Windows、OpenWrt | macOS、Linux |

¹ 在 Linux 上运行 `sudo loginctl enable-linger "$USER"` 后，可以开机启动。

两者互相独立，各有各的服务器、密钥和隧道。如果同时运行，请看[选择实例](docs/instances.md)（英文）。

系统服务用不了你的 ssh agent 和 `~/.ssh`。可以在安装时导入密钥，也可以之后再添加：

```bash
ssh-tunnel key add --name deploy --source ~/.ssh/id_ed25519
ssh-tunnel remote update prod --key deploy
```

只想先试试、不想安装的话，`ssh-tunnel run` 会以你的身份在前台运行服务。

## 常用命令

| 想做的事 | 命令 |
| --- | --- |
| 查看服务是否运行、地址是什么 | `ssh-tunnel status` |
| 列出隧道及状态 | `ssh-tunnel tunnel list` |
| 启动、停止、重启某条隧道 | `ssh-tunnel tunnel start <名称>`（`stop`、`restart`） |
| 修改或改名 | `ssh-tunnel tunnel update <名称> --bind-port 15433`（`--name <新名称>`） |
| 删除（先停止） | `ssh-tunnel tunnel rm <名称>` |
| 查看服务器和密钥 | `ssh-tunnel remote list`、`ssh-tunnel key list` |
| 实时流量、累计流量 | `ssh-tunnel top`、`ssh-tunnel usage` |
| 查看日志 | `ssh-tunnel tail` |

`status`、`top`、`usage` 和所有 `list` 命令都支持 `--json`。`ssh-tunnel <命令> --help` 会列出全部参数；[完整命令参考](internal/skill/plugin/skills/ssh-tunnel/reference.md)（英文）还说明了 JSON 输出的格式。

## 流量统计

为了统计流量，隧道的连接会先经过本机上的服务再交给 ssh，默认开启。离开本机的数据仍然全部由 ssh 加密。

如果想让 ssh 直接占用端口，可以在网页里关闭该隧道的“统计流量”，或者运行：

```bash
ssh-tunnel tunnel update prod-pg --direct
```

用 `--direct=false` 可以重新开启。[统计原理](docs/traffic.md)（英文）

## 配置与数据

服务器、密钥和隧道请通过网页或命令行管理，不要直接改 `config.yaml`，运行中的服务会覆盖这个文件。

| | 系统服务 | 用户服务、`ssh-tunnel run` |
| --- | --- | --- |
| Linux | `/etc/ssh-tunnel-service` | `~/.ssh-tunnel-service` |
| OpenWrt | `/etc/ssh-tunnel-service` | 同一目录，因为以 root 运行 |
| macOS | `/Library/Application Support/ssh-tunnel-service` | `~/.ssh-tunnel-service` |
| Windows | `%ProgramData%\ssh-tunnel-service` | `%USERPROFILE%\.ssh-tunnel-service` |

目录中有 `config.yaml`、API 令牌 `token`、`known_hosts`、`keys/`、`logs/` 和 `data/traffic.json`。用 `--home <路径>` 或 `SSH_TUNNEL_HOME` 可以指定其他目录。

少数设置只能在 `config.yaml` 的 `app:` 部分修改。请先停止服务，改完再启动。编辑前先用 `config path` 查看将要打开的文件，确认它在上表中对应的目录里。

系统服务：

```bash
ssh-tunnel stop
sudo ssh-tunnel config path
sudo ssh-tunnel config edit
ssh-tunnel start
```

用户服务。这里写明目录，以免同一台机器上还有系统服务时改错文件：

```bash
ssh-tunnel stop --user
ssh-tunnel --home ~/.ssh-tunnel-service config path
ssh-tunnel --home ~/.ssh-tunnel-service config edit
ssh-tunnel start --user
```

| 设置 | 含义 | 默认值 |
| --- | --- | --- |
| `http_listen` | 网页和 API 的监听地址 | `127.0.0.1:2222` |
| `allowed_hosts` | 允许用来打开网页的其他主机名 | 无 |
| `ssh_host_key_policy` | `accept-new`：首次连接时信任新服务器，之后密钥变化就拒绝 · `strict`：只信任 `known_hosts` 中已有的服务器 · `insecure`：不检查 | `accept-new` |
| `log_max_size_mb`、`log_max_backups`、`log_max_age_days`、`log_compress` | 日志轮转 | 20、10、14、`false` |
| `log_console` | 同时把日志输出到终端 | `false` |

在 OpenWrt 上，上面的命令不需要 `sudo`。路由器上还有两点要注意：

- **存储空间。** 日志写在路由器的闪存里，按默认设置最多会占约 220 MB。空间小的设备，请设置 `log_max_size_mb: 1` 和 `log_max_backups: 1`。
- **升级固件。** 要保留服务器、密钥和隧道，请在 `/etc/sysupgrade.conf` 中加一行 `/etc/ssh-tunnel-service/`。升级后需要重新安装程序：装好 OpenSSH 客户端，下载 `ssh-tunnel`，再运行它的 `install` 和 `start` 命令。

## 安全

- **访问范围。** 网页和 API 默认只监听本机。每次调用 API 都需要令牌，命令行，以及在同一台机器上用 `localhost` 或 `127.0.0.1` 打开的网页，会自动获取。因此，能登录这台机器的人都能管理隧道。
- **从其他设备打开。** 把 `http_listen` 设为 `0.0.0.0:2222` 或局域网地址。其他设备上的浏览器会要求输入一次令牌，令牌在数据目录的 `token` 文件中。传输使用未加密的 HTTP，所以只应在可信的网络中这样做，或者在前面加一个带登录验证的 HTTPS 反向代理。
- **反向代理。** 经过代理打开网页的浏览器同样需要输入令牌，代理和服务在同一台机器上也一样。服务通过公开域名或 `X-Forwarded-For` 之类的请求头识别代理。如果代理把 `Host` 改成本机地址，又不加这些请求头，服务会把它当成本机浏览器，访问者不需要令牌就能进入。因此，代理必须自带登录验证。不能用 HTTP Basic，因为网页要用 `Authorization` 请求头传递令牌。
- **主机名。** 服务接受 `localhost`、IP 地址和 `http_listen` 中的主机名。其他名称，例如 `nas.local` 或反向代理的公开域名，需要加到 `allowed_hosts`。
- **密钥。** 私钥保存后只有运行服务的账号能读取，也不会再次显示。
- **额外的 ssh 选项。** `ssh_options` 接受常用的连接、算法和转发选项，例如 `ConnectTimeout`。其他选项会被拒绝，而且只影响使用它的那条隧道。[可用选项](docs/api.md#ssh_options)（英文）

## 排查问题

`ssh-tunnel tunnel list` 显示状态，网页上的隧道卡片会说明原因和解决办法，`ssh-tunnel tunnel list --json` 里也有同样的说明。

| 现象 | 处理办法 |
| --- | --- |
| 密钥被拒绝 | 把 `ssh-tunnel key pub <名称>` 输出的公钥加到服务器的 `authorized_keys`，或者为服务器换一个密钥 |
| 直接用 `ssh` 能连，这里不行 | 系统服务不会使用你自己的密钥，见[系统服务还是用户服务](#系统服务还是用户服务) |
| 服务器只接受密码 | 在服务器上配置密钥登录 |
| 服务器的身份变了 | 先弄清原因。如果确实重装过，从 `sudo ssh-tunnel config known-hosts-path` 给出的文件中删掉对应的行 |
| 端口不可用 | 端口已被其他程序占用，换一个 `--bind-port` |
| 有不允许的设置 | 在网页中编辑隧道，或用 `ssh-tunnel tunnel update <名称> --clear-ssh-options` 清除额外选项 |
| 浏览器提示 “host … is not allowed” | 改用 IP 地址打开，或把主机名加到 `allowed_hosts` |
| 提示 “no service is running” | 运行 `ssh-tunnel start`，再用 `ssh-tunnel status` 查看 |

## AI 编程助手

程序自带一个 skill，教 Claude Code、Codex 等编程助手使用这个命令行：

```bash
ssh-tunnel skill install
```

它会装到所有检测到的助手中。升级后请重新运行一次，不要加 `sudo`。只装到单个项目、其他助手或 `AGENTS.md` 的方法，见 `ssh-tunnel skill install --help`。

## 开发

构建需要 Go（版本见 `go.mod`）、Node.js 22 和 pnpm。

```bash
make build      # 构建带网页的程序，输出到 build/bin/
make test
make run        # 前台运行，数据放在当前目录
make ui-dev     # 网页开发服务器，/api 转发到 2222 端口
```

不支持 `go install`；`ssh-tunnel install` 也需要用构建好的程序运行，不能用 `go run`。更多资料（英文）：[HTTP API](docs/api.md)、[流量统计](docs/traffic.md)、[实例](docs/instances.md)，以及 [CLAUDE.md](CLAUDE.md) 中的架构说明。

推送 `v*` 标签即可发布新版本：GitHub Actions 会运行 GoReleaser，构建压缩包并更新 Homebrew。

## 许可证

[MIT](LICENSE)
