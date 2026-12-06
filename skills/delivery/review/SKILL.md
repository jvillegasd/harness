---
name: review
description: "Trigger: the human asks for review, or `open-pr`, `build`, or `/jvillegasd-mode` calls for one at the level `harness review level` sets."
disable-model-invocation: true
license: MIT
metadata:
  author: jvillegasd
  version: "3.0"
  opencode/autoinvoke: "false"
---

Get independent eyes on a change at the depth the human's review level allows. Blind hunters find defects. A finding survives only when a run proves it; everything else is dropped and counted.

## Why

A reviewer that has not heard the implementer's reasoning judges the code, not the story. Hunters favor recall and raise whatever they can trace; the review keeps only what a run proves, so the human reads defects instead of triaging guesses. A finding is dropped because no run proved it, never on the author's word. Each hunter's dropped count is reported. A review that cannot run independently is reported as unverified, never replaced by self-review.

## Level and coverage

Read `harness review level --json`; if it is unavailable, use `medium` and report the fallback. Only the human changes the setting. An explicit review uses the configured level, or Medium when the level is `off`.

| Level | Automatic trigger | Hunters | Conditional calls |
| --- | --- | --- | --- |
| `off` | Never | Explicit requests use Medium | |
| `medium` | PR or `build` pull-request branch above `tests-docs`; local handoff that is `critical` or names security, data-loss, compatibility, or concurrency risk | One general reviewer | Fix executor |
| `high` | PR or local handoff at `structural` or above | General reviewer plus one or two specialists | Proof executor, fix executor, recheck |

The general reviewer is the `review-bugs` lens: correctness, requirements, failure paths, compatibility, relevant security risks, project conventions, and test gaps. Higher levels add independent investigation; they never remove questions from Medium.

At High, select one or both specialist lenses and state the concrete question each will investigate:

- `review-spec`: independently trace requirements to behavior when a requirements source exists.
- `review-risk`: inspect consequential trust boundaries, data loss, dependency failures, or concurrency. Name the categories that triggered it; for a security category the lens loads `security-audit` in guidance mode itself.

Choose by consequences, not file count. If no specialist has a distinct useful question, keep only the general reviewer and say why.

Each lens is its own role, and each runs on the model `harness models` resolves for it: the `reviewer` assignment unless the human set that lens on its own. The fix recheck runs as `reviewer`. Before each launch of a lens, an `executor`, or the recheck `reviewer`, run `harness models role resolve <role> --json` and launch on the client, model, and effort it returns, as `delegation`'s Launch steps 2 and 3 describe (`principle-launch-on-the-assigned-model`): the installed agent natively only when that client is this session's, otherwise T3 Code's `delegate_task` with `target.providerInstanceId`, `target.model`, and the provider's effort option, its brief opening with the role's installed definition. Never change models or install agents for a review.

Launch what coverage needs and no more. When coverage cannot be reached, report the uncovered scope. When no review is triggered, say so with the level, and post nothing.

A verdict covering the current patch is required for every pull request this table triggers at `medium` or `high`, and for any the human asked to have reviewed: `open-pr`'s readiness report shows whether one does, `/land merge` refuses to merge without it, and `/land` after the human's merge reports when it was missing. At `off` the gap is reported without holding anything.

## Target

The target is what the human or the calling skill names; with none, it is the current task branch. Resolve it before the snapshot with `harness review target [<pr number or URL> | <branch> | <base>..<sha>]`, which prints `base` and `sha` as full commit ids, the `key` of its review directory, and whether the target is `foreign` or a `fork`; `harness review target --help` gives the rule for each kind. Pass that key as `--branch` to every `harness review` call below. A fork is reviewed without running anything.

Every target other than the current task branch is foreign. A foreign review creates no refs of its own (a fetch by pull request lands only in `FETCH_HEAD`), commits nothing, pushes nothing, and fixes nothing: it skips Fix, and its confirmed findings stay `confirmed` in its verdict, for the owner to route through `address-review` on the owning branch.

