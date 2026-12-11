# Build 114 · Stone ore, inventory and shore controls

Collecting a reachable boulder yields one stone ore and clears that tile for walking, crab routes and construction. Ore stacks to 100 in the pack or in storage. A full pack leaves the boulder intact. Existing camp saves preserve their rocks and start with zero ore.

The combined backpack-and-hammer control opens a paused window with the recipes and pack alongside each other in landscape and stacked in portrait. Smaller windows page the inventory rows and recipe sections. E starts with pack keyboard focus and B focuses recipes. Both panes accept pointer input immediately. The earlier turn-based camp retains its original controls.

Auto-pause starts checked on new and existing camps. The checkbox above the status message and the P shortcut save the choice in that camp. With Auto-pause off, an open, unfocused game advances its ordinary simulation without reading movement or painting input. When the host stops delivering frames, the same live session accounts for the elapsed unfocused time in bounded batches. Closing the app ends that session. Inventory, crafting, entity guides, manual pause and other modal screens still pause the camp.

Q puts away an equipped structure, including during a held stroke. With empty hands, it selects a matching carried item under the pointer on the map or in the pack and recipe window. A sampled structure can be distant. Ordinary reach, placement and inventory costs still apply when building. Open and closed gates match the same item. Crop beds and timber trees remain identifiable through growth and harvest.

Firefox checks collected the hundredth ore, crafted and equipped fences from the shared window in portrait and landscape, placed a fence on the cleared tile and used touch in compact portrait. Switching tabs for three seconds paused the camp by default and advanced it with the checkbox off. An open inventory stayed paused with the checkbox off. Q sampled a distant fence, canceled a held stroke, equipped a stocked recipe without spending timber, and could no longer pick a fence when the stack ran out.

The native race suite and preview integrity checks passed. Generated gallery images matched build 113 byte for byte (474,766 bytes for Robinson, 3,599,244 across the gallery). Reviewed the stills and crossing loop and verified gallery intensity, navigation and game entry in Firefox. Canonical builds passed for Linux amd64, WebAssembly and signed Android arm64. ADB listed no attached handset.

The publisher verified the public Linux, WebAssembly and Android files for build 114. [Release commit](https://github.com/cjtrowbridge/stmpck/commit/17989f3d707ddd5733c07dc96926c8b5da90c1a9)
