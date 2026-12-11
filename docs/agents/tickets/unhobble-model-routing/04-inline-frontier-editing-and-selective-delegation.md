# 04 Inline frontier editing and selective delegation

## What to build

Remove mandatory implementation and small-search delegation mandates across orchestration, building, investigation, planning, and principle skills, migrating every delegation call site from role resolution to `harness models route` plus the generic `reader` and `worker` profiles (findings F1 and F3, confidence: confirmed; grounded in https://claude.dev/blog/unhobbling-agent-harnesses/, https://claude.dev/blog/which-claude-model-should-you-build-with/, https://claude.dev/blog/what-a-task-costs-on-opus-5-5/, https://claude.dev/blog/building-with-claude-sonnet-5-5/, and https://platform.claude.com/docs/en/build-with-claude/prompt-engineering/prompting-claude-opus-5).

- **Inline single-slice execution:** update `delegation`, `build` (One slice), `feature`, `bug-fix`, and `refactor` so the frontier main session writes tests, edits implementation code, and verifies results directly in one shared context window instead of forcing every edit through an `executor` role. Preserve worktree fan-out (`worker` routed via `harness models route standard` or `high`) for multi-slice epics where independent slices genuinely run in parallel.
- **Selective read delegation:** update `how`, `research`, `epic`, `you-got-this`, and `delegation` to drop the rule that forces `code-search` delegation "even when a few files answer it". State clearly when delegation pays (wide multi-file sweeps, long logs/traces, or genuinely parallel independent tracks) and when to read directly in a handful of tool calls.
- **Model routing and out-of-quota cascade failover:** rewrite `delegation` and the assigned-model launch principle to resolve compute with `harness models route <tier> [--effort <e>] [--other-family <client>] [--exclude <clients>] --json` and launch `reader` (read-only) or `worker` (write-capable) natively or through T3 Code `delegate_task`. Include explicit cost awareness so frontier models do not over-spawn subagents. When a routed client fails with a quota or rate-limit error, record that client as exhausted for the current session, re-route with `--exclude <exhausted-clients>` along the tier's configured cascade without mutating `~/.harness/state.json`, and report skipped clients in the reply. If the entire cascade is exhausted, perform non-independent work inline and report the exhausted clients rather than silently substituting an unrouted model.
- **Cost-aware escalation ladder and mandatory real check at low effort:** document the escalation order in `delegation` and `build`: start at default effort (`medium`, or `low` for mechanical changes), run a real check (tests, build, type-check, or the changed command) before declaring done so low-effort runs do not skip verification, raise `effort` only when a check fails or the fix stalls at one layer, and move up a model tier only when higher effort still fails. Keep model routing at session start or subagent boundaries rather than switching models mid-conversation so prompt caches and preserved thinking stay intact.

## Acceptance criteria

- No skill in orchestration, building, investigation, planning, or principles mandates delegating single-slice code edits to an `executor` or mandates delegating small repository lookups to `code-search`.
- Every remaining delegation instruction in those skills resolves models through `harness models route` (never `harness models role resolve`), targets `reader` or `worker`, and specifies reactive cascade failover via `--exclude <clients>` (falling back inline for non-independent work if the cascade is exhausted) when a client is out of quota.
- Multi-slice parallel epic builds still specify isolated worktrees per independent slice launched as `worker` on its routed tier.
- `build` and `delegation` state the cost-aware escalation order (real check first, then higher `effort`, then higher tier) and explicitly require running a real check before reporting code done, even at `low` effort.
- Running the Slice 01 eval baseline tasks for single-slice feature, bug fix, refactor, and small search before and after this slice shows equal or higher task pass rate with fewer subagent spawns and lower or equal cost/latency per completed task, recorded alongside the change.

## Seam

Behavioral eval and static contract seam: deterministic grep/contract checks confirming zero remaining `executor` or `code-search` mandates or `harness models role resolve` calls in the migrated skills, paired with before/after runs on the Slice 01 eval tasks and `harness skills verify`.

## Blocked by

01, 02, 03

## Out of scope

- Refactoring the `review` skill and its lens roles (covered in Slice 05).
- Slimming `jvillegasd-mode` playbooks beyond removing mandatory `executor` and `code-search` handoffs (covered in Slice 06).
- Deleting legacy role code from Go packages (covered in Slice 07).
