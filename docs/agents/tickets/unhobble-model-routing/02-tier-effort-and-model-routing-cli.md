# 02 Tier effort and model routing CLI

## What to build

Expand the `harness models` CLI and state schema so compute routing works directly on capability tiers and effort levels without naming task-specific roles (findings F2 expand and F6, confidence: confirmed; grounded in https://claude.dev/blog/spending-your-effort/, https://claude.dev/blog/which-claude-model-should-you-build-with/, https://claude.dev/blog/what-a-task-costs-on-opus-5-5/, and https://claude.dev/blog/building-with-claude-sonnet-5-5/).

- **Per-tier effort and fallback cascade configuration:** extend `harness models tier set <tier> [--client <c>] [--model <m>] [--effort <e>] [--fallback <c1,c2,...>]` (allowing `--effort` or `--fallback` to be updated on an existing tier binding without restating `--client`) so each tier can store a default effort level and an ordered fallback cascade of clients (for example `claude > antigravity > codex > opencode`). Validate effort against the target client and model catalog, reject unknown or duplicate clients in `--fallback` (and require a pinned model for `opencode` when `opencode` appears in the cascade), and fall back to client default effort with an explicit `note` when a model does not accept the requested effort. Show tier effort and fallback order in `harness models show`, `harness models tier show`, and the interactive `harness models` picker.
- **Deterministic cascade routing command:** add `harness models route <tier> [--client <c>] [--effort <e>] [--other-family <current-client>] [--exclude <c1,c2>] [--json]`. It walks the tier's ordered cascade (primary client followed by configured `--fallback` clients, or a deterministic default cascade of remaining runnable clients when `--fallback` is unset), skips every client listed in `--exclude`, and resolves `{tier, client, model, effort, source, note, fallbacks}` directly from tier configuration, launch overrides, and catalog availability.
- **Cross-family and out-of-quota selection (`--other-family`, `--exclude`):** when `--other-family <current-client>` is passed for blind review or independent verification, resolution walks the tier's cascade in order and picks the first runnable, non-excluded client from a different model family than `<current-client>`. When `--exclude <c1,c2>` skips an exhausted or unavailable client (or when `--other-family` has no alternative family left), resolution picks the next runnable candidate in cascade order and records the reason in `note`. When every candidate in the cascade is excluded or unrunnable, the command exits non-zero with a clear message naming what was skipped.
- **Budget-aware default tier effort calibration:** default `heavy`, `high`, and `standard` tiers to `medium` effort (or the client's default when `medium` is unsupported) and `fast` to `low` (or client default), rather than forcing `high` effort unconditionally. Users who want lower cost can keep `medium` or `low` and bind tiers to cheaper models (such as Sonnet-class or OpenCode models), while raising effort per tier with `harness models tier set` or per call with `harness models route --effort high` only when needed.
- **Backward compatibility during expansion:** keep existing `harness models role` subcommands and saved role overrides working unchanged until callers migrate in Slices 04 to 06.

## Acceptance criteria

- `harness models tier set high --client claude --fallback antigravity,codex --effort medium` persists the primary client, ordered fallback cascade, and effort in saved model state, rejects unsupported efforts or unknown/duplicate fallback clients with a clear error, and displays both effort and cascade order in `harness models show` and `harness models tier show --json`.
- `harness models route high --json` walks the tier cascade and returns valid JSON with `tier`, `client`, `model`, `effort`, `source`, `note`, and `fallbacks` without naming any role, defaulting `effort` to `medium` (or client default) unless overridden by tier config or `--effort`.
- `harness models route high --other-family claude --json` picks the first runnable non-Claude client in the tier's cascade (for example `antigravity` before `codex` under `claude > antigravity > codex`), and falls back with a non-empty explanatory `note` when no other family is runnable.
- `harness models route high --other-family claude --exclude antigravity --json` skips both `claude` (same family) and `antigravity` (excluded), resolves the next runnable client (`codex`) with `note` naming what was skipped, and exits non-zero when every client in the cascade is excluded or unrunnable.
- The interactive `harness models` picker lets the user inspect and update tier effort and fallback order alongside tier client and model.
- Existing `harness models role` tests and commands remain green throughout this slice.

## Seam

Model routing and state persistence seam: package and CLI tests invoking `harness models` commands, state `Load`/`Save`, and picker edits against temporary state files and stubbed client catalogs.

## Blocked by

none

## Out of scope

- Deleting `harness models role` or legacy role overrides (deferred to Slice 07 contract phase).
- Changing installed client agent definitions or skill files (covered in Slices 03 to 06).
