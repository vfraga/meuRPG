# Reactions

One mechanism covers every reaction the SRD gives a creature: the reaction window (PM-04).
A window opens when something a reaction can change happens, and the action that caused it waits: nothing of it is written until every window of its group is answered or closed.
The code is `combat_reactions.go` and `combat_reaction_*.go`; the answer is `AnswerReaction`.

## Windows

`Encounter.reaction_windows[]` is backed by two tables: `reaction_windows` (one row per reactor and trigger, with a `group_id` for the windows of the same trigger and a `step` for two-step ones) and `reaction_holds` (the request of an action that waits).

| Reaction | Trigger (SRD 5.1) | Held until answered |
| --- | --- | --- |
| Shield | A hit on the reactor, or Magic Missile | The hit's damage roll (`AWAITING_REACTION`). Offers the slots and, for a creature with the Innate Spellcasting grant, a use of its resource |
| Uncanny Dodge | A hit the rogue sees, after the damage is rolled | The damage landing: halved, rounded down. The rogue's feature and the Hunter's Superior Hunter's Defense pick both set `ReactionStats.UncannyDodge`, so a sheet with both opens one window |
| Deflect Missiles | A ranged weapon hit on the monk | The damage landing, less 1d10 + Dexterity + monk level; at 0 it is caught and, for 1 ki, thrown back with `RollAttack(catch_window_id)`. The server builds the attack from the missile (its dice plus Dexterity, proficiency plus Dexterity to hit, 20/60 ft) and ignores `attack_key`. The second-step prompt (`DeflectMissilesThrowPrompt`) carries the missile's name and bonus; closing that sheet without a roll passes the window (the missile is kept) |
| Hellish Rebuke | The reactor was damaged by a creature it sees within 60 ft, and survived | Nothing: it happens after. Offers the Infernal Legacy (the Hellish Rebuke grant of the trait: a 2nd-level cast, once per long rest, from its own use and its Charisma DC) and the slots; the NPC aggressor's save is the master's (second step) |
| Counterspell | A cast by a creature the reactor sees within 60 ft | The whole cast (held with its request and replayed after); the countered cast still spends its slot. The check adds `ReactionStats.CheckMod`, the sheet's ability check bonus for the spellcasting ability (`rules.AbilityCheckBonus`, Jack of All Trades included) |
| Cutting Words | An attack roll (a weapon's, a cantrip's or a spell cast from a slot with one target), an ability check in combat or a damage roll of a creature of the other side that the bard sees within 60 ft; of a creature of its own side too, other than the bard, when its switch "também nas jogadas de aliados" is on | The roll (the bard answers before the die is thrown). A creature that cannot hear or is immune to charm opens no window (`cuttingWindowOf` refuses it, `rollerCanBeCut`), and neither does one the bard's player cannot see (`reactorSees`: a hidden NPC, the fog). The sheet setting asks for checks only in "todos". `cuttingWindows` skips the bard's own roll and a same-side combatant whose stats show no switch, before any kit (`allyWithoutCuttingWords`); `cuttingWindowOf` keeps the full test: it tests the side and refuses a bard of the roller's own side unless the bard's switch (`ReactionStats.CuttingAllies`, set with `SetCuttingWords`, read on each roll) is on; an open window keeps what it opened with. The checks held are the initiator's roll of a contest (`StartContest`), the answer to a contest (`RespondContest`) and a `Hide`; the spell attack joins the Counterspell windows of its cast. See [Cutting Words on a check](#cutting-words-on-a-check) |
| Protection | An attack on a creature of the reactor's side within 5 ft of the reactor (not the reactor itself), by a creature the reactor sees, while the reactor wields a shield | The attack roll (before the d20): the roll gets disadvantage |
| Feather Fall | A fall of a pit trap (`fall_ft` of the preset) within 60 ft, seen or not, except an NPC the reactor's player does not see (`reactorKnows`) | The fall damage (`AWAITING_REACTION` trap damage); up to 5 creatures saved |
| Slow Fall | A fall of a pit trap (as Feather Fall's) whose damage a player's monk of level 4 or higher took | The monk's own fall damage (`AWAITING_REACTION`, held with Feather Fall's in one group, in initiative order); `answerSlowFall` takes 5 times the monk level off it (`reduceFall`, the cuts kept in `fall_cuts`) and spends the reaction, which closes any other window of the monk. The prompt carries the depth and the points, never the damage; only the master's result has the damage before and after. An NPC, a monk below level 4 and a monk with no reaction open none. The `feature:slow-fall` button stays for a fall that already landed |
| Opportunity attack | A creature leaves a reach | The mover's turn (its own offers, shown as a window; see [Movement](movement.md#opportunity-attacks)) |
| Contest | A grapple, shove or escape that waits for the defender's roll or the shover's choice | Nothing: the contest row itself. Answered with `RespondContest` or `ResolveShove`, never `AnswerReaction`. Opened by `syncContests`, closed by itself when the contest no longer waits (see [Contests](contests.md)) |
| Hidden reveal | A player's area spell hit hidden creatures and the table asks ("Perguntar a cada vez") | The turn: the master reads it as a window (`HIDDEN_REVEAL`) and answers with `ResolveHiddenReveal` |
| Dismount | A mount knocked prone, or an NPC mount at 0 hit points, under its rider (see [Mounted combat](movement.md#the-riders-dismount)) | The turn (`REACTION_PENDING`); the rider's reaction. Answered with `AnswerReaction`: use lands the rider on its feet, pass throws it prone |
| Mount save | A mount moved against its will, or its rider knocked prone while mounted (see [Mounted combat](movement.md#the-riders-save)) | The turn, a move, a mount and a dismount (`MOUNT_SAVE_PENDING`), answered with `RollMountSave` (the app's die or a physical die; no reaction is used) |
| Concentration save | Damage that lands on a concentrating creature (DC 10 or half the damage), or the master asking it for hit points taken by hand (`AskConcentrationSave`); 0 HP ends it with no save | The attack that dealt the damage (`CONCENTRATION_SAVE_PENDING`); an asked save that waits holds the combat too, except that of a hidden NPC, which holds nothing (answered once the NPC is no longer hidden, it is told and logged as any save's). Answered with `ResolveConcentrationSave` (the app's die, a physical die, "Deixar o mestre rolar por mim" or the master's "keep") |
| Effect save | An end-of-turn or start-of-turn save of a lasting effect, or the save a spell zone asks of a player's character or of an NPC with Legendary Resistance and a use left (`EFFECT_SAVE`) | The turn (see [Lasting effects](lasting-effects.md), [Spell zones](spell-zones.md)) |
| Master check | The table rule "Reações dos inimigos" set to "Sempre" (`MASTER_CHECK`): a one-tap check on every attack, hit, cast and damage of a player against an enemy, so the pause says nothing; a window of a bard of the player's own side never stands for it, only one of a reactor of the other side does | The action |
| Parry | A melee weapon hit on an NPC whose stat block has Parry: the server decides it with no window; a window only when the master asked to be asked (see [Parry](#parry)) | Nothing by default; the hit's damage roll (`AWAITING_REACTION`) in "Perguntar" |
| Readied action | The master's `FireReadied` on a waiting `readied_actions` row (`READIED`) | Nothing: the readier answers with the held action, which runs as a reaction ("Usar"), or lets it pass. A readied attack's roll still waits for the windows any attack roll opens. A move is walked with `MoveCombatant` and offers opportunity attacks. A spell is cast at Ready and released as a reaction, and Counterspell can stop its release. See [Readying](readying.md) |
| Legendary Resistance | A player's spell whose saving throw reaches a creature with the trait and a use left, or a hit rider (Stunning Strike, an Open Hand technique, a creature's rider) whose save it makes, passed or failed; a player's cast waits only for a creature its caster's player sees (`LEGENDARY_RESISTANCE`) | The cast or the rider's answer (hold kind `cast` or `hit_rider`), with the d20s and effect dice of its saves |

The Legendary Resistance window has no reactor: the master alone turns the failures he picks (`creature_ids`, one use each) or passes.
When every such save passed, the window offers nothing and he passes.
The cast, or the answer to the rider, then settles with the same dice.
The window of a creature that the caster's player does not see holds nothing and only the master reads it, with no wait line ([Creatures](creatures.md#legendary-resistance)).
The damage its answer lands is the area's one roll, already made or still to come.
`holding` is the one place that says which open windows hold.
A zone's save against such a creature has no hold: the master answers the zone's `EFFECT_SAVE` window, which only the master reads, with the roll and the choice of the trait.
That window holds nothing when the player of the zone's owner does not see the creature.
A damage roll that asks a concentration save, or an effect's save on damage, of a creature no player has, unseen by the player of who dealt the damage, opens a window that holds nothing too (`markUnseen`, from the damage's attacker).
Outside a late answer of the master's, a damage with no attacker, or dealt by a creature of the master's, opens one that holds.
In a late answer, every window on a creature the answer's roller does not see holds nothing.
[Creatures](creatures.md#legendary-resistance) lists the saves that are not offered the trait.

`AnswerReaction` answers a window: "Usar" (with the slot, `use_racial`, the die, the creatures of a Feather Fall) or "Deixar passar".
It is the reactor's player, or the master for an NPC's and, to answer for the player, any.
`UseReaction` and `DeclineReaction` are the Shield's two answers kept for clients that still send them; they act as `AnswerReaction` on the hit's Shield window.

## Shield

When a non-critical blow hits a player character who can cast Shield now (prepared, with a free slot, reaction free, standing), the pending damage is born `AWAITING_REACTION`, not `AWAITING_ROLL`.
The attacker sees "esperando a reação"; the hit player and the master get the notice in `GetEncounter` (`reaction_prompts`, by who sees: the master all, the player their own character's, without the attacker and without the blow's total).
The player decides without knowing the total, as at a table.
The Shield window opens after every reaction that lowers the attack roll.
Cutting Words, Protection and Counterspell hold the action before its outcome is applied, and the replay of the held action opens Shield from the hit that is left.
A cut that turns the hit into a miss opens no Shield window and spends no slot, and a countered Magic Missile opens none either.
The master's trigger carries the total after the cut; the player's prompt carries no total and no die.
A creature whose Innate Spellcasting lists a reaction spell with uses a day (the Couatl's Shield) gets the use as one more `SlotChoice`, with `resource` set to the resource key and `free` and `total` counting uses.
Answering with that `resource` counts one use under `res:<resource>` in the combatant's `slots_used`.
The undo gives the use back, as it gives a slot back.
The same path serves any reaction spell the window handles.
The attacker's sheet follows the answer: on each `encounter_changed` it reads `GetTurnOptions` again, a pending damage that is gone (Shield stopped the hit) turns the result into a miss, and one back in `AWAITING_ROLL` goes on to the damage.
The player learns only that, never the armor class.
The master's line of each hit compared with the raised class has that class, whether Escudo stopped it or not, the other hits that still waited included.

```mermaid
sequenceDiagram
    actor M as Master (attacks)
    participant S as play (server)
    actor J as Hit player
    M->>S: RollAttack(Captain, target: Pensantus)
    S->>S: the d20 beats the AC, not a critical, and the target can cast Shield
    S-->>M: Hit, pending damage AWAITING_REACTION
    S-->>J: encounter_changed, reaction_prompts in GetEncounter
    alt The player uses Shield
        J->>S: AnswerReaction(window, Usar, slot level)
        S->>S: spends the slot and the reaction, ac_bonus = 5, compares the stored total with AC + 5
        alt The total fell short
            S-->>J: STOPPED, the pending damage is discarded and the log says Shield held it
        else Still hits
            S-->>J: STILL_HIT, the pending damage goes to AWAITING_ROLL
        end
    else They let it through, or the master answers for them
        J->>S: AnswerReaction(window, Deixar passar)
        S-->>M: the pending damage goes to AWAITING_ROLL
    end
    M->>S: RollDamage(pending_id)
```

`RollDamage` and `ApplyPendingDamage` on a blow waiting for the reaction give `REACTION_PENDING`; the attacker's `EndTurn` gives `PENDING_DAMAGE` (only the master passes, discarding).
The +5 stays in `combatants.ac_bonus` until the start of the character's next turn (`ResetCombatantTurn`): every attack in the meantime uses the sheet's AC plus the bonus, and the bonus never alters the sheet (RN-04).
When Shield turns a hit to a miss, the master's line of the attack has the raised armor class, also for another waiting hit the same Shield stopped.
No player's line has an armor class.
Magic Missile compares no armor class, so its line has none.
The opportunity attack is `RollAttack` with `as_reaction`: a melee attack off turn spending the reaction in place of the action.
The familiar of the Pact of the Chain has none: its `as_reaction` attack is one its warlock gives up ([creatures](creatures.md#what-the-combat-does-with-a-creature)).

## Parry

The server decides an NPC's Parry on its own, with no window.
A window would tell the players, by the wait, which NPCs have a reaction (RN-10).
The decision is made where the attack is resolved, before the attack's event is written.
It parries when a melee weapon attack hits an NPC whose stat block has Parry and the Parry's bonus turns the hit into a miss.
That is, the attack total is below the armor class the hit was compared with plus the bonus.
That armor class includes cover, an active Shield spell and an effect's armor class bonus.
Then the server spends the creature's reaction and the attack is a miss: no pending damage opens and no rider is offered.
The attack reads as a miss to a player, plus one line of the Parry.
When the bonus would not turn the hit, nothing happens: the hit goes on to its damage, the reaction stays free and nothing waits.
A critical hit is never parried: it hits whatever the armor class.
A hit made with Stroke of Luck is not parried either: the rogue spent the feature on a hit.
The creature has one reaction a round, so a second hit of the same round finds it spent; it returns in `ResetCombatantTurn` at the start of the creature's turn.

The server parries when all of this holds:

- the target is an NPC with a Parry in its stat block (`ReactionStats.MonsterReactions`) and its mode is not "Perguntar";
- the attack is a melee weapon attack: a melee attack of the attacker's sheet that is not a spell, and, for a thrown melee weapon on a map, a target within the weapon's melee reach;
- the hit is not a critical one, and was not made with Stroke of Luck;
- the creature can react: `reaction_used` is false, it is not defeated, surprised or incapacitated (`incapacitating`), and no effect takes its reactions;
- the creature sees the attacker (`reactorSees`; see [Who sees whom](#who-sees-whom));
- the creature has no Shield slot (a creature that can cast Shield keeps its Shield window);
- the bonus turns the hit into a miss.

The app does not know what the creature wields, so it takes it that the creature wields a melee weapon.
The Parry's line is a `reaction_used` event (`reaction.auto`, no pending damage) written just before the attack's own event, and the attack's event keeps it (`parried`).
The undo of the attack gives the reaction back, and takes the line along.
The line is never an action of its own to undo.

### "Perguntar"

The master can switch a creature to "Perguntar" with `SetMonsterReactionMode` (master only; `ask` true or false).
The mode is the key `parry_ask` (1) in `combatants.creature_spent`, so it ends with the combat; the event is `monster_reaction_mode_set` (secret, no log line).
Only an NPC whose stat block has a Parry has a mode: any other combatant is refused with `invalid_argument`.
The master reads the mode in `Combatant.parry_ask` of the creature; a player's copy never has the field.
A melee weapon attack that hits a creature in "Perguntar" waits in a window of kind `parry` (`parryWindows`, `combat_reaction_parry.go`).
The window belongs to the master, who answers for the creature: "Aparar (+N CA)" or "Deixar passar".
The hit is held as the Shield's is: its pending damage is born `AWAITING_REACTION`, and the d20 is kept in it (`attack_total`, `attack_armor_class`).
"Usar" spends the creature's `reaction_used` and compares the kept total with the armor class the roll was compared with plus N, so nothing is rolled again.
A total below it is a miss: the pending damage is discarded.
Otherwise the pending damage goes to `AWAITING_ROLL` and the hit lands.
"Deixar passar" lets the hit land and keeps the reaction.
The bonus is not stored on the creature: it holds for that one attack (the Shield's +5 is `combatants.ac_bonus` until the creature's next turn).
The window opens under the same conditions as the automatic Parry, but also when the bonus cannot change the outcome.
A second hit of the same round finds the reaction spent and opens no window.
The table rule "Reações dos inimigos" ([above](#who-reads-what-rn-10-rn-20)) applies as to any NPC reaction: with "Sempre" the Parry window (in "Perguntar") takes the place of the master's check.

`reaction_window_opened` and `reaction_window_closed` go to the master only: the creature has no player.
The attack's own response and the combat's change hints are the ordinary ones.
The change that sets the mode sends its hint to the master only.

## Who sees whom

`combat_sight.go` is the one place that turns two combatants into a `sight.Look` (`play/sight`, a pure package): `eyes.perceives` for one pair, `eyes.seesMover` for the mover of an opportunity attack and `Service.sees` for a reaction window.
The reaction windows that ask for sight (through `reactorSees`, which adds the 60 ft range), Protection, the reaction features (`watches`), the opportunity offers and the master's warning all ask it.

| Fact | Effect |
| --- | --- |
| The master's hidden mark, or an NPC the reactor's player does not see | A player's character does not see it, whatever its senses |
| Unnoticed hide, or a blinded observer | Only blindsight and tremorsense reach the subject |
| Invisible subject, not outlined by Faerie Fire | Only blindsight, truesight and tremorsense reach it |
| Tremorsense | Passes walls, light and clouds; only for a subject that is not in the air (`eyes.inAir`: the `airborne` the combat keeps, asked of the mount for a mounted pair) |
| Truesight | Sees the invisible and into magical darkness; not a hide |
| Devil's Sight | Sees in magical darkness, at the range of the stat block's darkvision |
| Deafened observer (also inside a Silence) | Loses the blindsight of Echolocation and Blind Senses (`Senses.BlindsightNeedsHearing`) |
| A range | Counts only when both have a square on a map; a map without fog asks no walls or painted light, and asks the clouds and Darkness of the combat's zones (`eyes.haze`) |
| Mount and rider | For the mover of an opportunity attack, seeing either counts |

A player's character looks with its own sheet's senses from the squares of its space, and its player must also see the creature.
The hand offer (`refuseUnsensed`) asks the same with no fog and no haze (`eyes.byHand`), so ranges count and light, walls, clouds and Darkness do not.
A rule that asks for no sight does not ask `perceives`: Feather Fall (`reactorKnows`) asks the 60 ft range and `eyes.knows`, the RN-10 half of the row above, so a blinded reactor is asked about an invisible companion and never about a creature its player does not know of.
An attack roll asks what each side perceives of the other, with its senses (`eyes.pair`, `combat_advantage.go`).

## Protection

The Protection fighting style (`protectionWindows`, `combat_protection.go`) opens its windows in the same group as Cutting Words, from `holdAttackRoll`: the attack is held before its d20 is rolled.
A shield-bearer gets a window when it has the style (`ReactionStats.Protection`), can react (reaction free, conscious, not surprised), sees the attacker (any distance; see [Who sees whom](#who-sees-whom)), stands within 5 ft of the target and is neither the attacker nor the target.
The target must be on the reactor's side and the attacker must not: the style shields a neighbor, so a bearer is not asked to hinder the attack of its own side on an enemy.
A combat without a map opens none, since the 5 ft are not known.
`ReactionStats.Protection` is true only when the sheet has the style and the shield counts: `Derived.ShieldIdle` (a two-handed weapon on the sheet, see [Rules](../rules.md)) turns it off.

A used Protection spends the reaction, closes the other Protection windows of the attack, and the replay of the held attack reads `replayState.protectors`.
`applyProtection` (called from `rollD20`) adds the `protection` source to the attack's mode, which resolves with the others (advantage and disadvantage cancel).
The request was made under the mode the screen showed, so a requested mode equal to the mode before the reaction is dropped; a mode the caller chose differently, or a master's answer to a mode request, wins.
The dice follow the new mode: typed dice are kept (the first ones) and a missing die is rolled in the app, so a physical d20 typed before the reaction is joined by a server die.
The roll's sources read "Proteção de <name>: desvantagem" to the master and to whoever sees the bearer, and "Outra fonte: desvantagem" to a player who does not.
The prompt carries the attacker and the protected creature only when the reader sees them.

The replayed attack's event keeps `protected_by`; the undo of that attack (the used window's own event never closes the undo chain, `chainProtection`) gives the bearers' reaction back, and the master can make the attack again.
A spell attack cast from a slot (`CastSpell`) opens no Protection window.

## The bard's Cutting Words settings

The bard's Cutting Words settings are `Combatant.cutting_words` (`ask`, `allies`, `uses_left`).
A player's character with the feature has the field, dead or alive (`ReactionStatsWithDead`), in the copy of its owner and of the master (`cuttingWordsView`).
Another player's copy never has the field.
`CuttingWordsPrompt.roller_ally` is true when the roller is on the reactor's side.
The allies switch ends with the combat: `resetCuttingWords` calls `CombatRoster.ResetCuttingWordsAllies` for each combatant backed by a character, a player's or an NPC's, when the combat ends (the master ends it or the game session ends) and when the combatant leaves.
"Perguntar" is not touched: it lasts past a combat.
A change of the settings by the owner or the master tells the open combat (`PublishOpenEncounterChanged`), with a revision-0 hint (the combat's own revision does not change), so every view reads it again live.

## Cutting Words on a check

A check is held as an attack roll is (`combat_cutting_checks.go`): `holdCheck` opens the Cutting Words windows with `Roll: "test"`, keeps the request in a hold of kind `contest`, `contest_answer` or `hide`, and the handler returns before anything is spent or rolled.
When the windows are answered the replay runs `startContest`, `respondContest` or `hide` again as the original caller, and `rollFor` takes the die off the total (`cutRoll`) and adds a note "Palavras de Interrupção: −N" to the roll, so the contest compares the cut number.
A spell attack from a slot is held in `holdCast` beside the Counterspell windows (a single target only, because the die cuts one roll) and the replay lowers the spell's attack bonus, as `RollAttack` does for a weapon.
The window opens before the roll, so it names the roller and never a total; a roller the bard's player does not see opens none, and in "Sempre" a player's check against an enemy waits for the master's check unless a window of a reactor of the roller's other side opened (a window of a bard of the roller's own side never stands for it).
The rolls with no window: a check of a player outside a combat (a group check, a scene check, a trap search, a puzzle hint) has no encounter to hold a window in, and a roll the player leaves to the master (`defer_to_master`) is held when the master rolls it.
The Help action rolls nothing.

**An NPC's check outside a combat** (`npc_check.go`, `npc_check_answer.go`, `npc_check_list.go`; the plain-value rules are in `play/cutting`).
`RollNpcCheck` (master) rolls the creature's d20 either way (the master is exempt from the dice mode).
`npcCheckBards` picks the bards: a party character of a player, not reserved, with Cutting Words in "todos", hit points above 0, a Bardic Inspiration use left, the creature not immune to being charmed.
Sight: the creature's own token is read first, and a token the master hid is seen by no bard, whatever the box says, whether or not the bard has a token and whether or not the map has a grid.
`mapTokensOf` reads the tokens of a map with no grid too, as `Unmeasured`: they are placed but measure nothing.
When the creature's token and the bard's are both on the grid of the session's current map, the server measures the 60 feet (`grid.RangeFt`) and, on a fog map, what the bard's player sees.
Otherwise the master's `bard_sees` box ("Os bardos veem a criatura e ela os ouve") decides.
On either path only the bards whose player is among the viewers of the open scene are asked.
The viewers are the whole table when no scene is open or it is open to everyone, and they are read whether or not the creature is on the stage.
A bard outside them has no ask, no hint and no offer.
Cutting Words needs the bard to see the creature and the creature to hear the bard.
There is no source for "deafened" outside a combat, so the box carries the hearing.
With nobody to ask the check settles at once (event `npc_check_resolved`, whose payload keeps `nobody`).
`nobody` is the first reason that applies: no bard can cut a check, the creature is immune to being charmed, its token is hidden, or nobody sees it.
`NpcCheckRead.nobody_reason` reads it, in `RollNpcCheck` and again in `GetNpcCheck`.
Otherwise one `inspiration_holds` row of kind `npc_check` and one `npc_check_asks` row per bard keep the check.
The hold has `character_id` the NPC, `user_id` the master, `faces` the d20 and `total` the d20 plus the bonus.
A creature with no known bonus rolls +0 and the read says `modifier_known` false.
The bards are asked in order, and only the first with state `asked` reads or answers.
The answer is the `cutting_words` arm of `AnswerHeldRoll`.
The bard's die follows the bard's own dice mode, and a typed face is checked against the die's sides.
It spends only the Bardic Inspiration use, then tells the bard's vitals.
A bard at 0 hit points, or whose setting is not "todos", cannot cut at the answer (`NOT_AVAILABLE`).
A pass skips the feature, setting, hit-point and use checks.
The key of an answer keeps the hash of its body (`npc_check_asks.answer_hash`), so the same key with a pass for a cut, or with another face, is a reused key.
The check settles when the last bard answers or the master calls `SkipNpcCheckAsks` ("Continuar sem esperar").
The skip closes every ask still open and is the way out when the bard whose turn it is cannot answer.
The settled total is the d20 plus the bonus minus the dice cut.
Every settle writes `npc_check_resolved` for the NPC (`character_id`) in the master's name (`actor_user_id` the hold's `user_id`), whichever bard's answer was the last.
No check is rolled or answered while any combat is open, set up or running (`COMBAT_OPEN`).
A combat that starts settles each check still held as a skip, in the combat start's own transaction (`settleOpenNpcChecks`, called by `startWrite`).
So does the next `RollNpcCheck` of a new key, at its start, in its transaction, with the hints to the master and to the bard that was asked.
So one check is held at a time; a retry of a key replays before that and settles nothing.
The session that ends settles the open checks as a skip and then deletes every `npc_check` hold of the campaign, the settled ones too.
A settled check keeps its hold and asks while the session is open, so `GetNpcCheck` reads it again.
The question names the creature only when the bard's player may know it (seen on the map, or in the scene with the stage and the box on) and the master does not hide it after the roll.
Otherwise it says "uma criatura".
The picker (`ListNpcCheckPicker`) lists the NPCs on the stage, the NPC tokens on the current map and the SRD `monster_key` asked.
It has no "all the living NPC characters".
Each candidate says whether it is `hidden` from the players (the stage mark, or a hidden token).
Each candidate says whether the current map measures it (`map_measures`).
The map measures it when its token and the token of a bard that would be asked, whose player is among the viewers of the open scene, are both on the grid of the map.
Then the server measures the 60 feet and the sight and the app asks for no checkbox.
`GetNpcCheck` (master only, `permission_denied` for a player, `failed_precondition` with no open session) answers with the latest check rolled in the open session, held or settled.
That is the last `npc_check_held` event, or the `npc_check_resolved` event of a check that had no hold.
The resolved event of a held check is no roll: it may be written after the next roll's.
The answer holds until the next check is rolled or the session ends, as `GetGroupCheck` answers with the latest group check of the open session.
It is not sent to anyone else.
The hold waits for the bards' dice, never for the NPC's.
`DeleteOrphanInspirationHolds` and `DeleteInspirationHoldsOf` leave the kind alone, and `ListOpenInspirationHolds` does not list it.
So an open check never makes `heldRefusal` or `INSPIRATION_PENDING` refuse a roll of the NPC (as a combatant or not).
A hold left from an earlier session is forgotten when it is next read, and only for the master or a bard of that check, in its campaign.
**What is judged when** (an NPC's check outside a combat).
At the roll (`RollNpcCheck`) these are judged: which bards qualify (the feature, the setting "todos", hit points above 0, a use left), that the creature is not immune to being charmed, range and sight (the 60 feet and the fog on the map, the box without a token pair, a hidden token) and the scene's viewers.
That decides who is asked, in what order, and whether each question may name the creature (`npc_check_asks.creature_seen`).
At the answer (`answerNpcCheck`, when the bard cuts) the feature, the setting "todos", the hit points and the uses left are read again: the bard's sheet and vitals are read at the answer.
Range and sight are not judged again: the creature may have moved, and the check was rolled when it was in sight.
A pass skips the feature, setting, hit-point and use checks.
A pass from a bard whose player the scene is not open to is refused (`not_found`).
At every offer, read and answer the scene's viewers and the hiding are judged (`keepNpcChecks`, before `ListHeldRolls`, `GetNpcCheck` and `AnswerHeldRoll` go on, in a transaction of their own, and only when a check needs it).
An answer from a bard whose player the scene is not open to, or whose question closed or passed with no answer, is told the check is not found.
A creature whose token the master hid after the roll, on the map the check was rolled on, closes the check's open asks as `SkipNpcCheckAsks` does.
The check settles as a skip, and the master and the bard whose turn it is are told.
The map of the roll is `npc_check_asks.map_id`, the session's map at the roll; with no map no hidden token closes the check.
The hide is a write of the maps module, so the check settles where it is next read or answered and not in that write.
A creature the master hid on the stage after the roll reads "uma criatura" in every offer (`npcHiddenNow`), to the bard whose turn it is and to the next ones.
A bard whose character is not a character in play of a member (in the reserve, dead, deleted or with no player), or whose player the open scene is not open to, has its question closed as a pass by the next read or answer that finds it.
`npc_check_asks.bard_character_id` is `NULL` once its character is deleted.
The next bard in play is asked and told with the master, and the check settles as the last answer settles it when no question is left.
A hint reaches only a bard in play whose player the scene is open to, whether the move comes from an answer, the keep or a skip.
A damage roll opens its window in `damageWindows`, for every damage that is not healing: a weapon's, a cantrip's and a spell's.
The window is the same for a player's creature and for an NPC.
The log line of the cut names the die, what it came off (the attack, the test or the damage) and the roll before and after; a player's line says only whether the attack still hit.
While the roll is not written (another window of the group is open, or the replay asks its roller: a Bardic die or Lucky), the line waits for it: the master reads the die and "(aguardando a rolagem)", every player reads "diminuiu", and the event that ends the roll (an attack's, a spell's, a damage's or a check's) completes it ([Combat log](combat-log.md#a-reaction-line-that-waits-for-a-roll)).

## The feature window

A table feature whose `use` has a `trigger` and the economy `reaction` opens a window of kind `feature` (`feature_window.go`).
Two moments open it: a creature of the other side starts its turn (`startTurn`, `openStartFeatures`), and a creature ends a move (`openMoveFeatures`, beside the opportunity offers).
The turn-start window needs the creature within `range_ft` of the owner.
The move window needs it within `range_ft` at the end and outside it at the start of the move.
Only the start and the end square of one `MoveCombatant` count: a creature that crosses the range in one call triggers nothing.
Without a map (RN-25) `openStartFeatures` hands the moment who stands beside whom (`besideNow`): a creature beside the reactor is within every range from 5 ft up (`within`), and the window keeps no distance.
A move opens nothing there, since no move says where it ends.
A window that is open stays when the two stop being beside: `featureGone` does not read the list, and the owner still answers.
`ActionOption.trigger_kinds` tells the app which rows wait for a trigger, and for which moments, so it can say what is asked without a map.
The reactor is asked once about each feature for each creature in each turn (`askedThisTurn`): the window's own row is the mark, and `windowTrigger.turn` keeps the turn key (round and whose turn) it opened in.
A row that is open or answered counts, whatever the answer, so a creature that goes out of the range and in again does not ask again, and the turn-start and the move are one question.
The undo that deletes the window deletes the mark, and the undo of a pass or a use reopens the row, so the mark follows.
The creature's next turn has a new turn key and asks again.
One window opens for each triggered feature of each reactor, all in one new group.
The reactor is a player's character on the map (or, without a map, in the fight), of the other side, with its reaction free, not incapacitated, and the feature has a use left.
The reactor must see the creature (`watches`), and the creature must be a target the feature can aim at.
A creature the reactor does not see opens no window.
A creature the master hid opens one for the master whatever the reactor sees, unless the reactor is blinded and has no sense for it.
`windowTrigger` keeps `key` (the feature), `actor` (the creature), `distance`, `moment` and `hidden`.
The reactor's player reads the creature, the feature, the distance and the moment in `ReactionWindow.trigger`.
The window holds the gate (`REACTION_PENDING`) and the turn waits, as for any window.

**Answering.** `AnswerReaction` "Usar" runs `UseFeature`'s steps with the window (`featureFlow.win`), as a reaction on the creature.
The reaction, one use and the feature's resource are spent, the window closes as answered and the line is the feature's own.
"Deixar passar" writes `reaction_declined` and spends nothing.
The reactor's player or the master answers (`ByMaster`); another player gets `permission_denied`.
A feature with a trigger takes no choice, because the answer carries none (`.use.trigger` is refused at save when the feature has choices).
The server passes the window after 30 s, as the other optional reactions ([The automatic pass](#the-automatic-pass)).

**Closing.** The window is checked again at every settle (`featureGone`): it closes as `trigger_gone`, with the other kinds' quiet path, when the creature is defeated, dismissed, on the reactor's side or hidden since the window opened for the player, or when the feature is not ready (no use or resource left, the reaction spent, nothing to aim at).
A creature hidden after its window opened to the player closes it, so the player reads nothing more of the creature (RN-10).

**Undo.** Only the undo of the move that opened the window removes it while it is unanswered (`DeleteUnansweredFeatureWindow`; the move event keeps the ids in `feature_windows`).
The undo of an end of turn removes the unanswered windows that the end and the next turn's start opened.
The undo of the use reopens the window (`reopenWindowOf`), and so does the undo of the pass.

**RN-10.** A window of a creature the master hid is the master's alone (`windowTrigger.Hidden`).
It opens for any reactor without a sight check.
No player is told: not the stream, not `reaction_wait` (the wait reads "Esperando o mestre"), not `GetTurnOptions`, not the combat read.
The reactor's player cannot answer it (`windowToAnswer` reads it as an invented window).
The master's "Usar" and "Deixar passar" on it write a secret event (`featureFlow.begin` marks the use secret whoever it is aimed at, so an unaimed feature tells no player that a creature came near).
No player reads the line of the use, the reactor's player included.
The reactor's player learns of the spent use from the character: the reaction is used, the feature's row has one use less, the resource is spent.
The leaktest has one row for each moment.

## The settle step and the gate

`reactionGate` refuses the turn's actions and the damage while a window that holds is open.
`ApplyPendingDamage` reads the pending damage first and leaves out of the gate the windows of `savesBeside`: a concentration save, or an effect's save asked on damage, of another creature, whose trigger names a damage with the same `cast_id` (NULL matches none).
The web's `applyHeldReason` works from what reaches it, since a window carries no cast.
For a cast's damage on another creature it leaves out a concentration save of the same dealer and attack, and any effect's save asked on damage.
A damage of another cast, rolled before the save opened, may look the same: there the button is on and the server refuses.
An effect's save of a creature in its own turn may be the turn's end, so "Aplicar" is off beside it.

After every write of a combat, `settleReactions` runs:

1. it closes the windows that stopped being valid (the reactor spent the reaction, fell or is incapacitated, the trigger is gone) with a reason (`reaction.Closure`), but for the Hellish Rebuke's second step below;
2. it lets a hit whose windows are all closed go on to its damage roll;
3. it replays the held actions in the combat's transaction (the same handler as the RPC, with what the answers decided in `replayState`: the countered cast, the Cutting Words die, the halved or deflected damage).
   Replaying a held request with its idempotency key returns the same answer.
4. it forgets the questions about a held roll that wait for nothing ([Held rolls](held-rolls.md#one-way-to-drop-a-hold)).

A second step was paid for by the first, so it never counts the reaction as spent.
While its reactor is still in the combat but cannot act (incapacitated or at 0 HP), a Hellish Rebuke's second step stays open: the spell is cast, and the saving throw is owed.
A Deflect Missiles' second step closes by itself like any other window and tells its reactor why, but it closes as answered (`reaction.KeepsFirstStep`): the reduction stays and there is no throw back.
A reactor who left the combat has no second step, and a gone trigger closes it.

A held action that can no longer happen is dropped with its window.
The replay runs in a savepoint, and `settleReplay` reads how it ended.
A refusal that is the caller's (`rpcerr.Refusal`: `invalid_argument`, `failed_precondition`, `not_found`, `permission_denied`, `out_of_range`, `already_exists`, or a final one) rolls back all the replay wrote, marks the hold `dropped` and writes a secret line with the reason, which only the master reads.
Any other failure aborts the transaction: nothing of the call is written, so the hold still waits.
`db.InTx` tries the call again only after a serialization conflict or a deadlock; any other error goes back to the caller, who can send the answer again.
What the windows' answers spent (the reactor's slot and reaction) stays spent.

`reactionGate` refuses `EndTurn`, a second action, `RollDamage` and `ApplyPendingDamage` (but for a damage beside its cast's own save, above) with `REACTION_PENDING` (or `CONCENTRATION_SAVE_PENDING`, or `MOUNT_SAVE_PENDING`) while a window waits, for the master too (who ends the combat or answers).
A READIED window holds the gate too, from `FireReadied` until it is answered or closes; a second `FireReadied` of its row is `REACTION_PENDING`.
Windows are answered in the initiative order inside a group (`NOT_YOUR_TURN_TO_ANSWER` otherwise); two answers at once settle to one.
A window the reactor can no longer use closes by itself (the Hellish Rebuke's second step above is the exception) and says so, in words, only to its own reactor.
A dismount window that closes this way throws its rider (`fallWithWindow`), because nobody is left to answer it.
Ending the combat discards every window and held action.

## One question after another (client side)

A player has one question on screen at a time, whatever asks it: a reaction window, an opportunity offer (with the attack sheet that answers it) or a contest (the defender's answer, the winner's choice).
`state.questions` (`core/combat/question-queue.ts`) holds which sheet has the screen and whether a question not opened yet waits.
The three hosts read it: `combat/reaction-sheets.ts`, `combat/opportunity-sheets.ts` and `combat/contest-host.ts`.
A host opens nothing while a question's sheet is on screen, and marks a question as opened only when it opens it.
A sheet is settled when it has nothing left to ask: it shows its result, its window or offer is gone, it passed by itself, or its contest, Hide or Help is told.
A settled sheet closes when another question waits for this player, and that one opens.
With no other question it stays until "Fechar".
A window or an offer already opened does not count as waiting, also when the player closed its sheet.
A sheet is not settled while it has a question to answer, a call on its way, the monk's throw back, a roll held for a question or a damage still to roll (`combat/settled-sheet.ts`).
The sheets a player opens for their own action are not questions, except the attack that answers an offer or throws back a missile.
A contest's sheet is the player's own action while they choose and roll, and takes the screen only with a call on its way or a roll held for a question.
From then on it holds the screen and gives way when it has nothing left to ask: the winner's choice, the contest's result, a Hide once made, a Help once done (`combat/settled-sheet.ts`, `holdsQuestionWhile`).
An offer whose attack sheet closes without a roll is asked again.

A roll held for a question (Lucky, Bardic Inspiration) is a question too.
Its sheet opens by itself once (`combat/combat-view.ts`, `combat/held-to-open.ts`), when no question's sheet is on screen and no attack sheet is open, and holds the screen.
Closed without an answer, it is reached from the page's button, which a weapon attack's die has.
The die's sheet is settled when its question is gone (the master answered it, or the roll was taken back).
The server keeps one open die question for each roller and refuses that roller's other rolls until it is answered (`heldBlocked`, `gateOpen`).
So while a weapon die of the player's character is held, the character's questions that need a d20 do not open and do not count as waiting (`core/combat/die-first.ts`).
Those are the concentration save, the effect save, a readied weapon or spell and an opportunity offer.
A readied window whose own sheet asks that die, as its release's, still opens.
A question with no d20 of the character opens as any other.
A sheet on screen that still asks for one of those rolls closes (`givesWayToDie` in `combat/settled-sheet.ts`), and its host asks it again once the die is gone.
No other held die of the character makes a question wait.
A creature's die leaves out only the offer that its held attack answers.

## The start of a wait

`reaction_windows.created_at` is the moment a window's turn to be answered came, not only when the row was made.
Six writes set it, all with the service's clock:

- `InsertReactionWindow`, when the window opens;
- `ReopenReactionWindow`, when an undo opens it again;
- `RestartReactionWindowsAfter`, called by `closeWindow`: the open windows of the group after the closed one (`seq`, which alone orders them) wait from now;
- `KeepAnsweredWindowsOfLeaver`, when a combatant is deleted: in a group whose first open window was its own (the foreign key deletes that one), the other open windows wait from now;
- `SetReactionHoldState`, when a held action is dropped: the actor's READIED window, which took no answer while the action was held, is asked again;
- `DeleteInspirationHold`, when the unanswered die question of an attack's roll is dropped (the roller's READIED window the same way).

`unanswered` (the 10 s before a question comes to the master) counts from it.
An opportunity offer keeps `created_at`, which orders the offers; a pending offer's `answered_at` is when an undo, a dropped held action or a dropped die question of its attack put it back, and its wait starts at `answered_at`, else at `created_at`.

The read sends `opened_at` (that moment) and `open_ms` (how long ago, on the server's clock, as `waited_ms` is for `wait_began_at`) with a window that passes by itself, to the master and to the player it asks, and to nobody else.
Which windows pass is `autopass.Facts.Opened` (`play/autopass`): an optional reaction of a player's character whose turn has come, never a saving throw, a contest, the master's check, a second step, a quiet window, a hidden creature's window or one whose action waits for other reactions or for a die.
An opportunity offer passes when its reactor is a player's character or a player's creature, also when the mover was hidden after the move (no player reads that offer then; only the master does); it has no start while its attack waits.
A table test names every kind of `rules/reaction`, so a new kind has to say which it is.
A window reopened with its die marked keeps `wait_began_at`, which may then be older than `opened_at`: the wait for the die counts from the later of the two.

## The automatic pass

An optional reaction a player does not answer passes after 30 seconds, and the server passes it (`play/reaction_pass.go`).
It passes 2 s after the count ends (30 s, or 120 s from the mark: `autopass.Due`), so an answer sent at the last moment arrives first, and a screen may read 0 s for about 2 s.

**Who keeps the time.** No timer is shared and none is stored: each stream of `WatchGameSession` keeps its own (`passGate`).
The server passes a wait while any page of the session is connected, the master's or a player's.
The table's screen (`WatchTableScreen`) alone passes nothing, and with no page the window waits.
A stream looks when it connects, after an event that moved [the hint number](live-session.md#the-hint-number), at a heartbeat that finds the number moved or a try left over, and when its timer fires.
A look first asks whether the open combat has an open window or a pending offer (`ListWaitingEncounter`), and with none it reads no further.
Otherwise it reads the master's view of the windows (`reactionView`), so the start of a wait is the `opened_at` the screens count from.
It passes each wait that is over, once, and sets the timer to the soonest one still to come.

**The pass.** It goes down the road of "Deixar passar" (`AnswerReaction`'s, or `SkipOpportunity`'s for an offer), as the campaign's master, with a new idempotency key.
Inside its transaction, under the session's lock, the wait is judged again (`combatTx.judge`): the same start, not at a second question, and over by the row's mark and `held_at`.
The road itself refuses a window answered meanwhile, one out of turn and one that is held.
The first to commit wins: the server's pass and a player's "Usar", or the passes of two streams or two instances.
The other is refused (`failed_precondition`, or `aborted` for an offer already answered) and nothing is spent twice.

**After a time with nobody watching.** A wait that was already over when a stream connected gets a whole wait more, counted by that stream from its own start and stored nowhere.
The screens read 0 s until it ends.
A stream that watched all along passes the wait on time, and one that connects later does not hold it.

**Failures.** A look or a pass that fails is tried again at the next heartbeat (25 s).
The stream's first failure is one `ERROR` line and the next ones are `WARN`.
A window answered, undone, marked or passed by another stream is an ordinary refusal and writes no line.
A page that closes does not cut a pass in half: the look runs on a context of its own.

**The record.** The server records a pass that came alone: its own pass of that window.
A page's "Deixar passar" is the master's tap.
It tells the record, with the closed window, to the master and the window's reactor alone.
The screens say "Passou sozinho" from that record, never from their own clock.

**The screens count and send nothing.** The master's screen runs a clock only for a window that came with `opened_at` (`core/combat/auto-pass.ts`, `MasterAutoPass`), so the server alone says which kinds pass.
The time is the server's (`core/combat/wait-age.ts`): `open_ms` as read, plus the time since that read on the screen's monotonic clock, never the device's clock set against the server's.
So a reload, another tab, a sheet that opens late and a re-read count the same, and `unanswered` does not stop the count.
The player's sheets count from the same two fields, and their client never answers by itself.
The opportunity attack offers a player answers, for their character or their creature, count the same way, from the offer's own `REACTION_KIND_OPPORTUNITY` entry.
An offer whose attack was made and waits, on the reactor's own question or on a window of that roll, has no count.
Saving throws, contests, the master's check and an NPC's window never come with `opened_at`.

**The player is rolling.** A physical die takes longer than 30 s to find, roll and type, so when a player taps "Usar" on an optional reaction and moves to the die step, their screen calls `MarkReactionRolling` (the reactor's player alone; others get `permission_denied`).
It is idempotent, writes no event or log line, and stores `rolling` in the window's `trigger` JSON.
The window then carries `rolling` and `wait_began_at` for the master and the reactor, and the wait is `ROLLING_WAIT_SECONDS` (120): 120 s less the smaller of `waited_ms` and `open_ms`, and less the time since the read.
It is still bounded: after it the window passes like any other, and the master can pass it by hand at any time.
The player reads the same countdown on the die step; the master's card reads "Rolando… passa sozinho em N s".
If the call fails the roll goes on with the 30 s clock.
The master's own call on a readied window of a player's character also holds the server's pass while his step is open ([Readying](readying.md#the-windows-second-step)).
The server refuses the mark of a window that is still queued, so a die chosen before the turn is told when the turn comes, if the player is still at the die step or has not gone back.
The window of a readied action is never queued: it is alone in its group.

## Who reads what (RN-10, RN-20)

A player gets only their own windows (`for_you`) and `reaction_wait`, the line the server writes for the whole table ("Esperando o mestre", "Esperando a reação de Pensantus": the name only when the reactor is a player character the reader sees).
Never which NPC, which reaction or why.
A saving throw, an effect's or a concentration's, is in the line (who is waited for and what it holds) only of a member who sees who makes it, or when a player's combatant makes it (`tellsWait`); the master always reads it.
The turn of a creature a player does not see lasts, for that player, until the saving throws that hold it are answered (`playerTurn`). A save that holds nothing, as the one a player's damage asks of a creature they do not see, may still be open when the turn passes.
The Legendary Resistance window has no reactor: a player reads the wait and nothing of the offer, the failed roll, the count or the trait.
The wait itself is visible: that it opens at all tells a player that the NPC has a reaction or a trait (a Shield, a Parry in "Perguntar" or Legendary Resistance).
The automatic Parry opens no wait: a hit it does not turn reads as a hit on a creature with no Parry.
The app does not hide that timing.
A legendary spend, attack or move is refused while a window or hold is open (`REACTION_PENDING`), as every other action of the table is.
The Counterspell prompt carries no spell name or level; a Cutting Words prompt to a bard has no total; the numbers of the trigger (`ReactionTrigger`) are the master's.
A line of the log whose other side (`AttackerHidden`, or the target now) is hidden is the reactor's own player's and the master's (`otherSideHidden`, which the live hint asks too), except the line of Cutting Words, which then names the bard alone. The other side of a Feather Fall is the creatures it saved (`saved_hidden` keeps the ones hidden then): with some of them hidden the others read the line with the rest, with all of them hidden no line. On a map with fog, every player reads the party's characters and creatures among them, and each player the NPCs they saw then (`saved_seen`); with nobody to read there is no line, but for the caster's own player ([Combat under fog](fog.md)).
`AnswerReaction` and `ResolveConcentrationSave` keep the flag with the event (`keepOtherSide`).
`reaction_window_opened` and `reaction_window_closed` go only to the reactor and the master.
The table rule "Reações dos inimigos" (`enemy_reactions`) defaults to opening a window only for an enemy that can react; "Sempre" opens the master's check on every one.
A two-step answer (Hellish Rebuke against an NPC, Deflect Missiles' throw back) keeps who made the reactor's decision in `windowTrigger.ByMaster`: the master rolling the NPC aggressor's save is not "respondido pelo mestre" for a reaction the player chose.

Hellish Rebuke's second-step prompt carries the aggressor's modifier only for the master.

## The master and a spent reaction

An answer given now by the master for an NPC, a creature or a character whose reaction or action is spent is warned (`MasterRuleWarning`, [the master's warning](combat.md#the-masters-warning)) and goes once confirmed; the same holds for an opportunity offer made by hand and for `FireReadied` when the reactor is an NPC. For a player's character as reactor or readier, those two refuse as for a player, since the answer is the player's.
If the window closed meanwhile, the confirmed call gets the window's own refusal and nothing is spent.
A held action that runs again never asks: what it breaks by then goes through and is kept in its event with the rules confirmed before.

## The log and undo

Each reaction is one line (`COMBAT_LOG_KIND_REACTION_WINDOW`) with the master's and the players' text; `reaction_answered`, `concentration_save_rolled` and `concentration_save_asked` (see [Combat log](combat-log.md)) are the session event kinds.
The line of a concentration save names the spell to the master and the reactor's own player alone; anyone else reads that the concentration was kept, with no name, and no line for a failed save.
A used Shield keeps `reaction_used` (undoable), and so do a used Slow Fall and a used Parry (the automatic one is undone with the attack).
A Shield, Parry or Hellish Rebuke let pass, and the master's check on a hit, writes `reaction_declined` (undoable): the undo opens the question again ([Undo](undo.md#a-question-let-pass)).
A used Hellish Rebuke writes `reaction_answered`, undoable in one or two steps ([Undo](undo.md#a-used-hellish-rebuke)).
Where the campaign forces physical dice (RN-18) and the reactor is a player's character, the fire waits as a pending damage for its typed roll (`RollDamage`, by the player, or by the master typed or in the app), as any spell damage there.
The event of the save then has `owed`, the answer's `damage` is 0, and the line gives the save with no amount until the roll, and again if the damage is dropped; the roll, the master's apply and a discard join that line.
A save that takes none of the fire (Evasion) owes nothing.
After a used Counterspell or Cutting Words, nothing older is offered for undo.
The event of a Cutting Words answer cannot be undone; undoing the roll that completed its line puts the line back to waiting.
A spent reaction records its kind and the round in `combatants.reaction_kind` and `reaction_round`.
The kind is the reaction window's key, `opportunity` for an opportunity attack, or the key of the feature whose action is a reaction.
A feature that declares a use and spends the reaction is used with `UseFeature` on any turn, also while an opportunity offer waits for its user: spending the reaction passes the offer over (`pruneOffers`). Its turn options list it enabled off turn while the reaction is free and the combatant can act.
`spendReactionAs` writes the economy and the record together; `recordReaction` (`SetCombatantReactionSpent`) writes the record where another path spends the reaction.
The throw back of Deflect Missiles writes nothing: answering Deflect recorded it.
The start of the combatant's turn clears the record, and so does an economy write that gives the reaction back (the undo).
The view sends `Combatant.reaction_kind` and `reaction_round` to the owner and the master only.
A joint-turn partner reads `reaction_used`, and no other player reads any of the three.
An NPC's record is the master's.
`reaction_kind` is `UNSPECIFIED` when the server has no name for the reaction, as for a feature's.
An undo reopens its window, closes the windows of the damage it takes back and gives an NPC's slot back; the undo of the master's "Não aplicar" on a hit that waited reopens the windows the discard closed (`closed_windows`; see [Undo](undo.md)).
A held action's event closes the undo chain.

## What the SRD leaves out

The app decides, and says so:

- the triggers' "see" and 60 ft come from the Player's Handbook reaction texts;
- a reaction spell cannot be countered by the app;
- an NPC bard's ability-check rolls are not asked (no flow rolls an enemy's checks);
- an NPC's Hellish Rebuke's fire is always rolled in the app (a player's character's is typed where the table forces physical dice);
- Deflect Missiles' free-hand condition is not checked;
- the shield counts as wielded unless a two-handed weapon is on the sheet, and a versatile weapon is one-handed (the sheet has no hands);
- Feather Fall's and Slow Fall's trigger is the pit trap (a creature thrown into a fall by another effect has no window).
