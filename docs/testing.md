# Testing

Every acceptance criterion of a story becomes an automatic test, and a story is done only when its tests pass.
Tests run in layers, and none depends on an outside identity provider.
This page says what each layer proves, how to run it and what CI runs; the CI jobs themselves are in [CI](ci.md).

| Layer                     | Tool                                                   | Proves                                                                                                                                   |
| ------------------------- | ------------------------------------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------- |
| Unit                      | `go test`, case tables                                 | The `rules` maths and each business rule alone, with no database                                                                         |
| Characterization (golden) | `go test`, golden files under `testdata/`              | What a function answers, refuses and writes stays as reviewed                                                                            |
| Integration               | `go test` with `MEURPG_TEST_DATABASE_URL`              | Queries, migrations, the retry on error `40001`, who may do what                                                                         |
| Architecture              | `go test`, `backend/internal/archtest`                 | Module boundaries, no production import of the test dice, and the other conventions (it reads the source and the SQL files, no database) |
| Leak (RN-10)              | `go test` with a database, `backend/internal/leaktest` | What the master hid never reaches a player                                                                                               |
| Web unit                  | Vitest through `ng test`                               | Components and services                                                                                                                  |
| End to end                | Playwright in `e2e/`, against the local stack          | Acceptance criteria through the screen                                                                                                   |
| Accessibility             | axe in Playwright                                      | No serious or critical WCAG 2.1 A/AA violation on each main screen                                                                       |

## Go unit and characterization tests

`make test` runs `go test -race ./...` in `backend/`; tests that need a database skip without `MEURPG_TEST_DATABASE_URL`.
The `rules` packages are pure (no database, Docker or network) and are the fast loop for the engine:

```bash
cd backend
go test ./internal/rules/...                              # the engine, the SRD snapshot, the formulas
go test ./internal/rules -update                          # rewrite every golden of the package (testdata/golden/*.json) after an intentional change; review the diff
go test ./internal/rules/dungeon -update                  # changing the generator's output also requires bumping Version in types.go
```

