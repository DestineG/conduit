package antigravity

import (
	"bytes"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func (d *Driver) SourceLayout() driver.SourceLayout {
	return driver.SourceLayout{Root: ResolveDataDir(d.cfg.DataDir), Tree: "brain", Transcript: true, Shapes: []string{".gemini/antigravity", "antigravity"}, ExtraEnv: "CONDUIT_EXTRA_AGY_BRAINS", Header: func(data []byte) (string, bool) {
		_, child, quote, _ := transcriptSummary(bytes.NewReader(data), false)
		return "", !child && !quote
	}, HydrationStep: func(line []byte) (int64, bool) { return needsFullHydration(string(line)) },
		Decode: func(sid, id string, offset int, line []byte) []model.Item {
			return decodeLine(sid, "", id, offset, string(line), false).Items
		}}
}
