# Offline board opponents

The host owns rules, saves, turns, draws and promotion choices. The engine receives a position and returns one proposed move. No opening book, external process or online service is needed. One search may be outstanding per app. A pause, restart, exit or level change discards its result. A failed or illegal reply keeps the position available for retry. The gallery uses captured images and never starts a search.

| Level | Blunder depth | Marcher depth | Time target (ms) |
| --- | ---: | ---: | ---: |
| Beginner | 1 | 1 | 40 |
| Easy | 2 | 3 | 80 |
| Medium | 4 | 6 | 160 |
| Hard | 7 | 10 | 350 |
| Expert | 14 | 20 | 850 |

These are iterative search limits. Tactical extensions, timing checks and hardware affect actual work. Browser Chess also caps the target at 100 ms because Go shares the browser event loop. No player ratings are implied. Position history stays with the app, so the engine may miss a repetition coming from earlier play.

## Sources and reproducibility

Initialize the two upstream checkouts with `git submodule update --init third_party/blunder third_party/marcher`. Keep their [MIT notices](licenses.txt) with the app. The build embeds the notices. No change to upstream checkouts is required.

- [Blunder v8.5.5](https://github.com/deanmchris/blunder/tree/89230a74a966b3400610271eca49c4be241e94cd) is a local Go module. To avoid running its slider table search at startup, bundle the deterministic tables compressed with gzip. Run `go test ./internal/opponent -run TestBlunderTables -args -write-tables` after upgrading the submodule. Run the test again without the write flag to compare all entries. The search uses a 4 MiB transposition table.
- [Marcher](https://github.com/Stermere/Checkers-Engine/tree/1fa785edbe8003445163a63f00f04a4c0b77254b) builds through cgo on Linux and Android with its scalar network and an 8 MiB transposition table released after each move. The Android API 23 wrapper uses posix_memalign. When changing this pin, invalidate the Go build cache for the C include and update the browser files together.
- The browser embeds the upstream [scalar engine and loader](https://github.com/Stermere/Checkers-Engine/releases/tag/engine-latest) from marcher-wasm.tar.gz, SHA-256 `4f615f8a92be7c77c9acb2748bc5ad829b3a98a7a6b7c8a36425d1715e4eaf62`. The upstream tag moves. Verify the archive digest before extracting just the two marcher-scalar files into browser/. Each move uses a dedicated local worker, passing the bundled bytes to WebAssembly directly. The upstream browser build uses a 32 MiB transposition table. The worker terminates on reply, error or timeout.
- Native builds without cgo (Windows) use [wazero](https://github.com/tetratelabs/wazero) v1.12.0 with the same scalar WebAssembly binary. Only the clock, heap growth and Emscripten glue imports are provided. No filesystem or network access is provided. The compiled module is retained for the process, with a fresh instance per move. Update the [notice and license](wazero.txt) with the dependency and check this path with `CGO_ENABLED=0 go test ./internal/opponent`.
