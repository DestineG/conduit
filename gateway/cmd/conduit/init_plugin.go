package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

func runInitPlugin(args []string) error { return generatePlugin(args, os.Stdout) }

func generatePlugin(args []string, output io.Writer) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	fs := flag.NewFlagSet("init-plugin", flag.ContinueOnError)
	dir, db := profileFlags(fs)
	out := fs.String("out", ".", "plugin directory")
	bin := fs.String("bin", exe, "Conduit executable")
	addr := fs.String("addr", "0.0.0.0:18420", "gateway listen address")
	adapters := fs.String("adapters", "antigravity,codex", "gateway adapters")
	lan := fs.Bool("lan", true, "enable LAN access")
	relay := fs.String("relay-url", "", "outbound relay origin")
	gate := fs.Bool("enable-approval-gate", false, "enable run_command approval hooks")
	dry := fs.Bool("dry-run", false, "print JSON without writing files")
	force := fs.Bool("force", false, "overwrite existing files")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if _, err := gatewayAddress(*addr, *lan, *relay); err != nil {
		return err
	}
	if strings.TrimSpace(*bin) == "" || parseAdapterSet(*adapters)["mock"] {
		return fmt.Errorf("provide a binary and production adapters")
	}
	var profile []string
	if *dir != "" {
		profile = append(profile, "-data-dir", *dir)
	}
	if *db != "" {
		profile = append(profile, "-db", *db)
	}
	serveArgs := []string{"serve", "-addr", *addr, "-adapters", *adapters}
	if !*lan {
		serveArgs = append(serveArgs, "-lan=false")
	}
	if *relay != "" {
		serveArgs = append(serveArgs, "-relay-url", *relay)
	}
	sidecar := map[string]any{
		"display_name":   "Conduit Mobile Gateway",
		"description":    "Local E2EE gateway bridging Antigravity sessions to Conduit mobile app.",
		"command":        *bin,
		"args":           append(serveArgs, profile...),
		"restart_policy": "always",
	}
	parts := append([]string{*bin, "hook-shim"}, profile...)
	for i, arg := range parts {
		parts[i], err = quoteCommandArg(arg)
		if err != nil {
			return err
		}
	}
	prefix := strings.Join(parts, " ") + " --adapter antigravity --event "
	hook := func(event, matcher string) []any {
		timeout, seconds := "1500ms", 3
		if event == "PreToolUse" {
			timeout, seconds = "85s", 90
		}
		commands := []any{map[string]any{"type": "command", "command": prefix + event + " --timeout " + timeout, "timeout": seconds}}
		if matcher != "" {
			return []any{map[string]any{"matcher": matcher, "hooks": commands}}
		}
		return commands
	}
	hooks := map[string]any{
		"conduit-bridge": map[string]any{
			"enabled":       true,
			"SessionStart":  hook("SessionStart", ""),
			"PreInvocation": hook("PreInvocation", ""),
			"PostToolUse":   hook("PostToolUse", "*"),
			"Stop":          hook("Stop", ""),
		},
		"conduit-approval-gate": map[string]any{"enabled": *gate, "PreToolUse": hook("PreToolUse", "run_command")},
	}
	files := map[string]any{"sidecar.json": sidecar, "hooks.json": hooks}
	if *dry {
		enc := json.NewEncoder(output)
		enc.SetIndent("", "  ")
		return enc.Encode(files)
	}
	if err := os.MkdirAll(*out, 0755); err != nil {
		return err
	}
	// Check both destinations before changing either file.
	for name := range files {
		path := filepath.Join(*out, name)
		info, err := os.Lstat(path)
		if err == nil {
			if !*force || !info.Mode().IsRegular() {
				return fmt.Errorf("refusing to overwrite %s (use -force for regular files)", path)
			}
		} else if !os.IsNotExist(err) {
			return err
		}
	}
	flags := os.O_WRONLY | os.O_CREATE | os.O_EXCL
	if *force {
		flags = os.O_WRONLY | os.O_CREATE | os.O_TRUNC
	}
	for name, data := range files {
		f, err := os.OpenFile(filepath.Join(*out, name), flags, 0644)
		if err != nil {
			return err
		}
		enc := json.NewEncoder(f)
		enc.SetIndent("", "  ")
		err = enc.Encode(data)
		closeErr := f.Close()
		if err != nil {
			return err
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return nil
}

// Sidecar arguments are an argv array. Hook commands are shell strings.
func quoteCommandArg(arg string) (string, error) {
	if strings.ContainsAny(arg, "\x00\r\n") {
		return "", fmt.Errorf("invalid hook command argument")
	}
	if arg != "" && strings.Trim(arg, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_./:-") == "" {
		return arg, nil
	}
	if runtime.GOOS == "windows" {
		if strings.ContainsAny(arg, "\"%!") {
			return "", fmt.Errorf("unsafe Windows command argument %q", arg)
		}
		// Double trailing backslashes so they cannot escape the closing quote.
		return "\"" + arg + strings.Repeat("\\", len(arg)-len(strings.TrimRight(arg, "\\"))) + "\"", nil
	}
	return "'" + strings.ReplaceAll(arg, "'", "'\\''") + "'", nil
}
