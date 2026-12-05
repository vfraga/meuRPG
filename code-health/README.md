# Code-health report

Measured on the fork's `main` at 617cb44 (2026-12-05).
Every table names the script that made it and the file holding its raw output.
Run each script from the repository root: `bash code-health/<script>`.
Report only: no tracked file outside `code-health/` changed.

## A. What the lines are

Script: `A-lines.sh` (per-file list in `A-files.tsv`). Output: `A-lines.out`.
Each tracked file goes to the first kind that matches; lines are `wc -l`.

| kind | files | lines | share |
|---|---:|---:|---:|
| Go tests | 1,460 | 402,224 | 20.2% |
| web specs | 1,212 | 262,346 | 13.2% |
| Go hand-written non-test | 788 | 245,206 | 12.3% |
| web app TypeScript | 1,579 | 235,018 | 11.8% |
| Go generated | 103 | 221,399 | 11.1% |
| Go test fixtures (testdata) | 451 | 168,535 | 8.5% |
| web generated TS (`web/src/gen`) | 41 | 97,252 | 4.9% |
| rules content data | 84 | 76,419 | 3.8% |
| styles (.scss) | 509 | 69,831 | 3.5% |
| e2e | 208 | 58,133 | 2.9% |
| templates (.html) | 359 | 40,111 | 2.0% |
| .proto | 41 | 35,517 | 1.8% |
| docs (.md) | 121 | 30,669 | 1.5% |
| lockfiles | 4 | 12,783 | 0.6% |
| anything else | 104 | 11,640 | 0.6% |
| SQL migrations | 328 | 9,170 | 0.5% |
| SQL queries (sqlc input) | 16 | 6,073 | 0.3% |
| scripts | 42 | 4,849 | 0.2% |
| **total** | 7,450 | 1,987,175 | 100% |

Generated code (Go, TS) is 318,651 lines (16.0%); test fixtures and rules data another 244,954 (12.3%).

## B. Complexity outside the gates

Scripts: `B-go.sh` (output `B-go.out`, raw `B-go-gocyclo-*.txt`, `B-go-gocognit-*.txt`) and `B-eslint.sh` (output `B-eslint.out`, raw `B-templates-10.json`, `B-templates-20.json`, `B-e2e.json`, `B-ciscripts.json`).

| set | tool, limit | over | 16-20 | 21-30 | 31-50 | over 50 |
|---|---|---:|---:|---:|---:|---:|
| Go tests (1,449 files) | gocyclo v0.6.0, 15 | 909 | 437 | 322 | 121 | 29 |
| Go tests | gocognit v1.2.0, 15 | 1,242 | 538 | 420 | 209 | 75 |
| Go non-test (787 files) | gocyclo, 15 | 0 | 0 | 0 | 0 | 0 |
| Go non-test | gocognit, 15 | 0 | 0 | 0 | 0 | 0 |
| templates (359) | cyclomatic-complexity, 10 | 137 templates | 29 | 26 | 18 | 6 |
| templates | cyclomatic-complexity, 20 | 50 templates | – | 26 | 18 | 6 |
| e2e (185 files) | complexity 15 | 3 | 1 | 1 | 0 | 1 |
| e2e | max-depth 4 | 0 | | | | |
| CI scripts (14 `.mjs`) | complexity 15, no config | 5 | 3 | 0 | 2 | 0 |

A template's score is the highest the rule reports in it (the rule reports each node past the limit: 1,599 reports at 10).
At 10, 58 more templates score 11-15.
The top 20 of each set, with file and line, are in `B-go.out` and `B-eslint.out`. The heads:

- Go tests, gocyclo: `TestMR040_ThePlayerTakesANewClass` 97 (characters/levelup_multiclass_test.go:54), `TestRollMinimumReachesOnlyWhoMayReadIt` 92, `TestMR010_ADungeonBecomesAMap` 91.
- Go tests, gocognit: `chkCases` 160 (rules/dungeon/check_test.go:278), `TestDeriveRules` 119, `TestRollMinimumReachesOnlyWhoMayReadIt` 114.
- templates: combat-view.html 88, character-editor.html 72, order-list.html 57, live-session.html 54, action-groups.html 53, cast-sheet.html 53.
- e2e: `auditLayout` 147 (e2e/tests/layout.ts:57), `withDefaultChoices` 22 (support.ts:555), `wildShapeScreens` 18.
- CI scripts: `mapDiff` 49 (flake-targets.mjs:240), `parseGo` 33 (flake.mjs:81), an arrow function 20, another 19, `main` 18.

## C. Long functions and files

Scripts: `C-funlen.sh` (golangci-lint v2.14.0, funlen alone, lines 80, statements off; output `C-funlen.out`, raw `C-funlen.json`) and `C-files.sh` (output `C-files.out`).

