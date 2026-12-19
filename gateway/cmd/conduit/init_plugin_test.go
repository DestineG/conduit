package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestInitPlugin(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "Program Files", "conduit")
	data := filepath.Join(dir, "data dir")
	db := filepath.Join(dir, "other dir", "a.db")
	out := filepath.Join(dir, "result")
	args := []string{"-out", out, "-bin", bin, "-db", db, "-data-dir", data, "-lan=false", "-relay-url", "wss://relay.example", "-enable-approval-gate"}
	var buf bytes.Buffer
	if err := generatePlugin(append(args, "-dry-run"), &buf); err != nil {
		t.Fatal(err)
	}
	var files map[string]json.RawMessage
	if err := json.Unmarshal(buf.Bytes(), &files); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("dry run created directory")
	}
	var side struct {
		Command string
		Args    []string
	}
	if err := json.Unmarshal(files["sidecar.json"], &side); err != nil || side.Command != bin || !slices.Equal(side.Args, []string{"serve", "-addr", "0.0.0.0:18420", "-adapters", "antigravity,codex", "-lan=false", "-relay-url", "wss://relay.example", "-data-dir", data, "-db", db}) {
		t.Fatal(side, err)
	}
	var hooks map[string]map[string]any
	if err := json.Unmarshal(files["hooks.json"], &hooks); err != nil || hooks["conduit-approval-gate"]["enabled"] != true {
		t.Fatal(hooks, err)
	}
	for _, arg := range []string{bin, data, db} {
		q, err := quoteCommandArg(arg)
		encoded, _ := json.Marshal(q)
		if err != nil || q == arg || bytes.Count(files["hooks.json"], encoded[1:len(encoded)-1]) != 5 {
			t.Fatal("profile missing from hook", arg)
		}
	}
	if err := runInitPlugin(args); err != nil {
		t.Fatal(err)
	}
	if err := runInitPlugin(args); err == nil {
		t.Fatal("overwrote without force")
	}
	if err := runInitPlugin(append(args, "-force")); err != nil {
		t.Fatal(err)
	}
	for name := range files {
		raw, err := os.ReadFile(filepath.Join(out, name))
		if err != nil || !json.Valid(raw) {
			t.Fatal(name, err)
		}
	}
}

func TestPortableTemplates(t *testing.T) {
	var buf bytes.Buffer
	if err := generatePlugin([]string{"-bin", "conduit", "-dry-run"}, &buf); err != nil {
		t.Fatal(err)
	}
	var files map[string]any
	if err := json.Unmarshal(buf.Bytes(), &files); err != nil {
		t.Fatal(err)
	}
	for name, generated := range files {
		raw, err := os.ReadFile(filepath.Join("..", "..", "..", "integrations", "antigravity-plugin", name))
		var template any
		if err != nil || json.Unmarshal(raw, &template) != nil || !reflect.DeepEqual(template, generated) || strings.Contains(string(raw), "mock") {
			t.Fatal("template differs", name, err)
		}
	}
}
