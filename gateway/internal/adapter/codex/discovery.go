package codex

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type CodexConfigInfo struct {
	Model          string
	Effort         string
	ApprovalPolicy string
	SandboxMode    string
	CodexCLIPath   string
}

func ResolveCodexHome(explicit string) string {
	if s := strings.TrimSpace(explicit); s != "" {
		return filepath.Clean(s)
	}
	if env := strings.TrimSpace(os.Getenv("CODEX_HOME")); env != "" {
		return filepath.Clean(env)
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Clean(filepath.Join(home, ".codex"))
	}
	return ""
}

// ParseCodexConfigToml extracts key top-level scalar settings from ~/.codex/config.toml.
func ParseCodexConfigToml(codexHome string) CodexConfigInfo {
	var info CodexConfigInfo
	if codexHome == "" {
		return info
	}
	f, err := os.Open(filepath.Join(codexHome, "config.toml"))
	if err != nil {
		return info
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	inSection := ""
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			inSection = strings.TrimSpace(line[1 : len(line)-1])
			continue
		}
		eq := strings.IndexByte(line, '=')
		if eq <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:eq])
		val := strings.TrimSpace(line[eq+1:])
		if idx := strings.Index(val, " #"); idx >= 0 {
			val = strings.TrimSpace(val[:idx])
		}
		if strings.HasPrefix(val, `"`) && strings.HasSuffix(val, `"`) {
			if unquoted, err := strconv.Unquote(val); err == nil {
				val = unquoted
			} else {
				val = strings.Trim(val, `"`)
			}
		} else {
			val = strings.Trim(val, `'`)
		}

		switch {
		case inSection == "" && key == "model":
			info.Model = val
		case inSection == "" && key == "model_reasoning_effort":
			info.Effort = val
		case inSection == "" && key == "approval_policy":
			info.ApprovalPolicy = val
		case inSection == "" && key == "sandbox_mode":
			info.SandboxMode = val
		case key == "CODEX_CLI_PATH":
			info.CodexCLIPath = val
		}
	}
	return info
}

// DiscoverCodexBinary locates codex.exe in strict priority order:
// explicit -> CONDUIT_CODEX_BIN -> PATH (codex) -> config.toml CODEX_CLI_PATH ->
// C:\Program Files\WindowsApps\OpenAI.Codex_*\app\resources\codex.exe.
func DiscoverCodexBinary(explicit, codexHome string) string {
	candidates := []string{
		strings.TrimSpace(explicit),
		strings.TrimSpace(os.Getenv("CONDUIT_CODEX_BIN")),
	}
	for _, c := range candidates {
		if c == "" {
			continue
		}
		if info, err := os.Stat(c); err == nil && !info.IsDir() {
			return filepath.Clean(c)
		}
		if p, err := exec.LookPath(c); err == nil {
			return filepath.Clean(p)
		}
	}

	for _, name := range []string{"codex", "codex.exe"} {
		if p, err := exec.LookPath(name); err == nil {
			return filepath.Clean(p)
		}
	}

	cfg := ParseCodexConfigToml(codexHome)
	if cfg.CodexCLIPath != "" {
		if info, err := os.Stat(cfg.CodexCLIPath); err == nil && !info.IsDir() {
			return filepath.Clean(cfg.CodexCLIPath)
		}
	}

	// Windows Store / MSIX OpenAI.Codex_* installation path.
	matches, err := filepath.Glob(`C:\Program Files\WindowsApps\OpenAI.Codex_*\app\resources\codex.exe`)
	if err == nil && len(matches) > 0 {
		sort.Strings(matches)
		return filepath.Clean(matches[len(matches)-1])
	}
	return ""
}