Characterization tests pin what a function answers, refuses and writes, so that it can be split without changing it (see [CI](ci.md#complexity-limits)); they sit next to the code in every module, with their golden files under `testdata/` (the sweeps of `rules/grid`, `vision`, `puzzle`, `combat` and `encounter` keep `testdata/*.sha256` hashes instead).
A failing one means the output changed, which is not necessarily wrong: read the diff, and if the change is intended, refresh the files with the package's `-update` flag.
Run a new golden test with `-count=5` once before committing it: a Go map's order is random, and a golden that depends on it fails only some of the time.
In `internal/play` the goldens are written with `UPDATE_GOLDEN=1 go test -run <name> ./internal/play`. `runGolden` plays each scenario on a fight of its own and compares the blocks by name; `wantGolden` compares one whole text; both live in `harness_test.go`, with `wantRefusal` for a refusal's code and exact message. A block prints `state unchanged` when the call left every printed table as it found it, so a refusal that writes nothing reads as one line. `testdata/turn_options.golden` prints the turn options of a hero and viewer whole once and the other scenarios as how they differ from it.
Golden files outside `internal/rules` are compared by `backend/internal/platform/goldentest` (`Compare`, `JSON`, `Names` for IDs, `MaskTimes`), and `go test ./internal/<pkg> -update` rewrites them: one flag for every package that uses it; read the diff.
Stored session events keep decoding as the code changes: `internal/play/testdata/events/<kind>/` holds one payload for each shape the code has written (today's, from the writer's type with every field set; hand-copied ones from other modules; older ones from the commit that first wrote the kind), and `TestStoredPayloadsDecode` reads each with the undo, the combat log, the highlights and the summary, with no database. A new kind of `session_event_kinds` fails `TestEveryEventKindHasAStoredPayload` until it has a fixture; `go test ./internal/play -run TestTodaysPayloads -update` writes today's.
`dbtest.QueryFaults` fails a sqlc query by name (`Arm`, or `ArmOnce(name, skip)` after skipping runs), so a test reaches a database-error path without a broken database; wrap the service pool's tracer with it.
Other pure suites: `rules/grid` and `rules/vision` (geometry, movement, cover, sight), `rules/puzzle` (the puzzle maths), `rules/encounter` (the party budget and the generator) and `rules/dungeon` (properties over many options; `DUNGEON_SWEEP=1` adds a sweep of thousands of combinations).
Fuzz targets exist for the formulas (`FuzzCompileFormula`), the dungeon options (`FuzzOptions`), the encounter generator (`FuzzGenerate`) and the treasure generator (`FuzzGenerateTreasure`).
CI does not run them, so run them when you touch that code:

```bash
go test ./internal/rules/formula -run '^$' -fuzz FuzzCompileFormula -fuzztime 30s
```

The content loaders refuse malformed content, and `TestSnapshot`, `TestReferences`, `TestNamesPT` and the `*PT` coverage tests fail when content is missing.
`TestRuleCoverageManifest` fails when a snapshot entry has no coverage row or a row is wrong.
See [Rules content](rules-content.md), and its section on [the manifest](rules-content.md#the-rule-coverage-manifest).

### The scenario runners

Three runners prove what a rule row changes, from scenarios written from the rule text before its data.
The item and sheet runners prove it on the sheet; the play runner proves it in a game.
The sheet and item scenarios are in `backend/internal/rules/testdata/scenarios/`, the play scenarios in `backend/internal/play/testdata/scenarios/`, one file per row.
They are frozen: a change to the data or the code never edits them.
The item and sheet runners need no database, and neither skips itself.
The play runner needs one (see [Integration tests](#integration-tests)).
A read a test does not know fails it.

#### The item runner

`TestItemScenarios` (`backend/internal/rules/itemscenarios_test.go`) proves what a magic item changes.
Its scenarios are in `items/`.
A file names the row, one of two fixed characters (an unarmored wizard, an armored fighter with a shield) and whether the item is attuned.
Its `expect` lists the reads the item must change, and `expect_inactive` lists the setups in which it must change none.
The test derives the character with and without the item and compares these reads:

| Read                                             | Taken from                                                                                 |
| ------------------------------------------------ | ------------------------------------------------------------------------------------------ |
| `armor_class`, `initiative`                      | `ArmorClass`, `Initiative`                                                                 |
| `saving_throw` (one ability or `all`)            | `SavingThrows[].Bonus`                                                                     |
| `skill` (one key or `all`)                       | `Skills[].Bonus`                                                                           |
| `passive` (perception, investigation or insight) | `PassivePerception`, `PassiveInvestigation`, `PassiveInsight`                              |
| `speed` (walk, fly, swim, climb or burrow)       | `SpeedWalkFt` to `SpeedBurrowFt`                                                           |
| `sense` (a key and `range_ft`)                   | `Senses[].RangeFt`: the sense is at that range or more with the item and absent without it |
| `hint`                                           | a `Hints` entry of the item with the read's target and mode (a `note` has no target)       |
| `resistance`, `condition_immunity`               | `Content.Resistances`, `Content.ConditionImmunities`                                       |

Without items, neither fixed character has a resistance, a condition immunity, a swim or climb speed, or darkvision.
Nor has it an advantage hint on Stealth, Perception, Investigation or all saving throws.
Every row must also fail without its data: the test repeats the check on `Content.WithoutEffectsOf(row)` and fails when the expectations still hold.
A row of `magic-items.tsv` that is `runs` or `part` for these items names `TestItemScenarios` as its proof.
The repeated-key walk guards these files too: a key repeated in any object, in any letter case, fails the parse.

#### The sheet runner

`TestSheetScenarios` (`backend/internal/rules/sheetscenarios_test.go`) proves what any rule row changes on a character's sheet.
Its scenarios are in `sheet/`.
`backend/internal/platform/scenariotest` parses them, and only tests import it.
A file has a `row`, then one scenario or a `cases` list of them.
A scenario has a `setup` and a `contrast`, and an `expect` unless its contrast says `"same": true`.
Its `rule`, `unread` and `notes` and the contrast's `why` are for people.

The setup holds SRD inputs, and the test builds a `rules.Build` from them alone.
A field it does not name takes its default: scores 15, 14, 13, 12, 10, 8 (Strength to Charisma), the acolyte background, fixed hit points.
A named `scores` gives all six abilities, `str` to `cha`.
A `scores` or `ability_bonuses` key outside them fails the parse.
A choice the setup does not name stays open.
Picks of a language or a tool go in `FeatureChoices` as `<owner>#language=<key>` and `<owner>#tool=<key>`.

The contrast names only the fields that differ.
A named field replaces the setup's whole, and `choices` is replaced key by key.
`null` removes a field.
A contrast key that is no setup or `choices` field, `null` included, fails the parse.
So does a contrast whose setup equals the case's.
Each side's build must pass `rules.Validate`, the check of a character the app can store.
A side it refuses fails the case with `Validate`'s field and reason, before the builds are compared.
A case whose two builds and level-up targets are equal fails, though their setups differ on paper.
An ability bonus of 0 and an owner with no pick count as absent there.
So does the order of the weapons, skills, expertise, cantrips and prepared spells, and the order of the marks and item bonuses across the gear they name.
The known spells keep their order: the Magical Secrets of a bard go to the off-list spells in the order of the list.
`"same": true` says every read is equal, and the scenario then has no `expect`.

The test derives both sides with `rules.Derive` and reads these:

| Read                                                   | Taken from                                                                                                       |
| ------------------------------------------------------ | ---------------------------------------------------------------------------------------------------------------- |
| `armor_class`, `initiative`, `hit_points_max`, `hover` | `ArmorClass`, `Initiative`, `HitPointsMax`, `Hover`                                                              |
| `ability_score`, `saving_throw`, `skill`               | `Abilities[].Score`, `SavingThrows[].Bonus`, `Skills[].Bonus` (`all` names each one)                             |
| `passive`, `speed`, `sense`                            | the passives, the speeds, `Senses[].RangeFt` (the largest)                                                       |
| `weapon_attack`, `weapon_damage`                       | every weapon line of `Attacks`, `melee` or `ranged`: `AttackBonus`, `DamageDice.Bonus`                           |
| `weapon`, `ammunition`                                 | one weapon line by key: its bonus, dice, flat damage, versatile dice and damage type; `AmmunitionKey`            |
| `damage_reduction`, `resistance`, `condition_immunity` | `DamageReductions[].Amount` by source and nonmagical; `Content.Resistances`, `Content.ConditionImmunities`       |
| `hint`, `flag`                                         | `Hints[]` by mode, target and source, a `bonus` one also by its value; `Flags`                                   |
| `spellcasting`, `spell`, `granted_spell`               | `Spellcasting[]` by class; `Spells[]` and whether prepared; `GrantedSpells[]`                                    |
| `count_total`                                          | `resource:<key>` (99 reads `unlimited`), `hit_dice:d<N>`, `spell_slots:<level>`, `pact_slots`, `pact_slot_level` |
| `language`, `issue`                                    | `Languages[]`, `Issues[]` by code                                                                                |
| `choice_offered`                                       | `Content.Choices(b)`: a choice by its feature or its group's source, kind and picks                              |
| `level_up`                                             | `LevelUpOptions` toward the setup's `level_up_to`: `subclass_due`, `ability_score_improvement`                   |

An `expect` entry has one mode.
`delta` is the case minus the contrast.
`value` is the case's own value, and `""` checks that it is empty.
`gained` is present in the case only, and `lost` the reverse.
A key one side lacks, or an empty string, is absent.
A zero or `false` is a value.
For a `level_up` read, `gained` is true in the case and false in the contrast.

The full compare reads every key either side holds, on every read of the table.
A difference that no entry covers fails the case and names the read and both values.
An entry covers the read and key it names, whatever its mode.
Reminders and flags count both ways: a missing one fails, and so does an extra one.
A note counts by its source and target, not its wording.
Resistances of one source, kind, nonmagical and while count as one, with the union of their damage types.
Condition immunities of one source count as one, with the union of their conditions.
A `hint` entry covers only the target it names, and one with no target covers a note with none.
A `choice_offered` entry must name its `picks`.
A selector with a closed set (an ability, a `which`, a `kind`, a hint's mode, a count's shape) refuses a value outside it.
A `weapon` or `ammunition` entry names a line that one side holds, and a `skill` entry a skill of the sheet.
A `level_up` entry needs a setup with `level_up_to`.
A spell, language, skill, granted spell, class or damage type key must name a content entry of its own kind.
A sense or source key must name an entry of the content.
A flag must be one of the effects' flags.
A `resource:<key>` count must name a resource of the content.
Issue codes and hint targets are not checked: the rules package keeps no list of them.
A `LevelUpOptions` error on the case's side fails the case.

Each scenario is proved by its contrast.
The test also derives the case with `Content.WithoutEffectsOf(row)` and prints whether a read moved.
A level-up that fails on either side of that removal moves no `level_up` read.
A row where none moves is proved by its contrast alone.

A row of the manifest whose scenario passes is `runs`, with the runner as its `proof`.
`TestScenariosTieToManifest` reads the sheet and the item scenarios.
It fails for a scenario whose row is no manifest row.
It fails for a `runs` row that names `TestSheetScenarios` or `TestItemScenarios` and has no file of that runner.
It fails when no `runs` row names `TestSheetScenarios`, or none names `TestItemScenarios`.
The repeated-key walk guards the sheet files too: a key repeated in any object, in any letter case, fails the parse.

#### The play runner

`TestPlayScenariosCombat`, `TestPlayScenariosCreatures` and `TestPlayScenariosMap` (`backend/internal/play/playscenarios_test.go`) prove what a rule row changes in a game.
Each plays the scenarios of one folder of `backend/internal/play/testdata/scenarios/` on the real services and a real database.
The folders are the families: `combat`, `spells`, `rules`, `creatures`, `map` and `outside-combat`.
A family that holds scenario files has one top-level test named `TestPlayScenarios` and the family's name in camel case.
A family folder with no file has none.
`backend/internal/platform/scenariotest` parses the files, and only tests import it.
Without `MEURPG_TEST_DATABASE_URL` the family tests skip, and with `MEURPG_REQUIRE_DB=1` they fail.

A file has a `row`, then one scenario or a `cases` list of them.
A scenario has a `setup`, `before` steps, one `act`, the `dice`, an `expect` and a `contrast`.
Its `rule`, `unread` and `notes` and the contrast's `why` are for people.
The test plays the case and then the contrast, each in a new campaign of one harness, and compares every read the side lists.
The contrast names only the fields that differ.
A top-level field it names replaces the case's whole, and each `setup` key it names replaces that key's whole value.
`null` removes a field.
At least one read of the contrast must differ from the case's, unless the contrast says `"same": true`.
Then no shared read may differ, and it must share at least one read (the same read and selectors), on which both sides want a common field, or both want the read's other form, or the parse refuses it.
Each side merges the wanted fields of all its reads with one key (the read and its selectors).
Wherever reads of one key are merged or compared, every number of a selector counts as the whole number it stands for (`-0` and `0` are one number, in an `index` and in the squares of `at` and `to` alike), and an unnamed `index` and `"index": 0` are one read of `roll` and of `armor_class`.
A shared read differs only when a field both sides want has another value, or when exactly one side wants the read's other form: the `absent: true` of `damage`, `zone` and `condition_source`, and the `refused` of `move_cost`.
A field only one side wants is checked when that side plays and is no difference, and a `same: true` contrast is compared on the same shared fields.
One read cannot want a field with two values, so the parse refuses a side that lists one key with two values for a field.
A read only the contrast lists is checked when the contrast plays and does not count.
Only the reads a scenario lists are checked.
Across the case and its contrast, when both sides read a spell, the `zone` reads of that spell name an owner on both sides or on neither (a side that reads the spell both with and without an owner needs both on the other side), because a read with no `owner` reads the one zone of the spell and would never be compared with a read of one owner's zone; two named owners are two zones and stay allowed.
The parse refuses a scenario that breaks the format before any service runs:
an act with an input it does not take, in a combat or outside one (a table of each act's inputs), an act that leaves out an input it needs (a null counts as left out), an act of the other table (an act outside a combat in a combat, an act of a combat outside one), an act whose rule the inputs alone break (`adjust_hit_points` takes exactly one of `damage`, `heal` and `set`; a `ready` slot with a `pact` is refused, in any letter case (`"pact": false` is no pact); a `cast` target outside a combat takes no `darts`), an effect duration of a kind or with fields the kind and the mode do not have, even where the mode has the field (a duration needs its kind; a duration of kind rounds runs 1 to 600 rounds in a combat and 1 s to 24 h outside one), a read with a selector it does not take or lacks, a `death_saves`, `sees` or `coins:` read whose `who` is no character of the party, a `sees` whose `target` is one, a selector with a value outside its closed set (a damage type, a condition, a sense, the shape of `count`), a `which: total` of a `coins:`, `ammunition:` or `quantity:` count (they have no maximum), a `quantity:` or `charges:` key that is not a `magic_items` key of the read's `who` in the side's setup, a `skill:` key outside the closed list of skills, an `at` or `to` square outside the side's map (columns 0 to `columns` - 1, rows 0 to `rows` - 1; a side with no map has no grid to check), a wanted field the read does not answer (a `roll` read answers, by kind: `attack` `faces`, `modifier`, `total`, `mode` and `outcome`; `saving_throw` the same and `dc`; `ability_check` `faces`, `modifier`, `total` and `mode`; `initiative` `modifier` only; `death_save` `faces`, `modifier`, `total`, `outcome`, `successes` and `failures`; a `result` read wants `value` and takes `reason` only beside `"refused"`; a `damage` read takes `amount` only without a `type` and `flat`, `step`, `before`, `after` and `absent` only with one; `absent` takes only `true`, and `refused` of `move_cost` a text that is not empty), and a contrast whose setup, `before` steps, act and dice equal the case's, and a key repeated in any object of the file, at any depth and in an array too, a key written in another letter case counting as the same key in every object, map keys included (the decode matches a struct field without case; the walk runs on the raw bytes before the decode; a test that decodes a scenario file by itself calls `scenariotest.RefuseRepeatedKeys` first), and two labels of a setup that differ only in letter case.
The parse also refuses an `index` selector on a `roll` of kind `initiative`: no act rolls an initiative roll, and the read is the combatant's initiative bonus.
A parse error that the decode or the checks find in a `before` step names it: `before: step 1: ...`, counted from 1.
The repeated-key walk reads the whole file first: a repeated key is named by its key and by no step, and a JSON syntax error gives what the decoder gives (such as `invalid character ',' looking for beginning of value`), naming neither the key nor the step.
Either error is prefixed with the file's name.
The parse checks the `spell:` key of a `zone` read for its prefix only, and the runner fails the read when the key is no spell of the content.
The contrast comparison compares the value of each input of an act, not which inputs it names, so `"as_reaction": false` equals leaving it out; it compares a cast target's `darts` value, not whether the target writes the key; it counts as absent at every depth a nil pointer, an empty list, a map whose entries are all absent and a struct or pointer holding only absent things, and a number, a text, a bool or a square never counts as absent; and it does not look at `expect` or `same`.
A restated default counts as a change when the field can be absent or its default is not zero (`"side": "enemy"`, `"size": "medium"`, `"light": {}`, `"fog": {"on": false}`, `"temp_hp": 0`), and so does an object whose fields are restated at zero; a plain `false` or `0` restated equals leaving it out (an object counts as absent when every field its type has is absent, whether the file writes the field or not; `"light": {}` decodes to a light whose base is an empty text, and a text is never absent, so `"light": {}` and `"fog": {}` are changes and `"spent": {}` is not; `"hidden": false`, `"exhaustion": 0`, `"initiative_bonus": 0`).
The parse compares wanted values as decoded JSON, so `"1"` is not `1` and `["a b"]` is not `["a","b"]`.

##### The strict dice

The `dice` list holds every die the `before` steps and the `act` roll, in order, each as `d<sides>:<face>`, such as `d20:20`.
The harness gives the services one strict roller, and the services roll in the app.
Every die of the scenario is rolled there, and the runner types none of them.
The runner's own setup dice are not on the list: it queues the d20 each creature rolls as it joins the combat, and the `dice` list stays the strict list of the scenario's own dice.
The setup's own dice are checked apart, once the setup is built, and one left over or of other sides fails the run.
A die rolled with other sides than the next one, a die past the list and a die left over each fail the scenario.
A face is kept between 1 and the die's sides.
The initiative faces typed in the setup (below) are not dice: the master types them, and nothing rolls them.

##### The setup

The setup says whether it is a combat.
A combat names every combatant, in `order`, and adds nobody after it begins.
A label is unique across the party and the creatures, and no label is another one followed by a space and a number; two labels that differ only in letter case are refused.
The parse refuses a setup that breaks these rules, and an act or a read that names a label outside it.
The runner builds a setup in this order:

1. A campaign with a master, one player for each character and the table's rules, then the rules the scenario names.
2. The characters, each made as its player through the characters service. A creature is a bestiary entry (`monster`) or a minion with a basic sheet.
3. In a combat, the map (a grid image of 50 pixels a square, the layers painted, the fog and the lights set, and the map made current), then the encounter. A combat with no map is a theatre encounter.
4. What differs from the start: a creature's side, the conditions, the surprised, the sunlight, then each character's hit points, spent counts, exhaustion and carried light.
5. The initiatives, as the master types each d20.
6. The squares of the combatants, by forced moves, and the start of the combat.

Outside a combat the runner sets the vitals, makes each condition an effect that lasts until dismissed, and starts no encounter.

A choice the setup does not name takes a default.
Skills, expertise, cantrips and the spells known and prepared stay open, because the server accepts them open.
The runner fills every other choice the server refuses open with a loop.
The loop asks `PreviewChoices` for the sheet.
It takes the first option of each open choice that has no reason against it.
It takes no free text, and it takes no option that is picked.
It repeats until a round takes nothing or after 12 rounds.
A choice marked advisory stays open.
A pick can open another choice, which is why it repeats.
The scores, the background and the hit points default as in the sheet runner.

The initiative faces follow one rule.
For each combatant in `order`, the face is the highest from 1 to 20 whose total (face and initiative bonus) is below the total before it.
A halfling never gets a 1, because that opens a held roll.
An order that no faces allow is a setup error that names the combatant.

##### The acts

An act is `{"<act>": {…}}`.
The format has a table of acts for a combat and one for outside it, and the runner plays each of them with its own call.
`TestPlayActsHoldEveryAct` fails when the runner's table lacks an act of the format or holds one that is not in it.
An act that is not in the table fails the scenario and names the act.
An act of a character is made as that character's player, with the character's own limits, except `fire_readied` and `confirm_cast`, which are the master's.
An act of a creature and every master's step is made as the master, except `decline_opportunity`, which is made as the reactor's player when the reactor is a character and as the master when it is a creature.
The act runs its whole chain: a hit rolls its damage in the app, and damage to a character lands only when the master applies it.
A prompt an act opens is declined unless a step answers it.
A move's opportunity offer stays open when a later step of the same side (a `before` step after the move, or the act) names that mover and reactor in `decline_opportunity`, `skip_opportunity` or an `attack` with `answers_offer`; every other offer is declined at once.
An act sends every field it names, a 0 included (`temp_hp: 0`, `spent.pact_slots: 0`).
An act that would make no call fails: `adjust_vitals` that names nothing, `end_effect` with no target.
The `count` read `quantity:<item key>` counts the sheet's magic-item entries of that key (a consumable's units are its entries); plain gear has no read.
Every `before` step must be accepted: a refused one fails the scenario with its name.
The refusal of the `act` is a result to read.
The result of an act is its first refusal, and a call accepted after it does not clear it.

##### The reads

A read has a name, the selectors it takes and the fields it answers, and the scenario's `expect` wants exact values of some of the fields.
A read that is not in the runner's table fails the scenario, and so does a selector the read does not take.
A wanted field the read did not answer fails and says `not read`.
A wanted `change` is the value after the act minus the value before it.
Only the reads of a number the act can change take `change`: `hit_points`, `attacks_left`, `movement`, `exhaustion`, `speed`, `count` and `death_saves`; the parse refuses it on the others (a creature's stat block, a compared armor class).
The reads are `result`, `attacks_left`, `economy`, `conditions`, `movement`, `roll`, `damage`, `hit_points`, `defeated`, `condition_source`, `exhaustion`, `effects`, `concentration`, `position`, `speed`, `terrain`, `move_cost`, `sees`, `zone`, `creature`, `count`, `state`, `death_saves`, `door`, `hidden`, `armor_class` and `hit_die`.
Each takes its facts from what the app answers to its clients.
A read of the combat is taken as the master reads it, except the rolls of the act itself (an attack, a check, a death save, a hit die), which come from the act's own response to its caller.
When the act opened a held roll, the runner declines it as the master, and the roll comes from the answer to that question.
The `damage` read gathers every damage line the act made against the target: without a `type` it fails when there is not exactly one line, and with a `type` it fails when two parts or lines hold that type.
The read `sees` is taken as the player of the character it names, who sees through the fog.
A read answers what the app showed, or the scenario fails.
It never answers a value of its own for a selector that names something that is not there.
The empty answers of the format stay: `absent: true` of `damage`, of `zone` inside a combat, and of `condition_source` for a condition held with no source, `sees` false for a creature the view lacks, and 0 for a count the setup gives the combatant.
`position` fails for a combatant that is not placed, with a map or without one.
`state` fails when the app gives the combatant no state.
`zone` fails when no combat runs, before one or after it.
`zone` answers `absent: true` inside a combat only when the spell, and the owner when named, has no zone.
`condition_source` fails for a condition the combatant does not hold.
`count` fails for a key the combatant has not: a spell slot level it has no slot of, pact slots when it has none, a hit die size it lacks, legendary actions or Legendary Resistance when its total is 0, a `charges` count of an item that holds no charges and a `resource` count of total 0.
`creature` answers an unlisted saving throw or skill with the bonus the app derives for the creature, and fails for an unlisted sense.

The `result` read tells whether the act was accepted.
Its `value` is `accepted` or `refused`.
A refusal has a `reason`.
The reason is the lower-case member of the blocked reason that the refusal's detail carries (`not_prone` for `ENCOUNTER_BLOCKED_REASON_NOT_PRONE`).
A refusal with no such detail has the lower-case name of its code (`aborted`).

##### The proof

The contrast is the first proof, and the strict dice are the second.
The removal is the third, and it always runs.
The runner plays each case again on `Content.WithoutEffectsOf(row)`.
It lists the reads that moved.
It lists `dice` for a die that broke the list and `run (<its error>)` for a case that failed to run.
It prints one line for the file:

```text
row <row>: proof: removal (moved: <reads>)
row <row>: proof: contrast alone
```

`contrast alone` means that no read moved, which includes a row the content holds nothing of to remove.
Read the line in the output of `go test -v`.

##### The self-tests

Some reads have a self-test that compares them with what an existing test of the engine asserts.
The other reads have none.
A self-test sets a state up, reads it back through the runner's own read code and compares it with that value.
Its comment names the engine test.
Nine exist:

| Self-test                                                   | Read it checks                 | Engine test it follows                                                     |
| ----------------------------------------------------------- | ------------------------------ | -------------------------------------------------------------------------- |
| `TestPlayReadEffectsMatchesLastingEffectsTest`              | `effects`                      | the rounds left of a lasting effect, and its replacement by the same spell |
| `TestPlayReadTerrainAndMoveCostMatchTheCrawlOverRubbleTest` | `terrain`, `move_cost`         | `TestCrawlingAddsToTheOtherExtras`                                         |
| `TestPlayReadZoneMatchesTheSpiritGuardiansTests`            | `zone`                         | the Spirit Guardians zone tests                                            |
| `TestPlayReadDeathSavesMatchTheHealingSpellTest`            | `death_saves`, `roll`, `state` | `TestHealingSpellRevivesAndResetsDeathSaves`                               |
| `TestPlayReadDoorMatchesTheMoveThroughAClosedDoorTest`      | `door`, `position`, `movement` | `TestMR010_AMoveOpensAClosedDoor`                                          |
| `TestPlayReadHiddenMatchesTheRevealHiderTest`               | `hidden`, `roll`               | the reveal-hider test                                                      |
| `TestPlayReadDamageMatchesTheSmiteExtraDieTest`             | `damage`                       | the Divine Smite extra die test                                            |
| `TestSheetReadSpellcastingMatchesTestDerive`                | the sheet's `spellcasting`     | `TestDerive`                                                               |
| `TestSheetReadAmmunitionMatchesTheImprovisedMeleeLineTest`  | the sheet's `ammunition`       | `TestAnAmmunitionWeaponHasAnImprovisedMeleeLine`                           |

The first seven (those that go through `selfRun`) also check the strict dice as a scenario does, and fail for a die the side lists and nothing rolls.
The first seven are in `backend/internal/play/playselftest_test.go` and need the database.
The last two are in `backend/internal/rules/sheetselftest_test.go` and need none.

##### The exclusion list

`playExcluded` in `playscenarios_test.go` lists the scenarios that are printed and not run, as `<family>/<scenario>` with the reason.
An excluded scenario is not played and not proved.
A key that names no scenario of its family fails the family's test.
The family's test also fails for an excluded scenario whose row is `runs` with the family's test as its proof.

##### The folder guard

`TestPlayScenarioFoldersHaveTests` needs no database.
It fails for a folder of `testdata/scenarios/` that is not one of the six families.
It fails for a family folder with no top-level test.
A family's test is listed in `playFamilyTests` of that file.
The tie below reads the family folders of `testdata/scenarios/` itself.
A folder with no file fails it: `LoadPlay` fails on a folder with no scenario file.
A folder that is not one of `PlayFamilies` fails it.

##### The manifest tie

A row of the manifest whose scenario passes is `runs`, with the family's top-level test as its `proof`.
`TestPlayFilesParse` parses every file of the families that hold scenarios.
`TestPlayScenariosTieToManifest` ties each of them to the manifest.
It fails for a scenario whose row is no manifest row.
It fails for a `runs` row that names the family's test and has no file in the family.
It fails when no `runs` row names the family's test.
The two tests need no database, and the before-ready list runs them with the family tests.

## Integration tests

Integration tests run against a real database: set `MEURPG_TEST_DATABASE_URL` and run `make test`.
The URL may name a PostgreSQL or a CockroachDB server: `backend/internal/platform/dbtest` asks the server which it is.
A preflight (a pull request that is not a train) runs them on PostgreSQL 17, and a train pull request, a push to `main`, the nightly hunt and a manual run run them on CockroachDB, the production database; see [CI](ci.md#which-database-the-tests-run-on).
On PostgreSQL the test database is a native `CREATE DATABASE ... TEMPLATE` copy, and the CockroachDB-only parts of the migrations are adapted by the test runner (the migrations are not changed).

The tests that need CockroachDB itself are listed in `backend/cockroach-only-tests.txt`, one per line with the reason.
They run only in the CockroachDB job and are skipped by name (`go test -skip`) on PostgreSQL.
A check runs every listed test on PostgreSQL and fails if one passes there, so a test that stops needing CockroachDB leaves the list.
A test outside the list that needs CockroachDB fails the PostgreSQL run.
Where PostgreSQL has an equivalent, a test runs on both.
A test that proves a write is stopped at a row waits until `dbtest.WaitingForTable` sees a transaction waiting for a lock on a row of the table, on a condition and never on a clock.
It reads the server's own view of its locks (`crdb_internal.cluster_locks` on CockroachDB, `pg_stat_activity` on PostgreSQL), so it does not depend on the text of the statement that waits: on CockroachDB a plain read of a row another transaction holds `FOR UPDATE` waits too, before the statement that locks it.
Each test has a database of its own, so what waits in it is the test's.
`dbtest.WaitingStatements` matches the text of a statement instead, for a test that counts the statements of one kind.

A test that compares a `jsonb` column read as text calls `dbtest.SortJSONKeys` on it, because the two databases print the keys in a different order.
Without the variable they skip; with `MEURPG_REQUIRE_DB=1` (CI sets it) a missing variable fails them instead (`backend/internal/platform/testenv`).

```bash
make db-test-start        # a PostgreSQL on port 5433
make test-postgres
make db-test-stop

make db-test-cockroach-start   # an in-memory CockroachDB on port 26258, with --external-io-dir for the template's backup
MEURPG_TEST_DATABASE_URL='postgresql://root@localhost:26258/defaultdb?sslmode=disable' make test
make db-test-cockroach-stop
```

The CockroachDB of `make up` and of `make db-native-start` (port 26257) is not a test database: it is started without `--external-io-dir`, which the template's backup needs, and it holds the development data. The tests run on `make db-test-cockroach-start`.
More than one test database can run at once on different ports; see [Development](development.md#test-databases).

How `backend/internal/platform/dbtest` shapes the tests:

- **Databases are reused.** Migrations run once into a template database named after a hash of the migration files (`meurpg_tpl_<hash>`). On PostgreSQL a package copies the template with `CREATE DATABASE ... TEMPLATE`; on CockroachDB the process that migrates the template backs it up once (the others wait until the backup is finished) into the server's `nodelocal` storage (`nodelocal://1/meurpg_tpl_<hash>`) and each copy is a `RESTORE DATABASE ... WITH new_db_name`. A package makes as many test databases as it runs tests at once, and between tests only empties them with `DELETE`, child tables first. A CockroachDB started without `--external-io-dir` refuses the backup and the run fails with the line that says so; `make db-test-cockroach-start` and `.github/scripts/start-cockroach.sh` start it with the flag. Parallel tests never share a database. In CI's CockroachDB runs, a `go-db` group finds the template and its backup already there when `main`'s copy of the database fits ([CI](ci.md#the-go-tests-template-from-the-copy)). Templates of old migration sets stay on the test server, empty, and can be dropped with `DROP DATABASE meurpg_tpl_... CASCADE`.
- **The cost of a copy** is measured by `BenchmarkCopyOfTheTemplate`, which takes a database no test gave back and reports the seconds it took: `cd backend && MEURPG_TEST_DATABASE_URL=... go test ./internal/platform/dbtest -run '^$' -bench CopyOfTheTemplate -benchtime 5x`. Run it on a quiet machine, against the server the tests use.
- **Seeded tables survive.** Rows a migration inserts into a reference table (listed in `referenceTables`) are in the template and never emptied. A new table of that kind goes into that list.
- **Every package that uses a database has a `TestMain` calling `dbtest.Main(m)`**, which drops the databases the package created. An interrupted run leaves `meurpg_<package>_test_...` databases to drop by hand; stopping the test CockroachDB (`make db-test-cockroach-stop`) deletes every database, and the template's backup stays in `~/.meurpg/cockroach-test/io` (one folder per migration set, `meurpg_tpl_<hash>`): delete that folder to drop the backups, and when a RESTORE fails on a backup that another CockroachDB version wrote or that was left partial.
- **Each test pool has one connection** (`MaxConns = 1`) and tracks `Acquire`. A read through the pool from inside a `db.InTx` fails the test at once, with the stack, and a wait longer than 90 s for a connection brings down the package's test binary. So the suite proves that no write takes a second connection (see [Architecture](architecture/transactions.md#transactions-and-the-connection-pool)).
  - A test that races transactions asks for a bigger pool before building the harness, `dbtest.PoolSize(t, n)` with `n` at least the number of runners, and starts them together with `start := dbtest.NewBarrier(n)` and `start.Wait()` first thing in each goroutine.
  - A test that holds a transaction open while the service works uses `dbtest.SideConnection(t, pool).Begin(...)`.
  - `MEURPG_TEST_POOL_MAX_CONNS=8` applies to the whole process and lists all the violations at once.
- **Migrations are tested from scratch** by `backend/migrations`. `TestMigrationsAreSafeToRerun` requires every migration to run twice without error, and `TestEveryEventKindOfTheCodeIsInTheTable` requires every session event kind of the code to have a row in `session_event_kinds`. The rules for writing a migration are in [Data](data/README.md).

### The undo comparison

The package `backend/internal/platform/undotest` takes a picture of a fight: the rows of the tables in `undotest.Read` and what the master and the players read.
The undo tests of `internal/play` compare the picture before an action with the one after its undo.
A time reads only as set or null in a picture, so no expected difference holds an exact time.
So does `reaction_windows.seq`, which the database numbers.

`TestEveryWrittenTableIsOnOneList` (no database) reads the `.sql` files of `play`, `characters` and `maps`, and fails for a table they write that is on no list.
A write in a statement of the Go code is not seen.
Add the table to `Read`, or to `LeftOut` with the reason a picture does not need it.

To compare around the undos of the tests, name a file for the records; every undo a test of `play` or `leaktest` makes through the server of its harness gets a line, so choose with `-run` which tests run.
The random player, below, writes its own file.
The example runs the tests named after the undo; other tests undo as part of what they check.
The run needs `MEURPG_TEST_DATABASE_URL`, and `-count=1`, since a cached run writes nothing.

```bash
cd backend && MEURPG_UNDO_WATCH=/path/undo.jsonl go test -count=1 -timeout 60m ./internal/play -run 'Undo|TakeBack'
```

The file gets one JSON line for each call of `UndoLastAction`: the test, the action, the result (`compared`, `refused`, `replayed`, `no picture`, `broken picture` or `overlap`) and, when compared, the differences.
`diff` is what differs from before the action, and `between` is what something else wrote between the action and its undo.
`also` has the kinds of the other events the undo took back, `left` the kinds of the events that the action's call wrote and no undo took back, and `times` compares the exact times, which `diff` reads only as set or null.
The watch never fails a test.
It takes a picture before and after every writing call once a combat exists, so the run is slow, and CI does not switch it on.
Its reads go through the service, so a test that counts reads or injects query faults can fail while it is on.
Calls to a separate server that a test starts, such as one of its own for the maps, are not watched.

The random player plays fights with random choices, undoes what it does and writes what the watch saw to a file; the same seed plays the same fight.
`MEURPG_UNDO_PLAYER_SEEDS` is a seed or a range (`1` when unset), `MEURPG_UNDO_PLAYER_STEPS` the steps of a fight (60), and `MEURPG_UNDO_PLAYER_FIGHT` the name of one fight (all of them).
Use at most five seeds in a run of all the fights: the watch keeps every picture in memory.
The run needs `MEURPG_TEST_DATABASE_URL` too.

```bash
cd backend && MEURPG_UNDO_PLAYER=/path/player.jsonl MEURPG_UNDO_PLAYER_SEEDS=1-5 go test -count=1 -timeout 60m -run TestUndoRandomPlayer ./internal/play
```

### Dice in tests

The services roll with deterministic dice in tests: `backend/internal/platform/dice/dicetest`, or `play`'s `scriptedRoller`.
The app rolls an NPC's initiative, and two combatants with the same total take one joint turn, so a random tie makes a test that assumes one actor fail by chance.
`play.New` and `characters.New` reject a nil `Roller`.
Production passes `dice.Crypto{}` explicitly.
Tests pass `dicetest.New()` or a scripted roller.
The harnesses of `leaktest`, `progression`, `maps`, `campaignpackage` and `characters` hand the services a `dicetest.New()`.

- **The default is fixed.** The same calls give the same faces, and the roller never runs out.
- **Same bonus never ties.** On a roller that has rolled no other d20, up to 20 creatures with the same initiative bonus get 20 different totals.
- **Different bonuses can tie.** Only four creatures whose bonuses are within 5 of each other are safe, on such a roller.
- **Script the d20 of an attack or a save rolled before the initiative.**
  Every unscripted d20 takes the next face of the default sequence.
  Scripting those rolls keeps the sequence where the test expects it.
- **A test pins a roll with `ScriptFor(t, sides, faces...)`.**
  The faces go to the next rolls of that die only, and the default goes on after them.
  A face that does not fit its die fails the test at once.
  A scripted face that is never rolled fails the test at the end, naming the die and the faces.
  The check belongs to the test that first scripts the roller: script through the test that built it.
  A test scripts only the rolls it makes.
  It also asserts the roll a face was for, such as `requireOwnTotal`, because a later roll of that die can take a face its own roll left.
- **A creature added to a running combat is scripted and checked.**
  The master cannot set its initiative after the combat began, so the test scripts the d20 (`scriptD20`).
  It then calls `requireOwnTotal` (`requireOwnTotals` in `progression`).
  A tie fails with "script the faces with ScriptFor", on every run.
- **`play` rolls with its own `scriptedRoller`.**
  It gives the lower of 10 and the die's sides when no face is queued.
  Creatures with the same bonus tie by default in its tests, and that is deterministic.
  A test that needs one actor queues its faces.

Production keeps `dice.Crypto`: nothing in a production build selects the test roller, and `archtest` fails for any non-test file that imports `dicetest` or a package under it.
That rule also fails when it finds no test file that imports `dicetest`, so a walk of the wrong tree cannot pass.
The end-to-end tests roll with `dice.Crypto`, so an NPC's initiative total can tie with another combatant's at random.
An e2e helper types the initiative of every creature it adds, with `SubmitInitiative` and `d20Face`, before the combat begins.
The helpers are `beginAttackCombatRPC` and its `monsters` argument for an SRD creature.
A creature added to a running combat is rolled by the app and cannot be typed.
A test that depends on who acts starts the combat with that creature.
`beginAttackCombatRPC` fails when a creature added that way has the same total as another combatant.

### Leak tests (RN-10)

`TestLeakMatrix` (`backend/internal/leaktest`) proves in one test that a player never receives what the master hid, on every read and every stream event.
The per-feature `TestRN10_*` tests remain; this one sits on top of them and does not let a new read escape.
It runs against CockroachDB with all modules wired as in `cmd/api`, the production table-content source and the real HTTP stack; only sign-in is swapped, by a test header.

**The scenario** (`world_test.go`) is a campaign where the master created one hidden thing of each kind: maps, points, traps, treasures, NPCs and creatures, reserved characters, combat, scenes, puzzles, images and table content.
Every free-text field carries a unique marker (`LEAKCANARY-<kind>-<n>`), secret numbers are improbable (4,321 HP, 7,777 gp, DCs from 25 to 29) and the hidden things' IDs are recorded.
The people are the master, two players whose characters see different parts of a fogged map, a pending member, a stranger and someone without a session.

**The reads table** (`reads_test.go`) has a row per read that matters: the procedure constant (for example `mapsv1connect.MapServiceGetMapProcedure`), the request and who may read.
Each row is asked by each person through the app's own path (Connect with JSON).
The master is the positive control; whoever may not read must get an error that says nothing.
Every response goes through three checks (`inspect_test.go`):

1. The raw body has no marker and no ID of a hidden thing.
2. The message, read field by field with `protoreflect`, has no secret number in a numeric field. A small number such as a DC only counts in fields whose name has `dc`; a number is never searched in text.
3. The master-only fields (`masteronly_test.go`: an explicit list of message and field, each with its reason) are empty for a player. `TestMasterOnlyFieldsExist` fails if an entry stops existing in the `.proto` files.

A marker a player may read has readers, and the test demands it in their responses (`canaries_are_reachable`); every marker must also appear in some master response, or the kind goes to the `unreachable` list with a reason, because a needle nobody finds proves nothing.
`inspect_unit_test.go` tests the checks themselves without a database: each layer gets a response with a planted leak and must find it.

The rest of the test, in order:

- **The players' actions** (`actions_test.go`) run before the reads, so the reads see what the actions left.
- **Images and fog tiles** are requested by each person. Whoever may gets `200`; the others get `404`, like an image that does not exist. Two players must receive different tiles, or the test could not tell a tile of theirs from one that is not. The table screen's tiles (`?as=tv`) are asked by everyone too: with "Visão do grupo" off, the master gets the `404` of a tile that does not exist as well.
- **State the matrix does not reach** (`firedtrap_test.go`, `notescenes_test.go`).
- **What is not a read** (`classify_test.go`): each RPC that writes is asked by someone who is not the master, with the IDs of the hidden things (`probe_test.go`). A master-only RPC never answers `OK`, and no error says what the request aimed at. A procedure that is not built yet and answers `unimplemented` (HTTP 501) is listed in `unbuilt`: the probe does not take that answer for a failure, `TestUnbuiltProceduresAnswerUnimplemented` checks the list is true, and the procedure leaves it when it is built.
- **The stream** (`stream_test.go`): the master and two players open `WatchGameSession`; the others are refused. Everything the stream announces is done, every read is asked again, and each event goes through the same three checks. An event kind the script does not cause fails the test unless it is in `notTriggered` with a reason.
  The master also opens `WatchTableScreen`: every event of it must be `ready`, `heartbeat`, `changed` or `session_ended` with no field set, a hidden NPC's move must cause a `changed` and leave the next `GetTableScreen` equal to the one before, and `table_screen_changed` must reach the master's stream and no player's.
  A player, a pending member, a stranger and someone without a session are refused the TV's stream.

**The table screen's rows** (`tablescreen_test.go`).
`GetTableScreen` is the one read the master asks and the response is inspected as a player's: the row has `asTV`, and the answer goes through the three checks as the TV's reader, a player with no account and no character.
That reader reads a canary that is public or that both players read (a stage NPC, an image shown to the table), and nothing that only one player reads, nothing hidden and no secret number.
What the group sees on a fog map with "Visão do grupo" on is added to the reader by the test that turns it on.
The positive controls are the master's own reads of the same things, and `tvMustCarry` lists the canaries the TV has to read (the shown image's name, the open scene's name and description, an NPC on the stage), so a row that reads nothing fails.
The master picks each item in turn (`checkTableScreen`) and the answer is inspected for each; `checkTableScreen` also demands the pin that falls to the idle screen with its notice, and no roll of the master's "Só eu" among the free rolls.
The rows `asTV` are in the worlds with a combat of their own too (attack rolls, table creatures, summons), asked after each step, so the log and the order are inspected with hidden attackers and table creatures the master archived.
The log line that names a table entry the master hid (RN-23) is proved in package `play` (`TestTableScreenLogNamesNoTableEntryTheMasterHid`, `TestTvLogLineNamesNoTableContent`).
`TestRN10_TheTVReadsNoSceneNorImageMeantForChosenPlayers` covers a scene and an image for chosen players, and `TestRN10_TheTVOfAFogMapReadsOnlyWhatTheGroupSees` the map and its tiles with "Visão do grupo" on and off.
`tvFieldRows` has a leak row for every field of the TV's messages, and `TestEveryTableScreenFieldHasALeakRow` (no database) fails for a field that has none.

**The completeness guard** `TestEveryProcedureIsClassified` (no database) reads the services' descriptors and fails for a procedure that is not in exactly one table: the reads (`reads`, `readsAfterTheCombat`, `readsAfterTheSession`), the actions (`actions`) or the rest (`notReads`, with the class and the reason).
A new RPC must be classified for the suite to pass.

To add a read, add a row to `reads`; if the response may carry something the scenario does not hide yet, add that thing to `world_test.go` with a marker in each text field.
To add an RPC that writes, add a row to `notReads`.
A failing check names the procedure, the person, the field and the needle.
If it is a product decision and not a defect, the row carries `ignore` with the reason, never a looser test.
`LEAKTEST_LOG=1` shows the servers' log, to find out why a scenario call failed.

**Needles.** What a test looks for in an answer, to prove something hidden did not arrive, is a unique marker that is neither hexadecimal nor a word, an exact ID or a secret number in a numeric field; never a short word or a piece of text (the letters `dc` appear in one UUID in 65).
Every test that looks for something absent needs a positive control that shows the same needle in the answer of someone who may read it.

### Architecture tests

`backend/internal/archtest` asserts the module boundaries: from another module only its `link` package or a shared root may be imported, nothing imports `cmd/`, and every module-level dependency is in a table (a new dependency fails until it is added on purpose).
It also holds the import rule of [Dice in tests](#dice-in-tests).
It also holds the conventions listed in [Conventions are tests too](architecture/overview.md#conventions-are-tests-too).
See [Architecture](architecture/overview.md#module-boundaries-are-a-test).

## Before ready

`make before-ready` runs only the lines of the list that your change can affect (a line runs when the change reaches its package, what it imports or what it reads; `make before-ready ALL=1`, or `BEFORE_READY_ALL=1`, runs every line), against the test database like `make test`.
It exists because a change often makes stale a test that nobody thought to run: a golden file, a hash, a frozen table or refusal message, a stored event fixture, or a list that must name every service method, error reason or event kind.
Run it before you write `ready:` (the status commit a session pushes when its branch is final) and before you open a pull request.
The rule for what belongs in it: the tests that compare against a stored file or against literals the project froze (names with `Frozen` or `Golden`), and the inventory tests.

```bash
make db-test-start
export MEURPG_TEST_DATABASE_URL='postgresql://root@localhost:5433/postgres?sslmode=disable'
make before-ready
```

By default it runs only the lines of the list that the change can affect. It compares the working tree (committed, staged, unstaged and untracked files) with the merge base on `origin/main`, and a line runs when the change touches:

- any file under the line's package directory, at any depth: sub-packages, `testdata/` and embedded data included;
- a package the line's tests import, directly or not (the dependencies that `go list -test` reports for the package and its tests): a change in `internal/rules/combat` runs the `internal/play` goldens, and a change in `internal/play` runs the lines of the packages that import it;
- a file under `proto/` (the lines of the packages that import the generated code), or one of the line's `inputs`, the fifth column of the list: the files its tests read outside their package, such as `proto/error-reasons.json`, `backend/migrations`, `NOTICE` or `web/src/app/pages/credits/credits.ts`.
  `TestBeforeReadyInputsAreComplete` fails for a path that goes up from the package, that a listed test reads, and that no input of its line covers.
  An input `.` covers the whole repository, so it selects its line for every changed file; the `internal/archtest` line avoids it.
  The test also fails for a `..` next to a base it cannot resolve, naming the file and line.
  It cannot see a path built at run time with no `..` in it, or one read in another package.
  How a path is resolved is in the comment of `upwardReads` in `backend/internal/archtest/before_ready_paths_test.go`, and its cases are the fixtures under `backend/internal/archtest/testdata/`.
  That every input exists is checked by the tests of `backend/internal/archtest/beforereadylist`, which read the whole repository and are on no line;
- the tool itself (`.github/scripts/before-ready.sh`, the `Makefile`, `backend/cmd/beforeready`, `backend/internal/archtest/beforereadylist`) or the dependencies (`backend/go.mod`, `backend/go.sum`): every line runs. A change to `backend/internal/archtest/before_ready.txt` runs the lines it adds or edits, and the `internal/archtest` line.

A change that touches none of this (web, docs) runs nothing, says so and exits 0, without asking for the database.
The output names each package that runs and the changed file or import that selected it, then the packages it skipped.
When the selection cannot be computed (no merge base, no `origin/main`, `go list` fails) it runs every line and says why: it never runs nothing for lack of knowledge. A failure of the selection step itself (an unreadable list, an unwritable output file, an invalid `ONLY`) is different: it exits 2 and runs nothing.

`BEFORE_READY_ALL=1` (or `make before-ready ALL=1`) runs every line, whatever the change; any value but empty or `0` does the same.
To measure a run, time it: `time make before-ready` for the default run, `time make before-ready ALL=1` for the whole list.
`ONLY` narrows the lines that would run, or every line with `ALL=1`: `make before-ready ONLY='internal/play$'` (a Go (RE2) regex on the package directory, written as typed, `$` and quotes included; `BEFORE_READY_ONLY` is the same variable; a pattern that RE2 cannot read, or that matches no package of the list, stops the run with exit 2; the packages the change selected but `ONLY` left out are listed as skipped, and when nothing is left the output says that nothing ran), and `make before-ready ALL=1 ONLY='internal/play$'` runs that group whatever the change.
`BEFORE_READY_BASE=<revision>` compares the working tree with that revision instead of the merge base (`HEAD`: only what is not committed yet).
`BEFORE_READY_JOBS` sets how many packages run at once (4 by default).
`BEFORE_READY_LIST=<file>` runs another list in the same format, to try a few tests: every line of it runs, whatever the change, and the output says so.

Without `MEURPG_TEST_DATABASE_URL` it stops and says how to set it, because those tests would skip and pass for nothing.
On a failure it prints the command that rewrites the failed test's file (`-update`, `UPDATE_GOLDEN=1` or the package's own flag), or says to edit the expected values by hand when there is no generator.
Rewrite a file only when the change is intended, read the diff of every rewritten file before you commit it, and run a new golden test with `-count=5` once, because a Go map's order is random.

The tests, grouped by package, and the command that regenerates each group are in `backend/internal/archtest/before_ready.txt`: one place, one tab-separated line for each group.
A test that turns a second train round red (a train round is one CI run of the merge train) is added to it.
The list says, for each line, its package, the `-run` regex, the regenerate command and the inputs.
`TestBeforeReadyListIsWhole` keeps it whole. It fails for a test that reads a `.golden`, `.sha256` or `testdata` file (or a constant that holds one), calls `goldentest.Compare` or `goldentest.JSON`, reads a `flag.Bool` or a variable named for the frozen digests or the goldens, and is on no line of its package; for a line that matches no test; and for a `helper` line whose plain function its package does not declare (a method cannot be a helper: the guard follows plain calls only). It looks at every package under `backend/` that has tests, skipping only `testdata`, hidden directories and the generated protobuf package `backend/gen`. The list is read by the same parser, `backend/internal/archtest/beforereadylist`, that the tool uses, and a path is covered by an input by the same function.
It follows plain function calls of the same package, not method calls (names collide between types), so a test that compares through a method keeps to a naming convention in its line, for example `TestLasting(Core|RPC)` in `internal/play`, and `Frozen|Golden` names are on the list by their name.

## Web unit tests

`make web-test` runs `cd web && npm test` (Vitest through the Angular `unit-test` builder).
The spec files are not isolated from one another, so the shared setup keeps tests independent of file order:

- `web/src/test-setup.ts` undoes every `vi.stubGlobal` and restores real timers after each test, and gives each test fresh `scrollIntoView` and `window.scrollTo` mocks (jsdom has none).
- It also puts jsdom's own `window.matchMedia` back after each test, as a backstop: with `--coverage` it reaches only the first file of each worker, so a spec that stubs it undoes it itself.
- `vi.useRealTimers` first advances a fake clock that fakes `setTimeout` frame by frame, until a frame asks jsdom for no other.
- `vi.useFakeTimers` does the same before it replaces a fake clock that is already on.
- A test whose every frame asks for the next one fails after 10 frames with "Every one of 10 frames asked jsdom for the next one": stop the animation before the test ends.
- jsdom runs its frame loop on the global `setTimeout`, so a handle left on a fake clock stops every later `requestAnimationFrame` in the worker.
- A frame is on the fake clock when a spec fakes `setTimeout`: the spec moves the clock by `1000 / 60 + 1` ms to let one go by.
- `setPointerCapture` and `releasePointerCapture` are no-ops installed once per worker, because jsdom throws for any pointer but the mouse.
- `matchMedia` answers for a 1024 px window, so `max-width: 1199.98px` is true and `max-width: 767.98px` is false.
- `web/src/test-providers.ts` turns off the Material animations.
- `fakeCombatClient({ rollAttack, ... })` (`web/src/app/core/combat/combat-client-testing.ts`) builds a `CombatClient` from the calls a spec answers, each placed in the part that owns it; `anyCallCombatClient` answers every call by name.
- A spec settles a component with `settle(fixture)` or waits one turn with `nextTurn()` from `web/src/test-settle.ts`, never with its own `setTimeout` (ESLint fails a `setTimeout(` in a `*.spec.ts`): under a fake clock the turn advances that clock instead of waiting for a timer that would never fire.
- A spec that turns a fake clock on (`vi.useFakeTimers`) or stubs a global also undoes it in its own `afterEach`, because with `--coverage` the setup file's hooks reach only the first file of each worker.

Coverage: `cd web && npx ng test --watch=false --coverage --exclude src/test-setup.spec.ts` writes `web/coverage/` (the exclusion is what CI runs: the setup file's own spec cannot run under `--coverage`).
The floors are `coverageThresholds` in `web/angular.json`; see [CI](ci.md#coverage-floors).

## End-to-end tests (Playwright)

The acceptance tests through the screen live in `e2e/`, a Playwright project with its own `package.json` and pinned versions.
`make e2e` starts the local environment (like `make up`), installs the `e2e/` dependencies if missing, runs the tests and prints where the HTML report is (`cd e2e && npx playwright show-report`); the stack stays up until `make down`.

- Locally the tests drive the installed Google Chrome (`channel: 'chrome'`); in CI they drive the Chromium that `npx playwright install chromium` downloads, at the version pinned by `package-lock.json`. `E2E_BROWSER_CHANNEL` overrides both (empty means Playwright's Chromium). `E2E_BASE_URL` and `E2E_IDP_ORIGIN` point the suite at another stack.
- In CI every shard but the `fresh` one (plain 1/3) restores the backup the `database` job of `e2e` hands over (seed rows included) once CockroachDB is up, before `migrate` and the API start ([The database main keeps](ci.md#the-database-main-keeps)).
  The `fresh` shard migrates an empty database, so a broken migration fails e2e, and it runs even when the `database` job failed.
  See [CI](ci.md#end-to-end).
- `e2e/tests/mobile-smoke.spec.ts` (sign in, the "Dados" sheet, the live flow across hiding and showing the tab) also runs on WebKit and on an iPhone.
  `e2e/playwright.mobile.config.ts` has only those two projects; the default config stays on Chromium, because the shards install only Chromium.
  The WebKit project also runs `e2e/tests/chunk-reload.spec.ts` (the stale-tab recovery).
  WebKit words a failed lazy import its own way, so Chromium alone cannot show that the recovery knows it.
  `cd e2e && npm run test:mobile` runs it after `npx playwright install webkit` (with `--with-deps` on a machine that lacks the libraries).
  It runs over https: Playwright's WebKit on Linux drops every `Secure` cookie that arrives over http, `localhost` included, and every cookie of the app is `Secure`.
  `e2e/tls-front.mjs` is the https front: it streams each request to the stack, leaves Host and Origin as the browser sent them, and drops the HSTS header (which covers subdomains and would make WebKit open devidp over https).
  Locally: make a certificate with `openssl req -x509 -newkey rsa:2048 -nodes -days 1 -subj /CN=localhost -addext subjectAltName=DNS:localhost,IP:127.0.0.1 -keyout key.pem -out cert.pem`, start the stack with `PUBLIC_ORIGIN=https://localhost:8443` (`E2E_PUBLIC_ORIGIN` for compose), run `E2E_TLS_KEY=key.pem E2E_TLS_CERT=cert.pem npm run tls-front`, and set `E2E_BASE_URL=https://localhost:8443` and `E2E_TLS_CA=cert.pem` (the readiness probe checks the certificate against it; the WebKit projects ignore certificate errors).
  The smoke signs in itself in each context, because the saved state of the setup project belongs to the http origin.
  `/auth/login` and `/auth/callback` allow a burst of 40 requests, then one every 3 s, so a long repeat of the smoke runs in batches.
- In CI each shard runs a list of tests balanced by measured time (`e2e/timings.json`), not Playwright's own `--shard`.
  A new test needs no change to the file: it runs in the shard with the least time.
  The tests of a serial group run together in one shard.
  The fresh shard gets less test time, to make up for its slower setup.
  The command that refreshes the file is in [CI](ci.md#end-to-end).
- There are no retries (`retries: 0`, checked by the e2e lint job) and no `test.skip` or `test.fixme` (the e2e lint fails on both): a flaky acceptance test is a bug to fix. See [Reproducing a flaky test](#reproducing-a-flaky-test).
- Each test that proves an acceptance criterion carries the story's or rule's tag, such as `@MR-001`; `npx playwright test --grep @MR-001` runs only that story's.
- RPCs from a test go through `page.request` (same cookies as the page) with `Connect-Protocol-Version: 1`.
- The dice animation never moves (`reducedMotion: 'reduce'`): the dice sit still in a card that neither dims nor blocks the page, so no overlay covers a control and layout checks measure a still screen.

**Sign-in and session reuse.** Sign-in goes through the devidp, clicking the test user as a person would.
`/auth/login` and `/auth/callback` share a per-client rate limit (`loginRateLimit` in `backend/internal/identity/login.go`), and signing in for every test exceeds it.
So the suite signs in for real only where signing in is the criterion (`login.spec.ts`, `ui.spec.ts`, the "visitor" half of `invite.spec.ts`).
Everything else reuses a session: the `setup` project (`e2e/tests/auth.setup.ts`, which the `chrome` project depends on) signs in once as "Mestre Teste", "Jogador Teste" and "E-mail Não Verificado" and saves each `storageState` in `e2e/.auth/` (git-ignored: it is a secret).
Tests then use `newSignedInContext(browser, 'Jogador Teste')` or `test.use({ storageState: authStatePath(...) })` from `e2e/tests/support.ts`.

- A test that signs out never reuses a session: it ends the real session on the server and would break every other test sharing it.
- `browser.newContext()` without an explicit `storageState` inherits the one a file set through `test.use()`; a context that must start signed out lives in a file with no `test.use()` at all.
- Only two player accounts have a saved state, so a table has the master and at most two players: `conversa.spec.ts` (RN-36) proves "a reader who was not chosen" with Pensantus and Toren, one chosen and the other not, and waits on a later line for everyone before it asserts that something is absent.
- `e2e/tests/table-screen.spec.ts` (RN-10) drives the table screen through the real pages: the master's panel and the TV tab, the choice following the table, a player's refusal card, and the copied link, which must be only the tab's address with nothing stored in the browser.
  Its network ruling records every request of the TV tab and fails if it calls anything outside `TableScreenService` (and `GetMe`, for the route's guard), if it calls a read of the master's session (`GetLiveSession`, `GetEncounter`, `ListCombatLog`, `ListOpenGameSessions`), or if it asks for a map image that is not a tile `?as=tv`; the control that the recorder saw `GetTableScreen` and `WatchTableScreen` keeps the ruling from passing on an empty list.
- No test sets the display name of the shared accounts: `ui.spec.ts` expects "Minha conta", the default text with no name set.

**Accessibility.** The `e2e/tests/a11y-<area>.spec.ts` files (campaign, live-session, maps, combat, casting, ready, creatures, equipment, sheet, feature-use, content, editor, master-warning) run axe (`@axe-core/playwright`) on the main screens in the light and dark themes, on desktop and mobile, and fail on any serious or critical violation of WCAG 2.1 A and AA.
On the same screens the files run the alignment checks of `e2e/tests/layout.ts`: an icon at the height of its own words, button content in the middle of it, nothing on top of an icon, words away from the edge of a radio card, a gear row or an action row on one line (or two, with the marked groups under a name of at least 96 px, the first at the name's x), an attunement chip on the line of its marks group, equal widths in a marked group, a chip on the capitals of its row's words, no name cut while its line has room, nothing cut at the edge of a marked box (see [Design](design/README.md#how-a-screen-is-made)).
A new screen goes into the file of its area, and a new area gets its own file; the shared helpers are in `e2e/tests/a11y-support.ts`.
`e2e/tests/layout.spec.ts` runs the one-line and chip checks, and the check of words over an icon with a list open over its field, on small pages that carry the layout rules of the rows, and needs no stack: a wrong layout must be reported and the right one must pass.
Its gear row and spell row pages carry the compiled stylesheets of `gear-list` and `action-row`, so the name keeps 96 px beside the "⋮", the "?" and the button on a phone.
`npx playwright test --grep @a11y` runs only the accessibility tests.

**e2e linters.** `cd e2e && npm run lint:install && npm run lint` runs ESLint with `no-floating-promises`, `await-thenable` (a missing `await` is the classic Playwright flake) and `eslint-plugin-playwright`.
`e2e/lint/` is its own small package because typescript-eslint needs an older TypeScript than the one `e2e/` type-checks with.
See [CI](ci.md#web-and-e2e-linters).

**Waiting for the page to show a change.**
A call that changes the server over RPC (`combatRPC`, `startEncounterRPC`, `passTurnsTo`, ...) answers at once, but the page learns of it a moment later.
A click in that gap acts on the old screen.
So a spec waits until the page shows the change before its next page action:

```ts
const enc = await combatRPC(m, "EndTurn", {
  campaignId,
  encounterId,
  expectedCombatantId,
});
await waitForEncounterRevision(m, enc);
await m.getByRole("button", { name: "Próximo turno" }).click();
```

- `waitForEncounterRevision(pages, encounter)` is in `e2e/tests/revision-support.ts`.
  Its failure names the combat, the revision expected and the one shown (`-1` means no combat view, or another combat).
- Wait on the page the next action uses.
  If the master and a player both act next, wait on both: `waitForEncounterRevision([m, p], enc)`.
- Wait only on a page that shows the session (`/campaigns/<id>/session`).
  A page elsewhere has no combat view and reads the state itself when it opens, so the helper fails at once for it.
- A player's revision on a fog-of-war map is not the server's number, so it cannot be waited on.
  Wait for the player's screen to show the change itself.
  Without fog (no map, or a map with the fog off) the player's page works.
- A move on a map gives the page no new revision, so the rule ignores it: wait for what the page shows.
  A change that touches only hidden combatants reaches the master alone.
  Wait for what the page shows there too, and put `// eslint-disable-next-line meurpg/rpc-revision-wait -- why` on the call.
- A page with no combat view (the bestiary, a player after the combat ended) cannot show a revision: disable the rule on that call with the reason.
- `meurpg/rpc-revision-wait` (`e2e/lint/rules`) is an error when an awaited helper that returns an `Encounter` is followed by a page action with no wait on that action's page.
  A wait that comes after the action, or on another page, does not count.
  A page action is a call on a Playwright `Locator`, `Page`, `Frame`, `ElementHandle`, or the page's keyboard, mouse or touchscreen, so `Set.clear()` is not one.
  The actions are `click`, `dblclick`, `fill`, `press`, `pressSequentially`, `check`, `uncheck`, `setChecked`, `selectOption`, `type`, `hover`, `focus`, `tap`, `dragTo`, `dragAndDrop`, `dispatchEvent`, `selectText`, `setInputFiles`, `clear`, and the keyboard's and mouse's `down`, `up`, `insertText`, `move` and `wheel`.
  The rule reads the receiver's type, where Playwright declares it: an app type called `Page` is not a page, and a receiver typed `any` is not seen.
  A callback of a directly awaited call (`await test.step(..)`) runs where it is written: the rule reads into it, and judges a call that ends it with what follows.
  `return step(..)`, `Promise.all([..])` and a step stored in a variable are not followed.
  A handler the page calls later (`route`, `exposeFunction`, the predicate of `waitForEvent`) or that nobody awaits (`page.on`) is not that moment.
  An action on a page the rule cannot name (a `Frame` or `ElementHandle` variable) is cleared by any wait.
  `goto`, `reload`, `openSessionPage`, `openPlayerMap`, `gotoCampaignTab` and `openLive` count as a wait, because the page then reads the state itself.
  `passTurnsToAndWait(master, campaignId, label, pages)` passes the turn and waits on `pages`.
  Use it when a page acts next; `passTurnsTo` alone is for a spec that reads the state over RPC or checks the moment before the page sees the change.
  Reads (`get*`, `list*`, `read*`) and moves (`MoveCombatant`, `movePensantus`) need none.
  The rule asks for a wait on every page that acts, because it cannot tell which pages show the session.
  It does not see calls that answer with nothing (a scene roll), helpers that click inside, or the next turn of a loop.
- The rule has no baseline: do not add suppressions for it.
  `npm run lint:test` runs it on `e2e/lint/fixtures`: `bad.ts` must fail and `fixed.ts` must pass.
- The combat view carries `data-encounter-id` and `data-encounter-revision` for the specs; nothing in the app reads them.

### A page that hangs

Every spec imports `test` from `./diagnostics`, not from `@playwright/test`; the lint rejects the other import.
A failed or timed-out test attaches `page-diagnostics` to its report.
It covers the pages of the `page` and `context` fixtures and of every context made with `browser.newContext()`, including `newSignedInContext`.
For each page it says whether the page crashed, the `pageerror` and `console.error` it reported, the requests that failed, and the requests still open with their age.
For a page still open when the test fails it also says whether the page replied to a probe within 1.5 s.
A page that really closed is not probed.
When the test closed its context, the attachment lists the requests open when the test asked for the close.
When the test closed the page with `page.close()`, the attachment says it closed and lists no requests, even if one was open.
A page still open after the close was asked for is probed like any other.
Requests made with `page.request` or `callRPC` are not page requests and are not listed.
A page stuck in a CPU loop gets no attachment.
Playwright's own screenshot and trace of the failed test wait for the page, and the test ends without `page-diagnostics`.
`diagnostics-fixture/` runs such a page, and `diagnostics.spec.ts` checks it.
A test must not read `message.args()` of a `console` event: the fixture releases the arguments of every message.
Use `message.text()`.
Read the attachment in the HTML report, or in the `playwright-report-*` artifact of a failed shard.
`diagnostics.spec.ts` makes pages crash, hang and fail on purpose; its last test runs `diagnostics-fixture/` to see what a real failed test attaches.

A failed CI run keeps `stack-logs/stack.log` (every container of the stack, with timestamps) in the `playwright-report-*` artifact.
The `flake-check` traces artifact (`flake-traces-*`) holds the same file, one per job.

## Texts the app bar can repeat

A session that is open puts the campaign name on every page. The app bar link reads `Ao vivo: sessão N de <campaign>`. The live notice reads `A sessão N de <campaign> começou.` and has a link `Entrar na sessão N de <campaign>`.

`getByLabel('Nome')` matches a substring. If a campaign is called `Nomes e legenda 123`, it matches the live link too, and `fill` fails on a strict mode violation.

The rule `meurpg/exact-shared-text` reads the campaign names in `e2e/tests` (template names that end in `${Date.now()}` and the strings passed to the helpers that build them). It reports a `getByLabel` string, or a `getByRole('link', { name })` string, that is a substring of one of them, case ignored, unless the call has `exact: true`. There is no baseline and no suppression.

The rule does not read `getByText`. `exact: true` there would weaken `toHaveCount(0)` checks, so scope a `getByText` to a region instead. It does not read names built at run time.

A field that `exact` cannot match, such as a `mat-select` whose name also carries its value, is found by role: `getByRole('combobox', { name })`. The live link has the role `link`, so it does not collide.

## Reproducing a flaky test

A red test is a bug in the test or in the app until the evidence says which ([CI](ci.md#flaky-tests) has the rule and the banned fixes). Read the artifacts first, then reproduce before you fix.

- **Read the artifacts.** Playwright: `error-context.md`, the screenshots and the trace through the CLI: `npx playwright trace actions <trace.zip>` lists the steps, `npx playwright trace action <trace.zip> <n>` shows the one that failed. Go: the log and the stack of the panic.
- **Ask whether the app is wrong.** A page that kept a stale state, a request canceled early, an answer that arrived after the click: the fix is in the app and carries a unit test that fails without it.
- **Playwright:** `npx playwright test --grep "<title>" --repeat-each=<n>` repeats one test; `--shuffle <seed>` runs the files and tests in a random order, and the same seed gives the same order; `--workers=<n>` changes how many run at once. Run it in both colour schemes with `E2E_COLOR_SCHEME=light` and `=dark` for a test that does not pin one.
- **Go:** `go test -race -count=<n> -run '^TestName$' ./internal/pkg` repeats a test; `-shuffle=on` runs the tests of a package in a random order and prints the seed (`-shuffle=<seed>` repeats that order); `-race` is always on in CI.
- **On CI:** the [`flake-check`](ci.md#flake-check) workflow runs a test many times with and without a branch, on runners of their own.

A failure you cannot reproduce gets diagnostics that will explain its next occurrence (an assertion message that names the state, a log line, a screenshot at the step), and a note that says so. It never gets a guessed fix.

**When it is fixed.** The fix fails before and passes after, over about 3/p clean runs, where p is the failure rate you measured, and never fewer than 30: at p = 10% that is 30 runs, at p = 2% it is 150. A fix proved by one green run proves nothing. A new or changed test is repeated 10 times before it is pushed, and the repeat job of the pull request does it again ([CI](ci.md#repeat-of-the-changed-tests)).

## The devidp and the test identity provider

The Go tests use a fake OIDC provider (`backend/internal/identity/oidctest`) inside the test itself: HTTPS with `httptest`, signing the user in on the spot, so a test can break one thing at a time (claims, signing key, discovery).
The e2e suite uses the **devidp** (`backend/cmd/devidp`), the same provider served with a page that lists the test users.
It implements only what sign-in needs: discovery, JWKS with an RSA key generated at startup, `/authorize` with mandatory PKCE S256, `state` and `nonce`, `/token` for a confidential client, an RS256 ID token with `email`, `email_verified` and `auth_time`, and `max_age` and `prompt` measured against its own session.
With the `MEURPG_TEST_OIDC_*` variables (listed in the comment of `TestRealProviderSignIn` in `backend/internal/identity`) a test signs in for real with a local provider, without a browser.
The test users and the guards that keep the devidp out of production are in [Development](development.md#sign-in-with-the-devidp).

The issuer is `http://idp.localhost:9090` for both sides: the browser resolves any `*.localhost` to `127.0.0.1` by itself (RFC 6761) and reaches the devidp through the published port, and the API container reaches the same name through the `idp.localhost` network alias.
With the same string on both sides the ID token's `iss` matches `OIDC_ISSUER`.

```mermaid
flowchart LR
    subgraph Host["Your machine or the CI runner"]
        Nav["Chrome, via Playwright or by you"]
        subgraph Net["Docker Compose network"]
            API["api<br/>port 8080"]
            IDP["idp: devidp<br/>port 9090, alias idp.localhost"]
            DB[("cockroach<br/>port 26257")]
        end
    end

    Nav -->|"http://localhost:8080"| API
    Nav -->|"http://idp.localhost:9090<br/>resolves to 127.0.0.1"| IDP
    API -->|"http://idp.localhost:9090<br/>resolves via the network alias"| IDP
    API --> DB
```

The `__Host-meurpg_session` cookie requires `Secure` and still works on `http://localhost`, because Chrome treats `localhost` as a secure context.
Safari does not accept it, so local sign-in is in Chrome or Firefox.

## What CI runs

| Layer                                                  | Job                              |
| ------------------------------------------------------ | -------------------------------- |
| Go tests (all packages, with `-race` and the database) | `go-db`, its groups in parallel |
| Web unit tests, lint, format, import rules, build      | `web / test and build`           |
| Web coverage                                           | `web / coverage`                 |
| Playwright tests and the accessibility checks          | `e2e`, in shards                 |
| Playwright lint and type-check                         | `e2e / lint and typecheck`       |
| The tests a PR changes, repeated                       | `repeat-changed`                 |

Details, triggers and gates are in [CI](ci.md).
