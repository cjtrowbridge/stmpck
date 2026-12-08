# Acorn and Diehard

The [Acorn and Diehard requirement](../../ROADMAP.md#bloom) extends the Bloom picker with two seven-cell starting positions. On its empty 24×24 board, one grows into a still life and the other disappears. Append them to the existing catalog to preserve the earlier choices, gallery loop and saved boards.

Check the generation where each seed settles, thumbnail selection and wrapped placement. Review regenerated previews, validate the build and publish. Close when the public development artifacts match the validated build.

On December 7 the full native Go suite passed. Acorn first became stable at generation 72 with ten cells; Diehard first emptied at generation 130. Catalog tests exercised all eleven choices by tap and direction, edge wrapping, overlay and save/load. A four-column layout gives landscape pickers at least 600 pixels wide more room for thumbnails.

Firefox entered Bloom, selected each new thumbnail, placed it, and matched the persisted board to its expected overlay. Checked the picker visually, still freeze, gallery navigation, and the wireframe, default and vivid posters and loop endpoints. Canonical regeneration verified 105 images totaling 3,084,290 bytes with identical PNG contents. The canonical verification built Linux amd64, WebAssembly and signed Android arm64 build 89. The gallery smoke checks also passed for intensity changes, scrolling, settings, entry/return and save isolation. Public Linux, WebAssembly and Android artifact hashes matched release commit 8ae1103. A Pixel 4a running build 28 displayed the update offer and staged the matching build 89 APK. Stamp placement was verified in Firefox.
