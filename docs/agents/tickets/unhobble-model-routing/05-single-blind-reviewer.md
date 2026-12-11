# 05 Single blind reviewer

## What to build

Consolidate the multi-lens review architecture (`reviewer`, `review-bugs`, `review-spec`, `review-risk`) and intermediate proof/fix/recheck executor hops into one blind reviewer pass whose effort scales with review level and risk, guided by the `review` skill (findings F4 and F6, confidence: confirmed; grounded in https://claude.dev/blog/how-the-claude-code-team-thinks-about-verification/, https://claude.dev/blog/spending-your-effort/, https://claude.dev/blog/what-a-task-costs-on-opus-5-5/, https://platform.claude.com/docs/en/build-with-claude/prompt-engineering/prompting-claude-opus-5, and https://claude.dev/blog/unhobbling-agent-harnesses/).

- **One blind reviewer scaled to review level and risk:** replace the three static lens roles with one fresh `reader` blind to conversation history, author rationale, plans, and PR body. At review level `medium` (the default), resolve it with `harness models route high --other-family <session-client> --json` so it walks the `high` tier cascade and honors the user's configured tier effort (default `medium`, respecting tight budgets). Pass `--effort high` only when review level is `high` or the diff touches critical paths. If the chosen client fails out of quota, re-route along the cascade with `--exclude <exhausted-clients>`; if no alternative family has quota left, report the review `unverified` in interactive sessions (never silently substituting the same family) or run an explicitly marked `single-family` blind check in `autopilot`. Keep large-diff module slicing only when a diff exceeds what one context can inspect cleanly.
- **Unified review criteria in one brief:** fold bug hunting, requirements tracing, and risk categories into one concise review brief template inside the `review` skill instead of maintaining separate specialist lens roles.
- **Direct reproduction and repair in the main session:** keep the proof-by-run discipline (findings survive only when reproduced or proven by conflicting citations; dropped findings are counted), but let the main session reproduce and fix confirmed findings directly on the owned branch instead of spawning separate proof and fix executors. Keep `harness review target`, `snapshot`, `worktree` (for foreign targets), and `verdict` comments unchanged so `/land` merge gating continues working identically.
- **Optional second round instead of stacked reviewers:** when `review` level is `high` and confirmed fixes landed, allow one focused follow-up check on the repair delta with prior-round context (building on earlier findings rather than re-hunting from scratch), without maintaining separate specialist lens roles.

## Acceptance criteria

- The `review` skill launches a single blind `reader` resolved with `harness models route high --other-family <client> --json` at review level `medium`, adds `--effort high` only at review level `high` or when the diff touches critical paths, and re-routes along the tier cascade with `--exclude` on quota failure (reporting `unverified` interactively rather than silently dropping cross-family independence when no other family remains).
- Bug hunting, requirements tracing, and risk inspection are covered inside one concise review brief with no separate lens role files required.
- Existing `harness review` and `harness land` Go tests pass unchanged, confirming verdict comment posting, patch-id staleness checks, and merge holds still hold.
- Running the Slice 01 review eval tasks before and after this slice demonstrates equal defect recall on seeded bugs with fewer subagent launches and lower cost per review, recorded alongside the change.

## Seam

Review verdict and landing gate seam (`go test ./internal/review/... ./internal/land/...`) paired with the Slice 01 behavioral eval seam for defect recall and subagent count, plus static verification that `review` no longer calls `harness models role resolve` or names lens roles.

## Blocked by

01, 02, 03

## Out of scope

- Changing `/land` merge-hold semantics, verdict comment marker syntax, or review levels (`off`, `medium`, `high`).
- Removing legacy lens role files and Go registrations from the agent renderer (deferred to Slice 07).
