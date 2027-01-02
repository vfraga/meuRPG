# Play module

The `play` module runs the game table: game sessions, the live session stream, combat, casting, reactions, scenes, traps and puzzles.
The code is `backend/internal/play`; the contracts are `proto/meurpg/play/v1/*.proto`.
This page is the map: what the module owns, its services, the seams to other modules, how a write works and how it keeps secrets.
Every topic has its own page, listed at the end.

## What it owns

| Area | Stories and rules | Page |
| --- | --- | --- |
| Game sessions, the live stream, the shown image | MR-028, RN-01, RN-06, RN-07 | [Live session](live-session.md) |
| HP, slots and hit dice; rests; class resources | RN-02 | [Vitals, rests and class resources](rests-and-resources.md) |
| Held d20 rolls (Lucky, Bardic Inspiration) | RN-18, RN-35 | [Held rolls](held-rolls.md) |
| RP scenes, clues, NPCs on stage | MR-015, MR-029, MR-030, MR-031 | [Scenes and stage](scenes-and-stage.md) |
| Combat: lifecycle, order, calls, visibility | MR-012, MR-013, MR-014 | [Combat](combat.md) |
| Attacks, damage, conditions, states, feature actions | MR-012, MR-014, RN-22, RN-35 | [Attacks and damage](attacks-and-damage.md) |
| Movement, cover, opportunity attacks, area spells | MR-034, RN-21 | [Movement](movement.md) |
| The areas spells keep on the map | RN-37 | [Spell zones](spell-zones.md) |
| Casting in combat and outside it | MR-014, MR-048, RN-32 | [Casting](casting.md) |
| Reaction windows | PM-04 | [Reactions](reactions.md) |
| Ready and the readied action's fire | RN-31, RN-10 | [Readying](readying.md) |
| Death saves and bringing the dead back | RN-03 | [Death and revival](death-and-revival.md) |
| Grapple, shove, hide, help, group check, surprise | RN-34 | [Contests](contests.md) |
| Lasting effects and exhaustion | RN-22 | [Lasting effects](lasting-effects.md) |
| The master's Inspiration | RN-43 | [The master's Inspiration](favor.md) |
| Table rules inside combat | MR-025, RN-24 | [Table rules in combat](table-rules.md) |
| Combat without a grid | MR-025, RN-25 | [Theatre of the mind](theatre.md) |
| Undo, the combat log, highlights, session summary | MR-032, ADR-0007 | [Undo](undo.md), [Combat log and events](combat-log.md), [Highlights and summary](highlights-and-summary.md) |
| Per-player combat under fog | MR-036, RN-10 | [Combat under fog](fog.md) |
| Traps in play | MR-035 | [Traps](traps.md) |
| Character creatures, Wild Shape, the familiar's eyes | MR-037 | [Creatures](creatures.md) |
| Monsters in combat, the encounter builder | MR-042, MR-043 | [Encounters](encounters.md) |
| Puzzles | MR-038, RN-27 | [Puzzles](puzzles.md) |
| The free dice roller | MR-052, RN-10, RN-18 | [The free dice roller](free-dice-roller.md) |
| The TV at the table | RN-10, RN-36 | [The table screen](table-screen.md) |

## Services

`play.Service` implements several Connect services, mounted together with the same interceptors.
A service is separate when its contract grows large enough to deserve its own `.proto`.

