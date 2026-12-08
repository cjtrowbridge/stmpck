# Robinson refinements

The [Robinson refinements](../../ROADMAP.md#catalog-interaction-and-presentation-refinements) implement the corresponding catalog review requirement.

**Keep** the tiny editable tile atlas, turn-based consequences and landscape overview. **Improve** inspection when several things occupy one tile. The renderer paints terrain, catch, castaway and roaming animals in sequence, so an actor can cover a trap or crop just when the player needs to understand an outcome. Add a small persistent corner cue for an occupied trap or affected crop, and keep the action menu, current turn and wave countdown legible together. Choose one handoff for the preview, such as trapping and processing a crab. **Check** the sequence on a phone: inspect without spending a turn, choose an action, check inventory and wave countdown, rotate with the menu open, then reload. Preserve existing camp coordinates and the one-turn action cost.

Implementation and measured checks are recorded in the [catalog verification journal](../../../journal/2026-12-08.md). Review the game-specific acceptance scenario above against the device evidence there.
