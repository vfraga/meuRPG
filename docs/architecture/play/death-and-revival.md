# Death and revival

A player character at 0 HP is "Caído" and rolls death saves; the master confirms a death; a dead character can come back by the master's `ReviveCharacter` or by the Revivify spell (RN-03).
The code is `combat_death.go`, `revive.go`, `revivify.go` and `revivify_requests.go`.

## The fallen

A player character at 0 HP is "Caído" (the word comes from `character_vitals`).
Their turn starts with a death save to roll (`death_save_due`, for them and the master), and the turn waits for them.
Whoever drops to 0 HP during their own turn (an opportunity attack, the master's correction) does not owe the save that turn: the first is at the start of the next turn (SRD 5.1; `changeVitals` marks `death_save_rolled`).

```mermaid
stateDiagram-v2
    [*] --> Down: reached 0 HP
    Down --> Down: death save (success or failure), damage at 0 HP (one failure; two on a critical)
    Down --> Stable: 3 successes
    Stable --> Down: damage (both counts were already clear: one failure counts)
    Down --> Dying: 3 failures, or a damage that kills outright
    Standing --> Dying: a damage that kills outright
    Stable --> Dying: a damage that kills outright
    Dying --> Dead: the master confirms (ConfirmDeath)
    Down --> Standing: natural 20, or any heal (1 HP or more): the counts reset
    Stable --> Standing: any heal
    Dying --> Standing: any heal
    Dead --> [*]
```

- **The save.** `RollDeathSave` (the owner, or the master) uses `combat.DeathSave`: 10 or more is a success, less a failure, a natural 1 is two failures, a natural 20 returns with 1 HP through `character_vitals`.
  The d20 is the app's or typed, on each roll (RN-18).
- **Damage at 0 HP** (`ApplyPendingDamage`): the HP stay at 0. The temporary HP take the damage first, and the death save failure counts what got through them: one, two on a critical hit (`combat.DamageWhileDown`); when nothing does, the counts and a stable character stay as they were.
  The `damage_applied` event keeps the temporary HP before and after, which the undo puts back.
- **Instant death** (SRD 5.1, `combat.KillsOutright`): the damage left after reaching 0 HP, or what got through the temporary HP at 0, equals or passes the maximum the vitals give (Aid and exhaustion included).
  `applyDamageFlow.countFailures` decides it for a damage applied in a combat, on a drop from above 0, at 0 and through the carry-over of a beast form (a trap's damage that waits outside the combat leaves the character at 0 with no failure, even when it is applied while one runs): 0 HP, no success, three failures, `failures_added` what was missing; the combatant is not defeated and `ConfirmDeath` stays the master's.
  The master reads the threshold before applying (`PendingDamage.instant_death`, and `TrapDamage.instant_death` for a trap's damage in a combat): temporary HP, HP (a beast form's added) and maximum; no other reader gets it.
- **Unconscious at 0 HP.** The combatant keeps no `condition:unconscious` for it: `advantage.Down` adds that condition to what the rules read about a player's character whose vitals are at 0, stable or dying, in a fight and outside one.
  Attacks: `downCharacters` lists them and `modeFacts.scene` marks the target, so weapon and spell attacks (the write path `readModeInputs` and the read path of `GetTurnOptions`, `TargetInReach.roll_mode` and `critical_on_hit`) have advantage, and a hit from within 5 ft is critical (`DamageWhileDown`: two failures). A trap's attack has advantage too.
  Saving throws: `saveCreature` builds the creature of a combatant's save (a spell, a trap, a rider, a zone or another lasting effect, the mount, a check's save in a fight), `outsideModeOf` and `outsideTrapCreature` do the same outside a fight, for a trap, a scene's save and a group check's. Strength and Dexterity saves fail with no die (`combat.AutoFailsSave`), and the damage lands as on any failed save.
- **A `death_save_failed` hook.** On each failed roll (a failure or a natural 1, which fires it once, though it counts two failures) `RollDeathSave` runs the first `on_event` hook of the character for `death_save_failed` that it can pay (`deathSaveHook`), **before** the failure is added to the count.
  A hook that heals above 0 (its `heal` or `heal_percent_max`) stands the character up through `character_vitals` like a natural 20: the counts start over and the failure is not added, so the hook that comes with the third failure keeps the character alive; the uses it spends are written in the same vitals change.
  A hook the character cannot pay (the resource has no uses left) does nothing and the failure counts.
  The event keeps `hook` (the feature's key, the hit points healed, the uses spent), with the hit points before; the undo puts all of it back.
  A character already dead (three failures, or confirmed dead) is never raised by a hook: the `death_save_failed` hook runs only on a save that is rolled, and the `drop_to_zero` hook only on a drop from above 0 (see [Attacks and damage](attacks-and-damage.md)); a healing action aimed at a dead ally is refused with `TARGET_DEAD`.
  The owner and the master read it (`DeathSave.hook`, `CombatLogDeathSave.hook`); the others see only the counts and the table's visibility rule.
- **Healing the dead.** In a combat, a spell that heals or stabilises (`needsTheLiving`, Spare the Dying included), the heal of Lay on Hands (its cure is not refused), Preserve Life, a potion and a table feature that heals refuse a dead target through `refuseTheDead`, before anything is spent.
  A heal that lands on a character who is dead by then (a healing roll that was waiting, the heal of a drain spell) heals nothing and leaves the counts, and the roll and the damage settle as usual (`healCombatant`).
- **Stable.** A character that becomes stable has both counts back at zero (`tally` clears the failures and keeps the three successes as the stable marker); damage to a stable character (`combat.DamageAtZero`) starts the counts over, so it counts one failure (two on a critical hit, three when it kills outright).
- **Healing.** Any heal above 0 resets both counts: a spell, Second Wind, the natural 20, the master's HP correction (`AdjustCharacterVitals`) and an undo, all through `changeVitals`.
- **What the counts mean.** A combatant's counts mean something only while its character is at 0 HP. A fall from above 0 to 0 starts them at 0 and 0, and the undo of the fall puts back what the combatant had.
  A level gained, a sheet edit or a revival gives hit points without touching the combatant, so `isDead`, `ConfirmDeath`, the creatures a feature picks and the receivers of a consumable believe its three failures only at 0 HP (`combat.DeadByFailures`).
  Exhaustion level 6 is the one exception: it is death whatever the hit points, so a fall at that level leaves three failures.
  The vitals query decides what a fall leaves (`UpsertVitals`) and the combatant copies it (`followKeptCounts`), so the combatant and the character always hold the same counts at 0 HP.
- **`EndTurn`.** Anyone who tries it with the save still to roll gets `DEATH_SAVE_DUE`, the master included: he rolls the save for the character first (`RollDeathSave` accepts the master, in the app or with a typed d20), and the turn ends after it.
- **Dying.** With three failures the character is dying: the master sees "Morrendo" and confirms with `ConfirmDeath`, which calls `MarkCharacterDead` (the character becomes `dead` and the player may create another), marks the combatant out of the order and passes the turn if it was theirs.
  For the players the word stays "Caído", with the counts (public, unless the table hides them from everyone but the owner and the master: see [Table rules in combat](table-rules.md#hidden-death-saves)).
  The app never says someone died before the master confirms.
  `ConfirmDeath` cannot be undone: the character is already dead in `characters`.
- **Marked dead from its page.** The combat it is in settles: its combatant keeps its place for the master to confirm the death, owes no save and holds nothing.
  Its concentration ends as at 0 HP, with the log's line of the concentration that ended, and the effects on it and those its concentration held end as `ConfirmDeath` ends them, each casting with its line.
  Its open concentration, effect and mount saving throws close (`reaction.Facts.Dead`), and a question held on one ends.
  A living character's saving throws stay.
  A save of the sheet, a level-up or completed choices that raise the maximum hit points, a character at 0 included, settle the combat too.
- **Kept counts.** The counts stay on the combatant's row, and the ended combat keeps them for the summary ("Caída: 1 sucesso, 1 falha").
  A player's character keeps them with its vitals too (`character_vitals.death_successes`, `death_failures`) while it is at 0 HP, so they last from one fight to the next.
  `writeDeathSaves` writes both when a save, a blow or a stabilising changes them at 0 HP, and `followKeptCounts` copies the kept ones to the combatant when the HP reach or leave 0.
  Every vitals query that changes the current HP zeroes the kept counts, unless the HP were 0 and stay 0, or fall to 0 at exhaustion level 6 (three failures).
  Between fights the kept counts hold the death: at three failures a healing spell, Aid, any item given to the character, Spare the Dying and a hit die answer `TARGET_DEAD` with nothing spent (`isDead`, `castOnTheDying`), and a rest gives the character nothing.
  Spare the Dying on a character at 0 with fewer failures keeps it stable (three successes, no failure). Cast from outside a fight on a character that stands in an open or prepared one, it writes the combatant's counts too (`keepStable`).
  The master's correction of the hit points is never refused: it is how the master overrules a death.
  A combatant that joins takes the kept counts (`playerJoined`): one with three successes joins stable, one with three failures joins dying and the master may confirm the death; the turn's save is not rolled.
  A creature never falls: at 0 HP it is defeated and has no death saves (see [Creatures](creatures.md)).
- **Exhaustion** level 6 goes through the same confirmation (see [Lasting effects](lasting-effects.md)).

## Bringing the dead back

Two ways, one function.
The master's `ReviveCharacter` (character service) and the Revivify spell both end in `characters.revivedRow`:

1.
   RN-03 first: the player's other living character refuses it with `LIVING_CHARACTER_EXISTS` and names it; nothing changes.
2.
   Then `status = 'active'` with the lock as it was.
3.
   Then 1 HP through `AdjustVitals`; slots, class uses and hit dice stay.

For a combat that is not ended, `characters.ReviewHost.ReviveInCombat` (`play`) takes the combatant out of `defeated` in the same transaction (`ReviveCombatant`: no death save counted, `turn_state = idle`, so it acts on its next turn in its place in the order) and writes `character_revived` to the combat's log; outside a combat the characters module appends the event to the session.
Neither path is undone by `UndoLastAction`.
The combatant keeps `death_round` and `death_order_index`, set by the same `UPDATE` that sets `defeated` (`SetCombatantHitPoints`, `SetCombatantDeathSaves`), so every path to a death is covered; `Encounter.deaths` lists them for the master (with `fits_revivify` and the switch) and, with the round only, for the owner.

### Revivify in a combat

`CastSpell` with `spell:revivify` branches to `castRevivify` (`revivify.go`): `SpellTarget.dead_target_id`, `material_confirmed` (the diamonds are a reminder the caster ticks; the app keeps no inventory), a slot of the 3rd level or more, and the action.
Everything `PreviewRevivify` offered is checked again in the cast's transaction:

- the target is a dead player character (confirmed by the master) or an NPC;
- it is hidden from nobody the caster's player cannot see;
- it is within touch (5 ft; without a grid the master judges, RN-25);
- its minute has not run out (`windowOf`: `window_rounds` of the `revive` kind in `effects/spells.json`, 10; in the tenth round only up to the place in the order where it died);
- the master did not mark it.

A player gets one `failed_precondition` for all of these, for a target that is not dead and for one that does not exist, so nothing tells a far creature from a hidden or marked one (RN-10); the master is refused for the window and his own switch only, and warned for a creature past the touch on a map (`SPELL_RANGE`).
`PreviewRevivify` lists for a player only the targets, and for the master also `unavailable` with `TOO_FAR`, `TOO_LONG_AGO`, `NOT_SEEN`, `HIDDEN` or `MASTER_BLOCKED`.
The cast event is a `spell_cast` with `fx_kind = revive`, `material` and the hit's `revived_character_id` and `death_round`; the log shows the diamonds to the master and the caster, and the round only to the master.

### Revivify out of combat

The app does not record when a creature died outside a combat (the game clock only runs down effects), so `RequestRevivify` (the same checks minus the range and the window) writes a `revivify_requests` row in `pending` and spends nothing; the master and the caster's player get `revivify_changed`.
`ConfirmRevivifyTime` (master only; any other caller gets `not_found` for every `pending_id`) answers in one transaction: `within_minute` spends the slot (`spendSlot`), ends what a cast ends on the caster (see [Lasting effects](lasting-effects.md#the-spells-that-change-a-roll-or-a-number)), calls `ReviveDead`, appends `character_revived` to the session and marks the request `confirmed`; otherwise it marks it `denied` and spends nothing.
RN-03 failing rolls the whole answer back and the request keeps waiting.
The master's switch `SetRevivifyBlocked` writes `combatants.revivify_blocked` and `characters.revivify_blocked`; a blocked character is `not_found` to a player's request.
`ListRevivifyRequests` lists them.