| Go functions | over 80 lines | over 150 | over 300 |
|---|---:|---:|---:|
| test | 349 | 48 | 2 |
| non-test | 1 | 0 | 0 |

From `C-funlen.out`, the longest tests: `TestAuthorizationMatrix` 583 lines (characters/authz_test.go:39), `chkCases` 539, `TestSessionWriteKeys` 290, `TestDeriveRules` 282, `TestWithRefusals` 276.
The one non-test function: `wireModules` 123 lines (cmd/api/main.go:579).

Files over 1,000 lines, by kind (count, lines in them), from `C-files.out`:

| kind | files | lines |
|---|---:|---:|
| Go generated | 38 | 196,543 |
| Go test fixtures | 94 | 134,342 |
| web generated TS | 24 | 89,923 |
| rules content data | 9 | 66,338 |
| Go tests | 39 | 52,496 |
| Go hand-written non-test | 29 | 39,227 |
| web specs | 19 | 33,885 |
| .proto | 7 | 23,768 |
| e2e | 2 | 19,857 |
| docs | 4 | 7,805 |
| SQL queries | 3 | 4,695 |
| templates | 1 | 1,239 |
| lockfiles | 2 | 11,812 |
| anything else (web/eslint-suppressions.json) | 1 | 2,460 |

No web app TypeScript file is over 1,000 lines.
The largest hand-written files: e2e/tests/a11y.spec.ts 18,289, proto/meurpg/play/v1/combat.proto 8,053, characters.proto 4,157, character-sheet.spec.ts 3,966, live-session.spec.ts 3,406 (the top 40 are in `C-files.out`).

## D. Duplication

Script: `D-dupl.sh` (golangci-lint v2.14.0, dupl alone, default threshold 150 tokens, non-test). Output `D-dupl.out`, raw `D-dupl.json`, groups `D-dupl.groups`.

15 instances in 7 clone groups, all in `internal/play`:

| lines | instances | where |
|---:|---:|---|
| 36 | 2 | held_stroke.go:271, held_indomitable.go:220 |
| 33 | 2 | combat_inspiration.go:107, combat_lucky.go:176 |
| 31 | 2 | combat_concentration.go:119, lasting_effects_save.go:156 |
| 28 | 2 | inspiration_outside.go:441, inspiration_lucky.go:30 |
| 25 | 3 | combat_move.go:1373 and :1440, combat_mount.go:36 |
| 21 | 2 | combat_apply_damage.go:83 and :412 |
| 18 | 2 | combat_resources.go:536 and :557 |

The web has no duplication tool installed (none in the three lockfiles): not measured.

## E. Dead code

Script: `E-deadcode.sh`. Output `E-deadcode.out`, raw `E-deadcode-go.txt`, `E-depcruise.json`.

- Go `deadcode`: skipped. The module graph names golang.org/x/tools v0.52.0, which is not in the module cache; `go run` with `GOPROXY=off` fails on the download.
- Web, dependency-cruiser 18.9.0 with `.dependency-cruiser.cjs` (specs and `src/gen` excluded), 1,579 modules: 12 orphans.
  - 9 are test helpers (8 `*-testing.ts` and `test-settle.ts`), all imported by specs; `test-providers.ts` is angular.json's test `providersFile`.
  - 2 are app modules only specs import: `core/resources/plain-text.ts` (3 specs), `shared/session-rail/rail-state.ts` (1 spec).
- Modules no app module imports, test helpers left out: 6, of which `main.ts` is the entry. The other 5 (`infusion-errors.ts`, `body-reasons.ts`, `plain-text.ts`, `spell-effect.ts`, `rail-state.ts`) are imported by 1 to 3 specs only.

## F. Suppressions and markers

Script: `F-markers.sh`. Output `F-markers.out`.

| marker | backend | web | e2e |
|---|---:|---:|---:|
| `//nolint` (as nolint-cap.sh counts) | 323 (cap 323; 116 in tests) | – | – |
| `eslint-disable` lines | – | 92 (+41 in `src/gen`) | 5 |
| ESLint suppressions file (reports) | – | 868 in 442 files | 108 in 35 files |
| skipped tests | 31 `t.Skip` | 0 | 0 |
| TODO / FIXME / XXX / HACK | 2 / 0 / 0 / 0 | 0 | 0 |

- `//nolint` by linter: gosec 225, mnd 17, nilerr 15, tparallel 12, wrapcheck 10, errorlint 10.
- web suppressions by rule: no-magic-numbers 439, prefer-on-push 368, no-output-native 29, no-explicit-any 13.
- e2e suppressions by rule: no-conditional-in-test 40, no-explicit-any 29, no-force-option 20.
- 15 of the 31 `t.Skip` are `set MEURPG_MEASURE=1 to measure`.
- The 4 web `.skip(` hits are a client method named `skip`; the one e2e `fixme` is a lint-config comment. Proper test skips: 0 in both.
- `.github/scripts`, `proto` and `docs`: no marker.

