package eval

import (
	"fmt"
	"sort"
)

// Summary aggregates one side of a comparison over the same task set.
type Summary struct {
	Runs              int      `json:"runs"`
	Passed            int      `json:"passed"`
	PassRate          float64  `json:"pass_rate"`
	WallSeconds       float64  `json:"wall_seconds"`
	MedianWallSeconds float64  `json:"median_wall_seconds"`
	Turns             int      `json:"turns"`
	SubagentSpawns    int      `json:"subagent_spawns"`
	InputTokens       *int64   `json:"input_tokens,omitempty"`
	OutputTokens      *int64   `json:"output_tokens,omitempty"`
	CostUSD           *float64 `json:"cost_usd,omitempty"`
}

// Delta is after minus before. Usage fields are present only when both sides
// reported them, so a client without telemetry never reads as a fake zero.
type Delta struct {
	PassRate          float64  `json:"pass_rate"`
	WallSeconds       float64  `json:"wall_seconds"`
	MedianWallSeconds float64  `json:"median_wall_seconds"`
	Turns             int      `json:"turns"`
	SubagentSpawns    int      `json:"subagent_spawns"`
	InputTokens       *int64   `json:"input_tokens,omitempty"`
	OutputTokens      *int64   `json:"output_tokens,omitempty"`
	CostUSD           *float64 `json:"cost_usd,omitempty"`
}

// Comparison is a before/after pair with its deltas.
type Comparison struct {
	Before Summary `json:"before"`
	After  Summary `json:"after"`
	Delta  Delta   `json:"delta"`
}

// Compare aligns two run-record sets by task id and reports deterministic
// aggregates and deltas. Both sides must cover the same tasks exactly once.
func Compare(before, after []RunRecord) (Comparison, error) {
	b, err := byTask(before)
	if err != nil {
		return Comparison{}, fmt.Errorf("before: %w", err)
	}
	a, err := byTask(after)
	if err != nil {
		return Comparison{}, fmt.Errorf("after: %w", err)
	}
	if len(b) == 0 {
		return Comparison{}, fmt.Errorf("before: no records")
	}
	if err := sameTasks(b, a); err != nil {
		return Comparison{}, err
	}
	ids := make([]string, 0, len(b))
	for id := range b {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	orderedB := make([]RunRecord, len(ids))
	orderedA := make([]RunRecord, len(ids))
	for i, id := range ids {
		orderedB[i] = b[id]
		orderedA[i] = a[id]
	}
	bs := summarize(orderedB)
	as := summarize(orderedA)
	return Comparison{Before: bs, After: as, Delta: delta(bs, as)}, nil
}

func byTask(records []RunRecord) (map[string]RunRecord, error) {
	byID := make(map[string]RunRecord, len(records))
	for _, r := range records {
		if _, ok := byID[r.TaskID]; ok {
			return nil, fmt.Errorf("duplicate task_id %q", r.TaskID)
		}
		byID[r.TaskID] = r
	}
	return byID, nil
}

func sameTasks(before, after map[string]RunRecord) error {
	for id := range before {
		if _, ok := after[id]; !ok {
			return fmt.Errorf("after is missing task %q", id)
		}
	}
	for id := range after {
		if _, ok := before[id]; !ok {
			return fmt.Errorf("after has unexpected task %q", id)
		}
	}
	return nil
}

func summarize(records []RunRecord) Summary {
	s := Summary{Runs: len(records)}
	wall := make([]float64, len(records))
	var input, output int64
	var cost float64
	var hasInput, hasOutput, hasCost bool
	for i, r := range records {
		if r.Pass {
			s.Passed++
		}
		wall[i] = r.WallSeconds
		s.WallSeconds += r.WallSeconds
		s.Turns += r.Turns
		s.SubagentSpawns += r.SubagentSpawns
		if r.InputTokens != nil {
			input += *r.InputTokens
			hasInput = true
		}
		if r.OutputTokens != nil {
			output += *r.OutputTokens
			hasOutput = true
		}
		if r.CostUSD != nil {
			cost += *r.CostUSD
			hasCost = true
		}
	}
	if s.Runs > 0 {
		s.PassRate = float64(s.Passed) / float64(s.Runs)
	}
	sort.Float64s(wall)
	s.MedianWallSeconds = median(wall)
	if hasInput {
		s.InputTokens = &input
	}
	if hasOutput {
		s.OutputTokens = &output
	}
	if hasCost {
		s.CostUSD = &cost
	}
	return s
}

func median(sorted []float64) float64 {
	n := len(sorted)
	switch {
	case n == 0:
		return 0
	case n%2 == 1:
		return sorted[n/2]
	default:
		return (sorted[n/2-1] + sorted[n/2]) / 2
	}
}

func delta(before, after Summary) Delta {
	d := Delta{
		PassRate:          after.PassRate - before.PassRate,
		WallSeconds:       after.WallSeconds - before.WallSeconds,
		MedianWallSeconds: after.MedianWallSeconds - before.MedianWallSeconds,
		Turns:             after.Turns - before.Turns,
		SubagentSpawns:    after.SubagentSpawns - before.SubagentSpawns,
	}
	if before.InputTokens != nil && after.InputTokens != nil {
		v := *after.InputTokens - *before.InputTokens
		d.InputTokens = &v
	}
	if before.OutputTokens != nil && after.OutputTokens != nil {
		v := *after.OutputTokens - *before.OutputTokens
		d.OutputTokens = &v
	}
	if before.CostUSD != nil && after.CostUSD != nil {
		v := *after.CostUSD - *before.CostUSD
		d.CostUSD = &v
	}
	return d
}
