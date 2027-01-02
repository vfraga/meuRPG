# Lasting effects

`LastingEffectService` (`lasting_effects_service.proto`, messages in `lasting_effects.proto`) holds what lasts on a creature: a spell's effect, a feature's, a condition the master marks (RN-22).
The code is `lasting_effects*.go` and `lasting_exhaustion.go`.
The content (the catalogue of effects, with their conditions, dice and modifiers) is `rules/srd51/effects/combat_effects.json`.

| Call | What it does |
| --- | --- |
| `ListLastingEffects`, `ListCharacterEffects` | The effects in a combat; the effects of characters outside one |
| `AddLastingEffect`, `AddCharacterEffect` | The master adds an effect to combatants or to characters |
| `ChangeLastingEffectDuration`, `SetLastingEffectVisibility`, `EndLastingEffect`, `RemoveEffectTarget` | The master changes, hides, ends an effect or removes one of its targets |
| `RollEffectSave` | A target's saving throw against an effect (a held roll; see [Held rolls](held-rolls.md)) |
| `AdvanceGameTime` | The master moves game time outside a combat |
| `SetExhaustion`, `LowerExhaustion` | Exhaustion (below) |

## One record, two homes

In a running combat an effect is a `combatant_states` row of kind `effect` with its clock in rounds (`ends_round`, `ends_combatant_id`, `ends_phase`); outside a combat it is a `character_effects` row with its clock in game time (`seconds_left`).
Taking a character into a combat (`effectsToCombat`, called by `addParticipants`) or ending the combat or removing the character (`effectsToCharacters`) moves the row, with the same id, inside the transaction.
Only the combatants that `keepersOf` names have an outside home: a player's character, and a named NPC that stands in the fight once.
A bestiary monster, copies of one NPC and a creature keep nothing: their rows stay with the combat, and `effectsToCombat` brings nothing into them.
A condition that outlives the fight and has no row of its own is noted among the combatant's `condition_sources` with `lasts` (`noteLasting`, for a failed save of an attack, an action or a trap, `rules.Outlasts`), and no player reads the note.
`keepLastingConditions` turns each noted condition the combatant still has, and petrified, into a `character_effects` row that lasts until the master ends it, when the combat ends or the character leaves.
A timed row of the same condition does not stand in for it.
A note and a source of a condition are dropped when the condition stops standing by itself (`writeConditions`, `manualConditions`); the undo restores them from the event's `sources_before`.
An effect in a combat names the combatant of its caster (`source_id`), which is what ends it with the caster's concentration.
A caster who comes in after its effects gets them: the effects with no source of its active casts take its combatant, and the clock stays as it is (`linkCasters`, called by `settleJoined`).
A cast held by concentration takes only the combatant that concentrates on its spell, and none when no combatant does; any other cast takes the first combatant of its caster (`casterCombatantOf`, also used for an effect a character brings in).
While the caster is absent the effect has no source: it runs on its own clock, and ends with the cast when that ends outside the combat (`endCharacterEffectsOfCast`).
A player reads such an effect of a cast as from a caster they do not see, and an effect the master added by hand as the master's.
An effect of no running cast whose caster left the fight reads as the master's too.
A player who does not see the caster reads the count of the rounds, except when the clock is anchored on that caster.
Deleting the caster's combatant (the undo of the entry, a removal) first ends or frees what it put on the others (`freeWhatItPut`, `FreeCombatEffects`): what stays loses its source, and a clock that was anchored on the caster is anchored on the target.
A carried cast keeps its combat while its caster is out of it; only the undo of the entry (`castsBack`) and the master taking a player's character out of the running fight (`leaveFight`) give the concentration back before the combat ends.
A named NPC put back in the same combat holds nothing; a player's character concentrates again and its effects take it as their source (`carryCasts`, `linkCasters`).
When the combat ends (`endCarriedCasts`), the concentration goes back to the cast of a caster still out of it, and a cast whose caster is in it and holds nothing ends.
A round is 6 seconds everywhere (`rules.SecondsPerRound`): seconds become `seconds / 6` rounds (rounded down, `roundsOfSeconds`) and rounds become `rounds * 6` seconds.
`combatants` keeps what the effects leave on it, worked out again by `refreshCombatants` after every change: `conditions`, `effect_conditions`, `effect_ac_bonus`, `effect_ac_min`, `effect_climb`, `effect_speed_pct`, `effect_speed_add_ft`, `effect_no_action`, `effect_no_move`, `exhaustion_level`.
The rolls and the speed read those, so the advantage rules see an effect's condition like any other.
`own_conditions` lists the conditions an effect gives that also stand by themselves, so the effect's end leaves them.
`manualConditions` (the rule `conditions.Standing`) is the one place that says which conditions stand by themselves: the refresh, the master's "Do mestre" card and the readers go through it.
Every write of the conditions outside the refresh goes through `writeConditions`, which keeps `own_conditions` with them and notes what it held, for the undo of the action (`actionEvent.OwnBefore`).

## The order of a turn

Code in `lasting_effects_clock.go`.

- **End of a turn.** `EndTurn` ends the combatant's part, opens one `EFFECT_SAVE` reaction window for each effect that asks an end-of-turn save (ordered by effect id), and returns while any is open; `settleReactions` calls `releaseHeldTurn`, which passes the turn once none is open.
  `RollEffectSave` closes its window first and then resolves the effect (a pass ends it), so the window never closes twice.
  A window whose effect ended closes with `EFFECT_ENDED` or `CASTER_LOST_CONCENTRATION`.
- **Damage at the end of a turn.** An effect with a `turn_trigger` whose clock ends at the end of its target's turn (Acid Arrow, `until_end_of_turn_of`) lands its damage as the clock runs out: `effectsBeforeTurn` calls `dealDamageAtEnd` before it ends the row, on a target that still stands, through the target's resistance (an NPC takes it at once, a player's character's waits for the master with the steps the master applies).
  The row shows the trigger with phase `END`.
  A target that went down, an effect the master ended and an undone cast leave nothing to land.
