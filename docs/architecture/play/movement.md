# Movement

Movement, reach, jumping, cover, opportunity attacks and area spells placed on the map belong to `play`, which calls `rules/grid` and `rules/combat.JumpLimits` and does not redo the geometry (MR-034, RN-21; `combat_move.go`, `combat_cover.go`, `combat_opportunity.go`, `combat_area.go`).
The numbers combat needs from a sheet are copied to the combatant when it enters, like speed: side, size, the flying, swimming, climbing and burrowing speeds and jump limits.
The turn's movement is the flying speed in the air (`combatants.airborne`) and the walking one on the ground; a creature with neither (a shark, a spider on its web) moves on the better of its swim and climb speeds (`moving.Body.BestFt`).
The swim and climb speeds (`combatants.speed_swim_ft`, `speed_climb_ft`) lift the extra cost of the water and of a climbable surface, and the burrow speed (`speed_burrow_ft`) is carried and shown.
A Wild Shape form and a creature bring their own (`applyBody`).
A basic sheet with a `monster_key` the content knows brings the fly, swim, climb and burrow speeds of the stat block; its walking speed is the sheet's, but one that flies and whose stat block has no walking speed (a ghost, a swarm of bats) joins with 0 and never walks (`statBlockSpeeds`).
The NPC card lists those speeds from the combatant and the hover from the stat block.
The numbers it prints are `Combatant.speeds_now` (walk, fly, swim, climb and burrow as the Dash, the effects and the conditions leave them, 0 for a kind it has not; same audience as `speed_dft`), not the sheet's `speed_*_ft`; burrow is only shown, the grid does not spend it.
The first number it prints is `walk_dft`, which is also what its squares count; an NPC of the bestiary that neither walks nor flies (a shark) joins with its best speed as its own `speed_ft`, so that is its first number. A combatant whose own `speed_ft` is 0 reads 0 there if it flies, and `speed_dft`, the speed of the surface it stands on, if it does not.
What stays on the server (RN-20): the AC with cover never goes to a player.
Without a grid (theatre of the mind) none of this applies; see [Theatre of the mind](theatre.md).

```mermaid
flowchart LR
    Terr["TerrainSource (play interface)"] -->|"grid.Terrain: wall, rubble, cover"| Move
    Roster["CombatRoster: size, flying, jump limits"] -->|"copied on entry"| Comb["combatants"]
    Comb --> Move["MoveCombatant, GetMoveOptions"]
    Comb --> Cover["coverAgainst: reach and cover of each attack"]
    Move --> Grid["rules/grid: Move, Jump, Reach"]
    Cover --> Grid
```

## How movement works

