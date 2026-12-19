# Conduit Zero-Trust Cloud Relay 部署指南（海外 VPS + 域名）

`conduit-relay` 是无状态、零数据库、零明文的 Go 单二进制盲转发中继：
- **所有真实 Agent、代码、聊天记录与私钥继续留在你的本地 Windows 桌面**；
- 手机 ↔ 桌面全程运行 `conduit.wire.v1` 端到端加密（Ed25519 + X25519 + ChaCha20-Poly1305），即使云服务器失陷也**无法读取明文或伪造指令**；
- Caddy 自动申请并续期 Let's Encrypt **TLS 1.3** 证书，仅放行 `/relay/host`、`/relay/client`、`/relay/data` 三个精确路径，其余一律返回 `404`。

---

## 三步上线

### 第 1 步：在本地桌面获取主机公钥标识
在本地 Windows 电脑运行：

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
# 编辑 .env，填入 CONDUIT_RELAY_DOMAIN 和第 1 步输出的 CONDUIT_RELAY_HOSTS
nano .env
docker compose up -d --build
```

查看运行状态：
```bash
docker compose logs -f
```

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
- 已在局域网配对过的手机，只要在局域网连一次开启了 `-relay-url` 的桌面端，就会通过加密信道自动同步公网中继地址，无需重新扫码。
- 在手机端「连接 / 设置」页可随时切换访问模式：**自动（默认）** / **仅局域网** / **仅公网**，顶栏会实时显示 `局域网直连` 或 `云端中继`。
