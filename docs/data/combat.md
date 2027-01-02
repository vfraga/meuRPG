# Combat tables

The `play` module owns the combat of a session: the encounter, who fights, the damage waiting to be applied, reactions and the rules that need an answer from someone.
Every table here cascades from the encounter, so ending a combat's row (or deleting its session) leaves none.
The session, the history and the effects outside combat are in [play.md](play.md).

```mermaid
erDiagram
    encounters {
        uuid id PK
        uuid game_session_id FK
        uuid map_id FK
        uuid map_point_id FK
    }
    combatants {
        uuid id PK
        uuid encounter_id FK
        uuid character_id FK
        uuid user_id FK
        uuid creature_id FK
        uuid mounted_on_id FK
    }
    pending_damages {
        uuid id PK
        uuid encounter_id FK
        uuid attacker_id FK
        uuid target_id FK
    }
    roll_holds {
        uuid id PK
        uuid encounter_id FK
        uuid combatant_id FK
    }
    reaction_holds {
        uuid id PK
        uuid encounter_id FK
        uuid actor_id FK
    }
    reaction_windows {
        uuid id PK
        uuid encounter_id FK
        uuid reactor_id FK
        uuid pending_damage_id FK
        uuid hold_id FK
    }
    opportunity_offers {
        uuid id PK
        uuid encounter_id FK
        uuid mover_id FK
        uuid reactor_id FK
        uuid attack_pending_id FK
    }
    hidden_reveals {
        uuid id PK
        uuid encounter_id FK
        uuid caster_id FK
    }
    roll_mode_requests {
        uuid id PK
        uuid encounter_id FK
        uuid combatant_id FK
        uuid target_id FK
    }
    combat_reasons {
        uuid id PK
        uuid encounter_id FK
    }
    combatant_states {
        uuid id PK
        uuid encounter_id FK
        uuid combatant_id FK
        uuid source_id FK
        uuid ends_combatant_id FK
    }
    hit_riders {
        uuid id PK
        uuid encounter_id FK
        uuid attacker_id FK
        uuid target_id FK
    }
    combat_contests {
        uuid id PK
        uuid encounter_id FK
        uuid initiator_id FK
        uuid defender_id FK
    }
    combat_holds {
        uuid grappled_id PK,FK
        uuid encounter_id FK
        uuid grappler_id FK
        int4 taken_ft
        text action_key
        boolean restrained
    }
    combat_hide_attempts {
        uuid id PK
        uuid encounter_id FK
        uuid hider_id FK
    }
    combat_hiding {
        uuid hider_id PK,FK
        uuid observer_id PK,FK
        uuid encounter_id FK
    }
    combat_helps {
        uuid id PK
        uuid game_session_id FK
        uuid encounter_id FK
        uuid helper_character_id FK
        uuid ally_character_id FK
        uuid target_id FK
        uuid helper_combatant_id FK
        uuid ally_combatant_id FK
    }
    combat_surprised {
        uuid combatant_id PK,FK
        uuid encounter_id FK
    }
    character_creatures {
        uuid id PK
    }
    characters {
        uuid id PK
    }
    game_sessions {
        uuid id PK
    }
    map_points {
        uuid id PK
    }
    maps {
        uuid id PK
    }
    users {
        uuid id PK
    }
    combatants ||--o{ combat_contests : "defender_id"
    encounters ||--o{ combat_contests : "encounter_id"
    combatants ||--o{ combat_contests : "initiator_id"
    characters ||--o{ combat_helps : "ally_character_id"
    combatants |o--o{ combat_helps : "ally_combatant_id"
    encounters |o--o{ combat_helps : "encounter_id"
    game_sessions ||--o{ combat_helps : "game_session_id"
    characters ||--o{ combat_helps : "helper_character_id"
    combatants |o--o{ combat_helps : "helper_combatant_id"
    combatants |o--o{ combat_helps : "target_id"
    encounters ||--o{ combat_hide_attempts : "encounter_id"
    combatants ||--o{ combat_hide_attempts : "hider_id"
    encounters ||--o{ combat_hiding : "encounter_id"
    combatants ||--o{ combat_hiding : "hider_id"
    combatants ||--o{ combat_hiding : "observer_id"
    encounters ||--o{ combat_holds : "encounter_id"
    combatants ||--o| combat_holds : "grappled_id"
    combatants ||--o{ combat_holds : "grappler_id"
    encounters ||--o{ combat_reasons : "encounter_id"
    combatants ||--o| combat_surprised : "combatant_id"
    encounters ||--o{ combat_surprised : "encounter_id"
    combatants ||--o{ combatant_states : "combatant_id"
    encounters ||--o{ combatant_states : "encounter_id"
    combatants |o--o{ combatant_states : "ends_combatant_id"
    combatants |o--o{ combatant_states : "source_id"
    characters ||--o{ combatants : "character_id"
    character_creatures |o--o{ combatants : "creature_id"
    encounters ||--o{ combatants : "encounter_id"
    users |o--o{ combatants : "user_id"
    game_sessions ||--o{ encounters : "game_session_id"
    maps |o--o{ encounters : "map_id"
    map_points |o--o{ encounters : "map_point_id"
    combatants ||--o{ hidden_reveals : "caster_id"
    encounters ||--o{ hidden_reveals : "encounter_id"
    combatants ||--o{ hit_riders : "attacker_id"
    encounters ||--o{ hit_riders : "encounter_id"
    combatants ||--o{ hit_riders : "target_id"
    pending_damages |o--o{ opportunity_offers : "attack_pending_id"
    encounters ||--o{ opportunity_offers : "encounter_id"
    combatants ||--o{ opportunity_offers : "mover_id"
    combatants ||--o{ opportunity_offers : "reactor_id"
    combatants |o--o{ pending_damages : "attacker_id"
    encounters ||--o{ pending_damages : "encounter_id"
    combatants ||--o{ pending_damages : "target_id"
    combatants ||--o{ reaction_holds : "actor_id"
    encounters ||--o{ reaction_holds : "encounter_id"
    encounters ||--o{ reaction_windows : "encounter_id"
    reaction_holds |o--o{ reaction_windows : "hold_id"
    pending_damages |o--o{ reaction_windows : "pending_damage_id"
    combatants |o--o{ reaction_windows : "reactor_id"
    combatants ||--o{ roll_holds : "combatant_id"
    encounters ||--o{ roll_holds : "encounter_id"
    combatants ||--o{ roll_mode_requests : "combatant_id"
    encounters ||--o{ roll_mode_requests : "encounter_id"
    combatants ||--o{ roll_mode_requests : "target_id"
```

