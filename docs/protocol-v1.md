# Conduit L1 Protocol Specification (v1)

> **Single Source of Truth**: `proto/conduit/v1/*.proto` (`package conduit.v1`)
> **CLI / URL Scheme**: `conduit` / `conduit://pair?v=1&data=<base64url>`
> **Transport**: Transport-agnostic framed messages over WebSocket (identical across Loopback / LAN / Tailscale / Phase 3 Zero-Knowledge Relay).

---

## 1. Design Principles

1. **Transport-Agnostic Wire Framing**: L1 (`WireEnvelope`) carries no assumptions about LAN, Tailscale, or Relay. Connectivity failover (`LOOPBACK -> LAN -> TAILSCALE -> RELAY`) happens transparently below L1.
2. **Canonical Spine + Capability Negotiation + Typed Extensions**:
   - First-class entities: `Session`, `SessionEvent`, `Approval`, `Command`.
   - Clients render interactive UI strictly from `Session.capabilities` (never hardcode `if agent == "antigravity"`).
   - Vendor-specific semantics use `ExtensionEvent` (`ext.<vendor>.*`) with optional `fallback_markdown` so generic clients degrade gracefully instead of dropping data or regressing to lowest-common-denominator plain text.
3. **Gateway-Authoritative Ordering & Persistence**:
   - The local Go Gateway assigns strictly monotonic `seq` (`uint64`, starting at `1`) per `session_id` and persists events in SQLite (WAL mode).
   - Clients never invent or reorder sequence numbers.
4. **Local-First Zero-Credential-Leakage Security**:
   - Upstream AI provider OAuth tokens / API keys NEVER leave the host machine.
   - All client↔host channels use mutual Ed25519 identity authentication + ephemeral X25519 + ChaCha20-Poly1305 AEAD frames above WebSocket.

---

## 2. Wire Framing & Lifecycle

Every WebSocket binary (or text, when `WIRE_ENCODING_PROTO_JSON` is negotiated) message carries one `WireEnvelope` (`v = 1`).

### Connection State Machine

```text
[TCP/WS Open]
   │
   ├─ First-time pairing ──▶ Client sends PairRequest
   │                         Server verifies ticket + HMAC + Ed25519 sig
   │                         Server replies PairResponse(accepted=true)
   │                         ──▶ Switch to EncryptedFrame (key_epoch=1, counter=1)
   │
   └─ Paired reconnect ────▶ Client sends ClientHello
                             Server verifies paired device + timestamp + Ed25519 sig
                             Server replies ServerHello(accepted=true)
                             ──▶ Switch to EncryptedFrame (key_epoch=1, counter=1)
```

### Liveness & Mobile Background Recovery
- Default heartbeat interval: `heartbeat_interval_ms = 15000` (15s). Either side sends `Ping(nonce, ts_ms)`; peer replies `Pong(nonce, ts_ms)`. Two missed intervals close the socket.
- On mobile foreground resume (`AppLifecycleState.resumed`), clients MUST NOT wait for a stale TCP error: immediately probe with `Ping` (short timeout ~2s) or reconnect and re-issue `AttachSession(after_seq = last_acked_seq)`.

---

## 3. Identity, Pairing & AEAD Encryption Spec

To guarantee byte-for-byte interoperability between Go (`gateway`) and Dart (`mobile`), all cryptographic transcripts use big-endian integers and explicit length-prefixing:

- Helper `lp(b) = uint32be(len(b)) || b`
- Helper `u32be(x)` = 4-byte unsigned big-endian; `u64be(x)` = 8-byte unsigned big-endian; `i64be(x)` = 8-byte signed big-endian.
- **Identities**:
  - Host and every Client each generate a persistent **Ed25519** keypair (stored in OS Keychain / Android Keystore on mobile; restricted host config file on desktop).
  - `host_id = lowercase_hex(SHA256(host_ed25519_pub)[0:16])` (32 ASCII chars).
  - `device_id = lowercase_hex(SHA256(device_ed25519_pub)[0:16])` (32 ASCII chars).

