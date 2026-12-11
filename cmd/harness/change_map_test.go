package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func changeMapRepo(t *testing.T) string {
	t.Helper()
	dir := repo(t)
	write := func(name, body string) {
		full := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("main.go", "package main\n")
	write("go.sum", "a\n")
	write("old.sql", "select 1;\n")
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "base")
	git(t, dir, "branch", "-m", "main")
	git(t, dir, "switch", "-q", "-c", "feat")
	write("docs/agents/harness.json", `{"version": 1, "mode": "tracker", "criticalPaths": ["secret/**"]}`)
	write("secret/key.go", "package secret\n")
	write("go.sum", "b\n")
	write("README.md", "hi\n")
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "branch")
	write("main.go", "package main\n// edit\n")
	write("new_test.go", "package main\n")
	if err := os.Remove(filepath.Join(dir, "old.sql")); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestChangeMapText(t *testing.T) {
	t.Parallel()
	dir := changeMapRepo(t)
	r := runBinary(t, dir, "change-map", "--base", "main")
	if r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.stderr)
	}

	wantFiles := []string{
		"critical\tdocs/agents/harness.json",
		"critical\told.sql",
		"critical\tsecret/key.go",
		"structural\tmain.go",
		"tests-docs\tREADME.md",
		"tests-docs\tnew_test.go",
		"mechanical\tgo.sum",
	}
	wantTotals := []string{"total\tcritical\t3", "total\tbehavioral\t0", "total\tstructural\t1", "total\ttests-docs\t2", "total\tmechanical\t1"}
	lines := strings.Split(strings.TrimSpace(r.stdout), "\n")
	if len(lines) != len(wantFiles)+len(wantTotals) {
		t.Fatalf("got %d lines, want %d:\n%s", len(lines), len(wantFiles)+len(wantTotals), r.stdout)
	}
	for i, want := range wantFiles {
		cols := strings.Split(lines[i], "\t")
		if len(cols) != 3 || cols[0]+"\t"+cols[1] != want || cols[2] == "" {
			t.Errorf("line %d = %q, want tier and path %q with a reason", i, lines[i], want)
		}
	}
	for i, want := range wantTotals {
		if got := lines[len(wantFiles)+i]; got != want {
			t.Errorf("totals line %d = %q, want %q", i, got, want)
		}
	}
}

func TestChangeMapJSON(t *testing.T) {
	t.Parallel()
	dir := changeMapRepo(t)
	r := runBinary(t, dir, "change-map", "--base", "main", "--json")
	if r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.stderr)
	}
	var out struct {
		Base      string `json:"base"`
		MergeBase string `json:"mergeBase"`
		Mode      string `json:"mode"`
		MaxTier   string `json:"maxTier"`
		Files     []struct {
			Path    string `json:"path"`
			Tier    string `json:"tier"`
			Reason  string `json:"reason"`
			Added   int    `json:"added"`
			Deleted int    `json:"deleted"`
		} `json:"files"`
		Totals map[string]int `json:"totals"`
	}
	if err := json.Unmarshal([]byte(r.stdout), &out); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, r.stdout)
	}
	if out.Base != "main" || out.MergeBase != git(t, dir, "merge-base", "HEAD", "main") {
		t.Errorf("base %q mergeBase %q", out.Base, out.MergeBase)
	}
	if out.Mode != "tracker" || out.MaxTier != "critical" {
		t.Errorf("mode %q maxTier %q, want tracker and critical", out.Mode, out.MaxTier)
	}
	tiers := map[string]string{}
	lines := map[string][2]int{}
	for _, f := range out.Files {
		if f.Reason == "" {
			t.Errorf("%s has no reason", f.Path)
		}
		tiers[f.Path] = f.Tier
		lines[f.Path] = [2]int{f.Added, f.Deleted}
	}
	wantLines := map[string][2]int{
		"main.go":                  {1, 0},
		"new_test.go":              {1, 0},
		"old.sql":                  {0, 1},
		"go.sum":                   {1, 1},
		"README.md":                {1, 0},
		"secret/key.go":            {1, 0},
		"docs/agents/harness.json": {1, 0},
	}
	for path, want := range wantLines {
		if lines[path] != want {
			t.Errorf("%s lines = %v, want %v", path, lines[path], want)
		}
	}
	wantTiers := map[string]string{
		"old.sql": "critical", "secret/key.go": "critical", "go.sum": "mechanical",
		"README.md": "tests-docs", "docs/agents/harness.json": "critical", "new_test.go": "tests-docs",
		"main.go": "structural",
	}
	for path, tier := range wantTiers {
		if tiers[path] != tier {
			t.Errorf("%s = %q, want %q", path, tiers[path], tier)
		}
	}
	if len(out.Files) != len(wantTiers) {
		t.Errorf("got %d files, want %d: %+v", len(out.Files), len(wantTiers), out.Files)
	}
	if out.Totals["critical"] != 3 || out.Totals["tests-docs"] != 2 || out.Totals["mechanical"] != 1 || out.Totals["structural"] != 1 || out.Totals["behavioral"] != 0 {
		t.Errorf("totals = %v", out.Totals)
	}
}

func TestChangeMapDefaultBaseFallsBackToMain(t *testing.T) {
	t.Parallel()
	dir := changeMapRepo(t)
	r := runBinary(t, dir, "change-map", "--json")
	if r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.stderr)
	}
	if !strings.Contains(r.stdout, `"base": "main"`) && !strings.Contains(r.stdout, `"base":"main"`) {
		t.Errorf("default base is not main: %s", r.stdout)
	}
}

func TestChangeMapDefaultBaseFallsBackToMaster(t *testing.T) {
	t.Parallel()
	dir := repo(t)
	writeRepoFile(t, dir, "main.go", "package main\n")
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "base")
	git(t, dir, "branch", "-m", "master")
	git(t, dir, "switch", "-q", "-c", "feat")
	writeRepoFile(t, dir, "main.go", "package main\n// edit\n")
	r := ok(t, harness(t, dir, "change-map", "--json"), "change-map with master")
	if !strings.Contains(r.stdout, `"base": "master"`) {
		t.Errorf("default base is not master:\n%s", r.stdout)
	}
}

func TestChangeMapOperationalErrorsExitTwo(t *testing.T) {
	t.Parallel()
	dir := changeMapRepo(t)
	if r := runBinary(t, dir, "change-map", "--base", "no-such-ref"); r.code != 2 || !strings.Contains(r.stderr, "no-such-ref") {
		t.Errorf("unknown base exited %d with stderr %q", r.code, r.stderr)
	}
	if r := runBinary(t, t.TempDir(), "change-map"); r.code != 2 || !strings.Contains(r.stderr, "git repository") {
		t.Errorf("outside a repository exited %d with stderr %q", r.code, r.stderr)
	}
	if err := os.WriteFile(filepath.Join(dir, "docs/agents/harness.json"), []byte(`{"criticalPaths": ["ok", "/abs"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if r := runBinary(t, dir, "change-map", "--base", "main"); r.code != 2 || !strings.Contains(r.stderr, "/abs") || !strings.Contains(r.stderr, "criticalPaths") {
		t.Errorf("invalid criticalPaths exited %d with stderr %q", r.code, r.stderr)
	}
}
