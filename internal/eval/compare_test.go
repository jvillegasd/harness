package eval

import (
	"math"
	"reflect"
	"strings"
	"testing"
)

func record(task string, pass bool, wall float64, turns, spawns int) RunRecord {
	return RunRecord{TaskID: task, Pass: pass, WallSeconds: wall, Turns: turns, SubagentSpawns: spawns, Client: "claude", Model: "opus"}
}

func TestCompareAggregatesAndDeltas(t *testing.T) {
	before := []RunRecord{
		record("t1", true, 10, 5, 1),
		record("t2", true, 30, 9, 3),
		record("t3", false, 20, 4, 0),
	}
	after := []RunRecord{
		record("t1", true, 8, 4, 1),
		record("t2", true, 20, 6, 1),
		record("t3", true, 12, 3, 0),
	}
	c, err := Compare(before, after)
	if err != nil {
		t.Fatal(err)
	}
	if c.Before.Runs != 3 || c.Before.Passed != 2 || c.Before.PassRate != 2.0/3.0 {
		t.Errorf("before = %+v", c.Before)
	}
	if c.Before.WallSeconds != 60 || c.Before.MedianWallSeconds != 20 || c.Before.Turns != 18 || c.Before.SubagentSpawns != 4 {
		t.Errorf("before aggregates = %+v", c.Before)
	}
	if c.After.Runs != 3 || c.After.Passed != 3 || c.After.PassRate != 1 {
		t.Errorf("after = %+v", c.After)
	}
	if c.After.WallSeconds != 40 || c.After.MedianWallSeconds != 12 || c.After.Turns != 13 || c.After.SubagentSpawns != 2 {
		t.Errorf("after aggregates = %+v", c.After)
	}
	if want := 1 - 2.0/3.0; math.Abs(c.Delta.PassRate-want) > 1e-12 {
		t.Errorf("pass rate delta = %v, want %v", c.Delta.PassRate, want)
	}
	if c.Delta.WallSeconds != -20 || c.Delta.MedianWallSeconds != -8 || c.Delta.Turns != -5 || c.Delta.SubagentSpawns != -2 {
		t.Errorf("delta = %+v", c.Delta)
	}
	if c.Delta.InputTokens != nil || c.Delta.OutputTokens != nil || c.Delta.CostUSD != nil {
		t.Errorf("usage delta appeared without usage: %+v", c.Delta)
	}
}

func TestCompareMedianAveragesMiddlePair(t *testing.T) {
	before := []RunRecord{record("t1", true, 10, 0, 0), record("t2", true, 30, 0, 0)}
	after := []RunRecord{record("t1", true, 10, 0, 0), record("t2", true, 30, 0, 0)}
	c, err := Compare(before, after)
	if err != nil {
		t.Fatal(err)
	}
	if c.Before.MedianWallSeconds != 20 {
		t.Errorf("median = %v, want 20", c.Before.MedianWallSeconds)
	}
}

func TestCompareSumsOptionalUsage(t *testing.T) {
	usage := func(r RunRecord, in, out int64, cost float64) RunRecord {
		r.InputTokens, r.OutputTokens, r.CostUSD = &in, &out, &cost
		return r
	}
	before := []RunRecord{
		usage(record("t1", true, 1, 1, 0), 100, 50, 0.10),
		usage(record("t2", true, 1, 1, 0), 200, 100, 0.20),
	}
	after := []RunRecord{
		usage(record("t1", true, 1, 1, 0), 90, 40, 0.09),
		usage(record("t2", true, 1, 1, 0), 180, 90, 0.18),
	}
	c, err := Compare(before, after)
	if err != nil {
		t.Fatal(err)
	}
	if c.Before.InputTokens == nil || *c.Before.InputTokens != 300 || *c.Before.OutputTokens != 150 || math.Abs(*c.Before.CostUSD-0.30) > 1e-9 {
		t.Errorf("before usage = %+v", c.Before)
	}
	if c.Delta.InputTokens == nil || *c.Delta.InputTokens != -30 || *c.Delta.OutputTokens != -20 || math.Abs(*c.Delta.CostUSD+0.03) > 1e-9 {
		t.Errorf("usage delta = %+v", c.Delta)
	}
}

func TestCompareOmitsUsageDeltaWhenOneSideLacksIt(t *testing.T) {
	in := int64(100)
	withUsage := record("t1", true, 1, 1, 0)
	withUsage.InputTokens = &in
	without := record("t1", true, 1, 1, 0)
	c, err := Compare([]RunRecord{withUsage}, []RunRecord{without})
	if err != nil {
		t.Fatal(err)
	}
	if c.Before.InputTokens == nil || *c.Before.InputTokens != 100 {
		t.Errorf("before usage = %+v", c.Before.InputTokens)
	}
	if c.After.InputTokens != nil {
		t.Errorf("after usage = %+v, want nil", c.After.InputTokens)
	}
	if c.Delta.InputTokens != nil {
		t.Errorf("delta usage = %+v, want nil", c.Delta.InputTokens)
	}
}

func TestCompareRejectsMismatchedTaskSets(t *testing.T) {
	if _, err := Compare([]RunRecord{record("t1", true, 1, 1, 0)}, []RunRecord{record("t2", true, 1, 1, 0)}); err == nil || !strings.Contains(err.Error(), "t1") {
		t.Errorf("err = %v", err)
	}
	if _, err := Compare([]RunRecord{record("t1", true, 1, 1, 0), record("t1", false, 2, 2, 0)}, []RunRecord{record("t1", true, 1, 1, 0)}); err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Errorf("err = %v", err)
	}
	if _, err := Compare(nil, nil); err == nil {
		t.Error("Compare accepted empty sides")
	}
}

func TestCompareIsOrderIndependent(t *testing.T) {
	before := []RunRecord{record("t1", true, 10, 5, 1), record("t2", false, 30, 9, 3)}
	after := []RunRecord{record("t2", true, 20, 6, 1), record("t1", true, 8, 4, 1)}
	shuffledBefore := []RunRecord{before[1], before[0]}
	shuffledAfter := []RunRecord{after[1], after[0]}
	a, err := Compare(before, after)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Compare(shuffledBefore, shuffledAfter)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(a, b) {
		t.Errorf("order changed the comparison:\n%+v\n%+v", a, b)
	}
}
