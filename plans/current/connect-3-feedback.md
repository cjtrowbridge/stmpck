# Connect 3 sound and integration

[Give Connect 3 audible and visual feedback](../../ROADMAP.md#connect-3) turns a cascade into a short musical phrase. Effects are required for this game to ship. Hearing them is optional. Depend on a working session effects control and mute from the [audio suite](shared-audio.md). Do not rely on the gear mockup.

| Event | Proposed sound | Silent equivalent |
|---|---|---|
| Select and swap | Dry click then a paired tick | Outline then exchanged positions |
| Invalid swap | Soft descending pair | Pieces return with a short boundary mark |
| Clear | One rounded pop per wave, with a pitched tail | Outline all matched shapes together |
| Cascade | Step through C, D, E, G, A and hold the last note for longer chains | Show the wave count and newly filled cells |
| Settle or reshuffle | Single low landing or a brief brushed chord | Stable board edge or redistribution symbol |

Compare [CC0 pops, glass and clicks](../past/sound-sourcing.md) with a synthesized envelope. Trigger once per logical event. A large cross must never sound like a burst of individual tiles. Keep pitch independent of palette, avoid volume escalation and cut pending tails on mute or interruption. Preserve readable stepped changes with reduced motion.

Append a stable catalog ID, validate saves and old catalog loading, and capture a real swap followed by a cascade. Follow the [preview gate](../../docs/previews.md) through generated assets and manifest, visual review across styles, navigation, tests, canonical validation and verified development publication. Gallery playback stays silent.

Close after implementation, phone speaker and headphone listening, rapid cascades, mute mid-chain, paused offline restore, palette switches and silent keyboard/touch play produce equivalent game outcomes. Record evidence in the journal.

## Build 129

Implemented an independent session toggle, one clip per wave, five pitches, single descending rejection tone, settle and shuffle cues. Preview captures show real swaps and cascades. Reviewed posters and both sheets through the loop boundary. Physical speaker and headphone trials remain open. See the [implementation and checks](../../journal/2026-12-16.md#pachinko-and-connect-3).
