# Echo refinements

The [Echo refinements](../../ROADMAP.md#catalog-interaction-and-presentation-refinements) implement the corresponding catalog review requirement.

**Fix the disagreement between painted pads and accepted input.** Each pad occupies 44% of board width, with visible gaps. The tap handler divides the entire board into four quadrants. In Firefox, while Echo awaited an answer, clicking at 49% of board width and 20% of its height selected pad 0 and moved the game into its failed phase. For a sequence game, that gap can cost the round. Choose generous visible pads and share their rectangles with hit testing. Give the active cue a second, shape-based emphasis for silent monochrome play. **Check** gaps and margins during both demonstration and input. Neither should consume an answer. Then enter the sequence by tapping centers and using keyboard focus.

Implementation and measured checks are recorded in the [catalog verification journal](../../journal/2026-12-08.md). Review the game-specific acceptance scenario above against the device evidence there.
