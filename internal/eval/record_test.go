package eval

import (
	"encoding/json"
	"strings"
	"testing"
)

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

const requiredRow = `{"task_id":"t1","pass":true,"wall_seconds":12.5,"turns":4,"subagent_spawns":1,"client":"claude","model":"opus"}`

func TestParseRecordRequiredFieldsOnly(t *testing.T) {
	r, err := ParseRecord([]byte(requiredRow))
	if err != nil {
		t.Fatal(err)
	}
	if r.TaskID != "t1" || !r.Pass || r.WallSeconds != 12.5 || r.Turns != 4 || r.SubagentSpawns != 1 || r.Client != "claude" || r.Model != "opus" {
		t.Fatalf("record = %+v", r)
	}
	if r.InputTokens != nil || r.OutputTokens != nil || r.CostUSD != nil {
		t.Errorf("absent usage did not stay nil: %+v", r)
	}
}

func TestParseRecordWithUsage(t *testing.T) {
	row := `{"task_id":"t1","pass":false,"wall_seconds":0,"turns":0,"subagent_spawns":0,"client":"opencode","model":"m","input_tokens":1200,"output_tokens":340,"cost_usd":0.25}`
	r, err := ParseRecord([]byte(row))
	if err != nil {
		t.Fatal(err)
	}
	if r.Pass {
		t.Error("explicit pass:false read as true")
	}
	if r.InputTokens == nil || *r.InputTokens != 1200 || r.OutputTokens == nil || *r.OutputTokens != 340 || r.CostUSD == nil || *r.CostUSD != 0.25 {
		t.Fatalf("usage = %+v", r)
	}
}

func TestParseRecordRejectsMissingRequiredFields(t *testing.T) {
	for _, field := range []string{"task_id", "pass", "wall_seconds", "turns", "subagent_spawns", "client", "model"} {
		row := map[string]any{"task_id": "t1", "pass": true, "wall_seconds": 1, "turns": 1, "subagent_spawns": 0, "client": "c", "model": "m"}
		delete(row, field)
		raw := mustJSON(t, row)
		if _, err := ParseRecord(raw); err == nil || !strings.Contains(err.Error(), field) {
			t.Errorf("missing %s: err = %v", field, err)
		}
	}
}

func TestParseRecordRejectsNegativeValues(t *testing.T) {
	for name, row := range map[string]string{
		"wall":   `{"task_id":"t1","pass":true,"wall_seconds":-1,"turns":0,"subagent_spawns":0,"client":"c","model":"m"}`,
		"turns":  `{"task_id":"t1","pass":true,"wall_seconds":1,"turns":-1,"subagent_spawns":0,"client":"c","model":"m"}`,
		"spawns": `{"task_id":"t1","pass":true,"wall_seconds":1,"turns":0,"subagent_spawns":-1,"client":"c","model":"m"}`,
		"input":  `{"task_id":"t1","pass":true,"wall_seconds":1,"turns":0,"subagent_spawns":0,"client":"c","model":"m","input_tokens":-1}`,
		"output": `{"task_id":"t1","pass":true,"wall_seconds":1,"turns":0,"subagent_spawns":0,"client":"c","model":"m","output_tokens":-1}`,
		"cost":   `{"task_id":"t1","pass":true,"wall_seconds":1,"turns":0,"subagent_spawns":0,"client":"c","model":"m","cost_usd":-0.1}`,
	} {
		if _, err := ParseRecord([]byte(row)); err == nil {
			t.Errorf("%s: negative value accepted", name)
		}
	}
}

func TestParseRecordsSkipsBlankLinesAndReportsLine(t *testing.T) {
	input := "\n" + requiredRow + "\n\n" + `{"task_id":"t2"}` + "\n"
	_, err := ParseRecords(strings.NewReader(input))
	if err == nil || !strings.Contains(err.Error(), "line 4") {
		t.Fatalf("err = %v, want a line 4 error", err)
	}
	records, err := ParseRecords(strings.NewReader("\n" + requiredRow + "\n\n"))
	if err != nil || len(records) != 1 {
		t.Fatalf("records = %v, err = %v", records, err)
	}
}

func TestCheckCoverage(t *testing.T) {
	m := validManifest()
	var records []RunRecord
	for _, task := range m.Tasks {
		records = append(records, RunRecord{TaskID: task.ID, Client: "c", Model: "m"})
	}
	if err := CheckCoverage(m, records); err != nil {
		t.Fatal(err)
	}
	if err := CheckCoverage(m, records[1:]); err == nil || !strings.Contains(err.Error(), records[0].TaskID) {
		t.Errorf("missing record: err = %v", err)
	}
	extra := append(records, RunRecord{TaskID: "not-in-manifest", Client: "c", Model: "m"})
	if err := CheckCoverage(m, extra); err == nil || !strings.Contains(err.Error(), "not-in-manifest") {
		t.Errorf("extra record: err = %v", err)
	}
}
