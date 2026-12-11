---
name: principle-launch-on-the-assigned-model
description: "Apply before launching any subagent. Route its tier to a client, model, and effort with `harness models route` and launch there; a launch with no model silently inherits the session's."
disable-model-invocation: true
metadata:
  opencode/autoinvoke: "false"
---

# Launch on the Assigned Model

**Why:** A subagent launched with no model runs on the session's model, and nothing fails to say so. A review meant for another model family loses its independence, and bulk work meant for a cheap tier runs on the expensive one. Each launch also costs tokens and latency, so route one only when it buys context isolation, independence, or parallelism.

**Pattern:**
- **Route before every launch.** Run `harness models route <tier> --json`, adding `--effort <e>` when the work needs more than the tier's configured effort, `--other-family <client>` when the brief needs a family other than the session's, and `--exclude <clients>` for clients already out of quota this session. Take the client, model, and effort it returns, and say its `note` when it has one. A skill that says to launch a subagent through `delegation` means this step first.
- **Launch where it routes.** Launch the installed `reader` or `worker` natively only when the routed client is this session's; otherwise use T3 Code's `delegate_task` with that provider, model, and effort, as `delegation`'s Route and launch steps describe.
- **Fail over on quota, never by guessing.** A quota or rate-limit error marks that client exhausted for this session: re-route with `--exclude <every exhausted client>` and launch the new result. Never edit `~/.harness/state.json`, tier settings, or substitute an unrouted model. When the cascade is exhausted, do work that does not need independence inline and report the exhausted clients; report independence-required work unverified.
- **Report where it ran.** Name each launch's profile, client, model, effort, and route (native or `delegate_task`), with any excluded client, so a launch that missed its assignment shows.
