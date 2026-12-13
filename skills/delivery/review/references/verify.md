# Reproduce, fix, and follow up

The main session proves and repairs findings itself: no other agent runs a check or writes a fix. Only the optional High follow-up launches a reader, with the brief at the end of this file.

## Reproduce

1. Collect every `bug`, `risk`, and `q`, and dedupe by path, line range, and class. Report `nit` and `pre-existing` findings without verifying or fixing them here.
2. For each finding, write the smallest test or script that calls the real code and fails loudly if the finding is true. Follow the style of an existing test file, or write a script that imports the shipped code. Keep one file per finding, so one check never masks another. Keep repro files in a scratch directory outside the checkout, or in the review worktree when the run needs the reviewed revision apart from this checkout; promote a check into the branch only when it becomes the fix's test.
3. Run each check and confirm the failure comes from the cited path, because a check that fails for an unrelated reason proves nothing. For a security finding, use dummy principals and secrets, and keep every run off the network and away from shared services. Leave Git history and everything outside the scratch directory and the review worktree as you found them.
4. A defect in prose, such as two contradictory instructions, is confirmed by citing both lines. A gap between a formal model or mutation and the code is not prose: it is confirmed only when a run shows a defect: the corrected model or a test of the code failing the property, or a mutation run passing when it should break the property, which is a defect in the verification itself. Otherwise it is a `nit`, listed as a follow-up in the verdict's notes, and never a `FAIL`.
5. Dispose each finding:
   - **confirmed**: a run failed for the reason the finding gives, which becomes its red check, or contradictory prose was cited.
   - **dropped**: everything else, with what was tried: the run stayed green or could not run. Report the dropped count and the reasons, not the findings.

Never run code from a fork's pull request.

## Fix

For the current task branch only; a foreign target keeps its findings `confirmed`.

1. Remove each confirmed finding at its root, not at one symptom or one call site, changing nothing a finding does not need and staying inside owned paths.
2. Run each finding's red check until it passes, and rerun the checks the change already had. A prose finding is fixed when its cited lines no longer contradict each other.
3. Read the repair diff once, then commit it as the floor describes, with each finding's number beside the change that fixes it in your notes.
4. When a fix cannot land at the root without changes outside the review's scope, leave the finding `confirmed` and take it to the human.

## Follow-up brief (High only)

Launch at most one, after code fixes landed, on a fresh `reader` routed as the skill's Route section says. Paste the installed `reader` definition, then this text, then the numbered confirmed findings, the check that proved each one, the repair delta, the requirements, and the repaired revision.

---

These findings were confirmed by a failing run and then repaired. Build on them rather than hunting the whole change again. For each finding, decide whether the repair removes the failure at its root, not at one symptom or one call site, and whether the repair breaks anything the findings did not name. Read the repaired code and its callers; you cannot run anything.

Open your report with `revision:` echoing the repaired revision. Then report, for each finding by its number, one of:
- `holds`, with the `path:line` where the failure path is now cut;
- `fails`, with the trace that still reaches the failure;
- `unknown`, with what you could not read or trace.

Use `unknown` when you could not read the code a verdict turns on. Never report `fails` for something you did not observe: the parent runs each `fails` before it reopens the finding.

Then list:
- `regressions:` each new defect the repair introduced, as `path:Lline: <severity>: <class>: <problem, with the trace>. <fix>.`, or `none`;
- `follow_ups:` each observation that blocks nothing, such as a missing test for a fixed path or a related cleanup, one line each, or `none`.

Report nothing the repair did not cause.

---

The parent handles the report this way:

- `holds`: the finding stays `fixed`.
- `fails`, or a regression: reproduce it on the repaired revision. A red run marks it `confirmed` again and takes it to the human; otherwise drop it and count it.
- `unknown`, or a report that does not echo the repaired revision: retry once; the green check stands, and the follow-up is reported as unknown.
- `follow_ups`: list them in the verdict's notes and repair none.
