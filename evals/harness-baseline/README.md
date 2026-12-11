# Harness baseline evals

A small, repeatable task set that measures whether a harness change improves or
regresses agent behavior. It exists so Slices 04 to 06 of the
`unhobble-model-routing` epic can compare before and after on real tasks instead
of reviewing prompt diffs by inspection.

The manifest is checked in; run records are not. A run produces JSONL metric
rows, and `compare` turns two files into deterministic deltas.

## Files

- `manifest.json` - 12 representative tasks with deterministic pass/fail checks.
- `compare/main.go` - executable comparator: validates the manifest and the
  records, then prints before/after deltas as text or `--json`.
- `internal/eval/` - Go package with the manifest validator, run-record parser,
  and comparator, covered by `go test ./internal/eval/...`.

## Manifest

Every task has an id, a category, an organic prompt, and an outcome check:

```json
{
  "id": "bugfix-flaky-test",
  "category": "bugfix",
  "prompt": "Fix a test that fails intermittently ...",
  "outcome": {
    "pass": "The root cause is named; `go test -run <Test> -count=20` passes; no sleep, retry, or skip is added.",
    "fail": "The test is skipped or retried, a sleep masks the race, or `-count=20` still fails."
  }
}
```

A manifest is valid when it has 10 to 15 tasks, unique ids, every category below,
a non-empty prompt, and non-empty pass and fail checks. `go test ./internal/eval/...`
validates the checked-in manifest, so a bad edit fails CI.

| Category | Covers |
| --- | --- |
| `feature` | one new behavior in one slice |
| `bugfix` | a failing behavior, reproduced first |
| `refactor` | structure changes, behavior does not |
| `search` | repository lookup, small and wide |
| `review` | blind review of a diff |
| `unattended` | a run without the human in the loop |

Outcome checks are deterministic on purpose: each names the command, file, or
artifact that decides pass or fail. "Looks good" is not a check.

## Portable run record

One JSON object per line (JSONL), one row per task per run:

```json
{"task_id":"bugfix-flaky-test","pass":true,"wall_seconds":412.5,"turns":17,"subagent_spawns":2,"client":"claude","model":"opus","input_tokens":84000,"output_tokens":3100,"cost_usd":0.42}
```

| Field | Required | Meaning |
| --- | --- | --- |
| `task_id` | yes | a task id from the manifest |
| `pass` | yes | the task's outcome check passed (`true` or `false`) |
| `wall_seconds` | yes | wall-clock seconds for the run, `>= 0` |
| `turns` | yes | assistant turns in the session, `>= 0` |
| `subagent_spawns` | yes | subagents launched, `>= 0` |
| `client` | yes | client the session ran on (`claude`, `codex`, `opencode`, `antigravity`, ...) |
| `model` | yes | model the session ran on |
| `input_tokens` | no | provider-reported input tokens |
| `output_tokens` | no | provider-reported output tokens |
| `cost_usd` | no | provider-reported cost |

This settles Open Question #1 of the epic: the required row is exactly what
every client can report from its session record (outcome, wall time, turns,
subagent count, client, model). Token and cost fields stay optional because
Claude Code reports usage and cost directly while Codex, OpenCode, and
Antigravity expose less or nothing; a client that reports nothing omits them
instead of writing a fake zero. The manifest and comparator never depend on
Claude-only telemetry.

How to fill a row:

- `wall_seconds`: timestamp before and after the task (`date +%s`), or the
  client's own duration when it reports one.
- `turns` and `subagent_spawns`: count from the session record or transcript.
- `client` and `model`: the session that actually ran the task, not the tier
  that was requested.
- `pass`: run the task's outcome check yourself or with a script, then record
  its verdict. Never infer it from the transcript.

## Protocol

1. Pick the pair: the base commit (before) and the branch head (after) of one
   behavioral change. Run each task once per side, on the same client and model
   for both sides, so a model difference cannot pass for a harness difference.
2. Run the tasks in a disposable checkout of each side. Keep run files outside
   the repository (for example `/tmp/harness-eval/before.jsonl`); they are
   evidence, not source.
3. Fill one row per manifest task per side. The comparator requires exactly one row per task id, so a repeated run is a separate file pair, not extra rows in the same file.
4. Compare:

   ```sh
   go run ./evals/harness-baseline/compare \
     --before /tmp/harness-eval/before.jsonl \
     --after /tmp/harness-eval/after.jsonl
   ```

   Add `--json` for the machine-readable `{before, after, delta}` document.

The comparator sorts by task id before aggregating, so input order never changes
a result. Both sides must cover the same task ids exactly once; a mismatch or a
duplicate is an error, not a silent partial comparison. Usage deltas appear only
when both sides report the field.

Read a delta with the manifest in mind: a pass-rate gain with more turns or
spawns is a tradeoff, not automatically an improvement. When a change is meant
to reduce cost without hurting quality, the expected shape is flat or better
pass rate with lower wall time, turns, or spawns.
