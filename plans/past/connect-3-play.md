# Connect 3 swaps and cascades

[Swap neighbors and resolve lines](../../ROADMAP.md#connect-3) makes each move deliberate and the resulting chain easy to follow. Start with an 8×8 board and six icon identities. Generate a stable board with a legal swap. Confirm icon size on a small phone before fixing dimensions.

1. Swipe one space horizontally or vertically, or tap a piece and a neighbor. Offer arrows/D-pad and confirm using the same selection. Tap again to deselect. Reject diagonal moves. Return a swap that makes no line without advancing totals or consuming randomness.
2. Find horizontal and vertical runs of at least three. Mark the union before clearing. An intersection counts once. Collapse each column in order, refill from a saved deterministic stream and repeat until stable. Ignore new swaps during resolution. A wave adds its number of unique cleared cells to the local total. Show chain depth separately.
3. If no swap remains, visibly reshuffle into a stable playable board. Bound retries and use a tested playable layout if a permutation fails. No timer, lives, loss or forced restart.
4. Keep logical steps independent of animation. Persist board, refill state, totals and next logical step at step boundaries. Resume paused without repeating rewards or sounds. New starts a fresh board.

Acceptance includes fixtures for edges, four and five in a row, a crossing, simultaneous disjoint lines, a two-wave refill and a dead board. Compare uninterrupted and interrupted resolutions, rapid input and all presentation levels. Close when legal outcomes match, invalid actions preserve state and every stable result has a move.

## Build 129

Implemented the 8×8 six-icon game with a bounded reshuffle and a playable fallback. Tests cover overlapping and disjoint runs, invalid swaps, cascades, dead boards, input during resolution and restored progress. See the [implementation and checks](../../journal/2026-12-16.md#pachinko-and-connect-3).
