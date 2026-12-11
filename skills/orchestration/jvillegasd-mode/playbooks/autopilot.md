# Autopilot

**You own the finish line.** The human has stepped away, so the run drives to its definition of done without checkpoints, and without a time limit beyond any budget the human stated, and stops at verified, open pull requests, stacked for the human to land; it merges only when the request says full (jvillegasd-mode's Stack or full).

## Frame

1. Take the goal from the human's request. When the request has none, ask for it and do not start: an unattended run with no goal has no finish line.
2. State the definition of done as a pass/fail check every iteration measures against (`principle-prove-it-works`). When the human gave none, propose one and start on it without waiting.
3. Open the task document (`checkpoint`) and write the grant line into its `## State and next action`: the human's step-away words verbatim. After a compaction the client's hook restores that section, so the grant stays in view for the rest of this conversation.
4. Match the work to its row and run it, with the rules below in place of its checkpoints. The grant stands in for the invocation of any guarded skill the row runs, `build` included.

## What the grant covers

The floor already delivers the run's work: commits, pushes of the run's own branches, opening pull requests ready (never as drafts), pull requests for side fixes, repairs of their checks, and updates to the task's own ticket. The grant adds the decisions the human would make, taken as `agent` defaults below. It never covers a merge unless the request says full, or anything else the floor holds back. A pushed branch is never rewritten: a fix goes on the branch that owns the code, and a stacked child picks it up when `/land` repairs the child after its parent merges.

## Running

jvillegasd-mode's Deciding and getting stuck rules run the work, with one change: nothing waits for the human, so a product or preference call takes the default too, and so does a gate the mode would hold for the human's approval.

## Report friction, don't chase it

A broken skill, a missing tool, or an environment defect is friction, not a detour. This replaces the mode's broken-skill trigger and its discovery default for the run: do not branch and open a side pull request for it mid-task, and do not silently work around it.

1. Append one structured entry to `<git-common-dir>/harness/friction.jsonl` (resolve `<git-common-dir>` with `git rev-parse --path-format=absolute --git-common-dir`, creating the directory and file when absent), one JSON object per line:

   ```json
   {"at":"<ISO-8601 UTC>","unit":"<task or slice>","phase":"<playbook step>","kind":"broken-skill|missing-tool|environment","what":"<what broke, one line>","evidence":"<command and exit status, or skill path>","impact":"continued|parked","disposition":"<workaround, or why parked>"}
   ```
2. Secret-free means no secrets, tokens, credentials, environment values, file contents, or pasted command output. Name the command and its exit status instead, and never copy a config dump.
3. Continue the unit with a safe workaround when one exists, and write the workaround into `disposition`. Append one entry per distinct problem, not one per retry.
4. When no workaround exists, park the unit with `checkpoint`'s Pause (a `wip:` commit and the next action) and the friction entry, then move to the next unit.
5. Keep the log in `<git-common-dir>/harness/friction.jsonl` so it survives worktree retirement and never lands in a product pull request or a mid-task side pull request. Report every entry in the reply, and fix the underlying skill or tool as a follow-up after the run.

## Pace against the clock

When the human stated a time budget, or the run spans several long phases, keep elapsed time in view so parallel work and completion are paced instead of discovered at the timeout.

1. Record `started_at` and the budget (when present) in the task document's `## State and next action`, and compute elapsed time with `date -u +%s` at phase boundaries.
2. At each boundary (before a unit, before fanning out, after a long command, before parking), surface one status line: `elapsed 1h20m / budget 4h (33%) | phase build slice 04 | 2 done, 1 in flight, 2 queued`.
3. Pace by budget: with ample time keep normal parallel width; past half the budget start no fan-out wider than the remaining units need; in the last quarter finish what is in flight, start no unit that cannot finish, and park the rest with `checkpoint`; at the budget, park the remaining units with their evidence and report.
4. The budget is a pacing signal, not an authority: it never loosens the definition of done, skips a check, or replaces a review. The harness's hard timeout stays the backstop, and the task document stays current so a timeout resumes from the last checkpoint.

## Stopping

- **Done:** each pull request is verified and green at its current head, with `open-pr`'s readiness report; in a full run, each is landed or stopped at merge-ready by a hold only the human can clear.
- **Dead end:** every remaining unit is parked with its evidence and the replan finds no new approach. Push what is verified, pause the rest with `checkpoint`'s Pause (a `wip:` commit and the next action), then report.
- **Epic written:** when the goal is a plan, the committed epic and its slices are done, and the run ends without building it.
- **Goal ruled out:** when the evidence rules out the goal itself, as jvillegasd-mode's Start step 1 describes, stop and report that evidence, since there is nothing left to drive toward.

"Keep going" and "going to bed" never trigger a pause; only done, a written epic, a dead end, a ruled-out goal, or the human's stop ends the run.

## Audit the trail

The human reads this run after the fact, so the `## Decisions` table is what they trust in place of watching it. Keep it current as the run goes, and run this audit before the report, whatever ended the run. you-got-this runs the same audit.

1. Walk the table against `git log <base>..HEAD` and the task document's evidence. Done when every row's evidence resolves and shows what the row claims, and every fork, pivot, revert, and default the run took has a row. Correct by appending a row that supersedes the wrong one, so the table stays a record of what was believed and when.
2. Run the extra cross-family audit only when the human asked for it, or when the run is high blast radius (it touched critical paths, a one-way door, or several pull requests). Then launch one fresh `worker` at the `high` tier through `delegation`, on a model family other than this session's: route it with `harness models route high --other-family <session client> --json` (`principle-launch-on-the-assigned-model`), re-routing with `--exclude <exhausted clients>` on a quota error. Give it the task document, the base and head, and the location of this session's record, and none of your reasoning. It reads the record itself and returns, cited by row or by location in the record, what the human should read first: an `agent` decision with weak or missing evidence, a check claimed without a run, a choice that widened the scope or covered a symptom, a decision the record shows and the table lacks. It flags and redoes nothing. When no other family can launch, use this one and say so.
3. When it ran, add each omission it found as a row, and carry its flags into the reply unedited: a flag you disagree with stays, with your answer beside it.

**Reply:** the goal, then the `agent` decisions each with "tell me X to switch", so they are the first thing the human reads; then `Attention`, opening with `reviewed by <model>` and listing each flag with its row (or `no flags`) when the cross-family audit ran, or `not audited: <reason>` when it did not; then the definition of done with its final state, each pull request with its readiness verdict, the follow-ups, the parked dead ends with their evidence, and the time the run took.