| Piece | What it does |
| --- | --- |
| `TerrainSource` | `Terrain(ctx, campaign, map) (grid.Terrain, error)`, declared in `play`, implemented by `maps.Service` (`terrain.go`): the grid and the wall, difficult terrain, cover and door layers the master painted (doors as they are, the truth), read with the same `gridOf` and `loadLayers` as `GetMapLayers`. With no layer row it is open floor; a map of another campaign is `not_found`; light does not enter. `cmd/api` wires it with `play.Service.SetTerrain`; a nil source is open floor. The terrain only counts if its grid is the combat's: layers of another grid, or a deleted map, become open floor |
| `MoveCombatant` | A straight line from the combatant's square to the chosen one. The player pays the exact length in tenths of a foot (`grid.Terrain.Move`; a diagonal step is worth 7.1 ft) with terrain and creatures counted, limited by the movement left; past it, `TOO_FAR` with `missing_dft`. The master moves for free, except an NPC (a combatant no player owns) he drags on its own turn in a plain walk (no `forced`, no jump, no placement): that is planned like a player's on everything there is (`planNPCWalk`, `paysItsWay`), costs the line and the terrain, spends the NPC's movement, stops for walls, creatures and squares marked "Não dá para passar", and past the movement left it is `TOO_FAR`, so the app asks "Mover mesmo assim" and sends the same drag `forced`. A player's walk to the square the mover already stands on is refused unless it lands a creature in the air, and so is the master's legendary move; the master's other moves are let through (`INVALID_ARGUMENT`, "a move needs another square", like the jump to it): it travels nothing, so there is nothing to spend or log. A jump that a creature the player does not see holds at the landing is stopped at take-off: nothing is spent, the running start stays and the answer says `stopped_early`. `occupantsFor` builds each move's `grid.Occupants`: the other combatants on the map and alive, hostile when the side is the other, with the largest size of the square. The player plans with those they see; the real move runs `Terrain.MoveUntil` against everyone, stops before a hidden creature, charges the cost up to there and answers only `stopped_early`. A square occupied by someone they see is `SQUARE_OCCUPIED`; a hidden combatant does not block in the plan, so the error never reveals it. Closed doors the line crosses open, and a locked one stops it (see [Architecture](../maps/doors.md#doors)). A creature in the air (`airborne`) flies, without paying rubble, water or a climb. Swimming and climbing cost the SRD's extra (see the Swimming and climbing row). A sheet with the `move_through_larger` flag (Halfling Nimbleness; `Mover.ThroughLarger`, set by `moverWith`) also passes a hostile creature larger than its current size, and still cannot end there |
| `GetMoveOptions` | `Terrain.Reach` for the reachable squares and `Terrain.Move` for the refused ones within the circle, each with a reason (`WALL`, `ENEMY`, `OCCUPIED`, `TOO_COSTLY`). Only the player's own combatant on their turn, or anyone for the master. A walk warns who may provoke (`provokes_reactor_ids`, only reactors the asker sees) and marks known traps (`known_trap_point_id`, `known_trap_name`) |
| Jump | `MoveCombatant` with `jump`. Without a map the jump is `SpendMovement`'s ([theatre](theatre.md)). `LONG` uses `Terrain.Jump` (cost = length, no difficult terrain, no wall, no landing on a creature); `HIGH` spends the feet without moving. The limits come from `combat.JumpLimits` (stored on the combatant; standing still is half) and the running start from `combat.HasRunningStart` over `last_move_dft`, which sums consecutive moves on foot and is broken by an action, attack, spell or jump (`breakRun`; undo returns it). `GetTurnOptions` returns them (`TurnOptions.jumps`). Second-Story Work (Thief 3) adds the Dexterity modifier (feet, never below 0) to the running long jump only (`jump_long_bonus_dft`); Step of the Wind doubles every jump distance until the start of the monk's next turn (`combatants.jump_doubled`, cleared by `ResetCombatantTurn`, put back by the undo). `GetMoveOptions` with `jump = LONG` runs the same warning over the squares a long jump can land on. The `combatant_moved` event carries `jump`, `height_dft` and `landing_difficult`; the Acrobatics reminder is in the master's log only. A jump is on foot: the walking speed pays for it (the fly speed for a creature that cannot walk, or hovers) and it is charged its length, twice when it drags a creature at half speed; what is left once it lands is at the speed of the surface of the landing square, as the counter reads it afterwards, and each square of the jump's options carries that as `left_after_dft` (the app never sums it). A grappler's `LONG` jump carries the grappled creature (`dragAlong`, `moving.JumpDragSquare`; see [contests](contests.md)). The carried creature crosses no square, as the jumper crosses none: it takes no Spike Growth damage and enters the areas of the square it is set down on |
| Side and size | `combatants.side` (`party` or `enemy`) and `size`. Player characters and their creatures are `party`, NPCs `enemy`; the master switches an NPC with `SetCombatantSide`. Size comes from the race (the `Catalog`), `BasicSheet.size` (no value: Medium) or the creature's sheet (`CreatureByKey`). Every combatant occupies one square, Large or not |
| Reach | `grid.RangeFt`: the squares between centres rounded down, times 5 ft. A diagonal neighbour is 5 ft away |
| Speed and movement left | The turn has one counter of what was spent (`movement_used_dft`) and a speed for each surface (`speedsOf`, `grid.Speeds`; SRD 5.1 "Using Different Speeds"). The floor's is `FloorDFt`: the flying speed in the air and the walking one on the ground, doubled after Dash, 0 under a condition that leaves no speed (grappled, restrained) or no movement (paralyzed, petrified, stunned, unconscious). The water's is the swim speed and the climbable surface's is the climb speed when the combatant has one, and the floor's otherwise (the surface then keeps its extra cost); the Dash, the effects and those conditions apply to each alike. A step is allowed while what was spent plus the line's cost up to it is within the speed of the surface it enters: after 20 ft on the floor, 20 ft more in the water is paid from the swim speed, and a step back onto the floor is held to the walking speed less all of that, and with nothing left the move ends. A swim speed below the walking speed is the limit in the water. `Terrain.Move`, `MoveUntil` and `Reach` share one step function (`lineCost`), so the options, the plan and the real move agree. The counter is the speed of the surface the combatant stands on: `Combatant.speed_dft` and `movement_left_dft`, and the lead of `GetMoveOptions`, say what is left at that speed (a swimmer on dry land reads its walking speed); for a creature that may walk or fly, `speed_dft` and `movement_left_dft` of the combatant and of `GetTurnOptions` are the most of the two (`moving.Body.MostSpeedAt` and `MostLeftAt`), and `ReachableSquare.left_after_dft` says what is left once on that square, so the screen never subtracts across a switch. Every counter comes from the one `speedsOf`: the stream, the Mover page's lead, `GetTurnOptions.economy.movement` (`movementLeftOf`) and the cost of standing up; none keeps a formula of its own. The stream reads the surface layer alone (`maps.Service.Surface`, one indexed read of one column) once per view, only for a view that carries a counter; a square the viewer does not see is floor (RN-10). A drag's factor divides the speeds and what was spent; a legendary move keeps its own budget |
| Swimming and climbing | `Terrain.Surface` is the master's surface layer (`MAP_LAYER_SURFACE`, `map_layers.surface`, two bits a square: floor, water, climbable), read through `TerrainSource` like the difficult terrain. Each foot of a move over water, or over a climbable surface, costs 1 extra foot (SRD 5.1 "Climbing, Swimming, and Crawling"), unless the mover has the matching speed: `moverOf` sets `grid.Mover.Swims` and `Climbs` from `speed_swim_ft` and `speed_climb_ft`, which `combatCharacter` (the sheet, a feature's or effect's grant), the creature join and `applyBody` (a Wild Shape form) already fill. A swim speed does not climb and a climb speed does not swim. The extra is the line's length times the share of the squares entered that are swum or climbed, so a line over water from end to end costs twice its length and a diagonal step in water 14.1 ft. A flier pays none; a jump clears the surface and costs its length. `Terrain.Move`, `MoveUntil` and `Reach` charge it in the same place (`surfaceCount.extraDFt`), so the options, the plan and the real move agree. Each `ReachableSquare` says it: `extra_dft` is the part of `cost_dft` that the surface adds and `surface_extra` names it (SWIM or CLIMB, whichever is on most squares of that line, SWIM on a tie); a line that crosses water and a climbable surface pays both, so `swim_extra_dft` and `climb_extra_dft` give the two parts apart, `crawl_extra_dft` is the crawl's part and `path_dft` is the rest (the line and its difficult terrain), and the four add up to `cost_dft`. The screen writes "+1,5 m nadando · +1,5 m escalando", or "1,5 m do caminho + 1,5 m nadando + 1,5 m rastejando" for a crawl, from them, with no arithmetic (`grid.Move.ClimbDFt` is the climbing part of `SurfaceDFt`). RN-10: a player plans on the surface they see or remember; one they do not know is floor to the plan, so the real move pays it, is cut short where the movement runs out and says only `stopped_early`, never why. The master's free moves stay free; an NPC walk pays |
| Standing up | Standing up costs half the speed, without the Dash, of the surface the combatant stands on (`standUpCostDFt`), checked against what is left on that surface: a prone swimmer in water pays half its swim speed. The surface is the real one (the server decides); a theatre combat has none, so the floor's. `stand_up_cost_dft` reads the same number |
| Crawling | While prone and on foot, every foot costs 1 extra foot (SRD 5.1 "Being Prone"): `grid.Mover.Crawls` adds the line's length to the cost (`moving.Body.Crawls`), on top of the difficult terrain's and the swim's extras, which the SRD adds, so a crawl over rubble costs 3 per foot . `GetMoveOptions` offers each square at that cost. The drag's half speed is still a factor of the cost (`setFactor`). A creature in the air does not crawl; the master's free moves are unaffected. A spend without a map doubles a crawl's cost (`moving.Body.CrawlFactor`). A player's Prone creature does not jump, in the air or not (`moving.Body.MustStandUpFirst`, `STAND_UP_FIRST`, `JumpLimits.stand_up_first`); the master is let through |
| Disengage | `standard:disengage` turns on `combatants.disengaged`, reset at the start of the turn and returned by undo |
| Undo | `combatant_moved` is undoable: the event stores where the combatant came from (`from`: square, distance walked, running start, cover mark) and the undo restores all of it. A move that dragged a grappled creature also keeps where it stood and its cover mark (`dragged_id`, `dragged_from`): the undo puts the creature back with the mark, and the fog follows it from the square it was dragged to |

