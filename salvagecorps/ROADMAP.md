# Salvage Corps roadmap

This is the deliverable plan for [Salvage Corps on the STMPCK roadmap](../ROADMAP.md#salvage-corps). The player chooses a grounded ship and rebuilds its systems using a sorting workshop and expeditions into the yard. Repairs should give the player something they can do immediately, from washing a seized bearing to filtering a pond. Hull choice sets the scale of restoration. Life paths give those same tools purposes beyond launch. Level 1 has a playable implementation. The other classes, launch and long-term life paths remain design work.

## Level 1

- [x] **Level 1 — choose a wreck and restore its water recycler.** Explore the infinite, procedurally generated yard, compare and board ships, and recover a cassette for the chosen home. Plan: [salvagecorps/plans/past/level-one.md](plans/past/level-one.md).

- [x] **Rare hulls and yard dogs.** Discover distinct spacecraft and evade or feed roaming dogs. Plan: [salvagecorps/plans/past/yard-encounters.md](plans/past/yard-encounters.md).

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

## From a mixed pile to a working water recycler

The water recycler is the first playable chapter. It connects four decisions that can be tried together before building the larger yard.

1. **Sort and remanufacture.** Open a pile of wrecked galley equipment by hand. A glut of drawer slides becomes a feeder. Divert housings down one branch, buffer motors for rewinding, and recover usable stock from damaged pieces. Let the player see what is piling up and decide which repeated job to mechanize next. Bulk scrap should be plentiful. Recognizable wreck types and service markings give leads on rare components.
2. **Diagnose a real fault.** Run the ship’s pump, installing a rewound motor if it is seized. The inspection glass fills, then drains back into the dirty tank. A split membrane explains the failure. The same service mark is visible on a fallen passenger utility deck across the yard. Hospital ships, freighters and passenger wrecks can each suggest different finds by their silhouette and former use.
3. **Build for the recovery.** The cassette is too bulky and fragile to carry home loose. Build a light electric tug with a padded cradle. A pack nests under the direct route. Fit a defensive weapon for the crossing, take a winch and use the collapsed ramp, or prepare concealment if the chosen hull supports it. Cargo capacity should produce real decisions. A shuttle pilot might leave a good conveyor behind to get the cassette home.
4. **Put the repair to work.** Install the cassette and watch clear water stay in the glass. Fill expedition tanks for longer trips or supply a parts washer. Recovering grit-seized bearings from the sorting line now gives the tug better wheels. This is how the tech tree should open throughout the game. A cargo lift reaches a new deck, a powered door gives access to flight controls, and each working system suggests where to look next.

A useful first playtest ends when the player can diagnose the fault, choose a recovery loadout, bring the part home, use the clean water for a second job, and resume that workshop offline. Hull selection belongs at the start. The starter sector guarantees a light shuttle. The recon hull is in the adjoining eastern sector and the passenger wreck in the southern sector. Ordinary sectors have a one-in-twelve chance of containing one hull.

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
