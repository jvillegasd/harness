# 07 Retire fixed roles and sync docs

## What to build

Complete the contract phase of the expand-migrate-contract refactor by removing the legacy fixed-role layer, cleaning up obsolete installed role agents, and bringing the glossary and human docs into sync with model routing (finding F2 contract, confidence: confirmed; grounded in `principle-migrate-callers-then-delete-legacy-apis` and `principle-subtract-before-you-add`).

- **Delete fixed task roles from Go and templates:** remove `executor`, `code-search`, `reviewer`, `review-bugs`, `review-spec`, and `review-risk` role definitions, role-lens inheritance, and `harness models role` subcommands from the models, agents, and picker packages, leaving only the tier/effort routing engine and the two generic profiles (`reader` and `worker`).
- **Safe state migration on load:** loading an existing `~/.harness/state.json` that still contains a legacy `models.roles` block drops those retired entries cleanly without failing, and saving omits `roles`.
- **Clean up obsolete installed agent files:** running `harness install agents` (or `harness uninstall`) removes managed legacy role agent files (`executor`, `code-search`, `reviewer`, `review-bugs`, `review-spec`, `review-risk`) from Claude Code, Codex, and OpenCode agent directories while preserving user-edited files per existing backup rules.
- **Sync glossary, README, and human docs:** update `GLOSSARY.md`, `README.md`, and the human guides (delegation, review, workflow, CLI, installation) so every term, table, and command example describes `harness models route`, tier effort, and the generic `reader`/`worker` profiles.
- **Add contract test against role regression:** add a repository test verifying that no skill, playbook, or rendered agent definition references retired role names or `harness models role`.

## Acceptance criteria

- `harness models --help` lists tier and route commands with no `role` subcommand, and `harness models role ...` returns an unknown-subcommand error pointing users to `harness models tier` and `harness models route`.
- Loading a `~/.harness/state.json` containing legacy `roles` overrides succeeds without error and drops the retired keys on save.
- `harness install agents` renders exactly two generic profiles (`reader` and `worker`) per client (6 files across Claude Code, Codex, and OpenCode) and removes previously installed managed legacy role files.
- An automated Go test confirms zero dangling references to `harness models role` or retired role names across skills, playbooks, and rendered agents.
- `go vet ./...`, `gofmt -l .`, `go test ./...`, `go build ./...`, `harness skills verify`, and `git diff --check` all pass cleanly.

## Seam

Model routing and state persistence seam plus agent rendering, restriction verification, and install seam (`go test ./internal/models/... ./internal/agents/... ./internal/install/...`) plus the new static regression test covering skills and docs.

## Blocked by

03, 04, 05, 06

## Out of scope

- Removing third-party locked skills or changing how `skills-lock.json` is verified.
- Publishing local ticket drafts to GitHub unless explicitly requested.
