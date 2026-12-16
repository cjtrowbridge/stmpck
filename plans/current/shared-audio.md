# Shared audio output

[Build the shared audio output suite](../../ROADMAP.md#11-build-the-shared-audio-output-suite) gives related actions a familiar sound across games. The first question is which short recordings add something worth their size alongside procedural tones. Start with [public-domain candidates](../past/sound-sourcing.md) for two different workloads, repeated impacts and discrete puzzle events.

## Sequence and closure

1. Audition the shortlist from the [local library](../../sounds/README.md) against generated alternatives at matched levels. Start with one peg tick and one group clear. Check how they sound together with the existing optional radio and cottage ambience. Both already use Ebitengine's current audio context at 22,050 Hz. Avoid a competing context.
2. Before shipping audible effects, plan the vocabulary and working session controls. Default to silence, make mute immediate and keep music, effects and intensity independent. Coordinate voice limits, transitions and interruption handling before extending to more games.
3. Plan themes and intensity arrangements separately as they become active. Compare package size, memory, CPU and battery against the same silent workload. Close when all [suite requirements](../../ROADMAP.md#11-build-the-shared-audio-output-suite) pass, including phone and headphone trials. Research alone establishes no playback support.

## Build 129

Pachinko and Connect 3 now share a small effects player with a visible session toggle. Four [local clips](../../sounds/README.md#effects-in-build-129) and synthesized notes use the existing audio context. No other games or music controls changed. The wider suite, device listening, mixing and measurement requirements remain open.