| Service | Proto | Covers |
| --- | --- | --- |
| `PlayService` | `play.proto` | Sessions, the stream, vitals, current map and shown image, scenes, stage, wild shape, familiar sight, traps, summary |
| `CombatService` | `combat.proto` | Encounters, turns, attacks, damage, casting in combat, reactions, undo, the log |
| `ResourceService` | `resources.proto` | Rests, hit dice, class resource flows, the answers to held rolls |
| `ContestService` | `contests.proto`, `contest_types.proto` | Grapple, shove, hide, help, group check, surprise |
| `RevivifyService` | `revivify.proto` | Revivify requests outside combat (see [Death and revival](death-and-revival.md)) |
| `LastingEffectService` | `lasting_effects_service.proto` | Effects that last, exhaustion |
| `FavorService` | `favor.proto` | The master's Inspiration: grant, read and spend (see [The master's Inspiration](favor.md)) |
| `ChargesService` | `charges.proto` | Charges of magic items and ammunition (see [Item charges and ammunition](item-charges.md)) |
| `CastingService` | `casting.proto` | Spells cast outside combat |
| `FeatureService` | `features.proto` | `UseFeature`: a table feature that declares a use (limit per turn, round or combat, targets, a choice, an effect; see [Feature state](feature-state.md#using-a-feature)) |
| `EncounterService` | `encounters.proto` | The encounter builder and stored battle encounters |
| `PuzzleService` | `puzzles.proto` | Puzzles |
| `ReadyService` | `ready.proto` | Ready: hold an action for a trigger, give it up, and the master's fire (see [Readying](readying.md)) |
| `TableScreenService` | `table_screen.proto` | The master's choice for the TV at the table, what the TV shows and its stream (see [The table screen](table-screen.md)) |

### `PlayService` calls

| Call | Who may | Own errors |
| --- | --- | --- |
| `StartGameSession` | The campaign master | `failed_precondition` `SESSION_ALREADY_OPEN` |
| `EndGameSession` | The campaign master | `not_found` for another campaign's session; ending again returns the session as it is |
| `ListGameSessions` | Campaign members | none |
| `ListOpenGameSessions` | Anyone signed in; each sees only the campaigns they are an active member of | none |
| `GetLiveSession`, `WatchGameSession` | Campaign members | `failed_precondition` `NO_OPEN_SESSION` |
| `GetCharacterWildShape` | The master and the character's player; no session needed | `not_found` for any other reader, and for a character that cannot be read (same answer) |
| `AdjustCharacterVitals` | The master, session open | `NO_OPEN_SESSION`; `not_found` unless the character is a living player character of the campaign; `invalid_argument` outside 0 to the maximum. `aborted` when `expected_revision` is absent or no longer the vitals' revision. The response carries `concentration_dc` and `concentration_cast_id` when a character concentrating on a spell cast outside combat lost hit points. At 0 HP the concentration of a character in the open combat ends too |
| `NudgePlayer` | The master, session open | `NO_OPEN_SESSION`; `not_found`; `resource_exhausted` for a second nudge to the same character within 10 s |
| `SetCurrentMap`, `SetShownImage`, `SetShownImageAudience` | The master, session open | `NO_OPEN_SESSION`; `not_found` for a map or image of another campaign (or no image shown); `invalid_argument` for an audience that is malformed; `SceneBlocked` `SCENE_NOT_PARTIAL` for the scene's players with no scene open to only some |
| `OpenScene`, `SetSceneAudience`, `CloseScene`, `GetOpenScene`, `RollSceneCheck`, `GrantSceneAttempt` | See [Scenes and stage](scenes-and-stage.md) | `SceneBlocked` reasons |
| `PutOnStage`, `TakeOffStage`, `SetStageNpcHidden`, `SetSpeaker` | The master, session open | `SceneBlocked` `NO_OPEN_SCENE`, `STAGE_FULL` |
| `ListLeftImages`, `TakeBackLeftImage` | Members read; the master takes back | `not_found` |
| `GetSessionSummary` | Campaign members | `GameSessionBlocked` `SESSION_NOT_ENDED` for an open session |
| `RollFreeDice`, `ListFreeRolls` | Campaign members; `secret` only the master | See [The free dice roller](free-dice-roller.md) |

A pending member (RN-15) gets `not_found` on everything that names a campaign, like a non-member.
`TestAuthorizationMatrix` has a column for them.
The combat, casting, wild shape, familiar sight, trap and puzzle calls are described on their own pages.

## Subpackages

The package `play` itself is capped in size, and so is its total with every package below it (`.github/play-cap`, [CI](../../ci.md#the-size-caps)).
The packages under `internal/play` are of three kinds:

| Kind | What it is | What it may import of `play` | Why |
| --- | --- | --- | --- |
| [Seam package](#seam-packages) | What `play` and the packages below it share | Never `play` itself | `play` imports it, directly or through a subject (`play/voice`), so it stays below `play` |
| [Subject](#subjects) | One thing of the live session, with its calls and its queries | `play/link`, `play/live`, `play/playdb`, `play/seam` and what its row names; never `play`, never another subject | It reaches `play` only through `play/seam`, so what it takes is written down |
| [Logic package](#logic-packages) | Logic that needs no store, no transport and no `Service` | `play/link` and what its row names; never `play`, `play/playdb`, `play/seam` or a subject | It works over plain values and is tested without a database |

Every kind also follows [the module boundaries](../overview.md#module-boundaries-are-a-test).

### Seam packages

| Package | Holds |
| --- | --- |
| `play/link` | The plain types that cross to other modules ([Seams to other modules](#seams-to-other-modules)) |
| `play/live` | The live stream's hub |
| `play/playdb` | The sqlc queries (generated) |
| `play/seam` | The interfaces between `play` and a subject, the answers they share (the errors of `seam/errors.go`) and `ImagesPath` |
| `play/voice` | The voice generator and its fake |

### Subjects

| Package | Holds | Its row |
| --- | --- | --- |
| `play/conversation` | [The conversation of the scene](live-session.md#the-conversation-of-the-scene): the lines of a session, who reads each one, their voice and the master's typing hint | `play/voice`, `play/nudge` |

A subject may import `pgx` and Connect, because it runs its own queries and serves its own calls.
It has no subpackages: under `internal/play`, the checks on publishing, hints, writes and conditions read only the files directly in `play`, in each subject and in `play/seam`.

A subject takes from `play` what `seam.Play` gives: the queries, the logger, the clock, the roster, the campaign's images, the transactions of the write funnel (`TxOpen`, `TxOrNone`), `Send`, the mapping of database errors and the preparation of a shown image.
`play` also hands a subject its own state at `New` (for the conversation, `conversation.MessageDeps`).

- The adapter that implements `seam.Play` is unexported (`subject_seam.go`), so it adds to `play.Service` no exported way to open a transaction or to send.
- A subject asks `play` for the queries, the clock, the roster and the images at each call, so a swap that a test makes on `play` reaches it.
  The logger is kept at `New`, so a swap of `play`'s logger does not reach a subject.
- The calls of `PlayService` stay methods of `play.Service`, which pass on to the subject.

A new subject is a directory under `internal/play` with a row in `playSubjects` of `backend/internal/archtest/boundaries_test.go`, naming the other `play` packages it imports.
`TestPlaySubpackagesStayBelowPlay` fails for a directory in no list, and `TestPlaySubjectsStayApart` for a row with no package, an import its row does not allow and a subpackage of a subject.

### Logic packages

Logic that needs no store, no transport and no `Service` lives in a logic package:

| Package | Holds |
| --- | --- |
| `play/heldmsg` | The messages of a held action (RN-31) over their own values: what its kept request says, what the gate pins in it, the dice the effects added to it, the response of its answer, and the refusals that say what a held roll was for is closed (`ClosedBy`) |
| `play/castrow` | What the row of a cast made outside a combat keeps, over plain values: its audience from the scene, at the cast and at the finish of a long casting, who is out of it and who reads it, the timed duration, the rest that ends it, the dice faces and the API spellings of the row |
| `play/sourcenames` | The messages of an answer that name a feature next to its content key, and the names filled beside them |
| `play/damagesteps` | What a damage comes to after resistance, vulnerability, immunity and flat reductions, the steps as the store keeps them (JSON), the modifiers a sheet and an effect give (a sheet's resistance, immunity or vulnerability among them), and the Portuguese text of each step with the hiding of an effect the master does not show, and whether Relentless Endurance holds a damage |
| `play/cutting` | Cutting Words over plain values: which bards are asked about an NPC's check and which may still cut it at the answer (the setting, the hit points, the sight, the name the bard may read), the order and the states of the asks as the rows spell them, which kinds of roll a bard's "Perguntar" asks about in a combat (`AsksRoll`, for an enemy's roll and an ally's), the settled total, the checks the picker offers, the totals each bard's line of a group of cuts reads (`Chain`) and the master's line of a held action that was dropped (`Dropped`) |
| `play/against` | What a saving throw is against, from its source (a spell, an effect that lasts, a trap), for the advantages of a trait, a table feature or a magic item that hold against one kind of source |
| `play/advantage` | The roll modes as the database and the API spell them, the API's source kinds, and the sentence of each advantage source with the hiding of the ones a viewer may not know, and the list of an attack roll that agrees with its mode |
| `play/mirror` | Mirror Image's duplicates: the number the d20 needs, a duplicate's armor class, what an attack does to them and what each viewer reads |
| `play/enchant` | A spell cast on a weapon (Magic Weapon): which weapons it takes, the bonus on their attack lines and what the card says |
| `play/sourcenames` | The walk of a response for the messages that name the source of a roll |
| `play/shaping` | What `play` works out from plain values alone: a start's digest, a sheet's names, a spell's dice and a cast's reveal |
| `play/deathsave` | The death saving throw over plain values: its outcomes as an event keeps them and as the API spells them, and what a d20 does to it |
| `play/landing` | The square a teleport puts its caster on, over plain values: what refuses it with nothing spent, what makes the cast fail, the reach of each teleport spell and the sentence of the cause |
| `play/wall` | A wall (Wall of Fire) over plain values: the line or the ring a caster lays, its squares and the side that deals damage, the reading of a request's wall (the refusal is a typed error that `play` turns into the API's) and of a zone row's |
| `play/consumable` | The dice and the healing of a potion, the resistance it gives, the text of a consumable with no effect and the payload and the answer of the use of a consumable |
| `play/effectmods` | The modifiers and the definition of a catalog effect as one cast makes them: the `weapon_hit_damage` of a spell (the caster's share and the targets'), the dice and the weapon bonus a slot level gives and the claim on the temporary hit points an effect set |
| `play/effecttext` | The words of the card of an effect on a character: its own title, the whole length it was given (told only when the catalog gave it), the time it has left, its duration and source kinds as the API spells them, and the note of a hit effect on its part of the damage, the abilities in Portuguese, a list with "e", the line a cast's result says about each target, the modifier, the phase and the audience of an effect as the API says them, its tags, its save's sentence, the notes the master narrates and the reasons a turn option is off |
| `play/infusion` | The session event kinds of an Artificer's infusions, their payload and the characters a set of changes names |
| `play/steed` | The rules of Find Steed over plain values: the spells that reach the steed with the caster, the notes of such a cast, and the Intelligence floor read by Hideous Laughter |
| `play/autopass` | Which reaction windows pass by themselves and since when they wait (`Facts.Opened`), and when a wait nobody answered is over (`Due`: the 30 s or 120 s, the master's open step and the wait after a time with nobody watching) |
| `play/aid` | The arithmetic of Aid's bonus to the hit point maximum: what a new Aid raises, what an ending one takes back and what stays when one of several ends |
| `play/mount` | The turn options of a mount that carries a rider, over plain values: the rows it disables, the ones its driver does not read and the reason it gives for an action of the mount |
| `play/copies` | The labels of the copies of a creature in a combat ("Goblin 1", "Goblin 2"): the longest label and whether a label is a numbered copy of a name; the check of the names a casting gives its creatures |
| `play/moving` | The arithmetic of movement over plain values: the speed on each surface, how a creature moves on the grid, the cost of standing up and mounting, the limits of its jumps, the squares it can go to, is placed on and is pushed to, and the area a step enters |
| `play/freeroll` | The roll of the free dice roller: what may be asked, the dice, the formula and the log line, the roller's name, the payload of its event and its decode, and the proto of a roll |
| `play/tvstage` | What the table screen shows, over plain values: the screen of the mirror order or of the pin with its notice, whether a map may go to the TV, whether the Conversa does, the items of the master's panel with why each cannot be picked and whether a combatant of the party waits for its initiative |
| `play/floors` | The lowest number a die counts as (Reliable Talent and the table's `roll_minimum`): the floor of a d20 for a character's traits, what a stored roll keeps of it and how the API tells it, and the minimum on the damage dice with the dice it changed |
| `play/lucky` | The die the halfling's Lucky rolls again, over plain values: the reroll as events keep it, its text and its proto, which die shows the 1 and the automatic reroll of a save the app rolls |
| `play/traprolls` | What a fired trap does to the creatures it caught, over plain values: its attacks, its damage and each saving throw with the modes, the Lucky reroll and the floor, from dice the caller gives (generic over the die an effect adds to a save) |
| `play/critdice` | The extra weapon dice Brutal Critical and Savage Attacks add to a critical hit, and the name the damage line writes for them |
| `play/favorwords` | The words of the combat log's lines about the Inspiration (RN-43), for the master, the giver and the receiver |
| `play/nudge` | When each character was last nudged, and each campaign's master last signaled typing, in memory, with the cooldown between two signals |
| `play/rollbonus` | The fixed bonuses effects add to a roll: their sum and the sources of the roll that show them, hidden from a viewer who may not know them |
| `play/latejoin` | What the undo of a running fight's entry and initiative keeps, as plain values, what the rolls there left about the first turns and the place of a combatant and of the turn in the order |
| `play/groupverdict` | When no answer still to come can change the verdict of a group check |
| `play/loglines` | What the kind of a combat log line says, over plain values: who reads it, when the master acted for a player and its round group |
| `play/space` | The room a creature's space takes on the grid, over plain values: who holds each square, what keeps the master from putting a space somewhere and the square near another where it has room; the seen edge of an area |
| `play/tvline` | The sentence of a combat log entry on the table screen, which names no table content (RN-23) |
| `play/rollnote` | The circumstances behind a roll and the numbers effects add to it, as the roll keeps them, and what each reader reads of them (a source the master hides reads "Outra fonte") |
| `play/crossing` | What of a change of a combat a player reads, over plain values: the creatures inside each area, what only one of two states has, what who sees a creature reads of it as one value, and whether an area does something to who is inside it |
| `play/zonedef` | The catalog of the spells that keep an area (spell zones): what each zone does, its size, how it is placed and moves, the squares near a sphere, the zone of a table spell, the form a zone row stores (the spell's row, the squares and the members), the list of who is in an area without a map and its edit, and the rounds a zone has left |
| `play/zonemove` | Moving a spell's area by hand, over plain values: how far past its range a square is, where the sphere stops and whom it hits, the preview's answer, and what the undo of a move or of an edit puts back |
| `play/spellreason` | The sentence of a disabled spell of a turn's options, with the spell's name in it, and the reasons that keep the screen's short words |
| `play/spelloptions` | The cast options a character's table features offer, over plain values: the ones that fit a spell, the list the cast sheet shows and what the ones that apply do to the damage |
| `play/contestopts` | The grapple and the shove of a turn's options, and the standard Hide and Help, over plain values |
| `play/rulewarn` | The master's warning over plain values: the rules a master's call breaks, the ones confirmed or inherited, the `MasterRuleWarning` and what the action's event keeps |
| `play/reach` | How far a spell or an attack reaches, in a combat and out of one (touch, ranged, self), whether a target is beyond it, the distance in meters as the app writes it, the reasons a target is not in reach, the marking of the targets that Distant Spell range leaves in reach, the target list of a grapple or a shove, and a creature's natural reach (its stat block's longest melee attack, reach weapons apart; its sheet's with no known key) |
| `play/sight` | Whether one creature sees another now, over plain values: the observer's senses, blinded and deafened, the subject's invisibility, outline, hide and flight, the distance, and the answer of the fog map about light, walls and clouds; `Haze`, what clouds and magical Darkness put in the way on a map without fog |
| `play/checkpin` | The circumstances of a check kept with a roll that waits for an answer (`CheckPin`) |
| `play/conditions` | A combatant's list of conditions with some added or taken off |
| `play/sourcenames` | The names of the features an answer of an RPC names by their content key, and the name of an attack or action on a sheet |
| `play/puzzlereason` | The reason of the API for an error of `rules/puzzle` |
| `play/npcslots` | An NPC's spell slots in a combat: the count of what the fight spent, the slots free of a level or of the pact slots, and the table the master's card reads |
| `play/statblock` | The stat block action that an attack of an NPC's basic sheet was made from: by the name, cut to the sheet's length, then by the numbers when two actions share it; an action's Portuguese name, the action read as a spell, the names of the actions that pending damages come from, what a creature took of its Multiattack in the turn that is on, and the damage figures of an attack with the one in force; the line of the attack a legendary creature's option makes, in Portuguese (bonus, damage, reach), for the master's card |
| `play/lingering` | A concentration that outlives its combat: the cast that holds it, the game time it has left and who may read it |
| `play/settling` | What a change of a combat made outside its write read before its transaction, kept in the call's context, against the combat the transaction found under the lock |
| `play/featurestate` | The document of the state of a combatant's features (`combatants.feature_state`): its entries, when they still hold and the limits |
| `play/contestrule` | The plain part of the contests and special actions: the values the tables keep and how the API spells them, the notes of a check and their hiding, and the log lines |
| `play/puzzlerules` | The rules of a puzzle over plain values: the limits of the split information and of "Ao errar", the checks of an imported puzzle's "Ao resolver" target, parts and "Ao errar" (it reads the package as maps and a function that gives the new ids) |
| `play/apiwords` | The API's names and the sentences of plain values: a grid shape, the state word of the table screen, the critical rule, the line of a solved puzzle, a puzzle's symbols and a creature's sunlight trait |
| `play/puzzlekinds` | The kinds of puzzle (lights, lock, pillars, riddle, sequence, cipher): how each checks what the master wrote, starts, moves, is solved, its fewest moves and what a player reads of its configuration; its refusal is a typed error that `play` turns into the API's |
| `play/waitline` | What the open reaction windows a member does not answer say of the wait: who is waited for and what the first of them holds |
| `play/vitalsdiff` | What a change of a character's vitals is: the changes a heal and a damage on a beast form ask for, the states one ended, the payload of the event of a correction (the numbers before and after) and what a resource pool of the vitals reads as (uses left, name, recharge) |
| `play/spellarea` | How a spell's area of effect is laid on a grid: where its origin may be, its shape and its size |
| `play/words` | The words the rows and events keep for some of the API's enums, read both ways |
| `play/riders` | What a hit offers: the monk's offers, their choices and saves, a feature's push, pull or lasting effect (who may answer, when it opens, how far) and the line of an answered offer |
| `play/seconddmg` | The second creature of a weapon cantrip: who may be picked beside a hit's target, what it takes and its roll |
| `play/command` | When a creature does what its owner gives it, over plain values: the order to a creature its owner's bonus action commands, the attack a warlock gives up to the familiar of the Pact of the Chain, and options turned off with a reason |
| `play/seat` | Where a creature that its owner's bonus action commands sits in the order, when it is in the turn and whose place the order passes |
| `play/summoned` | What a casting that brings creatures records, over plain values: where a creature came from, the casting the roster keeps and the spell its concentration is on |
| `play/coverwire` | Taking a cover off what an attacker ignores it for, in a target list's entry and for a spell |
| `play/resourcepool` | A combatant found in the combat as the API says it, and the empty target list of a resource's action |
| `play/featurepay` | Whether a spell slot may pay a table feature's summon in place of a use, over plain values |
| `play/featureuse` | A feature's use read from a sheet and from the options of a turn |
| `play/critrule` | The table's critical rule as the rules read it |

A function of `play` that takes no `context.Context`, reads no query and is no `Service` method (a rule, a text builder, a calculation over plain values) moves with its tests when a change edits it, or the PR says why it cannot. The candidates are advantage, the log's text, the contests' calculations and the pure part of the undo kinds. A move lowers the cap by the lines that left `play`.

`battleplan` and `spellreason` hold, in the same way, the encounter builder's request and stored form, and the reason of a disabled spell.

A new logic package is listed in `playSubpackages` of `backend/internal/archtest/boundaries_test.go` with the subpackages of `play` it may import, and it:

- never imports `play`, `play/playdb`, `pgx` or Connect, and imports the other `play` subpackages only as its row lists (`play/link` always), never `play/seam` or a subject;
- imports no other module's packages beyond what [the module boundaries](../overview.md#module-boundaries-are-a-test) allow.

`TestPlaySubpackagesStayBelowPlay` fails for a logic package that is not listed, that is listed but missing, or that imports more than its row allows.

## Seams to other modules

`play` never imports another module.
It declares small interfaces; `cmd/api` wires an implementation into each.
The plain types that cross are in `play/link`, a package that imports nothing of `play`.

| `play` interface | Implemented by | What for |
| --- | --- | --- |
| `SheetLocker` | `characters.Service` | `LockSheets`: lock the living draft sheets in the transaction that opens a session (RN-01). Called only by `play`, after it checked the caller is the master |
| `VitalsKeeper` (embeds `RestKeeper`) | `characters.Service` | Read and change `character_vitals`: HP, slots, uses, hit dice, exhaustion, the maximum-HP bonus |
| `CombatRoster` | `characters.Service` | Who can fight; sheets, attacks, turn options, spells as the caster casts them, save bonuses, death confirmation, damage modifiers, scene options, party levels |
| `CombatDefaults`, `DiceModes` | `campaigns.Service` adapters | The table rules and the campaign's dice mode (RN-18, RN-24) |
| `MapKeeper` | `maps.SessionMaps` | The current map and its reveal, the shown image, images left with players, grid, tokens, battle points, scene points, treasure found in a session |
| `TerrainSource` | `maps.Service`, set with `SetTerrain` | The terrain (walls, difficult terrain, cover, doors) of the combat's grid |
| `FogSource` | `maps.Service`, set with `SetFog` | What the players see now of the combat's map |
| `TrapBook` | `maps.Service`, set with `SetTraps` | The map's traps, noticing, searching, triggering |

The other direction (`maps` calls `play`) goes through interfaces `maps` declares and `play.Service` implements: `LiveSession` (`OnScreen`, `OpenScenePoint`, `ImageOnStage`, `ImageShownTo`, `Publish`, `PublishToScene`, `PublishToUsers`, `AppendEvent`) and `TrapFirer`.
Because each side only needs the other's interface, `cmd/api` creates `maps.SessionMaps` first, then `play` with it, then `maps` with `play`.
`characters` reaches `play` through interfaces it declares and `cmd/api` sets: `SetLive`, `SetCreatureHost` and `SetReviewHost`.

## How a write works

A write locks, checks, changes, records and only then tells.

1.
   The call checks the caller (authz) and, for a master action, that the session is open.
2.
   One `db.InTx` locks the open session's row (`FOR UPDATE`), so two changes wait for each other.
3.
   It checks the idempotency key in `session_events`: a repeated key changes nothing, stores nothing and answers with the state as it is now; the same key with another request is `invalid_argument`.
4.
   It reads the other modules through the interfaces above, passing the transaction (`WithTx`; never the pool inside `InTx`, see [Architecture](../transactions.md#transactions-and-the-connection-pool)).
5.
   It writes the rows and one `session_events` row, with ids and numbers only (ADR-0007).
6.
   After `COMMIT` it publishes to the stream, on a context that outlives the call (`context.WithoutCancel`), so a client that hangs up never leaves the table without the hint.

Each event's `seq` is the session's next number, read with the row locked: no gap, no repeat.
`EndGameSession` locks the same row and ends an open combat in the same transaction.
Combat writes share one helper, `combatTx` (`combat_write.go`).
An event payload is at most 16 KiB of database text (a `CHECK` on `session_events`); an event that lists one record per creature is split past `eventPayloadBudget` (3,500 bytes), and one over `undoHelpersBudget` drops the lists only its undo needs (see [Undo](undo.md)).

## Privacy: who sees what

The server filters; the browser only draws what arrives (RN-10, RN-20).
What a player may not see stays out of the response, never blank or zero.

- Each stream event carries its own audience (everyone, the master, or one user), and the hub delivers only to the subscriptions in it.
- Most events are contentless hints (`encounter_changed`, `scene_changed`, `puzzle_changed`): the app reads the state again, already filtered.
- Armor class, an NPC's numbers, the DC of a check, a hidden combatant, a puzzle's answer and a clue's text never reach a player who may not have them.
- The leak tests (`internal/leaktest`) read every response and stream event as every person against a campaign with one hidden thing of each kind; a new RPC must be classified or the test fails (see [Architecture](../../testing.md#leak-tests-rn-10)).
- A test that proves something absent looks for a unique needle and has a positive control (see [Contributing](../../testing.md)).

A question about the caller's role goes through the reader.
The reader is `combatViewer` and its questions, built by `viewerOf`, `viewerFor` or `combatTx.viewer`.
The scene's players are read through `sceneViewersOf` or `readsScene`.
The build runs `TestRoleQuestionsGoThroughTheReader`, which holds the rule.
`reader_exceptions.txt` lists the places that still ask without the reader, and its queue only shrinks.

## Pages

[Live session](live-session.md) · [Vitals, rests and class resources](rests-and-resources.md) · [Item charges and ammunition](item-charges.md) · [Held rolls](held-rolls.md) · [Scenes and stage](scenes-and-stage.md) · [Combat](combat.md) · [Attacks and damage](attacks-and-damage.md) · [Movement](movement.md) · [Spell zones](spell-zones.md) · [Casting](casting.md) · [Reactions](reactions.md) · [Readying](readying.md) · [Death and revival](death-and-revival.md) · [Contests](contests.md) · [Lasting effects](lasting-effects.md) · [The master's Inspiration](favor.md) · [Table rules in combat](table-rules.md) · [Theatre of the mind](theatre.md) · [Undo](undo.md) · [Combat log and events](combat-log.md) · [Highlights and summary](highlights-and-summary.md) · [Combat under fog](fog.md) · [Traps](traps.md) · [Creatures](creatures.md) · [Encounters](encounters.md) · [Puzzles](puzzles.md) · [The free dice roller](free-dice-roller.md) · [The table screen](table-screen.md) · [Feature state](feature-state.md)
