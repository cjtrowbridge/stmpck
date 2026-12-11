# Build 120 · Shore camera, cliffs and food stores

The real-time shore camera centers on the castaway's saved fractional position at every zoom. The same transform drives screen-to-tile input, reach outlines and placement. The visible area can extend beyond the original 45 × 28 grid, while clicks on scenery have no tile. The original grid, resources and saved structures keep their coordinates.

Forested rock faces frame the west and east edges. The ocean extends north of the wreck, and the forest continues inland past the southern tree line. The original forest path still opens at 100 stored food. The HUD reads the current total from all food stores after that milestone, including later deposits and withdrawals.

Native tests held the castaway at the exact viewport center with fractional coordinates at the landing, both cliffs and the forest path across portrait and landscape dimensions and three zoom levels. Clicks on the far side of a cliff returned no target. The race suite passed.

In Firefox, holding the mouse button beside the castaway and walking east from the west cliff placed nine consecutive fence tiles on the same row in the final build. Attempting to walk through each cliff stopped the castaway. Reviewed the west cliff in portrait and the east cliff in landscape. A food-store transfer raised the displayed goal to 137/100. Withdrawing the food updated the total and preserved the unlocked path.

Regenerated the 22-game preview manifest and reviewed the Robinson wireframe, default and vivid previews. The bundled Robinson capture stays focused on the wreck and crab crossing, and its 536,727 compressed bytes match the prior release. Preview integrity checks and canonical Linux amd64, WebAssembly and Android arm64 verification passed. ADB reported no attached phone.

The final gallery check exercised still and wireframe playback, intensity changes, scrolling, settings, entering and leaving play, and local save isolation.

The publisher verified the public Linux, WebAssembly and Android files for build 120. [Release commit](https://github.com/cjtrowbridge/stmpck/commit/0bdd9a2334a2456de405e0c6508cb9a0abba6062)
