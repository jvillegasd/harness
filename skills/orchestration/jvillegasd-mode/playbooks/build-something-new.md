# Build something new

**You own the shipped piece.** One piece of UI goes from an idea, or from a finished design export, to something you can ship, following Emil Kowalski's Build Something New workflow (https://aiforui.dev/build-something-new). Each step runs the named skill's steps.

1. Try a few versions with `prototype`: three genuinely different variants by default behind its picker. Pick one on evidence and record it as an `agent` decision with the variants it beat. `skip:` this step when the human already said how it should look, when the design arrives finished as an export from a design tool (such as a pen.dev HTML view), when [design](design.md) already picked the variant, or when the task is one animation on UI that exists.
   - Hold each variant to `emil-design-eng`'s craft rules, and to `apple-design`'s when it is gesture-driven or physical.
   - When it runs on phones, apply `mobile-native`'s fixes to every variant.
2. Choose libraries with `pick-ui-library` before hand-rolling a component, whichever path brought the design. When the design arrives as an export, port it into the app: rebuild its markup in the project's components, mapping its colors, spacing, radii, and type onto the project's existing tokens, and add a token only for a value the project lacks. Keep the export as the visual reference, and record each deviation from it as an `agent` decision with its reason.
3. Bind it to the backend with [feature](feature.md)'s step 2, then `build`'s One slice steps 1 to 3: name the data shape, then wire the data it reads and the actions it triggers (submits, saves, deletes), replacing the sample content. Delivery waits for Finish. `skip:` it only when the view neither reads backend data nor triggers a backend action.
4. Animate it with `animate`, making its decisions in order: whether to animate at all, the purpose, the easing, the duration, and the properties. Use `gestures` for anything the user drags, swipes, flings, or holds, `animate-expo` in React Native and Expo, and `choreograph` first when several elements move together.
5. Try to break it with `break-ui`, invoked as `<component> + fix`: worst-case data behind a dev-only toggle, and a report with fixes. Settle what it leaves as decisions for you by jvillegasd-mode's Deciding rules, and apply the fixes before the next step, so the review covers what will ship.
6. Make it interruptible with `interrupt-ui`: interrupt each animation halfway, and fix every one that jumps, restarts, ignores the click, or blocks the page. Apply the fixes before the review.
7. Review the motion on the branch with `review-animations`. When it blocks, fix the findings and run it again until it approves.
8. Verify in the running app (`verify-work`, with the project's `verify-<app>` skill), with the worst-case toggle on and off, repeating `interrupt-ui`'s step 4 checks, and against the design export at the same viewport when there is one, and trigger each backend action the view binds.
9. Keep what the human corrected with `learn-taste`: turn each correction from this session into a rule with its reason, usually in `DESIGN.md`. `skip:` it when the session had no corrections. Save a rule only when the human approves it; under autopilot, propose it in the reply instead.
10. Finish, as jvillegasd-mode's Finish lists.

**Reply:** the variants and the one chosen when step 1 ran, the deviations from the design export, the motion decisions, what `break-ui` broke and how it was fixed, the `interrupt-ui` table, the `review-animations` verdict, and the rules saved or proposed.
