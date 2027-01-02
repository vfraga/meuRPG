# Spell zones

The areas that Spirit Guardians, Moonbeam, Cloudkill, Web, Grease, Entangle, Fog Cloud, Darkness, Stinking Cloud, Silence, Spike Growth, Wall of Fire and Flaming Sphere keep on the map (RN-37).
The code is `zones_*.go` in `backend/internal/play`; the rules are in [Rules](../../product/rules.md#rn-37-areas-that-spells-keep-on-the-map).

## The model

A zone is a row of `spell_zones` ([data](../../data/combat.md#spell_zones)): the combat, the caster (`owner_id`), the spell, the squares it covers now, and what a trigger needs (the save and the damage as the cast made them).
It is not a lasting effect (RN-22).
A lasting effect belongs to one target and has its own clock; a zone has no single target and carries geometry.
Its life has three points, each a single call: the cast makes it (`createZone`), the end of a concentration ends it (`endZonesOf`, called by `endConcentrationEffects`, so every way a concentration ends reaches it, `stopConcentrating` and `endConcentrationAtZero` included), and the start of the caster's turn deletes it when its round is out (`endZonesOutOfTime`).
The foreign keys delete it with the combat or the caster.

An area that ends with its concentration is marked (`ended_at`), not deleted, and every read of the live areas (`listZones`, `GetSpellZone`, the sight of `mapseam.go`) leaves it out in its SQL: it covers nothing, catches nobody, hides nothing and answers as an area that does not exist.
The change keeps the ids in its event (`ended_zones`, sent to nobody) and the ids of the "ended" lines (`ended_lines`).
The undo clears the mark (`endedZonesBack`), after it has given the concentrations back and only for a caster that concentrates on the area's spell again, so the area returns with its squares, end round and hit marks, and the fog looks again (`zonesMoved`).
The saving throws the area was asking when it ended are closed and are not opened again by the undo.

`zonedef.Defs` (`play/zonedef`) is the table of the thirteen spells: kind (damage, restrain, prone, open, retch, spikes or wall), shape and size (`growsFt` is what a slot above the spell's level adds to the radius, `SizeAt`), how the cast places it (`AreaPlacement`), how it moves, how far from it a creature is near it (`NearFt`), the save, when it catches (`OnEnter`, `OnStart`, `OnCast`, `OnTurnEnd`), the effect a restraint puts on a creature (`RestrainKey`), whether the area lets go of who leaves it (`LetsGo`, Web alone), whether it spares the caster's side, whether the cast still hits the creatures inside, and what it does to sight (`Sight`: none, cloud or dark).
Another spell with a lingering area is another row, plus its entry in the catalogue of lasting effects if it also puts an effect on its targets.
`zonedef.AsZone` is the spell laid out as its zone at a slot level: it sets `Spell.ZoneLaid` and the zone's size; `zonedef.LaidFor` is that for a cast, and in a combat without a map also marks the spell an area.
`zonedef.PlacementOf`, `zonedef.AreaOf` and the area fields of the turn options read the row of a laid spell first, so the preview, the cast and the options lay the area out as the zone does.
A cube is centred on its point (`Area.FromPoint`, an even side puts the extra square on the larger side).

## The table's own spell

A table spell with `TableSpell.zone` (`rules/v1/table_content.proto`: a trigger and `follows_caster`) keeps its area through the same code. `rules` checks it in `checkSpellZone` (`overlay_spell.go`: refusals at `zone`, `zone.trigger` and `zone.follows_caster`, one sentence each) and keeps it as `Content.SpellZone`; `characters` fills `link.Spell.Zone`; `zonedef.OfSpell` returns the SRD row or the zone of the table spell's rule, one `zonedef.Def` value either way. A table zone's definition is kept in the row (`spell_zones.def`, JSON, migration 00268) so that it outlives an edit of the spell; an SRD zone keeps none, its row of `zonedef.Defs` is the truth. The trigger is `OnEnter` and `OnStart` of the definition, read by `zone.asks`. A table zone has the shape, size, save, damage and time of the spell; with no save the damage is the offered roll (`catchWithoutSave`).

## The cast

On a map a zone is laid only when the request chooses a point (`origin`): `placeArea` then takes `zonedef.LaidFor`, which makes `zonedef.PlacementOf` and `zonedef.AreaOf` read the zone's own layout (a cube at a distance, Spirit Guardians around the caster, whose point only says the cast lays the zone). Without a point the cast is the spell with its targets and effects, and no zone. On a map, a spell that its own data place at a point (`zonedef.PlacementOf` gives `POINT` without the zone's layout) is refused without one.
On a map, Wall of Fire is refused without one too: it lays a wall, so `wallFor` asks for `wall` and `origin`.
Flaming Sphere is accepted without one: its own data give it no area, only its zone does.
`PreviewSpellArea` and the drawing of the cast read the same flag.
On a map, `GetTurnOptions` offers each zone spell laid out at the level it lists, so the options say how the cast with a point places it.

`castFlow.affect` hands a placed cast of a zone spell to `affectZone`.
Moonbeam, Spirit Guardians and Cloudkill hit nobody at the cast.
Grease and Entangle catch the creatures standing in the area once the zone exists (`catchWhoIsInside`, reason `zone_cast`).
Fog Cloud, Darkness and Silence (`zonedef.open`) catch nobody.
Stinking Cloud (`zonedef.Retch`) catches at the start of a turn only.
Spike Growth (`zonedef.Spikes`) catches nobody at the cast.
Wall of Fire (`zonedef.Wall`) catches the creatures inside the wall at the cast.
Flaming Sphere catches nobody at the cast (see [The sphere](#the-sphere)).
Web runs `hitTarget` and `applyLastingSpell`, so the creatures inside get the web's effect.
`createZone` keeps `plan.origin` and `plan.kept()` (the squares `planArea` worked out, walls included, or the ones near a sphere), or without a map the listed creatures as `members`, with the caster's DC, the damage at the cast's slot level and the end round (`SpellEffectRounds`).
The cast's event records every creature a catch at the cast caught, whatever its save: `made.Hits` holds one `castHit` for each, with the save of an NPC the server rolled at once (none for a creature whose save waits), and the conditions a player's character had before for Grease.
The restraint of an NPC is in the cast's `Lasting.Effects`.
So the hidden-creature reveal and the cast's line treat a creature that passed like one that failed.
The answer of a player's character (`settleZoneSave`) puts the fall or the restraint on the creature after the cast's event is written.
The undo of the cast puts it all back: the conditions from the recorded `castHit`, the restraint from the effects of the cast's group (`groupEffectsBack`), and it closes the questions the zone opened (`closeCastZoneWindows`).
The `spell_zone_triggered` lines of the cast and the `lasting_effect_saved` line of an answer to it never close the undo chain (`chainCastZoneCatch`).
The cast's event keeps its place (`placed`, `area_col`, `area_row`).
The cast's `cast_id` is on the zone.
The undo of the cast deletes the zone with that id (`castZonesBack`).

### The sphere

Flaming Sphere (`NearFt` 5) covers one square and asks the creatures that end their turn near it (`OnTurnEnd`, reason `zone_end`) and the one it is rolled into (reason `zone_ram`); nobody is spared, the caster included.

- **Near on a map.** The near squares are the square of the sphere and the ones around it that no wall cuts off (`Def.NearSquares`, `Terrain.OpenArea`), worked out when the sphere is put there. The row's `squares` keeps them, since a row is read without the map: `setSquares` reads them into `zone.reach` and covers the origin alone (`Def.Covered`); `zone.laid` is what the row keeps, and what a move's undo saves. `zone.near` and `endsOn` read `reach`.
- **The cast.** The point must be a free square (`areaPlan.takeFreeSquare`), on the map the caller knows: a cast of any area at a point is refused only for what its preview refuses (`planShown`), and the creatures Careful, Heightened and Sculpt name are asked of the preview's plan, while the real area decides who is reached. When the square of the real map is held by a creature the eyes see, the sphere lands on the last free square before it on the line from the caster, or on the caster's own when there is none (`areaPlan.offTheHeld`). A creature that the caster's player sees on it (the master's eyes for their own creature) refuses the cast and the preview with `SQUARE_OCCUPIED` and `combatant_ids`, for the master too. One they do not see leaves the square reading as free: the cast lands there, and the preview does not list it. A defeated creature holds nothing, and a point inside a wall the master picks is `invalid_argument`. The cast has no targets.
- **The preview.** `near_squares` are worked out on the map the viewer knows, and `targets` are the creatures on them that the viewer sees, one behind the master's total cover mark included (the end of its turn asks it); no cover is told (`cover_counts` is false).
- **The view.** `near_ids` by `seenAmong`; `near_squares` whole for the master and the caster's player, cut to the squares another player sees. `SpellTargets.near_ft` says 5.
- **Moving on a map.** `MoveSpellZone` rolls it with a bonus action in a straight line from its square to the one picked, at most 30 feet to the picked square. The arithmetic is `play/zonemove` (`Area.Roll`): `grid.Line`, stopped on the last square before a wall or a closed door (a corner between two walls is shut). A creature on the picked square is rammed: it saves at once (`ramInto`, reason `zone_ram`, hit mark `"<round>:<current combatant>:ram"`, so the end of the same turn still asks), and the sphere stops on the last square of the line before it that no creature the mover sees stands on, which may be the square it is on. The squares of creatures that who moves it does not see count as free: such a creature on the picked square is hit, the sphere goes onto its square, and the question about it is the quiet one. Creatures on the way are not hit. The eyes are the caster's player's, also when the master acts for them. A mount and its rider on the picked square are both hit.
  The master's move of the card has no range, no cost and no wall, rams the same way, and hits again one already rammed on the turn.
  The picked square is refused only as the caller's map says (`Area.Free`: off the map, or drawn as a wall, a secret door included); a wall they do not know stops the sphere.
- **Moving without a map.** The call names the creature hit (`rammed_id`, one the mover sees, else `not_found`), or none; `combatant_ids` is `invalid_argument`. The list becomes that creature, near, or empty.
- **The preview.** `PreviewSpellZoneMove` answers where the move would stop (`origin`, `squares`, `near_squares`, `distance_ft`, `missing_ft`, `stopped_by_wall`, `rammed_id`) from the walls the caller knows and the creatures who moves it sees; `rammed_id` is told only when the caller sees the creature. It writes nothing, and a combat without a map has none.

A creature of more than one square is read by its whole space (`zonemove.Stander.At`, a rider's is its mount's when who moves the area sees the mount): the sphere stops on no square of a creature the caster's player sees, rams the one whose space holds the picked square, and asks it one save. A cast of the sphere takes no square of such a space, and `near`, the catches and the preview read any square of it.

### Without a grid

A combat without a map (`isTheatre`) has no point to choose: every cast of a zone spell lays its zone, a readied or reaction cast included.
The row keeps `squares` `[]`, origin 0,0 and `members` (`zonedef.Members`, migration 00392; NULL on a map), the listed targets, each `inside`; the second group, `near`, is a wall's burning side, which the master's edit alone writes, or who is near Flaming Sphere (`Def.HasNear`), which has that group alone: the creatures the cast lists are near, and one an edit lists as `inside` is kept `near` (`Def.Grouped`).
`LaidFor` marks the spell an area, so no number of targets and no self-only rule refuses the list, and `aimAtCaster` adds nobody.
`affectZone` and `catchWhoIsInside` run as on a map.
A hidden creature the master lists stays hidden (the table rule on areas that hit hidden creatures is not asked), and the players read the line of the cast without it (`sealListed`).

`zone.inside` answers "is it in the area": the member list without a map, any square of the creature's space on one. The view, Silence and the start of a turn ask `zone.holds`, which wants the whole space in a zone with `Wholly`.
A member that is no combatant of the fight is in no loop, so it does not count.
The start and the end of a turn and the end of a zone work by that answer (`catchesAtEnd` takes `near` too).
Nothing steps, follows or drifts, and a zone with sight (fog, darkness) sets no `zonesMoved`.
Spirit Guardians' half speed is read, not stored: `withZoneSlow` halves `EffectSpeedPct` once, for a member the zone does not spare, on the combatants the view, `SpendMovement` and `StandUp` read; no `slowInZone` effect is added.
Spike Growth is charged by the spend (`spikesOnSpend`): the dice times the whole 5 ft of its distance, for the mover and its rider, none for a jump or a creature in the air.
The line of that damage is written after the move's and never closes the undo chain: the undo of the spend takes the damage still to roll away with it, as on a map ([A damage that waits](#a-damage-that-waits)).

**The master's edit** (`SetSpellZoneMembers`, `zones_members.go`) is a keyed `write` of kind `spell_zone_members_set`, the master's alone, for a running combat without a map (on a map `THEATRE_ONLY`).
The request carries the whole new list and `seen`, the list the master read: a `seen` that is not the zone's list of standing combatants now, or a listed creature that is not in the fight, is `ZONE_MEMBERS_CHANGED` (the second with `combatant_ids`) and writes nothing.
`zonedef.Resolve` drops a listed creature the zone spares now and refuses to add one.
A defeated member is not in the list read, so it stays.
`relist` writes the list and catches who entered it (`catchByID` with `zone_enter` and the mark of the turn that runs), so the quiet question of a creature the players do not see is the one of a map; a creature that goes `near` is asked nothing, and one taken out keeps what holds it, unless the area lets go of who leaves it (below).
The answer says what each was brought (`zonedef.Outcome`), kept in the event (`zone_members`) for a retry.
Its log line (`ZONE_MEMBERS_SET` with `zone_members`) is the master's alone.
The players get the hint only when the caster and a standing creature that came, went or changed group are seen by them (`playersReadTheChange`); else the master alone, and the event is `Secret`. Who reads a creature the edit lets go is told either way (`publishReaders`), also of a secret edit and of its undo.

**The caster's move** without a map is `MoveSpellZone` with `combatant_ids` in place of `origin` (either one in the other kind of combat is `invalid_argument`), for the caster or the master with `by_caster`; the master's move without it is refused, since the edit is the master's way.
The turn, the action and its warning are as on a map, and no range is measured.
The caller lists among the creatures they see, the master acting for a player's character among the ones that player sees; another ID is `not_found`, as an unknown one.
The list replaces the zone's (a member the caller does not see is out of it, and nothing says so) and only who was not inside is caught.

## When a zone looks

| Where | What it does |
| --- | --- |
| `zonesAfterSteps` (`zones_hooks.go`) | Called with the creatures that changed square: `moveInTx` (the mover and the creature it dragged; this also covers the master's move and a placement), `castFlow.teleport` (Misty Step's landing, `combat_teleport.go`), `pusher.enterZones` (a push by a cast or by the Open Hand technique) and the shove outcome (`shovePushes`). A mount and a dismount step the rider too (`rideWrite`), with the squares it took before the ride and after it. A step has where the creature stood and the squares it went through (the straight line for a walk, only the end for a jump or a placement; a walk, a push and a shove also say they travelled). The creature takes all the squares of its size, a rider those of its mount, and is in a zone when any of them is. A zone catches a step that comes into it: the creature has a square inside where it had none. Spike Growth counts the steps of the straight line from where it stood to where it landed on which it has a square inside; a mount or a dismount is one step, counted when the rider has a square inside after it |
| `zonesAtTurnStart` | Called at the end of `startOfTurnEffects`: ends the zones whose round is out, moves the zones that drift, then catches every creature that starts its turn inside |
| `zonesAtTurnEnd` | Called when a member's part of the turn ends (`closeTurnPart`), right before the saves of the effects open: both questions are then open together, in no order. It catches the creature that a zone asking at the end of the turn holds (`catchesAtEnd`): in Grease, in reach of a Wall of Fire or near a Flaming Sphere, and without a map one listed in either group. Its hit mark is `"<round>:<current combatant>:end"`, so the entry and the end of one turn each ask once |
| `followCaster` | Part of `zonesAfterSteps`: when the creature that moved owns a zone centred on it, the zone is placed on its squares and the creatures the new area covers and the old one did not are caught as if they had come in |
| `relayZones` | A creature whose side of squares changes where it stands (Wild Shape starts or ends, or is undone) has its following zones, and its rider's, laid again in the same transaction; a form of the same size lays nothing. Who a start of a form newly covers is caught; an end and an undo catch nobody |

The undo of a move or of a push puts the creature back, with what the areas did because of it ([Undo](undo.md#what-an-area-did-because-of-an-action)).
A shove has no undo.
Every undo lays the zones that follow a caster again where the caster is back, and catches nobody.

The creatures a zone lists to the screens (`occupantsFor`) are the ones inside as the zone asks it: Silence and Stinking Cloud list only who has every square inside, the other zones who has any.

## Catching a creature

`catchZone` (`zones_trigger.go`) is the whole of it, in this order:

1. The checks: the creature is on the map, or the combat has none, and standing; it is not spared (Spirit Guardians leaves the caster and the caster's `side` alone); the zone has not caught it on this turn (`hit_marks`, below). A restraining zone also skips a creature the spell holds or asks a save of already (`heldByZone`). The cast's catch has its own mark (`"<mark>:cast"`), so a creature caught at the cast is asked again if it leaves and comes back on that turn.
   The save a held effect asks at the start of a turn (the web) is not a catch, so its mark is written by its result: `resolveSave` marks the creature in the zones of that cast that let go (`markZones`) when the save is answered and not skipped, by any of the roads of `RollEffectSave` (a held d20 included, once finished). The undo of the answer takes that mark back.
2. The turn is written first: `hit_marks[creature] = "<round>:<current combatant>"`, the first of the group on turn when the turn starts. At a turn start the mark is built from the turn that starts; in the middle of a change it is built from the encounter's current turn. While the turn of an initiative group goes on, `current_combatant_id` passes to the next member when the first one ends its part or leaves the fight: the write that does it (`SetEncounterState`, `same_turn_of`) renames the marks of that turn in every area of the combat, the `:cast`, `:end` and `:ram` ones included, so the turn keeps one name from its start to its end. A turn that starts renames nothing.
3. The saving throw: `zoneSave` calls `spellSave` with a `link.Spell` made of the zone's save, so it is the cast's save (modes, auto-fail, Lucky, effect dice).
4. The effect: `dealZoneDamage` rolls the dice and halves them on a pass, applies the target's resistances, immunities and vulnerabilities through `settleDamage` (the reader of an attack's damage, `settleLanding`: the target's own, the lasting effects' and Silence's thunder), and inserts an effect pending damage (`InsertEffectPendingDamage`, `effect_source_key` the spell), with the steps kept (`pending_damages.steps`) when any applied, so the master reads them in the pending damage (a hidden effect's step shows its name to the master alone, RN-10); landed by `landDamage` (an NPC or creature takes it, a character's waits for the master); `afterDamage` then opens the concentration save as for any damage. A restraining zone instead adds its `RestrainKey` effect on a failure (`restrainInZone`: `effect:web-restrained`, `effect:entangle-restrained`; both are broken by a Strength check), and a prone zone gives `condition:prone` (`knockProne`), which lasts until the creature stands up.
5. One event, `spell_zone_triggered`, with a `lastingEvent` (change `saved` or `failed`, reason `zone_enter`, `zone_start`, `zone_cast`, `zone_end`, `zone_move` or `zone_ram`, the roll, the DC and the damage).

The events a zone leaves (`spell_zone_triggered`, `spell_zone_moved`, and the `lasting_effect_ended` of a zone that timed out) are held on the change (`combatTx.zoneOut`) and written by `record` right after the change's own event, so the log reads the move and then what it brought.
They are registered as effect lines in `logHandlers` and `effectLogKinds`; `COMBAT_LOG_EFFECT_CHANGE_ZONE_MOVED` is the change of a zone that moved.
None of the three is undoable by itself: the drift and the end close the undo chain.
A move by hand is a `spell_zone_moved` that keeps what its undo puts back, and [the undo](undo.md#what-can-be-undone) takes it back with its catches.
A catch goes back with the action that carried the creature in ([the undo](undo.md#what-an-area-did-because-of-an-action)).
The catch of a turn's start or end does not.
A catch that asks no save goes with the movement that opened it ([A damage that waits](#a-damage-that-waits)).

## A damage that waits

A zone that asks no save opens a pending damage and writes its line before the roll (`catchWithoutSave`).
The [mark of a move](attacks-and-damage.md#the-mark-of-a-move) opens its damage the same way (`openWaitingDamage`).
The damage of a mark on a creature the caster's player does not see has no attacker: only the master lists and rolls it.
The line is `spell_zone_triggered` with change `damage` and the pending damage in the event (`zoneDamageLine`).
The log sets `CombatLogEffect.awaits_roll` on it until the damage is rolled.
Whoever rolls the caster's damage may roll it on anyone's turn.
It holds no turn but the caster's own, where it is asked before the turn ends, as any open damage is.
The roll and the "Aplicar" land in the same line (`byPending`), as an attack's do.
The line reads the amount an attack's line gives the same reader, and nothing else of the damage (`awaitedDamage`).
A line whose event has no pending damage never waits.
The line of a zone's saving throw has the damage of that save.
The master and the damaged character's own player read the amount it takes, as it stands while it waits and then as applied.
Every other player reads it as rolled (RN-20).
A damage discarded before it landed sets `CombatLogEffect.discarded` instead, never with `awaits_roll`.
Its `amount` is what an attack's discarded damage gives the same reader, and 0 when it was never rolled.
The app says "12 de dano perfurante descartado" or "o dano foi descartado".
[Discarding](#discarding-a-damage-that-waits) lists the ways it happens.
The undo of a movement (a move, a mount, a dismount, a cast that pushes or teleports, or the push or pull of a feature's answer) takes these damages away with the rest of what the area did.
It deletes the pending damage, the line and the zone's mark on the creature.
A damage already rolled or applied is undone first, as the newer action.
A catch at the start or the end of a turn goes back with the end of that turn ([The end of a turn](undo.md#the-end-of-a-turn)), after its roll.
None of the SRD's zones deals a damage with no save at the start of a turn; a table spell's may (`zonedef.OfSpell`).

### Discarding a damage that waits

- The master's `DiscardPendingDamage`. Its undo gives the line back as it was, waiting or with its amount.
- The end of the caster's own turn with `discard_pending_damage`.
- A character's creature sent away from the sheet: `discardDamageOf`, before its combatant goes.
- The end of the fight: `closeEncounter` calls the same function for every open damage, attacks included.
- A conjured creature that the end of a concentration takes out keeps its row, so nothing is written.
  Nobody can roll a damage on it, and the line reads discarded while it is dismissed (`awaitedDamage`).
  It holds nobody's turn, the master's `EndTurn` included, and does not keep its attacker in the fight.
- `RemoveCombatant` cannot: it refuses a combatant while a damage names it, or a creature that leaves with it (`mayLeave`), unless the damage is on a dismissed target.

## Moving a zone

- Spirit Guardians follows its caster (`followCaster`).
- Cloudkill drifts at the start of its caster's turn (`driftZones`): `moving.PlanPush` from the caster's stored square, `zonedef.DriftFt` (10) long, so it stops at a wall; a cloud on the caster's own square stays.
- Moonbeam and Flaming Sphere are moved by hand with `MoveSpellZone` (`zones_move.go`), a keyed `write` of kind `spell_zone_moved` (without a map, [who is listed](#without-a-grid)); the sphere rolls and rams ([The sphere](#the-sphere)). `PreviewSpellZoneMove` answers for both.
  The picked square of either is refused only as the caller's map says (`Area.Free`), the preview's and the move's alike; the master and `by_caster` read the real map.
  A beam picked onto a square that turns out blocked is taken and spent, and stands on the last square of `grid.Line` to it that nothing blocks; a wall the line only crosses stops nothing; the master's move of the card spends nothing and goes onto the square. The creatures the new area reaches are caught by `relocate`, the same step that follows and drifts.
  The sphere stops on the way, at a wall the caller does not know too; `relocate` catches nobody for it, and `ramInto` asks the creature it hits.
  A wall is not moved (`failed_precondition`): the master ends it and the spell is cast again.
  A zone the caller does not read is `not_found`, as one that does not exist.
- A player's move is the caster's: they must play the caster, on the caster's turn (`mustActNow`), and the cost of the zone's `Movement` (action or bonus action) is spent.
  It reaches `MoveRangeFt` of the zone's definition (60 for Moonbeam, 30 for Flaming Sphere) from the origin, else `TARGET_OUT_OF_REACH` with `missing_ft`.
- The master's move with `by_caster` is the same move, made for the caster.
  It needs the caster's turn too (`NOT_YOUR_TURN`), and a spent cost or the range are gone past with the master's warning (`SPELL_RANGE` with `missing_ft`), one confirmation for both.
- The master's move without `by_caster` goes to any square on any turn and spends nothing.
  A player's `by_caster` changes nothing, and a player's `confirmed_rules` are `permission_denied`.

## Zones that block sight

Fog Cloud, Stinking Cloud and Wall of Fire are clouds (`sightCloud`); Darkness is magical darkness (`zonedef.SightDark`).
The squares of these zones reach the fog through `CombatPositions` (`mapseam.go`, `sightZonesOn`): `Clouds` and `MagicDark`.
`vision.Scene.Clouds` and `MagicDark` are layers of the map's grid; the rules are in [Fog of war](../maps/fog.md#zones-that-block-sight).
The scene's cache key (`litKeyOf`) hashes both lists, so a zone with other squares is another scene.
No RPC or event of its own carries it: any change to the squares or the existence of a sight zone tells the fog and the master's light warning.
A hidden caster's cloud or wall still blocks sight.

## Stinking Cloud

A creature completely within the cloud at the start of its turn makes a Constitution save, and on a failure its action for the turn is spent (`retchOnTheTurn`).
A creature immune to poison damage or to the poisoned condition is not asked (`immuneToRetching`).
Nothing else counts: no rule reads the creature's type, because the SRD data has none for this.
The text a player reads when asked is in `apiwords.ZoneSave`.

## Silence

Silence (`zonedef.open`, `Silences`) asks nobody and the cast hits nobody; the zone is a sphere of 20 feet that does not spread around corners.
Its three effects are read where they matter, from the zones of the combat; none is stored on a creature.
"Entirely inside" is every square of the creature that is on the map being in the sphere.
Silence and Stinking Cloud ask it this way (`zonedef.Def.Wholly`, read by `zone.holds`); every other zone takes a creature with any square inside.
`occupiedSquares` (`zones_silence.go`) says which squares those are; a rider's are its mount's.
Without a map, `zone.holds` says whether the creature is listed.
`silencedBy` says a combatant is entirely inside any Silence of the combat.

- **Verbal gate.** `castFlow.checkSilence` runs right after `pickSlot`, before anything is spent.
  A caster entirely inside a Silence who casts a spell with `Spell.Verbal` gets `failed_precondition`.
  The text names no spell, so it tells a player nothing of a hidden caster's Silence.
  Revivify has its own cast and `revivifyWrite` asks `refuseMuted` too.
  A reactor inside a Silence is offered no Shield, Hellish Rebuke or Feather Fall (`kit.muted`, `slotsFor`).
  A spell with only somatic or material components is cast as usual.
- **Thunder.** `modifiersOf` (the steps of a damage, `combat_parts.go`) adds an immunity step to thunder damage.
  The step names no source, so it tells a player nothing of a hidden caster's Silence.
  `settleDamage` (the damage of zones, effects, traps and reactions, `combat_landing.go`) goes through the same modifiers, so a target inside is immune to thunder there too.
  Both read the zones when the damage lands, so a creature pushed in or out by the same cast counts where it stands then.
- **Deafened.** The condition is derived, not stored: `loadEncounter` gives the combatants inside a Silence the `condition:deafened` key (`withSilenceDeaf`), so every read of the combat shows it and nothing is written.
  Vicious Mockery's check of a target that cannot hear (`cannotHear`) reads the zone too, and a stored `condition:deafened`.
  It ends with the step out or with the zone, and it stays while another Silence covers the creature.
  A deafness a creature already has from another source is left as it is.
  `deafened` is an owner-only condition (`ownerOnlyConditions`): only the master and the creature's player read it.
  A `condition:deafened` the master adds by hand to a creature inside a Silence is dropped (`withoutDerivedDeaf`) and is not kept for when the creature leaves.
  The rules that read the stored condition (a bard's cut of the reaction, the hearing of the Channel Divinity, the hearing flags of the combatant's options) do not see the derived one.
- Sound that passes through the sphere, and objects inside it, are not ruled.
- Whether Subtle Spell lets a caster cast a verbal spell inside a Silence is the master's to rule: the engine has no component model for it, so the app refuses the cast.

## Spike Growth

Spike Growth (`zonedef.Spikes`) is a cylinder of 20 feet of radius at a point, difficult terrain, concentration up to 10 minutes (100 rounds).
It asks no saving throw and the cast hits nobody.
A creature that travels takes 2d4 piercing damage for every step on which it has a square inside (`spikeCatch`); a mount or a dismount is one step.
The damage is a pending damage awaiting its roll, with the caster as attacker, rolled by whoever rolls the caster's damage (`catchWithoutSave`).
A move of several squares is one pending damage with the dice multiplied by the steps inside.
Only a movement that crosses squares counts: a walk, a push, a shove and the drag of a grappled creature (`zoneStep.Travels`), and a mount or a dismount (`zoneStep.Ride`).
The dragged creature is hurt for the squares it travels, and its grappler for its own.
A creature in the air takes no Spike Growth damage; one that comes down takes it once for the landing, when a square of its space is in it (`moving.Step.Lands`), and for a rider the areas read whether its mount is in the air (`carrierOf`).
A rider takes what its mount enters, a hidden mount's landing included, as with a walk of the mount.
A jump, a teleport and the master's placement cross no square, so they hurt nobody.
A jump from the air, a placement or forced move that says `WALK` to a creature in the air, and a Misty Step off a mount in the air bring it down, and it takes the square it comes down on.
It spares nobody, the caster included.
It is not once for each turn: the creature is hurt again on every move, so it has no hit mark.
A creature that starts inside, or is put inside, is hurt only when it moves.
The zone shows to every player.
The Perception check that lets a creature see the camouflaged ground is not ruled; the master rules who noticed it.

## Wall of Fire

Wall of Fire (`zonedef.Wall`, `zones_wall.go`, with the wall and its geometry in `play/wall`) is a wall of fire laid from a point, concentration up to 1 minute (10 rounds).
The caster says the wall in `CastSpellRequest.wall` and `PreviewSpellAreaRequest.wall` (`SpellWall`), with the point in `origin`.

- **The request.** A straight wall has a `direction` (one of the eight) and the side `LEFT` or `RIGHT`; a ring has no direction and the side `INNER` or `OUTER`.
  `length_ft` is the straight wall's length or the ring's diameter: 0 is the full size (60 feet, 20 feet), anything else a multiple of 5 up to it.
  A cast of the spell without `wall` is refused with `WALL_PLACEMENT_REQUIRED` before anything is spent.
  A malformed wall, or a wall sent for another spell, is `invalid_argument`.
- **The squares of a straight wall.** The wall starts on the point and takes one square at a time in its direction while the map's distance from the point, plus the square, is at most the length.
  The distance is the map's own (`grid.RangeFt`), so 60 feet are 12 squares along a row and 9 along a diagonal.
- **The squares of a ring.** The radius is half the diameter taken up to the next multiple of 5, and the ring is the squares at that distance from the point, which is not one of them.
  A diameter of 20 feet is 16 squares and a diameter of 10 feet is the 8 squares around the point.
- **The terrain.** A square off the map or a wall of the map is left out; a straight wall ends at the first such square, and a ring is cut by the line of effect from its point.
- **The damaging side.** The cast stores the wall in `spell_zones` (`wall_side`, `wall_dx`, `wall_dy`, `wall_length_ft`, migration 00311), and the zone keeps the squares the damage reaches (`reach`): the wall's own squares and the squares within 10 feet of one of them on the damaging side.
  For a wall that runs east the left side is north.
  For a ring the inner side is the squares closer to the point than the ring.
- **The cast.** The creatures in the wall's squares make a Dexterity save, the caster too, for 5d8 fire damage (one more d8 for each slot above the 4th), half on a pass.
  A player's character is asked as for any zone.
- **The hits after the cast.** They ask no save and are a pending damage rolled by whoever rolls the caster's damage (`catchWithoutSave`).
  A creature that ends its turn in reach of the damaging side, or inside the wall, takes the damage once for each wall.
  A creature that enters the wall's squares takes it too, as a separate hit: entering and ending the turn inside are two hits.
  Entering twice on a turn is one hit.
  The marks of the cast, the entry and the end of a turn are different (`:cast`, none, `:end`), so a caster standing in its own wall is asked at the cast and hit at the end of its turn.
  A defeated creature is not hit.
- **Sight and movement.** The wall is a cloud (`sightCloud`): its squares block sight as Fog Cloud's do (see above).
  It does not block movement.
- **The turn options.** The spell is listed like any other: the cast sheet's "Onde fica" step sends `wall`.
  The server never sends `DISABLED_REASON_CODE_WALL_PLACEMENT_REQUIRED`; the value stays on the wire.
- **The burning side.** `SpellZone.wall_side` and `burning_squares` tell it: the squares the damage reaches that are not the wall's own (`burning`).
  The master reads all of them and a player the ones they see now.
  `PreviewSpellAreaResponse.burning_squares` and `length_ft` tell the caster the same for the wall they are laying.
- **Privacy.** A hidden caster's wall is the master's alone: no player reads its squares.
  The pending damage of a hit names the caster only to the master and the caster's own player.

### The web: "Onde fica"

The web knows a spell lays a wall by its catalog key, `spell:wall-of-fire`, named once in `WALL_SPELL_KEY` (`core/combat/spell-wall.ts`); the turn options give it only `AreaPlacement.POINT`, as for Moonbeam.
`AreaFlow` takes that flag and keeps the wall as a signal (`wall`, a `WallChoice`: shape, direction, length in feet, side), a line to the east at 60 feet with no side picked (`WallSide.UNSPECIFIED`).
The server refuses a wall without a side, so until one is picked the preview is asked with a provisional side (`askable`: LEFT or INNER), whose burning squares the map does not draw, and the step is not `ready`: the cast is never sent without a side.
Turning the wall (`reorient`, a drag or the pad) takes the picked side back, because LEFT and RIGHT would swap their sense on the screen.
`AreaFlow.stops` compares the squares of the answer with the open-floor count of a straight wall (`stopsText`, the map's distance as the server counts it, 9 squares for 60 feet along a diagonal); a ring is not compared.
Every change of the wall, and every placed start, asks `PreviewSpellArea` again with the wall; only the answer of the latest ask counts.
The cast sends the same wall in `CastExtras.wall`, and the cast's key follows it.
The cast sheet and the master's dialog show the step "Onde fica" (`app-wall-controls`, `shared/area-picker/wall-controls.ts`):
- The shape is a group of two radios, "Linha reta" and "Anel", above the map.
- A line has a direction pad of eight labelled buttons ("Para o nordeste") in a group named with the current way ("Direção da muralha: leste"), beside the drag on the map; a ring has no direction.
- The length of a line is a stepper of 1,5 m (one square, 5 feet) from 1,5 m to 18 m.
- A ring has two sizes, 3 m and 6 m across (10 and 20 feet), because the server rounds the radius up to 5 feet, so 5 and 10 feet are one ring and 15 and 20 feet another.
- The side is a group of two radios named by where the side lies on the screen (`sideChoices`): for a wall that runs (dx, dy) the left side lies toward (dy, -dx), so an east wall has "Acima" and "Abaixo"; a ring has "Dentro" and "Fora".
- "Calculando onde a muralha fica…" (hourglass) shows while the preview is on its way, and the stop warning shows in the same live region.
- The note of the side names the dice of the slot (`damageDice`).

The map (`app-area-map` with `wall`) draws only what the server answered: `squares` as bricks and `burningSquares` as arrows with a dashed edge, through the same zone layer and looks as a laid zone.
The first square of a line, or the centre of a ring, is a square outlined in the accent colour, named "Começo" or "Centro" in the legend.
A press on a square and a release on another sets the start and the direction (`WallDrag`), and the reader of the screen hears the direction; a tap only sets the start.
The start stays on the placed square when the mouse passes over another, and the last wall stays drawn until the next answer arrives.
The map takes the focus when the sheet opens with `preventScroll`, so the steps and the slot row above it stay in view.
The map keeps `touch-action: none`, so a finger on the map does not scroll the sheet; the hint says "Ou use as setas abaixo" for the direction pad.
The cast sheet's footer is pinned under the scrolling body with "Cancelar" and "Próximo: quem está nela" side by side, and the list step, "2 Quem está nela", follows as for any area.
`app-area-step` takes `all` (`WALL_STEPS`) to show both steps in a row, the current one being the heading that takes the focus.
A ring has a card under its controls (`wallSummary`, `core/combat/wall-summary.ts`): "Anel de 6 m · 16 quadrados" from `squares` and `length_ft` of the preview, and "Na muralha agora: Kobold 2 (teste de Destreza)." from its `targets`, so it names only the creatures the caller sees.
The card is not drawn while a newer preview is on its way, and a straight wall has none (its note counts the squares).
The master's dialog has the same button text and no card; it lists who is inside in its second column.

## What a zone does in an attack and a reaction

A cloud or a Darkness keeps one creature from seeing another, in attacks and reactions, on a map with fog and on one without.

- **On a fog map** the zones' squares are in the scene, so the map's own sight counts them ([Fog of war](../maps/fog.md#zones-that-block-sight)).
- **Without fog,** `eyes.hazed` (`combat_unseen.go`) builds a `sight.Haze` from the combat's zones (`hazeOf`), once for each read of the combat. A cloud between or over the two is in the way; a Darkness covers who stands in it and hides nothing beyond it, as on a fog map. Painted light, the base light and walls count for nothing.
- **What the player is told.** `eyes.hazed` builds a second haze from the zones a player reads (`readsZone`, as they are sent). The mode counts every zone; what the player expects counts only the zones they read (`eyes.lostToShown`, `expectedSight`), so a hidden caster's cloud or Darkness reads "Outra fonte" ([Attacks and damage](attacks-and-damage.md#roll-modes)).
- **The pair.** `eyes.pair` (`combat_sight.go`) asks what the attacker and the target perceive of each other, and `modeFacts.unseenSides` turns it into the unseen attacker and unseen target sources, between creatures of opposite sides.
- **Reactions.** `reactorSees` asks `perceives`, so a reactor that cannot see the mover or the caster gets no opportunity attack, Counterspell or reaction to damage. An opportunity attack the master offers by hand asks no light, cloud or Darkness (`eyes.byHand`).

## The save question, the end and the other effects

- **The question.** A zone with a save that catches a player's character (`Kind == kindPlayer`), or an NPC with Legendary Resistance and a use left (`asksTheSave`, `zones_trigger.go`), opens an `EFFECT_SAVE` reaction window with `windowTrigger.Zone` (`askZoneSave`, `zones_save.go`); the answer is `RollEffectSave`, which loads the zone in `loadZoneSave` and settles it in `settleZoneSave` (damage halved on a pass, or the web's restraint) through the same `applyZone` an NPC's catch uses.
  The prompt (`zoneSavePrompt`) carries `zone_id`, `zone_reason`, the damage type and the half, and the DC only for the master, the caster's player and, with the table rule `show_save_dc` on, the player whose creature rolls the save (`saveDCFor`).
  The windows of one creature on one turn share a group (`zoneWindowGroup`), so the existing order rule applies, and `openOne` lists a player the first only.
  A zone that ends closes its windows (`closeZoneWindows`), except a quiet one that does not restrain.
- **Who leaves.** An area with `LetsGo` holds only who is in it. `releaseLeavers` (`zones_hooks.go`) takes every creature that is outside by the area's own test (`inside`, any square of its space, or the list without a map) after a change, ends the rows of the casting on it in one call with the reason `left_area`, and closes the saving throws it waits on.
  A save closed before its result takes the creature's mark of the turn with it.
  A save with a result, of a catch or of the start of the turn, keeps it: leaving and coming back on the turn asks nothing.
  It is one place: `settleRest` (`combat_write.go`), beside the rule of the grapples (`pruneHolds`), so it judges where a change left the creatures, by whatever road (a walk, a push, a teleport, a mount removed, an opportunity attack that puts the mover back, a list edited).
  A held action that is replayed is a change with its own event, so `writeAmbient` runs it too, and the undo of that event puts back what ended.
  An area whose owner leaves the fight, Entangle's too, lets go of everyone it holds and closes its saves, the quiet ones too (`releaseArea`); it writes no line of its own.
  A move that springs a trap has its own event before the firing's, so `fireAll` runs it before it fires, and the move's undo puts back what ended.
  A change of the vitals made outside the combat's write (`settleAndTell`) runs it through `settleRest` and keeps nothing to undo, like the rest of what it ends.
  A move that only crosses such an area is not caught at all (`catchByID` catches only who is inside): no save, no line, no mark of the turn.
  A walk that would cross one ends on its first square instead (`stopAtWebs`), when the area would ask the mover or its rider now.
  A creature that one change takes out and back in stays held.
  Coming back later is being caught as any creature that comes in, at most once on a turn.
  The end triggers nothing that follows an end by burning or by a save.
  The change keeps the rows, the lines and the closed windows (`ClosedWindows`), so its undo puts them back and takes the lines.
  The line of each creature is read by the master and by that creature's player alone (RN-10).
- **An NPC with Legendary Resistance.** The zone asks its save of the master, not of a player: the window is the master's alone, and the master answers it with the roll and may name the trait ([Creatures](creatures.md#legendary-resistance)).
  When the zone's owner is a player's character whose player does not see the creature at the catch, or the owner is an NPC and the creature is hidden, the window holds nothing: no wait, no refusal and no hint to a player.
  On a map with fog, `unseenBy` reads the sight again inside the transaction, from the squares as the change leaves them.
  It keeps the zone as it was at the catch (`windowTrigger.ZoneRow`), so its answer lands the damage, the fall or the lost action after the area ended; the lost action only in the round of the catch while the turn is the initiative group's that was on turn (`windowTrigger.TurnGroup`).
  A restraint is held by the area, and its window closes with it.
  The undo of the cast closes every window of the cast.
  Under the rule that reveals hidden creatures hit by an area, a creature caught at the cast appears when the master answers (`revealCaught`), as an ordinary reveal, and the undo of the cast hides it again.
  Otherwise the wait for it follows the rule of a saving throw's wait ([Reactions](reactions.md), `tellsWait`).
  The cast's own line lists no save for that creature, as for a player's character, and the line of the save follows the answer.
  An NPC without the trait, or with no use left, is rolled at once.
  A zone's save counts the spell as magic: advantages against magic apply, as for any save against a spell.
- **No save.** A zone whose row has no save ability inserts a pending damage awaiting its roll with the caster as attacker (`catchWithoutSave`), rolled and applied by the paths of any damage.
- **Ending.** `endZonesOf` writes an `ended` line for each zone (reason `concentration` or `concentration_replaced`), the clock writes `duration`, `EndSpellZone` (master only) writes `ended_by_master`. They are written at once, not held, because a concentration also ends outside the changes that flush the zone lines.
- **Speed and terrain.** A zone with `Slows` adds `effect:spirit-guardians-slowed` (speed 50%, until the end of the creature's turn) when it catches a creature on a map; without one the membership slows (`withZoneSlow`, above). A zone with `Difficult` is added to a layer of its own in `terrainOf` (`withZoneTerrain`), so the map's `Difficult` layer is untouched: `ZoneAir` for one that fills its volume (`FillsAir`, Web) and `ZoneDifficult` for one on the ground (Grease, Entangle, Spike Growth). `Terrain.DifficultFor` reads them all: a flier pays only `ZoneAir`, and a mover with `Mover.IgnoresMapDifficult` (the `ignore_difficult_terrain` flag, set by `moverWith`) skips the map's layer and still pays for a zone's.

## The view and the privacy

`Encounter.zones` is built by `encounterData.zonesView` from the zones read with the combat (`loadEncounter`).
`occupant_ids` and `near_ids` come from one filter (`seenAmong`): standing creatures the viewer sees.
`spared_ids` (who the zone spares) and `caught_ids` (who it asked on the turn that runs) are the master's alone.
A zone without a map has no squares and no origin.
A player gets the zones of casters they `sees` (not hidden, not in the dark of a fog map); the master gets all, with `SPELL_ZONE_VISIBILITY_MASTER_ONLY` on the zones of hidden casters.
`rounds_left` is the round the zone ends at, minus the current round, 0 for a zone with no round count.
The hint of a hidden caster's area goes to the master alone: its move, its end by the master (`publishZoneHint`) and the undo of its move or edit (`publishUndone`). Who reads a creature that an edit lets go, or that such an undo changes, is told as well (`publishReaders`).
When it ends with the concentration that held it, the players whose creature stood in it are told too ([Combat](combat.md#who-sees-what-rn-10-rn-20)).
The event of a catch is `Secret` for a hidden caster or a hidden creature, and its actor is the caster and its target the creature, so the log's own rule hides it from a player who does not see either (RN-10); the DC is the master's, and the target's player's with `show_save_dc` on (`effectLogRoll`).
The master and the caster's own player also read `catches` (when the zone catches: `enter`, `start`, `turn_end`, `travel`) and, for a zone moved by hand, `move_range_ft`, `move_offered` and `move_blocked`.
`move_offered` is true on the caster's turn alone, and `move_blocked` says the cost is spent; no other player gets any of these.
A player gets the numbers (`save_*`, damage, `notes`, `moves_per_turn_ft`, `rounds_left`) only for a zone of their own character; for another they get `details_hidden` and the name, shape, squares, concentration and the occupants they see. On a fog map a player reads the squares of a zone only where they see now (`onlySeen`, `zones_view.go`), never the squares they remember: a zone with none left is not sent, and the origin is one of the squares they read.
A zone that blocks sight has no square the fog counts as seen, so its face counts: a square of it that touches a square the player sees now (`faces`).
The answer of a zone half in sight is the same as a zone whose squares are all the ones they see: no flag and no count says there is more.
A straight wall seen by its end tells the length of the squares read, and no side until a burning square is in sight.
The caster's own player and the master read the whole zone, and a map without the fog sends it whole.

## Tests

`zones_leave_test.go` is Web letting go of who leaves, `zones_silence_test.go` (Silence: the gate, the immunity, the deafened state, the overlap and the hidden caster), `zones_grease_test.go` (Grease: the shape, the cast, entering, the end of the turn, the end of the zone and the undo; Entangle: the shape, the cast only, the end with the concentration and the undo) and `zones_test.go` (Spirit Guardians, Moonbeam, Cloudkill, Web, the push, the forced move, the undo, the player's character, the permissions and the retry) and `zones_hidden_test.go` (the viewer matrix for a hidden caster, a revealed one and a hidden creature, and the stream hint), `zones_spikes_test.go` (Spike Growth: the area, the damage for every square, what counts as movement), `zones_open_damage_test.go` (a damage that waits: who rolls it, the log line, the undo) and `zones_wall_test.go` with `play/wall/wall_test.go` (Wall of Fire: the geometry, the request, the cast, the later hits, the fog, the placement in the turn options and the refusal of a cast without a wall); `internal/leaktest` classifies `MoveSpellZone`; `zones_sphere_test.go`, `zones_sphere_more_test.go`, `zones_sphere_move_test.go`, `zones_sphere_ram_test.go` and `zones_sphere_near_test.go` with `zonedef/sphere_test.go`, `zonemove/roll_test.go`, `leaktest/mapzones_sphere_test.go` and `leaktest/mapzones_sphere_move_test.go` are Flaming Sphere's.
`internal/leaktest` reads the map as a player (`mapzones_test.go`): a Darkness takes a creature off a darkvision player's map while a Devil's Sight player and the master keep it, a hidden caster's Fog Cloud or Wall of Fire reaches no player but the unseen squares, a revealed caster's wall reaches a player only where they see (the master reads the burning side behind it), the damage a hidden caster's wall leaves names no caster to a player, a hidden caster's Silence deafens in the view of the master and the creature's own player alone, and a cloud that ends leaves nothing new in the streams.
The grid cube is in `rules/grid/area_test.go`.

## The web

The zones ride on `Encounter.zones`: a change arrives as the usual `encounter_changed` hint (the master alone when the caster is hidden, and also who reads a creature an edit lets go) and the combat is read again, so a refresh carries them too and nothing else is wired.
A cast sends the point as `origin`; for a spell the turn options give with `keeps_area` and placement `CASTER`, `AreaFlow` sends the caster's own square, in the preview and in the cast.
`core/combat/zones.ts` turns each `SpellZone` into a `ZoneView` (label, detail pieces, rounds left, concentration, occupants, the "Só você vê" flag, `canMove`, `canEnd`); a zone with `details_hidden` reads name, area, caster, concentration and occupants only, even if a field slipped through, and the client never fills what the server left out.
`zone-move.ts` holds `zoneMovePreview`, which draws the open-floor squares with `sphereSquares` (no wall cuts the preview, the server cuts the area on commit) and measures against the range it is given, always the zone's `move_range_ft`.
`zone-move-row.ts` makes the turn's rows from the zones with `move_offered` cast by the combatant on screen; the words of each spell are a table there, and `move_blocked` turns a row off.
The card's line for the caster's player is `ZoneView.moveHint`, written when the viewer is not the master and `move_range_ft` is above 0 (the server sends it to the caster's player and the master alone).
`MoveSpellZone` and `EndSpellZone` are in `CombatCastCalls`, one idempotency key per request kept across retries and renewed after success; `zone-errors.ts` words their refusals.
The log lines for `ZONE_MOVED`, the `zone_enter`, `zone_start`, `zone_cast`, `zone_end`, `zone_move` and `zone_ram` catches and the end reasons are in `combat-log-effects.ts`.

### The map, the panel and the end

- **Map layer.** `shared/combat-map/zone-layer` (`app-zone-layer`) is projected into `app-combat-map` by `app-combat-map-card`, the way the area overlay is, so it follows the map's zoom and crop and sits under the tokens.
  It draws each `ZoneView.squares` with `cellsPath` and `outlinePath`.
  A wall's `ZoneView.burningSquares` (the server's `burning_squares`, already limited to what the viewer may read) is a layer of its own.
  `core/combat/zone-pattern.ts` gives every catalog spell a look of its own.
  A look is a drawing class (vertical, horizontal and diagonal lines, dots, waves, triangles, rings, asterisks, squares, crosses, light dots, bricks, arrows, teeth), a tint of the map's tokens and a veil.
  The veil says what the zone does to sight: 38% white for the first six and for Silence and Spike Growth, 72% white for Fog Cloud and Stinking Cloud, 80% ink for Darkness, 72% garnet for the wall and the sphere.
  The burning side is its own layer: garnet arrows, dashed outline.
  The sphere's `ZoneView.nearSquares` are one light veil under every zone's fill, and a dashed outline around them and its own square drawn with the outlines; its badge takes the corner of that box, and the legend names them.
  `arrowTurn` turns the arrows from the server's `wall_side`.
  A straight wall runs from its origin to its farthest square, and the arrows point to its left or right, snapped to eight directions.
  A ring has one fixed axis for the whole pattern: its arrows point right for the outer side and left for the inner side, so they are not radial.
  On a ring the dashed edge and the legend's "Lado que queima" carry the side.
  A wall whose way is unknown (one visible square, or only the origin) gets the dashed edge and no arrows.
  Only a spell the table defined, or one the app does not know, takes a hash of its key.
  The hash lands only on the looks flagged `hashable`, so it never gives a spell a veil that hides sight.
  The map's tokens do not follow the theme, so a look reads the same in both.
  Where zones lie over each other, each shared square is cut on its diagonal (`zone-overlap.ts`).
  The older zone's pattern fills the upper left triangle, the newer one's the lower right, and both outlines stay.
  A zone's own fill leaves those shared squares out, so only the triangles paint them.
  A square that three zones cover shows its two newest.
  No name floats on the map: each zone carries its letter in a white corner diamond (`ZoneView.letter`).
  The letters follow the viewer's list in the server's order, oldest first, so when a zone ends the later ones move up.
  The master's list also holds the zones of hidden casters, so a zone's letter can differ between the master and a player.
  The live region says which zones took another letter.
  The burning side takes the wall's letter and has no badge of its own.
  `zone-badge.ts` places each badge in a corner of its zone's box (inside the corner square only when a square is at least as wide as the badge), then along the edges when the corners are taken, and keeps every badge inside the map, and apart where there is room.
  The badge's size, inset and border come from constants in `zone-badge.ts` that the layer and the legend's diamond both read as CSS variables.
  The legend (`zoneLegend`) and the list show the same letter in a diamond (`app-zone-letter`, read as "Zona A") beside the name, the caster and the concentration.
  A burning side that is a master-only wall's is master-only in the legend too.
  The master's calls (Darkness against a light spell, Fog Cloud's wind, Stinking Cloud's breathing, what Flaming Sphere sets on fire and its light, Moonbeam's shapechangers and dim light, Web's fire and lack of support) are the `calls` keys on the zone def, sent as notes (`master_light`, `master_wind`, `master_breath`, `master_ignites`, `master_sphere_light`, `master_moonlight`, `master_webs`); `addDetails` sends the key to the master alone (the caster's player gets the other notes and no call; a leak row in `internal/leaktest` reads the raw body), `zoneView` turns each into a line of `calls`, and the app rules none of them.
  A cast that lays no zone (a cast on a map that chose no point, a cast outside a fight) has no card to say the call, so the spell's note says it instead: `ZONE_SPELL_NOTES` in `core/combat/spell-notes.ts`, in the cast's result, worded for both readers, and none for a cast that failed. A cast in a fight shows it under the master's line of the log too; for a cast outside a fight only the result of whoever cast shows it, as for every other spell's note.
  `SpellCast.zone_laid` and `CombatLogSpell.zone_laid` (the master's alone: false for anybody else means "not told") say the cast laid its area, from what its event holds (`zonedef.Laid`: the server placed the area, or kept it without a map, and the spell keeps a zone); they say what the cast did, so a zone that ends later does not change the line.
  The layer and its badges are `aria-hidden`; the panel is the accessible version.
  The move page's map does not draw zones.
- **Panel.** `pages/live-session/combat/zones-panel` (`app-zones-panel`) lists the zones: the master's column and the player's side column. Its live region (`zoneNotice`) compares the ids of the list with the last one it read. `details_hidden` cards render the name, the area and the caster only.
- **End.** The panel asks in place and emits `end`; `ZoneFlow` (`zone-flow.ts`, built in `combat-view-parts.ts`) calls `endSpellZone` under the screen's one-call-at-a-time rule (`calls.busy`) and words a refusal with `zoneEndError`.
- **Move.** Two ways in. The turn's row (`app-zone-move-rows`, projected above the tabs of `app-action-groups`, with a map and without one) emits `move` and `ZoneFlow.moveAsCaster` opens the sheet for the caster; "Mover" in the card's "Mais ações" menu emits `move` and `ZoneFlow.move` (only for a view with `canMove`, the master's) opens it as the master's own. Both go through `CombatSheets.moveZone`, which gives the sheet its `mover`: `player`, `actFor` (the master in "Agir por …") or `master`. `ZoneMoveSheet` (`pages/live-session/combat/zone-move`) is a bottom sheet on a phone and a dialog from a tablet up (`openSheet`); a scene without a battle map opens it for the caster's move in a combat without a map, with the list of `zoneMoveList` (`zone-move-list.ts`) in place of the map, and otherwise opens nothing and says so in the panel. On a map it holds the picked square and wraps `app-zone-move-map` (`shared/area-picker`): `app-combat-map` in `pickSquares` mode (click, arrows from the zone's origin, Enter) with two `app-area-overlay` layers, the current footprint dimmed and the new one from `zoneMovePreview`. Past `move_range_ft` a player's square is drawn refused with the `TARGET_OUT_OF_REACH` wording (`zoneOutOfReach`); for `actFor` it can be confirmed, as the area cast lets the master pick past a range, and for `master` there is no range. `player` and `master` call `moveSpellZone` as it is; `actFor` sends `by_caster` through `MasterWarning`, which asks once on a `MasterRuleWarning` and sends again with `confirmed_rules`. The sheet applies the encounter the server answers, closes on success and says `zoneMoveError` in place on a refusal. The master acting for a character sees the hidden creatures on this map, as in his other sheets.
- **Move of the sphere.** For `spell:flaming-sphere` on a map the sheet asks `previewSpellZoneMove` (not keyed; `by_caster` for `actFor`) at each pick, through `SphereMovePreview` (`core/combat`), which keeps the latest answer only; a square past the range for a player, or the sphere's own square, asks nothing. `sphereMoveView` (`sphere-move.ts`) turns the answer into the summary (`move-summary.ts`, which the laid area of a move uses too), the ally warning (`opposed`, never the caster) and whether the move can be sent; the map draws the answer's `origin` and `near_squares` (`near-overlay.ts`) and labels `rammed_id`'s square "bate". The server stays the judge: the move sends the picked square. Without a map the list names one creature or nobody (`sphereListSpec`) and the move sends `rammed_id` (`''` for nobody), which the idempotency key covers (`zone-move-target.ts`). Moonbeam's preview stays local.
- **Save prompt.** An `EFFECT_SAVE` window whose prompt has `zone_id` is the player's `EffectSaveSheet` (the same `RollEffectSave` path, dice modes and held-roll question as any effect save). `core/effects/zone-save.ts` words it: the title is the zone and its caster (found in `encounter.zones` by `zone_id`), the subtitle "Magia que ficou no mapa" and the reason (`zone_enter` "Você entrou na zona.", `zone_start` "A zona atingiu você no começo do seu turno."), then the ability, the failure from `damage_type_name_pt` and `half_on_save`, the bonus and the spell. The DC is written (", CD 14", and "contra CD 14" after the roll) only when the server sent `dc`; without it there is no number and no placeholder. A zone that restrains adds the static "Soltar-se gasta uma ação." The master's queue words the same window with the reason of the creature. The damage a zone with no save owes is a `PendingDamage` with no zone fields, so its card says "Zona de magia: <spell>" when the caster has a zone of that spell (`zoneLabel`).