### 3.1 QR / Deep-Link Pairing (`conduit://pair`)
1. Gateway generates a single-use 32-byte `pairing_secret` (default TTL: 120s), builds `PairingTicket`, serializes it in protobuf binary, and encodes unpadded URL-safe Base64 into:
   `conduit://pair?v=1&data=<base64url_nopad>`
   - Real devices scan QR; emulators (e.g. MuMu) accept pasting this URI or launching via ADB deep link.
2. Client connects to the best reachable `HostEndpoint` and sends `PairRequest`:
   - `pair_client_transcript = "conduit-pair-v1" || lp(host_id) || lp(device_id) || device_ed25519_pub(32) || client_x25519_ephemeral_pub(32)`
   - `pairing_proof_hmac = HMAC-SHA256(key = pairing_secret, msg = pair_client_transcript)`
   - `client_signature = Ed25519.Sign(device_ed25519_priv, pair_client_transcript)`
3. Gateway verifies:
   - Ticket exists, is unused, and `now_ms <= expires_at_ms`.
   - `device_id` matches `device_ed25519_pub`.
   - `pairing_proof_hmac` matches in constant time.
   - `Ed25519.Verify(device_ed25519_pub, pair_client_transcript, client_signature)` succeeds.
4. Gateway persists `(device_id, device_name, platform, device_ed25519_pub)` in SQLite `paired_devices`, consumes the one-time ticket, generates `server_x25519_ephemeral`, and replies with `PairResponse`:
   - `pair_server_transcript = "conduit-pair-v1-srv" || pair_client_transcript || server_x25519_ephemeral_pub(32)`
   - `server_signature = Ed25519.Sign(host_ed25519_priv, pair_server_transcript)`
5. Client verifies `server_signature` against `PairingTicket.host_ed25519_pub`.
6. Both sides derive directional session keys:
   - `shared = X25519(my_ephemeral_priv, peer_ephemeral_pub)`
   - `salt = SHA256(pair_server_transcript)`
   - `c2s_key = HKDF-SHA256(ikm = shared, salt = salt, info = "conduit-v1-c2s", len = 32)`
   - `s2c_key = HKDF-SHA256(ikm = shared, salt = salt, info = "conduit-v1-s2c", len = 32)`

### 3.2 Authenticated Reconnect (`ClientHello` / `ServerHello`)
1. Client sends `ClientHello` with fresh `client_x25519_ephemeral_pub` (32B), `client_nonce` (24B), `ts_ms`:
   - `hello_client_transcript = "conduit-hello-v1" || lp(host_id) || lp(device_id) || u32be(protocol_version) || u32be(cipher_suite) || client_x25519_ephemeral_pub(32) || client_nonce(24) || i64be(ts_ms)`
   - `client_signature = Ed25519.Sign(device_ed25519_priv, hello_client_transcript)`
2. Gateway verifies `device_id` is paired and not revoked, `|now_ms - ts_ms| <= 300000` (5 min), and `client_signature` is valid.
3. Gateway replies `ServerHello` with `server_x25519_ephemeral_pub` (32B), `server_nonce` (24B):
   - `hello_server_transcript = "conduit-hello-v1-srv" || hello_client_transcript || server_x25519_ephemeral_pub(32) || server_nonce(24)`
   - `server_signature = Ed25519.Sign(host_ed25519_priv, hello_server_transcript)`
4. Both sides derive `c2s_key` and `s2c_key` using `salt = SHA256(hello_server_transcript)` and the same HKDF labels above.

### 3.3 Post-Handshake `EncryptedFrame` (RFC 8439 ChaCha20-Poly1305)
- `key_epoch`: starts at `1`.
- `counter`: starts at `1` independently per direction (`c2s` / `s2c`), strictly monotonic `+1` per frame. Receivers MUST reject any frame with `counter <= last_received_counter`.
- `nonce (12 bytes) = u32be(key_epoch) || u64be(counter)`.
- `AAD = "conduit-frame-v1" || lp(host_id) || lp(device_id) || u32be(key_epoch) || u64be(counter)`.
- `ciphertext = ChaCha20Poly1305.Seal(key, nonce, plaintext_wire_envelope_bytes, AAD)`.
- **Loopback Dev Escape Hatch**: `CIPHER_SUITE_NONE_LOOPBACK_DEV` is accepted ONLY when Gateway is explicitly started with `--allow-insecure-loopback` AND the peer IP is `127.0.0.1` / `::1`. Non-loopback connections MUST ALWAYS reject unencrypted frames.

