# Prompts for a 3D scene

Fill the brackets, keep the order, and write it in English.

## First drawing

```
Generate <n> illustration(s) with your image generation tool for <product, one line: what it does and for whom>. Do not edit any repository file, do not commit, and launch no subagents. Your image tool may save outside the output folder, such as in ~/.codex/generated_images: that is fine, copy the finals there.
Output folder (create it): <absolute path>
Reference: <absolute path of the earlier scene, or remove this line>. Keep its character, objects, palette, light and render style; change only what is listed below.

Style: soft, polished 3D render, rounded toy-like shapes, matte plastic and clay, soft studio light from the upper left, gentle shadows. One limited palette: <wall, two hex values>, <brand colour, hex> for <shelves, clothing>, white and pale grey, and <one accent> for <the hero object> as the only strong colour. <Tone, such as: friendly but serious enough for a workplace safety team>. An original design: do not imitate any existing brand's mascot or characters. No text, letters, numbers or logos anywhere; screens and labels are plain or carry an abstract pattern.

<file name>, <ratio and orientation, native tool size such as 1024x1536>. <Setting> seen straight on, almost no perspective. <Character: role, clothing, crop, position in the frame> <does the action> toward <the hero object>, at <position>, about <n>% of the image height, with correct anatomy: <list its real parts and the state each instrument shows>. <Two smaller objects>, whole and apart from each other, each with clear wall above it for a small HTML label. The top <n>% of the image is plain wall, empty, for a heading set in HTML.

Look at each result yourself and, at most twice per image, edit it with a named change if there is writing, a malformed hand, a wrong part, an object cut by the frame, or no free space at the top. Do not upscale: deliver the size the tool returns. Reply with the final paths, their pixel sizes, the position in percent (x, y) of the top centre of each object, and any remaining defect.
```

## Edit

```
Edit one illustration with your image generation tool. Do not edit any repository file, do not commit, and launch no subagents. Your image tool may save outside the output folder, such as in ~/.codex/generated_images: that is fine, copy the final there.
Output folder: <absolute path>
Input image: <absolute path>. Pass it to the image tool. Keep its character, objects, palette, light and render style; change only this:
1. <named change, with the object, its position and the state it must show>
No text, letters, numbers or logos anywhere. Look at the result at full size and zoom into each changed part. Do not upscale. Reply with the final path, its pixel size, the position in percent (x, y) of the top centre of each object, and any remaining defect.
```

## Notes from use

- "Seen straight on, almost no perspective" is what lets flat HTML labels sit in the scene.
- Naming the instrument's state matters: left open, the first extinguishers came back with their gauge needles between yellow and red.
- The empty strip comes back shorter than asked: 33% returned as 22%, then 28% after an edit. Ask for about 10 points more than the heading needs, and measure it.
- Ask for the tool's own size: 1024x1536 (2:3) or 1536x1024 (3:2). Asked for a larger minimum, Astra cropped and enlarged the image to reach it.
- A 2:3 portrait with the top third empty served one hero from 360 to 1920 px: bottom-anchored in a 5:7 frame on phones and tablets and 3:4 on desktop. As WebP at quality 84 it weighed 57 KB.
- Editing the earlier image with a short numbered list of changes kept the character and objects, and fixed the gauges.
