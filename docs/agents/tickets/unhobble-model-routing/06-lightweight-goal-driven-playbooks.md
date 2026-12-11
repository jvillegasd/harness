# 06 Lightweight goal-driven playbooks

## What to build

Slim `jvillegasd-mode` and its playbooks so they state goals, completion criteria, verification surfaces, and load-bearing order instead of rigid step-by-step choreography (finding F5, confidence: confirmed; grounded in https://claude.dev/blog/unhobbling-agent-harnesses/, https://claude.dev/blog/the-new-rules-of-context-engineering-for-claude-5-generation-models/, and https://raw.githubusercontent.com/anthropics/skills/main/skills/claude-api/shared/harness-audit.md).

- **Drop mandatory todo ceremony for simple tasks:** keep the task checklist for multi-step or multi-slice work where tracking helps the human follow progress, without forcing verbatim copying of every playbook sentence before starting a small task.
- **Scope parallel design fan-out to one-way doors:** update `feature`, `bug-fix`, `refactor`, and `design` so launching three or more parallel subagents for `Design It Twice` applies only to one-way architectural decisions or public contracts, not to every routine change that crosses a function boundary.
- **Calibrate Finish gates to blast radius while keeping `/land` intact:** always run `harness change-map` so the pull request description keeps the `Tiers:` line enforced by `harness land check`, while dropping long manual chat prose ceremony when `maxTier` is `tests-docs` or `mechanical` unless the human asks for a detailed map. Keep independent verification (`verify-work` / `verify-<app>`) and blind `review` at the human's configured level before opening pull requests.
- **Make cross-family trail audits opt-in:** in `autopilot` and `you-got-this`, keep a concise `Decisions` trail for unattended runs, but run an extra cross-family audit subagent only when requested or on high-blast-radius unattended runs rather than unconditionally on every run.
- **Keep load-bearing invariants:** preserve the ordering rules that genuinely prevent defects (reproduce before fixing in `bug-fix`, pin behavior before reshaping in `refactor`, verify on the real running surface before declaring done, and never merge without human authorization or explicit `full`).

## Acceptance criteria

- `jvillegasd-mode` and its playbooks no longer require verbatim todo-list copying for simple tasks, three-agent design fan-out on every function-boundary edit, long manual change-map prose on `tests-docs`-only changes (while still preserving the `Tiers:` line `harness land check` requires on pull requests), or an unconditional cross-family trail audit subagent on every run.
- Load-bearing invariants (reproduce before fix, characterization pin before refactor, real-surface verification, human merge gate, and `unslop`/evidence labeling in replies) remain explicitly stated.
- No playbook references retired role names (`executor`, `code-search`, `reviewer`, `review-bugs`, `review-spec`, `review-risk`) or `harness models role resolve`.
- Running the Slice 01 eval tasks before and after this slice shows preserved pass rate on feature, bug-fix, refactor, and unattended tasks with reduced turn count and overhead, recorded alongside the change.

## Seam

Behavioral eval and static contract seam: before/after comparison on the Slice 01 eval tasks, plus `harness skills verify`, `go test ./...`, and static verification of zero legacy role references across playbooks.

## Blocked by

01, 04, 05

## Out of scope

- Removing `jvillegasd-mode` itself or collapsing distinct UI/motion playbooks (such as Emil Kowalski's UI/mobile playbooks).
- Changing `FLOOR.md` rules or `/land` behavior.
