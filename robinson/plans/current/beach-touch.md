# Walk anywhere on the beach and hold to gather

[Remove the touch pad and support drag walking and held gathering](../../ROADMAP.md#real-time-beach-landing) addresses a reported Android dead drag. On the real-time beach, start walking from anywhere in the playable area and stop on release. Hold over an object to perform the existing right-click action, then sweep to gather. Follow the [shared touch convention](../../../plans/current/long-press.md).

## Reproduction and diagnosis

Start a live landing with empty hands, clear the opening overlays, drag across open ground outside the lower-left pad and keep the finger down. Expected movement follows the drag. Reported result is no movement. In the same session compare dragging from the pad and holding over reachable wood.

At `1620996`, [game.go](../../../internal/app/game.go) assigns `shore-stick` only inside the pad. After eight logical pixels `shore-map` becomes `shore-pan`, which calls `panShore` only outside Beach mode. Release consumes that gesture. [expansion.go](../../../internal/app/expansion.go) supplies touch movement to `Camp.Walk` only from the stick or paired build input. Gathering and its reach outline read the physical right button. This explains the dead path by inspection. ADB listed no device on 2026-12-16. Reproduction on hardware is pending.

## Implementation sequence

1. Remove the pad drawing, rectangle, reserved corner, placement and picking exclusions in [render_shore_build.go](../../../internal/app/render_shore_build.go). Keep HUD buttons, resource controls, menus and overlays out of movement. Keep legacy camp panning and desktop controls.
2. On an ordinary beach drag, use the vector from touch-down to the current finger position each tick. A stationary finger displaced from its origin keeps walking. Returning inside the dead zone stops movement without triggering an action. Reuse [Walk](../../motion.go) for speed, diagonal normalization, collisions and facing. Keep camera tracking, fractional stops and save-on-stop. Clear transient input on cancellation, death, pause, travel or focus loss.
3. Route a recognized hold through the same tile checks, gather operation, outline and save as mouse input. Include the player's tile. The first successful pickup locks the kind until release. Act on tile entry, never every frame. Show reach before collection, especially since reclaiming structures is possible. Preserve inspect, Take all, gate double-tap and site selection.
4. Replace the pad test in `shorePaintTouches` and [zoom.go](../../../internal/app/zoom.go). Proposed priority with a blueprint equipped: a reachable build target starts painting, a drag elsewhere steers. Allow a second finger to steer anywhere during painting or paint during steering. Bind roles to IDs through lift in either order. Two unclaimed contacts pinch before a placement commits. With empty hands pinch cancels walking or gathering. Verify zoom remains reachable while equipped, with no accidental spend. Try this interaction on hardware before freezing it.

## Acceptance and remaining work

- Add deterministic press, move, hold, release and cancellation checks. Test the old pad footprint, center, all edges, reversals, diagonal speed, blocked paths and movement over objects without pickup. Verify release cannot inspect or leave movement latched.
- Compare right-click and hold on wood, mixed objects, an empty chest, occupied stores, unreachable tiles and full packs. Verify inventory counts, no double action, build painting in either finger order, pinch and interruption. Reopen offline and compare position and inventory.
- Run focused app, Robinson, save and preview tests. Review the [preview gate](../../../docs/previews.md), regenerate affected captures, inspect styles, loops and navigation and verify the canonical build. Record Android device, version and portrait/landscape results in the game journal. Update the live controls in the README only with implementation. Follow the repository development publication contract and verify remote bytes before closure.
