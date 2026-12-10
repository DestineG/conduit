package antigravity

import (
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const projectCacheTTL = 15 * time.Second

// ProjectInfo summarizes one Antigravity project from ~/.gemini/config/projects/*.json.
type ProjectInfo struct {
	ID            string
	Name          string
	WorkspacePath string
	IsBackground  bool
}

type projectCache struct {
	mu          sync.Mutex
	dir         string
	loadedAt    time.Time
	dirModTime  time.Time
	projectsByID map[string]ProjectInfo
}

func newProjectCache(projectsDir string) *projectCache {
	return &projectCache{
		dir:          projectsDir,
		projectsByID: make(map[string]ProjectInfo),
	}
}

func (c *projectCache) Get(projectID string) (ProjectInfo, bool) {
	if projectID == "" || c.dir == "" {
		return ProjectInfo{}, false
	}
	c.refreshIfNeeded()
	c.mu.Lock()
	defer c.mu.Unlock()
	p, ok := c.projectsByID[projectID]
	return p, ok
}

func (c *projectCache) AllWorkspacePaths() []string {
	if c == nil || c.dir == "" {
		return nil
	}
	c.refreshIfNeeded()
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]string, 0, len(c.projectsByID))
	for _, p := range c.projectsByID {
		if strings.TrimSpace(p.WorkspacePath) != "" {
			out = append(out, p.WorkspacePath)
		}
	}
	return out
}

// ListWorkspaceRoots implements adapter.WorkspaceRootsProvider.
func (a *Adapter) ListWorkspaceRoots() []string {
	if a.projects == nil {
		return nil
	}
	return a.projects.AllWorkspacePaths()
}

func (c *projectCache) refreshIfNeeded() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.dir == "" {
		return
	}
	info, err := os.Stat(c.dir)
	if err != nil || !info.IsDir() {
		return
	}
	if !c.loadedAt.IsZero() && time.Since(c.loadedAt) < projectCacheTTL && info.ModTime().Equal(c.dirModTime) {
		return
	}

	entries, err := os.ReadDir(c.dir)
	if err != nil {
		return
	}

	loaded := make(map[string]ProjectInfo, len(entries))
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".json") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(c.dir, e.Name()))
		if err != nil {
			continue
		}
		if p, ok := ParseProjectJSON(strings.TrimSuffix(e.Name(), filepath.Ext(e.Name())), raw); ok {
			loaded[p.ID] = p
		}
	}
	c.projectsByID = loaded
	c.dirModTime = info.ModTime()
	c.loadedAt = time.Now()
}

// ParseProjectJSON parses one Antigravity project JSON file, supporting workspace projects,
// virtual projects (empty projectResources), and background/sidecar projects (sidecar.sidecarId != "").
func ParseProjectJSON(fallbackID string, raw []byte) (ProjectInfo, bool) {
	var doc struct {
		ID               string `json:"id"`
		Name             string `json:"name"`
		ProjectResources struct {
			Resources []struct {
				FolderURI string `json:"folderUri"`
			} `json:"resources"`
		} `json:"projectResources"`
		Sidecar *struct {
			SidecarID string `json:"sidecarId"`
		} `json:"sidecar"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return ProjectInfo{}, false
	}
	id := strings.TrimSpace(doc.ID)
	if id == "" {
		id = strings.TrimSpace(fallbackID)
	}
	if id == "" {
		return ProjectInfo{}, false
	}
	wsPath := ""
	if len(doc.ProjectResources.Resources) > 0 {
		wsPath = DecodeFileURI(doc.ProjectResources.Resources[0].FolderURI)
	}
	name := strings.TrimSpace(doc.Name)
	if name == "" && wsPath != "" {
		name = filepath.Base(wsPath)
	}
	if name == "" {
		name = id
	}
	isBg := doc.Sidecar != nil && strings.TrimSpace(doc.Sidecar.SidecarID) != ""
	return ProjectInfo{
		ID:            id,
		Name:          name,
		WorkspacePath: wsPath,
		IsBackground:  isBg,
	}, true
}

// DecodeFileURI converts a file:///d%3A/Projects/tools URI into a clean local path (d:\Projects\tools on Windows).
func DecodeFileURI(rawURI string) string {
	s := strings.TrimSpace(rawURI)
	if s == "" {
		return ""
	}
	if !strings.HasPrefix(strings.ToLower(s), "file://") {
		return filepath.Clean(s)
	}
	u, err := url.Parse(s)
	if err != nil {
		return s
	}
	p := u.Path
	if unesc, err := url.PathUnescape(p); err == nil {
		p = unesc
	}
	// Strip leading slash before Windows drive letter (e.g. "/d:/Projects/tools" -> "d:/Projects/tools").
	if len(p) >= 3 && p[0] == '/' && p[2] == ':' {
		p = p[1:]
	}
	return filepath.Clean(p)
}
