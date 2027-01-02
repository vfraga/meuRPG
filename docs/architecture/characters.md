# Characters module: characters and sheets

The player creates their own character and the master creates the NPCs; the sheet comes back with the numbers computed by the server (MR-003, MR-004, MR-005, MR-006).
The character of someone who joined through an invite with approval waits for the master to approve or refuse it (MR-024, RN-15).
The code lives in `backend/internal/characters`, the tables are in [Data model](../data/README.md), and the arithmetic is in the [rules module](rules.md).

The module serves three Connect services:

| Service | What it serves | Page |
| --- | --- | --- |
| `CharacterService` | Characters, stories, master notes, approval, reserved characters and claims, level-up, character creatures. | This page. |
| `ContentService` | The rules catalogue and everything public about the SRD (spells, creatures, presets). | [Content service](#content-service). |
| `TableContentService` | The master's own content, its switches and packs. | [Table content](characters-table-content.md). |
| `InfusionService` | The infusions of an artificer: what it keeps and knows, the pieces an infusion goes on, putting one on, moving it and ending it. | [Infusion calls](#infusion-calls). |

Related pages: [Table content](characters-table-content.md) (live content, switches, packs, the spell page), [Browser side](characters-web.md) (the editors and screens), [Rules module](rules.md).

## Principles

- **The sheet stores choices, not numbers.** `CharacterSheet` is a full sheet (`FullSheet`: player, enemy and boss) or a basic one (`BasicSheet`: minion and story NPC).
  The full one stores content keys, like `class:wizard`.
  Every write goes through `rules.Validate` and every read through `rules.Derive`, which returns the `DerivedSheet`.
  The browser never computes a rule.
- **An NPC gives XP (MR-016).** `FullSheet` (enemy, boss) and `BasicSheet` (minion) have `challenge_rating` (`"0"`, `"1/8"`...
  `"30"` or empty) and `xp_value` (0 to 1,000,000); a player's sheet refuses both with `invalid_argument`.
  The server stores what it receives: filling the XP from the level is the editor's job.
  `characters` also adds and subtracts the sheet's XP at `progression`'s request and says, in `GetCharacter`, whether the character can level up.
- **The NPC portrait (MR-031).** `FullSheet` and `BasicSheet` have `portrait_image_id`, an image from the campaign gallery checked through the `Gallery` interface (the maps module).
  A player's sheet refuses it.
  The field lives in the sheet's JSON.
- **The backstory is separate** (`CharacterStory`: personality, appearance, history, allies), with its own lock and its own call, `UpdateCharacterStory`.
- **One revision.** Sheet and story share one `revision`.
  Whoever saves sends the revision they read; if the sheet changed meanwhile the answer is `aborted` and nothing changes.
- **Master notes** live in a separate table and come out only through `GetMasterNotes`.
  No other response carries them (RN-11).
- **Hit points follow the maximum.** When a save changes the sheet's maximum hit points, the character's current hit points follow in the same transaction (set ones gain what the maximum gained, none ends above a lower maximum, never-set ones stay full).
- **Free text.** The server trims spaces at the ends.
  One-line fields refuse line breaks, control characters, the line and paragraph separators (U+2028, U+2029) and invisible characters (zero width, text direction, word joiner, byte order mark, the Hangul fillers) and need at least one visible character; multi-line ones accept line breaks and tabs but refuse the same invisible characters.
  Both return the text in Unicode form NFC.
  The zero-width joiner stays legal because emoji sequences need it.
  The limits are in the `characters.proto` comments.
- **Responses.** Every response, errors included, goes out with `Cache-Control: no-store`; every read carries an ID, so it is `IDEMPOTENT` and POST-only.
- **A campaign holds at most 1,000 characters and NPCs**, living and dead, the combat-only NPCs of creatures in a combat not counted toward it (RN-30, `DefaultMaxCharactersPerCampaign`); a create past it is `resource_exhausted`, and a retry of a create that already went through is answered, not refused.
- **A campaign holds at most 1,000 combat-only NPCs**, their own cap (RN-30, `DefaultMaxCombatOnlyNpcsPerCampaign`); putting a creature in a combat that would make the 1,001st is `resource_exhausted`, and a creature that already has its NPC is never refused.
- **Create is idempotent by key.** `CreateCharacter` and `CreateNpcFromCreature` take an `idempotency_key` (a UUID the app makes once per action), scoped to the caller (`callerCreateKey`: a version 5 UUID of caller and key, stored as `create_key` with a unique index on campaign and key).
  A retry returns what the first call made; the same key with another request is `invalid_argument`.

## Wiring

`characters.New(Config)` takes the pool, `Profiles` (display names, from `identity`), `PendingMembers` (the campaign's membership, from `campaigns`), the `ContentSource` and the SRD.
`cmd/api` connects the rest after creation, and `CheckWired` fails the start when one is missing:

| Setter | Interface | What it is for |
| --- | --- | --- |
| `SetGallery` | `Gallery` | Which images are in a campaign's gallery (NPC portraits), from `maps`. |
| `SetLive` | `Live` | The session stream: `PublishXPChanged`, `PublishVitalsChanged`, `PublishContentChanged`, implemented by `play`. |
| `SetCreatureHost` | `CreatureHost` | The combat that holds a character's creatures, from `play`. |
| `SetReviewHost` | `ReviewHost` | The streams a review or revival is told on, the combat a revived character returns to, `GearChanged` and `ArmorWorn` (Mage Armor follows the equipped armor and shield), `EquipInCombat` (the combat's cost for a gear change) and `InfusionChanged` (the session events and the combat of an infusion change), from `play`. |
| `SetLevelUps` | `LevelUps` | Whether a character can level up (RN-12), from `progression`. |
| `SetCampaignNames` | `CampaignNames` | The campaign's name for an exported content pack (optional). |
| `Config.Dice` | `DiceRules` | The campaign's dice setting (RN-18), from `campaigns`. |

No two modules import each other: `play` declares what it needs from characters and `Service` implements it (see [What other modules read](#what-other-modules-read-from-this-one)), always taking the caller's transaction and no caller, because the other module has already authorized.

## Who may do what

Every handler starts with one explicit check: `authz.RequireCampaignMember` when any member may call it, `RequireCampaignRole` when only the master may, and `RequireCampaignMemberOrPending` for the calls a pending member may make too (the `pendingMayCall` list in `authz/pending.go`: create, get, list, preview and update their own character and its story, resubmit, `PreviewChoices`, the ability-score rolls, `GetTableRules`, `ListContent`, `GetSpellDetails`).
What a player may see and change is then decided from the character's row (`canSee`, `playerEditsSheet`, `playerEditsStory` in `access.go`).

| Call | Master | Owner (player) | Other player | Non-member | Anonymous | Pending member (RN-15) |
| --- | --- | --- | --- | --- | --- | --- |
| `CreateCharacter`, player type | `permission_denied`, unless `for_player` (a reserved character) | Yes; `failed_precondition` if they already have a living one (RN-03) | Yes, their own | `not_found` | `unauthenticated` | Yes, only one, born pending |
| `CreateCharacter`, NPC | Yes | `permission_denied` | `permission_denied` | `not_found` | `unauthenticated` | `permission_denied` |
| `GetCharacter`, `UpdateCharacter`, `UpdateCharacterStory` of a player's character | Yes | Yes, within the locks below | `not_found` | `not_found` | `unauthenticated` | Only their own pending character |
| The same of an NPC | Yes | `not_found` | `not_found` | `not_found` | `unauthenticated` | `not_found` |
| `ListCharacters` | All, NPCs and pending included | Only their own | Only their own | `not_found` | `unauthenticated` | Only their own pending one |
| `SetStoryEditing`, `MarkCharacterDead`, `ReviveCharacter` (player characters) | Yes | `permission_denied` | `permission_denied` | `not_found` | `unauthenticated` | `not_found` |
| `ApproveCharacter`, `RejectCharacter`, `RequestCharacterChanges` | Yes | `permission_denied` | `permission_denied` | `not_found` | `unauthenticated` | `not_found` |
| `ResubmitCharacter` | `not_found` | Yes (their own pending character, with a request open) | `not_found` | `not_found` | `unauthenticated` | Yes (their own) |
| `GetMasterNotes`, `UpdateMasterNotes` | Yes | `permission_denied` | `permission_denied` | `not_found` | `unauthenticated` | `not_found` |
| `CreateClaimLink`, `RevokeClaimLink`, `ReturnCharacterToReserve`, `DeleteReservedCharacter` | Yes | `permission_denied` | `permission_denied` | `not_found` | `unauthenticated` | `not_found` |
| `PreviewClaim`, `ClaimCharacter` | `own_link` / `CLAIM_OWN_LINK` | Any signed-in person who is not the campaign's master, whether or not a member | same | same | `unauthenticated` | same |
| `PreviewCharacter` | A new NPC sheet and a character it sees and may edit; `permission_denied` for a new player sheet | A new player sheet and their own character while the sheet is not locked | A new player sheet; another player's is `not_found` | `not_found` | `unauthenticated` | A new player sheet and their own pending character |
| `PreviewChoices` | Yes | A new sheet and their own character | `not_found` | `not_found` | `unauthenticated` | A new player sheet and their own pending character |
| `CompleteCharacterChoices` | Yes | Yes, their own | `not_found` | `not_found` | `unauthenticated` | `not_found` |
| `SetEquipped` | Yes | Yes, their own, locked sheet included | `not_found` | `not_found` | `unauthenticated` | `not_found` |
| `SetCuttingWords` | Yes | Yes, their own, locked sheet and running combat included | `not_found` | `not_found` | `unauthenticated` | `not_found` |
| `GetCampaignOpenChoices` | Yes | `not_found` | `not_found` | `not_found` | `unauthenticated` | `not_found` |
| `GetAbilityRolls`, `RollAbilityScores` | `permission_denied` | Yes | Yes | `not_found` | `unauthenticated` | Yes |
| `GetLevelUpOptions`, `PreviewLevelUp` (while `can_level_up`) | Yes | Yes | `not_found` | `not_found` | `unauthenticated` | `not_found` |
| `RollLevelUpHitPoints`, `LevelUpCharacter` (while `can_level_up`) | `permission_denied` | Yes | `not_found` | `not_found` | `unauthenticated` | `not_found` |
| `ListLevelUps` | Yes | `permission_denied` | `permission_denied` | `not_found` | `unauthenticated` | `not_found` |
| `CreateNpcFromCreature` | Yes | `permission_denied` | `permission_denied` | `not_found` | `unauthenticated` | `not_found` |
| `ListCharacterCreatures`, `GetSummonOptions`, `ListWildShapeForms` | Yes, any player character | Their own character | `not_found` | `not_found` | `unauthenticated` | `not_found` |
| `RenameCreature`, `DismissCreature` | Yes | Their own character's creatures | `not_found` | `not_found` | `unauthenticated` | `not_found` |
| `GiveCreature`, `AdjustCreatureHitPoints` | Yes | `permission_denied` | `permission_denied` | `not_found` | `unauthenticated` | `not_found` |
| `InfusionService` reads and writes | Yes | Their own character | `not_found` | `not_found` | `unauthenticated` | `not_found` |
| `ContentService.ListContent`, `GetSpellDetails` | Yes | Yes | Yes | `not_found` | `unauthenticated` | Yes |
| `ContentService.ListSpells`, `ListMagicItems`, `ListCreatures`, `GetCreature`, `ListTrapPresets`, `ListLightPresets` | Yes | Yes | Yes | `not_found` | `unauthenticated` | `not_found` |
| `TableContentService.ListTableEntries` | All entries and the counts | Only the entries a player may see, in full, never a count | Same | `not_found` | `unauthenticated` | `not_found` |
| `TableContentService` writes, switches, packs, `GetClassTableDefaults`, `GetEffectMenu` | Yes | `permission_denied` | `permission_denied` | `not_found` | `unauthenticated` | `not_found` |

`ResetCuttingWordsAllies` is not an RPC but a method of play's `CombatRoster`, called in the combat's transaction.
It turns the allies switch off on the stored sheet when a combat that held the bard ends or the bard leaves it, as `SetCuttingWords` writes it (the revision rises).
Nothing is written when the switch is off, the sheet is basic or the character is gone.
After its transaction commits, a `SetCuttingWords` that changed something tells the open combat of the campaign through `ReviewHost.PublishOpenEncounterChanged`, with a hint that carries no revision (0, "no number to compare"), because the settings do not move the combat's revision; every stream reads the combat again as its own role.

A member who may not see a character (another player's, or any NPC for a player) gets `not_found` with the same message as a character that does not exist, so nobody discovers NPC IDs.
`TestAuthorizationMatrix` calls each method as each role and fails if a new method appears without a row.

## The player's locks (RN-01)

The owner edits the sheet while it is a draft, or while it waits for the master's approval.
Once a session starts, the sheet locks (`LockSheets`, called by `play` inside the transaction that starts the session, which also ends every story-editing permission); the backstory too, and the player edits it only while the master releases it (`SetStoryEditing`), until the next session starts.
The master edits everything, always.
The computed numbers are never editable.

The refusals come in the `failed_precondition`'s `CharacterBlocked` detail (the `CharacterBlockedReason` enum in `characters.proto` has the full list), and win over a stale revision, since trying again would not help.
The main reasons:

| Reason | When |
| --- | --- |
| `SHEET_LOCKED` | The player edits the sheet after a session started. |
| `CHARACTER_DEAD` | The player edits a dead character (RN-03). |
| `LIVING_CHARACTER_EXISTS` | A second living character in the campaign (RN-03), also on a claim and a revival. The detail names the living character. |
| `STORY_LOCKED` | The player edits the backstory of a locked or dead character without the master's release. |
| `NOT_PENDING`, `AWAITING_APPROVAL` | The master refuses a character that is not awaiting approval; marks as dead or levels up one that still is. |
| `CANNOT_LEVEL_UP` | A level-up call on a character that cannot level up (RN-12): an NPC or one at level 20. |
| `DICE_FORCED_PHYSICAL`, `DICE_FORCED_IN_APP` | The app's die or the typed die against the campaign's dice setting (RN-18). |
| `HIT_POINTS_AVERAGE_ONLY` | `RollLevelUpHitPoints` on an "average only" table. |
| `ARCHIVED_CONTENT`, `SWITCHED_OFF_CONTENT`, `TABLE_CONTENT_STAYS` | A new choice of an archived or switched-off table entry, or a sheet with an `@mesa` key moved to another campaign. |
| `NOT_RESERVED`, `NOT_CLAIMED`, `RESERVED`, `CLAIM_LINK_USED`, `CLAIM_OWN_LINK`, `CHARACTER_IN_COMBAT` | Reserved characters and claim links. |
| `NO_CHANGES_REQUESTED`, `NOT_DEAD` | `ResubmitCharacter` with no request open; `ReviveCharacter` of a living character. |
| `CREATURE_IN_COMBAT`, `CREATURE_LIMIT`, `SUMMON_LIVE_LIMIT` | A character's creatures (at most 40 at a time, and at most a summon's `max_live` of it). |

An `invalid_argument` names the field with the proto path (`sheet.full.base_scores.intelligence`) and the `InvalidField` detail, and never repeats what the person typed.

## The basic (NPC) sheet

`BasicSheet` stores `initiative_bonus` (-10 to +20) and up to three `BasicAttack`: name (1 to 40 characters), attack bonus (-10 to +20), damage dice (1 to 20 dice of 4, 6, 8, 10 or 12 faces), damage bonus (-20 to +40), damage type (the SRD's 13), normal range or reach in feet (`range_ft`, 0 to 600) and long range in feet (`long_range_ft`, 0 for none).
A long range needs a normal range over 5 ft, is not under it and is at most 600.
With no long range, a normal range of 0 is a melee attack of 1.5 m and one of up to 10 ft is a melee attack with that reach; anything farther is ranged.
For an attack with the name of one in the creature's stat block, the distance typed on the sheet still decides, and the block fills in only what the sheet does not say.
A melee attack of the block stays melee up to 10 ft, with that reach, or up to the longer reach the block gives it, and farther when the block lets it be thrown; past both it is ranged.
A ranged one of the block left empty is a melee attack of 5 ft.
The block's long range counts only for a ranged or a thrown attack, and one typed on the sheet wins over it.
The screen asks both in metres, in steps of 1.5 m, and empty means none.
The old free-text `attack_bonus` and `damage` fields ("1d6+2 cortante") stay in the `.proto` only to read sheets saved before the structured attacks.

The conversion happens on read, with no migration: `loadSheet` calls `upgradeLegacyAttack` (`legacy_attack.go`), a pure function that reads "NdS+K type", in Portuguese or English, and turns it into an attack called "Ataque" with the old bonus, zeroing the old fields.
If the text cannot be read, the old fields stay and the screen shows "Dano antigo: …" for the master to redo.
The stored JSON only changes when the master saves again; whoever saves with attacks has the old fields cleared (`cleanBasicSheet`), and without attacks the old text is kept, so saving never erases it.

## Creating a character

`CreateCharacter` runs in two phases (`createcharacter.go`): `readNewCharacter` reads and checks the request before the transaction, and `insertNewCharacter` checks again what may have moved and inserts the row.
The content is read before the transaction and again inside it; if the campaign's content revision changed meanwhile, the sheet is checked again with the new content, and the write holds for only one of the two sides.
`UpdateCharacter` has the same shape (`updatecharacter.go`: `readSheetSave`, `preparePortraitSave`, `writeSheetSave`).

**Ability scores of a new sheet (RN-24).**
When a player creates a sheet, the server checks the base scores (before the race bonus) against the method they said they used (`ability_method`) and against the methods the table allows (`TableRules.AbilityMethodsOff`).
The check is creation only: the master's NPCs and the master's later edits stay free.
The arithmetic is pure, in `rules/abilitymethods.go`:

- the standard array (15, 14, 13, 12, 10 and 8, each once, in any order);
- point buy of 27 points (each value from 8 to 15, costs 0, 1, 2, 3, 4, 5, 7, 9);
- 4d6 drop the lowest (the six stored results, each once);
- typing (3 to 18).

The first three come from SRD 5.2.1 (CC BY 4.0, in `NOTICE`).
The refusal is `failed_precondition` with the `AbilityScoresRefusal` detail (reasons `METHOD_NOT_ALLOWED`, `NOT_STANDARD_ARRAY`, `BAD_POINT_BUY`, `NO_ROLLS_STORED`, `NOT_THE_ROLLS`, `TYPED_OUT_OF_RANGE`); a malformed sheet stays `invalid_argument`, before.
The server records the method on the sheet (`FullSheet.ability_origin`: the method and, for 4d6, the six sets) and ignores the value the client sends on creation and edit.
While the sheet is the player's draft, the player's edit that changes the base scores is checked against the recorded method (`keepAbilityOrigin`).
The limit on placed points (below) holds for every edit of a player's draft that recorded how its scores were made, and refuses one only when it goes further over it than the stored sheet, in all the placed points or in the positive manual bonuses alone (`rules.GoesFurtherOverAbilityLimit`), so an item the master wrote stops no other edit and what it lifts is no room for points placed by hand.
Without `ability_method` the request comes from an app that predates the rules: while the table allows every method only the sheet's ordinary check holds; once the master switches a method off the field is mandatory.

**The server's 4d6.**
`RollAbilityScores` rolls six sets of four d6 with `platform/dice` and stores them in `character_ability_rolls` (one per player and campaign).
Calling again returns the same sets, so reloading does not roll again; `GetAbilityRolls` reads them without rolling.
The `CreateCharacter` that uses the sets deletes the row in the same transaction; a refused sheet does not spend them.
With physical dice (RN-18) the player types the six sets once (`typed_dice`, each die 1 to 6; the server drops the lowest of each set): a table that forces the app refuses typed dice, one that forces physical refuses the server's roll, and "each player chooses" accepts both.
Who rolls is the player or the pending member; the master gets `permission_denied`.

**Other creation checks.**

- The positive `extra_ability_bonuses`, plus what each item score lifts over the character's own score (`rules.PlacedAbilityPoints`), may not exceed what the race lets you place plus 2 per Ability Score Improvement reached (`rules.FreeAbilityPoints`): `EXTRA_BONUSES`.
- An Ability Score Improvement nothing paid is an open choice (`rules/abilityincrease.go`), counted in points: 2 for each class level that gives one and no feat took, paid by the positive manual bonuses less what a table race placed by hand and what such a feat wrote there. An ability with a negative manual bonus has no room for it, and a penalty therefore goes in the score, not in the manual bonus. A preview with nothing open is a sheet the save leaves with nothing open: it keeps missing whatever the saved sheet would still owe (the saved sheet cannot tell a pick from a bonus typed by hand), but for a table race's bonuses still to place, which it shows as their own choice; `CompleteCharacterChoices` refuses an increase while those are open and not in the same call (`RACE_FIRST`, "Escolha antes os bônus da raça."). A player's new sheet with an increase open is refused by `refuseChoices`, on `CreateCharacter` and `UpdateCharacter`; the master's writes, a package import, an NPC and a sheet that already had it open are not. The level-up does not ask for it.
- Hit points above level 1 follow the table rule: `HIT_POINTS_RULE`.
- **Feats are the master's in the editor** (`featguard.go`): `CreateCharacter` and `UpdateCharacter` compare the sheet's feats with the stored ones and, for anyone but the campaign's master, answer `permission_denied` when they differ.
  A player's feats come from `LevelUpCharacter` and the table's choices.
- **Multiclass prerequisites** (`multiclassguard.go`): a player's create or update is refused (`failed_precondition` with the level-up refusal, at `sheet.full.classes[i].class_key`) when a class misses a prerequisite the stored sheet did not already miss.
  The master's editor goes past it with the sheet's `multiclass_prerequisite` notice, and `PreviewCharacter` stays open so the editor shows the notice while the player types.
- An archived or switched-off table key that is new to the sheet is refused (see [Table content](characters-table-content.md#archived-and-switched-off-entries-as-new-choices)).

**`PreviewCharacter`** derives the sheet the editor is making or editing and writes nothing (no transaction; it reads through the pool).
It accepts the callers and sheets the save it previews accepts, through the same helpers (`checkCreatorKind`, `checkNewSheet`, `refuseNewChoices`): without a `character_id` it checks what `CreateCharacter` checks, with one what `UpdateCharacter` checks.
It does not refuse a skill, expertise or tool pick that no list places (`pickKeysOnly`): only the save does.
The ability method and the portrait are not checked (the save does them; neither changes the numbers).
The editor reads from the answer `hit_points_from_effects` (what `hp.max` effects add, such as Dwarven Toughness) and `spellcasting` (`cantrips_known`, `spells_known`, `prepared_max` of each casting class), so the browser copies no rule arithmetic.
A spell a subclass always prepares is marked on the sheet and does not count against `prepared_max`; `prepared_spells_counted` is the count that does.

## Equipping gear

`SetEquipped` moves one piece of the sheet's gear (`armor_key`, a `weapon_keys` entry or `equipment:shield`) in or out of `carried_keys`, the pieces carried but not equipped.
Only equipped pieces count for armor class, attacks and properties ([Rules](rules.md#carried-and-equipped-gear)).
It changes nothing else, so the RN-01 lock does not apply; a dead character is refused.
It is idempotent by state: asking for the state the piece has changes nothing.
The answer is the carried keys and the revision, not the sheet: a screen reads the sheet again. `DerivedSheet.gear` lists every piece (equipped or carried) with its Portuguese name, whether it is two-handed and the armor class the sheet would have with that piece's state flipped (`armor_class_if_toggled`, derived by the server with the flipped state; 0 when it is not previewed, as for Mage Armor); the browser never computes an armor class. A carried piece therefore never leaves the list.
Inside the transaction and before the write it asks play (`ReviewHost.EquipInCombat`) what a running combat charges ([Combat](play/combat.md#equipping-and-stowing-gear)).

## Infusions on the sheet

A record of an infusion names the character whose gear it sits on as its holder.
The live records of a holder are `rules.Build.Infusions`, read by `holderInfusions` (`infusions_load.go`).
Every read or check that derives a number an infusion changes builds with them.
They are the sheet a client reads, the preview of a sheet, the save check, the attunement count, the level-up plan, preview and apply, the combat's armor class and attacks, and Mage Armor.
A build that reads no such number builds without them.
`infusions_sites_test.go` lists every build of a sheet in the package and says which it is, so a new one has to say.
A write reads the records after it locked the character's row.
A record carries its artificer (`InfusionRecord.ArtificerID`) and a build carries its own `CharacterID`: a record whose artificer is not the build's character is not valid now, so a holder's sheet never judges another character's infusion by its own features.
`FullSheet.infusions` lists one `SheetInfusion` per live record on every read, valid or not, the oldest first (`since`, then the id).
The derivation never counts more valid records of a host than its limit at the class level.
Of the valid records the oldest give way (`since`, then the id), and each says so as not valid now: "A infusão está acima do limite.".
A record that gave way stays live and ends by no write of its own.
The attunement count and the manual bonus check read the records as the sheet does, lost prerequisites and the limit included (`readInfusions`).
Each row has the record, the infusion's name, the piece's or the object's name, whether the app computes it, whether it is valid now, the bonus it gives at the class level and what it asks of attunement.
A text only record and an object record are rows too.
The server fills the list and a save ignores it.
A host feature with the typed infusion limit shows no `resource` effect of its own in `Derived.Resources`: the live count against the limit is the one count the sheet shows.
A feature with no limit rule keeps its resource.

A save that takes a gear key off the sheet ends the live records on it with the reason `item_gone`.
The records are ended in the transaction of the save, and it is the holder's save that ends them: the artificer's own save in this version, which reads the holder's live records once and uses them for the check and for the end.
Moving a piece between equipped and carried keeps the piece listed, so its record stays.
No other writer takes a key off `armor_key`, `weapon_keys` or `shield`: equipping, the level-up, the choices, the daily choices, attunement, the XP award and the removal of a consumable leave them alone.
The campaign package brings no records.

## Infusion calls

`InfusionService` (`infusions.proto`) is mounted on `characters.Service` beside the other services.
The two reads are in `infusions_read.go`.
The three writes are in `infusions_write.go`.
The Portuguese sentences and the `InfusionBlocked` detail are in `infusions_texts.go`.
Every call needs a member of the campaign.
The artificer's owner and the master may call all five.
Another player and a stranger get `not_found`, as for any character they cannot see.
In this version the holder is the artificer.
`holder_character_id` is required, and any other id is `invalid_argument` on that field.

### Reads

`ListCharacterInfusions` answers the sheet's `SheetInfusion` rows (the same loader and order as the sheet), the known infusions, the limit and the count.
A known infusion is an option the character picked in a host feature that carries the infusion rule.
The sheet must still know it: the content has it, the feature is at its level and the prerequisite is met.
It also has no live valid record.
The known infusions come in the order of the character's choices.
The engine says "known" by reading a probe record of each pick (`knownInfusionKeys`), so the read and the writes share one rule.
A probe the limit pushes out (`InfusionStatus.OverLimit`) is still a known infusion.
Each known infusion has its name and the option's text.
It also says what the infusion goes on, whether it asks for attunement and whether the app computes it.
It lists the damage types it offers, with their Portuguese names.
`limit` and `used` come from `Derived.InfusionHosts`.
A character with two host features gets the sum of their limits and of their valid records.

`ListInfusionTargets` answers an infusion the character does not know as it answers a key that is no infusion: the empty list.
`ListInfusionTargets` has one row for each gear key of the sheet (armor, shield, weapons, equipped or carried).
`copies` says how many times the key is listed.
The reason of a row, in this order, is `WRONG_KIND`, `ALREADY_MAGICAL` and `TAKEN`.
`ALREADY_MAGICAL` is a manual bonus entry on the key, or the weapon's magical mark.
Its sentence is "Já é um item mágico (+N): a infusão pede um item comum.", and has no +N when the piece has no number.
`TAKEN` is a valid live record on the key, and the sentence names it.
A record that is not valid now does not take its piece.
An infusion that goes on any object or on a spellcasting focus has no gear row it can take, because the sheet lists no such gear.
Its gear rows are `WRONG_KIND`.
One more row has an empty `item_key`, no reason and the kind word "objeto".
That row means "another object, by name", and the player names it in `InfuseItem`.
A key that is no infusion of the content lists nothing.
The list and the writes share one knowledge check.

### Writes

All three writes run under the session funnel (`inSession`), as `SetEquipped` does.
They are pinned in `charactersSeamWriters`.
Each locks the artificer's character row first (`visibleForUpdate`) and reads the records after it.
The count against the limit is made on the rows the write changes.
A sheet that is locked by a started game session does not stop them, as it does not stop equipping.
`InfuseItem` and `MoveInfusion` refuse a dead artificer with `CharacterBlocked` `CHARACTER_DEAD`, for the owner and the master, as `SetEquipped` does.
`EndInfusion` refuses it for the owner only: the infusions of a dead artificer stay until the master ends them.
A request with a `revision` that is not the character's is `aborted`; 0 skips the check.
Each answer carries `revision`, the sheet's revision after the write, and a follow-up write may send it.
The refusals of a rule are `failed_precondition` with an `InfusionBlocked` detail.

`InfuseItem` checks, in this order:
- `INFUSION_NOT_KNOWN`: the key is not a known infusion (not picked, no host feature, the content lost it, a prerequisite lost).
- `ITEM_CHANGED`: the infusion has a live valid record, or `end_infusion_id` is not a live record the character holds.
- `invalid_argument` on `parameter`: a resistance infusion takes one of its damage types, any other takes none.
- `invalid_argument` on `object_name_pt`: a name cleaned as the app's names are (1 to 40 characters, one line, no control, hidden or bidi characters, NFC), and never together with an `item_key`.
- `ITEM_NOT_ACCEPTED`: the piece is of the wrong kind, already magical or not on the sheet, or an object is named for an infusion that takes none.
- `ITEM_ALREADY_INFUSED`: a valid live record of any infusion holds the piece, unless `end_infusion_id` names that record: the call is then a replacement.
- `invalid_argument` on `attune_now` when the infusion asks for no attunement.

A live record of the same infusion that is not valid now does not refuse the call.
It ends with `taken`, so what the list offers as known can be put on.
A record the limit pushed out is one of them.
A live record on the piece that is not valid now ends with `taken` too.
The record named in `end_infusion_id` that sits on the piece being infused ends with `replaced`, whether the limit is full or not, and the new record goes on the piece.
At the limit of the infusion's host feature (valid records of that host equal to it), one valid record ends with `replaced`.
It is the record named in `end_infusion_id`, or the oldest valid one of that host (`since`, then id).
A record the limit pushed out is not chosen by the write.
A write never pushes a valid record out with no event: the record that gives way is one that counts, and it ends with its event.
At the limit, `end_infusion_id` must name a record that counts toward the host's limit, or `ITEM_CHANGED`: ending a record over the limit frees no place.
At the limit, a piece that carries a record over the limit of the host refuses the call with `ITEM_CHANGED`, named or not.
A record over the limit exists only while its host is full (ending a valid one makes it count again), so under the limit the two rules never meet.
The record named in `end_infusion_id` that sits on the piece and is not valid for another reason (a lost prerequisite, another artificer's) is ended with `taken`, as when none is named, so the named and the unnamed call answer the same.
A named record elsewhere, under the limit, is left alone.
`end_infusion_id` is found among the records the character holds, so an id of another character or another campaign is `ITEM_CHANGED`, the answer of an id that does not exist.
A host with no limit has no room to make, and the call is `INFUSION_NOT_KNOWN`.
`ended_infusion_id` is the first record that ended.
The new record is written by the store, which makes its id in Go.
An object's `item_key` is `object:<id>`, so two objects of one name are two records.
`attune_now` attunes through `checkAttunement`, the check `SetAttunement` uses.
The owner needs the window of a rest and spends it, the master needs none, and a fourth item is refused.
A refusal of it refuses the whole call, and the transaction writes nothing.

`MoveInfusion` needs a live record of this artificer (`ITEM_CHANGED` otherwise) of an infusion the character still knows.
It checks the new item as `InfuseItem` does: `ITEM_NOT_ACCEPTED`, `ITEM_ALREADY_INFUSED` and `invalid_argument` on `object_name_pt`.
The record's `since` begins again and its attunement is cleared.
The move is derived before it is written (`moveKeepsValid`): the record on its new item with the new `since`, the records on the piece that end with it gone.
If a record that is valid now would not be valid after it, the call is `ITEM_CHANGED` and writes nothing.
That is the oldest valid record giving way at a full limit, for a record over the limit or one whose piece left the sheet.
Under the limit the same move goes through.
A move to the piece it is on changes nothing.

`EndInfusion` needs a live record of this artificer (`ITEM_CHANGED` otherwise) and ends it with `ended`.
The master may end the record of a dead artificer.
Its answer is the id and the revision.
It has no idempotency key, so a retry of an infusion that ended answers `ITEM_CHANGED`.

### Idempotency and the seam

An `idempotency_key` of `InfuseItem` or `MoveInfusion` is a UUID scoped by the campaign.
The answer is kept in `character_infusion_requests` in the same transaction, with the hash of the request.
A retry with the same request returns the first answer, even after the record ended, and writes nothing.
The same key with another request is `invalid_argument`.
The replay is checked right after the lock, before the dead, revision and infusion checks.

Every write that changes a record calls `infusionsChanged` (`infusions_write.go`).
It raises the artificer's `revision`, so an editor that holds the old one is told and an open sheet reads again.
It tells the session through `Touch`.
It is the one seam the three writes share after their change.

The seam also tells play, through `ReviewHost.InfusionChanged`, once for the whole write.
The call carries the list of what changed, in the order it happened.
The records that ended (`taken`, `replaced`) come first, then the one infused or moved.
It is one call for the write, and not one for each record.
So play writes its events in that order and tells its streams once.
A change holds ids and keys only.
These are the record, the artificer, the holder, the infusion's key, the item and why a record ended.
Play may refuse, and then the whole write rolls back.
A retry that finds its key stored calls nothing.
The sheet save does the same for the records of a piece that left the sheet (`item_gone`), in the save's own transaction.
After the call the seam tells the master and the owner of the artificer that its infusions changed.
That hint is `character_infusions_changed`, with the character's id and nothing else.
The holder is the artificer in this version, so no other character is told.

## Attunement

Two kinds of entry can be attuned: a magic item of `FullSheet.magic_items` and a +N piece of `FullSheet.item_bonuses` that names a catalog item (`ItemBonus.item_key`).
A valid infusion record that asks for attunement counts toward the maximum when it is attuned, as an attuned magic item does (`rules.AttunedCount`).
The record is a third kind of entry, listed by `entriesOf` after the magic items: its id is `infusion:<record id>`, and `SetAttunement` names it like any other.
Only a live record that names the character as holder and whose infusion asks for attunement is an entry.
A record whose infusion asks none, an ended record, a record of another holder and an id that names no record are unknown entries: `invalid_argument` on `entry_id`.
The window and the limit of three are the ones of every entry, and the count loads the records.
The record's `attuned` is written through the store in the transaction of the sheet's write, so the revision moves and the reply lists the record attuned.
A `SheetMagicItem` has a key, `attuned`, an `id`, and, filled by the server on every read, `requires_attunement`, `restriction_pt`, `restriction`, `same_item_attuned` and `name_pt`.
At most 20 magic items; two copies of one item are two entries.
The entry id is unique on the sheet: a magic item's is `m<n>`, given by the server to a new entry and kept on every save, and a +N piece's is `bonus:<key>`.
`SetAttunement` names the entry by it.
A save never changes `attuned`: `keepAttunement` takes the stored state for an entry whose id and key it already has, and a new entry starts unattuned; only `SetAttunement` changes it.
A +N piece that names a catalog item takes `requires_attunement` from the catalog and ignores the client's flag; without one the flag is the stored one; the item must be no family and its category must fit the piece.
The sheet lock holds the list, the keys, the bonuses and the catalog item, not the state.
`SetAttunement` locks the character row, then reads and spends the window in the same transaction, so two requests on one window cannot both pass.
The window is `character_vitals.attunement_open` (`CharacterVitals.attunement_open`): a short or a long rest sets it (`TakeRest`, no revision moves), and the owner's attune or end clears it.
The master needs no window, and a dead character's owner has none.
The checks run in this order: stale revision, the window (owner only), the limit of three (`ATTUNEMENT_LIMIT`), one copy of an item (`ATTUNEMENT_SAME_ITEM`), the restriction (owner only, `ATTUNEMENT_RESTRICTED`).
Ending an attunement is checked for the window only.
The restrictions of the SRD catalog are a closed table in `rules/attunement.go` (classes, spellcaster, dwarf, good or evil alignment, outdoors at night), checked when the catalog loads so that every restriction has a matcher.
The server says each restriction in Portuguese ("Só para um conjurador") and whether the character meets it (met, not met, or unknown when the sheet cannot say); the client never matches one.
A restriction the sheet does not meet, or cannot decide, is for the master only; the master's override is logged (`character.attuned`) with who attuned.
Removing an attuned entry from the sheet ends its attunement with it.
A character that is dead keeps its attunements until the master ends them.
Another player never reaches the character: `not_found`, as for `SetEquipped`, and never reads the magic items or their state.
The app leaves out the automatic end of an attunement (distance, another attuner, death): the master ends it by hand.
The charges of an item come from the catalog (`rules.ItemCharges`) and what an entry spent from `character_item_charges`, one row for each entry id (see [Characters data](../data/characters.md#character_item_charges)).
`SheetMagicItem` carries `charges_max`, `charges_left` and `lost`.
The server fills them on every read and ignores them on a save.
An item with no charges reads 0 and 0.
An item whose charges the SRD rolls reads `charges_left` -1 until the master sets them, which writes its row.
`lost` is `ItemLoss`: gone, a plain item or partly magic.
A save that removes an entry deletes its row in the same transaction, so a new entry that takes the freed id starts full.
The counts are read only where the sheet is: the player of the character and the master.
`last_roll_pending` says the last charge went from an item that rolls a d20 and the roll waits.
It is read and ignored on a save like the other fields.
`recharge` (`ItemRecharge`) is the catalog's rule for the item, filled on the same read for the same readers.
It carries when the charges return, the dice of what returns and of a rolled start, what the last charge does, how the item is lost and the dice a natural 20 gives back.
The dice are text such as `1d6+1`, and an item the catalog gives no charges has no `recharge`.
The charge keeper (`itemchargeskeeper.go`) is what play calls inside its own transaction.
Its methods are `SpendItemCharges`, `ResolveLastCharge`, `SetItemCharges` and `RestoreDawn`.
Each locks the character's row, asks nothing of the caller (play authorizes first) and takes and returns proto values.
Spending the last charge loses the item at once when the catalog says so.
When the catalog says d20 instead, the item waits for the roll.
`ResolveLastCharge` settles that roll.
A 1 loses the item, and a 20 regains the dice play rolled, cut to the maximum.
`SetItemCharges` is the master's correction.
It also sets the count of an item that rolls its start, ends a pending roll and writes or deletes the row.
`RestoreDawn` (`dawn.go`) is the dawn of every character of the campaign: it locks each character that has a row, in the order of their ids, and gives each item its recharge as the catalog says (the rules are in [Item charges](play/item-charges.md#the-dawn)).
It takes the dice from the caller (`link.DawnRoll`), so the module never holds the table's dice, and returns the items that regained charges.
A campaign package carries the rows of `character_item_charges` and the pieces of `character_ammunition` with the character ([Campaign package](campaign-package.md)).
Ammunition is `character_ammunition` (see [Characters data](../data/characters.md#character_ammunition)).
`FullSheet.ammunition` lists every counted kind, also one at 0.
A kind is counted once it has a row.
It is filled on a read and ignored on a save.
`SetAmmunition`, `SpendAmmunition`, `AmmunitionLeft` and `RecoverAmmunition` are the keeper's methods for it.
They ask nothing of the caller either.
`SpendAmmunition` and `SetAmmunition` refuse a key that is no kind of ammunition with `invalid_argument`.
`AmmunitionLeft` returns the pieces and whether the kind is counted, and a kind with no row is not counted.
`AmmunitionLeft` takes the campaign, so a character of another campaign is `not_found`.
`SpendAmmunition` locks the kind's row and starts the count over when the combat is another.
It returns `counted` false without writing for a kind with no row.
It returns `ErrNoAmmunition` without writing when a counted kind has no piece left, so two shots at the last piece fire once.
`RecoverAmmunition` returns half (rounded down) of what a combat spent, once.
It returns `ErrAmmunitionRecovered` when it was done and `ErrNothingToRecover` when nothing was fired.
`ContentService.ListMagicItems` lists the items the picker offers: items and families with their variants, never the +N armor and weapon families, found by name, in pages like `ListSpells`.

## Preparing spells

`SetPreparedSpells` (`prepared.go`) changes only `prepared_spell_keys`, on a locked sheet too, for a full sheet with a class that prepares (a `Spellcasting` with a limit).
It runs under play's funnel (`InSession`): the session's row first, then the character's.
The window is `character_vitals.prepare_open` (`CharacterVitals.prepare_open`): a long rest sets it for a character whose class prepares (`TakeRest`, no revision moves), and the owner's save clears it, also a save of the same list. A return to the reserve clears it too, and a sheet with no class that prepares reads it as closed.
The master needs no window and spends none.
The page offers each class that prepares the list `ListContent` has; only for a table subclass does it also read `ListSpells` (the class's key, or a table third caster's subclass's, with `character_id`), where a subclass's expanded list is.
`Character.can_prepare_spells` says whether the caller may call it now.
The checks run in this order: the request's shape, `not_found`, a stale revision (`aborted`), a basic sheet or no class that prepares, a dead character, for the owner a combat (`PREPARE_IN_COMBAT`) and the window (`PREPARE_NEEDS_LONG_REST`), then the list (the content's archived entries, then the issues of the derived sheet).
A change moves the sheet's revision, sends `vitals_changed` to the master and the character's player, and, with a session open, writes the session event `character_spells_prepared` with the character and how many spells came in and went out, no spell name.
No call reads that event, and it closes no undo chain.

## Class and race choices

The questions and their rules are `rules`' (see [Class and race choices](rules.md#class-and-race-choices)); `choices.go` checks who may ask, turns the answer into messages and writes the picks of a sheet that is locked for the player.

| RPC | What it does |
| --- | --- |
| `PreviewChoices` | The groups, counts, spell sources (patron and Magical Secrets lists), the skills the sheet's sources allow and the skills expertise may go on, and refusals for a draft or a locked sheet. Read-only; the draft's overlay is made by `sheetForChoices`. The increase's `picks` are laid over the sheet by the function the save uses. In the pending-member allowlist, because a pending member edits their own draft. |
| `CompleteCharacterChoices` | A locked sheet's missing picks (`ChoicePick`), judged by the same engine; changes nothing else (RN-01). Guarded by the sheet's revision, not by a key: the call names the `expected_revision` it read, and a call whose revision is no longer the sheet's is refused as stale, a repeat of a call that succeeded included (the revision moved). One transaction, writes the session event `character_choices_completed`. Runs under play's funnel (`InSession`): the session's row first, one number for the write. |
| `GetCampaignOpenChoices` | For the master: the characters with open choices (`OpenChoicesCharacter`). |

`CharacterSummary.pending_choice_count` feeds the tag on the campaign.
A sheet created before choices existed is never rewritten, only counted.
`ListCharacters` also gives the master, for each living player character whose sheet is not locked yet, the choices still open (`open_choices`: skills, cantrips, spells known and prepared, Expertise, tools, languages and Ability Score Improvements, from `Derived.OpenChoices`; Expertise, tools and languages are counted by `checkExpertiseCount` and `checkProficiencyPicks` against the picks the class, the race's traits and the background give, with the picks of the "Escolhas" step and the sheet's free-text tool and language lists as what was picked, and each also raises an issue `missing` on its field: the expertise field, or `full.feature_choice_keys` for the tools and languages), which the "Sessão" card shows before a session starts.

## Approving or refusing the character

The character created by a pending member is born `CHARACTER_STATE_PENDING` (RN-15, MR-024).
The player edits sheet and backstory while waiting; the session does not lock it and it does not die.
The master sees it in "Esperando aprovação" in the campaign's "Personagens" section, opens the sheet and decides:

- **`ApproveCharacter`**: the character becomes a draft (it locks at the next session) and the player's membership becomes active.
  Approving again, or approving a character that never waited, changes nothing.
- **`RejectCharacter`**: the character is deleted, with the backstory and master notes, and the pending membership too.
  The player no longer sees the campaign and needs a new invite.
  For a character that is not pending: `failed_precondition` (`NOT_PENDING`).
- **`RequestCharacterChanges`** ("Pedir ajustes"): the character stays pending and gets a row in `character_reviews` with the master's reason (1 to 500 characters, required).
  The invite and the pending membership stay; the master can still approve or reject.
  Asking again replaces the reason and the time.
- **`ResubmitCharacter`** ("Enviar de novo"): only the owner, only while a request is open (`NO_CHANGES_REQUESTED` otherwise); the review becomes `REVIEW_RESUBMITTED` and the reason stays for the master's history.

The review calls carry an `idempotency_key` scoped to the campaign and the caller; the last key and the hash of its request are kept on the review row, so a retry returns what the first call did and tells the stream nothing, and the same key with another request is `invalid_argument`.
The reason is the master's text about a player: `Character.review` reaches only the master and the owner, a list carries the status alone (`review_status`), and the log line has only its length.
The streams get the contentless hints `character_changes_requested` and `character_resubmitted`, for the master and the owner (`ReviewHost`, implemented by `play`).

Approving and rejecting touch two tables of two modules in one transaction: `characters` changes the character and asks `campaigns` to change the membership through `PendingMembers` (`ActivatePendingMember`, `DeletePendingMember`).
Both lock the character row first (`SELECT ...
FOR UPDATE`), so an approval and a refusal at once happen one after the other: the second finds the character already active (the refusal gets `failed_precondition`) or already deleted (the approval gets `not_found`), never half of each.

```mermaid
sequenceDiagram
    participant M as Master
    participant C as characters
    participant K as campaigns
    participant DB as CockroachDB
    M->>C: ApproveCharacter or RejectCharacter
    C->>C: authz, master only
    C->>DB: BEGIN
    C->>DB: locks the character, FOR UPDATE
    alt approve
        C->>DB: status pending becomes active
        C->>K: ActivatePendingMember(tx, campaign, player)
        K->>DB: membership pending becomes active
    else refuse
        C->>DB: deletes the pending character
        C->>K: DeletePendingMember(tx, campaign, player)
        K->>DB: deletes the pending membership
    end
    C->>DB: COMMIT
    C-->>M: the approved character, or nothing
```

## Reserved characters and claim links

A reserved character (MR-049) is a player character with no owner that the master made (`CreateCharacter` with `for_player`) or imported with the campaign's package, for a player to take.
It is `characters.reserved = true` with a null `player_user_id`.
`characters.claimed_at` says a player took it through a link and keeps it while they own it, so the master can give it back (`ReturnCharacterToReserve`).
The calls are in `claims.go`.

The master's link is `https://<app>/claim#t=<token>`, built like an invite's: 32 random bytes from `platform/secret`, only the SHA-256 stored (`claim_links.token_hash`), the token returned once by `CreateClaimLink`, in the URL fragment so no server, log or `Referer` sees it.

- **One live link per reserved character.** A new link revokes the old one in the same transaction, and a partial unique index (`claim_links_one_live_per_character`) holds it even when two calls race.
  The validity is 1, 7 or 30 days (7 by default), fixed when the link is made; the link works once.
  A link has no idempotency key, like an invite: its secret exists only in the response.
- **A person, not a count.** `ClaimCharacter` makes the signed-in person a player of the campaign (`PendingMembers.JoinAsPlayer`, no approval step) and the owner of the character in one transaction.
  The character's revision does not change.
- **RN-03 is the one specific refusal.** A person with a living character in the campaign gets `LIVING_CHARACTER_EXISTS` naming it; the unique index `characters_one_living_player_character` settles two claims racing for the same person.
  The master opening their own link gets `CLAIM_OWN_LINK`.
- **Every other failure is one answer.** A link never made, expired, used, revoked, whose character was deleted or already claimed, or a claim that lost a race, is the same `not_found` with the same sentence and no detail, from `PreviewClaim` and `ClaimCharacter`.
- **Locks in one order.** `ClaimCharacter` finds the link, locks the character, then the link; `RevokeClaimLink` locks the character, then the link.
  They never wait for each other in a circle, and the second of a claim and a revoke sees the first's result.
  A revoke that loses to a claim answers `CLAIM_LINK_USED` with the player's display name.
- **Rate limits.** `PreviewClaim` and `ClaimCharacter` spend a try of the person (burst 20, then one every 3 s) and of the client address (burst 60, then one a second; the address as in `platform/ratelimit.ClientKey`, see `TRUSTED_PROXY_HOPS`), on top of the general limits: `resource_exhausted` with `Retry-After`.
  Neither the token nor its hash goes to the log.
- **`ReturnCharacterToReserve`** gives a claimed, active character back to the reserve; refused with `NOT_CLAIMED`, or `CHARACTER_IN_COMBAT` while it fights. **`DeleteReservedCharacter`** deletes it with its link, story and notes (cascade).

**Signing in with the link never claims.**
Opened signed out, `/claim#t=<token>` shows one page whatever the link: what a claim link is and "Entrar com Google", with nothing about the campaign or the character.
"Entrar com Google" posts `POST /auth/login` with `return_to=/claim`, `intent=character_claim` and `intent_payload=<token>`.
The sign-in intent handler (`Service.ClaimIntent`, `ClaimIntentKind`) only checks the token's format and keeps its SHA-256; after the session exists it writes the hash to `claim_sign_ins` for the person for 10 minutes and sends the browser to `/claim`.
Back on `/claim` there is no secret in the address, so the page calls `PreviewClaim` with an empty token, which means "the link this person signed in with"; the card appears only now.
Only a click on "Assumir este personagem" calls `ClaimCharacter`.
A claim forgets the kept link only when it is the one claimed, so a person who holds two links, of two campaigns, can take both.
The sign-in mechanics are in the identity module's documentation.

**What no player sees (RN-10).**
A reserved character has no owner, so the rule "a player reads only their own characters" already hides it from the list and from `GetCharacter`.
The queries that list the party leave it out with `NOT reserved` (vitals, combat party, map characters, party vision), so it is no combatant, no map token, no vision and no XP share; `LockSheets` skips it, so it locks with the first session after it is claimed.
`MarkCharacterDead` and `SetStoryEditing` refuse it (`RESERVED`).
The `leaktest` matrix has the reserved character's name, story and ID and its link's token as canaries.

## Leveling up

The player levels up from the locked sheet, only while `can_level_up` is true (RN-01, RN-12).
The module does the part that needs the database; what a level gives and what the sheet may change is [rules'](rules-level-up.md).

- **`GetLevelUpOptions`** (read): the class's `LevelUpOptions` (the first class if `class_key` is empty) with Portuguese names, the campaign's `dice_rule` and the die the server already rolled (`kept_hit_point_roll`).
  For the master and the owner.
  `skill_choices` and `expertise_choices` are what the sheet after the level may pick beyond what the sheet before holds or allows.
  `skill_sources` lists the sources the level adds picks to, with the count it adds; a skill the sheet has from any source shows as `already_have`.
  `skills_allowed` and `expertise_allowed` are the keys a new pick may take in the sheet after the level (with the new class for a multiclass; each `LevelUpSubclass` carries its own).
  For skills, offered and accepted are the same set.
  A class added by multiclassing gives one skill from its own row, without the skills the sheet has (`MulticlassPick.openSkills`, read by the list and by `checkMulticlassSkills`); the picks made at earlier levels stay where they are.
  At the other levels the lists start from the ones `PreviewChoices` answers and drop the skills the sheet has from race or background, the keys it holds and the lists its held picks use up (`LevelPickKeys`).
  For expertise, being on the list is necessary and the proficiency decides: it is listed only on skills the sheet is proficient in or the level gives.
- **`PreviewLevelUp`** (read): the derived sheet of afterwards with the choices applied, and the first refusal if any (`LevelUpRefusal`, as data, not as an error).
  The web has no rules engine, so the server does the arithmetic, including the new maximum of prepared spells.
  A choice refused as archived or switched off returns no `after`, so a player guessing a key does not read its features.
  It stores nothing.
  It carries `multiclass_summary` when the sheet has more than one class after the level.
- **`RollLevelUpHitPoints`**: the server rolls the class's hit die with `platform/dice` and stores it in `character_level_up_rolls`, per character and level.
  Calling again returns the same roll (`already_rolled`); asking for another class is refused (`HIT_POINT_ROLL_OTHER_CLASS`).
  A campaign that forces physical dice refuses it.
  Owner only.
- **`LevelUpCharacter`**: receives the revision and the choices, builds the new sheet from the stored one (the client never sends a sheet), runs `rules.Validate` (`invalid_argument` for what is malformed) and `rules.CheckLevelUp` (`failed_precondition` with the `LevelUpRefusal` detail), and in one transaction stores the sheet (revision checked, `aborted` if stale), the record in `character_level_ups`, and deletes the used die.
  The order of refusals: dead or pending character, stale revision, "cannot level up", a stored sheet that no longer passes today's rules (`SHEET_NEEDS_MASTER`: no choice fixes it, the master corrects it in the editor), die, rules.
  It has no idempotency key: a retry is a stale revision, never a second level.
  Owner only; the master keeps the editor.
- **`ListLevelUps`** (read): the master's "O que mudou": the campaign's or a character's level-ups, newest first, in pages (`page_size` 1 to 50, opaque `page_token`), each with the player, the class, the levels before and after, the choices and the Portuguese names.
  The master is told through the stream and reads the list, with no approval or veto.

**Dice and RN-18.**
The campaign's rule comes from `campaigns` through `DiceRules`: `FORCED_PHYSICAL` refuses the app's die, `FORCED_IN_APP` refuses the typed number, and with "each player chooses" each roll's applies.
The typed die is a number from 1 up to the class's die.

**Hit points and the table rule (RN-24).**
`TableRules.HitPoints`, read with the content in the transaction, says which method holds, in both calls: with "roll", the average is refused; with "the average", every die is refused.
`GetLevelUpOptions` says which holds in `hit_points_rule` (`PLAYER_CHOOSES`, `ROLL_ONLY`, `AVERAGE_ONLY`), apart from `dice_rule`, which says where to roll.
A method the rule does not accept is the `HIT_POINTS_RULE` refusal (field `choices.hit_points.method`); a `PreviewLevelUp` without a method has not chosen yet and is not refused.
A die stored before the rule changed stays stored; the rule applies at leveling time.

**Live.**
Level-up reuses the contentless `xp_changed` notice (stream field 14), which already means "read the XP and levels again": `characters` calls `PublishXPChanged` through `Live`.
It also calls `PublishVitalsChanged`, since the maximum and current hit points changed: `play` sends the same `vitals_changed` the master's correction sends, to the master and the player of the character only (RN-10).
Nothing needs to clear `can_level_up`: it comes from the sheet's XP and the milestone mark, and the sheet's level changed.

## Death and revival

`MarkCharacterDead` (master, player characters) sets the status `dead`; it is idempotent, keeps the first `died_at` and does not change the revision.
The character is never deleted, and the player may now create a new one.
`ReviveCharacter` (`revive.go`) brings a dead character back: status active, the sheet's lock as it was, 1 hit point, no death save counted; it spends nothing and has no time limit.
`ReviveDead` serves the Revivify spell for `play` with the same function.
A player with another living character blocks it (RN-03), and a combat that is not over takes the character back to its place in the order.

## NPC from a creature

`CharacterService.CreateNpcFromCreature` (`npcfromcreature.go`; "Criar NPC", MR-042) makes a named NPC with a basic sheet from the SRD stat block.
Master only; the kind is `MINION` (the default) or `STORY`, since the full sheet of `ENEMY` and `BOSS` asks for class and race, which a creature lacks.

- The sheet is built from `Content.CreatureByKey` and `MonsterDerived` and passes through the same checks as a typed basic sheet (`cleanBasicSheet`): armor class, average hit points, speed (the walking one, or the largest), initiative (the Dexterity modifier), size, CR, XP, the abilities and up to three weapon or spell attacks with the bonus, the reach or range, the long range of a ranged one and the first damage.
- `BasicAttack` holds a single damage: the other parts go in the description ("Mordida: +2d6 fogo."); the save and other effects stay in the SRD sheet; an attack without damage or with a die the sheet lacks is left out.
  The combat reads an attack that was left out, and one past the third, from the stat block ([Combat](play/combat.md)).
- The description also carries, for the master, the Multiattack count in words and the creature's Spellcasting or Innate Spellcasting in Portuguese (`npcspellcasting.go`: ability, DC, attack bonus, and the spells by level with their slots, cut to 1,500 characters): for the master to read; the NPC's own spells in combat come from `rules.Content.MonsterCaster` (see `play/creatures.md`), not from this text.
- Attack names come out in Portuguese (`attack:<name>`), plus `monster_key`, the link to the creature.
  Both are server-only: `checkSheet` zeroes them on input and `UpdateCharacter` keeps the saved ones (`keepCreatureLink`).
- It is a copy: the numbers do not follow the creature afterwards.
  Like every NPC it belongs to the master and its token on a map is born hidden (RN-04, RN-10).
- `Creature.npc_attack_names` is filled by `GetCreature` with the same function, so the dialog and the sheet never differ.

The monsters of "Pôr no combate" use the same sheet: for each creature put in a combat, the module keeps one NPC marked `combat_only` (`combatmonsters.go`), so the master's list never shows it, and `play` makes the combatant a copy of it.

## Content service

`ContentService` is served here because the catalogue is built from the campaign's `ContentSource`, and ADR-0018 places table content in `characters`.

| RPC | What it does |
| --- | --- |
| `ListContent` | The campaign catalogue: the SRD plus the table, with `content_version` and `table_revision`. Built once per content (`catalogFor`). With `character_id` it also returns the entries that sheet uses even if archived or switched off, only for the sheet's owner (a pending member included) or the master; another sheet, an NPC or a basic sheet is `not_found`. It also carries the skills each race, subrace and background gives (`skill_keys`) and the XP that reaches each level (`level_xp`). Each casting class carries `max_spell_level_by_level` (from `rules.MaxSpellLevelFromSlots`). |
| `GetSpellDetails` | Everything the SRD says about one spell, see [Combat engine](rules-combat.md#spell-details). Same access as `ListContent`, pending included; an unknown or hidden key is `not_found`. |
| `ListSpells` | The "Magias" page, see [Table content](characters-table-content.md#spell-targets-and-the-magias-page). |
| `ListCreatures`, `GetCreature` | The bestiary (see [Creatures](rules-creatures-items.md#creatures)): filters, order by Portuguese name, pages of 1 to 400 (50 by default) with an opaque `page_token` valid only for the same filters. Creatures are public rules but only an active member asks; the pending member gets `not_found`. Each `CreatureSummary` carries armor class and average hit points, so a bestiary row comes from one call. `DerivedSheet` carries the speeds, `save_actions` and, on `Attack`, `notes`; `Sense` carries `sense` ("darkvision"...). |
| `ListTrapPresets`, `ListLightPresets` | The presets, the severity table and the damage per level for the master's map form. Public rules, active members only. |

The points without a campaign stay on the plain SRD (`Config.SRD`): the condition names, the skills of a scene and the presets, which no table changes.

## What other modules read from this one

`Service` implements the interfaces other modules declare.
Each method takes the caller's transaction and runs after the other module's own authorization; none carries the master's notes (RN-11).

| Interface (module) | What `characters` provides |
| --- | --- |
| `SheetLocker` (play) | `LockSheets` at the start of a session. |
| `VitalsKeeper` (play) | `ListVitals`, `GetVitals`, `AdjustVitals` and the lasting effects' writes (`SetHitPointsMaxBonus`, `SetExhaustion`, `SetEffectArmor`); see [Vitals and rests](#vitals-and-rests). |
| `CombatRoster` (play) | The combatants (`CombatParty`, `CombatCharacters`, `SessionCharacters`), their turn options and sheet numbers (`combatturn.go`), spells as cast (`combatspells.go`), reactions (`combatreactions.go`), features read while rolling (`combattraits.go`), scene checks (`combatscene.go`), casting outside combat (`castingoutside.go`), the dead for Revivify (`dead.go`), the monsters of a combat, and the character's creatures (`charactercreatures_roster.go`). |
| `Party` (progression) | `Party`, `Names`, `AddExperience` (`progress.go`): the sheet's XP belongs to the sheet's owner. |
| `CharacterDirectory` (maps) | The characters that may stand on a map (`MapCharacters`), NPC portraits (`NpcPortraits`), party levels for the treasure generator (`PartyTotalLevels`), party vision (`PartyVision`), a creature's map tokens. |
| Campaign package (campaigns) | The table content, NPCs, creatures, notes and reserved player characters of the campaign package (`package.go`, `package_players.go`), checked by the same calls that make them by hand. |

## Temporary states

The states a table feature defines (a stance, a form) that are on for a character are `characters.active_states`, a JSON list of `{key, rounds_left}` in the order they began.
It is a column of the character, not of the vitals, because the sheet's numbers depend on it: every `Derive` of the sheet (`derive`, `maxima`, the combat sheet) passes the keys as `Build.ActiveStates`, and the vitals view and its revision follow the column.
`SetActiveStates` (the `VitalsKeeper` the combat calls) replaces the list and checks that every key is a state the sheet defines; a key the content does not define is dropped on the next write and ignored on read.
A short rest ends the states that say `short_rest`, a long rest the ones that say `short_rest` or `long_rest`; reaching 0 hit points ends the ones that say `incapacitated`; `AdjustVitals` with `end_states` ends the keys it names. The characters module only drops them; in a combat, play writes the combatant's numbers again and the state lines for what ended (outside a combat there is no combat log, so no line).
Starting and counting down are the combat's ([Lasting effects](play/lasting-effects.md#table-states)).

## Vitals and rests

A player character's current and temporary hit points, spell slots used, pact slots used, hit dice used by die size and class resources used last from one session to the next (RN-02; table `character_vitals`).
The maximums are never stored: they come from `rules.Derive`, and the stored values are clamped to them on every read.
A character without a row is fresh: full hit points, nothing used.
The messages are `play`'s (`playv1.CharacterVitals`); this package imports `play`'s generated types, never package `play`.

- **`AdjustVitals`** is the master's correction, one value of the request at a time, each checked against its maximum (`vitals_change.go`).
  `SetHitPointsMaxBonus`, `SetExhaustion` and `SetEffectArmor` are the lasting effects' writes.
  Temporary hit points are capped at 999 only to keep typos out.
- **Hit dice** are stored by die size (`hit_dice_used_by_die`, a JSON object); a row written before sizes were kept has a count with no sizes, read as the largest dice spent first, so an old character never gets more healing than the old count allowed.
- **Rests** (`rests.go`): `PreviewRest` and `TakeRest` plan what a short or long rest gives back (resources by recharge, pact slots, spell slots and the slots Flexible Casting made, the end of temporary hit points and Aid, hit dice by the player's choice), with the arithmetic from [rules](rules.md#rests-and-class-resources).
  A long rest gives nothing to a character at 0 hit points.
  The recharge is `rules.RestRecovery` (all, one use or none) and the character's `on_event` rest hooks run last (`restHooks`, from `vitalsMax.hooks`); `CombatSheet` hands play the feature actions with their cost and result and the hooks of the death save and of the drop to 0 (`link.Sheet.Hooks`).
  `SpendHitDie`, `SongOfRest`, `CreateSpellSlot` and `ConvertSpellSlot` (Flexible Casting, with their undo) and `UseSlotRecovery` (Arcane and Natural Recovery) change the numbers; `play` decides who may ask and when and writes the history.
- **Wild Shape and the familiar's eyes** (`wildshape.go`): the form is part of the vitals for the API (`CharacterVitals.wild_shape`) and lives in `character_wild_shapes`; this file is the one place that reads it back into the character's numbers (`rules.WildShapeDerived` does the arithmetic).
  `AssumeWildShape`, `SetWildShape`, `FamiliarOf`, `SetFamiliarSight` and `MapCreatures` serve `play`; `ListWildShapeForms` is the player's read of the beasts allowed now.
- **The character's creatures** (`charactercreatures.go`, MR-037): the familiar, the animals and undead a spell summoned, the creatures the master gave.
  A creature belongs to a player's character, lasts from one session to the next until dismissed, and a character has at most 40 at a time.
  The RPCs are `ListCharacterCreatures`, `GetSummonOptions`, `GiveCreature`, `RenameCreature`, `DismissCreature` and `AdjustCreatureHitPoints`; `charactercreatures_roster.go` serves `play` (recording a cast, joining a combat, concentration ending, hit points written back).
  The rules say what a spell may summon; this module reads and copies.

The play-side rules of these flows (who may rest, the history, the combat) are in the [play module](play/README.md).
