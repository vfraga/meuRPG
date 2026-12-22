# The random player: how its fights are made

Written before the first counted run. Branch `test/undo-measure`, files `backend/internal/play/undo_player*_test.go`.

## The fights

Eight fights, each played once for every seed.
Three characters of three players against two or three creatures, on an 8 x 8 map of 5 ft squares unless said.
The seed draws the creatures, the spells of each sheet, the squares, the initiative, every roll and every choice.

| Fight | Party | Creatures (drawn) | What it is for |
|---|---|---|---|
| armas | fighter 5 (a subclass of the table with four features that are used), rogue 5 (thief), barbarian 5 (berserker) | 2 or 3 of knight, ogre, goblin | attacks, extra attack, rage, reckless, Uncanny Dodge, Parry, table features and their reaction |
| magia | wizard 5 (evocation), cleric 5 (life), sorcerer 5 (draconic) | 2 or 3 of ogre, ghoul, cult fanatic, priest | spells, slots, metamagic, sorcery points, Shield, Counterspell, a creature that casts |
| natureza | druid 5 (land), ranger 5 (hunter), warlock 5 (fiend, Pact of the Chain, a familiar in the fight) | 2 or 3 of giant spider, wolf, dire wolf | Wild Shape, zones, Hunter's Mark, pact slots, the familiar's sight, Hellish Rebuke |
| ki | monk 5 (open hand), paladin 5 (devotion), bard 5 (lore) | 2 or 3 of bandit captain, thug, wight | ki, hit riders, Lay on Hands, smite, Bardic Inspiration, Cutting Words, Parry |
| lenda | fighter 11 (champion), wizard 11, cleric 11 | a unicorn or an adult black dragon, and a kobold | legendary actions, creature actions, high slots |
| montaria | paladin 5 with a steed (Find Steed), fighter 5, rogue 5 | ogre, wolf, and a warhorse on the party's side | mounts, four traps on the map, opportunity attacks |
| teatro | any three classes, level 5 | two of the creatures above | no map |
| baixo | any three classes, level 1 to 3, starting at 1 to 4 hit points | two of the creatures above | death saves, falls |

Four of the fights fix the classes so that each undoable kind has a fight where it can happen.

## A step

1. The player reads what the app offers now, as the screens do.
2. Three times in four it first looks at what waits for an answer: damages, reaction windows, opportunity offers, saves, hit riders, hidden reveals, held rolls, contests. Otherwise, or when nothing waits, it draws a source by weight and then one of its options.
   Weights: damage 6, windows 6, death saves and the like 6, mounts 6, shapes and the familiar 6, attack 5, spell 5, a creature's limited action and zones 5, readied actions 5, standard and feature actions 4, opportunity offers 4, legendary actions 4, movement 3, contests' answers 3, end of the turn 2, contests 2, and 1 for each of: hit points, conditions, concentration and hidden, Inspiration (the favour), lasting effects, hiding, help and standing up, gear.
3. It does it. When the app refuses, the refusal is counted by reason and another option is drawn: twice from a source, forty times in a step, and then the turn ends for good.
4. While the log offers to undo an event of this action, it undoes it, and each single undo is compared.
5. Half of the times it then does the action again for good, so that the fight goes on. An action the app does not undo stays, and the fight goes on from it.
6. One step in five is a chain: two or three actions in a row, then all of them undone, last first.
7. A side with nobody standing gets one creature healed, at most five times a fight.

A roll is always the app's, with the seed's faces. The clock does not move during a fight.

## The counted run

Seeds 1 to 20, the eight fights, 60 steps each: 160 fights, 9,600 steps at most, about 6,000 undos by the last tuning run.
Seeds above 900 and the first runs with seeds 1 to 5 served to tune the player; they are not counted, and seeds 1 to 5 play other fights now, because the drawing changed.

## What it leaves out

- **Rolls typed by a person**, except the concentration save; a roll left to the master; advantage asked and answered (roll mode requests).
- **A maneuver on an attack.** The fighter has no maneuvers in these fights; a maneuver of a contest is offered but no sheet has one.
- **Other species, feats, multiclass and magic items**: every character is human with one class, so there is no Relentless Endurance, halfling luck, Lucky feat, Infernal Legacy, charges or attunement.
- **Subclasses** other than those in the table, and levels other than 1 to 3, 5 and 11.
- **Levels 6 to 9 of spells** but for what a level 11 sheet draws; the seed draws the spells, so a rare one may never be cast. Revivify and Find Steed inside the fight are drawn but not completed.
- **Ammunition kept by the table, potions and scrolls, attuned items, doors, fog, light and terrain**: the map is open and bare but for the traps.
- **The removal of a part of a damage, the correction of a turn or an initiative, a combatant added or removed in the middle, a side changed in the fight, the summoning features of a table, puzzles.**
- **Two calls at the same time.** Everything is one call after the other; what crosses is not measured.
- **An undo asked by hand for an older action.** Only the last undoable event is undone, as the app offers it, by the master.
- **Rests, level changes and sheet edits** between the action and the undo, except gear drawn and stowed.
- **An opportunity attack held by Cutting Words**: the player leaves the opportunity alone until the bard answers.
- **PostgreSQL only.** The run is not repeated on CockroachDB.
