package skills

import (
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/jvillegasd/harness/internal/agents"
	"github.com/jvillegasd/harness/internal/checkout"
)

// retiredRole matches `harness models role` and the fixed role names the
// harness retired, as whole names: `executor`, `code-search`, and the three
// review lenses.
var retiredRole = regexp.MustCompile(`(?i)harness models role\b|(^|[^a-z0-9-])(executors?|code-search|review-bugs|review-spec|review-risk)([^a-z0-9-]|$)`)

// TestNoOwnedTextNamesARetiredRole guards the retired fixed roles against
// coming back: no owned skill, playbook, role definition, the floor, or a
// rendered agent may name one or `harness models role`. Locked third-party
// skills are left out, since their text is pinned to its upstream.
func TestNoOwnedTextNamesARetiredRole(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	c := checkout.Checkout{Root: root}
	lf, err := readLock(c.Lock())
	if err != nil {
		t.Fatal(err)
	}
	dirs := []string{filepath.Join(root, "roles")}
	skillDirs, err := c.SkillDirs()
	if err != nil {
		t.Fatal(err)
	}
	owned := 0
	for _, sk := range skillDirs {
		if !lf.skills.has(sk.Name) {
			dirs = append(dirs, sk.Dir)
			owned++
		}
	}
	if owned == 0 {
		t.Fatal("found no owned skill to check")
	}
	check := func(name, text string) {
		for i, line := range strings.Split(text, "\n") {
			if m := retiredRole.FindString(line); m != "" {
				t.Errorf("%s:%d names a retired role: %q", name, i+1, strings.TrimSpace(m))
			}
		}
	}
	floor, err := os.ReadFile(c.Floor())
	if err != nil {
		t.Fatal(err)
	}
	check("FLOOR.md", string(floor))
	for _, dir := range dirs {
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(root, path)
			check(rel, string(data))
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "skills", "orchestration", "jvillegasd-mode", "playbooks")); err != nil {
		t.Fatalf("the playbooks moved, so this check no longer covers them: %v", err)
	}

	outputs, _, _, err := agents.Render(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	names := slices.Sorted(maps.Keys(outputs))
	want := []string{"claude/reader.md", "claude/worker.md", "codex/reader.toml", "codex/worker.toml", "opencode/reader.md", "opencode/worker.md"}
	if !slices.Equal(names, want) {
		t.Errorf("rendered agents = %v, want %v", names, want)
	}
	for _, name := range names {
		check("rendered "+name, outputs[name])
	}
}

func TestRetiredRolePatternMatchesOnlyWholeNames(t *testing.T) {
	for line, want := range map[string]bool{
		"run `harness models role set reviewer`": true,
		"launch the executor":                    true,
		"Executors implement":                    true,
		"the code-search role":                   true,
		"(review-risk)":                          true,
		"review-bugs, review-spec":               true,
		"executor-free":                          false,
		"a review-riskless change":               false,
		"pre-code-search":                        false,
		"harness models route high":              false,
		"the reader and worker":                  false,
	} {
		if got := retiredRole.MatchString(line); got != want {
			t.Errorf("%q matched %v, want %v", line, got, want)
		}
	}
}
