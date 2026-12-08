# Territory refinements

The [Territory refinements](../../ROADMAP.md#catalog-interaction-and-presentation-refinements) implement the corresponding catalog review requirement.

**Keep** the owner shapes, integer counts and committed adjacent orders. **Improve** the traveling unit marker: stationary regions have owner-specific shapes, while moving forces become identical dots in wireframe. Put the source owner’s shape on the moving marker and distinguish a selected source from the keyboard cursor. As a separate measured task, compare caching the region marker radii for a given map and viewport against the current all-pairs center-distance calculation every draw. **Check** a friendly transfer and contested arrival with two simultaneous orders in monochrome. The source should debit once, the destination should resolve once, and reloading mid-flight should preserve both.

A Pixel swipe between adjacent regions dispatched the selected owner’s units. Simultaneous orders from two owners survived serialization in the regression fixture. The measured radius calculation took under one microsecond per draw, so it remains uncached. See the [build 104 verification journal](../../journal/2026-12-08.md).
