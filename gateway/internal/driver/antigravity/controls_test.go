package antigravity

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func writeTestSkill(t *testing.T, dir, skillFolder, content string) {
	t.Helper()
	p := filepath.Join(dir, skillFolder)
	if err := os.MkdirAll(p, 0o700); err != nil {
		t.Fatalf("mkdir skill %s: %v", skillFolder, err)
	}
	if err := os.WriteFile(filepath.Join(p, "SKILL.md"), []byte(content), 0o600); err != nil {
		t.Fatalf("write SKILL.md %s: %v", skillFolder, err)
	}
}

func TestDiscoverSlashCommandsBuiltinsSkillsJSONMultilineYAMLAndSymlink(t *testing.T) {
	tmp := t.TempDir()
	wsRoot := filepath.Join(tmp, "ws")
	configDir := filepath.Join(tmp, "config")
	dataDir := filepath.Join(tmp, "data")
	extSkillsDir := filepath.Join(tmp, "ext_skills")
	inhSkillsDir := filepath.Join(tmp, "inh_skills")
	targetLinkDir := filepath.Join(tmp, "linked_skill_target")

	for _, d := range []string{
		filepath.Join(wsRoot, ".agents"),
		filepath.Join(wsRoot, ".agent", "skills"),
		filepath.Join(configDir, "skills"),
		filepath.Join(dataDir, "skills"),
		extSkillsDir,
		inhSkillsDir,
		targetLinkDir,
	} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatalf("mkdir %s: %v", d, err)
		}
	}

	// 1. Multiline folded YAML (>-) and literal block (|) in extSkillsDir
	writeTestSkill(t, extSkillsDir, "handoff", `---
name: handoff
description: >-
  Session self-summary
  and cross-machine resume.
---
# Body
`)
	writeTestSkill(t, extSkillsDir, "sagnex", `---
name: sagnex
description: |
  Manage Sagnex events
  and task DAGs.
---
`)
	writeTestSkill(t, extSkillsDir, "excluded-skill", `---
name: excluded-skill
description: Should be excluded by skills.json
---
`)

	// 2. Official object-array inherits with include_only/exclude + cycle guard (cfgA -> cfgB -> cfgA)
	writeTestSkill(t, inhSkillsDir, "kept-inherited", `---
name: kept-inherited
description: Kept via object-array inherits include_only
---
`)
	writeTestSkill(t, inhSkillsDir, "excluded-by-inherit", `---
name: excluded-by-inherit
description: Excluded by object-array inherits exclude
---
`)
	writeTestSkill(t, inhSkillsDir, "dropped-inherited", `---
name: dropped-inherited
description: Dropped via include_only
---
`)

	cfgBPath := filepath.Join(tmp, "skills_b.json")
	cfgAPath := filepath.Join(configDir, "skills.json")

	cfgBJSON := `{
  "inherits": [{"path": "` + filepath.ToSlash(cfgAPath) + `"}],
  "entries": [
    {"path": "` + filepath.ToSlash(inhSkillsDir) + `"}
  ]
}`
	cfgAJSON := `{
  "inherits": [{"path": "` + filepath.ToSlash(cfgBPath) + `", "include_only": ["kept-inherited", "excluded-by-inherit"], "exclude": ["excluded-by-inherit"]}],
  "entries": [
    {"path": "` + filepath.ToSlash(extSkillsDir) + `", "exclude": ["excluded-skill"]}
  ]
}`
	if err := os.WriteFile(cfgBPath, []byte(cfgBJSON), 0o600); err != nil {
		t.Fatalf("write cfgB: %v", err)
	}
	if err := os.WriteFile(cfgAPath, []byte(cfgAJSON), 0o600); err != nil {
		t.Fatalf("write cfgA: %v", err)
	}

	// 2b. Workspace .agents/skills.json with relative path resolved against workspaceRoot (#573 P1-2)
	wsRelSkillsDir := filepath.Join(wsRoot, "tools", "agents", "skills")
	writeTestSkill(t, wsRelSkillsDir, "ws-rel-skill", `---
name: ws-rel-skill
description: Resolved relative to workspaceRoot
---
`)
	wsCfgJSON := `{"entries": [{"path": "tools/agents/skills"}]}`
	if err := os.WriteFile(filepath.Join(wsRoot, ".agents", "skills.json"), []byte(wsCfgJSON), 0o600); err != nil {
		t.Fatalf("write ws skills.json: %v", err)
	}

	// 3. Fallback directories: <wsRoot>/.agent/skills and <dataDir>/skills
	writeTestSkill(t, filepath.Join(wsRoot, ".agent", "skills"), "ws-legacy-skill", `---
name: ws-legacy-skill
description: Workspace .agent fallback
---
`)
	writeTestSkill(t, filepath.Join(dataDir, "skills"), "data-fallback-skill", `---
name: data-fallback-skill
description: DataDir skills fallback
---
`)

	// 4. Symlink / Junction skill folder in configDir/skills (e.IsDir() == false on ReadDir, os.Stat == true!)
	if err := os.WriteFile(filepath.Join(targetLinkDir, "SKILL.md"), []byte("---\nname: orca-cli\ndescription: Linked Orca CLI skill\n---\n"), 0o600); err != nil {
		t.Fatalf("write linked SKILL.md: %v", err)
	}
	symlinkSupported := os.Symlink(targetLinkDir, filepath.Join(configDir, "skills", "orca-cli")) == nil

	cmds := DiscoverSlashCommands(wsRoot, configDir, dataDir)
	byName := make(map[string]model.SlashCommand, len(cmds))
	for _, c := range cmds {
		byName[c.Name] = c
	}

	// Verify new builtins exist
	for _, b := range []string{"plan", "goal", "swarm", "schedule", "automation", "plugin"} {
		c, ok := byName[b]
		if !ok || !c.Available || c.Source != model.SlashSourceAgentBuiltin {
			t.Fatalf("expected builtin /%s available, got %+v (ok=%v)", b, c, ok)
		}
	}

	// Verify multiline YAML descriptions (no literal ">-" or "|")
	if c, ok := byName["handoff"]; !ok || c.Description != "Session self-summary and cross-machine resume." {
		t.Fatalf("unexpected handoff skill: %+v (ok=%v)", c, ok)
	}
	if c, ok := byName["sagnex"]; !ok || c.Description != "Manage Sagnex events and task DAGs." {
		t.Fatalf("unexpected sagnex skill: %+v (ok=%v)", c, ok)
	}
	if _, ok := byName["excluded-skill"]; ok {
		t.Fatalf("excluded-skill must be filtered out by exclude")
	}

	// Verify object-array inherits + include_only/exclude + cycle guard terminated cleanly
	if _, ok := byName["kept-inherited"]; !ok {
		t.Fatalf("expected kept-inherited from object-array inherited skills.json")
	}
	if _, ok := byName["excluded-by-inherit"]; ok {
		t.Fatalf("excluded-by-inherit must be filtered out by inherits.exclude")
	}
	if _, ok := byName["dropped-inherited"]; ok {
		t.Fatalf("dropped-inherited must be filtered out by inherits.include_only")
	}

	// Verify workspace .agents/skills.json relative path resolved against workspaceRoot (#573 P1-2)
	if c, ok := byName["ws-rel-skill"]; !ok || c.Source != model.SlashSourceWorkspaceSkill {
		t.Fatalf("expected ws-rel-skill resolved relative to workspaceRoot, got %+v (ok=%v)", c, ok)
	}

	// Verify .agent/skills and dataDir/skills fallbacks
	if c, ok := byName["ws-legacy-skill"]; !ok || c.Source != model.SlashSourceWorkspaceSkill {
		t.Fatalf("expected ws-legacy-skill with WorkspaceSkill source, got %+v (ok=%v)", c, ok)
	}
	if _, ok := byName["data-fallback-skill"]; !ok {
		t.Fatalf("expected data-fallback-skill from dataDir/skills")
	}

	// Verify symlink/junction skill followed when OS supports symlinks
	if symlinkSupported {
		if c, ok := byName["orca-cli"]; !ok || !strings.Contains(c.Description, "Linked Orca CLI") {
			t.Fatalf("expected symlinked skill orca-cli to be discovered via os.Stat, got %+v (ok=%v)", c, ok)
		}
	}
}
