# Conduit for Antigravity

The sidecar starts the gateway. The plugin forwards lifecycle events and optionally requests mobile approval for `run_command`.

## Generate and install

1. Install the Conduit binary at a stable location. Run these commands in PowerShell, macOS Terminal or a Linux shell with `conduit` on PATH.

   ```sh
   conduit init-plugin -dry-run
   conduit init-plugin -out ./conduit-config
   ```

   The generator uses the running executable's absolute path. Use `-bin` to select another executable. The checked-in templates use `conduit` and require Antigravity to inherit PATH. Use `-force` to replace existing generated files.

2. Create the following directories under your home directory (`$HOME` in PowerShell and Unix shells).
   - Copy the generated `sidecar.json` to `~/.gemini/config/sidecars/conduit/`.
   - Copy the generated `hooks.json` and this repository's `plugin.json` to `~/.gemini/config/plugins/conduit/`.

3. Enable **Conduit Mobile Gateway** in Antigravity's Sidecars settings and enable the plugin. Run `conduit status` to check the gateway and `conduit pair` to display the pairing QR code.

## Options

The defaults enable LAN access on `0.0.0.0:18420` and the Antigravity and Codex adapters. Admin requests and hooks use a separate loopback port. For relay-only access add `-lan=false -relay-url wss://relay.example.org` with your own relay origin.

Use absolute paths with `-data-dir` and `-db` for custom profiles. The generator applies both options to the sidecar and every hook. Pass the same profile options to `status` and `pair`.

Approval gating is disabled by default. Add `-enable-approval-gate` to forward `PreToolUse` for `run_command` with an 85-second timeout. Other hooks use 1.5 seconds.
