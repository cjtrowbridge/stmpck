# STMPCK

STMPCK (pronounced “stimpack”) is a collection of small games for self-directed cognitive and sensory pleasure. Choose a problem you feel like solving, choose how you want it to look and feel, and play on your own terms.

Designed primarily for neurodivergent people and welcoming to everyone, STMPCK brings a demoscene approach to familiar game mechanics: the simplest possible codebase and app, capable of experiences ranging from monochrome wireframes to extravagant audiovisual delight.

It contains twenty-six playable games: Merge, Snake, Territory, Linear, Bounce, Flow, Caliban, Bloom, Echo, Brick, Planets, Drift, Stack, Deduction, Bubble Volley, Wave, Crossing, Shift, Robinson, Salvage Corps, Arcology, Cozy Cottage, Pachinko, Connect 3, Chess and Checkers. They share bundled gameplay sprite previews, eight bounded intensity levels, emoji sorting tabs, and local session saves. Selecting a card opens setup. Players explicitly start or resume a saved game. All thirteen games between the original five and Robinson passed [targeted Pixel 4a touch checks on Android 104](journal/2026-12-08.md). Robinson’s opening level has been played through on a Pixel 4a. The principles below are binding design commitments, not a claim that all release requirements are complete.

## Foundational principles and promises

1. **Demoscene first.** Create rich experiences from very little code and data. Favor small, understandable implementations, procedural visuals and sound, few dependencies, and efficient use of the device. Every added system must earn its complexity. Small code can produce extravagant sensory experiences.

2. **The simplest possible path to play.** Open the app, see the games, choose one, play. Keep navigation shallow and controls consistent. The collection must remain simple to use as it grows.

3. **Show instead of explain.** Gameplay previews are the primary interface. Use movement, shapes, and direct interaction wherever possible, with as little visible text as practical. Keep text available where it helps accessibility, understanding, or informed purchase decisions. There is no search box.

4. **Neurodivergent people are the primary audience.** Design around varied relationships to repetition, attention, predictability, and stimulation. Welcome everyone without requiring a diagnosis or assuming a single preferred experience. Accessibility is part of the initial design.

5. **The player controls the sensation.** Support the range from monochrome wireframes to extravagant audiovisual delight, and remember the player's preferences. Preview autoplay follows intensity: every level left of the default is still. Sound and haptics remain independent of intensity. Keep a still version of the default visual style immediately to its left. Changing presentation preserves the game's rules and state.

6. **Pleasure is enough.** Playing, repeating, exploring, and enjoying a familiar pattern need no productive justification. STMPCK makes no demand that players improve themselves and makes no therapeutic claims.

7. **Fully offline operation.** Installed games, previews, settings, and saves work without an internet connection. Opening and playing the app never depends on a server responding. Everything needed for available play is bundled locally; going offline does not interrupt play or introduce a periodic online check.

8. **No ads, spyware, or surveillance.** No advertising SDKs, behavioral analytics, tracking identifiers, or transmitted gameplay history. Preferences and any counts used to organize the library stay on the device. These protections apply equally to free and paid play.

9. **Respect the player's attention.** No streak pressure, manufactured urgency, energy timers, nagging notifications, or spending prompts during play. Starting, stopping, and returning should be easy. The player chooses what to play and when to leave.

10. **Preserve familiar experiences.** Updates can add games and optional presentations while preserving existing rules, saves, and chosen settings. Bug fixes and compatibility work maintain that continuity. Deliberate changes to a familiar game should be offered as an optional variant rather than silently replacing it.

## Decisions still open

Pricing, subscriptions, permanent ownership, accounts, cross-device purchases, and a guaranteed release cadence are not settled commitments. Any purchase or restoration design must uphold offline play and the privacy promises above. Obtaining an app, an update, or a new purchase is distinct from running the installed app.

Global popularity needs an honest source compatible with no gameplay surveillance. It is not a reason to introduce telemetry. Platform availability will be documented as builds are verified; app-store deployment is not configured yet.

[chat.md](chat.md) records the exploration that led here, including ideas that were not adopted. This README is the canonical product direction, and [AGENTS.md](AGENTS.md) translates it into development rules. [ROADMAP.md](ROADMAP.md) defines the foundation work, shared completion criteria, and game requirements and pending refinements. [Robinson](robinson/README.md) opens as a real-time settlement game on an empty beach beside a salvageable wreck. Its [game roadmap](robinson/ROADMAP.md) describes the proposed expansions.

