---
name: review
description: "Trigger: the human asks for review, or `open-pr`, `build`, or `/jvillegasd-mode` calls for one at the level `harness review level` sets."
disable-model-invocation: true
license: MIT
metadata:
  author: jvillegasd
  version: "4.0"
  opencode/autoinvoke: "false"
---

Get independent eyes on a change at the depth the human's review level allows. One blind `reader` on another model family hunts defects. A finding survives only when a run proves it; everything else is dropped and counted.

## Why

A reader that has not heard the implementer's reasoning judges the code, not the story. It favors recall and raises whatever it can trace; the review keeps only what a run proves, so the human reads defects instead of triaging guesses. A finding is dropped because no run proved it, never on the author's word. The dropped count is reported. A review that cannot run independently is reported as unverified, never replaced by self-review.

## Level and coverage

Read `harness review level --json`; if it is unavailable, use `medium` and report the fallback. Only the human changes the setting. An explicit review uses the configured level, or Medium when the level is `off`.

| Level | Automatic trigger | Reader effort | After fixes |
| --- | --- | --- | --- |
| `off` | Never | Explicit requests use Medium | |
| `medium` | PR or `build` pull-request branch above `tests-docs`; local handoff that is `critical` or names security, data-loss, compatibility, or concurrency risk | The `high` tier's configured effort, `high` when a reviewed file is `critical` | The green check is the proof |
| `high` | PR or local handoff at `structural` or above | `high` | One optional follow-up round on the repair delta |

Every level asks the same questions: the one brief in [references/brief.md](references/brief.md) covers bugs, requirements, and risk. Higher levels buy more effort and a follow-up round; they never remove questions from Medium.

A reviewed file is `critical` when `change-map` tiers it so: read the pull request body's tiers, or run `harness change-map --base <base> --json` on the current task branch (for a foreign target without a `Tiers:` line, run it inside the read worktree from `harness review worktree add`, or treat the tier as unknown and raise effort to `high`). Name the risk categories the diff touches (security, data loss, compatibility, concurrency, external dependencies) so the brief can point the reader at them; choose by consequences, not file count.

When no review is triggered, say so with the level, and post nothing.

A verdict covering the current patch is required for every pull request this table triggers at `medium` or `high`, and for any the human asked to have reviewed: `open-pr`'s readiness report shows whether one does, `/land merge` refuses to merge without it, and `/land` after the human's merge reports when it was missing. At `off` the gap is reported without holding anything.

## Target

The target is what the human or the calling skill names; with none, it is the current task branch. Resolve it before the snapshot with `harness review target [<pr number or URL> | <branch> | <base>..<sha>]`, which prints `base` and `sha` as full commit ids, the `key` of its review directory, and whether the target is `foreign` or a `fork`; `harness review target --help` gives the rule for each kind. Pass that key as `--branch` to every `harness review` call below. A fork is reviewed without running anything.

A target that is `foreign` or a `fork`: read [references/foreign.md](references/foreign.md) before the snapshot.

## Snapshot

1. For the current task branch, commit owned work where the floor lets you, then record `<base>..<sha>`; a foreign target is already committed, and its `<base>..<sha>` comes from Target. Confirm both resolve with `git rev-parse` and that the diff is non-empty before launching anything. The reader reads the repository at `<sha>`; make no edits until it has reported. Work you may not commit is reviewed from `harness review snapshot --branch <key> --base <base> -- <owned paths>`, which saves it as one binary patch in the review directory and prints the patch's path and its digest, the content identity of the reviewed work. Such a review stops after Verify and posts nothing, because no pull request head holds the work: hand its confirmed findings to the human.
2. When the target has an open pull request, check whether its patch already carries a verdict, unless the human asked for this review by name: `harness pr status <n>`, which prints JSON. When its `review` has `source` `verdict`, `status` `current`, `result` `PASS` or `PASS+NOTES`, and a `depth` at the level or deeper (`high` covers `medium`), report that verdict and its `url` as the result and stop: launch no one and post nothing, because a second hunt over the same content finds what the first one did. In an interactive session, do not silently reuse a `single-family` autopilot verdict; run a cross-family review or report the reuse as `single-family`. A rebase that changes no file's patch keeps a verdict current.
3. Copy the requirements verbatim from their source: the ticket body and comment thread (latest wins), the epic, the task document's requirements, or the human's exact words. A paraphrase carries your framing into a blind brief. With no source, tell the reader so and report requirements coverage unavailable.

Slice the diff only when it exceeds what one context can inspect cleanly: split it into coherent slices (by module or call path), one reader per slice, each with the same brief. An unreviewed slice stays unverified.

## Route

Resolve the reader on another model family than this session's: `harness models route high --other-family <session-client> --json`, adding `--effort high` when the level is `high` or a reviewed file is `critical`. Otherwise the route returns the `high` tier's configured effort (default `medium`); never raise it on your own. Use the `client`, `model`, and `effort` it returns, and say its `note` when it has one.

Launch as `delegation`'s Launch steps describe: in T3 Code, `delegate_task` with `target.providerInstanceId` for the client, `target.model`, and the provider's effort option, the brief opening with the installed `reader` definition (such as `~/.claude/agents/reader.md`). The installed `reader` runs natively only when its installed model is the routed one. Never change models, edit tier settings, or install agents for a review.

When the launch fails on quota or a rate limit, route again with `--exclude <every exhausted client>` and launch the new result. Track exhausted clients in this run only; never write them to `~/.harness/state.json`.

