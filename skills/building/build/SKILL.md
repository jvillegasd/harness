---
name: build
description: "Build one ticket or request with TDD, or a settled epic's slices unattended as atomic pull-request branches, stacked or independent by blast radius, then verify, map, review, and optionally open the pull requests. Invoke only by name: \"/build the export epic\", \"/build ticket 12\"."
argument-hint: "[a request, ticket, epic path, slice numbers, or tracker query; add \"keep it local\" to skip the pull requests]"
disable-model-invocation: true
metadata:
  opencode/autoinvoke: "false"
---

Build what was asked, sized by the input. **One slice** (a plain request, one ticket, or an epic that has only one slice) is built under this session's lead with `tdd`: the session writes each failing test, turns it green, and verifies it in one shared context window. **Several slices** (an epic or a set of tickets with more than one slice, however many are ready at first) are built unattended: plan one atomic pull request per slice, stacked where a slice builds on another and independent where it does not, with the blast radius deciding what may share a pull request; fan the unblocked slices out to `worker`s in isolated worktrees, land each finished slice on its pull-request branch locally, and finish with every branch verified, mapped, and reviewed, ready for a human to read and merge one at a time.

Input: $ARGUMENTS

## Why

The several-slice path runs many workers without supervision and spends model budget at that scale, so only a human starts it: by typing `/build` or through `/jvillegasd-mode`. The invocation authorizes its branches and worker worktrees, local merges and rebases of its unpushed branches, and the floor's delivery of its pull requests; never what the floor holds back, such as a merge or a new ticket. Under jvillegasd-mode, the mode's Deciding and getting stuck rules replace this skill's asks and stops.

Atomic pull requests sized by blast radius let a human read a risky change in full and land or revert each slice on its own, where one combined pull request mixes a migration with its docs. Computing the frontier from committed work, rather than from tracker counts, keeps the run correct when a ticket is closed by hand or a label goes stale mid-run. Running one slice end to end before fanning out means a broken brief fails once instead of N times.

## One slice

1. Read the request and the relevant code; for a ticket, read its body and full comment thread. State the intended behavior and smallest change. Resolve routine details from repository conventions, and ask only about consequential gaps in scope or acceptance criteria.
2. Inspect Git state and get on the task branch as the floor's Working rules describe, in a sibling worktree when separation helps. Make the smallest complete change (`principle-laziness-protocol`). Keep a task document only when recovery across an interruption warrants one.
3. Read and use `tdd`. Reuse the seams the epic or ticket chose; otherwise pick the highest public boundary that fails for the right reason and record why. Work one behavior change per cycle: write its test at the seam here and watch it fail for the intended reason, then edit the code that turns it green in this same context and review your diff before the next test, rather than handing the edit off. Start at the configured effort (`medium`, or `low` for mechanical changes), and run a real check (the tests, build, type-check, or the changed command) before declaring the change done even at `low` effort. Escalate `effort` only when a check fails or the fix stalls, and move up a tier only when higher effort still fails, as `delegation` describes; never switch models mid-conversation. When the work's reads would crowd this context, route a `reader` through `delegation` for them and keep only its citations (`principle-guard-the-context-window`). Documentation and mechanical changes use appropriate checks rather than manufactured tests. When a meaningful red test cannot be run, go on with the strongest check available and report it as that gap.
4. Run the targeted checks of the touched area per commit, and the full suite, the other slow repository-required checks, and any formal mutation or deep runs once on the final head, bound to the committed revision or the uncommitted content as `verify-work` describes. Commit owned work where authorized. Map every handoff with `change-map`, whatever its size, and run `review` when its Level section calls for one.
5. Report the behavior delivered, commits, checks, and gaps, with observed red and green results apart from unavailable checks. Then deliver it with `open-pr`, unless the human said to keep it local.

## Several slices

Read and follow [references/several-slices.md](references/several-slices.md) step by step.

## Output

For one slice, step 5's report. For several:

- The pull-request plan: each branch with its parent, its slices, and the blast radius that decided it.
- Slices done, each with its commit and branch, and the slices that remain.
- Gaps: missing or unverifiable results, stopped slices with their evidence and the branches waiting on them, and decisions that wait on the human.
- Checks per branch, each with its command and result against that branch's head.
- The change map and review outcome per branch, or that review was unavailable.
- The pull request links, unless the work was kept local.
