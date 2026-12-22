# Stage 1: what the master's "Desfazer" leaves behind

Measured on `test/undo-measure` at ccf1e2c (the app's code is that of `main` at 34d9261).
Paths are under `backend/internal/` unless said.
A difference is what the undo left other than it was before the action, in the tables `play` writes or in what the master and the three players read.

## In short

| | The suite's undos (part 2) | The random player (part 3) |
|---|---|---|
| Undo calls | 631 | 6,296 |
| Compared | 528 | 6,296 |
| With a difference, or with a line of the action still in the history | 127 | 581 |
| Refused though nothing after the action should refuse it | none found | 0 |

They come down to **19 causes** (one cause is what one fix closes), 5 differences `undo.md` accepts, and 9 nobody could notice.
9 of the causes were seen by the player only, 6 by the suite only, and 4 by both; the numbers of each are in its row.
Every cause was seen in a run. What a cause does later at the table is, where I say so, read in the code and not played.

## How it was measured

**Sabotage check, before the counted runs.** I took the "before" of the attacks made out of the attack's event (`play/combat_attack.go:803`) in a separate copy.
The comparison named `combatants.attacks_made` in the 4 undos of `TestUndoKindAttackRolled*`. The line was put back.

**The suite.** The tests of `play` and `leaktest` that call the undo (376 of them reach the call), on PostgreSQL; no test failed.
I ran them a second time on the head of this report, because a fix to the comparison came after the first run. Both runs gave the same undos and the same differences; the numbers here are the second's.

| Result of the 631 calls | Number |
|---|---|
| compared | 528 |
| refused by the app, as the test asks | 96 |
| could not be judged: another writing call ran at the same time | 5 |
| a retry of an undo already made | 2 |

The 5 (7 in the first run) are all `TestUndoOfASwapCrossingASetEquippedTakesTurns`, which crosses two calls on purpose: about 1 in 100.
The 96 refusals: another action was the last (59), nothing to undo (12), the target changed since (4), a bad or foreign request (16), a reaction pending (2), and one each of combat ended, the giver cannot receive, the sheet's gear changed. The tests expect each.

**The player.** 8 fights x seeds 1 to 20 x 60 steps, all 160 to the end, on PostgreSQL.

- 9,600 steps, 14,674 actions, 6,296 undos, 3,287 actions left for good. Nothing refused an undo, and every undo could be judged.
- The fights, step rules, weights and what is left out are in `undo-measure/makeup.md` (4e504af), pushed before the run.
- The first counted run was killed by the machine for memory after 119 fights: the watch keeps every picture of a process. The same seeds ran again on the same head, five seeds to a process, and only this second run is counted. The first run's last 3 undos had pictures that timed out.
- The 119 fights played twice took the same steps every time. 115 also gave the same differences. Of the other 4, two held the timed-out pictures, one names random ids in a list of marks, and one lists two offers of the same instant in another order.

**2,342 picks the app refused**, by reason: action already used 693, reaction pending 202, not your turn 163, familiar's sight blocked 98, too far 94, wrong kind of legendary action 92, cannot act 89, contest not awaiting 86, the mount's move used 72, Inspiration to oneself 69, already has Inspiration 68, not one of the attacker's attacks 53, pass pending 45, action takes no targets 41, a player's combatant is never hidden 40, combatant not found 38, Ready on another's turn 36, and 363 of smaller reasons, each under 30.

**What changed in the player after the makeup was pushed, and why.** All three came from the review of the player, before the run:

- The Inspiration is now also spent on contests and concentration saves, and no longer sent with a cast that is not a single attack roll. It was refused there, so it measured nothing.
- The limit of forty options holds for the whole step. A chain could try three times as many.
- Two damages with the same name are ordered with their critical, so that the same seed plays the same fight.

The fights, seeds, weights and steps are as written.

## Undos of each undoable kind

| Kind | Suite | Player |
|---|---|---|
| action_readied | 2 | 113 |
| action_taken | 54 | 716 |
| attack_rolled | 86 | 771 |
| combatant_dismounted | 2 | 13 |
| combatant_mounted | 5 | 65 |
| combatant_moved | 48 | 1,435 |
| conditions_set | 14 | 719 |
| damage_applied | 19 | 149 |
| damage_discarded | 8 | 64 |
| damage_rolled | 45 | 399 |
| death_save_rolled | 6 | 94 |
| familiar_sight | 2 | 11 |
| favor_granted | 7 | 377 |
| favor_pass_canceled | **0** | 21 |
| favor_pass_refused | 1 | 14 |
| favor_passed | 3 | 15 |
| feature_used | 4 | 26 |
| gear_swapped | 11 | 144 |
| hide_resolved | 2 | 23 |
| hit_points_adjusted | 14 | 267 |
| legendary_action_spent | 3 | 74 |
| reaction_declined | 9 | 201 |
| reaction_used | 9 | **1** |
| readied_fired | 5 | 72 |
| spell_cast | 144 | 456 |
| trap_triggered | 15 | 28 |
| wild_shape_ended | 4 | 8 |
| wild_shape_started | 6 | 20 |

## The causes

"Repeat" is a test, or `fight/seed@step` of the player. "S" is how often the suite showed it, "P" the player.
A step is repeated with the command at the end.

### An effect or a choice is lost

| # | What stays wrong after the undo | Repeat | S | P | Where the "before" is missing |
|---|---|---|---|---|---|
| 1 | The end of a concentration is undone, but **the spell's area does not come back** to the map, and its "ended" line stays in the log. The caster concentrates on a spell with no area. | baixo/11@10 | 0 | 4 | `play/lasting_effects.go:801` deletes the zones; the event keeps the effects and creatures, not the zones; `endedConcentrationBack`, `play/combat_undo_kinds.go:1295` |
| 2 | **Reckless Attack or Rage used while already on.** The new state replaces the old; the undo removes the new and the old is gone. The barbarian loses the advantage, or the rage. | armas/6@8 (reckless), teatro/8@33 (rage) | 0 | 18 | `addState`, `play/combat_states.go:83`: the state it drops is not kept |
| 3 | **A rage that a condition ended** (unconscious) does not come back when the condition is undone, and its "ended" line stays. | teatro/6@35 | 0 | 1 | `endRage`, `play/combat_states.go:141`: the rows it deletes and the flags it clears are not kept |
| 4 | **A grapple that ended with the change** does not come back: the hold is gone, and once the "grappled" condition with it. | teatro/14@22, baixo/9@44 | 0 | 2 | `endHold`, `play/combat_contests.go:1492`, and `releaseHold`, `:116` |
| 5 | **A reaction question the master's condition closed** stays closed. The creature is no longer unconscious and its readied action no longer asks. | montaria/20@44 | 0 | 1 | the event of `conditionsWrite`, `play/combat_conditions.go:112`, does not keep the closed windows, as the discard of a damage does (`closed_windows`) |
| 6 | **The ki of a Deflect Missiles throw back** stays spent, and the missile cannot be thrown again. | TestDeflectMissilesAndItsThrowBackKeepOneRecord | 1 | 0 | `closeThrow`, `play/combat_attack.go:892`: neither the ki nor the window is in the attack's event |
| 7 | **A pass of the Inspiration** (accepted, refused or canceled) is undone, but the player's question does not wait again: it must be asked anew. `favor.md` says so for the refusal and the cancel; `undo.md` does not. | TestUndoOfARefusedPassOnlyClosesTheLine, ki/5@15 | 4 | 50 | `takeBackFavor`, `play/combat_undo_favor.go:53`, and `takeBackPass`, `:71` |
| 8 | **Creatures that a second cast sent away** come back out of the turn they were in. | TestASummonedTableCreatureLeavesTheEntriesWhenNoneIsHeld | 1 | 0 | `play/queries.sql:954` sets the turn to idle; `rejoinCreatures`, `play/combat_creatures.go:559`, does not put it back |

### Something stays that should have gone

| # | What stays wrong after the undo | Repeat | S | P | Where the "before" is missing |
|---|---|---|---|---|---|
| 9 | **The offer of Stunning Strike** stays open after the monk's hit is undone, and can be answered with no hit behind it. | ki/19@13 | 0 | 3 | `attackRolled`, `play/combat_undo_kinds.go:248`; the offer (`play/combat_riders.go:127`) names no damage, and the undo deletes only offers that name one (`:579`) |
| 10 | **"Attacked a hostile creature this turn"** stays on the raging barbarian after the attack is undone, so the rage does not end with the turn when it should. | teatro/8@3 | 0 | 3 | `keepRage`, `play/combat_attack.go:766` |
| 11 | **Concentration on a cast that was undone.** A caster paralyzed by its own Hold Person loses the concentration in a second event. The first undo takes the cast; the next one gives the concentration back, on a spell that is no longer cast. | magia/16@49 | 0 | 1 | `dropConcentrationIfIncapacitated`, `play/lasting_effects.go:521`, writes its own undoable event inside the cast |
| 12 | **The "caught by the area" line** of Grease or Entangle stays in every player's log after the cast is undone. | TestGreaseUndoOfTheCastRestoresTheZoneAndTheCondition | 4 | 0 | `chainCastZoneCatch`, `play/combat_undo.go:190`, passes over the line and does not take it along |
| 13 | **The line of a reaction used beside the roll** stays after the roll is undone (Protection, in every log; Legendary Resistance, in the master's). | TestUndoTakesProtectionBackWithTheAttack | 4 | 0 | `chainProtection`, `play/combat_undo.go:293`, and `chainResistance`, `:320` |
| 14 | **The "form ended" line** stays in every log after the damage is undone and the druid is a beast again. | TestMR037_WildShapeDamageGoesToTheBeast | 2 | 0 | `chainShapeAndSight`, `play/combat_undo.go:268` |
| 15 | **The explored map** keeps the squares a character saw on a move that was undone. | TestRN10_FogCombatTheUndoOfAMoveTellsTheFog | 2 | 0 | `CombatMoved`, `maps/fog.go:1090`: the memory only grows |

### A value comes back different

| # | What stays wrong after the undo | Repeat | S | P | Where the "before" is missing |
|---|---|---|---|---|---|
| 16 | **When a creature died.** A heal of a dead creature is undone and it is dead again, but since now: another round, another place in the order. The master reads the round, and Revivify counts its minute from it. | lenda/14@59 (round and place), natureza/7@26 (place) | 0 | 2 | `SetCombatantHitPoints`, `play/queries.sql:383`, works them out again; the event's hit points do not hold them |
| 17 | **"Full" becomes a number.** A character whose hit points were never set is stored as "full, whatever the maximum becomes"; the undo stores today's number. A maximum that rises outside the sheet (a table state) then leaves the character short. That later step is read in the code, not played. | lenda/1@3 | 15 | 88 | `putVitals`, `play/combat_undo_kinds.go:158`: the event holds the number, not that it was never set |
| 18 | **The order of who has the Inspiration.** Given back, it is new, so the character goes to the end of the master's list. It needs two holders; the runs show only the new time. Read in the code. | TestFavorUndoOfACombatRoll, armas/18@12 | 17 | 38 | `favorGiveBack` and `takeBackPass`, `play/combat_undo_favor.go:79`: the row is made again, with its time |

### One "Desfazer" stops halfway

After one undo the fight should be a state the table was in or could be in. In these it is not.

| # | What the table sees after one undo | Repeat | S | P | Where |
|---|---|---|---|---|---|
| 19 | **A trap undone apart from the step onto it.** The trap is armed again and the creature stands on it. Two undos put everything back. `traps.md` describes the two steps; `undo.md` does not accept the state between. | montaria/20@1; mount: montaria/16@4; dismount: TestMountedCombat_ADismountOntoATrapFiresIt; Misty Step: TestMistyStepOntoATrapFiresIt; readied move: TestAReadiedMoveThatWalksIntoATrapIsUndoneInTwoSteps | 6 | 28 | the firing is an action of its own: `trapTriggered`, `play/combat_undo_kinds.go:689` |

Cause 11 is of this sort too: after its first undo the log still offers the loss of a concentration that never was.

## Differences `undo.md` accepts

| What stays | S | P | The sentence of `docs/architecture/play/undo.md` |
|---|---|---|---|
| The door a move opened, and its line | 3 | 0 | "a door a move opened (it stays open after the undo)" |
| The readied action a defeat or a dismissal lost, and its line | 2 | 0 | "the `readied_lost` line of a defeat or a dismissal is written before the change's event and passed over by its undo (`chainReadiedDefeat`): the row stays lost" |
| The event of an opportunity offer a move made. The offer itself goes, and no log shows it | 4 | 239 | "the opportunity offers a move made (an offer the master makes by hand closes the chain instead)" |
| The event of a hiding an action ended. The hiding comes back, and no log shows it | 6 | 30 | "and a hiding an attack ended" |
| The events of creatures that came or went with a cast or a concentration. No log shows them | 22 | 0 | "the creatures a cast made or an ended concentration dismissed (`creature_summoned`, `creature_dismissed`)" |

The last three sentences only say that the event does not stop the undo. Nothing a person reads differs, so I count them here.

## Differences nobody could notice

No read of the master or of a player differs because of these, except where the row says so, and no later action goes differently.

| What stays | S | P | Why it does not matter |
|---|---|---|---|
| A row of `character_vitals` made with its defaults, or an empty list turned into zeros (slots used, slots created, hit dice) | 21 | 96 | No row, an empty list and zeros are all read as "nothing used". The hit points of the row are cause 17. |
| A zero, or an empty row, in an NPC's counts of uses (`slots_used`, `npc_spell_use`) | 8 | 50 | A missing count is read as 0. |
| A reaction question about something undone, kept as closed or answered | 15 | 24 | A closed question is history: no screen lists it and no call opens it again. |
| `pending_damages.taken` is 0 where it was empty | 1 | 6 | Both places that add it up read empty as 0 (`combat_concentration.go:111`, `combat_landing.go:164`). |
| Who gave the Inspiration is empty when it is given back | 17 | 38 | Nothing reads that column. The time of the row is cause 18. |
| The refund question of a roll, kept as answered | 7 | 0 | The Inspiration is back, so there is nothing to return; the master's question is closed, as `favor.md` describes. |
| The mark of a table feature used in an earlier turn is gone | 1 | 0 | The mark counts for its own turn only, and that turn is over. |
| The roll that waited for a die or an answer (Bardic Inspiration, a new roll, Protection, Legendary Resistance) does not wait again | 25 | 3 | Here people do see a difference: the question is gone. The undo goes back past it, to before the roll was made, with the uses given back. The table was in that state, so it is no cause. The lines left are cause 13. |
| Times only: when a hiding began (6 and 30), when a canceled pass closed (1 and 5) | 7 | 35 | No screen shows them. One query lists the hidings by that time, but its readers only look a hiding up by its creatures, so the order changes nothing. No query sorts by when a pass closed. |

Two more differences come from tests that write the database by hand between the action and the undo (a level lowered, an old event without its cost). No call of the app makes them.
A row can hold more than one of these, so the columns add up to more than the undos with a difference.

## What the tests cannot see

- **What nobody plays.** The makeup lists it: species, feats, multiclass, magic items, most subclasses, maneuvers, doors, fog, light and terrain, consumables, rests and sheet edits between the action and the undo, two calls at once. The suite has a few of these; the player none.
- **Rare kinds.** `reaction_used` was undone once by the player and 9 times by the suite, `wild_shape_ended` 8 and 4, `combatant_dismounted` 13 and 2. A cause there can still be hidden. So can one in a kind with many undos but few of the same sort: a raging barbarian that takes damage, for example.
- **What the pictures leave out.** The tables on the left-out list, each with its reason (`platform/undotest/tables.go`); the notices sent to the screens; and the reads that are not in the picture, among them the map's own screen and the list of the Inspiration. For causes 7, 15 and 18 the difference was seen in the tables, not in a read.
- **Exact times and numbers the database gives.** They are recorded apart, and a wrong time shows only because I looked at that list.
- **An undo that should be offered and is not.** The player undoes only what the log offers. It counts an action that offers no undo as done for good (3,287 times, most of them turns and contests), and does not judge if an undo should have been there.
- **What a leftover does later.** The comparison looks right after the undo. Consequences were not played.
- **CockroachDB.** Both counted runs are on PostgreSQL.

## To run it again

One step of the player, for example natureza/10@30, from `backend/` with `MEURPG_TEST_DATABASE_URL` set:

```bash
MEURPG_UNDO_PLAYER=/path/player.jsonl MEURPG_UNDO_PLAYER_FIGHT=natureza MEURPG_UNDO_PLAYER_SEEDS=10 MEURPG_UNDO_PLAYER_STEPS=30 go test -count=1 -timeout 20m -run TestUndoRandomPlayer ./internal/play
```

The counted run is seeds `1-5`, `6-10`, `11-15` and `16-20` with 60 steps and no fight named, one after the other (about 26 minutes in all).

The undos of the suite, from `backend/`:

```bash
MEURPG_UNDO_WATCH=/path/undo.jsonl go test -count=1 -timeout 60m ./internal/play ./internal/leaktest
```
