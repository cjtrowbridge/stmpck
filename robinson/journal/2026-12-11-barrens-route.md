# The first inland trail

The [chart](../examples/seed-1-chart.webp) shows the landing, the center of the broad basalt flow and the Pirate Base. The seeded formation still produces game trails and creek beds. One navigable path connects the beach to the dry basalt nearest the broad flow’s area centroid. The Pirate Base has a leader and hat but no travel route. Existing Barrens saves keep stop 10. A castaway at a retired chart stop returns to the beach without changing the camp or seed.

The Go race suite passed. The direct trail test checks both directions, dry ground and the central destination across eight seeds. In Firefox on seeds 1 and 2, clicking the Pirate Base label kept the player on the beach, clicking the Barrens name moved them there, and arrow and Enter returned them to shore. Reviewed portrait, wide and short landscape layouts. No Android device was connected.

The build driver regenerated 22 games and 110 images. Only manifest metadata changed. Reviewed Robinson’s wireframe, still and animated landing previews across styles and loop endpoints. Preview tests passed and the driver verified Linux, WebAssembly and Android.
Gallery checks passed for intensity, still and animated playback, scrolling, settings, game entry and return, and save isolation.

[Build 126](https://github.com/cjtrowbridge/stmpck/commit/d32bd5fada079957c7cee63633e1f95b2ca1c50d) introduced the route. The follow-up moves every label into open water. Wide views use horizontal leaders to the sides. Portrait views put two names above the island and the pirate name below it. A layout regression check covers both flow orientations across nine viewport sizes, including 320 × 480. It checks that each nameplate clears the terrain, other names and controls.

For build 127, repeated the browser travel checks on both seeds and reviewed the leader lines in portrait, wide and short windows. The race suite, regenerated preview review and asset tests, gallery intensity and navigation checks, and Linux, WebAssembly and Android verification passed. The preview PNGs remained identical.

The publisher verified the public Linux, WebAssembly and Android files for build 127. [Release commit](https://github.com/cjtrowbridge/stmpck/commit/8d8bd27ee7cdd108fb96cb1f868944c24b811387)

Build 128 replaces the fixed offshore positions with the local edge of the shallow water. The map checks the full span of each label and places it beyond the outermost shoal. Short landscape screens use side labels to preserve map height. Positions are reused until the seed or viewport changes. A 128-seed sweep at 12 viewport sizes checked clearance, proximity and separation. A separate pixel test sampled the map beneath each name and five pixels beyond its outline on seeds 1 and 2 at four sizes. All sampled pixels inside the map were ocean.

Firefox checks on both flow orientations passed for pointer travel, the unconnected Pirate Base and keyboard return. Reviewed portrait, short and wide screenshots and the regenerated preview frames across all styles. Gallery navigation and intensity, race and asset tests, and the Linux, WebAssembly and Android builds passed. No connected phone was available for Android input checks.

The publisher verified the public Linux, WebAssembly and Android files for build 128. [Release commit](https://github.com/cjtrowbridge/stmpck/commit/120e4dc3e43a1381e57d2e2a00b18363b6ef685a)
