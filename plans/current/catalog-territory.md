# Territory refinements

The [Territory refinements](../../ROADMAP.md#catalog-interaction-and-presentation-refinements) implement the corresponding catalog review requirement.

**Keep** the owner shapes, integer counts and committed adjacent orders. **Improve** the traveling unit marker: stationary regions have owner-specific shapes, while moving forces become identical dots in wireframe. Put the source owner’s shape on the moving marker and distinguish a selected source from the keyboard cursor. As a separate measured task, compare caching the region marker radii for a given map and viewport against the current all-pairs center-distance calculation every draw. **Check** a friendly transfer and contested arrival with two simultaneous orders in monochrome. The source should debit once, the destination should resolve once, and reloading mid-flight should preserve both.

Implementation and measured checks are recorded in the [catalog verification journal](../../journal/2026-12-08.md). Review the game-specific acceptance scenario above against the device evidence there.
