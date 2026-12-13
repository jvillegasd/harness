---
name: verify-work
description: "Trigger: verify changes or coordinate checks. Run proportionate checks and report revision-bound evidence."
disable-model-invocation: true
license: MIT
metadata:
  author: jvillegasd
  version: "1.0"
  opencode/autoinvoke: "false"
---

Choose and coordinate the checks for a change, and report evidence tied to the exact revision it covers. Ordinary checks do not need this skill.

## Why

A pass is only worth what it covers. Binding each result to a revision, and naming what was run against what, lets the next reader trust it or know to rerun it.

## Steps

1. Compare the requested behavior with the actual diff, including owned untracked files. Identify the meaningful failure behavior and the affected seams.
2. Resolve commands from project instructions, task runners, or the toolchain. Per commit, run the cheap targeted checks of the touched area. Run the full suite and the other slow repository-required checks once per pull request, on the head about to be called ready; a later fix reruns its targeted checks, and the forge's required checks cover the new head. Use existing tests, and add regression coverage where it can fail for the right reason. TDD applies only when the task or project asks for it.
3. Bind results to the commit. Commit owned work first where the floor lets you; only work that stays uncommitted needs a content identity covering tracked and untracked inputs. Record each command with its outcome: pass, fail, skipped, unavailable, or stale. A later edit makes the affected evidence stale, and HEAD equality alone does not identify a dirty tree.
4. Fix owned failures and rerun the affected checks. When failures repeat without progress, stop and report as the floor's Working rules describe. When the work is delivered as a pull request, also run the forge's required checks; for work kept local, stop after the local ones.

A fixture, a static read-back, or a self-review is not live acceptance or independent inspection, so report it as what it is.

## Certainty ladder

When a claim carries the safety of a change, say how far it is proven. Take each fact as far down this ladder as is cheap, and report where it stopped:

1. Said: someone asserted it. Worth nothing on its own.
2. Cited: a real `path:line`, or the library's own source, shows it.
3. Walked: the failure path was traced step by step and does not reach.
4. Ran: a script or test calls the real code and fails loudly if the fact is wrong.
5. Reproduced: it was observed in the running application.

Only steps 4 and 5 count as verified. A small script that imports the shipped library and calls the exact function in question usually reaches step 4 cheaply. The verdict below reaches step 5.

## Formal verification

A formal verification skill from `/create-formal-verification-skill` checks only its model, so its runs follow what changed and each one stays cheap to rerun:

- **Code under the model changed, and the model still describes it.** Read the diff against the skill's coverage table, then commit a sync that advances the commit the skill records as last confirmed and updates any references that moved. Run no checker: it reads the same model and returns the same result.
- **The model text changed.** Run its normal check. A changed mutation row runs only that mutation.
- **The mutation and deep runs** (`--breaks`, `--deep`, or the skill's equivalents) run once per pull request that changed the model text, on the head about to be called ready, never per commit. A pull request that left the model untouched skips them.
- **`/maintain-formal-verification-skill`** runs after merges, refactors, or edits that skipped the verify skill, never as a per-commit step. A standing request to maintain after every change is met by the fidelity read above. Its own runs follow these rules too.
- **A run past a few minutes.** When the model grows with each slice, split it into smaller configs per concern, each checking its properties over only the state they need, so a relevant run stays in minutes. Apply this when creating or maintaining one with those skills.

## Verdict

Once per pull request, on the head whose app code is final, before it is called ready, and at `build`'s integration, get an independent run-as-user verdict when `change-map` lists `critical` or `behavioral` items and the project has a `verify-<app>` skill from `/create-verification-skill`. Without one, report the verdict as unavailable and name `/create-verification-skill`; `harness land check` then notes the gap without holding the pull request, and holds only once the pull request's head carries a `verify-<app>` skill. The author's own drive of the app is a check, not a verdict.

1. **Scope.** Pick the files under `verify-<app>/features/` that the `critical` and `behavioral` items touch. Each such item that no feature covers is a gap: name it, and suggest the feature map update `/maintain-verification-skill` would make.
2. **Revisions.** A feature change is driven at the head. A bugfix is driven at the base and then the head: its reproduction must fail on the base for the reported reason and pass on the head.
3. **Runner.** One fresh `worker` at the `standard` tier that never saw the implementation, launched through `delegation`, so `harness models route standard --json` picks its client, model, and effort (`principle-launch-on-the-assigned-model`), re-routing with `--exclude <exhausted clients>` on a quota error. When the routed client is not this session's and T3 Code is unavailable, launch a fresh native subagent instead and say so. Give the runner a checkout of its own, never the parent's: `isolation: "worktree"` through T3 Code or a native tool that takes it, otherwise a detached worktree from `harness review worktree add --branch verify-<branch> <revision>`, retired after the run with `harness review worktree retire --branch verify-<branch>`; its own key keeps it apart from a review's worktree. A bugfix runs the base first, then retires that worktree and adds one at the head. The brief's goal is the verdict, its scope is the selected features, and its report is the format below. Its brief carries the `verify-<app>` skill path, the selected feature files, the revisions, the requirements quoted from their source, and the report format below. It withholds the conversation, the rationale, the diff's explanation, and review findings. The runner follows the skill's Launch, Doctor, Drive, Evidence, and Cleanup sections, edits no tracked file, and fixes nothing.
4. **Report.** The runner returns:
   ```
   verdict: PASS | PASS+NOTES | FAIL
   revision: <head sha> (base <sha> for a bugfix)
   <feature>: pass | fail | could-not-drive: <what was driven, the end state observed, the evidence path>
   gaps: <unmapped items> | none
   ```
   FAIL means a driven feature missed its proving end state, or a bugfix reproduction did not fail on the base and pass on the head. PASS+NOTES means every driven feature passed and something stayed open: a gap, or a feature that could not be driven, each named. PASS means every selected feature passed with no gaps.
5. **Use.** The verdict is bound to its head. A later commit makes it stale unless it changes only tests, documentation, or files under the project's skill directories (`.claude/skills/`, `.agents/skills/`, `.cursor/skills/`, `.pi/skills/`), such as a formal model, which `harness land check` keeps it across. So run it last, once the app code is final and review's repairs have landed, and post it as soon as it returns: `harness review verdict` posts only at the pull request's current head, so a later push, even one the verdict survives, leaves an unposted verdict unpostable. Fix a FAIL and run a fresh verdict; never overrule one. Report it as one line: `Verdict: <verdict> at <sha>`, with the gaps. Once a pull request holds that head, write the runner's report to a file and post it with `harness review verdict <pr> --run --result <verdict> --sha <head> --notes <file>`, because `harness land check` holds a `critical` or `behavioral` pull request until a run verdict covers its head. Post the runner's verdict only, since your own drive of the app is a check.

## Output

What passed, its scope and revision, the verdict line when one ran, and the remaining failures or unverified behavior. Keep the evidence in an existing task document only when `checkpoint` needs it.
