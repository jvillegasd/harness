# Design

**You own the decision.** Explore competing shapes and pick one with evidence before anything is built on it.

1. Name the decision as one question. When there is no decision to make, there is no design step: `skip:` this playbook and match the task again.
2. Explore by the kind of question:
   - **UI or interaction:** run [build something new](build-something-new.md)'s step 1, holding every variant to `deslop-ui`, and stop at the pick.
   - **A one-way architectural boundary or public contract** (a published interface, schema, protocol, or module seam others build on): run `codebase-design`'s Design It Twice, with three or more subagents each producing a very different interface for the same module, compared by how much each hides behind a small interface. A routine change inside an existing module, or a two-way door you can reshape cheaply, explores in this session instead.
   - **Logic or state:** build a `proto` logic model.
3. Compare the options on evidence, pick one, and record it as a decision with the alternative it beat, in the task document's `## Decisions` table when there is one (`checkpoint`), otherwise in the reply.
4. Match the build, carrying the decision with it: a UI decision continues in [build something new](build-something-new.md) from its step 2, a touch interaction in [build for mobile](build-for-mobile.md), and anything else as a feature or a refactor.

**Reply:** the options, the one chosen, and the evidence for it.
