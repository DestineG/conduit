# Conduit

**Conduit** 是一款面向桌面端 AI 编程助手（**Antigravity** / **Codex**）的移动端远程控制与协作伴侣。  
所有代码、Agent 进程、会话记录与私钥始终保留在你自己的电脑上；你可以在手机上实时查看会话流、发送/插队/打断指令、审批敏感命令、切换账号与查看额度用量，以及预览或下载工作区文件。

---

## 核心特性

- **端到端加密（Zero-Trust E2EE）**：手机 ↔ 桌面全程运行 `conduit.wire.v1`（Ed25519 双向认证 + X25519 密钥交换 + ChaCha20-Poly1305 加密），即使使用自建云端中继，VPS 也无法看到任何明文或伪造指令。
- **三种访问模式**：
  - **纯局域网直连**（默认，零云依赖，支持 UDP 自动发现 + 扫码/PIN 配对）
  - **局域网 + 公网双模**（推荐：在家自动走局域网低延迟直连，出门自动切自建公网中继）
  - **纯公网中继**（不开放局域网端口，仅通过云端中继接入）
- **多 Agent 与多账号**：统一管理 Antigravity 与 Codex 会话、实时额度/用量统计、按会话或全局切换账号。
- **可靠消息队列与远程审批**：支持排队发送、打断发送（`INTERRUPT_AND_SEND`）、弱网防丢与 `NEEDS_CONFIRM` 保护，以及 Antigravity 命令执行的手机端远程审批。
- **文件预览与下载**：支持会话内附件/路径文件的在线预览、自动保存与系统分享，内置路径越界与敏感系统目录拦截。

---

## 系统架构与三大组件

源码全部位于本仓库中，部署时各组件运行在不同位置：

```text
[ Android App (mobile/) ]
        │
        ├── 局域网直连 (ws://<局域网IP>:18420/ws, E2EE)
        └── 公网加密穿透 (wss://<你的域名>/relay/..., TLS 1.3 + 内层 E2EE)
                        │
             [ 可选: 海外 VPS ]
             Caddy + conduit-relay (gateway/cmd/conduit-relay)
             无状态 / 零数据库 / 零明文 / hosts.txt 2秒热重载
                        │
             [ 你的本地桌面主机 ]
             conduit (gateway/cmd/conduit)
             ├── Antigravity Driver & Hook Bridge
             └── Codex Driver
```

| 组件 | 仓库路径 | 运行位置 | 说明 |
| --- | --- | --- | --- |
| **桌面网关 (`conduit`)** | `gateway/cmd/conduit` | **本地电脑** | 接管本机 Antigravity / Codex，提供局域网服务与中继反向连接 |
| **云端中继 (`conduit-relay`)** | `gateway/cmd/conduit-relay`<br>`deploy/relay/` | **自建 VPS（可选）** | 仅需公网访问时部署，本地电脑无需运行 |
| **Android 客户端** | `mobile/` | **Android 手机** | Flutter 客户端，GitHub Releases 自动发布正式签名 APK |

---

## 快速开始

### 1. 编译并启动本地桌面网关 (`conduit`)

环境要求：**Go 1.24+**。

```powershell
# 在仓库根目录编译桌面网关（几秒即可完成）
cd gateway
go build -o conduit.exe ./cmd/conduit    # Windows
# go build -o conduit ./cmd/conduit      # Linux / macOS
```

按你的场景选择一种启动方式：

- **模式一：纯局域网模式（默认，零云依赖）**
  ```powershell
  .\conduit.exe serve -addr 0.0.0.0:18420 -adapters antigravity,codex
  ```
  > 无需手填局域网 IP，`conduit` 会自动识别本机真实局域网网卡（自动过滤 Docker / WSL / Hyper-V / VPN 等虚拟网卡）并广播发现信号。多块物理网卡想固定 IP 时，可加 `-advertise-url ws://<本机局域网IP>:18420/ws`。

- **模式二：局域网 + 公网双模（推荐）**
  ```powershell
  .\conduit.exe serve -addr 0.0.0.0:18420 -relay-url wss://<你的域名> -adapters antigravity,codex
  ```
  > 只需填写解析到 VPS 的域名（强制 `wss://`），无需填写 VPS 的 IP。修改 `-relay-url` 后重启一次 `conduit` 即可生效。

- **模式三：纯公网中继模式（不监听局域网数据端口）**
  ```powershell
  .\conduit.exe serve -lan=false -relay-url wss://<你的域名> -adapters antigravity,codex
  ```

#### 后台常驻与 Antigravity 可选集成

`conduit` 本身是**完全独立的本地服务**，不依赖任何特定 Agent 启动——你可以用系统服务、Windows 任务计划、后台脚本或任意进程管理器常驻运行（即使不打开 Antigravity，Codex 也会照常工作）。

如果你使用 **Antigravity**，本仓库额外提供了两个**解耦的可选集成**（可用 `conduit init-plugin` 生成模板）：

1. **Antigravity Hook 适配（`hooks.json` + `plugin.json`，仅 Antigravity 供应商需要）**：
   - Codex 原生支持完整的 JSON-RPC 双向实时推送，无需任何插件；
   - Antigravity 目前只通过 Plugin Hooks 暴露实时生命周期与 `run_command` 审批拦截，因此安装 `hooks.json`（内部调用 `conduit hook-shim`）只是把 Antigravity 的事件和审批请求回推给独立运行的 `conduit`（若不装也能靠目录轮询工作，但无实时审批门控）。
