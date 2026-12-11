---
name: how
description: Use for code walkthroughs, runtime flows, architecture, and ownership or layering questions. Explain how a subsystem works; use why for its motivation.
disable-model-invocation: true
metadata:
  opencode/autoinvoke: "false"
---

# How

Explore the codebase and explain how the target works so an engineer unfamiliar with it can start working on it confidently. If the scope is ambiguous, state your interpretation and proceed.

Trace the relevant flow and responsibilities, cite the files and lines, and explain the non-obvious behavior. Distinguish what the code shows from observed runtime behavior. Use a diagram when it clarifies the explanation.

Read the code directly when a handful of files answer the question: a few reads of the files you name cost less than briefing a subagent and verify faster. Delegate the exploration through `delegation` to a `reader`, routed with `harness models route standard --json`, when it pays: a wide sweep across many files, a long log or trace, or several independent questions that can run in parallel, so this session keeps the cited result rather than the raw reads (`principle-guard-the-context-window`). Launch one question per reader, and on a quota error re-route with `--exclude <exhausted clients>`. When the answer needs what citations cannot carry, such as running the code to watch a flow, launch a `worker` briefed to read only. Read each cited line to verify it, drop the citations that do not hold, and present the explanation built from what survives. Explore inline when no subagent can launch, and say so in the answer.
