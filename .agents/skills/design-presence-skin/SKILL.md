---
name: design-presence-skin
description: Design, implement, preview, or critique desktop skins for Agent Discord Presence. Use for new skin concepts, built-in MyGo devices, JSON skin packs, shaped windows, skin-specific controls, menu bar popups, and matching app or tray icons. Covers desktop UI only, separate from published Discord activity.
---

# Design a Presence skin

Use the requested scope. For concepts, show the designs and how they work. For implementation, build and inspect the relevant surfaces. For a targeted fix, preserve the rest of the design. Resolve the links in this file relative to the skill and run commands from the repository root.

## Choose what to build

- **Shareable pack** — Follow [the v1 API](../../../apps/desktop/SKINS.md) and [Studio](../../../apps/desktop/examples/skins/studio.json). The manifest controls Overview. The host supplies the expanded panel and popup using the pack's styling. Use this route for artwork and layouts people can install without rebuilding.
- **Built-in skin** — Read [the native implementation notes](references/native.md) for bespoke layouts, interactions, panel shells or menu bar devices. For a full new skin include the picker thumbnail, app icon and menu bar symbol.
- **Concept exploration** — Decide which route could deliver each proposal. Call out anything that needs a host change. If the user wants alternatives, vary the silhouette, physical scale and way of selecting a session. Compare them at the same desktop scale.

## Sketch the interaction before commissioning art

For each direction, describe the object in one sentence and mark up a silhouette with the display, active controls, drag surfaces and empty space. Put a real session title and the longest button label into that sketch. Resolve crowding here, while the shape is still cheap to change.

For example, a label printer could show activity on a strip of paper extending beyond the housing. A rocker browses sessions, a stamp key pins one and a separate Auto key resumes following. The paper feeds into a longer settings panel. A tear-off ticket becomes the tray popup. The outline of a paper roll with a single cutout becomes the menu symbol. This direction needs native work for the rocker and custom popup.

## Design the object and the interaction together

1. **Start with a task.** Sketch where the eye finds the current agent, what it is doing, and whether sharing is active. Show how to inspect another session, pin it, resume automatic selection, stop sharing and reach settings. On a small pager, previous/next can browse a message while a separate pin key commits the choice. On a larger console, several sources can stay visible. Preserve the distinction between browsing and changing what Discord shows.
2. **Give the object a believable footprint.** Choose its resting size in screen points. A pocket device should take less desk space than a console. Try an offset display, a hinged secondary part, a protruding key or a gap between modules. Check the silhouette with all text hidden. If alternatives still read as the same top bar and body, change the arrangement of working parts.
3. **Compose the hardware in one pass.** Draw the window keys, skin switch, labels' mounting surfaces, screen recesses and physical buttons in the same perspective, material, light and wear as the shell. Reserve blank faces for live text and symbols. For an existing shell, use the original artwork as the reference and preserve working geometry. Transparent raster art suits molded plastic, glass, wood and soft shadows. Vectors and native drawing suit crisp marks and live states.
4. **Make the affordance visible at rest.** A leaf can look like decoration. Give it a pressed edge or a mounting point and a legible “Skins” legend on the object itself. A player's eject key might serve the same purpose. Check that a first-time user can find it without hovering. Add cursor, hover, press, accessible label, tooltip and keyboard access where the host supports them. Keep close, minimize and full screen recognizable.
5. **Design a matching family.** Reuse distinctive materials, typography, icon strokes and display treatments across Overview, expanded pages, dialogs and the quick panel. Give the popup its own composition for quick actions. Render local agent marks as part of the display, such as a pixel glyph on an LCD. Check that Codex and other agents remain distinguishable. Leave the Discord profile preview and published assets independent.
6. **Shrink the whole composition.** Check text, icons, margins and hit areas at the minimum size. If labels stop fitting, shorten or rearrange controls and provide access to overflow. Keep major controls reachable with long English labels and Chinese glyphs. Keep live activity, time and translated labels out of static artwork.

For illustrated skins, give the artist or image tool the approved silhouette, viewing angle, light source, blank display areas, exact number of key faces and intended gaps. Ask for a complete object on transparent surroundings with room for protrusions. Review the shell with live labels overlaid before producing the rest of the family. If a button looks pasted on, revise its mounting surface and shadow in the shell. If users miss it, test a clearer legend or shape at rest.

For [agent icons](../../../apps/desktop/SKINS.md#agent-icon-packs), pair a `<stem>.agents/` folder with the manifest or ship it on its own. Draw for 16–32 points. Check the actual display behind each symbol, especially a bright selected key next to dark inactive keys. Preview partial sets with missing agents and check the fallback.

## Review what actually renders

Run either example with the desktop toolchain in [the desktop README](../../../apps/desktop/README.md). Replace the argument with an exact built-in name or a path to a local manifest.

```sh
node .agents/skills/design-presence-skin/scripts/preview.mjs "Pocket pager"
node .agents/skills/design-presence-skin/scripts/preview.mjs apps/desktop/examples/skins/studio.json
```

The helper prints a temporary directory of PNGs from MyGo using mock sessions and isolated preferences. Inspect Overview at default and minimum sizes, the four expanded pages and the tray in English and Simplified Chinese. Check the icon choices in Preferences. For concepts or reviews, share ordinary images at readable scale, identify the main action and explain an important trade-off. Label mockups and actual renders clearly.

For working skins, check empty, stopped, pinned, automatic, overflow and error states. Check light and dark overrides, missing fonts, keyboard access and unsaved edits when switching skins. On macOS verify click-through holes, drag regions and rapid skin changes in a real window. A still image cannot establish those behaviors. Report which checks ran and which remain unverified. Keep review work local to the UI and fixtures.
