# Motion

**You own the motion.** Animation work runs on Emil Kowalski's animation skills, and only on them: `impeccable`'s `animate` is not used for motion. Each step runs the named skill's steps. Scope it to what the human names: one animation or gesture, an area, or the whole app.

1. For an existing app or area, follow Emil Kowalski's Fix an Existing App workflow (https://aiforui.dev/existing-app). `skip:` this step and its substeps when the task is one new animation or gesture.
   1. Remove what does not belong with `remove-animations`: motion on keyboard-initiated actions, repetitive interactions, and decoration. Keep its list of what stayed and why.
   2. Plan fixes for what stays with `improve-animations`: survey the scope and rank the findings. Choose which become plans, highest-ranked first, recording each skipped finding with its reason, then run each plan with `improve-animations`' execute step.
   3. Find what is missing with `find-animation-opportunities`. It builds nothing and proposes only motion with a purpose, with exact values. Record each proposal you reject with its reason.
2. Build the new motion, from step 1's accepted proposals or the task: `gestures` for anything the user drags, swipes, flings, or holds, and `animate` for the rest, or `animate-expo` in React Native and Expo. When several elements move together, settle what leads, what follows, and what stays still with `choreograph` first.
3. Review the motion this run changed with `review-animations`. When it blocks, fix the findings and run it again until it approves.
4. Make sure it is smooth with `animation-performance` on the motion this run changed: the cause of each dropped frame, with before and after. A fix it marks as needing a real device stays unverified until one runs it; report it as that.
5. Verify in the running app (`verify-work`, with the project's `verify-<app>` skill) on every surface the run touched, interrupting each animation and gesture mid-flight.
6. Finish, as jvillegasd-mode's Finish lists.

**Reply:** the animations removed and kept, the plans run and the findings skipped, the motion built and the proposals rejected, the `review-animations` verdict, and the performance fixes, each marked verified from code, verified on a device, or unverified.
