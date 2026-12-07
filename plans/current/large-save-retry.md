# Save growing game histories and retry failures

The [local persistence requirement](../../ROADMAP.md#9-define-local-persistence) covers valid Arcology histories growing past the former one-MiB limit. Preserve validation and backups, show the actual failure and allow retry from the running session. Verify a growing settlement and a failed write followed by recovery.

A desktop replay crossed the old size boundary and decoded successfully. Native storage and app tests round-trip a large history and persist the current game state when the player retries a failed write. The recovery banner displays the underlying error and supports pointer, touch and F2.
