# Everyday cottage life

The resident's tour uses an opening from the current house model and its actual furniture positions. Homes retain legacy chair locations until the player moves the chair. New placement uses a floor point per furnishing. The stove and its kettle move together. Forest walks keep the house, ritual and furnishings available for immediate return.

Wind and fire use credited CC0 recordings. Snow uses a separately adjustable, locally generated granular texture. All three loops are bundled with a half-second overlap. The Ebitengine audio backend opens on demand when the player enables a source. The mixer starts muted each session, works offline and stays independent of the shared settings mockup.

The rule checks exercise all seven inspections, the seated cot stop, all four furnishings, invalid floor targets and returning from a walk. Firefox exercised chair dragging, keyboard nudging, cot placement, the walk and return, and resuming the saved layout. A Web Audio analyser measured each source separately and confirmed silence on mute and after exit.

The canonical capture regenerated 110 images for 22 games. Reviewed the three cottage posters and both sheets through their loop boundary. The cottage images total 185,591 bytes and use the existing 64 MiB gallery cache. Firefox gallery checks covered still and monochrome freeze, animation resumption, scrolling, settings, entry and return, and preview save isolation. At 500×914, default frame intervals measured 17.08 ms median and 17.14 ms p99, compared with 17.06 and 17.20 ms on version 94. Phone frame time, battery use and screen reader behavior were not measured.

The final Firefox build also passed pointer-anchored wheel zoom, tap-to-recenter and dragging the wind slider. The race-enabled Go suite passed, and the canonical build verified Linux amd64, WebAssembly and signed Android arm64 version 95.

Published version 95 in 0bebe62 and verified all three public artifact hashes. The Pixel 4a running version 94 offered the exact published APK before the canonical install. Resumed its saved pyramid with the same chair and resident appearance, walked outside, returned, and opened the mixer. Dragging the fire slider started Android media playback. Muted it afterward. Device playback was checked through Android's audio service, without a listening assessment on its speakers.
