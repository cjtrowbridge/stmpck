# Additional Bloom stamps

The [Bloom requirement for additional insertable patterns](../../ROADMAP.md#bloom) adds Lightweight spaceship, Pentadecathlon and R-pentomino so players can explore straight-line travel, a longer oscillator and sustained growth using the existing placement controls.

Append the three seeds, fit all choices in the popup and retain the six-pattern gallery loop, save format, overlay and edge wrapping. Check the new seeds on the real board and exercise touch and directional selection. Review regenerated gallery assets, run the canonical verification and publish the verified build. Close when the selection, simulation and release evidence are recorded.

## Verification

On December 7, 2026 the rule tests confirmed two cells of horizontal spaceship travel in four steps, a 15-step Pentadecathlon period, and the R-pentomino's 27-cell period-two ending on Bloom's 24×24 torus. Catalog-wide checks cover wrapped overlay and save/load. Native picker checks reached every choice by direction and tap at 320×640, 480×800 and 640×360. Firefox entered Bloom from the gallery and placed each new seed, checking the resulting saved board against the expected live cells.

Canonical capture regenerated 105 images for 21 games (3,093,907 compressed bytes). The PNGs were byte-identical. Reviewed the Bloom posters, default/vivid sheet samples, loop endpoints and nine-thumbnail picker. Firefox checked still freeze and gallery navigation. Play, preview, menu, storage and presentation tests passed. The canonical verification built Linux amd64, WebAssembly and signed Android arm64 version 68. The full native Go suite passed. The canonical publisher verified public Linux, WebAssembly and Android bytes at commit 3771280. The Pixel 4a running build 28 offered the update and staged an APK matching build 68. Placement was exercised in Firefox.

Firefox gallery smoke checks also passed for still/wireframe freeze, animation resume, maximum intensity, scrolling, settings, game entry/return and save isolation. At a 500×914 viewport the median frame interval was 17.08 ms at both default and maximum intensity, with no sampled interval above 50 ms.
