# Snake refinements

The [Snake refinements](../../ROADMAP.md#catalog-interaction-and-presentation-refinements) implement the corresponding catalog review requirement.

**Keep** the 16 × 12 grid, two-turn queue and deliberate start. **Improve** the head’s direction cue. Its eyes currently occupy the same upper part of the cell for all four directions. Rotate their placement using the committed direction and distinguish the food silhouette from the head at thumbnail size. The queued next turn should become visible when the snake actually takes it. **Check** a right/up/left sequence with swipes and keys, including a rejected reversal. Pause before a queued turn and verify facing, food, body and next step after resume.

Implementation and measured checks are recorded in the [catalog verification journal](../../journal/2026-12-08.md). Review the game-specific acceptance scenario above against the device evidence there.
