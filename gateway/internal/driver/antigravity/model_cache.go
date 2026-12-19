package antigravity

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/fsx"
)

const unavailableModels = "未能拉取最新模型列表，当前保留默认/已选模型"

// Store only verified live responses. A missing or malformed cache is unverified.
func (r *Runtime) cachedModels(live []model.ModelDescriptor) []model.ModelDescriptor {
	if r.env.CacheDir == "" || r.env.AccountID == "" {
		return live
	}
	hash := sha256.Sum256([]byte(r.env.AccountID))
	path := filepath.Join(r.env.CacheDir, fmt.Sprintf("models_%x.json", hash[:16]))
	if len(live) > 0 {
		if b, err := json.Marshal(live); err == nil {
			_ = fsx.WriteFileAtomic(path, b, 0600)
		}
		return live
	}
	var saved []model.ModelDescriptor
	b, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(b, &saved) != nil {
		return nil
	}
	for _, m := range saved {
		if strings.TrimSpace(m.ModelID) == "" || !m.Available {
			return nil
		}
	}
	return saved
}
