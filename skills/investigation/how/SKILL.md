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

Delegate the exploration through `delegation` to the `code-search` role, one question per launch, even when a few files answer it, so this session keeps the cited result rather than the raw reads (`principle-guard-the-context-window`). Split a broad target into distinct questions and launch them in parallel. When the answer needs what citations cannot carry, such as running the code to watch a flow, launch a read-only `worker` instead. Read each cited line to verify it, drop the citations that do not hold, and present the explanation built from what survives. Explore inline only when no subagent can launch, and say so in the answer.