---

## 4. Event Stream, `seq` Resume & Materialized Snapshots

### 4.1 Item-Based Timeline Model
Instead of dumping raw stdout, adapters normalize output into logical `Item`s (`markdown`, `thinking`, `tool_call`, `file_diff`, `terminal_output`, `artifact`, `subagent_spawn`, `system_notice`):
- `ItemStartedEvent` creates an active block (`status = IN_PROGRESS`).
- `ItemDeltaEvent` appends incremental text/terminal chunks. Gateway SHOULD **micro-batch** rapid token deltas over a 30–50ms window (`is_batched = true`) to protect mobile frame rate and battery.
- `ItemCompletedEvent` freezes the block (`status = COMPLETED | FAILED | CANCELLED`).
- **Payload Size Bounds**: Single events MUST stay lightweight (recommended cap: 64 KiB). Oversized command output, huge diffs, or binary artifacts are persisted in the Gateway Blob Store, flagged with `truncated = true` + `*_blob_id`, and fetched lazily via `FetchBlobRequest`.

### 4.2 Lossless Resume & Snapshot Compaction (`AttachSession`)
1. Client tracks durable `last_acked_seq` per `session_id` locally and sends `AttachSessionRequest(session_id, after_seq = N, max_replay_events = 500)`.
2. Gateway inspects `head_seq`:
   - **Delta Replay Path** (`after_seq > 0` and `head_seq - after_seq <= max_replay_events`, and not `prefer_snapshot`):
     - Replies `AttachSessionResponse(will_send_snapshot=false, replay_from_seq=N+1, replay_to_seq=head_seq)`.
     - Streams persisted `SessionEvent` records `(N+1 .. head_seq)`.
     - Sends `ReplayComplete(session_id, replay_to_seq = head_seq)`, then transitions seamlessly to live events `(head_seq+1 ..)` with zero gaps and zero duplicates.
   - **Snapshot Compaction Path** (`after_seq == 0` or `head_seq - after_seq > max_replay_events` or `prefer_snapshot == true`):
     - Replies `AttachSessionResponse(will_send_snapshot=true, replay_from_seq=snapshot_seq+1, replay_to_seq=head_seq)`.
     - Sends one `SessionSnapshot` where all `ItemDeltaEvent`s up to `snapshot_seq` are folded into finalized/current `Item`s plus active `pending_approvals`.
     - Streams trailing events `(snapshot_seq+1 .. head_seq)`, then `ReplayComplete`, then live tail.
3. Clients periodically send `EventAck(session_id, acked_seq)` for observability and replay metrics.

---

## 5. Idempotent Approval Finite-State Machine

Approvals are first-class CAS-versioned entities (`Approval`), strictly decoupled from chat text:

```text
                                 ┌──▶ APPROVED
                                 ├──▶ REJECTED
                                 ├──▶ MODIFIED (overwrite_args_json)
  [Create] ──▶ PENDING (v=1) ────┼──▶ DEFERRED_TO_DESKTOP
                                 ├──▶ TIMED_OUT
                                 └──▶ CANCELLED (e.g., resolved externally on desktop)
```

### Invariants & Race Protection
1. **Single-Transition Guarantee**: Transitions are atomic in SQLite and permitted ONLY from `APPROVAL_STATE_PENDING`. `version` increments on resolution (`1 -> 2`).
2. **Idempotent Command Deduplication**: Every `DecideApprovalRequest` travels inside `Command(cmd_id)`.
   - If the same `cmd_id` arrives again (mobile 5G retry), Gateway returns `DecideApprovalResponse(ok=true, idempotent_replay=true, conflict=false, approval=<cached>)` without re-triggering the adapter.
