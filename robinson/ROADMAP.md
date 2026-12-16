# Robinson roadmap

The [Robinson deliverable](../ROADMAP.md#robinson) is a real-time strategy game about a castaway building an island settlement. Tower defense begins at shore camp. Crabs cross from the ocean at the top of the screen to the forest at the bottom, feeding along the way and attacking people. Agriculture supplies the defenses, and later pirate raids expand them. The through-line is that solving one problem creates a resource or a decision somewhere else. The earlier turn-based shore camp was tested on Pixel 4a. The real-time landing starts a new settlement from bare sand. The homestead and pirate stages are proposals.

## Surviving domestic animals

Some of the family’s domestic animals survived the shipwreck and fled inland. The opening chicken call and tracks on the beach establish their survival. Later forest levels should let the family find and raise these animals. Species beyond the chicken and the details of husbandry remain open.

## Progression

| Stage | What the player learns or builds | Decision worth repeating |
| --- | --- | --- |
| 1. [Shore camp](plans/past/shore-camp.md) | Salvage seed, grow food, fence a plot, read crab behavior, capture crabs and deal with rats drawn by raw compost. | Eat a catch for healing or compost it for fruit or timber. A planting trial using fruit and compost unlocks timber cultivation. Stockpile 100 food and enter the central forest path to finish the shore. |
| 2. Homestead production | Unlock a kiln after completing a raw batch. Spend fuel and an extra processing step to turn meat into biochar before composting. Expand the nursery, storage and hauling as throughput grows. Use grown timber for crafting or kiln fuel. | Raw compost is quick and attracts rats. The proposed char batch feeds two beds at the raw batch’s strength and emits no meat scent. Fuel and carrying capacity can make the raw route preferable. |
| 3. Pirate encounters and settlement defense | A player-chosen expedition opens the first raid. Later expeditions bring more capable crews, new defensive weapons, lookout signals and defenses the player can operate or supply. | An early raider takes exposed cargo. Later, a pair can split between crops and stores. Choosing what to protect matters more than scaling enemy health. |

The player can keep tending a camp between milestones. Escalation follows events in play. For resource processing, a captured crab can be eaten or used as compost feedstock. Defeated pirates can supply compost feedstock, including the later char route. Only edible inputs appear in the cooking action. These are abstract game recipes. All quantities, unlocks and pacing here are proposed tuning.

## What would justify each expansion?

**Shore camp — first draft.** Finish one complete local session from wreck salvage to a fence built with homegrown timber. The playtest question is whether someone can spot a crab’s change in tactics and make a deliberate choice between healing and cultivation. A working camp that can be saved and revisited is the stopping point for this draft.

**Homestead — production before automation.** After the camp loop has been tested, try a second growing bed and a kiln. Both compete for the same harvest. A player with damaged fences might spend timber on repairs and compost a catch raw. A player growing multiple beds might burn timber to get more fertilizer from that same catch. Once repeated carries between bed, kiln and store become a recognizable job, try a cart that can perform one player-chosen route. A useful milestone would be supplying two beds through a full growing cycle while retaining enough wood to mend their fence. Playtest whether the player can see why a route is idle or a kiln is waiting for fuel.

**Harbor — salvage before raids.** A proposed first harbor job is bringing home cargo too heavy to carry from the wreck. That gives hauling and warehousing a purpose before the first pirate raid. An expedition that can draw pirates should show the consequence before departure. Start with one visible sail, one landing party and one cargo objective. A successful defense might mean holding the crew long enough to move the cargo. Losing a shipment should still leave a route back to planting and building.

**Settlement defense — escalation through new behavior.** Try a second landing or a decoy only after a single raid is readable. Lookouts give notice, nets buy turns, and an optional staffed tower or mounted weapon could use supplies delivered by the same carts that serve the farm. Test whether the player can anticipate which store is threatened, choose a response, and recover from a loss. Raid timing, weapon choices, and the number of later levels remain open. The homestead and harbor stages describe future play and do not prescribe separate maps.

## Trap and snare progression

Proposed equipment uses three reusable game effects. Targets interact according to their movement or size, so an upgrade can change whom a device serves. Each device shows target silhouettes and its effect before placement.

| Unlock | Device | Crab | Rat | Pirate |
| --- | --- | --- | --- | --- |
| Shore salvage | Single-use snare | Capture and recover one timber | Pass | Ignores |
| Finish a raw batch | Rat snare, a proposed specialization | Shell shrugs it off | Capture without consuming food bait | Steps over |
| Start harbor defense | Cargo net, a parallel branch from shore salvage | Hold | Slips through | Hold |
| Establish a lookout | Signal tile, a branch from the cargo net | Announces crossing | Too light | Announces crossing |

Capture yields a collectible catch for crabs. A rat catch clears that forager. Hold delays a target for a few actions and gives the player time to recover goods. A signal identifies a crossing even in silent, still play. The shore snare breaks on a catch. Collecting the crab recovers its timber. The remaining branches are candidates for later stages.

## Remaining work and acceptance

First, test whether a player can predict the next theft and explain the tradeoff after one catch. The shore plan owns its rule, integration and preview checks. Revisit processing costs and raid progression with a playable camp before activating later requirement plans. The full deliverable closes when all three roadmap requirements are playable, their rule and save checks pass, and applicable [game completion](../ROADMAP.md#10-define-when-a-game-is-complete) and [preview checks](../docs/previews.md) have recorded evidence. The [draft test journal](journal/2026-12-03.md) records the implementation and device evidence.

The [shore layout and wave HUD](plans/past/shore-layout.md) refines the opening level.

[Centered camp and direct play](plans/past/direct-play.md) refines navigation, crafting and map framing.

## Catalog interaction and presentation refinements


- [x] Robinson refinements. [robinson/plans/past/catalog-robinson.md](plans/past/catalog-robinson.md)

## Real-time beach landing

- [ ] Remove the touch pad and support drag walking and held gathering anywhere in the playable beach area. [robinson/plans/current/beach-touch.md](plans/current/beach-touch.md)

- [x] Start a new real-time settlement beside the wreck on an empty beach, with a wider default view and adjustable zoom. [robinson/plans/past/beach-landing.md](plans/past/beach-landing.md)

- [x] Add WASD movement and capacity-limited inventory transfers between the castaway and containers. [robinson/plans/past/inventories.md](plans/past/inventories.md)

- [x] Local actions and pause. [robinson/plans/past/shore-controls.md](plans/past/shore-controls.md)

- [x] Tides and driftwood. [robinson/plans/past/tidal-wrack.md](plans/past/tidal-wrack.md)

- [x] Directional shore actors. [robinson/plans/past/shore-actors.md](plans/past/shore-actors.md)

- [x] Inspect, collect and build within the marked shore area. [robinson/plans/past/shore-building.md](plans/past/shore-building.md)

- [x] Quiet the shore reach guide. [robinson/plans/past/reach-guide.md](plans/past/reach-guide.md)

- [x] Show compact resource totals on the shore. [robinson/plans/past/resource-hud.md](plans/past/resource-hud.md)

- [x] Use the full shore viewport and choose a camp on return. [robinson/plans/past/shore-viewport.md](plans/past/shore-viewport.md)

- [x] Gather unlimited timber at the forest edge. [robinson/plans/past/forest-timber.md](plans/past/forest-timber.md)

- [x] Explain what each shore recipe does. [robinson/plans/past/recipe-descriptions.md](plans/past/recipe-descriptions.md)

- [x] Scatter forest driftwood and break the wreck at the first high tide. [robinson/plans/past/wreck-breakup.md](plans/past/wreck-breakup.md)

- [x] Craft placeable items in the personal pack. [robinson/plans/past/craft-pack.md](plans/past/craft-pack.md)
- [x] Paint carried structures across reachable sites. [robinson/plans/past/paint-buildings.md](plans/past/paint-buildings.md)
- [x] Open the personal pack. [robinson/plans/past/pack.md](plans/past/pack.md)
- [x] Drag the shore camera. [robinson/plans/past/pan.md](plans/past/pan.md)
- [x] Move shore characters between tile centers. [robinson/plans/past/free-motion.md](plans/past/free-motion.md)
- [x] Toggle nearby gates with a double tap. [robinson/plans/past/gate-toggle.md](plans/past/gate-toggle.md)
- [x] Respawn and recover dropped inventory. [robinson/plans/past/respawn.md](plans/past/respawn.md)
- [x] Build and reclaim wooden storage chests. [robinson/plans/past/chests.md](plans/past/chests.md)
- [x] Explain each carried resource. [robinson/plans/past/resource-guide.md](plans/past/resource-guide.md)
- [x] Allow repeated construction of every blueprint. [robinson/plans/past/camp-buildings.md](plans/past/camp-buildings.md)
- [x] Gather matching objects across a held right-click. [robinson/plans/past/gather-sweep.md](plans/past/gather-sweep.md)
- [x] Show crabs emerging from surf and entering the forest. [robinson/plans/past/crab-crossing.md](plans/past/crab-crossing.md)
- [x] Introduce planting with a shore-wide crab raid and recoverable seeds. [robinson/plans/past/crab-waves.md](plans/past/crab-waves.md)
- [x] Show five hearts and half-heart crab contact damage. [robinson/plans/past/shore-injury.md](plans/past/shore-injury.md)
- [x] Warn when a hostile route intersects the castaway. [robinson/plans/past/shore-warning.md](plans/past/shore-warning.md)
- [x] Scatter impassable rock shelters on the beach. [robinson/plans/past/shore-rocks.md](plans/past/shore-rocks.md)
- [x] Gather beach boulders as stone ore. [robinson/plans/past/stone-ore.md](plans/past/stone-ore.md)
- [x] Keep inventory and recipes together behind one control. [robinson/plans/past/shared-pack-layout.md](plans/past/shared-pack-layout.md)
- [x] Choose whether switching windows pauses the shore. [robinson/plans/past/shore-auto-pause.md](plans/past/shore-auto-pause.md)
- [x] Equip the hovered structure or clear the build tool with Q. [robinson/plans/past/pick-building.md](plans/past/pick-building.md)
- [x] Mine mixed deposits from beach boulders. [robinson/plans/past/beach-ore.md](plans/past/beach-ore.md)
- [x] Build garden beds and double-tap to sow fruit. [robinson/plans/past/garden-beds.md](plans/past/garden-beds.md)
- [x] Catch passing robber crabs with single-use snares. [robinson/plans/past/passive-crab-traps.md](plans/past/passive-crab-traps.md)
- [x] Apply compost to ground and reuse wooden compost bins. [robinson/plans/past/compost-ground.md](plans/past/compost-ground.md)
- [x] Store 100 food and journey into the forest. [robinson/plans/past/forest-journey.md](plans/past/forest-journey.md)
- [x] Robber crabs carry off food. [robinson/plans/past/robber-crabs.md](plans/past/robber-crabs.md)
- [x] Harvest ten food and one seed. [robinson/plans/past/garden-harvest.md](plans/past/garden-harvest.md)
- [x] Forage wild food between crab waves. [robinson/plans/past/wild-food.md](plans/past/wild-food.md)
- [x] Build and defend a dedicated food store. [robinson/plans/past/dedicated-store.md](plans/past/dedicated-store.md)
- [x] Queue and time shore crafting. [robinson/plans/past/craft-queue.md](plans/past/craft-queue.md)
- [x] Eat snared crabs during crossings. [robinson/plans/past/snare-feeding.md](plans/past/snare-feeding.md)
- [x] Restrict food stores and eat from inventory. [robinson/plans/past/food-inventory.md](plans/past/food-inventory.md)
- [x] Introduce the shipwreck and surviving animals. [robinson/plans/past/opening-story.md](plans/past/opening-story.md)
- [x] Show the compost batch state on the bin. [robinson/plans/past/compost-animation.md](plans/past/compost-animation.md)

- [x] Sow reusable compost beds and yield a second seed on 10% of completed harvests. [robinson/plans/past/compost-beds.md](plans/past/compost-beds.md)

- [x] Show each shore pickup with its icon, quantity gained and pack total. [robinson/plans/past/pickup-feedback.md](plans/past/pickup-feedback.md)

- [x] Sprout wild food on exposed beach outside fenced camps. [robinson/plans/past/exposed-wild-food.md](plans/past/exposed-wild-food.md)

- [x] Report out-of-reach shore interactions with a brief toast during play. [robinson/plans/past/reach-toast.md](plans/past/reach-toast.md)

- [x] Keep the castaway centered while painting construction. [robinson/plans/past/centered-camera.md](plans/past/centered-camera.md)

- [x] Surround the shore with forested cliffs. [robinson/plans/past/shore-cliffs.md](plans/past/shore-cliffs.md)

- [x] Show all food in shore food stores. [robinson/plans/past/food-counter.md](plans/past/food-counter.md)

- [x] Shape finite forested headlands around the landing. [robinson/plans/past/fjord.md](plans/past/fjord.md)

- [x] Collect resources under the castaway. [robinson/plans/past/underfoot.md](plans/past/underfoot.md)

- [x] Explore the island on connected routes. [robinson/plans/past/island-chart.md](plans/past/island-chart.md)

- [x] Let robber crabs eat wild fruit. [robinson/plans/past/wild-crabs.md](plans/past/wild-crabs.md)

- [x] Simulate the caldera and its island routes. [robinson/plans/past/caldera.md](plans/past/caldera.md)

- [x] Introduce the island through its formation. [robinson/plans/past/formation-film.md](plans/past/formation-film.md)

- [x] Choose and share an island seed. [robinson/plans/past/island-seed.md](plans/past/island-seed.md)

- [x] Mark island paths and pirate territory. [robinson/plans/past/island-stops.md](plans/past/island-stops.md)

- [x] Balance inventory and crafting and illustrate all ores. [robinson/plans/past/inventory-icons.md](plans/past/inventory-icons.md)

- [x] Browse crafting recipes in inventory-sized slots. [robinson/plans/past/recipe-grid.md](plans/past/recipe-grid.md)

- [x] Frame the landing with lava cliffs. [robinson/plans/past/lava-cove.md](plans/past/lava-cove.md)
- [x] Travel directly to the Lava Barrens. [robinson/plans/past/barrens-route.md](plans/past/barrens-route.md)
