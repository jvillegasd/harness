---
name: ci-wins
description: "Make CI at least 2x faster and cheaper, aiming for 4x, with a ranked pull request for each win."
argument-hint: "[workflow or job; none covers all of CI]"
disable-model-invocation: true
metadata:
  source: "https://x.com/theo/status/2136193768747589704"
  opencode/autoinvoke: "false"
---

# CI wins

Make CI at least 2x faster, and aim for 4x. The number that counts is wall time from push to the last required check.

Scope: $ARGUMENTS. With none, every workflow.

## Steps

1. **Baseline.** From the last 30 days of runs, take the median and slowest wall time per workflow, the queue time, the billed minutes, and the runs that were cancelled or repeated. Draw the critical path: the chain of jobs that sets the wall time. Done when each workflow has its numbers and its critical path.
2. **Find the wins.** Work on the critical path first, since speeding up a job outside it saves money and no time. Look for jobs that could run in parallel or be split, missing or missed caches, the same install or build done twice, work a change did not need, and superseded runs left running. Read how [T3 Code](https://github.com/pingdotgg/t3code) splits its workflows for ideas. Done when the listed wins together project to 4x, or every job left on the critical path has a reason it cannot get faster.
3. **Compare runners.** When CI uses stock GitHub Actions runners or something as slow, compare faster ones such as Blacksmith and Depot, using their current prices and this repository's minutes. Propose the switch with its cost. Creating the account, installing its app and paying are the human's.
4. **Build and measure.** Each win gets its own branch and pull request, opened through `open-pr` before the measurement, because some workflows run only on a pull request. Run the changed workflow at least 3 times with a cold cache and 3 with a warm one, and compare medians. Every required check still runs on the changes it protects, so list any check a change skips, and when. Secrets and permissions stay as narrow as they were.
5. **Report the numbers.** Refresh each pull request with its measurements, with `CI Win` as the first line of its description, followed by:
   1. The immediate improvement: `2m31s -> 1m54s (25% reduction)`.
   2. The estimated saving over 30 days, from the baseline's run count: `852 hours -> 205 hours (~$85)`.
   3. The risk of merging: high, medium or low.

**Reply:** the baseline and the projected wall time with every win merged, measured or labelled as an estimate, and when that falls short of 2x, what still holds the critical path and what it would take to move it, then the pull requests ranked with high win and low risk first. When several are low risk, list them with the `/land merge` command for each, which the human runs to merge them.