## `encounters`

A session's combats.
`status` is `setup` (choosing who fights, rolling initiative), `active` (turns run) or `ended`.
A session has at most one that has not ended (`encounters_one_open_per_session`); ended ones stay as a record.
The latest combat (`GetLatestEncounter`) is the open one, then the ended ones by `created_at`.
`round` is 0 in `setup` and counts from 1.
`current_combatant_id` is whose turn it is and **has no foreign key**: combatants point to the combat, and the service passes the turn before deleting the current combatant.
`map_id` and `map_point_id` (`SET NULL`) say where and from where the combat started.
`grid_columns` and `grid_rows` are **copied** from the map's grid at birth, so changing the grid later moves nobody.
`revision` goes up on each change.
`mode` (MR-025, RN-25) is `grid` (the combat on the map, default) or `theatre` (gridless, "theatre of the mind"); the master chooses at the start and nothing changes it later.
In `theatre`, `map_id` and `map_point_id` are `NULL`, `grid_columns` and `grid_rows` are 0 (`encounters_grid_valid` requires exactly this) and no combatant has a square; `grid` keeps 4 to 200 columns and 1 to 400 rows.
Spent movement stays in `combatants.movement_used_dft` in both modes (see [Architecture](../architecture/play/theatre.md)).

## `combatants`

