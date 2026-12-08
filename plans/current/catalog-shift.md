# Shift refinements

The [Shift refinements](../../ROADMAP.md#catalog-interaction-and-presentation-refinements) implement the corresponding catalog review requirement.

**Keep** legal-move shuffling and one-step undo. **Improve** the visual connection between the chosen tile and the empty cell. Legal moves currently swap values immediately and correctly positioned pieces change ink. Use the existing previous and current boards to show short tile travel at animated intensities; retain an immediate, clearly marked new blank in still mode. Reuse the presentation technique from Merge only where it simplifies this single-tile case. **Check** a legal adjacent tap, an illegal diagonal, rapid input and Undo in both styles. In this review a real browser tap moved a neighbor, and the keyboard Undo restored all 16 original cells.

Implementation and measured checks are recorded in the [catalog verification journal](../../journal/2026-12-08.md). Review the game-specific acceptance scenario above against the device evidence there.
