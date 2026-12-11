---
name: delegation
description: "Trigger: hand work to a subagent. Route a tier to a client, model, and effort with `harness models route`, launch a `reader` or `worker` natively or through T3 Code, fail over when a client is out of quota, and check the result."
disable-model-invocation: true
license: MIT
metadata:
  author: jvillegasd
  version: "2.0"
  opencode/autoinvoke: "false"
---

Launch a subagent at the tier and effort this machine routes it to, and check what it returns. Every subagent is a `reader` (read-only) or a `worker` (write-capable).

## Why

The session's context is the run's working memory: it holds the goal, the plan, and the judgment that checks every result, and it degrades as it fills (`principle-guard-the-context-window`, read it in full). So the session leads, planning, briefing, reviewing, and verifying, and keeps only reduced results. Delegate for one of these benefits, and name it in the brief:

- **Context:** work whose raw material would crowd the session. A search or read across many files, a long log, transcript, trace, or profile, or a broad sweep of mechanical edits.
- **Independent inspection:** a fresh agent without the author's reasoning, such as a reviewer or a run-as-user verdict.
- **Parallel work:** independent pieces that can run at once, each with its own output, such as epic slices in separate worktrees.

Keep work inline otherwise. A read of the file you are about to change, a lookup a handful of tool calls answer, or a step whose reasoning the session needs to hold costs less than briefing it. Single-slice implementation stays inline: the session writes the test, edits the code, and verifies it in one context window (`build`). Each launch spends tokens and latency and loses context in the handoff, so spawn one only for a benefit above, never one per file or per step out of habit.

## Profiles

| Profile | Access | For |
| --- | --- | --- |
| `reader` | Read and search | Cited answers, logs, traces, a blind review: a brief that changes no file |
| `worker` | Read, run, and edit inside the brief | Analysis, a bulk sweep, or an isolated slice that changes files |

Only these two profiles are installed. A skill that ships its own named agents launches those agents as it describes; they are not profiles. Task procedure lives in the skill or the brief, never in an agent.

## Tier

Route by the work the brief asks for, not by the skill that asked. `harness models` maps each tier to a client, model, and effort, and the human changes it there (`harness models show`):

| Tier | Work |
| --- | --- |
| `heavy` | System design, architecture |
| `high` | Defects, engineering, analysis, judging, review |
| `standard` | Scoped work with tests |
| `fast` | Classification, gathering data in volume, mechanical edits |

Pass `--effort <e>` only when the work needs more than the tier's configured default, and `--other-family <client>` when the brief needs a model family other than the session's, such as a blind review.

## Route and launch

1. Route before every launch (`principle-launch-on-the-assigned-model`):

   ```
   harness models route <tier> [--effort <e>] [--other-family <client>] [--exclude <clients>] --json
   ```

   It returns `{tier, client, model, effort, source, note, fallbacks}`. Use the client, model, and effort it returns, and say its `note` when it has one (a tier that fell back, an effort the client does not take). A non-zero exit means no client in the cascade can run: do work that does not need independence inline and say so, and report independence-required work unverified.

2. Launch where it routes. When the routed client is this session's client, launch the installed profile natively: Claude Code's Agent tool (passing the routed model alias `fable`, `opus`, `sonnet`, or `haiku`), a Codex subagent spawned by the profile's name, or OpenCode's `task`. The Agent tool takes no effort and no full model id, and native Codex/OpenCode launches keep their installed model, so a launch whose routed full model id or effort differs from what is installed goes through step 3. Without T3 Code, launch at what is installed and report what was not applied.

3. Otherwise, in a T3 Code session, start it with `delegate_task`:
   - `target.providerInstanceId` is `claudeAgent`, `codex`, `opencode`, or `antigravity` for the routed client.
   - `target.model` is the routed model, taking the matching id `orchestrator_capabilities` lists for an alias such as `opus`.
   - The effort goes in that provider's option: `effort`, `reasoningEffort`, `variant`, or `thought_level`.
   - A `worker` that needs its own checkout gets `isolation: "worktree"`, which starts from the parent's commit, so commit what the child must see first.
   - The child loads no installed profile, so open its brief with the profile's installed definition (such as `~/.claude/agents/reader.md`) before the task. Its access limits are then instructions only.
   - Wait for the completion wake-up instead of polling, and `task_cancel` a delegate you no longer need.

4. Outside T3 Code, when the routed client is another client this session cannot reach, re-route with `--exclude <unreachable-client>`. If no reachable client remains in the cascade, run non-independent work inline and report the skipped clients; report independence-required work unverified (except `review`'s explicit `single-family` mode under `autopilot`).

5. After a `reader` launched through `delegate_task` reports, record and compare `git rev-parse HEAD` and `git status --porcelain --ignored` in the checkout before and after launch: the child has no read-only runtime, so its access limits are instructions only. Report any change it made and keep it out of the branch; that reader's result is unverified.

6. On a quota or rate-limit error, remember that client as exhausted for this session only, re-route with `--exclude <every exhausted client>`, and launch the new result. Report each skipped client. Never edit tier settings or write to `~/.harness/state.json`. When the whole cascade is exhausted, do work that does not need independence inline and report the exhausted clients; report independence-required work unverified (except `review`'s `single-family` mode under `autopilot`).

## Effort and escalation

Start at the tier's configured effort: `medium` by default, or `low` for a mechanical edit. Run a real check (tests, build, type-check, or the changed command) before declaring work done, even at `low` effort, because a cheap run skips verification first. Escalate in this order, only on evidence:

1. Raise `--effort` when a check fails or the fix stalls at one layer, and rerun the check.
2. Move up a tier when higher effort still fails on the same check.

Change model only at a subagent boundary, by routing the next launch: never switch models mid-conversation inside the main loop, because it invalidates the prompt cache and drops preserved thinking blocks on a downgrade.

## Brief

Write each brief to stand alone: open with the goal, then the scope it may touch, the base commit, how to verify it, and what to report. Point at files, tickets, and documents by path or link rather than pasting them, so the brief stays small and the child reads only what it needs.

Every profile definition ends with the delegate rules (`harness install` appends the repository's `roles/delegate.md` to each): the brief's bar is the whole bar, the child decides reversible choices and names them, its result comes back reduced with long evidence in a linked file, and the parent commits and ships. A brief therefore states only what this task adds to them, such as a stricter bar or a report shape, and never restates them.

Give new work, a fix round, or a retry to a fresh agent whose brief consolidates the original brief, every later directive, and the prior agent's result and branch. Resume or message an existing agent only when the work needs state that lives in it and is costly to move: its checkout, its uncommitted changes, or a process it still runs. A resumed agent can drop directives it was given earlier, so its "done" is checked like any result.

## Results

Check each result against its assigned scope and the actual Git state; a completion message alone is not evidence. Check it by the pointers it gives, reading the diff and the cited lines and rerunning its verification commands rather than redoing the task here, then keep your own short summary in the session and let the raw result go. Keep complete results before releasing disposable resources when recovery may need them.

## Output

Each subagent launched, the benefit it was launched for, its profile, client, model, effort, and route (native or `delegate_task`), any client excluded for quota, its result checked against scope, and any work that could not launch.
