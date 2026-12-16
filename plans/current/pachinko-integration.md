# Pachinko presentation and integration

[Keep Pachinko readable and resumable](../../ROADMAP.md#pachinko) lets players follow the same ball through all eight intensity levels. Provide outlined balls and distinct cup symbols in wireframe, saturated flat colors without decorative motion, then optional contact rings, short trails and layered cup ripples. Keep active paths visible. Suppress decorative movement under reduced motion.

Draw the diorama behind the track, with clear openings around each collision surface. Let the frogs follow the nearest ball and the turtle track the oldest active ball. Hold the gaze until the tracked ball leaves the scene to avoid rapid switching. Clamp pupils to the eye shapes. At high intensity add tiny passengers, layered scenery and a plume of glowing paper stars above the volcano. Avoid flashes and camera shake.

With decorative motion disabled, freeze gaze and background characters. Show the same switch positions, carrier progress and open routes through solid outlines, arrows and shape changes. Keep every physics event on the same tick. Check the final board in wireframe and the first board at maximum intensity.

Compare the [CC0 impact candidates](../past/sound-sourcing.md) with a generated tick. If enabled through working effects controls, prioritize cup landings, skip grazing contacts and combine dense hits into one soft accent per short window. Start with the strongest hit per 50 ms. Listen for fatigue with six balls. Audio remains optional and silent by default.

Append a stable ID, preserve existing saves and store board, active positions and velocities, simulation tick, aim, tallies, switch positions, mechanism timers and carried ball identities locally. Restore paused with no elapsed-time progress or pending finger. Validate ranges and reject invalid layouts. Demonstrate the frog gaze, lily pad deflection and a landing from actual play. Follow the [preview and deployment gate](../../docs/previews.md) including capture, manifest, visual and navigation review, asset tests, canonical verification and development publication checks.

Remaining acceptance includes physical device evidence. Compare identical inputs across intensity, mute and resume. Confirm equal paths and cup counts, readable stills and loops, silent launches, offline recovery and stable Android frame times at maximum occupancy before closing.

## Build 129

Implemented the local save, controls, three preview styles, physical cues and optional effects. Creatures follow the oldest live ball consistently. Vivid adds trails and stars. Two trigger rows stand in for individual object collision meshes. Reviewed the generated posters and sampled both loops through the final frame. Android performance, comfort and physical input checks remain open. See the [implementation and checks](../../journal/2026-12-16.md#pachinko-and-connect-3).