When a foreign `<sha>` is not what this checkout has checked out, hunters read it from one read worktree: `harness review worktree add --branch <key> <sha>` prints its path. It is the only worktree this review creates, the High executor reuses it, and Verify's last step retires it, so it lives for one run; a run that dies leaves its record, which keeps `harness review remove` and `harness review prune` off that directory until it is retired.

## Snapshot

1. For the current task branch, commit owned work where the floor lets you, then record `<base>..<sha>`; a foreign target is already committed, and its `<base>..<sha>` comes from Target. Confirm both resolve with `git rev-parse` and that the diff is non-empty before launching anything. Hunters read the repository at `<sha>`; make no edits until every hunter has reported. Work you may not commit is reviewed from `harness review snapshot --branch <key> --base <base> -- <owned paths>`, which saves it as one binary patch in the review directory and prints the patch's path and its digest, the content identity of the reviewed work. Such a review stops after Verify and posts nothing, because no pull request head holds the work: hand its confirmed findings to the human.
2. When the target has an open pull request, check whether its patch already carries a verdict, unless the human asked for this review by name: `harness pr status <n>`, which prints JSON. When its `review` has `source` `verdict`, `status` `current`, `result` `PASS` or `PASS+NOTES`, and a `depth` at the level or deeper (`high` covers `medium`), report that verdict and its `url` as the result and stop: launch no one and post nothing, because a second hunt over the same content finds what the first one did. A rebase that changes no file's patch keeps a verdict current.
3. Copy the requirements verbatim from their source: the ticket body and comment thread (latest wins), the epic, the task document's requirements, or the human's exact words. A paraphrase carries your framing into a blind brief. With no source, omit `review-spec` and report requirements coverage unavailable.

When a diff is too large for one hunter, split it into coherent slices (by module or call path); each hunter covers its lens across the slices. An unreviewed slice stays unverified.

## Hunt

Launch one fresh lens role per hunter, all in parallel, each on its resolved client, model, and effort: its lens is in its definition, so give it only the requirements, the diff, and the revision identity, plus `review-risk`'s categories. Withhold conversation history, implementation rationale, plans that carry rationale, task documents, the pull request body (its tradeoffs are rationale), worker results, and prior findings.

Each report must open with `principles:` as the reviewer role defines and `revision:` matching the snapshot. Retry once with the input repaired, then report that hunter unverified.

## Verify

1. Collect every `bug`, `risk`, and `q`, and dedupe by path, line range, and class. Report `nit` and `pre-existing` findings without verifying or fixing them here.
2. Try to reproduce each finding yourself, with repro files in a scratch directory outside the checkout. A run that fails for the reason the finding gives confirms it and becomes its red check. A defect in prose, such as two contradictory instructions, is confirmed by citing both lines. Never run code from a fork's pull request; a fork's findings that need a run are dropped.
3. **High, when a finding needs a run you could not do inline**, and never for a fork: use the read worktree of a foreign target, or create one with `harness review worktree add --branch <key> <sha>`, adding `--patch <patch>` when the work is uncommitted, and launch one fresh `executor` there with the executor brief from `references/verify.md` and every such finding's text, never the rationale or which hunter raised it. `red` confirms the finding.
4. Dispose each finding:
   - **confirmed**: your run or the executor ran red, or contradictory prose was cited.
   - **dropped**: everything else, with what was tried: the run stayed green, could not run, or the finding needed a run this level does not launch. Report each hunter's dropped count and reasons, not the findings.
5. Retire the review worktree, whether the executor's or a foreign target's read worktree: `harness review worktree retire --branch <key>`, which saves whatever work it holds as a patch in the review directory before removing it. When it refuses over ignored paths, pass `--allow-ignored` only when every path it lists is regenerable build output. On any other refusal it leaves the worktree and its record; report the worktree.

## Fix

