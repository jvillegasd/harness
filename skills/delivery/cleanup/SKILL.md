---
name: cleanup
description: "Retire the worktrees, local branches, review scratch, untracked task documents, and session Docker containers and volumes that finished work left behind, after an audit and only the ones the human names. Invoke only by name: \"clean up worktrees\", \"prune what merged\"."
argument-hint: "[worktree paths or branches to retire; none audits every linked worktree]"
disable-model-invocation: true
metadata:
  opencode/autoinvoke: "false"
---

Retire the worktrees, local branches, review scratch, untracked task documents, and session Docker containers and volumes that finished work left behind, losing nothing.

Worktrees or branches: $ARGUMENTS

## Why

Removing a worktree deletes its uncommitted and ignored files, and deleting a branch drops every commit no other ref holds. `harness worktree retire` owns the checks that make a removal lossless and refuses when one fails, so each skill that retires a worktree it created (`land`, `review`, `build`, `research`) calls it instead of restating them. This skill is the sweep for what those never reach: a pull request merged on the forge, an abandoned branch, a run that died.

The harness's task documents, epics, and ticket drafts under `docs/agents/` stay untracked, so `land` deletes them only with the worktree it retires, and those in a checkout that stays, such as the main one, pile up. Docker containers and volumes a session started outlive it the same way, and removing a volume deletes its data.

The audit cannot see whether another session is working in a worktree, so its `safe` is advice. The human names what goes: the paths in the invocation, or their answer to the audit.

## Steps

1. Audit. Run `git fetch --prune`, then `harness worktree audit --forge`, with `--into origin/<branch>` when pull requests target a branch other than the default. `harness worktree audit --help` defines each state and column.
2. Read the forge columns. An `unlanded` row whose `INTO` names a head had its pull request merged after the default branch rewrote its content: note `--into <that head>` for step 4. A row whose `PR` is marked `held` has an open pull request, and one marked `unavailable` is held until a rerun reads it.
3. Show the human every row with what retiring it would delete and your recommendation, and wait for the set to retire unless the invocation already named it. Recommend holding a `dirty`, `loose`, or `locked` row and any row with an open pull request.
4. Retire each named row with `harness worktree retire <path>` and the `--into` from step 2, or `harness worktree retire --branch <name>` for a branch no worktree holds. A refusal changes nothing and names its reason; answer it only as below, and otherwise hold the row.
   - Ignored paths: pass `--allow-ignored` when every listed path is regenerable build output or a task document under `docs/agents/tasks/` whose work has merged. In `stealth` mode the harness-owned artifacts under `docs/agents/` are already excluded, so `harness worktree retire` removes them without `--allow-ignored`; any ignored path outside that folder still holds the row. A local configuration file or a secret (such as `.env*` or local settings) holds the row, so the human can move it.
   - Uncommitted work: show `git -C <path> status --short`. The human chooses to commit it, to keep it with `--save-patch <file>`, or to hold the row.
   - A branch not proven landed: pass `--keep-branch` when the human wants the checkout gone and the branch kept.
   - A `loose` head: put a branch on it first (`git branch <name> <head>`) when the human wants its commits kept.
   - A `missing` row: `git worktree prune`.
5. Run `harness review prune --dry-run`, which lists every review directory whose key is neither a local nor a remote-tracking branch: a fork's `pr-<n>` and a range's `range-<base>-<sha>` are always listed. A review directory holds only a review run's scratch, its saved patches and worktree record; verdicts live on the pull request. Show the list beside step 3's rows. Run `harness review prune` only once the human approves the whole list; it cannot spare one directory, so if the human holds any, do not run it and report that. A directory it keeps records a review worktree that still exists; retire that worktree in step 4 and the directory goes with the next prune.
6. List the untracked documents the harness generated in each checkout that stays: the main one and every worktree held in step 4. `git -C <path> ls-files --others -- docs/agents/tasks docs/agents/epics docs/agents/tickets` lists them, ignored or not. For each, read its branch, pull request, or ticket links and recommend deleting it when that work has landed, its tickets were published, or its branch no longer exists, and holding it when its work is still open. Show the list beside step 3's rows and delete with `rm` only the files the human approves. Never touch a tracked file, `docs/agents/harness.json`, or the stealth config in `<git-common-dir>/harness/harness.json`.
7. When `docker` is installed and its daemon answers, list the containers and volumes this repository's sessions created: Compose projects whose `com.docker.compose.project.working_dir` label is the main checkout or one of its worktrees (`docker ps -a --filter label=com.docker.compose.project.working_dir=<path>` and `docker volume ls --filter label=com.docker.compose.project=<project>`), plus any container or volume the current session's own commands started. Show each with its state, image, and whether removing it deletes data, and recommend holding a running container or a volume nobody can regenerate. Remove only what the human approves: `docker compose -p <project> down` for a Compose project, with `--volumes` only when its volumes were approved too, otherwise `docker rm <container>` and `docker volume rm <volume>`. Leave containers, volumes, and images this repository's sessions did not create, and skip the step, saying so, when Docker is unavailable.
8. Report each worktree removed, branch deleted, patch saved, document deleted, and container or volume removed, then each row held with its reason. Remote branches stay as they are: deleting one is a forge write that belongs to `land` or to the human.