## G. Hotspots

Script: `G-hotspots.sh` (after `git fetch --shallow-since=2026-09-20 origin main`; the clone was shallow). Output `G-hotspots.out`.
698 commits in the window, oldest 2026-10-06.

All hand-written files, top 7: docs/product/rules.md and its pt-BR twin 164 each, stories.md and its twin 123 each, e2e/tests/a11y.spec.ts 114, combat.proto 98, CONTRIBUTING.md 85.

Code only, top 20, paths shortened (`G-hotspots.out` has them whole; cyclo/cognit = the file's largest Go score from B; `-` = not Go, or no function):

| commits | lines | cyclo | cognit | file |
|---:|---:|---:|---:|---|
| 114 | 18,289 | - | - | e2e/tests/a11y.spec.ts |
| 72 | 1,089 | 6 | 9 | backend/internal/play/combat_events.go |
| 71 | 1,139 | 5 | 5 | backend/internal/play/link/link.go |
| 62 | 2,092 | 13 | 14 | backend/internal/play/combat_log.go |
| 59 | 1,419 | 3 | 3 | backend/internal/rules/api.go |
| 52 | 498 | - | - | web/.../combat/combat-view.ts |
| 52 | 361 | - | - | backend/internal/leaktest/classify_test.go |
| 48 | 831 | 15 | 14 | backend/internal/play/combat_spells.go |
| 47 | 808 | 12 | 5 | backend/internal/play/play.go |
| 46 | 1,239 | - | - | web/.../combat/combat-view.html (template score 88) |
| 46 | 1,035 | 15 | 14 | backend/internal/play/combat_view.go |
| 46 | 956 | 14 | 14 | backend/internal/play/combat_undo.go |
| 45 | 1,159 | 15 | 19 | backend/internal/play/play_test.go |
| 42 | 3,966 | - | - | web/.../character-sheet/character-sheet.spec.ts |
| 42 | 3,406 | - | - | web/.../live-session/live-session.spec.ts |
| 42 | 1,150 | 11 | 13 | backend/internal/play/combat_write.go |
| 41 | 761 | - | - | web/.../live-session/live-session.html |
| 41 | 340 | - | - | web/.../live-session/live-session.ts |
| 40 | 1,551 | 8 | 14 | backend/internal/rules/content.go |
| 40 | 1,530 | 13 | 14 | backend/internal/characters/tablecontent.go |

## H. Tests beside code

Script: `H-tests.sh`. Output `H-tests.out`, per package `H-go-packages.tsv`, components `H-web-components.txt`, `H-web-nospec.txt`.

Go: 81 package directories, 245,198 code lines, 402,022 test lines (1.64 overall).
These leave out the `.go` files under `testdata/`, so they are a little under A's Go rows.
Packages by test:code ratio: no test 12, under 0.5: 5, 0.5-1: 24, 1-2: 32, 2 and over: 8.
Largest: play 108,667 code / 179,452 test (1.65), rules 42,788 / 53,303 (1.25), characters 27,087 / 46,212 (1.71), maps 21,076 / 30,558 (1.45).

Packages with code and no test file (12): play/link 1,449 lines, rules/srd51 632, maps/link 186, platform/sessiontell 146, then 8 under 140 lines (mostly test helpers: goldentest, choicetest, hinttest, slowtest, contenttest).

Web: 709 components (`.ts` with `@Component`). 436 have a spec of the same name, 72 are imported by another spec only, 201 by no spec.
A component no spec imports may still render inside its parent's spec: this counts imports, not coverage.

| area | components | same-name spec | other spec | none |
|---|---:|---:|---:|---:|
| pages/live-session | 264 | 180 | 23 | 61 |
| shared | 186 | 95 | 33 | 58 |
| pages/maps | 37 | 25 | 1 | 11 |
| pages/campaign-detail | 39 | 24 | 4 | 11 |
| pages/puzzles | 14 | 1 | 4 | 9 |
| pages/character-sheet | 35 | 25 | 1 | 9 |
| pages/content | 34 | 23 | 3 | 8 |
| pages/campaign-document | 10 | 3 | 0 | 7 |
| pages/level-up | 12 | 6 | 0 | 6 |
| pages/character-editor | 17 | 10 | 1 | 6 |
| 21 other areas (summed from `H-tests.out`) | 61 | 44 | 2 | 15 |

## Skipped measures

- Go dead code (`deadcode`): its module, golang.org/x/tools v0.52.0, needs a download.
- Web duplication: no tool installed.
- No command ran out of its 15-minute limit.
- G depends on the date it runs (`--since=60.days`): this run's window starts 2026-10-06.
