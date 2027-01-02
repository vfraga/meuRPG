# Undo

`UndoLastAction(expected_event_id)` undoes one step, master only.
It is a compensation, not an erasure: the history keeps both the action and the undo.
The code is `combat_undo.go`, `combat_undo_kinds.go` and the other `combat_undo_*.go`; the function of some kinds is in the file of their feature, and the `undoers` map names them all.

The answer to a feature's offer of a push, a pull or a lasting effect (`hit_rider` of the feature kind, `riderAnswered`) is an action of its own. Its undo puts the creature back or takes the effect off (bringing back the one it replaced and any temporary hit points), opens the offer again with the ones a once-a-turn answer closed, and gives back a Legendary Resistance its save spent. The undo of the hit then takes the offer away, except when the answer was held for a Legendary Resistance: the held event stays under it and closes the chain, so the hit is not undone.
Its undo is told to whoever was told of the answer (`publishRiderAnswered`).
What an area of RN-37 did because of the answer is taken back with it ([below](#what-an-area-did-because-of-an-action)).
An answer is not undone when the creature's own aura followed it and caught nobody, or when its event keeps `Area` and no `zone_move`.
The master then puts the creature back with a forced move and discards an area's damage that still waits.

## What an area did because of an action

The actions that carry a creature into an area are a move, a mount, a dismount, a cast and the answer to a feature's offer (`caughtKinds`).
The first catch of one takes the shot a move by hand takes (`shootCaught`), and its event keeps the difference in `zone_move` (`keepCaught`).
In place of the area's squares it keeps each mark the change wrote.
The lines of the catches carry `by_zone_move` and go with the action.
A question opened by such a catch says so (`zone_undo` in its trigger), and its answer keeps its own difference.
The answer's damage, the concentration it ended and the effects it put on or ended go back with it, and their lines carry `by_zone_move`.
Its event keeps everything its change ended, as an action's does (`takenBack`), and none of its lines is a step of its own.
The undo also gives back what the roll of the save paid: the die, the Inspiration, the uses of Indomitable, of a maneuver and of a reroll, and Legendary Resistance.
The undo first takes back the answers to the action's questions, newest first, each with the hit points it left (`zoneResistsBack`).
Then it takes back the action's own catches, and last the action.
A damage rolled or applied by its own action is undone first.
When hit points changed since by another road, nothing is undone (`UNDO_TARGET_CHANGED`).
The answer to a question opened without `zone_undo` closes the chain, except the answer to a catch at a cast.
An event over the budget can drop `zone_move` (`undoHelpers`): it keeps `area_lost` and is not undone.
A trap that fired after the catch keeps only what the firing did.
What the action and its areas did before the firing stays in the action's event, written before the trap lands (`closeBefore`).
An undo that moves a caster lays the areas that follow it where it left the caster, and catches nobody (`takeBackAround`).
A catch at the start or the end of a turn goes back with the end of the turn that made it ([below](#the-end-of-a-turn)).

## What can be undone

The last action is the session's latest `session_events` row that an undo has not yet undone (`lastAction`, looking at the latest 100 events).
It can be undone if it is one of `undoableKinds`:

- an attack, a damage, "Aplicar" or "Não aplicar";
- a standard or feature action (a use of a feature, `feature_used`, puts back the economy, the resource, the hit points it healed, the effect it made and the feature state);
- an NPC's HP adjustment;
- a cast spell (a teleport puts the caster back on the square it left);
- a Shield, a Parry (the creature gets its reaction back and the hit waits for the window again) or a Slow Fall used;
- a Shield, Parry or Hellish Rebuke let pass, the master's check on a hit let pass ([below](#a-question-let-pass)), a reaction feature's question let pass, and an opportunity offer turned down or skipped;
- a used Hellish Rebuke ([below](#a-used-hellish-rebuke));
- the answer to a feature's offer of a push, a pull or a lasting effect (above);
- a death save;
- a concentration save the master asked (below), and the answer to a concentration save ([below](#an-answered-concentration-save));
- the conditions or concentration;
- a move (including a jump), a mount and a dismount;
- a trap triggered in the combat;
- the start or end of Wild Shape, and the start of the familiar's sight;
- a move of a spell's area by hand, and the master's edit of who is in an area;
- the master's reveal of a hider;
- the text spend of a legendary action;
- a swap of gear;
- a Ready and a readied action;
- in a running combat, a grant of Inspiration, an accepted pass, a refusal or a cancel;
- a player's character brought into a running fight, and an initiative rolled in one;
- a corrected initiative of a running fight, worth at once or waiting, and a waiting one taken back: the total, the place, the correction that waited and the player's notice come back;
- the master's answer to a kept save;
- a use of a consumable in a running combat;
- the end of a turn, or of a part of a joint turn ([below](#the-end-of-a-turn));
- the answer to an effect's saving throw ([below](#an-answered-effect-save));
- a removal from a running fight ([below](#a-removal-from-a-running-fight));
- the master's end of an effect or an area in a running fight ([below](#the-masters-end-of-an-effect-or-an-area)).

The move of an area by hand (`spell_zone_moved` with `zone_move` in its payload) is one step: the caster's, the master's for the caster and the master's own.
The undo puts the area back on its squares with the turns it had caught each creature on, gives back what the move spent, and takes away what its catches did and the questions they opened.
The lines of those catches go with it (`by_zone_move`).
The ram of a Flaming Sphere is one of those catches: undoing the move puts back the hit points, the near squares, the bonus action and the ram's hit mark, and closes its question.
An answer to one of those questions goes back with the move ([above](#what-an-area-did-because-of-an-action)).
When the move dropped the area's own caster, the area stays ended.
The drift of an area keeps no `zone_move` and cannot be undone by itself.
Without a map, the caster's move and the master's edit of who is in an area (`spell_zone_members_set`) keep the same `zone_move`, and their undo gives back the list and the marks in place of the squares.
A legendary action is given back by the undo of the event that spent it (`spend_cost` on the event).
That is the master-only text spend (`legendary_action_spent`), a legendary attack and a legendary move.
An undo crosses the reset of the creature's own turn only after taking that turn change back, which gives the spent actions back to what they were.
A legendary attack's undo gives back only the cost, since it spent no action, attack or reaction.
The undo of a cast gives back the uses of Legendary Resistance the master spent on its saves with the slot and the damage.
It also takes back the answers to the catches of the cast's zone and what they spent (`zoneResistsBack`).
The undo of the master's answer to a kept save (`legendary_save_answered`, `savesAnswered`) takes back what the answer landed: its damage rolls, the hits with their pending damages, forced moves, effects and conditions, the creatures it made appear and the use of Legendary Resistance.
Its window opens again on the master's screen, and the players are told what the answer told them and, when only the master would hear, those who read a difference the undo makes.
The windows its damage opened close with it, the concentration save and the save an effect asks for damage.
The answer to an effect's saving throw is an action of its own ([below](#an-answered-effect-save)); the one an area asked goes back with the action that asked it.
The cast is older than its answer, so it is undone after it.
The use of a limited action is given back by the undo of the event that spent it (`limit_key` on the event): the Recharge action is available again, or the action with uses a day has the use back ([Creatures](creatures.md#limited-actions)).
The roll of a Recharge action at a turn start (`recharge_rolled`) goes back with the end of the turn that rolled it, and the next end rolls again.
The death confirmation cannot be undone, and neither can a contest, a monk's or a creature's hit rider, the closing of a reminder, the line of a spell's hit effect, a monk's or a creature's rider's saving throw (so a use of Legendary Resistance on it is not given back).
A concentration save the master asked (`concentration_save_asked`) is undoable until its owner answers: the undo closes the window.
Once its owner answers, the answer has an undo of its own ([below](#an-answered-concentration-save)).
When the call rolled the save at once (an NPC or a creature), the undo gives back what a failed save ended: the concentration, its effects, creatures, Hunter's Mark and temporary hit points (so it keeps `holds`, and is refused when those hit points changed since).
The undo of an attack gives back the piece of ammunition the shot took, in the same transaction, and takes the shot's line out of the log ([Attacks and damage](attacks-and-damage.md#the-two-step-attack)).
The use of a charge of a magic item cannot be undone: `item_charge_spent`, `item_charges_restored` and `item_destroyed` are not undoable kinds, so each closes the chain, and the attack before it can no longer be undone ([Item charges](item-charges.md)).
The use of a consumable (`consumable_used`) in a running combat is undoable ([Item charges](item-charges.md#consumables)); any other use closes the chain.
The infusion events (`infusion_infused`, `infusion_moved`, `infusion_ended`) are not undoable kinds either, so each closes the chain.
The line of a Parry the server used on an attack is written just before the attack's event, and the undo of the attack takes it back with the attack and gives the creature its reaction back.
The master's choice of a monster's Parry mode (`monster_reaction_mode_set`) never closes the chain: the undo goes on to the action before it.
The master's switch of the sunlight (`sunlight_set`, secret, no log line) is the same: it never closes the chain.
The closing of a reminder of a hit (a `hit_rider` event marked `reminder`, secret, no log line) is the same (`chainReminder`): the undo goes on to the damage, which takes the reminder away.
So is the master's choice of who reads a concentration's name (`concentration_name_set`, secret, no log line).

So is the master's list of who stands beside whom (`beside_set`, secret, no log line); the undo of an action gives back the pairs its event changed ([Theatre of the mind](theatre.md#who-stands-beside-whom)).
So are a cover the master marked (`cover_set`), a creature he hid or showed (`combatant_hidden_set`) and his "Ajustar" of a character's vitals (`character_vitals_adjusted`): the undo goes past them, and the master changes them back by the same control.
"Dano/Cura" and "Valor exato" (`hit_points_adjusted`) are undone for a character too: the vitals, temporary hit points and death saves, the uses of Relentless Endurance or of a feature that answers a drop, the fall, the effects and concentration it ended, the beast form and the questions it opened (closed with the damage gone) come back through the undo of an applied damage (`damageApplied`). Each correction has an id of its own in the event's `pending_id`, under which what it opened and ended is filed, so its undo takes back that alone.
As after an applied damage, the log keeps the line of a beast form that ended.
A cover mark belongs to the square: a move clears it, and the undo of the move gives back the one of the square it goes back to, not one marked on the square it leaves.
The undo of a cast that revealed hidden creatures hides them again, a creature the master hid and then showed included: the spell never happened, and the players read less, not more.
An undo is refused (`UNDO_TARGET_CHANGED`) when "Ajustar" changed hit points that the action also wrote (`checkHolds`), and when a character adjusted after the action is named, by its combatant id, in the stored event that goes back or in one that goes back with it (`refuseCorrected`); a [removal](#a-removal-from-a-running-fight) and a [master's end](#the-masters-end-of-an-effect-or-an-area) refuse by what the step changed instead.
A creature or an NPC holds its own hit points, so its owner's "Ajustar" does not refuse it; neither rule applies to the take-out of a part of a group damage.
The second rule reads no field, so it refuses more than it must: an attack is not undone after an "Ajustar" of its attacker or its target.
An "Ajustar" that ends a beast form is passed over like any other.
The action that entered the form names the druid, so its undo is refused after that "Ajustar".
An "Ajustar" that ends the effects of a concentration leaves nothing to undo: the line of each ended effect is not passed over.
A changed prepared list (`character_spells_prepared`) is the sheet's, not the combat's: it never closes the chain, and an undo does not take it back.
The drop of a held roll (`held_roll_dropped`, secret, no log line) is not one of the events the undo reads: `ListRecentSessionEvents` leaves it out, so no rule of the chain and no walk over the older events meets it.
Any other later event that is not undoable leaves `NOTHING_TO_UNDO`, because undoing over it would stop being a restoration of what was before.

Some events are written just before the change's own event and never close the chain, because the undo acts on the change and takes them along:

- the creatures a cast made or an ended concentration dismissed (`creature_summoned`, `creature_dismissed`);
- the "revealed" line (`combatant_hidden_set`, `by_area`) of a creature an area made appear;
- the line of an ended concentration, marked `concentration_end` ([the concentrations an action ended](#what-the-befores-hold));
- the opportunity offers a move made (an offer the master makes by hand closes the chain instead);
- a door a move opened (it stays open after the undo) and a hiding an attack ended;
- the heal a drain spell's damage gave its caster (`DrainOf`, linked to the pending damage);
- the puzzle events and the clue a solve gave;
- what the traps did that is not this combat's (a trap noticed, a firing or search outside a combat or in another);
- a Wild Shape that ended by itself (the beast fell, the druid fell, the master).
- a swap of gear in the combat (`gear_swapped`): drawing or stowing a weapon, the shield or, by the master alone, the armor (a player's armor swap is refused in a combat). The event keeps the turn's economy from before the swap (`action_before`, `bonus_before`, `reaction_before`, `dashed_before`, `object_interaction_before`, `extra_action_before`) and whether the piece was equipped (`equipped_before`).
  The undo of the last action takes the swap first: it gives the economy back and asks the characters module (`CombatRoster.RestoreEquipped`, the same write as `SetEquipped`'s, inside the undo's transaction) to put the piece back in or out of `carried_keys`, so the armor class and the attacks come back with it.
  An undo of an earlier event is refused while the swap stands, so it never gives back what the swap spent.
  The undo is refused (`failed_precondition`) and writes nothing when the sheet no longer lists the piece or no longer allows the gear since the swap. A removal from a running fight is a step of its own, undone before the swap; one with no copy closes the chain.
  The undo locks the session first and the character second, `SetEquipped` the character and then the session: when the two cross, the database aborts one of them (40P01 on PostgreSQL, 40001 on CockroachDB; either can be the one) and `db.InTx` runs it again, so neither error reaches the user. `TestUndoOfASwapCrossingASetEquippedTakesTurns` runs the real calls at the same moment, many times, on a pool of two connections, and checks that `SetEquipped` always succeeds and the undo either applied once or was refused as stale.

A held action's event closes the chain, because nothing of it happened yet.

A readied action ([Readying](readying.md)):

- the undo of a Ready gives the action back and deletes the row, unless the row was lost since (`chainReadied` closes the chain then);
- the undo of the fire of a readied action (`readied_fired` with `opened`, `readiedFiredBack`) deletes its unanswered window, and the row keeps waiting;
- the undo of a pass (`readied_fired`, `readiedFiredBack`) makes the row wait and reopens its window;
- the `readied_fired` line of a use is written just before the used action's event, and the undo of that action takes it along (`linesBefore`);
- that undo also makes the row wait, reopens the window and, for a move, frees the reaction (`readiedUseBack`);
- the `readied_lost` line of a defeat or a dismissal is written before the change's event and passed over by its undo (`chainReadiedDefeat`): the row stays lost;
- the undo of the Ready of a spell also gives back the slot, the spell cast this turn and the concentration it ended (`readiedSpellBack`);
- the undo of a spell's release keeps the slot spent and holds the spell again (`holdAgain`);
- the undo of a change that broke a held spell makes the row wait again when it gives the concentration back, and takes its `readied_lost` line along (`brokenReadiedBack`).

The walk over those events is `chainRules`, a list of rules read in order, the first that has a say deciding.
An event that a new change writes beside its own is a new rule there.

Each event stores the before (HP and `defeated`, the economy, the attacks made, the damage state, the death counts, the concentration, the conditions and which of them stood by themselves under an effect (`own_before`), their sources and notes (`sources_before`), the AC bonus, the form) and what it spent (the slot, the resource use).
Undo writes it back through the same paths (`character_vitals` for slots, uses and HP; `combatants.slots_used` and `combatants.creature_spent` and, for a persistent NPC, `npc_spell_use` for an NPC's slots, uses, uses a day and Legendary Resistance) and stores an `action_undone` event with the undone event's id.
The undo of an NPC's cast gives the slot back only when the event says `slot_counted`, and the use of a limited grant when it stores `grant_use`; an at-will cast gives nothing back.
`takeBack` reads the combatants once and hands the event to the function of its kind in the `undoers` map (`combat_undo_kinds.go`); a new undoable kind needs an entry there and in `undoableKinds`.
`expected_event_id` is the log's `undoable_event_id`; if it is already another, the call is `aborted`, and two masters never undo two things.
The undone line disappears from the log.

The entry that offers the undo words its own action, which is not always the step that goes back.
`ListCombatLog` then names the step in `undo_step`, for the master alone, worked out from the event and not from the line (`undoStepOf`): its kind, the actor and the target by combatant id, the amount of a damage or a heal, whether it landed with its roll (`applied_at_once`), whether it is a heal and, for a damage that was not applied, whether nobody had rolled it (`not_rolled`).
It is set for a damage rolled, applied or discarded, a move, the use of a class resource, a concentration that ended alone, the answer about Legendary Resistance, a question let pass, an opportunity attack turned down and the end of a turn or of one's part of it (`undoStepKinds`).
Any other event with no line of its own is `OTHER`, as is the master's "Sem reação".
One roll that settled several creatures names no target.
The field is absent when the event's own line says the step.
A new undoable kind goes in the table of `TestUndoStep_EveryUndoableKindHasItsWords`.
The web words the question from it (`core/combat/undo-words.ts`): the step that goes back, and below it what stays.
The entry that has the button gives the words the step does not carry, as the spell's or the area's name.
With no `undo_step` the words are the entry's own.
The button follows `undoable_event_id`, so it is offered even when no entry is marked.

**A running fight's entry and initiative.**
"Desfazer" takes back the roll, then the entry; after the end of a turn it is reached only by taking that end back first, as for every action.
Of the additions and the initiative rolls, only an addition that brought a player's character into a running fight and an initiative rolled in one can be taken back (`lateUndoable`).
The undo of the roll puts back the order, a mount's initiative, the die and the uses the roll spent or gave back.
The undo of the entry gives each character back its effects, die, concentration and familiar's sight, removes what came in and restores the order.
A roll that started a turn cannot be taken back.

### A removal from a running fight

`RemoveCombatant` in a running fight (`combatant_removed`) is one step, also for a player's character with the creatures that leave with it.
Before it writes anything, it marks the turn (`beginEnding`) and keeps whole the rows that go or change with whoever leaves (`KeepLeavers`, table [`removed_rows`](../../data/combat.md#removed_rows)); after its writes it keeps how it left their sheets, and its event holds the copy's id.
The copy holds what this removal took or changed: a question, held action, effect or readied action it left as it was is not written again, and keeps its answer and its time.
The undo (`combat_undo_removal.go`) takes the copy (`TakeRemovedRows`, its only reader) and writes the rows again with their ids, and the turn comes back as for any change that passed it.
The same combatants are there: hit points, conditions, effects on them and put by them on others, concentration, areas, initiative and place in the order, square, rider and mount, readied action, held rolls and economy.
Nothing is rolled again, the step before the removal can be undone next, its log line goes, and whoever came back is no longer in `Encounter.left_characters`.
A question or an offer that waits again waits from the undo, or from its turn in the group if that is later (RN-31).
A question whose action went on without who left is asked of nobody.

- It is refused (`UNDO_TARGET_CHANGED`, naming who, never a number) when something of who left changed since (hit points, temporary ones too, exhaustion, a creature's own sheet, or what they hold outside the fight, as an effect or the Inspiration die), when a sheet is gone, or when the master used "Ajustar" on one of them since, whatever it corrected; an ended fight refuses it as any undo.
- Of whoever stays, an "Ajustar" refuses the undo of a removal or of a master's end only on a player's character whose own state the step changed (`ListOwnStates`): hit points, temporary ones, exhaustion, conditions, the effects on it, concentration, what it holds or is held by, and whom it rides. Any "Ajustar" on such a character refuses. A place in the order or having the turn is not its own state.
- A newer step of the session (a spell cast from a sheet) is not a refusal of that kind: it closes the chain, as for any undo, unless it has an undo of its own, which goes back first, as for a player's character that came back with `AddCombatants`.
- Only a removal with a copy can be undone (`lateUndoable`): one made in setup, one recorded with no copy and a creature dismissed from its owner's sheet (`creature_dismissed`) close the chain.
- A removal that let a waiting action or hit go on is not offered: what went on would stay while its question came back (`combatTx.ranHeld`).
- A hidden combatant's removal, its step and its undo are the master's alone.
- The copy of a player's character that left goes with the player's account ([`removed_rows`](../../data/combat.md#removed_rows)): an undo whose copy is gone answers "nothing to undo" (`NOTHING_TO_UNDO`) and writes nothing.
- What stays: what the character explored on the map, the hit points the removal wrote on a creature's own sheet, and the bard's "Também nas jogadas de aliados", which stays off.

### The master's end of an effect or an area

In a running fight, `EndLastingEffect` (a condition marked by hand included), `RemoveEffectTarget` and `EndSpellZone` are each one step (`lasting_effect_ended`).
Before its first write the end marks the turn (`beginEnding`), and its event keeps the mark in `turn` (`keepTurn`).
A line that another action writes for an end it made is a `lasting_effect_ended` too, with no mark: it belongs to that action.

The undo (`turnBack`, beside what every undo puts back) gives back:

- the effects that ended, with their ids and clocks, and the conditions;
- the temporary hit points, and it takes away what the end left behind, such as Haste's lethargy;
- the concentration that ending all of it stopped, and that concentration's line;
- the area, which was kept with `ended_at` ([`spell_zones`](../../data/combat.md#spell_zones));
- the question the end closed and the held roll it dropped, also when no turn passed;
- the turn, when the end passed it.

An area's save answered after the end, a question asked again and an offer that waits again follow the removal's rules above.

An end is no step, and closes the chain, when its event has no mark:

- one made in setup;
- one whose event was too large to keep the mark (`combat_event_budget.go`);
- an "Encerrar zona" on an area of a spell the catalog no longer has, whose row is deleted.

"Desfazer" is the master's alone.
A secret end, and its undo, are told to who reads a difference it makes, and to everybody when the turn or the round moved (RN-10).
The undo of a secret end also sends the log's hint to who reads a line it takes away, as the press does for the lines it writes (`wentBack`).
Who sees an NPC that an effect of the end was on reads one, whatever the effect gives: the mode of an attack on it counts the effect, as "Outra fonte".
They get the hint that the combat changed, with no line and no name.

### What closes the way of a removal or an end

After a removal or a master's end, the events the walk passes over stay when the step is taken back.
The step is not offered (`overtaken`) when one of them, outside what goes back with the step:

- passed the turn (a `turn_ended` or `turn_part_ended` line);
- ended an effect or an area (`lasting_effect_ended`) or a concentration, also one whose creature was on turn;
- ended a table state that the turn start of the step counted (`state_changed`);
- is an area's catch or answer on a creature whose conditions the step changed (`by_zone_move`).

The answer to a question the step itself asked goes back with it, its lines too.
A creature that its player sends away from the sheet writes a `combatant_removed` with no copy, which closes the chain.

### A question let pass

"Deixar passar" on a Shield, Parry or Hellish Rebuke window is a step of its own (`reaction_declined`), whoever answers it, the reactor's player or the master, and whether `AnswerReaction` or `DeclineReaction` does.
So is the master's "Sem reação" of "Sempre" on a hit, where no action is held.
The first "Desfazer" opens the question again: the window waits from that moment, and, for a Shield, a Parry or the check on a hit, the hit it held waits for it with its effect taken back.
A pass has no log line of its own: the undo of a Shield or Parry pass, or of the check on a hit, is offered on the attack's line, of a Hellish Rebuke pass on the master's newest line (`ListCombatLog`).
The second takes back what came before it, the attack or the damage.
After the check on a spell's hit there is no second when the cast waited for a check of its own: that one closes the chain.
The server's own pass of a question nobody answered in time ([The automatic pass](reactions.md#the-automatic-pass)) is a step like the master's.
A window that closes with no answer, because its reactor can no longer react or its trigger is gone, is no step.
A Shield or Parry asked by the replay of a held attack (after Protection) is passed and undone like any other.

A pass leaves nothing to undo when it lets a held action go on (Counterspell, Cutting Words, Protection, Uncanny Dodge, Deflect Missiles, the maneuver that reduces), and so do the passes of a fall (Feather Fall, Slow Fall), a dismount and the master's check of "Sempre" on a cast, a check or a damage roll.
Their events are `reaction_answered`.
Of the uses written as `reaction_answered`, the undo takes back only a Hellish Rebuke's ([below](#a-used-hellish-rebuke)).
It passes over a used Protection and over the master's check on an attack roll (`chainProtection`), and takes back the attack each let go on.
The others, a Counterspell and Cutting Words among them, close the chain, so nothing older is offered after them.
The answer about a cast held for Legendary Resistance does not: the undo passes over it (`chainResistance`).
The answer to a saving throw kept for the master (`legendary_save_answered`) has an undo of its own.

### A used Hellish Rebuke

A used Hellish Rebuke writes `reaction_answered` (`rebukeBack`).
When the aggressor's saving throw is the master's (an NPC or a creature), there are two events: the cast with its payment, then the save with its fire.
The first "Desfazer" takes back the save: the fire goes with what it did, and the window waits for the save again.
The second takes back the cast: the slot or the Infernal Legacy's use and the reaction come back, and the window asks its first question again.
When the app rolls the save at once (the aggressor is a player's character), there is one event, and one "Desfazer" takes back all of it.
While the save waits, the cast has no line of its own, and its undo is offered on the master's newest line (`ListCombatLog`).
A fire that was typed (the table forces physical dice, [Reactions](reactions.md#the-log-and-undo)) is a step of its own before these: the first "Desfazer" puts it back to waiting, with the hit points, the concentration and the fall it brought; on a player's character, the master's apply is undone before it.

### An answered concentration save

The answer (`concentration_save_rolled`, rolled or kept by the master) is a step of its own (`concentrationSaved`).
The undo opens the window again.
It gives back what a failed save ended: the concentration, its effects, areas, creatures, Hunter's Mark and temporary hit points.
It gives back what the roll spent: the Inspiration, the Bardic Inspiration die, the use of Indomitable, of a table maneuver or of a reroll rule, Legendary Resistance and a die such as Resistance's.
The next "Desfazer" takes back the change before the answer, which is what asked the save when nothing came between.
An answer whose change passed a turn held for a save gives the turn back with its undo ([below](#a-change-that-passes-the-turn)).

## An answered effect save

The answer to an effect's saving throw (`lasting_effect_saved` with no `target`, a skip by the master or the player too) is taken back by itself (`effectSaved`); an area's goes back with the action that asked it.
Its event keeps the answered window in `closed_windows`, without which it closes the chain, and in `zone_move` what the answer changed (`shootCaught`): the effect a failed save added and its line among it.
The undo opens the question again, puts back the effect it ended, takes away what it added and gives back what the roll paid (`rollPaidBack`).
An answer that passed the turn gives the turn back too ([The end of a turn](#the-end-of-a-turn)).
The players hear no more of the undo than of the answer (`publishAnswerUndone` for a secret one).

## The end of a turn

`EndTurn` writes `turn_ended`, or `turn_part_ended` while the joint turn goes on, and the master takes either back, a player's own too (`combat_undo_turnback.go`).
The event's `turn` is the mark that it can be: the round, who was on turn and each combatant whose turn columns or conditions the change left different, as they were.
An event without it closes the chain.
The walk reads the mark and works nothing out.

The undo writes the turn columns and conditions back, puts the states and effects that ended back with their ids (a rage, a dodge, a reckless attack too), returns the round and the current combatant, and takes back the lines the end and the next start wrote: their ids are the event's `ended_lines`.
A damage the master passed the turn over stays dropped, and is the next step.
Its `damage_discarded` keeps the questions that waited on it (`closed_windows`, `discardHit`), as a discard by hand does, so they wait again with the damage and not before.

`EndTurn` takes the areas' shot (`shootCaught`) before anything else, so the event keeps in `zone_move` what the areas did and the questions the end and the next start opened (`keepCaught`).
The undo takes that back first (`catchesBack`): the unanswered questions, the waiting damages and the effects go, the hit points and the areas' marks return, and then the turn does.
The end of a part first names the part's marks back (`setCurrent`), and an undo that goes back to an earlier round renames none.
A question of an area that was answered goes back with the end, and a feature's answer is an action of its own, undone first; the answer to an effect's saving throw is an action of its own, undone first ([below](#an-answered-effect-save)).
A readied action the end lost, whatever lost it, is in `turn.readied` and waits again, and `turn.held` names who holds one of them as a spell.

An end that changed the round put the waiting initiative totals in force (`saveNextRound`), and the start of a turn ends the notice of its creature's correction: `turn.order` keeps the initiative columns, as they were, of each combatant whose own changed (`orderWas`), and the undo writes them back, so the order, each total, each correction that waited and each notice are what they were, and passing the turn again brings the correction into force again.
An end that changed none of them keeps no `turn.order`.
The server's clock (RN-31) can end a turn: a saving throw holds the turn that ended, and a readied action fired meanwhile, or the feature's window its move opens, holds it after the save, so the pass of that window, by its player or by the clock, is what passes the turn.
That pass keeps the mark, and its undo gives back the turn, the order and the question.
A Hellish Rebuke never holds a turn that ended: the damage of an area names no attacker (`rebukeOwed`), and no other damage is applied while a window is open (`reactionGate`).

What the end and the next start wrote outside the combatants goes back too:

- the opportunity offers the end passed over or skipped wait again (`turn.offers`);
- the questions the end closed are open again, their wait starting over;
- the lines of a die that came off a held roll the end dropped say again that they wait for the roll (`held_roll_dropped` goes back with the end);
- the armor class an effect that ran out gave, and a Wild Shape whose clock ran out, with its clock;
- the table states a countdown changed or ended are what they were (`turn.states`), and the familiar's sight the start ended is on again (`turn.sights`);
- temporary hit points the start gave or an ending effect took, a character's or a creature's, are what they were before the end (`temp_cleared`);
- the damage an effect dealt at the start goes with the areas' damages, and the effect's count of hits is what it was (`turn.fired`);
- an area that ran out of time is kept with `ended_at`, listed in `ended_zones`, and is live again;
- the roll mode requests the end closed are open as they were (`turn.requests`);
- an area that drifted stands where it stood (`turn.areas`), and the line of the drift, written with the end, goes back with it;
- the exhaustion of a Frenzy that ended (`turn.tired`): the level, the hit points and maximum it cut, the death saves the sixth level fills, and the rage itself.

An event over the budget drops `turn` first, with the rows it would put back (`undoHelpers`).
An "Ajustar" after the end, on a character the undo would write, refuses it as for any action.

### A change that passes the turn

A change other than `EndTurn` passes the turn when it releases a turn held for a save (`releaseHeldTurn`: an answer, a damage) or when the creatures on turn leave it with their caster's concentration (`dropCreatureCombatants`).
It marks the turn before it passes (`beginEnding`), and its undo gives the turn back with what the next start wrote, before its own put-back (`turnFirst`).
A save asked at a turn's end, or for a concentration, that the change closed waits again, so the turn that came back is held.
The answer to an area's save is no step of its own: the line of the turn it passed carries `by_zone_move`, the walk goes on to the action that asked, and the undo of that action gives the turn back too.
When that answer changed the round, the order kept in its own event goes back with the action that asked (`zoneAnswerBack`).
A change that has no undo of its own closes the chain, also when it passes the turn: a confirmed death, a removal with no copy, a sixth level of exhaustion, a rider thrown at 0 hit points, a master's end of an effect or an area whose event has no mark ([above](#the-masters-end-of-an-effect-or-an-area)) and a correction of a character's vitals (`AdjustCharacterVitals`) that passes the turn.
An ordinary correction of a character's vitals, one that passes no turn, does not close the chain: the walk passes over it to the action before it.
To give back the turn alone would leave half of such a change standing.
A released turn whose event kept no mark closes the chain (`chainForcedFall`).

The master's `EndTurn` when nobody is on turn (`restartOrphanedTurn`) keeps the mark too: its undo takes back what the start wrote and leaves nobody on turn.

## How the player's page knows

No message says that something was undone: the page reads it from what it already has (`web/src/app/core/combat/undone-watch.ts`, `turn-left.ts`).

- A player's attack or cast sheet claims the combat log entry of its own roll: the newest one of its actor and kind that the log did not have before the roll went out, or, for a sheet opened again at a damage never rolled, the one that waits for its damage. An entry's id is its first event's id and stays.
- The entry leaving the log is the roll undone, unless its target left the fight as this reader sees it and nothing the roll spent came back: then the master only hid the target.
- The log and the combat are two reads: once the entry has left, and unless the combat in hand already shows something given back, the verdict waits for a combat whose `revision` is higher than the one held at the last log read that had the entry.
- A damage of the entry going from rolled or applied back to waiting for its roll is the damage undone. Applied back to rolled says nothing.
- The turn went back when it was the player's and is now somebody's earlier in (round, order). A turn of the master's that the player does not see says so only when the round went down: in the same round nothing is said.
- The sentences live with the page: a reload loses them.

## What the befores hold

- **The hit points the action left.** An undo is refused when a hit point value it would overwrite is not the one the action left.
  The values are the hit points, the temporary hit points, the Wild Shape pool and the defeat of each combatant whose numbers the action changed.
  The refusal names the combatants that changed and never says a number; a combatant that can no longer be read counts as changed.
  A refused undo writes nothing.
  The undo writes no hit points for a combatant the action did not change, so a change made since stays.
  A write that leaves no event, such as a rest or a level change, is what the check catches.
  A character's held hit points are cut to the maximum it has now, so a lowered maximum does not refuse the undo.
  An event without held values has no hit points to check.
  Death saves and conditions are not compared; [What can be undone](#what-can-be-undone) says what the undo does with them after "Ajustar".
- **The melee hit mark.** A melee weapon hit marks the turn on the attacker (`combatants.melee_hit_turn`, which the grapple maneuver needs), and the attack's event keeps the mark it replaced (`melee_hit`, `melee_hit_before`).
  The undo puts that one back: undoing the second hit of a turn leaves the first one's mark, undoing the only hit takes the maneuver away.
- **The parts of a damage.** A roll that has no parts of its own leaves `pending_damages.parts` as the hit left it (`ClearPendingDamageRoll` gives back the empty list).
  A roll with parts rewrites the list with the choice made (Divine Smite and its slot, the maneuver) and keeps the list the hit offered in the event (`parts_before`); the undo writes it back, so the damage waits to be rolled again offered as it was, nothing chosen.
- **The "ended" lines of the effects a change ended.** A change that ends lasting effects (the end of a concentration, the master's conditions taking off a condition an effect holds, a damage at 0 HP, a cast that replaces a concentration) writes each effect's `lasting_effect_ended` line before its own event.
  The event keeps the effects (`restore`) and the ids of those lines (`ended_lines`).
  The undo puts the effects back with their ids and clocks and lists the lines in `action_undone.undone_also`, so no log still says the effects ended, and the lines do not stop the chain.
  A line is only hidden from whoever could already read it, so a hidden effect tells a player nothing (RN-10).
- **What a table action or hook gave.** The event of a table action keeps the points spent (`points_spent`), the target and its hit points before (the ally's, when it went to one) and the temporary hit points gained; a death save or a damage that ran a hook keeps `hook` (the uses it spent and restored). The undo gives the uses back (`hookBack`) and puts the hit points as the event had them.
- **The temporary hit points an ended effect took off.** An effect that gave temporary hit points (Heroism) takes them off its target when it ends (`clearTempHP`); the change's event keeps the amount for each combatant (`temp_cleared`) and the undo gives it back, after the change's own undo for an action that ended the effect before its changes (a cast that replaces a concentration) and before it for a damage (which ended it after the damage landed, so the damage's own before wins on the same combatant).
- **What an ended effect left behind.** An effect whose end gives another (Haste's lethargy, `on_end` in the catalogue) makes it in the same change (`leaveFollowUp`), with a `lasting_effect_added` line before the change's own event.
  The event keeps the new rows (`follow_ups`) and their lines (`follow_up_lines`); the undo puts the ended effects back (`effectsBack`), deletes those rows, works the combatants out again and takes the lines back in `undone_also`.
- **The concentration a rage ended.** A barbarian who rages while concentrating loses the concentration (`beginRage` calls `stopConcentrating`); the action's event keeps the spell (`conc_ended`) and the creatures that went with it, and the undo of the rage puts both back, as the undo of a conditions change does.
- **The concentrations an action ended.**
  A casting left with nobody is kept in the action's `ended_concentrations` (`releaseEmptyConcentration`), whether an act that ends an effect (`EndsOn`), a cure, the cast itself, a kept quiet save or a Shield that stops the hit left it so.
  A save that ends a concentration, by its result or by the die it spent, goes back too: an effect's and a concentration's by their own undo, an area's with the action that asked it (the walk, the push, the cast or the end of the turn).
  A concentration that ends at 0 HP, on a failed save, on a die a roll spent or by an incapacitating condition writes a conditions line marked `concentration_end` (`endOnItsLine`).
  A change that says the end in its own `conc_ended` writes no such line.
  In a change that is not taken back, only the end at 0 HP is marked.
  In a change that is taken back (`takenBack`), its event lists the line in `ended_lines`.
  It also keeps what ended in `ended_concentrations`: combatant, spell, dismissed creatures, riders and Hunter's Marks.
  The undo lists the line in `action_undone.undone_also`.
  It puts the concentration back after the action's own put-back and the fall (`endedConcentrationsBack`); the areas, the readied use and the holds come after it.
  It never writes over another spell the combatant concentrates on since, nor over what a cast that started one of its own puts back.
  The effects come back through `restore`, and their combatants are worked out again after the undo.
  When a walk, a ride or a teleport fires traps, what ended before a firing stays in the event written before it, and each firing keeps what it ended.
  A firing written in parts keeps it on its first event.
  A held action a reaction window replayed keeps what it ended in its own event, not in the answer's.
  A waiting hit that goes on keeps none of it in the answer's event, unless the answer declines the reaction (`releaseOne`).
  An event without these fields finds the line of a 0 HP end by its group, the pending damage or the adjusted combatant (`takeBackEndedConcentration`).
  A line so found whose combatant concentrates again by then, as when the event gave the concentration back, only leaves the log (`takeBackOlder`).
- **The windows of a discarded hit.** A hit that waits for a reaction holds it in a reaction window, and the master's "Não aplicar" closes that window (`settleReactions` finds the trigger gone).
  The discard's `damage_discarded` keeps the ids of the windows that were open (`closed_windows`, `discardHit`), and its undo puts the damage back in `awaiting_reaction` and reopens them as they were (`reopenWindows`: same row, reactor, trigger and place in the order).
  Their wait starts again at the undo, by the server's clock ([the start of a wait](reactions.md#the-start-of-a-wait)).
- **A Hunter's Mark the cast moved.** The caster has one mark at a time: a new Hunter's Mark on another target, or another concentration spell, takes the old one off.
  The cast's event keeps the marks it took off (`marks_before`, `clearHuntersMark`), and its undo writes them back with their ids (`marksBack`, `RestoreHuntersMark`).
- **A Hunter's Mark a concentration ended.** A rage, a damage to 0 HP, a failed concentration save and the master's end of the concentration end the Hunter's Mark with `stopConcentrating`, which takes the mark off its target; the event keeps it (`marks_before`) and `endedConcentrationBack` writes it back with the concentration, for every undo that gives a concentration back.
  A mark whose target or caster left the combat stays off.
- **The zone a cast kept.** A cast of a spell that keeps an area on the map (see [Spell zones](spell-zones.md)) stores the zone with the cast's `cast_id`; the undo of the cast deletes the zone with that id, together with the concentration it gives back. What a zone later did because an action carried a creature into it goes back with that action ([above](#what-an-area-did-because-of-an-action)). What it did at a turn's start or end, and its drift, go back with [that end](#the-end-of-a-turn). The damage a [mark of a move](attacks-and-damage.md#the-mark-of-a-move) fired goes with its move, and the undo puts the mark back.
- **A mount, a dismount and a mount's move.** The event keeps the rider's square, `movement_used_dft` and `mount_move_used`; the undo puts the link, the squares and the counters of both rows back, and a mount's rider goes back with it (`carryRider`; see [Movement](movement.md#mounted-combat)).
- **A rider's save.** The push or the prone that opened a rider's save is undoable until `RollMountSave` answers it, and the undo closes the window with it (the window looks at the mount's square and the rider's condition). The roll (`mount_save_rolled`, and `rider_thrown` before it on a fall) is a closing event, so what came before it cannot be undone.
- **A rider's dismount.** A mount knocked prone or defeated is undoable until the window is answered, and the undo of the prone closes the window with it. The answer (`reaction_answered`) is a closing event, and so is the `rider_thrown` of a pass, so the landing cannot be undone.
- **A creature a cast pushed.** Each hit keeps the forced move of a failed save (`pushed`, with the square it left); the undo puts the creature back there and the fog follows it (see [Movement](movement.md#forced-movement)).
- **An area that ended with a concentration.** The event of the change keeps the ids of the areas (`ended_zones`), and every undo that gives that concentration back clears their mark (`endedZonesBack`, see [Spell zones](spell-zones.md)). A change that replaced the concentration with another spell's takes the new area away first and then gives the old one back. A saving throw the old area had open is asked again when what is taken back is the master's own end of an effect or of an area, a removal or the end of a turn, and not when it is any other change. An event without the field gives no area back.
- **The "revealed" lines of an area spell.** Under the table rule that reveals the hidden creatures an area hits, the cast writes a `combatant_hidden_set` line (`by_area`) for each before its own event (`revealCombatants`).
  The event says it revealed the creatures its hits name (`revealed_hits`, read by `revealedIDs`, so that the ids are not written twice) and keeps the lines' ids (`reveal_lines`), and its undo takes the lines back in `undone_also`: the master's log keeps no "revealed" line for a creature hidden again.
  A player's log never listed them once the creature was hidden again, so nothing appears or disappears for a player (RN-10).
- **Wild Shape, a trap, a creature.** See [Creatures](creatures.md) and [Traps](traps.md).

## When the event is too large

An action never fails because of what only its undo needs.
An event whose Go encoding is over `undoHelpersBudget` (14,000 bytes: the database's text is about 8% longer, and the table allows 16 KiB) drops those lists one at a time, in a fixed order, until it fits (`trimUndoHelpers`, `combat_event_budget.go`): the line lists first (`reveal_lines`, `follow_up_lines`, `ended_lines`), then `follow_ups`, `marks_before`, `ended_concentrations`, `ended_zones`, `closed_windows` and `zone_move`.
`play` logs a warning with the event's kind and the names of the lists it dropped (never an id).
The undo of that event then does what it did without them: the lines stay, and an effect's line stops the chain, the lethargy stays, the first target stays unmarked, the concentration stays ended (but one found by its group, above), the area stays off the map, the hit goes on to its roll.
An event that dropped `zone_move` is not undone.
`restore` is never dropped.
A placed area cast with 40 targets fits: each target adds a few hundred bytes (more with a saving throw, two damage types, cover, fog or a hidden target).
