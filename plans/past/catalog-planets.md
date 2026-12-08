# Planets refinements

The [Planets refinements](../../ROADMAP.md#catalog-interaction-and-presentation-refinements) implement the corresponding catalog review requirement.

**Keep** the first-order gate, moving destinations and in-flight saves. **Improve** source and destination selection when a moon is close to its parent. The hit test selects the nearest center within one fixed radius, while rendering gives moons smaller bodies and uses the same ring for cursor and source. Give the committed source a distinct mark, and show destination focus clearly enough to use the existing directional alternative when bodies nearly overlap. Add the owner mark to in-flight fleets in wireframe. **Check** a moving moon beside its parent, by tap and keyboard. Verify that an invalid first gesture leaves opposition dormant and that the first valid order stays locked to the chosen body after reload.

An empty first Pixel tap left the opponent dormant. Selecting a player body and destination launched the first fleet. The native suite checks moving destinations, in-flight saves and first-order gating. See the [build 104 verification journal](../../journal/2026-12-08.md).
