---
name: 3d-scene
description: "Make a soft 3D illustrated scene for UI (landing hero, empty state, onboarding) with an image model, then set live labels over it in HTML. Use when a page needs a clay-style scene or character, a phone mockup sits badly on a photo, or a new scene must match an earlier one."
disable-model-invocation: true
metadata:
  opencode/autoinvoke: "false"
---

# 3D scenes for UI

One **diorama** carries the whole picture: one frame, one light, one palette. The image holds the objects; HTML holds every word and number, anchored to those objects. That is what makes it read as one piece, and what keeps the text sharp, translatable, selectable and correct.

## Model

Recommended: **Codex Astra** (`gpt-6.3-astra`, reasoning effort `medium`) with its built-in image tool. On 2026-12-29 it drew a landing hero this way with correct hands, whole objects and no stray writing; no other model was compared.

This skill names its model instead of routing a tier, because a tier says nothing about drawing. In T3 Code, launch it with `delegate_task`: `target.providerInstanceId` `codex`, `target.model` `gpt-6.3-astra`, option `reasoningEffort` `medium`. In a Codex session on that model, draw natively. If it is unavailable, say so and ask before using another: OpenPencil's `generate_image` and pen.dev also draw, but bill the user or count against their plan. Run the image work outside the repository, and tell the child that its tool may save elsewhere (`~/.codex/generated_images`) and that it must copy the finals; it stops otherwise.

## Steps

1. **Choose the moment.** One person doing the product's main action on one hero object, with two or three smaller objects for the labels. Take facts from the app: the real object, its real parts, the real status words. Done when one sentence says who does what to which object.
2. **Measure the frames.** Read the box the scene fills at phone, tablet and desktop widths. Ask for the tallest one and let wider boxes crop the empty part; one image then serves every width. Done when you know the ratio, the crop anchor and which strip stays empty for the heading.
3. **Write the prompt** from [PROMPT.md](PROMPT.md). When a scene already exists, attach it as the reference and name what must stay the same.
4. **Inspect at full size.** Look at the file yourself, object by object: anatomy of the real object, hands, stray writing, cut objects, the empty strip. Then read it as the customer's expert would: an instrument showing a fault beside a label that says all is well is a defect, however good the render. Fix by editing the image with a named change, at most three tries. Done when every object passes or the defect is reported.
5. **Set the labels** as below, on the real page.
6. **Verify** at 360, 390, 768, 1024, 1440 and 1920 px: no label covers another label, the heading, a face or the hero object's key part; no seam; the image is at least twice its largest CSS width, or its limit is reported.

## Setting it in HTML

- The box is `position: relative; overflow: hidden; container-type: inline-size`. The image sits in an inner wrapper that keeps the image's own ratio and is anchored to the bottom, so a shorter box crops the empty wall only.
- Labels live inside that inner wrapper, placed in percent of the image: `left` is the object's centre, `top` is just above it, with `transform: translate(-50%, -100%)`. Percentages of the outer box drift as soon as it crops.
- The heading is placed against the outer box, in the empty strip.
- Size text with `max(<minimum px>, <n>cqw)`, so it grows with the scene and never falls below the project's minimum.
- Adjust a label for a small scene with `@container`, since the scene can be wider on a stacked tablet than beside the copy on desktop, and cap the scene's width in both layouts.
- A label holds an identifier and a state word, never colour alone. Two lines and three labels fit a 346 px box.
- When the box is taller than the image, paint the box in the wall's colour and fade the image's top edge with `mask-image`.
- The scene is one picture to a screen reader: descriptive `alt` on the image, `aria-hidden` on the heading and labels when they are sample data.
- Ship WebP at quality 80 to 85, with `width` and `height`; `fetchpriority="high"` in a hero, `loading="lazy"` below it.

## Rules

- The character and objects are original. A reference site gives structure (one frame, labels on objects, one palette), never its mascot, people or brand.
- Numbers in the labels agree with each other and with the rest of the page, and are sample data, never presented as a customer's.
- Record in the project's design document how the image was made and what must stay the same, so the next scene matches.
