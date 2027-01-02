[Português (Brasil)](../pt-BR/produto/regras.md)

# Business rules

Each rule has an ID (RN-xx) so that the stories, the tests and the code can point to it.
The table states each rule in one sentence.
The section below it says what the product enforces, who it protects and how the user notices it.
How the code does it lives in the [architecture docs](../architecture/README.md); the tests that prove it are listed in [Testing](../testing.md).

| ID | Rule | Detail |
| --- | --- | --- |
| RN-01 | **Sheet lock.** The player edits their own sheet until the first session of the campaign starts. After that, only the master and the system change it, except for the two Cutting Words settings ([RN-31](#rn-31-reactions-and-the-reaction-window)) and the level-up exception, which lets the owner add what the next level gives and give up one known spell and one Warlock invocation for another, and the others the detail names ([detail](#rn-01-sheet-lock)). A character created later stays editable until the next session starts. | [Detail](#rn-01-sheet-lock) |
| RN-02 | **Hit points and spell slots.** During the session, the system tracks hit points and spell slots from the actions: damage, healing, a spell cast, a rest. The master can correct them by hand at any time in the session and has the final word. | [Detail](#rn-02-hit-points-and-spell-slots) |
| RN-03 | **One character, one campaign.** A player's character stays in one campaign. Within the campaign, the player has one living character at a time. A dead character is not deleted: it stays in the system, as the base for another character of the player, or as a master's NPC in another campaign (RN-04). | [Detail](#rn-03-one-character-one-campaign) |
| RN-04 | **Reusable NPCs.** The master uses their own characters in as many campaigns as they want, including a dead player character (RN-03). | [Detail](#rn-04-reusable-npcs) |
| RN-05 | **Roles per campaign.** A user can be master in one campaign and player in another. | [Detail](#rn-05-roles-per-campaign) |
| RN-06 | **Session start notice.** When the master starts the session, the members get a notice in the app, for whoever has the app open. The session link requires the person to be signed in and opens the session only for members. | [Detail](#rn-06-session-start-notice) |
| RN-07 | **An invite is not the session link.** The invite adds someone to the campaign; the session link only takes a member to it. The master chooses how many uses an invite has and how long it lasts, and can revoke it at any time. | [Detail](#rn-07-an-invite-is-not-the-session-link) |
| RN-08 | **Import format.** The player or the master chooses the format: the D&D Beyond sheet or the Portuguese-language sheet, both as fillable PDF. There is no DOCX import. | [Detail](#rn-08-import-format) |
| RN-09 | **XP mode.** Each campaign gives XP for defeated enemies, for gold or for milestones. In the first two modes, the master also gives XP whenever they want. | [Detail](#rn-09-xp-mode) |
| RN-10 | **Map without spoilers.** A player receives only what their character can know: the points of interest the group discovered, and nothing the master hid. | [Detail](#rn-10-map-without-spoilers) |
| RN-11 | **Master notes.** Only the master reads and edits the master notes. | [Detail](#rn-11-master-notes) |
| RN-12 | **Level up.** The player levels up through the guided edit of the sheet that RN-01 allows while the character "Pode subir de nível" ([MR-040](stories.md#mr-040-level-up-from-the-sheet)). | [Detail](#rn-12-level-up) |
| RN-13 | **More than one master.** A campaign can have more than one master, and a master can hand the campaign over to another. | [Detail](#rn-13-more-than-one-master) |
| RN-14 | **Creating a campaign needs a full master account.** Any account can play. To create a campaign, the account must be a full master account, which today exists only with Google. | [Detail](#rn-14-creating-a-campaign-needs-a-full-master-account) |
| RN-15 | **Invite with approval.** Through the invite link, the player creates their own character right away. The master approves or rejects that character before it counts for the campaign. | [Detail](#rn-15-invite-with-approval) |
| RN-16 | **Account deletion and inactivity.** When a player deletes their account, their characters stay linked to the campaign's master and are not deleted. | [Detail](#rn-16-account-deletion-and-inactivity) |
| RN-17 | **Player sign-in without Google.** The player signs in with an anonymous login, with no e-mail or real name: the master's nickname together with the player's nickname identifies the account. | [Detail](#rn-17-player-sign-in-without-google) |
| RN-18 | **Physical or app dice.** The master chooses whether the campaign lets players choose the dice. If it does, each player chooses between rolling in the app or rolling the physical die and typing the result. | [Detail](#rn-18-physical-or-app-dice) |
| RN-19 | **Initiative.** In a battle with several identical NPCs, each rolls its own initiative; the group does not roll together. | [Detail](#rn-19-initiative) |
| RN-20 | **What players see of enemies in combat.** Players do not see enemy hit points as a number. They see one word: "Ileso", "Ferido", "Muito ferido" or "Derrotado". | [Detail](#rn-20-what-players-see-of-enemies-in-combat) |
| RN-21 | **Grid movement.** On the map grid, each square is 1.5 m and movement is a **circle**: the distance between two squares is the straight line between their centres, and what a combatant can reach is the circle of its remaining movement. A rider mounts and dismounts at half speed, and a mount knocked from under it can throw it (DC 10 Dexterity save). | [Detail](#rn-21-grid-movement) |
| RN-22 | **Conditions and concentration.** The app marks conditions (prone, poisoned...) and concentration, and reminds: when a concentrating character takes damage, the game asks its owner for the concentration save (RN-31). | [Detail](#rn-22-conditions-and-concentration) |
| RN-23 | **Table content.** The master registers classes, subclasses, races, subraces, backgrounds, spells, feats, options, class features, weapons and creatures that hold only in their campaign, next to the SRD 5.1. Members read the campaign's content, except creatures; only the master writes. | [Detail](#rn-23-table-content) |
| RN-24 | **Table rules.** At the top of the "Regras da mesa" page is the **table style**: "Tudo no app" (dice in the app, combat with a map, fog on in new maps), "Mesa física" (physical dice, combat without a map by default, fog off) or "Teatro da mente" (each player picks the dice, combat without a map, no fog), and "Personalizado" when the choices match none. | [Detail](#rn-24-table-rules) |
| RN-25 | **The grid and combat without a grid.** The rules count in 1.5 m squares on every map (RN-21). A map drawn with bigger squares is calibrated: "each square of this drawing is worth 3 m" makes the app count four 1.5 m squares in each one, and a 1.5 m reach stays the neighbour. Without a map the combat knows who stands within 1.5 m of whom, and each attack says how far its target is. | [Detail](#rn-25-the-grid-and-combat-without-a-grid) |
| RN-26 | **Doors.** A closed door blocks movement, sight and light, like a wall, and counts as a wall for cover. A character who walks into it opens it, unless it is locked; the master opens, closes and locks any door, in the editor and in the session. | [Detail](#rn-26-doors) |
| RN-27 | **Puzzles.** The player never receives the answer to a puzzle: only the state (the lights, the wheels, the symbols, the ciphered message), the master's clue, the loose hints, who made the last move (the character's name) and, once solved, what happened (the text the master wrote in "Ao resolver" or a generic line). | [Detail](#rn-27-puzzles) |
| RN-28 | **AI-generated images.** Only the master generates and edits, with a limit of images per campaign per month. | [Detail](#rn-28-ai-generated-images) |
| RN-29 | **Monsters in combat.** A monster from the bestiary (MR-042) enters combat as an NPC: the player sees only the state word (RN-20), the master sees the SRD creature sheet, and it counts in the XP by enemies by its challenge rating (CR, ND). | [Detail](#rn-29-monsters-in-combat) |
| RN-30 | **Limits on what an account creates.** An account is master of at most 10 campaigns, the whole server generates at most 100 images per day and keeps at most 5 image requests alive at once (the one being made and four waiting), on top of each campaign's 20 per month (RN-28). | [Detail](#rn-30-limits-on-what-an-account-creates) |
| RN-31 | **Reactions and the reaction window.** One reaction per round; when something a reaction can change happens, the game waits for the reactor, the master answers for every NPC, and a player of an NPC's reaction reads only "Esperando o mestre". The concentration save is a window too. | [Detail](#rn-31-reactions-and-the-reaction-window) |
| RN-32 | **Casting outside combat.** A character casts a spell outside a combat with no turn and no economy: a spell cast in an action takes effect at once, and one that takes minutes or hours (or a ritual) is finished by the master when the game time has passed. A ritual costs no spell slot and 10 more minutes. A cast that is interrupted fails and spends no slot. | [Detail](#rn-32-casting-outside-combat) |
| RN-33 | **Class and race choices.** A class or a race can ask the player to pick something (a Fighting Style, a Draconic Ancestry, Pact Boon and invocations, Metamagic, a Favored Enemy, a terrain, the Half-Elf's +1s...). A character is not created with a choice open; a locked sheet that has one keeps working and completes it later, and a level-up also asks the choices that were left behind. | [Detail](#rn-33-class-and-race-choices) |
| RN-34 | **Contests and special actions.** Grapple, shove and escape are contests of Strength (Athletics) against Strength (Athletics) or Dexterity (Acrobatics); a tie changes nothing. A grapple or a shove reaches the creature's natural reach. Dragging a grappled creature halves the speed. Hide compares the Stealth total with each creature's passive Perception (a tie keeps the hider noticed); Help gives advantage; a group check passes when at least half pass; a surprised creature does nothing on its first turn. A player never reads an NPC's numbers, the escape DC, who noticed a hider or another player's total. | [Detail](#rn-34-contests-and-special-actions) |
| RN-35 | **Race traits and the monk's Slow Fall in combat.** A half-orc dropped to 0 hit points but not killed outright stays at 1 (Relentless Endurance, once per long rest, used by the app by itself); its critical hit with a melee weapon attack rolls one more weapon die (Savage Attacks); a monk of level 4 who falls into a pit is asked whether to use its reaction to take 5 times its level off the fall damage (Slow Fall); a goblin's Fuga Ágil is Disengage or Hide as a bonus action; a halfling whose d20 shows a 1 (an attack, or a check or saving throw the player rolls) is asked "Tirou 1: rolar de novo?" before the result, and the new roll stands; on a saving throw the app rolls for a player's halfling in someone else's action, the app rolls the 1 again by itself (Lucky); a fighter who fails a saving throw (an effect's, concentration or a death save) is asked "Falhou na salvaguarda. Usar Indomitável para rolar de novo?" and the new roll stands (Indomitable); a rogue of level 20 whose attack misses or whose ability check fails is asked "Errou o ataque. Usar Golpe de Sorte para acertar?" or "Falhou no teste. Usar Golpe de Sorte para contar o d20 como 20?" (Stroke of Luck). | [Detail](#rn-35-race-traits-and-the-monks-slow-fall-in-combat) |
| RN-36 | **Who reads a line of the scene's conversation.** A line is for the whole table or for chosen readers; the master always reads every line, can choose any set of players, and a player chooses everyone or "só o mestre". Whoever is not chosen never receives the line: not its text, its image, its existence, its count or a notice that it was sent, in a read, on the stream, in the summary or in the voice. The master speaks as the narrator or as an NPC of the campaign; a player as their own character (RN-18) or out of character. | [Detail](#rn-36-who-reads-a-line-of-the-scenes-conversation) |
| RN-37 | **Areas that spells keep on the map.** Spirit Guardians, Moonbeam, Cloudkill, Web, Grease, Entangle, Fog Cloud, Darkness, Stinking Cloud, Silence, Spike Growth, Wall of Fire and Flaming Sphere leave their area on the map while they last. A creature makes the spell's saving throw when the area catches it, at most once on a turn for each area (Flaming Sphere asks each one it is rolled into besides). A save of an area that holds only who is in it (Web), asked at the start of a turn, that got a result (by whoever rolled it) is that once: going out and coming back on the turn, or walking across, asks nothing and stops no walk; one closed with no result, skipped included, counts for nothing. Spirit Guardians, Moonbeam, Cloudkill and Web ask a creature that comes in and one that begins its turn inside, and the cast hits nobody (Web puts its effect on the creatures inside at the cast). Grease asks the creatures inside at the cast, a creature that comes in and one that ends its turn inside, never at the start of a turn. Entangle asks only the creatures inside at the cast. Stinking Cloud asks a creature that begins its turn inside. Spike Growth asks no save and hurts a creature for each square it walks, is pushed or is dragged through inside, never a creature that flies. Every player sees the zone, and the master rules who noticed the camouflaged ground. Wall of Fire asks the creatures inside at the cast, then hurts, with no save, a creature that enters it and one that ends its turn inside or within 10 feet of its damaging side. Flaming Sphere asks a creature that ends its turn within 5 feet of it and, at once, the one it is rolled into with a bonus action (up to 30 feet, stopped by walls). A damage that asks no save may be rolled at once, on anyone's turn. Fog Cloud, Darkness and Silence ask nobody: the first two change what is seen (so does Wall of Fire), on a fog map and, in a combat, on a map without fog too, and Silence deafens, shields from thunder and bars verbal spells. The area ends with the concentration or its time, and moves where the spell lets it. A hidden caster's area is the master's alone. | [Detail](#rn-37-areas-that-spells-keep-on-the-map) |
| RN-38 | **A creature's save actions.** The master uses an NPC's action that asks a saving throw (a breath weapon, a gaze) from its turn. The app rolls each target's save against the stat block's DC, opens the damage the save governs (half on a success when the action says so) and spends the action. A player reads each target's result and the damage they take, never the DC or the stat block. | [Detail](#rn-38-a-creatures-save-actions) |
| RN-39 | **A condition a failed save gives.** A creature that fails the save of an action gets the condition the action names, unless it is immune or already has it. The duration and the repeated save are notes for the master; the app counts no time. | [Detail](#rn-39-a-condition-a-failed-save-gives) |
| RN-40 | **A rider on a creature's hit.** A creature's attack (an NPC's, a character's creature's or a druid's beast form's) that asks a save of its target on a hit, or grapples it, offers the master the rider once the damage has landed, or, for an attack with no damage, once the hit stands after the reactions to it (a Shield that stops it leaves nothing): "Aplicar" or "Dispensar". A grapple gives the condition and makes the attacker's hold: the escape contest is against the stat block's escape DC, which only the master reads. An attack whose text says more that happens after the hit reminds the master of it. A player never receives this offer or the reminder. The push or the pull of a table creature's own attack is another offer, and its owner receives it (RN-35). | [Detail](#rn-40-a-rider-on-a-creatures-hit) |
| RN-41 | **Actions without a roll.** A creature's action that rolls nothing (a power the text describes) is used as a reminder: it spends the action and writes a log line, and the master reads the SRD text. | [Detail](#rn-41-actions-without-a-roll) |
| RN-42 | **A monster attack with several damage parts.** A hit of a stat block attack deals every damage part of the action (a sword plus fire) as one damage to apply, each part resisted by its own type. | [Detail](#rn-42-a-monster-attack-with-several-damage-parts) |
| RN-43 | **The master's Inspiration.** The master grants Inspiration to a player character as a reward; a character has it or not, never more than one. Spending it gives advantage on one of that character's own attack rolls, saving throws or ability checks. No other player reads who has it. | [Detail](#rn-43-the-masters-inspiration) |
| RN-44 | **Artificer infusions.** An artificer puts an infusion it knows on an item. The number of infusions in use is limited by the class level, and one more ends the oldest, or the one the player chooses. The owner and the master read and change them; no other player reads them. | [Detail](#rn-44-artificer-infusions) |
| RN-45 | **The master's decision.** A rules limit that no signed product decision covers follows SRD 5.1, unless one of the reasons in [the detail](#rn-45-the-masters-decision) applies. Where SRD 5.1 leaves an outcome to the master's judgment, the app applies nothing of it and the master decides at the table. | [Detail](#rn-45-the-masters-decision) |
| RN-46 | **The SRD says nothing.** Where SRD 5.1 gives no rule for a case the app meets, the app adds none of its own and the table decides. | [Detail](#rn-46-the-srd-says-nothing) |
| RN-47 | **A record the app keeps none of.** Where following SRD 5.1 needs something the app keeps no record of at all, the app applies nothing of it and the master applies it at the table. The list of such records is closed. | [Detail](#rn-47-a-record-the-app-keeps-none-of) |

## RN-01: Sheet lock

The player edits their own sheet until the first session of the campaign starts.
After that, only the master and the system change it.
A character created later (the replacement for a dead one, or one for someone who joined late) stays editable until the next session starts.
The numbers the system calculates are never editable.
The marks of a weapon (magical, silvered, adamantine) and the magic bonuses (+1 to +3) of the armor, the shield and the weapons follow the same rule as the gear the sheet carries: the owner sets them while the sheet is editable, the master always, and the owner cannot after the lock.

- **The story.** The character story (personality, appearance, backstory, allies) has its own lock: after the sheet locks, the player edits it only when the master releases it, character by character, until the next session starts or the master locks it again.
- **What the master sees first.** Before starting a session, the master is told which sheets still have skills or spells to choose, and confirms. The lock does not wait for them.
- **Reserved characters** ([MR-049](stories.md#mr-049-reserved-characters-and-claim-links)) have no player to lock out. They lock with the first session that starts after a player claims them.
- **Refusal.** A locked sheet, a dead character or a locked story refuses the player's edit. The screen shows the sheet read-only.
- **Equipping is not an edit.** Equipping or stowing armour, a shield or a weapon the sheet already lists is not an edit of the sheet: the owner does it after the lock, when the combat rules allow.
  - Outside a combat it is free.
  - In a combat, only on the owner's turn: the first weapon drawn or stowed in the turn is free, the second weapon and the shield cost the action, and armour is refused.
  - The master equips and stows at any time, with no cost.
- **Preparing spells is not an edit.** A class that prepares spells changes its prepared list after a long rest (SRD 5.1), and the owner does it on a locked sheet.
  - Each long rest gives one change; one not used does not add up with the next, and a short rest or a level gained gives none. A save spends it, also a save of the same list.
  - Never while the character is in a combat.
  - The master changes the list at any time, without spending the owner's change.
  - Fewer spells than the limit are allowed, and the minutes the SRD asks for preparing are not counted.
  - A concentration on a spell that leaves the list goes on, and so does a cast already declared (a casting under way, a readied spell, a cast waiting for a reaction or a die). A casting under way, a ritual too, finishes as it started while a class of the sheet could still cast the spell, also when the master takes the spell out of the known spells or the grimoire meanwhile. A cast not yet declared is refused.
- **Feats.** Only the master adds or removes a feat in the sheet editor. A player's feats come from the guided level-up, and a player's save that changes them is refused.
- **Play settings.** The two Cutting Words settings, the "Perguntar" ask and the switch "Também nas jogadas de aliados", are not covered by the sheet lock.
  - The owner and the master change them on a locked sheet and in a running combat ([RN-31](#rn-31-reactions-and-the-reaction-window)).
  - "Perguntar" stays after a combat.
  - The switch goes off at the end of each combat and when the bard leaves it.

**The level-up exception** ([MR-040](stories.md#mr-040-level-up-from-the-sheet)).
While the character "Pode subir de nível" (RN-12), the owner may edit even a locked sheet, but only to add what the next level gives.
The server builds the new sheet from the stored one and checks it with the rules, so nothing else can change.

| The guided level-up may change | It never changes (the server refuses, naming the field) |
| --- | --- |
| One level of a class the character already has, or of a new class (multiclassing) | Name, race, background, base scores |
| The ability score improvement, only at a level that has it (+2 to one ability or +1 to two, none above 20 in the character's own score (without what a worn item gives), or above the feature's limit where one raises it) | Armor, shield, weapons |
| The hit points of the level (average, die rolled in the app, or physical die typed in) | The other classes and everything earlier levels already had, except what a swap gives up |
| The cantrips and spells the class table gives, and new prepared spells; one known spell and, for a Warlock, one invocation given up for another (below) | A sheet that would end up with a problem the old one did not have (a spell outside the class list or above the level, too many prepared) |
| The subclass, at its level, and the options, skills and expertise the new level offers | |

- **Items and scores.** A worn item that sets a score (the Gauntlets of Ogre Power, Strength 19) is written on the sheet apart from the character's own score: the score is the higher of the two, and the level-up does not change the item's. For an item that adds up to a maximum (an Ioun stone), whoever edits writes the score with it, and again after an improvement.
- **A custom subclass is the master's.** The guided level-up does not take a subclass typed by hand: the master writes it in the sheet editor. The level-up itself asks for the new class of multiclassing, the Warlock's Mystic Arcanum, the Wizard's Spell Mastery and Signature Spells, the Additional Magical Secrets of the College of Lore and the Ranger's favored enemies and terrains.
- **Swapping a known spell.** At a level of a class that knows its spells (Bard, Ranger, Sorcerer, Warlock), one spell the character knows from it may be given up for another of the class's list, or of its patron's expanded list, of a level the class casts at the new level. There is nothing to give up at the class's first level of casting (the Ranger's is level 2). The sheet does not say which class knows a spell: with another class that keeps known spells or a spellbook, only a spell on this class's list or its expanded list may be given up, and beside a spellbook not one on the sheet's prepared list; with none, any of them, a Magical Secrets spell included. Spells that come from a feature, a race, the Pact of the Tome, the Book of Ancient Secrets or Mystic Arcanum are not given up. Spells from another class's list stay at the number the level itself gives.
- **Swapping an invocation.** At a Warlock level, one invocation may be given up for another whose prerequisite the character meets at the new level. The picks the invocation opened (the Book of Ancient Secrets' two rituals) go with it, and a swap that leaves another pick without the prerequisite it had is refused. A sheet that already holds more options than the class gives may level up without going further past, one invocation coming in for the one given up. An invocation or a spell is taken once in a level: the level's own picks and the swap cannot both take it. Both swaps, the table's swap of a pick and the swap of a table feature's option may be made at the same level, one of each. A player is never offered what the table retired or switched off.
- **A patron's expanded spells** (The Fiend, or a table subclass that marks its spells expanded) are the class's own spells: they may be learned or taken in a swap, and they do not count as another class's.
- **A stored sheet that no longer passes today's rules** gets the refusal that asks the master to fix the sheet.
- **A player who cannot level up** (the character is not "Pode subir de nível", is an NPC or is at level 20) is refused too.
- **A choice the level does not offer.** A player's level-up (the preview and the level-up itself) that sends an option, or the option a swap takes, which the level does not offer that character is refused with the refusal alone: no sheet of afterwards comes back. The master's preview reads as before.
- **The hit die** follows the campaign's dice mode (RN-18). The die rolled in the app is rolled by the server and kept for that character and level, so asking again returns the same result. A campaign that forces the physical die refuses the app die, and the reverse.
- **The master reads every level-up** in "O que mudou".

See [Characters](../architecture/characters.md) and [Level up](../architecture/rules-level-up.md).

## RN-02: Hit points and spell slots

During the session, the system tracks hit points and spell slots from the actions: damage, healing, a spell cast, a rest.
The master can also correct hit points, temporary hit points, spell slots (and pact slots), hit dice and the uses of class and race resources by hand at any time in the session: the master has the final word.

- **The correction** needs an open session, keeps each value between 0 and its maximum, and tells the master and the character's owner at once. A retry changes nothing. In Wild Shape it also sets the beast's hit points.
- **Who reads what.** A player reads the numbers of their own character only. The master reads everyone's.
- **Values last** from one session to the next. The maximums come from the sheet, and a character whose hit points were never set is at full hit points whatever the maximum becomes.
- **The master's hand in a combat.** "Dano/Cura" and "Valor exato" work on a player's character as on an NPC, without resistances. Damage from above 0 has every rule of a damage (temporary hit points, the beast form's hit points, Relentless Endurance, massive damage, the fall, the concentration save). At 0 it changes nothing: no failed death save and no death. An exact value is the current hit points (the beast's in a beast form) and leaves the temporary ones. The dead are not changed. A combat still in setup asks no concentration save. The master can undo each correction on its own: what another one opened stays.
- **The line of a correction** of a character's hit points by these controls is in the combat log. The master and the character's player read the change and the hit points (and the beast, in a beast form), or the temporary hit points when the correction changed those alone; the other players read the line without the numbers and without which of the two it was.
- **Damage.** Temporary hit points go first, and hit points stop at 0 (RN-03).
  - On an NPC, a monster or a character's creature the damage lands at once, after resistances, vulnerabilities and immunities of its SRD creature (immunity makes it 0, resistance halves it rounded down, vulnerability doubles it).
    A resistance or immunity "from nonmagical attacks" applies to an attack that is not magical.
    It does not apply to a spell, to an attack of a creature whose weapon attacks are magical (the trait Magic Weapons, Angelic Weapons or Hellish Weapons), or to damage that is no attack (a trap, a zone, a burning effect).
    A character's weapon is nonmagical unless the sheet or a weapon rule marks it magical, silvered or adamantine, or it has a magic bonus that counts.
    The three qualifiers of a stat block (nonmagical, except silvered, except adamantine) are applied by the weapon's material.
    Besides a weapon with a counting magic bonus, only the Ki-Empowered unarmed strike (monk from level 6, also as a multiclass monk) is magical without a mark.
    The magic of the Ki-Empowered strike counts for these resistances and immunities and for nothing else: no bonus to hit or damage, and not for a monk weapon.
    The marks are written through the sheet API and by the weapon rule effect of a table feature, which marks the weapons its filter picks and the unarmed strike.
    The marks are set through the sheet API and weapon rules; the sheet form does not edit them.
    The master's log names the reason ("Resistência a perfurante de ataque não mágico nem prateado"). The player sees only the damage.
  - On a player character the rolled damage **waits for the master**, who applies it ("Aplicar 5 de dano") or discards it ("Não aplicar"). The master may apply a different amount (a resistance the app does not apply). The log keeps both numbers for the master, and the player sees only what they took.
    The master rolls, applies or discards it whoever's turn it is, one left by an opportunity attack, a legendary action or a readied action too.
    A player character's damage still to roll, on any target, the master may roll too, whoever's turn it is; the player may still roll it first.
  - What the character's own sheet protects is applied to the rolled damage as steps the master reads, before the master applies it: a race, feat or feature of the table with resistance, immunity or vulnerability to damage types (or, "from nonmagical attacks", to bludgeoning, piercing and slashing), and the barbarian's rage. Immunity makes it 0, then resistance halves it (rounded down), then vulnerability doubles it; the same protection from two sources counts once. An attack of a sheet or a stat block that is not marked magical counts as nonmagical.
  - A magic item on the sheet gives its resistances and immunities once it is attuned, when it asks for attunement. A listed item counts as worn. The step that names the item is read by the master and the target's owner.
  - A sheet that is immune to a condition takes none of the effects that give it (a spell's, a rider's, a trap's, a grapple or a shove that knocks prone); the master's own change of the conditions is not blocked.
  - A character's creature has its own hit points. Its damage lands at once, and at 0 it is dismissed.
  - A trap's damage follows the same path. Outside a combat, what waits for the master survives until they apply or discard it.
  - A character's resistance, immunity and vulnerability count against every damage of their type, an attack's or not (a trap, a zone, a burning effect, a Hellish Rebuke's fire), in a combat and outside one.
    The master reads them as steps before applying, and applying with no number of their own lands what the steps give; a number they type lands as it is.
    The concentration save is worked out from what landed.
- **Magic bonus of gear.**
  A weapon with a magic bonus (+1 to +3) adds it to the attack roll and to the damage of its own line, and that line is magical.
  An armor or a shield with a magic bonus adds it to the armor class.
  The bonus is separate from proficiency and from the ability modifier, and it stays when the damage is the off-hand's, which loses the ability modifier.
  It counts only for a piece that is equipped: a carried piece adds nothing.
  A shield adds nothing while a two-handed weapon is equipped, and a piece that needs attunement adds nothing until the character is attuned to it.
  The sheet lists each bonus with its source and says why one adds nothing.
  It also lists what a magic item adds to the armor class, the saving throws, initiative, every skill or the damage of a weapon of the sheet (the Bracers of Archery on a bow).
  Two different items add up, and two copies of one item count once.
  Two weapons with one key are one row and share the bonus.
- **Attunement.**
  A character is attuned to at most three magic items at a time, and only an item the sheet lists as one that asks for it can be attuned.
  A short or a long rest opens a window for each character it covers, and in that window the owner attunes one item or ends one attunement; the master does either at any time.
  Some items ask for something of the character (a class, a race, an alignment, being a spellcaster).
  The app checks the restrictions of the SRD items; when the sheet does not meet one, or it cannot tell, only the master attunes it, and the server log says who did.
  Only one copy of an item is attuned at a time.
  A save of the sheet never changes who is attuned: a new magic item starts unattuned.
  The sheet lock does not hold attunement, it holds the list of items and the kind.
  A character that dies stays attuned until the master ends it.
  The app does not end an attunement by itself (distance, another attuner, death): the master ends it by hand.
- **Charges of magic items (SRD 5.1, "Magic Items": the entry of each wand, staff, ring and other item that has charges).**
  A magic item that has charges holds a fixed number, and the sheet shows how many are left.
  The catalog says, for each such item, how many charges it holds, whether some come back at dawn and how many, and what its last charge does.
  The charges that return at dawn are all of them or dice such as 1d6 + 1, as the item says.
  The last charge may do nothing, lose the item at once, or ask for a d20 where a 1 loses the item and a 20 gives some charges back on the items that say so.
  The loss has three outcomes, as the item says: it is gone (the wands, and the staffs of fire, frost, healing and swarming insects), it becomes a plain nonmagical item that stays on the sheet as what it is made of (the staffs of charming, striking and the woodlands), or it keeps only its bonus to attack and damage rolls (the staff of power).
  An item whose charges the SRD rolls (the luck blade, the nine lives stealer) has none set when it is new: the master sets them, from 0 to the maximum.
  The figurine of the ivory goats regains all its charges on the seventh dawn after the last one was spent.
  The dawn is the master's: "Amanhecer" gives every character's items their dawn, and a long rest does the same as part of the rest when its request asks for it, and it does not by default.
  A short rest never recharges items.
  At a dawn an item that regains charges gets them back as its entry says (all of them, or its dice), up to the maximum, and an item that is full is left as it is.
  The app rolls the dice of a dawn, also at a table of real dice, because the master rolls them for the table.
  A master who rolled the dice at the table corrects the item's charges by hand, as the sheet allows.
  The figurines count the dawn only while they have no charge left, and regain them all on the seventh.
  A figurine with a charge left counts no dawn.
  An item that is lost never recharges, and an item that waits for the d20 of its last charge waits for the roll first.
  Every item that regained charges is recorded in the session history, and only the master and the owner read it.
  An item that does not recharge (a talisman, a scarab) keeps what is left until the master corrects it.
  A save of the sheet never changes the charges, and removing an item from the sheet drops what it spent.
  A player reads the charges of their own characters only, and the master reads all of them.
- **Using a potion or another consumable (SRD 5.1, "Magic Items": potions and scrolls).**
  "Usar" spends one unit of a consumable of the sheet: each entry is one unit, and the entry leaves the sheet while the history keeps the use.
  A potion of healing restores hit points with the dice of its entry (2d4 + 2, 4d4 + 4, 8d4 + 8, 10d4 + 20), never past the maximum, and the answer says what was really regained.
  A potion of resistance gives one hour of resistance to its damage type, counted in game time like the other effects out of a combat, and only its owner and the master read it.
  Drinking out of a combat costs no turn.
  In a combat, every potion costs the action of the user's turn, one that is only text included.
  Drinking costs the user's action, and giving a potion to a creature within 5 feet costs the giver's action; the potion then acts on the receiver.
  Activating a potion is an action, not Use an Object, so the extra action of Haste does not pay for it.
  In a combat that has not begun there is no turn: a potion spends its unit and no action, and a resistance goes on the combatant.
  Healing a druid in a beast form restores the beast's hit points, in a combat and out of one.
  A creature at 0 hit points is unconscious and does not act, but another creature may give it a potion, which wakes it.
  In the log the table reads who used which potion and on whom, and only the master and the two characters' players read the dice and the hit points.
  A potion may be given to another character: the giver's entry is the one spent, the receiver is healed or resists, and a creature that is dead, or that has failed three death saves, is not given one.
  The master may use or give a potion for any character, and for a player's character in a running combat he is bound by the same turn, action and 5 feet.
  A potion raises no [master's warning](#the-masters-warning): it is refused.
  A potion of an NPC's sheet is spent and logged as text, and the master tells what it did.
  An NPC combatant of a running combat is not gated by the turn or the action.
  Given to a player's character, an NPC's potion heals or gives resistance, except in a running combat, where it is refused as out of reach.
  "Dar a…" lists only the characters the use would accept.
  For a potion in a running combat, it lists the player's characters within 5 feet of the giver, with the word of how they stand (on their feet or down), as the order of the combat shows it to everyone.
  The list follows the word each player already reads: a creature is down at 0 hit points and on its feet above, whatever its death saves, and a death the master confirmed is left out.
  The master's list leaves out a creature with three failed death saves, and the use refuses it with nothing spent.
  For such a potion, a giver that is not in the combat gets the characters that are not in it either.
  For any other consumable, and out of a combat, it lists the other characters of the party that are not dead, without how they stand.
  The hit points of a player's character are no other player's to read there.
  At a table of real dice the player types the faces of the healing dice, one for each die.
  The app applies by itself only the potions of healing and of resistance, the items of its potion list.
  Every potion costs the turn and the action in a combat, the ones the app applies and the ones that are only text.
  A potion that is only text is spent and logged as text, and it pays the action.
  An oil is in the SRD's potion category but is no potion here: applying one takes a minute or ten, so it is spent and logged as text with no turn and no action, and the master judges the time.
  Every other consumable, a scroll for one, is spent and logged with no turn and no action.
  Its answer shows its text for the table to apply, and the master rules on its time.
  A spell scroll is not cast.
  The master's "Desfazer última ação" takes back a use made in a running combat: the unit goes back to its place on the sheet it came from, also when it was given away, and the action, the hit points, the death saves and the effect go back, a replaced effect too.
  A scroll, an oil or a text-only item gives back the unit (and the action, when it is a potion).
  The unit is not added again when the sheet holds an entry with the same id and key; a copy put back by hand under a new id does not count, so the sheet then holds both.
  It comes back attuned as it was.
  A character deleted since the use gets nothing on a sheet, and the rest goes back.
  A use outside a combat, or in a combat that has not begun, has no undo.
- **Ammunition (SRD 5.1, "Weapons": the ammunition property).**
  Arrows, bolts, sling bullets and blowgun needles are counted on the sheet, one number for each kind.
  The owner sets the count while the sheet is open to editing, and the master at any time.
  A kind the character has no count for is not counted: the shot spends nothing until the owner or the master sets a count.
  A kind counted at 0 refuses the shot.
  A weapon with the loading property shoots once in an action, a bonus action or a reaction, also with Extra Attack.
  Action Surge and the extra action of Haste are actions of their own, so each allows one shot more.
  A thrown weapon, an improvised hit and the Repeating Shot infusion have no such limit.
  The master is warned of one shot more and may go past.
  After a combat ends, a minute spent searching the battlefield gives back half, rounded down, of the pieces of each kind the character fired in it, once for each combat.
  A player reads the ammunition of their own characters only, and the master reads all of them.
- **Wholeness of Body of the Open Hand monk (level 6).**
  The monk's own action heals three times the monk level in hit points, up to the maximum.
  It has no roll and no dice to type.
  It has one use per long rest.
  A multiclass character counts only the monk levels.
  It is used in a combat on the monk's turn, and there is no way to use it outside a combat.
  A monk at 0 hit points is down and cannot use it.
  Only the owner and the master read the number in the log.
  The master's undo gives back the hit points, the use and the action.
- **Channel Divinity of the cleric.**
  Preserve Life (Life Domain) restores hit points to the creatures within 30 ft that the cleric names, up to five times the cleric's level in all, each to no more than half of its maximum.
  It cannot restore an undead or a construct.
  The cleric's player may name only the creatures they read; any other is refused as not in the combat.
  When the cleric names no one, the app shares the points among the cleric's side that the caller reads, the most hurt first.
  Turn Undead makes each undead within 30 ft that can see or hear the cleric make a Wisdom saving throw against the cleric's DC, and the ones that fail are turned for a minute.
  The turned creature carries the effect "Expulso".
  The master reads each save and who was turned, in the log and on the response.
  The cleric's player reads the saves of the undead they may read.
  On a map with fog, later, the player reads only the undead they saw at the action that the master had not hidden then or since.
  The result of Preserve Life lists each creature restored that the reader may read, with the amount asked and restored.
  The hit points after go only to who reads that creature's numbers, the master and the player who plays it.
  Both spend the action and a use.
- **Spells and resources.** A spell spends its slot (or pact slot) when it is cast, and a resend does not spend twice. A healing spell heals at once, up to the maximum, and raises whoever was at 0. Class and race uses (Second Wind, Action Surge, Rage...) are counted too. A resource without a limit shows "ilimitado".
- **The master's "Desfazer última ação"** undoes the last action; each undo is itself recorded.
  A player whose roll or cast is taken back with its sheet open, or whose turn is taken back, is told so, with what came back; a player whose turn did not leave them is told nothing.
  Known gap: what came back after an undone attack or cast does not name the use of a class feature.
  Marking cover, hiding or showing a creature and "Ajustar" on a character do not close "Desfazer": it takes back the earlier action and leaves what the master changed.
  If the "Ajustar" changed hit points that the action also changed, "Desfazer" is refused.
  It is also refused when the master adjusted, after the action, a character it involves, even if the adjustment is about something else: the master goes on by hand.
  An "Ajustar" that ends the effects of a concentration closes "Desfazer".
  The end of a turn, or of one member's part, is a step too, also when the player ended it: until somebody acts, "Desfazer" gives back all that the end and the start of the next turn changed in the fight ([the cases](../architecture/play/undo.md#the-end-of-a-turn)).
  The notice of an initiative correction comes back with the turn that ended it.
  If that end began a new round, the order, each initiative total, each correction still waiting and its notice come back as they were.
  A damage the master passed the turn over stays dropped, and is the next step.
  An answered question that has a "Desfazer" of its own goes back first.
  An action that passes the turn goes back with the turn.
  Removing a combatant from a running fight has one: it puts back who left as it was (RN-22).
  What has no "Desfazer" of its own closes it, also when it passes the turn.
  A rage ended by a damage or by the master's hand comes back with its undo, except a Frenzy.
  "Deixar passar" on Shield, Parry or Hellish Rebuke, and the master's "Sem reação" on a hit, is a step of its own, answered by the player or by the master for them: the first "Desfazer" opens the question again, and the second takes back the attack or the damage that came before.
  When passing lets a waiting action go on (a spell, an attack, a test or a damage roll), and on a fall or a dismount, there is nothing to undo.
  The master's "Sem reação" on an attack roll is the exception: "Desfazer" takes back the attack it let go on.
  With "Sempre", a spell whose cast waited for the master's "Sem reação" is not taken back: after the check on its hit, only the first "Desfazer" is offered.
  A used Hellish Rebuke is undone in two steps when the aggressor's saving throw is the master's: the first "Desfazer" removes the fire and the save waits again; the second gives back what the cast spent and the reaction, and the question returns to its start.
  A fire that was typed is one more step before those: the first "Desfazer" puts it back to waiting.
  When the app rolls the save at once, one "Desfazer" takes back all of it.
  After a use of Counterspell or Cutting Words, "Desfazer" offers nothing older.
  The answer about Legendary Resistance on a spell that waited for it is not a step: "Desfazer" passes over it.
  The answer to an effect's saving throw, rolled or skipped, is a step of its own: "Desfazer" opens the question again, takes back what the answer did (the effect it ended or added, the turn it passed) and gives back what the roll spent (the Inspiration and a use of Legendary Resistance too).
  The answer to a concentration save, rolled or "Manter", is a step of its own: "Desfazer" opens the question again, and the next one undoes the change before the answer, which is what asked the save when nothing came between.
  It gives back what a failure ended and what the roll spent: the Inspiration, the Bardic Inspiration die, Indomitable, a maneuver die, a reroll with uses, Legendary Resistance and Resistance's die.

**Rests** (SRD 5.1, "Resting").
The master takes a short or a long rest for the table, after a confirmation that lists what comes back for each character.

| Rest | What comes back |
| --- | --- |
| Short | Resources that recharge on a short or a long rest, and the warlock's pact slots. Each player spends hit dice one at a time, rolled in the app or typed from a real die (RN-18), and heals the roll plus the Constitution modifier. Hit dice are spent only at the end of a short rest, until a combat begins (a combat in setup does not end it), and not at full hit points; the master's own call is held to the same limit, and the master corrects hit points and hit dice by hand. |
| Long | Every resource that does not recharge at dawn or never, all spell slots, all hit points, and half of the total hit dice (at least one). Temporary hit points end. A character at 0 hit points when the rest is taken gains nothing: it keeps its level of exhaustion too. |

- The long rest can also be the dawn of the magic items: when the request asks for it, the items that recharge at dawn recharge in the same step, and a rest sent twice recharges once.
  The request does not ask for it by default, and it means nothing on a short rest.
- The app does not count hours: the master is warned when the session already had a long rest. A rest is refused while a combat runs.
- Hit dice are kept by die size (SRD, "Multiclassing").
- **Arcane Recovery** (Wizard): once per long rest, after a short rest, the player chooses expended slots whose combined level is at most half the wizard level, rounded up, none of the 6th level or higher. Only the wizard level counts, and never pact slots. The short rest sheet has a "Recuperação Arcana" section, and afterwards it reads "Recuperação Arcana: usada; volta no descanso longo." A refusal changes nothing.
- **Natural Recovery** (Druid, Circle of the Land): the same recovery with half the druid level, rounded up. Only the druid level counts, and never pact slots. A druid of another circle does not have it. The short rest sheet has a "Recuperação Natural" section, and afterwards it reads "Recuperação Natural: usada; volta no descanso longo." A refusal changes nothing.
- **Lay on Hands, Flexible Casting and Metamagic.** Lay on Hands spends points on a touch, or 5 points to cure a poison or a disease; on an undead or a construct the points are spent and the answer says only that nothing happened, so a player learns nothing about its type (RN-10). Flexible Casting turns points into a slot of level 1 to 5 that a long rest takes away, and a slot back into points. The cast sheet offers only the Metamagic options the character knows, with the cost, and a disabled one says why.
  With Distant Spell chosen, the target list is cut by the doubled range, and a target past it says so.
- **Spells of life and creature type.** Cure Wounds, Healing Word, Mass Cure Wounds, Mass Healing Word, Prayer of Healing, Heal and Mass Heal heal no undead and no construct, and Spare the Dying stabilises none.
  Blight does no damage to an undead or a construct.
  Command does nothing to an undead; a construct still obeys.
  The slot is spent.
  A plant creature saves against Blight at disadvantage and takes the most its dice can give.
  A player reads only that the spell had no effect ("Sem efeito") and learns nothing of a creature's type (RN-10).
  The master reads why.
- **Bardic Inspiration.** A bonus action, one die at a time, to another creature within 60 ft that can hear. The die lasts 10 minutes of **game time**, which moves only when the master moves it, a cast takes time or a rest happens. The holder decides after the d20 and before the result: "Usar a Inspiração de Bardo (d8)?". Outside a combat the bard gives it from the session panel ("Inspiração de Bardo", "Dar a …"). When a combat takes the holder in, the die goes with them and comes back when it ends.
- **Aid** raises the maximum and current hit points of each target by 5 (and 5 more per slot level above the 2nd) until the master ends it ("Encerrar Ajuda"). A long rest ends it for a player's character, a short rest does not. Two Aids do not add up. When it ends, hit points lose only what is above the new maximum, so nobody who still had hit points drops to 0 because of it. The sheet's own maximum is shown ("máximo 38 da ficha"), and the log says "A Ajuda de Sálvia acabou".
- **Shield** shows as "CA 18" with the sum "13 + 5" and the label "Escudo Arcano +5 até a sua vez" for the player, and as "CA 13 + 5" on the master's order. It ends when the caster's turn starts. Only the master and the caster read "O Escudo Arcano de X acabou", because the spell may have answered an attack from a hidden creature (RN-10).

See [Attacks and damage](../architecture/play/attacks-and-damage.md), [Rests and resources](../architecture/play/rests-and-resources.md) and [Lasting effects](../architecture/play/lasting-effects.md).

## RN-03: One character, one campaign

A player's character stays in one campaign.
Within the campaign, the player has one living character at a time, and creates a new one only when the current one dies.
A dead character is not deleted: it stays in the system, as the base for another character of the player, or as a master's NPC in another campaign (RN-04).
To play another campaign, at the same time or in a continuation years later, the player makes a copy ([MR-021](stories.md#mr-021-copy-a-character), not built yet).

- **A second living character is refused**, and the refusal names the living one. Claiming a reserved character through a link ([MR-049](stories.md#mr-049-reserved-characters-and-claim-links)) counts too, and a person whose only character is dead may claim. A reserved character has no player, so it counts against nobody.
- **Death saves.** A character at 0 hit points is "Caído". At the start of their turn they roll a death saving throw, in the app or typed (RN-18): 10 or more is a success, less is a failure, a natural 1 is two failures, a natural 20 returns with 1 hit point. A death saving throw is a saving throw: what gives advantage or disadvantage on every saving throw (exhaustion 3, for one) applies to it, and what is tied to an ability does not. With advantage or disadvantage, two d20 are rolled or typed, and the natural 1 and 20 are read on the die that counts. A save that waits for the player's answer says how it rolled by the dice drawn, whatever changes meanwhile; only the character's player and the master read how it rolls and why. Three successes make them stable ("Estável"). Damage while down counts a failure (two on a critical hit). Temporary hit points take damage first, at 0 hit points too: the death save failure counts what got through them, so a blow they absorb in full counts none and leaves a stable character stable. A character at 0 hit points, stable or dying, is unconscious (SRD 5.1), in a fight and outside one. In a fight it also falls prone, when it drops or when it joins at 0, and stays prone after a heal until it stands up (RN-22). Attacks against it have advantage, a trap's too, and a hit from within 5 feet is a critical hit, so two failures; with the prone, a weapon or spell attack from farther than 5 feet has advantage and disadvantage, which cancel to a straight roll; for weapon and spell attacks the suggested mode the attacker reads ("Como rolar o d20") says so. It fails Strength and Dexterity saving throws of a spell, a trap, an attack's rider, a zone, a scene and a group check with no die, and the damage lands as on any failed save. So does a creature that is Paralyzed, Petrified or Stunned (and one that is Unconscious for another reason). Any healing resets the counts. The counts stay with the character while it is at 0 hit points, from one fight to the next: a stable one joins stable, and one with three failures joins dying, for the master to confirm. Any hit point regained, in a fight or outside one, ends them: above 0 hit points they mean nothing, a new fall starts at 0 and 0, and three failures count as death only at 0 hit points (or at exhaustion level 6). The turn does not end until the roll is made, the master's end of turn included: when the player is away the master rolls for the character, in the app or by typing the result, and only then ends the turn. Outside combat the app does not roll death saves. Outside combat too, a character with three failed death saves is dead for every healing: a healing spell, Aid, any item given to the character, Spare the Dying and a hit die are refused as in a fight ("TARGET_DEAD") and spend nothing, and a rest of the table gives it nothing and goes on for the others. Spare the Dying leaves a character with fewer failures stable, in the fight it stands in too. The master's correction of hit points is never refused.
- **Instant death** (SRD 5.1). A damage that leaves the maximum or more after reaching 0 hit points (at 0, the whole of what got through the temporary hit points) kills outright, on a hit from above 0, at 0 and through a druid's beast form: the character is left at 0 with three failures and no success, and the master confirms the death. Aid's bonus and exhaustion count in the maximum. The rule applies to a damage applied in a combat: a trap's damage that waits outside the combat leaves the character at 0 with no failure, even when it is applied while one runs. Before applying, the master alone reads from which amount the damage kills.
- **Three failures do not kill by themselves.** The master sees "Morrendo · 3 falhas" and the question "Confirmar a morte" / "Ainda não". The players keep reading "Caída" and the counts, which are public: the app never says someone died before the master does. The confirmation cannot be undone with "Desfazer".
- **A dead character takes no healing** (in a combat, a healing spell, Spare the Dying, a Lay on Hands heal, Preserve Life, a potion or a table feature that heals, aimed at one, is refused before anything is spent, and Preserve Life shares no points with one; a heal already under way when its target dies, a healing roll or the heal of Vampiric Touch, heals nothing), and its player keeps reading the combat.
- **Reviver (the master).** A dead character can live again with 1 hit point and no death save counted, keeping the state it had before (draft or locked). It spends nothing and has no time limit. It is refused while the player has another living character. In a running combat the character keeps its place in the order, and the log says "O mestre reviveu <name>".
- **Revivify** ("Revivificar", SRD 5.1: 3rd level, touch, diamonds worth 300 gp) returns a creature that died in the last minute with 1 hit point, but not one that died of old age or lost a body part. In a combat the app counts the minute as 10 rounds from the round of the death. Out of combat the master answers whether it was less than a minute. A Counterspell answers it like any cast (RN-31), and a countered Revivify still spends the slot and the action. A player's list holds only the creatures the spell reaches now, and no refusal says why another is missing (RN-10). The master's switch "Revivificar não funciona nesta morte" takes a creature off the list.
- **On the screen**, the turn of someone who is down says "Brisa está caída", with the marks and "Rolar teste contra a morte".

See [Death and revival](../architecture/play/death-and-revival.md).

## RN-04: Reusable NPCs

The master uses their own characters in as many campaigns as they want.
That includes a dead player character (RN-03), which the master may reuse as an NPC in another campaign.

An NPC is a template: its hit points and position live on the combatant of each combat, so a combat in one campaign never changes the NPC in the others.
An NPC belongs to the master who created it, and players neither see nor create NPCs.
Using the same NPC in other campaigns is [MR-022](stories.md#mr-022-reuse-npcs).

## RN-05: Roles per campaign

A user can be master in one campaign and player in another.
The role belongs to the membership in a campaign, not to the user.

## RN-06: Session start notice

When the master starts the session, the members get a notice in the app, for whoever has the app open.
The session link requires the person to be signed in (with Google; RN-17 is not built) and opens the session only for members.

- The notice appears under the app bar, with an "Ao vivo" link in the bar. The app looks for open sessions every 30 seconds while the tab is visible. There is no push notification with the app closed.
- On the campaign page there is no notice: the session strip is the announcement. A player's strip shows "Entrar na sessão" when a session starts and drops it when it ends, without a reload.
- A non-member, including a pending member, cannot open the session page. They see "peça um convite ao mestre".

## RN-07: An invite is not the session link

The invite adds someone to the campaign; the session link only takes a member to it.
The master chooses how many uses an invite has and how long it lasts, and can revoke it at any time.

- The defaults are 1 use and 7 days. The master chooses 1 to 20 uses and 5 minutes to 30 days.
- The session link carries no secret. Membership is checked on every call, and on the live stream again every 60 seconds.

## RN-08: Import format

The player or the master chooses the format: the D&D Beyond sheet or the Portuguese-language sheet, both as fillable PDF.
There is no DOCX import.

**Not built** ([MR-007](stories.md#mr-007-import-a-sheet-from-pdf), Later).
The intended behaviour: the importer reads the PDF fields and shows the result for review before saving.

## RN-09: XP mode

Each campaign gives XP for defeated enemies, for gold or for milestones.
In the first two modes, the master also gives XP whenever they want.

| Mode | XP comes from | "Pode subir de nível" (RN-12) when |
| --- | --- | --- |
| By enemies | The challenge rating (ND) of the defeated enemies, or XP the master types | The sheet's XP reaches the next level |
| By gold | 1 XP per gold piece, converted when the group returns to town ("Voltar à cidade") | The sheet's XP reaches the next level |
| By milestones | The master marks a milestone and chooses who levels up. No screen shows an XP number | A milestone mark is above the sheet's level |

- **The split** is the total divided by the number of characters, rounded down. The leftover is lost on purpose, because the SRD does not say what to do with it: the app never invents XP, the master is told how much was lost, and may award it by hand. A creature of CR 0 is worth 10 XP in the table, and the master types 0 for one that does not attack.
- **Who receives.** A living player character of the campaign. At the end of a combat the master sees each defeated enemy's XP, the sum, who receives (by default those who fought and did not die) and the written split ("350 XP ÷ 3 = 116,67, arredondado para baixo. 2 XP se perdem na divisão."). "Dar 116 XP a cada um" gives the combat award, and "Agora não" leaves "XP do combate ainda não dado"; a fight whose defeated give no XP leaves no such line. "Dar XP" works at any time and asks for a reason (up to 120 characters) and a value (1 to 1,000,000).
- **An NPC's XP** is filled from its challenge rating, and the master may type another value ("Usar 50 XP" goes back to the table's). Only the master reads it (RN-20).
- **Undo.** The master undoes only the last award. It stays in the history as "Desfeito", and the undo takes back what each sheet gained.
- **History.** The whole campaign reads the history (who gave, when, why, how much each received), and players are told live when XP changes.
- **Changing the mode** after the campaign exists is the master's. If XP was already given, the app asks first and says how many awards and how much XP. Nothing is converted: the XP and the history stay, and the new mode applies from then on. The level-up notices change with the mode, because they are read from it.
- **Treasure.** "Voltar à cidade" converts the gold of the treasures the group found and nobody converted yet, 1 XP per gold piece, once each, only in a gold campaign. Undoing the last award frees them. A generated treasure ([MR-044](stories.md#mr-044-generate-treasure)) counts only its gold (coins, gems, art objects); magic items never become XP. In the other modes the treasure only goes into the session summary. See [Treasure](../architecture/maps/treasure.md).
- **Planned milestones.** In a milestones campaign, the master writes the milestones beforehand (texts up to 120 characters, at most 100 per campaign), in any order. When the group reaches one, the master marks it and chooses who levels up. A milestone is reached once, "Dar a mais alguém" gives it to someone left out, and undoing the mark sends it back to planned. "Registrar um marco fora da lista" covers what nobody planned. A reached milestone is never edited or removed. A campaign that counts XP refuses all this.
- **Who sees what (RN-20).** The planned milestones belong to the master. A player receives only the reached ones, with the day, the time and who leveled up.
- **Screens.** The NPC editor has "Nível de desafio (ND)" and "XP ao derrotar". Changing the ND redoes the XP from the table. The campaign page has "Experiência" for every member, and "Desfazer" for the master only, with the question in place and focus on "Voltar".

See [Progression](../architecture/progression.md).

## RN-10: Map without spoilers

A player receives only what their character can know.
What the master hid never reaches the player's device: not in an answer, not in a live event, not in an image.
The server leaves hidden things out of the response, never blank: no ID, no name, no description.
Anything the player asks for that they may not see answers as if it did not exist.
The master sees everything, and can open a map "as" a character to see exactly what that player receives.

**Maps and points.**
A map and a point are born hidden, and the master reveals and hides each one.
An NPC's token is born hidden. A player character's token is visible, and so is a creature's (a creature is on the group's side). Choosing the session's current map reveals it.
The player sees the revealed map and the current map, with the revealed points and visible tokens only; a submap point leads only to a map the player also sees.
While a combat runs on a map, no NPC token is on a player's map or on the table screen, with the fog of war or without; the token's own setting is kept and counts again when the combat ends.

**Moving tokens outside combat** ([MR-012](stories.md#mr-012-follow-the-session)).
Outside combat the master moves any character's token; a player moves only their own, alone, and only on a map where the master turned on "Os jogadores movem os próprios personagens" (off by default), and only while they see that token.
A token walks toward the square and stops before a wall, a locked door or a square marked "Não dá para passar", with no limit of movement.
It also stops on the first square of the area of a trap that fires on entering and that the character does not know, and the trap fires ([MR-035](stories.md#mr-035-traps)).
The master is told why it stopped; a player is told why only when the square in the way is one they see or remember: otherwise the answer says only that it stopped, and the player never learns what is there (a hidden NPC, a square in the fog).
The master taking the switch back while a player is moving makes the server refuse that move, and the player's screen says "O mestre voltou a mover os tokens.".

**The scene** ([MR-015](stories.md#mr-015-rp-scene-actions), [MR-031](stories.md#mr-031-npcs-in-the-scene)).
The master may hide an NPC on the stage ("Escondida dos jogadores") and an action of a scene ("Escondida"), when preparing or live.
A hidden NPC counts for the stage's limit of 4, but no player receives it: not its name, portrait or place on the stage, not in the open scene, not in a live hint, not in a cast list or as a target.
A hidden action reaches no player: not its name, DC, attempts or rolls, and a player's roll on it is refused exactly as a roll on an action that does not exist.
Hiding and showing tell the players the same hint as any change of the scene, so what was hidden leaves their screen, or enters it, at once; putting something on the stage hidden, or taking it off, and changing an action that stays hidden, tell only the master.
"Dar a fala" to a hidden NPC shows it: the master's tap means that it speaks now.
A line the master sends in the scene's conversation as a hidden NPC names it for the readers he chose and nothing else of it: not its portrait, not a place on the stage; only "Dar a fala" shows it.
A cast by or on an NPC, made while a scene is open to some players, is read in the list and the log by the players who were in the scene when it was made (and, for one that takes time, when it finished), and by no one who came in later.
One that takes time and finishes with no scene open keeps those players; one that finishes with the scene open to the whole table follows the scene open from then on, like a cast made then.
A cast of their own character stays theirs, without the NPC target for a player who was not among them.

**Who is in the scene** (["Quem está na cena"](stories.md#mr-015-rp-scene-actions), [MR-015](stories.md#mr-015-rp-scene-actions)).
A scene is open to the whole table, a player who joins later included, or to exactly the players the master picks, who he may change while it is open.
A player who is out gets no scene at all, exactly as when none is open: not its name, point, description, actions, rolls, stage or portraits, not the group check asked in it, not a live hint, and a roll of theirs is refused as with no open scene.
A player who comes in reads the scene at once and a player who goes out loses it at once, each told by the same hint as any change of the scene.
With the master's switch "Os jogadores podem entrar" on, a player who is out reads the scene's name and that they may join and nothing else, and joining makes them one of its players for what follows (an image shown to the scene's players reaches them; one shown to chosen players does not).
The master may name any player of the campaign, also the player of a dead character: the audience is about players, not characters.
The checks passed in it count in the summary only for the master and the players who were in, also when the action is hidden afterwards; a scene is "discovered" for the group's notes when it is open to everyone, and, while it is open to only some players, by each of them alone: no other player's notes list its name or accept it as a label.
A clue revealed to a player who is out reaches their notes and nothing else of the scene.

**Who sees the image** (["Quem vê a imagem"](stories.md#mr-028-show-an-image-to-the-players), [MR-028](stories.md#mr-028-show-an-image-to-the-players)).
The image the master shows has one audience: the whole table (the only one when no scene is open or the open scene is open to everyone), the scene's players (the default while a scene is open to only some, following who is in while that scene stays open), or chosen players.
The master changes it while the image is shown: "Mostrar a toda a mesa" widens it, "Mudar quem vê" picks the players.
A player taken out loses the image at once, in the read, on the live stream and on the image route; one brought in gets it at once.
When the scene closes, another opens, or it opens to everyone, an image shown to its players stays with those same players and no one else, and an image left with the players ("Deixar com os jogadores") is left only with the players of its audience.
A player outside the audience never receives the image, its name or its ID, also not in the summary; deleting the image tells only the master and the players who saw it.
An image left with the players again keeps the widest audience; only taking it back narrows it.

**Fog of war** ([MR-036](stories.md#mr-036-fog-of-war-by-sight)).
On a map with fog on, the player receives only what their character sees now or has already seen: the walls and light the master painted, the light points and carried lights, the clouds and Darkness that spells leave on the map, and the sheet's darkvision, blindsight, truesight and Devil's Sight decide.

- It does not reach them: the map image (they receive only tiles of squares they saw or remember, black elsewhere), a point they neither see nor remember, an NPC token outside their sight, the light layer, or a wall far from what they see.
- A player character's token always arrives. A token the master hid still lights the map, and the player sees the brightness, not who carries it.
- What was seen stays, darkened and without creatures, until the master clears it ("Esquecer o que foi visto") or changes the grid or the image.
- A map in "Claro" (bright base light) shows the whole floor plan to the players, but creatures and points still follow what the characters see, and a secret door reads as a wall. A room that must stay secret uses "Penumbra", which a generated dungeon gets.
- On a fog map the master is warned, and only the master, of each player character that sees nothing where it stands: each square it looks from is dark (the base light is "Escuro" and no painted light or light source reaches it, counting the lights of NPCs the players cannot see, or it stands in a Darkness) and it has no darkvision, blindsight, truesight or Devil's Sight that works there (darkvision does not work in a Darkness). On a map without fog nobody is in the dark. In "Penumbra" and "Claro" nobody is, unless a Darkness is up.
  The warning is read again when the lights or the Darkness change, for example when a carried light goes out or a Darkness appears or ends.
- Fog Cloud, Stinking Cloud and Wall of Fire block the line of sight, and Darkness cancels light and darkvision (RN-37). A hidden caster's cloud, wall or Darkness still shows to the players as the squares they cannot see now: its footprint, with no zone and no caster.
- A fog map's image is the master's alone: showing it in the session, leaving it with the players, or using it as a portrait or as another map's background gives a copy.
- Combat on a fog map is covered in RN-20. The player of a dead character sees what the living party sees. An ended combat has no fog.

**What a player reads of an attack.** The reason of a mode reads "Outra fonte" when it rests on a creature's senses, on a creature beside that the player does not see, or on an area the player is not shown (a hidden caster's cloud or Darkness). A player never reads which sense a creature has.

**The light in a Perception check.** A Wisdom (Perception) check that names no square (a scene's action, a group check or a roll the master asks for, a puzzle's hint) is read where the character stands, on a map with fog: the combat's map when the character is in a combat, else the map of the open scene's point. It has disadvantage:

- in dim light: "Você está na penumbra: desvantagem na Percepção";
- in the dark: "Você está no escuro: desvantagem na Percepção" (darkvision takes the dim light away and turns plain dark into dim light, which gives the sentence above; a magical Darkness stays dark to it);
- in a Fog Cloud, a Stinking Cloud or a Wall of Fire: "Você está numa área que bloqueia a visão: desvantagem na Percepção" (this one alone when the dark holds too).

Blindsight takes all three away; truesight takes the dim light and the dark away, not a cloud, and Devil's Sight takes the dark away, not the dim light. The check does not fail by itself: the app knows the square the character stands on, not what it looks for, so the master says when it does.
The master marks a check "Pela audição ou pelo olfato" ("A luz não conta neste teste."), on a scene's action or in "Pedir um teste", for Perception only, and it takes no light. A puzzle's hint has no such mark.
The player reads the reason that holds without the areas they are not shown: when the light or an area they see already gives the disadvantage, they read that sentence, whatever else covers the character. The reason reads "Outra fonte" only when an area they are not shown is what gives the disadvantage. The master reads what holds.
A check that waits for an answer (Lucky, a Bardic Inspiration die) keeps the mode and the reasons it was asked with. The dice of effects such as Guidance, Bless and Bane are read when the answer comes.
The master who types the dice for a player reads how that check will be rolled.
A trap search reads the squares it searches, not this ([MR-035](stories.md#mr-035-traps)), and the passive notice of a trap is not changed by this rule.

See [Fog of war](../architecture/maps/fog.md).

**Images.**
The gallery is the master's. A player downloads an image only while seeing it: the background of a map they see, or the image the master shows in the session.
The master may leave an image with the players ("Deixar com os jogadores") and take it back. A player who may not see the image gets the same answer as for an image that does not exist.
An NPC's portrait is served only while the NPC is on the stage of the open scene.

**Scenes, clues and hooks** (MR-015, MR-029, MR-030, MR-031).
The master may open a hidden scene point; the scene reaches the players and the point stays off their map. A scene counts as discovered once the master reveals the point or opens it, for the whole group, and its name may then label a player's note, but only for a scene of a map the player can open. A scene action's DC and the master's hooks never reach a player (RN-20).

**Traps, treasures, lights and layers** (MR-034 to MR-036, MR-041, MR-044).

- A trap not revealed to the player's character never reaches them: no ID, no position, no event. It arrives when the master reveals it to that character or to everyone, when the character notices or finds it, or when it fired. Then the player reads name, description, position, area and state, never the DCs, the trigger or the effect.
- A trap search reads the same when there is nothing and when the test failed. The player reads "passou" or "falhou", never the DC.
- A hidden treasure carries neither description nor value. Once found, everyone who sees the map reads both and who found it. The XP history a player reads says only how many treasures a "Voltar à cidade" converted and the total gold.
- A light point never goes to a player (they see the light, not the point). Of the painted layers, a player receives only wall, difficult terrain and cover. A carried light goes only to the master and its owner.
- A move cut short by an unknown trap says nothing of it beforehand. In a combat it only says that it stopped; outside one, once the trap fired, its mover and the master are told that a trap stopped the move.

**Generated dungeons.** The room list and the generator's record are the master's. A player reads nothing of them, before or after the map is revealed.

**Reserved characters** ([MR-049](stories.md#mr-049-reserved-characters-and-claim-links)).
No player reads a character the master made for a player to claim until someone claims it: not in lists, by ID, in the party, the combat, the map, the XP or the session summary. The person with the link, once signed in, sees only name, race, class, level, who sent it and the campaign's name.

**The table screen** (the TV at the table).
The master opens it on a screen the whole table sees, and it reads as a player with no character: what every player may read, and nothing that only one of them does.
The master chooses to follow what the table sees or to pin one item, and the server decides what shows.
What goes to the TV:

| Part | The TV receives | The TV never receives |
| --- | --- | --- |
| "Mapa" | The map as the group sees it: revealed points, visible tokens and the squares the group sees or remembers. With the fog on and "Visão do grupo" off, only that the map is hidden by the fog | The map's image on a fog map, hidden points, traps, treasures, light, unseen cells, a token no character sees |
| "Ordem e vez" | The combatants the table sees with name, initial and one word of state (RN-20), whose turn it is, and "Vez do mestre" when the turn is a combatant the table does not see. A table creature in the combat is named. The state word is sent by the server: FALLEN for a player character that is down or stable, DEFEATED for a dead one, as the player reads it | Hit points, armor class, initiative, conditions, a hidden NPC, an NPC unseen on a fog map |
| "Combate" | The round and up to 6 lines of the log that every player reads ("Último no combate"). The server sends up to 6 in every combat; the app chooses how many to draw | A line only some players read, the master's lines, a hidden combatant, an NPC's dice, the name of table content the master hid (RN-23). Only combat begun, combat ended, door opened, and the entries told as a move, an attack, a spell or an action are lines; no other kind is |
| "Imagem e documento" | The image shown to the whole table (the TV has no document of its own: the campaign document is the master's) | An image for chosen players, one left with the players, the gallery |
| "Cena" | The name and description of a scene open to the whole table, and the NPCs the table sees on its stage, with the one who is speaking now | A scene for chosen players, a hidden NPC, hooks, clues, actions and DCs |
| "Rolagens" | Up to 3 free rolls made for the whole table | A roll "Só eu" |
| "Conversa" | Nothing: the conversation never goes to the TV (RN-36) | Every line, narration to the whole table included |
| "Conteúdo da mesa" | Only the name the order or the log already gives every player (a table creature in the combat). A spell or action of the table is told as "conjurou uma magia" or "agiu", never by name | Never the entry itself or an entry the master hid |
| "Do mestre" | Nothing | Notes, the campaign document, hooks, clues and DCs, the master's adjustments, pending questions |

A scene or an image meant for chosen players is not shown; the master's panel says so ("Cena aberta só para alguns").
Only the master opens the table screen: a player is refused, and someone who is not in the campaign gets the answer for a campaign that does not exist.
See [MR-056](stories.md#mr-056-show-the-table-on-a-screen) and [The table screen](../architecture/play/table-screen.md).

**Other secrets.**
The reason the master gives when asking for changes to a character (RN-15) reaches only the master and the owner.
A player's notes are private to them. The master does not read them.

**The trap search is the same for every trap.**
The player's menu is Perception, Investigation and "Outra perícia…", with a constant line "Algumas armadilhas só se acham com uma perícia específica", whatever is nearby.
Perception meets a trap's DC to notice it and Investigation its DC to find it. Another skill finds only the traps whose master listed it; for the others the search reads exactly as a search that fell short ("Achou" or "Nada", never "Falhou"), at the same cost.

**The second creature of a cantrip.**
The list of who may take it, the refusal of a creature that is not on it and the attack's line never tell a player of a hidden creature, or of one they did not see.

The tests that prove this are described in [Testing](../testing.md#leak-tests-rn-10): a campaign with one hidden thing of each kind, every read, every live event, every image and every fog tile asked by every kind of person, and a guard that fails when a new procedure is not classified.

## RN-11: Master notes

Only the master reads and edits the master notes.
No other answer carries them, and an automated test proves a player never receives them.

## RN-12: Level up

The player levels up through the guided edit of the sheet that RN-01 allows while the character "Pode subir de nível" ([MR-040](stories.md#mr-040-level-up-from-the-sheet)).
The page has the steps Habilidades, Vida, Escolhas, Magias and Resumo, without the steps that have nothing to choose.
The master can also apply the new level in the sheet editor.
The full level-up screen of [MR-017](stories.md#mr-017-level-up) is for after the MVP.

- **When it holds.** In a campaign by enemies or by gold, when the sheet's XP reaches the next level (300 for level 2, 900 for 3, 2,700 for 4...). In a milestones campaign, when a milestone mark exists whose level the sheet has not yet passed. Nobody levels up from level 20.
- **Who sees the notice.** The master and the owner, of a living player character.
- **The screens.** The label "Pode subir de nível" (arrow and words, never colour alone) appears in "Personagens dos jogadores", in "Experiência" and on the sheet. In an XP campaign the sheet shows the XP bar and "Chegou aos 2.700 XP do nível 4.", followed by "Suba o nível pelo botão abaixo." for the owner or "Suba o nível na ficha." for the master. The button "Subir para o nível N" is the owner's only, on the locked sheet. Without the mark, the route says leveling up is not possible yet, and the master is told the level-up is the player's.
- **After the level-up** the label goes away by itself, and open sessions are told that XP changed.
- **Multiclassing** (SRD 5.1). The first step, "Subir em qual classe?", offers each class the character has and "Uma classe nova". A new class asks for 13 in the main ability of every class the character has and of the new one (the Fighter: Strength or Dexterity; the Monk, the Paladin and the Ranger: both abilities). A player is refused at the level-up and at creation, and the master's editor may go past it with a warning. The new class enters at its level 1, with the proficiencies of the multiclass table only and never equipment. Extra Attack, Channel Divinity uses and Unarmored Defense do not add up. Spells known and prepared are each class's own, and the slots follow the multiclass spellcaster table (Pact Magic apart). The SRD is silent on a second Pact Magic class and on Magical Secrets across classes, so the app treats each class alone.
- **Current hit points follow the maximum.** When a save changes the sheet's maximum, a character whose current hit points are set gains what the maximum gained, so a wound stays a wound; a maximum that falls never leaves the current above it.

See [Level up](../architecture/rules-level-up.md).

## RN-13: More than one master

A campaign can have more than one master, and a master can hand the campaign over to another.

**Not built** ([MR-023](stories.md#mr-023-hand-over-or-share-the-campaign), after the MVP).
A campaign has one master, its creator.
Once built, the campaign is deleted only when the last master leaves (see [Privacy](../privacy.md#delete-the-account)).
See [ADR-0011](../adr/0011-authorization-roles-per-campaign-checked-per-request.md).

## RN-14: Creating a campaign needs a full master account

Any account can play.
To create a campaign, the account must be a full master account, which today exists only with Google.

Every account comes from the OIDC sign-in (Google in production), so every account is a full master account.
The only gate is the optional list of e-mails allowed to create campaigns (RN-30).
When another way to sign in arrives (RN-17), creating a campaign must refuse accounts without a Google identity, as [ADR-0009](../adr/0009-table-accounts-for-players-without-google.md) proposed.

## RN-15: Invite with approval

Through the invite link, the player creates their own character right away.
The master approves or rejects that character before it counts for the campaign.

- **The invite.** The master ticks "Exigir aprovação do mestre" on an invite. Whoever accepts it becomes a pending member and goes straight to create a character, which is born pending and editable.
- **What a pending member can do.** See the campaign name and XP mode, create, read and edit their own character, read the table rules (RN-24) and make abilities with the 4d6 the server keeps. Everything else answers as if they were not in the campaign. A session does not lock a pending character, and it cannot die. Its sheet shows "Aparece quando o mestre aprovar o personagem." in place of the player notes and the creatures panel.
- **The master decides.** Approving makes the character a draft and the player a member. "Recusar personagem" deletes the character and the pending membership, and the player needs a new invite; its confirmation is drawn as an action with no way back.
- **Pending without a character.** The master sees who is pending without a character, with when they joined and when it expires, and can remove them. Such a membership is deleted on its own 30 days after joining, and from that moment the person no longer counts as a member.
- **An ordinary invite** (without approval, still valid) accepted by a pending player makes them a member at once, spends one use and approves their waiting character. An invite with approval changes nothing for them.
- **Asking for changes ("Pedir ajustes").** The master can send the character back with a reason (1 to 500 characters, required). The character stays pending, and the player reads the reason, edits and taps "Enviar de novo". Editing never sends by itself. The master can approve or reject at any point, and asking again replaces the reason. Only the master and the owner read the reason. It is deleted when the character is approved or rejected, when the character, the campaign or the account is deleted, and when an ordinary invite approves the player.

See [Campaigns](../architecture/campaigns.md#pending-member).

## RN-16: Account deletion and inactivity

**Not built.**
There is no screen to delete an account and no inactivity setting.
This is the intended behaviour:

- When a player deletes their account, their characters stay linked to the campaign's master and are not deleted, or are deleted along with the account if the person prefers.
- When a master deletes their account, they have 30 days to come back by signing in again with the same account; after that, everything is deleted. In any deletion, everything is gone for good 30 days later.
- Each person chooses in their profile how much inactivity leads to deleting the account; the default is 1 year.

A character a player claimed through a link ([MR-049](stories.md#mr-049-reserved-characters-and-claim-links)) whose player then deleted the account stays with the master like any other, not reserved; the master may give it back to the reserve and send it to someone else.
See [Privacy](../privacy.md#delete-the-account) for the full flow, including the caveat about personal data in the character's free text.

## RN-17: Player sign-in without Google

**Not built.**
Every account signs in through the OIDC provider (RN-14).
This is the intended behaviour: the player signs in with an anonymous login, with no e-mail or real name.
The master's nickname together with the player's nickname identifies the account uniquely (the nickname is per table, not per campaign, as [ADR-0009](../adr/0009-table-accounts-for-players-without-google.md) proposed).
The player signs in without a password; when the first 30-day session expires, they must set a password or link Google to continue.

## RN-18: Physical or app dice

The master chooses whether the campaign lets players choose the dice.
If it does, each player chooses between rolling in the app or rolling the physical die and typing the result.
If it does not, everyone uses the type the master picks.

| Campaign setting | The player's roll |
| --- | --- |
| "Cada jogador escolhe" (the default) | Chosen at each roll: "Rolar no app" or "Digitar o resultado". The stored preference only sets which one the screen highlights |
| Everyone rolls in the app | A typed value is refused |
| Everyone rolls their own dice | The app roll is refused |

- A change applies from the next roll. NPCs always roll in the app, and the master can type a value.
- With a physical die the player types the sum of the dice without the modifier (the d20 face, 1 to 20), and the app adds the modifier. The sum must fit between the minimum and the maximum of the dice.
- The rule covers initiative, attack and damage rolls, spell attacks, spell damage and healing, Second Wind, death saves, the d20 of an RP scene action, searching for traps, puzzle hints, the group check, both sides of a contest, Hide, the ability check of Counterspell and the 4d6 ability scores of a new sheet. A mode the master forced refuses the other way with "A campanha mudou a forma de rolar os dados. Recarregue a página.".
- The dice of the magic items' dawn, rolled by the master for the whole table, are always rolled by the app, like the reroll exceptions above.
- A spell with several attack rolls (rays: Raio Ardente) takes one typed d20 per attack roll at a table with physical dice, or the pair when that ray has advantage or disadvantage: one roll for each ray, in the order of the targets and of the rays each target takes. The same holds when the spell is released from a readied action's window. A single d20 cannot stand for several attack rolls.
- A spell target's saving throw is always rolled by the app with the sheet's bonus.
- A table feature's reroll ("rolar de novo?", RN-23) is rolled by the app even when the master forces physical dice: it is the one d20 the player cannot type.
- The hit points rolled when a character is created are not part of this rule.
- Screens: the master's "Dados" panel, the player's "Como você rola os dados", and the roll sheets, which show "Rolar no app" and "Digitar o resultado" in the order of the preference, or only the way a forced mode allows.

## RN-19: Initiative

In a battle with several identical NPCs, each rolls its own initiative; the group does not roll together.

- The app rolls every NPC copy at once, one roll each (d20 plus the sheet's bonus). The player rolls their own, in the app or typing the physical d20 (RN-18). The exceptions are the creatures of a single summon of a player character, which share one roll, and a creature its owner's bonus action commands, which rolls none.
- The order is the highest total, then the highest bonus, and when both tie the master decides. Combat starts only with all initiatives in.
- **Correcting an initiative.** In a running fight the master may change a total, from 1 to 99, of a combatant that has one. A summon's creatures move together; a commanded creature, a mount that carries a rider and a defeated combatant take no correction of their own.
  It is worth at once when the combatant keeps its place before or after the turn that is running. It waits when the turn is between the old and the new place, when it is that combatant's turn, or when the old or the new total is the one on turn; it comes in as the round changes, before the first group of the new round is chosen.
  A new correction replaces the one that waits, and the master may take it back; with a correction waiting, typing the total of now takes it back too and is no error. Nobody acts twice in a round or loses a turn.
  Everybody reads the log's line of the correction of a player's character or of a player's creature, with the two totals and, when it waits, the round it is worth from. Of an NPC's correction no player reads a number or a line: they only see the order change when it is worth. While an NPC's correction waits, and for a hidden NPC at any time, they see nothing.
- **Coming into a running fight.** The master may bring a player's character into a fight that is running, with its hit points, effects, form, concentration and creatures, and no initiative.
  Its player rolls it, in the app or typing the d20, with everything that touches that roll at the setup, or the master does.
  Until then it waits last, is given no turn, and the fight goes on.
  The whole table and the table screen read that it, or a creature of its, still waits for its initiative; of an NPC, never, nor of a commanded creature, which has none to roll.
  Once rolled it acts from its place: this round if that comes after the turn that is running, otherwise the next; with the same total as the group on turn, it joins that group from the next round.
  Until its first turn begins, the player and the master read whether the character acts in this round or in the next.
  A question about that d20 (Lucky, a Bardic Inspiration die) waits until it is answered, in any round.
  When a Bardic Inspiration die runs out, its question ends and the player rolls again.
  When nobody who can act holds the turn, the roll starts one, and that is not undone.
  In a running fight a second roll is refused, the master's too.
  "Desfazer" takes back the roll, then the entry; after the end of a turn it is reached only by taking that end back first, as for every action.
  It is offered on the log line of who came in.
- **A creature of the master's coming into a running fight on a map** takes a square then. It stands on its character's token when the square has room, else where [Placement](#rn-21-grid-movement) puts a creature without a square.
  A hidden one is placed too and stays hidden. A player's character, and its creatures, without a token stay for the master to put on the map.
  When the map has no room, the creature has no square: it has no targets and its attacks are off.
  A creature that was already in the fight without a square stays as it is.
- A reserved character (not claimed by a player yet) does not fight.
- **Shared turn.** Combatants side by side in the order with the same total, players and NPCs, play a single turn: everyone's turn starts together, each with their own economy, each player ends their own part, and the turn passes when the last one ends. Someone alone on a total is a group of one. A reinforcement with the same total acts from the group's next turn. Whoever leaves, dies or is defeated no longer holds the turn.

See [Combat](../architecture/play/combat.md).

## RN-20: What players see of enemies in combat

Players do not see enemy hit points as a number.
They see one word: "Ileso" (unhurt), "Ferido" (hurt), "Muito ferido" (badly hurt, half the hit points or less) or "Derrotado" (defeated).
They do not see enemy armor class or the rolls the master makes for NPCs either.
They see whether they hit or missed ("Acertou", "Errou", "Crítico") and the damage they take.
The same holds outside combat: a scene action's DC, other players' rolls, hooks, unrevealed clues, other players' notes, an action of a scene the master hid, an NPC on the stage the master hid and a scene open to players other than them never reach a player.
The master sees everything.

**Combatants and the log.**

- A hidden NPC does not come at all: not in the order, not on the map, and its turn shows as "Vez do mestre". The turn of a creature a player does not see lasts, for that player, until the saving throws that hold it are answered. (A save that holds nothing, as the one a player's damage asks of a creature they do not see, may still be open when the turn passes.)
- The combat log omits any line involving a hidden combatant, an NPC's dice and its hit points. A reaction's line follows this rule whichever side of the reaction is hidden: the reactor's own player keeps it, without the other's name. A hidden reactor that counters a player's spell leaves a line that names nobody, and Cutting Words on the roll of a creature hidden since leaves one that names only the bard.
- A creature's resistances, vulnerabilities and immunities (the nonmagical ones too, listed as "Resistência a perfurante de ataque não mágico" or "... de ataque não mágico nem prateado") are the master's. The damage a player reads on an NPC is the damage as rolled, so neither a halved total nor a missing line tells what the target resists.
- The same holds for damage on a character after the master applies it: the target's owner and the master read the amount taken. Another player reads, on the line of a spell, of a creature's action or of the rider on its hit, the amount as rolled; on an attack's line and a trap's, what the modifiers they may read leave of the roll, or the number the master set, if he set one, never what an effect that is hidden or for its owner alone does to it.
- The player's screen lists only the reasons for advantage or disadvantage it can see. The advantage a creature has because the master hid it (RN-34) is the master's: the attacked player reads no mode and no reason, even after the creature is shown. Divine Smite's extra die against an undead or fiend appears as "+1d8" with no reason.
- Cover reaches the player only as a degree and an origin ("Meia cobertura, do mapa"), never as an armor class or "+2 sobre 14". A target the player cannot see is not in the list.
- **A creature's trait that turns a failed saving throw into a success** (Legendary Resistance) is the master's: a player reads that the creature's save succeeded, never the roll that failed, how many uses are left or the name of the trait.
- **What a creature spent of its limited actions** (Recharge, N/day), the Recharge roll at the start of its turn and the reason a spent action is refused belong to the master and to the player who controls the creature; every other player reads none of them.
- **What the design accepts.** Splitting a turn with a visible NPC shows that the two tied. The numbers of the copies of an NPC that the players read have no gap made by a copy they have never read: a copy the master brings in hidden takes the lowest number that no copy in the fight has, and a copy the players have read keeps its label. The master's list never has two copies with one label.

**Joint turns.**
A player sees a group only if it has a player character.
A group of NPCs belongs to the master: the player sees the NPCs by name, with no box and no total, and on their turn reads "Vez dos Goblins".
A hidden member is never named: the turn waits for the master's part as "Falta o mestre".

**Spells and reactions.**

- A target's saving throw goes to the player as a word (passed or failed). The dice go to the master and the owner of a target character, never an NPC's. The DC goes to the master and the caster, and to the owner of the target that rolls the save when the table rule "Os jogadores veem a CD dos testes de resistência" is on (RN-24).
- The key and the uses a day of an innate use go to the master and the caster's owner, and every other player reads only that the cast was innate ("conjuração inata").
- A cast that touches a hidden combatant leaves no line for the player. The reaction prompt carries neither the attacker nor the hit's total. The player cannot aim at a hidden target.
- **Spells that read HP** (Sleep, Color Spray, Power Word Stun, Power Word Kill, Spare the Dying, Heal; "Sono", "Leque Cromático", "Palavra de Poder Atordoar", "Palavra de Poder Matar", "Estabilizar", "Cura Completa") are resolved with the real hit points, and the player still sees only words. The caster sees their own total (`5d8 (2, 4, 1, 5, 3) = 15`) and who was affected ("adormeceu"; "Sem efeito" for a target the spell did not affect), never a target's hit points or the reason. The master sees the total, each creature's hit points, what remained and the reason. Other players see only who was affected and the condition. Targets are listed in the caster's order, not the order of the total, which would reveal who has the least hit points. Power Word Kill on a player character takes them to 0 with three failures, and the master confirms the death (RN-03). What Sleep and Color Spray do, and whom they pass over, is in [RN-22](#rn-22-conditions-and-concentration). A player reads a creature passed over as one the pool did not reach; the master reads why, and the player of an elf or half-elf reads the Fey Ancestry words about their own character alone.
- **A heal that depends on the damage dealt** (Vampiric Touch) is half the damage the hit dealt, after the target's resistances, wherever the damage lands: temporary hit points, hit points, and what goes past 0 all count.
  The heal is a line of the log, written on every hit that lands, with 0 when nothing heals.
  Its numbers go only to the master and the caster's owner; another player reads the line with no numbers, and when the target is hidden no player reads the line, the caster's owner included.

**RP scenes** (MR-015).
An action's DC belongs to the master. A player never receives another player's roll.

- The scene point has the switch "Mostrar a CD aos jogadores", off by default. Off, the player gets no DC and is not told whether a roll passed. On, the player sees the DC of each action that has one and whether their own rolls passed ("Passou · CD 12", "Não passou · CD 10"), only for rolls made while the DC showed. Turning it on later does not reveal old rolls.
- Each action has an attempt limit per player (1 by default, 1 to 5, or 0 for no limit, which still stops at 200 rolls per character each time the scene is opened). A spent character is refused. The player reads only their own attempts ("Restam 2 de 3 tentativas"). The master can "Dar mais uma tentativa". Closing and reopening the scene resets the counts.
- The master's screen shows each action's DC and, on each roll, "Passou · CD 12" or "Não passou · CD 13", with "Só você vê a CD" (or "Os jogadores veem a CD"). The player screen with the switch off has no DC, no "CD" and no "passou" anywhere.

**Hooks, clues and notes** (MR-029, MR-030).
A player never receives the master's hooks, a clue not revealed to them, another player's note or the name of an undiscovered scene.
The master chooses whom to reveal each clue to; the button says who receives it and is disabled with nobody selected. Each player receives a clue once, and there is no "hide again".
Notes belong to whoever wrote them. The "Anotações" button and sheet panel exist only for the player.

**NPCs on stage** (MR-031).
The player receives from an NPC on stage only the name, the portrait and whether it speaks.
When the NPC leaves, its image stops loading and the screen falls back to initials.

**Combat highlights and the session summary** (MR-032).
Highlights never name an NPC, and damage to a hidden NPC enters only as a number.
Every member receives the categories with the winners' numbers; the master receives the table with each player's numbers, and a player only their own line.
The "Resumo da sessão" adds "Mais testes passados fora do combate", counting only rolls made while the scene showed the DC.
The text of a planned milestone that was reached and then undone stays in the XP history, because the players had already seen it. A milestone never reached never reaches a player.

**The character's creatures** (MR-037).
A creature's hit points are a number only for the owner and the master. Other players receive the state word in the order, the log and the live events, and never the AC, actions or movement. A creature's initiative, owner, type and name are public; a creature its owner's bonus action commands has no initiative. Another player's creature panel does not exist.
A druid in Wild Shape has a separate pool of beast hit points, a number only for the master and the druid's player. The druid keeps their temporary hit points in the form and they go first: the beast loses only what gets past them, and a new grant keeps the larger number. Everyone who sees the combatant learns which beast it is. The familiar's eyes are the master's and the owner's only, although the conditions they give are public labels.

**Sunlight in combat** (RN-29). Whether the master turned the sun on, where it reaches (the whole map, or the squares he painted), which creature stands in it and which sunlight trait that creature has are the master's alone, on a map the player sees in part or not at all. The player reads, at most, "Outra fonte" as the source of a roll the sun changed.

**Bestiary monsters** (RN-29).
The app never tells the player which creature a monster is, beyond the name the master gave it. The creature, the CR and the rolled hit points are the master's.
The same holds for its actions (RN-38 to RN-42): the stat block, the DCs, the escape DC, the saves the NPC's targets roll for the master and the action key never reach a player. The player reads the action's name, whether each target they see passed or failed and the damage they take; a rider offer is the master's alone.

**Combat on a map with fog** ([MR-036](stories.md#mr-036-fog-of-war-by-sight), RN-10).
Each player sees only the NPCs their character sees now (with "Visão do grupo", the ones the group sees). An NPC they do not see is like a hidden one: out of the order, with no name, state or square, its turn is "Vez do mestre", and naming it is answered as if it did not exist. Player characters and their creatures never disappear. Attacking an enemy the character cannot see is not possible in the app: the player tells the master.

- The log keeps who could see each line when it happened, so a line stays the player's after the NPC vanishes into the dark, and one they did not see never appears later. The line of a spell the player's own character cast is always theirs. The line of a Feather Fall names to every player the party's characters and creatures it saved, and to each player only the NPCs they saw.
- A hidden NPC's moves and what the master does to hidden combatants tell the players nothing.
- The cover the player reads counts only the terrain they know and the creatures they see. The opportunity attack requires the reactor to sense the mover from its own space (RN-21).
- Once the master fires a trap, every player reads its name in the combat log, even if its square is in the dark. What it did to an NPC the player did not see does not appear in their line.
- **What remains visible:** the player knows that something happened when a combat notice arrives for an NPC they saw leave.

See [Combat under fog](../architecture/play/fog.md#combat-under-fog) and [Testing](../testing.md#leak-tests-rn-10).

## RN-21: Grid movement

On the map grid, each square is 1.5 m and movement is a **circle**.
The distance between two squares is the straight line between their centres (a diagonal step costs about 2.1 m, not 1.5 m), and what a combatant can reach is the circle of its remaining movement.
The app stops a player from moving farther than the turn's movement: it warns and refuses.
The master moves anyone anywhere, but not into a wall. The one exception is an NPC he drags on its own turn: that move is a player's (the exact line, rubble and creatures counted, the NPC's movement spent, stopped by walls and squares marked "Não dá para passar"), and a drag past the movement left is refused until the master confirms "Mover mesmo assim", which moves it for free, with no limit and no opportunity attacks, like "Movimento forçado". Out of its turn, and for a player's character, the master's drag stays a free placement.

| Rule | What the player gets |
| --- | --- |
| Speed | The speed is cut by 10 ft in heavy armor whose Strength requirement is not met (dwarves are not slowed). A condition that sets the speed to 0 or stops movement leaves none. Each speed is the limit on its own surface (SRD 5.1, "Using Different Speeds"): the walking speed on the floor, the swimming speed in water, the climbing speed on a climbable surface, and a fly speed everywhere while the creature is in the air (a creature with no walking or flying speed uses its best swimming or climbing speed on the floor). The turn has one count of what was spent: when a creature changes from one speed to another, what it already spent is taken from the new speed, and with nothing left it cannot move on. Without a swimming or climbing speed, water and a climbable surface are held to the walking speed and keep their extra cost. The Dash, the effects and the conditions that leave no speed apply to each speed. A jump is on foot: the walking speed pays for it, and what is left afterwards is counted at the speed of the surface it lands on. The counter on the screen is what is left at the speed of the surface the creature stands on; for one that walks and flies it is the most left by either, out of the greater of the two speeds |
| Walking and flying | A creature that walks and flies, and does not hover, chooses "on foot" or "flying" for each part of its move, and what it moved comes off each speed. On the ground the difficult terrain, the crawl and Spike Growth touch it; only walking builds the running start. A jump starts and ends on the ground and is paid by the walking speed. Moving "on foot" to where it already is lands a creature in the air: nothing is spent, nobody attacks it for it, no trap fires, and it comes into an area on the ground there, with that area's own rule (Grease and Spike Growth catch it, Entangle does not); a mount lands with its rider, and whoever gets off a mount is in the air when the mount is and they have a fly speed, and Misty Step off a mount puts them on the ground. On a creature's turn the master lands or lifts it by choosing the other way and dropping its token on its own square, also with nothing left to move. A player's prone creature does not take off before it stands. The counter shows the most it has left by either way. Without a map there is no choice |
| Speeds of a bestiary NPC | An NPC of a bestiary creature brings the fly, swim, climb and burrow speeds of its stat block. The walking speed is the sheet's, which the master may edit; a creature that flies and whose stat block has no walking speed (a ghost, a swarm of bats) never walks in a combat, whatever its sheet says. The NPC card lists the other speeds in metres after the walking one, with "(paira)" for a creature that hovers. A condition that leaves no speed hides them |
| Difficult terrain | Each difficult square entered costs 1.5 m more, once per square. A flyer ignores it on the ground (painted, Grease, Entangle, Spike Growth); Web fills the air, so a flyer pays it too |
| Swimming and climbing | Each metre swum in water the master painted, or climbed on a climbable surface, costs 1 extra metre, unless the creature has a swimming or climbing speed (from its sheet, a feature, an effect or a Wild Shape form); with that speed the surface is also paid from it, so a swimmer with a swimming speed past its walking speed goes farther in the water than on the floor. A flyer pays nothing, and a jump costs only its length. The screen says "Inclui 4,5 m nadando e 3,0 m rastejando." beside the cost, each extra with its word. A player plans on the water they have seen; water they have not seen stops the move short where the movement runs out, without saying why |
| Crawling | A prone creature on foot pays 1 extra metre per metre, on a map and in the movement spent by number. It adds to the other extras: over difficult terrain or in water it pays 3 per metre, not 4 |
| Walls, columns, squeezed corners | Refuse the move. Half-cover squares (a low wall, crates) cost nothing |
| Other creatures | Passing through a non-hostile creature's space costs as difficult terrain. A creature the walker's player does not see costs that extra once in a walk, however many of its squares the path crosses. A hostile creature's space can be crossed only if it is two sizes larger or smaller (a halfling, with Halfling Nimbleness, crosses any larger one). Nobody ends a move in another creature's space (a Tiny creature may share with Tiny creatures) |
| Creatures larger than one square | A Large creature takes 2 by 2 squares, a Huge one 3 by 3, a Gargantuan one 4 by 4, and walks with all of it (a mount carries its rider). Each step counts the squares newly entered for walls, terrain, creatures, doors, traps and entering a zone (Spike Growth counts every step with any square inside), the end needs the space free or one it can squeeze into, and it provokes only when no square it holds is in the enemy's reach any more. Where walls, columns, squares marked "Não dá para passar" or doors that walking does not open (locked, a portcullis, secret) leave room only for a creature one size smaller, it squeezes (SRD 5.1): it walks there and may end there, each squeezed step costs 1.5 m more, only the squares it holds count for traps, zones, opportunity attacks and sight, and while squeezed it has disadvantage on attacks and Dexterity saves and is attacked with advantage. A creature never makes another squeeze. The master may put it there too; a teleport and an automatic placement choose only a whole free space (walls, columns and shut doors all count). A push, a shove or a grappler's drag goes on squeezed where only a smaller space is left and costs no movement of the creature moved. A push or a shove opens no door: a push stops any creature at a shut one, a shove only a big creature. A grappler's walk opens shut doors for the grappler itself, and the creature it drags enters none; nobody gets off a mount through a shut door; the dragged creature, a rider getting off and a rider thrown take a whole free square when there is one, else one where they squeeze. A form that grows where it stands squeezes when only that fits |
| Range | Attack and spell range between two creatures is measured between their nearest squares, centre to centre, rounded down, so a 1.5 m reach holds on all eight sides. A weapon with the reach property reaches 3 m, also for the opportunity attack. On a map every creature is held to its reach, or to a ranged attack's long range: past it a player is refused and the master is [warned](#the-masters-warning). A creature with no square is the master's to judge |
| Jump | Long jump equals the Strength score in feet with a running start (at least 3 m on foot just before, in this turn) and half standing. High jump is 3 ft plus the Strength modifier with a running start and half standing. A long jump costs only its length and does not cross a wall. A player's prone creature does not jump, in the air or not: it stands up first. The master may jump it |
| Placement | A creature that comes to the map without a square is placed on free floor at least 3 squares from every player character, as near as possible to the encounter's battle point (or the middle of the map) |
| Teleport and forced moves | The master's forced move never provokes. A teleport cast (Misty Step) moves the caster to the square the player picked, and provokes nothing either |

- **The browser does no movement maths.** The server sends the reach (each square and its cost) and the screen draws it: a dashed circle of the remaining movement, each reachable square tinted, the cost in metres beside the chosen square. A square refused inside the circle says why (wall, enemy, occupied, extra cost) without naming what is in the way, and one outside says only "Longe demais". The remaining movement carries over to the next part ("Você já andou 3,0 m").
- **Unseen obstacles.** The server stops a move before a wall, before a creature that cannot be crossed, before the first square the remaining movement cannot pay, or at the first square of a trap's area. A walk that would cross a Web ends on its first square too, when the web would ask the creature now, and the save is asked there (RN-37). If the cause is something the player does not know, the screen says only "Você parou antes: algo bloqueou o caminho." (RN-10). Outside a combat a move also stops at the first square of the area of an armed trap that fires on entering and that the character does not know; the trap fires, and the mover and the master read "Parou: uma armadilha disparou.". A known trap is walked over, and whoever ends inside any armed area fires it. In a group each trap stops the first token to enter it (fewest squares, then the order asked) and the rest arrive; NPC tokens neither stop nor fire. A move stops only where a token landing would fire the trap ([MR-035](stories.md#mr-035-traps)).
- **Cover** (SRD 5.1): half +2, three-quarters +5 to AC and Dexterity saves, worked out for each attack from the lines between the two creatures' squares (with a creature larger than one square, the line that gives the least cover counts). Degrees do not add up, and a wall on the line is total cover. Spells the SRD says ignore cover (Sacred Flame) get none. The master may mark cover on a combatant. When a player attacks, creatures hidden from the players do not count as cover. Nobody aims at a target in total cover: a player is refused and the master is [warned](#the-masters-warning); the master's mark and the map's walls stay the master's.
- **Sides.** Player characters and their creatures are the party, NPCs are enemies, and the master can mark an NPC as "Aliado".

**Opportunity attacks.**
Leaving an enemy's reach provokes an opportunity attack, which the app offers to whoever can make it, except after Disengage ("Desengajar").

- The reactor must be hostile, sense the mover, have its reaction free, be able to act (not incapacitated, prone or defeated) and have a melee attack. The reach is its longest melee reach, at least 1.5 m, measured between the nearest squares of the two. A high jump moves nobody and does not provoke.
- Whoever may answer the offer and does not see the mover where it stands now reads the attack's mode and none of its sources; the master reads them.
- **Flyby.** A creature whose stat block has Flyby (the owl, the giant owl, the flying snake) provokes no opportunity attack while it moves in the air: the move offers none, and the move's warning marks no square for the master and for the creature's own player. For another player (who rides a mount that is not theirs, say) the warning marks the squares as for a flier without the trait. The master may still offer the attack by hand, with a map or without one. On foot it provokes as any other creature. A player who is not offered the attack reads nothing about why.
- **Who senses the mover.** Only a reactor that senses the mover is offered the attack, and it senses from the squares of its own space, with its own senses.
  Blindsight reaches a mover when the reactor is blinded, when the mover is invisible and when the reactor did not notice the mover's hide.
  Tremorsense does all of that and passes walls, light and clouds, but only for a mover that is on the ground.
  Truesight reaches an invisible mover and sees into magical darkness, but it does not pass a hide or blindness.
  Devil's Sight sees into magical darkness, at the range of the darkvision of the creature's stat block.
  Blindsight that comes from Echolocation or Blind Senses is lost while the creature is deafened.
  A sense works only within its range.
  Without a map, a range is not measured, and on a map without fog light and walls do not count.
  A mount and its rider are seen when either of them is.
  A creature the master hid is offered to no player's character, whatever that character senses.
  A player's character needs its player to see the mover too.
- The reactor's controller (the player, or the master for an NPC) attacks, declines ("Não atacar") or, for an absent player, the master follows without waiting ("Seguir sem esperar"). The attack is read from where the mover left the reach, and cover counts from there.
- **The mode of the d20.** The attack takes advantage or disadvantage as any other attack does, read with the mover on the square it left; an offer made by hand reads the mover where it stands.
  Whoever may answer sees why, and a source the master keeps reads "Outra fonte". The mover's player and everyone else read neither.
  With physical dice the sheet asks one d20, or two when the mode says so. If the mode changed before the dice were sent, the sheet asks the new number.
- **The mover's turn waits** ("Esperando a reação do mestre") until the offer and the damage of its attack are settled: the player cannot end the turn, act, attack, cast or move. The wait for the offer itself does not hold the master: he may still act, move and end that turn, which passes the offers over. But while an attack already announced for an offer waits for an answer (about its die, or to a reaction to it), that answer comes first for the master too: he cannot end that turn before it, and while a reaction is what waits he cannot act either, though he can still move pieces. He may give that answer himself. An offer nobody can answer any more is skipped by itself.
- If the attack takes the mover to 0 hit points, they go back to where they left the reach.
- The master can also offer one by hand ("Oferecer ataque de oportunidade"), for a reach the app did not see, on a map or off it; the same rules apply, except the places and the mover's Flyby: reach, square, light and walls are the master's word, and the range of a sense counts when both are on the map. Under fog the reactor's player must still see the mover to be asked; otherwise the master withdraws or skips the offer.
  An offer by hand for an NPC whose reaction is spent raises the [master's warning](#the-masters-warning), and the attack that answers it is not asked for the same rule again.
  The offer is a row of the NPC card's "Mais ações" menu, on a map or off it.
  The panel opens in place.
  On a map the candidates have a ring.
  The distance is only a hint.
  The master always decides.
- A player reads a warning before a move that may provoke ("Sair do alcance do Goblin 2 pode provocar um ataque de oportunidade"), worked out from what that player sees and nothing else, so it may differ from the offers. It takes each hostile creature they see that is not visibly blinded or incapacitated, at a reach of 1.5 m, and takes no account of senses, hides or invisibility. The master's warning is exact. A hidden reactor provokes all the same, and the mover reads only "Esperando o mestre". Other players see nothing.
- A move that enters a trap the character knows asks "Isso entra no Fosso escondido. Mover assim mesmo?".
- "Desfazer última ação" undoes moves, jumps and the Disengage flag. A move whose offer was answered can be undone only after undoing the answer.

**Mounted combat** (SRD 5.1, "Mounted Combat").
A rider mounts or dismounts a willing mount one size larger than itself (a Medium rider needs a Large mount; the pony and the mastiff of Find Steed are too small for it).
Mounting needs the mount within 1.5 m and costs half the rider's speed on the surface it stands on, the Dash not counted; dismounting costs the same and lands on a free neighbouring square.
A move holds one mount or one dismount.
A player mounts their own creatures and the mounts the master marked "Montaria" on the party's side, and the master mounts any creature.
A creature the master marked nothing acts on its own.
The pair is one occupant of the mount's space, and the mount's turn is its own.

- **A controlled mount** (the Find Steed steed, or a mount marked "adestrada") takes the rider's initiative and acts right after the rider, in one joint turn that ends when both parts have ended.
  It can only Dash, Disengage and Dodge, and the rider's player moves it, with its speed and its movement.
  The rider does not move on its own while mounted.
- **An independent mount** keeps its own initiative and its own turn, and carries the rider along.
- **Forced dismount.** When the mount is moved against its will (a shove or a push) or the rider is knocked prone, the rider's player makes a Dexterity saving throw against DC 10 (a window like the concentration save of RN-31): on a failure the rider falls prone within 1.5 m of the mount.
  The master rolls for an NPC rider.
- **A mount knocked prone or defeated** opens a reaction window for its rider (RN-31): the rider spends its reaction to land on its feet, or falls prone within 1.5 m.
  A steed the caster dismisses lets the rider land on its feet with no window.
- **An opportunity attack** against a mounted pair may target the mount or the rider.
- **Find Steed** (SRD 5.1) gives a character one bonded steed.
  A recast revives the same steed at full hit points, with its form, name and type, and refuses another form or type.
  "Dispensar" sends the steed away and keeps the bond, and "Libertar" ends the bond.
  In a combat that holds the steed, either one costs the owner's action; the master and a dismissal outside combat are free.
  At 0 hit points the steed disappears and the bond stays, so a recast brings it back.
  The steed's Intelligence is at least 6, and no effect reads a lower one.
  The caster picks celestial, fey or fiend; only the owner and the master read the choice.
  A spell that targets only the caster can also reach the steed (`also_steed`) while the caster rides it: a lasting effect lands on both, and any other spell leaves a text note.
- A player reads the link between two creatures only when they see both of them; a hidden mount leaves its rider plain, and no player reads the master's mark or another player's save roll.

**Sculpt Spells** (SRD 5.1, School of Evocation).
An evocation wizard from level 2, casting an evocation spell that affects other creatures it can see, spares up to 1 + the spell's level of them (the level it is cast at). A spared creature succeeds on its saving throw with no roll and takes no damage when the spell would deal half; the save line says "Esculpir Magias".
The caster is never among them, and only creatures the spell reaches and the caster sees can be named.

**Evasion** (SRD 5.1, Monk 7 and Rogue 7; also the ranger's Superior Hunter's Defense choice and a stat block's Evasion trait).
On a Dexterity saving throw that deals half damage on a success, a creature with Evasion takes no damage when it succeeds and half when it fails.
It applies to a spell's save, a trap's save and the aggressor's save against Hellish Rebuke, and not while the creature is incapacitated (Incapacitated, Paralyzed, Petrified, Stunned or Unconscious).
Any other ability, or a save that does not halve, is unchanged.

See [Movement in combat](../architecture/play/movement.md), [Maps and the grid](../architecture/rules-maps.md#grid) and [Combat design](../design/combat.md).

## RN-22: Conditions and concentration

The app marks conditions (prone, poisoned...) and concentration, and reminds the table when a rule applies.
It applies by itself only the speed 0 of the conditions that set it (grappled, restrained, paralyzed, petrified, stunned, unconscious) and the advantage or disadvantage they give to attack rolls and to the Dexterity saves of the restrained.
Every other effect of a condition is the master's to apply; the dialog "Mudar condições" says so.
Whoever becomes unconscious, and a player's character that drops to 0 hit points in a fight, also gets Prone, which stays after waking or healing until the creature stands up (SRD 5.1, Unconscious). The master may take it off.
An invisible creature outlined by Faerie Fire gets nothing from being invisible, as attacker or target: not in attack rolls, not against a Dodge and not in reactions.
A hide of an outlined creature still counts.
The advantages on saving throws that hold against one kind of source (racial ones: the halfling's Bravura against being frightened, the elf's Ancestral Feérico against being charmed, the gnome's Esperteza Gnômica on Intelligence, Wisdom and Charisma saves against magic, the dwarf's Resiliência Anã against poison; and those of a table feature or of a magic item, such as the Mantle of Spell Resistance against magic) apply by themselves when the app knows what the save is against: a spell's save (magic, and poison, charm or fear when the spell deals or imposes them), the save of an effect that lasts (magic for a spell's, plus what the effect gives) and a trap's (poison, charm, fear), and the roll card says which trait, feature or item gives the advantage. A save with no known source (the concentration save, a save the master asks for) keeps the sheet's reminder, and the master decides.
The master sets a combatant's conditions and ends concentration; a player ends only the concentration of their own character.
A condition with two sources (an effect and a mark of the master, a trap, a hold, a shove, a familiar's sight) ends with the last of them.
The others read a condition that also stands by itself as if no effect gave it, and the master's list shows both cards, where ending "Do mestre" takes the mark alone.
Taking a condition off the master's list ends every source of it.
A cure ends every source of the condition it cures, an effect that gives it too. While an effect gives Prone the creature cannot stand up; with no such effect, standing up takes it off.

The master may take a player's character out of a running fight, at 0 hit points too.
It takes what it would have at the fight's end: its effects with the time they have left, and its concentration; an effect under a concentration whose caster fell or keeps no effects, such as a monster, ends.
What it put on the others stays on them with the time it has left, a count that ran on its turn runs then on the affected one's, and a concentration that goes on keeps the effects it held (a Hunter's Mark goes with who made it); what lasts until a turn of its own ends, even under that concentration, and so does what a concentration that does not go on held. Its areas end and let go of whoever they hold.
Its creatures, its own mount among them, leave with it; another mount stays, whoever rode it stands on the ground, its grapples end and its open questions close, returning an Inspiration spent on one.
A damage still to settle that names it, or one of those creatures, is settled first. It may come back as a late entry.

In a running fight, each of the master's "Encerrar" on an effect, "Tirar de um alvo" and "Encerrar zona" is one step of "Desfazer": what ended is there again as it was.
The master's "Desfazer" takes back a removal from a running fight as one step: who left, with its creatures, stands there as it was, and the turn too.
It is refused, naming who and no number, when what left has changed since, or when the fight is over.
A hidden combatant's removal and its undo are the master's alone ([the cases](../architecture/play/undo.md#a-removal-from-a-running-fight)).
The log says "<nome> saiu do combate.": to everybody for a player's character or a creature the players see, to the master alone for one he keeps hidden. Whoever it is, an NPC, a monster or a creature that left with a character too, the lines written before read the same to each reader as before the removal: the name stays, and a creature that was hidden when it left stays unnamed to the players. The combat highlights and the session summary count them as if they had not left. The same holds for a creature its player sends away in the fight, which writes no line.
The line also names the creatures that left with a player's character, to everybody who reads it, the table screen included.
While the fight runs, the master and that character's player are told who left (and with which creatures) until it is in the fight again; the master still is after the end, for who receives XP.

Everyone who sees a combatant reads that it is concentrating.
The master and the combatant's own player read the name of the spell.
The others read the name of the party's and not of an enemy's, until the master chooses for that combatant.
Until then, the others do not read the name of a concentration while it holds an effect the master hid.
The master's choice holds until the combat ends, through later concentrations.
A readied spell's concentration is read only by the master and the readier's player (RN-10).
When a concentrating character takes damage, the game asks its owner for the concentration save: Constitution against DC 10 or half the damage, whichever is higher (RN-31).
The master's "Desfazer" takes back an answered save and gives back the concentration that the failure ended ([RN-02](#rn-02-hit-points-and-spell-slots)).
A table feature may give advantage on that save and no other; the app applies it ("Manter a concentração: vantagem"), and a disadvantage cancels it.
The concentration save counts the whole blow, what the temporary hit points absorbed included.
The log line of a concentration save names the spell to the master and the saver's own player; anyone else reads that the concentration was kept, with no name, and has no line for a failed save.
A spell that deals two damage types gives one reminder for the cast, from the sum of what landed.
The master's card reads "Teste de Constituição, 22 de dano, CD 11", with the whole damage of the blow; nobody else reads the DC.
In a combat, a "Dano/Cura" damage on a player's character asks its save by itself. Other hit points the master takes by hand (on an NPC or a creature, or by "Valor exato" or "Ajustar") ask no save by themselves, since the same hand mends mistakes: the master reads the DC and may ask the save, which the owner answers as after any damage (the app rolls it for an NPC or a creature, unless it has Legendary Resistance left to choose). Only the master reads that DC.
A trap's damage that waited for the master outside a combat, applied while the character is in the open combat, gives him the DC of a concentration the combat holds too, and he may ask the save once the combat runs.
Outside a combat there is no save window: the master's hit point correction and a trap's damage he applies give him the DC, over the same whole blow (hit points, temporary hit points and a beast form's hit points), and nobody else reads it. A heal or a correction upwards asks nothing, and at 0 hit points the concentration ends with no save.
A druid that falls unconscious returns to its own form, whatever gave the condition, in a combat and outside one (SRD 5.1, Wild Shape). A trap outside a combat only writes its condition down for the table, so it ends no form. Where the master can undo what gave the condition (in a combat: the condition list, a spell, a trap), the undo takes the condition away and does not give the form back. An effect added by hand, and anything outside a combat, has no undo. A druid that is down or incapacitated cannot take a form, in a combat or outside one. A paralyzed or stunned druid may still stay in the form they have, which takes no action. Outside a combat, an effect the master hides does not stop a player's call.
Casting a second concentration spell ends the first, and the log says that it ended; which spell it was is read by the master and the caster's own player.
A spell that holds only who fails its save or is hit (Hold Person, Ray of Enfeeblement) stops being concentrated on once it holds nobody, at the cast or with a later save.
The slot stays spent, and a spell the app only narrates keeps its concentration.
Who reads the line of the cast reads the line that says it ended, whatever stood in the area; a hidden caster's line of the end is the master's alone.
Concentration does not end with a combat: a character or a single NPC still concentrating on a spell when the combat ends keeps it (RN-32).
A readied spell holds the concentration until it is released or lost (RN-31): readying a spell ends another concentration, and the end of its concentration loses the spell.
A spell or the master that ends concentration on a summoning spell (Conjure Animals) dismisses the creatures of a player's character's casting.
An NPC's summoning is only recorded ([RN-29](#rn-29-monsters-in-combat)), so the monsters the master added for it stay.
A hit one of them already made keeps its damage: the same people roll, apply or discard it after the creature left, on whoever's turn.
A reaction its hit already asked (Shield) is still answered. One asked at the roll of its damage (Uncanny Dodge, Cutting Words) closes, and the damage lands as rolled. A damage rolled after the creature left asks for none.
The master's undo gives the concentration and the same creatures back.
A caster that becomes incapacitated loses the concentration, whatever gave the condition: the master, a spell, a creature, a trap or an effect (SRD 5.1).
A spell, a creature or a trap gives nothing to a creature immune to the condition, which keeps concentrating; the conditions the master marks read only the immunity an effect gives (Heroism, against Frightened), and an effect the master adds, or one given outside a combat, reads none.
A frightened creature has disadvantage on attacks and ability checks, contests among them, only while a source of its fear is in sight (SRD 5.1).
Blinded, a source it cannot see and a hider it has not noticed are out of sight, with or without a map.
Clouds and magical Darkness hide a source on any map; walls and darkness hide it on a map with fog of war. A source that fell or left the fight counts no longer.
With no source kept (a condition the master marks by hand) the disadvantage holds, and so it does outside a combat.
A player's walk or jump, or the walk of a mount the player steers, that would end nearer to a source the frightened creature sees is refused, be the frightened one the mover or the rider: the squares are still offered and the move is refused. The master moves anyone, and a push or a drag is never refused.
The roll names the source to whoever sees it ("Amedrontado por Múmia"); a source they do not see reads "Outra fonte".
Where a condition comes from is read only by who reads that condition, and only while the source is in the fight and they see it.
In a combat, where the change that gave the condition has an undo (the conditions the master marks, a spell, a trap), undoing it brings the concentration back with its effects, areas, creatures and Hunter's Mark; a change with no undo (an effect the master adds, a creature's rider used on a hit) brings nothing back.
Outside a combat, the master or a spell that incapacitates a character ends the cast it concentrates on, a casting that takes time fails, and taking the condition off brings nothing back.

An attack that leaves an effect on whoever it hits (Ray of Frost, Shocking Grasp, Chill Touch, Guiding Bolt, Acid Arrow) puts it there only once no reaction can turn the hit into a miss.
A spell that forces a saving throw later (Sleet Storm, Earthquake) rolls its saves and damage when it is cast; the master calls for the later ones. Spirit Guardians, Moonbeam, Cloudkill, Web, Grease, Entangle, Stinking Cloud, Spike Growth, Wall of Fire and Flaming Sphere are the exception: the app keeps their area and calls for the later saves by itself (RN-37).
Vampiric Touch attacks a creature in reach when it is cast, and heals the caster half the damage dealt.
The log shows the heal, and the master's undo takes it back.
The cast result says what the master applies on later turns, such as the attacks of Flame Blade and Vampiric Touch, made as an action, the bite of Faithful Hound and Eyebite's new target.
The app does not repeat them.
Gate and Demiplane leave to the master the portal, the plane and the named creature (Gate), the door, the room and what stays in it (Demiplane).

Conditions are public or owner-class.
Public conditions are readable by everyone.
Owner-class ones (charmed, deafened, exhaustion, frightened, invisible, poisoned) are readable only by the character's player and the master.
One exception: whoever attacks an invisible creature reads that it is invisible as the reason of the roll, with a weapon or a spell attack, in the options before the roll and in its result; nobody else does, and an effect the master hid still reads "Outra fonte".
Apart from that, another player never reads their key or name, in the combat, in a label or in the log; an effect that gives Envenenado and Derrubado reads "Derrubado" to the others.
A hidden combatant's conditions reach no player (RN-10, RN-20).

Sleep and Color Spray reach creatures from the fewest current hit points up, while the pool they roll lasts.
Sleep leaves each one it reaches unconscious for one minute, and one that takes damage wakes, only that one.
Color Spray leaves each one blinded until the start of the caster's next turn; damage does not end it.
Both pass over a creature that is unconscious or at 0 hit points.
Sleep also passes over undead, creatures immune to being charmed and creatures with Fey Ancestry.
Color Spray also passes over one that cannot see: blinded already, or immune to being blinded.
A creature passed over spends nothing of the pool.
Each creature's effect is its own, so the master ends one and the others stay ([Effects that last](#effects-that-last)).
Who reads why a creature was passed over is in [RN-20](#rn-20-what-players-see-of-enemies-in-combat).

### Effects that last

A spell or the master puts an effect on a character, an NPC, a creature or a monster: a condition with an end, a bonus or a penalty to rolls, to armor class or to speed, an extra action, a saving throw that repeats (SRD 5.1, "Duration", "Conditions", "Combining Magical Effects").
An effect is one record that belongs to its target, in a combat and outside it.
A character that enters or leaves a combat takes its effects along, with no copy and no loss.
A player's character keeps its effects after a fight, and so does a named NPC that stands in the fight once.
The effects on a bestiary monster and on copies of one NPC end with the combat, and a new fight never starts them with what an earlier one left.
When a fight ends, an effect under concentration does not stay on a character if its caster fell or keeps no effects, such as a monster or a copy of an NPC.
One added with no caster stays.
A named NPC that leaves a running fight goes home with what it has, and the master ends such an effect by hand.
A condition that a failed save gives for more than a minute, or until a cure, stays on a character that keeps its effects (RN-39).

- **One game time.** A round is 6 seconds, in a combat and outside it: 1 minute is 10 rounds, 1 hour is 600. Outside a combat there is no running clock. Game time moves only when the master moves it ("Passar o tempo"), when a cast takes time, or on a rest (a short rest is 1 hour, a long rest 8 hours). The card says "Dura 1 minuto", never a time of the day. Entering a combat converts the remaining seconds to whole rounds, rounded down. Leaving it gives the rounds left back to game time. An effect bound to a turn that never comes after the combat ends with the combat. A long rest ends the effects that last until one.
- **The clock in a combat.** An effect ends at the start or the end of the turn it names, and its card says "Restam N rodadas". At the end of a turn, the effects that ask a saving throw open one reaction window each (RN-31), the turn waits for them, then what ends at that turn ends. At the start of a turn, what ends at the start ends, an effect that deals damage rolls it once for each creature, and the start-of-turn saves open. A window closes by itself when its effect ends first.
  An effect anchored on the turn of a character that waits for its initiative ends at the latest as the next round starts, or with that character's first turn.
- **Concentration.** A concentration spell holds its effects as one casting: the caster stopping (incapacitated, at 0 hit points, or casting another concentration spell) ends all of them together. The same spell on the same target does not stack: the new one replaces the old. The master's "Desfazer" of what ended them brings them back.
- **Rolls.** The effects on a character count in every roll it makes: attacks, saving throws and checks in combat, and outside it the checks of a scene, a puzzle hint, a trap search, the saves a scene asks, and the checks and saving throws the master asks for ("Pedir um teste"), whether the player or the master rolls. The sources of a roll list each effect ("Bênção +1d4: 3"); what an effect the master hides adds reads "Outra fonte". A one-time effect ends when the roll is written, not while it waits for an answer, and a save that fails with no die takes nothing and spends nothing. A player on physical dice types the extra die's faces.
- **Examples the app applies.** Bless and Bane (a d4 on attack rolls and saving throws, also on trap saves and concentration saves), Haste (advantage on Dexterity saves, +2 armor class, double speed, one extra action, and a turn of lethargy at the end), Hold Person and Hideous Laughter (paralysis or prone, with a repeated save), Faerie Fire, Web, Pass without Trace, Longstrider, Shield of Faith, Guidance and Resistance (spent by the first roll they add to), Enhance Ability, Heroism, and Vicious Mockery (a target that cannot hear is spared and the player reads only that nothing happened; disadvantage on the target's next attack roll; the roll spends it, and its sources read "Zombaria Viciosa: desvantagem neste ataque"). Mage Armor (base armor class 13 + Dexterity) follows the equipped armor, and armor that is only carried reads as no armor, for Unarmored Defense too. It ends with a long rest, its time, or armor put on. It takes no hold of a creature that wears armor, whichever way it is cast: outside a combat the cast is refused with the reason, in a combat the hit reads no effect for the master, and an effect the master adds is refused when no target can have it.
- **Spells that change a roll or a number.**
  After the cast, the master, the caster's player and the target's player read one line for each target that says what the spell did; the line of the cast in the combat log names the spell and no number.
  An NPC outside a combat keeps no effect, and its line says the master applies it.
  - **Invisibility** ("Invisibilidade"): the targets are invisible, one more for each slot level above 2nd.
    It ends for a target that attacks (any attack roll, hit or miss, a grapple or a shove) or casts a spell, for that target only, and the attack that ends it keeps its advantage.
    A spell ends it however it is cast in the app, in a combat or outside one, a summoning cast from the sheet included; a feature's summon is no spell and ends nothing.
    A Revivify that waits for the master ends it when the master confirms, not when it is asked; a refusal ends nothing.
    The concentration ends with the last target.
    An action that only asks a saving throw does not end it.
    Greater Invisibility never ends this way, and an invisible condition the master marked by hand is the master's to end.
  - **Blur** ("Nublar"): attack rolls against the caster have disadvantage, except from an attacker that is blinded or whose blindsight, truesight or tremorsense reaches the caster; without a map every one of those senses reaches.
    Everyone reads "Nublado".
  - **Mirror Image** ("Reflexos"): three duplicates, with no concentration.
    Before the d20 of each weapon or spell attack (each ray on its own), another d20 sends the attack to a duplicate: 6, 8 or 11 or more with three, two or one left.
    A duplicate's armor class is 10 + the Dexterity modifier; a hit destroys it and does nothing else, and the action, the ammunition and the Help are spent.
    Areas, saving throws, Magic Missile and traps ignore the duplicates, and so does an attacker that is blinded or has one of Blur's senses.
    The spell ends with the last duplicate.
    Everyone reads how many are left; the duplicates' d20 and the number it needs are read by the master and the attacker's player, and nobody reads a duplicate's armor class.
    Who reads an attack's duplicates is settled when their d20 is rolled.
  - **Magic Weapon** ("Arma Mágica"): +1 to attack and damage with a 2nd-level slot, +2 with a 4th, +3 with a 6th, and the damage counts as magical.
    It takes only a weapon that is not magical already, never an unarmed strike, a natural weapon, a beast form's attack or loose ammunition.
    It stays with the character it was cast on; if the weapon changes hands, the master adjusts.
    Only the master casts it on an NPC's weapon.
  - **Barkskin** ("Pele de Árvore"): the armor class is never under 16, with cover and bonuses inside that number.
    The bearer's player and the master read "CA mínima 16", and so does the caster's player in the result of the cast; the others read only the name.
  - **Protection from Evil and Good**: aberrations, celestials, elementals, fey, fiends and undead, by their stat block, attack the target with disadvantage and cannot charm or frighten it.
    A condition the master marks by hand always lands.
    A new save against being charmed or frightened by one of them has advantage when the effect knows its caster.
    Possession is written on the card and is the master's to judge.
  - **Spider Climb** ("Patas de Aranha"): the climbing speed is the greater of the creature's own and its walking speed; a walking speed of 0 gives none.
    Walls and ceilings are the master's.
- **Chill Touch and Guiding Bolt** (SRD 5.1). A creature hit by Chill Touch regains no hit points until the start of the caster's next turn: the healing, potion or use is spent and gives 0, and a natural 20 on a death save counts as one success. Temporary hit points, Aid's raise and the master's correction still count. A creature hit by Guiding Bolt gives advantage to the next attack roll against it, made before the end of the caster's next turn; that roll spends it, hit or miss, and the master's undo gives it back. Both effects are public; one the master hides tells a player nothing, and the advantage reads "Outra fonte".
- **Charm Person and Animal Friendship** (SRD 5.1). A failed save leaves the creature Charmed for the spell's time (1 hour for Charm Person, 24 hours for Animal Friendship: rounds in a fight, game time after it): it ends with that time, when the master ends it, or with harm. Charm Person takes humanoids, and a target fighting the caster (on the other side of the caster, in an active combat) saves with advantage; the master moves a creature between sides as usual. Animal Friendship takes beasts of Intelligence 3 or less and gives no advantage. Each takes one more creature for each slot level above 1st. Damage above 0 from someone on the caster's side (the attacker, or who cast the spell or the zone that dealt it) ends the charm on that creature alone; a trap, a fall and the master's correction do not, and the undo of the damage puts it back. A caster who left the fight has no side, so no damage ends the charm then. A creature the spell does not take reads as no effect, and only the master reads why. The Charm Person card says the creature knows it was charmed when the spell ends.
- **Spells that hold a creature** (SRD 5.1). Blindness/Deafness leaves Blinded or Deafened, one pick made with the cast for every target (kept by a readied cast; blinded is public, deafened is the creature's player's and the master's), with a Constitution save at the end of each of its turns and one more creature per slot level above 2nd. Fear leaves Frightened with a Wisdom save at the end of the turn, which the card says is only for who does not see the caster (the app asks nothing about sight). Hypnotic Pattern leaves Charmed and Incapacitated with no movement, ends on any damage to that creature, passes over who is immune to being charmed (only the master reads why). Slow takes up to six creatures: half speed, −2 armor class, −2 on Dexterity saves only, no reactions and a Wisdom save at the end of the turn; the limit of actions is a line. A hit of Ray of Enfeeblement holds its target with a Constitution save at the end of its turn; the half damage is a line and the app halves nothing. Fear, Hypnotic Pattern, Slow and Ray of Enfeeblement are concentration. Pass without Trace takes the creatures the caster picks within 9 m (at least one and up to 10; a player cannot pick one behind total cover), gives +10 on Dexterity (Stealth) and says they leave no tracks. A passed save leaves nothing. A speed increase and a reduction both apply (Haste and Slow leave the speed as it was); of two increases only the higher counts, of two reductions the lower. **Who reads what:** of a creature they see, the players who do not play it read the label alone (Slow "Lento", Fear "Amedrontado", Ray of Enfeeblement "Enfraquecido", Blindness "Cego", Hypnotic Pattern "Incapacitado", never Charmed), never the numbers, who cast it, the DC or the end, which the master and the creature's own player read. Of a creature they do not see, or an effect the master hid or gave to the owner alone, they read nothing, and a roll's source reads "Outra fonte". The table screen shows no effect of anybody. Fear's label is the effect's: the condition Frightened stays the creature's player's and the master's from every other source. Deafened stays theirs too.
- **Saves an effect asks again.** The target's owner gets a reaction window. A save for an NPC or a character's creature, or for a player who chose "Deixar o mestre rolar por mim", is a card on the master's side: the master rolls it in the app, types a physical die, or, as a table option after a confirmation, skips it. A defeated creature owes no save. Where the effect gives the save a condition (Fear: only who does not see the caster repeats it), whoever rolls it may leave it unrolled, a player for their own character too ("Vejo quem conjurou: não rolar"; on the master's card "Vê quem conjurou: não rola", with no confirmation, as it is the effect's rule): the effect stays, the question closes, and the log and the undo treat it as the master's skip. The app asks nothing about sight. A player who may not read the effect is offered no such answer, and neither is one whose d20 of that save waits for a question.
- **Armor without proficiency** (SRD 5.1, "Armor"). A character that wears armor, or carries a shield, it is not proficient with has disadvantage on every ability check, saving throw and attack roll that uses Strength or Dexterity, and cannot cast spells. The sheet warns about it ("Armadura sem proficiência", "Escudo sem proficiência"); in a combat the roll lists "Armadura sem proficiência" among its sources, and the spells and the cantrips with an attack roll show "Armadura ou escudo sem proficiência" as the reason they are off. A spell attack is made with the casting ability, so the disadvantage does not touch it, but the spell is refused anyway. It reaches only a player's character: an NPC or a creature with a stat block is proficient with whatever it wears, so nothing of this ever comes from a stat block (nor from a druid in a beast form). Only Strength and Dexterity rolls get the disadvantage: a Constitution save (concentration included) and any Wisdom, Intelligence or Charisma check or save never do. A shield beside a two-handed weapon is not in use and counts for nothing. Taking the piece off lifts both.
- **Exhaustion** (SRD 5.1, Conditions), levels 1 to 6 on every creature: disadvantage on ability checks (1), speed halved (2), disadvantage on attack rolls and saving throws (3), hit point maximum halved (4), speed 0 (5), death (6). Lowering a level never heals. At level 6 the master confirms the death. A long rest with food and drink lowers by 1 the level of each rested character that began it with at least 1 hit point; the master turns that off with "Sem comida ou bebida".
- **What the players read (RN-10, RN-20).** The master chooses, per effect, whether players see it ("Os jogadores veem este efeito"), who reads it ("Todos os jogadores" or "Só o dono do alvo") and a label of at most 30 characters. An effect the master hides is theirs alone through every channel: the card, the labels of the order, the log, the turn options, and on a roll the source reads "Outra fonte". The DC of an NPC's effect reaches no player, except the one whose creature rolls its save when the table shows the DC of a save (RN-24). A spell's hit effect that makes an NPC roll a save is the same: the audience of the spell decides who reads the spell, never whether the player who made the hit learns what the hit did. That player reads how the save ended (it passed or it failed) and the condition it gave, but never the NPC's die, its modifier or its total. The spell's name is theirs when they cast it or when its audience is "Todos os jogadores"; when another character's spell with an owner-only audience is on their weapon, the line says "Outra fonte". The master reads everything, and another player reads nothing of an effect that is for its owner alone. A player's list of the effects on characters holds no NPC's. The log of a trap in a combat names the condition behind a circumstance of the roll only when the master does not hide the effect it comes from.
- **The saving throw of an effect the player may not read (RN-10).** The player reads the ability and "Outra fonte", as in "Teste de resistência de Sabedoria.".
  They read their own modifier, mode and dice.
  A reason of the roll that exists because of what the effect is reads "Outra fonte".
  They read whether the save passed, and nothing of what a pass or a failure does.
  They read no DC, even when the table shows the DC of a save.
  What a hidden effect adds with a failed save is hidden.
  Any other added effect has the audience of its own entry in the catalogue.
  If the master narrowed the audience of the first effect by hand, what it adds keeps that narrower one.
  The master reads everything.
- **The master.** "Adicionar um efeito" (spell, effect or condition; targets; caster; duration), "Mudar a duração" and "Encerrar" work in a combat ("Encerrar" also outside it, for one effect or a whole concentration). Outside a combat an effect comes from a spell cast there (RN-32), or from the master giving it to a character. A spell that asks a saving throw (Bane, Hold Person) has no effect outside a combat.

A player's live sheet shows "Seus efeitos" (name, caster, what it does, "Restam N rodadas" or "Dura 1 minuto", and the saving throw it asks, and its DC only when the table shows the DC of a save, RN-24) and an "Exaustão N" label, for the player's own characters only.
The master's combat has "Efeitos em jogo".
How it is built: [Architecture](../architecture/play/lasting-effects.md) and [rules and combat](../architecture/rules-combat.md).

## RN-23: Table content

The master registers classes, subclasses, races, subraces, backgrounds, spells, feats, options, class features, weapons and creatures that hold only in their campaign, next to the SRD 5.1.
Members read the campaign's content, except creatures (below); only the master writes.

- **A change takes effect at once, locked sheets included.** The sheet recalculates, and whatever fell outside the rules shows on it as a notice ("A classe mudou") with the exact sentences, without blocking other edits. Only the owner and the master read it. It disappears by itself when what it says is fixed. Only the owners of the sheets that use the changed entry are notified.
- **Nothing is deleted.** The master archives and unarchives; there is no "Apagar". An archived entry keeps working on the sheets that already use it, and is no longer offered as a new choice. The master is never given an archived entry as a new choice either: the screen names the refusal.
- **Table content never runs code.** Effects come from a closed menu (modifier, proficiency, resource, sense, roll mode, action, extra attack, ranged attack, Wild Shape, spell slots, choice, note, granted spell, maneuver die, reroll, flag, natural attack). A feature with only text always holds. The server returns every violation of an entry at once, each pointing at the editor field it belongs to, and a refused save changes nothing.
- **What players see.** Every enabled playable option, whole (numbers and effects). They look up every enabled spell under "Magias" ([MR-045](stories.md#mr-045-look-up-spells)) and pick on the sheet only from their class's list (each class's list by the level in it, with multiclass).
- **The switches.** On "Opções para os jogadores" the master turns each class, subclass, race, subrace, background, spell, feat, option, weapon and class feature on or off, SRD and table alike (one switch per option, how many sheets use it, "Ligar todas" and "Desligar todas" per kind, saved at once). Everything is on by default. What is off never reaches a player in any read; sheets that already use it keep working; a switched-off class hides its subclasses, features and options, and a switched-off race its subraces and traits, except on a sheet that already has the parent (a sheet keeps what its own race, class or subclass gives). A class feature the master switches off is the exception: it leaves every sheet of its class, as if the entry did not exist. A player's new choice of a switched-off option is refused (on create, edit and level up), an unrelated edit never is, and the master is never refused. A player's sheet keeps, when edited or leveled up, what the master archived or switched off afterwards.
  The master switches creatures on and off in the "Criaturas" group of this screen.
  The creature editor has the same switch.
- **A table spell can summon creatures.** They are the table's or the SRD's.
  They follow the rules of the SRD's summoning spells: the slot, concentration, replacement, dismissal and undo.
  The number of creatures may depend on the caster and on the slot used.
  A summon can say that the owner's bonus action commands the creature, within a distance (5 to 600 feet) or none.
  In a combat such a creature has no initiative and no turn: it sits right after its owner and acts on its owner's turn, the turn it is made included.
  Its economy, its effects and the areas on it count with its owner's turn; with the owner dead, when the order passes the owner's place.
  It has no reaction.
  A summon cast in a fight asks no initiative roll for it.
  The first thing it does on its owner's turn, a walk or an action, spends the owner's bonus action.
  After that it walks as its speed allows and takes one action until the owner's turn ends.
  It walks, stands up, attacks and uses the actions of text of its entry (the "Canhão" has its "Disparo" and, say, a flash of light).
  "Usar" spends the action as an attack does and writes one line with the action's name; it rolls nothing.
  The owner and the master read the text of the action.
  It has no Dash, Dodge, Disengage, Hide, Help, readied action, grapple, shove or extra action.
  No order can be given when the creature cannot act, the owner cannot act or is down, the bonus action is used or the creature is past the distance, and each has its own reason.
  The distance is measured when the bonus action is spent and not again; without a map nothing is measured.
  The master who uses the creature's own controls spends as the owner does, with a warning for a used bonus action and for the distance.
  Putting its token elsewhere is free.
  When the owner has no player, the master's drag on the turn is a paid walk and is refused like a player's; "Mover mesmo assim" puts the token there and spends nothing.
  Undoing what the creature did gives back the bonus action only when that was the first thing.
  Another player reads that the creature is there, never its hit points, its movement, its distance or why an order is refused.
  Players read the creatures as for any summon.
  The caster is offered the names of the creatures (no numbers) when choosing which to bring.
- **A table feature can summon creatures.** A class, subclass, race trait or background feature, or a feature the master adds to a class as its own entry, may bring creatures of the table or of the SRD.
  They follow the same rules as a summoning spell: concentration, replacement, dismissal and undo.
  The feature says how many creatures come, how many at a time, the turn and what a new casting does to the old ones.
  It also says how fast it casts and how long it lasts.
  A character's creature whose table summon states a time says until when it stays ("Fica por até 1 hora.") on its card, on its page and in a combat, to the master and its owner's player.
  As a spell's summon, it can say that the owner's bonus action commands the creature, within a distance (5 to 600 feet) or none; in a combat it sits and acts as that one does.
  Each casting spends one use of a resource of the feature (or of its class).
  The uses come back through the resource's own recharge.
  The use pays first.
  The entry can name the lowest circle of a spell slot that may pay once the use is gone.
  Then the caster chooses a normal or pact slot of that circle or higher, and the app spends it.
  A higher circle changes nothing, and `slot()` is 0 in the count.
  A slot paid this way is not a spell cast, so the bonus action spell limit ignores it.
  The undo gives back the use or the slot.
  A player reads the creatures as for any summon.
  A player who holds none does not read the creatures of the feature in the table's list or on a creature's page.
  A player who holds the feature reads the names of its creatures (no numbers) when choosing which to bring.
- **A table feature's action can be used from the "Usar" sheet.**
  The feature may offer options, and the table may write the question over them ("Qual forma"); without one the sheet asks "Qual opção".
  A use spends the part of the turn the feature costs and, when it has one, a use of its resource.
  The log line of a use says what it cost: "gastou a reação", "gastou 1 uso de Forma Selvagem (restam 2 de 2)".
  The master and the user's player read the cost, the other players read only that the feature was used.
  A feature whose part of the turn is already spent raises the [master's warning](#the-masters-warning) when the master uses it, for an NPC or for a player's character.
  A use once a turn passes for the master with no question, and the log line says "o mestre usou mesmo assim".
  Flurry of Blows before the Attack action passes for him with no question and no such note.
  No use of the feature left, no creature to aim at, another creature's turn for an action and a question that waits for the master still stop him.
- **Open screens follow.** When the master changes content or a switch, the players' open screens read the lists again, each with the role of its reader.
- **An entry the rules refuse is left out, and the master sees which and why.**
  The rest of the campaign keeps working.
  The master's list opens with "entradas fora da campanha", each with its place and the reason in plain words, and the campaign page says how many.
  "Corrigir" opens the entry with the field marked, and a target that left the effect menu reads "Um alvo que saiu do menu".
  "Remover" archives the entry, and it leaves the list.
  The entry page says "Remover" too, in place of "Arquivar", for an entry that is out.
  A live entry that depends on an archived parent leaves with it, because the master sees nothing for it.
  On a phone the master reads and removes, and the fix is on the notebook.
  A player never receives which entries are out, how many or why.
- **A sheet that uses table content does not move to another campaign.** That check waits for copy character and reuse NPCs ([MR-021](stories.md#mr-021-copy-a-character), [MR-022](stories.md#mr-022-reuse-npcs)). Copying content to another campaign is [MR-026](stories.md#mr-026-propose-a-new-race-or-class), after the MVP.
- **The target of a spell.** One creature, several (one more per level above, if the master wants), an area (cone, cube, cylinder, line or sphere, in steps of 1.5 m) or only the caster.
  The mechanics are optional: an attack or a saving throw, damage (more dice per level above or per cantrip tier) and healing.
  In combat a table spell goes through the same casting as an SRD spell.
  A spell can instead summon creatures (the mechanic "Invocar"): a spell of the 1st circle or more on only the caster, not a ritual and with no attack, saving throw, damage, healing or area, paid with its slot.
- **An area the spell keeps on the map.** A leveled table spell may keep its area while it lasts, as Moonbeam and Spirit Guardians do (RN-37): the master picks when it catches a creature (at the start of its turn, on its first entry, or both) and whether it follows the caster. The area is the spell's own target (a sphere, a cylinder or a cube), the damage and the saving throw are the spell's (a spell with no saving throw just deals the damage, to be rolled), and the time is its duration. It needs exactly one damage type, no attack and no healing, a timed duration or concentration, a distance (or the range Self if it follows the caster). Each field that is wrong is refused at its own field, one sentence each.
- **A cantrip may be a melee weapon attack.** The master writes what it adds to the attack (damage on the hit, on a second creature or when the target moves), by cantrip tier; the sheet and the turn show one line for each melee weapon that may make it, however the character has the cantrip (a class, a pick, or a race, feat or feature that grants it at will). A cantrip picked through a class's feature (Pact of the Tome) uses that class's ability. A pick whose source names no ability, on a character with no casting class, shows no line, as an attack cantrip does not. A grant with a limit of uses shows none. The damage "when the target moves" is left as a mark on whoever is hit, until the start of the caster's next turn: the first time the creature moves on its own (not pushed, pulled, falling, teleported, dragged or carried, and not by a legendary move, which spends no movement), the mark is spent and the damage waits to be rolled by the caster's player, or by the master alone when that player does not see the creature. The master's card of that damage names the spell and says the creature moved. Without a map, any movement spent but a high jump counts.
  A table's bonus on cantrips' damage goes once on what the cantrip itself adds on the hit, never on the weapon's damage: a fixed number is in the cantrip's words and in that part of the damage, a die shows when the damage is rolled, and a bonus of a type of its own is a part of its own. A cantrip that adds nothing to the hit at that level takes none.
  The line takes the whole action and is readied as a spell, never an opportunity attack.
  It is the weapon's attack, with the shorter of the two reaches; a hit adds the spell's dice of the character's level, of the spell's damage type, doubled on a critical hit as the weapon's.
  With no melee weapon the spell cannot be cast. A readied one is released as the weapon's attack with the spell's part. For a cantrip whose content gives damage on a move, that damage waits to be rolled once the mark is spent.
  When the spell hurts a second creature, the hit asks which one, or nobody: a standing creature (not at 0 hit points, a character included) near the target, with no wall between, allies included, among those the attacker's player sees (the master for an NPC). Its damage is rolled with the hit's, is its own (its own resistances, never doubled on a critical hit) and shows on the attack's line. Nothing says that a hidden creature was left out, and a player who did not see the second creature reads the attack without it.
- **A spell may leave a lasting effect.**
  A table spell may put an effect on its targets while it lasts.
  The effect is a set of conditions and changes: a bonus to armor class, to attack rolls, saving throws or ability checks (flat or a die), temporary hit points, resistance, immunity or vulnerability to a damage type, a change of speed, advantage or disadvantage on a roll.
  It lasts as the spell does: with concentration it ends when the caster stops, and otherwise when the duration runs out.
  It reaches the targets the spell reaches: all of them, only those that fail its saving throw, or only those its attack hits.
  A spell on its caster alone affects the caster.
  A malformed effect is refused at its field.
  The master and the target's player read the effect in full.
  The other players read only what the creature visibly shows, the condition and not the number behind it.
  An effect from a caster the players do not see names no caster.
  A spell on its caster alone may make the effect an aura: it reaches, at each roll, the creatures within its radius on the chosen side ("allies" includes its bearer, as the SRD's allied auras do), gives only what a roll reads, and a player reads its bonus as the source's name or "Outra fonte", never the radius of an aura they do not own.
  The lasting effect of a class or a feature is a state of its owner.
  A spell may also write a next-hit effect on its caster: extra damage on the caster's next weapon hit, next melee hit, every hit while concentrating, or every hit on the creature the spell marked.
  The master picks the die, the dice (more per slot level above, up to a cap the master may leave out) and the damage type (the attack's if none, weapon or spell).
  It may add a saving throw for the target of the hit, with the conditions a fail gives, until the end of its next turn or as long as the spell lasts.
  So a table spell writes a lasting effect on its targets, a next-hit effect on its caster, or both, and never code.
  The damage is offered automatically after the hit, doubled on a critical hit, and a miss keeps the effect.
  For the marked target alone, the master may say it also counts on spell attacks: every spell attack of the caster that rolls to hit and hits that creature carries the damage too, and a spell with a saving throw never does.
  Otherwise a spell attack does not use it.
  It works only in a combat.
  The caster's player and the master read the effect in full; other players read the damage as an amount, and a name only when the effect is visible.
- **Classes.** A table class brings the 20-level table (proficiency bonus, features, cantrips and spells known, slots or pact slots), hit die, saving throws, skills, proficiencies, the ability score improvement levels (4, 8, 12, 16 and 19 by default) and spellcasting (none, full, half or pact). The one-third caster is a subclass that casts. The class editor starts from the server's numbers. Multiclass at creation and level up work with table classes, with the SRD prerequisites as a sheet notice.
- **Races and subraces.** A table subrace adds its ability bonuses and traits to its race's. It may instead replace some of the race's traits, or all of the race's ability bonuses, the ones the player places included. A character of that subrace does not have a replaced trait, and the catalog and the editor's preview show what it replaces. A trait may offer a one-time "one of" choice, asked in "Escolhas" (RN-33). The subrace editor lists the race's traits as a checklist to mark the ones it replaces, and the trait editor has the options of a "one of" choice. A pack carries the same fields.
- **Feats.** A table feat may ask for ability scores, a proficiency, spellcasting, a level, one of several races (a subrace counts as its race), a size, or a feature the character must not have. A player who does not meet it is refused at the level up and in a feat choice, and a race, a feat to lack or a feature that the master hid is never named to a player, in their copy of the feat, in the level-up options or in the feat cards, except what their own sheet has (its race, or a feat or feature it holds). A feat that asks only for hidden races is not offered to them. The feat editor has fields for the races, the size and the missing feature, and a pack carries them too.
- **A lost prerequisite** (a feat or a table option the sheet keeps and the character no longer qualifies for). It stays on the sheet, listed with "Não vale agora", applies none of its effects, and raises the issue "Pré-requisito perdido.", which says each missing condition and what the character has, with the character's name ("Asa Partida pede Guerreiro 7, e Tor está no 5: a opção só vale de novo quando Tor cumprir."). What is lost is judged again over the sheet that remains, so an entry that needs a lost entry is lost too (a feat that asks for the Strength another lost feat gave, an option that asks for an option a lost feat offered), until nothing new is lost, and its sentence says what the sheet shows then. A pact or an option that the sheet still lists and does not apply is "que Tor não aplica agora" in that sentence, and "que Tor não tem mais" when the sheet no longer lists it. An option picked for a lost feat's own choice (a fighting style the feat offered) reads as lost too: it stays listed, applies nothing, and says "pede o talento X, que Tor não aplica agora" instead of "não vale para este personagem". It blocks no save and no level-up that does not make it worse, and a swap that moves the pick leaves it the same issue. A condition on an entry the players may not read is "uma condição que a mesa não mostra" for a player (once, last, with no name, key or number) and named for the master, in every answer that tells it (the sheet, the previews, the "O talento mudou." notice). The sheet stores only which issues it had, by identity, never a sentence, so a master's edit of the entry, a rename or hiding it never shows a notice for an issue the sheet already had.
- **Weapons.** A table weapon is an equipment row: a name, a text, simple or martial, damage dice and type, weight, price, the SRD's properties (at most 10) and, for a ranged or thrown weapon, a normal and a long range. A versatile weapon also gives its two-handed damage. A weapon never combines what the SRD's never do: Loading needs Ammunition, Ammunition is for ranged weapons (a thrown melee weapon uses Thrown), Reach is for melee weapons, and Two-Handed refuses Versatile and Light. The sheet attacks with it as with an SRD weapon: Finesse takes the higher of STR and DEX, a ranged weapon uses DEX, Reach is 10 feet, and proficiency follows its category. A weapon the master archives or switches off stays on the sheets that carry it, marked, and leaves every other player's catalog; the owner is told when it changes. When the master puts "Duas mãos" on a weapon that a sheet has equipped beside a shield, the sheet's owner and the master read a notice ("A arma mudou.", with "Ver o que mudou") that the weapon takes both hands, so the shield does not count in the armor class ("A arma Machado de Lenhador passou a exigir as duas mãos. Com ela em uso, o escudo de Tor não conta na CA (CA 18 → 16)."), with the armor class with this weapon stowed and the armor class as the sheet stands; no notice is raised when this weapon's change moves no number (stowing it alone would not make the shield count, because another two-handed weapon is still equipped or an effect sets the armor class). It is a notice, not a pending rule line, and a change of damage or range alone raises none. The owner ends it by stowing the shield or the weapon, locked sheet or not, and it ends then and not before; once it has ended it does not come back when the owner takes the shield or the weapon up again, as it told of a change the owner has seen. The weapon editor has these fields, and a pack carries them too.
- **Feat options and picks.** A table feat may have a list of up to 60 options the player picks from, or offer a whole SRD option set (the fighting styles, for example) instead. It may also ask the player for an ability or a damage type, give it a name, and use it in the feat's other effects: the proficiency in that ability's saving throw, resistance to that damage type, the save DC from that ability. Until the pick is made, the effects that use it do not apply and the sheet asks for it. A modifier of an ability score takes a limit from 20 to 30, and a score already above it stays as it is.
- **Rest-bound proficiencies and a daily choice.** A table effect that gives a proficiency may last until the next short rest (a long rest gives it back), and a choice of a skill or a tool may be made again each day: the player picks it, and it lasts until the next short rest or the next long rest the effect names. The owner and the master pick on a locked sheet, as for equipping; the rests clear the pick, and the sheet shows the skill with "até o descanso" while it holds. The pick never counts among the skills the player keeps.
  A feat's own options hide only with the feat.
  Only the options of an option set hide one by one.
  A player keeps seeing the options the sheet already holds.
- **Maneuvers.** A maneuver is a die from a resource. After a weapon hit the damage step offers each damage maneuver the character knows, one per attack; it adds the die to the damage (doubled on a critical hit), spends a use, and the master reads its rider on the roll. The die can also start a grapple or reduce a melee hit's damage as a reaction. A player adds the die of an attack-roll maneuver to a weapon attack of their own character, an opportunity attack included.
  The weapon list and the opportunity question say that the die can go in.
  They say how many uses are left.
  With physical dice the player types its face beside the d20.
  The log names each extra die by its source, as in "12 + 6 + Bênção 1d4 (3)"; a source the master hides reads "Outra fonte".
  A maneuver with no die is an action under "Habilidades" that spends one use of the same dice and the action it declares.
- **Wild Shape.** A table subclass or feature changes the druid's Wild Shape (MR-037): the highest challenge rating of the beasts (a fixed one, or one from the level such as the level divided by 3), how many uses of Wild Shape one change of form costs (none, for a free change), and whether the beast's attacks count as magical. The character takes the most permissive of what it has: the highest rating, the lowest cost, and magical attacks if any feature gives them. The list of forms and the choice agree.
- **The critical range.**
  A table modifier "Margem de acerto crítico" sets the lowest natural d20 that is a critical hit, from 15 to 20.
  Only the mode "Definir" is accepted: the editor locks it and the server refuses the others, and a formula is held between 15 and 20.
  The field "Vale para" says which attacks: weapon attacks (the default, as Improved Critical does), spell attack rolls, or both.
  A spell attack roll is a critical hit on a 20 unless a modifier of the spell scope lowers it; Improved Critical and Superior Critical never do.
  The lowest of the table's value and of the class features' range (Improved Critical, Superior Critical) wins for weapon attacks.
  The attack hits on that roll and the damage follows the critical rule of the table (RN-24).
- **The minimum of a roll.**
  The effect "Valor mínimo no dado" makes a die that shows less than the chosen value count as that value, from 2 to 20.
  The master picks the rolls it covers (attack, ability check, saving throw, damage; each once) and, only when it covers damage alone, a damage type.
  The highest minimum the character has wins, and a tie with Reliable Talent keeps Reliable Talent.
  A die rolled again (RN-23 "Rolar de novo") is rolled first, and the minimum counts the die that stays.
  - **The d20.** The roll keeps the face that came up and says it counts as the minimum, and which feature did it.
    The number counts for everything that reads the die: the total, a critical hit or a miss on a natural 20 or 1, and the 1 or 20 of a death save.
    Halfling Lucky looks at the face that came up: a 1 that counts as 12 still offers Lucky, and the new die is floored again.
    It covers the attack rolls, the scene and group checks, the trap search, the puzzle hint, either side of a contest, a Hide, the Counterspell check, the initiative and the saving throws the app rolls, the death save included.
  - **Damage.** A die of damage smaller than the value counts as its own highest face (a d4 under a minimum of 6 counts as 4).
    It counts every die the app rolled for a player's character in a weapon or spell damage, and the fire of Hellish Rebuke, whether the part counts in the total or not.
    With a damage type, only the dice of that type count it.
    Damage the player typed from physical dice is never floored, while a typed d20 is.
    A sum with no dice, a heal, the damage of a zone, of a lasting effect or of a trap, and the damage of a creature or an NPC are not covered.
    The damage line shows the face that came up and what it counts as.
  - **Who reads it.** The roller's player and the master, who already read the face; another player reads neither the face nor the number.
- **Rerolls.**
  The effect "Rolar de novo" lets a die be rolled again, and the new roll must be used, even when it is worse (SRD 5.1).
  The master picks the rolls it covers (attack, ability check, saving throw, damage; each once), the highest face that may be rolled again (1 to 20), and optionally a resource the entry or its class defines and the uses each reroll spends (1 by default).
  With no resource it is free.
  A cost below 1, a cost the resource's maximum at the character's level can never pay, or a resource the character does not have at that level leaves the reroll out of the sheet.
  When several rerolls cover a roll, the first one the character can pay serves.
  - **The d20.** The player is asked "rolar de novo?" after the d20 and before the app says whether the roll succeeds, when the die shows the chosen face or lower and the character can pay.
    With advantage or disadvantage the die that counts is the one asked about.
    Answering yes spends the uses and rolls a new d20 that stands, even when it is another low face; answering no spends nothing.
    It applies to weapon and spell attack rolls, to the scene check, the group check, the saving throw of an effect and the concentration save.
    It never applies to a contest (a grapple, a shove, an escape), Hide, the Counterspell check, a death save, the initiative, a trap search or a puzzle hint.
    The app asks on those rolls, and the roll waits for the answer.
    The player reads "Tirou 2: rolar de novo?" with the name of the feature, "Rolar de novo" and "Ficar com o 2"; the master reads it in the roller's row and may answer for the roller after ten seconds.
    The question is for the roller's player and the master, as Lucky's is (RN-35).
  - **Lucky.** A roll that asks the halfling's Lucky question is not offered the reroll, so the two never meet in one roll.
  - **Damage.** The app rolls the damage dice again by itself and never asks.
    One use covers one damage roll, and every die that shows the chosen face or lower is rolled again once.
    A die that Great Weapon Fighting (Combate com Armas Grandes) already rolled again is kept.
    Damage the player typed from physical dice, and damage held for a reaction window, are not rerolled.
    For damage with parts (a weapon hit and its extras) the part lists the dice rolled again with the feature that gave the reroll; other damage shows only the new dice.
    The use is spent with the damage, and undoing the damage gives it back.
  - **Physical dice.** The app rolls the new d20 and the new damage dice itself even at a physical-dice table, so this die is not typed by the player (RN-18 does not hold for it).
  - **The feature's name.** The roller's player and the master read the name of the entry that changed a roll (a reroll or a minimum) next to the roll.
    Another player never reads it, and nobody reads the name of an entry the master retired or switched off.
- **Spell slots.** A table feature can turn uses of its resource into a free spell slot of a level, until the next long rest; spend a spell slot of a level the player picks to heal more dice for each level; or, after a short rest, take expended slots back up to a level and a combined level, once per use of its resource (the shape of Arcane Recovery). Each spend goes through the character's numbers like any other, shows in the combat log with the slot's level, and the master's undo gives it back; the recovery, like Arcane Recovery, is not undone, the master adjusts the slots by hand.
- **The background "Outro"** follows the SRD 5.1 rule "Customizing a Background".
- **Creatures.**
  A table creature is an SRD creature with other hit points (1 to 9,999), armor class (1 to 40), a damage bonus on each of its attacks (-10 to 30), up to 10 traits and up to 8 attacks of its own.
  A trait is a name and a text, and the app does not read the text. It takes effect only by its name: "Angelic Weapons", "Hellish Weapons", "Devil's Sight" (for a base with darkvision), "Echolocation" and "Blind Senses" (for a base with blindsight), written exactly so, and "Pack Tactics", "Magic Resistance", "Sunlight Sensitivity", "Sunlight Weakness", "Evasion" and "Flyby", ignoring case and the punctuation between the words. Any other trait is text only, an added "Legendary Resistance" too.
  It can add resistances, immunities and vulnerabilities to its base's, up to 12 entries.
  Only a resistance or an immunity to bludgeoning, piercing or slashing can take a qualifier.
  The qualifier is nonmagical, or nonmagical unless silvered, or nonmagical unless adamantine.
  An entry is added to the base's and never replaces or narrows them.
  An entry can also set its ability scores (1 to 30), its speeds (0 to 600 feet), its size, up to 8 actions that are a name and a text, and the dice Mending gives back. Each one left empty keeps the base's.
  The scores count for the checks, saving throws and initiative the base does not list, and for the jumps; they change no to-hit, damage, listed saving throw or listed skill.
  An edit of these applies to the creatures already given; one in a fight keeps the speeds, size, jumps, initiative bonus and hit points it joined with, while its saves, checks, passive Perception, stat block and text actions follow the entry, as the resistances do. The creature editor has no field for them: they come with a content pack, and editing the creature keeps them.
  If the base already resists a type, a qualified entry for that type does not remove the base's resistance.
  An edit of these entries applies to the creatures already given: the entry holds them, and a creature reads them from it.
  Its numbers can be formulas of its owner: hit points, armor class, the damage bonus, the attack bonus, and the to-hit and damage bonus of each own attack.
  A formula reads the owner's level, class level, proficiency bonus, ability scores and modifiers, armor category, shield and walking speed, and the circle of the spell slot a spell was cast with.
  A creature given to a character was not made by a slot, so that circle is 0 in its formulas.
  A result is rounded down and clamped to the range of its field; a result beyond 10,000 or below -10,000 is a failed formula, and the field keeps its static value or the base creature's.
  The numbers are worked out for the character that is given the creature, and kept: a later level of the owner or an edit of the formulas does not change a creature already given.
  "Pôr no combate" and "Criar NPC" have no owner, so they use the entry's static numbers and run no formula.
  The SRD creature it comes from never changes.
  A table creature is never the base of another.
  The creature list and sheet, giving it to a character, combat and "Criar NPC" read it by key.
  The master gives it to a character, it joins combats with its numbers, and an NPC can be made from it.
  The hit points are copied when the creature is given, so editing the entry does not change a creature already given.
  For a creature with no formula, the armor class and the attacks follow the entry.
  A creature entry is the master's: a player reads it, in the creature list and on its sheet, only while one of their characters holds it.
  A holder reads it whether the entry is live, archived or switched off.
  A player who holds none does not find it.
  The creatures already given keep working for their owners.
  The master can give an archived creature.
  Everyone in a combat reads a creature's name and key, as for an SRD summon or an NPC.
  A creature with no formula that a character holds follows the entry in a fight: an edit changes its armor class and attacks at once.
  A monster put in a combat keeps the numbers it joined with: an edit changes the monsters added afterwards, not the ones already in a fight.
  An edit that changes none of the numbers, such as a rename, finds the same NPC.
  Its stat block, hit points and armor class stay with the master and, for the hit points, the owner.
  Summoning spells, Wild Shape and the encounter generator, evaluator and swaps offer SRD creatures only.
  A package battle encounter that names a table creature is refused as unknown content.
  The master makes and edits table creatures in the web app, in the creature editor of "Conteúdo da mesa" on a laptop; a content pack carries them too.
  The same editor has up to 12 lines of resistance, immunity or vulnerability.
  They add to the base's and never take one away.
  Each has its damage types and a "Vale contra".
  It is all damage, or, for bludgeoning, piercing and slashing, only nonmagical attacks.
  A nonmagical attack may also be one that is not silvered, or one that is not adamantine.
  Only the master edits them; whoever holds the creature reads them on its sheet.
- **Limits:** 1,000 entries per campaign, 64 KiB per entry, 60 features per class, 60 traits per race and subrace, 10 traits per creature, 6,000 effects and 500 distinct formulas (100 KiB of text) in all, each formula of at most 1,024 bytes.

On screen: "Conteúdo da mesa" (the list by kind with counts and each entry's state, editors for each kind, "Esta entrada mudou enquanto você editava" with "Recarregar", "N fichas ficaram com aviso" after an edit). On a phone the master only reads and archives. Details: [Design](../design/sheet.md#editors), [Architecture](../architecture/rules-table-content.md), [characters](../architecture/characters-table-content.md) and [web](../architecture/characters-web.md#table-content-screens). Stories: [MR-025](stories.md#mr-025-register-table-content), [MR-045](stories.md#mr-045-look-up-spells).

### Area spells on the grid

On a map with a grid the caster does not list who an area spell touches: they place it, and the server works out who is inside (SRD 5.1, "Areas of Effect", "Spell Range", "Targets", "Cover").

- **Placement.** A sphere or a cylinder is centred on a point within range (a Self one, such as Spirit Guardians, on the caster). A cone, a line and a cube that come out of the caster take one of eight directions, every 45 degrees, start at the edge of the caster's space (the middle of that side, or the corner on a diagonal) and leave that space out; with a wall on that square, the shape starts at the nearest square of that side (of either side on a diagonal) with no wall. A square is inside when its centre is. The SRD does not say how a shape lies on squares: the eight directions and the centre rule are the table's. A spell of one cube at a distance (Faerie Fire, Hypnotic Pattern, a table's own) is placed on a point within range and takes everybody inside, as a sphere does. Fire Storm, with up to ten cubes, keeps the list of targets. So do Teleport, Creation, Conjure Elemental and Antipathy/Sympathy, whose cube is not one cube on the ground. Control Water keeps it too: its save and damage are of the whirlpool alone. Spells with another reach (a wall at a distance, Touch, sight) keep the list too.
- **Walls.** A location is outside the area when no unblocked straight line runs from the point of origin to it. Only total cover blocks (a wall, a closed door; crates, a column or other creatures do not). A spell that "spreads around corners" (Fireball and the other spheres) reaches the part of its shape connected to the origin, but never between two walls that touch at a corner. If a player places the point behind a wall, it lands on the near side. The master's point stays where it was put, and past the range the master is [warned](#the-masters-warning).
- **Who is hit.** Everyone inside: allies, the caster when inside, hidden creatures. The damage is one roll for all. Cover is measured from the point of origin, and adds +2 (half) or +5 (three-quarters) only to a Dexterity saving throw. A creature reached only around a corner gets no automatic cover; the master marks it by hand.
- **An empty area** is still cast and spends the slot and the action. The app asks first: "Ninguém que você vê está na área".
- **Several creatures with a closeness limit.** Some spells take several creatures that must stay near each other.
  The app never refuses a legal cast; where it cannot check the exact shape, it checks only what any legal cast must meet.
  Acid Splash takes two creatures within its range and within 1.5 m of each other.
  Chain Lightning takes a first creature within its range and others within 9 m of the first; the caster's range does not hold the others.
  Mass Cure Wounds takes up to six creatures, each within 27 m of the caster (its 18 m range plus the 9 m radius of the sphere) and within 18 m of every other.
  On a map a player's picks that break these limits are refused.
  Without a map the app does not check.
  The master is not held to the closeness; past the number of creatures the spell takes, the master is [warned](#the-masters-warning).
- **Without a grid** (combat without a map, RN-25) none of this exists: the caster lists who is hit, and the master judges who is inside and the cover.

### Teleport spells on the grid

Misty Step is a bonus action that takes the caster up to 30 ft to a free space the caster can see (SRD 5.1, Misty Step).
On a map with a grid the player must pick the square in the cast itself (the cast button stays off until a square is picked, by pointer or by keyboard), and the server checks it in the cast. A cast from a player's character without a square is refused.

- **Reach.** Up to 6 squares by the table's range rule (squares between centres, rounded down). A farther square is refused to a player with "Longe demais", and the master is [warned](#the-masters-warning).
- **Free and seen.** A player's cast is refused, with nothing spent and "Esse espaço não está disponível", when any square of the space the caster would take is one the caster does not see, past the edge of the map, with a wall the player knows or with a creature they see.
- **A cast that fails.** Anything else on the square makes the cast fail: it is made, the slot and the bonus action are spent, a spell with a verbal component ends hiding, and nobody moves. The answer and the log say "A magia falhou"; only the master reads why. The master casting is not held to sight, is refused with the cause and nothing spent, and may pick for an NPC or for a player.
- **After a reaction window.** A cast that waited for one is judged again when it takes place: whatever keeps the caster off the square then makes it fail. The reach does not hold a cast of the master's.
- **Traps.** A trap on the landing square fires for the caster, as a move into its area does. Undoing goes one step at a time: the firing first, then the cast, which puts the caster back.
- **No walking.** The teleport spends no movement and provokes no opportunity attack. It clears the master's cover mark, shows the new square to the players who see it, and undoing the cast puts the caster back.
- **A rider.** A mounted caster may cast it: the caster lands unmounted and the mount stays where it is, with no movement spent and without using the turn's mount or dismount. The log says the dismount, to the master alone when the rider or the mount is hidden, and undoing the cast puts the rider back on the mount.
- **Without a square** the master may leave it out (and for an NPC caster usually does): the cast only spends the slot and the bonus action, and the master moves the token. A mounted caster stays mounted then: it gets off first, and only then can the master move its token. A combat without a map (RN-25) has no square to pick, and the cast works the same way.

### Hidden creatures an area hits

The SRD gives the effect to "each creature" in the area and says nothing about hiding, so the table decides with the rule "Criaturas escondidas atingidas por uma área" (RN-10, RN-24).
The effect always applies.
Until a reveal, nothing a player receives names or counts the creature: the preview, the cast's answer, the combat, the log and the stream.

| Choice | What happens |
| --- | --- |
| Revelar (default) | The creature appears to the players, with the line "foi revelado". |
| Manter escondidas | It takes the effect and stays hidden. |
| Perguntar a cada vez | Every area spell a player casts opens a question for the master. |

With "Perguntar a cada vez", the question appears whether or not a hidden creature is in the area, so a wait never tells the player that one was there; with none, the master answers with one tap, "Sem escondidas".
The question holds the turn: moving, attacking, acting, casting and ending the turn are refused until the master answers; reactions and the master's other changes are not held.
Questions are answered oldest first and survive a reload.
Undoing the cast takes the question and the reveal back; ending the combat drops them.
The players read only "Esperando o mestre", the same wait as an opportunity attack.
The master's own cast asks them nothing and carries their choice.
A damage on a creature the player does not see is the master's to roll and does not hold the player's turn.

## RN-24: Table rules

The master sets the rules of the table per campaign on the "Regras da mesa" page.
Only the master writes them; every member reads them, a pending member included, to choose the way to make a sheet (RN-15).
A change holds from the next roll, never rewriting what was already rolled.

- **Table style.** At the top: "Tudo no app" (dice in the app, combat with a map, fog on in new maps), "Mesa física" (physical dice, combat without a map by default, fog off) or "Teatro da mente" (each player picks the dice, combat without a map, no fog), and "Personalizado" when the choices match none. A style only fills in these defaults, which stay editable one by one. More ideas: [MR-046](stories.md#mr-046-table-style-feature-by-feature).
- **Hit points on level up:** roll, the average, or the player chooses between the two. The server refuses the method the rule does not allow, and a player's sheet above level 1 must follow it at creation ("roll": every level after the first is a roll; "average": none).
- **Abilities of a new sheet.** The master ticks the ways that hold: the standard array (15, 14, 13, 12, 10, 8), point buy with 27 points, 4d6 dropping the lowest, or typing from 3 to 18 before the race bonus. The 4d6 are rolled and stored by the server, once (a physical-dice player types them, once). A player's sheet is checked against the way they used, for as long as it is a draft; the master's edits are free. Manual ability bonuses and item scores cannot get around the way: for a player, the positive manual bonuses plus what each item score lifts an ability over the character's own score may not exceed what the race lets them place plus 2 for each Ability Score Improvement reached. What an item lifts counts towards that limit but does not pay an improvement: its choice stays open until its points are placed or a feat takes its place. A player's edit of a draft is refused by this limit only when it takes the sheet further over it than the saved sheet already is, counted both in that sum and in the positive manual bonuses alone, and placing an owed improvement in the same edit does not count as going further. The three ways come from SRD 5.2.1 (the 2024 rules, CC BY 4.0), credited on "Créditos" and labelled "SRD 5.2.1 (regras de 2024)".
- **The critical hit:** doubled dice (the SRD's) or the maximum of the dice plus a roll. It holds on every critical hit in combat (weapon, spell attack, creature, NPC, monster, trap), with a map or in theatre. The damage step states it ("role os dados duas vezes" or "o máximo mais uma rolagem") and a physical-dice player types only the dice rolled. A weapon attack is a critical hit on a natural 20; a Champion fighter also on 19 from level 3 and on 18 from level 15; a table's critical range can widen it further, for weapon attacks, spell attack rolls or both (below); a spell attack needs the 20 unless the table's range lowers it. A barbarian's critical melee hit rolls extra weapon dice at levels 9, 13 and 17 (Brutal Critical), always rolled, named in the damage line ("Crítico Brutal"). The damage of features the app does not roll (Sneak Attack, Divine Smite) is added by hand.
- **Taking an extra out of a damage.** The master can take an extra (Sneak Attack, for one) out of the damage of a hit with a reason, even when it shares a damage type with another part and one sum covers both. The app takes the damage back as "Desfazer" does (the target's hit points and a save come back) and the roller types the new sum of that damage type alone; what the other damage types rolled stays. The master may do it only while "Desfazer" could take the damage back: after another action in the session it is refused ("nothing to undo"), and if the target's hit points changed meanwhile it is refused ("the target changed"), and nothing is written. What the other parts spent stays spent: a Divine Smite's slot was spent once, when the smite was declared, and the new sum spends nothing (it does not fail for want of a slot); only the use of the extra that came out is given back (the turn's Sneak Attack, Colossus Slayer). If the master discards the damage that waits for the sum, the slot does not come back either: only a correction by the master gives it back. The master and the roller read the reason; another player reads "O mestre tirou" and the name the roll line gave the part ("Outra fonte" when it was hidden from them), and never the reason (RN-10). Taking the extra out cannot be undone. The exception is a damage already rolled that also hurt a second creature (the second creature of a cantrip): no extra comes out of it, and in place of "Tirar" the master reads "Este dano também atingiu outra criatura. Para tirar um extra, desfaça o dano e role de novo."; "Desfazer" takes back both damages, and the damage is rolled again without the extra. Before the roll, or with nobody picked, the extra comes out as usual. For the master to take an extra out of a damage the app already applied to an NPC or a creature, his screen lists that damage (applied) while the hit is the last action of the session; the player never gets that list.
- **Reliable Talent** (rogue 11): on an ability check that adds the proficiency bonus, a d20 of 9 or lower counts as 10. It does not apply to attacks, saving throws, initiative or checks without proficiency. The roll keeps the face that came up and says it was treated as 10. It applies to scene checks, trap searches, puzzle hints, group checks, either side of a contest and a Hide. A table's minimum for checks (RN-23) competes with it: the higher counts, and a tie keeps Reliable Talent.
- **Death saves:** seen by everyone, or only by the owner and the master. When hidden, every other player reads only "Caído" on the combatant, in the order, in the log, in the stream, in the summary and in the highlights. Everyone keeps the result: "Estável" and "Morto". A healing or a stabilising aimed at a character with three failed death saves (a healing spell, Aid, a potion or a scroll, a Lay on Hands heal, Preserve Life, a table feature that heals, Spare the Dying, a hit die) is refused as dead ("TARGET_DEAD") for every reader, whether or not the death saves are hidden, and spends nothing. Each roll stores whether it was hidden, so changing the rule never reveals or hides what was already written.
- **Area spells and hidden creatures** (RN-23): reveal, keep hidden, or ask each time.
- **Enemy reactions** (RN-31): "Só quando um inimigo pode reagir" or "Sempre". With "Sempre", a window of a bard of the actor's own side does not stand for the master's check: the master's check is still added unless a window of a reactor of the actor's other side opened.
- **Save DC** ("Os jogadores veem a CD dos testes de resistência", off by default): by default only the master reads the DC of a saving throw, and the caster's player the DC of their own spell, which is on their sheet. With the rule on, the player whose creature rolls a save the app asks of them reads its DC too: a zone's, a lasting effect's at the start or end of a turn, a spell cast by an NPC or by another character, a trap's, a rider's (Stunning Strike, Open Hand), the Constitution save to keep a concentration (the DC is also on the damage that threatens it) and the Dexterity save against a Hellish Rebuke an NPC casts on their character (in the log line). Only Turn Undead, rolled by undead creatures alone, has no player's save to show. Nobody who does not roll the save gains it, and what the DC belongs to (a hidden caster, a hidden trap) stays hidden (RN-10, RN-20).
- **Combat with a map or without** (RN-25): "Combate com mapa" is the default of the "Iniciar combate" dialog, unless the table starts without a map.
- **Fog in new maps** turns on with the map's first grid, not at creation.
- **Feats.** "Talentos" is "permitidos" or "não usados" (default "não usados"). Only when allowed does the Ability Score Improvement step of the level up offer "Aumentar habilidades" or "Um talento", with the feats the character qualifies for. The server checks the prerequisite at the new level, applies the feat's own ability increase (no own score above 20, or above the limit of a feature that raises it) and refuses a feat the master retired or switched off.
- **Swapping a pick.** "Trocar uma escolha no aumento de atributo" is "ligada" or "desligada" (default "desligada"). Only when on does the Ability Score Improvement step of the level up also offer to give up one earlier pick of one group (a cantrip of the class, a fighting style, a metamagic option, an invocation, a pact boon; a Warlock's invocations are left to the class's own swap) for another of the same pool, one swap for each such level. The pool is the SRD's options and the table's, minus the picks the character has, and the new pick has the prerequisites of any pick (the invocations' own, a table option's); the server refuses a swap where the rule is off, at a level without an improvement, or for a pick or a pool option the level does not offer. The swaps of an invocation and of a known spell at a level of the class ([RN-01](#rn-01-sheet-lock)) are other rules and do not depend on this one.
- **Swapping an option of a table feature.** A class or subclass feature of the table that has options (a table's maneuvers, for example) may list the class levels at which a player who levels up can give up one option they picked for another option of the same list ("every level" is one choice, from the feature's own level on). The list is the feature's options plus those of the other features of the same class or subclass that share an option, minus the options the character has and the archived or switched-off ones, and the new option has the prerequisites of any pick. This does not depend on the swap rule above or on an improvement at the level: the feature's own levels decide, and only when the class gaining the level is the feature's class (a subclass feature needs that subclass chosen). One swap for each feature at a level, together with the swap above and a cantrip swap. The feature's text on the sheet says at which levels an option can be swapped. Earlier level-ups keep their records, and the record of this level names the swap. The server refuses a swap at a level the feature does not list, or for an option the level does not offer, and it refuses a pick that went missing without a swap sent for it (the Warlock's own field for giving up an invocation takes out nothing but one of that class's invocations). A swap that leaves another pick without its prerequisite (the option given up is one that pick asks for) is refused too. What the option given up had stored goes with it, in the same transaction as the level: the used counts of the resources the option defines are cleared (a resource the new sheet still has from another feature keeps its count) and a state the option started ends, so an option taken again later starts fresh; what other modules keep for the option is theirs, and they hear the swap through the hook of the level-up, which may be called more than once for one level (the transaction can run again) and writes nothing outside that transaction.
- **A feat a feature grants to choose** (a race, background, class or another feat with a feat choice) is a choice like the others (RN-33), asked in "Escolhas": the feats of the table, or only the list the grant names. A feat the character has, a retired one and one switched off are not offered; one the character does not yet qualify for is shown with what it asks and cannot be picked. The rule "Talentos" does not gate it. It is listed as "Talento · <source>" and never appears twice on a sheet.
- **XP mode** (RN-09) can change after the campaign is created, with a confirmation if anyone has already earned XP.
- **House rules** are only a reminder on the page (for example, drinking a potion is a bonus action); the app does not enforce them. Flanking is out of scope.

How it is built: [Architecture](../architecture/play/table-rules.md#table-rules-in-combat). The bestiary and monsters in combat are in [MR-042](stories.md#mr-042-bestiary).

## RN-25: The grid and combat without a grid

The rules count in 1.5 m squares on every map (RN-21).
A map drawn with bigger squares is calibrated: "each square of this drawing is worth 3 m" makes the app count four 1.5 m squares in each one, and a 1.5 m reach stays the neighbour.
The master calibrates in the map editor, in "Grade", with "Calibrar o quadrado" (1 to 20 squares of 1.5 m per drawn square).
A 1 m square does not exist.

- **Limit.** The rules grid has at most 200 × 400 squares. A calibration that would pass it is refused with the limit in the text, and so is replacing the image of a calibrated map when the new proportion would pass it.
- **Keeping what was painted.** When the drawing's columns stay and the new number is a multiple of the old one, everything painted (walls, difficult terrain, cover, light, doors) and everything a player remembers having seen is scaled up, and nothing is lost. A door becomes a passage as wide as the drawing's square: painting or opening it affects the whole block. When the rules' columns and rows do not change (24 squares of 1.5 m to 12 of 3 m), nothing is erased.
- **Anything else erases.** Another number of columns, a smaller number or one that is not a multiple erases the layers and the memory, and the app asks first: "Mudar a grade?".
- **Not during a combat on the map,** unless the calibration gives the same rules grid.
- Players who see the map receive the new grid with fog recalculated, and still receive only what they see or remember (RN-10). Points and tokens do not move. A trap's size stays in 1.5 m squares.

**Combat without a grid** is "teatro da mente".
The master starts combat as "Com mapa" or "Sem mapa (teatro da mente)"; the default comes from the table rule (RN-24), and a map without a grid counts as without a map.
In it there is no position and no map.
The app measures no distance: it keeps [who stands beside whom](#rn-25-beside), an attack says [how far its target is](#rn-25-distance), and the master judges the rest.
A player's ranged or touch spell with no attack roll and no area asks whether a target other than the caster is beyond the spell's reach, for the one target, each of several, each creature that gets a dart of Magic Missile and the second target of Twinned Spell; a target marked beyond reach refuses the cast.
A spell whose other targets are measured from the first, such as Chain Lightning, is held to its range only at the first target.
So only the first target's mark refuses the cast, and the marks of the others are ignored.
A spell attack is never asked: it has its own rule.
A spell with an area is never held by the mark: its range is measured to the point where it starts, not to each creature in it.
The mark is read only where no map gives the distance; where it does, the measured distance decides.
The lists of targets hold every combatant the rules allow (a hidden NPC never enters, RN-10).
The player spends movement by number ("Gastar movimento"), never more than the turn has, and reads what remains ("Restam 6 m"); the master spends for anyone.
A prone creature on the ground crawls, so each metre spent costs two.
A jump is spent by its length (long) or height (high): a player is held to the jump's limit and says whether they ran first, and a prone creature does not jump until it stands.
The master is held only to the movement left.
For a long jump the player may say it lands in difficult terrain, and the master's log then reminds the Acrobatics check.
The opportunity attack is an offer from the master, who sees who left whose reach and may withdraw it or go on without waiting.
Cover is what the master marks, and moving does not clear it; total cover puts the target out of reach for a player, and the master is [warned](#the-masters-warning).
The turn's economy, the number of targets and the size limit of a grapple are held without a map too.
A spell that keeps an area keeps who is in it in place of squares ([RN-37](#rn-37-areas-that-spells-keep-on-the-map)).
**Spell targets** keep the SRD's number of creatures in this mode too.
Seeming and Wall of Ice take up to 10 creatures, and the master applies the rest.
Slow takes up to 6 and Water Breathing up to 10.
A spell with no creature to pick (a point, an object, a place) takes no target.
Fire Shield and Dimension Door take the caster only.
Past that number the master is [warned](#the-masters-warning).
The caster may be the target of its own spell attack, on a map or without one.
Fire Bolt or Guiding Bolt may be aimed at the caster, and the roll is made against the caster's own armor class.
A weapon attack at oneself stays refused.
A cast with no target is never aimed at the caster by itself.
Moving on squares, putting on the map, the reach preview, traps, fog, doors, summoned creatures' places and the familiar's eyes do not exist in this mode, and ask for a map.
Everything else (initiative, turns, actions, attacks, spells, damage, reactions, conditions, death saves, highlights, log, undo, XP) is the same.

<a id="rn-25-beside"></a>
**Who stands beside whom.**
The combat keeps which creatures of opposite sides stand within 1.5 m of each other ("junto").
- **What marks a pair,** hit or miss:
  - a melee attack with a reach of 1.5 m, a thrown melee weapon or a touch spell attack included;
  - any attack the roller says is made from "Junto" ([the distance](#rn-25-distance));
  - the master's own list.

  A readied attack and a legendary attack mark too.
  An opportunity attack, an attack the master makes as a reaction by hand and a missile thrown back do not; the attack a warlock gives up to its familiar (Pact of the Chain) does.
- **What unmarks it:**
  - one of the two spends movement (walking, crawling or a long jump; standing up and a high jump keep the pair);
  - one of the two casts a spell that teleports them (Misty Step), which takes only the caster's pairs;
  - a character drops to 0 hit points (healing does not bring the pair back; undoing what dropped it does);
  - one of the two leaves the combat (a creature at 0 hit points is out of the count while it is down, and if it stands again it is where it was);
  - the master takes it off the list;
  - the master says an attack between them is made from farther.

  A push and a beast form, taken or left, keep the pairs.
- **What it gives,** as 1.5 m does on a map:
  - a prone target gives advantage (from farther, disadvantage);
  - a hit on a paralyzed or unconscious target is a critical hit;
  - a ranged attack with an enemy beside the attacker, who can see them and is not incapacitated, has disadvantage;
  - an ally of the attacker beside the target, not incapacitated, gives the advantage of Pack Tactics to an attacker that has it.
- **Who reads it.**
  The master reads every pair.
  A player reads only who stands beside their own character and the creatures they play, among those they see, on "Combate sem mapa" ("Junto de você: Goblin.").
  The table screen reads nothing of it.
  A creature the player does not see counts in the roll all the same, and the reason reads "Outra fonte", with no name.
- **After an attack** that put two together, whoever rolled reads "Lira e Goblin agora estão juntos.".
  After a movement that parted them, whoever spent it reads "Goblin saiu de perto de Lira.".
- **The master's list.**
  On "Onde cada um está", the master sets for one combatant the cover and the whole list of those of the other side beside it, from the start of the combat (initiative included) until it ends.
  It writes no line in the log, and "Desfazer" does not take it back.
- **Undo.** Undoing an attack, a cast, a movement or a damage gives back the pairs it put on or took off.
  The master's own list stays as the master left it.

<a id="rn-25-distance"></a>
**How far the target is.**
Each attack roll says how far its target is, and the choice is of that attack only.

| Attack | A player chooses | The master chooses |
| --- | --- | --- |
| Melee with a reach of 1.5 m, not thrown | nothing: it is made from beside | nothing |
| Melee with a longer reach, not thrown | "Ao alcance" or "Além do alcance" | "Junto (1,5 m)", "Ao alcance" or "Além do alcance" |
| Thrown melee weapon | "Junto (1,5 m)" (only with a reach of 1.5 m), "Ao alcance", "Longe" or "Além do alcance" | the four |
| Ranged weapon or spell | "Ao alcance", "Longe" or "Além do alcance" | the four |

- "Longe" is offered only for an attack with a long range.
- **When nothing is said,** the attack is made from beside if the two are already beside each other, or if it is a melee attack or a thrown weapon with a reach of 1.5 m; else it is "Ao alcance".
- **A player already beside the target** is not asked: the screen says "Vocês estão juntos" and the attack is made from beside.
  To get away, the player spends movement.
- **"Ao alcance" is farther than 1.5 m:** a prone target gives disadvantage.
- **"Longe"** gives disadvantage, as the long range does on a map.
- **"Além do alcance":** a player is refused, and nothing is rolled or spent.
  The master is [warned](#the-masters-warning) and may go ahead, and the attack rolls as past the long range does on a map.
- **Only the master's choice takes a pair apart:** a player who says "Ao alcance" or "Longe" of a target beside them attacks from beside.
- **Which rolls ask.**
  A weapon, creature or legendary attack, an attack cantrip, each target of a spell that rolls to hit (for all its rays), and a readied attack or spell at the moment it is used.
  A better mode asked with "Pedir ao mestre" is asked for one distance, and the master's approval counts only for a roll from it.
  A roll that waits for a die or a reaction keeps the distance it was made from.
  The attack a warlock gives up to its familiar asks as any other. An opportunity attack, an attack as a reaction by hand and a missile thrown back ask nothing, and the second target of Twinned Spell has no choice: it counts as when nothing is said.

**What each side sees.** A creature that the other cannot see attacks it with advantage and is attacked with disadvantage, for both sides. Without a grid an area is only a list of who is in it, so no cloud or Darkness is read in an attack: the master picks the mode, and the mode the master sets wins over every source. On a map without fog the areas count in the attack and the light does not, and the master's mode picker says so ([RN-37](#rn-37-areas-that-spells-keep-on-the-map)).

See ADR-0017, [Architecture](../architecture/play/theatre.md) and [Design](../design/README.md).

## RN-26: Doors

A closed door blocks movement, sight and light, like a wall, and counts as a wall for cover.
A character who walks into it opens it, unless it is locked.
The master opens, closes and locks any door, in the editor and in the session, and unlocks by painting.
A portcullis blocks passage, not sight or light.
A secret door is a wall for the players until the master reveals it; after that it is a closed door.

- **Walking opens.** Any combatant opens the closed doors its path crosses, the NPCs the master moves included. The log says "Toren abriu a porta" to whoever saw or remembers the door, and to the player of whoever walked. A forced move, such as a teleport, does not walk.
- **Only a door in the way.** For a creature of more than one square, a door is in the way when a step cannot be made without its square. If a block one size smaller passes with the door shut, squeezing, the door stays shut, the creature does not take its square, and its lock stops nobody: a bear that goes along a passage opens none of the doors in the side walls. When every way needs the door, as with one across the passage, it opens, or stops the walk. When any of several doors would do, as with a double door, all of them open. The squares offered before the move follow the same rule, and so do an NPC's walk, the master's free drag and the drag of a grappled creature.
- **Stopping.** A move stops before a locked door, a portcullis or a secret door, and charges only what was walked. Only the locked door says so: "A porta está trancada." A portcullis or a secret door stops the player with "Você parou antes: algo bloqueou o caminho.", and after the master drags a token, "Uma grade levadiça ou uma porta secreta parou o movimento. Abra a porta (toque nela no mapa) e mova de novo."
- **Undo** of a move puts the character back and leaves the door open.
- **What the player knows.** A locked door looks closed ("Porta fechada"; the caption never says "trancada" or "secreta"): the player finds out by trying, and the app does not remember it. A secret door is a wall in everything the player receives, never a door (RN-10). Painting a change no player sees changes nothing for them.
- **The generated dungeon** (MR-010) fills the doors. A trapped door stays the same door and gets a notice for the master in the room list; the map gets no trap point.
- **A door painted over a creature** is allowed. On a fog map the creature stays hidden until the door opens, and the editor warns the master before painting a door on an occupied square or putting a closed, locked or secret door on a square with a token.

On screen: the editor's "Porta" tool (one tap per drawing square: opens a gap in a wall with floor on both sides, switches the type, "Tirar a porta" puts the wall back); the master opens, closes and locks in the session from the door sheet and reveals the secret one after a question.
Tests: `e2e/tests/doors.spec.ts` (`@RN-26 @RN-10`).
How it is built: [Architecture](../architecture/maps/doors.md).

## RN-27: Puzzles

The player never receives the answer to a puzzle.
They receive only the state (the lights, the wheels, the symbols, the ciphered message), the master's clue, the loose hints, who made the last move (the character's name) and, once solved, what happened.
In the rotating symbols they also read the mural to copy and the rule of how the pillars turn together: the challenge is the moves, not guessing the target.
The lock's solution is never sent, and the goal of the lights (all off) is implicit.
Every move goes to the server, which checks whether it solved the puzzle.
Once solved, the puzzle stops, the master is told, and what the master chose in "Ao resolver" happens: just the notice, open a door, reveal a map point, or reveal a clue to whoever solved it.

| Type | What the players do |
| --- | --- |
| "Apagar as luzes" | A grid 3 to 7 on a side; each tap toggles the tapped light and its four neighbours. |
| Combination lock | 2 to 6 wheels of digits, letters or our own runes, with the master's clue. The master picks the start. |
| Rotating symbols | 3 to 6 pillars with 3 to 6 symbols of our own, which can turn together with their neighbours. |
| Riddle | Type the answer. The master writes up to 500 characters and 1 to 10 accepted answers. |
| Sequence | The master plays 3 to 8 bells in 3 to 12 steps (at least two different bells); the players repeat it. |
| Cipher | A message ciphered by a shift of 1 to 25 letters or a keyword; the players type the plain text. The key is a clue of the adventure. |

- **Starts.** The start of "Apagar as luzes" and of the symbols is generated and never already solved. "Recomeçar" goes back to the same start; "Gerar outro começo" is a separate action. The lock has no generated start.
- **Typed answers** are compared without capitals, accents, punctuation or extra spaces ("  A Sombra! " is "a sombra"). A player never receives the accepted answers, nor what another player typed; only the master reads it.
- **The sequence** is shown by "Tocar a sequência" (master only), step by step, and never sent again after it ends; to see it again the master plays it again. Players play only after it was played. A wrong bell zeroes the attempt, and any player can ring with their own character.
- **The cipher key** is a scene clue the master links to the puzzle. A player reads only that the key exists and, once their character found the clue, can read it in the notes.
- **Hints.** The master writes them and releases them one by one ("Mostrar a próxima dica"), or a player earns the next one by passing a skill check against the master's DC (1 to 30, never shown to the player), in the app or with the physical die (RN-18). On a pass only that player gets the hint. On a fail they cannot try the same hint again until the master releases it. The master reads every attempt.
- **Split information.** Up to 8 parts of 300 characters, each for a living, active player character. Each player reads only their part and the name of whoever has the others. The master sees a dead character's part marked "Parte de um personagem morto".
- **Moves are safe to repeat.** Taps and turns are relative, so two at the same time both count. A repeated tap, or one whose answer was lost, does not release a second hint nor wipe the moves made since.
- **"Ao resolver":** the master's text (up to 200 characters) or a generic line: "Uma porta se abriu.", "<point name> apareceu no mapa." ("Algo apareceu no mapa." when the players cannot see that map) or "Você ganhou uma pista." The clue goes only to whoever solved it. Opening a door opens it in any state.
- **Consequences ("Ao errar"), optional and combinable.** A wrong move can trigger a map trap point once (nobody is caught; the master decides the effect and arms it again to repeat), spend one of the player's attempts (1 to 10 per round), and count toward a move limit (1 to 200) and a time limit (10 s to 4 h; in the sequence, from the round's first ring). Reaching a limit stops the puzzle without solving it; the master reads why and the player reads a neutral line. A round begins when the puzzle is shown and at each "Recomeçar". The player reads the trap only by the point's name, after it triggers and only if they see the point. In a combat without a map (RN-25) nothing triggers, and the wrong move counts all the same. In a combat on the trap's map the trigger belongs to the combat and its log.
- The session log keeps only when a puzzle was shown, solved, reset and closed.

More ideas: [MR-047](stories.md#mr-047-more-puzzles). How it is built: [Architecture](../architecture/play/puzzles.md).

## RN-28: AI-generated images

Only the master generates and edits images, with a limit of images per campaign per month (default 20).
The images go into the campaign gallery, hidden from the players like any image (RN-10).
A refusal from the service appears in Portuguese.

- **What goes to the AI service.** The map drawing, the room list of a generated dungeon (in the textured map), the text the master writes, and the reference images the master picks from the gallery. Never personal data: a person's name, e-mail or a player's sheet.
- **Three modes.** Scene art, the isometric view of a map, and the textured map, which matches the grid.
- **Only what the players see.** The scene art and the isometric view show only what the players see now: the squares some character sees, the creatures the players see, and an unrevealed secret door as a wall. The master picks which NPCs and enemies appear, from those the players see now; an NPC with a token the players do not see does not enter, not even by its portrait. On a map without fog, the whole map goes except what is hidden from the players. The other rooms and hidden enemies stay out, so the image adds immersion instead of spoiling the discovery.
- **The textured map** starts from the whole map, because the fog already hides it from each player. It carries no creature, because it can become the map the players read. "Usar como imagem do mapa" swaps it in without erasing the layers or what the players saw. It is refused, with a reason, if the map changed since (the image, the grid, the calibration, or the walls the drawing showed). On a fog map the map's image stays only the map's. A map image over 16 megapixels does not become a textured map.
- **During a combat on the map** no NPC is offered as a character image.
- **Cancelling.** "Cancelar" before the request leaves the server gives the slot back. After, it only stops the wait: the slot stays spent and the image, if it arrives, goes to the gallery. A refusal, an empty answer or a key the service rejected give the slot back; a timeout or a cut connection keep it spent. Repeating a request never spends twice.
- **Editing** a generated image sends the previous image, the original request and the new one, and the service stores nothing.

The numbers (monthly and daily limits, the cost) are in [Operations](../operations/reference.md#generated-images-the-gemini-api).
Limits that protect the server are in RN-30.
See ADR-0019, [MR-039](stories.md#mr-039-ai-generated-images-for-dungeons-and-scenes) and [Architecture](../architecture/maps/image-generation.md).

## RN-29: Monsters in combat

A monster from the bestiary ([MR-042](stories.md#mr-042-bestiary)) enters combat as an NPC.
The master puts it in with "Pôr no combate", with its average hit points or rolled ones, and each one's initiative.
The player reads only the state word (RN-20), never hit points, armor class or initiative, and a hidden monster does not reach them.
The master reads the SRD creature sheet ("Ficha da criatura"), its challenge rating (CR, ND) and the rolled hit points; the log line about them is the master's alone.
A creature with Sunlight Sensitivity (drider, drow, duergar, kobold, specter, wight, wraith) or Sunlight Weakness (shadow) rolls with disadvantage while it stands in the sunlight the master turned on: Sensitivity on attack rolls and on Perception checks that rely on sight, Weakness on attack rolls, ability checks and saving throws. Darkness beats the sun. A creature larger than one square is in the sunlight when any square of its space has the sun and no magical darkness, a square in a wall included. The app treats every Wisdom (Perception) check as relying on sight for Sunlight Sensitivity; when a check relies on hearing or smell, the master grants or removes the disadvantage by hand. The sentence on the roll names the trait; it is the master's (RN-20).
The creature's attacks follow the table's critical rule (RN-24), and Multiattack follows SRD 5.1: the master plays the creature's routine, one attack after another, each with its own target; the server counts the attacks, and the action counts as used when the routine is done or the master ends it.
The master's card goes on to the next attack of the routine: the first one with attacks left, so 2 × Garras offers Garras twice.
An attack the master picks by hand stays until it is rolled.
A monster has one action, one bonus action and one reaction a turn, as a character; its Multiattack, its legendary actions and the traits of its stat block give the rest.
Some traits give an attack to the bonus action: Rampage (gnoll, giant hyena: bite), Pounce (lion, panther, tiger, saber-toothed tiger, weretiger in hybrid and tiger form: bite) and Trampling Charge (elephant, mammoth, triceratops: stomp; gorgon, warhorse: hooves).
While the action or an attack of the Multiattack is free, that attack costs it.
Once none is left, it costs the bonus action, with no warning.
With the bonus action used too, the master is warned and a player is refused.
The app does not check what the trait asks for first (a kill, a prone target): the master judges it.
A druid in the form of such a creature has the same attack.
The turn's actions fit one routine of the Multiattack: a step that is no attack (a mummy's Dreadful Glare, a dragon's Frightful Presence) is part of that one action, before, between or after the attacks, as many times as the routine says.
An attack after the last, a step made once more and a step the app cannot read from the stat block raise the [master's warning](#the-masters-warning).
An NPC made from a stat block also has the attacks its sheet does not hold: those with a flat damage, those with no damage, and those after the third.
One the master took off the sheet stays off, and one the master wrote under the same name takes its place.
The XP by enemies adds each monster's CR: 3 Bandits, CR 1/8, give 3 × 25 = 75 XP, 18 to each of four players and 3 left over.
"Criar NPC" in the bestiary makes a named NPC sheet from a creature.
The encounter builder ([MR-043](stories.md#mr-043-generate-encounters)) puts its saved monsters in through the same path with "Começar este combate", and a player never receives the saved encounter.
In theatre of the mind (RN-25) monsters have no square.
A monster with Legendary Resistance (3/Day, SRD 5.1) can succeed on a saving throw it fails, at the master's choice.
For the saves the master rolls for it (an effect's and the concentration's) he asks for the trait with the roll.
A roll that fails becomes a success that spends one use.
A roll that succeeds spends nothing, a creature without the trait or without uses left is refused with nothing changed, and a monster's uses are the combat's (a new combat starts with all of them).
The master's log line says the roll and the choice; the player's line says the save succeeded (RN-20).
When a player's spell with a saving throw reaches it (on one target or many) and the caster's player sees the creature, the cast waits for the master (RN-31), whether the save passed or failed. A d20 rolled for a cast or a hit rider that waits stands: a target that comes to fail the save by itself meanwhile is counted with the dice as they were rolled.
The wait reveals nothing about the roll: a player reads the same wait and the same result either way.
He sees the failed rolls and turns the failures he chooses, one use each, or lets them stand.
When every such save passed, he has nothing to offer and lets the cast go on.
The same dice settle the cast.
The save of a hit rider (Stunning Strike, an Open Hand technique, a creature's attack rider) works the same way.
The monk's player answers the offer and then reads "Esperando o mestre", whatever the save rolled.
The master sees the failed save, if any, and turns it into a success or lets it stand, one use each.
The rider then lands as the save finally went: the ki is spent and the effect applies only to a target that failed.
While one rider waits, no rider offer of the combat is answered.
A player reads only the wait and then a save that passed or failed, never the roll, the uses or the trait (RN-20).
The trait is not offered on any other save: a trap's, Turn Undead, Hellish Rebuke or a goading maneuver's.
The save a spell's area (for example Moonbeam or Spirit Guardians) asks of such a creature is asked of the master alone, as it is asked of a player's character: the master rolls it and, on a failure, may use the trait.
When the player of the area's caster sees the creature, or the area is of a creature of the master, every player reads the wait and then a save that passed or failed, never the roll, the uses or the trait (RN-20).
When that player does not see it, the question holds nothing and the combat goes on.
A creature without the trait or without a use left is rolled at once.
A monster with a Parry reaction (Bandit Captain, Erinyes, Gladiator, Knight, Marilith, Noble) can add 2 to 5 to its armor class against one melee weapon attack that would hit it (RN-31).
The server decides the Parry on its own, with no window, so that a wait never tells the players which NPCs have the reaction (RN-10).
When the bonus turns a hit into a miss it is a miss, and the players read a miss plus the line "<name> aparou o ataque.", with no number, when the master has hidden neither the creature nor the attacker from them.
When it would not, nothing changes and nothing waits.
The master reads the numbers in the log, and can switch a creature to "Perguntar" to answer for it in a window; the player never reads the mode, the bonus or the armor class (RN-20).
Its other reactions (Split, Shriek, Rock Catching, Unnerving Mask...) are text on the creature sheet that the app does not resolve.
A creature with legendary actions (SRD 5.1) has 3 a round, as the SRD gives every legendary creature.
They are the master's alone, and they come back at the start of the creature's own turn.
The master spends them at the end of another creature's turn, never on the creature's own turn and never while it is incapacitated or defeated.
Each option costs what the stat block says (1 to 3) against the round's total, and a spend beyond what is left is refused.
An attack or a move goes through the ordinary attack or movement flow.
An option the engine cannot resolve is offered as text and still counts.
No spend is allowed while a reaction window or hold waits for an answer.
The players read no spend, only the ordinary attack or movement line (RN-20).
The master casts any spell of the NPC on turn from its card: with its slots, the slot it chooses for an area spell too, and its own save DC and spell attack bonus.
Reactions come by their own window (RN-31), and a spell whose casting time is too long for a fight is not cast in one.
An NPC's summoning spell is only recorded when the app would make creatures for it, the NPC knows the spell (not a table feature's) and it takes an action or a bonus action: of the SRD, Conjure Animals (the other three it makes creatures for, Animate Dead, Find Familiar and Find Steed, take too long for a combat), and a table's own summoning spell. The slot or the use, the action or bonus action and the concentration are spent, no target is asked for, no creature is made and the master adds them to the combat. The other SRD conjure spells, such as Conjure Woodland Beings, still name a target.
A hand-made NPC that casts keeps the spell slots and per-day uses it spent, from one combat to the next, until the table's long rest.
A monster in combat starts each fight with all its slots and uses, because each fight brings a new individual.
Several copies of one hand-made NPC each start with the count the NPC kept, and it keeps the highest count any copy reached, not the sum.
A short rest gives a persistent NPC back its actions that recharge after a short or long rest, and nothing else.
An action of a monster with a limit is enforced by the server: "Recarga 5–6" (SRD 5.1: Recharge 5-6), "3/dia" (3/Day) and one that returns after a rest.
A use spends it, in the same change as the attack or the action, and a spent action is refused with nothing changed.
The refusal says the action has not recharged or has no uses left, to the master and to the player who controls the monster.
At the start of the monster's turn the server rolls a d6 for each spent Recharge action, in the stat block's order, and a face in its range makes it available again.
A defeated monster does not roll, and an action with uses a day or after a rest does not come back in a combat.
The master and the player who controls the monster read what each limited action has left and a log line with the d6.
Every other player reads neither, and the turn looks the same to them with or without the roll (RN-20).
"Desfazer última ação" gives the use back; the roll cannot be undone.
A persistent NPC with a stat block (made from a creature) keeps what it spent of its N/day actions and of Legendary Resistance until the table's long rest.
It keeps an action that recharges after a short or long rest until the next short or long rest.
The long rest gives back all three, and the short rest gives back only the last.
Several copies of it start with the count the NPC kept, and it keeps the highest count any copy reached, not the sum.
A Recharge action and the legendary actions of a round are not kept: a new combat starts with every Recharge action available.
A monster starts every combat with all its actions and uses, and an NPC with no stat block has no limits.
How it is built: [Architecture](../architecture/play/creatures.md) and [encounters](../architecture/play/encounters.md).

### The master's warning

A creature of the master's, the master's own cast and a player's character the master acts for are held to the rules a player is held to.
When the master's call breaks one, nothing is written, spent or rolled, and the master reads one warning, "Isso quebra uma regra", that lists every rule broken with the target and the numbers.
"Fazer mesmo assim" sends the same call again and it goes through; "Cancelar" leaves everything as it was.
The confirmation covers only the rules the warning names: a call that breaks another one is warned again.
A player's call that breaks a rule is refused.
Legal play does not warn, except for a step of a Multiattack or for a bonus action or an extra reaction of a stat block that the app cannot read.

| Rule | What breaks it |
| --- | --- |
| A spell's range | A listed target, the point of an area, a spell rolled as an attack, the square of a teleport or a touch (Revivify included) past the range, in a combat or outside one |
| Reach | An attack past the weapon's reach or a ranged attack's long range; a grapple or a shove past the creature's natural reach; Help past 1.5 m |
| A stat block action's distance | A creature the action picks, farther than the distance the action's text gives, in feet (RN-38) |
| A command's distance | A walk, stand up, attack or action of a creature its owner's bonus action commands, farther from the owner than its entry states |
| Total cover | An attack or a spell aimed at a target in total cover |
| The action, the bonus action, the reaction | A part of the turn that is already used |
| The attacks | An attack after the last one the Attack action or the Multiattack gives |
| A weapon with loading | A second shot of the same weapon in one action (RN-02) |
| A bonus action spell | A second spell in the turn that is not a 1-action cantrip |
| The grapple's size | A grapple or a shove of a creature more than one size larger |
| The number of targets | More targets, or rays, than the spell takes with the slot |
| The size of an attack's grapple | The grapple of a creature's hit on a target bigger than the attack's text takes, at "Aplicar" (RN-40) |
| An attack that already holds | An attack roll on another creature while the attacker holds as many as that attack takes, and the "Aplicar" of its grapple when another hold of that attack came after the roll (RN-40) |

- **Without a map (RN-25)** no wall is measured and no distance either: an attack takes [the distance said](#rn-25-distance), and "Além do alcance" warns the master; the master's total cover mark, the turn's economy, the number of targets and the grapple's size warn all the same.
- **A creature with no square** on a map is the master's to judge for reach, range and distance.
- **Still the master's with no warning:** how close the targets of one spell stand to each other, and the tools by hand (moving a token, conditions, effects, hit points and the undo).
  A potion refuses the master as it refuses a player, and Lay on Hands, sorcery points and Bardic Inspiration used by the master raise no warning.
  Nor does the master's taking a Wild Shape form, or seeing through a familiar's eyes, with that part of the turn spent.
- **Still refused:** an action outside the creature's turn, a defeated or dead target, a question that waits for an answer, no spell slot or no use left, and more targets than any cast takes.
- **A grapple confirmed from past the reach**, or one given by the hit of an attack confirmed from past the reach, holds where it was taken or nearer, and ends when the two go farther apart (RN-34).
- **Asked once.** A master who confirms one attack past a spent action (after a Dash, say) gives the creature that Attack action whole, and the rest of its attacks ask nothing.
  An attack that answers an opportunity offer made by hand, and a readied action that is released, are not asked again for a rule already confirmed.
  A cast that takes time is asked when it starts.
  A call held for a reaction or a die goes through when it runs again, and a rule it did not break when it was made is said in the log like any other, to the same readers.
- **What the log keeps.** The line of a call that went past a rule says "O mestre seguiu mesmo assim" and the rules, and so does a cast's record outside a combat.
  The master reads it, and so does the player who owns the combatant that broke the rule.
  The target's owner, another player and the table screen do not (RN-10).
  That owner does not read a total cover their player does not know about.

## RN-30: Limits on what an account creates

These limits stop one account from filling the server. The numbers are defaults chosen by engineering and configurable ([Operations](../operations/reference.md#abuse-limits)).

| Limit | Value |
| --- | --- |
| Campaigns one account is master of | 10 |
| Invites that still work in a campaign (not revoked, not expired, with uses left) | 50 |
| Characters and NPCs in a campaign, living or dead, pending included. The NPCs made for a creature in a combat do not count toward it; they have their own cap | 1,000 |
| NPCs made for the creatures of a combat in a campaign | 1,000 |
| AI images per campaign per month (RN-28) | 20 |
| AI images for the whole server per Brasília day | 100 |
| AI image requests alive at once on the server | 5 (one being made, four waiting) |

Optionally only a list of verified e-mails can create campaigns; whoever joins by invite plays without being on it. Empty, anyone can create.
Two creations at the same time never exceed a limit: the last place goes to one of them.
Revoking an invite, letting it expire or using its last use frees a place.
Repeating a creation that already went through is answered even in a full campaign.
The screen says the reason in place, where the person tried, with no generic error.
Rate limits per IP and per user stop scripts ([Architecture](../architecture/api.md#abuse-limits)).

## RN-31: Reactions and the reaction window

A creature has one reaction per round, which comes back at the start of its turn.
A creature that is incapacitated, unconscious or at 0 HP does not react (SRD 5.1, "Reactions").
When something happens that a reaction can change, the game waits for the one who may react.
Nobody learns more than the rules let them.
A reaction that asks for sight asks the reactor's own eyes and senses, from the squares of its own space, as the opportunity attack does (RN-21).
For a player's character, its player must also see the creature.
A reaction asks for sight only when its rule does.
Uncanny Dodge, Hellish Rebuke, Counterspell, Cutting Words, Protection, a monster's Parry, a reaction feature and the opportunity attack ask for it.
Shield, Deflect Missiles, Feather Fall, Slow Fall and a table maneuver that reduces the damage of a melee hit do not.
Feather Fall asks only for the distance: a player's character is asked about a companion of the party that falls within 60 ft, in the light or not, blinded or not.
The fall of a creature of the master's that the player does not see (hidden, or on a square of the fog the player does not see) opens no Feather Fall window, and the creature is not named in one (RN-10).
An opportunity offer that waits stays when its reactor is blinded and still senses the mover.
The player of an NPC's reaction reads "Esperando o mestre".
A cast that somebody may answer first waits, and nothing is spent while it does: its caster reads "Esperando o mestre", whoever holds it, and then "A resposta veio", with no word of who may answer, that it is a reaction, or what became of the spell (a readied spell released on the map spent its slot when it was readied, so its caster reads nothing about spending).
The master casting for somebody reads who is waited for.
A player who is reading a character sheet is told there of a reaction, a saving throw, an opportunity attack, the answer to a grapple or a shove, or the choice of a won shove that waits for them, and of nobody else's, with "Responder" to the live session.
The concentration save, or the save an effect asks on damage, that a damage roll asks of a creature of the master's the attacker's player does not see holds nothing: the game goes on, and the master answers it when they choose.
A save that holds the combat still lets the damage of one cast go in on the others (PM-04): while every open window that holds is a save this cast's damage asked (the concentration save, or the save an effect asks on damage), the master applies the cast's rolled damage, of either damage type, to every other creature.
Beside a save an effect asks, the second type on the creature that owes it waits. The concentration save opens only after both types went in on the one who concentrates, so nothing of that creature is left to wait.
Magic Missile's darts are of no cast and wait as any other damage.
So does everything else: rolling, moving, attacking, casting, the turn, the damage of another cast or of no cast, and every damage while a window of another kind is open.
What the held spell gives stays while the save waits, a damage already applied stays when the concentration ends, and each applied damage is undone as any other.
"Aplicar" is off where the server would refuse it and says whom it waits for.
It is also off beside the save an effect asks of a creature in its own turn, which may be the one of the turn's end.
Beside a concentration save the screen reads who dealt the damage and with what, not the cast; beside a save an effect asks on damage it reads neither.
Where that does not tell two damages apart, the button is on and the server decides.
A saving throw of an effect or of concentration that a creature of the master's makes is in the wait only of a player who sees that creature.
The master answers for every NPC, and may answer for a player (the prompt says so).
There is no "Pular": every window is answered with "Usar" or "Deixar passar", or it closes by itself and says why, only to its own reactor (the reactor spent its reaction, can no longer act, or what it would react to is gone).
What a paid reaction bought stays when the reactor can no longer act: the Hellish Rebuke still asks for the saving throw, and Deflect Missiles keeps the reduction; only the throw back is lost.
A player has one question on screen at a time: a reaction window, an opportunity attack offer (with the attack that answers it) or a contest.
A new question waits while the sheet on screen still asks something: a typed number, a choice, a call on its way, the monk's throw back, a roll held for a question or a damage still to roll.
That sheet keeps what was typed in it, and the new question opens when it closes.
The sheet of a question already answered, or gone, closes when another question waits, and that one opens; with none it stays until "Fechar".
While a weapon attack of the player's character waits for a question about its die (Lucky, Bardic Inspiration), that question goes first.
The questions that need a d20 of the character wait for it: a concentration or effect saving throw, a readied weapon or spell, an opportunity offer.
They open one at a time once the die is answered or gone.
A sheet on screen that still asks for one of those rolls closes, and is asked again after the die.
A question with no d20 of the character (Shield, a readied move) opens as any other, and the die's question never opens over it.
The die's question opens by itself once; closed without an answer, it is reached from the page's button.
The held die of any other roll makes no question wait.

| Reaction | What it does (SRD 5.1) |
| --- | --- |
| Shield | A hit on the caster, or Magic Missile: +5 AC until the start of its next turn; the missiles do no damage. |
| Uncanny Dodge (rogue 5) | Halves the damage of an attack the rogue sees, rounded down. It also comes from the Hunter's Superior Hunter's Defense pick. A sheet with both has one window. |
| Deflect Missiles (monk 3) | Reduces a ranged weapon hit by 1d10 + Dexterity + monk level; at 0 the monk catches the missile and, for 1 ki, throws it back. |
| Hellish Rebuke | 2d10 fire (+1d10 per slot level above 1st), Dexterity save for half; the tiefling's Infernal Legacy casts it from level 3, as a 2nd-level spell, once per long rest with a use of its own (RN-35). The aggressor's save is the master's and cannot be passed. Where the table forces physical dice (RN-18), a player's character types the fire, or the master does, as for any spell damage; an NPC's is rolled in the app. |
| Counterspell | A spell of the slot's level or lower fails; a higher one asks a spellcasting ability check against 10 + the spell's level. The check adds the sheet's ability check bonus for that ability, Jack of All Trades included. The slot is spent. The prompt to a player never names the spell or its level. |
| Cutting Words (Lore bard 3) | Spends a Bardic Inspiration and takes the die off an attack roll (weapon or spell), ability check or damage roll of a creature of the other side that the bard sees within 60 feet. In a combat the checks it asks are the roll of a contest (grapple, shove, escape), the answer to a contest and a Hide; the roll waits for the bard before it is made. A check a creature of the master's side makes outside a combat is asked too: the master rolls it ("Teste de um NPC") and each bard that may cut it is asked in turn, one at a time, on the screen only (no reaction is spent, only the Bardic Inspiration use); the master may "Continuar sem esperar". Cutting Words needs the bard to see the creature and the creature to hear the bard: outside a combat, with no token of both on the map, the master says so with the box "Os bardos veem a criatura e ela os ouve". A creature that cannot hear the bard or is immune to being charmed opens no window, nor does one the master hid on the map (its token) or one the bard's player cannot see on the map within 60 feet; a bard whose player the open scene is not open to is asked nothing, on the map or by the box. A creature the master hid only on the stage opens a window when the box is ticked, and the question calls it "uma criatura". What is judged when: range and sight when the check is rolled; outside a combat, the bard's answer reads the feature, the "Perguntar" setting, the hit points and the Bardic Inspiration uses again; in a combat, an open window keeps the settings it opened with, and the answer reads again whether the reaction is spent, whether the bard is at 0 hit points, surprised or under a condition or effect that takes its reaction, the feature and the uses; whether the creature is hidden every time the question is read (a token the master hides after the roll closes the question as "Continuar sem esperar" does, and a creature hidden on the stage reads "uma criatura"), and a bard whose character left the party (reserve, dead, deleted) or whose player is outside the open scene lets the question pass and the next bard is asked. When nobody is asked the master reads why. The sheet setting "Perguntar: todos / só em ataques (padrão) / nunca" chooses what it asks: the checks only in "todos". On a roll of an ally of the bard, which only the switch below opens, the kinds are the attacks in "só em ataques" and in "todos", the damage and the checks only in "todos", and nothing in "nunca". The switch "Também nas jogadas de aliados" (off by default) makes the bard be asked on the roll of a creature of its own side too, other than the bard, with the same range, sight, hearing, charm, reaction and use tests; off, only the other side's rolls are asked. The switch applies in a combat only: the question on the roll of an ally outside a combat is not covered. The bard never cuts its own roll. The owner of the bard and the master change "Perguntar" and the switch with SetCuttingWords, on a locked sheet and in a running combat. A change applies from the next roll that opens a window, and a window already open keeps what it opened with. "Perguntar" stays after the combat. The switch goes off at the end of each combat, whether the master ends it or the game session ends, and when the bard leaves it. In a combat the control is the bard's row in the player's combat view and the bard's row in "Ordem" for the master; the editor's "Básico" step shows both settings too. |
| Protection (Fighting Style) | A creature the reactor sees attacks someone on the reactor's side within 5 ft of it (not the reactor): the attack roll has disadvantage. Only while the reactor wields a shield, has its reaction and sees the attacker. A combat without a map does not offer it. |
| Feather Fall | Up to five falling creatures within 60 ft take no falling damage. It asks for no sight of them. |
| Slow Fall (monk 4) | The falling monk takes 5 times its level off its own falling damage. |
| Opportunity attack | See RN-21. |
| Readied action | The master says the trigger of a readied action happened: the readier may use its reaction to take the held action (an attack, a move up to its speed, a spell, another action) or let it pass. Only the readier's player and the master read the trigger and the action; the others read "Esperando a reação de <nome>" or "Esperando o mestre". |
| Reaction feature | A feature of the table whose action is a reaction and that names a trigger: an enemy starts its turn within a distance of the owner, or moves to within it. Its player may use the feature on that creature or let it pass; nothing is spent by letting it pass. |
| Concentration save | Damage to a concentrating creature asks Constitution against DC 10 or half the damage, and so may the master for hit points he took by hand in a combat; 0 HP ends the concentration with no save (RN-22). |
| Parry (monster) | A melee weapon hit on a creature whose stat block has the reaction: +2 to +5 AC against that attack, decided by the server with no window (a window for the master only in "Perguntar"). |
| Legendary Resistance | A player's spell with a saving throw, or a hit rider that rolls a save, reaches a creature with the trait and a use left, whether its save passed or failed: the cast or the rider's answer waits for the master alone (RN-29), a cast only when the caster's player sees the creature. For a creature in a player's cast that the caster's player does not see, the cast does not wait: a failed save is kept and lands with the master's answer, and its damage is the area's one roll. A spell's area that catches such a creature asks its save of the master alone. |

A monster's Parry is one a round, and the roll is compared with the new armor class.
A hit that no longer meets it is a miss.
The server parries only when it changes the outcome; it does nothing when the creature cannot react, cannot see the attacker or already reacted this round, nor for a ranged or spell attack or a critical hit.
In "Perguntar" a window opens for the master for each melee hit that is not a critical one, also when the bonus changes nothing.
The reactor rolls in the app, types a physical die, or leaves the roll to the master.
The held action waits until the window is answered, and is dropped if it can no longer happen; only the master reads that.
The turn waits for open windows.
A player reads only their own windows, and the numbers of the trigger (an attack total, an armor class, a damage) are the master's.

- **An optional reaction a player does not answer passes after 30 seconds** (Shield, Uncanny Dodge, Hellish Rebuke's cast, Counterspell, Cutting Words, Deflect Missiles, a maneuver that reduces damage, Protection, Feather Fall, Slow Fall, a readied action the master fired, a reaction feature whose trigger happened and an opportunity attack offered to a player). The master's screen counts it ("Passa sozinho em N s"), the player's prompt reads "Se você não responder, passa sozinho em N s.". Never a saving throw, a contest or the master's check.
  The 30 seconds count from when the window's turn came, on the server's clock: a reload, another tab or reading the combat again does not start them over.
  After 10 seconds the question is also the master's (MR-053), and the count goes on.
  A window asked again, after an undo, waits its 30 seconds again.
  The server passes it while at least one person has a page of the session open and connected, the master or a player (a page hidden for 2 minutes disconnects); the table screen alone passes nothing.
  The screens may read 0 s for about 2 seconds before it passes.
  With nobody connected the window waits.
  If its time ran out with nobody connected, it waits a whole time again from when someone returns, and the screens read 0 s until that new wait ends.
- **A player who is rolling gets longer.** While the player rolls a physical die, the window waits up to 2 minutes: "Você está rolando: a mesa espera 2 min", and the master reads "Rolando… passa sozinho em N s". The master can pass it sooner.
  The master answering a readied action for the player rolls there too, in the app or typing the faces, whatever the table's dice mode; while that step is open on the master's screen and waits for the dice, the window does not pass by itself, and the other screens may read 0 s.
  After "Voltar" the window waits at least 30 seconds more.
  If the master's page closes with the step open, the step stops holding the window within about half a minute, and it passes as any other.
  The same wait is for a player choosing the targets or the darts of a held spell.
  The same wait is for a player who takes a held move or a held spell to the map ("Mover agora", "Soltar no mapa").
  The same wait is for a player at the second step of a held action, typing or rolling its dice.
  The 2 minutes run once per window, from the first time the player is on the map: going back to the window and onto the map again does not start them over.
  While the player is on the map the master's screen says so ("No mapa"), and the window passes by itself only when the 2 minutes end.
  A player who is only choosing the targets or the darts is not on the map, and the master's screen says that and not "No mapa".
- **Ready** (SRD 5.1, "Ready").
  On its turn a creature spends its action to hold another until a trigger its player writes.
  The held action is an attack, a move, a spell or another standard action.
  A held spell must take 1 action to cast.
  It is cast at Ready, with its slot, and its power is held until the trigger.
  Holding it takes concentration, which ends any other concentration of the creature.
  A cantrip with an attack roll is held this way too.
  Released, the spell takes effect as a reaction and spends no slot again; Counterspell can still stop it.
  The targets and the split of the darts are chosen when the spell is released, not at Ready.
  At a table with physical dice, a readied action released from the window takes the faces typed, as on the player's turn: the d20 (the pair for advantage or disadvantage) of an attack, and the sum of the dice of a spell that rolls a pool (Sleep, Color Spray); a spell with several rays (Scorching Ray) takes one typed d20, or pair, for each ray.
  A die an effect adds to the attack (Bless, Bane) is typed beside the d20 of a weapon or a cantrip; for a spell of 1st level or higher the app rolls it, with physical dice too.
  Typing is a second step of the window, and nothing is sent before its last button; a hit asks its damage in the same sheet, with no clock.
  The creature named at Ready is only a suggestion for the release.
  A spell that asks an ability, a damage type, the creatures of a summon or a revival cannot be released, and Ready refuses it.
  A spell placed on the map (a point, a direction, a wall) or that lays a zone there is released on the map while the window is open ("Soltar no mapa"), not by the window's "Use".
  The spell is lost, with its slot, if the concentration ends first, if the creature lets it pass, or when the readied action is lost.
  Hide and Help cannot be held: they have their own calls, which a reaction does not run.
  Dash and Disengage cannot be held either: they last only for the creature's own turn.
  A move cannot be held in a combat without a map.
  A readied move is up to the combatant's speed, not the movement its turn had left (SRD 5.1, Ready: "move up to your speed").
  A readied move that goes nowhere, stopped before its first square (a creature the player cannot see is in the way), is not used: the reaction stays free, the action keeps waiting and its window stays open, and the Mover page stays open on the player's screen (and the master's) with "Algo bloqueia o caminho: nada foi gasto. Escolha outro quadrado.", so the player can choose another square or let it pass.
  One that is stopped after at least one square is still the use.
  The master's own walk of the token is not the release: it is free as ever and leaves the window as it was, unless the master chooses to release the move for the player.
  A Ready cannot fire during the readier's own turn.
  In a shared turn, that turn lasts until the readier ends its own part.
  The SRD is silent here: its tied creatures act one after the other, and it has no shared turns.
  The reaction is spent only when the held action is taken; until then the creature's other reactions stay offered.
  A held attack still waits for the reactions that come before any attack roll (Cutting Words, Protection, the master's check).
  Meanwhile its window takes no other answer and does not pass by itself.
  A held move provokes opportunity attacks as any move does, even after a Disengage on the creature's own turn.
  Those attacks hold the end of the turn in progress until they are answered.
  A creature whose reaction is spent, or that cannot react, is not asked, and the readied action waits until it is lost.
  It is lost at the start of the creature's next turn, or when the creature is defeated or leaves the fight.
  The spent action does not come back.
  The players who are not the readier's read only that it readied an action, never which spell, its level or that it is a spell.
  Their line of the Ready names no concentration that ended.
  They still see what any ended concentration does: the creature's concentration indicator goes blank and the effects of its earlier concentration spell end.
  The concentration save of a held spell is the readier's player's and the master's: the other players read no question and no line of it, and a wait for it reads only that the table waits for the master, where a saving throw is in their wait.
  A hidden creature's readied action is the master's alone.
- **A reaction feature with a trigger** (the feature window).
  The table writes the trigger on the feature: the moments (an enemy starts its turn within a distance, an enemy moves to within it) and the distance.
  The app opens the window for the owner's player when a creature of the other side starts its turn within the distance, or moves from outside it to inside it, and the owner can react.
  A creature that was already within the distance and moves within it does not trigger it again.
  The move counts from the square it left to the square it reached: a creature that crosses the distance and stops outside it triggers nothing.
  Without a map (RN-25) the app asks at the start of a turn, about who is [beside](#rn-25-beside), and a move asks nothing.
  No distance exists there: the window opens for a feature that waits for the start of a turn, for every trigger of 1.5 m or more, and no distance is told.
  A window that is open stays when the two stop being beside: its owner still answers it.
  Nobody beside, no window; a move into range is the table's to say.
  The feature's row on the turn panel says so: "Sem mapa, o app só pergunta por quem está junto de você; além disso, a mesa decide."
  The row of a feature that waits for a move alone, which is never asked there, says: "Sem mapa, o app não pergunta por este gatilho: a mesa decide."
  The owner is asked once about each creature in each turn, whatever the answer: a creature that goes out of the distance and in again in the same turn does not ask again, and the start of its turn and its move are one question.
  The creature's next turn asks again.
  The owner is not asked when its reaction is spent, it cannot react, it sees nothing of the creature, the feature has no use left or it cannot be aimed at the creature.
  "Usar" runs the feature as a reaction on that creature: the reaction, one use and the feature's resource are spent, and the line of the use says so.
  "Deixar passar" spends nothing.
  The turn waits for the window, and the move that opened it can be undone until the window is answered.
  A feature with a trigger offers no choice, because the window only asks to use it or not.
  A creature the master hid never opens the window for the player: it is the master's alone, who reads it and answers for the player, and no player reads, hears of or answers it.
- **Table rule "Reações dos inimigos"** (RN-24): "Só quando um inimigo pode reagir" (default) opens a window only when an enemy can react; "Sempre" opens the master's one-tap check on every attack, cast and damage of a player against an enemy, so the pause tells the players nothing; a window of a bard of the actor's own side (switch on) never stands for it: the master's check is still added unless a window of a reactor of the actor's other side opened.

How it is built: [Architecture](../architecture/play/reactions.md).

## RN-32: Casting outside combat

A character casts a spell outside a combat with no turn and no economy.
A spell cast in an action takes effect at once.
One that takes minutes or hours is finished by the master when the game time has passed ("Concluir conjuração").
A cast that is interrupted fails and spends no slot.
In a combat the spells are cast there.

- **Ritual.** A ritual spell can be cast as a ritual without a slot.
  It takes its casting time plus 10 minutes and is not cast at a higher level (SRD 5.1, "Rituals").
  A class with Ritual Casting does it: the bard from the spells known, the cleric and the druid from the prepared ones, the wizard from the spellbook.
  Two warlock features are the exceptions.
  The Pact of the Chain casts Find Familiar as a ritual without knowing it.
  Its familiar attacks only as one attack its warlock gives up (SRD 5.1, "Pact of the Chain").
  The warlock is on turn, able to act, and has the action free or an attack of the Attack action left; a cantrip or another action leaves none.
  The attack spends the familiar's reaction and that attack of the warlock, for the master too.
  That familiar has no opportunity attack, no other reaction attack and no readied attack.
  The Book of Ancient Secrets invocation (Livro de Segredos Antigos) keeps two 1st-level rituals of any class in the warlock's Book of Shadows.
  They are known and not prepared, do not count against the spells known, and are cast only as rituals, never with a slot.
  The invocation also lets the warlock cast as a ritual a spell it knows that has the ritual tag and is on the character's warlock list, the patron's expanded list included.
  The book "em mãos" is a reminder in the text: the app tracks no item.
  The table's switches apply to every spell choice, the book's included: a spell the master switched off is not offered to a player, and a sheet that already has it keeps it.
  Known gap: the sheet does not say which class knows a spell, so on a sheet with another class a spell on the warlock list casts as a ritual whoever knows it.
- **A cast that takes time has two steps.** Starting it spends nothing, and the caster concentrates on the casting from the start. When the master concludes it, the slot is spent and the spell takes effect. If the concentration breaks, the cast fails. A combat that starts does not cancel it: the caster spends the action each turn, and the cast can be concluded only outside the combat. The app keeps no clock.
- **Duration** is game time, never the wall clock. A lasting spell ends when the master ends it, when the caster stops concentrating or casts another concentration spell, or when a rest covers the whole duration (a short rest is 1 hour, a long rest 8). A lasting spell the caster concentrates on also ends when the game time that moves outside a combat runs its time out. After damage outside a combat, the master's hit point correction and a trap's damage he applies return the concentration DC to him (RN-22), and 0 hit points ends the concentration.
- **A spell concentrated on in a combat goes on after it.** It is in the list of running spells with the time it has left (6 seconds for each round its effect or area still had; with none, the spell's time less the rounds since the cast, or, for a spell cast before the combat, less the rounds of the combat, or, for a caster who came into a running combat, less the rounds since it came in), asks its concentration saves and ends like any other. Casting another concentration spell ends it and what it left, summoned creatures included. With no time left it ends with the combat. An area leaves the map with the combat and a later combat does not bring it back: the list shows no area. A readied spell, a creature's concentration and a bestiary monster's leave nothing. A copy of an NPC keeps no concentration: what it held goes with the fight. A spell cast before the fight goes back to the list. A target is named only when the combat kept it from no player. A spell cast in the combat is read, when it ends, by who could read its caster there, and by nobody who joins the table later; the master and the caster's own player always read it. A hidden caster's is the master's alone, and a player who did not see the caster on a map with fog of war does not read it. A player hears that the spells changed only when they read the cast, play its caster, or could read an effect that ends with it. The stage and private-scene rules above still apply.
- **What the app applies:** healing with one roll for the whole cast (app dice or the typed sum, RN-18), plus the Life Domain features; the temporary hit points of False Life, which do not stack; Mage Armor; Aid, which raises the maximum and current hit points of each player character it reaches and takes the bonus back when it ends; and summons, as in a combat. Every other effect is recorded and the master narrates it.
- **Mending on creatures.** A character who casts Mending may aim it at one of their own living creatures whose entry states the dice it gets back, or at none (the cast as above).
  A creature with all its hit points is listed with that reason and cannot be picked.
  When the master concludes the cast, the dice of the entry as it is then are rolled, with no modifier, in the app or typed (RN-18), and the creature gets those hit points back up to its maximum.
  No class feature adds to it and no slot is spent.
  A creature full or gone by then takes nothing, no dice are asked and the cast still ends, read by everyone as a Mending with no creature; an interrupted cast gives nothing.
  Only the caster's own creatures: the master heals anyone else's by hand ("Corrigir PV").
  The master and the caster's player read the creature, the dice and what it recovered; anyone else reads exactly what a Mending with no creature shows.
  A cast outside a combat has no undo.
- **NPCs** have no hit points or slots outside a combat, so a cast on an NPC heals nothing and an NPC caster spends no slot; Heal still ends what blinds or deafens an NPC with a sheet.
- **Reach** is measured on the session's current map: touch is 5 ft, ranged is the spell's distance. Where the map does not give the distance (no map, no grid or a token off the map), the player marks each target of a ranged or touch spell with no attack roll as "ao alcance" (the default) or "além do alcance", and a cast with a target marked beyond is refused. An area spell is not held by the mark (its range is measured to its origin): outside a combat the sheet still offers the mark for an area and the server ignores it. A spell whose other targets are measured from the first, such as Chain Lightning, is held only by the first target's mark. The mark is read only where the distance is unknown. A spell that rolls to hit has no mark: in a combat without a map it says [how far each target is](#rn-25-distance). The master past the reach the map gives is [warned](#the-masters-warning).
- **Cover.** A player cannot target a creature behind total cover with a spell that is not an area, as in a combat (SRD 5.1, "A Clear Path to the Target"); the cast is refused and the cast sheet marks the target as out of reach. Only the walls the player knows of the map count (RN-10). The master's cast behind total cover, measured on the map's walls, is [warned](#the-masters-warning).
- **What each person sees (RN-10, RN-20).** A player names an NPC on the stage by its place on the stage. A cast by an NPC that is not on the stage, and any target that is not shown, never reaches a player. What a cast did to a target (the effect, the healing, hit points, armor class) goes only to the master and the target's player; everyone else reads the spell, who cast it, on whom, and the dice. Mending on a creature is the exception above.
- **Refusals** say why: in combat, a cast already in progress, no slot, a target in armor (Mage Armor), out of reach (how many metres are missing where the map measured it), a player's target behind total cover ("O alvo está atrás de cobertura total.", the words the combat uses), a class that cannot cast rituals.

See [MR-048](stories.md#mr-048-cast-spells-outside-combat) and [Architecture](../architecture/play/casting.md#casting-outside-combat).

## RN-33: Class and race choices

Every pick a class, subclass or race asks is a choice of the rules engine, with its options, how many picks it takes and what each option asks (a level, a spell, a feature).
The screen draws what the server lists; nothing on the screen knows what a Fighting Style is.
The choices cover the SRD 5.1 sections Fighting Style, Draconic Ancestry and Breath Weapon, Dragon Ancestor, Elemental Affinity, Metamagic, Pact Boon, Eldritch Invocations (the Book of Ancient Secrets asks its two rituals), Mystic Arcanum, Favored Enemy, Natural Explorer, Hunter, Circle of the Land, Ability Score Increase (Half-Elf), the High Elf cantrip, the Fiend's Expanded Spell List, Magical Secrets, the College of Lore, Spell Mastery and Signature Spells.

- **Warnings.** The sheet also warns, on the field the player fills and in the master's list of open choices, when an Expertise pick is still open. These are warnings; they do not stop the sheet.
- **Languages and tools.** The languages a race, a trait or a background lets the player pick (the Half-Elf's extra language, the Acolyte's two) and the tools a trait, background or feature lets the player pick (the Dwarf's artisan's tools, a table background's "one type of artisan's tools") are choices in the step "Escolhas", from the catalog's languages and tools: one each, never a repeat, never one the character already has (it stays in the list, dotted, "Você já fala este idioma." or "Você já tem esta proficiência."). Neither can be taken twice in one round: what one choice took (the race's language, the background's) is not offered to the other the moment it is picked, from the page's own state and before the server answers, with "Você já escolheu esta opção."; a checked option is never disabled, so it can always be unticked; a repeat that exists anyway is shown in its group ("Abissal já foi escolhido em Idioma (raça).") and counts neither in the group nor in "Escolhas feitas", which the server also leaves out. The picks show on the sheet's languages and proficiencies. The free fields "Idiomas" and "Proficiências em ferramentas" stay for what the master adds; what is written there also shows on the sheet, and it still answers the picks the character is owed, so a sheet from before the picks stays complete. While one of these picks is open the step is marked and the sheet says "Falta escolher N idiomas: faça a escolha no passo “Escolhas”"; it is a warning: it does not stop the save, the level-up or the session.
- **A favored enemy's language.** The language a ranger picks with each favored enemy (SRD 5.1, "Favored Enemy") is on the sheet; it is one more and neither counts for nor answers the race's and the background's picks. Those picks do not offer it, and a new pick of it there is refused as one of any language the character already speaks, at a save and at a level up; a pick the sheet already held stays, and so do both when they are made in the same save.
- **A bard's instruments, and what a tool pick offers.** A character that began as a bard picks three musical instruments (SRD 5.1, "Bard", "Tools"); a bard taken as a second class picks only the one of multiclassing.
  The pick warns while open and stops nothing, like every tool pick. The level-up never asks for the starting bard's three: a locked sheet completes them with "Completar escolhas pendentes". The one instrument of a class taken later is asked at the level-up.
  A tool choice with no list, and a background's tool group, offer the SRD's tools, vehicles and kits, never a weapon.
  A tool picked again after each rest, with no list, offers tools only: no vehicle and no kit.
- **The high elf's cantrip.** The wizard cantrip a high elf picks is cast at will with Intelligence, whatever the class casts with (SRD 5.1, "Elf", "High Elf").
  It is on the sheet's list without counting in the class's cantrips, and the turn and casting outside a fight offer it through the trait: once, or also as a class cantrip when the sheet has it among the class's too.
- **A background's "this or that".** A table background may offer up to 4 groups, each a pick of some of a few skills, tools or pieces of equipment (SRD 5.1, "Backgrounds": a background gives two skills, tools, languages and equipment; a group leaves some of it to the player). A group takes at least one pick and always fewer than its options, which are at least 2 and at most 12, none twice. A skill group offers SRD skills the background does not already give, and the background still gives 2 skills in all: the ones it names and the picks of its skill groups together. A tool group offers SRD tools, vehicles and kits, among them the SRD's dice set and playing card set, and named gaming sets the master types (1 to 40 characters, none twice in the group); a named set is listed on the sheet as "Conjunto de jogo: Trilha". An equipment group offers pieces of equipment of 1 to 80 characters each, and the picks join the sheet's background equipment. The picks are made in "Escolhas" and warn while open, like the tool picks. A pick belongs to its group by what the group is (its kind, its picks and its options, in any order): if the master reorders the groups, the picks stay; if the master edits a group, its old picks count for nothing, the sheet is still saved, and on a locked sheet the group becomes a pending choice ("Completar escolhas pendentes").
- **A trait with options.** A race or subrace trait the master registers may offer a one-time choice of one option. It is asked in the step "Escolhas" like the others, stored on the sheet and refused when it is not one of the options. A trait a subrace replaces asks nothing.
- **Tools by kind, and the options of another feature.** A table choice of tools may offer every proficiency of the kinds the master ticks (weapon, tool, other) instead of a list; the pool is the catalog's proficiencies of those kinds, read when the sheet is, and it never holds an entry the table switched off, hid or archived. A tool choice that lists its own options may name proficiencies of the weapon and other kinds too. The SRD names no gaming set, so a set is picked by its proficiency like any other. A table choice of features may instead offer the options of another feature that has options (the SRD's or another table entry's): the choices that offer the same options share one pool. A player's pool never holds an option of an entry the master switched off, hid or archived, unless the sheet holds that entry; a player's pick of an option outside the pool is refused as a key that does not exist. The master may pick an option that is only switched off, not an archived one. A pick a sheet already holds is kept. A choice is complete with as many picks as a player may make today, the picks the sheet holds counted, so it never asks for more than the pool lists. A feature that offers another's options, one without options and a choice that also names a list, a set or a filter are refused when the master saves. A feature that offers another feature's options cannot also allow swaps (the swap levels of the swapping bullet above): the master's save is refused, and the master drops the swaps or gives the feature options of its own.
- **A pick under an entry the master closed.** A player's new pick stored under the key of an entry the master switched off, hid or archived, which the sheet neither holds nor gets, is refused as a key that does not exist. A pick the sheet already holds is kept.
- **Where skills, expertise and tools come from.** The sources of the picks are those of the entries the sheet holds or gets after the change, for every reader and on every path: creation, save, both previews, completing choices and level up.
  Each choice of skill, expertise or tool picks from its own list, and the picks of the sheet are matched to the lists they can come from.
  A pick that fits only when another moves to a different list is accepted.
  A list that names a skill the character already has from its background asks its full count when its other skills are enough.
  When they are too few, it takes any other skill for each one it lacks (SRD 5.1).
  What the master closed changes what a player may take, never what an entry the sheet holds or gets gives.
  A class feature of the table that the master archived gives its list to a character of the class, and the list is shown.
  A switched-off one is no source.
  A new pick that no list places is refused for a player, however the picks are ordered on the sheet, and the sentence names only that pick.
  For skills, what the preview and the level up offer is what the save accepts: the same set; at a level that adds a class by multiclassing it is the class's row, without the skills the sheet has, and the picks of earlier levels stay where they are.
  For expertise, being on the offered list is necessary and the proficiency decides.
  A stored expertise pick on a skill without the proficiency adds nothing until the proficiency is back: the skill keeps the level it has, and the sheet keeps its notice.
  A skill the stored sheet had from its background is a new pick when the background changes.
  The master is never refused for a pick no list places: the sheet saves, and the master alone reads the issue about it.
  A stored sheet whose picks do not fit saves, levels up and plays, and its picks count and give what they give.
  The master is refused a tool pick that is no tool when the sheet has its owner or the table closed the owner; a pick under an owner the sheet lacks and the table keeps open is saved.
  A tool pick under an archived owner the sheet neither holds nor gets is answered, for a player and for the master, as an owner that does not exist.
  Under a switched-off owner it is saved for the master.
  The choices preview answers the lists of the draft as it is: after a class change, the picks the new class's lists no longer place are ticked, can be taken off, and are refused only by the save, at their own field.
  The preview of a draft or of a locked sheet refuses a key that is no tool, a pick of an entry the master closed or the player's view keeps out, and a pick under an owner a player may not read; it refuses no pick that no list places.
  The sentence of a refused pick stays on its field until a pick, the class, the race, the subrace or the background changes.
  A level up asks for as many new skills as the sheet after the level may pick, held picks counted, and refuses a player's new skill that no list of the sheet after the level has room for.
  Its skill sources list the sources the level adds for the sheet after the level.
- **Creation.** A player's sheet with an open choice is refused ("Criar personagem" explains what is missing), and the editor has a step "Escolhas". The master's NPCs and the table sheets are not held to it.
- **Options that cannot be taken yet** (an invocation that asks level 5, or a spell the sheet lacks) are listed, dotted, with the reason. Two options that give the same thing (the same resistance twice) are refused.
- **A locked sheet** whose class gained a choice stays playable. The owner and the master read "N escolhas pendentes", and the player completes only the missing picks, changing nothing else on the sheet (RN-01). The master also reads "N escolhas em aberto" on the campaign page; a player never sees another's.
- **A missing Ability Score Improvement** is a choice too, one for each class level that gives one and that no feat took, counted in points (2 each): the positive manual bonuses pay it. An ability with a negative manual bonus takes no increase ("Tem bônus manual negativo. Tire-o antes de aumentar."), at creation, completion and level up; a feat may raise it. A penalty goes in the score, not in the manual bonus: a penalty written later over an increase makes the sheet read the increase as owed.
  A new sheet of a player is not saved with one open, like any other choice; the master's creation shows it and is never refused for it, an NPC is never asked, and a sheet that already has one open keeps saving and levels up. The master's list of open choices counts its points, and only the master and the character's player read it.
  Where a table race lets the player place bonuses, those are chosen first, or in the same completion ("Escolha antes os bônus da raça.").
  A feat taken in its place is read as having written in the manual bonuses at least what it must have: its increase, less the abilities of its list at the ceiling or with a negative bonus, from its own list only. A penalty the feat brought back to 0 cannot be told from the sheet; the manual bonus is the way out.
- **Level up** also asks the choices left behind ("Escolhas que ficaram para trás", never a pick that only warns, such as a tool or a language, nor an Ability Score Improvement of an earlier level, which stays on "Completar escolhas pendentes") and the new ones of the level, and refuses an invocation whose prerequisite is unmet.
- **When a pick opens a choice.** A Pact Boon or an invocation can open a choice of its own: the Pact of the Tome's three cantrips and the Book of Ancient Secrets' two rituals.
  The level that takes it may leave the choice open.
  The next level asks it first, under "Escolhas que ficaram para trás", and refuses the level without it.
  A new sheet is not created with it open.
  Giving up the pick, by an invocation swap or by the table's swap of the Pact Boon, takes its own picks with it.
- **What a pick gives** (breath weapon, resistance, Fiend spells, the +1s) appears on the sheet.
- **A shield and a two-handed weapon.** A shield adds +2 to the armor class only while a hand is free for it. The sheet lists the weapons carried and has no hands, so an equipped two-handed weapon takes the shield's bonus away, in the sheet and in the combat; a carried one does not; the sheet says why by the armor class ("O escudo não conta na CA: há uma arma de duas mãos equipada. Guarde o escudo ou a arma de duas mãos.") and the player gets the bonus back by stowing one of the two. A versatile weapon takes no hand from the shield: its grip follows the gear and the Dueling fighting style. A weapon or a shield marked equipped counts as in hand; a carried one does not. The versatile weapon is held with both hands only while no shield and no other weapon is equipped and the character has no Dueling style, and with one hand otherwise, so a player who wants one hand equips the shield (or another weapon). A character with the Dueling style holds a lone versatile weapon in one hand: the damage is the one-handed one with the style's +2, and the second line gives the two-handed damage without it. The attack rolls the damage of that grip, Great Weapon Fighting rerolls its 1s and 2s only while it is held with both hands, and the combat's attack row and the sheet's attack list say so ("Com duas mãos, sem o escudo: 1d8 + 3" while a shield is equipped; "Com duas mãos, sem o Duelismo: 1d10 + 3" for the lone weapon of a Dueling character; "Com duas mãos; com uma: 1d6 + 3" with both hands free, where the numbers above are the two-handed ones). The Dueling note ("Inclui +2 de … (sem outra arma na mão)") stands only under one-handed damage, and one roll never has both the Dueling bonus and the Great Weapon Fighting reroll. The Protection fighting style (RN-31) needs the shield to count.

How it is built: [Architecture](../architecture/rules-level-up.md) and [characters](../architecture/characters.md).

## RN-34: Contests and special actions

These are the actions of a combat decided by a contest or by a state only some creatures know (SRD 5.1, "Contests", "Grappling", "Shoving a Creature", "Moving a Grappled Creature", "Hide", "Help", "Group Checks", "Surprise", "Unseen Attackers and Targets").
The defender's player or the master answers a contest; everyone else reads "Esperando o mestre" or the waiting name.
A player never reads an NPC's total, skill or modifier, the escape DC, who could see a hider, or another player's total.

- **Grapple and shove** are special melee attacks of the Attack action: each replaces one attack, so Extra Attack gives more than one. The target is at most one size larger and within the creature's natural reach (past either, a player is refused and the master is [warned](#the-masters-warning)): 5 ft for a character, and for a creature or a druid in a beast form the longest reach of its melee attacks, reach weapons apart (a glaive, halberd, lance, pike or whip). A creature with a known stat block reaches as its stat block says, whatever its sheet holds or its attacks were renamed to; a hand-made one reaches as its sheet says. A grapple needs a free hand (a reminder; the app does not track hands, except that a character in a beast form has none: its turn lists no Grapple, only Shove, and a Grapple request is refused for the player and the master alike, unless the beast has an attack of its own that grapples; a shove needs no hand). The attacker rolls Strength (Athletics) against the target's Strength (Athletics) or Dexterity (Acrobatics), the target's choice. The higher total wins; a tie changes nothing. A won grapple makes the target Grappled (speed 0). A won shove lets the winner knock the target prone or push it 5 ft away (no free square, no push). A grapple or shove counts as the Attack action for what follows it: a monk may spend ki on Flurry of Blows right after, but the Martial Arts bonus strike does not follow a grapple alone. Against a hostile creature it counts as an attack: it keeps a rage going and gives a hider's position away.
- **Escape** is the grappled creature's action: Strength (Athletics) or Dexterity (Acrobatics) against the grappler's Strength (Athletics), or against a fixed DC when the grapple comes from a monster's attack (the stat block's for a rider the master applies, or the master sets it; a player never reads it). A grapple ends when the grappler is incapacitated or out of the fight, when the grappled creature leaves its reach, or when the master releases it. A grapple the master confirmed from past the reach, or a hold given by the hit of an attack confirmed from past the reach, holds at the distance it was taken at or nearer, and ends when the two go farther apart; every other grapple, the master's by an escape DC included, has the creature's reach alone. Another creature's grapple takes the hold over, unless that creature can no longer hold the target when the master applies it.
- **Dragging.** A grappler that walks or makes a long jump drags the creature, at half speed, unless the grappled creature is two or more sizes smaller.
  The dragged creature ends on the square behind the grappler, from whatever distance it was held. A walk is refused if that square is taken.
  When either of the two is Large or larger, it ends beside the grappler's new space where its whole space fits, or squeezed when no whole place is free: after a walk on the side the grappler came from, in the nearest such place, and after a jump on any side of the landing; the move is refused if there is neither.
  After a long jump, if that square is water, taken or closed to the creature, it ends on another free square touching the landing that a step from the landing reaches: dry before water, then nearest to where the jump began, then in reading order. With none, the jump is refused.
  The limit of the jump does not change. A high jump moves nobody. The master's long jump drags too, free. Without a map there is no drag to charge.
  It gets no opportunity attack against its grappler.
- **Hide** is a Dexterity (Stealth) check as an action. The master says whether there is a place to hide. The Stealth total is compared with each creature's passive Perception (10 plus the bonus, +5 with advantage, -5 with disadvantage); a tie keeps the hider noticed. The master can say a creature sees the hider clearly. A hidden attacker has advantage against a creature that has not noticed it ("Atacante não visto"), and the attack gives its position away, hit or miss, for every creature. A spell with a verbal component ends hiding too; one with only somatic or material components does not. Armor that gives disadvantage on Stealth gives it on the Hide roll and on Stealth group checks. A player reads only "Escondida", never from whom nor who noticed. Of an NPC the players see, the log tells them it tried to hide, with no total, and in the same words whether the master applied or refused it: they read neither the decision, the reason nor who noticed. Of one they do not see they read nothing. A character's Hide has no line for any player.
- **A creature the master hid** (not by the Hide action) has advantage on its attacks against a player's character or creature too, with the one reason "… não vê …, que você escondeu", which only the master reads; no sense or outline takes it away, a Dodge does not hold against it, and a hidden creature shooting beside such an enemy has no disadvantage for it. Where the fog, a hide or its invisibility already gives the advantage, that stays the only reason. The master rolls as if the creature were seen with one tap, with no reason to type.
- **The master reveals a hider** with "Revelar", ending the hiding for every creature. The log line ("Brisa não está mais escondida") is the master's and the hider's player's. The master can undo it.
- **Prone.** Standing up costs half the speed, without the Dash, of the surface the creature stands on (SRD 5.1, "Being Prone"): "Levantar-se" spends it from the movement of the turn and takes the condition off, on a map or in theatre alike. It is refused when the speed is 0, while an effect gives Prone, or when the movement left on that surface is less than the cost. A prone creature that moves crawls: every foot costs 1 extra foot, with or without a map. Fly speed does not crawl. A player's prone creature does not jump until it stands up. The log line ("Brisa se levantou") is for everyone who sees the combatant, and the master can undo it.
- **Help** is for an ability check (the ally has advantage on the next check for that task) or an attack (the ally's next attack roll against a creature within 5 ft of the helper has advantage; on a map the master who helps past it is [warned](#the-masters-warning)). It lasts until used or until the start of the helper's next turn. It counts for every ability check of the ally for that task: scene checks, group checks, trap search and puzzle hints. A player's creature hides, helps and is helped like a character, but a familiar cannot attack (SRD 5.1, Find Familiar). A Help names its helper and ally combatants, so a Help for Pensantus is never one for his familiar. A player reads no line of a Help whose ally, or the creature it is aimed at, they do not see.
- **An NPC's standard actions.** The master has an NPC or monster take Dash, Disengage, Dodge, Hide or Help. Each spends its action; with the action spent the master is [warned](#the-masters-warning) and may go ahead. Desfazer takes back Dash, Disengage and Dodge, not a Hide or a Help: "Revelar" ends a hiding and the master can clear a Help, and neither gives the action back.
- **Asking for a roll, and the group check.** Outside a combat the master asks living player characters for a skill check, an ability check or a saving throw: everyone ("Todos") or only those they pick. Each asked player rolls their own, with the usual advantage, disadvantage, Bardic Inspiration die and physical dice (RN-18). A **group check** (SRD 5.1, "Working Together"), the default when they ask two characters or more, passes when at least half of those asked pass; a character that did not roll when the master closes it counts as failed. Without it each roll is judged alone, and a group check of one character is refused. One request is open at a time. Only the characters asked read it; no player reads another's roll. A player reads their own roll and, only when the master shows the DC, passed or failed and the group verdict. A Strength or Dexterity save that fails with no die (a scene's too) counts as failed whatever the DC: no die is drawn or typed and nothing is spent on it, and Inspiration cannot be spent. Before the roll the player is told it will fail, and while a group check is open the master reads which unanswered characters will. The reason is the first of these the character has: Paralisado, Atordoado, Inconsciente, Petrificado, then "A 0 pontos de vida"; a character at 0 hit points does not read Inconsciente for that alone, and the player reads the first they may know; when only an effect the master hides gives the reason, "Outra fonte". A d20 already drawn and held for an answer (Bardic Inspiration, Lucky) stands: while the question waits no other roll of the save is made, and the answer settles that die; while it waits, neither the roller nor the master is told that the save fails by itself.
- **Surprise.** The master marks, one by one, who is surprised (the app suggests it from the hiders' Stealth and the creatures' passive Perception). A surprised creature cannot move, act or react until its first turn ends; the app also takes its bonus action away.
- **Frenzy** (Berserker, level 3). When a Berserker rages, the player chooses: "Entrar em frenesi?" with "Fúria com frenesi" and "Só fúria". While a frenzied rage lasts, on each of the barbarian's later turns one melee weapon attack is a bonus action ("Frenesi"): it needs no Attack action before it and keeps the ability modifier in its damage. The chip says "Em frenesi". When the rage ends by any path, the barbarian gains one level of exhaustion (RN-22; the log line "Frenesi: +1 nível de exaustão" is the owner's and the master's). A rage without frenzy never adds exhaustion.

How it is built: [Architecture](../architecture/play/contests.md).

## RN-35: Race traits and the monk's Slow Fall in combat

These SRD 5.1 traits change the numbers of a combat (Half-Orc, Halfling, Monk, Rogue) or give a spell to cast (Tiefling).

- **Relentless Endurance (half-orc).** When damage reduces the character to 0 hit points and the damage left over is less than its hit point maximum, it drops to 1 hit point instead and spends the use; the use comes back with a long rest. The app uses it by itself, on damage from an attack, a spell or a trap. The log reads "Resistência Implacável: fica com 1 PV". Undoing the damage gives the use back.
- **Savage Attacks (half-orc).** A critical hit with a melee weapon attack rolls one of the weapon's damage dice one more time, always rolled whatever the table's critical rule is. An unarmed strike, a ranged weapon (a dart, a bow) and a spell get none; a melee weapon keeps its class when thrown, so a javelin or handaxe thrown at any distance gets the die. It stacks with Brutal Critical. The damage sheet names it "Ataques Selvagens" ("Crítico Brutal e Ataques Selvagens" when both apply).
- **Slow Fall (monk 4).** A monk of level 4 or higher who falls into a pit is asked "Você está caindo: usar Queda Lenta?".
  The fall damage waits for the answer.
  "Usar Queda Lenta" takes 5 times the monk level off the fall damage and spends the reaction.
  A small fall stops at 0 and the rest of the points is lost.
  "Deixar passar" leaves the damage as it is and keeps the reaction.
  Only the monk's player and the master read the question; the others read "Esperando a reação de ...", or "Esperando o mestre".
  The monk's player reads the points taken off in the log; only the master reads the damage before and after.
  A monk with no reaction left, a monk below level 4 and an NPC are not asked.
  The feature's button stays for a fall that already reached the master.
  It is refused, and the reaction kept, when no fall damage waits.
  Undoing the answer or the button puts the points and the reaction back.
- **Infernal Legacy (tiefling).**
  The sheet has the three spells with no typing, cast with Charisma.
  Thaumaturgy is cast at will from level 1.
  Hellish Rebuke comes at level 3 and is cast as a 2nd-level spell; Darkness comes at level 5.
  Each of the two has a use of its own, shown as its own charges row, that comes back with a long rest and not with a short one.
  Darkness is cast through the trait with no slot, in and out of combat, and keeps its zone.
  The Hellish Rebuke reaction offers its own use and never spends Darkness's.
  A typed copy of Thaumaturgy, Hellish Rebuke or Darkness is checked as any other spell typed on the sheet: the trait's own grant exempts it from nothing, and the trait's casts come only from its grants.
  A stored sheet that typed one shows the issues the copy raises, if any, and it still opens and saves.
  A level-up of a stored sheet is refused ("sheet_issue") when, after it, a typed copy raises an issue the sheet did not have before, in the same words at the same place on the sheet.
  On a sheet the owner can no longer edit (RN-01), the owner's level-up adds what the level gives.
  At a level with an Ability Score Improvement, under the table's swap rule ("Trocar uma escolha no aumento de atributo"), it can also trade one cantrip for another, and that trade can take a typed cantrip copy out.
  On a sheet the owner can no longer edit, any other removal of a typed copy is the master's.
- **Fuga Ágil (the table's goblin).** A bonus action to Disengage or Hide. The sheet offers "Desengajar" (ends opportunity attacks for the turn) and "Esconder" (the Hide check, RN-34).
- **Open Hand technique (monk 3).** When the monk hits with an attack that Flurry of Blows grants, the player may impose one effect, once per hit, optional: a Dexterity save or be knocked prone; a Strength save or be pushed up to 15 ft (4,5 m); or no reactions until the end of the monk's next turn (no save). The save is against the ki save DC (8 + proficiency bonus + Wisdom modifier), rolled by the app. A push moves the target's token: see Forced movement below.
- **Forced movement.** A creature that fails the save of Thunderwave (pushed 10 ft away from the caster) or of the Open Hand push (up to 15 ft away from the monk, always the whole distance the map allows) is moved by the app, in a straight line away from the source, in whole squares (5 ft each; a diagonal square counts as in a walk). It stops in the last square where there is room for it (a creature of more than one square may end squeezed) before a wall, a column, a shut or locked door, the edge of the map or another creature, and a creature that cannot move at all stays. The move costs no movement, provokes no opportunity attack, does no damage by itself and clears the master's cover mark; the fog and the cover follow the new square. The map has no heights, so a push never makes a creature fall. The log line says how far it went ("empurrão de 3 m · 2 quadrados"), that something stopped it before the whole distance, or that it stayed where it was because a wall or a creature was in the way. A creature that saves is not moved and the line says nothing of a push. With no map (theatre of the mind) nobody moves and the line says the master places the creature. The master's undo of the Thunderwave cast puts the creatures back; the Open Hand answer cannot be undone, as no monk's or creature's rider can.
- **A push or a pull on a hit.** A feature of the table may say that a hit offers to move the target in a straight line away from or toward the attacker (5 to 60 ft), once a turn or on every hit, with or without a saving throw, on one attack, one spell with an attack roll and no saving throw, or every hit with a weapon or an unarmed strike. An own attack of a table creature that a character has may also offer this move (a push or a pull only, leaving no effect): the player who owns the creature decides, or the master for them, the move is measured from the creature, and the save DC uses its proficiency and abilities; an NPC made from that creature offers none. The Warlock's Repelling Blast is one: each ray of Eldritch Blast that hits may push up to 10 ft. When the hit's damage lands, the combat offers the move to the attacker's player and the master until the end of the turn; "once a turn" is spent when it is applied, not when it is refused. The server moves the creature in a straight line, stopping before a wall or a creature; with no map the master places it. In the app a card offers it after the hit, on the attacker's player's page and on the master's "Turno": the distance to take, the two answers, and afterwards a line saying what happened. The content editor cannot create such an effect. It keeps one that an entry already has: a feature's is shown read-only, a creature's attack's is not shown. A feature may instead leave a lasting effect on the target until the start or the end of the attacker's next turn, or for a number of rounds. The offer says in words what it does; applying it rolls the target's saving throw when there is one. The same feature's effect does not add up (a new one replaces it), effects of different features do. A ward that keeps one of the effect's conditions off the target (Protection from Evil and Good) leaves nothing on it, with or without a save, and the log's line says "não teve efeito" to who reads the condition (RN-39). A target immune to it reads as one that passed the save; with no save, the effect gives it nothing. The master alone reads why, in every one of these cases. The target's own player reads the truth on their character, whose turn options it does not block. The attacker's player, the other players and the table screen read the target as if the effect held it. Rolls and their previews, and the movement a joint turn has left (for its partner or for who drives it), are always true: the app never adds a die or an advantage that does not hold. The master can undo an answer; a push or a pull through an area that hurts with no saving throw is undone together with that damage; a damage already rolled is undone first.
- **Stunning Strike (monk 5).** On a melee weapon hit (an unarmed strike counts, an opportunity attack too), the player may spend 1 ki: the target makes a Constitution save against the ki save DC or is stunned until the end of the monk's next turn.
- The Open Hand and Stunning Strike effects are offers open in the round of the hit. A creature with no reactions is never offered an opportunity attack or a reaction window. What the target rolled and the DC show only in the master's and the monk's player's log (RN-20).
- **Lucky (halfling).** A halfling who rolls a 1 on the d20 of an attack roll, an ability check or a saving throw may roll that die again and must use the new roll (SRD 5.1).
  - **The app asks** "Tirou 1: rolar de novo?" after the d20 and before it says whether the roll succeeds. "Rolar de novo" rolls in the app or takes a real die (RN-18); "Ficar com o 1" keeps it. The new roll stands, even another 1, and is never asked about again. The result and the log say "Sortudo: 1 → 14".
  - **With advantage or disadvantage** the question comes when either d20 shows a 1, only that die is rolled again (the first when both show a 1), and the die that counts is picked again. A halfling who also holds a Bardic Inspiration die answers Lucky first. Reliable Talent counts the new d20.
  - **Privacy.** Only the roller's player and the master see the question; another player reads nothing of it, not even that a roll waits. Nothing is resolved while it waits, and the character makes no other roll that could ask until it is answered.
  In a combat a question ends by itself when, in that combat, its target is defeated, the save is left to the master or the roller can no longer take the action on its turn; it also ends whenever no answer to it could be accepted any more (the roller was marked dead or came up from 0 hit points, a free reaction's roller is now on turn, a readied use is refused for good, and then its window stays open to try again or pass). The Inspiração the roll spent comes back.
  - **Who answers.** The roller's player answers the question, and so does the master, for every roll that waits, in a combat or out of one (it unblocks a player who left the table). The master's controls wait 10 seconds after the question is asked, so that a player who is present gets the first chance: the server refuses the master's answer before then ("PLAYER_FIRST", with the seconds left); the player's own answer never waits, nor does the master's for a roll no player rolls (an NPC's, or a player who left). After the 10 seconds both may try at once: the first answer wins and the other is told the roll was answered already, the die spent once. Another player cannot answer and is told the roll does not exist. The master's own roll for a player's character (a saving throw, a spell attack, a group check rolled for the player) asks like the player's own: the master is asked in his own sheet, the player reads the same question, and the first answer after the 10 seconds wins. The master reads every pending question of the table in one list; a player reads their own.
  - **Where it asks:** the ability check of a Counterspell above the slot's level, the Stealth check of a Hide, either side's roll of a contest (a grapple, a shove, an escape; a Bardic Inspiration die moves the total), an initiative (a player's character, before the combat begins or coming into a running fight; the die adds to the total), a death save (a halfling's 1, and a Bardic Inspiration die the character holds, which moves the total across 10 but never a natural 1 or 20), weapon attacks and attack cantrips (the master rolling for the character gets the question too), a scene check, a group check, a trap search (out of a combat, or the Search action of a combat, which spends the action only once the question is answered), a puzzle hint try, and in a combat a spell attack against one target, an effect's saving throw and a concentration save. A roll the master makes for a player's character asks too (the question goes to the player and to the master, and the master's answer waits for the player's first 10 s).
  - **Where nobody can be asked** (a spell's save, a trap's save, the Dexterity save against Hellish Rebuke, rolled by the app inside someone else's action), the app rolls the 1 again by itself, since a reroll of a 1 never lowers the result. The line says "Sortudo: 1 → 14" to whoever sees that save's dice.
  - **Not covered:** an NPC never gets it, even with a halfling's sheet.
- **Indomitable (fighter 9, 13 and 17).**
  A fighter who fails a saving throw may roll it again and must use the new roll, even when it is worse.
  It spends one use, and the uses come back with a long rest (1, 2 or 3 uses by level).
  - **The app asks** "Falhou na salvaguarda. Usar Indomitável para rolar de novo?" only when the save failed and the character has a use left.
    "Rolar de novo" rolls in the app or takes a real die (RN-18); "Manter" keeps the roll and spends nothing.
    A save rolled with advantage or disadvantage takes both new dice.
    The new roll is never asked about again.
    The result and the log say "Indomitável: 4 → 15", for the roller's player and the master (RN-10).
  - **Order.** Lucky first, then the Bardic Inspiration die, then Indomitable, on the total that results.
  - **The die.** A Bardic Inspiration die added to the roll goes with that roll.
    When the player rerolls, the die stays spent and is not added to the new roll.
    When the player keeps the roll, the die stays in the total.
  - **Where it asks:** the saving throw of a lasting effect, the concentration save and the death save (a natural 1 or a total below 10 fails; a natural 20 never does).
    The player rolls it, or the master rolls it for the player's character.
  - **Hidden DC.** When the table hides the saving throw DC, the question comes on every save the fighter has a use for and says nothing of the result.
    It also comes on every save when dice of an effect (Bless, Bane, a maneuver) are added after the roll.
  - **Who answers** is the same as Lucky: the roller's player, and the master after 10 seconds.
  - **Undo.** Undoing a death save gives the use back.
    Undoing the answer to a concentration save gives the use back too.
    An effect save has no undo of its own, so its use stays spent.
    The answer to an area's save goes back with the action that asked it, and the use comes back.
  - **Not covered:** a saving throw rolled inside someone else's action (a spell's, a trap's, a hit rider's, a Hellish Rebuke's) is never held, so it does not ask.
    An NPC and the master's own creatures never ask.
- **Stroke of Luck (rogue 20).**
  A rogue whose attack misses may hit instead, or whose ability check fails may count the d20 as a 20 (SRD 5.1).
  It spends one use, and the use comes back with a short or a long rest.
  - **The app asks** only when the roll missed or failed and the character has a use left.
    The attack roll asks "Errou o ataque. Usar Golpe de Sorte para acertar?", and a check asks "Falhou no teste. Usar Golpe de Sorte para contar o d20 como 20?".
    "Usar" spends the use; "Manter" keeps the roll and spends nothing.
    No dice are rolled for the answer, so there is no real-dice choice (RN-18).
    The question is never asked twice about the same roll.
  - **The attack roll.** A missed attack, a natural 1 included, becomes a hit.
    It is an ordinary hit, not a critical hit: the d20 is not changed, and the damage is rolled as for any hit.
    The player never learns the target's armor class from the question (RN-20).
    The miss is judged against the armor class the app knows when the roll is made, so a Shield reaction the target takes later does not open the question.
  - **The check.** The d20 counts as 20, and the total is 20 plus the check's modifier.
  - **Order.** Lucky first, then the Bardic Inspiration die, then Stroke of Luck, on the total that results.
  - **Hidden result.** When the table hides what the question would tell, it comes on every roll the rogue could use it on and says nothing of the result.
    That is a scene or group check whose DC is hidden, the roll of a contest or of Hide, and an attack with dice of an effect (Bless, Bane) added after the roll.
    A natural 20 on the d20 and a check with no DC never ask.
  - **Where it asks:** weapon attacks and the spell attack against one target, the scene check, the group check, the checks of a contest and of Hide, and the Counterspell check.
    The player rolls it, or the master rolls it for the player's character.
  - **Privacy.** The question, the result and the log line "Golpe de Sorte" are for the roller's player and the master (RN-10).
  - **Who answers** is the same as Lucky: the roller's player, and the master after 10 seconds.
  - **Undo.** Undoing an attack, a spell attack or a Counterspell gives the use back.
    The other checks cannot be undone, so their use stays spent until a rest.
  - **Not covered:** the trap search, the puzzle hint, the saving throws and the death save, a cast with several attacks or targets, and the rolls made on someone else's action.
    An NPC and the master's own creatures never ask.

How it is built: [Architecture](../architecture/play/held-rolls.md) and [attacks and damage](../architecture/play/attacks-and-damage.md).
Tests: `combat-rolls.spec.ts` and `scenes.spec.ts` (`@RN-35`).

## RN-36: Who reads a line of the scene's conversation

The conversation of a game session (MR-051) is a text feed. Each line has an author, a speaker and its readers, and the server decides all three.

- **Who speaks as whom.** The master speaks as the narrator, or as any NPC of the campaign (the line shows the NPC's name and its stage portrait when it has one). A player speaks as their own living character, never another's (RN-18), or out of character, which shows the player's display name. A line is 1 to 2,000 characters.
- **Who reads.** A line is for the whole table or for chosen readers. The master always reads every line. The master can choose any set of players. A player can choose everyone or "só o mestre". The author always sees their own line.
- **What a non-reader never gets** (RN-10): the text, the image, the line's existence, the count of lines, a notice that it was sent, and its audio. This holds for the session's read, the live stream, the session summary and the voice route; a non-reader asking for the line's audio or image gets `404`, as for something that does not exist.
- **An image** (master only, from the campaign's gallery) lets the line's readers open that image, as "mostrar imagem" does (MR-028), and nothing more: an image that is a fog map's background is shown as its copy (RN-10).
- **The voice.** Narration and NPC lines can be heard; players' lines are text only. The audio is made the first time a reader asks, kept with the line, and served only to the line's readers.
- **The master's typing** is a content-free hint to the players ("O mestre está escrevendo…"); players' typing is not shown.
- **When an account is erased,** its lines stay and the author reads "Jogador removido".

How it is built: [Architecture](../architecture/play/live-session.md#the-conversation-of-the-scene).
Tests: `conversa.spec.ts` (`@RN-36`) and `internal/leaktest`.

## RN-37: Areas that spells keep on the map

Some spells leave an area on the map that goes on working after the cast: Spirit Guardians, Moonbeam, Cloudkill, Web, Grease, Entangle, Fog Cloud, Darkness, Stinking Cloud, Silence, Spike Growth, Wall of Fire and Flaming Sphere (SRD 5.1).
On a map with a grid the caster places the area as for any area spell ([Area spells on the grid](#area-spells-on-the-grid)) by choosing a point (`origin`), and the server keeps it as a **zone**. On a map, a spell whose area is placed at a point (a sphere, a cylinder, one cube at a distance) is refused without one, and so is Wall of Fire.
Flaming Sphere is accepted without one, and then lays no zone.
The other spells cast without a point lay no zone: each is the spell with its targets and its effects. A zone keeps the squares it covers, the spell, its caster and how long it lasts.
A spell the master wrote for the table can keep its area the same way ([RN-23](#rn-23-table-content)). Without a grid (RN-25) a zone has no square: it keeps who is in the area, the creatures the caster listed (see "Without a grid" below).

- **Without a grid.** The cast of a spell that keeps an area lays its zone with the listed creatures in it; a list with nobody lays an empty one, and no number of targets holds the list. The cast asks what it asks on a map: Grease, Entangle and Wall of Fire ask their save of who is listed, Web puts its effect on them, and the others hit nobody. No wall is placed: who is listed is in it. A readied spell lays its zone when it is released. A creature in the zone begins and ends its turn inside as on a map, with the same saves, once on a turn; Silence works on it; a creature that Spirit Guardians holds and does not spare has half its speed while it is in the zone, halved once however many auras hold it, with no effect on its card. Spike Growth hurts a creature in it for 2d4 for each whole 1.5 m (5 ft) of the distance of one "Gastar movimento", in one pending damage; a jump and a creature in the air take none. Difficult terrain costs nothing more, and the master judges it. A zone does not move by itself (no drift, nothing follows the caster); a creature that leaves the combat is no longer in it. The master sets who is in it at any time, with the list as they read it: a creature put in is caught as one that comes in, once on a turn, and the save of a creature the players do not see waits quietly as on a map, whoever cast the spell; a creature taken out gets nothing and keeps what holds it, except in a Web, which lets it go. A wall also has a second group, near its burning side, which is asked nothing on the way in and takes the damage at the end of its turn. A creature the zone spares cannot be put in, and one listed before and spared since leaves with the change. The caster moves a zone that moves by an action with the list of who is in the new area, among the creatures they see: it replaces the list, only who was not in it is caught, and no distance is measured. The log line of the master's change is the master's alone. The master may undo either, unless a save it asked was already answered. Sight is not ruled: the master judges what a cloud hides. It ends with the concentration and with its time, and the master may end it.

- **What a zone does.** A creature the area catches makes the spell's saving throw: Wisdom for Spirit Guardians, Constitution for Moonbeam and Cloudkill, Dexterity for Web and Grease, Strength for Entangle, Constitution for Stinking Cloud, Dexterity for the cast of Wall of Fire. Fog Cloud, Darkness, Silence and Spike Growth ask no save, and neither do the later hits of Wall of Fire. The first three deal their damage on a failure and half of it on a pass; the damage has the dice of the slot the spell was cast with. The save, the damage and its landing are the ones a cast uses: an NPC takes the damage at once, a player's character waits for the master (RN-02), and the concentration save of the damaged creature follows (RN-31).
- **Once on a turn.** A zone hits a creature at most once for each turn, whether the creature walked in or began the turn inside. Going out and in again, or moving about inside, hits it no more that turn; its next turn starts a new count. The save a Web asks at the start of a turn of a creature it already holds, once it has a result (passed or failed; rolled by the app, the player or the master, typed, with a bonus die or with Legendary Resistance), is that once: going out and coming back on the same turn, or walking across the area, asks no other save and stops no walk. A save closed with no result (skipped by the master, or closed because the creature left before answering) does not count. The cast, the entry and the end of a turn of Grease each ask once on a turn. Wall of Fire hits once when a creature enters and once more at the end of its turn; two walls hit it twice. Spike Growth has no count: it hurts on every move. A "turn" is the turn that is running, whoever's it is: a creature pushed into the area on someone else's turn is hit then, and hit again when its own turn starts there; the turn of an initiative group is one turn, whoever of it acts.
- **When a zone catches.** Spirit Guardians, Moonbeam and Cloudkill catch a creature that comes in and one that begins its turn inside; the cast hits nobody, and a creature standing in the area at the cast is caught when it begins its turn there or comes back in. Web catches the same two, and its effect goes on the creatures inside at the cast. Grease catches the creatures inside at the cast, a creature that comes in and one that ends its turn inside. Entangle catches only the creatures inside at the cast. Stinking Cloud catches a creature that begins its turn inside; the cast hits nobody. Spike Growth catches a creature for each square it walks or is pushed through inside. Wall of Fire catches the creatures inside at the cast, a creature that enters it, and a creature that ends its turn inside the wall or within 10 feet of its damaging side. Fog Cloud, Darkness and Silence catch nobody.
- **When a zone looks.** At every change of square: a walk, a jump, a creature pushed (Thunderwave, the monk's push), shoved, dragged along, or teleported (Misty Step lands in the area as a step would), or put somewhere by the master (a forced move), and at the start of every turn. A creature in the air that comes down on an area that lies on the ground enters it: coming down counts as one square entered, whichever move brings it down (a landing where it stands, a walk or a jump from the air, the master's move). The damage a zone dealt is a pending damage of its own, which the master discards while it waits and undoes like any other roll or application. Undoing a move re-evaluates nothing, and takes back what a zone did because of it: the question, its answer, a damage that waits and a damage the app rolled and applied at once (a non-player creature's). A damage rolled or applied by a step of its own is undone first.
- **The question of the save.** When a zone catches a player's character the player is asked, as for the save an effect asks (RN-22): "Rolar no app", or a typed d20 on physical dice (RN-18), the app adds the bonus; the turn waits for the answer.
  An NPC's save is rolled by the app at once, except that of an NPC with Legendary Resistance and a use left: it is asked of the master, who rolls it and may use the trait (RN-29).
  The turn does not wait for that question when the caster is a player's character whose player does not see the creature.
  A creature in two zones is asked one question at a time, in the order the spells were cast: the next opens when the one before is answered.
  After the save the damage lands as the damage of an effect does (halved on a pass): an NPC takes it, a player's character waits for the master to apply it.
  A zone whose spell asks no saving throw has the damage wait to be rolled, by whoever rolls the caster's damage.
  They may roll it at once, on anyone's turn.
  It holds only the caster's own turn, also at 0 hit points and for a character marked dead from its page, who keeps its place until the master confirms the death (a confirmed death leaves the turn order, with no turn to hold, and its damage can still be rolled), the master can always settle it for an absent player, and a damage on a creature the player does not see, or on one that a concentration took out of the fight (for the master too), holds nothing.
  The log line of the meeting says that the damage is not rolled yet, and takes the amount with the roll.
  A damage discarded before it landed (by the master, by a turn that passed over it, by a creature that left the fight or by its end) makes the line say so: the amount "descartado" (after the steps for the master and the hurt character's player, as rolled for everybody else), or "o dano foi descartado" if it was never rolled.
  The master's undo of the movement takes the damage that waits away with its line.
  A damage already rolled or applied is undone first, then the movement.
- **Speed and terrain.** A creature Spirit Guardians catches moves at half speed for that turn. Web, Grease, Entangle and Spike Growth are difficult terrain: a square of them costs double to walk. A flyer pays for Web, which fills the air, and not for the other three, which cover the ground.
- **How a zone ends, and its line.** The log has a line for each way: the caster lost the concentration, began another concentration spell (the line says the zone ended with the old spell), the time passed, or the master ended it. The master ends a zone with "Encerrar zona"; he alone may, for a concentration that ended outside the app. A hidden caster's lines are the master's. The master's undo of the cast takes the zone away with the concentration. What a zone did afterwards goes back with the action that caused it. The undo of a walk, of a mount or a dismount, of a push, of the answer to a feature or of a teleport takes back what a zone did because of it. The question, the answer, the damage, the effect, the hit points of who the app rolled for, the concentration that ended, the mark of the turn and what the answer spent come back. A damage rolled or applied by an action of its own is undone first, by that action. If the hit points changed later by another road, nothing is undone. What a zone did at the cast (Grease, Entangle) is undone with it, including the fall or the restraint a player's answer gave afterwards. The lines of the saves leave the log with it.
- **What a player reads of a zone.** A player reads the name, the shape, the squares, "Concentração de <caster>" and who stands in it (of those they see) for any zone whose caster they see. The save, the DC, the dice, the damage, the notes and the time are the master's and the caster's own player's: another player reads none of them. The question of the save is the one exception: the player whose creature rolls it reads its DC when the table shows the DC of a save (RN-24).
- **Who is spared.** Spirit Guardians leaves the caster and the caster's allies alone: the spell lets the caster name creatures it does not affect, and the table uses the usual choice. Moonbeam, Cloudkill, Web, Grease, Entangle, Stinking Cloud, Spike Growth and Wall of Fire catch everyone, the caster and the caster's allies included.
- **How it ends.** With the concentration (another concentration spell, 0 hit points, the master ending it) and with its time, counted to the start of the caster's turn: 1 minute is 10 rounds (Moonbeam), 10 minutes 100 (Spirit Guardians, Cloudkill), 1 hour 600 (Web). Grease has no concentration and ends only with its time, 1 minute (10 rounds); Entangle holds 1 minute of concentration. Fog Cloud holds 1 hour (600 rounds), Darkness 10 minutes (100), Stinking Cloud 1 minute (10), Silence 10 minutes (100), Spike Growth 10 minutes (100) and Wall of Fire 1 minute (10), all by concentration. The master's undo of the cast takes the zone away with the concentration. His undo of what ended the concentration brings the area back where it stood, and it does not catch again whom it had caught that turn. A saving throw it was asking when it ended is asked again when "Desfazer" takes back what ended the area and that was the master's own end of an effect or of an area, a removal or the end of a turn; when it was any other end, it is not.
- **How it moves.** Spirit Guardians is centred on the caster and goes where the caster goes; the creatures the new area reaches count as having come in. Moonbeam stays where it was put, and on each later turn its caster may use an action to move it up to 60 feet ("Mover o raio"); the master moves any zone without the action or the distance, or acts for the caster: then it is the caster's turn, the action is spent and the distance counts, and the master confirms to go past either. Cloudkill goes 10 feet (two squares) away from the caster at the start of each of the caster's turns, as far as the walls let it; the creatures it reaches count as having come in. Flaming Sphere is rolled by its caster with a bonus action, up to 30 feet. Web, Spike Growth and Wall of Fire stay. A wall is not moved: the master ends it and the spell is cast again.
- **Flaming Sphere.** A sphere of 5 feet of diameter, one square, on a free square, concentration up to 1 minute. A creature that ends its turn within 5 feet of it makes a Dexterity save for 2d6 fire damage (1d6 more for each slot above the 2nd), half on a pass; nobody is spared, and the cast hits nobody. Its caster uses a bonus action to roll it up to 30 feet in a straight line; a wall stops it. Rolled into a creature, it stops before it and that creature saves at once; creatures on the way are not hit, and a creature the caster does not see is hit without the caster or the table being told. The master moves it from the zone's card with no range, cost or wall. Without a grid the caster names the creature it hits, or none.
- **Web.** The cast puts the web's effect on the creatures inside, with its Dexterity save at the start of their turns. A creature that comes in later makes the Dexterity save at once, and a failure restrains it with the same effect; a creature the web already holds, or already asks a save of, is not asked twice, at the start of its turn too. Web lets go of who leaves it: the effect and the save it was waiting on end together, with a log line for each effect that ended, saying it left the area; the master reads it, and so does the player of a character or creature that left, while the line of a creature outside the party is the master's alone. A walk that would cross the web ends on its first square when the web would ask the creature now, and the save is asked there. Who was asked on this turn walks on. A save closed before its result, because the creature is out of the web, does not count as asked on the turn. A jump, a push, a shove, a drag, a teleport or the master's placement that goes through and out asks nothing. Entangle holds until the spell ends or the creature frees itself.
- **Grease.** A 10-foot square at a point, difficult terrain. Each creature in it when it appears makes a Dexterity save or falls prone; a creature that comes in, and a creature that ends its turn there, makes the same save (once for the entry and once for the end of a turn). It does not ask at the start of a turn. The question at the end of a turn opens together with the saves the creature's effects ask then. Prone lasts until the creature stands up, so it does not end with the zone. The undo of the cast stands the creatures it knocked down up again.
- **Entangle.** A 20-foot square at a point, difficult terrain, concentration up to 1 minute. Only the creatures in the area when it is cast make a Strength save; a failure restrains the creature until the spell ends, and it can use its action for a Strength check against the spell's DC to free itself, as with the web. A creature that comes in later is not asked. The restraint ends with the concentration, and the undo of the cast takes it away.
- **Fog Cloud.** A sphere of 20 feet of radius at a point, heavily obscured, concentration up to 1 hour. Each slot above the 1st adds 20 feet to the radius. It spreads around corners.
- **Darkness.** A sphere of 15 feet of radius at a point, magical darkness, concentration up to 10 minutes. Darkvision does not see in it and no light the table paints or carries lights it; truesight, blindsight and Devil's Sight (120 feet) do. Devil's Sight sees darkness as bright light and leaves dim light dim. The object form of the spell and the light spells that dispel it are the master's to rule. It spreads around corners.
- **Stinking Cloud.** A sphere of 20 feet of radius at a point, heavily obscured, concentration up to 1 minute. A creature that begins its turn inside makes a Constitution save, and on a failure it spends its action on retching: the action of that turn is used up. A creature is inside when all its squares are in the sphere. A creature immune to poison damage or to the poisoned condition is not asked. Nothing else counts: the app does not read a creature's type. It spreads around corners.
- **Silence.** A sphere of 20 feet of radius at a point, concentration up to 10 minutes. It asks nobody and the cast hits nobody. A creature is inside when all its squares are in the sphere. A creature inside is immune to thunder damage, is deafened, and cannot cast a spell with a verbal component: the cast is refused and costs nothing, and a spell with only somatic or material components is cast as usual. The deafened condition lasts while the creature is inside, ends when it steps out or the sphere ends, and does not replace a deafness from another source. A creature in two spheres leaves the condition only when it is out of both. Only the owner of the creature and the master read the deafened condition (it has no outward sign). Revivify and the reaction spells with a verbal component are refused inside the sphere as any other. Silence does not spread around corners. Sound passing through the sphere, and objects, are the master's to rule. Whether Subtle Spell lets a caster cast a verbal spell inside the sphere is the master's to rule: the app refuses the cast.
- **Spike Growth.** A cylinder of 20 feet of radius at a point, difficult terrain, concentration up to 10 minutes. It asks no save and the cast hits nobody. A creature that moves through the area takes 2d4 piercing damage for each step that puts any square of its space inside it: the damage waits to be rolled, by whoever rolls the caster's damage. Walking, being pushed or shoved and being dragged count; a jump, a teleport and the master's placement do not, because they cross no square. Coming down from the air on the area is the exception: it counts as one square entered, whichever move brings the creature down. A grappled creature that its grappler drags through the area is hurt for the squares it travels. A creature that flies moves over the spikes and is not hurt, as the ground's difficult terrain costs it nothing. It spares nobody, and it is not once for each turn: the creature is hurt again on every move. A creature that starts inside, or is put inside on the ground, is hurt only when it moves. The area shows to every player; the Perception check that lets a creature see the camouflaged ground is not ruled, and the master rules who noticed it.
- **Wall of Fire.** A wall of fire laid from a point, concentration up to 1 minute. The app places a straight line or a ring: a straight wall runs from the point in one of the eight directions, 60 feet long at most, and a ring has a diameter of 20 feet at most. The SRD does not require the 60-foot wall to be straight: a bent wall is the master's hand. The length is "up to": the caster may lay a shorter wall or ring, in steps of 5 feet. A diagonal wall takes the map's distance rule, so 60 feet are 12 squares along a row and 9 along a diagonal. The caster chooses the damaging side at the cast: left or right of a straight wall, inside or outside of a ring. The creatures inside the wall at the cast make a Dexterity save for 5d8 fire damage (1d8 more for each slot above the 4th), half on a pass. After the cast, with no save, a creature that ends its turn inside the wall or within 10 feet of the damaging side takes the damage once, and a creature that enters the wall takes it too, as a separate hit: entering and ending the turn inside are two hits. The wall hurts and does not stop: nobody is blocked from crossing it. The cast sheet asks where the wall lies (a line or a ring, its direction, its length and the side that burns) before the cast.
- **The master's calls.** Six spells leave a ruling to the table: the light of a spell of level 2 or lower that the Darkness touches is dispelled; a strong wind disperses a Fog Cloud in 1 round; a creature that does not need to breathe passes the Stinking Cloud save (the app already spares a creature immune to poison, and knows nothing of breathing); a shapechanger saves against Moonbeam with disadvantage and, on a failure, returns to its original form and cannot change shape until it leaves the light, and the cylinder is in dim light; each 5-foot cube of Web exposed to fire burns away in 1 round (2d4 fire damage to a creature that starts its turn there), and a Web with no support collapses at the start of the caster's next turn; Flaming Sphere ignites flammable objects nobody wears or carries, and sheds bright light for 20 feet and dim light for 20 feet more. The app rules none of them; the master applies them, ending the zone or telling the player not to roll. When the cast lays a zone, the master's zone card says the call in one line; a player's card has no such line, and the server sends the call to the master alone. When the cast lays no zone (a cast on a map with no point chosen, a cast outside a fight), the words are a note of the spell, in the cast's result. For a cast in a fight they are also under the master's line of the log; for a cast outside a fight only the result of whoever cast shows them, as for every other spell's note.
- **What a cloud does to sight (fog maps).** On a fog map a line of sight that crosses a square of Fog Cloud, Stinking Cloud or Wall of Fire is blocked, and what stands in the cloud is not seen from outside. A creature looks from the squares of its space, and from a square inside a cloud it sees only that square. That this is what a viewer inside a cloud sees, and that a line crossing a cloud is blocked, is the table's ruling. The SRD heavy obscurement only blinds a creature trying to see something in the area. A viewer with blindsight sees through a cloud within its range. A hidden caster's cloud or wall blocks sight all the same. Darkness squares are dark whatever the light, and only truesight, blindsight or Devil's Sight (within 120 feet) sees into them. Devil's Sight does not see through a cloud. On a map without fog the zones are drawn and hide nothing on the map, but in a combat a cloud or a Darkness still keeps one creature from seeing another (next bullets).
- **What sight does in an attack.** When one creature keeps another from being seen, the attack counts it, for both sides: who cannot see the target attacks with disadvantage ("Alvo que o atacante não vê: desvantagem"), and who is not seen by the target attacks with advantage ("Atacante que o alvo não vê: vantagem"). Both at once cancel. This holds between creatures of opposite sides, and the mode the master sets still wins.
  - On a map with fog, the light, the walls, the clouds and the magical darkness keep a creature from seeing, with the senses of its sheet. Whether a player's character sees an NPC goes by what its player sees there.
  - On a map without fog, only a cloud or a Darkness does. A cloud between or over the two is in the way; a Darkness covers who stands in it and hides nothing beyond it. Painted light, the base light and walls change no attack.
  - Without a grid no zone has squares: the master picks the mode. On a map without fog the master's mode picker says "Este mapa não tem névoa: a luz não conta. Se alguém não vê o outro, escolha o modo."
- **Reactions that need sight.** An opportunity attack that the app offers, Counterspell and a reaction to damage follow the same: a creature that cannot sense the mover or the caster, through a cloud or in a Darkness without Devil's Sight, truesight or blindsight in range, gets none, on a map with fog or without. Tremorsense in range also reaches a creature on the ground. The opportunity attack the master offers by hand is the master's call: no light, cloud or Darkness refuses it.
- **Limits.** What truesight does beyond sight (illusions, true forms, the Ethereal Plane) is the master's. There is no painted layer for dense foliage. An NPC's own Perception check does not read the light (issue #1150).
- **What players read (RN-10).** The map shows a zone to everyone who sees its caster. The zone of a hidden caster is the master's alone, in the combat, the log and the stream hints: the master's copy marks it, a player's has no trace of it. The line that a creature was caught names the creature only to those who see it and the caster; the DC is the master's, and the target's player's when the table shows the DC of a save (RN-24). A creature the players do not see is not named by a zone that hits it.

The zones are in `Encounter.zones` for the map to draw; `MoveSpellZone` moves one (`PreviewSpellZoneMove` says where it would stop), and without a map `SetSpellZoneMembers` sets who is in one.
How it is built: [Architecture](../architecture/play/spell-zones.md).
Tests: `zones_test.go`, `zones_grease_test.go`, `zones_obscure_test.go` and `zones_hidden_test.go` in `internal/play`, and `internal/leaktest`.

## RN-38: A creature's save actions

An NPC that comes from the bestiary (RN-29) has the actions of its SRD 5.1 stat block, and the app reads from their text what it can compute.
An action that asks a saving throw instead of rolling to hit (a dragon's breath, a gaze, a frightful presence) is used by the master from the NPC's card, in "Outras ações", on that NPC's turn; only the master may. A player's refusal for a spent action is the master's [warning](#the-masters-warning): the master may go ahead.
The card shows what the app read of the action: the ability and the DC of the save, the area, the damage with what a success does ("metade se passar" or "nada se passar") and the condition a failure gives (RN-39).

- **How far the app reads an action.** Each action is *structured* (every damage part, save and condition of the text is in the plan), *partial* (the plan has the save or the damage, but the text says something more, a number or a condition the app does not compute) or *text-only* (nothing to roll). For a partial or text-only action the card shows the SRD text, in English, as a reminder, and a note ("O texto diz algo que o app não calcula: leia o lembrete."). What the plan cannot read stays in the text for the master to rule on.
- **Who is hit.** On a map an action with a shape asks where it goes, with the same map as the spells' area: a cone, a line or a cube from a direction, a sphere or a cylinder at a point (up to 120 feet away, the stat block words the distance in text), and a radius around the creature with no choice. The server takes who is inside, with cover, and the master names nobody. An action with no shape, and every action in a combat without a grid (RN-25), asks the master to name the targets; the enemies of the creature start chosen. On a map, when the action's text gives a distance ("one creature it can see within 60 ft"), only the enemies within it start chosen, and naming a creature beyond it raises the master's [warning](#the-masters-warning).
- **The save.** The app rolls a d20 for every target against the action's DC (a player's character too, as for a spell's save with the app's dice), with the target's own modifiers, advantages and conditions.
- **The damage.** The damage the save governs opens as pending damage for each target that takes it, in the stat block's parts (RN-42): in full for a target that fails, half for one that passes when the action says "half", nothing for one that passes when it says "none". An NPC's target takes it at once and a player's character waits for the master, as for any damage (RN-02); the damage shows under the result and is applied or discarded there. The concentration save of a damaged creature follows (RN-31).
- **What the use costs.** The action of the NPC's turn. There is no slot, no concentration and no reaction window; a limit such as "Recarga 5–6" or "3/dia" (the SRD says "Recharge 5-6" and "3/day") is shown and enforced as RN-29 says, for the master too. The log has one line for the use, and "Desfazer última ação" takes it back with its damage and condition.
- **What players read (RN-20).** A player never sees a stat block, an action's DC or its key (it names the creature's type). The log line says the action's name and, for each target the player sees, whether it passed or failed, with the damage; the save's dice and the DC are the master's, and the owner of a target character reads that character's own dice. A hidden creature's action is masked as a hidden NPC's attack is.

How it is built: [Attacks and damage](../architecture/play/attacks-and-damage.md#a-creatures-actions-and-riders) and [Rules: creatures](../architecture/rules-creatures-items.md#the-actions-of-a-stat-block).
Tests: `combat_creature_action_test.go` in `internal/play`, `creatureaction_test.go` in `internal/leaktest` (`TestACreatureActionShowsThePlayersTheirSaveNeverTheStatBlock`) and `monsterplan_test.go` in `internal/rules`.

## RN-39: A condition a failed save gives

When the save of a creature's action (RN-38) names a condition, a target that fails it gets the condition, like any other condition (RN-22), unless it is immune to it, by its sheet, its stat block or an effect on it, or already has it.
The SRD words the duration ("for 1 minute") and sometimes a new save at the end of each of the target's turns; the app writes both in the log line and in a note under the result and counts no time, so the master ends the condition.
The condition of an attack, an action or a trap that lasts more than a minute becomes an effect of the character when the fight ends, and the master ends it outside the combat too; the next fight brings it in.
The time that counts is the one of the condition the action gives, never the time of an immunity or of another condition in the same text.
A condition with no time and no cure, like the charm of the aboleth's Enslave, goes with the fight.
That time and the source of a condition end when the condition no longer stands without an effect, and the master's undo leaves both as they were before the act.
A condition that the text ends only by a cure becomes an effect of the character too: the death dog's and the otyugh's poison, the erinyes's arrow, and petrified however it was given, except by an effect with a time of its own.
What ends with the hold (a grapple, a web, a net) and a condition with no time go with the fight.
The log line says which targets got it. A player reads the condition for a target they own and for one that wears a sign everyone sees; for any other target, only the pass or fail.
When a ward or an immunity keeps the condition off a target that failed, the result says "Não teve efeito." and the log line ends with "Não teve efeito no [alvo]" ("A condição não teve efeito no [alvo]" when the action also hurt it), to whoever would have read the condition; the master alone reads why, and a player reads the same words for a ward and for an immunity.
A target that saved, or had the condition already, reads nothing of this, and the duration and the new save are written only when some target got the condition.

## RN-40: A rider on a creature's hit

Some attacks of a stat block add to a hit: the ghoul's claws and the giant spider's bite ask a save of the target (a condition, or extra damage with half on a success), and a constrictor's attack grapples with no save (the SRD gives an escape DC).
The attack itself is made as before, with the attack card.
The rider is the stat block's, so a monster of the master's, a character's creature (a conjured wolf) and a druid in Wild Shape as that beast offer it alike.
A rider's condition that a ward or an immunity keeps off says "não teve efeito" at the end of the rider's line in the log ("a condição não teve efeito" when the save also governed damage), to the same readers as a save action's (RN-39).
The offer goes to the master alone: the creature's player and the druid's player neither read nor answer it.
A character's creature is also a target like the character (a monster's bite on a familiar, a conjured wolf or a steed): the offer is made, the save is rolled with the creature's own bonus and it keeps its own immunities. The master applies it, and the creature's player reads the save roll and the result, as a character's player does.
An effect that asks its save again on damage (Hideous Laughter) asks it of a creature too, and the master rolls it; a creature the damage defeated is asked nothing. A character's concentration and Hellish Rebuke are not a creature's.
The extra damage it opens is the attacker's, so that player rolls it like the rest of the attack's damage (RN-20).
The DC is the stat block's, never the druid's spell save DC.
The druid who leaves the form, before or after the damage lands, keeps the rider of that hit.
Once its damage has landed on a target from the other side, and the hit did not down the target (for an attack with no damage, once the hit stands: a Shield or a Parry is asked first, as on any hit), the master gets an offer beside the damage cards: "Pedir teste de resistência de Brisa (CD 10, Constituição). Se falhar: Paralisado" or "Agarrar (CD de fuga 12)", with "Aplicar" and "Dispensar".

- **Apply.** For a save, the app rolls the target's save, opens the extra damage as pending damage (half on a success when the action says so) and gives the condition to a target that fails (RN-39). For a grapple, the app gives the condition, makes the attacker's hold (taking over another creature's) and writes the escape DC in the line; a target immune to Grappled gets neither. The escape, and the end of the hold, follow RN-34.
- **A drain.** A failed save against a specter's, a wight's or a wraith's Life Drain, or a clay golem's Slam, lowers the hit point maximum by the damage taken. The app does not change the maximum.
  The card shows the number, the damage after resistance, and how long it lasts: a long rest, or Greater Restoration and other magic for the golem.
  After a failed save a reminder keeps the number, and it stays over the end of the round, until the master dismisses it. A target whose maximum reaches 0 dies, and the master resolves it. A player reads neither.
- **The grapple's size, restraint and limit** are read from the attack's text (SRD 5.1, "Monsters"). A target bigger than the text takes ("Medium or smaller") is warned to the master at "Aplicar". Where the text says the target is restrained until the grapple ends, the app gives Restrained with the hold and takes it off by every end of the hold (a release, a won escape, the grappler removed, incapacitated or out of reach, another creature's hold that does not restrain); a restraint set before the hold stays, one a lasting effect gives lasts as the effect does, and a target immune to Restrained is held and not restrained. An attack that holds only so many (one for a constrictor, two for a crab's claws, six for a roper's tendrils, ten for a kraken's tentacles) warns the master at the attack roll on a creature past the limit, counting only the holds that same attack made. The same is asked at "Aplicar" when another hold of that attack came after the roll, unless the master already went past the limit at that roll.
- **Undo.** Undoing an action that ended a hold (the condition taken off by hand, a hit that takes the grappler to 0) gives back the hold with its conditions, when both creatures are still in the fight and no other creature took the target since. A grapple by hand, by the same creature, of the one it holds keeps the attack's hold and its restraint.
- **Decline.** Nothing happens and the log says the master set the effect aside.
- **Once.** An attack offers its rider once for each damage; a downed target has none, and the master's undo of that damage takes the offer back. An answered offer cannot be undone, like the monk's riders (RN-35).
- **What players read (RN-20).** A player never receives the offer, so the creature rider is the master's alone. The line of the answer names the attack and the target; the save roll (d20 and total) is the master's and the target owner's, the DC is the master's alone (as in RN-20), and a player who answers an offer is refused whether it exists or not.
- **Limits the master judges.** The offer shows the action's SRD text ("Texto do SRD") and, when the stat block sets one, the size limit ("Só criaturas até grande"). The app checks the size of a grapple only (above) and never the type: exceptions like the ghoul's paralysis ignoring elves and undead are the master's call when applying. An action whose save has its own effect on a success ("other") is marked partial, because the plan reads it as none. The grappled creature's escape contest is against the stat block's escape DC (RN-34), which only the master reads.

### The reminder of what the text says after the hit

Some attacks say something the app does not apply: a shadow's hit takes 1d4 from the target's Strength, the bites of the vampires lower the hit point maximum, a spider's web holds the target.
When the damage of such a hit lands, or on the hit of an attack with no damage once it stands, the master reads a reminder with the attack's SRD text, named for the target. It comes also when the hit takes the target to 0 hit points. Nothing is rolled and nothing changes on a sheet; the master closes it.
It is not the card above, and its rule differs:

- **The card** (a save or a grapple) is not offered for a target the hit downed.
- **The reminder** has no such limit: nothing has to be rolled.
- **Never both at once.** A hit with a card gets the card alone, and the card shows "Texto do SRD" when the text says more. A drain's reminder comes after the card, on a failed save. If that hit downs the target, the card does not come and the reminder does, when the text has something after the hit.
- **No reminder** for text that says only another figure of the damage, a rule about the damage, a choice in place of the damage, what happens to an object nobody wears or carries, or whom the save is for (a size limit, an exclusion).
- **The same gates** as the card: once for each damage, never on the attacker's own side, open until closed or the round ends (the drain's reminder has no round to end: it stays until closed). Unlike the card, the reminder stays when its attacker falls, though not when the master takes it out of the fight: a shadow felled by a Hellish Rebuke still drained Strength.
- **Closing** writes no line and is not an action to undo. The undo of the hit takes the reminder away, open or closed.
- **What players read.** Nothing: the reminder, the text and the reason are the master's alone.

How it is built: [Attacks and damage](../architecture/play/attacks-and-damage.md#a-creatures-actions-and-riders).
**A feature's push or pull.** A feature of a sheet (Repelling Blast, or one of the table) may offer to push or pull the creature it hit, once the damage has landed, beside any other offer of that hit. The master can undo the answer: the creature is back and the offer is open again. What an area on the map (RN-37) did because of the movement goes back with it. The exception is an answer that takes along the area that follows the creature, when that area catches nobody: it is not undone, and the master puts the creature back with a forced move. An offer of a non-player creature that the master dismisses is told to no player. An offer whose creature left the fight (a dismissed summon) goes with it. A feature may also offer a lasting effect: the master can undo the answer, which takes the effect off, brings back the one it replaced and opens the offer again while the turn goes on.
The attacker's player and the master answer it; for an NPC, the master alone.
An own attack of a table creature that a character has makes the same offer, of a push or a pull only, to the creature's owner (RN-35).
They choose how far, up to the feature's length in steps of 5 ft, or decline.
There is none on a miss, on a target taken down, on the attacker's own side or on one the attacker's player does not see.
It ends with the turn and with the undo of its hit.
A feature of once a turn is spent when applied, not when declined.
A 5 ft move on the diagonal is one square.

A rider of the table's content may instead describe a lasting effect on the target (conditions, or a change to its rolls) that ends at the attacker's next turn or after some rounds, with or without a saving throw; each offer is one thing, the move or the effect. That effect may slow the target (5 to 60 ft less speed, as Ray of Frost does); speed never goes below 0. In the app the card of such an offer says the sentence of the effect, with "Aplicar" and "Dispensar"; the log says it was applied only when it was (a passed save says the target passed), and only the master's line says why an immune target got nothing.

Tests: `TestACreatureRiderShowsThePlayersTheirSaveNeverTheStatBlock` and `TestTheReminderOfAHitIsTheMasters` in `internal/leaktest`.

## RN-41: Actions without a roll

A creature has actions that roll nothing: Change Shape, Invisibility, a teleport, a healing touch (SRD 5.1).
The app does not play them.
The master uses the action from the NPC's card like any other: it spends the NPC's action, the log gets "usou <action>: lembrete, a ação foi gasta" and the card shows the SRD text, in English, with "Lembrete registrado no registro do combate. A ação foi gasta."
The master does the rest by hand (the creature's position, hit points and conditions) with the tools of the order.
A player reads the log line with the action's name only.

## RN-42: A monster attack with several damage parts

A stat block attack can deal more than one kind of damage (a flaming sword: slashing plus fire; a bite: piercing plus poison).
The first part is the attack's own damage and the others come from the stat block's plan, so a hit opens one pending damage with all the parts as automatic parts: one "Aplicar", one concentration check, and each part is resisted, made vulnerable or made immune by its own damage type (RN-20, RN-22).
A critical hit follows the table's rule (RN-24) for every part.
A druid in Wild Shape attacking as a beast gets the beast's further parts too, and keeps them if the form ends before the damage lands.
The beast form's attack does not check or spend the action's limit (a Recharge, a number of uses), because nothing recharges it for a character.
Any other attack of a player's character is unchanged.
A player reads the damage as rolled, with the type of each part, and never what the target resists.

Some attacks give another figure for the first part: a weapon in both hands, an enlarged creature or one in a Small or Medium form, a swarm at half of its hit points or fewer, a javelin thrown past its melee reach.
The master chooses the grip, the size or the form on the card, the first figure being the default.
The choice is kept for that creature until the fight ends.
The app picks a swarm's half (temporary hit points left out) and the throw: past the melee reach on a map, and without one at any distance but "Junto" ([RN-25](#rn-25-distance)); a weapon held in both hands and thrown rolls its one-hand dice.
A flat damage asks no die, and a critical hit doubles nothing in it.
An attack with no damage, and nothing to add to it, opens no damage.
A player reads none of these choices nor why.

## RN-43: The master's Inspiration

**Partly built.**
Built: the master's grant, the list of who has it, and spending it on an attack roll, a cast with one spell attack, a concentration save, an effect save, a scene check, a group check, a contest (the start and the answer), Hide, a trap search and a puzzle hint try.
Also built: asking to pass it to another player character and the master's answer to the ask, with its lines in the combat's log and the master's undo of an accepted pass; the master's undo of a grant; and the master's refund prompt for an Inspiration a roll spent for nothing.
Limits of what is built: outside a combat the pass and the grant write no line in a log and cannot be undone (the answers show in the list of who has it and in the live hint). The master can take a grant back only with the undo, in a combat; he cannot pass an Inspiration (only its holder asks to), and a grant to a character that has one is refused, so outside a combat nothing takes an Inspiration from a character but spending it.
Not built: spending it on a death save, a Counterspell check and initiative.
This is the intended behaviour:

The master grants Inspiration to a player character as a reward for good play (PHB 2014, ch. 4, outside SRD 5.1).
The app says "Inspiração"; it is not the Bardic Inspiration die, which a bard gives with a class feature (RN-35).
A character has it or not: it never stacks, and a grant to a character that already has one is refused.
Creatures, NPCs and characters in the reserve never hold it.
The holder's player spends it to roll one attack roll, saving throw or ability check of that character's own with advantage.
The player chooses before the d20 is rolled, and the advantage cancels against disadvantage like any other.
A player may pass it to another player character of the same campaign only by asking, and only while a session is open (the master answers at the table): the master reads "<player> quer passar a Inspiração para <character>" and accepts ("Aceitar") or refuses ("Recusar"). Until the master answers, nothing moves.
- **The ask.** A character has one ask at a time. While it waits the giver reads "Esperando o mestre", may cancel it, and cannot spend the Inspiration (the spend is refused until the ask is answered or canceled); a roll a reaction window held and replays meanwhile is made without it, and says so.
- **Accepting.** It moves the Inspiration: the giver loses it and the receiver has it. A receiver that already has one cannot take it: the master alone is told, nothing changes and the ask stays, so he refuses it. The giver is never told the receiver's state.
- **Refusing.** It stays with the giver, who reads one sentence for every refusal: "O mestre recusou: a Inspiração continua com você."
- **The end of the session** cancels the asks still open: the Inspiration stays with the giver.
- **The ask follows the character.** An ask belongs to the character that is to give it: if that character changes hands while the ask waits, its new owner reads it and cancels it, and the former owner reads and cancels nothing of it.
- **A character that cannot hold it.** The master's "Devolver" and his undo of an accepted pass refuse a character that is in the reserve or is no longer a player character: nothing changes, and the refund question stays open, so he can still choose "Manter gasta". The accept of a pass refuses a giver in the reserve and a receiver that cannot hold it the same way.
- **A give-back the app makes by itself** (a held roll dropped before it was answered, the undo of a roll) always restores the Inspiration to the character that spent it, also when that character is in the reserve: it undoes a spend, and nobody is there to be told no.
- **A giver in the reserve** has no owner, so nobody cancels its ask: it closes by the master's "Recusar" or by the end of the session.
- **Who reads it.** The master reads every ask; a giver only their own; the receiver reads nothing until it moves, and then only that they have it. Another player reads nothing at all (RN-10).
- **In a combat.** The answer is a line of the combat's log in each reader's words: the master reads the names, the giver reads what happened to theirs, the receiver reads who passed it to them, and no other player reads anything. A player character's combatant cannot be hidden from the table, so no hidden combatant is ever in a grant, a pass or a refund; the code still keeps the line of such an entry the master's alone, should one exist. The master's undo of an accepted pass is one step: it goes back to the giver and leaves the receiver, who reads "O mestre desfez a passagem: a Inspiração não está mais com você."; it is refused if the receiver already spent it or the giver has another by then. A refusal or a cancel is told to the giver's player (and the master) alone; only an accepted pass is told to the receiver's player. The master's own grant is a line only he reads ("O mestre deu a Inspiração a …"), so that his undo of it is offered like any other action; undoing a grant or an accepted pass also closes the ask the holder had made to pass it on. The giver's own cancel and a refusal written in a combat are lines too, and each becomes the master's last action: his undo of it takes only the line away, since the Inspiration never moved.
- **The refund.** When a roll spent it and it added nothing over every source of advantage (a source the player may not read already gave it), the roll resolves at once and the master chooses "Devolver" or "Manter gasta". The player reads only "O mestre devolveu a sua Inspiração.", never why; an unanswered question keeps it spent when the session ends. The question belongs to its roll: undoing the roll, or forgetting it before it was answered, gives the Inspiration back and closes the question as kept (so does undoing the cast whose zone's save spent it), and an answer "Devolver" to a roller that has an Inspiration again is refused, so a spend is never refunded twice.
The master's undo takes back a grant made by mistake, in a combat; one already spent is refused.
A player reads only whether their own characters have it.
Another player reads neither who has it nor that it moved (RN-10).

## RN-44: Artificer infusions

**Partly built.**
Built: the server side for an artificer's own items: the records, the limit, the numbers on the sheet, attunement, the stream hint and the table's session events.
Not built: the screens; an item of another character; the charges of an infused item; the end of an infusion when the level-up swaps the pick.
This is the intended behaviour:

An artificer (a class of the table's content) knows infusions, picked as options of its class feature, and puts them on items.
An infusion on an item is one record: which infusion, on which item, since when, and whether the item is attuned.
The sheet lists the records, valid or not, oldest first, and the numbers an infusion gives are worked out from the record and the class level when the sheet is read.
The app never checks that a long rest ended: the table decides when an infusion is put on, and the master approves nothing.

**Who.** The owner of the artificer and the master put an infusion on, move it and end it, on a locked sheet too, as equipping works.
In this version the item is the artificer's own.
Another player never reads or changes them.

**The item.**
An infusion goes on the kind of piece it asks for (a weapon, a thrown weapon, a weapon with ammunition, an armor, a shield, or an armor or a shield).
One that goes on any object, or on a spellcasting focus, goes on an object the player names, which the sheet does not list as a piece.
The name is one line of 1 to 40 characters, and two objects may have the same name.
A piece that is already magical (a magic bonus, or the weapon's magical mark) does not take an infusion, and a piece holds one infusion only.
The list of pieces says, for each, the reason it cannot take it, in words.

**A spell focus.**
Its bonus goes to the spell attack of each class and of every spell that a race, a feat or a feature gives, never to the save DC; with more than one, only the best one that counts applies.

**The limit and the oldest ending.**
The class feature gives how many infusions are in use at once, by class level.
Putting one on at the limit ends one: the player may choose which (one that counts), and without a choice it is the oldest.
Putting one on a piece that already has one, and choosing that record to end, replaces it, at the limit or not.
A write never pushes a valid record out in silence: after putting an infusion on or moving one, every record that was valid is still valid, except the one the call ends.
With the limit full, the record to end must be one that counts toward the limit.
Choosing one that is over the limit is refused and nothing changes, because ending it frees no place; the player ends it on its own, which frees no place either.
With the limit full, putting an infusion on a piece that holds a record over the limit is refused, whether a record is chosen or not, for the same reason.
With the limit full, moving a record that is not valid now, and would count after the move, is refused: the move begins its time again, so it would become the newest and the oldest valid record would give way with no ending.
That covers a record over the limit and one whose piece left the sheet.
With a place free, the same record moves.
Choosing the record that is on the piece being infused, when it is not valid for another reason (a prerequisite lost, another artificer's), asks for nothing more: it ends as it ends when none is chosen, and the oldest valid record gives way with its ending.
The sheet never applies more infusions than the limit: when more are valid (the master restored a pick, a prerequisite came back, or a level was taken off), the oldest give way, say "acima do limite", give no number and take no attunement place.
Nothing ends by itself: the record stays, for the owner or the master to end or keep.
A text-only infusion, which the app does not calculate, counts as one; the screens will mark its item as text the table applies.
Moving an infusion to another item begins its time again.

**Numbers.**
An infusion with a magic bonus follows the rules of the bonus of gear (RN-02): it counts for a piece that is equipped, a shield adds nothing while a two-handed weapon is equipped, and an infusion that asks for attunement adds nothing until the item is attuned.
The sheet names the infusion on the piece, on its attack and on its lines of modifiers.
A manual bonus on the same piece wins: the infusion gives no number there, and a new manual bonus on a piece with an infusion is refused.
A record that is not valid now (the class level, the feature, the piece or a prerequisite is gone, or the limit has no room for it) gives no number and takes no place of the limit.
An option the master archived or switched off after the pick still infuses.

**Attunement.**
An infusion that asks for it counts among the three items the character is attuned to (RN-02), as a magic item does, and the player attunes it in the window of a rest, as any item.
When the owner puts it on, it can be attuned at once, inside that window.

**What ends a record.**
The player or the master ends it (it goes back to being the plain item).
A new infusion at the limit ends the one that gives way.
A piece that leaves the sheet ends its record.
An old record that is not valid now ends when its piece or its infusion is put to use again.
An infusion that is not one the level-up lets the character keep ends too, and that waits for the level-up screens.
A character that dies keeps its records until the master ends them: the master may end one, and the owner may not.
A dead character takes no new infusion and moves none.

**Who reads what.**
The owner and the master read the records on the sheet.
The table's session keeps one event for each change while a session is open, and none when no session is open.
The combat's log, the highlights and the summary make no line of them, and no player reads them.
The master's undo does not undo an infusion, and an infusion closes the undo chain.
The master and the owner are told, with no content, that the infusions changed, and the combat that holds the artificer reads its turn again.
A copy of the campaign (the package) brings no records: an imported character has none.

## RN-45: The master's decision

**The standing rule (RN-45 to RN-47).**
A rules limit that no signed product decision covers follows SRD 5.1.
Four reasons keep a limit from following it:

- following it would reveal hidden information (RN-10);
- following it would take a decision that is the master's (RN-45, this rule);
- the SRD says nothing on the case (RN-46);
- following it would need a record the app keeps none of (RN-47).

Any other reason to keep a limit, cost included, needs a product decision of its own.

**What the product does.**
Where SRD 5.1 leaves an outcome to the master's judgment, the app applies nothing of it.
Examples are what a divination answers, what an ally called from another plane asks in return, and what an illusion of a place shows.
The master decides at the table, and the app never decides it for him.

**Who it protects.**
The master, whose call at the table stays his.

**How the table notices.**
An entry kept for this reason has a row in the rule-coverage manifest with the status `by-design` and `rule=RN-45`.
The manifest and its test are in [Rules content](../rules-content.md#the-rule-coverage-manifest).
The rules doc lists no such entry.

## RN-46: The SRD says nothing

**What the product does.**
Where SRD 5.1 gives no rule for a case the app meets, the app adds none of its own and the table decides.
The standing rule, and the other reasons, are written once in [RN-45](#rn-45-the-masters-decision).

**Who it protects.**
The table, which keeps the case in its own hands, and the product, which invents no rule the book does not have.

**How the table notices.**
An entry kept for this reason has a row in the rule-coverage manifest with the status `by-design` and `rule=RN-46`.
The manifest and its test are in [Rules content](../rules-content.md#the-rule-coverage-manifest).
The rules doc lists no such entry.

## RN-47: A record the app keeps none of

**What the product does.**
Where following SRD 5.1 needs something the app keeps no record of at all, the app applies nothing of it and the master applies it at the table.
The list is closed:

- a disease or a curse;
- a creature's age;
- food and water;
- the languages understood in play;
- the weather;
- overland travel;
- an object as a spell's target;
- a place off the map (an extradimensional space, another plane).

Anything outside the list is not this reason: such a limit follows SRD 5.1 or needs a product decision.
The standing rule, and the other reasons, are written once in [RN-45](#rn-45-the-masters-decision).

**Who it protects.**
The master, who applies the rule at the table without the app contradicting him.

**How the table notices.**
An entry kept for this reason has a row in the rule-coverage manifest with the status `by-design` and `rule=RN-47`.
The manifest and its test are in [Rules content](../rules-content.md#the-rule-coverage-manifest).
The rules doc lists no such entry.

## Flows and states

Two flows hold the lifecycle rules: who can touch the sheet at each moment (RN-01, RN-03 and RN-15) and how the player reaches the session (RN-06 and RN-07).

### Character lifecycle

```mermaid
stateDiagram-v2
    state "Pending approval" as Pending
    state "Draft" as Draft
    state "Draft (copy)" as DraftCopy
    state "Dead" as Dead

    state Locked {
        state "In session" as InSession
        state "Between sessions" as BetweenSessions
        InSession --> BetweenSessions : ends
        BetweenSessions --> InSession : next session
    }

    [*] --> Pending : created through the invite with approval
    [*] --> Draft : created through the invite without approval
    Pending --> Draft : master approves
    Pending --> [*] : master rejects
    Draft --> InSession : the next session starts
    BetweenSessions --> DraftCopy : copy to another campaign
    InSession --> Dead : character dies
    BetweenSessions --> Dead : character dies

    note right of Pending : The player already edits the sheet, but joins the campaign only after approval, RN-15
    note right of Draft : The player edits the whole sheet
    note right of InSession : The system tracks HP and spell slots
    note right of BetweenSessions : The master edits and applies the level
    note right of DraftCopy : New character, see RN-03
    note right of Dead : Stays in the system, as the base of another character or as a master NPC, RN-03 and RN-04
```

| State | Meaning |
| --- | --- |
| Pending approval | Created by a pending member through the invite with approval (RN-15, MR-024). Approved, it becomes a draft; rejected, it is deleted. It does not lock while it waits and cannot die. |
| Draft (also a copy) | The player edits the whole sheet. |
| Locked | In session or between sessions: the two differ only in whether a session is open. |
| Dead | Never deleted (RN-03); it only changes state. |

NPCs are always drafts: they never lock or die, and the master always edits them.
The lock is per campaign: a copy starts as a draft and locks only at the first session of the new campaign.
A character created after the first session stays a draft until the next session starts.
After the lock, the character's story changes only when the master unlocks it (RN-01), and the player levels up through the guided level up (RN-01, MR-040).
The API names and columns are in the [Data model](../data/README.md#modules-and-tables).

### Joining the session

```mermaid
flowchart TD
    A["The master starts the session"]
    B["The server opens the session<br/>and locks the sheets that are still drafts"]
    C["In-app notice, for whoever has the app open"]
    D["Session link, which the master sends however they like"]
    E["The player opens the notice or the link and signs in"]
    F{"Is an active member?"}
    S{"Is the session open?"}
    G["Joins the session, live, sees the map without spoilers and their own sheet"]
    H["Sees the message to ask the master for an invite"]
    N["Sees no session in progress, with the campaign link"]

    A --> B
    B --> C
    B --> D
    C --> E
    D --> E
    E --> F
    F -->|"yes"| S
    F -->|"no, or pending"| H
    S -->|"yes"| G
    S -->|"no"| N
```

The notice and the link only lead to the door.
The server decides whether the person gets in, by checking that they are an active member of the campaign.
A pending member (RN-15) is not a member yet, and sees the same message as someone from outside.

## See also

- [Stories and acceptance criteria](stories.md): the stories that implement each rule.
- [Architecture](../architecture/README.md): modules and error codes that apply these rules.
- [Data model](../data/README.md): where the sheet lock and the other state cited here live.
- [Glossary](glossary.md)
