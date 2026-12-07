# Display food and chemical stocks

The [Arcology roadmap](../../ROADMAP.md) requirement “Show food and chemical totals in the HUD” adds the pantry and chemical inventory to the existing daily balances. Put the test tube above population when chemicals are in demand, and keep the HUD compact before unlock. Check signed display, touch targets, icon and release.

The full Go suite passed. Regression checks cover food deficit and stock, chemical surplus and stock, and adjacent indicator placement before and after unlock.
Reviewed all three Arcology preview styles and both loop endpoints. Canonical capture validated 105 images.
Firefox displayed food as -27 (518) and chemicals as +25 (74) directly above population. Tapping the test tube opened Chemicals. The canonical pipeline verified Linux, WebAssembly and Android artifacts at 8786aa0, and the Pixel 4a on build 28 offered and downloaded the matching build 78 APK.
