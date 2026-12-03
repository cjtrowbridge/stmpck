# Shore layout and wave HUD

The [Robinson deliverable](../../../ROADMAP.md#robinson) requirement “Shore layout and wave HUD” expands the playable board to eight columns and twelve rows and makes health, wave timing and controls readable during play. Preserve the original camp landmarks, saved progress and turn-based economy.

Update model geometry, pathfinding, touch and keyboard targeting, renderer and gallery projection together. Translate legacy tile positions on load. Show the scheduled wave at upper left and filled/empty SVG hearts at upper right, with touch and keyboard controls above the action buttons. Complete after migration, scheduling and navigation checks, a visual layout review and canonical preview/build validation.

The rule/save tests, wave and geometry regressions, Firefox layout checks, sprite review and canonical build passed. See the [journal](../../journal/2026-12-03.md#shore-layout-revision) for evidence.

In the 8×16 trial, the Pixel 4a resumed the version 5 camp on turn 27 with its health and progress intact. One Wait action brought in the scheduled crab and reset the countdown. The upper HUD and lower control instructions were inspected in both orientations.

The requested 8×12 revision supersedes the trial. Check the trial save upgrade, final tile proportions and the HUD on the Pixel.

Final 8×12 preflight passed. The app tests check square cells and touch selection of the last forest tile in both orientations. Save tests cover the original 7×7 camp and the 8×16 trial. In Firefox portrait the eight columns occupied 388 pixels and the ten ground rows occupied 485 pixels, giving the same 48.5-pixel pitch on each axis.

Complete. The final 8×12 APK resumed the existing Pixel camp and passed the on-device HUD and orientation checks.