No other family can run when the route's `note` says no other model family is runnable, every alternative is excluded, or the session cannot launch another client. Then:

- Interactive: report the review `unverified`, naming the missing independence; the verdict is `FAIL`. Never launch a same-family reader silently.
- `autopilot`: launch one `reader` on this session's family, mark the review `single-family` in the output and the verdict's notes, and continue.

## Hunt

Give each reader the brief from [references/brief.md](references/brief.md), filled with the requirements, the revision identity, the diff or its slice, and the named risk categories. Withhold conversation history, implementation rationale, plans that carry rationale, task documents, the pull request body (its tradeoffs are rationale), worker results, and prior findings.

The report must open with the header lines the brief defines, with `revision:` matching the snapshot. Retry once with the input repaired, then report that reader unverified.

A reader launched through `delegate_task` runs without a read-only runtime, so its access limits are instructions only. Record `git rev-parse HEAD` and `git status --porcelain --ignored` in the checkout before launch, and compare both after it reports (note that edits inside `.git/` itself remain undetected without `isolation: "worktree"`). Any change it made is reported, the review stays unverified for that reader, and the change is left for the human; never fold it into the branch.

## Verify

Read [references/verify.md](references/verify.md) and follow its reproduction steps. In short: dedupe the findings, reproduce each one yourself in a scratch directory, and dispose it `confirmed` (a run failed for the reason given, or two cited lines contradict each other) or `dropped` (everything else, with what was tried). Never run code from a fork's pull request; a fork's findings that need a run are dropped. When a run needs the reviewed revision checked out apart from this checkout, use the read worktree of a foreign target, or create one with `harness review worktree add --branch <key> <sha>`, adding `--patch <patch>` when the work is uncommitted, then retire it with `harness review worktree retire --branch <key>`. When it refuses over ignored paths, pass `--allow-ignored` only when every path it lists is regenerable build output. On any other refusal it leaves the worktree and its record; report the worktree.

## Fix

A foreign target skips this section.

Fix every confirmed finding yourself on the owned branch, as [references/verify.md](references/verify.md) describes: remove it at its root, run its red check until it turns green, rerun the checks the change already had, and commit. A prose finding is fixed when the cited lines no longer contradict each other.

At Medium, the green check or the reconciled lines are the proof. At High, when a code fix landed, you may run one follow-up round: route and launch a fresh `reader` as in Route, with the follow-up brief from [references/verify.md](references/verify.md), the confirmed findings and their checks, the repair delta `git diff <sha> <repaired sha>` over owned paths, the requirements, and the repaired revision. Reproduce what it raises on the repaired revision: a red run marks a finding `confirmed` again (a regression as a new finding) and takes it to the human; otherwise drop it and count it. Never start a second repair loop on your own. A nit or a fix with no behavior change needs no follow-up.

## Verdict

The review's result is one verdict, posted as one comment on the pull request, and nothing about it is kept on this machine. Decide the result from the dispositions:

- `FAIL`: a finding is still `confirmed` (a foreign review's, an unfixed one, or one the follow-up reopened), or a reader or slice went unverified.
- `PASS+NOTES`: nothing is left `confirmed` and everything was covered, but the human should read something: a fixed finding, a `single-family` review, a follow-up reported unknown, `follow_ups`, a `nit` or `pre-existing` finding.
- `PASS`: nothing to report beyond coverage.

Write the notes to a file outside the checkout, in Markdown: each confirmed and each fixed finding with its path, lines, severity, summary, the run that proved it, and the fixing commit; then the level, the reader's client, model, and effort, whether the review was `single-family`, the raised, confirmed, and dropped counts with the reasons findings were dropped, and what stayed unverified. Never a dropped finding one by one, and never the reader's reasoning.

The verdict names the head that holds the reviewed content: the repaired head when fixes landed, otherwise `<sha>`. Post it with `harness review verdict <pr> --result <result> --base <base> --sha <head> --level <level> --notes <file>`, which refuses a head that is not the pull request's current head. A request to review a pull request covers posting its one verdict, the pull request of someone else or of a fork included (see the floor). When the head is this branch's and the pull request does not yet hold it, push it first, as the floor delivers finished work, then post the verdict. If the human said to keep the work local, report the result and the head, and post nothing. With no pull request, report the verdict and post nothing: `open-pr` opens the pull request before it calls for review. Review may push the head and post the verdict: approving or requesting changes stays with the human, and `address-review` handles pull request threads.

## Output

- The target, its key, and whether it was foreign (no fixes) or a fork (no runs).
- Level, the named risk categories, and whether a `critical` file raised the effort.
- The reviewed revision and content identity, and the reader's `principles:` line.
- Each reader launched, with the client, model, and effort it ran on, whether it ran natively or through `delegate_task`, any client excluded for quota, the route's `note`, and whether the review was `single-family`.
- Confirmed findings sorted by severity, each with its disposition and the run that proved it.
- Raised, confirmed, and dropped counts, with the reasons findings were dropped.
- What stayed unverified: readers, slices, any worktree left in place, any change a reader made to the checkout.
- The verdict and its comment's URL, or why none was posted.

A change to the reviewed revision invalidates the verdict until the affected evidence is rechecked: `land` compares the verdict's commit with the head file by file.

## References

- [Reader brief](references/brief.md), the one brief every reader gets
- [Reproduce, fix, and follow up](references/verify.md)
- [Foreign targets](references/foreign.md)