[Salvage Corps](salvagecorps/README.md) opens in a procedural spacecraft yard. Choose a wreck, sort galley scrap and recover a membrane cassette to bring its water recycler online. Flight and the additional life paths are in design.

[Arcology](arcology/README.md) opens with a choice of founding charter. Build apartments and rooftop farms, trade food, manage water and inspect residents’ budgets. Regional connections are planned.

In [Cozy Cottage](cozy-cottage/README.md), dress for the snow, tour seven forest homes, and choose where your little self settles in with cocoa. Arrange the room, take a snowy forest walk, or mix optional wind and fireplace sounds.

The [offline lofi radio](lofiradio/README.md) plays HoliznaCC0’s *Public Domain Lofi* from Settings or a radio placed in Cozy Cottage.

[Machine Age](machine-age/README.md) is a proposed real-time strategy game about automated production, combat units and long-term research across islands.

## Engineering method

Plan coherent deliverables, implement the direct path with clear state ownership, and review complete behavior for opportunities to remove unnecessary work. Selected improvements follow measure → simplify → verify → compare, with explicit finding dispositions and a stopping condition. The [shared guidance](agentic-pipelines/references/deliverable_driven_simplicity.md) defines the method; [Foundation 4](ROADMAP.md#4-simplification-and-demoscenization) tracks its application. Local improvement does not depend on future telemetry services, and measured results remain specific to the tested revision and environment.

Games intended for ongoing development keep their vision, roadmap and game-specific plans beside their code. Start with the game README for the design or its entry in the main roadmap for active work. One-shot games can use the shared layout. See the [working-directory convention](AGENTS.md#working-directories-for-evolving-games).

## Local development

The application uses Go 1.26.4 and Ebitengine v2.9.9, pinned in `go.mod`. Build tooling requires Python 3.10+ and the native prerequisites for the target platform.

Build and verify every locally feasible target:

```bash
python scripts/build.py --verify
```

To release from main after preview review, commit the source and increased Android version code, then run `python3 scripts/build.py --publish`. It checks upgrade eligibility against the previous published APK, pushes the verified artifacts and downloads each public file for byte verification.

On Unix, `make build` is the no-flag convenience entrypoint. The build reports every target, its intended output, whether it can be built locally, and why. Canonical app binaries under `releases/{goos}/{goarch}/app/` can be tracked after verification. Auxiliary build files are ignored by Git.

On Windows, run `python scripts/build.py` (or add `--verify` to check outputs). A Windows/amd64 host produces `releases/windows/amd64/app/latest.exe` alongside WebAssembly, using the pinned Go toolchain without a C compiler. Both artifacts pass build verification; native interactive and accessibility checks remain pending. Run the executable directly or use `python scripts/run_artifact.py`. Other native platforms and architectures are reported as unsupported on that host; Android packaging currently requires Linux/amd64. Build reports are saved in `reports/build/`; a failed attempted build returns a nonzero exit code even without `--verify`.

Run a built host artifact:

```bash
python scripts/run_artifact.py
```

The shared menu is in `internal/app/`, with navigation in `internal/menu/`, deterministic rules in `internal/play/`, and local saves in `internal/storage/`. `cmd/app/` hosts desktop/web, and `mobile/` plus `android/` host Android. Native desktop and JS/WASM builds depend on local toolchain support; Android arm64 debug packaging is configured. Build support does not imply a tested store release.

## Android development updates

Android builds provide **Check for update** in Settings and one silent check each time the app process starts. Checks compare the published APK’s SHA-256 with the installed APK; a different, same-signer, same-package build with a higher version code can be installed after user confirmation. Matching builds and startup network failures produce no prompt. Offline play and saves never depend on the update check. Sensory override switches remain mockups.

The development download is [latest.apk](https://raw.githubusercontent.com/cjtrowbridge/stmpck/main/releases/android/arm64/app/latest.apk), published with the source and other release artifacts in the public STMPCK repository. Open it in the phone browser for the first installation; subsequent updates use Settings or the startup offer. Android may ask for permission to install from the selected source. See [Android update/signing details](android/README.md#development-updates). This channel does not configure store publishing.

## Opening menu status and controls

- The top tabs are ⭐ personal most-played, 👥 worldwide most-played (not implemented), and ✨ discovery. Personal and worldwide show the complete collection; discovery shows only games never played, ordered by global popularity, with an empty state after all games have been tried. Personal counts come from starts/resumes, never previews. Bundled placeholder popularity scores are Snake 100, Stack 98, Deduction 92, Merge 90, Brick 85, Wave 82, Bounce 80, Drift 78, Crossing 76, Echo 75, Bubble Volley 72, Linear 70, Shift 68, Bloom 65, Territory 60, Planets 58, Flow 55, and Caliban 50. These are synthetic familiarity weights, not measured market share or live player counts; the global tab is labeled “Popularity estimate.” The rationale and sources are in [the tab plan](plans/past/menu-tabs.md).
- Scroll or swipe vertically to browse a mosaic with three columns on phones and more columns in wider windows; previews retain their proportions within each tile. Tap/click a card to play.
- Gallery previews use bundled PNG sprite animations and stills captured from actual gameplay during development. Only visible cards advance; the menu does not run game simulations or automated players. Posters appear while sheets decode in the background, with a bounded sheet cache. Default/vivid images provide the base styles; higher intensities add shared breathing borders, rainbow colors on those effects, and sparkles. New games follow the repeatable [preview methodology](docs/previews.md).
- Intensity navigation always moves one adjacent level at a time: the left-aligned ← 🙂 control steps toward less intensity, and the right-aligned 🤩 → control steps toward more intensity. Tapping either the face or its arrow performs the same step. In the gallery, horizontal swipes/scrolls and directional keyboard/controller actions follow the same order. The intensity controls flank the sorting tabs on the same row, separated and aligned to the left and right edges. During play, intensity changes only by clicking/tapping these controls; swipes and directional controls operate the game. There is no center button. At either endpoint, further movement in that direction does nothing. These controls must retain this behavior as more intensity levels are added.
- The intensity order is **still monochrome wireframe → still default-style view → default animated view → vivid → breathing/sparkles → gentle rainbow → richer rainbow → full rainbow**. The first step left of default changes only autoplay; the next step left changes to wireframe. Every level left of default must remain still as new levels are added. There is no menu-autoplay play/pause button or motion-toggle shortcut; gameplay has its own pause/resume control. New sessions start at the default animated view with sound off.
- The four levels after vivid add breathing borders and small, randomly positioned sparkles. The first keeps the vivid palette; the next three progressively strengthen rainbow cycling. Breathing accelerates from a resting-style pace to happy-hardcore tempo: 15, 45, 120, then 180 cycles per minute, with one full expansion/contraction per beat. Sparkle birth rates are 2, 5, 10, and 18 per second, with smooth fades and stable backgrounds. Earlier views and the launch default stay unchanged.
- Android system Back (button or gesture), Escape, and controller Back go up one level: close settings first, then return from the game to the same home catalog position, saving its state. At home, Back stays at home. The in-app back arrow also returns to the catalog.
- Keyboard: up/down selects a card, left/right changes presentation, Enter opens, H/F1 opens settings, and 1/2/3 or Tab selects the sorting tab.
- Standard gamepad: D-pad, bottom face button to open, right face button to go back, Start for settings, and shoulder buttons to select sorting tabs. Physical controller verification is pending.

The gear screen also shows a **Games wide** mockup with choices **1–8** and **3** selected. The gallery automatically fits columns to the window. A persistent manual override remains future roadmap work.

Settings, sound, and intensity persistence is deferred until after the first five games. Current builds keep settings only within the running session and ignore earlier sensory-preference files. Game saves are implemented; native screen-reader integration is still pending. There is no audio, haptic output, networking, advertising, or gameplay telemetry in the menu.

Verification: pure-Go rules/navigation/storage tests pass, including the race detector. Android and WebAssembly build successfully; all five games were exercised on the Pixel 10 Pro XL, including Merge move/undo, the earlier Territory reinforcement input, Linear human/computer moves, Back/pause, and persistence across process restart. Evidence is in `reports/five-games/`. The subsequent layout/control revision also passes rules, geometry, color, and save-migration tests with the race detector. It is installed on the test phone; the shared header, stacked Merge setup, and Territory opponent/shuffle previews were visually checked in `reports/game-refinements/`. Territory now uses real-time movement; dedicated tests cover immediate dispatch, immutable orders, arrival combat, neutral starts, complete border coverage, and mid-flight save continuity. Android debug APK size is about 4.79 MB. Linux still needs X11 development headers. Physical controllers, native screen readers, all screen sizes, longer playtests, and sustained performance remain release work.

## Playing the games

- **Merge:** tap a vertically stacked 4×4, 5×5, or 6×6 choice to start immediately, without setup Start/Back buttons. Tile colors follow a continuous exponent spectrum, with distinct colors per value and contrasting numbers; wireframe uses distinct grays. Swipe or drag to move, or use keyboard arrows/D-pad. There are no on-screen directional arrow buttons. Tiles slide over 200 ms; rapid inputs queue rather than cutting off movement. This feedback works at every gameplay intensity, while still gallery views remain frozen. Reach 2,048 at every size; continue afterward. Undo restores the move and random spawn. Switch between numbers and power-of-two dot counts.
- **Snake:** choose a speed, then give a direction or press Play. Turn with screen swipes or keyboard arrows/D-pad; there are no touch arrow buttons. Food grows the snake; walls and the body end the round.
- **Territory:** choose one to three opponents and tap an organic map preview to start. Each player begins with one territory and ten units; the rest are neutral. Swipe/drag from your source to an adjacent destination, or tap the source then destination, to send all but one unit immediately on release. The source count drops at dispatch; committed forces travel at a fixed speed and cannot be recalled or redirected. Friendly arrivals reinforce and hostile arrivals resolve dice combat. All sides play simultaneously, with one unit produced per owned territory every three seconds. These initial rates do not depend on intensity. High-contrast ownership dots contain smaller live counts; shapes reinforce ownership colors. Friendly borders are teal, hostile borders bold red, neutral borders gold, and coasts white; wireframe preserves monochrome with different line weights. Pause/Back/backgrounding stop simulation, with no offline catch-up. Older saves keep their maps and armies when converted to these real-time rules.

- **Linear:** play against the computer. Local two-player play is deferred to the future PvP roadmap; existing two-player saves keep their board and continue against the computer. Tap a column, or select it with left/right and confirm. The landing outline shows the next drop. Replays alternate the starting side.
- **Bounce:** choose a speed and press Play to serve. Swipe/drag vertically anywhere on the app screen to move the paddle relatively, use up/down, or hold the D-pad. First to five wins; each point waits for a deliberate serve.
- **Flow:** tap a piece to rotate it clockwise and connect the entire 5×5 network to its central source, with no loose ends. Filled nodes mark connected pieces. Arrows/D-pad move the cursor and Enter/confirm rotates. Replay restores the same puzzle; New creates another.
- **Caliban:** Play starts a twelve-lane tube shooter. Drag horizontally anywhere to move around the rim (one screen width spans twelve lanes), tap an arena lane, or use left/right/D-pad; firing is automatic. Each enemy reaching the rim costs one of three lives. Next advances after a cleared wave.
- **Bloom:** edit a wrapping 24×24 Life grid while paused. Tap toggles a cell; dragging paints or erases according to the first cell. Arrows/D-pad move the cursor and Enter/confirm toggles it. Play runs, Step advances one generation, the rate control cycles 2/6/12 generations per second, and Clear asks for confirmation. Patterns / P / controller right shoulder opens a paused picker with Glider, Blinker, Toad, Beacon, Block, and Pulsar. Choose an object and grid position, then Place/confirm or Cancel/Back. Stamps wrap at edges and preserve existing live cells. Gallery previews cycle captured examples of these patterns evolving under the actual simulation. There is no score or required ending.
- **Echo:** watch the numbered, shaped pads, then repeat their sequence by tapping or using arrows/D-pad and Enter/confirm. Each success adds one cue, up to 32. Retry shows the same sequence again. Sound is unnecessary; audio remains future work.
- **Brick:** Play serves; swipe/drag horizontally anywhere or use left/right/D-pad to move the paddle. Three lives and three brick layouts; each lost ball waits for another serve. Next advances after clearing a board.
- **Planets:** select one of three system previews. Tap a friendly body then any destination, or swipe between them; arrows/D-pad and Enter/confirm also select bodies. An order sends all but one unit immediately and cannot be recalled. Fleets travel at constant speed toward their moving destination. In new matches, orbits move but production and opponents wait for the first valid player dispatch. After that, every owned body produces one unit per three seconds; opposing units cancel one-for-one on arrival. Opponent decision intervals decrease from six to two seconds over three minutes of active play, independently of intensity. Timing persists without paused/offline catch-up; older matches retain their two-second cadence. Systems two and three include capturable moons. Owner numbers supplement color. Next opens the next system after victory; saved matches resume paused without offline catch-up.
- **Drift** (provisional name): Play starts a wrapping space shooter with automatic fire. Drag anywhere to steer and thrust; release to coast. Left/right turns, up thrusts, down brakes, and Enter or the Thrust/Coast button toggles thrust. Break rocks into smaller pieces through three waves with three lives; Next advances after a clear.
- **Stack:** a 10×20 falling-block puzzle with seven shapes and shuffled bags. Swipe left/right to move, up or tap the board to rotate, and down to descend one row. Arrows/D-pad offer the same moves; Enter rotates. Drop places the current piece immediately; the landing outline shows where. Choose Slow/Medium/Fast gravity independently of intensity. Clear 40 rows; a blocked spawn ends the round. The next shape appears below the board.
- **Deduction:** a 9×9 Sudoku with a uniquely solvable generated puzzle, aiming for 36 clues. Tap a cell then a digit below the board; keyboard arrows and 1–9 enter numbers, while Enter/confirm cycles a cell through digits and blank. Clues are fixed, conflicts receive crossed marks, and Undo/Erase support correction. Notes and hints are not included in this first version.
- **Bubble Volley:** launch marked bubbles into a staggered grid, matching groups of at least three. Pieces disconnected from the ceiling fall away. Tap to aim/fire, or drag horizontally anywhere to adjust aim and release to fire; arrows aim and Enter/Fire launches. Clear the board before bubbles reach the bottom. Shapes supplement color, and the next bubble is visible.
- **Wave:** move horizontally against descending enemy formations. Drag anywhere, tap a board position, or use left/right/D-pad. Firing is automatic. Three lives and three waves; Next advances after a cleared formation.
- **Crossing:** hop across three road lanes and ride logs through five water lanes to reach three marked destinations. Swipe, tap toward the desired direction, or use arrows/D-pad. Cars, water and leaving the river's sides cost a life. Three lives and three levels; Next advances after reaching all destinations. Hazards pause with the game.
- **Shift:** a solvable 4×4 sliding puzzle. Tap a tile next to the empty cell, or use a swipe/arrows/D-pad to move the empty space in that direction. Arrange 1–15 in order with the blank last. Undo reverses one move, Replay restores the same scramble, and New requests a fresh one.
- **Pachinko** — Choose one of seven boards. Tap to drop or drag across the playfield to aim and release. Arrows or D-pad aim, Enter or Drop releases a ball. The dotted line shows the first possible contact. Watch for a train that carries the next ball, a tipping balance and a turtle whose tram lifts the bridge. All seven boards work at every intensity.
- **Connect 3** — Swipe between neighbors or tap two adjacent icons to line up three or more. Arrows or D-pad move the cursor and Enter selects. Lines clear together, then pieces fall and refill. Try the Neon, Orchard, Reef and Ink samples or cycle them with N or controller X. Changing art leaves the puzzle intact.
- **Chess and Checkers difficulty** — Pick Beginner, Easy, Medium, Hard or Expert. Both computers share the selected level when watching a game. Tap Easier or Harder during play, or use N or V. The game saves the level with your position. On setup, left and right change the selection, up and down switch rows, and Enter starts.
- **Chess** — Choose 0 to watch the computers, 1 to play White against Blunder, or 2 to share the device. Tap a piece and a marked destination, or use arrows or D-pad and confirm. White starts. Castle by moving the king two squares. Choose a piece when a pawn reaches the back rank. Threefold repetition and the fifty-move rule trigger automatic draws.
- **Checkers** — Use the same player counts and controls. Marcher plays the computer turns. Red starts. In this 8×8 game, men move and jump diagonally forward. Take a jump whenever one is available and keep jumping with the same piece until done. Crowning ends the turn. Kings can also move and jump backward. Threefold repetition or 40 moves per side without a capture or a man moving ends in a draw.

Both games have an optional **Sound** button, also available with V or left-stick click. Effects start off each launch. The two games share the switch for the session. They remain playable in silence. The [sound library](sounds/README.md) lists the four bundled samples and their sources.

Earlier six-game verification: deterministic rules, long-running simulations, save compatibility and race-detector checks pass. Browser smoke checks open all six and exercise Flow rotation, Bloom edit/step, timed play, system selection and save persistence across reload; screenshots and results are in `reports/new-games/`. Phone testing remains deferred. Initial speeds, layouts, and conquest balance are deliberately small first versions and still need playtesting.

The seven further games also pass rules/save/race checks and browser interaction/reload tests (`reports/seven-games/`). Android and WebAssembly builds succeed; the APK is about 4.92 MB. Older five- and eleven-game saves remain compatible. Build 104 added targeted phone checks. Physical controllers, broader accessibility and hands-on balance checks remain pending. The Planets start/reaction, Caliban drag-anywhere, and Bloom pattern refinements also pass focused rule/save/race and browser interaction checks (reports/game-refinements-2/), including cancellation, wrapped placement, delayed opponents and restart continuity. Their Android/WebAssembly builds pass; that build’s APK is about 4.93 MB. Build 104 also verified the first fleet, lane seam and wrapped placement on the Pixel 4a.

Game controls: **Space / controller Y** pauses or resumes, **R** requests a new game with confirmation, **U** undoes Merge, **S** changes Merge symbols. For games added after the original five, **N / controller X** activates the third footer action (Thrust, Drop, Undo, Fire, Replay, Step, Retry or Next); **V / left-stick click** activates the fourth (rate, Erase or Replay); **right-stick click** requests New/Clear with confirmation. Touch controls are visible below the board. Back and opening settings pause games; timed games resume deliberately. Bloom opens paused for editing. The Android foreground view keeps the display awake during play.

Game state and local play counts are saved privately on the device: Android app files, the desktop user config directory under `stmpck`, or browser local storage. Native saves use atomic replacement and a validated previous-save backup. Game progress is separate from sensory settings; those settings still start fresh each launch. No audio output or network access is required.

The ⚙️ settings screen is currently a **mockup**: its switches only preview on/off positions and neither apply nor save preferences. It previews disabling menu animations, all audio, haptics, and decorative effects. Working app-wide overrides are tracked in the [settings roadmap](ROADMAP.md#12-implement-settings-overrides); persistence stays scheduled after the first five games.

The planned [shared audio suite](ROADMAP.md#11-build-the-shared-audio-output-suite) will use recognizable action, success, and failure riffs across the app, with more ornamentation at higher intensity. Each game will have its own music whose pace and arrangement follow intensity. Effects and music remain independently controllable and off by default; implementation is still pending.

## Android device setup and debug deployment

**Required before completing any game addition/update or deploying it:** follow the [preview methodology and deployment gate](docs/previews.md#required-game-update-and-deployment-gate). Regenerate changed captures, review affected stills/animations and intensity behavior, pass asset tests and build validation for the intended target, and record the review in the mapped plan and journal. Include regenerated PNGs and their manifest with the code. Existing previews may be reused only when they remain accurate and pass validation. This applies to test-phone installs and eventual store releases; deploy the artifact built from the validated revision. Missing, stale, corrupt, misleading or unreviewed previews block deployment. Build-time freshness checks do not replace visual review.

The first phone deployment is complete and recorded in the [foundation roadmap](ROADMAP.md#2-choose-the-first-release-target). The development app is **STMPCK (dev)**, package `dev.cjtrowbridge.stmpck.debug`. Its manifest requests no permissions. This is a debug build for testing, not a store release.

Initialize the two [offline opponent engines](internal/opponent/README.md) before building with `git submodule update --init third_party/blunder third_party/marcher`. No extra engine download is needed to play.

Linux desktop audio builds need pkg-config and ALSA development headers (Debian packages `pkg-config` and `libasound2-dev`). Local pinned prerequisites are under ignored `.tools/`: Go 1.26.4, Android SDK API 35, Build-Tools 35.0.0, and NDK 27.2.12479018. The Java toolchain and ADB are canonically the open-source Debian packages `openjdk-21-jdk-headless` and `adb` (installed by the operator, e.g. `sudo apt-get install -y openjdk-21-jdk-headless adb`); OpenJDK 21 is the pinned major because it is the last release whose `javac` accepts `-source 8 -target 8`, and the setup helper reports a mismatching major as fatal. On a fresh Linux/amd64 host, `python3 scripts/setup_android.py` installs the pinned SDK/NDK archives (checksum-verified, license files preserved, symlinks intact) after checking the selected JDK and `adb`, printing the exact apt remedy and exiting non-zero until prerequisites are available. Setup and packaging both select the JDK containing the resolved `javac` on `PATH` (the existing `.tools/jdk` is a fallback only when no compiler is on `PATH`), check `java` and `javac` major 21 plus sibling `jar`/`keytool`, and package with that same JDK. These checks validate executables, not package provenance. It never runs `sudo` itself.

Enable USB debugging, connect and unlock the test phone, approve its authorization prompt, and verify `adb devices -l` reports `device`. Missing USB permissions may require the Debian udev rules from the `android-sdk-platform-tools-common` package followed by reconnecting the phone. See the [official ADB setup documentation](https://developer.android.com/tools/adb).

**Canonical development launch:** in VS Code Run and Debug, select **STMPCK: Launch on test phone** and press F5 (or Run Without Debugging). `.vscode/launch.json` builds the current code, installs the debug APK on the authorized test phone, and opens the app. This launches the app; it does not attach a Go debugger. Connect and unlock the phone first.

The equivalent terminal command is `python3 scripts/build.py --verify --launch-android` (`python` on Windows). Launch stops if this build fails to produce the Android APK; failures for other targets are reported without blocking a successful Android deployment. With multiple authorized devices, use the explicit serial option in the manual deployment command below.

For separate build and deployment steps:

```bash
python scripts/build.py --verify
python scripts/deploy_android.py
```

The no-flag build includes Android when prerequisites are available. Its artifact is `releases/android/arm64/app/latest.apk`. The full matrix currently reports failure for Linux because this host lacks X11 development headers, even when Android and WebAssembly succeed; inspect each target's result.

After changing game rules or rendering, regenerate gallery images with `python scripts/build.py --generate-previews` and follow [the preview review checklist](docs/previews.md). This development command needs local Firefox; ordinary builds use the checked-in images and reject stale assets. The original turn-based Robinson draft passed a Pixel 4a offline playthrough. Local browser checks show warm default-menu median frame time improving from about 83 ms to 17 ms; device memory and battery measurements remain open.

The deployment helper requires one authorized device, or an explicit `--serial` when multiple devices are connected. It preserves app data on reinstall and verifies that the app process/activity launches. Retain `.tools/android-debug.keystore` to sign subsequent updates with the same development key. Store publishing and release signing are not configured.

Emoji labels are bundled locally from Twemoji; see the [asset attribution](internal/app/emoji/ATTRIBUTION.md).

## Imported tooling

This repository was initialized from `cjtrowbridge/ebe-boilerplate` at commit `e741e1c22bb329698fc3235c3f78710e26dcaa10`. Its `agentic-pipelines/` dependency is a Git submodule of [cjtrowbridge/agentic-pipelines](https://github.com/cjtrowbridge/agentic-pipelines), pinned by the parent repository. Initialize it after cloning with `git submodule update --init --recursive` (or clone with `--recurse-submodules`). Framework edits are committed and pushed inside the submodule first; then commit the updated submodule pointer in STMPCK. VS Code can show each repository separately in Source Control.

`agentic-pipelines/`, `pipeline.yaml`, and `api.sample.yaml` are optional development scaffolding. They are not app features or prerequisites for building, testing, or playing STMPCK. Inference endpoints are used only when the operator explicitly requests that operation.

### Embedding STMPCK

Apparat imports the Go package `ebe-boilerplate/surface` from a pinned revision. Pass a host-owned save directory to `surface.New`. The host supplies the viewport and gallery navigation. The standalone app keeps its own save directory and Android updater. Both use the same catalog and setup screens, including Resume and New game choices. Bubble Volley retains the original Cluster game ID and saves.