Who fights.
`kind` is `player`, `npc` or `creature` (a character's creature, MR-037).
Copies of the same NPC share `character_id`, each with its own `label` (1 to 40 characters, "Goblin 2") and its own initiative (RN-19).
For a `creature`, `character_id` and `user_id` are the **owner's**, and `creature_id`, `monster_key`, `summon_attack` and `summon_group_id` exist only in that kind (`combatants_creature_valid`); `dismissed` hides a creature whose concentration ended without deleting it, for the master's undo; creatures with the same `summon_group_id` roll one initiative.
`user_id` is the player of a player combatant (`SET NULL` if the account is deleted, RN-16).

| Group | Columns |
| --- | --- |
| Secrecy | `hidden` is the master's switch: the server never sends a hidden combatant to a player (RN-10, RN-20); every new NPC is born hidden. |
| Initiative | `initiative` (total) and `initiative_face` (the d20), both `NULL` until rolled; `initiative_counted_as` (`INT4`, `NULL` when the d20 counted as it came up) is the number a table's `roll_minimum` made the d20 count as, and `initiative_counted_by` (`TEXT NOT NULL DEFAULT ''`) the content key of the feature that did it; `initiative_bonus`, copied from the sheet; `order_index`, the place in turn order; `tie_ordered`, the master settled a tie (RN-19); `initiative_next` (`INT4 NULL`), the corrected total that waits for the round to change; `initiative_corrected` (`BOOL NULL`), `NULL` until a corrected total has been in force (a first correction that still waits, or was taken back before it came into force, leaves it `NULL`, and the d20 is still read), `true` while no turn of the combatant has begun under the corrected total, `false` once one has. The event of a correction is `initiative_corrected`. |
| Position | `grid_col`, `grid_row` (both or neither); `speed_ft`, copied on entry; `movement_used_ft` (feet, rounded down) and `movement_used_dft` (tenths of a foot: the real value, RN-21); `last_move_dft` (the turn's last on-foot move, the run-up of a jump). |
| Copied from the sheet on entry (MR-034) | `size`, `speed_fly_ft`, the jump limits `jump_long_dft` and `jump_high_dft` (from `rules/combat.JumpLimits`; `jump_long_bonus_dft` is the Thief's extra running long jump; `jump_doubled` holds from Step of the Wind to the next turn), `xp_value` (the XP an NPC gives; only the master receives it, RN-20), `mage_armor_ac`, `hp_max_bonus`; `hovers` (the stat block's: a bestiary NPC, a summon, a beast form). `airborne` is computed from the speeds on entry, on a change of form and when a fly speed is gained, and is false once there is no fly speed; a move that takes off or comes down writes it, whoever gets off a mount takes it from the mount (Misty Step off one leaves it false), and undo puts it back. |
| Squeezing | `space_off` (nullable `BIGINT`): what the space does not hold, with the square and side it was worked out for (`play/space.Pack`); NULL holds the whole space. Worked out at the opening and the end of each change of the combat, so a wall painted or a door shut meanwhile is read at the next change. |
| Belongs to the master and the combat | `side` (`party` or `enemy`; a player character enters `party`, an NPC `enemy`), `cover_mark` (`none`, `half`, `three_quarters`, `total`, cleared when the combatant moves). |
| The current turn (return to default at the start of the combatant's turn, `ResetCombatantTurn`) | `turn_state` (`idle`, `acting`, `ended`, or `commanded` for a creature its owner's bonus action commands, in the turn with its owner), `commanded` (`BOOL`, whether that order was given in this turn), `dashed`, `disengaged`, `action_used`, `bonus_action_used`, `object_interaction_used` (the turn's free object interaction, spent by the first weapon drawn or stowed; see [Combat](../architecture/play/combat.md)), `reaction_used`, `reaction_kind` and `reaction_round` (which reaction was spent and in which round; see [Reactions](../architecture/play/reactions.md)), `extra_action_used`, `action_surged`, `spell_cast`, `bonus_spell_cast`, `attacks_made`, `action_attack_key`, `bonus_attacks_left`, `ac_bonus` (the Shield's +5, cleared at the start of the character's next turn), `death_save_rolled`. |
| Feature marks | `attacked_hostile`, `took_damage`, `rage_end_pending` (the Rage), `melee_hit_turn` (`"<round>:<combatant on turn>"`, the turn of the last melee weapon hit). |
| Feature state | `feature_state` (`JSONB NOT NULL DEFAULT '{}'`, `combatants_feature_state_valid`: a JSON object whose jsonb text is at most 16384 bytes: the server writes it compact and refuses one over 8192 bytes, and the database allows for the spaces jsonb adds): the marks of the features that last a turn, a round or a combat, one entry per feature key, `{"<feature key>": {"s": "turn"\|"round"\|"combat", "at": "<mark>", "n": <uses, at least 1>, "c": "<choice>"}}` (`c` only when there is a choice). The scope `s` says how long the mark holds: `at` is the turn (`"<round>:<combatant on turn>"`), the round number as text, or `""` for a combat. An entry is live only while its mark matches the moment it is read; nothing resets it, a stale one reads as empty and is dropped on the next write. At most 64 keys, each at most 80 characters. Keys in use: `sneak_attack`, `colossus_slayer` and the feature key of each table `extra_damage` that is once per turn, all of scope `turn`, and `use:<action key>` for the uses of a feature that declares a `use` (the scope of the use). There is no scope for a rest. See [Feature state](../architecture/play/feature-state.md). |
| Command | `acts_on_owner_bonus` (`BOOL`), `command_range_ft` (`INT4 NULL`; `NULL` or 0 is no distance) and `stays_pt` (`TEXT`, until when the summon lasts, `''` for no time): kept from the moment a creature joins. Such a creature copies its owner's `initiative`, `initiative_face`, `initiative_bonus` and `tie_ordered`. |
| Mount | `mounted_on_id` (`UUID NULL`) is on the rider: the combatant it sits on, `NULL` when it rides nothing. A foreign key to `combatants` sets it back to `NULL` when the mount's row goes, `combatants_mounted_on_not_self` refuses a row that rides itself, and the partial unique index `combatants_mounted_on_id_idx` lets a mount carry one rider. `mount_kind` (`TEXT NOT NULL DEFAULT ''`, `combatants_mount_kind_valid`) is on the mount: `''` is not a willing mount, `controlled` obeys its rider and `independent` keeps its own turn; the master sets it. `mount_prior_init` (`JSONB NULL`, a JSON object) is `NULL` or the object `{"initiative": <total or null>, "face": <d20 or null>, "tie": <bool>, "bonus": <number>, "after": <id of the combatant before it in the order>}` (the initiative, the d20, the master's order and the bonus of a mount). Mounting a `controlled` mount writes it, and a dismount, or anything that unseats the rider, reads it and sets the column back to `NULL`. `mount_move_used` (`BOOL NOT NULL DEFAULT false`) says the rider already mounted or dismounted in this move; the start of its turn clears it, and `MountCombatant` and `DismountCombatant` set it. The rider's `grid_col` and `grid_row` always equal its mount's while it rides. See [Movement](../architecture/play/movement.md#mounted-combat). |
| Columns nothing reads | `sneak_attack_turn`, `colossus_slayer_turn` and `table_once_turns` (JSON `{"<feature key>": "<turn>"}`) stay in the table, but nothing reads or writes them: `feature_state` holds their marks. The migration copied the marks of every row into `feature_state`, and a deploy waits for no open game session, so no combat is live across it and the old columns are not read again. |
| Conditions | `conditions` (SRD keys, at most 20), `own_conditions` (those an effect gives that also stand by themselves, so its end leaves them) and `condition_sources` (JSON), `concentration_spell`, `exhaustion_level` (0 to 6). `concentration_name_seen` (`BOOL NULL`) is the master's choice of whether the players read the spell's name; `NULL` is nothing chosen: the party's name is read, unless its concentration holds an effect the master hid. |
| Damage figures | `attack_figures` (`TEXT[]`): the figures of stat block attacks the master chose, until the fight ends: `enlarged`, `small_or_medium_form` (the creature's) and `two_hands:<attack key>` (one attack's). |
| What lasting effects leave | `effect_conditions`, `effect_ac_bonus`, `effect_ac_min` (the floor under the armor class, 0 to 60), `effect_climb` (a climbing speed equal to the walking one), `effect_speed_pct` (0 to 400), `effect_speed_add_ft`, `effect_no_action`, `effect_no_move`, `effect_no_reaction` (the Open Hand technique), `hp_max_base`: worked out again after every change to the effects. |
| Bardic Inspiration | `inspiration_sides`, `inspiration_from`, `inspiration_expires_round`: all `NULL` together or a valid die (6, 8, 10, 12; round at least 1). Ends with the combat. |
| Spent resources of an NPC | `slots_used` (JSON: slots, pact slots and resource uses an NPC spent in this combat; a persistent NPC joins with the count of `npc_spell_use`, see [below](#npc_spell_use)). |
| Spent by a stat block | `creature_spent`: JSON `{"<key>": N}`, at most 4096 bytes, only what was spent, absent is 0. Keys: `legendary_actions` (taken since the creature's last turn, cleared by `ResetCombatantTurn`) and `legendary_resistance` (uses spent in this combat, or kept by a persistent NPC until the table's long rest). `use:<action key>` (uses of an action with N/day, kept the same way), `rest:<action key>` (1 once an action that recharges after a short or long rest was used, kept by a persistent NPC until the next short or long rest) and `recharge:<action key>` (1 while a Recharge action is spent) are the limited actions' keys; a Recharge roll that recharges the action at the turn start clears the second (event `recharge_rolled`, [Play](play.md)). A reaction stays in `reaction_used`. A persistent NPC joins with the `use:`, `rest:` and `legendary_resistance` keys of `npc_spell_use.creature_spent` ([below](#npc_spell_use)). |
| Death | `defeated`, `death_successes`, `death_failures` (0 to 3 each), `death_round`, `death_order_index`, `revivify_blocked` (see below). |

**Only the NPC and the creature have HP here** (`hp_current`, `hp_max`, `hp_temp`, checked by `CHECK` according to `kind`).
A player character's HP stays in `character_vitals`, one source only (RN-02), and the combat never changes the NPC's sheet (RN-04).
A creature's HP returns to `character_creatures` when the combat ends.
`hp_max` is the effective maximum and `hp_max_bonus` the part Aid added.

`defeated` is set by damage and by the master's "Dano/Cura": an NPC at 0 HP is defeated, and healed above 0 returns to the order.
A player character at 0 HP is **not** `defeated` (it stays in the turns, for death saves); the "Caído" label comes from `character_vitals`.
Only the death the master confirms (`ConfirmDeath`) sets `defeated`, removes it from the order and makes the character `dead` in `characters`.
`death_successes` and `death_failures` stay on the row after the combat, for the summary.
`death_round` and `death_order_index` are set in the same `UPDATE` as `defeated`; they say how long ago it died, which Revivify counts (a minute is 10 rounds; in the tenth, only up to that place).
All three go back to their defaults when it lives again (`ReviveCombatant`).

Indexes: `(encounter_id, order_index)`, `character_id` (deleting a character removes its combatants), `user_id` (partial) and `creature_id` (partial).

## `pending_damages`

The damage of a strike that hit, from the d20 to the end (MR-012, MR-014).
`status` is `awaiting_reaction` (the strike hit a character who can cast Shield), `awaiting_roll` (damage to roll), `awaiting_group_sum` (the master took a part out of a typed group: the sum of the type in `awaited_damage_type_key` is to be rolled; the column is empty otherwise), `rolled` (rolled on a player character, waiting for the master), `applied` or `discarded`.

- Dice: `dice_count` (already doubled on a critical, or the usual dice under "max plus roll"), `dice_sides`, `dice_bonus`; `critical_max` is what a critical adds without rolling (the maximum of the dice, only under that rule), `critical_max_rule` records the rule at the hit; `extra_dice` and `savage_dice` are the weapon dice a feature adds to a melee critical (Brutal Critical, Savage Attacks), always rolled.
- `figure` (`NULL` for the figure listed first) is which figure of a stat block's attack these dice are (`two_hands`, `thrown`). A row with no dice, no bonus, no damage type and no part in `parts` that adds damage, from an attack, is a hit with nothing to roll: no one rolls or applies it (see [Attacks and damage](../architecture/play/attacks-and-damage.md#damage-figures-of-a-stat-blocks-attack)).
  All are **copied from the sheet** when the strike hits, so changing the sheet later does not touch an open roll.
  Zero dice is a fixed number.
- Result: `faces`, `physical` and `amount` are what was rolled (or the typed sum), `NULL` until rolled; `amount` counts a table's roll minimum on the dice, and `faces` keep what came up; `damage_type` is the content key (`damage-type:fire`); `parts`, `part_rolls`, `steps` (the resistance, vulnerability and immunity steps per damage type) and `after_steps` hold the breakdown; `landed_before` is an NPC's HP before the damage, to give back what a removed extra took; `taken` is what landed after temporary HP absorbed its share (a cast's rows for one target add up to the concentration save's damage, RN-22; an undo clears it); `applied_amount` is what the master applied when it was not `amount`.
- Power attack: the `parts` of a hit that made a power attack hold an automatic part with the key and the table `power_attack`, a flat `flat`, the feature's key as `source` and `hide` when the feature was hidden at the hit.
  Its `part_rolls` entry holds the same flat number.
  The attack's event holds the trade as `power_attack` (`key`, `name`, `penalty`, `damage_bonus`, `hidden`).
- Counted dice: `counted_dice` (`JSONB NOT NULL DEFAULT '[]'`) lists the dice of a damage with no parts of its own that a table's `roll_minimum` raised, as `{i, face, to, source_key}`: the index in `faces`, what the die showed, what it counts as and the content key of the feature.
  It is `[]` when no die was raised.
  The damage of a hit with parts keeps the same in each part of `part_rolls`.
- Spells: rows of one cast share `cast_id` (a label, no foreign key; an area rolls the damage once for all); the row of a weapon cantrip's second creature has the hit's pending damage id as `cast_id` and the spell as `attack_key`; `healing` marks a heal, `half` a target that passed the save (`amount` is half, rounded down, `roll_total` the whole roll); `attack_total` is the strike total while waiting for Shield; `attack_armor_class` is the AC the strike was compared with (sheet, `ac_bonus` and cover, MR-034), `NULL` on damage opened before the column existed; `effect_source_key` is the key of the lasting effect that dealt the damage when a turn starts under it (the web that burns).
- **Trap damage in a combat:** `attacker_id` is `NULL`, `trap_point_id` names the trap, `attack_key` is `trap`, and the row is born already rolled: `rolled` for a player character and `applied` for an NPC or creature.
  A `CHECK` requires an attacker, a trap or an effect source (`effect_source_key`).
- Never sent to a player: `attack_armor_class` and the NPC-side numbers (RN-20).
- Indexes by `target_id` and by `attacker_id` (partial) serve the cascade.

## `roll_holds`

An attack roll that waits for its player's answer about a Bardic Inspiration die (SRD 5.1) or about the halfling's Lucky. **Unused:** the weapon attack waits in `inspiration_holds` (kind `weapon_attack`, [play.md](play.md#character_inspiration-and-inspiration_holds)); this table is empty and nothing reads or writes it. It stays, and is never dropped.
`request` is the `RollAttackRequest` as it came (protobuf), `face` the d20 and `modifier` the attack's bonus; `idempotency_key` is the request's (with the suffix `#window` when a Cutting Words window held the attack first), unique within the encounter; `answer_key` is set when answered so a retry finds the hold answered.
`round` is the round it was made in; a hold of an earlier round is forgotten.
Nothing is resolved, spent or written to the history until the answer.
Lucky: `lucky_index`, `lucky_answer_key` and `lucky_to` work as in `inspiration_holds` ([play.md](play.md#character_inspiration-and-inspiration_holds)); when the attacker also holds a die the row stays open after the Lucky answer, with `face` now the new d20.

## `reaction_windows` and `reaction_holds`

The reaction window (PM-04) is a question to one reactor (or the master's check) that holds the action that triggered it.
A **hold** is the request of that action (a cast, an attack roll, a damage roll): `kind` is `cast`, `attack`, `damage`, `contest`, `contest_answer`, `hide` or `hit_rider`, `request` (protobuf) and `data` (JSON) keep it, `actor_id`, `actor_user_id` and `actor_is_master` say who acted, `state` is `held`, `released` or `dropped`.
It is kept until its windows are done and replayed then.
A **window** has `kind` (`shield`, `uncanny_dodge`, `hellish_rebuke`, `counterspell`, `cutting_words`, `deflect_missiles`, `feather_fall`, `concentration_save`, `master_check`, `effect_save`, `contest`, `maneuver_reduce`, `protection`, `legendary_resistance`, `parry`, `slow_fall`, `mount_save`, `dismount`), `status` (`open`, `answered`, `closed`), `closed_reason` (`reaction_spent`, `reactor_incapacitated`, `trigger_gone`, `effect_ended`, `caster_lost_concentration`), `step` (1 or 2), `group_id` (windows of one trigger), `reactor_id` (`NULL` for the master's check and for `legendary_resistance`), `pending_damage_id`, `hold_id`, and `trigger` and `outcome` (JSON of ids and numbers only).
A `mount_save` window has the rider as `reactor_id`, and its `trigger` keeps the mount, the cause (`pushed` or `prone`) and the square the pushed mount stood on, which the undo of the push closes it through.
A `dismount` window has the rider as `reactor_id`, and its `trigger` keeps the mount and the cause (`mount_prone` or `mount_defeated`).
`seq` is `unique_rowid()`, the order windows opened in.
A waiting contest is also a window of kind `contest`, opened and closed by `syncContests` after every change.

A `feature` window's `trigger` JSON holds `key` (the feature), `actor` (the creature that triggered it), `distance` (feet), `moment` (`enemy_starts_turn_within` or `enemy_moves_within`) and `hidden` (true when the master hid the creature: the window is the master's alone).

## `opportunity_offers`

The opportunity attack a move offered to a hostile reactor (MR-034, RN-21): `mover_id`, `reactor_id`, the square of the line where the mover left the reach (`left_col`, `left_row`, both or neither; where he returns if the attack takes him to 0 HP), `jumped` (the move was a long jump) and `state`.
`pending` waits for the answer and the mover's turn waits too; `attacked` is the attack made (`attack_pending_id` is the damage it opened, `SET NULL` if the undo deletes it); `declined` and `skipped` are the controller's "Não atacar" and the master's "Seguir sem esperar" (also what happens when the master ends the mover's turn); `withdrawn` is the master's "Retirar a oferta", which the undo puts back to `pending`.
`move_id` is the same across one move's offers (the move's undo deletes them).
In a gridless combat the master makes the offer (`OfferOpportunity`): `left_col` and `left_row` are `NULL` and `move_id` is just the offer's identifier.
Indexes: the pending ones of a combat (partial), the move, the mover, the reactor and the damage.

## `hidden_reveals`

The question a player's area spell leaves the master when it hit hidden creatures and the table rule `hidden_area_hits` is `ask` (RN-10, RN-24).
`caster_id`, `spell_key`, `combatant_ids` (ids only, no foreign key: one that left the combat is skipped when answered), where the area landed (`origin_col`, `origin_row`, `squares` as flat column/row pairs, so the master's map draws it after a reload), `state` (`pending`, `revealed`, `kept`) and `seq` (oldest answered first, unique per encounter).
While one is `pending` the combat's turn waits (`HIDDEN_REVEAL_PENDING`).
Ending the combat deletes the questions, and undoing the cast that opened one deletes it.
An answered question stays, so that repeating the answer is told from the opposite one.

## `roll_mode_requests` and `combat_reasons`

`roll_mode_requests` are a player's requests, in a combat, for a better roll mode than the suggested one: the attacker (`combatant_id`), the `target_id`, the `attack_key`, the three modes (`suggested_mode`, `requested_mode`, `decided_mode`: `normal`, `advantage`, `disadvantage`), `status` (`pending`, `answered`, `closed`) and the player's `reason` (1 to 120 characters, fiction).
`combat_reasons` are the other short texts of the log: why a roll's mode is not the suggestion (`roll_mode`) and why the master took an extra out (`part_removed`).
Events carry these rows' ids and never the text.

## `combatant_states` and `hit_riders`

`combatant_states` are the states a combatant is in for a while: `kind` is `rage`, `hunters_mark_target`, `dodging`, `reckless` or `effect` (the lasting effects of [play.md](play.md#character_effects)).
Columns: `source_id` (a Berserker's frenzy has its own combatant as source), `ends_combatant_id` and `ends_phase` (`start_of_turn`, `end_of_turn`) and `ends_round` (when it ends), `started_round`, `amount` (a rage's damage bonus), and, for an `effect`, `group_id`, `source_key`, `source_kind`, `duration_kind`, `condition_keys`, `modifiers`, the save and trigger columns, `follows_key`, `player_visible`, `audience` and `player_label`, as in `character_effects`.
`spent_at` is when a roll used up an effect whose clock still runs (such as the next attack roll its target makes); the row stays until its end, a spent effect changes no roll, and the master's undo of that roll sets it back to `NULL`.
An on-hit effect (`weapon_hit_damage`) that ends with `spent_at` still `NULL` writes `unused: true` in the payload of its `lasting_effect_ended` event, so the log line says it ended with no hit.
`combatant_states_effect_valid` requires the effect columns on an `effect`.

`hit_riders` are the offers a hit makes: the monk's (RN-35) and the master's, for an attack with a rider of an NPC, a character's creature or a beast form (RN-40). Columns: the attacker, the target, `kind` (`open_hand`, `stunning_strike`, `creature`, `reminder`, `feature`; `hit_riders_kind_valid`), the `round` of the hit, and `used` with `choice` once answered. A `creature` offer also has `action_key`, the stat block action it comes from ("monster:ghoul#claws"), and `pending_id`, the `pending_damages` row whose landing opened it (for a hit with no damage, the hit's own row once it closes), so that undoing that damage takes the offer back and an attack offers once for each damage. A `reminder` (RN-40, the master's alone) has the same two columns; closing it sets `used` with `choice` `decline`. A `feature` offer is a feature's push, pull or lasting effect, or the push or the pull of a table creature's own attack (`pending_id` too; `action_key` is then the attack's) and has `turn_key`, the turn it was opened in: it counts until that turn ends.

## `npc_spell_use`

What a persistent NPC spent, kept from one combat to the next: its spell slots and per-day uses, its uses a day, its actions that recharge after a rest and its Legendary Resistance.
Primary key `character_id`, which cascades with the character; `slots_used` is JSON with the keys of `combatants.slots_used` (`"1"` to `"9"`, `"pact"`, `"res:<resource>"`); `creature_spent` (migration 00305) is JSON `{"<key>": N}` with the keys `use:<action key>`, `rest:<action key>` and `legendary_resistance` of `combatants.creature_spent`, an object of at most 4096 bytes of text, only what was spent, absent is 0; `updated_at`.
The Recharge state (`recharge:<action key>`) and the legendary actions of a round are never kept.
A monster's `combat_only` NPC never has a row: each fight of it starts with an empty count.
Several copies of one NPC share the row, and it keeps the highest count any copy of the combat holds, never the sum: `SyncNPCSpellUse` sets `slots_used` and `SyncNPCCreatureSpent` sets `creature_spent` after each change of the combatant's column (an undo too), so an undo lowers it only when no other copy holds more.
`SeedCombatantSlotsUsed` copies the row into each combatant when the NPC joins a combat, the table's long rest deletes the rows of the campaign, and a short rest removes the `rest:` keys from them and deletes a row left with nothing spent.
The master alone reads what the row holds, as it reads the combatant's (RN-20, RN-29); no player call reads the table.

## `spell_zones`

`spell_zones` are the areas spells keep on the map while they last (RN-37): Spirit Guardians, Moonbeam, Cloudkill, Web, Grease, Entangle, Fog Cloud, Darkness, Stinking Cloud, Silence, Spike Growth, Wall of Fire and Flaming Sphere.
A row belongs to the combat (`encounter_id`) and to its caster (`owner_id`), and goes away with either.
`ended_at` (migration 00396) is when the area ended with its caster's concentration, by its time or by the master's "Encerrar zona"; `NULL` while it is on the map.
A row with `ended_at` is kept for the master's undo of that end: no read or write of the live areas sees it (every such query says `ended_at IS NULL`, held by a test of `archtest`), but for the renaming of a turn's marks in `SetEncounterState`, which takes the ended areas too so that an undo gives them back with the right turn; only the undo clears it.
"Encerrar zona" on an area of a spell the catalog no longer has deletes the row; so do the undo of the area's cast and its caster leaving the fight.
`spell_key` and `cast_id` (the id of the cast that made it, which the undo of the cast finds it by); `slot_level`; `origin_col`, `origin_row` and `squares` (JSON, `[[col,row],...]`, at most 4,096: where it stands now, after the walls cut it; for Flaming Sphere, which covers its origin square alone, `squares` keeps the squares near it, that one and the ones around it that no wall cuts off).
The limit is 4,096 because Fog Cloud cast with a 9th-level slot is a sphere of 180 feet of radius, 4,053 squares (migration 00296).
The cast keeps what a trigger needs, so none reads the caster's sheet: `save_ability`, `save_dc`, `damage_dice` (at the slot level, such as `3d8`) and `damage_type` (the one the caster picked).
A wall (Wall of Fire) keeps how it was laid: `wall_side` (`left`, `right`, `inner`, `outer`, or empty for a zone that is no wall), `wall_dx` and `wall_dy` (the way a straight wall runs, each -1, 0 or 1; 0 for a ring) and `wall_length_ft` (the length or the ring's diameter, a multiple of 5 up to 60; 0 for a zone that is no wall), so the squares the damage reaches are worked out again from them (migration 00311).
`concentration` says the owner's concentration holds the zone; `started_round` and `ends_round` (the round whose start of the owner's turn ends it; `NULL` for one with no time).
`hit_marks` is JSON, `{combatant id: "<round>:<current combatant>"}`: the turn each creature was last caught on, so that a zone catches a creature once on a turn.
When the turn of a group passes to its next member, the write that passes it renames the marks of that turn.
A catch at the cast adds `:cast` to the mark, one at the end of a turn adds `:end` and a ram adds `:ram`, so each kind of catch asks once.
`def` is JSON, `{shape, size_ft, placement, movement, save, on_enter, on_start, corners}`: the definition of a zone the table's own spell keeps, kept at cast time (migration 00268); `NULL` for the SRD's thirteen, whose definition is the code's.
`members` (migration 00392) is for a combat without a map, where an area has no squares: `NULL` is a zone on a map, and an array, `[{"id": "<combatant>", "near": <bool>}]` of at most 200, is who is in the zone, `near` being the second group (the creatures near a sphere, or on a wall's burning side).
Such a row keeps `squares` `[]` and origin 0,0, so the revision before the column reads it as a zone that covers no square; the Down of the migration deletes these rows.
The event kind `spell_zone_members_set` (migration 00393) is the edit of that list.
A zone is not a lasting effect: it has no single target, it carries squares, and its clock and its end are three places in the code ([Spell zones](../architecture/play/spell-zones.md)).

## `readied_actions`

`readied_actions` are the actions combatants readied (SRD 5.1, "Ready"; migration 00334).
A row belongs to the combat (`encounter_id`) and to the readier (`combatant_id`), and goes away with either.
The end of the combat deletes the rows.
`round` is when it was readied, and `trigger_text` the player's own words, 1 to 200 characters.
`kind` is `attack`, `spell`, `move` or `other`.
`action_key` is the attack's, the standard action's or the spell's key, and `action_name_pt` its name when it was readied.
For a held cantrip made with a weapon it is the attack line's key, `<spell>@<weapon>`, and the combatant's `concentration_spell` is `readied` while the row waits; the API names the spell only then.
`move_ft` is the most speed of a move on any surface at Ready, as at the start of a turn.
`spell_cast_id` is the held cast of a spell, `NULL` for a spell attack cantrip (released as an attack).
`slot_level` is the level of the slot a readied spell spent at Ready, 0 for a cantrip and for every other kind (`readied_actions_slot_valid`).
`target_id` is the creature the player named, set to `NULL` when it leaves.
`status` is `waiting`, `fired`, `ignored`, `lost`, `broken` or `canceled`.
A combatant has at most one `waiting` row (`readied_actions_one_waiting_idx`).
A row is `lost` when the readier's next turn starts.
It is also `lost` as soon as the readier is defeated or dismissed (its turns are skipped); a revived readier does not get it back.
A spell row is `broken` when the concentration that holds it ends.
While a spell row waits, the readier's `concentration_spell` is `readied`.
The master and the readier's player read a row.
No other player does (RN-10).

## Contest, hold, hide, help, surprise (RN-34)

- **`combat_contests`**: a grapple, shove or escape.
  `kind` is `contest` (both roll) or `escape_dc` (against a fixed `escape_dc`: the master's, or the stat block's of a rider); `purpose` is `grapple`, `shove` or `escape`; `status` is `awaiting_defender`, `awaiting_outcome`, `resolved` or `closed`; `initiator_roll` and `defender_roll` are JSON; `winner` is `initiator`, `defender` or `tie`; `shove_outcome` is `prone`, `push` or `stays`; `round` is the combat round.
- **`combat_holds`**: who holds whom, one row per grappled creature (`grappled_id` is the primary key), with the `grappler_id`, `escape_dc`, `taken_ft`, `action_key` (which attack made the hold, `NULL` for a won contest or a grapple by hand) and `restrained` (the hold itself gave Restrained).
  A won contest, a master's grapple by DC and a creature's grapple rider write it; `escape_dc` is the DC of the latter two, `NULL` for a contest.
  `taken_ft` is how far apart the two were when the master confirmed from past the reach the contested grapple, or the attack whose hit gave the hold, else 0: past the reach the hold ends only when they are farther apart than that.
- **`combat_hide_attempts`**: a Stealth attempt: `hider_id`, `status` (`pending`, `applied`, `refused`), the `roll` (JSON), `refusal` text of 1 to 120 characters, `round`.
- **`combat_hiding`**: per `(hider_id, observer_id)`, whether the observer `noticed` the hider, the Stealth `total` and the observer's `passive` Perception.
  The master's.
- **`combat_helps`**: a Help for a check (`task`) or an attack (`target_id`), kept per session so it can exist outside a combat (`encounter_id` optional).
  In a combat it also names the helper's and the ally's combatants, because a player's creature carries its owner's `character_id` and a familiar can help.
  `expires_round`, `created_round`, `consumed_at`, `cleared_at`.
- **`combat_surprised`**: the combatants surprised at the start, primary key `combatant_id`.

## `removed_rows`

The copy of who `RemoveCombatant` took out of a running fight, one row for each removal, for the master's undo alone.
`encounter_id` (`CASCADE`, indexed); `user_id` (nullable, `CASCADE` from `users`, indexed: the player of who left, null for an NPC; the row goes with that account); `kept` (JSONB: the whole rows that went or changed with who left, the riders who stay among them, one list for each table, by its name; of the questions, held actions, effects and readied actions only those the removal took or changed, each question, held action and readied action still there with `left`, how the removal left it, and a question with `waited` when it waited with others of its group); `home` (JSONB: only how the removal left the characters and creatures outside the fight, compared before the undo).
A row goes when its undo writes the rows back, and every row of a fight when the fight ends.
A copy is not made to outlive a release (a release waits for a time with no open session when it can), so the undo makes no provision for a column added since.

## Who reads

- A hidden combatant, and every row about one (damage, states, holds, offers), never reaches a player; every new NPC is hidden (RN-10, RN-20).
- Players read their own combatant's turn state, the log lines allowed to them, the pending damage and reactions addressed to them, and the public combat order; they never read `xp_value`, `attack_armor_class`, an NPC's HP numbers, `escape_dc`, `noticed`, `passive` or another player's roll.
- Death saves follow the table rule `death_saves` (`visible_to_all` or `owner_and_master`), on the combatant, the log, the stream, the highlights and the summary.
- The master reads everything in this page but `removed_rows`, which only the undo of the removal reads: no call, stream or log does.
- The rules a master's call went past (`rules_passed`, with the combatant that broke them) are in the payload of the action's session event, and in a `READIED` window's `trigger`; the master and that combatant's player read them ([the master's warning](../architecture/play/combat.md#the-masters-warning)).
- The payload of `combatant_removed` in a running fight holds the name of the line (`left`, and `left_user` and `left_character` of a player's character) and `gone`, a list with every combatant whose row was deleted: `id`, `label`, `kind`, `character_id`, `user_id`, `creature_id`, `monster_key`, `summon_attack`, `hidden` and `acts_on_owner_bonus`. The log, the highlights and the summary read them from there. A removal that can be undone also holds `removed_rows`, the id of its copy. The event of a creature that its player sends away in a running fight (`reason` `creature_dismissed`) holds `gone` alone. A removal in setup writes neither.
