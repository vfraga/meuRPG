# Combat

A combat (in the code, an *encounter*) lives inside the open session: the master picks who fights, everyone rolls initiative, and turns rotate until the master ends it (MR-013).
The contract is `CombatService` (`proto/meurpg/play/v1/combat.proto`); its events travel on the session stream.
It is a separate service from `PlayService` because combat keeps growing; both are implemented by `play.Service`.

This page covers the lifecycle, the calls, the turn order, the joint turn and what each side sees.
Attacks and damage are in [Attacks and damage](attacks-and-damage.md), movement in [Movement](movement.md), spells in [Casting](casting.md).

## Where the code is

| File | Holds |
| --- | --- |
| `combat.go` | `EndTurn` and `EndEncounter` (the thin handlers) |
| `combat_start.go`, `combat_setup.go`, `combat_join.go` | `StartEncounter`; the initiative, the order of a tie, `BeginCombat` and the roster; who joins and where each one stands |
| `combat_endturn.go`, `combat_turn.go` | The phases of `EndTurn`; the joint turn |
| `combat_place.go`, `combat_surprise.go`, `combat_partedit.go` | "Colocar no mapa"; surprise; removing a part of a pending damage |
| `combat_write.go` | The transaction every change shares (`combatTx`, `write`, `finish`) |
| `combat_view.go` | Who sees what, and the publishers of the live events (`publishEncounterChanged`, `publishTurnChanged`, `publishCombatantMoved`) |
| `combat_rules.go` | The arithmetic, pure and tested without a database |
| `combat_turn_options.go`, `combat_spell_targets.go` | The options of a turn and who each one can target |
| `combat_attack.go`, `combat_damage.go`, `combat_parts.go` | The attack roll, the damage roll and its parts |
| `combat_cast.go`, `combat_spells.go` | Casting a spell and what each kind of spell does to its targets |
| `combat_apply_damage.go`, `combat_hit_points.go`, `combat_take_action*.go` | The master settling a hit, NPC hit points, the standard and feature actions |
| `table_effects.go` | The table's costed, healing and temporary hit point actions, the `on_event` hooks of a death save and of a drop to 0, and the pool that recharges on initiative |
| `combat_gate.go` | Why a combatant cannot act now |
| `combat_landing.go`, `combat_pending_view.go` | Where a damage or heal lands, and the pending damage as the viewer reads it |
| `combat_warning.go`, `rulewarn` | The warning of a master's call that breaks a rule |
| `combat_events.go`, `combat_log.go` | Event payloads and the log |
| `combat_vitals.go` | Slots, uses and HP through `character_vitals` |
| `combat_undo.go`, `combat_undo_kinds.go`, `combat_undo_*.go` | Undo: the call, the map of kinds, and the functions of most kinds (the others are in the file of their feature) |

`RollAttack`, `CastSpell`, `RollDamage`, `TakeAction`, `ApplyPendingDamage` and `DiscardPendingDamage` share one shape: the handler reads the request into a `*Call`, runs the transaction as a `*Flow` whose phases keep the order of the reads, the dice and the writes, and answers from a `*Out`.
The frozen characterization tests pin that order.

Pure rules live in `rules/combat`.

## Lifecycle

```mermaid
stateDiagram-v2
    [*] --> setup: StartEncounter
    setup --> active: BeginCombat (everyone has initiative)
    active --> active: EndTurn
    setup --> ended: EndEncounter
    active --> ended: EndEncounter
    setup --> ended: the session ends
    active --> ended: the session ends
    ended --> [*]
```

A partial unique index (`encounters_one_open_per_session`) guarantees one open combat per session even when two calls race.
Ending the session ends the combat in the same transaction.
The mode (`grid` or `theatre`) is chosen at the start and never changes (see [Theatre of the mind](theatre.md)).

## Calls

### Setup and turns

