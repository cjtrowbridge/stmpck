# Keep annual accounting history

The [Arcology roadmap](../../ROADMAP.md) requirement “Keep annual accounting history” covers both settlements. Fold completed months into calendar years during play and on loading older saves. Preserve live monthly budget and trade figures, historical line items and lifetime totals. Check rollover, repeated loads and the size of a converted checkpoint before release.

The native suite passed month and year boundaries, current-month reports, growing saves and recovery. A replay of a 1,458-month checkpoint reconciled every saved numeric line item for each year and settlement, preserved the live month, and reduced the whole checkpoint from 1,041,619 to 144,848 bytes. Re-encoding after a second load produced identical bytes.
Budget and trade navigation checks passed. Reviewed the Arcology preview posters and both animation boundaries after canonical capture of 105 images totaling 3,093,907 bytes.
The release browser build persisted both migrated settlements. The canonical pipeline verified all feasible artifacts at 4805f40, and the Pixel 4a on build 28 offered the matching build 66 APK.
