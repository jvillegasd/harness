package eval

import (
	"fmt"
	"strings"
	"testing"
)

// repoManifest is the manifest this repository ships; the validator test keeps
// it honest.
const repoManifest = "../../evals/harness-baseline/manifest.json"

func TestRepoManifestIsValid(t *testing.T) {
	m, err := LoadManifest(repoManifest)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Tasks) != 12 {
		t.Errorf("tasks = %d, want 12", len(m.Tasks))
	}
	covered := map[string]bool{}
	for _, task := range m.Tasks {
		covered[task.Category] = true
	}
	for _, category := range Categories {
		if !covered[category] {
			t.Errorf("manifest misses category %q", category)
		}
	}
}

func validManifest() Manifest {
	var tasks []Task
	for round := 0; round < 2; round++ {
		for _, category := range Categories {
			tasks = append(tasks, Task{
				ID:       fmt.Sprintf("%s-%d", category, round),
				Category: category,
				Prompt:   "do the representative task",
				Outcome:  Outcome{Pass: "the named check passes", Fail: "the named check fails"},
			})
		}
	}
	return Manifest{Version: 1, Name: "test-baseline", Tasks: tasks}
}

func TestManifestAcceptsTwelveTasksCoveringEveryCategory(t *testing.T) {
	if err := validManifest().Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestManifestRejects(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*Manifest)
		want   string
	}{
		{"bad version", func(m *Manifest) { m.Version = 2 }, "version"},
		{"empty name", func(m *Manifest) { m.Name = " " }, "name"},
		{"too few", func(m *Manifest) { m.Tasks = m.Tasks[:MinTasks-1] }, "tasks"},
		{"too many", func(m *Manifest) {
			for i := 0; len(m.Tasks) <= MaxTasks; i++ {
				m.Tasks = append(m.Tasks, Task{
					ID:       fmt.Sprintf("extra-%d", i),
					Category: Categories[0],
					Prompt:   "extra",
					Outcome:  Outcome{Pass: "pass", Fail: "fail"},
				})
			}
		}, "tasks"},
		{"empty id", func(m *Manifest) { m.Tasks[0].ID = "" }, "id"},
		{"duplicate id", func(m *Manifest) { m.Tasks[1].ID = m.Tasks[0].ID }, "duplicate"},
		{"unknown category", func(m *Manifest) { m.Tasks[0].Category = "mystery" }, "category"},
		{"missing category", func(m *Manifest) {
			var kept []Task
			for _, task := range m.Tasks {
				if task.Category != "review" {
					kept = append(kept, task)
				}
			}
			m.Tasks = kept
		}, "review"},
		{"empty prompt", func(m *Manifest) { m.Tasks[0].Prompt = " " }, "prompt"},
		{"empty pass check", func(m *Manifest) { m.Tasks[0].Outcome.Pass = "" }, "pass"},
		{"empty fail check", func(m *Manifest) { m.Tasks[0].Outcome.Fail = " " }, "fail"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := validManifest()
			tc.mutate(&m)
			err := m.Validate()
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Validate() = %v, want an error containing %q", err, tc.want)
			}
		})
	}
}

func TestParseManifestRejectsMalformedJSON(t *testing.T) {
	if _, err := ParseManifest([]byte(`{"version": 1, "name": "x", "tasks": [`)); err == nil {
		t.Fatal("ParseManifest accepted truncated JSON")
	}
}
