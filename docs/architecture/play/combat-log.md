# Combat log and events

Every combat change becomes a `session_events` row, and the combat log is built from those rows on every read (ADR-0007).
`ListCombatLog` has no table of its own, so the history and the log cannot disagree.
The code is `combat_events.go`, `combat_log.go`, `combat_log_rolls.go` and `combat_write.go`.

## The log

`ListCombatLog` builds the log from the combat's `session_events` (the `encounter_id` column), from the latest round to the first.
Each line is structured (kind, round, who did it and to whom, the attack or action and its Portuguese name, the rolls, the result, the damage and type); the Portuguese sentence is the app's (`logLine` in `combat-log.ts`, one builder per kind).
An attack's events (the roll, the damage, the "Aplicar") become one line, the attack's.
A [hit with no damage](attacks-and-damage.md#damage-figures-of-a-stat-blocks-attack) has no damage events: its line says it hit and has no `damage`.
The master's "Aplicar" or "Descartar" of an area's or an effect's damage that waited joins the line that opened it.
A line also names who its action made fall prone (`CombatLogEntry.fell`, "Toren ficou Derrubado."), for every kind of line; a creature the line already calls prone is not in it.

A combatant the master took out of the running fight (`RemoveCombatant`) has no row, but the lines written before read the same to each reader.
The `combatant_removed` event keeps `gone`: the combatant and the creatures that left with it, each with the id, name, kind, player, character, whether it was hidden and what its sheet is read with.
`withLeft` (`combat_log_known.go`) turns the event into combatants for the log, the highlights and the summary, so a creature that was hidden when it left stays unnamed to the players.
A creature that its player sends away in the fight (`CreaturesLeaving`) keeps its name in the same way, and its dismissal writes no line.
An event with no `gone` is read as before: it names a player's character alone.

The log contains: the start and end of the combat; attacks (with the damage, the amount the master applied in place of the rolled one, and the concentration reminder); spells cast (one line with the result on each target); reactions; death saves and the confirmed death; conditions and the end of concentration; standard and feature actions; the movement on turn; a rider's mount and dismount; and, for the master only, an NPC's HP adjustment, the show/hide, the monsters added (`COMBAT_LOG_KIND_MONSTERS_ADDED`, also before round 1), the legendary actions spent on a text option (`COMBAT_LOG_KIND_LEGENDARY_SPENT`) and the offers made by hand.
The line of a legendary spend reads "Draco gastou 2 ações lendárias: Wing Attack", the option as the SRD names it.
A save the master made a success with Legendary Resistance is, for the master, the effect line (`COMBAT_LOG_EFFECT_CHANGE_SAVED`, with `resisted`, `resisted_left` and the roll that failed) or the concentration line that names the failed roll and the choice.
A save of a spell the master turned into a success is, for the master, the spell line with the failed roll, the choice (`resisted`) and the uses left (`resisted_left`).
A rider's save the master turned into a success is, for the master, the rider line with the failed roll, `resisted` and `resisted_left`; a player reads a save that passed.
The window and its answer write no line of their own.
A player reads the line of a save that passed: no roll, no count, no name for the trait.
A legendary attack or move is the ordinary attack or movement line, which says nothing of the spend.
No player reads the master's line, the event (`legendary_action_spent`, secret) or the stream change it sends.
A Recharge roll at a creature's turn start is, for the master and for the player who controls the creature, a line (`COMBAT_LOG_KIND_RECHARGE_ROLLED`, `CombatLogEntry.recharge`) with the action, the d6 and whether it recharged.
No other player reads that line, the event (`recharge_rolled`, secret) or any change for it, and the log of those players is the same with or without the roll.
An attack that made a power attack carries `CombatLogEntry.power_attack` (`CombatLogPowerAttack`: `key`, `name_pt`, `penalty`, `damage_bonus`, `hidden`).
The master and the attacker's player read all of it, and the app writes "ataque poderoso (−N no ataque, +M no dano)" with its signed formatter (`signed` in `core/effects/effects.ts`, used by `core/combat/power-attack-text.ts`).
For another player the app prints no key, number or name, and writes only "usou um ataque poderoso", whether or not the master hid the feature.
`name_pt` for them is the feature's name, or "Outra fonte" when the master retired or switched off the feature (`hidden`); the app does not print it.
A swap of gear (`COMBAT_LOG_KIND_GEAR_SWAPPED`, `CombatLogEntry.gear_swapped`: the piece's name, `weapon`, `shield` or `armor` (the master's alone), drawn or stowed, and the cost `free`, `action`, `extra_action` or empty when the master made it) is a line for the master and the character's owner alone, on any map; no other player reads it, the event (`gear_swapped`, secret) or the hint that the log changed, and the master's undo of the swap takes the line away from both. When the master made the swap the line ends with "(pelo mestre)".
A use of an item (`CombatLogEntry.item_use`, `ItemUseLogLine`: the item's name, the amount, the charges left and the most, the d20, the outcome and, for ammunition, the piece's name) is a line for the master and the character's owner alone.
The three kinds are `COMBAT_LOG_KIND_ITEM_CHARGE_SPENT`, `COMBAT_LOG_KIND_ITEM_LAST_CHARGE_ROLLED` and `COMBAT_LOG_KIND_AMMUNITION_SPENT`; see [Item charges and ammunition](item-charges.md).
No other player reads the line, its event (secret) or the hint that the log changed.
The roll is in no player's revision, the controller's included: the turn start already changes it.
What a table feature's `on_event` hook gave (the hit points, the temporary hit points, the uses it spent and restored) is in the line the death save (`CombatLogDeathSave.hook`) or the damage (`CombatLogDamage.hook`) already writes, and what a table action gave in the line of the action (`CombatLogDamage` with `healing`, `amount` and `temp_hp_gained`); the master and the character's own player read the numbers and everyone else reads the line without them (RN-10). The event keeps the feature's key, never its name; the line names it.
Movement lines carry `distance_ft`, `distance_dft` and, for a walk, `spent_dft` with `move_dragging` and `move_crawling`: what the movement really spent (the path's cost doubled again by a drag and by a crawl).
The line says the second number only when it differs from the distance, with the reason in words (another creature's space and difficult terrain, "arrastando", "rastejando").
The master's free move, a jump that drags nobody, and the "gastou 6,0 m de movimento" of a combat without a map carry no `spent_dft` and say the distance; the numbers are those the panel already shows every player.
The damage line of an attack names a spell's hit effect that counted: "(<efeito> incluído)".
It reads the `hit_effect` flag of the damage's parts, never the key, so a hidden effect adds nothing to the line.
A damage typed by damage type keeps its sum on one part of the group (the others have sum 0 and no faces): the dice notes and the master's part table read the sum on that part ("Adaga 1d4 + 3 = 9") and the others as "Gume Afiado 1d8 (somado em Adaga)", never "= 0".
The web finds the pair by the damage type key alone (a counted dice part with no faces and sum 0, beside a counted one of the same type with a sum), so it needs no field; another player reads a group that holds a part hidden from them as one row, the visible parts' names with "Outra fonte", the damage type and the group's sum (RN-10), so the pair is not looked for there.
The save of a spell's hit effect is a `HIT_RIDER` line that names the spell (`key_name_pt`; "Outra fonte" and no key for a reader who did not cast the spell when its audience is not all players) and, on a failed save that gave a condition, the condition (`condition_name_pt`) and how long it lasts (`duration_text`: "até o fim do próximo turno dele" or "até o fim da magia"); a reader who gets "Outra fonte" for the spell reads "até o fim do efeito" in place of "até o fim da magia", which would say a spell is behind the line.
It also names the ability of the save (`save_ability` and `save_ability_name_pt`: "wis", "Sabedoria") to the same readers who read the spell's name; a reader who gets "Outra fonte" reads both empty, and the web then writes "teste de resistência" alone.
The master, the attacker's player and the target's player read it, except that a line of an effect hidden from the players (`EffectHidden`) is the master's and the attacker's player's, with the outcome and the condition and no numbers, and the spell's name only for who cast it or when its audience is all players ("Outra fonte" otherwise); no other player reads the line, and the d20, the total and the DC follow the rules of any rider.
A defeated NPC has no such line: a hit that kills it rolls no save.
A failed save that pushes a creature (Thunderwave, the Open Hand push) shows in the line of the cast or of the rider.
`pushed_ft` is the distance and `push_stopped` says something ended the push early.
`push_no_map` says the combat has no map.
A creature that saves has none of them.
A readied action has three lines: `ACTION_READIED`, `READIED_FIRED` (status `FIRED` or `IGNORED`) and `READIED_LOST`.
The detail (`readied`, `readied_fired`, `readied_lost`: the trigger, the held action, the status) is the master's and the readier's player's.
Another player reads the line with the actor alone; a hidden readier's lines are the master's alone (see [Readying](readying.md)).
The `ACTION_READIED` line of a spell carries its slot (`spell.slot`) for the master and the readier's player.
The line of a cast, of a change of conditions or of a readied action says that it ended a concentration in `concentration_ended`; `concentration_ended_key` is the master's and the caster's player's.
The line of the action that starts a rage has neither field.
When the ended concentration held a readied spell, and on an `ACTION_READIED` line, both are the master's and the readier's player's.
A readied spell's pass and the end of its concentration write `READIED_LOST` (status `IGNORED` or `BROKEN`), which names the spell for the same two.
The fire itself writes no line: the window tells it.
Initiative, turn order and NPC reinforcements are not log lines.
A corrected initiative is one (`COMBAT_LOG_KIND_INITIATIVE_CORRECTED`, `CombatLogEntry.initiative`: the two totals, the round it is worth from, `0` at once, whether it was taken back, and how many move together), with `undoable` while it is the last action.
The line of a player's character or of its creature is read by whoever sees it; an NPC's is the master's alone, and no player gets its event or a hint that the log changed.
A player's character that comes into a running fight is one (`COMBAT_LOG_KIND_COMBATANT_JOINED`), a `combatants_added` event of its own, read by whoever sees the combatant.
The answer to a feature's offer is a `HIT_RIDER` line with the feature's name (`source_name_pt`); one that leaves a lasting effect has `choice` APPLY, and when that effect is not every player's to read, the line is the master's, the attacker's player's and, unless the effect's lines are hidden, the target's player's.

| What | The master | The player |
| --- | --- | --- |
| A line with a hidden combatant (now, or when it happened) | Yes, with `hidden` on ("Só o mestre vê") | None: not the id, the name or "waits hidden" |
| The line of an effect added, changed or ended, by its caster | The actor, and the `hidden` mark never comes from the caster | Judged by the targets; the actor only for who owns it or, on a map with fog, saw it when the line was written, and not while it is hidden or out of the combat |
| A combatant the master shows later | | The new lines; the old ones (made hidden) stay out (each event stores `secret`) |
| The dice (d20 and damage) | All | Only their own character's; for the others, the result and the damage they suffer or cause |
| A spell target's save | The dice, the bonus and whether the bonus is known | The result as a word; the dice only if the target is their character (never an NPC's); the DC, only the caster |
| A casting that touches a hidden one | Yes, with `hidden` on | No line |
| The amount the master applied in place of the rolled one | Both | Only what the character took |
| What the temporary HP of a character already at 0 took (`temp_hp_absorbed`) | Yes: "tudo nos PV temporários" or "(5 nos PV temporários)" | Only of their own character |
| The reaction notice (Shield) | All, with the attacker | Only their own character's, without the attacker and the blow's total |
| An NPC's Parry used by the server | The line "<name> aparou (+N CA): T contra CA A, o ataque errou." (`COMBAT_LOG_KIND_REACTION_WINDOW`), and the attack's own line, a plain miss | The line "<name> aparou o ataque." when the master has hidden neither the creature nor the attacker from them, with no number, and the attack's own line, a plain miss |
| An NPC's Parry answered in a window ("Perguntar") | The line "<name> aparou (+N CA)" with the total and the armor class, and the attack's line stopped by a reaction (`stopped_by_reaction`) | No line of the reaction; the attack's line is a plain miss (`stopped_by_reaction` unset, no armor class), or a hit when Parry did not turn it |
| A Parry that changed nothing | No line | No line |
| A Cutting Words line while the replayed roll waits for its roller | The die and "(aguardando a rolagem)", with no total, armor class or outcome | "diminuiu", the same text whatever the question; completed only when that player hears the final event |
| Conditions | All | Those of the combatants they see |
| Who fell prone (`fell`) | All | Their own characters and the creatures they see; never one hidden now, or hidden or unseen by them when it happened |
| "Morrendo" | Yes | Never: "Caído", with the counts (public unless the table hides them); "Estável" and "Morto" are for all |
| HP after the damage (`hit_points_after`) | Yes | Never (RN-20) |
| Anyone's AC | Not part of the log | Never |
| An NPC's HP adjustment, show/hide | Yes | None |
| An NPC's Hide attempt | The line, and what was decided | "Tentou se esconder" of an NPC they see, with no total; never the decision (see [Contests](contests.md)) |
| A Help with an attack | The line | None when they do not see the helper, the ally or the creature aimed at |
| `undoable_event_id`, `undoable` | The last action | Never |
| `undo_step` | The step of that event, when the line's words would not say it (see [Undo](undo.md)) | Never |

On a fogged map, each event is also stamped with the users who saw its NPCs (see [Combat under fog](fog.md)).

An effect that ends because its creature left the area that held it, or because the area went with its caster (reason `left_area`, [Spell zones](spell-zones.md#the-save-question-the-end-and-the-other-effects)) has a line for each effect that ended (a creature with the effect of the cast and the one of a catch has two), written when it ends as the line of any other ended effect, and taken back by the undo of the change; a removal has none.
The master reads it, and so does the player of a character or creature that left (`OwnerOnly`, whatever the effect's audience: the line says where the creature was).
The line of a creature outside the party is `Secret`, so nothing of it moves a player's `last_seq`, delta read or stream.

## Reading the log again

`ListCombatLog` answers with the whole log or with what changed after the number the app holds.
The app sends `since_seq`, the `last_seq` of its last answer; 0 asks for the whole log.
The answer carries `last_seq` (the number to send next time) and `full` (the rounds replace everything the app holds).
A delta holds the entries whose newest event is above `since_seq`, and the app puts each in place by id, in the round and the place it already has.
An entry that a later event joins (the damage of an attack) takes that event's number, so it comes again and replaces its old copy.
For a player, only an event the player hears of joins the number: one that is secret, that the fog keeps from them, or that adds only creatures they are not given (the master adding a hidden NPC to a firing the table saw) leaves the entry's number where it was, because it changes nothing they read.
The entry's own first event always counts: it is the line, and a player who is given a line the table is not (a reactor's own player) is given its number.

`last_seq` is a number of `session_events.seq`; so is `CombatLogEntry.seq`, which only the master reads.
A player's entries carry `seq` 0: the numbers of the entries a player reads would have gaps where an event they may not see sits.
The number of a player's answer is built from the same rule as the entries: the highest number among the entries they read (each one counting only the events the player hears of, see above) and the events that would have asked for the whole log; no event they do not hear of reaches it, whether it sits on a line of its own or joins one they read.
They are unrelated to the live stream's `session_seq`, the hint number ([Live session](live-session.md#the-hint-number)): two counters, never compared.

### A zone's damage line that waits for a roll

The line of a zone's damage with no save is written before the roll, with `awaits_roll` ([A damage that waits](spell-zones.md#a-damage-that-waits)).
The app then says the damage is still to be rolled, never an amount of 0.
A damage discarded before it landed sets `discarded` on the line instead ([Discarding](spell-zones.md#discarding-a-damage-that-waits)).
An attack's or a cast's line that was never rolled reads "o dano foi descartado": it carries no amount, damage type or dice.
The end of a fight discards every damage that is still open, except a trap's rolled damage, which is kept for the master ([Traps](traps.md)).

### A reaction line that waits for a roll

A Cutting Words that takes a die off a held roll (an attack, a spell attack, a damage roll or a check) writes a line that is pending until the roll is written: while another window of its group is open, or while the replay waits for its roller (a Bardic die or Lucky).
While it is pending, the master reads the die and "(aguardando a rolagem)", and no one reads a total, an armor class or an outcome.
Every player reads the same neutral "diminuiu", whatever the question.
The event that ends the roll completes the line, linked to it by the reaction's group: `attack_rolled`, `spell_cast`, `damage_rolled`, or a check's `contest_started`, `contest_resolved` or `hide_attempted`.
The completed line of the master reads the totals. A player's says whether an attack still hit, and keeps "diminuiu" for a damage or a check.
A player's line is completed only when that player hears the final event; for a hidden roller it stays neutral.
Undoing the final event puts the line back to pending.
A window's held roll forgotten with no answer ends the wait, whatever forgot it: the turn's end, a stale hold the gate meets, an offer nobody can answer, a [refusal that closes the question](held-rolls.md#a-rerun-that-fails), a closed window, a dismissed creature, a removed combatant or the combat's end.
`endCutWait` writes `held_roll_dropped` for it: secret, with the reaction's group and nothing of the roll, and only when the hold was a window's, was not answered and a Cutting Words answer of its group took a die off (read from the answers, which stay when a removed bard's windows go).
It is no line of anybody's, it moves no revision (it takes a session `seq`, as every secret event does), it is off `deltaSafeKinds` (so the master's next read is a full one) and the undo never reads it (`ListRecentSessionEvents` leaves it out).
The master's line then drops "(aguardando a rolagem)", and every player's stays as it was.
An answered hold writes nothing, and a hold never comes back once answered, so an undone roll leaves its line waiting.
The master's removal of the roller (`combatant_removed`) or the end of the combat (`encounter_ended`) stops the waiting.
Then the master's line drops "(aguardando a rolagem)" and says nothing of an outcome.
The players keep "diminuiu".
The undo of the removal gives the held roll back, and both lines wait for it again.
The end of the combat is not a delta-safe kind, so a delta read after it is a full read.
A spell attack's line is completed only by a final event with exactly one hit.
The reaction's own event cannot be undone.
A fresh read and a `since_seq` delta give the same line, because the builder decides it, not the stream.
A held action that the replay refuses is dropped, and its lines end their wait too ([Reactions](reactions.md#the-settle-step-and-the-gate)).
Only Cutting Words writes a line that depends on the replay.

### When the answer is the whole log

An event after `since_seq` that may change how an entry the app holds is seen, without a new event on that entry, makes the answer `full`.
Only the kinds in `deltaSafeKinds` are safe: they add a line or join the entry they name (attacks and damage, actions, saves, spells, reactions, conditions, movement, turns, the start of the combat, the legendary spend and the Recharge roll).
Every other kind counts: a combatant shown or hidden, summoned, dismissed or removed, an answer to a roll request, an undo, and a kind the list does not know.
When in doubt a kind stays off the list.

| Reader | What counts as a change to the whole log |
| --- | --- |
| The master | Every event off `deltaSafeKinds`, and any event the server cannot read |
| A player | Only what the player may see: an event that is secret or out of their sight is ignored; an undo counts only when the action it took back was one they could see; a toggle counts only when the combatant is in a line the player holds (one at or below `since_seq`, not secret, not the master's alone, seen), and the caster of an effect's line counts only for who owns it or saw it when the line was written; a removal of a combatant already hidden is ignored, and a removal of any other counts by the lines the player holds, whether or not they heard of it; a hit or an effect's target that their line leaves out does not count; an add whose combatants all came in hidden is ignored |

Because a player's answer ignores what they cannot see, it tells them nothing a hidden write did.
A player's `last_seq` is the highest entry number among the entries they read, raised to the highest event that would have asked for the whole log, so the next read does not meet the same event again and ask for everything once more.
It does not move on a write they may not see, whether that write makes a line of its own (the master's alone, secret, out of their sight) or only joins a line they hold (the damage the master applies to a hidden target of a cast they see, a hidden NPC added to a firing).
The master's `last_seq` is the highest event number of the combat.
In a delta, the master's `undoable_event_id` entry is always sent, so the app can derive the `undoable` flag: it is right only on the entry of that id.

`TestAPlayersSinceSeqAnswerIgnoresWhatTheyCannotSee` (`backend/internal/leaktest/seq_test.go`) checks the player's answer against the worlds where the hidden write was not made.
The row "a hidden NPC added to a firing the table saw" of `TestAHiddenWriteMovesThePlayersNumberAndNothingElse` does the same for a hidden event that joins a line the player reads, and `TestStampSeqsOfAPlayerCountsOnlyTheEventsTheyHearOf` (package `play`) pins the rule of the entry numbers.

### In the app

`CombatLogState` (`web/src/app/core/combat/combat-log-state.ts`) keeps the `last_seq` it holds and the combat it belongs to.
It asks with `since_seq = last_seq` on every `combat_log_changed` and every reconnection, and with 0 for a combat it does not hold, a first read, or a read that asked for the whole log.
A `full` answer, or a read that asked for the whole log, replaces the rounds; any other answer is merged by id.
The master's `combat_log_changed` carries `full` when the log was rewritten (an undo), so the app drops what it holds and asks with 0.
That is an optimisation only: the answer is `full` whenever the log was rewritten for that reader.
A player's `combat_log_changed` never carries `full`: an undo they cannot see must not tell them anything an ordinary change does not.
An `encounter_changed` hint with no revision may mean a combatant was shown or hidden, so the app reads the whole log then.
Renaming a creature (`RenameCreature`) writes no log event: it tells the combat changed (`encounter_changed`, with the session's number), and the app reads the log again.
Changing the table rules (`SetTableRules`) writes no event either: it moves the session's number, and the master hears a `combat_log_changed` with `full` for the combat in progress, so the app drops the log it holds and reads from 0 (the rules decide what a line shows: `hideDeath`, `showSaveDC`). A player hears no event of it; their stream shows the number at the next beat.

## Events

Each change is written in the same transaction as the change, with ids and numbers only (but for the names of who left, below); the event carries the `encounter_id`, the round and whether a hidden combatant was in it.
A weapon's or action's name never goes in the event: the log reads it from the sheet, on the spot.
The names of who left a running fight are kept in `combatant_removed` (the combatant's and, for a player's character, its creatures'), since their rows go; `tvline` writes the table screen's sentence from them.
An `EFFECT` line with change `ENDED` carries `unused` when the effect was an on-hit one that ended with no hit having spent it (see [Lasting effects](lasting-effects.md)).
It is stored in the line's event and read by the same readers as the line.
The event of a call that went past a rule keeps `rules_passed` and the combatant that broke it; `CombatLogEntry.rules_passed` carries them only to the master and that combatant's player ([the master's warning](combat.md#the-masters-warning)).

The kinds include `encounter_started`, `initiative_submitted`, `initiative_order_set`, `initiative_corrected`, `combat_begun`, `turn_ended`, `turn_part_ended`, `combatant_moved`, `combatant_hidden_set`, `combatants_added`, `combatant_removed`, `encounter_ended`, `attack_rolled`, `damage_rolled`, `damage_applied`, `damage_discarded`, `action_taken`, `hit_points_adjusted`, `action_undone`, `spell_cast`, `reaction_used`, `reaction_declined`, `death_save_rolled`, `death_confirmed`, `conditions_set`, `legendary_action_spent` (the master's text spend of a legendary action), `gear_swapped` (a weapon, shield or armor drawn or stowed in the combat; see [Undo](undo.md)), `mount_kind_set` (the master's mark of a willing mount; it writes no line of the log, see [Mounted combat](movement.md#mounted-combat)), `combatant_mounted` and `combatant_dismounted` (`COMBAT_LOG_KIND_MOUNTED` and `COMBAT_LOG_KIND_DISMOUNTED`, the master's alone when either row is hidden), `feature_used` (a use of a feature, `COMBAT_LOG_KIND_FEATURE_USED`: the audience of an action, the numbers for the master and the user's player; see [Feature state](feature-state.md#using-a-feature)), and the kinds of the features around combat (reactions, contests, traps, wild shape, effects, exhaustion, `spell_zone_triggered` and `spell_zone_moved` for the areas spells keep on the map, which read as effect lines, and `spell_zone_members_set`, the edit of who is in an area without a map; see [Spell zones](spell-zones.md)).
`mount_save_rolled` and `rider_thrown` are the events of a rider's save (`COMBAT_LOG_KIND_MOUNT_SAVE`, `COMBAT_LOG_KIND_RIDER_THROWN`): a save that holds is one line, and a fall is the line of `rider_thrown` alone.
The master and the rider's player read the d20, the total and the DC; another player reads only the outcome.
The master's line says when no square next to the mount was free.
The lines are the master's alone when the rider or the mount is hidden (RN-10).
A rider that lands on its feet through the dismount window has the reaction line "usou a reação para desmontar de pé", and a rider that falls from it has the line of `rider_thrown` with no cause (`MOUNT_SAVE_CAUSE_UNSPECIFIED`) and no DC.
The dismount's own answer writes `reaction_answered`, and a pass is no line of its own.
`concentration_save_asked` is the save the master asked (`AskConcentrationSave`): the line of a save when the call rolled it, and, while it waits, "Teste de concentração pedido a <nome>.", the master's alone. It has `undoable` while it is the last action; once the owner answers, the answer has its own line, which has `undoable` in turn, and the ask's stays. The line of a used Parry, Slow Fall or Hellish Rebuke has it while it is the last action. Any other reaction line has it when it is the newest line and the last action has no line of its own, as after a Hellish Rebuke let pass.
The infusion events are `infusion_infused`, `infusion_moved` and `infusion_ended`.
They are session events with no combat of their own.
`Service.InfusionChanged` writes one for each change of an Artificer's records when the campaign has an open session, and none when it has none.
Their payload is `infusion.Event` (`play/infusion`).
They have no handler in `logHandlers`, so no line of the log is made from them.
No read lists them: the log reads the events of a combat, and the highlights and the summary read the kinds they name.
The undo meets them only as events that close its chain ([Undo](undo.md)).
The combat that holds the artificer is touched and told as changed (`encounter_changed`).
When the combatant is hidden, only the master is told.
So an open screen reads its turn and its attack options again.
A new kind is a row in `session_event_kinds` (a migration) and an `event...` constant in the code; `TestEveryEventKindOfTheCodeIsInTheTable` fails if one is missing.

A payload is at most 16 KiB of the database's text of the JSON (a `CHECK` of `session_events`).
An event that lists one record per creature is written as several events past 3,500 bytes (`eventPayloadBudget`, `fitPrefix`, `combat_write.go`): the master's lines of a start's monsters (`combatants_added`, each with its dice and faces) and a trap's firing.
Any other event over `undoHelpersBudget` drops the lists only its undo needs (see [Undo](undo.md)).
An area cast that reveals the hidden creatures it hit does not list them a second time: the event says `revealed_hits`, and the creatures are the targets of its hits marked `HiddenAtCast` (`revealedIDs`), so a cast on forty hidden creatures stays under the budget. The answer to the master's question (`hidden_reveal_answered`) lists its creatures in `revealed`.

## Stream events

After `COMMIT`, `play` publishes to each audience what it may see (the hub has a "players" audience for an event the master receives another way).

| Stream event | When | Who receives it |
| --- | --- | --- |
| `encounter_changed{encounter_id, revision, mode}` | Any change in the combat | Everyone. A contentless notice: the app reads `GetEncounter` again, already filtered |
| `turn_changed{round, current_combatant_id, master_turn}` | The combat begins, the turn passes, whoever is on turn disappears or changes state | Each their own copy: the master sees who it is; the player "Vez do mestre" if it is a hidden one |
| `combatant_moved{combatant_id, col, row}` | A combatant moves | The master always; the player only if they see the combatant |
| `combat_log_changed{encounter_id, full}` | A log line appeared, changed or vanished | The master always, with `full` set when the log was rewritten (an undo); the player only if the line has no hidden one (the end of a hidden combatant's rage, `EndRage` and `AnswerRageEnd`, included), and never with `full`; for a removal, the players who read a line it wrote: the leaver's own, when it was not hidden and they saw it, or another that is not secret. A notice with no log content: the app reads `ListCombatLog` again ([Reading the log again](#reading-the-log-again)) |
| `reaction_window_opened`, `reaction_window_closed` | A reaction window opens or closes | The reactor and the master |

`finish` publishes after the commit on a context that outlives the call, with a timeout.
A repeat of an idempotent call tells the hints again, with the session's hint number as it stands, because the first call may have died before telling ([the replay rule](live-session.md#the-replay-rule)).
