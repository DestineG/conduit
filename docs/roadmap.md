# Conduit Bottom-Up Roadmap (Phase 0 → Phase 3)

> **Stack Locked**: Go (L2 Gateway) + Protobuf/Buf (`conduit.v1` L1 Contract) + Flutter (L3/L4 Cross-Platform Mobile)
> **First Real Agent**: Google Antigravity (strictly official documented surfaces)
> **Dev/QA Device Loop**: MuMu Android Emulator (Android 15 / `x86_64`, ADB `127.0.0.1:16448` + `adb reverse`)

---

## Phase 0 — L1 Protocol Contract & L2 Gateway Core (Foundation)

**Goal**: Lock the binary/JSON protocol, cryptographic transport, SQLite event log, and idempotent approval engine against a deterministic Mock Agent before touching any UI or third-party agent quirks.

### Deliverables
1. **L1 Contract (`proto/`)**:
   - `conduit/v1/{session,approval,event,command,envelope}.proto`
   - `buf.yaml` + `buf.gen.yaml` passing `buf lint` (STANDARD) and generating Go (`gateway/internal/gen/proto`) + Dart (`mobile/lib/gen/proto`).
   - `docs/protocol-v1.md` finalized as canonical crypto/framing spec.
2. **L2 Go Gateway Core (`gateway/`)**:
   - Embedded SQLite (WAL mode) persistence for `sessions`, `events` (monotonic `seq`), `approvals` (CAS `version`), `command_dedup` (`cmd_id`), `paired_devices`, and `blobs`.
   - `EventHub`: fan-out, 30–50ms `ItemDeltaEvent` micro-batching, `AttachSession` delta replay & `SessionSnapshot` compaction, `ReplayComplete` boundary markers.
   - `ApprovalEngine`: strict `PENDING -> terminal` state machine with `cmd_id` idempotency, conflict reporting, TTL expiration, and `ApprovalResolvedEvent` broadcast.
   - `Transport`: WebSocket server + Ed25519 identity + `conduit://pair` one-time ticket + X25519/HKDF/ChaCha20-Poly1305 `EncryptedFrame` + Ping/Pong liveness.
   - `MockAdapter`: programmable fake agent emitting streaming markdown, diffs, tool calls, subagent spawns, large truncated logs (blob fetch), and blocking approval requests.
   - `mockcli`: CLI harness exercising pairing, encrypted reconnect, forced disconnect replay, and concurrent approval races.

### Exit Gate (Must Pass Before Phase 1)
- `buf lint` and `buf generate` succeed cleanly with zero warnings.
- `go test -race ./...` passes unit + integration suites covering:
  - Forced WebSocket drop while MockAdapter emits 1,000 events → reconnect resumes with **0 missing and 0 duplicate `seq`**, and triggers `SessionSnapshot` cleanly when gap exceeds `max_replay_events`.
  - Concurrent duplicate `cmd_id` returns `idempotent_replay = true`; concurrent conflicting `cmd_id`s produce exactly 1 winner and N `conflict = true` responses.
  - Non-loopback plaintext connection is rejected; tampered AEAD ciphertext or replayed `counter` immediately closes the connection.

---

## Phase 1 — Compliant Antigravity Adapter & Flutter MVP on MuMu + LAN/Tailscale

**Goal**: Complete an end-to-end real coding workflow from mobile (verified continuously on MuMu Android Emulator and real phone over LAN / Tailscale).

### Deliverables
1. **Compliant Google Antigravity Adapter (`gateway/internal/adapter/antigravity/` + `integrations/antigravity-plugin/`)**:
   - `conduit hook-shim` subcommand wired into official `hooks.json` (`SessionStart`, `PreInvocation`, `PreToolUse`, `PostToolUse`, `Stop`).
   - `PreToolUse` blocking mobile approval bridge with safe pre-timeout `"ask"` fallback to desktop UI and `overwrite` argument editing support.
   - Incremental `transcript.jsonl` tailer + `artifactDirectoryPath` reader + workspace Git Diff extractor.
   - Managed headless session driver (`agy -p ... --output-format stream-json`) wrapped in Windows Job Object / Unix process group (`Setpgid`) for leak-free cancellation.
   - Optional official Sidecar (`sidecar.json`) bridge leveraging `agentapi` / `ConversationService`.
