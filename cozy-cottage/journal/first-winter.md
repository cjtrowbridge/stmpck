# First winter playthrough

The first release adds the persistent ID `cozy-cottage` at the end of the catalog. The seven cottages use a shared cutaway floor plan. The first decorating interaction offers six chair positions and four facings. A resident brews cocoa, walks across the room and sips in the selected seat. The desktop window can keep running while unfocused. There is no elapsed-time simulation while closed.

## Verification

- Tested the Go suite with the race detector using the local Xvfb setup. The first-winter regression covers appearance, all seven interiors, travel, purchase, layout, autonomous ritual, save round trip and invalid chair data.
- Used Firefox on Linux to open the actual gallery card, dress the character with pointer controls, inspect each cottage, buy the underground home, move and rotate the chair, brew and stir cocoa, and reload the game. The saved house, appearance and chair arrangement survived reload.
- Regenerated the gallery with `python3 scripts/build.py --generate-previews`. Inspected the seven exterior silhouettes and cutaways, monochrome, default and vivid stills, and sampled both animation sheets through their loop boundary. The loop restarts the stove-to-chair demonstration. Five Cozy Cottage PNGs add 126,189 compressed bytes. Gallery decoding uses the existing 64 MiB cache.
- Canonical `python3 scripts/build.py --verify` passed for Linux amd64, browser WebAssembly and Android arm64 on this Linux host using the repository's local native library directory. The Android signer matched the established identity. Version code 91.
- Gallery smoke checks passed for still and wireframe freeze, intensity changes, scrolling, settings, entry, return and preview save isolation. Default gallery frame intervals over ten seconds in Firefox at 500×914 on base 36099eb and this opening were 17.08 and 17.08 ms median, 17.14 and 17.14 ms p99. Cold-decode latency, phone frame timing, accessibility and battery use remain unmeasured.
