# Build for mobile

**You own how it feels on a phone.** A touch interaction, such as a drawer, a sheet, or a swipeable card, or a web app that should feel like an iOS app, built following Emil Kowalski's Build for Mobile workflow (https://aiforui.dev/build-for-mobile). Each step runs the named skill's steps.

Before building, read `DESIGN.md` when the repository has one, and hold every step to `emil-design-eng`, `apple-design`, and `deslop-ui`; the human's words and `DESIGN.md` win where they conflict with `deslop-ui`.

1. On web targets, check `modern-web-guidance` for standard HTML, CSS, and client JS primitives. Then pick what to build it with using `pick-ui-library`, before writing any of it by hand. Keep a library the project already uses for the same job. Record the choice as an `agent` decision with the alternative it beat.
2. Build the gesture with `gestures`, on the library from step 1: it tracks the finger 1:1, carries the release velocity, can be caught mid-animation, and has the snap points the task names. Controls inside it, such as chips and buttons, must not start a drag.
3. Fix what gives it away with `mobile-native`: sticky hovers, inputs that zoom the page, and the other tells of a website in a browser.
4. Keep it smooth with `animation-performance` on what this run built. A fix it marks as needing a real device stays unverified until one runs it; report it as that.
5. Make it interruptible with `interrupt-ui`: close it while it opens, grab it while it moves, and toggle it quickly; fix each jump, restart, or ignored touch.
6. Review the motion on the branch with `review-animations`. When it blocks, fix the findings and run it again until it approves.
7. Verify in the running app at a phone viewport with touch input (`verify-work`, with the project's `verify-<app>` skill or a device), dragging, flinging, and interrupting the gesture.
8. Finish, as jvillegasd-mode's Finish lists.

**Reply:** the library chosen and why, the gesture's snap points and drag exclusions, the native-feel fixes, the `interrupt-ui` table, the `review-animations` verdict, and the performance fixes, each marked verified from code, verified on a device, or unverified.
