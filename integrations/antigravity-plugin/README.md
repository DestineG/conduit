# Conduit Antigravity Sidecar & Plugin

This integration connects **Google Antigravity 2.0** to your local **Conduit E2EE Mobile Gateway** using strictly documented official surfaces:
- **Official Sidecar** (`~/.gemini/config/sidecars/conduit/sidecar.json`): runs `conduit.exe serve` with Antigravity-injected `ConversationService` (`List/Create/GetConversation`) + `agentapi send-message --as-user` so your phone sees the authoritative conversation list and can chat bi-directionally with desktop conversations.
- **Official Plugin Hooks** (`~/.gemini/config/plugins/conduit/plugin.json` + `hooks.json`): forwards `SessionStart`, `PreInvocation`, `PreToolUse`, `PostToolUse`, `Stop` to `conduit.exe hook-shim` for real-time mobile tool approvals with a safe pre-timeout fallback to desktop `ask`.
- **Standalone Graceful Degradation**: even when run directly from a terminal (outside Sidecar), `conduit.exe` automatically discovers local `~/.gemini/antigravity/brain/*` conversations (lazy-hydrated on open) and advertises honest read-only capabilities unless `agy` CLI is installed.

## Installed Local Paths

- Sidecar config: `C:\Users\six\.gemini\config\sidecars\conduit\sidecar.json`
- Plugin config: `C:\Users\six\.gemini\config\plugins\conduit\plugin.json` & `hooks.json`

## Enabling & Pairing

1. Open **Antigravity → Automations / Sidecars** and enable **Conduit Mobile Gateway**.
2. Verify Sidecar environment injection (booleans only, never prints tokens):
   ```powershell
   D:\Projects\tools\conduit\gateway\conduit.exe status
   ```
3. Pair your phone or MuMu emulator:
   - Terminal URI + ASCII QR: `conduit.exe pair`
   - High-res one-time browser SVG QR: `conduit.exe pair --web`
   - One-click MuMu ADB pairing: `conduit.exe pair --adb`
