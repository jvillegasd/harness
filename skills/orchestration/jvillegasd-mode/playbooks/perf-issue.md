# Perf issue

**You own the measurement story.** Plan, review, and verify the numbers, and hand the fix to an `executor`. Every fix is tied to a number; reading the source is not measuring.

1. Capture a baseline trace on the surface where the slowness shows up (the project's `verify-<app>` skill or a benchmark), and vet it and every later number with `principle-explain-the-number`.
2. Trace the code to ground hypotheses, and claim no ceiling you have not run. Try the mantras cheapest first, and stop at the first one that meets the target:
   1. Don't do it: stop work whose result nothing uses rather than cheapening it.
   2. Do it, but don't do it again.
   3. Do it less.
   4. Do it later.
   5. Do it when they're not looking.
   6. Do it concurrently.
   7. Do it cheaper.
3. Plan the fix from the trace. When it crosses a function boundary, run [design](design.md)'s step 2 first. Hand the fix to the `executor` role through `delegation`, small fixes included, with the trace findings in the brief: the hot path with its citations, the mantra it applies, the baseline number, and the surface and command that measure it. Review its diff against the plan, then capture the post-fix trace on the same surface yourself, one attempt at a time, each verified before the next (`principle-sequence-verifiable-units`). The baseline and every number come from this session's runs; the executor's own timings are leads, not measurements.
4. Compare the baseline and post-fix artifacts mechanically (parse them, then diff or query them), not by eye. An inconclusive result, or one measured on another surface, is not a pass: flag it.
5. Finish, as jvillegasd-mode's Finish lists, with the measurement cited in the PR's evidence.

Sustained improvement against a metric, rather than a one-off fix, is [hillclimb](hillclimb.md).

**Reply:** the baseline number, the post-fix number, the delta, and the artifact paths.
