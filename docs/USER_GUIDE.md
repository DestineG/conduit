# Conduit 使用教程

**Conduit** 是一款面向 AI 编程 Agent（如 **Antigravity**、**Codex**）的**局域网端到端加密（E2EE）手机伴侣**。
电脑端运行轻量网关 `conduit.exe`，手机端安装 Android App，两者在局域网内直连通信（不经过任何第三方公网服务器），即可在手机上随时查看进度、发指令、排队任务、传图传文件、切换模型与推理深度、审批操作并接收完成提醒。

---

## 一、准备工作

你需要准备两个文件（由发布者提供或自行构建）：
1. **电脑端网关**：`conduit.exe`（Windows，建议放到一个固定目录，例如 `D:\Tools\conduit\conduit.exe`）
2. **手机端安装包**：`app-release.apk`（Android 10+，推荐 Android 12+ 以获得完整通知与小组件体验）

> **网络前提**：电脑与手机处于**同一局域网**（连在同一路由器 / 公司或校园内网，手机能 Ping 通电脑局域网 IP 即可；不要求在同一个子网广播域）。

---

## 二、第一步：电脑端启动网关

下面提供 **两种启动方式**，二选一即可：

### 方式 A：接入 Antigravity 桌面端自动托管（推荐）

适合 Antigravity 用户，开启后随桌面端自动常驻运行，无需手动开黑框。

1. **查看电脑局域网 IP**
   打开 PowerShell 运行 `ipconfig`，记下正在使用的网卡的 **IPv4 地址**（例如 `192.168.1.50` 或 `172.27.0.80`）。

2. **创建 Sidecar 配置文件**
   新建文件：`C:\Users\<你的用户名>\.gemini\config\sidecars\conduit\sidecar.json`
   ```json
   {
     "display_name": "Conduit Mobile Gateway",
     "description": "Local E2EE gateway bridging Antigravity sessions to Conduit mobile app.",
     "command": "D:\\Tools\\conduit\\conduit.exe",
     "args": [
       "serve",
       "-addr", "0.0.0.0:18420",
       "-advertise-url", "ws://<你的电脑局域网IP>:18420/ws",
       "-adapters", "antigravity,codex"
     ],
     "restart_policy": "always"
   }
   ```
   > - 将 `command` 替换为你本机 `conduit.exe` 的实际路径（注意 JSON 里反斜杠需要双写 `\\`）。
   > - 若电脑未安装 Codex，可将 `-adapters` 改为 `"antigravity"`。

3. **（可选但强烈推荐）配置状态同步 Hook**
   用于更实时地同步桌面端运行状态与工具调用事件。新建文件：`C:\Users\<你的用户名>\.gemini\config\plugins\conduit\plugin.json`：
   ```json
   {
     "name": "conduit",
     "version": "1.0.0",
     "description": "Conduit mobile companion hooks"
   }
   ```
   再新建 `C:\Users\<你的用户名>\.gemini\config\plugins\conduit\hooks.json`（将其中的 `D:\\Tools\\conduit\\conduit.exe` 替换为你的实际路径）：
   ```json
   {
     "conduit-bridge": {
       "enabled": true,
       "SessionStart": [
         { "type": "command", "command": "D:\\Tools\\conduit\\conduit.exe hook-shim --adapter antigravity --event SessionStart --timeout 1500ms", "timeout": 3 }
       ],
       "PreInvocation": [
         { "type": "command", "command": "D:\\Tools\\conduit\\conduit.exe hook-shim --adapter antigravity --event PreInvocation --timeout 1500ms", "timeout": 3 }
       ],
       "PostToolUse": [
         {
           "matcher": "*",
           "hooks": [
             { "type": "command", "command": "D:\\Tools\\conduit\\conduit.exe hook-shim --adapter antigravity --event PostToolUse --timeout 1500ms", "timeout": 3 }
           ]
         }
       ],
       "Stop": [
         { "type": "command", "command": "D:\\Tools\\conduit\\conduit.exe hook-shim --adapter antigravity --event Stop --timeout 1500ms", "timeout": 3 }
       ]
     }
   }
   ```

4. **在 Antigravity 桌面端开启**
   打开 Antigravity 桌面端左侧 **Automations** 面板，将 **Conduit Mobile Gateway** 开关打开即可。

---

### 方式 B：命令行直接启动（适合快速试用或纯 Codex 用户）