2. **Antigravity Sidecar 托管（`sidecar.json`，纯可选进程守护）**：
   - 仅利用 Antigravity 自带的进程守护器（`restart_policy: always`）帮你自动拉起 `conduit`，省去手配 Windows 服务/开机脚本；如果你已用独立方式常驻 `conduit`，**完全不需要**配置 `sidecar.json`。

```powershell
# 预览将要生成的配置（可选）
.\conduit.exe init-plugin -dry-run

# 导出到指定目录（如需开启 Antigravity 命令审批门控，可附加 -enable-approval-gate）
.\conduit.exe init-plugin -out .\conduit-config
```

将需要的 `hooks.json` 与 `integrations/antigravity-plugin/plugin.json` 放入 `~/.gemini/config/plugins/conduit/`（若希望由 Antigravity 顺带托管进程，再将 `sidecar.json` 放入 `~/.gemini/config/sidecars/conduit/`）。详见 [integrations/antigravity-plugin/README.md](integrations/antigravity-plugin/README.md)。

---

### 2. 安装并配对 Android 客户端

1. 前往本仓库 **GitHub Releases** 页面下载最新正式签名包 `conduit-android-vX.Y.Z.apk` 并安装到手机。
2. 确保手机与电脑处于**同一局域网**，且桌面网关已启用局域网（模式一或模式二）。
3. 在电脑新开一个终端执行：
   ```powershell
   .\conduit.exe pair
   ```
4. 打开手机端 Conduit，扫描终端显示的二维码（或手动输入局域网地址与一次性 PIN）完成首次配对。

> **提示**：
> - 首次配对必须在局域网内完成（纯中继模式不支持签发或接收首次配对）。
> - 配对完成后，只要手机在局域网连过一次开启 `-relay-url` 的桌面端，公网中继地址就会通过加密信道自动同步到手机，出门后自动切换公网，无需重新扫码。

---

### 3. （可选）在海外 VPS 部署云端中继 (`conduit-relay`)

如果你希望在户外/蜂窝网络下通过自己的域名远程访问家里电脑，只需准备一台放行 `80/443` 端口的 VPS 和一个指向该 VPS 的域名：

1. **在本地电脑获取主机公钥标识**（仅含公开 `host_id` 与 Ed25519 公钥，不含私钥）：
   ```powershell
   .\conduit.exe relay-info -init
   # 输出形如：<host_id>:<base64url_ed25519_pub>
   ```
2. **在 VPS 启动 Caddy + `conduit-relay`**：
   ```bash
   cd deploy/relay
   cp .env.example .env
   # 编辑 .env，填入 CONDUIT_RELAY_DOMAIN=<你的域名>
   mkdir -p config
   cp hosts.txt.example config/hosts.txt
   # 将第 1 步输出粘贴到 config/hosts.txt（每台电脑一行，行首不加 #）
   docker compose up -d --build
   ```
3. **热重载主机白名单（无需重启 VPS）**：
   后续增删电脑，或把同一套中继分享给朋友接入他们自己的电脑时，直接编辑 VPS 上的 `deploy/relay/config/hosts.txt` 保存即可——`conduit-relay` 每 **2 秒**自动热重载生效，已连接的会话不会中断。

完整网络、限流、代理信任与容量调优参数请查阅 [deploy/relay/README.md](deploy/relay/README.md)。

---

## 日常使用与 CLI 命令速查

### 手机端常用功能
- **连接模式切换**：在 App「连接 / 设置」页可随时切换 **自动（默认） / 仅局域网 / 仅公网**，顶栏会实时显示当前通道（`局域网直连` 或 `云端中继`）。
- **消息与队列**：支持直接发送、排队发送、打断当前轮次立即发送；遇到弱网断连且状态不明确时会自动暂停队列并标记 `待确认`，防止重复执行或漏发。
- **审批与通知**：当桌面端触发敏感操作审批或轮次结束时，App 支持本地通知提醒与一键审批。

### 桌面端 `conduit` 子命令

| 命令 | 用途 |
| --- | --- |
| `conduit serve [flags]` | 启动本地桌面网关（默认监听 `:18420`，管理/Hook 端口独立隔离在 `127.0.0.1`） |
| `conduit pair` | 签发一次性配对二维码与 PIN |
| `conduit status` | 查看当前运行中网关的健康状态与已配对设备数 |
| `conduit devices` | 列出已配对手机，或使用 `conduit devices -revoke <device_id>` 立即吊销设备并踢断中继 |
| `conduit relay-info` | 只读打印 `host_id:public_key`（首次初始化加 `-init`） |
| `conduit init-plugin` | 生成 Antigravity Sidecar 与 Hooks 配置（加 `-dry-run` 仅预览） |
| `conduit hook-shim` | 供 Antigravity Hook 调用的轻量转发垫片 |

---

## 本地开发与构建

- **桌面端 / 中继测试与构建**：
  ```bash
  cd gateway
  go vet ./...
  go test ./...
  go build ./cmd/conduit
  go build ./cmd/conduit-relay
  ```
- **Mobile 静态检查与全量测试（含跨进程 E2E）**：
  ```bash
  cd mobile
  dart run tool/check_sizes.dart
  flutter analyze
  flutter test
  ```
- **Android 正式签名发布**：
  - **推荐（CI 自动发布）**：推送 `vX.Y.Z` 标签触发 `.github/workflows/android-release.yml`，自动跑完检查与测试、签名并发布至 GitHub Releases。
  - **本地编译正式版**：将签名 keystore 与 `mobile/android/key.properties`（已在 `.gitignore` 中忽略）放置到本地后执行：
    ```bash
    cd mobile
    flutter build apk --release --dart-define=APP_VERSION=3.6.1
    ```
    > Release 构建强制校验正式签名配置，缺少 `key.properties` 时会直接失败，不会回退到 debug 签名。
