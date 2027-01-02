# Contests and special actions

`ContestService` (`contests.proto`, messages in `contest_types.proto`) is the contract of grapple, shove, escape, dragging, Hide, Help, the group check and surprise (W7-X, RN-34).
`play.Service` implements it next to `CombatService`.
The pure rules are `rules/combat/contest.go` (comparison of totals, the size limit, the escape DC, passive Perception, the half-of-the-group count, the dragging cost).
The service is `play/combat_contests*.go` (start, answer, shove choice, close, views), `combat_grapple_end.go` (release, and the holds that no longer hold), `combat_drag.go`, `combat_hide.go`, `combat_help.go`, `combat_surprise.go` and `combat_groupcheck.go`; the queries are in `queries_contests.sql` (tables in [Data](../../data/README.md)).

| Call | Who may | What it does |
| --- | --- | --- |
| `GetContestState` | Any member; the player reads what concerns their characters | The contests the caller is in, the hide attempts, who is hidden (for the master), the Helps and grapples, with the surprise |
| `StartContest` | The player on their own character, on their turn; the master on any | Grapple, shove or escape: spends the attack (or the action of an escape) and rolls the initiator's check in one transaction. An escape against a fixed DC, and a grapple that came from an attack, settle at once. A grapple or a shove past the reach or the size limit, or with the action or attacks spent, refuses a player and warns the master ([the master's warning](combat.md#the-masters-warning)) |
| `RespondContest` | The defender's player; the master, for an NPC or to roll for a player | The defender's skill and roll (or "deixar para o mestre"); compares the totals; a tie changes nothing |
| `ResolveShove` | The winner's controller; the master | Knock prone or push 1.5 m (`stays` when there is no free square) |
| `CloseContest`, `ReleaseGrapple` | The master | Closes a waiting contest; lets a creature go |
| `Hide`, `ResolveHide` | The player on their own character, on their turn; the master decides | The Stealth check, then the comparison with each creature's passive Perception (a tie keeps the hider noticed); the master may refuse or say who "vê claramente" |
| `RevealHider` | The master | Ends a combatant's hiding for every creature (`endHiding`, the function an attack uses), writing a `hide_resolved` event with the line `hide_revealed` and the hiding it ended (`HidBefore`); the line is the master's and the hider's player's. `UndoLastAction` gives the hiding back (`hide_resolved` is undoable only for this line) |
| `Help`, `ClearHelp` | The player on their own character; the master clears | The two forms of Help (check, attack) |
| `SetSurprised`, `GetSurpriseSuggestion` | The master | Marks who is surprised (before the combat begins); the suggestion compares each hider's Stealth with each creature's passive Perception |
| `RequestGroupCheck`, `RollGroupCheck`, `RollForPlayer`, `CloseGroupCheck`, `GetGroupCheck` | The master asks, rolls for a player and closes; each player rolls their own | A check of the party; the group passes when at least half pass |

## How contests fit into combat

- **A start, an answer or a Hide held by a reaction window** (Cutting Words, or the master's check of "Sempre") is run again when the window is answered. If the replay then holds the d20 for a Bardic Inspiration die, the player's answer runs the request under the answer's own key, because the request's key belongs to the event that held it and a run under it would count as a retry and write nothing (`held-rolls.md`, "With a reaction window").
- **A contest waits in the reaction window** of kind `CONTEST` (`combat_contests_window.go`): `settleReactions` calls `syncContests`, which opens a window for each waiting contest (the reactor is the defender or the shover when a player, the master otherwise) and replaces it when the reactor changes (a roll left to the master); `triggerGone` closes it when the contest no longer waits.
  The player of an NPC's contest reads "Esperando o mestre", of a player's "Esperando <nome>", with no timeout.
  `Hide` and `Help` go through `mustActNow`, and so through the reaction gate (see [Reactions](reactions.md)).
- **Advantage** comes from `combat_advantage.go`: `modeFacts` carries the hiding and the Helps; a hidden attacker is `AttackerUnseen`; the Help is the source `help`.
- **What the log says of a Hide and a Help.** A Hide attempt of an NPC is stored with the line `hide_tried_npc`, which the players who see the NPC read as they read `HIDE_TRIED` (no total), and the hint that the log changed goes to them; a character's is `hide_tried`, the master's alone, as are `hide_applied` and `hide_refused`. The attempt itself, its line and its state read the same to a player whether it worked or not. The hiding that comes of it does change what follows for them, as the rules say: the roll mode of the attacks both ways (against the hider, and the hider's own, "Atacante não visto"), and the reactions that need to see the hider (the opportunity attack, Counterspell, Protection and the rest), which are not offered to a creature that has not noticed it. A Help with an attack keeps its target in the event (`aimed_id`): the line is not a player's when they do not see the target.
  The ability checks of the contests and the group check read the advantage rules' `SaveMode` (Poisoned, Frightened, exhaustion, an effect's advantage, the Rage on Strength, armor that gives disadvantage on Stealth, armor or a shield without proficiency on Strength and Dexterity) and the Helps with the check: `checkModeOf` serves the scene checks, the trap search, the puzzle hints and the group check, and `spendCheckHelps` uses the Help up on the roll.
  Grappled, Prone and Restrained are the conditions the advantage rules already know.
- **The master's Inspiração.** `spend_favor` on `StartContest`, `RespondContest`, `RollGroupCheck` and `Hide` gives the roller's own check advantage before the mode is chosen ([Inspiração](favor.md#the-checks)); the master never spends it for a player, and a grapple that comes from an attack or an answer left to the master rolls no d20.
- **After an attack roll**, `afterAttack` uses the Help and ends the hiding for every creature (`hide_ended`; the attack's undo gives them back).
  A cast with a verbal component ends the hiding too.
  A grapple or a shove starts with `endHiding` and, against the other side, notes the attack for the Rage.
- **The stand-in attack key.** A grapple or a shove writes `special:contest` (`combat.ContestAttackKey`): Flurry of Blows sees the Attack action taken, the Martial Arts strike does not.
- **Dragging.** `GetMoveOptions` halves the movement (`dragging_halved`, the path costs twice) and `MoveCombatant` carries the grappled creature along (`moving.Drag`): between two creatures of one square, to the penultimate square of the path; with a bigger one, beside the grappler's new space on the side it came from, in the place nearest to right behind it where its whole space fits, else where it can squeeze (`NO_ROOM_TO_DRAG` when a creature the caller sees leaves it neither; for a player, a creature they do not see there gets the walk's generic `MOVE_BLOCKED` refusal, so the drag does not reveal it, RN-10).
  A long jump drags too (`jumpOptionsWithDrag`, `moving.JumpDragSquare`): the drag doubles its cost, not its limit, and the creature ends behind the landing or on another place touching it, dry before water, then nearest to where the jump began. With a creature of Large or larger in the pair (`moving.Drag`), a walk leaves the held one beside the new space on the side the grappler came from, through the doors the walk opened, and a jump on any side; a big grappler's rider is not in the way.
  The square is chosen on what the caller sees; one it may not really end on is `MOVE_BLOCKED`, with no other square chosen.
  The dragged creature is not a reactor against its grappler (`opportunityReactors` skips it), while the other enemies the pair leaves still get their opportunity attacks.
  `pruneHolds` ends a grapple whose grappler is incapacitated or out of the fight, or whose target left the reach.
  A grapple the master confirmed from past the reach keeps the distance it was taken at (`combat_holds.taken_ft`) and holds there or nearer: it ends when the two go farther apart than that. So does the hold of a creature's rider when its attack was confirmed from past the reach. A grapple the master makes by an escape DC has the natural reach alone.
- **Who makes a hold.** A won grapple, a grapple the master starts with an escape DC and the grapple rider of a creature's hit (`grapplingRider`) all go through `applyGrapple`. A target already held passes to the new grappler.
- **The restraint of a hold.** `combat_holds.action_key` is the stat block action whose hit made the hold, and only the holds of one action count against its limit (`statblock.Full`). `combat_holds.restrained` says the hold is what restrains the creature (`statblock.Restraint`, `LetGo`). Every end takes that restraint off: a release and a won escape (`releaseHold`), `pruneHolds` and `endHold` (the grappler defeated, incapacitated or out of reach, the grappled taken off by hand, and the grappler deleted, which `deleteCombatant` prunes first), and another hold that takes over without restraining (`applyGrapple`). A lasting effect that restrains keeps its own: when it ends while the hold stands, `keepHeldRestraint` keeps the condition. The same creature grappling by hand the one it already holds keeps the hold's action and restraint.
- **The limit at "Aplicar".** Rule `ATTACK_ALREADY_HOLDS` is asked at the attack roll (`checkGrip`) and again at the rider (`noteGripAtApply`), for a hold made between the two; a master who went past it at that roll is not asked again. A player is refused at the roll with `ENCOUNTER_BLOCKED_REASON_ATTACK_ALREADY_HOLDS`, which names nobody.
- **An undo gives an ended hold back.** The event of an undoable change keeps the holds `pruneHolds` ended (`ended_holds`); `giveHoldsBack` writes each row back with the conditions it gave, when both creatures are still in the fight and the target has no newer hold. An event without them puts nothing back.
- **Natural reach.** A grapple, a shove and a hold reach `naturalReachFt` (`reach.NaturalFor`), never under 5 ft.
  A combatant whose monster key the content knows reaches as the longest melee attack of its stat block's plan, reach weapons apart, whatever its sheet holds or names (a basic sheet keeps only three damaging attacks, and they can be renamed).
  Otherwise the sheet decides (`reach.Natural`): a character's unarmed strike, or the longest melee attack that is not a reach weapon. A Wild Shape form has no monster key; its sheet carries every attack of the beast's stat block, with its keys.
  `beyondReachFt` reads the sheet only past 5 ft, and a sheet that is gone reaches 5 ft.
  The Help action and the consumables keep 5 ft; a Help past it on a map warns the master (`REACH`).
  A grapple or a shove measures the size and the reach for every initiator (`mustBeInReach`); a grapple that came from a creature's hit (`ESCAPE_DC`) checks neither, as its size is the stat block's, and the list of targets marks a too big or too far one for the master too.
- **Surprise.** A surprised creature's turn options are all disabled with `SURPRISED`, and an opportunity attack skips it. A character whose sheet has the `never_surprised` flag is never surprised: `surprisedIDs` and `surprisedNow` ignore a mark made before the flag came, `SetSurprised` refuses to mark it (`FAILED_PRECONDITION`) and `GetSurpriseSuggestion` does not suggest it. A character with no readable sheet is not immune.
- **Privacy.** The escape DC, who noticed a hider, an NPC's roll and another player's total never reach a player: the views build the player's copy apart, and the leak tests cover each read and write.
  Contest events are not undoable and close the undo chain.
- **Rules passed.** A contest's start event keeps the rules the master went past, and the line of its resolution shows them ([who reads](combat.md#the-masters-warning)).

## Asking for a roll: the group check

The group check is also how the master asks one, some or all living player characters for a skill check, an ability check or a saving throw (`skill_key` `skill:x`, `ability:x` or `save:x`) outside a combat.

- `character_ids` (empty: the whole party) are checked against `CombatParty` (living player characters of the campaign, no NPC, no repeat) and become `group_check_members` rows.
- `group` (optional) becomes `group_checks.is_group`: unset it is true when no ids are named and false when some are; an explicit true needs two characters or more.
- The roll path is the check's own (`rollMember`): `SceneOptions` gives the check or save bonus from the derived sheet, `checkModeInLight` the advantage (with `check` false for a save; [the light on Perception](scenes-and-stage.md#rolling), which `not_by_sight` leaves out), then the Bardic Inspiration and Lucky holds (see [Held rolls](held-rolls.md)), the physical dice and the Helps.
- The effects on the character count as on a scene roll (`addMemberEffects`, `withEffectDice`): their dice (Guidance, Bless, Bane) and flat bonuses (Pass without Trace), in a combat or out of one.
  `CheckRoll.modifier` stays the sheet's number; `total` counts the effects, and each one is a note of kind `effect_bonus` ("Orientação +1d4: 3", "Passos sem Pegadas +10"), "Outra fonte" to the player when the master hides it (`effectNotes`, `rollnote.Note.Proto`).
  The number that goes to the held-roll gate includes them, so the question's d20 shows it; the one-time effect ends only when `keepMemberRoll` writes the roll.
  An answer counts, for each die, only the face kept for its giver ([Held rolls](held-rolls.md#the-registry-and-the-one-answer)).
  A kept roll keeps the faces of those dice ([Held rolls](held-rolls.md)).
  At a physical-dice table the faces come in `extra_die_faces` (`RollGroupCheckRequest` and `RollForPlayerRequest`); with the app's dice the server rolls them and ignores the field.
- The master's copy of a member who has not rolled carries the mode the roll will have (`CheckOption`), so the master who types the dice knows how many faces to type. A player and the table screen have none of another member's.
- A save that fails with no die (as on a scene, [Rolling](scenes-and-stage.md#rolling)) is decided from the same `checkModeOf`: `rollMember`, and so `RollForPlayer`, keeps a roll with no faces and why, and the verdict counts it as failed whatever the DC.
  While a d20 of the member's save for the check waits for an answer, that d20 decides: `rollMember`, `RollForPlayer`'s included, refuses another roll with the refusal of the question that waits, and neither `your_option` nor the row says `auto_fail`.
  `your_option` says it to the member's player, and the unanswered row (`GroupCheckMemberView.auto_fail`) to the master alone; both are read from the character's conditions and hit points on each read, so it goes when they do. Closing the check keeps nothing about it.
- `CloseGroupCheck` works out the half verdict only when `is_group`.
  The master reads the verdict once it is settled: closed, enough passed already, or not even every missing answer passing would be enough (`groupverdict.Settled`).
  A player reads it only on a closed check with the DC shown.
  The view sets `group`, `save` and (master only) `asked_count`, and leaves `passed_count`, `needed` and the verdict out for a request judged alone.
- A player who was not asked gets no view (`GetGroupCheck` answers none) and cannot roll (`NOT_IN_GROUP_CHECK`).
  The `group_check_changed` hint stays content-free for everyone (RN-10, RN-20).
- The master's `RollForPlayer` waits for no one.

## The bonuses of a check

Both sides of a contest, and a Hide, add the flat bonuses of their lasting effects that apply to ability checks (`roll_bonus` of checks, `check_bonus` of the skill): `prepareCheck` and the answer options go through `withCheckBonus`, which reads them with `checkBonusesOf`, the reader the other checks use.
A bonus to saves or to attacks never enters a contest.
Each bonus is a note of the roll (`effect_bonus`, "Marca de Nanquim +3"; it says nothing of advantage, `contestrule.NotesMode` skips it); an effect the master hides reads "Outra fonte +3" to the player and by name to the master alone (RN-10), decided when the roll is read (`rollnote.Note.Proto`), not when it is kept.
The notes follow one hiding rule: a note whose source the master hides (`rollnote.Note.Hidden`, set from `advantage.HideFor` when the notes are made and kept with the roll, beside `Shown` for a source judged readable) reads "Outra fonte" (kind `other`) to a reader but the master, keeps its advantage or disadvantage, and a bonus keeps its value. A note stored with neither flag reads as hidden, unless it is the roller's own act (an Inspiração, Palavras de Interrupção).
The master reads every note in full.
`TestTheNotesOfAContestRollFollowTheHidingRule` holds the rows for a contest start, a contest answer, a Hide and a group check.

## The floor of a check

The d20 of a group check (`memberRollOf`), of either side of a contest and of a Hide counts the floor of its kind as the scene check does.
The floor is the higher of Reliable Talent's 10 and the table's [`roll_minimum`](../rules-table-content.md#roll-minimum) for checks; a tie keeps Reliable Talent.
The roster says per check whether the character has Reliable Talent (`SceneOption.ReliableTalent`, read by `numbersOf` into `contestrule.Numbers.Reliable`).
`rollCheck` and the held-roll gate (`rollSpec.Floor`) count a face below the floor as the floor, and the stored roll keeps the number it counted as in `counted_as`.
`CheckRoll.treated_as` and `treated_as_source` (the content key of the feature that gave the floor) are set only when the number changed; `total` already uses it.
A creature has none.
