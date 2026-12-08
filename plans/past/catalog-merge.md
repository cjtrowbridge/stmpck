# Merge refinements

The [Merge refinements](../../ROADMAP.md#catalog-interaction-and-presentation-refinements) implement the corresponding catalog review requirement.

**Keep** the 200 ms travel, queued moves, number/dot choice and exact undo. **Improve** the legibility of the *result* of a merge on a large 6 × 6 board. Moving and settled tiles use separate label/dot drawing paths, and numeric labels use a fixed bitmap size. Give both paths one value-mark renderer sized to the cell and digit count. Make the resulting merged tile and newly spawned tile distinguishable on a frozen frame. **Check** a known equal pair, a second swipe during travel and an Undo after it settles. Compare board, score and next spawn against the saved fixture in number, dot and wireframe views.

A Pixel swipe moved the board. Undo restored the cells, score and random state. The six-by-six regression also queued a second move during travel and checked undo with numbers and dots across three presentations. See the [build 104 verification journal](../../journal/2026-12-08.md).
