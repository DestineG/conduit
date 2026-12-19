# Conduit Zero-Trust Cloud Relay 部署指南（海外 VPS + 域名）

`conduit-relay` 是无状态、零数据库、零明文的 Go 单二进制盲转发中继：
- **所有真实 Agent、代码、聊天记录与私钥继续留在你的本地 Windows 桌面**；
- 手机 ↔ 桌面全程运行 `conduit.wire.v1` 端到端加密（Ed25519 + X25519 + ChaCha20-Poly1305），即使云服务器失陷也**无法读取明文或伪造指令**；
- Caddy 自动申请并续期 Let's Encrypt **TLS 1.3** 证书，仅放行 `/relay/host`、`/relay/client`、`/relay/data` 三个精确路径，其余一律返回 `404`。

---

## 三步上线

### 第 1 步：在本地桌面获取主机公钥标识
全新配置请先运行 `conduit relay-info -init`，创建本地主机身份并输出公钥标识。已有配置可直接在本地 Windows 电脑运行：

```powershell
.\conduit.exe relay-info
```

输出形如：
```text
4d4abed2d085deb7a2c43f8aaff38c5b:<base64url_ed25519_pub>
```
（仅包含公开的 `host_id` 与公钥，不含任何私钥；如果有多台电脑共用一个 VPS，用英文逗号拼接即可。）

### 第 2 步：在海外 VPS 启动 `conduit-relay` + `Caddy`
1. 将你的域名 A 记录解析到 VPS 公网 IP，并确保防火墙放行 TCP `80` 和 `443`；
2. 在 VPS 上拉取仓库并进入 `deploy/relay` 目录：

```bash
cd deploy/relay
cp .env.example .env
# 填入 CONDUIT_RELAY_DOMAIN，保留默认的 CONDUIT_RELAY_HOSTS_FILE
nano .env
mkdir -p config
cp hosts.txt.example config/hosts.txt
# 每台电脑粘贴一行第 1 步的输出，行首不加 #
nano config/hosts.txt
docker compose up -d --build
```

查看运行状态：
```bash
docker compose logs -f
```

#### 网络与容量设置

如 Docker 网段与现有路由冲突，在 `.env` 中一起修改 `CONDUIT_RELAY_SUBNET` 和 `CONDUIT_RELAY_CADDY_IP`，例如 `172.31.0.0/24` 和 `172.31.0.2`。`CONDUIT_RELAY_TRUST_PROXY` 默认为 Caddy 地址加 `/32`（此例为 `172.31.0.2/32`）。若旧版 `.env` 显式设置了该变量，请删除或同步更新。只信任 Caddy 的单个地址，否则其他容器可能影响按来源 IP 限流。Caddy 通过服务名 `conduit-relay` 访问中继。修改 `CONDUIT_RELAY_PORT` 会同步调整两端的内部端口，除非另设 `CONDUIT_RELAY_UPSTREAM`。无需对外开放该端口。

`.env.example` 列出了可选参数和默认值。取消注释即可调整每秒连接速率（`CONDUIT_RELAY_IP_RATE`）、突发容量（`CONDUIT_RELAY_IP_BURST`）、活动连接和待连接上限。每台设备的上限不得超过每台主机的上限，主机上限不得超过全局上限。`PUMP` 参数按每条隧道的单个方向计算，字节速率单位为字节/秒。认证和反向拨号超时支持 `1ms` 到 `60s`，Pong 超时必须大于 Ping 间隔。命令行参数优先于环境变量，未指定时使用默认值。修改后运行 `docker compose config` 检查，再运行 `docker compose up -d`。中继无需执行 `-init`。

#### 后续增删桌面（无需重启）

编辑 VPS 上的 `./config/hosts.txt`，每行填写一组 `host_id:base64url_ed25519_pub`，也可用英文逗号分隔。空行和 `#` 注释会被忽略。请确保容器内的非 root 用户可读取该文件。

中继每 2 秒检查一次文件内容。保存后，新桌面可在下一次检查后连接，保留的桌面及其手机会话不中断。删除桌面会断开它的控制连接、取消等待中的拨号并关闭数据连接。Linux 上可执行 `docker compose kill -s SIGHUP conduit-relay` 立即重读。直接运行二进制时用 `-hosts-file /path/to/hosts.txt`，Windows 也支持轮询。

Compose 将整个 `./config` 目录只读挂载到 `/etc/conduit-relay`，这样即使用 `vim`、`sed -i` 或 `mv` 替换文件，容器也能看到新版本。建议先在同目录编辑临时文件，再用 `mv` 原子替换。**空文件有效，会撤销所有文件中的授权**，请避免先清空再写入。

启动时文件缺失、无法读取、条目格式错误、公钥与 ID 不匹配或 ID 重复都会导致启动失败。运行中遇到这些错误会保留上一份有效名单并记录日志，修复后自动重试。

#### 仅用环境变量

可跳过创建和编辑 `hosts.txt` 的步骤，在 `.env` 中清空 `CONDUIT_RELAY_HOSTS_FILE=`，将第 1 步的输出填入 `CONDUIT_RELAY_HOSTS`，多台用英文逗号分隔。已有的纯环境变量配置可继续使用。修改环境变量后运行 `docker compose up -d` 重建中继容器。两种来源也可同时使用，名单合并且主机 ID 不可重复，文件热更新不会撤销环境变量中的授权。

### 第 3 步：选择桌面端启动模式

- **模式一：纯局域网模式（默认，零云依赖）**
  ```powershell
  .\conduit.exe serve -addr 0.0.0.0:18420 -advertise-url ws://<局域网IP>:18420/ws -adapters antigravity,codex
  ```
- **模式二：局域网 + 公网双模（推荐：在家走局域网直连，出门自动切公网域名）**
  ```powershell
  .\conduit.exe serve -addr 0.0.0.0:18420 -advertise-url ws://<局域网IP>:18420/ws -relay-url wss://<你的域名> -adapters antigravity,codex
  ```
- **模式三：纯公网中继模式（不监听局域网端口，仅通过云端中继访问）**
  ```powershell
  .\conduit.exe serve -lan=false -relay-url wss://<你的域名> -adapters antigravity,codex
  ```

### 手机端使用
- **首次配对必须启用局域网。** 请先用模式二启动桌面端，在另一个终端运行 `conduit pair`，让手机在同一局域网内扫码或输入 PIN 完成配对，然后再用 `-lan=false` 重启。纯中继模式无法签发配对码或接收首次配对请求。
- 已在局域网配对过的手机，只要在局域网连一次开启了 `-relay-url` 的桌面端，就会通过加密信道自动同步公网中继地址，无需重新扫码。
- 在手机端「连接 / 设置」页可随时切换访问模式：**自动（默认）** / **仅局域网** / **仅公网**，顶栏会实时显示 `局域网直连` 或 `云端中继`。
