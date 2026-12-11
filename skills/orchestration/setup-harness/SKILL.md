---
name: setup-harness
description: Configure a repository's tracker and critical paths for the harness.
disable-model-invocation: true
metadata:
  opencode/autoinvoke: "false"
---

# Setup Harness

Configure this repository for the harness. Explore before writing and reuse the repository's clear domain and documentation conventions; ask only when an inference would be unsafe.

## Run the command

Run `harness setup --mode tracker|local|stealth` from the repository root instead of hand-writing the config. It probes `git remote -v` for GitHub, proposes `criticalPaths` from directories that actually exist (auth, payments, migrations, infra, terraform, k8s, schemas, and similar), validates every glob before writing, preserves existing JSON keys, and prints the mode, config location, tracker, and `criticalPaths` it wrote. `harness setup --help` lists the flags.

Pick the mode from where this repository's work should live:

- `tracker`: `harness setup --mode tracker` writes `docs/agents/harness.json` with `"mode": "tracker"` and `"tracker": "github"` (or `--tracker <name>`). `harness tickets publish` pushes drafts to GitHub issues. Use it when the repository has a GitHub remote and the human tracks work in its issues.
- `local`: `harness setup --mode local` writes `docs/agents/harness.json` with `"mode": "local"` and no tracker. Epics and slices stay local under `docs/agents/`, and `harness tickets publish` refuses.
- `stealth`: `harness setup --mode stealth` writes `<git-common-dir>/harness/harness.json` with `"mode": "stealth"` and excludes `/docs/agents/` in `<git-common-dir>/info/exclude`. Nothing lands in the working tree, every linked worktree of the clone shares the config, and `harness tickets publish` refuses. Use it on unfamiliar or third-party repositories.

For another tracker, run tracker mode with `--tracker <name>` and record its native parent and dependency behavior in `docs/agents/README.md`. The harness installs no labels and no lifecycle automation: `build` computes its frontier from merged work, and ticket state lives in the tracker's native open, closed, and blocked-by state.

## Critical paths

`criticalPaths` is a list of repo-relative globs (`**` spans directories) for code where a mistake is a one-way door, such as auth, payments, migrations, and deployment configuration; `change-map` treats a match as `critical`. The command keeps existing entries and adds its proposals. Add one by hand only for a sensitive area it missed, and validate it:

- In `tracker` or `local` mode, edit `docs/agents/harness.json`.
- In `stealth` mode, edit `<git-common-dir>/harness/harness.json`; never create `docs/agents/harness.json`, which would be a tracked file and would take precedence over the stealth config.

## Report

Report the mode, the config path, the tracker you chose with its evidence, and the `criticalPaths` written.
