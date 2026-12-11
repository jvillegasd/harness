// Package eval validates the harness baseline eval manifest and compares
// portable before/after run records.
package eval

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
)

// A manifest holds MinTasks to MaxTasks representative tasks.
const (
	MinTasks = 10
	MaxTasks = 15
)

// Categories are the task shapes every manifest must cover.
var Categories = []string{
	"feature",
	"bugfix",
	"refactor",
	"search",
	"review",
	"unattended",
}

// Manifest is the repeatable task set an eval run measures.
type Manifest struct {
	Version int    `json:"version"`
	Name    string `json:"name"`
	Tasks   []Task `json:"tasks"`
}

// Task is one representative harness task with its deterministic outcome check.
type Task struct {
	ID       string  `json:"id"`
	Category string  `json:"category"`
	Prompt   string  `json:"prompt"`
	Outcome  Outcome `json:"outcome"`
}

// Outcome states what makes a run pass and what makes it fail.
type Outcome struct {
	Pass string `json:"pass"`
	Fail string `json:"fail"`
}

// LoadManifest reads and validates a manifest file.
func LoadManifest(path string) (Manifest, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Manifest{}, err
	}
	m, err := ParseManifest(raw)
	if err != nil {
		return Manifest{}, fmt.Errorf("%s: %w", path, err)
	}
	return m, nil
}

// ParseManifest decodes and validates a manifest document.
func ParseManifest(raw []byte) (Manifest, error) {
	var m Manifest
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err != nil {
		return Manifest{}, fmt.Errorf("manifest: %w", err)
	}
	if err := m.Validate(); err != nil {
		return Manifest{}, err
	}
	return m, nil
}

// Validate checks the task count, unique IDs, category coverage, and that
// every task names its prompt and both outcome checks.
func (m Manifest) Validate() error {
	if m.Version != 1 {
		return fmt.Errorf("manifest: version = %d, want 1", m.Version)
	}
	if strings.TrimSpace(m.Name) == "" {
		return fmt.Errorf("manifest: name is empty")
	}
	if n := len(m.Tasks); n < MinTasks || n > MaxTasks {
		return fmt.Errorf("manifest: %d tasks, want %d to %d", n, MinTasks, MaxTasks)
	}
	seen := make(map[string]bool, len(m.Tasks))
	covered := make(map[string]bool, len(Categories))
	for i, t := range m.Tasks {
		if strings.TrimSpace(t.ID) == "" {
			return fmt.Errorf("manifest: task %d has no id", i)
		}
		if seen[t.ID] {
			return fmt.Errorf("manifest: duplicate task id %q", t.ID)
		}
		seen[t.ID] = true
		if !slices.Contains(Categories, t.Category) {
			return fmt.Errorf("manifest: task %q has unknown category %q", t.ID, t.Category)
		}
		covered[t.Category] = true
		if strings.TrimSpace(t.Prompt) == "" {
			return fmt.Errorf("manifest: task %q has no prompt", t.ID)
		}
		if strings.TrimSpace(t.Outcome.Pass) == "" {
			return fmt.Errorf("manifest: task %q has no pass check", t.ID)
		}
		if strings.TrimSpace(t.Outcome.Fail) == "" {
			return fmt.Errorf("manifest: task %q has no fail check", t.ID)
		}
	}
	for _, c := range Categories {
		if !covered[c] {
			return fmt.Errorf("manifest: no task covers category %q", c)
		}
	}
	return nil
}
