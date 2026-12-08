# Drift refinements

The [Drift refinements](../../ROADMAP.md#catalog-interaction-and-presentation-refinements) implement the corresponding catalog review requirement.

**Keep** the readable ship triangle, thrust plume, shield and wrapping world. **Improve** continuity at the boundary before adding decorative rock variants. The model measures hits across the wrap while the renderer draws each rock only at its current center. Draw the visible portion across the opposite edge when its radius straddles the boundary; do the same for the ship where needed. If varying the eight-point rock outlines, derive the silhouette from a stable property and keep its extent consistent with the collision radius. **Check** thrust across each seam, shoot a splitting rock there, and inspect both sides of the frame during contact. The wrap, split count and velocity must match the original model.

The Pixel thrust control changed the ship state. Native fixtures compared the split at each of the four seams with the same collision in the interior. See the [build 104 verification journal](../../journal/2026-12-08.md).
