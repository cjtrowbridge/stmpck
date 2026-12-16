# Touch equivalents for secondary actions

[Hold for right-click actions](../../ROADMAP.md#7-define-the-smallest-shared-experience) makes an existing secondary action reachable with a finger. A hold should feel like pressing the right button, including keeping it down while moving. A slow drag elsewhere must still perform its normal action.

## Scope and proposed behavior

At revision `1620996`, the only direct right-button reads in tracked Go sources are Robinson's gather handling in [game.go](../../internal/app/game.go) and range feedback in [render_shore_build.go](../../internal/app/render_shore_build.go). Start there. Use this convention wherever a secondary action exists, including future games. Do not synthesize mouse events globally, delay unrelated taps or install empty context menus.

- On an eligible surface track one touch ID, start point, maximum excursion and elapsed active time. Try 500 ms and the existing eight logical pixel shore drag threshold. Check jitter and slow movement on Android before settling those values. Prefer the platform hold delay if readily available.
- Give controls and existing dedicated gestures first claim. Crossing the movement threshold before recognition, including on the threshold frame, gives the drag priority for the rest of that contact. A short release follows the existing tap path. An eligible stationary hold fires once while down, clears pending taps and shows the same non-audio feedback as right-click.
- Feed subsequent positions to the same held action until release. Never follow a hold with a primary tap, even on a failed action. Stop on extra contact, lost ID, interruption, navigation or modal change. Do not replay a held action on resume. Keep a visible alternative for essential actions.

## Acceptance

Use timed input traces at either side of both boundaries, drift out and back, held sweep, second pointer, interruption and mouse parity. Verify [Robinson on Android](../../robinson/plans/current/beach-touch.md), then check gallery scrolling, Bloom painting, Caliban steering, Territory orders, Arcology panning and Cottage placement still work after a stationary start. Close after these checks and the game update gate in the Robinson plan. No new input behavior has shipped.
