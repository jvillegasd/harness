# Fix an existing app

**You own the app's motion and layout stability.** An app that works but whose motion feels off or whose content jumps gets its existing motion corrected, what is unnecessary removed, layout shifts fixed, and what is missing added, following Emil Kowalski's Fix an Existing App workflow (https://aiforui.dev/existing-app). Scope it to the whole app, or to the area the human names. Each step runs the named skill's steps.

Read `DESIGN.md` when the repository has one, and hold UI polish details to `emil-design-eng`. When the task is layout-shift-only and motion is not in scope, `skip:` steps 1 to 4 and 6 to 8 and run steps 5, 9, and 10.

1. Remove what does not belong with `remove-animations`: motion on keyboard-initiated actions, repetitive interactions, and decoration. Keep its list of what stayed and why.
2. Plan fixes for what stays with `improve-animations`: survey the scope and rank the findings. Choose which become plans, highest-ranked first, recording each skipped finding with its reason, then run each plan with `improve-animations`' execute step.
3. Find what is missing with `find-animation-opportunities`. It builds nothing and proposes only motion with a purpose, with exact values.
4. Build the proposals you accept with `animate`, under the same rules as the fixes. Record each rejected proposal with its reason.
5. Fix content that jumps on load or after interaction with `fix-layout-shift`. `skip:` it when the pass is motion-only and no layout shift is in scope.
6. Make sure it is smooth with `animation-performance` on the animations this run changed: the cause of each dropped frame, with before and after. A fix it marks as needing a real device stays unverified until one runs it; report it as that.
7. Make the animations this run kept, fixed, or built interruptible with `interrupt-ui`, fixing each one that jumps, restarts, ignores the click, or blocks the page.
8. Review the motion on the branch with `review-animations`. When it blocks, fix the findings and run it again until it approves.
9. Verify in the running app (`verify-work`, with the project's `verify-<app>` skill) on every surface the run touched.
10. Finish, as jvillegasd-mode's Finish lists.

**Reply:** the animations removed and kept, the plans run and the findings skipped, the proposals built and rejected, the layout shifts fixed when step 5 ran, the `interrupt-ui` table, the `review-animations` verdict, and the performance fixes, each marked verified from code, verified on a device, or unverified.
