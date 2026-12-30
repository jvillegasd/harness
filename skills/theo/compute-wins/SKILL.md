---
name: compute-wins
description: "Audit your agent history in this repository for work held up by CPU, RAM or compute, and open a ranked pull request for each fix."
argument-hint: "[period, client or area to audit]"
disable-model-invocation: true
metadata:
  source: "https://x.com/theo/status/2136193755938222190"
  opencode/autoinvoke: "false"
---

# Compute wins

Agents run in parallel only as far as the machine lets them. Find where past sessions in this repository ran out of CPU, RAM or compute, and make the codebase and its workflows need less.

Scope: $ARGUMENTS. With none, all the history this repository has.

## Steps

1. **Mine the history.** Read the sessions of every client that worked in this repository and its worktrees, matching each session by the directory it records. Write a script that extracts timestamps, commands, durations and exit states, and read its totals rather than raw transcripts. Transcripts can hold secrets, so cite a session by path and never quote it. Look for processes killed for memory, timeouts, commands that slowed down while others ran, builds and servers started more than once, and sessions waiting for a free slot. Done when each bottleneck has its count, its total time, and the sessions that show it, and the reply can state which period the history covers.
2. **Reproduce.** Build each benchmark fresh in a disposable directory, and never replay a command from the history that writes to a shared or live system or carries a credential. Run each frequent bottleneck today and measure its peak memory, CPU time and wall time, alone and with the parallel load the history shows. Drop what no longer happens. Done when every remaining bottleneck has a baseline.
3. **Fix the cause.** Prefer work that is no longer done (a skipped rebuild, a shared cache, one server in place of five) to work that is capped. Lower a worker count only when the measurement shows total time holds. Each win gets its own branch and pull request, measured before and after with the same command.
4. **Deliver.** Open each pull request through `open-pr`, with `COMPUTE WINS` as the first line of its description, then the before and after numbers, the size of the win, and the risk (high, medium or low). Done when every reproduced bottleneck has a pull request or a reason it has none.

**Reply:** the pull requests ranked by size of win, lowest risk first among equals, then the bottlenecks left alone and why. Merging stays with the human.
