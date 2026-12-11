# 03 Generic reader and worker profiles

## What to build

Introduce two generic execution profiles, `reader` (`read-search` access) and `worker` (`implement` access), rendered for Claude Code, Codex, and OpenCode as the expansion step toward retiring the seven task-specific roles (finding F2 expand, confidence: confirmed; grounded in https://claude.com/resources/articles/building-agents-when-to-fold-subagents-into-your-main-agent-loop and https://raw.githubusercontent.com/anthropics/skills/main/skills/claude-api/shared/agent-design.md).

- **`reader` profile:** carries only read-search access rules, the `read-guard` PreToolUse hook on Claude Code, read-only permissions on OpenCode, Codex feature restrictions, and the shared delegate rules. It contains no task-specific prompt (no code-search formatting rules and no review-lens logic); the calling skill or brief supplies the task goal and output shape.
- **`worker` profile:** stays generic with `implement` access (no nested subagent delegation where clients enforce it, plus shared delegate rules) and accepts its tier, client, model, and effort from `harness models route` at launch time.
- **Renderer and check parity:** `harness install agents` and `harness agents check` render and verify `reader` and `worker` across Claude Code, Codex, and OpenCode, ensuring `RestrictionsMatch` rejects any widened permissions on `reader` or `worker`.
- **Coexistence during migration:** keep existing legacy role definitions rendering alongside `reader` and `worker` until Slices 04 to 06 finish migrating all skills off the legacy role names.

## Acceptance criteria

- Rendering client agents produces `reader` (`read-search` access with `read-guard` on Claude Code and read-only deny/allow rules on OpenCode) and `worker` (`implement` access) for Claude Code, Codex, and OpenCode.
- `harness agents check` passes on freshly rendered outputs and fails with `widened:` if a rendered `reader` agent loses its `read-guard` hook or gains write tools.
- `reader` definition text contains only access boundaries and delegate rules, with zero task-specific search or review-lens instructions.
- Existing legacy role rendering and tests stay green during this expansion slice.

## Seam

Agent rendering, restriction verification, and install seam: automated tests running agent `Render`, `RestrictionsMatch`, `checkOutputs`, and installer agent-component checks against temporary directories.

## Blocked by

02

## Out of scope

- Removing legacy roles (`executor`, `code-search`, `reviewer`, `review-bugs`, `review-spec`, `review-risk`) from rendering or uninstall cleanup (deferred to Slice 07).
- Updating skill instructions to stop calling legacy role names (covered in Slices 04 and 05).
