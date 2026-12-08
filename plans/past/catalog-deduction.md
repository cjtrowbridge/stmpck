# Deduction refinements

The [Deduction refinements](../../ROADMAP.md#catalog-interaction-and-presentation-refinements) implement the corresponding catalog review requirement.

**Keep** unique puzzles, fixed clues, conflict crosses, Erase and Undo. **Improve** digit entry before adding puzzle features. The nine touch buttons divide the board width by nine and sit in a single row. At the calculated 844 × 390 landscape layout, each target is only about 12 display pixels wide. Use a 3 × 3 side keypad when a nine-wide strip would be too narrow, and give the selected cell a focus outline distinguishable from a conflict. **Check** touch and keyboard entry of all nine digits; attempt to overwrite a clue, create a conflict, erase, undo and reload. Verify the highlighted cell and the changed value each time.

All nine digits were entered and read back individually on the Pixel in each orientation. Erase cleared the selected editable cell. The native suite checked clue immutability and layout target geometry. See the [build 104 verification journal](../../journal/2026-12-08.md).
