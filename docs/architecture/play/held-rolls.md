# Held rolls

A d20 that may wait for a question is rolled, kept, asked about and settled in one place: the held-roll gate.
The questions are the halfling's Lucky (RN-35), the reroll a table feature gives (behind a switch), a Bardic Inspiration die, and, after the result, the fighter's Indomitable and the rogue's Stroke of Luck (RN-35).
Lucky and the die are asked in that order, so the player decides after seeing the d20 and before the result (SRD 5.1).
The code is `held_gate.go`, `held_store.go`, `held_questions.go`, `held_answer.go`, `held_registry.go`, `held_roller.go`, `held_reroll.go`, `combat_lucky.go`, `inspiration_held.go`, `inspiration_lucky.go` and `inspiration_outside.go`.

## The fifteen kinds

The table below has the fourteen kinds that go through the gate.
The fifteenth, `npc_check`, is not one of the gate's: it is the master's roll of an NPC's check that a Lore bard may cut.
It has no roller's gate and no replay (`rerunNpcCheck` refuses).
`admits` refuses it to every other path: every other arm of `AnswerHeldRoll` and the outside and attack answers read "not found".
The lists of open holds and the forget of an actor's holds skip it.
A combat that starts, the next NPC check the master rolls or a session that ends settles it as a skip.
Its question is the `CuttingWordsQuestion` of the bard whose turn it is, answered by the `cutting_words` arm of `AnswerHeldRoll` ([Reactions](reactions.md#cutting-words-on-a-check)).

Whichever path rolls the d20 asks the same gate.

| Kind (`heldKind`) | Path | Where it is held |
| --- | --- | --- |
| Weapon attack | `RollAttack` (the attack is written under the request's key from the request the hold kept, with the mode the gate pinned in it, so the stored hash is the pinned request's; the request made again gives the written attack back, `retryOfHeld`, and the same key for another request is refused) | `inspiration_holds` |
| Spell attack against one target | `CastSpell` (`inspiration_held.go`) | `inspiration_holds` |
| The effect's saving throw | `RollEffectSave` (a retry of a written save answers with its result read back from the event, the Bardic Inspiration die's sides and face included: the event keeps the die in `Res`) | `inspiration_holds` |
| The concentration save | `ResolveConcentrationSave` (a retry of a written save answers with its result read back from the event: the d20, the Bardic Inspiration die in `Res` and the d20 Lucky rolled again) | `inspiration_holds` |
| Scene check | `RollSceneCheck` | `inspiration_holds` |
| Group check | `RollGroupCheck` | `inspiration_holds` |
| Trap search | `SearchForTraps` (out of a combat, and the Search action of a combat: its roll is the combatant's, in the round, and the action is spent once the d20 waits for nobody) | `inspiration_holds` |
| Puzzle hint try | `TryPuzzleHint` (the try row keeps the die in `bonus_sides` and `bonus_face`, so a retry answers with it) | `inspiration_holds` |
| Death save | `RollDeathSave` (a character at 0 hit points, on its turn; the master may roll for an absent player and then waits for the player's first 10 s) | `inspiration_holds` |
| Contest check | `StartContest` (the initiator's d20) and `RespondContest` (the defender's); one kind, since both are an ability check | `inspiration_holds` |
| Hide check | `Hide` (the Stealth check) | `inspiration_holds` |
| Counterspell check | `AnswerReaction` (the ability check of a Counterspell above the slot's level) | `inspiration_holds` |
| Initiative | `SubmitInitiative` (a player's character in SETUP, or one that came into a running fight; the master may roll for it and then waits for the player's first 10 s) | `inspiration_holds` |
| Mount save | `RollMountSave` (the rider's Dexterity saving throw against DC 10; a retry of a written save answers with its result read back from the event, the Bardic Inspiration die in `Res` included) | `inspiration_holds` |

**Death saves.** The d20 of a death save is gated like a saving throw with no modifier (`deathSaveWrite`): a Bardic Inspiration die the combatant holds or a halfling's 1 keeps it with the counts untouched until the answer, and the die moves the total across 10 (`combat.DeathSaveWith`) but never a natural 1 (two failures) or a natural 20 (back with 1 hit point). The event keeps the die (`Res`, which the undo gives back) and the Lucky reroll. A failed death save is also offered Indomitable once Lucky and the die are answered, and the counts stay untouched until that is answered too. The player's screen shows the question under the counts (`CombatDeaths.held`, read again from the combatant's `held_roll_offer`).

**Contests.** The d20 of each side of a contest is an ability check (SRD 5.1), so a Bardic Inspiration die the combatant holds, or a halfling's 1, keeps it until the player answers. Both paths prepare the check first (`prepareCheck`: the number and the circumstances behind the mode, nothing written), put the d20 through the gate (`gateCheck`) before anything is spent, and finish it with the roll the gate gave back (`finishCheck`): a kept d20 spends nothing, opens no contest and writes no event, and the response carries `held_roll_offer` instead of the contest. Only a player's own check, or the master's for a player's character, can wait (the master after the player's first 10 s); a creature's, an NPC's and a grapple that came from an attack roll as they always did. Both paths share the kind `contest_check`, so the hold keeps the request as an `Any` and `rerunContest` runs the one that asked. A Cutting Words window comes first: the die it takes off is part of the modifier the hold keeps (`gateCheck`), and an answer does not open the windows again (`holdCheck`).

**Hide.** The Stealth check of a Hide is an ability check (SRD 5.1) and uses the same three steps as a contest's (`prepareCheck`, `gateCheck`, `finishCheck`). The d20 is kept before the action (or the bonus action of Cunning Action) is spent and before the attempt is written; the response carries `held_roll_offer` instead of the attempt, and the answer settles it with the die added. A Cutting Words window comes first, as for a contest.

**Counterspell.** The ability check of a Counterspell whose slot is below the spell (`counterspellCheck`) is put through the gate before the reaction or the slot is spent (`counterspellD20`). A kept d20 leaves the window open and writes nothing, and the response of `AnswerReaction` carries `held_roll_offer` instead of the result; the answer runs `AnswerReaction` again with the same request and settles the check with the die added (the line of the check shows it as part of the modifier). A reactor that is not a player's character (an enemy wizard, the master's NPC) rolls at once.

**Initiative.** Initiative is a Dexterity check (SRD 5.1), so `initiativeGate` asks a character that holds a Bardic Inspiration die, or a halfling whose d20 shows a 1, before the total is set. In SETUP the roller is the character alone (no combatant has a die yet) and the die is the one in `character_inspiration`; in a running fight it is the combatant's. The hold is the character's and names no combatant and no round, in SETUP and in a running fight, so it never goes stale with a round; the combat's read hands the question to the character's combatant (`openInitiatives`, for its player and the master) so a reload finds it. Nothing is written while it waits: the initiative stays unset and the player can still be told "Esperando". The die adds to the total, not to the bonus, so a tie is still told by the same bonus. An NPC's and a creature's initiative, and the master's roll for them, wait for nobody.

**Not held, on purpose:**

- a cast with several attacks or targets (Scorching Ray with more than one ray, Twinned Spell) or one that waited for a reaction window;
- the attack cantrips (they hold as weapon attacks through `RollAttack`);
- the master's rolls (the master never waits here);
- the saving throws the app rolls for a target inside someone else's call (a spell's save, a hit rider's, a trap's, a Hellish Rebuke's), because the target's player is not rolling, so they are never offered Indomitable (see Indomitable below).

One exception: a spell's save against a creature with Legendary Resistance and a use left is held for the master, whether it passed or failed, d20s kept ([Creatures](creatures.md#legendary-resistance)). A kept d20 stands: its target does not fail with no die for what changed while the cast or the hit rider waited, and a target that would now fail by itself is counted with the dice as they were drawn (`replayState.asDrawn`): a single d20 as a normal roll, a pair with the die that counted.

For the saves rolled inside someone else's call, a halfling's Lucky is applied automatically: `lucky.Auto` (`play/lucky`) rolls the first die showing a 1 again in the app, and the reroll is kept in `saveRoll.Lucky` or `actionEvent.Lucky`, shown as `DiceRoll.rerolled`.
`luckySaver` gives it to a player's character only, never to an NPC.

## The gate

The path tells the gate what the roll is (`rollSpec`: the kind, the idempotency key, the request to run again, the roller, how the d20 is counted, whether the roller is lucky and whether the path may ask at all), inside its own transaction (`gateEnv`: only the transaction's queries, never the pool).
The gate answers with a `gateResult`:

- **zero:** only for the two paths that roll their own die (the registry's `ownRoll`): the group check, whose `rollCheck` picks the die, and the trap search, whose Perception search rolls a second die. Every other path gets `Held` or `Settled`, also when nothing is asked, because the gate rolls the d20 itself;
- **`Held`:** the roll waits and nothing but the hold is written; the response carries the question (`lucky_offer` or `inspiration_offer`);
- **`Settled`:** the gate decided the d20, with the floor of its kind applied (Reliable Talent or a table's minimum), the Bardic Inspiration die added (`Bonus`) and the die Lucky rolled again (`Lucky`), for the path's event to keep.

The weapon attack asks `heldBlocked` first, before a reaction window can hold the roll, and `heldMayWait` for the mode's dry run (`chooseMode` writes the mode's reason only when the roll goes on, via `keepReason`).

```mermaid
flowchart TD
    A["path: rollSpec"] --> B{"MayAsk?"}
    B -- no --> Z["zero: the path rolls"]
    B -- yes --> C{"an answer in the context?"}
    C -- yes --> D["gateAnswer: load the hold,<br/>refuse an answer already given"]
    D --> E{"which question?"}
    E -- Lucky --> F["luckyQuestion.apply:<br/>the new d20 on the row"]
    F --> G{"does the roller hold a die?"}
    G -- yes --> H["Held: the die's question,<br/>on the new roll"]
    G -- no --> I["gateSettle"]
    E -- die --> I
    I --> J["dieQuestion.apply: spend the die,<br/>close the row under the answer's key"]
    J --> K["Settled: roll, Bonus, Lucky"]
    C -- no --> L{"holds a die or lucky?"}
    L -- no --> Z
    L -- yes --> M{"the hold of this request exists?"}
    M -- yes --> H2["Held: the question again,<br/>nothing rolled"]
    M -- no --> N["forget the stale hold,<br/>refuse an open question"]
    N --> O["roll the d20"]
    O --> P{"a die or a 1 to ask about?"}
    P -- no --> K2["Settled: the d20 as rolled"]
    P -- yes --> Q["insert the hold,<br/>touch the combat if its table says so"]
    Q --> H3["Held: the first question that waits"]
```

## The stores

An attack that waits rolls the d20 of the [duplicates](attacks-and-damage.md#mirror-images-duplicates) first, and the pinned request keeps that face and who reads it (`DuplicatePin`), so no answer rolls it again or judges it again.
An effect that the bearer's attack ends is still on while the roll waits.

A held roll is a `heldRoll`: the faces, the die that counts, the modifier and total, the request to run again, the two answer keys and the Lucky columns.
One store, `inspirationHoldStore` behind `heldStores`, keeps every roll in `inspiration_holds`, the weapon attack included. It is scoped by the campaign and owned by the combatant in a combat and by the character out of one (see below).
A weapon attack's question moves the combat's revision (the combat view lists it); so does the question of any roll held in a combat. `roll_holds` is empty and unused: nothing reads or writes it, and the table stays.

The row is the character's too (`character_id`, the combatant's own for a creature or the copy of an NPC, which the gate does not name as backed), and it records who rolled (`user_id`, the master for an NPC) and `window_hold`. A reaction window's replay keeps its question under the request's own key with `window_hold` set, for every kind of roll a window can hold (a weapon attack, a spell attack, a contest's start or answer, a Hide); a retry of the request never finds it (`byKeyOf` leaves the window's rows out). The gate forgets the stale holds of the weapon attack's own kind only (`ownKindOnly`): the combatant's other rolls refuse it in `heldBlocked`, which a window's replay skips. A spell attack that may be asked about calls `heldBlocked` too, before a window can hold the cast (`castFlow.heldBlocked`), so a caster with a question open is refused at once and never waits for a window just to have the replay dropped.

**Who owns a hold in `inspiration_holds`.** A combatant owns the holds that name it (`combatant_id` and `encounter_id`) and, when a character backs it, those made before the columns were written (`combatant_id` is `NULL`, found by the character). The creatures and the copies of an NPC share a `character_id` with the one they came from and never own through it. A roller out of a combat owns the holds that name no combatant. One question at a time, the character's list of offers and the deletes when a combat starts or ends all use this rule (`holdOwnerOf`, `ListOpenInspirationHolds`, `DeleteInspirationHoldsOf`). A roll held in a combat now names its combatant and combat, and a hold left by a finished combat is no longer found through its character: it never blocks, and goes with its combat.

One question at a time: an open hold of the roller refuses a new roll (`INSPIRATION_PENDING`).
A saving throw that fails with no die (a scene's, a group check's, an effect's, a mount's) passes the same gate (`rollSpec.NoDie`, `gateStanding`): a retry of the key that made a question reads it again, any other roll gets the refusal, with nothing written or spent, and the answer settles the drawn d20 as a die roll.
While it waits, nothing says the save fails by itself: not the scene's action, the group check's option and row, or the effect's and the mount's save prompts (`auto_fail`, `stillFails`).
A save rolled before the fall keeps all of its answers, "roll again" included: the roll was made.
A weapon attack's Lucky answer keeps the new d20 on the row only when the die's question follows.
A hold made in a combat records its `round` (an initiative's does not); one of an earlier round, or whose combatant no longer holds the die, is stale and forgotten by the next roll (`heldRoll.stale`).

A hold made out of a combat has no round, so it never goes stale.
What a refused answer does to the question is in [A rerun that fails](#a-rerun-that-fails).

### A rerun that fails

An answer runs the pinned request again. When that run fails, `closesQuestion` (`held_answer.go`) says whether the question ends.
This is the one rule of which refusals close a question and which keep it.

A refusal says the roll has nothing left to happen to (`heldClosed`) when it is one of these:

- a final refusal (`rpcerr.IsFinal`): an opportunity attack or a readied use that its own facts refuse (out of range, a weapon or spell no longer on the sheet, total cover);
- a `not_found`;
- a `failed_precondition` whose detail says it is closed (`heldmsg.ClosedBy`): the session ended; no scene is open or it has no attempt left; the group check closed, was answered already or does not ask the character; the puzzle was solved, stopped, archived or not shown, has no hint check, or has no hint left to try or was tried already.

Out of a combat each of the three closes the question.
In a combat (the hold has a `round`) a `not_found` that is not final keeps it, since what the roll was for may only be hidden.
Every other failure (the roll's own rules, a bad answer, a database error) keeps it, in a combat and out of one.
A readied use that is refused for good ends its question and leaves its window open, to be tried again or passed.

A closed question's refusal goes to the caller and the hold is forgotten in a transaction of its own (`forgetClosedHold`), which gives back the Inspiration it spent, once, so the character's next roll is not refused. In a combat that moves the combat's revision.
A kept question is answered again. In a combat it also ends with the settling that finds it waits for nothing any more (below), or with the master's end of the turn.

### The end of the turn

An open reaction window holds the end of the turn for everyone, the master too (`reactionGate`: `CONCENTRATION_SAVE_PENDING`, `MOUNT_SAVE_PENDING` or `REACTION_PENDING`), except a window that waits on a damage he discards with `discard_pending_damage`, which closes with it.
A question asked inside a window (a concentration save's, for one) goes with that: whosever it is, the end of the turn does not drop it, and it ends with its answer or with its window's.
The master can answer it himself with `AnswerHeldRoll` (after the player's first 10 s), or answer its window without the roll (`ResolveConcentrationSave` with keep, `RollEffectSave` with skip, "Deixar passar"), which forgets the question.

For a question with no window, `EndTurn` reads the open question of the member whose part ends (`settleOwnQuestion`, `combat_endturn.go`).

- A player's `EndTurn` is refused with the question's pending reason (`heldRefusal`): the question is answered first.
- The master's `EndTurn` drops the question, since the roll has no turn left to happen in, and the Inspiration it spent goes back once.
- Another combatant's question holds nothing and stays.

The exception is the attack of an opportunity offer on that member: while it waits, on its roller's question or on a reaction window, the end of the turn is refused for the master too (`mustNotPassHeldOffers`, `REACTION_PENDING`; a player reads `OPPORTUNITY_PENDING` first).
The master can always answer that question himself (after the player's first 10 s), or the window, and then end the turn.

### One way to drop a hold

Every delete of `inspiration_holds` goes through `hold_forget.go`, before the row is gone.
A hold that spent the master's Inspiration (`favor_spent`) and has no answer gives it back there, once ([favor](favor.md#the-spend)); an answered one gives nothing.

In a combat the rule is one: what each kind of roll waits for is `heldmsg.Waits` (a kind it does not know fails its test), and a question that waits for nothing any more ends, the Inspiration it spent coming back.
A free reaction attack (no offer, no window) waits for nothing once its roller is on turn.
A character marked dead owes no death save, so its question ends.
Marking a character dead, a sheet save, a level-up or completed choices that raise the maximum hit points, and a consumable used in a combat all settle that combat.
`pruneQuestions` applies it at the end of every settling: inside a combat's write, and for a change made outside that write by `settleAndTell` (run inside `SettlingSight`, see [fog](fog.md)).
A window left to the master ends its player's question, though the window stays open (leaving a save to the master runs `pruneQuestions` itself), and the question of the master's own roll of that save, or of that contest's defense, stays.
No delete of an `inspiration_holds` row is left to the foreign-key cascade from `combatants` and `encounters` (migration 00255): a path that deletes a combatant calls `deleteCombatant`, which forgets the holds first. An archtest fails for any other call of `DeleteCombatant`, for a query that deletes from `combatants` (other than `DeleteCombatant`) or from `encounters`, and for a `deleteCombatant` that deletes before it forgets.
`byKey` finds a hold by the campaign, the key and the roller (its character or its combatant), so the members of a group check, which send one key, never read each other's holds.

## The questions are a chain

`chain` is the ordered list of what a held roll may ask: `luckyQuestion` first (the 1 is on the table first, SRD 5.1), `rerollQuestion` after it (the table's reroll rule, below), `dieQuestion` after that, then `indomitableQuestion` and `strokeQuestion` (the result is known only then).
Each says when it waits (`pending`), what it asks (`offer`) and what its answer writes (`apply`).

- **Lucky** waits while `lucky_index` is set and neither it nor the roll was answered.
  Its answer replaces the die that showed the 1, counts the d20 again by the roll's mode and its floor (Reliable Talent or a table's minimum), writes the faces and the Lucky columns, and is never asked again.
- **The die** waits while the roller holds one and nothing is answered.
  Its answer is final: it spends the die when the player used it and closes the row under the answer's key.

- **Indomitable** waits while `indomitable_ask` is set and neither it nor the roll was answered.
  It is asked only after the result of the save is known, with the Lucky reroll and the die already in the total.
  Its answer is final: a reroll rolls the d20 again by the save's mode, spends the use and closes the row; keeping the roll spends nothing.

- **Stroke of Luck** waits while `stroke_ask` is set and neither it nor the roll was answered.
  It is asked only after the result is known, with the Lucky reroll and the die already in the total.
  Its answer is final: using it spends the use and closes the row; keeping the roll spends nothing.

The master's Inspiração is not a link of this chain: it is chosen before the d20, never asked ([Inspiração](favor.md#the-spend)).
The hold remembers `favor_spent`, so a retry and the answer count the Inspiração without spending it again.
`RollAttack`, `CastSpell`, `ResolveConcentrationSave` and `RollEffectSave` set it when the roll they hold used or kept the Inspiração.

Cutting Words on a check is not a link of this chain: it is a reaction hold of the combat ([Reactions](reactions.md#cutting-words-on-a-check)).

## The registry and the one answer

`heldRegistry` has one `heldKindDef` per kind: whether only its own kind's holds refuse it (`ownKindOnly`), how the pinned request runs again (`rerun`, one per path), the attack and target a question names (the weapon attack only) and how the dice of a pair are pinned in the request.
`answerHeld` is what the five answer RPCs call: `AnswerHeldRoll`, which answers any hold, and `AnswerLucky`, `AnswerBardicInspiration`, `AnswerOutsideLucky` and `AnswerOutsideInspiration`, which are deprecated and still served as adapters, for a tab opened before `AnswerHeldRoll` existed. Each older RPC admits one class of roll (`holdRef.Class`: the attack's or the others'), as it always did, and has its own refusals; `AnswerHeldRoll` conceals any hold the caller may not answer as not found.
It:

1. finds the hold;
2. checks who may answer (`mayAnswerHeld`), before anything about the roll's state is said: a combatant's roll by whoever may act for the combatant, its player or the master; a character's roll out of a combat by its player or the master. Another player is refused: `permission_denied` for a combat's roll through the older attack RPCs, `not_found` everywhere else;
3. checks the answer against the roll as it stands (the question must be open, Lucky's first; an answer already given is answered again, never twice with another key);
4. rolls the new d20 of Lucky the way the campaign has the player roll (RN-18; the master is exempt), or the reroll of a rule with the service's own roller;
5. runs the pinned request again through the registry with the answer in the context (`heldReply`): the path answers with its own response, still held with the next question, or resolved and written under the roll's key. When the master answers a player's roll, the path runs **as the roller** (`heldReply.as`, read by `heldMember` and `heldRole`, which stand in for the authz lookups at the top of the paths a hold runs again): it finds the roller's character and combatant as the first time, and nobody gets a power they did not have. The answer is the roller's view of the result. A weapon attack's path takes the answerer as it is: the master may act for any combatant.

**The player's first chance.** For `heldPlayerFirst` (10 seconds) after a question is asked, measured from the hold's `created_at` on the service clock, `playerFirst` refuses the master's answer with `failed_precondition` and `ResourceBlocked` `PLAYER_FIRST`, whose `wait_seconds` is the time left rounded up; it runs for every answer RPC, after the state of the roll is checked and before anything is rolled. It does not apply to the player's own answer, to the master's answer to a roll no user plays (an NPC's, a player who left: `rollerPlayer`), or to a repeated answer. The Lucky and die questions of one roll share the hold's time.

**The dice of the effects.** A scene check, a group check, a hint try and a trap search keep the dice the effects added, each with its face and who gave it.
The request the hold keeps is the request as it was sent.
The dice go in the same column, in one record after the request (`heldmsg.Join` and `heldmsg.Split`).
The record is one length-delimited protobuf field whose number is in the range protobuf reserves (19000 to 19999), so a revision that reads the whole column as the request reads the request and skips it.
A row with no record is read as the request alone. Its answer rolls the dice of the effects as a first call does, except that with typed dice and no face in the request it counts none (`heldmsg.Counted`).
The record is no field the request declares, because a caller sends the request.
The run that answers gives each die the face kept for the same giver: the effect or the maneuver, with its key, sides and sign (`heldmsg.Matched`).
A die with no kept face is not counted and not spent: its effect began, or was cast again, while the question waited.
A kept face with no die is not counted: its effect ended.
This holds for typed dice too.

**The master's own rolls (E4-10).** The master's roll for a player's character asks like the player's: `saveSpec` (an effect's or a concentration save), `spellMayAsk` (a spell attack) and `mayAskMember` (`RollForPlayer`, a group check) let the roll wait whenever a user plays the combatant or the character (`playedBy`); an NPC's, a creature's or an unplayed character's never waits. The hold names the master as its user, the player reads the question by owning the combatant or the character, and either may answer; the path runs again as the user who rolled (`holdRollerRole` says whether that was the player or the master), and `rerunGroupCheck` picks `RollForPlayer` for the master's group check, whose answer rides in the group check's arm of `AnswerHeldRollResponse`.

When the owner and the master answer at once, the first answer wins; the other, whose write meets the first one's, is told the roll was answered already (`lostTheRace`), and the die is spent once.

## The wire

Every roll that waits asks one question in one shape, `HeldRollOffer`: the hold, the kind, who rolls (the combatant, the character of a player, the name as the viewer reads it), the d20 with its bonus, the question that waits (`LuckyQuestion` first, `RerollQuestion` after it, `DieQuestion` after that, then `IndomitableQuestion` or `StrokeOfLuckQuestion`) and when the roll was held. The nine answers of the paths carry it as `held_roll_offer` beside the deprecated `inspiration_offer` and `lucky_offer` (and the lists `offers` and `lucky_offers` of the state out of a combat), which are still filled for a tab opened before the one question existed, and so does the `Combatant` of a roll held in a combat, for the master and the roller's player only (`heldOfferOfCombatant`). `ListHeldRolls` lists the questions the caller may answer, oldest first: a player's own, the master's every one of the table, in a combat or out of one, leaving out the stale (`heldList`). `AnswerHeldRoll` answers with the path's own response in a `oneof` and the next question of the same roll in `next`.

The question of any roll held in a combat moves the combat's revision (`inspirationHoldStore.asked`), as the weapon attack's always did, so the master and the roller read the combat again.
`HeldRollsChanged` is a content-free hint on the stream for the master, the roller's user, the player of the roller's combatant and the player of the roller's character (the one a master rolled for outside a combat).

A held roll is a row of the session, so the gate moves the session's hint number whenever a row changes.
`heldStores` is made by the gate's environment (`gateEnv.stores`), and each row it keeps, answers or forgets calls `heldRowChanged`.
That touches the transaction's hints once, however many rows change, and tells `HeldRollsChanged` through them, so the hint carries the number.
It holds for the paths in a combat and for the ones out of it (the scene check, the group check, the trap search and the puzzle hint try), because each gives the gate the hints of its own transaction.
A stale question the gate forgets before a roll that settles is told the same way: the master's page and the roller's second device read the questions again.
A third player hears nothing of it, and the number moves once whether or not the roll was held, so the two cases read the same to them.
A roll that finds its question already kept (a retry of its key, an answer given again) changes no row.
The gate marks the attempt as a replay (`hints.replay`) and tells `HeldRollsChanged` again through the transaction, so the hint carries the number as it stands and the number does not move.
A gate that is about to write a held roll with no hints to tell it through refuses, and the write rolls back (`errHeldWithoutHints`); the store's `forget` refuses the same way.
A delete that reaches `dropped` (`hold_forget.go`) with no hints stands, and an error is logged.

The bare hint of `heldHintInterceptor` (and of `answerHeld`) goes out only for a campaign with no open session.
There is no session's transaction or number then, so it is sent with no number.

## The web

One class asks every question of a held roll: `HeldRollController` (`web/src/app/core/held-rolls`).
A place that rolls builds one in its own field, shows a question with `ask`, and the player's answer goes through `answer`; nothing else in the web calls `AnswerHeldRoll`.

- **The question** is a `HeldRollOffer`. `heldOfferOf` reads `held_roll_offer` and falls back on the older `lucky_offer` and `inspiration_offer` of a response that carries only those (Lucky's first), so one answer path serves both.
- **One key per answer.** The controller sends the answer under an idempotency key that stays while the same answer is repeated (a retry after a lost answer never rolls twice) and is renewed once an answer got through.
  A second tap while one is on the way does nothing.
- **The chain.** `AnswerHeldRollResponse.next` becomes the controller's next question (Lucky's, then the die's, on the new roll); no `next` means the roll was written.
  The place gets the response to finish its own way (`settle`): the attack sheet reads `result.attack`, the cast sheet `result.spell_cast`, and so on. A response that is not the path's own is an error and the question stays.
- **Refusals.** A `failed_precondition` with no detail of the rules is the lost race ("Essa pergunta já foi respondida"), kept apart from a failure in `refusal`; the master's answer inside the roller's first seconds (`MASTER_TOO_EARLY_REASON`, a `ResourceBlockedReason` name) reads as a wait. Everything else is worded by the place, or by `classResourceErrorMessage`.
- **Two answerers, one type.** The roller's player and the master answer the same way. With `master` set, `waitSeconds(now)` counts the seconds left from the offer's `created_at` (`MASTER_WAIT_SECONDS`) on an injectable clock.

`<app-held-roll-prompt>` (`web/src/app/shared/held-roll-prompt`) draws the question for every place and emits the answer: Lucky's "Tirou 1: rolar de novo?" with "Rolar de novo", "Digitar o resultado" and "Ficar com o 1"; the die's "Usar a Inspiração de Bardo (d8)?" with "Somar o d8 (Inspiração de Orla)", "Digitar o resultado" and "Guardar o dado".
The typed face takes 1 to the die's size, and the ways to roll follow the table's dice mode (RN-18).
Its `look` keeps what each place showed: `attack` (the attack sheet shows the d20 in its own result card), `sheet` (the held d20 in a line above the question) and `card` (the d20 and its bonus over the question).

The places: the attack, cast, reaction (concentration save), effect-save, scene-roll, trap-search and group-check sheets, the hint try of a puzzle, and the session panel's Bardic block.

### The master's pending questions

The master answers for a roller who has not (RN-35 asks the roller first). `HeldQuestions` (`core/held-rolls/held-questions.ts`) keeps one `MasterQuestion` per hold, each with a `HeldRollController` built with `master: true`; the master answers through `AnswerHeldRoll` like the roller, rolling in the app or typing a face when the table's dice mode allows it (RN-18).

- **Where the questions come from.** In a combat, from `Combatant.held_roll_offer` of the combat the master already reads (the combat view feeds `sync` from its encounter, and the question is drawn in the roller's row). Outside a combat, from `ListHeldRolls` (`app-held-rolls-panel`), read on open, after a reconnection (the page bumps `heldRollsTick` with its other ticks) and on each `held_rolls_changed` hint (`onHeldRollsChanged`); a read that comes back after a newer one is dropped. `sync` keeps the questions it knows, adds new ones, replaces a question by the next one of the same roll, and closes the ones the server stopped listing ("Brisa respondeu.").
- **The wait.** `MASTER_WAIT_SECONDS` (10) counts from the offer's `created_at`, on an injectable clock; `HeldQuestions.now` moves once a second only while a question waits for its time or a closed one is still on screen (`NOTE_LINGER_MS`), and the interval is cleared otherwise. The server refuses an early answer with `MASTER_TOO_EARLY_REASON`: the question reads it as "wait" (`too-early`), shows the countdown again and keeps the buttons off for at least two more seconds when the clocks differ, then lets the master try again. A plain `failed_precondition` is the lost race: the question ends with "Essa pergunta já foi respondida."
- **What the answer says.** A master's answer that ends the roll is worded from the path's result (`answeredText`, `settledRoll`): "Você respondeu por Brisa: rolou de novo e tirou 14 (19 com o bônus)."; a result with no d20 says only what was chosen.
- **The roller.** `HeldRollController` records the answers sent from this browser (`markAnsweredHere`, from the moment the answer goes). A place that shows the roller their question (`HeldVanishWatch`: the combat view, the Bardic block and the sheets) tells "O mestre respondeu por você." when the question is gone, or moved on to the next, without an answer from this browser. The roller's view carries no result of the master's answer, so that is the whole text.
- **The sheets.** A sheet that asked the question itself (spell, scene check, group check, effect save) builds a `HeldFollow` on its controller.
  It feeds `HeldFollow` the question as it reads it now, and reads again when its own question changes.
  In a combat that is the roller's combatant, matched by hold; out of one it is `ListHeldRolls`, read again when `heldTick` moves (the `held_rolls_changed` hint).
  A read that is overtaken is ignored.
  The note replaces the question and its answers.
  `HeldFollow` asks a question again only when it changed (hold and kind), never the same one read again, or the sheet would read without end; a next question that comes on screen takes the note away, and a question the player answered here never leaves one.
  A click the server refuses because the master was first also makes the sheet read again (the sheet's effect follows `refusal`), as nothing else would tell it.
  A group check that is already written shows it on its result; an effect save whose window is settled shows it in the line that says the test no longer waits.

A group check that holds only a Bardic die, with no 1, closes its sheet and leaves the question to the session panel.

## Lucky (halfling, RN-35)

SRD 5.1: a 1 on the d20 of an attack roll, ability check or saving throw may be rolled again, and the new roll stands.
`link.Traits.Lucky` (`trait:lucky`) reaches the path with the sheet; for the checks, `link.SceneOption.Lucky` (set by `characters/combatscene.go`).
The gate rolls a lucky character's d20 itself.
A roll with no 1 and no die comes back settled at once; a 1 is kept in the row with `lucky_index`, the die that shows it in the order rolled (with advantage or disadvantage the question comes for either die and only that die is rolled again).
The response carries `lucky_offer` (a `LuckyOffer`; with no attack and no target outside combat); on the combatant it is `Combatant.lucky_offer`, visible to the master and the owner only; `inspiration_offer` is unset while Lucky waits.
Only the player who rolls for their own character is asked.

The answer is `AnswerLucky(hold, reroll, roll)` for a weapon attack and `AnswerOutsideLucky(hold, reroll, roll)` for the others: the d20 rolled again in the app or typed (RN-18), or the 1 kept.
The path runs again for the stored request, in its own transaction, which first writes the answer in the row (`lucky_answer_key`, `lucky_to`; a second answer is refused there).
When the roller also holds a die, the row stays open with the new d20 and the response carries `inspiration_offer` on the new roll; otherwise the roll settles at once under the key it came with.
Each path keeps the reroll where it keeps its d20: the attack's event (`actionEvent.Lucky`), the scene roll's event, a group member's `contestRoll`, the trap search's and saves' `actionEvent.Lucky`, the cast's `castHit.Lucky`, `puzzle_hint_tries.lucky_index`.
Views show it as `rerolled` (`DiceRoll`, `CheckRoll`, `EffectSaveResult`, `CombatLogEffect`; the concentration line adds "Sortudo: 1 → 14.").
Lucky spends nothing, so the undo has nothing to put back.

While Lucky waits, the character's other rolls, `AnswerBardicInspiration` and the die's answer are refused with `LUCKY_PENDING`.
`GetOutsideInspiration.lucky_offers` lists the question for a reload.
A hold of a combat round that waits for Lucky needs no die: `dieOf` gives the combatant and round even when it holds none, and `heldRoll.stale` forgets it only when the round or combat is over; out of a combat it is not an orphan when the dice run out (`DeleteOrphanInspirationHolds`).

## Bardic Inspiration on a roll

### In combat

`RollAttack` of a combatant that holds a die rolls (or takes) the d20 and keeps it in an `inspiration_holds` row with the request, resolves nothing, and answers with `inspiration_offer` (the d20, the die, who gave it).
The offer is also on the combatant (`Combatant.inspiration_offer`), so it survives a reload.
`AnswerBardicInspiration(hold, use, roll)` runs `RollAttack` again for the stored request, with the d20 already rolled and, when the player uses the die, the die rolled in the app or typed and added to the total; the attack resolves against the combat as it is then, and the die leaves the combatant.
A second attack while a question waits is `INSPIRATION_PENDING`; a hold of an earlier round is forgotten; the master may answer for anyone.
The undo of the attack gives the die back.

**With a reaction window** (Cutting Words holds the roll before anything is rolled): the window first; when it is answered the held attack is replayed, the d20 is rolled with the bard's die already off the bonus, and only then is it kept for the question.
The replay ends without an event (`ambientDoneError.asking`), and the hold is kept under the request's own key with `window_hold` set (no suffix: the key is the request's, and `byKeyOf` leaves a window's rows out so that a retry of the request never finds it), because the request's own key belongs to the event that stood for the held attack.
The answer never opens the windows again.
A Cutting Words line of the group waits for the roll; the `attack_rolled` or `spell_cast` the answer writes (it carries the group, `CutGroup`) completes it ([Combat log](combat-log.md#a-reaction-line-that-waits-for-a-roll)).
Every cutter's line of the group is completed, each with its own totals (`cutting.Chain`).

The request of a roll that a window held has its key on the event that stood for it (a retry of the request answers with that event). When the window's replay holds the d20 for a question, the answer therefore runs the request again under the answer's own key (`rerunAttack`, `rerunContest`, and `registerRerun` for Hide, all through `h.Window`). Under the request's own key the path would find the held event, take the run for a retry of it and write nothing: the contest, its answer or the Hide attempt silently never happened.
That is why `window_hold` is kept for every kind of window replay and not for the weapon attack alone.

The answer given again under the same key (a retry after a lost answer) finds the hold already answered with that key and runs the path again under it, which gives the contest, its answer or the attempt that the first answer wrote and writes nothing more: one row, one event and one die spent (`held_window_replay_test.go`, which retries the answer of the four kinds: a contest's start, a contest's answer, a Hide and a spell attack).

**A replay the roll refuses.** `releaseHold` replays the held request inside a savepoint (`guardReplay`: a nested transaction of the answer's own) and keeps a copy of the change's state in memory (`combatTx` and the hints gathered so far). `settleReplay` reads how the replay ended:

- a replay that went through, or that asks (`ambientDoneError`, asking or not), releases the savepoint and keeps what it wrote;
- a refusal (`rpcerr.Refusal`: the target is gone, the slot was spent, a mode asked that the roll's sources do not allow) rolls the savepoint back and puts the copy back, then marks the hold `dropped` and writes the master's `held_dropped` line. Everything the replay wrote is gone with it: the Inspiração, a slot, a reason, a kept d20 or its question, the event, and what it had queued to tell (hints, log lines, pushed moves, vitals). The faces a roller typed for the replay (a table of physical dice) were only in the held request, never in a roll, so none is kept;
- any other error (a serialization failure, a bug) is no refusal: it aborts the transaction and reaches the retry untouched, and the retry runs the whole answer again.

What stays spent is exactly what the window's own answers wrote before the savepoint: the reactor's slot and reaction, as a reaction used against an action that then did not happen. The reactor's retry (the same answer under the same key) finds the answer stored and the hold dropped, and spends nothing a second time (`favor_replay_refusal_test.go`).

`underKey` and `rerunAttack` put the answer's key in the request through its `idempotency_key` field, and a request without the field would be left under the held request's key, which brings the silent loss back. `TestEveryHeldKindKeepsARequestWithAnIdempotencyKey` keeps a request type for every kind of `heldRegistry` (and for both requests of a contest and of a group check) and fails when a kind has no row or its request has no string `idempotency_key`.

**What a window can hold.** Only the weapon attack (`attackFlow.holdForWindow`), the spell attack (`holdSpellAttack`) and the checks of `gateCheck` (a contest's start and answer, a Hide) set `rollSpec.Window`, so only they keep a `window_hold` question. The actions a window holds are the cast, the attack, the damage roll, a hit rider and those checks (`replayHeld`, `replayHeldCheck`), and of the held rolls:

- the spell attack: a window can hold the cast (`holdCast`), and its replay asks as the cast of any other turn does (`spellMayAsk` does not refuse a replay), keeping the question as the window's own under the cast's key. The answer runs `CastSpell` again through `registerRerun` under the answer's own key, `holdCast` does not open the windows again for an answer, a countered cast asks nothing and rolls nothing (`castFlow.holdForDie`: it is written as countered by the replay), and the roll settles on the bonus the hold kept (`spellAttackPre.toHit`), the die of a Cutting Words already off it (`TestASpellAttackCastThatAWindowHeldAsksForTheDieAndUsesIt`, `TestASpellAttackCutByAnEnemyBardAsksForTheDieOnTheCutRoll`);
- the effect save, the concentration save (its own window is the question, `ResolveConcentrationSave`), the death save, the counterspell check (the answer to its own window), the initiative (no window asks for it), the scene check, the trap search and the hint try (out of a combat), and the group check: no window holds their request (`holdAction` is called only for a cast, an attack, a damage roll, a hit rider and the checks of `holdCheck`), so none of them is kept with `window_hold`.

In a combat only attack rolls wait on the weapon path; the saving throws the app rolls for a spell and a combatant's ability checks are resolved in the same call as the roll.
For a player's own character in a combat, the leveled spell attack against one target, the effect's saving throw and the concentration save are also held (`inspiration_holds`): the cast is held before the slot or the action is spent, the answer runs the cast again with the held d20 in `spellModes.pre`, and the cast event keeps the used die in `actionEvent.Die` so the undo holds it again.
The concentration save's window stays open while the question waits.

### Out of a combat (`inspiration_outside.go`)

The die a character holds between fights is a row of `character_inspiration` (one per character, so a second die is refused; `sides`, `source_character_id`, `seconds_left`).
It is not a `character_effects` row: effects come from a spell or an action and are added to a roll by themselves, while this die is the player's to decide on after the d20.
It uses the effects' clock: `seconds_left` (10 minutes, 600) moves only when the master moves game time (`advanceGameTime`, which a rest also calls), and a die with no time left is deleted, so any rest ends it.

- `GiveBardicInspirationOutside(target_character_id)` (the bard's player, their own character; `COMBAT_OPEN` while a combat runs) spends the `bardic_inspiration` use through `spendResource`, inserts the row and writes the `inspiration_given` event under the idempotency key.
  `TARGET_REFUSED` is the bard itself, a character that holds a die, or a character that is not a player's; `NO_USES_LEFT` and `NOT_AVAILABLE` as in combat.
- `GetOutsideInspiration` answers each caller their own: the holder the die and the rolls that wait; the bard the uses and the party (a player character's name only); the master every die held.
- **The carry.** `effectsToCombat` calls `dieToCombat`, which moves the row onto the combatant (`combatants.inspiration_*`; expiry round = the combat's round + the whole rounds left, none when less than a round is left) and deletes it.
  `effectsToCharacters` calls `dieToCharacters`, which gives it back with the rounds left in seconds.
  The row and the combatant's die are never both set.
- **Using it.** A roll path asks the gate after it knows the modifier and the mode.
  `dieOf` finds the die: the character's row out of a combat, the combatant's own die while a combat is active and the character is in it; `spendDie` uses up whichever it is.
  A character with a die has the d20 rolled once and kept in `inspiration_holds` (the request, faces, modifier and total; unique on the request's key, so a retry finds it); the response carries `inspiration_offer`.
  A second roll while the question waits is `INSPIRATION_PENDING`.
- `AnswerOutsideInspiration(hold, use, roll)` (the roll's owner; another player's hold or another campaign's is `not_found`) rolls the die in the app or takes the typed face and calls the same RPC again with the stored request and the faces; in that transaction `dieQuestion.apply` deletes the die (`failed_precondition` if it is gone), adds the face to the total and answers the hold under the answer's key.
- The scene check writes the face in the event (`bonus_sides`, `bonus_face`; the total holds it and the pass or fail follows the total); the group check in the member's roll (`CheckRoll.bonus_die_*`).
- The offer of every kind is an `OutsideInspirationOffer` (the d20 and bonus the player already sees, never a DC or an armor class).
  `GetOutsideInspiration` lists the caller's offers wherever the die is.
- Holds of a character are deleted when the die goes back to it (`dieToCharacters`).

## Indomitable (fighter 9, 13 and 17)

SRD 5.1: a saving throw that fails may be rolled again, the new roll must be used, and the feature comes back with a long rest.
The resource is `indomitable` (1, 2 or 3 uses per long rest, `effects/fighter.json`).
It is offered after the result, a new link of the chain (`held_indomitable.go`).

- **Covered.** The effect's saving throw (`RollEffectSave`), the concentration save (`ResolveConcentrationSave`) and the death save (`RollDeathSave`) of a player's character.
- **Not covered.** A saving throw rolled inside someone else's call is never held, so it is never offered: a spell's, a trap's, a hit rider's, the Dexterity save against Hellish Rebuke.
  The rolls of the master and of NPCs never ask.
- **Held only with a use left.** `heldGate` reads the vitals (`indomitableLeft`) only for a save that may ask. A fighter with no use left, or a character without the feature, is never held.
- **Pass or fail is the server's.** `saveRule` (`rollSpec.Save`) decides: a save fails when the total is below the DC; a death save fails when the total is below 10, a natural 1 included and a natural 20 never.
  The question is asked only when the save failed, and says "Falhou na salvaguarda. Usar Indomitável para rolar de novo?".
- **Hidden DC.** When the table hides the save DC (`rules.ShowSaveDC` off), or dice of effects (Bless, Bane, a maneuver die) come after the gate and move the total, the question comes on every save the roller could use it on and says nothing of the result, so nothing leaks.
- **The answer.** "Rolar de novo" rolls the save's d20 again by the same mode (RN-18: in the app, or typed; a pair of dice takes `typed_faces`), spends the use through the vitals and replaces the roll for everything after, even when it is worse.
  It is never asked about again. "Manter" spends nothing.
- **Order.** Lucky, then the Bardic Inspiration die, then Indomitable. The die answered while Indomitable follows is kept on the row (`die_answer_key`, `die_used`) because the row stays open.
- **The die and the reroll.**
  - A reroll leaves the Bardic Inspiration die out of the total: the die went with the roll it was added to, it stays spent, and the new roll counts as it falls plus the modifier (`gateSettle`).
  - Keeping the roll keeps the die in the total.
  - A Lucky reroll that came before is not listed once Indomitable rolls the d20 again, since the new roll replaces the one Lucky made.
- **Log and undo.** The event keeps `actionEvent.Indomitable` and the result lists a `Reroll` with source `feature:indomitable-1-use`.
  The log reads "Indomitável: 4 → 15" for the owner and the master (RN-10). The undo of a death save gives the use back (`spendResourceBack`).
  The effect save and the concentration save are not undoable events (they are not in `undoableKinds`), so the use they spent is not given back.
- **Refusals.** While the question waits, the character's other rolls are refused with `INDOMITABLE_PENDING`.
  The master answers after the player's first 10 seconds, as for Lucky.
- **Columns** of `inspiration_holds` (migration 00290): `indomitable_ask`, `indomitable_failed`, `indomitable_answer_key`, `indomitable_from`, `indomitable_to`, `die_answer_key`, `die_used`.
- **Wire.** `IndomitableQuestion` in `HeldRollOffer.question`, `IndomitableAnswer` in `AnswerHeldRollRequest`.

## Stroke of Luck (rogue 20)

SRD 5.1: a missed attack hits instead, or a failed ability check counts the d20 as a 20, once per short or long rest.
The resource is `stroke_of_luck` (1 use, short rest, `effects/rogue.json`).
It is offered after the result, a new link of the chain (`held_stroke.go`, `combat_attack_stroke.go`).

- **Covered.**
  - The weapon attack (`RollAttack`) and the spell attack against one target (`CastSpell`) of a player's character.
  - The scene check, the group check, the contest check and the Hide check.
  - The ability check of a Counterspell.
- **Not offered.**
  - The trap search and the puzzle hint try go through the gate but give it no `strokeRule`, so they never ask.
  - The saving throws, the group check of a saving throw and the death save: the feature is for attacks and ability checks.
  - A cast with several attacks or targets, the initiative and the rolls inside someone else's call.
  - The rolls of the master and of NPCs never ask.
- **Held only with a use left.** `heldGate` reads the vitals (`strokeAvailable`) only for a roll that may ask. A rogue with no use left, or a character without the feature, is never held.
- **Miss or failure is the server's.** `strokeRule` (`rollSpec.Stroke`) decides.
  - An attack misses when `combat.ResolveAttackFrom` says so with the armor class read lazily (`Prepare`); a natural 1 misses whatever the bonus.
  - The miss is judged against the armor class the app knows at the gate, when the roll is held.
    A Shield reaction the target takes later raises the armor class after that, so it never opens the question for an attack that hit at the gate.
  - A check fails when the total is below the DC.
  - A check with no DC is never asked, and a natural 20 on the d20 never asks, since nothing changes.
  - The question says "Errou o ataque" or "Falhou no teste" only when the roller may know it.
- **Hidden outcome.** The question is blind (it comes on every eligible roll and says nothing) when the table hides what it would tell.
  - A scene whose DC is hidden, a group check whose DC is hidden, and a contest or Hide, whose result depends on the other side.
  - An attack with dice of effects (Bless, Bane) after the gate, which move the total.
  - The Counterspell check is not blind, since its DC is known.
- **The answer.** "Usar" spends the use through the vitals (`spendUse`: the combat's resources in a combat, the vitals outside one) and settles the roll.
  - An attack becomes a hit, not a critical hit, a natural 1 included. The d20 stays as it fell, and the `Reroll` lists the same face in `from` and `to`.
  - A check gets d20 = 20 and a total of 20 plus the modifier, replacing the roll for everything after.
  - "Manter" keeps the result and spends nothing.
  - It is never asked about again.
- **Order.** Lucky, then the Bardic Inspiration die, then Indomitable or Stroke of Luck. Indomitable asks about saves and Stroke of Luck about attacks and checks, so a roll never meets both.
- **Log and undo.** The event keeps `Stroke` (`actionEvent`, `castHit`, `sceneRollEvent`, `reactionEvent`) and the result lists a `Reroll` with source `feature:stroke-of-luck`.
  The log reads "Golpe de Sorte" for the owner and the master only (RN-10).
  - The undo of an attack, of a spell attack and of a Counterspell gives the use back (`strokeBack`, `spendResourceBack`).
  - The scene, group, contest and Hide checks are not undoable events, so the use they spent is not given back. A short or a long rest returns it.
- **Refusals.** While the question waits, the character's other rolls are refused with `STROKE_OF_LUCK_PENDING`.
  The master answers after the player's first 10 seconds, as for Lucky.
- **Columns** of `inspiration_holds` (migration 00291): `stroke_ask`, `stroke_failed`, `stroke_answer_key`, `stroke_from`.
  `DeleteOrphanInspirationHolds` keeps a hold with `stroke_ask` set, since a question outside a combat has no die.
- **Wire.** `StrokeOfLuckQuestion` in `HeldRollOffer.question`, `StrokeOfLuckAnswer` in `AnswerHeldRollRequest`.
- **Web.** A card with "Usar" and "Manter" and no roll picker.
  A player outside a combat reads the question again from `ListHeldRolls`, since the older lists of the outside state do not carry it.

## A d20 that counts as another number

A held d20 that counts as another number than it showed says so in the question: the offer's `d20` keeps the face as it came up in `faces`, and sets `treated_as` (the number it counts as) and `treated_as_source` (the content key of the feature that did it).
The floor is Reliable Talent's or a table's [`roll_minimum`](../rules-table-content.md#roll-minimum), whichever is higher; a tie keeps Reliable Talent.
The roll's total uses the number it counts as, so every question that follows reads the same d20.
Each kind asks for the floor of its own roll: `attack` for the weapon and spell attack, `check` for a skill check, the initiative and the Counterspell check, `save` for a saving throw and the death save.

- **The row.** `inspiration_holds.counted_by` keeps the content key of the feature whose floor the total counts, next to the faces and the total.
  It is empty when the d20 counts as it came up.
  The question reads the same when it is asked, read again and retried.
- **After an answer.** An answer that rolls a new d20 (Lucky, a reroll rule) counts the new face by the floor again, and the row keeps the new `counted_by`.
  Stroke of Luck on a check counts the d20 as 20, which is no floor's, so the row's `counted_by` is cleared.
  On an attack it changes no d20, so the row keeps `counted_by`.
- **Who reads it.** The offer goes to the roller's player and the master only, who already read the face; nobody else reads `treated_as`.
- **Wire.** `DiceRoll.treated_as` and `DiceRoll.treated_as_source` of the offer's `d20`.

## The d20 rolled again by a reroll rule

A table feature can give a reroll (the `reroll` effect, [Reroll](../rules-table-content.md#reroll); `link.RerollRule`).
SRD 5.1 puts it as it puts the halfling's Lucky: the die is rolled again and the new roll must be used, even when it is worse.
For a d20 the player is asked "rolar de novo?" (`held_reroll.go`).
The damage dice are not a held roll: the app rolls them again by itself ([Attacks and damage](attacks-and-damage.md)).

- **When it asks.** The question comes as soon as the d20 is rolled, never later.
  The d20 that counts shows `AtMost` or lower, and the character can pay a rule that covers the kind of roll (the first such rule in the sheet's order).
  For a pair (advantage or disadvantage) the die that counts is the one asked about.
  The sheet and the vitals are read only for a roll of a player's character that may ask and has a kind that a reroll covers.
- **Lucky.** The two never meet in one roll.
  A roll that asks Lucky's question (a 1 on a halfling's d20) is not offered the reroll, before or after Lucky is answered.
- **The switch.** Nothing is asked unless `Config.D20Rerolls` is on.
  `cmd/api` turns it on, and the field stays so a test can turn it off.
  With it on, these rolls wait for the question whenever a rule covers them and the character can pay: the weapon attack and the spell attack, the scene check, the group check, the effect's saving throw and the concentration save.
  With it off the roll settles as if the player declined: nothing is held, spent or written.
  A question written while it was on and still waiting when it goes off is stale: the next roll that runs the gate forgets it, it never refuses a roll, and answering it fails.
- **Kinds that ask** (`heldKindDef.rerollApplies`):
  - `attack`: the weapon attack and the spell attack;
  - `check`: the scene check and the group check;
  - `save`: the effect's saving throw and the concentration save.

  The contests, Hide, the Counterspell check, the death save, the initiative, the trap search and the puzzle hint never ask it, whatever the character has.
- **Order.** The reroll comes after Lucky and before the Bardic Inspiration die.
  Indomitable and Stroke of Luck look at the new roll.
- **Answer.** Rolling again makes the service roll a d20 with its own roller, whatever the campaign's dice mode.
  The player is not asked to type it, so the new die does not follow RN-18 at a physical-dice table.
  The new d20 replaces the face asked about, the die that counts is picked again, the floor applies, the roll's `Physical` flag is cleared, and the rule's uses are spent in the same transaction.
  The new roll is final.
  A free rule (no resource) spends nothing.
  The rule is kept on the row (limit, resource, cost, source), so the answer reads nothing from the sheet.
- **Log and undo.** The roll lists the reroll as Lucky's is listed, with the rule's feature as `source_key`.
  The event of a weapon attack or a cast keeps the uses, and undoing it gives them back.
  The scene check, the group check and the saves have no undo.
- **Refusals.** While the question waits, the character's other rolls are refused with `REROLL_PENDING`.
- **Columns** of `inspiration_holds` ([Play data](../../data/play.md)): `reroll_ask`, `reroll_index`, `reroll_at_most`, `reroll_resource`, `reroll_cost`, `reroll_source`, `reroll_answer_key`, `reroll_from`, `reroll_to`.
  The cleanup of orphan holds keeps a hold with `reroll_ask` set, since a question outside a combat has no die.
- **Wire.** `RerollQuestion` in `HeldRollOffer.question`, `RerollAnswer` (`reroll`, a boolean) in `AnswerHeldRollRequest`.
- **Web.** `HeldRollPrompt` asks the roller and `HeldQuestion` asks the master.
  The title is "Tirou N: rolar de novo?", with N the face at `reroll_index`.
  The line names the feature by `source_name`, and "uma característica" when it is empty.
  It also says the cost: "Gasta 1 uso de Sorte Teimosa."
  The answer is `RerollAnswer`, and nothing is typed, because the server rolls the new d20.
  After a reload the weapon attack's question reopens its sheet.
  The other rolls come back from `ListHeldRolls` in the session panel's block.
  When the master rolls a player's save from the reaction queue, a notice says the roll waits for the player.
  The log writes a rule's reroll as "Sorte Teimosa: 2 → 14 · 1d20 (14) + 5 = 19".
  It writes the dice a floor raised as "2d10 (1 → 2, 7) = 9", with "Chama Insistente: o 1 contou como 2.".
  It writes a d20 a feature raised as "d20: 3 → 8 (Vontade de Ferro) + 2 = 10".
  Each line appears only where the server sent the faces and the `*_source_name`.
  The live stream (`WatchGameSession`) carries none of the messages that get `*_source_name`.
  Its events are hints, so the web reads the names from the unary responses only.

### The NPC check outside a combat

`HeldRollKind.NPC_CHECK` is not a question the master answers for the roller.
`app-held-rolls-panel` filters it out of "Perguntas pendentes".
The master reads it as the card of `app-npc-check-master` (`GetNpcCheck`; `RollNpcCheck` and `SkipNpcCheckAsks` answer with the check).
The bard's question is a cutting-words offer: `NpcCutHost` reads `ListHeldRolls`, and `CuttingFlow` (`core/npc-check/cutting-flow.ts`) keeps where the bard is (asking, result, passed, closed, answered too late).
The answer goes through `AnswerHeldRoll` with the `cutting_words` arm.
Two signals of the live session move the reads.
`heldRollsTick` moves only on `held_rolls_changed` and after a reload, and every panel of the held rolls reads on it.
`heldRollsRecheck` moves on `map_changed`, `vision_changed`, `scene_changed` and `stage_changed`, because the server judges a check that waits again only when the held rolls or the check are read, and a token hidden, a stage mark or a player leaving the scene send no hint of their own.
The master's card reads on it only while the check waits, and `NpcCutHost` only while a question is asked.
On a fog map a hidden token reaches the players as `vision_changed` alone, so that hint moves it too.
A not found answer means the question is gone (closed, passed on, or its player is outside the scene), and a failed precondition means the bard answered already.
The sheet says "A pergunta já foi encerrada." for the first and "Essa pergunta já foi respondida." for the second.
See [Live session](../../design/session.md#cutting-words-outside-a-combat).
