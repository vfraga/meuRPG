# Casting

In combat a spell is `CombatService.CastSpell` (MR-014); between fights it is `CastingService` (MR-048, RN-32).
Both spend the slot and the action in the same transaction as the effect, so a resend with the same key spends nothing and a refused cast does not either.
Summoning spells are described in [Creatures](creatures.md#casting-summons).
A table feature's summon is paid with a use, or with a slot once the use is gone ([Creatures](creatures.md#casting-summons)).

## Casting in combat

`CastSpell` spends the slot and the action (or bonus action) on casting.
Who casts: the player on their own character on their turn (a prepared spell or a save cantrip from the options list); the master on any combatant on turn (an NPC casts from its full sheet or its stat block; an NPC's slots and daily uses are counted on its combatant, and a hand-made NPC's also in `npc_spell_use` until the table's long rest; a player's character's in its vitals). The options the master gets for an NPC show the slots and uses left, with a row for each slot level it has, the spent ones too (`npc_spell_slots`), and its spell attack bonus (`npc_spell_attack_bonus`). The slots are read as the cast spends them (`play/npcslots`). The bonus is one number: that of the first casting class, else of the first granted spell with an ability, else of the stat block; a spell of another class or grant may roll another, and a granted spell whose ability is not chosen yet gives none. And a player's options never carry any of this (RN-20, RN-29).
The spell, the level (`slot`: level or pact, none for a cantrip) and the targets are checked against the character's `TurnOptions`; the targets against what they see, the range and how many targets the spell accepts:

- **Range.** Self only the caster (except Vampiric Touch, Produce Flame and Eyebite, which pick a creature within their `reach_ft`: 5, 30 and 60 ft), Touch 5 ft, otherwise the spell's range plus its `range_extra_ft` (Mass Cure Wounds, 30 ft); multiplied for a spell attack when the caster's table feat has a `ranged_attack` with `range_multiplier`.
  In a combat on a map, the master's target, point of origin or spell attack line beyond the range is warned (`SPELL_RANGE`, [the master's warning](combat.md#the-masters-warning)) and goes once confirmed.
  Without a grid a player marks a target beyond reach (`SpellTarget.beyond_reach`; `MetamagicChoice.beyond_reach` for Twinned Spell's second target) and the cast is refused with `TARGET_OUT_OF_REACH`; for a spell whose other targets are measured from the first (Chain Lightning) only the first target's mark is read; where the grid gives the distance the mark is ignored (`play/reach/mark.go`).
  The mark holds a spell with a range (Touch, ranged, or Self with a reach such as Eyebite), no attack roll and no area target: `MarkHolds` returns false when the spell's target kind is an area (`link.Spell.AreaTarget`; not for "creatures of your choice", `Area` alone), whose range is measured to its origin. The combat sheet hides the mark for an area spell (`details().target.kind`); the sheet outside a fight cannot tell the area, so it still offers the mark and the server ignores it.
  With Distant Spell the range doubles (`rules.DistantRangeFt`: 30 ft for touch).
  In the turn options each target of a spell's list carries `too_far` by the spell's own range and `too_far_distant` by the doubled one, equal to `too_far` when the caster cannot make the spell Distant (no Distant Spell, fewer sorcery points than Distant's own cost of 1, a range that does not double); a readied spell is never marked, as its release takes no Metamagic (see [Readying](readying.md#readied-spells)).
- **How many targets.** `SpellDetails.Target` says whether a spell hits an area and how many it takes: what the master wrote on a table spell, the 5e-database's structured area on an SRD one and, for one without a structured area, the SRD text read with two patterns (`rules/spelltarget.go`).
  A spell attack takes one target, so a wrong guess never blocks the master.
  A table spell goes through the same `CombatSpell`, with the campaign's content (see [Architecture](../characters-table-content.md#spell-targets-and-the-magias-page)).
- **Armor without proficiency.** A player's character that wears armor or carries a shield it is not proficient with (`rules.ArmorUntrained`, read from the derived sheet; `armorTrainingOf` in `characters` drops it for an NPC, a creature and a beast form, which are proficient with what they wear) casts nothing: `CombatTurnOptions` disables every spell, and every cantrip with an attack roll, with `ARMOR_NOT_PROFICIENT` and no slot, so `CastSpell`, `CastSummon` and the reaction spells (which read the slots of the options) refuse it, and `RollAttack` refuses a spell attack (`EncounterBlocked`, `ARMOR_NOT_PROFICIENT`, nothing spent).
  The master is refused too.
- **Scorching Ray's rays.** The rays (3 at the spell's level, one more per level above) go to the targets as the caster shares them out, all at one creature if they want: each target's `darts` is the rays it gets (none counts as one), and the rays together are at most what the slot makes (the master's at most 10).
  `GetTurnOptions` lists the rays of each slot level in `darts` (`DartsAtSlot`), beside Magic Missile's darts; unlike Magic Missile's, the rays need not add up exactly, and a listed target with no `darts` gets one ray.
  Each ray is its own spell attack with its own d20 and its own hit, miss or critical, an entry of its own in the cast's `targets` (the same combatant can appear more than once, in the order of the request and the rays of one target together; `darts` is 0 on each), and a hit opens its own pending damage, 2d6 fire (doubled dice on a critical), with no `cast_id`: each ray's damage is rolled and lands by itself, so concentration saves and damage steps run once per ray.
  A typed `d20_face` fits one attack roll only; at a physical-dice table several (the rays, or one for each target of a spell that attacks several) take `ray_rolls`, one entry per attack roll in the order of the targets and of the rays each target takes (one face, or the pair for advantage or disadvantage; `d20_face`, `d20_faces` and `roll_in_app` beside it are refused, and so is `ray_rolls` on a cast with a single attack roll or none), and `roll_in_app` rolls them all in the app. A ray at a creature with [duplicates](attacks-and-damage.md#mirror-images-duplicates) may take its `duplicate_d20_face` in the same entry. A cast with more than one ray is not held for a Bardic Inspiration die or Lucky (see [Held rolls](held-rolls.md)).
- **At most 10 listed targets**, the master's too: what each target suffered stays in the cast's event, and a `session_events` payload is at most 16 KiB.
  A placed area spell is not listed: it reaches who the server finds inside, up to the 40 combatants a combat holds.
  Past 10 listed is `invalid_argument`.
- **The master's Inspiração on a spell attack.** `spend_favor` on `CastSpell` with one target gives the attack advantage, and it is refused with `NOTHING_TO_ROLL` when the cast has no single attack roll ([Inspiração](favor.md#the-spend)).
- **Roll mode of a spell attack.** `GetTurnOptions` writes the mode, sources and `critical_on_hit` on each target of a spell attack, as on a weapon attack (see [Attacks and damage](attacks-and-damage.md#roll-modes)).
- **Held rolls.** A leveled spell attack against one target, an effect's save and a concentration save may wait for Lucky or a Bardic Inspiration die (see [Held rolls](held-rolls.md)).
  A cast held by a reaction window (Counterspell) is replayed with the stored request.
- **Readied spells.** `ReadyAction` with a spell runs the checks of `CastSpell` (`checkSpell`), spends the slot and holds the concentration (sentinel `readied`).
  `CastSpell` by the readier while its READIED window is open releases it as a reaction, with the slot of Ready and no slot spent (`castFlow.readied`).
  See [Readying](readying.md#readied-spells).

What the casting does depends on what the spell is:

| The spell is | What the casting does | What is left for `RollDamage` |
| --- | --- | --- |
| Spell attack (Ray of Frost, with `attack_type`) | One d20 per target, or per ray for Scorching Ray (`roll_in_app`, `d20_face` for a single attack or `ray_rolls` for several, RN-18 on each roll), against the AC as in `RollAttack`; a hit opens the pending damage, and Shield can hold it; a spell of the `half_on_miss` kind (Acid Arrow) opens half of it on a miss, and its effect (`applies: hit`) takes hold only of the targets the attack hit | Each hit's damage |
| Save (Burning Hands, Sacred Flame) | The server rolls each target's save: a full-sheet NPC uses `Derived.SavingThrows`, a basic sheet made from a creature uses the stat block's saves; a basic sheet typed by hand has no bonus, rolls d20 + 0, and the master's log says so (`bonus_known` false; for a player it is always false and the app never reads it). A player character is rolled in the app with the sheet's bonus (the master's `amount` has the last word). Whoever passes takes half (rounded down) or nothing, as the spell says; a target with Evasion (`Traits.Evasion`, not incapacitated) takes nothing on a passed Dexterity save that halves and half on a failed one (`combat.HalfSaveShare`) | One roll for the whole casting for each damage type: the pending damages of a casting share a `cast_id`, and rolling one settles all of the same type. A spell with two damage types (Ice Storm, Flame Strike, Meteor Swarm) opens one pending damage per type per target (`pending_damage_id`, `more_pending_damage_ids`), each read against the target's resistance to its own type |
| Magic Missile | The darts (3, plus one per level above) are split among the targets, at least one in each, summing exactly; no attack roll | Each target's damage: 1d4 + 1 per dart |
| Healing | A pending damage that is a heal | The roll with the casting modifier heals at once, up to the maximum, per NPC and per character (through `character_vitals`); whoever was at 0 HP rises and the death saves reset |
| Drain (Vampiric Touch) | A spell attack, as above | Each hit's damage, and the caster heals half the damage dealt (the hit's damage after the target's resistances, including what temporary HP absorb and what goes past 0, rounded down, up to the maximum) in the same transaction; the heal is its own log line, written on every hit that landed, with 0 when nothing heals, linked to the pending damage (`actionEvent.DrainOf`); its numbers go only to the master and the caster's owner, and the undo of the damage takes it back |
| Reads HP (Sleep, Colour Spray, Power Word, Spare the Dying, Heal, False Life, Aid) | The server reads each target's HP and applies the effect at once, in the same transaction | None |
| Revivify | See [Death and revival](death-and-revival.md) | None |
| Teleport (Misty Step, with `destination`) | Spends the slot and the bonus action, then puts the caster on the chosen square, or fails; see below | None |
| Zone spell (Web, Spirit Guardians, Moonbeam, Cloudkill, Grease, Entangle, Fog Cloud, Darkness, Stinking Cloud, Silence, Spike Growth, Wall of Fire, or a table spell with a zone), cast at a point on the map | Spends and logs, lays the zone, and Web puts its effect on the creatures inside; Grease and Entangle make the creatures inside save at once (prone, restrained); the zone then makes the later saves and damage ([Spell zones](spell-zones.md)) | None at the cast, except the damage of Wall of Fire to the creatures inside it; the zone's later damage is pending damage of its own |
| The rest (Misty Step without a square, which only the master may send) | Spends and logs; the effect is the table's, and the master marks conditions afterwards | None |

**A teleport on a map.** `CastSpellRequest.destination` is the square the caster lands on (`landing.ReachFt` has the spells and their reach: Misty Step, 30 ft).
`checkTeleport` runs with the other checks, before anything is spent: a square outside the grid or sent for another spell or in a combat without a map is `invalid_argument`.
`squareFree` then judges the caster's whole space from the square through the one rule of `play/landing` (`landing.Judge`), which answers free, refused or fails.
A square farther than the reach from the nearest square the caster holds (`grid.RangeFt`) is `TELEPORT_TOO_FAR` for a player and warned for the master (`SPELL_RANGE`), after what refuses the master too.
For a player, a space with a square the caster does not see, past the edge of the map (the master gets this one too), a wall on the terrain the player knows (`planOn`) and a creature they see are refused with `DESTINATION_UNAVAILABLE`, nothing spent.
For a caster of two squares a side or more, a column and a shut door are a wall here.
A wall or a creature otherwise makes the cast fail: `settleSpent`, which a countered cast also takes, spends the slot and the action and does nothing else, and a spell with a verbal component ends hiding.
The event keeps `failed` and `failed_why`; `SpellCast` and `CombatLogSpell` give `failed` to who reads the cast and `failed_why_pt` to the master.
The master is held to the free square, not to sight, and is refused with `WALL_ON_SQUARE` or `SQUARE_OCCUPIED`.
A rider lands unmounted, on its own space, and the mount stays (`leaveMount`; see [Mounted combat](movement.md#mounted-combat)).
A cast that succeeds writes the square with no movement spent, no opportunity offer and the master's cover mark cleared, keeps where the caster stood in the event (`teleport`), and publishes the move and the fog as a move does.
A cast held by a reaction window is judged again when it replays, and then nothing refuses it: whatever keeps the caster off the square makes it fail, except the reach for a cast of the master's, which goes through as any rule of the warning does. A countered one stays countered.
The turn options tell the screen which spell teleports (`SpellTargets.teleport_range_ft`, 0 without a map).

**A wall on a map.** A spell that lays a wall (Wall of Fire) takes `CastSpellRequest.wall` and `PreviewSpellAreaRequest.wall` (`SpellWall`: a straight line with a direction and the side `LEFT` or `RIGHT`, or a ring with `INNER` or `OUTER`, and `length_ft`) beside the point in `origin`; [Spell zones](spell-zones.md#wall-of-fire) has the rules.
A cast without `wall` is refused with `WALL_PLACEMENT_REQUIRED` before anything is spent, and a wall sent for another spell is `invalid_argument`.
The cast sheet's "Onde fica" step sends `wall` ([Spell zones](spell-zones.md#the-web-onde-fica)), and the turn options list the spell like any other.
On the web the cast sheet shows `app-teleport-map` (`shared/area-picker/teleport-map.ts`) when that field is above 0: the battle map in the "Mover" page's pick mode, with the reach as the dashed circle, the squares a player can use tinted, and a live region that says each square (column, row, distance, picked or why not). `core/combat/teleport-pick.ts` judges a square the way the server does (reach, wall, a creature the player sees, the fog), so the words match `TELEPORT_TOO_FAR` ("Longe demais") and `DESTINATION_UNAVAILABLE` ("Esse espaço não está disponível"); the master is not held locally and may skip. "Conjurar" stays off until a player has picked a square, and the square goes in `destination`.
A player's character must send `destination` on a map with a grid: without it `requireDestination` refuses the cast with `DESTINATION_REQUIRED` before anything is spent. The master may leave it out (and does for an NPC): the cast then changes nothing on the map and the master moves the token with a forced move.
A trap armed on the landing square fires through the move's own hook (`trapHook.fireAll`, after the teleport is written): the cast's event is written first and the firing is the change's own event, carrying the cast's fields so a retry under the same key still answers the cast. An undo takes the firing back, then the cast.

**What a casting rolls at once and what stays with the master (RN-22).** A casting opens the saving throw and damage the spell asks for when it is cast.
Saves that come later, when a creature enters the area or begins its turn in it, are automated for the spells that keep a zone on the map (Web, Spirit Guardians, Moonbeam, Cloudkill, Grease, Entangle, Stinking Cloud, Spike Growth, Wall of Fire, and a table spell with a zone), when the cast chose a point: see [Spell zones](spell-zones.md).
For the others (Flaming Sphere, Sleet Storm, Earthquake) they are not: the data records their dice without a saving throw, so a casting spends the slot, logs and rolls nothing, and the master calls for each save as creatures move.
A lasting effect with an end-of-turn save uses the reaction window (see [Lasting effects](lasting-effects.md)).

**Damage types a spell lets the caster pick.** A spell that lists more than one damage type either deals them all (Ice Storm, Meteor Swarm, Flame Strike) or lets the caster pick: `damage_type_key` of `CastSpellRequest` names the type, and `SpellDetails.damage_choice` says how.
With `scale` (Flame Strike) every type is dealt and the dice a higher slot adds go to the picked one; with `alternative` (Spirit Guardians) only the picked type is dealt.
An empty pick takes the spell's first type; a type the spell does not offer is `invalid_argument`.
The cast sheet draws the pick as radio cards (`damage-type-picker`) whenever `damage_choice` is set, and a new pick is a new request with a new idempotency key.

**Cast options of table features.** The `spell_modifier` effects of the caster's features ([Rules: table content](../rules-table-content.md#spell-modifier)) change the damage of the spell cast (`combat_spell_options.go`). `GetTurnOptions` lists, for each spell, the options that fit it at its own level (`SpellOption.table_options`: name, change, whether it is always on, the resource and its uses left, the damage types a swap offers). The cast works them out on `link.Spell` right after the spell is read at its slot (`applyTableOptions`), so the damage rolls as the spell's own, one pending damage for each damage type:

- always-on options (no resource, not a swap) apply by themselves; the others are named in `CastSpellRequest.spell_options` (a swap names the new type in `damage_type_key`, one of the types the option offers) and an option the spell does not fit, one ticked twice or a bad pick is `invalid_argument`;
- swaps apply first, so a bonus damage with no type of its own follows the new type; a bonus damage adds to the spell's part of that type (or is a part of its own), and the extra dice go to the first part with dice (the part of the named damage type for an `applies_to` that is one);
- each ticked option with a resource spends one use with the slot (`spendTableOptions`; no use left is `NO_USES` and the cast spends nothing); the uses are in the event (`actionEvent.TableUses`) and the master's undo gives them back;
- a spell attack opens a pending damage for each part, the first as the hit's and the rest with it.

**A bonus of dice** is taken by one damage roll of the cast, the first one made (`combat_cast_die.go`). It is a part of the damage with the key `cast-die:<feature key>` and the casting's id, stored on every pending damage that could be first:

- a spell that rolls to hit has it on each hit (each ray), of its own type or of another; a critical hit doubles it, and a miss, a hit a reaction turns into a miss or a damage discarded before its roll leave it for the next;
- a spell with a saving throw or an area has it on the damage of its type (one roll for every target, halved with the rest); of a type the spell does not deal, it is a damage of its own;
- a cantrip cast with `RollAttack` has it on the hit (always-on options alone); the beams of one casting share an id (`cast` in the attack's event), and a second casting of the turn has its own;
- the roll of a damage drops the die when another damage of the cast rolled it, or a reaction window holds a roll with it (`CastDieTaken`), and the damage no longer offers it; the undo of that roll gives it back;
- no typed damage-type sum covers it: it has its own `part_key`;
- a damage already rolled lists the die when its roll had it, also for the other targets of the one roll;
- a healing roll, the later rolls of a lasting area and Magic Missile's darts never take it.

Options apply to casts (`CastSpell`); the darts of Magic Missile do not read them, and a lasting area that damages at the cast (as Wall of Fire does) deals the area's own dice, with no bonus damage, fixed or of dice.
A cantrip's attack line (the sheet, the turn options and `RollAttack`) carries the always-on bonus damage that fits it, by the same two tests the cast uses (`rules.SpellModifierFits`, `rules.SpellModifierAlwaysOn`).
This is a player's character's sheet only, as the cast options are: an NPC's lines, rolls and casts stay plain (`rules.Build.NotPlayerCharacter`).

- a fixed bonus with no type, or of the line's type, is in `Attack.damage` and `damage_dice` (`spell_dice` stays the plain dice), so each beam has it;
- a bonus of another type is in `Attack.bonus_parts`, and the hit's pending damage has a fixed part of that type, which resistance reads by itself;
- a critical hit doubles neither, and the options the caster ticks are not offered for an attack roll.

**The bonus action spell limit.** `combatants.spell_cast` and `combatants.bonus_spell_cast` say which kinds of spell the combatant cast this turn (a cantrip with a casting time of 1 action counts as neither); `ResetCombatantTurn` clears both and the undo of a cast puts them back.
A spell is refused with `BONUS_ACTION_SPELL_LIMIT` when a bonus action spell was cast and this is not that cantrip, or when this is a bonus action spell and another one was cast.
Reactions (Shield) do not count.
The disabled spell row carries a `DisabledReason` that says which side blocks it (`castError` turns it into the refusal).

**The sentence of a disabled spell.** `GetTurnOptions` writes `DisabledReason.text_pt` on every disabled spell line and on a spell attack (`spellreason.Explain`, in `play/spellreason`).
The sentence names the spell and is the same for the master and for a player.
The reasons that carry it are `CASTING_TIME_TOO_LONG`, `BONUS_ACTION_SPELL_LIMIT` and `ARMOR_NOT_PROFICIENT`.
`NO_SLOT` has no sentence: it repeats on every spell row, and the screen shows the short word "Sem espaço".
`REACTION_ONLY_WHEN_HIT` and `REACTION_ONLY` have none either: the row already says that the app asks, and the screen shows "Só fora da sua vez" or "Só quando o gatilho acontecer".
An effect or a condition writes its own sentence instead (`explainEffectReason`), and it wins when the combatant cannot act.

**Concentration.** A concentration spell puts its name in `concentration_spell`; casting another swaps it, and the log says that one ended, naming it to the master and to the caster's own player (see [Attacks and damage](attacks-and-damage.md#conditions-and-concentration)).
The cast sheets show a damage cantrip's dice from `Attack.spell_dice`, never from the first row of the spell's table.

## An NPC's spells

The master casts for the NPC on turn with the same `CastSpell`; the NPC's card (`npc-card`) reads `GetTurnOptions` and its rows end in `CombatSheets.npcCast`, which opens the Revivify sheet, the master's area dialog (an area spell placed on a map) or the cast sheet.

- **Slots and numbers.** An NPC's slots are counted on the combatant: `GetTurnOptions.npc_spell_slots` lists them for the card, the cast sheet and the area dialog's slot picker, and `npc_spell_attack_bonus` is the bonus of a spell attack.
- **Attack cantrips.** A stat block's are spells of the options, cast with `CastSpell`, which rolls to hit. A full sheet's are attacks of the options and stay on `RollAttack`.
- **Summoning.** An NPC's summoning spell that the app would make creatures for, of a spell it knows (not a table feature's), is only recorded ([Creatures](creatures.md#casting-summons)): in a fight, Conjure Animals and a table's own summoning spell of an action or a bonus action. The web drops the target list for the SRD ones by key (`RECORDED_SUMMONS`, `cast-sheet-data.ts`). A table's own targets the caster alone, so the server lists only the caster and the sheet draws no list. The other SRD conjure spells still name a target.

## Spells that read HP

Six SRD spells roll no damage because what they do depends on the HP of whoever is in the area, and two more (False Life and Aid) change hit points without being damage or healing (MR-014).
What each does is handwritten content in `rules/srd51/effects/spells.json`, in a closed set of types the loader checks; changing the file needs a new revision (see [Contributing](../../rules-content.md#changing-an-effect-a-name-or-a-text)).
`rules.SpellEffect(key, level)` returns the effect already at the slot's level.
An `hp_pool` takes plain dice (no bonus, at most 30) of a die that exists at a table (d4, d6, d8, d10, d12, d20, d100).

| Type | What it does | Spells |
| --- | --- | --- |
| `hp_pool` | Rolls a total of dice (plus extra dice per level above the spell's) and goes through the creatures in ascending current HP, skipping those already unconscious, at 0 or that the spell does not touch; each one whose HP fits in what is left gets the condition as a lasting effect, and the total goes down by its HP | Sleep (5d8, +2d8, Unconscious), Colour Spray (6d10, +2d10, Blinded) |
| `hp_threshold` | A creature with HP equal to or less than N suffers the effect: a condition or death | Power Word Stun (150, Stunned), Power Word Kill (100, dies) |
| `zero_hp_target` | Only holds on a creature at 0 HP, and leaves it stable | Spare the Dying |
| `flat_heal` | Heals a fixed value (plus an amount per level) and ends conditions | Heal (70, +10 per level; ends Blinded and Deafened) |
| `temp_hp` | The targets gain temporary hit points: a die rolled (`dice`, in the app or typed with `pool_sum`) plus `amount`, and `amount_per_level` more for each level above. Not healing; temporary HP do not stack, so a target keeps the larger | False Life (1d4 + 4, +5 per level) |
| `max_hp` | The targets' maximum and current HP both rise by `amount` (plus `amount_per_level`). The bonus is kept (`character_vitals.hit_points_max_bonus` for a player character, `combatants.hp_max_bonus` for an NPC or creature) until the master ends it (`EndCombatEffect`; for a player's character a long rest also clears it). Two casts keep the stronger bonus; a character at 0 HP gets up with the new current HP and its death saves reset; an NPC or creature at 0 stays down; the undo puts bonus, HP and maximum back. No temporary HP. `SpellEffectResult.gain` says `MAXIMUM` or `CURRENT` to everyone who sees the line; `hit_points_after` and `hit_points_max_after` go to the master and the target's player | Aid (5, +5 per level; up to three creatures) |
| `ignores_cover` | No effect on HP; the spell's saving throw gets no cover bonus | Sacred Flame |
| `half_on_miss` | No effect on HP; a spell attack that misses still opens a pending damage of half the first damage (`pending.half`, rounded down when rolled), `openSplash` | Acid Arrow |
| `revive` | Brings a dead character back (see [Death and revival](death-and-revival.md)) | Revivify |
| `summon` | Creatures that join the group (see [Creatures](creatures.md#casting-summons)) | Find Familiar, Animate Dead, Conjure Animals |

The arithmetic is pure, in `rules/combat/hpspells.go` (`ResolvePool`, `ResolveThreshold`, `ResolveZeroHP`, `ResolveFlatHeal`): ties keep the targets' order and the limit holds with HP exactly equal to N.
In `play`, `combat_spells_hp.go` reads the real HP and applies the result: the condition through the same field `SetCombatantConditions` writes; "death" defeats an NPC (0 HP) and takes a player character to 0 HP with three death-save failures, for the master to confirm (`ConfirmDeath`, RN-03); a character at 0 HP under Spare the Dying becomes stable.
A pool's condition is a lasting effect of `combat_effects.json` (`applies: "pool"`, one for each creature, `combat_spells_pool.go`): Sleep lasts a minute and ends on the creature that takes damage (`ends_on_damage`), Color Spray until the start of the caster's next turn.
Who the spell does not touch is `combat.PoolSkip` (undead, the charm immune and Fey Ancestry for Sleep; those who cannot see for Color Spray); the master reads why, and the creature's player reads Fey Ancestry.
The pool's total is rolled on the server (`roll_in_app`) or typed (`pool_sum`) and follows the campaign's dice mode (RN-18).
The cast event stores, per target, the HP before, what was affected and what the undo needs.
A druid in a beast form has the beast's hit points for these spells: Sleep and the Power Words judge the beast's pool, and Power Word Kill takes the beast to 0 (the form ends, nothing carries over).
A spell reads its target's creature type only through `typeOfTarget` and `creatureTypeOf` (`combat_spells_type.go`).
The spells that change with the type are the one table `spellTypeRules` in `rules/combat`.
Command is in it: no effect on an undead alone.
Vicious Mockery is in it: no effect on a target that cannot hear.
`cannotHear` reads a stored deafened and the zone of a Silence.
`SpellTypeRule` stops the save before the roll.
A spell outside the table has no type rule.
Regenerate is outside it, and a fight refuses it for its casting time.

**What the result says.** For the catalog spells that change a roll or a number ([Lasting effects](lasting-effects.md#the-spells-that-change-a-roll-or-a-number)), `SpellTargetResult.effect_text_pt` and `OutsideCastTarget.effect_text_pt` hold one line of Portuguese for each target the effect took hold of (`effecttext.CastLineOf`, with the catalog's numbers at the cast's slot).
The master, the caster's player and the target's player read it; the combat log names the spell and no number.
A spell cast on a weapon (Magic Weapon) takes `weapon_key`, in a combat and outside one.

**Who receives what (RN-20).** `SpellCast` and `CombatLogSpell` carry typed fields; the app never reads text but the line above.
`effect_kind`, `effect_condition_key` and, per target, `SpellEffectResult.outcome` go to everyone who sees the line; `pool_roll` only to the master and the caster's player; `effect_threshold` and per target `reason`, `hit_points_before`, `pool_order` and `pool_left` only to the master; `healed` to the master and the target's player (on an NPC the amount would tell how many HP were missing).
A heal appears in the log with the recovered amount only for the master and the target; others receive the roll.

## Casting outside combat

`CastingService` (`casting.proto`) casts spells between fights.
The rules are in `rules/casting.go`, `rules/combat/outside.go` and `healing.go`; `play` (`casting*.go`) holds the state, takes the open session's row lock like every write, and publishes after `COMMIT`.
`characters` reads the sheet for it (`castingoutside.go`: the spells the character can cast and Mage Armor's armor class) and hands the answer over through `link` types.
One row of `spell_casts` is one casting, from start to end, and the rows of a session are also its log.
Armor or a shield without proficiency refuses the cast before anything else (`CastingBlocked`, `ARMOR_NOT_PROFICIENT`), at the start and at the end of a long casting, and `GetCastOptions.armor_not_proficient` says it so the screen lists no spell.

```mermaid
stateDiagram-v2
    [*] --> casting : takes minutes or hours, or a ritual
    [*] --> active : cast at once, and it lasts
    [*] --> ended : cast at once, instantaneous
    casting --> active : ConfirmCastTimePassed, it lasts
    casting --> ended : ConfirmCastTimePassed, instantaneous
    casting --> failed : AbandonCast or concentration broken
    active --> ended : EndActiveSpell, concentration, rest, caster gone
    ended --> [*]
    failed --> [*]
```

| Call | Who may | Typed refusals (`CastingBlocked.reason`, `failed_precondition`) |
| --- | --- | --- |
| `GetCastOptions` | The character's player; the master for any character with a full sheet | None of its own: lists each spell with its reason (`NO_SLOT`) and `in_combat` |
| `CastSpellOutsideCombat` | The character's player; the master for any, an NPC with a full sheet included | `IN_COMBAT`, `CAST_IN_PROGRESS`, `NO_SLOT`, `TARGET_WEARS_ARMOR`, `TARGET_OUT_OF_REACH`, `CLASS_CANNOT_RITUAL`, `NOT_A_RITUAL`, `NO_USES` |
| `ConfirmCastTimePassed` | The master only | `CAST_NOT_GOING`, `NO_SLOT`, `IN_COMBAT` |
| `AbandonCast` | The caster's player; the master | None. A cast that is not going again changes nothing |
| `EndActiveSpell` | The caster's player; the master | `CAST_NOT_ACTIVE` (still being cast: use `AbandonCast`) |
| `ListSpellCasts` | Campaign members, each reading what RN-10 and RN-20 allow | None |

Every call also answers `NO_OPEN_SESSION`, `unauthenticated` and `not_found` for a campaign the caller is not in.
The slot, targets and dice are checked by the server alone: `invalid_argument` covers a spell that is not the caster's, a slot that does not fit, a ritual with a slot and a missing roll.

- **Granted spells.** A spell a `granted_spell` effect gives ([Table content](../rules-table-content.md#granted-spells)) is one more way to cast it: `GetCastOptions` lists each grant on the spell (`CastingSpell.grants`: source, uses left, ability, attack bonus and DC), and a spell the character has from a grant alone is listed too.
  `granted_by` names the grant: the cast takes no slot (a slot only when the grant has `also_with_slot`, and then no use), spends one use of the grant's resource unless it is `at_will` (`NO_USES` when none is left), and reads the spell with the grant's casting ability.
  A table feature's summon with no use left is the exception: it takes a `slot` without `also_with_slot` when the entry's `slot_min_level` lets one pay ([Creatures](creatures.md)), and outside a combat `GetCastOptions` then gives the grant `ready` while such a slot is free.
  A cast with no slot has the grant's `cast_level` (`CastingGrant.cast_level`, `SpellGrantOption.cast_level`), the spell's own level when the grant sets none: the dice, the healing and the targets the spell scales with follow it.
  A cast with a slot has the slot's level, except a feature's summon paid with one, which keeps the level a use gives.
  In a combat the dice of a cast through a grant are those at its `cast_level`, rolled in the app or physically.
  Outside a combat the server rolls and heals at the `cast_level`.
  The cast sheet shows the dice of the level it casts at: the slot's, else the grant's `cast_level`, else the spell's own.
  `CastingSpell.dice_by_level` holds the dice of each level from the spell's own to 9th, a cantrip's own only, and is empty when the cast rolls none.
  The server checks a typed sum against the dice of the level cast.
  `roll_dice` is the dice at the spell's own level.
  The undo of a cast through a grant gives back no slot, unless the slot paid a feature's summon: then the slot goes back and no use.
  A retried cast answers with the area at the cast level.
  `SpellTargets` lists one entry per enabled cast option of a spell, in the order of the options.
  The entry of a grant is the n-th entry of its spell key, n being the place of the grant among the enabled options of that key.
  It lists `max_targets`, the darts and the area at the grant's cast level, and a client counts `targets_per_level` from that level.
  The outside cast row has `slot_level` 0 for a cast with no slot, and the slot's level when a slot was spent.
  A ritual-only grant takes `as_ritual`.
  The use is spent when the cast starts, also for a long casting; a slot that pays a feature's summon is spent then too.
  The cast keeps the source of the grant it started through (`spell_casts.grant_source`), and the end of a long casting reads that grant again from the sheet: its cast level and its numbers.
  If that grant is no longer on the sheet, the end is refused and the casting stays open; the player can abandon it.
  Abandoning a long casting through a grant gives back nothing: the use, or the slot that paid a feature's summon, stays spent.
  In a combat the same grant is a turn option (`SpellOption.grant`) and `CastSpellRequest.granted_by` picks it; the undo gives the use back.
- **One cast, two steps when it takes time.** An action, bonus action or reaction takes effect at once.
  A spell of a minute or more, and every ritual (casting time plus 10 minutes, no slot, no higher level: SRD 5.1 "Rituals"), starts in `casting`: nothing is spent and the caster concentrates on the casting from the start.
  The master says the time has passed and calls `ConfirmCastTimePassed`, which spends the slot and applies the effect (a feature's summon was paid at the start).
  The app keeps no clock.
  If the concentration breaks, the cast fails (`interrupted`) and no slot is spent.
  The unique partial indexes make it a fact of the table: one `casting` row and one concentrating row per caster.
  Casting a second concentration spell ends the first and the creatures it summoned (`ended_cast_ids`, `dismissed_creature_ids`).
  A spell taken out of the prepared list, or by the master out of the known spells or the grimoire, meanwhile does not stop the end of the caster's own casting (a slot or a ritual, no grant): it is read with `link.Declaring`, and everything else is checked then.
  A spell no class of the sheet could cast any more is refused.
- **Rituals follow the class.** `rules/casting.go` allows a ritual to a bard (spells known), a cleric or druid (prepared) and a wizard (the spellbook).
  The warlock's Pact of the Chain casts Find Familiar that way without knowing it.
  The Book of Ancient Secrets adds the two spells picked in its choice.
  Those carry `CharacterSpell.FromBook`: known, not prepared, outside the class's numbers.
  The warlock spells known with the ritual tag carry `CharacterSpell.WarlockList`.
  That is the character's warlock list, the patron's expanded list included.
  `Derived.SpellStanding` is the one place that answers it: the cast menu, the cast plan and `GetSummonOptions` read it, so a slot cast of a book spell is refused as not the caster's.
- **A combat that starts does not cancel a long cast.** The combatant carries the concentration (`spell_casts.carried_encounter_id`, given back when the combat ends), the caster spends the action each turn, and the cast can be confirmed only outside combat (`IN_COMBAT`).
  While carried, the cast's `concentrating` is set only for a reader who reads the name of the combatant's concentration.
  The list asks with the combat's own viewer: a combatant the reader does not see on the fog map sets nothing.
  `combatants.mage_armor_ac` copies Mage Armor's armor class when a combat starts or the character joins.

What the server applies when the spell takes effect:

| Spell kind | Effect |
| --- | --- |
| Mending on a creature | The entry's `mending_dice`, read when the cast is finished, with no modifier; the creature's hit points go up to its maximum (below) |
| Healing | One roll for the whole cast (server roll or typed sum, RN-18), the slot's level and casting modifier, up to each target's maximum; the Life Domain adds Disciple of Life, Blessed Healer and Supreme Healing |
| False Life | Temporary hit points; the larger value stays |
| Mage Armor | Base AC 13 + Dexterity for a target with no armor; a target in armor is refused (`TARGET_WEARS_ARMOR`). Ending the spell takes it back |
| Summons | The same creatures as `CastSummon`, with the same concentration rule |
| Aid | The maximum and the current HP of each player character it reaches rise by the spell's amount for the slot (`maxHPTargets`, through the same `raiseCharacterMaxHP` as in a combat); a character at 0 HP gets up. Casts of Aid do not add: the stronger bonus applies. Ending the cast, a long rest or an interrupted cast gives the bonus back (`takeBackMaxHP`): the maximum falls to the strongest Aid still on the target, and the current HP lose only what is above it, never the last one |
| Anything else | Recorded in the log; the master narrates |

**Mending on the caster's creatures.** `GetCastOptions` adds one `CastingTarget` with `creature_id` per living creature of the caster whose entry has `mending_dice`, when the caster has Mending, with `disabled_reason_pt` on a full one.
`CastSpellOutsideCombatRequest.target_creature_ids` takes at most one of them, with no character: more, a character too or another spell is `invalid_argument`; an unknown creature, one that is not the caster's, not living or with no dice is the same `not_found`; a full one is `failed_precondition`.
The casting keeps the creature's id and name in `spell_casts.targets` (`castrow.Target`); the events keep the id alone.
`ConfirmCastTimePassed` reads the creature again: gone or full, the cast takes no dice and ends as one with no creature, with the caster narrated, for every reader; else the dice are asked, and the hit points are written under the session's lock (`WriteBackCreatures`), as the master's correction is.
The cast's creature, dice, roll and amount are read by the master and the caster's player alone (`castrow.ViewCreature`); while it is being cast they also read `dice_count` and `dice_sides`, unless the creature is full by then.
Anyone else reads what a Mending with no creature shows: no dice, and after it ends the caster narrated (`castrow.Read`).
The creature's owner gets `creatures_changed`.

An NPC has no hit points or slots outside combat, so a cast on an NPC changes nothing about it and an NPC caster spends no slot.
Reach is measured on the session's current map, 5 ft a square.
Touch is 5 ft and a ranged spell its distance.
A Self spell with a `reach_ft` reaches that far.
Where the map does not give the distance, the player marks a target beyond reach (`beyond_reach_ids`) and a marked target is refused with `TARGET_OUT_OF_REACH`, except a later target of a spell whose other targets are measured from the first (Chain Lightning); the measured distance wins where it is known.
The spell's `range_extra_ft` is added to the distance.
A spell whose other targets hang off the first, such as Chain Lightning, holds only the first to the distance.
Without a map, grid or token, only a target the player marked is refused; otherwise the master judges (`TARGET_OUT_OF_REACH` carries `missing_ft` where the distance is known).
Outside a combat the master's target beyond the reach on the map is warned (`SPELL_RANGE`) when the cast starts; with no distance known the master is not warned.
A player's spell that is not an area is also refused for total cover between the two spaces; the master's is warned (`TOTAL_COVER`), measured on the map's walls.
The refusal is `EncounterBlocked` `TARGET_COVER_TOTAL`, as in a combat (`casting_cover.go`, `checkCover`).
Cover is measured with `CoverBetween` on the terrain the player knows of the map (`maps.CombatSight(...).KnownTerrain`; the whole map without the fog), so a wall the player has not seen never refuses.
The sight is read before the transaction (`writeOutside`), as a combat does, and read again when the session's map changed meanwhile.
The cast sheet marks such a target not in range with the reason `play/reach.Behind`, the master's measured on the map's walls.
The caster's player reads `TOTAL_COVER` among the rules the cast lists only when the cover is total on the terrain that player knows.
The options' reach hint reads the spell's data (`link.Spell`) for a Self or ranged spell, one roster read each, and never shuts out a legal pick.

**How a lasting spell ends.** The master or the caster ends it (`EndActiveSpell`, `dismissed`), the caster's concentration moves on or stops (`concentration`), the caster is gone (`caster_gone`), or a rest covers the whole duration: a short rest is 1 hour, a long rest 8 hours.
Durations are game time, never the wall clock.
`endSpellsAtRest` is the seam the master's rest calls.
After damage outside combat, the master's HP correction returns the DC (10 or half the damage) in `AdjustCharacterVitalsResponse.concentration_dc` and `concentration_cast_id`; 0 HP ends the concentration.
The same correction of a character who is a combatant of the open combat, taken to 0 HP, ends the combatant's concentration with the end a damage to 0 HP has (`stopConcentrating`: the spell's effects and creatures, and the log line); it writes no pending damage and no save, and it is nothing for an undo to take back. The same end follows an NPC the master takes to 0 HP with `AdjustCombatantHitPoints`, and that adjustment's undo gives the concentration back.

**Who sees what (RN-10, RN-20).** The master reads every cast.
A player names an NPC on the stage by its place on it (`StageNpc.id`), never by the character id, in the targets they send and in everything they read.
A cast by an NPC that is not on the stage is stored with `secret = true`, read by the master only.
Every cast keeps the audience of its scene (`spell_casts.audience`): the players in the scene when it was made and, for a long casting, also the ones in it when it finished; a scene counts only while it is open.
A cast made with no scene open, or one open to the whole table, keeps none.
A long casting that finishes with no scene open keeps its list as it is, and one that finishes with the scene open to the whole table keeps none (`castrow.AtCast`, `castrow.AtFinish`).
A cast by or on an NPC is read, in the list, the log and the hint, by that audience and by the caster's own player, who reads no NPC target when out of it; one that keeps none follows the scene open now (`castrow.Outside`).
A player who comes into the scene later does not get the earlier casts, and one taken out keeps the ones they were in the audience of.
What a cast did to a target (`effect`, `amount`, `extra_hit_points`, HP before and after, armor class) goes only to the master and the target's player; everyone else reads the dice and the spell, but for Mending on a creature above (`TestAHealingCastShowsItsEffectOnlyToTheTargetAndTheMaster`).
The stream hint is `spell_casts_changed` (contentless); the caster and player targets also get `vitals_changed`.
One function works out who hears it (`casting_hint.go`), after the commit, for every road that changes a cast: casting, finishing, interrupting and ending a spell, a new concentration, a rest, an ended effect, a correction of hit points, donning armor and a combat that starts or ends.
The transaction notes the rows it changed, next to the query that changes them (`closeCast` for a cast that ends, and every insert, change or delete of a row of `character_effects`, but the clock of a Wild Shape form and the base armor class worked out again after a gear change, which only the vitals hint tells), and each stream gets at most one hint for a write.
Game time and a rest also note that they counted down or ended a Bardic Inspiration die held outside a combat, which everyone hears, as when a die is given or spent.
The master always hears it.
A player hears it when they may read one of those casts (never a secret one, nor one by an NPC hidden on the stage; everyone for a cast with no NPC; else its audience and the caster's own player) or one of the effects on characters that changed: a hidden effect or an NPC's is the master's alone, one for its owner is also that character's player's, one for everyone on a player's character is everyone's (`playerReadsCharacterEffect`).
The keyed event of giving an effect, ending one and moving game time keeps who was told, in characters and never users (`castrow.Told`), so the retry of the key tells the same.
When the audience cannot be read, on the retry of a key that does not keep the casts and on the retry of such an event that keeps nobody, the master alone hears it; a consumable and giving a Bardic Inspiration die tell the table.
The history gets `spell_cast_outside`, `spell_cast_started`, `spell_cast_finished`, `spell_cast_interrupted` and `spell_cast_ended`, with ids and numbers only.

**In the app.** The session page holds `casting-panel` (the caster's "Conjurar", the cast going on, the spells that last with "Encerrar", the log; for the master the queue with "Concluir conjuração", a note that outside a combat there is no clock, and "Conjurar como NPC") and `cast-out-sheet` (the spell, the way, the slot, the targets, the dice).
The panel reads `ListSpellCasts` again on each `spell_casts_changed` and on every `ready`.
Targets and reach come from `GetCastOptions`; the app holds no range, ritual or target-count rule.
Ending a concentration, or casting one over another, asks first in an alert dialog whose focus starts on "Cancelar".
A summoning spell asks for no target in `cast-out-sheet`: it opens the creature sheet (`SummonSheet`).

Tests: `go test -run 'TestCastingOutside|TestRN10_CastingOutside' ./internal/play/`.
