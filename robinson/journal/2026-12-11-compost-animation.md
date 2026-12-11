# Build 119 · Shore gathering and interaction

The editable bin illustration now has a hollow rim when empty, visible scraps and rising steam during processing, and a dark compost mound with a check mark when ready. The check bobs slowly until collection. Still and wireframe presentations retain the distinct shapes. Inspection also reports when the batch is working or ready.

Each bin uses its existing due time and the active simulation clock. No new save data or timer is needed. Model checks cover staggered batches, the maturity boundary, reload while ready, and resetting just the collected bin.

Shore compost beds cost compost once. The recurring action is Sow seeds. A full harvest gives ten fruit and awards a second seed on one of ten equally likely rolls. Partial harvesting waits until the last fruit to grant seeds. Tests cover both outcomes and splitting two seeds between the pack and bed. Legacy turn-based camp yields keep their prior rules.

The pickup overlay shows exact gains and resulting pack totals for each item type, including simultaneous fruit and seed pickups. Compost uses the bundled Twemoji pile of poo in the HUD, pack, resource guide and notices. In Firefox, a timber batch steamed, showed a moving ready check, held still at the lower intensity and reset after touch collection. The rendered pickup read 💩 +1 (3). Mouse harvesting returned ten food and seeds, and touch replanted the same bed without spending compost.

Wild plant placement previously searched outward from the player's tile, so a closed fence confined the search to the camp. Placement now starts at the surf and treats gates as perimeter even when open. Eligible dry ground is outside gathering reach of sheltered walkable tiles and gates. The model checks 128 wave times with each gate state and a completely blocked shore.

Out-of-range inspection uses a temporary toast. The pack, resource guide, build controls and nearby entity panels retain their existing interactions.

In Firefox a distant tap displayed “Move closer to interact,” the castaway walked and the clock advanced while the notice expired, and a nearby click opened the bin controls. The fenced-camp check finished a wave with a closed gate, repeated with an open gate, and found the sprout on exposed sand both times. Right-click collected the exposed fruit and seed.

The native race suite and preview asset tests passed. Reviewed the Robinson wireframe, default and vivid stills and animation samples (536,727 compressed bytes). Canonical verification built Linux amd64, WebAssembly and Android arm64. ADB listed no attached device for an on-phone check.

Final gallery input checks passed for still and wireframe playback, intensity, scrolling, settings, entry/return and local save isolation.

The publisher verified the public Linux, WebAssembly and Android files for build 119. [Release commit](https://github.com/cjtrowbridge/stmpck/commit/1f44150634088220d2f4a417f70cb489b887ee05)
