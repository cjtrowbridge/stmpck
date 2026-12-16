# Sound effects library

351 individual Ogg effects across five [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/) collections, imported December 16, 2026. This is an offline audition library for development. The game does not embed this directory. Keep the [event shortlist](../plans/past/sound-sourcing.md) separate from the decision to ship a particular clip.

| Collection | Files | Source and character | Try first |
|---|---:|---|---|
| [Impact Sounds](impact-sounds/) | 130 | Kenney's [material impacts and footsteps](https://kenney.nl/assets/impact-sounds). Compare different surfaces for the same contact. | [Light metal](impact-sounds/impactMetal_light_000.ogg) or [glass](impact-sounds/impactGlass_light_000.ogg) for Pachinko pegs |
| [Casino Audio](casino-audio/) | 54 | Kenney Vleugels' [cards, dice and chips](https://kenney.nl/assets/casino-audio), v1.1. Short physical sounds for pieces sliding and settling. | [Chip collision](casino-audio/chips-collide-1.ogg) for a catch tray |
| [Interface Sounds](interface-sounds/) | 100 | Kenney's [clicks and interface cues](https://kenney.nl/assets/interface-sounds), v1.0. Compare dry clicks with pitched confirmations. | [Click](interface-sounds/click_001.ogg) and [drop](interface-sounds/drop_001.ogg) for Connect 3 |
| [Digital Audio](digital-audio/) | 62 | Kenney's [electronic effects](https://kenney.nl/assets/digital-audio). Short rising and descending notes for arcade and machine events. | [Two tones](digital-audio/twoTone1.ogg) for research completion |
| [Pop effect sounds](pop-effect-sounds/) | 5 | [trezegames on OpenGameArt](https://opengameart.org/content/pop-effect-sounds), May 4, 2022. A small family of bubble bursts. | [Pop 1](pop-effect-sounds/p_1.ogg) and [Pop 3](pop-effect-sounds/p_3.ogg) for a group clear |

## Where the bytes came from

Kenney's main download host returned HTTP 403. The source links above identify the artists and license. These are the acquisition paths for the unchanged audio files.

- Casino and Interface match the Audio folders in Kenney's OpenGameArt uploads [Casino ZIP](https://opengameart.org/sites/default/files/kenney_casino-audio.zip) and [Interface ZIP](https://opengameart.org/sites/default/files/kenney_interfaceSounds.zip) byte for byte. See the included [Casino license](casino-audio/License.txt) and [Interface license](interface-sounds/License.txt), with whitespace normalized.
- Impact and Digital came from [Open Game SFX Index, revision 34bbe8b](https://github.com/Mcamento8/open-game-sfx-index/tree/34bbe8b525b5ceff3804915ea745532af11f6055/audio) under the matching directory names. The mirror [records the Kenney downloads](https://github.com/Mcamento8/open-game-sfx-index/blob/34bbe8b525b5ceff3804915ea745532af11f6055/SOURCES.md). All 346 Kenney files match its pinned index hashes. The [Impact](https://github.com/iamameme/kenney-data/blob/main/kit_contents/impact-sounds.plan-cache.json) and [Digital](https://github.com/iamameme/kenney-data/blob/main/kit_contents/digital-audio.plan-cache.json) inventories independently match the filenames. Original ZIP comparison remains unavailable for these two.
- The five pop files came directly from the artist's listing above, from [p_1.ogg](https://opengameart.org/sites/default/files/p_1.ogg) through [p_5.ogg](https://opengameart.org/sites/default/files/p_5.ogg).

Kenney lists 50 Casino and 60 Digital sounds. The actual effect folders contain 54 and 62 respectively. Preserve all effects and omit promotional previews, shortcuts and unrelated packs. No audio was converted or trimmed.

## Verify and use

Run `sha256sum -c SHA256SUMS` inside this directory to check the [audio manifest](SHA256SUMS). For each effect selected for the app, record its source path and any edits, then bundle only the chosen sounds. Start listening at low volume. Verify that rapid events stay comfortable and all meaningful feedback works in silence.

## Effects in build 129

The app embeds only four mono PCM derivatives in [internal/app/cues](../internal/app/cues/). Each keeps its source basename and uses the same conversion, `ffmpeg -i source.ogg -ar 22050 -ac 1 -f s16le basename.pcm`. The [source manifest](SHA256SUMS) identifies the originals. The [player](../internal/app/cues.go) applies gain, duplicates mono into stereo and adds short synthesized notes for selected events.

| Source | Use |
|---|---|
| [Kenney light metal](impact-sounds/impactMetal_light_000.ogg) | Peg contact, rate limited |
| [Kenney chip placement](casino-audio/chip-lay-1.ogg) | Cup arrival and settling |
| [Kenney click](interface-sounds/click_001.ogg) | Selection, swap, return and shuffle |
| [trezegames pop](pop-effect-sounds/p_1.ogg) | One pop per matched wave |