打开 PowerShell 执行：
```powershell
D:\Tools\conduit\conduit.exe serve -addr 0.0.0.0:18420 -advertise-url ws://<你的电脑局域网IP>:18420/ws -adapters antigravity,codex
```
> 纯 Codex 用户把 `-adapters` 改为 `codex` 即可（需确保 `codex` 已在系统 `PATH` 中且已完成登录）。

---

### 放行 Windows 防火墙（首次使用必做）

如果手机与电脑通过局域网 Wi-Fi 连接，Windows 防火墙默认会拦截外部连入 `18420` 端口。在 PowerShell 运行一次内置放行命令（会弹出管理员 UAC 确认框）：

```powershell
D:\Tools\conduit\conduit.exe firewall enable
```

> - 该规则仅对 `conduit.exe` 程序本身开放局域网专用端口，安全可控。
> - 不再使用时，可随时运行 `conduit.exe firewall disable` 撤销规则。

---

## 三、第二步：手机端安装与首次配对

1. **安装 App**：将 `app-release.apk` 传到 Android 手机并安装。
2. **电脑端生成配对票据**：
   在电脑 PowerShell 运行：
   ```powershell
   D:\Tools\conduit\conduit.exe pair
   ```
   终端会同时打印：
   - **二维码**（推荐直接扫）
   - **10 位短码**（如 `8B018-7BSHP`）
   - **6 位一次性验证码**（60 秒有效，仅限局域网私有 IP）
   - **完整配对 URI**（`conduit://pair?v=1&data=...`）

3. **手机端完成配对**：
   打开手机上的 **Conduit**，进入底部 **「连接」** Tab：
   - **扫码连接（最简单）**：点击右上角 **「扫码」** 扫描电脑屏幕二维码（也支持点击扫码页相册图标直接识别截图中的二维码）；
   - **手动输入连接**：在输入框中直接粘贴配对 URI、10 位短码，或输入 `<电脑IP> <6位验证码>`（例如 `192.168.1.50 482910`），点击连接即可。

4. **自动重连**：
   首次配对会完成 Ed25519 身份绑定与 X25519 密钥协商。之后打开 App 会自动加密重连，无需再次配对。

---

## 四、第三步：核心功能上手

### 1. 会话列表（底部「会话」Tab）
- **极简顶栏**：
  - 左侧 `Conduit ●`：绿点表示已加密在线，点击标题可直达「连接」Tab；
  - 右侧 3 个高频图标：`🔍` 搜索会话、`📊` 全平台 Token 用量统计、`＋` 新建会话；
  - 下拉列表即可手动刷新。
- **智能分组**：
  顶部依次展示 **`⚡ 需要关注 / 运行中`** → **`📌 已置顶`** → **`🕒 最近活跃 Top 5`**，下方按 **`📁 项目`**、**`💬 对话`** 与 **`⚙ 后台 / 自动化`** 折叠归类（支持跨平台同工作区项目合并）。
- **会话管理**：
  长按任意会话卡片（或点击卡片右上角 `⋮`）可进行 **置顶 / 重命名 / 归档 / 删除**。

### 2. 对话详情页
- **发送与多条排队**：
  - 会话空闲时直接发送指令；
  - 会话运行中时，可点击 **「加入队列」** 连续排入多条消息（支持附带图片、文件和模型设置），系统会在上一轮结束后自动按序发出；
  - 点击队列中的 **「拉回编辑」**，会把文字、全部附件和模型/策略覆写**无损还原**回输入框，重新发送时自动复用已上传文件，无需重复上传。
- **斜杠命令（`/`）**：
  - 在输入框输入 `/` 自动弹出当前 Agent 支持的命令候选（如 `/goal`、`/plan`、`/swarm`、`/compact`）；
  - 按回车键直接选中第一条候选命令（候选关闭时回车正常换行）；
  - 已发出的有效命令会在消息气泡中以青色胶囊高亮显示。
- **模型、推理深度与上下文窗口**：
  - 点击输入栏底部的模型胶囊打开面板：
    - 顶部常驻展示当前会话的**上下文窗口占用、剩余量、缓存命中率与累计 Token**（每次打开及每轮回复后自动刷新）；
    - 下方点击任意模型原地展开唯一离散推理滑轨，可点击节点或左右滑动预览；
    - 确认好后点击右上角 **「应用」**（或 **「下轮应用」**）才会提交生效；点击外部遮罩或下滑直接放弃草稿。
