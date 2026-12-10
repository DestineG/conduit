package antigravity

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

const sideQuestionCacheTTL = 15 * time.Second

var (
	sideQuestionIDRe    = regexp.MustCompile(`side_question_cascade_ids\s*:\s*"([^"]+)"`)
	sideQuestionTitleRe = regexp.MustCompile(`side_question_titles\s*:\s*\{\s*key\s*:\s*"([^"]+)"\s+value\s*:\s*"((?:\\.|[^"\\])*)"\s*\}`)
)

// SideQuestionInfo links a branch (/btw side question) conversation to its parent conversation.
type SideQuestionInfo struct {
	BranchID string
	ParentID string
	Title    string
}

// SideQuestionIndex caches branch relationships parsed from annotations/<parentID>.pbtxt.
type SideQuestionIndex struct {
	mu         sync.Mutex
	dir        string
	loadedAt   time.Time
	dirModTime time.Time
	byBranch   map[string]SideQuestionInfo
	byParent   map[string][]SideQuestionInfo
}

func NewSideQuestionIndex(annotationsDir string) *SideQuestionIndex {
	return &SideQuestionIndex{
		dir:      annotationsDir,
		byBranch: make(map[string]SideQuestionInfo),
		byParent: make(map[string][]SideQuestionInfo),
	}
}

// ParseSideQuestionsPbtxt parses side_question_cascade_ids and side_question_titles from a .pbtxt file.
func ParseSideQuestionsPbtxt(parentID string, raw []byte) []SideQuestionInfo {
	if parentID == "" || len(raw) == 0 {
		return nil
	}
	titles := make(map[string]string)
	for _, m := range sideQuestionTitleRe.FindAllSubmatch(raw, -1) {
		if len(m) < 3 {
			continue
		}
		key := string(m[1])
		val, err := strconv.Unquote(`"` + string(m[2]) + `"`)
		if err != nil {
			val = string(m[2])
		}
		titles[key] = strings.TrimSpace(val)
	}

	seen := make(map[string]bool)
	var out []SideQuestionInfo
	for _, m := range sideQuestionIDRe.FindAllSubmatch(raw, -1) {
		if len(m) < 2 {
			continue
		}
		bid := strings.TrimSpace(string(m[1]))
		if bid == "" || seen[bid] {
			continue
		}
		seen[bid] = true
		title := titles[bid]
		if title == "" {
			title = "Branch " + truncateRunes(bid, 8)
		}
		out = append(out, SideQuestionInfo{
			BranchID: bid,
			ParentID: parentID,
			Title:    title,
		})
	}
	return out
}

func (idx *SideQuestionIndex) refreshIfNeeded() {
	idx.mu.Lock()
	defer idx.mu.Unlock()

	if idx.dir == "" {
		return
	}
	info, err := os.Stat(idx.dir)
	if err != nil || !info.IsDir() {
		return
	}
	if !idx.loadedAt.IsZero() && time.Since(idx.loadedAt) < sideQuestionCacheTTL && info.ModTime().Equal(idx.dirModTime) {
		return
	}

	entries, err := os.ReadDir(idx.dir)
	if err != nil {
		return
	}

	byBranch := make(map[string]SideQuestionInfo)
	byParent := make(map[string][]SideQuestionInfo)
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".pbtxt") {
			continue
		}
		parentID := strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))
		raw, err := os.ReadFile(filepath.Join(idx.dir, e.Name()))
		if err != nil {
			continue
		}
		branches := ParseSideQuestionsPbtxt(parentID, raw)
		if len(branches) == 0 {
			continue
		}
		byParent[parentID] = branches
		for _, b := range branches {
			byBranch[b.BranchID] = b
		}
	}

	idx.byBranch = byBranch
	idx.byParent = byParent
	idx.dirModTime = info.ModTime()
	idx.loadedAt = time.Now()
}

func (idx *SideQuestionIndex) Invalidate() {
	if idx == nil {
		return
	}
	idx.mu.Lock()
	idx.loadedAt = time.Time{}
	idx.dirModTime = time.Time{}
	idx.mu.Unlock()
}

func (idx *SideQuestionIndex) LookupBranch(branchID string) (SideQuestionInfo, bool) {
	if idx == nil || branchID == "" {
		return SideQuestionInfo{}, false
	}
	idx.refreshIfNeeded()
	idx.mu.Lock()
	defer idx.mu.Unlock()
	b, ok := idx.byBranch[branchID]
	return b, ok
}

func (idx *SideQuestionIndex) BranchesForParent(parentID string) []SideQuestionInfo {
	if idx == nil || parentID == "" {
		return nil
	}
	idx.refreshIfNeeded()
	idx.mu.Lock()
	defer idx.mu.Unlock()
	src := idx.byParent[parentID]
	if len(src) == 0 {
		return nil
	}
	out := make([]SideQuestionInfo, len(src))
	copy(out, src)
	return out
}

func (idx *SideQuestionIndex) AllBranchIDs() map[string]struct{} {
	if idx == nil {
		return nil
	}
	idx.refreshIfNeeded()
	idx.mu.Lock()
	defer idx.mu.Unlock()
	out := make(map[string]struct{}, len(idx.byBranch))
	for k := range idx.byBranch {
		out[k] = struct{}{}
	}
	return out
}
