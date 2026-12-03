# Level 1 in the salvage yard

The [Salvage Corps deliverable](../../../ROADMAP.md#salvage-corps) includes the requirement **Level 1 — choose a wreck and restore its water recycler**. The opening has to make both exploration and settling down worthwhile. The player can pass up a wreck, return to it later, build a small line, and bring home a part that makes the ship a better place to live. Restoring the recycler completes the level. The yard stays open.

## Exploring and inspecting

Start on foot in an infinite yard generated as the player explores in any direction. Generate each region from the saved world seed and its location so approaching from another direction reveals the same terrain and wrecks. Save the player’s changes. An emptied pile, a repaired pump and a hose running to the pond should all be where the player left them after traveling away or resuming offline.

Guarantee a light shuttle, a stealth reconnaissance ship, galley scrap and a reachable donor cassette near the start. Vary their arrangement with the seed. A polluted pond and recognizable sightlines give the first outing landmarks. The player can keep walking and discovering ships before choosing a home.

Touch or press anywhere in the yard. That first screen position stays fixed as the origin for this gesture, even as the view scrolls. Walk continuously in the direction from the origin to the current finger or pointer position. Holding still off-center keeps walking. Moving around the origin steers immediately. Returning to the origin stops movement, and releasing ends the gesture. The next press establishes a fresh origin. On a keyboard, hold the arrow keys to walk and release them to stop. Click or tap an object to interact. A drag that begins on a hull moves the player and consumes the release, so walking past a ship never opens its sheet by accident. Provide equivalent keyboard and controller movement, selection and interaction.

Clicking any ship opens a full-screen stats modal. Show its class and the same labeled progress bars in the same order and on the same scale for every hull. The proposed descriptors are cargo capacity, workshop space, mobility, armament, concealment and restoration workload. A longer workload bar means more work to reach flightworthiness. The other five bars describe the restored hull’s capabilities. Give each bar a readable value so comparison also works without color or vision.

Below the bars, list the current condition of each system. Mark every broken system or broken component of a partially working system with the broken-link emoji 🔗‍💥 rendered in SVG and the accessible label “broken.” For example, a stealth ship with high concealment capacity might show:

| System | Condition on inspection |
| --- | --- |
| Cargo hatch | Operational |
| Cloaking array | Partial coverage. Stern emitter operational. 🔗‍💥 Dorsal emitters broken. |
| Water recycler | 🔗‍💥 Broken. Pump seized. |
| Flight drive | 🔗‍💥 Broken. Fault unknown. |

Keep **Enter ship** fixed at the bottom and a close control at the top. Closing returns to the yard. Entering opens the interior for inspection and diagnosis. Moving the workbench aboard is the separate act that claims the wreck. A player can board several ships before deciding.

## One recovery trip

1. **Try the flush aboard both wrecks.** The light shuttle’s pump lifts water into the inspection glass, but it drains back through a split membrane. The stealth ship has the same cassette fault and a seized pump. Its surviving stern emitter flickers as a dog passes the ramp. Each interior shows what choosing this ship would mean on the first trip.
2. **Make the first sorting line.** Hand-sort galley trays, drawer slides, motors and bent housings. Turn the slides into a gravity feeder over the bench. Watch housings roll into a bin while motors drop within reach for rewinding. The shuttle’s first recovered motor can go into a tug. The stealth pilot also needs one for the pump.
3. **Recover the cassette.** Across the pond, identify the passenger utility wreck by the service mark shared with the empty cassette slot. The part needs a tug and a padded cradle. A torn-eared dog ranges across the direct route. The shuttle pilot can equip a defensive weapon or winch the tug over a collapsed ramp. The stealth pilot can borrow the stern emitter, leaving the home berth exposed. A loose tray rattles on the crossing. Show the dog turning and investigating the spot so the player can stop, coast past and complete the trip even with sound off. Keep the first route short enough to look back toward the home hatch.
4. **Repeat the flush.** Fit the cassette and run the same test. This time clear water stays in the glass. Route the spare hose to a parts washer to free a seized bearing, or to the pond to uncover submerged bolts. The player can move it later. Repair is the milestone, and either use gives an immediate reason to stay.
5. **Revisit the inlet or stair.** Continued filtration can bring up a green shoot between the bolts. Leaving food near the buckled stair and giving the dog space can earn enough trust for it to stay while the tug unloads. These are optional discoveries after the repair. The [game roadmap](../../ROADMAP.md) describes how pond ecology and individual trust could develop over a longer stay.

## Graphics and integration

All Salvage Corps graphics must be SVG. This includes procedural terrain and scrap, hull exteriors and interiors, vehicles, people and dogs, plants and water, effects, progress bars and interface icons. Use an SVG depiction of the broken-link emoji so a device’s emoji font cannot change the cue. Keep faults, dog attention and cloak coverage legible in monochrome, still and silent play.

The game uses a bundled SVG atlas for its graphics. The gallery delivers canonical PNG captures of the SVG renderer in wireframe, default and vivid styles. The [preview contract](../../../docs/previews.md) governs offline playback, freshness and visual review.

## Acceptance checks

First test the walk between ships. Can a player pass up the first wreck, encounter a different hull, compare the bars and faults, board it, and find the first one again? Check tap versus drag on the same hull, close versus enter, and entry versus claiming. Hold a finger to the right of its starting point and verify sustained rightward travel as the yard scrolls. Move it directly above that same point and verify upward travel. Lift, touch elsewhere, and check that steering uses the new origin. Check held and released arrow keys and repeat the route with a controller. Revisit across a region boundary and after offline resume.

Then play the short repair loop from each starting hull. Check that the seed supplies a reachable donor, the shuttle and stealth choices change the trip, evasion works without sound, the repaired system reads as operational on its sheet, and either hose destination survives leaving and returning. Completing the level must leave the yard explorable. Record rule, save, input, visual and applicable device and preview evidence before closing this plan. The draft uses six bars on a five-point scale and a 12-pixel drag threshold. See the [level-one journal](../../journal/2026-12-03.md) for verification.

## Implementation and closure

The playable draft passed the rule, save, interaction, gallery and local build checks recorded in the [level-one journal](../../journal/2026-12-03.md). The gallery uses the captured SVG renderer. The first version resolves dog encounters through equipment choices at the wreck, and players explicitly tend the inlet and offer food. Flight, additional hulls and autonomous animal behavior belong to later design work. Physical phone, controller-hardware and screen-reader verification remain part of the collection’s [game completion work](../../../ROADMAP.md#10-define-when-a-game-is-complete).