3. **Conflict Resolution**:
   - If a *different* `cmd_id` arrives after `Approval` already left `PENDING` (or `expected_version != current.version`), Gateway does NOT mutate state; it returns `DecideApprovalResponse(conflict=true, approval=<authoritative_state>)`.
4. **Broadcast Closure**:
   - Every resolution immediately appends and broadcasts `ApprovalResolvedEvent` to all attached clients so stale approval cards disappear instantly across devices (and Phase 3 push notifications can be collapsed/dismissed).
5. **Safe Timeout Default**:
   - Blocking hook adapters MUST set a bounded `expires_at_ms` shorter than the host tool's hook timeout and transition to `DEFERRED_TO_DESKTOP` or `TIMED_OUT` (safe fallback/reject), NEVER silently approving.

---

## 6. Capability Negotiation & Phase 1 Google Antigravity Adapter Boundary

### 6.1 Capability-Driven Client Rules
Mobile clients MUST inspect `Session.capabilities` before rendering actions:
- `interactive_approval == NONE` → Hide approval buttons; show read-only status notice.
- `approval_arg_overwrite == false` → Hide "Edit & Approve" action.
- `interrupt == NONE` → Disable/hide Stop button.
- `send_message == false` → Hide prompt composer for read-only attached sessions.

### 6.2 Compliant Phase 1 Google Antigravity Adapter Contract
The Phase 1 Antigravity Adapter strictly uses **officially documented surfaces only** (no probing or reverse-engineering of undocumented private RPCs or process memory):

| Surface | Official Mechanism | Mapped L1 Capability |
|---|---|---|
| **Desktop Session Discovery & Observation** | Lifecycle Hooks (`hooks.json`: `SessionStart`, `PreInvocation`, `PostToolUse`, `Stop`) invoking `conduit hook-shim` + incremental tail of documented `transcriptPath` (`transcript.jsonl`) & `artifactDirectoryPath` | `attach_existing_desktop_session = true`, `streaming_granularity = STEP`, `artifacts = true` |
| **Interactive Tool Approval** | Synchronous `PreToolUse` hook returning strict protojson (`allow` / `deny` / `ask` / `overwrite`) with pre-timeout fallback to `"ask"` | `interactive_approval = HOOK`, `approval_arg_overwrite = true` |
| **Managed Headless Sessions** | Official `agy -p "<prompt>" --output-format stream-json` managed inside OS process group / Windows Job Object | `create_session = true`, `send_message = true`, `streaming_granularity = TOKEN`, `interrupt = SIGINT` |
| **Desktop Session Metadata & Messaging** | Official Sidecar (`sidecar.json`) using platform-injected `agentapi` / `ConversationService` (`Create/List/Get/Update/DeleteConversation`) | `list_sessions`, `create_session`, `send_message` (when Sidecar active) |
| **Honest Phase 1 Limitations** | Non-tool desktop UI prompts (`ask_question` / Plan Proceed button), mid-turn cancel on externally started Desktop sessions, and mid-session model switching are NOT exposed by public APIs | Explicitly advertised as `interrupt = NONE` (attached), `model_switch_mid_session = false`; UI degrades honestly |

---

## 7. Reserved Extension Slots for Future Phases

Already reserved in `conduit.v1` so Phase 2–3 require **zero breaking proto changes**:
- `Session.parent_session_id` / `root_session_id` + `SubagentSpawnData` → Swarm / Subagent topology graph.
- `ArtifactData.rendered_svg_blob_id` → Gateway-side Mermaid SVG pre-rendering.
- `Approval.push_cipher_blob_b64` → Phase 3 Zero-Knowledge APNs/FCM push preview payload.
- `HostEndpoint` (`ENDPOINT_KIND_RELAY`) + `EncryptedFrame` → Phase 3 stateless E2EE Cloud Relay.
- `ExtensionEvent` + `InvokeExtensionRequest` → Vendor-specific controls without polluting core schema.
