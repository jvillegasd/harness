# Delegation

Sometimes the main agent hands a piece of work to a helper agent, called a subagent. This page explains the two profiles a subagent runs as, how the agent picks its model, and what limits it.

## When the agent delegates

The main conversation's context is its working memory, and reasoning gets worse as it fills. So the main agent leads: it plans, writes briefs, reviews, and verifies, and it hands bulk work to subagents, keeping only their short results. It delegates for one of three reasons:

- **Protecting the context:** a search across many files, a long log or trace, or a broad mechanical sweep. The main agent reads the finding or the diff instead of producing it.
- **Independent inspection:** a fresh agent that has not seen the author's reasoning, such as a reviewer.
- **Useful parallel work:** separate pieces that can run at the same time.

Otherwise the work stays with the main agent. A one-slice change is written, tested, and verified in the main conversation; a subagent is worth its cost only for one of the reasons above, such as independent slices of an epic built in parallel. Briefs point at files instead of pasting them. Every subagent also carries the same [delegate rules](../roles/delegate.md), so briefs never repeat them: the brief's checks are the whole bar, the subagent makes reversible choices itself and says which, it reports a conclusion with file and line pointers and links long logs instead of pasting them, and only the main agent commits.

## The profiles

Every subagent runs as one of two generic profiles. What it does comes from its brief or the skill the brief names, never from the profile.

| Profile | Job | Limits |
| --- | --- | --- |
| `reader` | Answer from the repository without changing it: cited answers, logs and traces, a blind review | Read and search only |
| `worker` | Any task that runs commands or edits files inside its brief: analysis, a bulk sweep, an isolated slice | No commits, publishing, tracker writes, merges, worktree removal, or further delegation |

The definitions live in [roles/](../roles/). The installer renders both for Claude Code, Codex, and OpenCode, six agent files in all. Antigravity does not use rendered agent files; launches routed to Antigravity run through T3 Code with the profile definition included in the brief.

A subagent saying it finished is not proof. The main agent checks its scope, the Git state, and the results itself.

## How the model is chosen

Agents launch subagents through the `delegation` skill. Each launch is routed to a tier by the work it hands over: `heavy` for system design, `high` for defects, analysis, and review, `standard` for scoped work with tests, and `fast` for classification and bulk reads. Before every launch the agent runs `harness models route <tier>`, which returns the client, model, and effort to use:

- **Tier effort:** each tier has a default effort, `medium` (or `low` for `fast`) unless you set one. The agent passes a higher `--effort` only when the work needs it, and raises effort before it moves up a tier.
- **Fallback cascade:** each tier has an ordered list of clients to try when its own client cannot serve it. When a client is out of quota, the agent routes again with that client excluded and takes the next one. It never edits your settings to get around a limit.
- **Other family:** a blind review asks for `--other-family <your client>`, so the reviewer runs on a different model family from the session.

To see or change which client, model, effort, and fallbacks serve each tier, run `harness models`. The installed `reader` and `worker` agents carry the models of the `fast` and `standard` tiers, for launches that run at those tiers natively.

Where the subagent runs depends on the routed client:

- **Same client as your session, at the installed model:** it runs as a native subagent.
- **Another client, model, or effort:** it runs only inside a T3 Code session, as a delegated task with that client's model and effort. A T3 Code child does not load the installed agent, so the profile's definition is sent along in its brief.

If a profile is missing or out of date on this machine, `harness install` sets it up. When a review needs an independent reviewer that cannot run, the review is reported as unverified. The author does not review its own work instead.

## Subagents in a review

A review launches one blind `reader` on another model family. [How review works](review.md) explains what it sees, which findings reach you, and how fixes are checked.

## How strongly the limits are enforced

Each client enforces profile limits differently:

| Client | How the `reader` is limited |
| --- | --- |
| Claude Code | Tool permissions, plus a shell guard that allows only read commands |
| OpenCode | No shell, and only its read and search tools |
| Codex | Native subagents inherit the parent session's sandbox |
| T3 Code delegate | Runs in the mode it inherits. T3 Code has no read-only mode, so the limits are instructions in the brief |

Some `worker` limits are instructions only, in every client.

Treat these as best-effort controls. The repository's tests check the generated configuration, not whether a live client obeys it. Runtime enforcement stays unverified until an approved test runs against the installed client.
