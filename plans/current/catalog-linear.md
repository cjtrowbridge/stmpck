# Linear refinements

The [Linear refinements](../../ROADMAP.md#catalog-interaction-and-presentation-refinements) implement the corresponding catalog review requirement.

**Keep** the landing outline, distinct piece marks and winning line. **Improve** the human-to-computer handoff: give the latest placed piece a small persistent mark, using the model’s existing `Last` index. Review the preview separately. It currently scripts both sides in two-player mode for a particular win, while the playable game uses a computer opponent. Capture a representative exchange with the shipped opponent policy. **Check** a human drop that forces a block, a full-column rejection and a winning move. Inspect which piece the computer actually placed, including after reload.

Implementation and measured checks are recorded in the [catalog verification journal](../../journal/2026-12-08.md). Review the game-specific acceptance scenario above against the device evidence there.
