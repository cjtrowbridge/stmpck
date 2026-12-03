# Robinson

Robinson is a tile-based sandbox RPG for STMPCK with tower defense from the opening level, inspired by the ingenuity of *The Swiss Family Robinson*. The pleasure is in building something by hand, seeing what it changes, and discovering a use for what once looked like a nuisance. A crab can steal tonight’s fruit, become supper, or feed the tree that supplies the next fence. The player gets to decide which of those outcomes is welcome.

## The first draft

One 8×12 shore camp is the entire first draft. The upper-left countdown advances one turn per action, and the hearts at upper right show remaining health. Select a nearby tile, cycle through its available actions, and press the named action. Select the castaway to wait, cook or eat. With a keyboard, use arrows to select, N to cycle, and Enter to act. You arrive injured at the wreck, on the ocean edge at the top of the screen. The forest runs along the bottom edge, with the camp in between. The wreck supplies what you need to plant a fruit bed, put up a short fence with a gate, and bait a box. You can eat the first fruit to recover a heart. Robber crabs come ashore and cross toward the forest even when the camp has no food. Along the way they eat exposed crops and provisions and attack anyone they encounter. A castaway who stays within reach can be killed. Its tracks show both where the gap is and, on later visits, what the crabs have learned about your gate.

Catching a crab gives you a choice. Cook it and keep a healing meal on hand. Compost it and a rat may arrive while the batch matures. Using that batch on a food bed improves its next harvest. Planting it with a fruit instead produces the first timber sapling and unlocks the nursery recipe. The milestone is a fence section made from wood you grew. Put it where the crab got through, or extend the garden. Afterward you can keep tending the same camp, pause, and return to it offline.

## Where the game could grow

At a larger homestead, the question shifts from “Can I grow a tree?” to “Where do I want this harvest to go?” Timber could expand the orchard, repair a cart, or fuel a kiln. Hauling and processing would take over jobs the player already understands from doing them by hand. Much later, a pirate crew coming for a shipment gives the player a reason to use those same stores, routes and tools defensively. Opening that chapter should be a deliberate choice. A player who enjoys the orchard can stay there.

Read the [game roadmap](ROADMAP.md) for progression and open decisions, or the [shore camp plan](plans/past/shore-camp.md) for turn rules and acceptance checks. This directory is the working root for Robinson’s Go package, its game-specific documentation and its [design journal](journal/2026-11-25.md). The [Pixel 4a test journal](journal/2026-12-03.md) records the first draft’s offline playthrough and save checks. STMPCK owns the shared catalog, lifecycle, save infrastructure and [preview contract](../docs/previews.md).
