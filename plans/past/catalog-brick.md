# Brick refinements

The [Brick refinements](../../ROADMAP.md#catalog-interaction-and-presentation-refinements) implement the corresponding catalog review requirement.

**Fix a paused vertical shot restarting as a new serve.** A central paddle hit can produce zero horizontal velocity while the ball is still moving vertically. `Serve` treats zero horizontal velocity as a fresh ball. A deterministic model probe paused a center return at (0.5000, 0.8705) with velocity (0, −0.60); resuming moved it to (0.5000, 0.8500) with velocity (+0.25, −0.55). Use the full stationary-ball condition for serve and paddle attachment, including old saves. **Check** a center return across pause/Play and save/reload against uninterrupted play, then lose a life and verify that a real fresh serve still works. Also measure writes while waiting for that serve.

The Pixel served and paused the ball. The regression compared the resumed vertical return to uninterrupted flight. Waiting for a serve or idling after completion produced zero collection encodes in 120 ticks. See the [build 104 verification journal](../../journal/2026-12-08.md).
