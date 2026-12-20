package codex

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/procx"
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
	if env := strings.TrimSpace(os.Getenv("CODEX_HOME")); env != "" && filepath.IsAbs(env) && !isolatedHome(env) {
		return filepath.Clean(env)
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Clean(filepath.Join(home, ".codex"))
	}
	return ""
}

// ParseCodexConfigToml extracts key top-level scalar settings from CODEX_HOME/config.toml.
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
	if scanner.Err() != nil {
		return CodexConfigInfo{}
	}
	return info
}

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
		if p, err := procx.LookPath(c); err == nil {
			return filepath.Clean(p)
		}
	}
	for _, name := range []string{"codex", "codex.exe"} {
		if p, err := procx.LookPath(name); err == nil {
			return filepath.Clean(p)
		}
	}
	cfg := ParseCodexConfigToml(codexHome)
	if cfg.CodexCLIPath != "" {
		if info, err := os.Stat(cfg.CodexCLIPath); err == nil && !info.IsDir() {
			return filepath.Clean(cfg.CodexCLIPath)
		}
	}
	if runtime.GOOS != "windows" {
		return ""
	}
	var matches []string
	for _, root := range []string{os.Getenv("ProgramFiles"), os.Getenv("ProgramW6432")} {
		if root == "" {
			continue
		}
		found, _ := filepath.Glob(filepath.Join(root, "WindowsApps", "OpenAI.Codex_*", "app", "resources", "codex.exe"))
		matches = append(matches, found...)
	}
	if os.Getenv("ProgramFiles") == "" && os.Getenv("ProgramW6432") == "" {
		matches, _ = filepath.Glob(`C:\Program Files\WindowsApps\OpenAI.Codex_*\app\resources\codex.exe`)
	}
	sort.Slice(matches, func(i, j int) bool { return slices.Compare(packageVersion(matches[i]), packageVersion(matches[j])) > 0 })
	if len(matches) > 0 && len(packageVersion(matches[0])) > 0 {
		return matches[0]
	}
	return ""
}

func packageVersion(path string) []uint64 {
	_, s, _ := strings.Cut(path, "OpenAI.Codex_")
	version, _, _ := strings.Cut(s, "_")
	var v []uint64
	for _, part := range strings.Split(version, ".") {
		n, err := strconv.ParseUint(part, 10, 64)
		if err != nil {
			return nil
		}
		v = append(v, n)
	}
	return v
}

// RolloutMeta captures first-line session_meta fields from a Codex rollout-*.jsonl file.
type RolloutMeta struct {
	Path         string
	ThreadID     string
	Cwd          string
	ForkedFromID string

	CreatedAtMs    int64
	UpdatedAtMs    int64
	Title          string
	Kind           model.SessionKind
	ParentThreadID string
}

// FindRolloutByThreadID locates the newest rollout JSONL matching threadID under codexHome/sessions.
func FindRolloutByThreadID(codexHome, threadID string) (*RolloutMeta, error) {
	if codexHome == "" || threadID == "" {
		return nil, os.ErrNotExist
	}
	sessionsDir := filepath.Join(codexHome, "sessions")
	var found *RolloutMeta
	_ = filepath.WalkDir(sessionsDir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		name := d.Name()
		if !strings.HasSuffix(name, ".jsonl") || !strings.Contains(name, threadID) {
			return nil
		}
		meta, ok := ReadRolloutMeta(path)
		if ok && (meta.ThreadID == threadID || strings.Contains(name, threadID)) {
			found = meta
			return filepath.SkipAll
		}
		return nil
	})
	if found == nil {
		return nil, os.ErrNotExist
	}
	return found, nil
}

// ReadRolloutMeta parses the first session_meta line of a Codex rollout JSONL file.
func ReadRolloutMeta(path string) (*RolloutMeta, bool) {
	return readRolloutMeta(path, nil, true)
}

func readRolloutMeta(path string, index map[string]string, titles bool) (*RolloutMeta, bool) {
	f, err := os.Open(path)
	if err != nil {
		return nil, false
	}
	defer f.Close()

	st, _ := f.Stat()
	var mtimeMs int64
	if st != nil {
		mtimeMs = st.ModTime().UnixMilli()
	}

	sc := newJSONLines(f)
	for i := 0; i < 5 && sc.Scan(); i++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var env struct {
			Timestamp string `json:"timestamp"`
			Type      string `json:"type"`
			Payload   struct {
				ID           string          `json:"id"`
				Cwd          string          `json:"cwd"`
				Source       json.RawMessage `json:"source"`
				Parent       string          `json:"parent_thread_id"`
				ForkedFromID string          `json:"forked_from_id"`

				Timestamp string `json:"timestamp"`
			} `json:"payload"`
		}
		if json.Unmarshal([]byte(line), &env) != nil {
			continue
		}
		if env.Type == "session_meta" && env.Payload.ID != "" {
			createdMs := mtimeMs
			tsStr := env.Payload.Timestamp
			if tsStr == "" {
				tsStr = env.Timestamp
			}
			if t, err := time.Parse(time.RFC3339Nano, tsStr); err == nil {
				createdMs = t.UnixMilli()
			}
			kind, parent := classifyCodexSource(env.Payload.Source, env.Payload.Parent)
			title := index[env.Payload.ID]
			if titles && title == "" {
				title = firstRolloutMessage(sc)
			}
			return &RolloutMeta{
				Kind:           kind,
				ParentThreadID: parent,
				Title:          title,
				Path:           path,
				ThreadID:       env.Payload.ID,
				Cwd:            env.Payload.Cwd,
				ForkedFromID:   env.Payload.ForkedFromID,

				CreatedAtMs: createdMs,
				UpdatedAtMs: mtimeMs,
			}, true
		}
	}
	return nil, false
}

