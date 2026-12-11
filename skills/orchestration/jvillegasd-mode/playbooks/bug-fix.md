# Bug fix

**You own the root cause and the fix.** Plan, edit, and verify: reproduce the bug, confirm its mechanism, and write the regression test and fix yourself. `diagnosing-bugs` supplies the method; the steps around it are what jvillegasd-mode adds. Every shipped line traces to runtime evidence. A change that "might help" is a hypothesis, not a fix, and when evidence refutes a hypothesis, revert what it motivated.

1. Run `diagnosing-bugs`' Phases 1 to 4 in this session, with three bindings:
   - Its loop drives the surface where the bug shows up: the project's `verify-<app>` skill, the CLI, or a test. Ask the human to reproduce only with a stated reason that surface cannot reach the target, after driving it as far as it goes.
   - Seed its hypotheses with a trace of the affected subsystem and `why` for the regression history.
   - The hypothesis hunt goes through `delegation` when its reads, logs, or traces would crowd the context, to a `reader` for questions about the repository and to a `worker` for logs and traces, routed with `harness models route fast --json` and re-routed with `--exclude <exhausted clients>` on a quota error (`principle-guard-the-context-window`), and stays here when the repro already narrows it to a few files. Record which, with the evidence that decided it, as an `agent` decision. A delegated finding stays a hypothesis until a probe on step 1's surface confirms it.

   Done when runtime evidence confirms the surviving mechanism.
2. Plan the smallest fix the evidence justifies. Run [design](design.md)'s step 2 first only when the fix commits to a one-way door, an architectural boundary or a public contract; a routine fix that crosses a function boundary is a two-way door and proceeds.
3. Run its Phases 5 and 6 here, in two steps with a specific scope: the confirmed mechanism and its evidence, the minimised repro, the seam for the regression test, the files the fix may touch, and the debug-log prefix to remove. First write the regression test alone and run it red; commit it, so history shows red then green, or record `skip:` with the reason when Phase 5 finds no correct seam. Then write the fix and Phase 6's cleanup, verified by that test. Review your diff against the plan, commit it, then rerun the original repro yourself. Done when it passes on step 1's surface; unit tests show branch behavior, not that the bug is gone.
4. Finish, as jvillegasd-mode's Finish lists.

**Reply:** what was broken, the root cause, the fix, and how you verified it, with the failing and then passing repro output pasted verbatim.
