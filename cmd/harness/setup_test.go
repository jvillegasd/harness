package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeRepoFile(t *testing.T, dir, name, body string) {
	t.Helper()
	full := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readJSONConfig(t *testing.T, path string) map[string]json.RawMessage {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("%s is not JSON: %v\n%s", path, err, raw)
	}
	return doc
}

func stringList(t *testing.T, doc map[string]json.RawMessage, key string) []string {
	t.Helper()
	var list []string
	if raw, ok := doc[key]; ok {
		if err := json.Unmarshal(raw, &list); err != nil {
			t.Fatalf("%s is not a string array: %v", key, err)
		}
	}
	return list
}

func TestSetupStealthSharesConfigAndLeavesTheTreeClean(t *testing.T) {
	dir := repo(t)
	writeRepoFile(t, dir, "main.go", "package main\n")
	writeRepoFile(t, dir, "internal/auth/token.go", "package auth\n")
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "base")

	r := ok(t, harness(t, dir, "setup", "--mode", "stealth"), "setup stealth")
	for _, want := range []string{"mode stealth", "config:", "criticalPaths: internal/auth/**"} {
		if !strings.Contains(r.stdout, want) {
			t.Errorf("setup printed %q, missing %q", r.stdout, want)
		}
	}

	common := git(t, dir, "rev-parse", "--path-format=absolute", "--git-common-dir")
	stealth := filepath.Join(common, "harness", "harness.json")
	doc := readJSONConfig(t, stealth)
	if string(doc["mode"]) != `"stealth"` {
		t.Errorf("mode = %s, want stealth", doc["mode"])
	}
	if paths := stringList(t, doc, "criticalPaths"); len(paths) != 1 || paths[0] != "internal/auth/**" {
		t.Errorf("criticalPaths = %v, want internal/auth/**", paths)
	}
	if exclude, _ := os.ReadFile(filepath.Join(common, "info", "exclude")); !strings.Contains(string(exclude), "/docs/agents/") {
		t.Errorf("info/exclude lacks /docs/agents/:\n%s", exclude)
	}
	if _, err := os.Stat(filepath.Join(dir, "docs", "agents", "harness.json")); err == nil {
		t.Error("stealth setup wrote a trackable config in the working tree")
	}

	writeRepoFile(t, dir, "docs/agents/tasks/note.md", "local\n")
	if status := git(t, dir, "status", "--short"); status != "" {
		t.Errorf("the tree is not clean after stealth setup:\n%s", status)
	}

	git(t, dir, "remote", "add", "origin", "https://github.com/o/r.git")
	ok(t, harness(t, dir, "setup"), "re-run setup without --mode stays stealth")
	if _, err := os.Stat(filepath.Join(dir, "docs", "agents", "harness.json")); err == nil {
		t.Error("re-running setup without --mode left stealth and wrote a working-tree config")
	}

	writeRepoFile(t, dir, "internal/auth/token.go", "package auth\n// edit\n")
	r = ok(t, harness(t, dir, "change-map", "--base", branch, "--json"), "change-map in the main checkout")
	if !strings.Contains(r.stdout, `"mode": "stealth"`) || !strings.Contains(r.stdout, `"path": "internal/auth/token.go"`) || !strings.Contains(r.stdout, `"tier": "critical"`) {
		t.Errorf("main checkout does not see the stealth critical path:\n%s", r.stdout)
	}

	linked := filepath.Join(filepath.Dir(dir), "linked")
	git(t, dir, "worktree", "add", "-q", "-b", "linked", linked)
	writeRepoFile(t, linked, "internal/auth/other.go", "package auth\n")
	r = ok(t, harness(t, linked, "change-map", "--base", branch, "--json"), "change-map in a linked worktree")
	if !strings.Contains(r.stdout, `"mode": "stealth"`) || !strings.Contains(r.stdout, `"path": "internal/auth/other.go"`) || !strings.Contains(r.stdout, `"tier": "critical"`) {
		t.Errorf("linked worktree does not see the stealth critical path:\n%s", r.stdout)
	}
}

func TestSetupTrackerAndLocalModesPreserveKeys(t *testing.T) {
	dir := repo(t)
	git(t, dir, "remote", "add", "origin", "https://github.com/o/r.git")
	writeRepoFile(t, dir, "docs/agents/harness.json", `{"version": 1, "labels": {"blocked": "blocked"}}`)
	writeRepoFile(t, dir, "infra/main.tf", "resource \"x\" \"y\" {}\n")

	ok(t, harness(t, dir, "setup", "--mode", "tracker"), "setup tracker")
	config := filepath.Join(dir, "docs", "agents", "harness.json")
	doc := readJSONConfig(t, config)
	if string(doc["mode"]) != `"tracker"` || string(doc["tracker"]) != `"github"` {
		t.Errorf("tracker mode wrote mode %s tracker %s", doc["mode"], doc["tracker"])
	}
	if string(doc["version"]) != "1" || !strings.Contains(string(doc["labels"]), "blocked") {
		t.Errorf("pre-existing keys were not preserved: %v", doc)
	}
	if paths := stringList(t, doc, "criticalPaths"); len(paths) != 1 || paths[0] != "infra/**" {
		t.Errorf("criticalPaths = %v, want infra/**", paths)
	}

	ok(t, harness(t, dir, "setup", "--mode", "local"), "setup local")
	doc = readJSONConfig(t, config)
	if string(doc["mode"]) != `"local"` {
		t.Errorf("local mode wrote mode %s", doc["mode"])
	}
	if _, ok := doc["tracker"]; ok {
		t.Errorf("local mode kept a tracker key: %s", doc["tracker"])
	}
	if string(doc["version"]) != "1" || !strings.Contains(string(doc["labels"]), "blocked") {
		t.Errorf("pre-existing keys were not preserved: %v", doc)
	}
	if paths := stringList(t, doc, "criticalPaths"); len(paths) != 1 || paths[0] != "infra/**" {
		t.Errorf("criticalPaths = %v after local setup, want infra/**", paths)
	}
}

func TestSetupRejectsAnInvalidGlobBeforeWriting(t *testing.T) {
	dir := repo(t)
	config := filepath.Join(dir, "docs", "agents", "harness.json")
	writeRepoFile(t, dir, "docs/agents/harness.json", `{"criticalPaths": ["/absolute"], "keep": true}`)

	r := harness(t, dir, "setup", "--mode", "local")
	if r.code == 0 || !strings.Contains(r.stderr, "/absolute") || !strings.Contains(r.stderr, "nothing was written") {
		t.Errorf("invalid glob exited %d with stderr %q", r.code, r.stderr)
	}
	if raw, _ := os.ReadFile(config); !strings.Contains(string(raw), "/absolute") || !strings.Contains(string(raw), `"keep"`) {
		t.Errorf("the refused setup changed the config:\n%s", raw)
	}
}

func TestSetupTrackerModeNeedsADetectedTracker(t *testing.T) {
	dir := repo(t)
	r := harness(t, dir, "setup", "--mode", "tracker")
	if r.code != 2 || !strings.Contains(r.stderr, "--tracker") {
		t.Errorf("tracker mode without a remote exited %d: %s", r.code, r.stderr)
	}
}
