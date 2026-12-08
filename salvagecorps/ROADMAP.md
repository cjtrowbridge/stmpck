# Salvage Corps roadmap

This is the deliverable plan for [Salvage Corps on the STMPCK roadmap](../ROADMAP.md#salvage-corps). The player chooses a grounded ship and rebuilds its systems using a sorting workshop and expeditions into the yard. Repairs should give the player something they can do immediately, from washing a seized bearing to filtering a pond. Hull choice sets the scale of restoration. Life paths give those same tools purposes beyond launch. Level 1 has a playable implementation. Eight classes have playable interiors. Flight and the long-term life paths remain design work.

## Level 1

- [x] **Level 1 — choose a wreck and restore its water recycler.** Explore the infinite, procedurally generated yard, compare and board ships, and recover a water filter (membrane cassette) for the chosen home. Plan: [salvagecorps/plans/past/level-one.md](plans/past/level-one.md).

- [x] **Rare hulls and yard dogs.** Discover distinct spacecraft and evade or feed roaming dogs. Plan: [salvagecorps/plans/past/yard-encounters.md](plans/past/yard-encounters.md).
- [x] **Impact ponds and yard names.** Anchor ponds to wrecks and give yard entities persistent procedural names. Plan: [salvagecorps/plans/past/crater-names.md](plans/past/crater-names.md).
- [x] **Walkable hull interiors.** Board eight hull classes and walk between furnished rooms through single-block openings. Plan: [salvagecorps/plans/past/interiors.md](plans/past/interiors.md).
- [x] **Oriented ship decks.** Label rooms, place solid illustrated machines and connect hull-specific routes to exterior hatches. Plan: [salvagecorps/plans/past/oriented-decks.md](plans/past/oriented-decks.md).
- [x] **Installed ship equipment.** Place common and class machines, inspect their mounted components and walk out of landed hulls. Plan: [salvagecorps/plans/past/installed-equipment.md](plans/past/installed-equipment.md).
- [x] **Working ship systems and yard dogs.** Operate health-scaled machinery, upgrade cores, observe roaming drones and read directional dog poses. Plan: [salvagecorps/plans/past/working-systems.md](plans/past/working-systems.md).
- [x] **Roof access, pack alerts and ship defense.** Plan: [salvagecorps/plans/past/roof-and-defense.md](plans/past/roof-and-defense.md).
- [x] **Deck navigation and engine ponds.** Plan: [salvagecorps/plans/past/deck-navigation.md](plans/past/deck-navigation.md).
- [x] **Magazine placement, integrated orders, impact marks and map zoom.** Plan: [salvagecorps/plans/past/magazines-orders-and-zoom.md](plans/past/magazines-orders-and-zoom.md).
- [x] **Dog pursuit and broadside PDCs.** Plan: [salvagecorps/plans/past/pursuit-and-pdcs.md](plans/past/pursuit-and-pdcs.md).
- [x] **Desktop deck presentation.** Plan: [salvagecorps/plans/past/desktop-deck.md](plans/past/desktop-deck.md).
- [x] **Equipment diagnosis and exterior windows.** Plan: [salvagecorps/plans/past/medical-and-glazing.md](plans/past/medical-and-glazing.md).
- [x] **Deck fixture readability.** Plan: [salvagecorps/plans/past/deck-fixtures.md](plans/past/deck-fixtures.md).

The plan owns the opening walkthrough, drag and tap controls, ship stats modal, SVG graphics requirement and first playtests. The following sections describe how those mechanics grow across the full game.

## Choose a wreck

Let the player inspect hulls in the yard before moving the workbench aboard. Make space, equipment, exposure to dogs, and the scale of the flight repair apparent at the wreck. On the shuttle you can see the cockpit from the engine hatch. On the battleship, what looks like the whole workshop turns out to be the forward machine shop. These are proposed tradeoffs for the full range.

| Hull | What works for you on the ground | What the choice costs |
| --- | --- | --- |
| Light shuttle | A secure cabin and a compact set of flight systems give the player the easiest repair and quickest route out. | The shuttle is unarmed. Expect to fight off dogs more often, especially when they follow the tug home. Little floor space remains for a line. |
| Survey cutter | Restoring the sensor mast helps locate promising wrecks and spot packs crossing an expedition route. | The flight instruments need careful calibration and fragile parts from identifiable survey wrecks. |
| Cargo lighter | A ramp, crane and broad hold can accommodate a scrap tug, whole machines and a sheltered sorting floor. | Matched lift engines demand bulk remanufacturing. Restoring the crane makes it possible to handle the largest assemblies. |
| Stealth reconnaissance ship | A state-of-the-art cloak with a surviving core offers a complete avoidance route through launch. | Repair hull emitters section by section. Coverage is partial at first, and an unseen tug can still give itself away by sound. |
| Patrol corvette | Restored perimeter weapons cover the return route and an armored bay protects unloading. | Guns initially compete with the workshop for power. Military drive parts require dedicated expeditions. |
| Small battleship | Each restored compartment is a useful destination. Light a workshop, open a cargo lift, restore a defensive battery, or drain a deck that has been inaccessible for months. | Full flight restoration is technically possible and could take years of actual player work. Power, pressure, controls and propulsion span many decks. Progress comes from jobs the player can take up and put down at will. |

### What a hull's shape lets you do

All eight hulls now have adjoining rooms on a continuous black background. Rooms connect at authored one-tile openings. Machinery occupies its illustrated footprint. Single engines occupy a centered 2×4 footprint at the stern, with a side hatch in the engine chamber. Twin drives occupy opposite stern corners on the cargo hauler and battleship. The recon ship carries a cloak station beside its side hatch and a recon scanner on its bridge. The forward helm, stern cargo rail, wet-lab entrance and lift landings give different hulls recognizable routes. The table gives the intended jobs and exterior details for those layouts. The current battleship represents its decks as adjoining sections on one plane. A hull supplies the fixed geometry, installed equipment supplies its current role, and the player chooses a vocation. Door width, the height of a deck above the yard, the reach of a crane, and the path from a hatch to fresh water can all matter before flight is possible.

| Hull | Interior and exterior proposal | The first job its shape makes interesting |
| --- | --- | --- |
| Light shuttle | A side hatch opens into one short cabin with a fold-down bench and a cockpit at the nose. The bank outside the hatch is the loading area. | Carry a patient inside and unfold the berth. An engine wider than the hatch has to come apart outside. An unarmed courier can make many small trips. |
| Small stealth cruiser | One main room between a recessed service hatch and a separate forward bridge. An emitter socket faces the sheltered side of the hull. A second socket covers the approach across the crater. | Decide where to dock the tug so unloading stays concealed. A rescue pilot can clear the short path to a berth and wait for a pack to pass before opening the hatch. |
| Survey cutter | A forward observation bridge overlooks the yard. A side airlock opens directly into a wet lab with an exterior sampling port. The mast folds onto a cradle outside. | Follow contaminated runoff back to a second impact basin. Bring samples straight into the lab. A naturalist can watch dogs from the bridge without crossing their route. |
| Cargo hauler | A broad aft ramp feeds a straight main hold with a crane rail. Cargo bays open to port and starboard. Narrow service branches reach the outboard engine nacelles. The bridge sits forward and above the cargo route. | Winch a complete machine over the crater lip, lift it from the tug, and move it into a side bay. Keeping the central aisle clear lets the next load through. A trader can let visitors into one bay while the workshop keeps running. |
| Salvage tug | A short machinery room, a forward wheelhouse with sightlines aft, and a stern winch opening onto an exposed working deck. Tow fittings take loads outside the pressure hull. | Recover something larger than the ship. A tug captain needs a clear turning approach and somewhere to put the load down. A sculptor could use the same rig to stand a walking crane upright. |
| Patrol corvette | An armored side bay admits a tug. A protected passage connects the bay to the forward bridge. Exterior mounts cover particular approaches, leaving other sides exposed. | Choose which approach to cover while unloading or evacuating a crew. A grounded corvette can escort arrivals to a shared berth long before it can fly. |
| Passenger liner | Public entry, cabins and an infirmary run along a promenade. A separate service spine reaches the water plant, stores and lifeboat doors. The current passenger wreck contributes its utility deck to level one. | A medic can reopen the short route from a lifeboat door to the wards. A preservationist can follow cabin and service records before deciding what to strip. |
| Small battleship | A protected bridge, separate engineering spaces, vehicle and medical decks, and lifts between independently habitable sections. Exterior service docks give different sections their own ways into the yard. | Restore one entrance and one water loop to open a clinic. Bringing another deck online can be a whole chapter. A yard keeper can maintain a settlement here through years of optional work toward flight. |

Every hull fits the [common equipment tree](EQUIPMENT.md) somewhere. On the stealth cruiser, the three fabrication tools might share a tool gantry in the main room. A bent gantry limits the reach of all three tools. A destroyed gantry takes all three offline. On the hauler, the mill might sit beside the crane rail and the printer in a side bay. If the mill fails, the printer can still make a drone frame. The [water panel example](EQUIPMENT.md#what-happens-when-the-water-panel-breaks) shows why it can be worth restoring a second control station on either ship.

One comparison for the next design conversation is bringing home the same intact recycler aboard the shuttle, tug and hauler. Where must it turn? What can lift it? Who loses access to a doorway while it is being moved? Those answers can establish hull size and hatch placement before drawing individual rooms. Whether the big ships expose an entire deck at once or reveal adjoining sections as the player enters them is open.

## From a mixed pile to a working water recycler

The water recycler is the first playable chapter. It connects four decisions that can be tried together before building the larger yard.

1. **Sort and remanufacture.** Open a pile of wrecked galley equipment by hand. A glut of drawer slides becomes a feeder. Divert housings down one branch, buffer motors for rewinding, and recover usable stock from damaged pieces. Let the player see what is piling up and decide which repeated job to mechanize next. Bulk scrap should be plentiful. Recognizable wreck types and service markings give leads on rare components.
2. **Diagnose a real fault.** Run the ship’s pump, installing a rewound motor if it is seized. The inspection glass fills, then drains back into the dirty tank. A split water filter membrane explains the failure. The same service mark is visible on a fallen passenger utility deck across the yard. Hospital ships, freighters and passenger wrecks can each suggest different finds by their silhouette and former use.
3. **Build for the recovery.** The water filter is too bulky and fragile to carry home loose. Build a light electric tug with a padded cradle. A pack nests under the direct route. Fit a defensive weapon for the crossing, take a winch and use the collapsed ramp, or prepare concealment if the chosen hull supports it. Cargo capacity should produce real decisions. A shuttle pilot might leave a good conveyor behind to get the cassette home.
4. **Put the repair to work.** Install the water filter and watch clear water stay in the glass. Fill expedition tanks for longer trips or supply a parts washer. Recovering grit-seized bearings from the sorting line now gives the tug better wheels. This is how the tech tree should open throughout the game. A cargo lift reaches a new deck, a powered door gives access to flight controls, and each working system suggests where to look next.

A useful first playtest ends when the player can diagnose the fault, choose a recovery loadout, bring the part home, use the clean water for a second job, and resume that workshop offline. Hull selection belongs at the start. The starter sector guarantees a light shuttle. The recon hull is in the adjoining eastern sector and the passenger wreck in the southern sector. Ordinary sectors span 32 tiles and about 46% contain a hull. The starter recon and passenger wrecks sit closer to the shuttle than ordinary sector spacing. Each stern outlet projects over its own impact pond.

## Stealth and encounters

Repairing the first emitter makes a patch of hull disappear. Rain striking its outline can show the extent of coverage. Give the player a choice of where to restore coverage next. The stern array conceals unloading, while the dorsal array hides the ship’s silhouette above the scrap piles. A removable emitter could cloak the expedition tug at the cost of leaving the berth exposed. Finding a second compatible emitter makes a concealed return possible.

Mutant dogs are dangerous, and their attention should be legible. A pack member turns toward a rattling panel and investigates the last place it heard the tug. The player can cut power and coast behind a wreck, then fit rubber mounts back home. Show attention, the detected location and cloak coverage in silent, still and monochrome play as well. A later playtest should follow a stealth pilot all the way to launch without a forced fight.

## Restoring the yard and befriending dogs

Run a spare hose from the repaired recycler to the polluted pond beside the landing gear. A small inlet clears first. The bottom becomes visible, then a shoot appears between submerged bolts. Follow the bank upstream to find oily grit washing off abandoned drive housings. Moving the housings into the sorting shed both feeds the line and keeps runoff out of the pond. Once the shallows sustain reeds, the player can move the hose elsewhere and come back to a healthy inlet. A shuttle installation might sustain one pond. Restoring a battleship’s waterworks could reconnect a chain of them.

The playable yard now tracks the trust of each fed dog. Wild dogs patrol, charge and bite within reach. They return to their shelter area when outdistanced. Feeding pauses pursuit and three feedings tame that dog. The following describes possible further interactions. A torn-eared dog always shelters beneath the same buckled stair. Leave food, back away, and let it approach. Over encounters it learns the tug’s sound. First it stops charging, then it stays while the player unloads. Eventually it might accompany a run and hear another animal scratching behind a sealed deck plate. Trust grows through food, patience and recognizable behavior. Pausing or spending time away preserves it. There is no daily feeding obligation. Observing a pack also has value when it stays wild. Reopening its old passage to shelter can make a loading ramp safer for everyone.

## Life paths

These activities can overlap on any hull. The outfitting decision, the work itself and what remains in the world should distinguish each one.

| Life path | A decision worth playing |
| --- | --- |
| Salvage tug captain | Cut up a stranded engine to fit today’s cart, or clear a route, rig a tow and recover it whole. Other crews could bring oversized recoveries to an established operator. |
| Trader or quartermaster | Trade bearings for a membrane today or give a crew recurring access to the parts washer. A returning motor winder might offer custom gearing while a neighboring press works only during its owner’s batches. Buffers, return runs and uses for offcuts grow out of those relationships. |
| Rescue skipper or ship’s medic | Answer a distress call with a warm berth, clean water for two and a way to board a casualty. A stealth hull could reach a stranded crew. The hospital deck of a grounded battleship could serve as a permanent clinic. |
| Shipbreaker or preservationist | Strip a courier’s navigation core to advance your launch, or power it in place to recover its route to an unknown wreck. What you keep intact determines which history and equipment survive. |
| Dog handler or field naturalist | Learn individual habits, feed a wary animal, or follow a pack to discover why it crosses the ramp. A changed route or a trusting companion can outlast an expedition. |
| Environmental restorer | Trace contamination to its source and decide which catchment receives limited filtration capacity. Returning plants make past work visible after the plumbing moves on. |
| Yard keeper | Repair a beacon, mark safe approaches and share a crane. The payoff comes when another damaged shuttle lands because it saw your lights. Keep a flightworthy ship at home if this is where you want to live. |
| Kinetic sculptor or custom builder | Make a walking crane from excavator arms and mismatched feet. Choose its gait and whether it bows after unloading. A whole line might exist to make one enormous iron bird take six convincing steps, then turn. |

## Sequencing, open decisions and acceptance

First test finding, comparing, boarding and revisiting wrecks. Then try the recycler recovery from each starting hull. Tug recovery is a candidate for the next expansion because it uses the same yard and gives whole-machine salvage a purpose. The current yard remembers a tended inlet and each dog’s trust. Further habitat restoration and companion behavior could build on those changes. Trade, rescue, expressive machines, long restorations and a functioning public berth can grow from those activities. Their order, tuning, encounter consequences, ship switching and the exact launch requirements for each hull remain open.

Create a mapped requirement plan when work on that requirement begins. For each playable increment, record what the player could do, what survived save and resume, and how the rules read with sound off and reduced motion. Use the collection’s [completion criteria](../ROADMAP.md#10-define-when-a-game-is-complete) and [preview gate](../docs/previews.md) when a game build exists. The larger deliverable calls for meaningful hull tradeoffs, repair-driven progression, armed and conflict-free expedition routes, lasting ecological and animal relationships, and the choice to launch or sustain a life in the yard. The [design journal](journal/2026-12-03.md) records the current checkpoint.

## Catalog interaction and presentation refinements


- [ ] Salvage Corps refinements. [salvagecorps/plans/current/catalog-salvage-corps.md](plans/current/catalog-salvage-corps.md)