- **Start of a turn.** `startTurn` first ends what ends at the start (`effectsBeforeTurn`), then rolls the damage of a turn trigger once for the creature (`effectsAfterTurnStart`) and opens the start saves.
- **A save asked again on damage** (`end_save.on_damage`, Hideous Laughter). `afterDamage` calls `effectDamageSaves`, for a player's character, an NPC and a character's creature alike; a creature the damage defeated is asked nothing: its window closes with the hit. A creature's save is rolled by the master, as at the turn's start and end (`windowToAnswer`), so its player is sent no window (`ownerAnswers`).

An effect with `applies: hit` is made only on a target an attack hit, once the hit stands ([The effect an attack leaves](attacks-and-damage.md#the-effect-an-attack-leaves-on-whoever-it-hits)).
Acid Arrow's has the catalogue's `turn_trigger` dice (2d4) plus `per_slot_level` (1d4) for each slot level above the spell's own (`effectmods.DefAtSlot`); the cast's undo takes the row back with the cast's other effects.
A duration with `anchor: caster` ends at the caster's turn (Ray of Frost, −10 ft of speed); without it, at the target's (Shocking Grasp, no reactions).

## The effect a feature's hit leaves

The answer to a feature's offer of APPLY ([Attacks and damage](attacks-and-damage.md#a-features-push-or-pull)) puts the effect with `putLastingOnTargets`, the path of a spell's.
The rider names it in `EffectKey`, a key of its own that is the row's source key; the source kind is `feature`, the clock is the definition's (`lasts` or `duration_rounds`, anchored on the attacker, so "next turn" is never the one in progress), and the row's group is the offer's ID, which two riders of one hit never share.
A second answer of the same rider on the same target ends the first row (`replaced`) and puts its own; effects of two features both hold.
No "added" line is written: the rider's line is the act's, and the effect's end has the line any effect's end has.
A target a ward keeps one of its conditions from ([Protection from Evil and Good](#the-spells-that-change-a-roll-or-a-number)) gets no row, with or without a saving throw: the line says "Não teve efeito." to who reads the condition (`readsKeptOff`), and only the master reads why.
An immunity is different: no player learns of it.
A target immune to it reads as passing the save when the rider has one, and the master reads the reason beside the roll.
With none, the row goes on and gives nothing: no condition, one inert modifier that nothing counts (`effectmods.Inert`), and no label of its own.
The master and the target's own player read the row as it is (the immunity is on that character's sheet), so no turn option of that character is blocked.
Every other player and the table screen read the target as if the effect held it: conditions, their names and chip come from the conditions the inert modifier keeps from the moment the row lands (`effectmods.Told`), so that editing the rider mid-effect changes neither target; `feature_effect_told.go` is the one place, for the combat and for a row that went home with a character.
The log's line of the conditions the master marks is told the same way: on a creature with a feature's effect, held or not, the event keeps beside the true lists the ones the other players read (`cond_told`, `cond_told_before`), in one order.
What the app enforces is true to whoever acts with it: the movement a joint turn has left, for its partner or driver, is the creature's own, and rolls and previews stay true: no die and no advantage appears that does not hold, so a player can tell from a roll's mode that a condition is not in force.
The rider's line for an immunity is the same for every player; only the master's says why (`CombatLogHitRider.no_effect_pt`).

## A rider spent by a roll

The rider of an instantaneous spell, or of a spell of 1 round, has a clock of its own on a turn: `EffectDef.Duration`, which the loader accepts on a spell's entry only for those two and only as `until_start_of_turn_of` or `until_end_of_turn_of` (`checkRiderDuration`).
`anchor: caster` names the caster's next turn; with no anchor it is the target's.
A rider whose entry names no anchor gets none from `applyLastingSpell`, so `endsOf` anchors it on each target and `nextTurnRound` picks the target's turn this round when it has not acted yet, the next round's when it has.
Vicious Mockery's rider is the modifier `attack_disadvantage` with `once`: `creatureFacts` fills `combat.Creature.AttackDisadvantage` with the key of the first such effect not spent (`effectAttackDisadvantage`), and `combat.AttackMode` lists it as `SourceEffectAttack` ("Zombaria Viciosa: desvantagem neste ataque"; "Outra fonte" when the master hides an effect).
The next attack roll spends it, hit or miss: `spendAttackEffects` sets `combatant_states.spent_at`, called from `afterAttack` (every `RollAttack`) and from `spellAttack`.
The row stays until its clock ends it, and its card adds "Já usada em um ataque".
The attack's or cast's event keeps the ids (`EffectsSpent`), and the master's undo clears `spent_at` (`restoreContestState`, which also gives back the Help a spell attack used: `HelpUsed`).
Guiding Bolt's modifier is `attacked_advantage` with `once`, on the target: `creatureFacts` fills `combat.Creature.AttackedAdvantage`, and `combat.AttackMode` lists it as `SourceTargetEffect` ("Raio Guiador: vantagem neste ataque") on every attack roll against the creature, in the previews and target lists too.
The next attack roll against it spends it the same way, a spell attack and a trap's attack included (`trapCaughtEvent.EffectsSpent`; a trap's later attacks at the creature roll without it).
A spent one is on no card (`groupsOf`), and the undo of the roll brings it back.
A spell of 1 round may state the turn it lasts to, with `anchor: caster` (Guiding Bolt: the end of the caster's next turn; Chill Touch: its start).
A Guidance or Resistance die instead ends its effect with the roll (`spendOnceEffects`).

## A condition picked with the cast

A row with `condition_choice` (Blindness/Deafness) takes `condition_key` on `CastSpell`, `CastSpellOutsideCombat` and `ReadyAction` (`conditionPickOf`): one of the choices, refused otherwise and on a spell without a choice, before anything is spent.
`Content.PickedEffect` makes the cast's copy of the definition, with that condition and its audience.
A readied spell keeps the pick in the event of its Ready (`heldPickOf`), and a held cast keeps it in its stored request.
`AddLastingEffect` refuses such a spell: the master adds the condition.
A `roll_bonus` with `save_abilities` counts only on a saving throw of those abilities (`combat.RollBonus`; every road that rolls or previews a save asks `withRollBonus` with the ability, and a table's spell may not write it), and `hit` rows of an attack that opens no damage (Ray of Enfeeblement) land at the cast.

Slow, Fear and Ray of Enfeeblement are `public` rows with a `player_label_pt`: who does not play the creature reads that label alone (the card is the master's and the owner's), a hidden creature or effect gives them nothing, and the table screen shows no effect of anybody (`leaktest/holdrows_test.go`).
Fear's `end_save.note_pt` is added to the save window's text: the app asks nothing about sight.
The same note lets whoever rolls that save leave it unrolled (`effecttext.SkipByRule`, the prompt's `skip_by_rule` and `skippable`): the player of who saves too, not the start-of-turn save.
The server judges a player's skip by the row and the caller (`refusePlayerSkip`): with no note, or on an effect the player may not read, it is refused as a window they may not answer; with a d20 of that save held for a question, the question is answered first.
The master may skip any save.
A skip keeps the effect, closes the window and writes the same event and log line whoever made it.

Speed multipliers: the highest increase times the lowest reduction (`combat.SpeedPercent`), so Haste and Slow give 100.

A `creatures` target with a `reach_ft` and no count (Pass without Trace, `SpellTarget.Picked`) is no area: it needs at least one target, cover counts, and a readied release names them.
The other spells with no count (read from the text) are handled as areas.

## Regaining no hit points

The modifier `no_healing` (Chill Touch, until the start of the caster's next turn) makes a heal give 0: the use, slot or potion is spent all the same.
It reads the healed creature's own combatant: an effect on a familiar or a summon leaves its owner's heals alone.
`regainsNothing` is asked by `healCombatant` (healing spells, drain, Channel Divinity, class resources and features, Second Wind, a potion or a table action in a fight), by `healCharacter` (a potion used on a character outside the combat) and by the table's hooks (`planHook`: the hook heals nothing; a `drop_to_zero` one that would heal nothing spends nothing).
A natural 20 on a death save counts as one success instead, at 0 hit points (`deathsave.Settle`); the character is stable only if it was the third.
Temporary hit points, Aid's raise of the maximum, the master's correction and revive, and every undo are not healing.

## Outside a combat

`castCharacterEffects` writes the rows when a cast that lasts takes effect (`takeEffect`), and `closeCast` deletes the cast's rows with it (`endCharacterEffectsOfCast`).
When a combat ends, an effect under concentration whose named caster fell or keeps no effects (`keepersOf`) is not given back (`effectRowsToCharacters`).
One with no caster named is given back.
A named NPC that leaves a running fight takes its effects as they are, one held by a monster too, and the master ends it by hand; a player's character that leaves gets what the fight's end would give it.
`AdvanceGameTime`, a finished long cast and `TakeRest` move game time on (`advanceGameTime`); an effect whose seconds run out is deleted, and a concentration spell whose time runs out ends (see [Casting](casting.md)).
`checkModeOf` (scene checks, puzzle hints, trap searches, the checks and saves the master asks for) reads the character's rows when it is not a combatant (`outsideModeOf`): conditions, exhaustion, the advantage on saves, the dice (Bless, Bane) and the fixed bonuses (Pass without Trace) go in the roll, and `checkMode.shownCheck` writes the sources.
An asked check or save keeps them as notes of the roll instead (`checkMode.effectNotes`; see [Contests](contests.md#asking-for-a-roll-the-group-check)), and `spendOnceEffects` ends a Guidance or Resistance when the roll is written.
Aid's bonus to the maximum is not a `character_effects` row: it is `character_vitals.hit_points_max_bonus`, raised when the cast takes effect and lowered by `closeCast` (`takeBackMaxHP`), with the arithmetic of `casting_aid.go` shared with the combat's `raiseMaxHP` and `endAid`.
A rider that asks a saving throw is not cast outside a combat (`castCharacterEffects` takes no such spell).
An NPC outside a combat has no effect record: the cast's line says the master applies the effect.

## A Wild Shape form's clock

A druid's Wild Shape form (half the druid level, in hours) keeps its time as a lasting effect, `effect:wild-shape`: owner audience (RN-20), no conditions and no modifiers, `source_kind` feature, in a combat a row counted in rounds and out of one a `character_effects` row with `seconds_left`.
When the row ends by its time or by the master, the form ends with it (`formClockEnded` in a combat, `formClocksGone` out of one); see [Creatures: Wild Shape](creatures.md#wild-shape).

## Faerie Fire's outline

A combatant with the `spell:faerie-fire` effect is outlined.
`combat_advantage.go` reads it for the attack's sources (`combat.Creature.Outlined`) and for the hostile beside a ranged attacker (`seesShooter`, `combat_unseen.go`), and `combat_sight.go` for the reactions (see [Who sees whom](reactions.md#who-sees-whom)).
An outlined creature gets nothing from being invisible, as attacker or target; a hide still counts.

## The spells that change a roll or a number

Their entries are in `combat_effects.json`; the slot and, for Magic Weapon, the chosen weapon are worked into the effect at the cast (`effectmods.DefAtCast`).

| Spell | What the effect holds | How it is read |
| --- | --- | --- |
| Invisibility, Greater Invisibility | `condition:invisible`; Invisibility also `ends_on` `attack` and `cast` | Below; the rolls in [Attacks and damage](attacks-and-damage.md#roll-modes) |
| Blur | `attacked_disadvantage` | [Attacks and damage](attacks-and-damage.md#roll-modes) |
| Protection from Evil and Good | `attacked_disadvantage` with `creature_types` and `conditions` (a ward) | Below |
| Mirror Image | `duplicates`, the number left | [Attacks and damage](attacks-and-damage.md#mirror-images-duplicates) |
| Magic Weapon | `weapon_bonus` with the weapon's key and name | Below |
| Barkskin | `min_ac` 16 | [Attacks and damage](attacks-and-damage.md#a-floor-under-the-armor-class) |
| Spider Climb | `climb_as_walk` | [Movement](movement.md#how-movement-works) |

- **Ending on the bearer's act** (`EffectDef.EndsOn`, `lasting_effects_ends.go`, `endOnAction`).
  An attack is every attack roll, a grapple and a shove; a cast is every spell cast in the app, a reaction, a readied spell at Ready, a countered one and a long casting outside a combat when it starts.
  The release of a readied spell casts nothing.
  Every road on which the app casts a spell ends `cast`, through `endOnSpellCast` or `endOnAction`: `CastSpell`, `ReadyAction`, the reactions, `CastSpellOutsideCombat` and `ConfirmCastTimePassed`, `CastSummon` (slot or ritual), and Revivify in a combat or confirmed out of it (`ConfirmRevivifyTime`; a caster who fights by then loses the rows of the combat).
  A feature's summon is no spell and ends nothing, on any of these roads.
  A spell that is only narrated (a scroll, an item's charges, a text action) is no cast of the app and ends nothing.
  A request for Revivify ends nothing, and neither does a refused cast or confirmation.
  Only the bearer's row ends (in a combat with the reason `used`), and the caster stops concentrating when the casting holds nobody any more.
  A cast ends the old effects before it puts its own; an attack ends them after its d20 is settled, so a held attack ends nothing and the attack keeps its advantage.
  The master's undo puts back the row, its clock and the concentration (`ended_concentrations`, [Undo](undo.md)).
  A condition the master marked is not an effect and stays.
- **Holding nobody** (`releaseEmptyConcentration`, `lasting_effects_ends.go`).
  It runs after an effect's row ends (an attack or cast, a cure, a passed save).
  After a cast, a kept quiet save and a hit that Shield stops, `releaseUnheld` runs it for a spell whose effect applies to `failed_save` or `hit`.
  The concentration stands while an effect of that caster and spell, an open window of the cast or its area stands.
  It ends as for an incapacitated caster.
  The line is read by who reads the line of the cast, a quiet answer included: it is the master's only for a hidden caster.
- **Start saves.** `openStartSaves` asks none while what its failure brings, from the same cast, holds the creature.
- **Ending by a cure** (`combat_cure.go`).
  Lay on Hands against a poison and Heal end every source of the condition they cure: the mark that stands by itself and every effect that gives it (reason `cured`).
  An effect that gives other conditions too ends whole.
  The caster of an ended effect stops concentrating when the casting holds nobody any more.
  The master's undo of a cure in a combat puts back the effects, their clocks, the concentration and `own_conditions`.
  Heal cast out of a combat cures the character where it is (`cureOutside`): on its combatant when it fights in the running one (`cureInFight`), and in the effects kept on it, closing a concentration cast left holding nobody.
  An NPC with a sheet is cured the same way, and its healing stays narrated.
  A hold's end and a familiar's sight that stops are no cure: each takes its own source off and leaves the effect.
- **Prone kept by an effect** (`moving.Body.KeptProne`).
  While an effect gives Prone, `StandUp` is refused (`CANNOT_STAND_UP`) and `stand_up_cost_dft` is 0; the master's list still takes Prone off and ends the effect.
- **Wards** (`combat.Ward`).
  The attacker's creature type comes from its stat block, and a creature with none matches no ward.
  A ward gives the attack rolls of its types disadvantage and keeps their conditions off the bearer: a creature's action and rider ([Creatures](creatures.md#what-the-combat-does-with-a-creature)) and a spell's effect (`dropWarded`; the master reads the reason, a player only that nothing took hold).
  A condition the master marks does not pass through the ward.
  A new save against one of those conditions, given by one of them, has advantage when the effect knows its caster (`effectSaveExtras`).
- **The weapon** (`play/enchant`).
  The bonus is +1, +2 from a 4th-level slot and +3 from a 6th, on the attack and damage of the weapon's lines, whose damage is magical.
  It takes a weapon line of the sheet with no magic on it (`link.Attack.Carried`, `Enchantable`); anything else is refused before anything is spent (`WEAPON_NOT_ELIGIBLE`).
  Castings on different weapons of a creature stand side by side.
  The effect stays on the creature it was cast on; a weapon that leaves the sheet leaves the effect waiting on it.
  The target lists carry `weapon_choices`: a player reads those of the player characters in touch reach, the master an NPC's too.
  The caster's player also reads the card of their visible spell on another player character's weapon (`casterReads`).

## Charms and what limits a spell

`target_type` (`humanoid`, `beast`) and `max_intelligence` limit whom an effect takes hold of (`beyondLimit`, `noEffectWhy`): the creature saves as any other, the hit reads "no effect" and only the master reads why.
`ends_on_damage` is under [What damage ends](attacks-and-damage.md#what-damage-ends), and `fight_advantage` under [Roll modes](attacks-and-damage.md#roll-modes).
A charm states no duration: it takes the spell's own time, as every effect does (rounds in a fight, seconds of game time once it goes with its character out of it).
`per_target` gives each creature an effect of its own, so the master ends one alone.
The save a damage asks again has advantage when the row says `damage_advantage` (Hideous Laughter).

## The mark of a move

A weapon attack cantrip may leave a mark that no definition describes: the row has the spell's key, a label and one `on_move_damage` modifier.
The spell's other casters keep their own (`effectSpec.eachCaster`).
It is spent by the creature's own move ([The mark of a move](attacks-and-damage.md#the-mark-of-a-move)); the move's event keeps the row, so its undo puts it back.

## What a player may read

The area a spell keeps (Spirit Guardians, Moonbeam, Cloudkill, Web, Grease, Entangle, Fog Cloud, Darkness, Stinking Cloud, Silence, Spike Growth, Wall of Fire, Flaming Sphere) is not an effect on a creature; it is a zone with its own table and hooks, and the concentration, the clock and the web's effect it shares with the effects are described in [Spell zones](spell-zones.md).

The master's table (`ListLastingEffects`: the rows, the loose conditions, the turn clock, the concentrations and the catalog) is built in `lasting_effects_table.go`; the commands on it are in `lasting_effects_rpc.go`, `lasting_effects_rpc_add.go` and `lasting_effects_rpc_end.go`.

A combatant's list of conditions is answered to every reader in the order of the SRD's list (`conditions.Listed`), its names beside its keys.

`effectViewer` (`lasting_effects_view.go`) decorates the combat the way every viewer may read it (`readsEffect`, `conditionHidden`, `decorate`).
The master reads everything; a player reads the effects the master leaves visible on the creatures they see, with the owner-class conditions limited to the owner. `ListCharacterEffects` gives a player no effect on an NPC.
The label of an effect that gives conditions (`labelFor`, `labelForOthers`) and the log's `CONDITIONS_CHANGED` line (`withoutOwnerOnly`) leave out the ones the viewer may not read, and a log line whose readable conditions did not change is not sent.
An effect the master hides turns, in the sources of a roll, into `OTHER_SOURCE` ("Outra fonte") for everyone but the master, the roller included, whether the source is a condition the effect gives or a modifier: `advantage.HideFor` is the one rule and `combatViewer.hidesSource`, `hiddenToRoller` and `checkMode.hide` put it on every road.
The DC of an effect is the master's and the caster's player's, and the player's whose creature rolls the save when the table rule `show_save_dc` is on (`combatViewer.saveDCFor`).
`combatViewer.readsEffect` says whether a viewer reads an effect on a creature: the cards, the labels, the save's question and its answer use it.
Two readings are separate from it.
The wait for another player's save (`effectSaveWait`) names the roller only for a visible effect of audience `all`.
The log lines go by what their event keeps: `Secret` (`effectHiddenFrom`) and `OwnerOnly` (`effectLineVisible`).
The line of a saving throw is `OwnerOnly` unless the effect's audience is `all`.
The saving throw of an effect its roller's player may not read reaches them as the ability and "Outra fonte".
`effecttext.UnreadPrompt` shapes the question and `effecttext.UnreadResult` the answer: no DC, no `effect_ended`, no `text_pt`.
The event keeps that answer (`lastingEvent.Quiet`), so a retry reads the same.
The sources that exist because of what the effect is read "Outra fonte" (`advantage.HideWhatItIs`).
A held roll of such a save is blind.
What a hidden effect adds with a failed save is hidden.
Any other added effect has the audience of its own entry in the catalogue (`effecttext.AddedAudience`).
If the master narrowed the audience of the first effect by hand, what it adds keeps that narrower one.
On a fog map, a player's copy of the line of an effect is the line as if its targets were only the ones the player may read.
Those are the characters, and the NPCs the player saw when the line was written that the master has not hidden since.
The line of an effect added, changed or ended is decided by the effect and its targets, never by its caster.
A player who does not see the caster (hidden, out of the combat, or an NPC they did not see when the line was written) reads it with no actor.
The line of an area's end is judged by its owner.
A player who may read no target has no line, no hint and no move of their revision.
The audience of an effect is `all` or `owner` in the table; a value the server does not know (`effecttext.ChosenAudience`, `effecttext.StoredAudience`) is stored as `owner` with the effect hidden from the players, so it is the master's alone, and the card and the log line read any audience but `all` as owner-only.
Tests: `TestRN10_AnOwnerOnlyConditionIsInNoReadOfAnotherPlayer`, `TestRN10_TheLabelOfAnEffectNamesOnlyTheConditionsTheViewerMayRead`, and the leak tests `TestAnOwnerOnlyConditionReachesNoOtherPlayer` and `TestAnEffectTheMasterHidesReachesNoPlayer` (which plants a canary label on a hidden effect and reads the combat, the log, the turn options and both lists of effects as every player).

## Table spells and the kinds a table may write

A table spell's effect ([Table content: rules](../rules-table-content.md#the-lasting-effect-of-a-spell)) is read through `Content.CombatSpellEffect`.
The paths above apply it, end it and show it.
Seven modifier kinds are read by the play module for SRD and table effects alike.
A table spell writes none of `attacked_disadvantage`, `duplicates`, `weapon_bonus`, `min_ac` and `climb_as_walk`: the table's menu has no value for the first three, and the last two are refused (`spellModifierRefusal`).

- **`roll_bonus`.**
  A flat bonus on an attack roll, a saving throw or an ability check (`lasting_effects_bonus.go`: `rollBonusesOf`, `withRollBonus`; `play/rollbonus`: `Sources`, `Total`).
  It is listed in the sources of the roll like the dice.
  The riders, Turn Undead, Hellish Rebuke, the reaction view's save and the contests do not add it, as they do not add Bless's die.
- **`attack_advantage`, `save_disadvantage`, `check_disadvantage`.**
  `creatureFacts` (and `outsideEffectsOf` outside a combat) fills them into `combat.Creature`.
  They join the other sources of `Resolve`, so advantage and disadvantage cancel as usual.
- **`resistance`.**
  `modifiersOf` adds the resistance, immunity and vulnerability of the effect to the steps of the damage (`effectResistancesOf`).
  Damage that is not an attack goes through the same steps (`settleDamage`), and outside a combat a trap's does too (`outsideSteps`).
  `nonmagical_bps` covers only the damage of a nonmagical attack.
  A step of an effect the master hides reads "Outra fonte" to everyone but the master (`Modifier.Hidden`).
- **`temp_hp`.**
  `giveEffectTempHP` gives the temporary hit points when the effect lands and keeps the higher pool.
  The row keeps the spell's own number in `value`, which the card shows.
  The pool the effect set is the row's `claim`, and a row that raised nothing, or found no one to give to, is `unclaimed` (`combat.TempHPClaim`).
  A row stored before the claim existed claims its `value`.
  The cast records the pool before it and the claims it took from older effects, so the undo gives them back.
  The end clears the pool only while it is no larger than the claim of the row that ends.
  Outside a combat the same holds on the vitals of each character the cast reaches (`giveCharacterTempHP`, `afterCharacterEffectsGone`).

- **`weapon_hit_damage`.**
  Damage added to the caster's hits; it has a section of its own [below](#the-damage-a-spell-adds-to-the-casters-hits).

## Auras

An aura is a lasting effect that is not put on its targets: a row on its bearer (kind `effect`, the caster of a table spell) whose modifiers include one of kind `aura` (`radius_ft`, `affects`: `self`, `allies` or `enemies`), kept in the row's `modifiers` JSON, so there is no column and no migration.
The card carries `LastingEffect.radius_ft` and `affects`, read by the master and the bearer's owner only.
Code in `lasting_effects_aura.go`.

- **No position is stored.** `effectModifiers` leaves an aura row out of the bearer's own readers; `withAuras(states, cs, viewer)` builds a copy of the states for one roll in which each creature the aura reaches has a view row (the aura mark removed, the same source key and id), once for each source.
  `creatureFacts`, `rollBonusesOf` and `rollbonus.Sources`, `modifiersOf` and `effectResistancesOf` and `checkBonusesOf` then run unchanged on the copy, and `refreshCombatants` keeps reading the real rows.
  The sites that build a roll call it through `statesAtRoll` (attack, damage, saving throws, checks, concentration, traps, contests, the reaction view's save, the effect save).
- **Who is reached.** The side is the bearer's (`Side`), the distance is `distanceFt` in squares of 5 feet, a creature with no place is not reached (the master judges, RN-25), `allies` is the bearer and the creatures on its side (SRD 5.1: "you and friendly creatures"; the bearer is reached once, whatever its square), `self` is the bearer alone and `enemies` the other side.
  A defeated or dismissed bearer gives nothing, and a dismissed creature receives nothing.
- **What it can give.** Only the kinds a roll reads (`roll_die`, `roll_bonus`, `check_bonus`, the advantages and disadvantages, `resistance`).
  `ac_bonus`, `min_ac`, `speed_add`, `speed_multiplier`, `climb_as_walk`, `temp_hp` and conditions are written on the creature when an effect lands, so an aura cannot give them (`auraRefusedKinds`, refused at `effect.modifiers[i].kind`).
- **Who reads what.** A player reads an aura's bonus on their own roll as the source's name, or "Outra fonte" when the bearer is hidden from them or the effect is for its owner only (`PlayerVisible` false on the view row).
  The radius is never sent to a player who does not own the aura.
  The leak rows plant a radius and a bonus and read them as every player, with the master and the bearer's owner as positive controls.
- **A feature's aura.** Aura of Protection is the effect type `aura` of a table feature (`effectaura.go`, `Derived.Auras`, `link.Traits.Auras`).
  It is written once, when the character joins a combat, as one row on the combatant (`source_kind` `feature`, duration `until_dismissed`; `lasting_effects_aura_feature.go`), and it is never saved on the character, so ending the combat drops it (`giveBackOrDrop`).
  Joining twice writes it once (`featureAurasOn`).
  The bonus can be an ability modifier of the bearer, at least `value_min`: the number is worked out once, at the join, from the sheet (`featureAurasOf`: `max(modifier, value_min)`) and written as a plain number, so a CHA 8 paladin still gives +1, and a Charisma that changes later in the same combat changes nothing until the next combat (`TestAFeatureAuraKeepsTheBonusItWasWrittenWith`).
  The bearer is reached by their own aura (`allies` includes them, SRD), and the no-double test guards that it counts once.
  Each bearer gives their own and each feature counts once per bearer: two paladins' auras both reach an ally, and one paladin's two effects of the same feature give once (`spread`, `TestAFeatureAuraGivesOncePerBearerAndFeature`).
  An aura needs its bearer up and conscious, and that is decided when the aura is read, never kept in the row: `aurasOf` leaves a feature's aura out while the bearer is not fighting (a condition that incapacitates) or is at 0 hit points (`downFeatureBearers`, which reads the vitals the way `isDown` does).
  Nothing writes the aura's sleep, so hit points that change by any path (the vitals call, a revive, an undo, a rest) wake or silence it at the next roll.
  A feature's aura gives no next-hit damage (`weapon_hit_damage`) and no `value_ability` outside a feature (`spellModifierRefusal`).

Who reads what:

- The master and the target's player read the card, with its tags.
- The other players read the label alone: the names of the conditions they may read, or `player_label_pt`.
  They read no number behind it, in a combat or out of one.
  Out of a combat, `ListCharacterEffects` leaves out the owner-only conditions (`ownerOnlyConditions`) and the row of an owner-only condition, as the combat does.
  `CharacterEffect.title_pt` is the effect's own name, else its source's, and `total_duration_text_pt` is the whole fixed length ("por 1 hora"), empty when there is none.
  The row keeps only the seconds left, so the total is told only where the catalog gave the length: a potion drunk (`source_kind` `item`) and a spell cast by a character (`source_kind` `spell` with a caster).
  An effect the master put on is empty, as the master may have chosen another length.
  `effecttext` (`play/effecttext`) holds the words.
  The card's `changes_pt` and tags say what the catalog says the effect changes, in a combat and out of one.
  A resistance potion's effect carries the chip "Resistência: fogo" in `tags_pt`.
- An effect the master hides, or whose audience is `owner`, names itself to no one else in the sources of a roll ("Outra fonte"; `hasUnreadEffect`).
- An effect from a caster the viewer does not see names no caster.

Tests: `lasting_effects_tablespell_test.go` and `lasting_effects_cast_test.go`.
The leak rows plant 77 temporary hit points and a +13 bonus and read them as every player, with the master and the target's player as positive controls.

## The damage a spell adds to the caster's hits

A spell with a `weapon_hit_damage` modifier (`lasting_effects_hit.go`, `applyHitSpell`) leaves its effect on the caster, not on the spell's target.
The damage counts on the caster's weapon hits, and a `marked_target` with `spell_attacks` counts it on the hits of spell attacks too.
How the hit uses it is in [Attacks and damage](attacks-and-damage.md#a-spells-hit-effect).

- **The pending effect is the caster's row.**
  It carries the modifier with the dice worked out for the slot of the cast (`dice` set, `per_slot_dice` zeroed: `effectmods.HitAtSlot`) and the spell's save DC.
  The kind `weapon_hit_damage` is in the shared vocabulary (`modifierKinds`, `EffectModifierKind` 27), so an SRD effect file may use it too.
- **Two blocks in one spell.**
  What the effect does to the targets (conditions, the other modifiers) lands on them as a lasting effect like any other (`putLastingOnTargets`), and the hit modifier stays on the caster (`effectmods.TargetSide`, `effectmods.WithoutHit`).
  A spell that only adds hit damage has no target row.
  The rows share the cast's group, so one concentration ends all of them, and the undo of the cast takes all of them away.
  A recast ends the old rows first.
- **The mark.**
  `marked_target` also writes a row on the target: no modifier, no condition, the same group, key and source as the caster's row (`markSpec`).
  A target row the effect already has is the mark.
  Nothing but the spell's name (or its `player_label_pt`) is read on it, and it is as visible as the effect is: hidden by the master or an `owner` audience, it is hidden.
  The public mark is on the marked creature alone: the caster's row is read by the master and the caster's player.
  The line of the log of their end keeps the same rule: for every other player it names the marked creature alone (`lastingEvent.MarkCaster`, kept on the event).
  The caster's row taken off alone has its line for the master and the caster's player only.
  The row keeps the effect's audience, and the limit is one of reading (`effectViewer.readsEffect`).
  The pair is found by group, key and source (`carriesMark`), so it needs no column.
  The cast needs exactly one target and not the caster (`checkHitTargets`, `failed_precondition` before anything is spent).
  The mark ends with the concentration.
  When the marked creature dies the spell stays on the caster, and a recast marks a new creature.
- **Only in a combat.**
  A character outside a combat has no hit to spend it on: the cast is refused with `failed_precondition` before a slot is spent (`checkNotAHitSpell`).
- **The card.**
  `EffectModifier.hit` (`WeaponHitDamage`: `trigger`, `die`, `dice`, `per_slot_dice`, `max_dice`, `damage_type_key`, `damage_type_pt`, `save`, `condition_keys`, `condition_names_pt`, `condition_duration`, `spell_attacks`) is set by `effectViewer.modifierCard`, and `LastingEffect.spent` says a `next_hit` was used.
  The card of the caster says "pending" or "used"; its tags read the damage ("+1d6 no próximo golpe com arma, ...", `effectmods.RowTags`), and a row on a target reads what the spell does to that creature, never the damage.
  Only the master and the combatant's own player are given a card at all (`decorateCard`), and a mark has no modifier, so no other player is ever given these numbers: they read the label alone.
- **The marked creature's id.**
  `LastingEffect.marked_combatant_id` is set on the caster's row of a `marked_target` spell (`effectViewer.markedIDOf`) and read by the master and the caster's player; every other row and reader gets it empty.
  It is the combatant that holds the mark of the same casting (`carriesMark`), so it needs no column.
  It is empty too when the viewer does not see the marked creature (hidden, or out of sight on a fog map), so the id never tells a player a creature is there (RN-10).
- **The caster's card in the app.**
  `hitCards` (`core/effects/hit-effect-text.ts`) turns the caster's own rows that have a `hit` and are not `spent` into the card at the top of the "Ataques" tab (`app-hit-effect-cards`, under the economy row), and the same sentence opens "O que isso muda" of the row in "Seus efeitos".
  The sentence reuses the content editor's damage words (`damageChip`) and writes the trigger, the dice, the saving throw with its conditions and how long they last, and the time left from `rounds_left`.
  The marked creature is named from `LastingEffect.marked_combatant_id` through the viewer's combatant list; with the id empty or the creature not in the list, the card and the line say "no alvo marcado".
  After a miss, the attack sheet adds "<efeito> continua esperando o próximo golpe com arma que acertar." (or "... corpo a corpo ...") for each of the caster's pending `next_hit` and `next_melee_hit` rows (`waitingHitLines`); an `each_hit` or `marked_target` row has no such line.
- **When the concentration ends it.**
  The caster's own line is the conditions line with `concentration_ended`; its `concentration_ended_key` holds the spell for the master and the caster's player. Being incapacitated ends it on every road (see [Attacks and damage](attacks-and-damage.md#conditions-and-concentration)).
  The effect's line is an `EFFECT` entry with change `ENDED`, reason `concentration`, the effect's key and name and the caster as actor; it follows the effect's visibility (hidden or `owner`: no other player reads it).
  The effect's line carries `unused` (`CombatLogEffect.unused`): true when the ended casting held an on-hit effect (a `weapon_hit_damage` modifier of any trigger) that no hit used, so the line reads "acabou sem golpe". A `next_hit` and a `next_melee_hit` are used when they have a `spent_at`; an `each_hit` and a `marked_target` are never spent, so they count as used when a rolled or applied damage holds a roll of the row (`endedUnused`).
  False when a hit spent the row, or the effect is not an on-hit one.
  The bit is stored in the line's event (`lastingEvent.Unused`, set where the casting ends), so the line reads the same later and the undo of the end takes it away with the line.
  Whoever reads the line reads the bit.
- **Tests.**
  `TestAHitEffectCardTheCastersPlayerAndTheMasterReadItWhole`, `TestAHitEffectCardSaysWhenItIsSpent` and `TestAHitSpellTheMarkFollowsTheVisibilityOfTheEffect`.
  The leak tests are `TestRN10_AHitEffectCardIsNotReadByOtherPlayers`, `TestRN10_ABothBlocksSpellKeepsTheHitCardOffTheTarget`, `TestRN10_APendingHitEffectReachesOnlyItsCastersPlayerAndTheMaster` and `TestRN10_TheCastersPlayerAndTheMasterReadThePartWhole`, `TestRN10_TheMarkedIDIsBlankWhenTheCasterDoesNotSeeTheCreature` and `TestRN10_AnotherPlayerNeverReadsTheMarkedID`.

## Exhaustion

A player's character keeps its level in `character_vitals.exhaustion_level` (the vitals apply the halved maximum of level 4: `combat.ExhaustedMaxHP`); an NPC's is a column of the combatant.
`SetExhaustion` and `LowerExhaustion` (master only, `expected_level` required) change it in one transaction, and a long rest lowers it by one.
The level is written by the vitals keeper of the characters module inside the combat write's transaction (the master's call, and the end of a frenzied rage), so the session's number moves once with the write.
Level 6 needs `confirm_death`; in a combat it puts the player's character at three death failures (the `ConfirmDeath` flow), outside one the call marks the character dead (`CombatRoster.MarkDead`).
The concentration save reads `combat.SaveMode` like the other saves (exhaustion 3 gives disadvantage, with `second_d20_face` for physical dice); its prompt (`ConcentrationSavePrompt`) carries the same mode and its sources (`mode`, `mode_sources_pt`, from `concentrationSources`, the function the roll uses too), so the sheet asks for both d20 whenever the roll needs two.

## Table states

A state a table feature defines (a stance, a form; [Table content](../rules-table-content.md#states)) is kept per character, not on the combatant, and the combat starts, counts and ends it (`combat_table_states.go`).

- **Start and end.** `TakeAction` on the feature's action key turns the state on (the action's economy and the use of its resource are spent); with `end_state` it ends the state, free. Starting one that is on is refused (`STATE_ALREADY_ON`), ending one that is off too (`STATE_NOT_ON`); nothing is spent.
- **The clock.** When the turn of the character starts, each state with rounds left loses one and ends at none (`reason` `duration`). A state with no duration is not counted.
- **No sheet for no state.** `statesNow` asks `VitalsKeeper.HasActiveStates` before it reads the vitals, so the clock and the other ends derive no sheet for a character with no state stored.
- **Other ends.** Incapacity or 0 hit points ends the states that end on `incapacitated`; the end of the combat ends the ones that have a duration (`left`); a rest ends the ones that name it (see [Characters](../characters.md#temporary-states)); the master's correction (`AdjustVitalsRequest.end_states`) ends any by hand.
- **Log and undo.** In a combat every start and every end of a state writes a state line of kind `TABLE` (key and Portuguese name of the feature) with its reason: none when it began, then `by_choice`, `duration`, `incapacitated` (0 hit points or a condition), `master` (the correction) or `left` (the combat ended). Outside a combat there is no combat log, so a rest or a correction made there writes no line. A change of the vitals that ends states (`vitalsOf`, the master's correction) also writes the combatant's numbers again (`followEndedStates`), so a speed bonus ends with its state. The action event keeps the states before (`states_before`) and the id of its line (`state_lines`), so undoing the action puts the states back and takes the line away with it (the lines of the vitals, `incapacitated` and `master`, stay in the log, because the undo of hit points does not turn the state on; they never stop the undo chain), and the sheet's armor class, speed and size are worked out again with the states that are on.
- **Who sees.** The states are in the character's vitals (`active_states`, with `rounds_left`) and so only the master and the player read them.

## Other details

- A player's character keeps the two armor numbers of its effects in its vitals, `armor_class_base` (Mage Armor) and `armor_class_min` (Barkskin), written by `syncArmorBase` in the same transaction as every change (`SetEffectArmor`).
- A base-AC effect (Mage Armor) is worked out per target (`modifiersForTarget`: the sheet for a character; 13 + the initiative bonus, the Dexterity modifier, for a summoned creature).
- A base-AC effect takes no hold of a creature that wears armor (or an NPC with a basic sheet) in every path: a cast outside a combat is refused (`TARGET_WEARS_ARMOR`); a cast in a combat reads "no effect" on that hit (`dropWithoutHold`, the reason is the master's) and spends the slot like any other effect the target resists; `AddCharacterEffect` and `AddLastingEffect` leave that target out and answer `failed_precondition` ("the effect takes no hold of ...") when no target is left.
- `AddCharacterEffect`, `EndLastingEffect` on a character outside a combat and `AdvanceGameTime` run in `Service.tx` ([Live session](live-session.md#the-hint-number)): each moves the session's number once, tells the casts to everyone and the vitals the write changed (master and the character's player). A retry of the key moves nothing and tells the casts and the vitals again (the effect's characters, or every character's when the stored result does not say whose).
- `AddCharacterEffect` reads `seconds` with no `duration_kind` as `ROUNDS` (the clock of game time, 1 second to 24 hours); an unknown kind reads as no kind. An effect with conditions and no numeric modifiers (Hold Person, Web, Faerie Fire) is stored with an empty `modifiers` array.
- A retry of `AddLastingEffect` (same key) answers with the cards of the effects its first answer made, read from the ids in the event it wrote (`addedIDs`).
- When a caster who concentrates dies or leaves, the effects it held on others end with reason `caster_left` (logged as `left`) and their follow-up runs (Haste's lethargy, Heroism's temporary hit points).
- An effect whose end gives another (`on_end` in the catalogue) makes it in the same change (`leaveFollowUp`), with a `lasting_effect_added` line before the change's own event (see [Undo](undo.md)).
- Shield's +5 (`combatants.ac_bonus`) is cleared when the caster's turn starts; `startTurn` writes a `combat_effect_ended` event first (the line "O Escudo Arcano de X acabou", read by the master and the caster).
  Aid is ended by `EndCombatEffect` (master only, idempotent by key, not undoable: the HP cut is not given back), which writes the same kind of event with the HP before and after.
