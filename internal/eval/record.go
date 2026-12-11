package eval

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
)

// RunRecord is the portable metric row one eval run reports.
//
// The required fields are the ones every client can report. Provider usage is
// optional because Claude Code, Codex, OpenCode, and Antigravity expose token
// and cost telemetry differently; a row omits what its client does not report.
type RunRecord struct {
	TaskID         string  `json:"task_id"`
	Pass           bool    `json:"pass"`
	WallSeconds    float64 `json:"wall_seconds"`
	Turns          int     `json:"turns"`
	SubagentSpawns int     `json:"subagent_spawns"`
	Client         string  `json:"client"`
	Model          string  `json:"model"`

	InputTokens  *int64   `json:"input_tokens,omitempty"`
	OutputTokens *int64   `json:"output_tokens,omitempty"`
	CostUSD      *float64 `json:"cost_usd,omitempty"`
}

// recordJSON distinguishes a missing required field from its zero value, so a
// row that omits pass or turns fails instead of silently reading false or 0.
type recordJSON struct {
	TaskID         *string  `json:"task_id"`
	Pass           *bool    `json:"pass"`
	WallSeconds    *float64 `json:"wall_seconds"`
	Turns          *int     `json:"turns"`
	SubagentSpawns *int     `json:"subagent_spawns"`
	Client         *string  `json:"client"`
	Model          *string  `json:"model"`
	InputTokens    *int64   `json:"input_tokens"`
	OutputTokens   *int64   `json:"output_tokens"`
	CostUSD        *float64 `json:"cost_usd"`
}

// ParseRecord decodes and validates one JSON metric row.
func ParseRecord(raw []byte) (RunRecord, error) {
	var doc recordJSON
	if err := json.Unmarshal(raw, &doc); err != nil {
		return RunRecord{}, fmt.Errorf("record: %w", err)
	}
	var missing []string
	for name, present := range map[string]bool{
		"task_id":         doc.TaskID != nil,
		"pass":            doc.Pass != nil,
		"wall_seconds":    doc.WallSeconds != nil,
		"turns":           doc.Turns != nil,
		"subagent_spawns": doc.SubagentSpawns != nil,
		"client":          doc.Client != nil,
		"model":           doc.Model != nil,
	} {
		if !present {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		slices.Sort(missing)
		return RunRecord{}, fmt.Errorf("record: missing required field(s) %s", strings.Join(missing, ", "))
	}
	r := RunRecord{
		TaskID:         *doc.TaskID,
		Pass:           *doc.Pass,
		WallSeconds:    *doc.WallSeconds,
		Turns:          *doc.Turns,
		SubagentSpawns: *doc.SubagentSpawns,
		Client:         *doc.Client,
		Model:          *doc.Model,
		InputTokens:    doc.InputTokens,
		OutputTokens:   doc.OutputTokens,
		CostUSD:        doc.CostUSD,
	}
	if err := r.Validate(); err != nil {
		return RunRecord{}, err
	}
	return r, nil
}

// Validate checks the required fields and rejects negative counters or usage.
func (r RunRecord) Validate() error {
	switch {
	case strings.TrimSpace(r.TaskID) == "":
		return fmt.Errorf("record: task_id is empty")
	case strings.TrimSpace(r.Client) == "":
		return fmt.Errorf("record %q: client is empty", r.TaskID)
	case strings.TrimSpace(r.Model) == "":
		return fmt.Errorf("record %q: model is empty", r.TaskID)
	case r.WallSeconds < 0:
		return fmt.Errorf("record %q: wall_seconds = %v, want >= 0", r.TaskID, r.WallSeconds)
	case r.Turns < 0:
		return fmt.Errorf("record %q: turns = %d, want >= 0", r.TaskID, r.Turns)
	case r.SubagentSpawns < 0:
		return fmt.Errorf("record %q: subagent_spawns = %d, want >= 0", r.TaskID, r.SubagentSpawns)
	case r.InputTokens != nil && *r.InputTokens < 0:
		return fmt.Errorf("record %q: input_tokens = %d, want >= 0", r.TaskID, *r.InputTokens)
	case r.OutputTokens != nil && *r.OutputTokens < 0:
		return fmt.Errorf("record %q: output_tokens = %d, want >= 0", r.TaskID, *r.OutputTokens)
	case r.CostUSD != nil && *r.CostUSD < 0:
		return fmt.Errorf("record %q: cost_usd = %v, want >= 0", r.TaskID, *r.CostUSD)
	}
	return nil
}

// ParseRecords reads JSONL metric rows, skipping blank lines.
func ParseRecords(r io.Reader) ([]RunRecord, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	var records []RunRecord
	line := 0
	for scanner.Scan() {
		line++
		text := strings.TrimSpace(scanner.Text())
		if text == "" {
			continue
		}
		record, err := ParseRecord([]byte(text))
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		records = append(records, record)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return records, nil
}

// LoadRecords reads JSONL metric rows from a file.
func LoadRecords(path string) ([]RunRecord, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	records, err := ParseRecords(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return records, nil
}

// CheckCoverage reports whether the records cover exactly the manifest's tasks.
func CheckCoverage(m Manifest, records []RunRecord) error {
	want := make(map[string]bool, len(m.Tasks))
	for _, t := range m.Tasks {
		want[t.ID] = true
	}
	seen := make(map[string]bool, len(records))
	for _, r := range records {
		if !want[r.TaskID] {
			return fmt.Errorf("record %q is not in manifest %q", r.TaskID, m.Name)
		}
		seen[r.TaskID] = true
	}
	for _, t := range m.Tasks {
		if !seen[t.ID] {
			return fmt.Errorf("manifest task %q has no run record", t.ID)
		}
	}
	return nil
}