- **多图 / 大文件上传与预览**：
  - 点击输入框左下角 `+` 可一次性多选最多 **9 张图片或任意大小文件**（256 KiB 分片流式上传，不限 20 MiB）；
  - **项目目录自动归档**：有工作区的会话会自动把上传附件存到 `<项目目录>/.conduit/inbox/YYYY-MM-DD/`，并静默写入 `.git/info/exclude`（不污染仓库 `.gitignore` 和 `git status`）；无工作区的独立对话回退存到 `~/.conduit/inbox/`；
  - **发前发后全屏暗黑预览**：待发条缩略图和已发气泡内的图片缩略图，点一下都能直接全屏暗黑预览（支持左右滑切、双指缩放、保存/分享）；
  - **回复文件预览与下载**：点击 AI 回复里的 `file:///` 链接、代码 Diff 或 Artifact，弹出暗黑菜单支持 **在线预览**（≤512 KiB 文本/代码带行号高亮、Markdown 渲染/源码切换、图片双指缩放）、**不限大小流式下载/分享到手机**、**引用到输入框** 和 **复制路径**。
- **多 Agent 协作（Swarm）与分支对话**：
  - 会话存在多 Agent 协作时，点击顶部协作图标或底部状态栏 **「查看协作 ›」**，可查看成员拓扑、倒序实时看板消息，并点击成员钻取子代理执行细节；
  - 存在分支对话 / Side Question 时，点击顶部 `🔀` 徽标可随时切换查看。

### 3. 系统设置与自动化（底部「设置」Tab）
- **自动化与后台任务**：查看本机已配置的 Automations / Sidecars 状态与最近执行日志，定时任务支持一键 **「立即执行」** 并直接跳转观战（启停定时计划与修改 Cron 请在电脑端操作，自身网关受保护不可误停）。
- **任务状态提醒**：开启后（Android 13+ 首次会自动请求通知权限），可在后台收到 **任务完成 / 等待审批（高优）/ 运行出错** 系统通知，点击通知直达对应会话；当正停留在目标会话前台时自动静默不打扰。
- **后台实时连接守护（可选）**：默认关闭（零后台耗电）；开启后将以低打扰静默常驻服务保持局域网 E2EE 连接，即使长时间锁屏也能秒收完成与审批通知。
- **列表显示**：切换按项目分组 / 平铺显示，以及开启/关闭「显示已归档会话」。

### 4. Android 桌面小组件
长按手机桌面空白处 → 添加小组件 → 搜索 **Conduit**，提供三种尺寸（均支持自由缩放适配）：
- **`2×2` 迷你状态卡**：显示主机在线状态、待审批角标与 1 条重点会话大卡；
- **`4×2` 快捷会话卡**：2 张宽敞圆角会话卡，拇指盲点不误触；
- **`4×4` 完整列表卡**：4–5 张宽敞会话卡（含官方配额余量行）。

点击小组件上的任意会话卡片会直接复用当前 App 任务栈热跳转进入该对话（不会在多任务管理器里分裂成两个窗口）。

---

## 五、常见问题（FAQ）

1. **手机扫码后一直显示「连接中」或「连接超时」？**
   - 确认电脑端已运行过 `conduit.exe firewall enable` 放行防火墙；
   - 确认 `-advertise-url` 里的 IP 是电脑当前的局域网 IP（笔记本切换 Wi-Fi 后 IP 可能变化）；
   - 如果手机和电脑在同一局域网但处于不同网段（如电脑有线 `172.27.0.x`、手机 Wi-Fi `172.27.95.x`），局域网自动发现广播不会跨网段，直接使用 **扫码** 或 **手动输入 IP + 6 位验证码** 即可正常直连。

2. **手机锁屏很久后，任务完成提醒有延迟？**
   - Conduit 采用纯局域网直连（无第三方云推送）。默认省电模式下，锁屏较久后 Android 系统（Doze）可能休眠后台连接；如需锁屏期间也保持实时秒级通知，可在 App **「设置」→ 开启「后台实时连接守护」**。

3. **后续有新版本时怎么升级？**
   - **电脑端**：关闭网关（在 Antigravity Automations 里关掉开关或停止命令行进程），覆盖替换 `conduit.exe` 后重新打开开关即可；
   - **手机端**：直接下载新版 `app-release.apk` 覆盖安装，原有配对记录与设置全部保留。
