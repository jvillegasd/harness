---
name: test-purge
description: "Delete the tests that prove nothing, fix the flaky ones worth keeping, and show the drop in test and CI time in one pull request."
argument-hint: "[test directory or package; none covers the whole suite]"
disable-model-invocation: true
metadata:
  source: "https://x.com/theo/status/2136193767246094538"
  opencode/autoinvoke: "false"
---

# Test purge

Assume half the tests could go and nobody would notice, then find out which half. A test stays when it can catch a mistake.

Scope: $ARGUMENTS. With none, the whole suite.

## Steps

1. **Baseline.** Run the full suite 10 times on one commit, and record the total time, the time per test, and every test whose result changed between runs. From CI, take the wall time and how often a run failed and then passed on the same commit. Done when all four numbers are recorded with the commit and the commands.
2. **Find the good tests.** Go through the last 30 days of CI failures on real pull requests, and local test failures in agent sessions in this repository. A test that failed on a mistake that was then fixed is a **good test**, and it stays. Cite each session by path and never quote it. Say so when the history covers less than 30 days.
3. **Mark the rest.** Launch `reader` subagents through `delegation` at the `fast` tier, each with a few files and the code they test. Every test gets keep, trim or delete, with a reason. Delete a test that cannot fail, repeats what the types prove, tests the framework in place of our code, repeats another test, or checks that a removed feature is still gone. Done when every test has a mark.
4. **Challenge the cuts.** Read each delete, and each assertion a trim removes, yourself. When it is the only check of a behavior that matters, break that behavior in a scratch worktree: if the check fails, keep it. Tests of auth, money, migrations, data deletion and security always get this check.
5. **Cut.** Apply the marks, with the helpers, fixtures and snapshots only the deleted tests used. Fix a flaky good test at its cause, never with a retry. Run the suite 10 times again.
6. **Open the pull request and check CI.** Open one pull request through `open-pr`, so its CI runs. Compare CI wall time on the pull request with the baseline. When it did not drop, find the job or step that holds it up and fix that in the same pull request. Done when wall time dropped, or the reply shows what holds it and why it stays.
7. **Report the numbers.** Refresh that pull request with the before and after of test count, suite time, CI wall time and flaky tests, and the deletions grouped by reason.

**Reply:** the before and after numbers, the deletions by reason, the good tests found, and any deletion you were unsure about.