2. **Flutter Cross-Platform App (`mobile/`)**:
   - Core engine: Ed25519 + X25519 + ChaCha20-Poly1305 crypto (byte-compatible with Go), `flutter_secure_storage`, endpoint failover (`LOOPBACK` via `adb reverse` / `LAN` / `TAILSCALE`), `seq`-cursor resume engine on `AppLifecycleState.resumed`.
   - Pairing UX: QR scanner + **Paste `conduit://pair` URI** + **ADB Deep Link auto-pairing** (for MuMu & CI).
   - Core screens: Host/Session List (status & pending approval badges), Session Timeline (frozen-block streaming Markdown, collapsible thinking/tool cards, native unified Diff viewer, lazy blob fetch), Interactive Approval bottom sheet (Approve / Edit & Approve / Reject / Defer to Desktop), Prompt composer gated by `Capabilities`.
3. **MuMu Automated QA Loop (`scripts/` + `mobile/integration_test/`)**:
   - `adb reverse` setup script, automated `flutter test integration_test/` against `MockAdapter`, `adb screencap` visual verification, and `KEYCODE_HOME` / disconnect resume tests.

### Exit Gate
- Full E2E pass on MuMu emulator (`127.0.0.1:16448`) against MockAdapter AND against live Google Antigravity:
  - Send prompt / attach active session → observe live steps → background app 60s → resume with zero event loss → approve/reject a `PreToolUse` tool call from mobile → view resulting Diff/Artifact.
- Real phone over LAN Wi-Fi and Tailscale IP connects and resumes cleanly.

---

## Phase 2 — Multi-Agent Generalization & Rich Mobile UX

**Goal**: Prove L1/L2 is truly universal (zero agent-specific hardcoding in Flutter) and elevate mobile observability for multi-agent workflows.

### Deliverables
1. **Heterogeneous Adapters (Validating All 3 Driver Tiers)**:
   - **Generic ACP (Agent Client Protocol) Adapter**: unlocks OpenCode, Codex, and ACP-compatible harnesses via one driver.
   - **Claude Code Adapter**: managed `stream-json` + desktop Hook/JSONL shadow takeover.
   - **Generic PTY Fallback Adapter**: Windows `ConPTY` / Unix `pty` bounded terminal streaming + mobile quick-action keypad (`y` / `n` / `Ctrl+C`).
   - Out-of-process stdio Adapter RPC hook for community Python/TS adapters.
2. **L2 Enhancements**:
   - Persistent incremental Snapshot compaction & retention pruning in SQLite.
   - Gateway-side Mermaid-to-SVG pre-rendering (`ArtifactData.rendered_svg_blob_id`) so mobile renders crisp vector diagrams with zero WebView jank.
3. **Mobile UX Upgrades**:
   - Live Subagent / Swarm DAG Topology view powered by `parent_session_id` + `SubagentSpawnData`.
   - Multi-host switcher (e.g., Home Desktop + Work Laptop).
   - mDNS (`_conduit._tcp`) zero-config LAN discovery on physical devices.

### Exit Gate
- Single Flutter app simultaneously monitors and controls ≥ 2 structurally different agents (e.g., Antigravity + Claude Code / ACP / PTY) with **zero** `if (agent == ...)` UI branches.

---

## Phase 3 — Zero-Knowledge Public Relay, Push Approvals & Native OS Extensions

**Goal**: Seamless out-of-home mobility (no VPN/Tailscale required) with instant lock-screen awareness and approvals.

### Deliverables
1. **Stateless Zero-Knowledge E2EE Cloud Relay**:
   - Lightweight single-binary Go WS Relay routing opaque `EncryptedFrame` bytes by `host_id` / `device_id` (cannot decrypt payloads or inspect prompts/code).
   - Client automatic transport racing/fallback: `LAN -> Tailscale -> Relay` (optional embedded `tsnet` support in Gateway).
2. **Push Broker & Encrypted Actionable Notifications**:
   - Thin stateless Push Broker delivering APNs / FCM wakeups with `Approval.push_cipher_blob_b64`.
   - Native Swift **Notification Service Extension (NSE)** decrypting approval summaries locally within iOS's 24MB extension budget + lock-screen Approve/Reject quick actions + collapse-id revocation once resolved on desktop.
3. **Native OS Delight (SwiftUI + Kotlin)**:
   - iOS **Dynamic Island / Live Activities (ActivityKit)** & **Lock-Screen Widgets (WidgetKit)** showing active agent status & pending approvals.
   - Android Foreground Service ongoing progress notification + quick approval actions.

### Exit Gate
- With laptop on home Wi-Fi and phone on cellular 5G (Tailscale off), high-risk tool call triggers encrypted push within < 3s, user approves from lock screen, and live activity updates cleanly without exposing plaintext to Relay or Push Broker.
