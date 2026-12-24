# Performance budgets

The server is small (see [Operations](operations/README.md#what-runs-where) for its CPU, memory and `GOMEMLIMIT`), so the work that can grow with user input has a budget in code.
This page lists each budget and where it is set, then the commands that measure the expensive paths.
Timings depend on the machine, so measure on yours with the commands below; the one section with numbers ([Table content at its limits](#table-content-at-its-limits)) says which machine they come from.
How the deployed numbers add up against the memory limit is in [Operations](architecture/maps/fog.md#per-player-image-tiles).

## Budgets the code enforces

| Budget | Value | Set in |
| --- | --- | --- |
| Uploaded image file | 10 MiB, before and after re-encoding | `images.MaxBytes`, `backend/internal/maps/images/images.go` |
| Uploaded image size | 8,192 px per side and 40 megapixels | `images.MaxSide`, `images.MaxPixels` |
| Decode memory of an upload | 256 MiB estimated; more is refused as `DIMENSIONS` | `maxDecodeBytes` in `images.go` |
| Decode, resize and crop of a model answer | 178 MiB | `maxFitBytes` in `images.go` |
| Image processing slot | One image decoded at a time on the server | `processing` in `backend/internal/maps` |
| Generated images | One call to the model at a time; an answer of at most 8 MiB | `maxGenerating` in `imagegen.go`; `maxResponseBytes` in `images/gen/gemini.go` |
| Fog tile size | 16 x 16 squares | `tileSquares` in `backend/internal/maps/tiles.go` |
| Working copy of a fogged map image | Long side capped at 2,048 px; two maps at once, least recently used first | `workingMaxSide`, `workingCopies` |
| Finished-tile cache | 32 MiB of PNG bytes, counted in bytes | `tileCacheBytes` |
| Image refused for a tile | Decoding would take more than 192 MiB (answered `503`) | `decodeLimit` |
| One render at a time | A request waits 8 s for its turn, then gets `503` with `Retry-After`; a user's cache misses are also rate limited | `renderWait`, `retryAfterSeconds`, `tileRenderer.gate` |
| Compiled fog scenes | 8 scenes, 56 viewers' views each (at most about 35 MB of views on 200 x 400 grids) | `litCacheSize`, `viewsPerScene` in `maps/fog.go` |
| Live table contents | 8 contents and 24 MiB of stored data; the newest always stays | `maxLiveContents`, `maxLiveBytes` in `backend/internal/characters/tablesource.go` |
| Table-content entries | 1,000 per campaign, 64 KiB each | `rules.MaxOverlayEntries`, `characters.MaxTableEntryBytes` |
| Option switches in one call | 1,400 (the SRD's 358 options and 1,000 table entries, with room) | `MaxOptionSwitches` in `backend/internal/characters/tableswitches.go` |
| Table-content pack | 3 MiB of proto JSON | `MaxPackBytes` in `backend/internal/characters/tablecontent_pack.go` |
| Content catalogs | 8, holding their content weakly | `maxCatalogs` in `backend/internal/characters/contentsource.go` |
| Generated-image requests kept alive | 5 | `maxPendingRequests` in `backend/internal/maps/imagegen.go` |
| One table overlay | 6,000 effects, 500 distinct formulas and 100 KiB of their text, 60 traits per race, 20 effects per feature | `MaxOverlayEffects`, `MaxOverlayFormulas`, `MaxOverlayFormulaBytes`, `MaxTraits`, `MaxFeatureEffects` in `backend/internal/rules/overlay_budget.go` |
| One formula | 1,024 bytes and 256 syntax nodes | `MaxSourceBytes`, `MaxNodes` in `backend/internal/rules/formula/formula.go` |
| Database pool | 10 connections in production | `defaultMaxConns` in `backend/internal/platform/db/db.go` |
| Dungeon size | 15 to 199 wide, 15 to 399 high | `Options` in `backend/internal/rules/dungeon/options.go` |
| Web initial bundle | 510 kB raw (warning from 505 kB); sent as brotli or gzip | `web/angular.json`; see [CI](ci.md#the-web-bundle-budget) and [Served compressed](#served-compressed) |

Request rate limits and per-account caps are in [Architecture](architecture/api.md#abuse-limits).
Nothing the tile and scene caches hold is stored on disk or in the database: a restart empties them and they rebuild themselves.

## Served compressed

The players are on phones, so the JS and CSS go out compressed.
`npm run build` writes a `.br` (brotli, quality 11) and a `.gz` (gzip, level 9) copy of every `.js` and `.css` file next to it, keeping a copy only when it is smaller.
The server (`backend/internal/platform/httpserver/static.go`) picks `.br`, then `.gz`, then the plain file from `Accept-Encoding` (a coding with `q=0` is refused).
It sets `Content-Encoding` and `Vary: Accept-Encoding`, keeps the content type of the original file and its cache headers, and never encodes `index.html` or the fallback for an app route.
The 510 kB budget bounds what the browser parses; the download is the compressed size.

## Table content at its limits

A campaign holds at most 1,000 table entries and 6,000 effects (the distinct formulas stay at 500).
The numbers below were measured on 4 vCPUs of an Intel Xeon at 2.1 GHz (`GOMAXPROCS` 4, 16 GiB), Go 1.27, without `-race`, with the commands in the last table of this page (the benchmarks with `-benchtime 2s -count 5`, the median of the five; the live source and the budget test as the median or range of three runs).
The "Kept by the content" columns are the content's own heap with the overlay still alive in both readings, so what the content shares with the overlay (strings and slices) is not counted; a cached content keeps a little more once its overlay is dropped (read with the overlay dropped before the second reading: 2.2 MB at 300 entries, 5.9 MB at 1,000, 8.2 MB at 2,000 effects, 15.4 MB at 6,000, 16.2 MB at 6,000 with 480 formulas).
The live-source table ("One cached content keeps") is the production figure, because there the overlay is dropped as in the cache.
The tables are built like a large table's books: mostly spells, then subclasses with features, subraces, races, feats, backgrounds and a few classes, every name and number different.

`Content.With` (the cost of a content cache miss), by entries, with the effects such a table has (about 1.5 effects an entry):

| Entries | Time | Allocated | Allocations | Kept by the content |
| --- | --- | --- | --- | --- |
| 300 | 15.4 ms | 4.4 MB | 67,800 | 1.9 MB |
| 450 (a table whose books come to that) | 17.9 ms | 5.8 MB | 82,200 | 2.5 MB |
| 600 | 19.5 ms | 6.7 MB | 96,900 | 3.0 MB |
| 800 | 23.7 ms | 8.7 MB | 116,600 | 4.0 MB |
| 1,000 | 27.1 ms | 11.2 MB | 137,600 | 5.0 MB |

The cost is a fixed 10 ms and 1.5 MB (the intercept of the five sizes, the SRD clone included) plus about 17 microseconds and 10 KB an entry, so it grows with the entries, not faster.
The realistic 300-entry table of `BenchmarkWith` takes 18.6 ms and 4.7 MB on this machine: inside the 25 ms the design budgeted, over its 4 MB.

At 1,000 entries, by effects:

| Effects | Distinct formulas | Time | Allocated | Allocations | Kept by the content |
| --- | --- | --- | --- | --- | --- |
| 2,000 | 100 | 46.4 ms | 20.2 MB | 223,900 | 7.3 MB |
| 4,000 | 100 | 55.3 ms | 28.1 MB | 330,200 | 10.9 MB |
| 6,000 | 100 | 61.2 ms | 35.9 MB | 436,600 | 14.5 MB |
| 6,000 | 480 | 92.1 ms | 52.7 MB | 532,600 | 15.3 MB |

A plain effect costs about 4 microseconds and 4 KB; what costs most is a distinct formula, about 80 microseconds and 44 KB each to compile.
`TestWithAtTheBudgets` (6,000 effects of 300 entries with 500 distinct formulas) takes about 58 ms (56 to 58 ms over three runs of `MEURPG_MEASURE=1 go test ./internal/rules -run TestWithAtTheBudgets -v`) and keeps 12 MB, the content's own heap with the overlay alive (its limit is 16 MB).

The live source (through the database) for a campaign:

| Entries | Miss (read, decode, `With`) | Hit | One cached content keeps |
| --- | --- | --- | --- |
| 300 | 15 ms | 0.07 ms | 1.8 MB |
| 450 | 18 ms | 0.08 ms | 2.5 MB |
| 1,000 | 37 ms | 0.08 ms | 4.7 MB |
| 1,000, 6,000 effects | 88 ms | 0.12 ms | 13.5 MB |

A revision bump (any write or switch) makes the next read a miss; the old content stays until it is the least recently used.
The cache keeps at most 8 contents: 8 times 13.5 MB is about 108 MB, 26% of the 400 MiB `GOMEMLIMIT`, and 8 contents of the heaviest table measured, 6,000 effects with 480 distinct formulas at the 16.2 MB read with the overlay dropped, come to about 130 MB, 31%; the 24 MiB of stored data (`maxLiveBytes`) is not reached by 1,000 entries of 1 to 1.3 MiB and holds back a table of long texts.

What a person waits for, with that content cached:

| Entries | Sheet read | Level-up options | "Magias" (every page of 400) | "Magias" (first page of 100) |
| --- | --- | --- | --- | --- |
| 300 | 4.8 ms | 6.3 ms | 7.5 ms (2 pages) | 2.9 ms |
| 450 | 4.6 ms | 6.7 ms | 6.7 ms (2 pages) | 2.7 ms |
| 1,000 | 4.4 ms | 6.3 ms | 11.2 ms (3 pages) | 2.8 ms |
| 1,000, 6,000 effects | 5.3 ms | 7.6 ms | 10.6 ms (3 pages) | 2.7 ms |

A sheet read walks the character's effects, not the table's, so it does not grow with the entries (about 2,300 allocations and 260 to 430 KiB).
The lists the master and the players read, at 1,000 entries: `ListTableEntries` 48 ms and 776 KiB (79 ms and 942 KiB with 6,000 effects), `ListContent` 6 ms and 143 KiB, `ListOptionSwitches` 7 ms and 58 KiB with its 1,358 options.
The largest request the server takes is 4 MiB (the read limit of `ImportTableContent`, see [Request size limits](architecture/api.md#request-size-limits)) and a pack of 1,000 entries is 1.1 to 1.4 MiB of JSON.

`SetOptionSwitches` with the database, a campaign of 1,000 entries (switching the keys off, then on):

| Keys in the call | Off | On | Answer |
| --- | --- | --- | --- |
| 450 (a book's worth) | 119 ms | 155 ms | 23 KiB |
| 700 | 164 ms | 178 ms | 34 KiB |
| 1,000 | 203 ms | 195 ms | 47 KiB |
| 1,358 (the whole campaign: 1,000 entries and 358 SRD options) | 189 ms | 189 ms | 64 KiB |

With 6,000 effects the same calls take 104, 233, 258 and 312 ms.
There is no grouping of entries by book, so switching a book off is the master choosing its keys, one call of at most 1,400.

A formula may have 1,024 bytes and 256 nodes, enough for a table class's 20-level table written as a sum of steps.
The biggest formula of each shape the limits take, compiled once when a content loads and evaluated on a sheet read:

| Shape | Limits of 256 bytes and 64 nodes | Limits of 1,024 bytes and 256 nodes |
| --- | --- | --- |
| Steps of a class table, longest class key | 191 bytes: 0.14 ms, 52 KB to compile; 1.0 microseconds to evaluate | 967 bytes: 0.41 ms, 105 KB; 3.0 microseconds |
| Steps with a one-letter key | 187 bytes: 0.20 ms, 68 KB; 1.9 microseconds | 804 bytes: 0.66 ms, 197 KB; 5.3 microseconds |
| Sum of ones (the most nodes) | 63 bytes: 0.14 ms, 58 KB; 0.2 microseconds | 255 bytes: 0.40 ms, 130 KB; 0.2 microseconds |
| Calls inside calls (the deepest tree) | 175 bytes: 0.21 ms, 80 KB; 3.2 microseconds | 687 bytes: 0.64 ms, 207 KB; 12.9 microseconds |
| Chain of conditions | 253 bytes: 0.21 ms, 70 KB; 0.6 microseconds | 995 bytes: 0.65 ms, 167 KB; 0.9 microseconds |

The nodes, not the bytes, bound the work (two bytes can be a node), so the limit of nodes rises with the bytes.
A formula compiles once per distinct text, so the text of a table has a budget too: 6,000 effects with formulas of about 950 bytes cost 78 ms and 27 MB of a `With` for 100 distinct formulas, and 310 ms and 106 MB for 500, so the distinct texts add up to at most 100 KiB.

## Time budgets the tests check

Some tests assert a time budget, but only with `MEURPG_MEASURE=1`, without `-race` and on a quiet machine: on a busy machine or in CI a clock test fails for nothing.

- Building a table overlay with `Content.With` at every budget stays under 100 ms (`TestWithAtTheBudgets`: 6,000 effects, 500 distinct formulas, 300 entries).
- The dungeon generator at its largest size and `PromptOf` in the worst case stay inside the budgets stated in `backend/internal/rules/dungeon` (`BenchmarkGenerate`, `BenchmarkWorst`, `BenchmarkPromptOf`).
- Fog vision for the 200 x 400 map has a budget in `backend/internal/rules/vision/bench_test.go`.

## Commands that measure

Run them from `backend/`, without `-race` (the detector multiplies time and memory). Tests that need a database take `MEURPG_TEST_DATABASE_URL`, see [Testing](testing.md#integration-tests).

| What | Command |
| --- | --- |
| The rules engine, one `Derive` (runs on every sheet read) | `go test ./internal/rules -run '^$' -bench Derive -benchmem` |
| Loading the SRD | `go test ./internal/rules -run '^$' -bench LoadSRD -benchmem` |
| A table overlay | `go test ./internal/rules -run '^$' -bench BenchmarkWith -benchmem` (`BenchmarkWithEntries` at 300 to 1,000 entries, `BenchmarkWithEffects` at 1,000 entries and 2,000 to 6,000 effects); memory: `MEURPG_MEASURE=1 go test ./internal/rules -run 'TestWithMemory' -v` (`TestWithMemoryByEntries`, `TestWithMemoryByEffects`); the live source, a sheet read, the spell list and the switches with the database: `MEURPG_MEASURE=1 go test ./internal/characters -run TestTableContentScale -v`; at the budgets: `MEURPG_MEASURE=1 go test ./internal/rules -run TestWithAtTheBudgets -v` |
| The biggest formulas the limits take, compile and evaluation | `go test ./internal/rules/formula -run '^$' -bench Worst -benchmem`; inside a `With`: `go test ./internal/rules -run '^$' -bench BigFormulas -benchmem` |
| Fog vision (cave, medium and largest maps, dark and lit) | `go test ./internal/rules/vision -run '^$' -bench . -benchmem` |
| A player's filtered map read, without the database | `go test -run '^$' -bench FilteredMap -benchmem ./internal/maps` |
| The whole `GetMap` with fog, with the database | `go test -run TestFogGetMapTiming -v ./internal/maps` |
| Memory of compiled scenes | `go test -run TestSceneMemory -v ./internal/maps` |
| Fog tiles: cold, warm, JPEG | `go test -run '^$' -bench Tile -benchmem ./internal/maps` |
| Tile memory and a request through the whole route | `MEURPG_MEASURE=1 go test -run 'TestTileMemory\|TestTileRequestTiming' -v ./internal/maps` |
| Dungeon generator, from 31 x 31 to 199 x 399, and the constructed worst cases | `go test ./internal/rules/dungeon -run '^$' -bench 'Generate\|Worst\|PromptOf' -benchmem` |
| Drawing a dungeon | `go test -run '^$' -bench Render ./internal/maps/dungeonimg` and `go test -run '^$' -bench DungeonImage -benchmem ./internal/maps` |
| The whole `CreateDungeonMap` call | `go test -run TestDungeonMapCreationTiming -v ./internal/maps` |
| The drawing sent to the image model, biggest map | `MEURPG_MEASURE=1 go test -run TestMeasureTheBiggestMap -v ./internal/maps/refimg ./internal/maps` and `go test -bench BiggestMap -benchmem ./internal/maps/refimg` |
| Image resizing and the worst-case crop | `MEURPG_MEASURE=1 go test -run 'TestShrinkMemory\|TestCropFitMemory' -v ./internal/maps/images` |
| Image generation answers | `MEURPG_MEASURE=1 go test -run TestMeasureMemory -v ./internal/maps/images/gen` |
| Treasure and encounter generators | `go test ./internal/rules -run '^$' -bench 'GenerateTreasure\|GenerateEncounter' -benchmem` |
| A full table over the public API | `make load-table` from the repository's root, [below](#a-full-table) |
| What counting a request's database use costs per statement | `go test ./internal/platform/db -run '^$' -bench Tracer -benchmem` |
| Puzzle maths | `go test ./internal/rules/puzzle -run '^$' -bench .` |

### A full table

`make load-table` plays a table against a stack of its own and prints what each procedure cost.
It needs the native CockroachDB (`make db-native-start`).
`DURATION` (30m) is how long the fight lasts and `SEED` (1) is the seed of the table and of the fight.
The seed fixes the characters' levels (the six are otherwise the same for every seed), the walls and starting squares of the map, the creatures, when each tab opens, the pauses and the picks.
The dice are the server's, so two runs with one seed are alike, not equal.
It is never run by CI.
On Linux the API has to resolve `idp.localhost` (systemd-resolved does it; otherwise add it to `/etc/hosts`).

The stack is `deploy/local/native.sh` on ports 8280 and 9290 with the database `meurpg_load`, stopped when the run ends.
The script drops and creates that database and its images first, so every run starts on the same data.
It runs with `GOMEMLIMIT=400MiB`, `GOMAXPROCS=2`, `LOG_LEVEL=info`, `RATE_LIMIT_MULTIPLIER=1`, `MAX_CAMPAIGNS_PER_USER=10` and seven invented accounts.
The driver (`backend/cmd/tableload`) signs them in, then makes over the public API a campaign, six SRD characters, six creatures, a map with a grid, walls and fog, the tokens and a session.
The driver refuses a `-base-url` whose host is not `localhost` or a loopback IP.

What is played:

- Each of the seven has two tabs, so there are 14 `WatchGameSession` streams.
  Each tab opens at its own moment within one heartbeat (25 s), drawn from the seed, so their heartbeats are out of phase; the fight starts when all are open, and that time is not part of `DURATION`. If they are not all open after a minute, the run ends with an error and its report.
- A tab makes the reads the live session page makes for its role: on open, after each hint and on a heartbeat that is ahead, with the page's debounces (vision 120 ms, the master's per-character vision 250 ms), its revision rule, and its one-in-the-air-plus-one-more for the Inspiration and the dark warning.
  The reads the panels make once on open are made once, and each copy of the combat read or patched in place reads again what follows it (turn options, contests, the log, the lasting effects, the player's gear, the surprise suggestion).
  The map picture and the fog tiles are downloaded once per URL and revision, as a browser's cache does.
  A stream that ends is opened again with the page's backoff.
  The table from hint to reads is `backend/cmd/tableload/internal/tabs/hints.go`; a new kind of hint fails a test until it has a row.
- A combat with everyone in it, on a map with fog and bright light, so the whole party sees; the initiatives are rolled over some seconds.
  Each turn starts from the master's read, the actor moves towards the closest foe and attacks or casts (a damage cantrip, a leveled damage spell or a heal), dashes or dodges when nobody is in reach, and ends the turn.
  The master shows the creatures to the party, plays them, applies the damage that waits, passes reactions, rolls concentration saves and, after each turn, brings back the hit points of anyone under half of them, the fallen included; a death save that is due is rolled if it comes.
  An opportunity offer is declined, and now and then taken; a taken one's damage is rolled and applied before anything else happens, and the master rolls it when the player who took it no longer sees the target.
  A roll that waits for the halfling's Lucky is answered at once, rolled again or kept as the seed says.
  If the master cannot end a turn either, the driver settles everything that waits and tries once more; each refusal is in the report.
  Now and then a player tries to end somebody else's turn and is refused.
- A turn lasts 20 to 40 s of thinking pauses drawn from the seed, whatever `DURATION` is: a shorter run draws the same pauses and picks, only fewer of them.

What it does not reproduce:

- The reads of single panels the page only makes when a panel is opened or used (the creatures' panels, the trap noticers, the move options the page reads by itself).
- Area spells.
- A hidden or background tab: every tab stays visible.
- Cloud Run holds the requests over its concurrency in front of the instance; the driver passes every request, streams included, through 50 slots of its own.
- Nothing enforces the 1 GiB of memory; the report says when the process passed it.
- The calls go over HTTP/1.1 on the same machine, with no network and no TLS.
- The database is a local CockroachDB, with its own speed.

The report:

- The rounds and turns played, the attacks, spells, dashes and dodges and the hit points brought back, the hints received, the streams opened again, the calls retried (`aborted` and `unavailable`, as the page does) and the refusals nobody planned, by reason.
- One row per procedure, or per pattern of a plain route: calls, refused or failed, p50 and p95 (nearest rank) of the server's `duration_ms` and of the client's, the database share (sum of `db_ms` over sum of `duration_ms`), `db_queries` per call and `tx_retries`.
  A client time starts when the call has its slot: the wait for a slot is in no column, it is on the `Slots` line.
- The server's numbers come from its `http request` lines, joined by `request_id`; [`db_queries`](architecture/logs.md#the-request-line) counts `BEGIN`, `COMMIT` and `ROLLBACK` too.
- The refusals by code and reason.
- The API process's resident memory, sampled each second: peak and median.
- The most streams open at once, the slots' peak (by streams and by calls), waits and how long every slot was taken, and the calls with no log line.
- `Budgets`: a line for each one broken: memory over 1 GiB, all 50 slots taken, more than 40 streams, or a request refused by a rate limit or a quota.

### The map editor in the browser

Painting on a big map must not freeze the screen: `PaintedLayers` (`web/src/app/core/maps/paint-layers.ts`) decodes the whole grid once per animation frame (`requestAnimationFrame`), not on every square the pointer crosses, and batches go to the server outside the drawing path (see [Architecture](architecture/maps/editor.md#the-map-editor)).
To measure it, write a Playwright test that creates the largest map the server accepts (200 x 400 squares), enters "Pintar", picks the wall and the 3 x 3 brush, and records the duration of each `requestAnimationFrame` while `page.mouse` drags across the map; a frame budget is 16.7 ms.