A foreign target skips this section.

Delegate every confirmed finding to one fresh `executor` in one brief, with the fix brief from `references/verify.md`. It edits the checkout and never commits. Read its diff, run each red check yourself, and commit the result. A code finding is fixed when its red check turns green; a prose finding is fixed when the cited lines no longer contradict each other, and needs no recheck. Fix inline when the fix is small or the executor cannot launch, and say which.

At Medium, the green check or the reconciled lines are the proof. At High, launch one fresh `reviewer` with the recheck brief from `references/verify.md`, giving it the confirmed findings, their checks, the repair delta `git diff <sha> <repaired sha>` over owned paths, the requirements, and the repaired revision; it reads the repaired commit in the checkout. A nit or a fix with no behavior change needs no recheck.

- `holds`: the finding stays `fixed`.
- `fails`, or a new defect in the repaired code: reproduce it on the repaired revision. A red run marks the finding `confirmed` again (a regression as a new finding) and takes it to the human; otherwise drop it and count it. Never start a second repair loop on your own.
- `unknown`, or a report that does not echo the repaired revision: retry once; the green check stands, and the recheck is reported as unknown.
- `follow_ups`: list them in the verdict's notes and repair none.

## Verdict

The review's result is one verdict, posted as one comment on the pull request, and nothing about it is kept on this machine. Decide the result from the dispositions:

- `FAIL`: a finding is still `confirmed` (a foreign review's, an unfixed one, or a recheck that failed), or a hunter or slice went unverified.
- `PASS+NOTES`: nothing is left `confirmed` and everything was covered, but the human should read something: a fixed finding, a recheck reported unknown, `follow_ups`, a `nit` or `pre-existing` finding.
- `PASS`: nothing to report beyond coverage.

Write the notes to a file outside the checkout, in Markdown: each confirmed and each fixed finding with its path, lines, severity, summary, the run that proved it, and the fixing commit; then the level, the hunters and specialists with the reason for each, each hunter's raised, confirmed, and dropped counts with the reasons findings were dropped, and what stayed unverified. Never a dropped finding one by one, and never a hunter's reasoning.

The verdict names the head that holds the reviewed content: the repaired head when fixes landed, otherwise `<sha>`. Post it with `harness review verdict <pr> --result <result> --base <base> --sha <head> --level <level> --notes <file>`, which refuses a head that is not the pull request's current head. A request to review a pull request covers posting its one verdict, the pull request of someone else or of a fork included (see the floor). When the head is this branch's and the pull request does not yet hold it, push it first, as the floor delivers finished work, then post the verdict. If the human said to keep the work local, report the result and the head, and post nothing. With no pull request, report the verdict and post nothing: `open-pr` opens the pull request before it calls for review. Review may push the head and post the verdict: approving or requesting changes stays with the human, and `address-review` handles pull request threads.

## Output

- The target, its key, and whether it was foreign (no fixes) or a fork (no runs).
- Level, coverage, and selected specialists with their reasons.
- The reviewed revision and content identity, and each hunter's `principles:` report.
- Each role launched, with the client, model, and effort it ran on and whether it ran natively or through `delegate_task`, so a launch that missed its resolved model shows.
- Each axis's confirmed findings side by side, sorted by severity within the axis and never reranked across axes, each with its disposition and the run that proved it.
- Each hunter's raised, confirmed, and dropped counts, with the reasons findings were dropped.
- What stayed unverified: hunters, slices, any worktree left in place.
- The verdict and its comment's URL, or why none was posted.

A change to the reviewed revision invalidates the verdict until the affected evidence is rechecked: `land` compares the verdict's commit with the head file by file.

## References

- [Reviewer role](roles/reviewer.md), the shared text each lens extends and the recheck's role
- Lens roles: [bugs](roles/review-bugs.md), [spec](roles/review-spec.md), [risk](roles/review-risk.md)
- [Verify briefs](references/verify.md)
