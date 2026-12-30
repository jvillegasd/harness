---
name: tool-call-wins
description: "Audit your agent history in this repository for slow tool calls, and open a ranked pull request for each one you can speed up."
argument-hint: "[period, client or tool to audit]"
disable-model-invocation: true
metadata:
  source: "https://x.com/theo/status/2136193757372686745"
  opencode/autoinvoke: "false"
---

# Tool call wins

Measure how long agents in this repository wait for their tools, and aim for 10x on the waits that cost the most. This covers time spent waiting; `/compute-wins` covers the machine running out of capacity.

Scope: $ARGUMENTS. With none, all the history this repository has.

## Steps

1. **Mine the history.** Read the sessions of every client that worked in this repository and its worktrees, matching each session by the directory it records. Write a script that extracts timestamps, commands, durations and exit states, and read its totals rather than raw transcripts. Transcripts can hold secrets, so cite a session by path and never quote it. Pair each call with its result to get its duration. Calls that ran in parallel overlap, so the wait is the time during which at least one blocking call was running, and the sum of durations is reported apart as tool time. Separate the tool's own time from time spent waiting for a human's approval, from calls run in the background, and from deliberate sleeps. Done when you can state the total wait, the tool time, the wait's share of session time, and the period the history covers.
2. **Rank by total cost.** Group calls by what they do and sort by count times duration, since a 3 second call made 2,000 times costs more than one 10 minute build. Include retries, and runs of calls that one command could replace. Done when the groups that make up 80% of the wait are listed.
3. **Reproduce and find the cause.** Build each benchmark fresh in a disposable directory, and never replay a command from the history that writes to a shared or live system or carries a credential. Time each top group today, and name what the time goes to before you change anything: startup, a full run where a filtered one would do, no cache, the network, or output so long it had to be read again. Drop what is already fast.
4. **Fix.** Each win gets its own branch and pull request, measured before and after with the same command. A faster command helps only when agents use it, so replace the slow path, or point the repository's agent instructions at the new one in the same pull request.
5. **Deliver.** Open each pull request through `open-pr`, with `TOOL CALL WINS` as the first line of its description, then the before and after numbers, the size of the win, and the risk (high, medium or low). Done when every group from step 2 has a pull request or a reason it has none.

**Reply:** the time spent waiting, then the pull requests ranked by size of win, lowest risk first among equals, then the groups left alone and why. Merging stays with the human.
