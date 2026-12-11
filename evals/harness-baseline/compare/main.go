// Command compare validates the baseline eval manifest and compares two JSONL
// run-record files.
//
// Usage:
//
//	go run ./evals/harness-baseline/compare --before before.jsonl --after after.jsonl [--json]
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/jvillegasd/harness/internal/eval"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("eval compare", flag.ContinueOnError)
	fs.SetOutput(stderr)
	manifestPath := fs.String("manifest", "evals/harness-baseline/manifest.json", "eval manifest to validate")
	beforePath := fs.String("before", "", "before run records (JSONL)")
	afterPath := fs.String("after", "", "after run records (JSONL)")
	asJSON := fs.Bool("json", false, "print the comparison as JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *beforePath == "" || *afterPath == "" {
		fmt.Fprintln(stderr, "usage: compare --before <before.jsonl> --after <after.jsonl> [--manifest <manifest.json>] [--json]")
		return 2
	}

	manifest, err := eval.LoadManifest(*manifestPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	before, err := eval.LoadRecords(*beforePath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	after, err := eval.LoadRecords(*afterPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if err := eval.CheckCoverage(manifest, before); err != nil {
		fmt.Fprintf(stderr, "before: %v\n", err)
		return 1
	}
	if err := eval.CheckCoverage(manifest, after); err != nil {
		fmt.Fprintf(stderr, "after: %v\n", err)
		return 1
	}
	comparison, err := eval.Compare(before, after)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}

	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(comparison); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0
	}
	printComparison(stdout, manifest, comparison)
	return 0
}

func printComparison(w io.Writer, manifest eval.Manifest, c eval.Comparison) {
	fmt.Fprintf(w, "eval %s\n", manifest.Name)
	fmt.Fprintf(w, "runs: %d -> %d (%d passed -> %d passed)\n", c.Before.Runs, c.After.Runs, c.Before.Passed, c.After.Passed)
	fmt.Fprintf(w, "pass rate: %.3f -> %.3f (%+.3f)\n", c.Before.PassRate, c.After.PassRate, c.Delta.PassRate)
	fmt.Fprintf(w, "wall seconds: %.1f -> %.1f (%+.1f)\n", c.Before.WallSeconds, c.After.WallSeconds, c.Delta.WallSeconds)
	fmt.Fprintf(w, "median wall seconds: %.1f -> %.1f (%+.1f)\n", c.Before.MedianWallSeconds, c.After.MedianWallSeconds, c.Delta.MedianWallSeconds)
	fmt.Fprintf(w, "turns: %d -> %d (%+d)\n", c.Before.Turns, c.After.Turns, c.Delta.Turns)
	fmt.Fprintf(w, "subagent spawns: %d -> %d (%+d)\n", c.Before.SubagentSpawns, c.After.SubagentSpawns, c.Delta.SubagentSpawns)
	if c.Before.InputTokens != nil && c.After.InputTokens != nil {
		fmt.Fprintf(w, "input tokens: %d -> %d (%+d)\n", *c.Before.InputTokens, *c.After.InputTokens, *c.Delta.InputTokens)
	}
	if c.Before.OutputTokens != nil && c.After.OutputTokens != nil {
		fmt.Fprintf(w, "output tokens: %d -> %d (%+d)\n", *c.Before.OutputTokens, *c.After.OutputTokens, *c.Delta.OutputTokens)
	}
	if c.Before.CostUSD != nil && c.After.CostUSD != nil {
		fmt.Fprintf(w, "cost usd: %.4f -> %.4f (%+.4f)\n", *c.Before.CostUSD, *c.After.CostUSD, *c.Delta.CostUSD)
	}
}