**In tenths of a foot.** The server stores and charges movement in tenths of a foot (`movement_used_dft`, `last_move_dft`; `Combatant.movement_*_dft`, `MovementLeft.*_dft`); the fields in feet stay filled, rounded down.
The app draws what `GetMoveOptions` sends.

### Cover

`coverAgainst` takes the greater of `Terrain.CoverBetween` (with the other creatures' squares) and the master's mark (`SetCombatantCover`, event `cover_set`, cleared when the combatant moves; the move that clears it also sends `encounter_changed`, because `combatant_moved` carries only the square).
It adds +2 or +5 to the AC of weapon and spell attacks and to a spell's Dexterity save.
Total cover makes `RollAttack` and `CastSpell` refuse the player (`TARGET_COVER_TOTAL`; an area spell does not refuse) and the target list annotates it (`TargetInReach.cover`, `cover_source`, `untargetable`).
The AC with cover (`target_armor_class`, `cover_bonus`) goes only to the master; it is stored in the pending damage (`pending_damages.attack_armor_class`) so Shield can compare the blow with it plus 5.
A spell with the `ignores_cover` type in `effects/spells.json` (Sacred Flame; `Content.IgnoresCover`, `link.Spell.IgnoresCover`) adds no cover to the save, but total cover still refuses the target.
An attacker whose table feat has a `ranged_attack` with `ignore_cover` (`link.Traits.SpellAttackIgnoresCover`, `RangedWeaponIgnoresCover`) gets no half or three-quarters cover against its ranged spell or weapon attacks (a thrown weapon beyond its melee reach too; an opportunity attack is melee): `coverView.ignoring` makes that cover none for the roll, the event and the target lists.
A creature hidden from the players does not count as cover for a player's attack; when the master attacks, all count.

### Legendary moves

A legendary option of kind `move` (`MoveCombatant` with `legendary_option`; see [Combat](combat.md#legendary-actions)) is the master's walk of an NPC off its own turn.
It is planned like the NPC's own drag: the line, terrain, walls, creatures, doors, drag and crawl, and `TOO_FAR` past the budget.
The budget is a whole speed of its own.
It is the whole speed the conditions and effects leave the creature (flying in the air, walking on the ground), as at the start of a turn.
The Dash of its turn does not add to it and what it walked then is not subtracted.
`LegendaryOption.MoveSpeedPercent` scales it (half for "moves up to half its speed", the tarrasque).
Each spend gets the whole budget again.
It does not read the creature's movement of its own turn and does not write it: `movement_used_dft` and the running start stay as they were.
The undo puts the square back and gives the cost back.
It is a plain walk (no jump, no forced move, no placement; `invalid_argument`) and needs a map and a placed creature.
A creature with no square spends the option as text instead ([Combat](combat.md#legendary-actions)).
It is refused while a reaction window or hold is open (`REACTION_PENDING`).
A move to the square the creature stands on is refused (`invalid_argument`) and spends nothing.
It makes no opportunity offer: the offers belong to the mover's own turn, and the vampires' Move says it provokes none.
Known limit: this holds for every legendary move, including the tarrasque's, which by the SRD would provoke.
Its event is a normal `combatant_moved` with `spend_cost`; the log reads it as any move.

## Opportunity attacks

A move that leaves an enemy's reach lands at once and offers an attack to that enemy; the mover's turn waits for the answer (`combat_opportunity.go`).
`play` calls `grid.LeavesReach` (the whole line, the exit square included, and the last square still inside the reach) and the existing attack and damage path.
In theatre the server finds no offer, so the master makes it by hand (see [Theatre of the mind](theatre.md)).
On a grid the master can also offer one by hand, for a reach the server cannot see (`OfferOpportunity`; no square, and no reach check).
On a fog map the reactor's player must still see the mover to read the offer; otherwise the master withdraws or skips it.
A by-hand offer follows the same refusals as a move's: a surprised reactor, a reactor that does not sense the mover, a reactor on the mover's side or with its reaction used, a hidden mover, and the same mover and reactor already waiting.

```mermaid
sequenceDiagram
    participant J as Player (who moves)
    participant S as play
    participant R as Reactor's controller
    J->>S: MoveCombatant (on foot, on their turn)
    S->>S: LeavesReach for each eligible reactor
    S-->>J: move landed (provoked), opportunity_offered
    S-->>R: encounter_changed (also to the master and the mover's player)
    Note over J,S: OPPORTUNITY_PENDING: the mover's turn waits
    alt attacks
        R->>S: RollAttack(opportunity_offer_id), without checking reach
        S->>S: reaction spent, damage by the usual path (Shield included)
        S->>S: if the damage takes them to 0 HP: the mover goes back to the exit square
    else declines
        R->>S: DeclineOpportunity
    else the player is away
        R->>S: SkipOpportunity (master only)
    end
    S-->>J: the turn continues
```

| Piece | What it does |
| --- | --- |
| Who provokes | `opportunityReactors`: the other `side`, on the map, not defeated, with the reaction free, no incapacitating condition (Incapacitated, Paralyzed, Petrified, Stunned, Unconscious), not down, able to attack with its reaction (`mayAttack`) with a melee attack; whoever is in the same turn group also reacts. The reach is the sheet's greatest melee reach, at least 5 ft (`reach.Melee`, from `reach.AttackMelee` of each melee attack: the range of a thrown weapon does not count, the reach of its line does). The opportunity attack itself is a melee attack at the reach of its own line (`reach.Attack`, `modeShape`), so a glaive attacks at 10 ft where it provokes. For an NPC made from a creature, `basicDerived` reads from the stat block's attack of the same name whether it is melee and its throwing range. The reactor must sense the mover (`eyes.seesMover`: its senses, blindness and deafness, the mover's invisibility, hide, Faerie Fire outline and flight, and the fog map; a mount and its rider count when either is sensed; see [Who sees whom](reactions.md#who-sees-whom)). A mover the master hid is offered to no player's character; whoever used Disengage does not provoke on that turn (a readied move on another's turn provokes); a creature being dragged by its grappler does not provoke (it never leaves the reach). A long jump provokes; the high jump, the master's placement outside the mover's turn, the master's `forced` move and the 0 HP rule's move back do not. A surprised creature's turn options are all disabled with `SURPRISED`, and an opportunity attack skips it |
| Offers | `opportunity_offers`: one per reactor per move, with the exit square (`jumped` for a jump). `MoveCombatant` writes an `opportunity_offered` event per offer before the move's event and puts the `move_id` on the move's event. A move that provokes sends `encounter_changed` to the master, the mover's player and the reactors' players (`publishOffersMade`), without a revision (players read again) |
| The turn waits | `mustNotWait` (called by `mustActNow`, which the attack, action and spell use, by `MoveCombatant`, by standing up and by the theatre move; `EndTurn` only waits for the offers, through `mustNotWaitForOffers`, and then passes them over, unless the attack of one waits): `OPPORTUNITY_PENDING` for the player of whoever has a pending offer or an opportunity attack with damage still to roll, apply or discard; it holds for the mover and for the same player's creatures in the turn group. `pruneOffers` marks as `skipped` the offers nobody answers any more (a blinded reactor keeps its offer while it senses the mover on the square left). The master is never stopped, and when they end the mover's turn the pending offers become `skipped`, unless the attack of one waits ([Held rolls](held-rolls.md#the-end-of-the-turn)): then `EndTurn` is `REACTION_PENDING`. The offers of a readied move, made on another creature's turn, are the exception: `EndTurn` is `OPPORTUNITY_PENDING` for anyone, the master too, until each is answered (`mustNotWaitForReadiedOffers`), so none outlives that turn. Other combatants' reactions do not wait |
| Answers | Attacking is `RollAttack` with `opportunity_offer_id` (implies `as_reaction`, does not check reach, writes `offer_id` in the event); `DeclineOpportunity`; `SkipOpportunity` (master only). The last two write `reaction_declined` with the `offer_id`. Who may: the reactor's controller (the character's or creature's player; the master for an NPC) and the master for any; a reactor the player does not see is `not_found`. An offer that no longer exists (move undone, turn passed) or was answered is `aborted` |
| 0 HP rule | The attack stores the damage it opened in `attack_pending_id`. When that damage takes the mover from above 0 HP to 0, `returnToReach` puts the combatant on the offer's exit square (the damage event stores `returned_from`, restored by its undo); if the exit square is occupied the mover stays and the event stores `return_blocked`. The move is published (`combatant_moved`) |
| Undo | Undoing the move deletes its pending offers (`move_id`). A move whose offer was answered is undone only after undoing the answer; undoing an opportunity attack, a decline or a skip returns the offer to `pending`. A decline and a skip have no log line of their own: the event attaches to the move's line, which becomes the undoable one. `opportunity_offered` events do not close the undo chain |
| Who sees what | `Encounter.opportunity_offers`: the master sees all, with names; the reactor's controller theirs, with the melee attacks and exit square; the mover's player sees `mover_id` and the reactor (id and name) only if the reactor is not hidden from them; other players none. The stream carries only the `encounter_changed` hint (and `combatant_moved` when someone goes back) |

## Area spells placed on the map

Rules: RN-21 and RN-10 in [Rules](../../product/rules.md).
The geometry is pure and in `rules/grid/area.go` (`Area.FromPoint`, `Area.FromCaster`, `Terrain.OpenArea`, `Terrain.NearSide`, `Toward`); `combat_area.go` puts it on a combat.

| Piece | What it does |
| --- | --- |
| Which spells | `placementOf(link.Spell)`: the twelve spells that keep their area ([Spell zones](spell-zones.md)) are laid out as their row in `zonedef.Defs` says (a cube at a range is a `POINT` for Web). Otherwise a sphere or cylinder at a range is a `POINT`; at range Self it is `CASTER`; a cone, line or cube at range Self is `DIRECTION`; anything else keeps the target list. The shape, size, a line's width (the text's "10 feet wide", else 5 ft) and "spreads around corners" come from `SpellDetails` (`Target`, `AreaWidthFt`, `SpreadsAroundCorners`) through `link.Spell`. `GetTurnOptions.spell_targets[]` carries `placement`, `area_shape`, `area_size_ft`, `area_width_ft`, `range_ft`; in theatre it is always `UNSPECIFIED` |
| Who is inside | `planArea`: the point (a player's is range-checked and moved to the near side of a wall; the master's stays where it is, and the cast warns the master past the range), the shape's squares, `OpenArea` (a straight line blocked only by total cover, or the spread for a corner spell), then every combatant not defeated and placed on one of those squares whose cover from the origin is not total. Hidden creatures count: the effect applies to all of them |
| Cover | From the origin, the larger of the map's and the master's mark; `resolveOnTarget` adds it only to a Dexterity save that does not ignore cover. A creature reached only around a corner has the mark alone |
| Preview and cast | `PreviewSpellArea` runs `planArea` on a player's known terrain and lists only creatures the viewer sees. `CastSpell` runs it on the real terrain in its transaction and builds the hits from it (`targets` is not read); the event keeps the choice (`placed`, `area_col`, `area_row`, `dx`, `dy`, and `wall` for a wall) and each hit's `hidden_at_cast`, and the answer draws the area again from the choice. A player's log line leaves out `hidden_at_cast` hits; a placed cast is `Secret` only for a hidden caster |
| Sculpt Spells | `CastSpellRequest.sculpted_ids` (the evocation wizard): `sculptedOf` (`combat_metamagic.go`) checks it before the slot is spent (the caster has the feature, the spell is of evocation, at most 1 + the cast level, each among the targets, seen by the caller, not the caster, no repeats); `spellSave` gives each spared creature a save with `sculpted` and no roll, and opens no damage when the spell halves on a success. A held cast (Counterspell) replays it with the stored request |
| Hidden hits | `settleHidden` (`combat_reveal.go`): the table rule read in the transaction, the master's `reveal_hidden` over it, then reveal (`combatant_hidden_set` with `by_area`), keep, or open a `hidden_reveals` question. `mustNotHold` refuses with `HIDDEN_REVEAL_PENDING` while one is pending; `Encounter.turn_held` says it to everyone and `pending_hidden_reveals` to the master. `ResolveHiddenReveal` answers a player `permission_denied` before it reads the id |

## Forced movement

`combat_forced.go` moves a creature that failed a save, away from the source in a straight line. The table `forcedRiders` says how far (`PushFeet`, and an optional `MaxSize`) for each rider key: `spell:thunderwave` pushes 10 ft and `feature:open-hand-technique` 15 ft; another pusher is another row. The spell's SRD text and the technique's name no size limit, so `MaxSize` is empty for both.

| Aspect | Rule |
|---|---|
| Path | `moving.PlanPush` takes the squares of `grid.Line` from the target outwards whose distance (`grid.LengthDFt`, 5 ft a square) is within the feet, and enters them one at a time with `Terrain.Move`. A wall, a three-quarters cover square, a locked or barred door, a closed door (a push opens none), the edge of the grid or any other creature (all as large as the pushed one, so none can be passed or shared) ends the push in the last free square |
| Effects | One `SetCombatantPlace` write: no movement spent, no opportunity offer, no damage, the master's cover mark cleared. Cover and fog follow the new square because both read the combatant's square |
| Casts | `castFlow.pushFailedSaves` runs after the hits, for the hits whose save failed (an automatic failure included), the farthest from the caster first; each hit keeps `pushed` in the event (`forcedMove`: target, `from` as a `moveState`, end square, feet, `short`) |
| Heights | The map has no heights, so a push never makes a creature fall |
| Monk | `riderConsequence` calls `pushByRider` for the Open Hand push; the rider event keeps `pushed` |
| No map | A combat in theatre mode (or a source with no square) moves nobody; the event keeps `no_map` and the log line (`CombatLogSpellTarget.push_no_map`, `CombatLogHitRider.push_no_map`) says the push is the table's to imagine |
| Log | `pushed_ft` and `push_stopped` on the two log messages |
| Stopped push | `push_stopped` is set when a wall, a door, the edge of the grid or a creature ended the push before its whole distance (`short`) |
| Blocked push | A failed save with no free square is a stopped push of 0 ft: nobody moves and no move is published |
| Log text | The app writes "empurrão de 3 m · 2 quadrados" (`pushText`, `combat-log-words.ts`), adds "que parou antes" for a stopped push and writes "não saiu do lugar" for a blocked one |
| Saved | A creature that saves has no push in its line |
| Streams | After the commit `publishPushed` sends `combatant_moved` to who may see the creature and `positionChanged` to the fog, as a move does |
| Undo | The undo of the cast puts each pushed creature back (`putPushedBack`) and the fog follows it. A rider answer is not undoable, so its push is not either |

## Mounted combat

A rider and its mount stay two combatants.
The rider row names the mount it sits on (`mounted_on_id`); the mount row says whether it is a willing mount (`mount_kind`).
A mount carries one rider, and a combatant that rides is not a mount.

| Aspect | Rule |
|---|---|
| Kinds | `""` is not a mount, `controlled` obeys its rider, `independent` keeps its own turn. The kind is the master's: `SetCombatantMount` marks an NPC or a creature, never a player's character |
| Refusals | `ALREADY_MOUNTED` for a rider that is marked, `MOUNT_TAKEN` for taking the mark off a mount that carries a rider. A mount that carries one may change between `controlled` and `independent` |
| Events | `mount_kind_set` is a session event the undo does not take back, like `side_set` |
| Mounting | `MountCombatant` puts the rider on a mount within 5 ft (a diagonal square included) that is at least one size larger. `DismountCombatant` puts it on a free square next to the mount that the request names, a square the server lists in `TurnOptions.mount.landing` |
| Landing on a hidden creature | A player plans the landing on the creatures they see, so `TurnOptions.mount.landing` offers a square only a hidden creature holds like any free one, and the master's does not. The real dismount runs on everyone and does what a move into that square does: the rider stays on the mount, nothing is spent, `mount_move_used` stays clear, no line is written and the answer says `stopped_early` (`DismountCombatantResponse`), never why. The rider may choose another square at once. A square a creature the caller sees holds is `NO_ROOM_TO_DISMOUNT`, and the master sees every creature, so it is refused that way for him |
| A rider at 0 hit points | A down rider stays on its mount and the pair keeps its order and its group. The mount keeps its Dash, Disengage and Dodge limit; its rider's player does not move it or take its Dash, Disengage or Dodge (`COMBATANT_DOWN`: a down rider directs nothing, for those three actions only; `GetTurnOptions` shows them disabled with that reason to the rider's player) and the master does. A rider that drops to 0 stays on its mount until a push or a prone asks its save: a rider at 0 hit points that is alive is unconscious and falls at once, with no prompt and no d20 (see [the rider's save](#the-riders-save)) |
| Who may mount | The master mounts any combatant that is not a player's character. A player mounts their own creatures and the combatants of the party that the master marked as mounts. `NOT_A_MOUNT` otherwise, `MOUNT_TOO_SMALL`, `MOUNT_TOO_FAR`, `ALREADY_MOUNTED` and `MOUNT_TAKEN` for the rest |
| Cost | Half the rider's speed on the surface it stands on, without the Dash (`mountCostDFt`, next to `standUpCostDFt`), charged to its one `movement_used_dft`. A speed of 0 or too little movement left is `TOO_FAR` with `missing_dft` |
| Prone and defeated | Mounting asks nothing of the rider's or the mount's posture: a prone rider mounts for half its speed without standing up. A mount at 0 hit points or prone opens the rider's dismount window (see [the rider's dismount](#the-riders-dismount)): the rider stays linked until it is answered, and `DismountCombatant` is refused with `REACTION_PENDING` meanwhile |
| When | A ride is made only in a running combat (`NOT_ACTIVE` in SETUP, for the master too), so no initiative is written while a rider exists: a total that changes later is the order's (`SetInitiativeOrder` and a join keep every controlled mount right after its rider). `SubmitInitiative` runs `syncMounts` only as a defensive step, for a pair written outside the calls |
| Once per move | A rider mounts or dismounts once in a move: `mount_move_used` is set by either and the start of its turn clears it (`MOUNT_MOVE_USED`) |
| One square | The rider's square becomes the mount's, and the pair is one occupant: `samePair` keeps the two rows out of each other's way in the occupants of a move, a push, a drag, a teleport and a return to reach |
| Moving | A rider's own `MoveCombatant` is refused with `MOUNTED` (`MOVE_BLOCKED` when the mount is hidden from the caller, which names nothing). A rider that casts a teleport spell with a square leaves the mount where it is and lands unmounted: no movement is spent and the turn's mount or dismount is neither needed nor used, the cast writes the dismount's event before its own, and one undo takes both back. The mount's square is taken for it. The rider of a mount the player does not see lands the same way, and the dismount's event is the master's. The mount's move is the mount's: its own counter and its own `speedsOf`, with the rider's player acting for a `controlled` mount while both the rider's part of the joint turn and the mount's own are running (`NOT_YOUR_TURN` once either ended; the master moves it at any time). `carryRider` puts the rider on the mount's square after every write that moves the mount: a move, a push, a shove, a drag, a teleport, the return to reach and the undo |
| Undo | A mount, a dismount and the mount's move are undoable: the event keeps the rider's square, `movement_used_dft`, `mount_move_used` and the cover mark the master put on the rider, and the undo writes both rows back. A mount that carried a rider and is dismissed puts the rider on foot where it stands; the undo of the dismissal seats it again |
| Chain | A mount that carries a rider does not ride another mount: the carry is one level, so `ALREADY_MOUNTED` |
| Shove | A shove can knock a rider prone (which asks its save, below) but never pushes it: the push is refused as `PUSH_BLOCKED` for a viewer who sees the mount, and offered and resolved as `STAYS` for one who does not |
| Grapple | A grappler cannot drag a mounted creature on foot: the drag is refused with `MOUNTED` (`MOVE_BLOCKED` when the mount is hidden from the caller). A grappler that drags a mount takes its rider along |
| Zones and traps | A rider enters what its mount's move, push, shove, drag or teleport brings it into, and what its own mount or dismount brings it into: `zonesAfterSteps` adds a step for the rider of every creature that stepped, and the trap of the square it lands on fires as for a move. A trap's area also catches the rider of a mount that fired it |
| Opportunity attacks | A rider and its mount are not foes of each other: `couldReactTo` leaves the pair out whatever side each fights on. When the mount provokes, the reactor's `RollAttack` may name the mount or its rider (`offerTargets`); any other target is `INVALID_ARGUMENT`. A player who does not see the mount reads the offer as the rider's, and a hidden mount that carries a seen rider still provokes (`carriesSeenRider`). A hit on the rider does not take the mount back to the square it left. The offer's window and the wait line read the rider as the mover for a reactor that does not see the mount (`offerMoverFor`), and a player who names the hidden mount is refused as for any combatant they do not see |
| Turn | A `controlled` mount that carries a rider takes the rider's initiative and sits right after it, so the two are one joint group; an `independent` mount keeps its own turn. A mount the master marks `controlled` while its rider's turn runs joins the rider's part of that turn at once, whatever made it join (`joinTurn`). See [Joint turn](combat.md#joint-turn) |
| Actions | A `controlled` mount that carries a rider takes only Dash, Disengage and Dodge. Every other action of the combat is refused with `MOUNT_ACTION_LIMITED` (`mustActNow`; `TakeAction` lets the three through). The legendary attack and text options are refused too; a legendary move is a move and stays. `UseFeature` does not ask. Its reactions stay free: an opportunity attack, and a feature action of the reaction economy taken with `TakeAction`. The master answers for the mount's reaction attacks and rolls their damage, as for any creature of his. `GetTurnOptions` of the mount lists the other rows disabled, with the reason in Portuguese. A player who only drives the mount reads the three actions and the mount's economy, and none of its pending damage, contest state, effect notes or jump limits. A mount that carries nobody, or an independent one, acts as any creature |
| Log | `combatant_mounted` and `combatant_dismounted` write the lines "Toren montou em Pônei" and "Toren desmontou de Pônei" (`COMBAT_LOG_KIND_MOUNTED`, `COMBAT_LOG_KIND_DISMOUNTED`). The line is the master's alone when either row is hidden |
| Options | `GetTurnOptions` carries `mount`: the mounts the viewer sees with the cost and why not, or, when mounted, the mount, the cost of getting off, the refusal and the landing squares. `GetMoveOptions` answers as `MoveCombatant` does: the rider's player asks for the controlled mount they drive, in the rider's turn, and a rider gets `MOUNTED` |
| Audience | The master reads every field. A player reads `mounted_on_id` and `rider_id` only when both rows are visible to them, so a hidden mount leaves its rider plain. A mount with a hidden rider, or a mount that rides a hidden mount, is answered to a player as no mount (`NOT_A_MOUNT`) and left out of the options, so no refusal names the hidden creature. `mount_kind` goes to the master and to the player who controls the combatant, and `mount_move_used` to whoever reads the combatant's economy |

### The rider's save

SRD 5.1, "Mounted Combat": a rider whose mount is moved against its will, or that is knocked prone while mounted, makes a DC 10 Dexterity saving throw or falls.
The question is a reaction window of kind `mount_save` that uses nobody's reaction and holds the turn like a concentration save.
It reads as `Encounter.mount_save` for the master and for the player of a character that rides, and for nobody else; a save that holds nothing is the master's alone.
The save of a creature that rides is the master's: its owner is not prompted and cannot roll.
`MOUNT_SAVE_PENDING` refuses a mount, a dismount, a move, an action and the end of the turn while it waits, for the master too, except his own `MoveCombatant`, which no window holds.
A player who does not see the rider or its mount, because the master hid it or the fog hides it, is refused with `REACTION_PENDING`, which names nobody.
There is one window for each rider, whatever opens it a second time.
`Encounter.mount_save` is one field, so it shows the first of two windows that are open for two riders, and to the master a save that holds before one that does not.
`RollMountSave` answers it: the rider's player rolls, or the master, who rolls for an NPC rider or a creature.
The roll is the rider's Dexterity saving throw through the save machinery (proficiency, advantage and disadvantage, auto-failure of a paralyzed, stunned, unconscious or petrified rider), and it goes through the held-roll gate (Lucky and a Bardic Inspiration die).
The circumstances of the d20 take the effect as seen (`SaveScene.EffectVisible` is always true), because the window does not keep what the rider sees of the cause.
The DC is the fixed 10, but a player reads it only when the table shows the DC of saves (`show_save_dc`, RN-24), in the prompt, the result, a retry and the log; the master always reads it.
A save that holds writes a log line and nothing else.
A save that fails gives the rider the Prone condition, clears `mounted_on_id` and gives the mount its own initiative back (`settleMounts`).
A rider at 0 hit points that is alive is unconscious and auto-fails the save, so it falls at once with no window, no prompt and no d20, and the log has the line of the fall.
A rider that is defeated is not asked and does not fall.
The rider lands on the nearest free neighbor of the mount, ordered by distance, then row, then column.
With no free neighbor it lands on the nearest free square, and only the master's line and result say so.
With no free square at all within `mountSearchReach`, the rider stays on the mount's square, and the master's line and result say so the same way.
A mount with no square on the grid leaves the rider with none either.
A creature holds a square whether the players see it or not, so a fall never lands on a hidden creature and nobody is told why.
The window closes by itself when the rider is defeated, when the rider or the mount leaves, is removed or dismissed, when the rider is not on that mount any more, when the pushed mount is back on its square (the undo of the push) or when the prone is taken off.

### The rider's dismount

SRD 5.1, "Mounted Combat": a mount knocked prone, or killed, under its rider lets the rider use its reaction to land on its feet within 5 feet, or it falls prone.
The question is a reaction window of kind `dismount` (`REACTION_KIND_DISMOUNT`), answered with `AnswerReaction` like any reaction of the rules (RN-31).
It opens when the writers that knock a combatant prone (`riderProne`: a shove, a spell's condition, a trap) knock a mount that carries a rider, and after every change for a mount at 0 hit points, a creature steed too (`openDefeatedMounts`, in `settleChange`, after a cheap check that the combat has a rider).
The window keeps the mount and the cause (`mount_prone` or `mount_defeated`).
"Usar" spends the rider's reaction and lands it on the square `landingOf` picks (the same rule as the fall), on its feet, with the line of the reaction and no `rider_thrown` line.
"Deixar passar" throws it as a failed save does: Prone, the same landing, the line of the fall.
A rider that has no reaction left, is incapacitated or is at 0 hit points falls at once with no window (`dropRider`).
A window whose rider becomes incapacitated, or spends the reaction elsewhere, closes by itself and the rider falls (`fallWithWindow`).
The master answers for an NPC rider and for a creature, whose owner is not asked.
The wait line names the rider's player only to a player who sees both the rider and the mount, and it is the master's otherwise.
The master's window and `trigger` name the mount, the player's window does not.
The reaction line (`reaction.Dismount`, "usou a reação para desmontar de pé") is the master's alone when the rider or the mount is hidden.
The window holds the turn with `REACTION_PENDING`; a rider's save window is refused first when both are open (`MOUNT_SAVE_PENDING`).
The answer is a closing event (`reaction_answered`): it cannot be undone and nothing before it can.
The window closes by itself when the rider or the mount leaves, the rider is defeated or not on that mount any more, and when the mount stands up (cause `mount_prone`) or is healed (cause `mount_defeated`).
A defeated creature steed is a defeated mount first: the window opens, the steed stays linked to its rider, and it disappears from the combat once the window is answered or closes by itself (`goneSteed`).
A steed its owner or the master dismisses lets the rider land on its feet with no window: `dismissCombatant` takes the rider off.
The steed has no concentration and no replace, and a recast revives it.
A mount that was knocked prone and is then defeated keeps the window, and a mount marked prone after it was defeated keeps it too.
The landing and the fall are told to the streams and the fog after the commit, as the fall of a failed save is (`riderLanded`).
A fall from the window writes no save: its log line has cause unspecified, no d20, no DC and no automatic failure, and reads "caiu da montaria" for everyone who gets it.
A surprised rider has no reaction (as an opportunity attack's reactor) and falls at once.
The web has no prompt for this window: the master answers it, for a player's character too.
The master's manual edit of a mount's conditions opens no window, like the rider's save.

| Path | Asks the save |
|---|---|
| A spell or a feature that pushes the mount (Thunderwave, the Open Hand technique) | Yes, when the mount really moves (`pusher.push`); a push that moves nobody asks nothing |
| A shove that pushes the mount | Yes (`shovePushes`); a shove of a rider stays `PUSH_BLOCKED` |
| A grappler's drag of the mount | Yes (`dragTo`) |
| A teleport | No: the spell moves its caster, so the teleport of a mount or a rider by themselves is voluntary |
| The mount's own move, the rider's player driving it, the master's token or drag | No |
| The return of a mover to the square it left the reach at | No |
| Prone by a shove, a hit's rider, a spell, a zone or a trap | Yes (`riderProne`) |
| The master's edit of the conditions, an undo | No: they are corrections |

The cause (the push or the prone) is undoable only before the window is answered, and the roll is a closing event.
The push or the prone that threw a rider at 0 hit points at once is not undoable either (`chainForcedFall`).
A fall does not step into the zones or the traps of the square it lands on.

## On screen

The browser only draws what the server sends (RN-21, RN-20).
The "Mover" page (`pages/live-session/combat/move-page`) reads `GetMoveOptions` (`core/combat/move-options-state.ts`, asked again at every combat change; a slow answer never overrides a newer one) and `GetMapLayers` (`core/maps/layers-state.ts`, read again when `layers_revision` changes; `core/maps/layers.ts` decodes the `rules/grid` byte format).
Everything it writes comes from `core/combat/move-plan.ts`: find the square in the answer (reachable with the cost, refused with the reason, or outside the circle), state the cost and what is left, warn who may provoke and ask about the known trap.
Nothing there computes a cost, a wall or a cover.
While the options are unanswered or failed, no square is judged "beyond": the page keeps the last good answer, and without one it sends the move and shows the server's refusal.
A jump keeps one idempotency key across its retries (`ActionKey`), and a call that fails with `UNAVAILABLE` or `DEADLINE_EXCEEDED` makes the page read the combat again.
The only length the browser measures is a long jump's line (`core/combat/jump-plan.ts`), to write "Saltar 4,5 m" before confirming; the server decides and answers `TOO_FAR` with the limit.
"Passar o turno mesmo assim?" belongs to the turn and the owed damage it was asked on: it closes when either changes.
Opportunity offers (`Encounter.opportunity_offers`) become the player's `alertdialog` (`OpportunitySheet`, opened once per offer), the master's card (`OpportunityCard`) and the mover's wait (`core/combat/opportunity.ts`); "Atacar com <arma>" opens the `AttackSheet` with the offer, which makes `RollAttack` carry `opportunity_offer_id`.
The offer reaches the player through `encounter_changed` without a revision, and the page reads the combat again at each of those; with a revision it reads only when newer.
Each target's cover comes from `TargetInReach` (`core/combat/cover.ts`).

## Limits

Every combatant occupies one square.
Whether a creature is in the air is a fact the combat keeps (`combatants.airborne`, `moving.Body.InTheAir`): a creature in the air flies over every surface, and its swim and climb speeds do not apply. It joins in the air when its fly speed is at least as good as its walking one (`moving.Body.FliesBest`; the INSERT computes it), and taking or leaving a beast form sets it again from the new speeds (any other change keeps it, unless the creature gains a fly speed, which follows the same rule as joining, or loses it, which puts it on the ground); the undo of a move or of a form puts it back. `combatants.hovers` is copied from the stat block (a bestiary NPC, a summon, a form). A combat without a map keeps the better speed and asks no way.
A creature with a walking and a fly speed that does not hover chooses the way of each move (`MoveCombatantRequest.mode`, `GetMoveOptionsRequest.mode`, `moving.Body.MayChoose`); with none said it moves as it stands, and a way it does not have is `invalid_argument`.
Each way has its own speed as the floor's limit, and what was moved comes off both (SRD 5.1, "Using Different Speeds"); only a move on foot builds the running start.
The move leaves the creature on the ground or in the air, which decides the crawl, the terrain, the zones on the ground, Spike Growth and the half speed of standing up and mounting.
A jump starts and ends on the ground and is paid by the walking speed; a creature that cannot walk, or hovers, jumps where it is.
A player's prone creature on the ground does not take off (`STAND_UP_FIRST`, `moving.Body.MustStandUpFirst`); the master may.
The master's free, forced and placing moves change where the creature is only when they say the way; a dragged, carried or pushed creature keeps its own.
`Combatant.movement_left_dft` is the most left by any way it may choose; `GetMoveOptionsResponse` carries `mode`, `mode_choice`, `walk_left_dft`, `fly_left_dft` and `take_off_blocked`.
A landing is `WALK` to the creature's own square by one in the air that may choose (`moveAttempt.lands`), asked by whoever moves it.
A landing spends nothing, offers no opportunity attack, fires no trap and leaves no running start; the log says so (`CombatLogEntry.landed`) to whoever reads that creature's moves, and the undo puts it back in the air.
The master's `FLY` to the creature's own square lifts it where it stands: it spends nothing, offers no opportunity attack and has no line in the log, and the undo puts it back on the ground.
On the master's map a drop of the token on its own square sends the one or the other when the way chosen in the head is not the one the creature is in (`FlowWays.dropsInVain`); a drop there with nothing to change, with the forced move on or with the creature's legendary move armed sends nothing.
A move that ends a flight (a landing, a walk or jump from the air, a forced move that says `WALK`) enters the areas that lie on the ground (Grease, Entangle, Spike Growth) on the square it comes down on (`moving.Step.Lands`); a mount's rider comes down with it.
A move that a creature the player does not see stops before its first square takes off or brings down nobody.
Only getting off a mount writes a rider's `airborne`: it is in the air when the mount is and it has a fly speed of its own (`LandRiders`, `dismounting`).
That holds for a dismount, a rider thrown off, and a mount removed or dismissed, and Misty Step puts the rider on the ground.
Mounting and the mount's moves and landing leave it alone, and the undo gives back what it was.
While it rides, a reader who sees the mount reads the rider where it would stand off it (`asRidden`: airborne, speed, movement left); one who does not reads what the row keeps.
Standing up charges what the creature's own player reads.
A way that is none of `WALK` and `FLY` is `invalid_argument` (`moving.Known`).
A line that crosses both water and a climbable surface names one `surface_extra` (the kind on most of its squares) for the whole extra.