| Call | Who may | What it does |
| --- | --- | --- |
| `GetStartRoster` | Master, session open | Who would enter a combat started now: the party's living player characters, each with whether it has a token on the fight's map (the battle point's destination or the current map) and the square that token gives it, and whether another character's token holds that square (`shares_square`: it would start with no square). Changes nothing; `StartEncounter` still puts each combatant on its token's square when nobody stands there, and a combat that ends puts each token on its combatant's square (`combat_roster.go`) |
| `StartEncounter` | Master, session open | Creates the combat in `setup`, on the current map (which needs a grid), on a battle point's map, or with none in theatre. Puts the group and NPC copies; each NPC rolls initiative at once. With `monsters`, also puts bestiary monsters in the same transaction (see [Encounters](encounters.md)) |
| `GetEncounter` | Members, filtered | The session's latest combat, including one that just ended, or none |
| `SubmitInitiative` | The player on their own character; the master on any | d20 rolled in the app (`roll_in_app`) or the typed physical d20 (`d20_face`), under RN-18. In `setup`, and in `active` for a combatant that has no initiative (a second roll there is `INITIATIVE_ALREADY_SET`, the master's too). A character creature's roll sets its whole summon group. A player's character that holds a Bardic Inspiration die, or a halfling's 1, gets a question first (`held_roll_offer`, see held-rolls.md) |
| `SetInitiativeOrder` | Master | Orders a tie (same total and bonus) |
| `CorrectInitiative` | Master | `active` only. Corrects a combatant's total, or with no `total` takes back the correction that waits; `dry_run` answers what would happen and writes nothing. `invalid_argument` outside 1 to 99, for the total it has when nothing waits (with a correction waiting, that total takes it back), for the total that already waits, and for a follower or a defeated one |
| `BeginCombat` | Master | `active`, round 1, the first in the order on turn. Without someone's initiative: `INITIATIVE_MISSING` with who is missing |
| `EndTurn` | The member's player; the master (any) | Ends one member's part of the turn; when the last acting member ends, the turn passes to the next group not defeated and, after the last, the round rises. `aborted` if `expected_combatant_id` is no longer a member who acts. Refused with `PENDING_DAMAGE` (damage to roll, to apply, or a reaction of the combatant on turn pending) unless the master passes anyway (`discard_pending_damage`); `DEATH_SAVE_DUE` for a player's character with a death save to roll (the master too: he rolls it with `RollDeathSave`, in the app or with a typed d20, and then ends the turn); `REACTION_PENDING`, `MOUNT_SAVE_PENDING` (a rider's save to stay on its mount), `OPPORTUNITY_PENDING`, `HIDDEN_REVEAL_PENDING` while those wait. If nobody is on turn (the combatant left or its character was deleted) only the master calls, and the turn restarts from the first in the order in the same round |
| `EndEncounter` | Master | `ended`; the players' tokens go where they stopped, and every combatant backed by a character (a player's or an NPC's) has its Cutting Words allies switch turned off (`settleEndedCombatants`; the end of a game session does the same). Ending again is not an error |
| `AddCombatants` | Master | Reinforcements: NPCs, initiative rolled at once, and in `setup` or `active` a player's character that is not in the fight (see [Coming into a running fight](#coming-into-a-running-fight)) |
| `AddMonsters` | Master | "Pôr no combate" (see [Encounters](encounters.md)) |
| `RemoveCombatant` | Master | Takes someone out; if it was their turn, the turn passes. Refused (`PENDING_DAMAGE`) while a damage the combatant, or a creature that leaves with it, attacked with or took is still to roll or apply, unless a concentration that ended took the damage's target out of the fight. A player's character leaving a running fight gets what the fight's end gives (`leaveFight`: `giveBackHoldings` for it alone, its die and concentration too, its token and its creatures' where they stood; a concentration on it whose caster keeps nothing ends), and the removal is a line of the log (`COMBATANT_LEFT`, the name kept in the event; the master's alone for a hidden combatant) that no undo passes. The log reads a player's character taken out from that event too (`combatantsOfLog`), so its earlier lines keep the name. The event also keeps the names of the creatures that left (`CombatLogEntry.left_with`), and `Encounter.left_characters` is read from these events (`listsOf`, index `session_events_left_idx`; the master all, a player their own, never in setup, after the end the master alone). A character's effects go back to game time when it leaves in setup, or as an NPC (`effectRowsToCharacters`; its inspiration die is not given back), and its Cutting Words allies switch goes off, a player's or an NPC's (`resetCuttingWords`). Before anybody's turn starts (`letGo`), its areas end and let go of whoever they hold (`releaseArea`), and what it put on the others is ended or freed (`freeWhatItPut`, `FreeCombatEffects`): what stays loses its source, a count on its turns runs on the affected one's, a concentration that goes on keeps the effects it held (a Hunter's Mark goes with the row), and what lasts until a turn of its own, or was held by a concentration that does not go on, ends. A creature leaving because its owner or the master dismissed it cannot be refused: the damage waiting on it is written as dropped (`damage_discarded`, before the `combatant_removed`) |
| `SetCombatantSide` | Master | "Aliado" or enemy for an NPC (`side_set`); passes over opportunity offers now between allies; who enters a combat may carry the side already (`Participant`, `MonsterGroup` and `AddMonsters`), and `moving.Placement` picks squares by it |
| `SetConcentrationNameSeen` | Master | Chooses whether the players read the name of what a combatant of any kind concentrates on (`concentration_name_set`); see [Who sees what](#who-sees-what-rn-10-rn-20) |
| `SetCombatantMount` | Master | Marks an NPC or a creature as a willing mount (`controlled` or `independent`) or takes the mark off (`mount_kind_set`); see [Mounted combat](movement.md#mounted-combat) |
| `RollMountSave` | The rider's player; the master (for an NPC rider too) | The Dexterity saving throw a mounted rider owes after its mount was moved against its will or it was knocked prone, DC 10, with the held-roll gate; a failure throws the rider prone onto the nearest free square next to the mount, and a rider at 0 hit points falls with no roll (see [Mounted combat](movement.md#the-riders-save)) |
| `MountCombatant`, `DismountCombatant` | The rider's player; the master | The rider gets on a willing mount within 5 ft or off onto a free square next to its space, for half its speed, once per move (`combatant_mounted`, `combatant_dismounted`); see [Mounted combat](movement.md#mounted-combat) |
| `SetCombatantHidden` | Master | Shows or hides one NPC (`combatant_id`) or a band of up to 40 (`combatant_ids`) in one change, with one `combatant_hidden_set` event for each creature that changed; undo passes over it |
| `SetMonsterReactionMode` | Master | Chooses how an NPC's Parry is decided: the server on its own (default) or "Perguntar", a window for the master ([Reactions](reactions.md#parry)) |
| `SetCombatantCover` | Master | Cover by hand (none, half, three-quarters, total); on a map it is cleared when the combatant moves. Without a map the same call takes [who stands beside it](theatre.md#who-stands-beside-whom) |
| `SetCombatantConditions` | Master; the player only to end their own concentration | See [Attacks and damage](attacks-and-damage.md#conditions-and-concentration) |

### Acting

| Call | Who may | What it does |
| --- | --- | --- |
| `GetTurnOptions` | The player on their own character; the master on any | What the combatant can do now, with targets, distances, modes and the damage still to roll; answers off turn with everything disabled and the reason |
| `RollAttack`, `RollDamage`, `ApplyPendingDamage`, `DiscardPendingDamage`, `RemoveDamagePart` | See [Attacks and damage](attacks-and-damage.md) | The two-step attack |
| `RequestRollMode`, `AnswerRollModeRequest`, `CancelRollModeRequest` | Player asks; master answers | A mode the server did not suggest |
| `CastSpell`, `PreviewSpellArea`, `ResolveHiddenReveal`, `EndConcentration` | See [Casting](casting.md) | Spells |
| `TakeAction` | The player on their own character, on their turn; the master on any combatant on turn | Standard actions and feature actions; the table's actions that spend several points, heal or give temporary hit points (`spend`, `heal_target_combatant_id`: see [Attacks and damage](attacks-and-damage.md#the-tables-actions-that-spend-heal-and-give-mr-025)) |
| `AnswerRageEnd`, `EndRage`, `UseHitRider` | The barbarian's player / monk's player; master (also a creature's rider) | See [Attacks and damage](attacks-and-damage.md) |
| `UseCreatureAction` | The master, for the NPC on turn; the owner or the master, for a [commanded creature](creatures.md#a-creature-commanded-by-its-owner) | A save action or an action with no roll from the NPC's stat block: see [Attacks and damage](attacks-and-damage.md#a-creatures-actions-and-riders) |
| `SpendLegendaryAction` | Master | The legendary actions of a creature on a text option, at another creature's turn: see [Legendary actions](#legendary-actions) |
| `MoveCombatant`, `GetMoveOptions`, `SpendMovement`, `StandUp` | See [Movement](movement.md) and [Theatre](theatre.md) | Movement |
| `OfferOpportunity`, `WithdrawOpportunity`, `DeclineOpportunity`, `SkipOpportunity` | See [Movement](movement.md); the master's `OfferOpportunity` works in both modes | Opportunity attacks |
| `AnswerReaction`, `MarkReactionRolling`, `ResolveConcentrationSave`, `UseReaction`, `DeclineReaction` | See [Reactions](reactions.md) | Reaction windows |
| `ReadyAction`, `CancelReadied`, `FireReadied` (`ReadyService`) | The player on their own character, or the master on any combatant, on its turn; `FireReadied` the master only | Ready and the fire of a readied action: see [Readying](readying.md) |
| `RollDeathSave`, `ConfirmDeath` | See [Death and revival](death-and-revival.md) | The fallen |
| `AdjustCombatantHitPoints` | Master | "Dano/Cura" and "Valor exato": damage, healing or an exact value, and temporary HP. An NPC taken to 0 HP stops concentrating, with the end a damage to 0 HP has (`endConcentrationAtZero`: the spell's effects, its creatures and the log line); the undo of the adjustment takes that end back with it. A change that takes hit points from a combatant that still concentrates answers the DC of the save (`concentration_dc`) and asks nothing by itself. A player's character changes through its vitals (`adjustCharacter`): damage from above 0 goes the road of an applied damage with no attacker and no resistance, damage at 0 changes nothing, a heal wakes from 0, an exact value writes the current hit points (the beast's in a beast form) and falls or wakes like any change, and the dead keep their numbers. The concentration save a damage owes opens its window, filed under an id of the correction's own; a combat in setup opens none |
| `AskConcentrationSave` | Master | The concentration save for damage taken by hand, or by a trap whose damage waited from before the combat (1 to 9999). A player's character gets the window a damage opens ([Reactions](reactions.md)); an NPC or a creature is rolled at once, except an NPC with a use of Legendary Resistance left, whose window waits for the master. A save that waits holds the combat, except that of a hidden NPC, which holds nothing; answered once the NPC is no longer hidden, it is told and logged as any save's. Refused when the combatant does not concentrate, its save already waits or the combat is not running |
| `EndCombatEffect` | Master | Ends an effect such as Aid (idempotent by key, not undoable) |
| `UndoLastAction` | Master | See [Undo](undo.md) |
| `ListCombatLog`, `GetCombatHighlights` | Members, filtered | See [Combat log and events](combat-log.md), [Highlights](highlights-and-summary.md) |

State errors are `failed_precondition` with the `EncounterBlocked` detail and a reason: `MAP_HAS_NO_GRID` (with the `map_id`), `NO_CURRENT_MAP`, `ENCOUNTER_ALREADY_OPEN`, `NOT_IN_SETUP`, `NOT_ACTIVE`, `NOT_YOUR_TURN`, `NOT_PLACED`, `TOO_FAR` (with `missing_ft`), `SQUARE_OCCUPIED`, `WALL_ON_SQUARE`, `SPACE_OFF_MAP` (these three, from the room check of the master's move and placement, carry `space_squares` for a creature of more than one square; the `SQUARE_OCCUPIED` a walk meets on its way does not), `NO_FREE_SQUARE`, `TOO_MANY_COMBATANTS`, and in actions `ACTION_USED`, `BONUS_ACTION_USED`, `REACTION_USED`, `ATTACKS_USED`, `ATTACK_ACTION_FIRST`, `NO_SLOT`, `NO_USES`, `TARGET_OUT_OF_REACH`, `TARGET_DEFEATED`, `TARGET_DEAD`, `COMBATANT_DOWN`, `PENDING_DAMAGE`, `REACTION_PENDING`, `DEATH_SAVE_DUE`, `DAMAGE_ALREADY_ROLLED`, `DAMAGE_NOT_ROLLED`, `NOTHING_TO_UNDO`, `WRONG_DICE_MODE` and more (the enum in `combat.proto` is the list).
Callers never depend on message text; the app turns the code and detail into Portuguese (`combat-errors.ts`).

### Using a feature

`UseFeature` (`FeatureService`) takes a feature action that declares a use: `TakeAction` refuses its key.
It is used on the combatant's turn, or on any turn when the feature spends the reaction (also while an opportunity offer waits for the user).
The refusals are `NOT_YOUR_TURN`, the economy's, `NO_USES`, `COMBATANT_DOWN`, `FEATURE_TARGET` (with `combatant_ids`) and `FEATURE_CHOICE`; nothing is spent on a refusal.
[Feature state](feature-state.md#using-a-feature) has the order of the checks and what is written.

### Equipping and stowing gear

Equipping or stowing gear costs nothing outside a running combat that holds the character.
In a combat the player may do it only on their turn, with the same refusals as an attack.
The first weapon drawn or stowed in a turn uses the free object interaction (`combatants.object_interaction_used`, cleared by `ResetCombatantTurn`).
A second weapon, or the shield, costs the action (`ACTION_USED` when it is spent); an extra action that allows using an object pays instead.
Body armor is refused (`ARMOR_IN_COMBAT`), as donning it takes minutes (SRD 5.1).
The master has the last word: no turn, no economy, armor included.
A change writes no combat log line and is not in the undo, so the master's undo of an earlier event can give back the action an equip spent.
The encounter revision goes up with a change, and the combat streams are told after the commit.

## The master's warning

A master's call that breaks a rule of `MasterRule` (`rule_warning.proto`) is refused with `failed_precondition` and the detail `MasterRuleWarning`, which lists every rule broken and, for each, the target and the numbers, except the rules the action already carries (confirmed when it was offered or held).
Nothing is written, spent, rolled or held.
The master sends the call again with those rules in `confirmed_rules`, and it goes ahead.
A confirmation covers only the rules it names, and a rule that the call does not break is ignored and not kept.
It holds for whoever the master acts for: an NPC, a monster, a creature or a player's character.
A player's call is refused as the rule says, a legal call does not warn (except for a step of a Multiattack or for a bonus action or an extra reaction of a stat block that the app cannot read), and a player's request with `confirmed_rules` is `permission_denied` before anything else in it is read.
The product rule is [RN-29](../../product/rules.md#the-masters-warning).

| `MasterRule` | Where it is checked | `missing_ft`, `limit` |
| --- | --- | --- |
| `SPELL_RANGE` | A listed target and each ray (`checkTargetRange`), the point of an area (`planArea`, noted by the cast), a spell rolled as an attack line (`attackFlow.checkReach`), a teleport's square (`checkTeleport`), Revivify's touch (`revivify.go`) and a cast outside a combat (`casting_reach.go`) | feet past the range |
| `REACH` | An attack (`attackFlow.checkReach`, against the longer of the weapon's reach or range and its long range), a grapple or a shove (`mustBeInReach`, the natural reach) and Help with an attack (`helpTarget`, 5 ft) | feet past the reach |
| `TOTAL_COVER` | An attack (`readCover`), a listed spell target in a combat (`checkTargetCover`) and outside one (`casting_cover.go`) | none |
| `ACTION_USED`, `BONUS_ACTION_USED` | Every call that spends one and has `confirmed_rules`: attacks, casts, standard actions, Help, Hide, grapple, shove and escape, a creature action, a feature, a maneuver's grapple, a metamagic cost and Revivify (`takeEconomy`); for a commanded creature, the owner's bonus action, on its attack, action of text, walk in feet and standing up | none |
| `REACTION_USED` | A reaction attack, a reaction window's answer, an opportunity offer made by hand and a readied release for an NPC, and a feature that spends the reaction (`takeEconomy`, `takeSpent`) | none |
| `ATTACKS_USED` | An attack after the last one of the Attack action or the Multiattack (`attackEconomy`) | none |
| `WEAPON_LOADING` | A shot of the action with a weapon with loading that already shot in it (`attackFlow.loadingEconomy`) | none |
| `BONUS_ACTION_SPELL_LIMIT` | A cast in a turn that already has the bonus action spell, or the other way round (`takeEconomy`, `behindEconomy`) | none |
| `COMMAND_RANGE` | An act of a commanded creature past its distance from its owner (`passOrder`); see [Creatures](creatures.md#a-creature-commanded-by-its-owner) | feet past the distance |
| `ACTION_RANGE` | A target of a stat block action that picks its targets, past the distance its text gives (`creatureFlow.measure`) | feet past the distance |
| `GRAPPLE_SIZE` | A grapple or a shove of a creature more than one size larger (`mustBeInReach`) | none |
| `TARGET_COUNT` | More targets or rays than the slot takes, in a combat and outside one (`checkCount`) | `limit`: the most it takes |
| `ATTACK_GRAPPLE_SIZE` | `UseHitRider` applies a grapple to a target bigger than the attack's text takes (`statblock.TooBig`) | `max_size`: the SRD's word |
| `ATTACK_ALREADY_HOLDS` | An attack roll on another creature while the attacker holds as many as that attack takes (`checkGrip`), and `UseHitRider` when another hold of that attack was made after the roll (`noteGripAtApply`) | `held_ids`: who it holds |

A break of a rule that concerns a creature names it in `target_id`: a combatant in a combat, a character outside one.

On a map, a creature with no square is no break of the master's for reach, range or distance.
Without a map (RN-25) no distance and no map cover is measured: an attack is beyond its range only when its [distance](theatre.md#how-far-the-target-is) says so, and the master's total cover mark, the economy, the count and the grapple size are checked.
The closeness of several targets and the tools by hand (moves, conditions, effects, hit points, the undo) are not checked.
Potions, equipping, a search, moving a zone, readying and ending a rage take no `confirmed_rules`; Lay on Hands, sorcery points and Bardic Inspiration used by the master are not stopped by a spent part of the turn.
Nor is the master's `AssumeWildShape` or `StartFamiliarSight` (`spendAction` lets him through).
A feature's use once a turn and Flurry of Blows before the Attack action pass for the master with no warning ([feature state](feature-state.md#using-a-feature)).

**What still refuses the master**, before any warning: the turn, a defeated or dead target, a question that waits, no spell slot, a spent resource, use or usage limit, a Revivify of a character whose player has another living one (RN-03), more targets than any cast takes (`maxSpellTargets`), a weapon that cannot take Magic Weapon (`WEAPON_NOT_ELIGIBLE`), and a typed attack roll against duplicates with no d20 of theirs (`DUPLICATE_ROLL_NEEDED`).

**When it asks.** The question is asked once, after the call's checks and before a reaction window can hold it.
A casting that takes time is asked when it starts, not when it finishes.
A held action that runs again, and the answer to a held roll, never ask; a rule such a run breaks that the call did not break when it was made goes through, and the log says it like any other, to the same readers.
An answer given now to a window or an offer asks, and passes its own `confirmed_rules` on.
The attack that answers an opportunity offer made by hand, and a readied release, inherit the rules confirmed before (from the offer's event, or the `READIED` window's `trigger`) and name only the rules still to be asked.

**What is kept.** The event of the action itself, never a side line of the same change, keeps the rules it went past (`rules_passed`) and the combatant that broke them; a contest keeps them on its start event, which the line of its resolution reads.
`CombatLogEntry.rules_passed` shows them to the master and to the player who owns that combatant, never to the target's owner, another player or the table screen; `TOTAL_COVER` is left out for a player who does not know the cover (RN-10).
A cast outside a combat keeps them on its own event, and `OutsideCast.rules_passed` shows them to the master and to the caster's player alone.

A new rule takes one value of the enum, its sentence in the web (`combat-errors.ts`) and one check, which notes the break with `Collector.Take` in place of the refusal; a route asks with `combatTx.settleRules`.

## Legendary actions

A creature whose stat block has legendary actions has `rules.LegendaryActionsPerRound` (3, SRD 5.1) a round.
What it spent is kept as `creature_spent.legendary_actions` ([Data](../../data/combat.md)).
Only the master spends them, one option at a time, at the option's cost.
Three paths share one rule (`combat_legendary_spend.go`):

| Path | Option kind | What it does |
| --- | --- | --- |
| `SpendLegendaryAction(option_key)` | `text` | Counts the cost and writes `legendary_action_spent`, a master-only event and line. The master plays the option by hand. |
| `RollAttack` with `legendary_option` | `attack` | The attack flow as it is (reaction windows, pending damage, log), made off the creature's own turn. It spends the cost instead of the action, the attacks made, the reaction and the running start. One attack for each spend. It is not a reaction and not the extra action. |
| `MoveCombatant` with `legendary_option` | `move` | A walk by the usual rules with a budget of its own: see [Movement](movement.md#legendary-moves). |

An option of kind `attack` is `LEGENDARY_WRONG_KIND` in `SpendLegendaryAction`, and so is one of kind `move` while the creature stands on a square.
The `ActionKey` of an attack option must be the stat block action of the `attack_key` (`LEGENDARY_WRONG_KIND` otherwise).
The master's `LegendaryOption.attack_detail_pt` is the numbers of that action in Portuguese ("Cauda: +14 · 2d8 + 8 de concussão · alcance 4,5 m": name, attack bonus, damage, reach in meters); it is empty for `text` and `move` options and is part of `Combatant.legendary`, so no player reads it.
`LegendaryOption.attack_key` carries that key to the master's screen, and `name_pt` the option's name in Portuguese; the screen shows no other name (`name_pt` is the English name when the content has no Portuguese one).

The rule is checked before anything is rolled, and again with the spend inside the transaction of the action, so a refused action spends nothing.
It refuses with these reasons:

- `NOT_ACTIVE`: the combat is not running.
- `LEGENDARY_UNAVAILABLE`: the creature is not an NPC with legendary actions, is defeated, is incapacitated, or is in a Haste lethargy.
- `LEGENDARY_OWN_TURN`: the creature has the turn.
- `REACTION_PENDING`: a reaction window or hold is open, so nobody's turn goes on.
- `LEGENDARY_OPTION_UNKNOWN`: the creature has no such option.
- `LEGENDARY_WRONG_KIND`: the option is not of the kind the call makes.
- `LEGENDARY_NONE_LEFT`: the cost is more than what is left.

A creature surprised at the start of the combat cannot spend either.
A player gets `permission_denied`.
The actions come back when the creature's own turn starts (`ResetCombatantTurn`).
A `move` option of a creature with no square (a combat without a map, or a creature not placed) is one the engine cannot walk.
It is offered as text and spent through `SpendLegendaryAction`, with the master-only line and the undo.
The master reads `actions_left`, `usable_now` and, on each option, `affordable` in `Combatant.legendary`.
The text spend is a master-only line (`COMBAT_LOG_KIND_LEGENDARY_SPENT`: creature, option name as the SRD has it, cost).
Its stream hints, `encounter_changed` and `combat_log_changed`, go to the master alone, and so do those of its undo.
The players cannot count the spends.
An attack and a move are the ordinary lines every player reads, with the ordinary hints.
Their event keeps the cost as `spend_cost`, a name that does not say what paid it (RN-20, RN-29).
A legendary attack that a reaction window holds spends nothing while it waits.
The replay the last answer releases spends its cost once, as the master that asked.
Legendary Resistance is a trait of the same stat block: see [Legendary Resistance](creatures.md#legendary-resistance).

## How `play` reads the other modules

| Interface | Implemented by | What for |
| --- | --- | --- |
| `CombatRoster` | `characters.Service` | Who can fight, with initiative bonus, speed and maximum HP (`rules.Derive` for a full sheet; as it stands for a basic one). A character's AC, attacks, standard actions and feature actions (`link.Sheet`); `TurnOptions` with the slots and uses already spent; the spell as the caster casts it (`link.Spell`); a target's save bonus (a basic sheet has none: `Known` false); `MarkDead`, `ReviveDead`, `DamageModifiers`, `SceneOptions`, `PartyLevels`, `MonsterNpc`, `CreatureEyes` |
| `DiceModes` (`ForcedDice`) | Adapter over `campaigns.Service.CampaignDiceMode` | What the campaign forces: nothing, everything in the app, or everything physical (RN-18). The player's preference only sets the default the screen highlights |
| `MapKeeper` (and `MapGrid`, `BattlePoint`, `MapTokens`, `SetTokenPositions`) | `maps.SessionMaps` | The grid, a battle point's map, token positions, and moving the players' tokens at the end |
| `CombatDefaults` | `campaigns.Service` adapter | The table rules (`StoredTableRules`, `CombatWithoutMap`) |

A basic sheet becomes a minimal `rules.Derived` (structured attacks as `basic:0`, `basic:1`, and the ten standard actions), so the engine serves the Goblin as it serves a full sheet.
An NPC made from a stat block also has, after those, the block's attacks that a basic sheet never held (`neverFit`, `characters/statattacks.go`): a flat damage, no damage, or one past the third that fits.
Each is keyed by its action ("monster:pit-fiend#tail"), so the Multiattack, the limits, the extra damage parts, the rider, a reaction and the readied action know it as any creature's attack.
One of the three that the master took off stays off, and one the master typed under the same name wins.

## The grid and the order

The map has `grid_columns` (4 to 200 squares of 1.5 m across the image's width); rows follow the image's proportion (`round(columns × height / width)`, 1 to 400) and are not stored.
The combat copies the grid when it starts (`encounters.grid_columns` and `grid_rows`), so changing the map's grid afterwards touches nobody.
Each combatant starts on the square of the character's token if it has one and its whole space has room there (of several copies of an NPC, the first), otherwise without a position: the master places it.
Movement is in [Movement](movement.md).

**The order (RN-19).** Highest total first; on a tie, highest bonus; on a tie of both, the order the master decided (`SetInitiativeOrder`), otherwise the order of entry.
Whoever has not rolled goes last.
The server stores each position (`order_index`) and rebuilds the order on every roll or reinforcement.
A player rolls their own initiative once; the master can correct any value.
In a running fight the master changes a total with `CorrectInitiative` (`combat_initiative_fix.go`), 1 to 99.
It is worth at once when the combatant keeps its place before or after the group on turn.
It waits when the turn is between the old and the new place, when it is that combatant's turn, or when the old or the new total is the one on turn.
It is then kept in `combatants.initiative_next`: the order stays, and `startTurn` puts it in as the round changes, before the first group of the new round is chosen.
While a total waits, `Encounter.next_round_ids` carries the next round's order with the waiting totals the reader may read in force (the master all, a player their own, the table screen none), and the page takes who comes next from it: it works out no order of its own.
It is empty for a reader with none to read, and the page then goes round the order in force.
The creatures of one summon move together. A commanded creature, a mount that carries a rider and a defeated combatant take no correction of their own.
A dry run answers what the call would do (`InitiativeCorrection`); the write sends that answer back as `expected` and is `aborted` when it no longer holds.
Each NPC rolls its own on the server with `crypto/rand`; the physical die is validated by `platform/dice`.

## Coming into a running fight

A player's character comes into a fight by one road at the setup and after it (`addParticipants`).
It brings its hit points, effects, form, concentration and creatures, and no initiative.
It stands on its token when its whole space has room there, over no wall and nobody still in the fight (`placeOnToken`, by `roomAt`; a creature of one square may stand on a wall), otherwise off the map.
In a running fight on a map, `addParticipants` (the road of `AddCombatants` and `AddMonsters`) then puts each NPC that joins without a square on one, by `placeUnplaced`, the placement of `BeginCombat`.
The NPCs already in the fight are left as they are, and so are players' characters and their creatures.
A hidden NPC is placed and stays hidden.
An NPC the map has no room for has no square: `GetTurnOptions` lists no target for it in any list (a spell that stays on the caster still lists the caster) and turns its attacks off with `NO_VALID_TARGET`, as for any combatant without a square on a map.
The attack itself is not refused to the master, whom `checkReach` lets past a missing square.
`nextTurnGroup` never gives the turn to a combatant without an initiative, so every road that hands on a turn skips it, creatures that came unrolled too.
If nobody who can act holds the turn (a defeated combatant left on it holds nothing), the roll starts one.
Until its first turn begins, the master and the combatant's own player read whether it comes in this round or in the next (`Combatant.first_turn`); a roll that is undone takes it away.
The log hosts the addition and the roll on the line of who came in (`logEntry.undoIDs`), which no player's number follows.
An effect anchored on its turn ends at the latest as the next round starts while it has no initiative (`effectsEndingAtStart`).

## Joint turn

A turn belongs to a group (MR-013, RN-19): combatants side by side in the order with the same initiative total, players and NPCs, form a group (`groupRuns`, `combat_turn.go`); someone alone on their total is a group of one.
The group is not stored: it is computed from the order and totals when the turn reaches it (`nextTurnGroup`), and `combatants.turn_state` stores the answer (`idle`, `acting`, `ended`, `commanded`) until the turn passes.
`commanded` is a creature its owner's bonus action commands, in the turn with its owner and holding no end of it ([Creatures](creatures.md#a-creature-commanded-by-its-owner)).
Reordering a tie, bringing in a reinforcement or hiding a member mid-turn does not change a turn that began.

```mermaid
stateDiagram-v2
    [*] --> acting: the group's turn begins (each living member)
    acting --> ended: member's EndTurn (player or master)
    ended --> [*]: the last one ends, the turn passes to the next group
    acting --> [*]: the member leaves, dies or is removed
```

- **A mount in the group.**
  A `controlled` mount takes the rider's total, d20 and tie, and sits right after it in the order.
  `groupRuns` then makes the pair one group with no change of its own (`syncMounts`, `combat_mount_join.go`).
  `mount_prior_init` keeps the mount's own initiative, d20, bonus, tie and the id of the combatant that came before it.
  A dismount, or anything that unseats the rider (the rider removed or dismissed, the mount marked `independent`), gives them back.
  If the combatant the mount came after has left, the mount comes back first among the combatants it ties with.
  An `independent` mount keeps its own turn.
  A mount whose turn already passed this round joins with its economy spent and has no second turn.
  A mount whose turn is still to come joins with a fresh action, bonus action and movement.
  A reaction it spent stays spent (`JoinCombatantTurn`).
  The start of turn effects do not run again for a mount that joins in the middle of a turn.
  A mount that gets its own total back while a turn runs leaves that turn, unless its own total puts it in the group on turn (`idleReleased`).
  A rider that is removed or dismissed releases its mount before the turn is settled (`releaseMountOf`), so the turn passes to the group after the rider's.
  The pair's tie is not a tie for the master to resolve (`unresolvedTies`).
  `SubmitInitiative` runs `syncMounts` too, as a defensive step: no call makes a pair in `setup` (`MountCombatant` refuses it), so it only orders a pair written outside the calls.
  `SetInitiativeOrder` keeps the mount right after its rider, and a pair's tie flag is one (`pairTies`).
  The undo of a mount or a dismount gives back the order, the initiative of the mount and the mount's `turn_state` and economy.
- **Who ends a part.**
  The master ends either part.
  The rider's player ends the rider's part and, for a `controlled` mount, the mount's too (`endingMember` reads `mayMove`).
  The turn passes when both parts have ended.
  A defeated or removed mount holds nothing.
- **A hidden mount.**
  A player never receives a hidden mount in `turn_group_ids`, `turn_part_ended`, `npc_only_groups` or the order.
  The order row of the rider does not change when the mount hides.
  The part of a hidden mount is the master's to end.
  The player sees `master_turn` while it waits (the rule of a hidden member above).
- **A save that holds the turn.** The turn of a creature a player does not see lasts, for that player, until the saving throws that hold it are answered (`playerTurn`, `saveMakers`). A save that holds nothing, as the one a player's damage asks of a creature they do not see, may still be open when the turn passes.
- **Who still acts.** `othersActing` counts members whose part has not ended and who are not defeated; a member that dies or is taken to 0 HP (an NPC) never holds the group, and the current member is the first living one (`turnFor`).
- **A defeated member leaves the turn.** It is not in `turn_group_ids`, for the master or a player (`sharedIDs`), but for the last one with a part open, which `firstActing` names. Its `turn_state` is not written, so undoing the damage gives its part back.
- **Start of the turn.** `startTurn` ends what ends at the start of effects, resets for each living member the movement, action, bonus action, Dash, reaction, Shield bonus and the death save due (`ResetCombatantTurn`), and points `current_combatant_id` at the first.
- **"Is it their turn"** is always `actsNow` (in the turn and the part not ended): `MoveCombatant`, `RollAttack`, `RollDamage`, `TakeAction`, `CastSpell`, the death saves, the reactions and `GetTurnOptions`.
  The master takes an ended part or a passed turn back ([Undo](undo.md#the-end-of-a-turn)).
  `CastSpell` off the turn is the release of a readied spell while its READIED window is open (`mayCastNow`, see [Readying](readying.md#readied-spells)).
- **What each receives (RN-20).** `Encounter.turn_group_ids` and `Combatant.turn_part_ended` only for a group that has a player character, never with a hidden member.
  An NPC-only group reaches the player as the ids they see, with no chosen `current_combatant_id` or total, plus `npc_only_groups` for the plural "os Goblins".
  A player's economy reaches them, the master and the other players of the same group.
- **Shared turns before they run (RN-20).** `Encounter.shared_turn_groups` is the player's alone: the runs of `groupRuns` that keep a party member (`inParty`) and two or more members the reader sees, without the defeated and the commanded creatures (`playerGroups`, which also makes `npc_only_groups`).
  The runs come from the whole order, so a hidden combatant in between never splits one.
  The web boxes them (`orderItems`) and reads them in who plays before and next (`turnsFrom`), but not for the next round while `next_round_ids` has a waiting order.
  The table screen has no field for it.
- **Events.** `turn_part_ended` (a part ended, the turn still standing) and `turn_ended` (the turn passed), plus the log line "Brisa encerrou a parte dela".
  The line of a part is the master's alone when the member is hidden or its group has no player character, also when the turn waits for the saving throws of effects: the player's log and `combat_log_changed` do not carry it.
  No stream event of its own: `encounter_changed` and `turn_changed` suffice.
- **On the web.** `core/combat/joint-turn.ts` (pure) groups the order; the master's card is `joint-card`, and `end-part` and `joint-others` are the player's.
  `CombatState.applyTurn` reads the combat again when `turn_changed` moves the current combatant inside the same round (a part ended in the group): the event does not say whose part ended. The screen that made the call already holds the answer, which is newer than the event.
  It also reads it when the turn that begins is shared as far as the page can tell (a tied combatant that is not defeated, or, for a player, a group of NPCs with no current combatant): the event does not say who is in it. A turn of one is patched in place.

## Who sees what (RN-10, RN-20)

The filter runs on the server (`combat_view.go`).
`TestRN20_PlayersNeverReceiveHiddenCombatantsOrNPCNumbers` reads the player's response as the app's JSON and searches it for the hidden combatant and the NPC's numbers.

The master's mark also counts in a roll (RN-34). `modeFacts.unseenSides` (`combat_unseen.go`) takes a hidden attacker as unseen by a player's character or creature, so the Dodge and the enemy beside a shooter follow.
`attackMode` works the roll out a second time with the mark left out: that is `mode_without_mark`, which `chooseMode` takes from the master with no reason. `attackMode` names the source `HIDDEN_BY_MASTER` (`advantage.ByMark`) when nothing else keeps the attacker unseen.

| What | The master sees | The player sees |
| --- | --- | --- |
| A hidden combatant (a new enemy is born hidden, a new ally shown) | All | None: not the id, name or position |
| A hidden one's turn | The combatant | "Vez do mestre": empty `current_combatant_id`, `master_turn` true; the turn of a creature a player does not see lasts, for that player, until the saving throws that hold it are answered (one that holds nothing, as the save a player's damage asks of a creature they do not see, may still be open when the turn passes) |
| Advantage because the master hid the attacker (`HIDDEN_BY_MASTER`, `mode_without_mark`) | Both: the reason, and the mode as if the creature were seen | Neither |
| An NPC's HP and temporary HP | The numbers | One word: Ileso, Ferido, Muito ferido (half or less) or Derrotado |
| Any combatant's AC | `Combatant.armor_class` and `AttackRoll.target_armor_class` | Never: only Acertou or Errou |
| An NPC's initiative | Total, d20 and bonus | Only the order |
| A player's initiative | Everything | The total of every player; the d20 and bonus only of their own |
| A player's HP | The numbers | Their own from the live session; the others' only as "Caído" at 0 HP |
| Speed, movement left, action, bonus action, reaction | All | Only of their own character |
| Which character an NPC is a copy of | Yes | No |
| That a combatant concentrates (`concentrating`) | Yes | Yes; a readied spell's only for their own combatant |
| The name of what it concentrates on (`concentration_spell`, `concentration_spell_name_pt`) | Yes | Their own combatant's; another's when the master chose seen, or, with nothing chosen, when it is on the party's side and its concentration holds no effect the master hid |
| Whether the players read that name now (`concentration_name_seen`) | Yes | No |

The hint of an ended concentration is told player by player (`concentration_readers.go`): the master, and each player who reads something the end changed.
An effect everybody reads, or a condition with an outward sign that goes, is told to who sees the creature (nobody for a hidden one; on a fog map, who sees an NPC's square).
An effect its owner alone reads, one that changes a number or a roll its owner reads, and an area a character stands in are told to that player.
What an effect does to a player's character when the master hides it or its owner alone reads it, a condition with an outward sign included, is told to that character's player, unless something the others read takes the same condition away.
A wait that opens or closes is told to who reads that wait, and the caster itself is told to who sees it: the wait for a saving throw of an effect or of a concentration made by an NPC is read by who sees the NPC, and every other wait by everyone.
When the last such wait closes and the turn that waited for it passes, everyone is told.

The same reading decides three other hints. An undo tells, besides those it tells anyway, the players whose own reading differs between the two states, once each. A creature differs when anything that who sees it reads of it changes, the labels of its effects apart (`crossing.Reading`: its copy of the combatant, the word of its hit points and of a player's character included), in either state; its own player also reads its own numbers and whether it hides. What a creature used of its turn is read by its player, by those in a joint turn with it and by the rider's player of a controlled mount (`turnReaders`). A damage that is the master's alone has the readers of the change by hand. A change by hand to the hit points or conditions of a hidden creature tells the players who read what it ends (a grapple it held, a creature that fell, a wait). So does a move that ends a grapple, opens or closes a wait, or closes an offer or a question. A difference is also the word of a creature's hit points, the master's hidden mark, a hider's state, a grapple that came or went (read by who sees the one held, and by the holder's player) and a creature that stands in an area or no longer does. The undo of an asked save asks every area; any other undo counts the area of a caster its player does not see when it does something to who is inside it: a condition, the sight, the ground or the speed.

## Idempotency and concurrency

Every write carries `idempotency_key`.
One transaction locks the open session's row, checks the key in `session_events`, changes the rows, writes the event and ends.
A repeated key changes nothing and stores nothing; the response is the combat as it is, and only the generic hints are published (`encounter_changed`, and `combat_log_changed` when the first event was not hidden), because the first call may have died before telling.
An attack's or damage's response is rebuilt from the stored event: a resend never rolls again; another change's key, or the same key with another request (the hash kept on the event), is `invalid_argument`.
Two simultaneous changes wait for each other, so a double tap on "Encerrar turno" never skips two turns: the second brings an `expected_combatant_id` that is no longer on turn and gets `aborted` (`TestEndTurnIsIdempotent`).

## Combat on screen

The session page (`pages/live-session`) reads the combat (`CombatClient.turn.get`, `core/combat`) at every `ready` and after each `encounter_changed` newer than its copy; `CombatState` compares revisions and sets an older copy aside.
`combatant_moved` carries only the square. For a creature of one square it applies in place; for one that takes more than a square or stands squeezed, or rides or carries such a creature (`moveNeedsRead`), and for a combatant the screen does not know, the page reads the combat, so the squares it squeezes come with it. So does the move of a creature its owner commands, or of that owner, on the pages told the order's facts (`command_block`, `command_range_ft`: the owner's, and the master's whether or not the creature has a distance or a block), after the square is patched, because the block and the movement left come with the combat (a defeated creature asks for no read). The master's own drop moves the token at once (`CombatState.applyMove`): the squeeze of the old square is let go until the server answers, and a refusal brings it back. `turn_changed` applies in place only when it is the very next revision of the copy on screen (the master's event carries the combat's `revision`; a player's says 0, with no number to compare, and applies), because a patched copy claims the revision of the event and must hold everything up to it. An event more than one revision ahead (something in between, such as the master setting a character to 0 hit points, is not in the copy), and a turn that moves to a combatant who is down (its death save due is the server's to decide at the start of the turn), a part that ends inside a joint turn (the event names only the new current combatant, not who ended), and a turn that ends or begins for the owner of a commanded creature still in the fight (the creature's `command_block`, `commanded`, action and movement come with the combat), make the page read the combat again. A turn begins for the owner when they are its current combatant or may be in its group: the server groups neighbours of the order with one initiative total, of any kind, so the page reads unless the totals it has, from the current combatant to the owner, differ (a total it is not told, such as an NPC's on a player's page, rules out nothing). The turn event, the wait of an offer, the offer's form and the map's crop take a commanded creature with its owner (`turnHolder`, `core/combat/turn-stand.ts`). An event no newer than the copy changes nothing.
A read that began before one of those events, or before an answer to a call was applied, is dropped when it answers, and the page reads again up to 3 times (`CombatState.changedSince`).
A read that fails is retried once 1.5 s later; after that the next stream event or reconnection reads it.
The "Alvo" of an NPC's attack (`NpcCard`, `defaultTarget`) starts on a hostile creature (hostile: the party against the enemies by `side`).
Among those the attack can target, one in reach comes first, then one that stands (not down, dying, stable, dead or defeated).
Who has fallen is read from the combat (`Combatant.state` and `defeated`), for every creature: the target list has no state for a player's character.
Then comes one `beside` (a combat without a map), then the nearest, then the list's order.
An ally is proposed only when no hostile creature exists.
The proposal follows the NPC when it moves (`AttackAim`).
Once an attack is rolled at it, it stays for the rest of the turn, through later option reads and a change of attack.
It gives way when it falls, can no longer be targeted or leaves the list.
It also gives way when the attack shown does not reach it and reaches another that stands.
An undo that takes the server's count of the turn's attacks back to 0 ends the hold.
A target the master picks by hand stays while it is listed (`pickedByHand`).
A new turn starts clean.
The pass-turn question ("Passar a vez de Toren, que ainda não agiu?", `unactedPlayerOnTurn`) is for a conscious player character who has spent nothing; a character at 0 hit points (down, stable or dying) is never asked: their death save is the whole turn.
The server has already filtered what each sees: the screen only draws what arrives.
`CombatView` (`pages/live-session/combat`) picks the screen: for the master the initiative, the combat and the summary; for a player "Role a iniciativa", the turn with the map and the Move page, and the summary.
Errors become Portuguese through the code and `EncounterBlocked` detail (`combat-errors.ts`); `blockedMessage` is a table of sentences by reason, and the log's `logLine` a table of one builder per kind in `combat-log.ts`.
Dragging a token saves one move at a time per combatant (`MoveSaves`); if the server refuses, the token goes back and the screen says why.
The combat code loads only with the session page.
The grid has its own page (`/campaigns/:id/maps/:mapId/grid`, `MapService.SetMapGrid`) and printing the map another (`/campaigns/:id/maps/:mapId/print`, MR-033, web only; see [Design](../../design/maps.md#printing-pagesmapsmap-print)).

`CombatClient` (`core/combat/combat-client.ts`) holds seven parts.
Five are built on one `CombatClientBase` (the generated client and the keyed sender): `turn` (setting up, turns, actions, undo, log, highlights), `moves` (movement, sides, cover, opportunities, roster), `attacks` (attacks, damage, roll modes, reactions, concentration), `casts` (spells, hidden reveals) and `combatants` (death saves, conditions, effects, hit points).
`features` and `ready` make their own clients of `FeatureService` and `ReadyService`.
Screens call `api.attacks.rollAttack(...)`, never a forwarder on the client.

**How `CombatView` is put together.** The component (`combat-view.ts`) holds the effects and the calls of the turn, on top of a chain of five abstract classes that hold the inputs, the derived values, the master's acting reads, the parts and the items (`combat-view-state.ts`, `-derived.ts`, `-acting.ts`, `-parts.ts`, `-items.ts`); the logic is in parts it builds in field initializers, each a plain class that reads the screen through a few getters, so each is tested with the same fake `CombatClient`:

- `CombatCalls` (`core/combat`): the one call at a time with its `busy` and `error`, the answer applied and the combat read again after a stale refusal; every other part shares it.
- `MoveFlow`: the "Mover" page, the jump, the master's drag and the reach.
- `CombatSheets`: opens every sheet and dialog and knows which are open.
- `CombatNotices`, `CombatDeaths`, `CombatRage`, `CombatInitiative` and `CombatOffers`: the notices of a form or a concentration that ended, the death saves, the rage question, the initiative and the master's opportunity offers.
- `CombatReads`: what the screen reads from the services around the combat (death-save rule, spell details, roster, beast, familiar).
- `MasterAutoPass` (`core/combat`): the master's reaction clock, which counts and sends nothing (see [Reactions](reactions.md)).
- What a sheet is handed is built by pure functions next to it (`attack-sheet/attack-sheet-data.ts`, `cast-sheet/cast-sheet-data.ts`) and what the screen derives by `core/combat/combat-derived.ts`.

The template is cut into OnPush child components in the same folder:

- `combat-master-page`: the master's page (setup, the running combat's columns, two from 1024 px and three from 1280 px, the phone's tabs through `combat-master-tabbed`, the summary).
- `combat-master-tabbed`: the master's phone layout, with its tabs, bar and next-turn button.
- `combat-master-turn`: the master's "Turno": the answers that wait, the card of whoever is on turn, the readied actions, the zones, the order between 1024 and 1279 px and the deaths.
- `combat-master-map`: the master's map and its list of unplaced combatants.
- `combat-master-npc`: the NPC's card, its offers and its legendary note.
- `combat-more`: "Mais do combate", one fold per panel: the log, the effects and the panels the page projects.
- `combat-order-block`: the order list with the master's per-combatant actions.
- `combat-actions`: a creature's blocks, the death saves, the action tabs and, off turn, the reaction.
- `combat-player-turn`: the rage question, the hit rider card and the player's turn card with its tabs.
- `combat-player-board`: the player's board under the turn card (order, actions rail, map, log, side column, bar).

The parent template keeps the live regions (the alert, the notices, the held count and the player's notice regions) and chooses the page.
The player's page is the parent's notices, `combat-player-turn` and `combat-player-board`.
Each child reads the view through one input, `reads`, the view's `childReads`.
`childReads` (`combat-view-items.ts`) holds the view's own signals and flow holders, the same instances, so nothing is copied, and the actions the children call.
An action is an entry that calls the view's method, as `nextTurn: (discard?: boolean) => this.nextTurn(discard)`; a variant of a call with other arguments is its own entry (`openOpportunity`, `openExtraAttack`).
No child declares an output.
A call on a flow holder stays a call on the holder, as `r.deaths.roll($event)` for a template that names `reads` as `r`.
`CombatViewReads` (`combat-view-reads.ts`) is the type of `childReads`, so a new entry is one line in `combat-view-items.ts`.
Each child exports its own reads type, a `Pick` of the names its template uses.
A child that places other children types its input as its own `Pick` intersected with theirs.
Every child takes `encounter`; `layout` goes to the master page, the tabbed page, the master turn, `combat-more` and the order block, `mapTabs` to the master page, the tabbed page and `combat-more`, and `heading` to `combat-more`.

A new branch of the screen goes in the child that shows it.
A template over 20 on the cyclomatic rule is cut into another child.

The cast sheet and the attack sheet follow the same pattern one level down: `cast-sheet-view.ts`, `cast-result-view.ts` and `attack-sheet-view.ts` are pure; the state several parts share lives in plain classes (`CastDamage`, `CastQuestions`, `ModeRequests`, `AttackState`).
Sheets live in one frame (`sheet-frame`, scrolling inside with a fixed footer) and open through `openSheet` (a sheet on the phone, a dialog from the tablet up).
While a sheet's own request is in the air it cannot be dismissed, so its answer is always shown and a second sheet never starts a second spend.
Each action carries its own `idempotency_key`, made once and resent on the retry; the key follows the request, not the sheet (`ActionKey`): the same values again are a retry and keep it, while another die, slot or target is a new request with a new key.

The attack row of a weapon that fires ammunition (`core/combat/ammunition-line.ts`) shows a count tag only when `ammunition_left` is present.
The tag warns at 3 or fewer; at 0 it is dashed and the "Atacar" button is off with "Sem flechas: o tiro não sai." as its described reason.
The word comes from `Attack.ammunition_key` (arrow, bolt, bullet, needle) and falls back to "munição".
The improvised melee line (`improvised`, key `<weapon>:melee`) is a row of its own with a note that it spends no piece and never carries the tag.
Its note takes the kind from the ranged line of the same weapon in the same options (key without `:melee`), and falls back to "munição".
The sheet's attack table lists that line as a plain weapon row.

A feature action with a use (`ActionOption.via_use_feature`) is taken through `ActionSheets.takeFeature` and `FeatureService.UseFeature` (`CombatClient.features`).
Its row (`action-groups`) shows the limit in its scope with what is left, whom it takes and what it spends (`core/combat/feature-use.ts`).
The "Usar" sheet (`use-feature-sheet`) asks who (`feature_targets`, radio cards or check boxes) and which (buttons), and sends `target_ids` and `choice` with one idempotency key kept across retries.
A use that asks nothing goes straight through for the player; for the master it always opens the sheet, which names the character the use is made for.
The server's refusals (`FEATURE_TARGET` with the refused creatures, `FEATURE_CHOICE`, the economy's, `NO_USES`) are written in a red band and keep the selection.
`FEATURE_USED` log lines read per audience in `combat-log-actions.ts`.
`SpellCatalog` reads `GetSpellDetails` only when the screen needs it and forgets it on `content_changed` and on every `ready`.

## The master acting for a player's character

The master may make any act of a player's character on its turn (attack, cast, feature, death save, Wild Shape, summon, familiar, Bardic Inspiration, move, end of turn); the server takes the master where it takes the character's player (`mayAct`), on that combatant's turn only.

- **Marked in the log.** A log line the master's hand made for a player's character (the kinds in `loglines.ActedForPlayer`) carries `CombatLogEntry.by_master`, derived from the event's user against the character's player; every viewer of the line gets the flag, so the player reads "(pelo mestre)" when back. The master's own tools (hit point corrections, conditions, confirming a death) are not marked.
- **No lock.** The player and the master may both act during the turn; the economy is the character's, so the second act reads what the first left.
- **Targets follow the character's eyes.** For an attack or a cast the master makes for a player's character, the target is found as the character's player would find it (`combatTx.actorSight`): a creature the master hid, or an NPC in the dark of a fog map, is `not_found`. `GetTurnOptions` for that character, read by the master, keeps such creatures listed with `TargetInReach.not_seen` and `untargetable` so the screen can dim them. The master's reads of an NPC's turn are untouched.
- **Reaction questions.** A reaction window of a player's character stays answerable by the player and by the master. The master reads `ReactionWindow.unanswered` once the player's first 10 s (`heldPlayerFirst`) pass without an answer, counted from the window's `created_at`: when it was opened, or the last time [its wait started again](reactions.md#the-start-of-a-wait). There is no check of the turn, so a window queued behind another also reads `unanswered` 10 s after that moment. A hidden creature's window reads it from the start. The mark does not stop [the automatic pass](reactions.md#the-automatic-pass). The first answer wins; a later one is refused with `REACTION_ALREADY_ANSWERED` ("Já respondido").
- **Initiative and group checks.** `SubmitInitiative` and `RollForPlayer` take the master for any character, in the app or with a typed d20 (physical dice); `BeginCombat` still refuses with `INITIATIVE_MISSING`, naming who is missing, until every combatant has one.
