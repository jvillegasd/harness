# 01 Eval baseline and unattended signals

## What to build

Add the measurement baseline and unattended run signals needed before loosening harness constraints (finding F7, confidence: likely; grounded in https://claude.dev/blog/unhobbling-agent-harnesses/, https://platform.claude.com/docs/en/build-with-claude/prompt-engineering/prompting-claude-opus-5-5, and https://raw.githubusercontent.com/anthropics/skills/main/skills/claude-api/shared/harness-audit.md).

First, create a repeatable local eval manifest covering 10 to 15 representative harness tasks (single-slice feature, bug fix, refactor, wide repository search, blind review, and unattended run). Each task carries an explicit pass/fail outcome check, and the eval protocol records a portable metric row per run: pass/fail outcome, wall-clock seconds, turn count, subagent spawn count, and token/cost usage where the client exposes it. Open question from F7 (confidence: likely): settle the exact portable usage fields available across Claude Code, Codex, OpenCode, and Antigravity without coupling the manifest to Claude-only telemetry.

Second, update unattended autopilot behavior with two lightweight signals:

- **Friction reporting:** when an unattended run hits a broken skill, missing tool, or environment defect, it appends a structured friction entry (describing what broke, without secrets or file contents) to a durable friction log and continues or parks the affected unit, rather than diverting mid-task to branch and open a separate pull request for the broken skill.
- **Elapsed-time pacing:** when an unattended run has a time budget or runs across multiple long phases, instructions surface elapsed time so the model can pace parallel work and completion cleanly while keeping any hard harness timeout as the backstop.

## Acceptance criteria

- A local eval manifest with 10 to 15 representative tasks and pass/fail outcome checks exists, along with a documented and executable comparison format that records outcome, wall-clock duration, turns, subagent spawns, and available token/cost totals per run.
- Unattended autopilot instructions specify appending structured secret-free friction entries instead of branching mid-task to open a separate skill-fix pull request when a harness skill or environment issue occurs.
- Unattended autopilot instructions specify surfacing elapsed time (and budget when present) on long or parallel runs without replacing hard stop timeouts.
- Repository checks (`go test ./...`, `harness skills verify`) pass.

## Seam

Behavioral eval and static contract seam: validate manifest schema and comparison output through automated tests or a deterministic check command, and verify skill integrity with `harness skills verify` and `go test ./...`.

## Blocked by

none

## Out of scope

- Removing fixed roles or modifying delegation mandates (covered in Slices 02 to 07).
- Building an external telemetry backend or modifying third-party clients to emit token counts they do not already expose.
