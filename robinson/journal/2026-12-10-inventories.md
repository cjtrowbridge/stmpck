# Pack and container transfers

Build 106 adds hold-to-walk WASD input, an eight-by-eight pack and an eight-by-sixteen wreck. Both panes use eight columns. Short viewports page through the remaining rows with the same slot geometry for drawing and input. A built food store has 64 slots. Ordinary selection transfers one unit. Ctrl selects all units of a kind, including units in other stacks. Taking everything visits the item types in display order, filling partial stacks and then free slots.

The same quantities feed crafting, harvesting and the comparison screen. The save format keeps the original personal resource names. Old camps that carried more than 64 stacks retain their excess and can unload it. A saved empty wreck stays empty. A distant Ctrl-click is a movement order with its take-all intent stored in the camp.

Regression fixtures cover a pack with 63 timber stacks and one almost-full fruit stack, transferring an item across multiple stacks in either direction, a nearly full store, partial harvest, zero room, saved cargo and a replacement order that collects supplies on arrival. App tests select drawn rectangles in portrait and short landscape and page through the ship's storage.

Firefox exercised W, A, S and D, opened the wreck, moved one seed, Ctrl-clicked in both directions, and took all from both a blank container slot and the wreck on the map. A saved pack containing 6,300 timber and 49 fruit accepted exactly one fruit. After unloading the timber, the castaway took 119 fruit and 6,000 timber. Reload confirmed the remaining 520 timber aboard. The same flow crossed portrait and short landscape. [Inventory comparison in Firefox](container-inventory.png)

The native race-checked suite and final preview asset tests passed. An initial browser run exposed a zero-transfer discrepancy missed by the native tests. The corrected item access passed the model suite in Firefox WebAssembly and the real input checks above. The capture review covered the Robinson poster and the growing crop, trap placement and harvest in its default and vivid sheets. Its five images total 111,037 bytes. Gallery navigation and still/animated intensity checks passed. Canonical verification passed for Linux amd64, WebAssembly and signed Android arm64. ADB listed no connected handset.

The publisher downloaded and verified all three public artifacts for version 0.8.80-dev, Android build 106. [Release commit](https://github.com/cjtrowbridge/stmpck/commit/74826ea07ba05222e14861a0c0cd7e43cd890048)

A second Firefox playthrough used the main Return key, Tab and Ctrl+Return to move stock both ways, then exercised the bulk toggle and Take all using browser touch input. Holding D walked multiple tiles. A distant Ctrl-click brought the castaway back into reach without reopening the inventory. The numeric keypad Enter key did not activate a modal slot in this build.
