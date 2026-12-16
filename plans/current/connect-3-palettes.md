# Connect 3 icon palettes

[Choose an icon palette](../../ROADMAP.md#connect-3) makes a personal choice of vivid shapes available without restarting a puzzle. Draw six small procedural silhouettes per set. Each column below always represents the same logical identity.

| Proposed set | 1 | 2 | 3 | 4 | 5 | 6 |
|---|---|---|---|---|---|---|
| Neon | Hot pink heart | Cyan drop | Lime leaf | Gold star | Violet crescent | Orange bolt |
| Orchard | Cherry pair | Blueberry cluster | Pear | Lemon wedge | Grapes | Tangerine |
| Reef | Coral branch | Blue spiral | Green turtle | Yellow ray | Purple shell | Orange seahorse |
| Ink | Ring | Triangle | Cross | Square | Diamond | Wave |

Start with Neon. Show a compact palette button with an accessible name beside the board. Offer a single row of labeled sample strips, keyboard/controller selection and immediate return. Keep the choice for the session, following shared preference policy. Restore a board even when its former presentation is unavailable.

Use stable numbers in the model. Map identities to art only in drawing and accessible labels. Give each glyph a unique contour, contrasting rim and optional interior mark. Keep shapes when switching to wireframe, preserve vibrant fills at still intensity and use a separate focus outline. Palette selection cannot change sound, autoplay, gameplay or global intensity.

Implement and check all sets at the smallest supported board size in grayscale, wireframe and full color. Switch with a selection active and between cascade waves. Compare the board, focus, valid moves, totals and next refill before and after. Close when all six are distinguishable by shape in each set and every input route can change palettes.

## Build 129

Implemented four sets of six pixel silhouettes. The visible sample buttons and the named cycling action keep the board and progress intact. Keyboard N and controller X cycle sets. Model and browser checks passed. Physical controller and assistive technology verification remain open. See the [implementation and checks](../../journal/2026-12-16.md#pachinko-and-connect-3).
