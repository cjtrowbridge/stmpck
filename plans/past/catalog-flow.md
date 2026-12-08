# Flow refinements

The [Flow refinements](../../ROADMAP.md#catalog-interaction-and-presentation-refinements) implement the corresponding catalog review requirement.

**Keep** the center source, filled/outlined connectivity marks and same-puzzle replay. **Improve** the loose-end cue: a port currently extends to the cell edge even when the neighbor has no matching port. Give the exposed end a small cap or gap so the player can see why a branch is disconnected without revealing the solution. Derive the cue from the same reciprocal-port rule used for completion. **Check** a tap that joins two branches and a keyboard rotation that disconnects them, then Replay. Firefox recorded a keyboard rotation increasing Moves from 0 to 1 in this review.

Pixel and Firefox taps rotated a cell. Firefox exercised replay, and the native suite checked generated puzzle solutions. The open port mark follows reciprocal connectivity. See the [build 104 verification journal](../../journal/2026-12-08.md).
