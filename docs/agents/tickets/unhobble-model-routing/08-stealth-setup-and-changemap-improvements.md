# 08 Stealth setup and change-map improvements

## What to build

Add deterministic repository setup with three explicit modes (`tracker`, `local`, and `stealth`) and upgrade `harness change-map`, `harness tickets`, and `worktree`/`cleanup` hygiene so the harness works cleanly on both owned and unfamiliar third-party repositories.

- **Three repository setup modes via `harness setup` and `setup-harness`:**
  - `tracker`: writes committed repository config with `"mode": "tracker"`, `"tracker": "github"` (or another named tracker), and validated `criticalPaths`.
  - `local`: writes committed repository config with `"mode": "local"` (omitting `"tracker"`) and validated `criticalPaths`, keeping epics and slices local.
  - `stealth`: writes config with `"mode": "stealth"` and validated `criticalPaths` into the clone's shared git common directory (`<git-common-dir>/harness/harness.json`) and adds `/docs/agents/` to `<git-common-dir>/info/exclude` (reusing the same shared exclude mechanism as `harness resume init`). Leaves zero files in the working tree, shares the stealth config automatically across every linked worktree of the clone, and never creates a trackable config file in the repository.
  - Deterministic probing in `harness setup [--mode tracker|local|stealth]`: inspects `git remote -v` for GitHub detection, proposes `criticalPaths` candidates from actual repository directories (such as auth, payments, migrations, infra, terraform, k8s, schemas), validates every glob before writing, preserves existing keys, and prints what mode, config location, tracker, and `criticalPaths` were written. Update `setup-harness` and `change-map` skills so adding a new `criticalPath` in `stealth` mode updates the stealth config instead of creating a tracked file.
- **Mode-aware `harness tickets` and stealth `worktree`/`cleanup` hygiene:**
  - `harness tickets publish` reads the effective config (committed config first, then stealth config) and refuses with a clear mode-specific error when `"mode"` is `"local"` or `"stealth"`.
  - `harness worktree retire` and `cleanup` recognize excluded harness artifacts under `/docs/agents/` in `stealth` mode as harness-owned rather than holding worktree retirement as unknown ignored files.
- **`harness change-map` upgrades for polyglot and third-party repositories:**
  - Read committed repository config first and fall back to `<git-common-dir>/harness/harness.json` when no committed config exists, never allowing stealth config to weaken committed base `criticalPaths`. Remove the duplicate config load on each run.
  - Expand default base branch resolution beyond `origin/HEAD` and `main` to also check `master` before failing with unknown base ref.
  - Expand polyglot test file classification to include Python (`test_*.py`, `*_test.py`), Ruby (`*_spec.rb`), Java/Kotlin (`*Test.java`, `*Test.kt`), and Swift (`*Tests.swift`) alongside existing Go/JS/TS patterns.
  - Expand built-in critical path patterns to cover `**/Dockerfile.*`, `**/docker-compose*.yml`, `**/*.prisma`, `**/.gitlab-ci.yml`, `**/helm/**`, `**/k8s/**`, `**/CODEOWNERS`, `**/auth/**`, and `**/security/**`, and expand agent-instruction detection to cover `.claude/rules/**` and `.agents/**`.
  - Include `mode`, `maxTier`, and per-file `added` and `deleted` line counts in `harness change-map --json` output so `review`, `open-pr`, and `change-map` consume blast radius directly.

## Acceptance criteria

- `harness setup --mode stealth` writes valid JSON to `<git-common-dir>/harness/harness.json`, adds `/docs/agents/` to `<git-common-dir>/info/exclude`, leaves `git status --short` completely clean, and makes the configured `criticalPaths` visible from both the main checkout and any linked worktree.
- `harness setup --mode tracker` and `harness setup --mode local` write valid committed-path config with `"mode"` set accordingly, preserve pre-existing JSON keys, and reject invalid globs before writing.
- `harness tickets publish` refuses with a clear mode-specific message in both `local` and `stealth` modes.
- `harness change-map --json` reads stealth config when no committed config exists, preserves committed base `criticalPaths` precedence when both exist, resolves `master` when `origin/HEAD` and `main` are absent, classifies Python/Ruby/Java/Kotlin/Swift test files as `tests-docs`, classifies the added modern critical paths as `critical`, and includes `mode`, `maxTier`, and per-file `added`/`deleted` counts in JSON output.
- `harness worktree retire` retires a linked worktree containing only excluded stealth `/docs/agents/` artifacts without failing over unknown ignored files.
- `go test ./...`, `go vet ./...`, and `harness skills verify` pass.

## Seam

Repository setup, change-map, and worktree stealth seam: automated Go package and CLI tests driving `harness setup`, `harness change-map --json`, `harness tickets publish`, and `harness worktree retire` against synthetic git repositories with linked worktrees, both `main` and `master` default branches, and polyglot file fixtures.

## Blocked by

none

## Out of scope

- Auto-running external project test suites or persisting build/lint commands in `harness.json`.
- Changing `harness land check` merge-hold rules for PR descriptions (`Tiers:` line remains enforced).