// ScanRolloutFiles performs a cold filesystem scan of codexHome/sessions/**/*.jsonl.
func ScanRolloutFiles(codexHome string, limit int) []RolloutMeta {
	return scanRolloutFiles(codexHome, limit, true)
}

// Activity and usage scans only need metadata, not the index or message bodies.
func scanRolloutFiles(codexHome string, limit int, titles bool) []RolloutMeta {
	return scanRecentRollouts(codexHome, limit, titles, 0, nil)
}

func scanRecentRollouts(codexHome string, limit int, titles bool, since int64, hot map[string]bool) []RolloutMeta {
	if codexHome == "" {
		return nil
	}
	sessionsDir := filepath.Join(codexHome, "sessions")
	type fileEntry struct {
		path  string
		mtime int64
	}
	var files []fileEntry
	_ = filepath.WalkDir(sessionsDir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if strings.HasSuffix(d.Name(), ".jsonl") {
			if info, iErr := d.Info(); iErr == nil && info.ModTime().UnixMilli() >= since {
				files = append(files, fileEntry{path: path, mtime: info.ModTime().UnixMilli()})
			}
		}
		return nil
	})
	sort.Slice(files, func(i, j int) bool { return files[i].mtime > files[j].mtime })
	if limit > 0 && len(files) > limit {
		selected := files[:0]
		idle := 0
		for _, f := range files {
			priority := false
			for id := range hot {
				if id != "" && strings.HasSuffix(f.path, id+".jsonl") {
					priority = true
					break
				}
			}
			if !priority {
				if idle >= limit {
					continue
				}
				idle++
			}
			selected = append(selected, f)
		}
		files = selected
	}
	var index map[string]string
	if titles {
		index = readSessionIndex(filepath.Join(codexHome, "session_index.jsonl"))
	}
	out := make([]RolloutMeta, 0, len(files))
	for _, fe := range files {
		if m, ok := readRolloutMeta(fe.path, index, titles); ok {
			out = append(out, *m)
		}
	}
	return out
}

func readSessionIndex(path string) map[string]string {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	index := map[string]string{}
	sc := newJSONLines(f)
	for sc.Scan() {
		var row struct {
			ID   string
			Name string `json:"thread_name"`
		}
		if json.Unmarshal(sc.Bytes(), &row) == nil && row.ID != "" {
			index[row.ID] = strings.TrimSpace(row.Name)
		}
	}
	if sc.err != nil {
		return nil
	}
	return index
}

func firstRolloutMessage(sc *jsonLines) string {
	for i := 0; i < 30 && sc.Scan(); i++ {
		var row struct {
			Type    string
			Payload struct {
				Type, Role, Message string
				Content             []struct{ Type, Text string }
			}
		}
		if json.Unmarshal(sc.Bytes(), &row) != nil {
			continue
		}
		p := row.Payload
		var text string
		switch {
		case row.Type == "event_msg" && p.Type == "user_message":
			text = p.Message
		case row.Type == "response_item" && p.Type == "message" && p.Role == "user":
			var parts []string
			for _, part := range p.Content {
				if part.Type == "input_text" || part.Type == "text" {
					parts = append(parts, part.Text)
				}
			}
			text = strings.Join(parts, " ")
		}
		text = strings.TrimSpace(text)
		if text != "" && !strings.HasPrefix(text, "<environment_context>") && !strings.HasPrefix(text, "# AGENTS.md instructions") && !strings.HasPrefix(text, "<permissions instructions>") {
			return cleanSingleLine(text, 80)
		}
	}
	return ""
}

// ReadSlice bounds memory even for arbitrarily large records. Return an empty
// record for a skipped line to preserve the original usage ledger line numbers.
type jsonLines struct {
	reader *bufio.Reader
	line   []byte
	err    error
}

func newJSONLines(r io.Reader) *jsonLines { return &jsonLines{reader: bufio.NewReaderSize(r, 64<<10)} }
func (s *jsonLines) Text() string         { return string(s.line) }
func (s *jsonLines) Bytes() []byte        { return s.line }
func (s *jsonLines) Scan() bool {
	s.line = s.line[:0]
	large := false
	for {
		part, err := s.reader.ReadSlice('\n')
		if len(s.line)+len(part) > 4<<20 {
			large = true
			s.line = nil
		}
		if !large {
			s.line = append(s.line, part...)
		}
		if err == bufio.ErrBufferFull {
			continue
		}
		if err == io.EOF {
			return large || len(s.line) > 0
		}
		s.err = err
		return err == nil
	}
}

func isolatedHome(home string) bool {
	for _, part := range strings.Split(filepath.ToSlash(home), "/") {
		if strings.HasSuffix(strings.ToLower(part), "-accounts") {
			return true
		}
	}
	return false
}
