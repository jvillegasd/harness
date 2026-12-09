package skills

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/jvillegasd/harness/internal/checkout"
)

var proseMarker = regexp.MustCompile(`^\s*([-*+]|\d+\.|#|\||>|<|` + "```" + `|---)`)

func TestShippedProseHasNoEmDash(t *testing.T) {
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
	skills, err := c.SkillDirs()
	if err != nil {
		t.Fatal(err)
	}
	for _, sk := range skills {
		if !lf.skills.has(sk.Name) {
			dirs = append(dirs, sk.Dir)
		}
	}
	check := func(path string) {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(data), "\n") {
			if strings.ContainsRune(line, '—') {
				rel, _ := filepath.Rel(root, path)
				t.Errorf("%s:%d carries an em-dash", rel, i+1)
			}
		}
	}
	check(c.Floor())
	for _, dir := range dirs {
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.IsDir() && strings.HasSuffix(path, ".md") {
				check(path)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestShippedProseBudgets(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	c := checkout.Checkout{Root: root}
	lf, err := readLock(c.Lock())
	if err != nil {
		t.Fatal(err)
	}
	skillDirs, err := c.SkillDirs()
	if err != nil {
		t.Fatal(err)
	}
	var unlocked []checkout.Skill
	for _, sk := range skillDirs {
		if !lf.skills.has(sk.Name) {
			unlocked = append(unlocked, sk)
		}
	}
	lineCount := func(path string) int {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(string(data), "\n")
		if len(lines) > 0 && lines[len(lines)-1] == "" {
			lines = lines[:len(lines)-1]
		}
		return len(lines)
	}
	if n := lineCount(c.Floor()); n > 80 {
		t.Errorf("FLOOR.md has %d lines; the budget is 80. Delete before adding.", n)
	}
	workflowRouterExempt := map[string]bool{"jvillegasd-mode": true}
	for _, sk := range unlocked {
		if workflowRouterExempt[sk.Name] {
			continue
		}
		path := filepath.Join(sk.Dir, "SKILL.md")
		if n := lineCount(path); n > 200 {
			rel, _ := filepath.Rel(root, path)
			t.Errorf("%s has %d lines; the budget is 200. Delete, or move branch-only detail to references/.", rel, n)
		}
	}
	check := func(path string) {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		rel, _ := filepath.Rel(root, path)
		lines := strings.Split(string(data), "\n")
		inFrontmatter := len(lines) > 0 && lines[0] == "---"
		inFence := false
		prev := ""
		for i, line := range lines {
			if inFrontmatter {
				if i > 0 && line == "---" {
					inFrontmatter = false
				}
				prev = ""
				continue
			}
			if strings.HasPrefix(strings.TrimLeft(line, " \t"), "```") {
				inFence = !inFence
				prev = ""
				continue
			}
			if inFence {
				prev = ""
				continue
			}
			if strings.TrimSpace(line) == "" {
				prev = ""
				continue
			}
			if prev != "" && !proseMarker.MatchString(line) && !strings.HasPrefix(prev, "|") && !strings.HasPrefix(strings.TrimLeft(prev, " \t"), "```") {
				t.Errorf("%s:%d continues the line above; join it, since prose is never hard-wrapped.", rel, i+1)
			}
			prev = line
		}
	}
	check(c.Floor())
	dirs := []string{filepath.Join(root, "roles")}
	for _, sk := range unlocked {
		dirs = append(dirs, sk.Dir)
	}
	for _, dir := range dirs {
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.IsDir() && strings.HasSuffix(path, ".md") {
				check(path)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	linkTarget := regexp.MustCompile(`\]\(([^)#\s]+)`)
	for _, sk := range unlocked {
		err := filepath.WalkDir(sk.Dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(path, ".md") {
				return nil
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(root, path)
			inFence := false
			for i, line := range strings.Split(string(data), "\n") {
				if strings.HasPrefix(strings.TrimLeft(line, " \t"), "```") {
					inFence = !inFence
					continue
				}
				if inFence {
					continue
				}
				for _, m := range linkTarget.FindAllStringSubmatch(line, -1) {
					target := m[1]
					if strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") || strings.HasPrefix(target, "mailto:") || strings.HasPrefix(target, "/") || strings.HasPrefix(target, "#") {
						continue
					}
					resolved := filepath.Clean(filepath.Join(filepath.Dir(path), target))
					inside, err := filepath.Rel(sk.Dir, resolved)
					if err == nil && inside != ".." && !strings.HasPrefix(inside, ".."+string(filepath.Separator)) {
						continue
					}
					t.Errorf("%s:%d links outside its skill folder (%s); skills install flat, so name the file through its skill instead.", rel, i+1, target)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
