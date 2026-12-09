# Feature

**You own the design. Plan, review, verify. Delegate implementation.** `build` builds it; the steps around it are what jvillegasd-mode adds.

1. Trace the affected subsystem.
2. Name the data shape and its organizing structure (`principle-model-the-domain`) before any logic: a state machine over scattered booleans, a table over branching, a typed model over repeated shape assumptions.
3. When the change crosses a function boundary, run [design](design.md)'s step 2 before implementing. `skip:` it for a change inside one function.
4. Run `build`'s One slice steps 1 to 3. Delivery waits for Finish.
5. Verify on the surface the user touches, in the running app (`verify-work`, with the project's `verify-<app>` skill or a journey test written with `tdd`).
6. Commit in small ordered units, each verified before the next (`principle-sequence-verifiable-units`).
7. Finish, as jvillegasd-mode's Finish lists.

**Reply:** what you built, the data shape and why, the design alternatives in a table when there were any, and open decisions.
