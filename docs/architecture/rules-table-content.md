# Rules module: table content (`Content.With`)

The content a master registers enters the engine as a layer over the SRD (MR-025, RN-23, ADR-0018): `(*Content).With(Overlay)` returns a new `*Content`, the SRD plus the table's entries, and never changes what it received.
`rules` stays pure; who stores the entries is [Characters](characters-table-content.md), and the editors are in the web app.
The code is in `rules/overlay*.go`.
For the engine around it see [Rules module](rules.md).

## The overlay

| Piece | What it does |
| --- | --- |
| `Overlay` | The revision, the keys switched off, the entries of ten kinds (`TableClass`, `TableSubclass`, `TableRace`, `TableSubrace`, `TableBackground`, `TableSpell`, `TableFeat`, `TableOption`, `TableClassFeature`, `TableCreature`) and `Strict`, the keys being written now. Each entry starts with a `TableEntry` (key, Portuguese name, `Archived`, the revision and date of its last change) and carries the features (`TableFeature`: key, name, text, effects). The fields follow what the editors fill in, so the protos map one to one. |
| Keys | Every table key is `<kind>:<name>@mesa`, the name 1 to 60 characters of `[a-z0-9-]`; a feature's key starts `feature:`, `trait:` or `background-feature:`. `With` refuses a key without `@mesa`, of another kind, malformed or already taken (even by another entry's feature). Because the prefix is the SRD's, every place that decides by prefix works for table keys. |
| Reserved words | `With` refuses (`reserved_key`) a key, of an entry or a feature, with `magical-secrets`, `wild-shape` or `ability-score-improvement` in the name, or ending in `-spellcasting`, because the engine, `play` and the web react to those words in SRD keys. The keys the engine writes carry the kind (`feature:class-<name>-spellcasting@mesa`, `feature:subclass-<name>-spellcasting@mesa`, `feature:class-<name>-ability-score-improvement-<n>@mesa`), so a class and a subclass of the same name never collide. |
| Copy-on-write | The SRD is a singleton many requests read at once. `With` copies (shallowly) only the maps it changes, adds the entries, rebuilds the indexes and the catalogue, and leaves the values shared. A table subclass of an SRD class enters a copy of the class with the new subclass list; the same for a race's subraces. Two contents made from the same SRD do not see each other, and a `Content` that already has a table layer does not accept another. |
| Same loaders | Formulas go through the usual compiler (`classLevel("cavaleiro-runico@mesa")` works) and effects through the SRD's `compileEffect`; a repeated formula is compiled once per `With`. |
| Archived | An `Archived` entry keeps holding everywhere (`Derive`, `Validate`, names, level-up); the catalogue marks it. Refusing an archived key as a new choice needs the earlier sheet, so it belongs to the server: `Content.ArchivedKeys(build)` lists the archived keys a sheet uses and `TableKeys(build)` the `@mesa` keys. |
| Switched off | `Overlay.Off` carries the keys the master switched off for players. See [Switches](#switches-and-hidden-keys). |
| Missing key | A sheet that cites an `@mesa` key the content lacks opens with an `unknown_key` `Issue`; nothing panics. `Validate` refuses it like any unknown key. |
| Version | `srd51@<commit>+fx.<n>+mesa.<revision>`. The SRD part does not change; the revision is per campaign, so a content cache is indexed by campaign and version, never the version alone. |
| Errors | `*OverlayError{Key, Field, Reason, Message}`. `Field` is the path in the entry as the caller sent it (`classes[2].levels[4].features[0].effects[1].formula`); `With` sorts entries by key so the result does not depend on order, but the indexes are the caller's. `Reason` is a stable code: `limit`, `bad_key`, `duplicate_key`, `reserved_key`, `bad_name`, `bad_text`, `dangling_reference`, `forbidden_effect`, `bad_formula`, `bad_table`, `bad_casting`, `bad_value`, `overlay`. The server turns each into a field violation and the web into Portuguese. `OverlayError.More` carries the rest of an entry's violations, so a class reports every one at once. |

## Limits

All checked in the first pass, before anything compiles; the error names the limit.

| What | Limit |
| --- | --- |
| Entries (of the ten kinds; features do not count) | 1,000 (`MaxOverlayEntries`) |
| Features | 60 per class and 60 per subclass, counted apart (`MaxTableFeatures`); the features the engine writes do not count |
| Traits | 60 per race and per subrace (`MaxTraits`) |
| Options in a feature's option list | 60 (`MaxFeatureOptions`) |
| Effects | 20 per feature (`MaxFeatureEffects`); 6,000 in the set, the effects the engine writes included (`MaxOverlayEffects`) |
| Distinct formulas | 500 in the set, and 100 KiB of their text added up; a repeated one counts once (`MaxOverlayFormulas`, `MaxOverlayFormulaBytes`) |
| One formula | 1,024 bytes and 256 nodes (`formula.MaxSourceBytes`, `formula.MaxNodes`) |
| Items in a list of an effect | 20 |
| `choice` count | 1 to 18 (`MaxChoiceCount`) |
| Name | 80 characters; a name over it is `bad_name` |
| Text | 4,000 characters a paragraph (`bad_text`), 50 paragraphs (`limit`) |

The 64 KiB per entry is a storage limit, checked by the server.
Without these budgets, hundreds of classes of 60 features of 20 effects each cost seconds and gigabytes.
The ADR-0018 budget for a realistic content of 300 entries is about 25 ms and 4 MB per `With` (18.6 ms and 4.7 MB measured); a table of 1,000 entries takes 27 ms and 11.2 MB, and one with 6,000 effects 61 ms and 35.9 MB (92 ms and 52.7 MB with 480 distinct formulas), a content keeping 5 to 15 MB.
The numbers, the machine and the commands (`BenchmarkWithEntries`, `BenchmarkWithEffects`, `TestWithMemoryByEntries`, `TestWithMemoryByEffects`) are in [Performance](../performance.md#table-content-at-its-limits).
Cache and memory limits of the live source are in [Characters](characters-table-content.md#the-live-source).

## The closed menu of effects

A table feature has effects of these types only; anything else is `forbidden_effect`.

| Type | Notes |
| --- | --- |
| `modifier`, `proficiency`, `sense`, `roll_mode`, `extra_attack`, `note` | As in [Effects](rules.md#effects). A `modifier` on `score.<ability>` is an `add` with a `cap` from 20 to 30 (`MaxNormalScore` to `MaxScore`), and no other modifier has a cap. A score above its cap stays as it is. |
| `proficiency` with `only_proficient` | A switch of the effect with level `expertise` on a skill (`skill:*` is every skill): the skill is doubled only where the character already has its proficiency from another source when the sheet is worked out (the race, the background, the sheet's picks or another feature), never from the effect itself or from another `only_proficient` effect. Without the switch the effect doubles the skill, proficient or not. Any other level, a target that is not a skill and any other effect type but `power_attack` refuse it at `.only_proficient` (`bad_value`); [Power attack](#power-attack) reads it on its own terms. It is a `yes_no` field of the proficiency type in the effect menu. |
| `proficiency` with `duration` | `duration: "short_rest"` makes a fixed proficiency last until the next short rest: a short rest spends it (the sheet's `short_rested` mark, set only by a rest on a sheet that has one) and a long rest gives it back. A long-rest duration on a fixed proficiency is refused (it would be "always"). SRD 5.1, Resting. |
| `choice` (skill or tool) with `daily_choice` | The player picks the skill or tool again after each rest of `duration` (`short_rest` or `long_rest`, required, `count` 1). The pick (`FullSheet.daily_picks`) is written by `SetDailyChoice` on a locked sheet, by the owner and the master, and the rests clear it, by what the effect lasts today (a short rest clears the picks of `short_rest` choices, a long rest all); a rest locks and re-reads each sheet it writes. A pick keeps a signature of its choice (kind, duration, options), so a pick never follows a reordered or edited effect to another choice. Derived sheet: `daily_choices` and the skill's `until_rest`. With no `from`, a `tool` daily choice takes only a proficiency of the kind `tool`: vehicles and kits are left out. A daily choice is never counted among the skills the player keeps, and never asks for a pick in the sheet's choices. |
| `resource` | With uses and recharge. The resource may not have the name of an SRD one. |
| `grant_action` | May carry `resource`: the name of a `resource` effect of the same entry (a feat included), its class, or an SRD resource. Each use spends `cost` of it (1 when empty) and the action is off while fewer are left; see [Costs, healing actions and hooks](#costs-healing-actions-and-hooks). Refused as `bad_reference` when nothing defines the resource. |
| `grant_action` with `use` | Declares that the action is taken with `UseFeature`, not `TakeAction`: a limit per turn, round or combat, targets, a choice and what it applies. Package/JSON only (the editor's menu does not offer it). See [Feature use](#feature-use). |
| `grant_action` with `gives_slot` or `spends_slot` | `gives_slot` is an Int formula (1 to 9; a literal outside is refused at `.gives_slot`, and a result outside it removes the action): the action spends `cost` uses of its `resource` (required) and adds a free slot of that level until the next long rest; it takes no `cost_max`, `heal`, `temp_hp` or `value_per_point`. `spends_slot` makes the action spend a spell slot of the level the player picks at use (`TakeActionRequest.spend`, 1 to 9) and heal: `heal` at level 1 plus `value_per_point` (dice of the same sides) for each level above; it needs `heal` and takes no `resource`, `cost`, `cost_max` or `temp_hp`. Not both. `Derived.Actions` carries `GivesSlot` and `SpendsSlot` (`actionslots.go`), `Action.UnitCost` is 1 for a spent slot. |
| `wild_shape` | `max_cr` (a challenge rating, `0`, `1/8`, `1/4`, `1/2` or a whole number up to 30) or `max_cr_from` (an Int formula, such as `floor(level() / 3)`), not both; `no_fly` and `no_swim` with a rating; `form_cost` (an Int formula, the uses of `wild_shape` one change of form costs, 0 for a free change; empty is 1); `magical_attacks`. At least one of rating, cost or magical attacks. `Derived.WildShape` takes the highest rating (with the limits of the effect that gives it; a tie goes to the effect with fewer limits), the lowest cost and magical attacks if any effect gives them; the limits are those of the one effect with the highest rating. `WildShapeLimitFor`, `WildShapeForms` and `WildShapeAllows` read it, so the list and the check agree. A class without the SRD Wild Shape resource needs `form_cost: 0`: the change would spend a use it does not have. |
| `slot_recovery` | `resource` (a resource of the entry or its class, `bad_reference` otherwise), `recover_max_level` (an Int formula, the highest slot level, a literal 1 to 9) and `recover_levels` (an Int formula, the combined level, a literal of at least 1), all required; `when` and `text_pt` are allowed. `Derived.TableRecoveries` carries them for the character's level. `UseArcaneRecovery` with a `feature_key` spends a use of the resource and recovers slots within them (`TableSlotRecovery.Check`). A feature carries one `slot_recovery`: the call reads the first. |
| `on_event` | The owner's hook on `short_rest`, `long_rest`, `death_save_failed` or `drop_to_zero`; see [Costs, healing actions and hooks](#costs-healing-actions-and-hooks). |
| `ranged_attack` | Checked at its fields: `applies` is `spell` or `weapon`; `range_multiplier` is 2 or 3 and only on `spell`; `no_long_range_disadvantage` only on `weapon`; an effect that sets none of the three switches is refused at `.type`; `tags` at `.tags`; the switches on any other type are stray fields. |
| `resistance` | Resistance, immunity or vulnerability (`kind`: `resist`, the default, `immune` or `vulnerable`) to the `damage_types` it lists: `damage-type:` keys of the content, `all` (alone) or `nonmagical_bps` (bludgeoning, piercing and slashing from attacks that are not magical); or to every type but `except`. `except` and `damage_types` exclude each other and one is required. `while` is empty (always), `rage` or the `state_name` of a `state` effect of the same entry (`.while`: `bad_reference` for a state nothing defines). Refusals name the field: `.damage_types` (unknown type, empty, a type twice, `all` mixed with others, both `except` and `damage_types`), `.except` (`bad_reference`), `.kind`, `.while`, and `.when` or `.tags` (`bad_value`): `while` is the condition. See [Effects](rules.md#effects). |
| `state` | A temporary state the character turns on and off: a stance, a form. `state_name` (1 to 40 of `a-z`, `0-9`, `_`; the name the entry's other effects read it by; unique in the entry), `duration_rounds` (an Int formula in rounds, 0 to 14,400; empty or 0 lasts until it ends), `ends_on` (any of `dismiss`, `incapacitated`, `short_rest`, `long_rest`), `economy` (`action`, `bonus_action` or `free`, what turning it on costs) and optionally `resource` (as in `grant_action`). At most 8 states for an entry (`limit`). See [States](#states). |
| `weapon_rule` | Changes the weapon lines its filter picks. `line`, when set, narrows it to [one attack line](#one-attack-line). `weapon` is `any`, `melee`, `ranged`, `finesse`, `magic` or `named` (then `weapon_name` is the Portuguese name of the weapon); `attack_ability` and `damage_ability` name another ability (the better of it and the weapon's counts); `attack_bonus` and `damage_bonus` are -5 to 10; `reach_ft` (5 to 60, in steps of 5) is a longer melee reach. `magical`, `silvered` and `adamantine` mark the lines the filter picks for the resistances to nonmagical attacks (weapon_rule only; the `magic` filter reads only the sheet's own marks, `full.weapon_marks`, never a rule's nor the magic bonus of `full.item_bonuses`; the carried weapons and the unarmed strike are marked, a `pseudo_weapon` line is never marked by a rule). At least one ability, bonus, reach or mark must be set (refused at `.type`); `weapon_name` is required with `named` and refused otherwise; a reach is refused on `ranged`; no `tags`. Gated by `while` and `when`. |
| `pseudo_weapon` | An attack line of its own on the sheet: `attack_name`, `weapon` (`melee` or `ranged`), `damage_dice` (`NdS`, N up to 10, S a weapon die), `damage_type`, `ability`, `reach_ft` (melee, 5 to 60, optional) or `range_ft` (ranged, 5 to 300, required; each kind refuses the other's field). A ranged one may have `long_range_ft` (longer than `range_ft`, steps of 5, at most 600): a target between the two is attacked with disadvantage and one beyond it is out of reach, as for a weapon. It is never an item, counts as a weapon the character is proficient with, and the weapon rules change it too. Gated by `while` and `when`. |
| `natural_attack` | An attack line of its own that is the creature's unarmed strike by another name (a bite, claws, horns): `attack_name` (1 to the pseudo-weapon's name limit), `damage_dice` (as a `pseudo_weapon`'s), `damage_type`, `ability` (`str`, `dex` or `best`, the better of the two modifiers) and `reach_ft` (5 to 60 in steps of 5, optional, 5 when empty). Melee only (no `range_ft` or `long_range_ft`), always proficient, no `tags`. The line has the key `natural:<feature key>` (`natural:<feature key>#2`, `#3` for a feature's further ones; the count takes every natural attack of the feature, gated off or not, so a line keeps its key while another switches). It is not the Unarmed Strike line, so what names that line (Martial Arts, Flurry of Blows, Ki-Empowered Strikes) does not read it. `weapon_rule` filters and `reach.melee` change it like any melee weapon line, and Savage Attacks and Brutal Critical apply to it. Gated by `when`. Refusals name the field (`.attack_name`, `.damage_dice`, `.damage_type`, `.ability`, `.tags`, `.reach_ft`). `rules/naturalattack.go`. |
| `flag` | Switches on one rule of the game for the owner, named by `flag` from a closed list (`effectFlags`, `rules/effectflags.go`; the menu list `effect_flags`): `never_surprised` (the master cannot mark the character surprised, and a mark made earlier counts for nothing), `ignore_hostile_nearby` (a ranged weapon attack with a hostile creature within 5 ft gets no disadvantage for it; a spell attack still does), `ignore_difficult_terrain` (the difficult terrain painted on the map costs no extra movement; the difficult terrain a spell zone makes still costs), `move_through_larger` (the character passes through the space of a hostile creature larger than itself and cannot end its move there; Halfling Nimbleness gives it), `concentration_advantage` (advantage on the Constitution save that keeps a concentration after damage, no other save; the combat's concentration save reads it (`concentrationSources`): the prompt, the roll, the number of typed d20 and the held roll, with the source `ADVANTAGE_SOURCE_KIND_CONCENTRATION_KEPT`; a disadvantage cancels it; outside a combat the app rolls no such save) and `medium_armor_mastery` (with medium armor the AC takes up to 3 of Dexterity instead of 2 and the armor gives no Stealth disadvantage; `wornArmor`, `rules/armor.go`). Only `when` and `text_pt` are allowed besides `flag`; a bad flag is refused at `.flag` and a `flag` field on another type is a stray field. `Derived.Flags` lists the flags of the effects that hold, sorted and without repeats; play reads them only through `link.Traits.HasFlag`, and the sheet reads `medium_armor_mastery` itself. |
| `condition_immunity` | `conditions`: the keys of the conditions (`condition:poisoned`, one of the 15 of `combat_effects.json`), listed once each, at least one; refused at `.conditions`. The character takes none of them (see [Effects](rules.md#effects)). |
| `breathes_water` | The character breathes underwater (`Derived.BreathesWater`). No field of its own: a stray one is refused, `when` and `text_pt` are allowed. |
| `granted_spell` | See [Granted spells](#granted-spells). |
| `extra_damage` | See [Extra damage](#extra-damage). May carry `while`. |
| `hit_rider` | See [Hit rider](#hit-rider). May carry `while`. |
| `power_attack` | See [Power attack](#power-attack). |
| `choice` | Picks among SRD options (a key the SRD has) or, for kind `feature`, among the option list of a table feature. Kinds: `skill`, `expertise`, `cantrip`, `spell`, `language`, `tool`, `feature`, `feat`, and, in a feat only, `ability` and `damage_type` (see [Feat options and picks](#feat-options-and-picks)). A `feature` choice never asks for more than the options it lists. A `tool` choice with no `from` and no `filter` offers every catalog proficiency of the kinds `tool` and `other` (vehicles and kits), never a weapon (a daily choice does not: see the row above). A `tool` choice may carry `filter.proficiency_kinds` (`weapon`, `tool`, `other`, each once, at most 3) in place of `from`, and offers every catalog proficiency of those kinds, computed at read time; its `from` may name proficiencies of those kinds too, and a write, an import or a package that names a key of another kind there is refused (at `.from`, `bad_value`; a package reports an invalid entry), while an entry stored with one loads: the pool leaves the key out and the master reads an issue on the entry (`loaded_with_issues`). A `feature` choice may carry `from_feature`, the key of a class or subclass feature with options (never an option, itself, the invocations or a feature that offers another's options), and offers that feature's options; at read time the pool of that choice leaves out the options of an entry the table switched off (for a player; the master reads them) or archived (for everyone) unless the sheet holds the entry, and asks for no more than it lists; a sheet that already holds such a pick keeps it, and a new pick naming one is refused as an unknown key. `filter` and `from_feature` are refused together with `from`, `set` and each other. |
| `choice` (skill, expertise or tool) `from` | A choice's `from` is enforced per effect: each effect is a source with its own count and list, and an empty list allows any key. See [Sources of skill, expertise and tool picks](#sources-of-skill-expertise-and-tool-picks). |
| `ability_increase` | Feats only. `count` different abilities from `from`, `value` 1 or 2; at most one per feat. The sheet keeps the result in `ExtraAbilityBonuses`. |
| `ambush` | See [Ambush](#ambush). |
| `reroll` | See [Reroll](#reroll). |
| `roll_minimum` | See [Roll minimum](#roll-minimum). |
| `modifier` with target `critical_range` | See [Critical range](#critical-range). |
| `modifier` with another table-only target | `passive.perception`, `passive.investigation` and `passive.insight` add to the sheet's passive value (10 plus the skill bonus), not to the check. `reach.melee` is the creature's melee reach in feet (5 without a rule, up to 60); a weapon with a longer reach keeps its own. `hitdie.minimum` is the least a hit die heals on a short rest, with the Constitution modifier in (0 to 40, `Derived.HitDieMinimum`). `carry.capacity` is the carrying capacity in pounds, 0 to 10,000 (`Derived.CarryCapacityLb`); without a rule it is 15 times the Strength score, doubled for each size above Medium and halved, rounded down, for a Tiny creature, and the modifier applies after the size. `damage.reduction.weapon` and `damage.reduction.nonmagical_weapon` are a flat reduction of each weapon attack that hits the character, 0 to 100 for each feature (`Derived.DamageReductions`, one entry per feature and kind); see [Damage reduction](play/attacks-and-damage.md#damage-reduction). |
| `spell_modifier` | See [Spell modifier](#spell-modifier). |
| `superiority_die` | See [Maneuvers](#maneuvers). |
| Spells in a `note` | A `note` with `spells` (a table race trait): the character knows the cantrip, or a spell once per day when the same feature has a `resource`. The spell is on the sheet's list and does not count in the class numbers. Only a `note` carries `spells`. The structured way is [`granted_spell`](#granted-spells), which the SRD's Infernal Legacy uses: Thaumaturgy at will, Hellish Rebuke from level 3 (cast level 2) and Darkness from level 5, each limited spell with its own long-rest `resource` in the same entry. |

**Sources of skill, expertise and tool picks.**
The sources of a sheet are those of the entries it holds or gets after the change, for every reader and on every path.
The paths are creation, save, both previews, complete-choices and level up.
The sheet's picks are matched to the sources, so a pick is placed in any source that allows it.
What the master closed changes what a player may take, never what a held or granted entry gives.
A class feature of the table that the master archived gives its list to a character of the class.
A switched-off class feature is no source.
A stored sheet whose picks do not fit saves, levels up and plays.
Its picks count and give what they give, and the master alone reads the `pick_fit` issue.
A player's new pick no source has room for is refused at its field.
The sentence says whether no list has it or the lists that have it are full.
The master's new pick is saved with the `pick_fit` issue, except a tool pick that is no tool under an owner the sheet has or the table closed: it is refused as an unknown key.
A tool pick under an archived owner the sheet neither holds nor gets is answered, for a player and for the master, as an owner that does not exist.
Under a switched-off owner the master's pick is saved.
The first new pick the placement leaves out is named, the held picks being placed first.
A skill the stored sheet had from its background is a new pick when the background changes.
A source whose list holds a skill the sheet has from its background takes any other skill for it only when the list has too few other skills left for its count (SRD 5.1).
The level ask derives the sheet with its lost feats and options settled, as the sheet's own derivation does.
`PreviewChoices` refuses no pick that no list places: a draft whose class changed under its picks gets the lists, and the save refuses the picks.
Its `skills_allowed` and `expertise_allowed` are the union of the lists of the sources.
`LevelUpOptions` and `LevelUpSubclass` give the same lists of the sheet after the level, narrowed in one step (`LevelPickKeys`).
The narrowing drops the skills the sheet has from race or background, the keys it holds and the lists its held picks use up.
It lists expertise only on skills the sheet is proficient in or the level gives.
A level up asks for what the sheet after the level may pick less what it held or was allowed before, one number for the offer, the subclass part and the check.
`skill_sources` of the level up lists the sources the level adds picks to, with the count it adds.

Never allowed: `handler` (not even one that exists, since a handler reads columns of an SRD class a table class lacks), `spellcasting` (the engine writes casting from the class), `replaces`, `beast_spells`, `song_of_rest`.
A text-only feature always holds.

**Option lists.**
A class or subclass feature may carry `TableFeature.options` (a table's maneuvers).
Each option is a feature of its own (name, text, effects) with a server-made key (`feature:<stem><option name>@mesa`) and the offering feature as its `Parent`.
An option is in no level row: it is gained only when picked, and applies (its effects, its action under the parent) only while the character has the parent.
A `feature` choice with an empty `from` offers all the feature's options; on another feature of the same entry, `from` may list option keys (a later level's "two more").
The choice engine deals one pool of picks to choices that share options, in level order, so options an earlier choice took are blocked in the later one, and a pick whose parent is gone is reported as no longer valid.
A race or subrace trait may carry options too, but there they are a one-time choice of one, not a choice of features.
Each option is a trait with a server-made key (`trait:<stem>--<option name>@mesa`) that no race lists: it is gained only when picked.
The pick is stored with the sheet's choices and checked against the options; one outside them is reported as not offered.
A player's new pick stored under the key of an entry the master switched off, hid or archived, which the sheet does not hold, is refused as a key that does not exist; a pick the sheet holds stays.
A trait with options takes no `choice` of kind `feature` (refused at `.effects[i].choice`, `bad_value`).
The character picks one option, never more.
A feature may offer another feature's options with `from_feature` instead: it carries no options of its own, the option keys stay the source feature's, and the content records which features ask for each option (`askedBy`, apart from `offeredBy`: an asker is no owner, so the option stays hidden with the entry it belongs to), and read time leaves out of the asking choice's pool, and of no other pool, the options of an entry the table keeps out. A pick the sheet already holds stays; a new pick of such an option is refused by the server, where the stored sheet is known, with the answer of a key the content does not have. A pool left with fewer options asks for no more than it lists.
Refused, each at its field: options on a background feature, nested options, options on a class or subclass feature with no `choice` of features, a repeated option name or `from` key, a `from` key of another entry's list, a `choice` inside an option, more options than the limit.

**Swapping an option at a level-up.**
`TableFeature.swap_levels` (field 10, `FeatureSwapLevels`) on a class or subclass feature that has options (inline, or offered by `table_feature` options) lists the class levels at which a player who levels up in that class may swap a pick of the feature's option pool for another option of the pool.
`levels` holds 1 to 20, each once; `every_level` means every class level from the feature's own level on; the two are not set together; unset or empty means never.
The overlay refuses a repeated or out-of-range level (`.swap_levels.levels[i]`, `bad_value`), both fields (`.swap_levels.every_level`, `bad_value`), the field on a feature that is not a class or subclass feature or has no options (`.swap_levels`, `bad_value`), and on an option (`.options[i].swap_levels`).
A feature that offers another feature's options with `from_feature` takes no swap levels (`.swap_levels`, `bad_value`).
A bad or repeated level, or both fields, is refused before it.
The pool is the feature's options plus the options of the entry's other features that share an option with it.
The table rule "Trocar uma escolha no aumento de atributo" does not matter for it, and the level need not have an improvement.
Level-up side: [rules-level-up.md](rules-level-up.md).

**Infusions.**
A class or subclass feature with options may be the host of infusions: options a character puts on a piece of gear or on an object.
`TableFeature.infusion_rule` is on the host and `TableFeature.infusion` is on an option of that host.
A `TableOption` of the set `table_feature` may carry `infusion` too, when its `offered_by` feature has the rule.
Nothing else has either field.
The rule is a list of `limit_steps` (`class_level`, `active`): how many infusions a character keeps live from that class level up.
An infusion has `accepts` (the kind of piece), `requires_attunement`, `effect` (what the app computes), `bonus_steps` (`class_level`, `bonus`) and `damage_types`.
An infusion with effect `none` is text only: the app counts it and the table plays its text.
Later features of the same entry pick more infusions with a `choice` of kind `feature` whose `from` lists the host's option keys, like any later pick from an option list.
Players read the infusions through the character sheet, so a player's copy of an entry drops `infusion` and `infusion_rule`.
Pack import and export keep both.

| Field | What is refused |
| --- | --- |
| `.infusion` | On a feature that is not an option, on an option whose host has no `infusion_rule`, or on a `TableOption` of another set than `table_feature` (`bad_value`). |
| `.infusion_rule` | On an option, on a trait, or on a feature with no options (`bad_value`). |
| `.infusion_rule.limit_steps` | Empty (`bad_value`). |
| `.infusion_rule.limit_steps[i].class_level` | Outside 1 to 20 or not above the step before (`bad_value`). |
| `.infusion_rule.limit_steps[i].active` | Below 1 (`bad_value`). |
| `.infusion.accepts`, `.infusion.effect` | Missing, or a value the list does not have (`bad_value`; the message says which). |
| `.infusion.accepts` | A kind the effect does not go on (`bad_value`): `repeating_ammunition` needs `ammunition_weapon`, `returning` needs `thrown_weapon`, `spell_focus_bonus` needs `spellcasting_focus`, `resistance_label` needs `armor`, and `item_bonus` needs a weapon, armor, shield, armor or shield, thrown weapon or ammunition weapon. `none` goes on any kind. |
| `.infusion.bonus_steps` | Missing for `item_bonus` and `spell_focus_bonus`, present for any other effect (`bad_value`). |
| `.infusion.bonus_steps[i].class_level`, `.bonus` | A level outside 1 to 20 or not above the step before; a bonus outside 1 to 3 (`bad_value`). |
| `.infusion.damage_types` | Missing for `resistance_label`, present for any other effect (`bad_value`). |
| `.infusion.damage_types[i]` | Not a damage type of the content (`dangling_reference`), or listed twice (`bad_value`). |

The content answers three lookups: `Content.Infusion` (the data of an option key), `Content.InfusionHost` (the host feature of an option key) and `Content.InfusionLimit` (the live limit of a host at a class level).
`TableInfusion.BonusAt` gives the bonus at a class level, and `TableInfusionRule.ActiveAt` gives the live limit at a class level (`Content.InfusionLimit` reads it).
The refusal sentences in Portuguese are in `content-violation-texts-infusion.ts`.
The web editor has no screen for the data and keeps it through an edit, as it keeps `prerequisite`.
The invented class used by the tests is `backend/internal/characters/testdata/pack_engenhista.json`.

**Feat options and picks.**
A feat may carry `TableFeat.options`, at most 60 (`MaxFeatureOptions`), checked like a class feature's option list.
Each option is a feature with a server-made key (`feature:<stem>--<option name>@mesa`).
It applies only while the character has the feat and has picked it.
A `feature` choice of the feat with an empty `from` offers them; a feat has one choice of options.
That choice may instead name `set`, one of the SRD's option sets but `table_feature`, and offers every option of the set, the table's included.
A `set` choice cannot ask for more than the options of the set (`.count`, `bad_value`), and only a feat has `set`.
An option of a feat never reads the feat's picks.

A choice of kind `ability` or `damage_type` is a pick, and only a feat has one.
It needs a `name` (1 to 40 of `a-z`, `0-9` and `_`, the first a letter, and not `mesa`), picks one (`count` 1), and lists `from` keys of its kind once each (empty is all six abilities or all damage types).
Only these two kinds have a name, and a feat's names are unique.
A later effect of the same feat writes `@name` for the local part of the pick (`ability:dex` is `dex`, `damage-type:fire` is `fire`), in `proficiency` (`save.@name`), `target`, `targets`, `ability`, `attack_ability`, `damage_ability`, `damage_type`, `damage_types` and `except` (`damage-type:@name`), and in the formulas of the fields `pickFields` lists as `mod("@name")` and `score("@name")`.
A token for a name the feat has not declared before the effect is refused at the field (`bad_reference`).
A token of the wrong kind, in an option of a feat or in an entry that is not a feat is refused at the field (`bad_value`).
A formula that writes `@name` anywhere but in `mod` or `score` does not compile (`bad_formula`).
A formula that reads a pick is checked when the content is imported and uses the pick the player made when the sheet is worked out.
An effect whose pick is missing or not offered does not apply.
The pick is a choice of the choice engine with the key `<feat>#<name>`, stored as `<feat>#<name>=ability:dex`, and `Derived.FeatPicks` holds the valid picks of the feats that read one.
`Content.Resistances` must be given the `Derived` of the same sheet, since the picks come from it.
A feat's own options hide only with the feat.
Only the options of an option set hide one by one.
A hidden option stays named for a sheet that holds it.

### Maneuvers

`superiority_die` (menu name "Dado de manobra"; fields `applies`, `resource`, `value`, `ability`, `economy`, `text_pt`; `rules/maneuvers.go`) is a die from a resource.
`applies` is one of `damage`, `attack`, `grapple`, `reduce_melee_damage`, `goad`.
Checked at its fields:

- the resource is one the entry or its class defines (`.resource`, `bad_reference`);
- `value` compiles;
- a reduction names `ability` and costs the `reaction`; a grapple costs a `bonus_action` or nothing; a goad names `ability` (the modifier of its DC) and costs nothing; a die added to an attack or damage costs nothing (`.economy`, `.ability`, `bad_value`).

`Derive` fills `Derived.Maneuvers` from the effects of what the character has (picked options included), with the die's sides worked out for the level, and only when the resource exists at that level; a `value` that gives fewer than 2 or more than 100 sides is ignored with a notice.
A goad is a damage die with a rider: the target makes a Wisdom save against `Maneuver.SaveDC` (8 + proficiency bonus + the `ability` modifier) and, on a failure, takes the combat effect `effect:goaded` until the end of the attacker's next turn. That effect is one `attack_disadvantage` modifier with `except_source`, so the target's attacks against anyone but the goader have disadvantage.
## Costs, healing actions and hooks

A `grant_action` spends a resource, heals and gives temporary hit points; an `on_event` runs the same results on the owner's events.
The formulas are Int formulas ([Effects](rules.md#effects)); dice are `NdS`, `NdS+B` or `NdS-B` with 1 to 20 dice of 2 to 100 sides (`parseHealDice`).

| Field | On | Meaning |
| --- | --- | --- |
| `cost` | `grant_action`, `on_event` | Uses of `resource` each use spends: a formula, 1 when empty, at least 1 at any level. Needs `resource`. |
| `cost_max` | `grant_action` | When set, the player picks how many to spend at use, from `cost` to `cost_max` or what is left. Never below `cost`; needs `resource`. A `cost_max` that is not above the cost (or that the resource's maximum cuts down to it) leaves the cost fixed. |
| `value_per_point` | `grant_action` | What each point spent above `cost` adds to the result. Dice (`1d6`, with the sides of `heal`) add to `heal`; a flat formula adds to `temp_hp`, or to `heal` when there is no `temp_hp`. Needs `cost_max` and a `heal` or `temp_hp`. |
| `heal` | `grant_action`, `on_event` | Dice of hit points regained, at least one die; `ability` adds that ability's modifier (worked out at `Derive`, so the dice carry it in `Bonus`). |
| `temp_hp` | `grant_action`, `on_event` | Temporary hit points: a formula. |
| `event` | `on_event` | `short_rest`, `long_rest`, `death_save_failed` or `drop_to_zero`; required. `drop_to_zero` answers damage that drops the owner to 0 hit points (a blow, a spell, a trap), never the master's "Ajustar PV" and never damage that kills outright. |
| `restore` | `on_event` | A resource of the entry (or its class) whose uses the hook gives back, `value` of them (an Int formula, 1 when empty), never more than are spent. |
| `heal_percent_max` | `on_event` | 1 to 100: that share of the maximum hit points (rounded down, at least 1) regained, instead of `heal`. |
| `resource` | `on_event` | The resource the hook spends (`cost` uses, 1 when empty): the hook runs only when that many are left. |

Refusals, each at its field and with the reason `bad_value` unless said: a `cost` that no level from 1 to 20 can pay with the resource's maximum (`.cost`; judged when both formulas read only `level()` and `prof()`, always when both are numbers); a `cost` or `cost_max` below 1 or with no `resource`; a `cost_max` below `cost` (`.cost_max`); a `heal` with no die, with `+ MOD` in the text or with an unknown or lonely `ability` (`.heal`, `.ability`); a `value_per_point` with no `cost_max`, with no result to scale, or with dice of other sides than `heal` (`.value_per_point`); an `on_event` with an unknown or empty `event` (`.event`), with no result (`.type`), with both `heal` and `heal_percent_max` or a share outside 1 to 100 (`.heal_percent_max`), with a `value` and no `restore` (`.value`), or with `cost_max`, `value_per_point` or `economy`; a `resource` or a `restore` that nothing defines (`bad_reference`).
Each of these fields on any other type is a stray field (`ownFields` in `overlay_features.go` lists what each type reads), and a formula that fails to compile is refused at its field with `bad_formula`.

What `Derive` gives the runtime:

- **`Action`** carries `Cost` (0 for the default of 1), `CostMax` (0 for a fixed cost) and `Result` (`Heal`, `TempHP`, and `HealPerPoint`, `TempHPPerPoint` for each point above the cost). `UnitCost()`, `ChoosesSpend()`, `SpendRange(left)` (the range offered, `ok` false when fewer than the cost are left), `Spend(chosen, left)` (validates the number picked, 0 takes the least; `ErrSpend` outside the range) and `Outcome(spent)` (the dice and temporary hit points of that spend) are the only arithmetic.
  The server reads `left` in the transaction of the use, so the client only supplies the number it picked.
  The action reaches the sheet as the proto `Action` (`cost`, `cost_max`, `heal`, `temp_hp`, `heal_per_point`, `temp_hp_per_point`).
- **`Derived.Hooks`** lists the character's `EventHook`s; `HooksFor(event)` picks those of an event.
  A hook that spends a resource the character does not have at its level is left out, and a `restore` of such a resource is dropped from the hook.
  A hook runs for its **owner only**: an effect on allies who rest nearby stays text.
  `PercentOfMax(pct, maxHP)` and `RestoreUses(used, count)` (never more than are spent, so a hook that runs again changes nothing) are its arithmetic.
- **Hit points and temporary hit points** follow the rules the spells share: `combat.ApplyHeal` (never above the maximum) and `combat.ApplyTempHP` (temporary hit points do not stack: the larger is kept).
  The target of an action's heal or temporary hit points is its owner or one creature chosen at use (the owner and one ally); a dead creature is not healed.

### Feature use

`use` (`TableEffect.use`, `FeatureUse`) is read on a `grant_action` only; on any other type it is a stray field (`.use`, `bad_value`).
An action without `use` is taken with `TakeAction`, as before; an action with it is taken with `UseFeature` (`rules.Action.ViaUseFeature()`), and `TakeAction` refuses its key.
The action's economy, `resource` and `cost` apply as for any `grant_action`; `use` adds:

| Field | Meaning |
| --- | --- |
| `limit_scope`, `limit_uses` | The uses allowed in a `turn`, `round` or `combat`: `limit_uses` is an Int formula, at least 1 when a literal. Each needs the other. Empty is no limit of this kind (the resource may still limit the action). |
| `targets` | `min` 0 to 20, `max` from `min` to 20, `who` (`self`, `ally`, `enemy`, `any`; required when `max` is above 0) and `range_ft` 0 (no limit) to 300. `self` takes at most 1 target and no range; a range needs targets. Unset takes none: the user alone. |
| `choices` | At most 8 options the player picks one of: `key` (1 to 40 of `a-z`, `0-9`, `_`; unique) and `text_pt` (1 to 80 characters). |
| `choice_label` | The question over the `choices`, 1 to 80 characters ("Qual forma"); it needs `choices`. Empty: the app asks "Qual opção". `GetTurnOptions` carries it as `ActionOption.use_question_pt`. |
| `applies.heal` | Dice, as the `heal` of a `grant_action` (`parseHealDice`), with no ability modifier. |
| `applies.temp_hp` | Temporary hit points: an Int formula. |
| `applies.effect`, `applies.effect_rounds` | A lasting effect on the targets (the user when there are none), checked as the effect of a table spell ([The lasting effect of a spell](#the-lasting-effect-of-a-spell)): conditions and modifiers, label and visibility. It has no spell, so its `applies` is empty or `all`, and it lasts `effect_rounds` (1 to 14,400; each needs the other). |
| `trigger` | `kinds` (one or two of `enemy_starts_turn_within`, `enemy_moves_within`, once each) and `range_ft` (1 to 300): the moments that make the app ask the owner's player to use the feature, with a reaction window, without being asked for it. It needs the economy `reaction` on the action and no `choices`, because the window's answer carries none. A creature of the other side starts its turn within `range_ft` of the owner, or moves to a square within it from one outside it. Unset: the player uses the feature from the Usar sheet only. See [Reactions](play/reactions.md#the-feature-window). |

A `use` that declares nothing (a trigger counts) is refused at `.use`.
A `use` stands alone: `UseFeature` spends the economy, the resource and what the use applies, so a `grant_action` with `use` and any of `spends_slot`, `gives_slot`, `cost_max`, `value_per_point`, `heal`, `temp_hp` (give them in `use.applies`) or, for a bonus action, a text that names a standard action (Dash, Disengage, Hide) is refused at `.use` with `bad_value`.
Every refusal is at its field with `bad_value`, `limit` (more than 8 `choices`, at `.use.choices`) or `bad_formula` (a formula that does not compile): `.use.limit_scope`, `.use.limit_uses`, `.use.targets.min`, `.use.targets.max`, `.use.targets.who`, `.use.targets.range_ft`, `.use.choices[i].key`, `.use.choices[i].text_pt`, `.use.choice_label` (no choices, or more than 80 characters), `.use.applies.heal`, `.use.applies.temp_hp`, `.use.applies.effect` (and `.effect.conditions[i]`, `.effect.modifiers[i]...`, `.effect.applies`), `.use.applies.effect_rounds`, `.use.trigger` (the economy is not a reaction, or the feature has choices), `.use.trigger.kinds` (none, or more than two: `limit`), `.use.trigger.kinds[i]` (a moment the list does not have, or a repeated one: an unknown number from a newer client is refused here) and `.use.trigger.range_ft`.

What `Derive` gives the runtime:

- **`Action.Use`** (`ActionUse`) is nil for an action without `use`. Otherwise it carries `Scope` and `Uses` (`limit_uses` worked out with the character's formulas; 0 means none at this level), `Targets`, `Choices`, `Result` (`Heal` dice and `TempHP`, per target), `HasEffect` with `EffectRounds` and the `Trigger` (kinds and reach, nil without one). A `limit_uses` or `temp_hp` formula that fails leaves the action out with an `Issue`, so it is never taken the old way.
- **The effect** is `Content.FeatureUseEffect(action key)`, the `EffectDef` the content keeps under the feature's key (`Kind` `feature`, `Applies` `all`).
- **`link.FeatureAction.Use`** (`link.FeatureUse`) copies the above for the play module (`characters.featureActionOf`).
- **`ActionOption`** (`GetTurnOptions`) has `via_use_feature` true, `use_scope`, `target_min`, `target_max`, `target_who`, `target_range_ft`, `choices` and `use_question_pt`.
  Its `uses_left` and `enabled` for a scope limit are left to the play module: the uses spent in a turn, round or combat are the combatant's state, which the rules never read. The seam is `ActionUse.Left(spent)` (the uses allowed minus the ones spent in the scope; -1 without a limit), which play calls with what `combatants.feature_state` holds.

Recharges: besides `short_rest`, `long_rest`, `dawn` and `none`, a resource may recharge as `initiative` (one use when the owner rolls initiative, only when none is left: `InitiativeRecovery`), `restore_one_on_short_rest` (one use on a short rest, all on a long rest) or `restore_one_on_long_rest` (one use on a long rest, none on a short one).
`RestRecovery(recharge, kind)` answers `RecoverNone`, `RecoverOne` or `RecoverAll`; `RechargesOnRest` is `RecoverAll`.
A resource counts uses; a pool of hit points is not offered.

An option with a `superiority_die` does not list its `grant_action`, so the resource is not spent twice.
An option with a `grant_action` and no die is a plain maneuver: an action that spends one use of the shared pool and the economy it declares, with no number to roll.
How combat spends the die (damage, grapple, reduction) is in the [play module](play/README.md).

**Dice on the character's own rolls.** `applies` may also be `check` (an ability check; `targets` lists the skills `skill.stealth` and abilities `check.dex` it is limited to, empty is every check), `save` (a saving throw; `ability` limits it to one), `initiative` or `attack` (a weapon attack roll). These cost no action (`.economy`), `targets` belongs to `check` alone (`.targets`) and `ability` to `save` (and the other maneuvers that already name one). `Derive` copies `Targets` into `Derived.Maneuvers`. Play spends them on the scene check, the concentration save, the effect save, the initiative and the weapon attack roll ([Rests and resources](play/rests-and-resources.md#table-dice-on-the-characters-own-rolls)); the derived sheet lists them as `DerivedSheet.roll_dice`. A number that is always on is a `modifier` (`skill.*`, `save.*`, `initiative`, `ac`); an always-on die has no effect type.

### Extra damage

`extra_damage` (menu name "Dano extra"; fields `applies`, `value`, `dice`, `dice_sides`, `damage_type`, `weapon`, `frequency`, `no_crit_doubling`, `resource`, `while`, `line`, `when`, `text_pt`; `rules/extradamage.go`) is damage a feature adds to a weapon hit when the target is what `applies` asks: a fixed number, dice, or both.
Checked at its fields:

- `applies` is `any_target` or `larger_target` (`.applies`, `bad_value`);
- `value` (the fixed part, never doubled) and `dice` (an Int formula for how many dice, 1 to 20 once worked out) compile (`.value`, `.dice`, `bad_value`, `bad_formula`); at least one is set;
- `dice` and `dice_sides` (4, 6, 8, 10 or 12) go together (`.dice`, `.dice_sides`, `bad_value`);
- `damage_type` is a `damage-type:` key of the content; empty is the weapon's own type (`.damage_type`, `bad_reference`);
- `weapon` is `any` (empty), `melee` or `ranged`; `frequency` is `once_per_turn` (empty) or `each_hit` (`.weapon`, `.frequency`, `bad_value`);
- `line`, when set, names [one attack line](#one-attack-line);
- `no_crit_doubling` keeps a critical hit from doubling the dice, and needs dice (`.no_crit_doubling`, `bad_value`);
- `resource`, when set, is one the entry or its class defines (`.resource`, `bad_reference`);
- any field the type does not read is refused for the entry being written (`economy`, `ability`, or these fields on another type), and a feature has at most one (`.type`, `forbidden_effect`).

`Derive` fills `Derived.ExtraDamages` with the fixed amount and the dice worked out (`Amount`, `Dice`), the damage type, the weapon and the frequency with their defaults; a resource the character does not have at that level leaves the effect out, and so does a formula that gives no damage.
The attack card offers it after a hit as a choosable part ([Attacks and damage](play/attacks-and-damage.md)).
On a hit with a line other than its `line`, the part is listed off with "Só vale com <nome da linha>".

### One attack line

`line` (`extra_damage`, `weapon_rule` and `hit_rider`; `rules/line.go`) is the one attack line the effect goes with.
On `extra_damage` and `weapon_rule` it holds together with `weapon`: both must choose the line.
The value is one of:

- the `attack_name` of a `pseudo_weapon` or `natural_attack` of the same entry, ignoring case and accents;
- the key of a weapon of the SRD or of the table (`equipment:...`, `weapon:...@mesa`);
- the unarmed strike's key (`attack:unarmed-strike`).

The content resolves a name to the line's key when it is built.
It is refused at `.line` when it names nothing the entry has (`dangling_reference`), a line of another entry included.
A name that two lines of the entry share is ambiguous (`bad_value`).
An option of the set `table_feature` is of the same entry as the class that offers it, so it names that class's lines and the class names the option's.

### Hit rider

`hit_rider` (menu name "Empurrar, puxar ou marcar ao acertar"; `rules/hitrider.go`) is what a hit offers, one thing each: a push or a pull, or a lasting effect (`rules/hitrider_effect.go`).
A rider with both, or with neither, is refused, so a feature with a push and an effect has two riders.
Its fields are:

- `forced_move`: `push` (away from the attacker) or `pull` (toward it);
- `forced_move_ft`: 5 to 60 ft, in steps of 5;
- `hit_effect`: the effect the hit leaves on its target (below);
- `lasts` or `duration_rounds`, exactly one, with `hit_effect` and refused with a move: `lasts` is `start_of_holder_turn` or `end_of_holder_turn` (the next turn of the holder, the attacker), `duration_rounds` a plain whole number from 1 to 100;
- `frequency`: `once_per_turn` (default) or `each_hit`;
- `save_ability`: optional, the ability of the target's saving throw;
- `ability`: the ability of the DC (8 + proficiency bonus + modifier), required with `save_ability` and refused without it;
- `line`: a [line](#one-attack-line), or the key of a spell with an attack roll and no saving throw (any other spell is refused at `.line`); empty is every hit with a weapon or an unarmed strike, a cantrip made with a weapon included;
- `while`, `when` and `text_pt`.

A wrong or missing value is refused at its field.
A feature may have more than one: the first has the feature's key and the next ones `<key>#2`, `#3`, each with its own frequency.
**The effect.** `hit_effect` has the shape of a table spell's effect: `conditions` and `modifiers`, at least one of the two, `player_label_pt` (the master's: a player does not read it in the entry) and `visibility`.
It is checked as a feature's lasting effect is, at the fields under `hit_effect`.
`applies` is refused, since the saving throw decides who gets it, and so are `aura`, a next-hit damage modifier and a `value_ability` (only an aura works it out).
`speed_add` may be negative there, a slow of 5 to 60 ft in steps of 5, as the SRD's Ray of Frost; the speed never goes below 0.
`except_source` on `attack_disadvantage` spares the creature that put the effect on; a table spell's effect refuses it.
The compiled content keeps an effect for each such rider under a key of its own, `<feature>#hit<n>` (n is the rider's place among the feature's, from 1), of kind `feature`, with the feature's name, anchored on the caster, which `Content.CombatEffect` finds even when the entry is archived or off.
The key is never the feature's, so a feature may also have an aura and a `use` that puts an effect.

`Derive` fills `Derived.HitRiders`; they reach play as `link.Traits.HitRiders`, and `HitRider.OfferedBy` says which hit offers each.
The combat offers them when the hit's damage lands ([Attacks and damage](play/attacks-and-damage.md#a-features-push-or-pull), RN-40); the web draws them as cards on the player's page and on the master's "Turno" ([Characters on the web](characters-web.md)).
Repelling Blast (SRD) is one: `spell:eldritch-blast`, push, 10 ft, each hit.

**On a creature's own attack.** `TableCreatureAttack.HitRider` (proto `hit_rider`, `rules/creature_hitrider.go`) is the same effect on one of a [table creature's](#table-creatures) own attacks, and it offers a push or a pull only.
The attack is the line, so `line`, `while` and `when` are refused, and so are `hit_effect` and a `type` other than `hit_rider`; every other field is checked as a feature's, and a refusal is at `table_creature.attacks[i].hit_rider.<field>`.
The DC is 8 + the creature's proficiency bonus + the modifier of `ability` in the creature's own scores.
The creature's sheet lists it in `Derived.HitRiders`, keyed and lined by the attack's action key, named "Empurrão" or "Puxão".
The combat offers it for a character's creature; an NPC made from the entry has a basic sheet, which lists none.
The creature editor has no field for it and keeps what the entry holds.

### Power attack

`power_attack` (menu name "Ataque poderoso"; fields `attack_penalty`, `damage_bonus`, `weapon`, `weapon_properties`, `only_proficient`, `resource`, `when`, `text_pt`; `rules/powerattack.go`) is a trade the player may make on a weapon attack.
It takes a penalty off the attack roll and adds flat damage to a hit.
Checked at its fields:

- `attack_penalty` is a literal from 1 to 10, taken off the attack roll (`.attack_penalty`, `bad_value`);
- `damage_bonus` is a literal from 1 to 20, a flat number added to the damage of a hit (`.damage_bonus`, `bad_value`);
- `weapon` is `any` (empty), `melee` or `ranged` (`.weapon`, `bad_value`);
- `weapon_properties` lists `weapon-property:` keys of the content, each once and at most 4; the weapon must have all of them, and empty is no filter (`.weapon_properties`, `bad_reference` for an unknown key, `bad_value` for a repeat or a fifth);
- `only_proficient` asks the weapon line to be one the character is proficient with;
- `resource`, when set, is one the entry or its class defines, and each use of the trade spends one (`.resource`, `bad_reference`);
- any field the type does not read is refused for the entry being written, and a feature has at most one (`.type`, `forbidden_effect`).

`Derive` fills `Derived.PowerAttacks` with the fields above and the Portuguese names of the properties; a resource the character does not have at that level leaves the effect out, and `when` gates it.
`rules.Attack.Properties` holds the property keys of a weapon line; a pseudo-weapon line, a natural attack, the unarmed strike and a spell have none.
`PowerAttack.Allows` says whether the trade goes with an attack line, with the reason in Portuguese when it does not: the weapon kind, a property the weapon lacks, or no proficiency.
A property filter never matches a line without properties.
`only_proficient` reads the line's `Proficient`.
A pseudo-weapon line and a natural attack line count as proficient.
`link.Traits.PowerAttacks` carries the same fields to the combat.

### Granted spells

`granted_spell` (menu name "Magia concedida"; `rules/grantedspells.go`) gives the character a spell apart from the lists of the classes. It is the table's way to write what a race trait, a feat or a feature grants: a cantrip at will, a spell with a few uses per rest, a ritual.

| Field | Meaning |
| --- | --- |
| `spell` | An SRD key or a spell of the same table (`bad_reference` at `.spell`). |
| `ability` | `int`, `wis`, `cha`, or `choice`: the player picks one of the three once for the entry, as a pick of the choice engine (`<entry>#grant-ability=ability:int`, in `feature_choice_keys`; until it is made the grant has no numbers and the sheet asks for it). It gives the spell attack bonus (proficiency + modifier) and the save DC (8 + the same) of the grant, whatever the classes cast with. A spell focus (the `spell_focus_bonus` infusion) adds its bonus to the grant's attack as it does to a class's. |
| `from_level` | An Int formula, 1 when empty: the class level for a feature of a class or subclass, the character level for anything else. Below it the effect is not there. |
| `uses` | Empty or `at_will` for no limit; otherwise the name of a `resource` effect of the same entry (or its class, or an SRD resource): `bad_reference` at `.uses` when nothing defines it. Every cast spends `uses_cost` uses (one when that is empty). A feat's own `resource` effects count. |
| `uses_cost` | 1 to 20 (`0`/empty is one): how many uses of `uses` each cast spends. It needs a resource in `uses` (`bad_value` at `.uses_cost` for an at-will grant, a grant with no `uses`, or a negative number). The grant is castable only while the resource has at least that many uses left, and the undo gives all of them back (`actionEvent.GrantCost`, kept only when more than one). |
| `cast_level` | Empty or `0`: the spell's own level. Otherwise a level from the spell's own to 9: the cast through the grant has that level, so everything the spell scales with by slot level (dice, healing, targets) follows it, and no slot is spent. `bad_value` at `.cast_level` for a level below the spell's own, above 9, a cantrip, a grant with `ritual_only`, or any effect type but `granted_spell`. |
| `also_with_slot` | The grant may also be cast with a spell slot, which spends no use. A cast with a slot has the slot's level, whatever `cast_level` says. |
| `ritual_only` | The grant casts the spell as a ritual only (no slot, 10 minutes more); the spell needs the ritual tag, and the switch excludes `also_with_slot`. |
| `counts_as_known` | The spell is also listed among the known ones, without using any pick of the class. |
| `no_material_components` | The grant waives the material components, on the sheet and on the cast sheet only: the component line of the grant's spell drops the "M" and its text. The server never enforces components, so nothing else changes, and the spell's own description stays as it is. |

`when` gates the grant like any effect. Without `counts_as_known` the grant leaves the sheet's known spells, cantrips and prepared numbers as they are.
A spell cast through a grant with no slot has the grant's cast level, or its own level when the grant sets none.
A cantrip has no cast level and scales with the character level.
The material components are waived only with `no_material_components`.
A `note` effect with `spells` also lists a cantrip (or, when the feature has a `resource`, a once-per-rest spell) on the sheet without counting in the class numbers, beside any `granted_spell` of the same entry.
No `granted_spell` exempts a typed key: a spell it grants that is typed in a class list counts against the class, its list and its numbers as usual, at every level.
A feature's summon never counts so: its hidden spell typed on a sheet is refused.
The effect fills `Derived.GrantedSpells`; `combat.Options` lists each one as a turn option with a `Grant` (no slots unless `also_with_slot` or a feature's summon that a slot may pay, disabled with `NO_USES` when the resource is spent and no slot does), and `combat.OutsideSpells` as one more way to cast the spell. The players' catalog drops a hidden `spell` from the effect like it does for `spells`.
`GrantedSpell`, `CastingGrant` and `SpellGrantOption` say the level of the cast as `cast_level`: the effect's, the spell's own level when it sets none, 0 for a cantrip.

`CastSpell` and `CastSpellOutsideCombat` take `granted_by`, the grant's source key.
With it, `GrantedCombatSpell` reads the spell with the grant's numbers (`rules.GrantedSpell`) at the grant's cast level, no slot is spent, and a limited grant spends `uses_cost` uses of its resource (`NO_USES` when fewer are left); the combat's undo gives the uses back (`actionEvent.GrantCost`).
Outside a combat a use is spent when the casting starts, so a long casting through a grant has spent it before it ends; a ritual-only grant casts with `as_ritual`.
A summoning spell is cast with the classes, not through a grant.

A `choice` of kind `cantrip` may name an `ability` (`int`, `wis` or `cha`): each cantrip picked for it is a grant of this kind, at will, with that ability and the choice's owner as source (the high elf's cantrip).
The cantrip is on the sheet's list, not prepared, so only the grant offers it unless the sheet has it another way, and it does not count in the class's cantrips.
Only the SRD effects write it: the table's menu has no `ability` on a choice.

### Spell modifier

`spell_modifier` (menu name "Opção de magia"; fields `applies_to`, `spell_change`, `from`, `value`, `dice`, `dice_sides`, `damage_type`, `count`, `resource`, `cost`, `when`, `text_pt`; `rules/spellmodifier.go`) is a cast option a feature offers for the spells it fits.
`applies_to` is `damage_spell` (a spell that rolls damage), `cantrip`, an SRD school key (`school:evocation`) or an SRD damage type key (`damage-type:fire`: a spell that deals damage of that type); `spell_change` is the one change:

| `spell_change` | Fields | What it does |
| --- | --- | --- |
| `damage_type_swap` | `from`: at least two different damage types | The damage of a type in the list becomes another type of the list, which the caster picks at the cast |
| `bonus_damage` | `value` (a formula, 1 to 99 once worked out) or `dice` with `dice_sides` (the bounds and sides of [extra damage](#extra-damage): 1 to 20 dice once worked out, of 4, 6, 8, 10 or 12 sides), never both; `damage_type`: empty is the spell's own | Adds a fixed damage, or dice to [one damage roll of the cast](play/casting.md#casting-in-combat) |
| `extra_dice_per_slot_over` | `count`: 1 to 6 | Adds that many dice of the spell's damage die for each slot level above the spell's own (none for a cantrip) |

`resource`, when set, is one the entry or its class defines (`.resource`, `bad_reference`): the option is ticked on the cast sheet and spends `cost` uses of it (the `cost` formula of `grant_action`, empty is 1, checked as there: it needs the resource, is at least 1 and is refused at `.cost` when the resource can never pay it).
Without a resource, `bonus_damage` and `extra_dice_per_slot_over` are always on and `damage_type_swap` is a free choice.
A feature has at most one (`.type`, `forbidden_effect`).
Checked at its fields: `.applies_to` and `.spell_change` (`bad_value`; `bad_reference` for a key the content does not have), `.from`, `.value` and `.dice` (`bad_formula`), `.dice_sides`, `.damage_type` and `.count`; the fields of the other changes, and these fields on any other type, are refused for the entry being written.
`Derive` fills `Derived.SpellModifiers` with the amounts worked out; a resource the character does not have at that level leaves the effect out.
An always-on fixed `bonus_damage` that fits a cantrip is also on the cantrip's attack line (`Derived.Attacks`) of a player's character; an NPC's lines stay plain (`Build.NotPlayerCharacter`).
On a [cantrip made with a weapon](play/casting.md#casting-in-combat) it goes on what the cantrip adds on the hit, not on the weapon's line.
Dice are never on the line or in `Attack.damage` (the line has no field for them): they show in the damage step.
How a cast and an attack roll apply it is in [Spells](play/casting.md#casting-in-combat).

### Ambush

`ambush` (menu name "Emboscada"; fields `applies`, `when`, `text_pt`; `rules/ambush.go`) is an edge against a target caught unprepared.
`applies` is `unacted_advantage` (advantage on attack rolls against a creature that has not taken a turn in the combat yet) or `surprised_critical` (a hit against a surprised creature is a critical hit).
Checked at its fields: `applies` is one of the two (`.applies`, `bad_value`); any field the type does not read (`value`, `resource`, `economy`...) is refused for the entry being written.
`Derive` sets `Derived.UnactedAdvantage` and `Derived.SurprisedCritical` to the key of the feature that gives each.
Surprise is the master's mark at the start of the combat, which the app already keeps ([Play](play/README.md)); "has not taken a turn" is the combat before it runs, or the first round before the creature's place in the order (`combat.HasNotActed`).
The advantage is a source of the attack roll ("Name: vantagem neste ataque") and the critical hit is the roll's `critical_on_hit`.

### Reroll

`reroll` (menu name "Rolar de novo"; fields `rolls`, `at_most`, `resource`, `cost`, `when`, `text_pt`; `rules/rolleffects.go`) lets a die be rolled again, and the new roll must be used (SRD 5.1).
`rolls` lists what it covers: `attack`, `check`, `save` (the d20) and `damage` (a die of weapon or spell damage).
Checked at its fields (`bad_value` unless said):

- `.rolls` is required, holds only those four words and names none twice;
- `.at_most` is the highest face that may be rolled again, 1 to 20;
- `.resource` is one the entry or its class defines (`.resource`, `bad_reference`);
- `.cost` is an Int formula, 1 when empty, and needs the resource; a literal below 1 is refused;
- `.value` and `.tags` are refused (a tagged effect is never applied, and a reroll has no hint to show).

`Derive` fills `Derived.Rerolls` in the order of the effects, from the ones whose `when` holds.
A reroll is left out when its resource does not exist at the character's level, when `cost` fails or gives less than 1, or when `cost` is more than the resource's maximum at that level.
A rule with no resource is free and has cost 1 in `Derived.Rerolls`.
The combat link carries them as `Traits.RerollRules` (`Applies`, `AtMost`, `Resource`, `Cost`, `Source`: the key of the feature that gives it).
How the d20 is asked is in [Held rolls](play/held-rolls.md#the-d20-rolled-again-by-a-reroll-rule); how the damage dice are rolled again is in [Attacks and damage](play/attacks-and-damage.md).

### Roll minimum

`roll_minimum` (menu name "Valor mínimo no dado"; fields `rolls`, `value`, `damage_type`, `when`, `text_pt`; `rules/rolleffects.go`) makes a die that shows less than `value` count as `value`.
`rolls` is the list of [Reroll](#reroll): `attack`, `check`, `save` (the d20) and `damage` (a die of weapon or spell damage).
Checked at its fields (`bad_value` unless said):

- `.rolls` is required, holds only those four words and names none twice;
- `.value` is a literal from 2 to 20 (`MinRollMinimum`, `MaxRollMinimum`), never a formula;
- `.damage_type` is a damage type of the content (`bad_reference`) and is accepted only when `rolls` is exactly `["damage"]`;
- `.at_most`, `.resource`, `.cost` and `.tags` are refused (a tagged effect is never applied, and a minimum has no hint to show).

`Derive` fills `Derived.RollMinimums` in the order of the effects, from the ones whose `when` holds.
The combat link carries them as `Traits.RollMinimums` (`Applies`, `Value`, `DamageType`, `Source`: the key of the feature that gives it).
The highest applicable minimum wins.
For a d20, Reliable Talent's 10 competes with the table's minimums, and a tie keeps Reliable Talent.
For a die of damage, a minimum with a `damage_type` counts only on the dice of that type, and one without counts on all of them.
A die of damage smaller than `value` counts as its own highest face.
A reroll comes first and the minimum counts the die that stays.
The minimum counts the die for every rule that reads it: the total, a critical hit or a miss on a natural 20 or 1, and the 1 or 20 of a death save.
Where each roll counts it is in [Held rolls](play/held-rolls.md#a-d20-that-counts-as-another-number) and [Attacks and damage](play/attacks-and-damage.md#the-damage-minimum).

### Critical range

`modifier` with the target `critical_range` (menu name "Margem de acerto crítico") sets the lowest natural d20 that is a critical hit.
The mode is `set` (an empty mode is read as `set`; any other is refused at `.mode`), and a literal `value` is 15 to 20 (`.value`); a formula is clamped to 15..20 when it is worked out.
The menu entry carries `only_modes`, `min` and `max`; the editor reads `only_modes` and locks the mode to "Definir", and the server refuses a mode or a value outside them.
`applies` is the scope: `weapon` (the default, as the SRD's Improved Critical), `spell` or `both`.
The list `critical_scopes` carries the three words; any other word is refused at `.applies`, and `applies` on any other target is refused at `.applies`.
`Derive` lowers `Derived.CriticalRange` (the weapon attacks) to the lowest of the range the SRD features give and the value of each `weapon` or `both` modifier whose `when` holds.
It lowers `Derived.SpellCriticalRange` (the spell attack rolls), which starts at 20, to the lowest value of each `spell` or `both` modifier whose `when` holds; Improved Critical and Superior Critical never lower it.
A tagged modifier is a hint only.
Combat reads `Derived.CriticalRange` for a weapon attack and `Traits.SpellCriticalRange` (0 is 20) for a spell attack roll.

## Table options

`TableOption` (`rules/overlay_option.go`) adds an option to one of the SRD's option sets.
Its key is `option:<set>:<slug>@mesa` and `Set` is the set the key names: `invocation` (the Eldritch Invocations), `pact_boon`, `metamagic` (the three Metamagic features), `fighting_style` (the fighter's, the additional one, the paladin's and the ranger's), `hunters_prey`, `defensive_tactics`, `multiattack`, `superior_hunters_defense` and `table_feature` (`optionSetDefs`; the menu's closed list `option_set_names` carries them with their Portuguese names).
`With` writes the option as a feature of the clone and appends its key to the `Options` of every SRD feature that offers the set (the offering features are copied first: the SRD's are shared), and to `offeredBy`.
So the choice engine needs nothing of its own: the picks are dealt in the pool of the set, a set with table options is not bound by the 20 keys of a listed `from` (the pool is computed), the option is a feature once picked (its effects apply while the character owns an offering feature), and the same option cannot be taken twice by name.

The set `table_feature` is for the option list of a class or subclass feature of the content (a table's maneuvers): `offered_by` is that feature's key (`feature:...@mesa`), and the option is appended to its `Options` and to `offeredBy`.
It is checked at `.offered_by` (`dangling_reference`: empty, not a table feature key, missing from the content, or a feature with no choice of features to join (a class feature of kind `classfeature` is never one, since options are added before them); `bad_value` when another set carries it), and the builder adds classes and subclasses before options.
A feature's own inline `options` and the options that name it share one pool, which the 60 of `MaxFeatureOptions` do not bound: the bounds are the table's (`MaxOverlayEntries`, 1,000 entries; 64 KiB an entry; `MaxOverlayEffects`, 6,000 effects) and 20 effects an option.
The 20 keys of `maxEffectList` bind only an explicit `from` list.
An option of this set is read as an inline option of its feature: it spends the resources the feature's entry or class declares, and reads the states they declare.

Checked at its fields: the key's set is known and equals `set` (`.set`, `bad_value`); `prerequisite.class_level` is a class of the content and a level 1 to 20, both or neither (`.prerequisite.class_level.class_key`, `.level`); `requires_option_keys` are SRD options of a set or table options, at most 10, never the option itself (`.prerequisite.requires_option_keys[i]`); `requires_pact` is a Pact Boon, the SRD's or a table option of `pact_boon` (`.prerequisite.requires_pact`); `requires_spell_key` is a spell of the content (`.prerequisite.requires_spell_key`); the effects are the menu's, but a `choice` is refused (`.effects[i].type`: an option does not ask for another choice).
Every prerequisite set must hold.
The pool lists an option that does not qualify with its reason and `Blocked()` (as the invocations' own prerequisites), and a sheet that picks it has the problem `prerequisite`; an option the sheet picked whose prerequisite is lost later stays on the sheet, stops applying its effects until the prerequisite holds again (as a feat does) and shows the issue `option_prerequisite` next to the choice problem `prerequisite`. The issue of a lost option or feat (`option_prerequisite`, `feat_prerequisite`, board 580-05) says each missing condition and what the character has, joined as a list, and names the character: "Asa Partida pede Guerreiro 7, e Tor está no 5: a opção só vale de novo quando Tor cumprir." (a feat ends "o talento só vale…"). The engine gives the conditions with the issue (`Issue.Lost`, never in JSON) and the characters service builds the sentence on each read, for that reader; the sheet stores no sentence of it. What the sheet stores of an issue (known issues) is its identity, `Issue.ID`: the code, the field and the exact sentence for any issue, and for a lost option or feat the code, the name of the list its pick is in (`full.feat_keys`, `full.feature_choice_keys`, without the pick's place) and the entry's own key, which the sheet holds anyway. So it reads the same whatever the table hides or archives before or after the save, the same issue is still the same one when its sentence changes (a level short of the one asked, an edited name, an entry hidden or shown), and when its pick moves (a swap at a level-up takes an earlier pick out and the later ones move down; the field of the issue keeps the place, as the sheet marks the row by it). A stored row that holds the issue's sentence (`O personagem não cumpre mais o pré-requisito de <nome>: …`) is the same issue as the lost entry it names (`rules.KnownIssues`, the one function that says which of a sheet's issues its known issues hold; every reader of them goes through it). Such a row is taken by the code, the list and the fixed start of the sentence, not by the pick's place, and each row holds one issue: the rows whose sentence names an entry go to that entry first, then each row left goes to one lost entry of its code and list that no row names (the master may have renamed it), the one at the row's own place first, in the order of the issues. So a second entry of the list lost later is new, and its notice is told; the next save writes every row as an identity. Every call that sends a derived sheet tells the sentence for its reader (the character's read, `PreviewCharacter`, `PreviewLevelUp`), and the sentence says what the sheet shows once the lost entries stopped applying. What is lost is judged again over the sheet that remains: `derive` makes the sheet with everything applied, judges the feats and the options, makes it again without the lost ones, and judges again, until nothing new is lost (an entry once lost stays lost, so there is at most one pass for each entry: a sheet that loses nothing is made once, and one that loses entries is made once more for each pass that finds one). A feat that asks for the Strength another lost feat gave, or an option that asks for an option a lost feat offered, is lost too: it has its issue, stops applying, and its sentence says what the final sheet shows: every condition the entry lacks there, also one that fails only on that sheet (the Strength a lost feat gave), and not one the sheet meets. A lost entry that stays listed does not count as owned for another entry's prerequisite, and the sentence says of a pact or an option it asks for that the sheet lists and does not apply "que Tor não aplica agora" ("Postura do Lobo pede Postura do Touro, que Tor não aplica agora: …"), against "que Tor não tem mais" for one the sheet does not list. An option picked for a lost feat's own choice (an SRD style the feat offered) reads as lost, not as "não vale para este personagem": it stays listed, gives nothing, and its issue says "Estilo de Luta: Defesa pede o talento X, que Tor não aplica agora: a opção só vale de novo quando Tor cumprir." (`LostPrerequisite.offeredBy`). A lost option's issue is tied to the entries the option lives in (`tieToOwners`), so the edit of its feat or class tells it in the changed notice; a feat taken through a choice is named at its pick, `full.feature_choice_keys[n]`. The stored identities go to the master only; the server works them out again on every save. A condition on an entry a player may not read (RN-23) is written "Exige uma condição que a mesa não mostra." in the choice list and "pede uma condição que a mesa não mostra" in a player's issue, with no key, name or number, once for all the hidden conditions and last in the list (its place would say which kind it stands for); a list of races with a hidden one names the races the player may read, as the feat's picker does; the master reads it named (option prerequisites name no hidden entry; a feat's player copy shows the same for its class level, pact, spell and options). A spell the character knows is the same on an option and on a feat: a cantrip, a known, a prepared or an always-prepared spell, or a granted spell that counts as known (a race's or a feat's); a spell cast from an item does not count. A class level is the sum of the sheet's entries of that class on both paths. An option may ask for an option of a feature built later in the overlay (the options asked are judged once every entry exists); two options that wait for each other are refused at `.prerequisite.requires_option_keys[i]`.
A known limit of that match: a stored sentence row of an entry fixed with no sheet save (no longer lost, not renamed) cannot be told from a renamed one, so another entry of the same code and list that becomes lost before the next save takes it, and its notice shows only after that save.
An archived or switched-off option is left out of the pool unless the sheet already has it.
An inline option (an entry of `TableFeature.options` of a class or subclass feature, or of a feat's own list) has the same `prerequisite` (`TableFeature.prerequisite`, field 7), judged by the same code: the choice lists it blocked with its reason, and a sheet that holds it after the prerequisite is lost keeps it and shows the problem `prerequisite`.
It is checked at `.options[i].prerequisite...` after every option of the list is known, so an option may ask for a sibling.
The prerequisite is refused on a feature that is not an option (`.prerequisite`, `bad_value`) and on an option of a trait, which is a one-time choice of one.
A class feature of kind `classfeature` has no option list, so it has no prerequisite on options.
A player's copy leaves out the hidden keys the prerequisite names.

## Table class features

`TableClassFeature` (`rules/overlay_classfeature.go`) adds a feature to a class, the SRD's or the table's, at a class level.
Its key is `classfeature:<slug>@mesa`; it carries `Class`, `Level` (1 to 20), an optional `Replaces` and the feature body (name, text, effects).
`With` writes it as a feature of the class and `applyClassFeatures` puts its key in the class's row of that level, the same row a feature of a table class sits in, so Derive, the choice engine, the level-up and `play` read it where they read the class's own features, and a subclass level row is built the same way (rows keyed by class level).
The SRD's rows are shared, so a row is copied before it changes.
`Replaces` is a feature of the class (an SRD one or another table class feature) that leaves the rows from the entry's level on, as the `replaces` effect hides lower tiers; the entry is refused if the class has no such feature at that level or later, or if it came earlier ("a character never loses what it already had"), and a feature replaced twice is refused at the second entry (in key order).
A switched-off entry is skipped entirely: the class reads as it did without it, and the replaced feature stays.
An archived entry still applies to the sheets that have the class.
Checked at its fields: `.class_key` (a class of the content), `.level` (1 to 20), `.replaces_feature_key`, `.desc_pt`, `.effects` and `.summon`.
A class feature may carry a `summon` (`TableClassFeature.summon`).
It brings creatures to every character that has the feature at its level.
It is checked and cast as a [table feature's summon](#table-feature-summons).
Its `resource_key` is a resource the entry's own `resource` effects define, or one of its class or the SRD.
A player reads only its `creature_keys`.

## Table creatures

`TableCreature` (`rules/overlay_creature.go`) is an SRD creature with a few adjustments.
Its key is `creature:<slug>@mesa`.
It names a `BaseKey` (an SRD creature such as `monster:wolf`) and changes `HitPoints`, `ArmorClass`, `DamageBonus`, the ability scores, the speeds and the size, and adds `Traits`, `Attacks` and text actions; the rest of the stat block is the base's.
Its numbers can be formulas of its owner (below).
`With` copies the base's stat block, applies the adjustments and registers the copy under the entry's key, so the creature resolves where an SRD creature does: `MonsterDerived`, `CreatureByKey`, `MonsterPlan`, `ListCreatures` and the combat.
The base is never written: the SRD's maps are copied before the first table creature goes in.

| Field | What it does | Limit |
| --- | --- | --- |
| `BaseKey` | The SRD creature it is made from. A table creature is never the base of another. It never changes after the entry is created (`immutable` at `table_creature.base_key`) | Must exist in the SRD (`dangling_reference` at `.base_key`) |
| `HitPoints` | The creature's maximum hit points. 0 keeps the base's. The base's hit dice stay and its hit points roll is dropped | 1 to 9,999 (`MaxCreatureHitPoints`) |
| `ArmorClass` | The creature's armor class. 0 keeps the base's. The kind and the notes of the base's armor class are dropped | 1 to 40 (`MaxCreatureArmorClass`) |
| `DamageBonus` | A whole number added once to the first damage part of every attack action, so each attack of a Multiattack gets it. 0 adds nothing. A flat damage stops at 0, and dice that end in `+MOD` are left as they are. The text of the action stays the base's | -10 to 30 |
| `Traits` | Traits added after the base's special abilities: a name and a text; the names that take effect are listed below | At most 10 (`MaxCreatureTraits`); a name of 1 to 80 characters on one line; a text of 1 to 4,000 characters |
| `HitPointsFormula`, `ArmorClassFormula`, `DamageBonusFormula` | Formulas of the owner that replace `HitPoints`, `ArmorClass` and `DamageBonus` | Results clamped to 1 to 9,999, 1 to 40 and -10 to 30; a result beyond the engine's limit (`formula.MaxResult`, 10,000 in absolute value) is a failed formula and the static value stands |
| `AttackBonusFormula` | The to-hit of the base's attacks, and of an own attack with no `ToHit` | Clamped to -10 to 30; a result beyond the engine's limit is a failed formula and the base's value stands |
| `Attacks` | Attack actions added after the base's, keyed `<creature key>#<slug of the name>`, with an attack roll. Not part of the base's Multiattack. An attack may carry a `hit_rider` ([Hit rider](#hit-rider)). A melee attack has a reach (0 is 5 ft., to 30) and no range; a ranged one has a range (1 to 600) and a long range (0 or up to 1,200). The dice are 1 to 20 of a d4, d6, d8, d10, d12, d20 or d100. `DamageType` is a `damage-type:` key of the SRD | At most 8 (`MaxCreatureAttacks`, `limit` at `.attacks`); a name as a trait's, not repeating a trait, a base action or another attack |
| `DamageMods` | Resistances, immunities and vulnerabilities, added to the base's lists (rules under the table). | At most 12 (`MaxCreatureDamageMods`, `limit` at `.damage_mods`) |
| `AbilityScores` | Scores that replace the base's; an absent or zero one keeps it (see below) | 1 to 30 (`MaxCreatureScore`); `bad_value` at `.ability_scores.<ability>` |
| `Speeds` | Walk, fly, swim, climb and burrow speeds that replace the base's; an unset one keeps it, and 0 is a speed | 0 to 600 (`MaxCreatureSpeedFt`); `bad_value` at `.speeds.<speed>_ft` |
| `Size` | The size, on the stat block and on the combatant; empty keeps the base's | A size of the SRD; `bad_value` at `.size` |
| `TextActions` | Actions that are a name and a text, added after the attacks; no roll, damage or saving throw | At most 8 (`MaxCreatureTextActions`, `limit` at `.text_actions`); a name as a trait's, not repeating a trait, action or attack; a text of 1 to 4,000 characters |
| `MendingDice` | The hit points the Mending spell gives back, kept on the entry | Dice alone such as `2d6`: 1 to 20 dice of d4, d6, d8, d10, d12, d20 or d100; `bad_value` at `.mending_dice` |

The scores count for what the base's stat block does not list: checks, saving throws, the initiative bonus and passive Perception, and for the jumps.
They change no to-hit, damage, listed saving throw or listed skill, and the hit points stay.
Like the `DamageMods`, the scores, speeds, size, text actions and Mending dice are read from the entry, so an edit changes the creatures already given; one in a combat keeps the speeds, size, jumps, initiative bonus and hit points it joined with, while its saves, checks, passive Perception, stat block and text actions follow the entry, as the resistances do.
The creature editor has no field for them: it keeps what the entry holds, which comes from a content pack or the API.

The rules of `DamageMods`:

- Each entry has a `kind`: `resist`, `immune` or `vulnerable`.
- Its `damage_types` are `damage-type:` keys of the SRD, each once, at least 1.
- Its `qualifier` is empty, `nonmagical`, `nonmagical_unless_silvered` or `nonmagical_unless_adamantine`, mapped to the `srd51.Qualifier*` words in one table.
- A qualifier is only on `resist` or `immune`, and only when every type is bludgeoning, piercing or slashing.
- Each entry becomes a `srd51.MonsterDamageMod` with an English note like the SRD's.
- The stat block and combat read it as an SRD one.
- An entry is added to the base's lists and never replaces or narrows them.
- If the base already resists a type, a qualified entry for that type does not remove the base's resistance.
- The entries are read from the content's entry by key, not kept per owner, so editing them changes the creatures already given.
- A snapshot of a creature's numbers does not hold them: `ResolvedDerived` ignores any `DamageMods` in it (`trusted` takes them from the entry).
- Violations: `bad_value` at `.damage_mods[i].kind`, `.damage_types` or `.qualifier`; `bad_reference` and `bad_value` at `.damage_types[j]` (not an SRD damage type, repeated).
- A bad kind or a bad damage type is the only violation of its entry: the qualifier is not judged then.

### Formulas of the owner

A formula is compiled once, when the overlay is built, with `formula.Compiler.WithSlot`, and kept on the creature's entry.
A formula that does not compile, or calls a function that does not exist, is `bad_formula` at its field, such as `.attacks[2].to_hit`.
The environment is `OwnerEnv`: `level()`, `classLevel("<class>")`, `prof()`, `mod("<ability>")`, `score("<ability>")`, `armor()`, `shield()` and `speedwalk()`, with `floor`, `ceil`, `min` and `max`.
It may also call `slot()`, the circle of the spell slot a spell was cast with.
A creature given to a character was not made by a slot, so `slot()` is 0 in its formulas; one a spell summoned has the circle of the slot it was cast with.
`slot()` is legal only in these fields; an effect, a condition and every other formula refuse it.
The formulas count in the overlay's formula budget.
The specific beats the general: an own attack's `ToHit` wins over `AttackBonusFormula`, and its `DamageBonus` over the creature's damage bonus.
An own attack with neither has +0 to hit and the creature's damage bonus.

`Content.ResolveCreature(key, env, slot)` runs the formulas for an owner (`OwnerEnv(derived, shield)` makes the environment from a derived sheet) and clamps each result to its field's range.
A result beyond the formula engine's limit (`formula.MaxResult`, 10,000 in absolute value) is a failed formula, not a clamped one.
A formula that fails when it runs keeps the static value and is named in `ResolvedCreature.Failed`.
`Content.ResolvedDerived` builds the stat block and the plan of the actions from the result; it takes the base, the name, the traits and the shape of the attacks from the entry, and only the numbers from the value it is given.
`ApplyResolved` writes a result on the base's stat block the same way the static adjustments are written, so a creature with no formula has the same block with or without an owner.
`CreatureHasFormulas` says whether an entry has any formula.
The content's own block for a table creature (`MonsterDerived`) runs no formula: its own attacks have +0 to hit and the static damage bonus.

A trait name is refused (`bad_name`) when it repeats a trait or an action of the base, compared word by word (the letters `a` to `z` and digits, ignoring case and what is between the words), or when it is `Magic Weapons`, `Spellcasting` or `Innate Spellcasting`, ignoring case, because the engine reads those names.
The app never reads a trait's text. A trait with one of these names takes effect as the SRD's does, and a trait with any other name is text only:

| Name | How it is compared | Effect |
| --- | --- | --- |
| `Angelic Weapons`, `Hellish Weapons` | written exactly so | the weapon attacks are magical |
| `Devil's Sight` | written exactly so | the Devil's Sight sense, when the base has darkvision |
| `Echolocation`, `Blind Senses` | written exactly so | the base's blindsight needs hearing |
| `Pack Tactics`, `Magic Resistance`, `Sunlight Sensitivity`, `Sunlight Weakness`, `Evasion`, `Flyby` | word by word, ignoring case and what is between the words | the same as the SRD trait |

An added `Legendary Resistance` has no effect, as it carries no uses per day; the base's own keeps working.
An adjustment out of its range is `bad_value` at its field, a trait text out of its length is `bad_text` and too many traits is `limit`.
The checks run before anything is built, so a creature reports every refusal at once.

A table creature is left out of every use that depends on the base's challenge rating and XP, which the adjustments may not keep:

- The encounter evaluator, the generator and the swaps (`EvaluateEncounter`, `GenerateEncounter`, `EncounterSwaps`) read the SRD's creatures only.
- The summon choices of the SRD spells (`CheckSummon`) accept SRD creatures only; a table spell's `summon` also accepts table creatures.
- The Wild Shape forms (`WildShapeForms`) are SRD beasts only.
- The encounter tools refuse a table creature's key as unknown content, because `HasCreature` is true for SRD creatures only.

An archived or switched-off entry keeps resolving.
A creature already held, or an NPC made from it, keeps working.
`Content.Creatures()` lists the table's creatures with the marks.
`Content.Hidden` is true for it, as for any other kind (see [Switches](#switches-and-hidden-keys)).
The server does not use that predicate for a table creature: a player reads one only when a character of theirs holds a live creature of its key, whatever the entry's state ([characters](characters-table-content.md#table-creatures)).

## States

A `state` effect defines a state; the character's player turns it on and off.
`Derive` lists the states of the sheet in `Derived.States` (key = the feature's key, `#`, the state's name) and gives each an action in `Derived.Actions`, with `state_key` and `state_active`, so the card is the one of a granted action: "Ativar" spends the economy and the use of `resource`, "Encerrar" costs nothing.
Which states are on is not on the sheet but a session input, `Build.ActiveStates` (the keys, kept per character; see [Characters](characters.md#temporary-states)); a key no state effect of the sheet defines is ignored.
Mage Armor's armor class (`MageArmorAC`), worked out outside the combat, counts the states that are on, as the sheet does.
A `duration_rounds` formula that fails when it runs leaves the state listed with no duration, so it lasts until it ends, and records an issue that says so.
The state stays listed because one that is on must stay on the sheet to be ended.

**The gate.** `while` is on `resistance`, `roll_mode`, `extra_damage`, `weapon_rule`, `pseudo_weapon` and `hit_rider` (`natural_attack` and `flag` take `when` only) (`gatedEffectTypes` in `rules/gate.go`), and `when` of any type may read `active("name")`, a Bool that is true while the state of that name in the same entry is on.
A name belongs to the entry of the effect, as a resource name does: `.while` and `active("x")` name a `state` effect of the same class, subclass, race, subrace, background or feat (refused `bad_reference`).
`active()` is refused in a formula that is not a condition (`bad_formula`).
A gated effect whose state is off does nothing and is not listed (a resistance is listed only while its state is on).
To gate another type: add it to `gatedEffectTypes` and `while` to its fields in the menu (`state_ref`); a Derive step that asks `applies` needs nothing else.

**Weapons.** `weapon_rule` and `pseudo_weapon` are read where the sheet builds a weapon line (`attacks.go`), so the attack list, the attack roll and the damage roll agree.
A pseudo-weapon's line has the key `pseudo:<feature key>` (`#2`, `#3` for a feature's further ones) and is proficient; a weapon rule that names no ability keeps the weapon's.

## The class

The ADR-0018 contract: hit die (6, 8, 10 or 12), two saves, skills, proficiencies, multiclass prerequisites, the subclass level (3 if unsaid) and exactly 20 table rows (proficiency bonus, which defaults to the SRD's, the features, cantrips, spells known and slots).
The ability score improvement levels default to 4, 8, 12, 16 and 19; the server writes the features `<class>-ability-score-improvement-<n>@mesa`, which the engine finds by key like the SRD's.

**Casting.** `none`, `full`, `half` or `pact`; the ability; `known` or `prepared`; and the list: an SRD class's (or a table class's own), plus the spells that cite the class.
A class with a list of its own (`list_from` empty) can also name SRD spells in `casting.srd_spell_keys`, which join the table spells that cite the class (an apprentice-like class built on Cure Wounds, Aid and Revivify).
Each key is an SRD spell (`spell:<index>`, never a table key), named once, and a class names at most `MaxClassSRDSpells` (400, checked with the other budgets).
A class that reuses another list (`list_from` set), a class that does not cast and a third caster's subclass have none: the refusal is `bad_casting` at `casting.srd_spell_keys`; an unknown or table key is `dangling_reference` and a repeated one `bad_value`, at the key's index.
The builder puts the class on the `Classes` of a copy of each named spell, so every reader of the list follows: the "Magias" page and its learnable filter, the catalog entry's `class_keys`, what a class prepares or learns, the level-up check and the sheet's `spell_not_on_list`.
The number of prepared spells is a formula (default `max(1, mod + level)`, with half the level for the half caster).
The "Conjuração" feature is written by the engine.
Before the level casting starts the columns are zero; after, they have slots (a single slot level for pact).

**Third caster.**
It is the casting of a subclass (`CastingThird`), as in the SRD: the parent class does not cast, and the subclass brings the table of cantrips, spells and slots for each level from the level it starts to 20.
The multiclass rule (`multiclassSlots`) counts the full caster's whole level, half of the half caster's and a third (rounded down) of the third caster's, and reads the slots from the SRD full caster table, never a table class's.
Alone, the caster uses its own table.

**Subclass.**
It carries the parent class (SRD's or the table's, which never changes), the features by class level, the optional third-caster casting and the always-prepared spells by class level, which do not count against the prepared limit.
The choice level is the parent class's.
The SRD's Fiend patron is the exception: its spells are an expanded list (`expanded_list_corrections` in `effects/corrections.json`), so they only join the warlock's list, to choose from, and count against the spells known.
A table subclass does the same with `spells_expanded`: its always-prepared spells (and their class levels) are then not given, they join the class's list for a character of that subclass, and the picker's sources (`SpellSources`) offer them from their class level on.
The builder puts the subclass on the `Subclasses` of a copy of each spell, as the SRD data does, so the sheet, the level-up check and the picker read one rule.
The flag needs the subclass to name spells; without any it is refused at `table_subclass.spells_expanded` (`bad_value`).
The catalog lists no always-prepared spell for an expanded subclass.

## Race, subrace, background

- **Race and subrace** (2014 format): ability bonuses, size, speed, darkvision (a sense of the race itself), languages and how many to choose, and the traits as features with effects from the menu. The bonuses the player places come as `choice_bonuses` (one set, each bonus 1 to 4, at most six) or as `choice_bonus_sets` (up to four sets of 1 to 6 bonuses of +1 or +2, no two the same; a race has one or the other, refused at `.choice_bonus_sets`): the player picks them in "Escolhas", as the half-elf's +1s: a choice of the set when the race has several (`race:x#bonus-set=bonus-set:1`) and, for each distinct bonus of the set, a choice of as many abilities as the set has of it (`race:x#bonus-2=ability:str`). Each ability takes one bonus (a repeated pick is refused as unmet and gives nothing, and the other choices do not offer the ability), `Derive` adds the picks to the race's own bonuses, and the issue `race_bonus` says so until the picks fill the set. A sheet that placed the bonuses in the manual ones before they were picks, covering a set, stands for the picks. `sizes` (`Small`, `Medium`, once each, with the race's own `size` among them) are the sizes the player picks one from, kept in `FullSheet.size`; empty is the race's own size, a size the race does not offer is the issue `race_size`, and `Derived.Size` is the size that counts (the Small heavy-weapon reminder and the combatant's size read it).
  "+2 and +1 of your choice" is the master's option (`ChoiceBonuses`, a single set): the player picks the abilities in "Escolhas" and `Derive` warns (`race_bonus`) until they are picked.
  A subrace adds its bonuses and traits to the race's, unless it replaces some:
  - `replaces_trait_keys` lists traits of the parent race (SRD or table) that the subrace takes the place of.
    Each key must be a trait of the parent race and appear once.
    A wrong key refuses the entry at `table_subrace.replaces_trait_keys[i]`, naming the key.
    The list has at most 60 keys (`MaxTraits`).
    A replaced trait is not owned by the character; see [Characters: table content](characters-table-content.md#the-sheet-of-a-race-and-a-subrace).
  - `replaces_ability_bonuses` swaps the race's ability bonuses whole for the subrace's.
    The fixed ones and the ones the player places (`choice_bonuses`, `choice_bonus_sets`, the half-elf's picks) are never added under the subrace's.
    The sheet asks no pick for them.

  How the sheet merges the two is in [Characters: table content](characters-table-content.md#the-sheet-of-a-race-and-a-subrace).
- **Background:** two skills, tools, languages to choose, the equipment as text and the feature, usually a note. Up to 4 `groups` (`background_groups.go`) let the player pick some of a few skills, tools (the SRD's tools, vehicles and kits, and typed gaming sets) or pieces of equipment. A pick is `<background>#group:<signature>=<value>` in `feature_choice_keys`; the signature is a hash of the kind, the number of picks and the sorted options, so a reorder keeps the picks and an edit orphans them (a stale pick is accepted by `Validate` and counts for nothing; the group asks again). The skills a background names plus the picks of its skill groups are 2.
  A table background's equipment reaches `Derive` (`background_equipment_pt`).

## Feat

`TableFeat` (`feat:<name>@mesa`) has a name, text, a `FeatPrerequisite` and effects (the feat owns them; it has no features).
The prerequisite is all of: minimum scores that must all be met, scores of which one is enough, a proficiency key, "can cast at least one spell", a race or subrace key or a list of them of which one is enough (a subrace satisfies its parent race's key; a feat sets the key or the list, never both, and the list repeats no key), a size (`Tiny`, `Small`, `Medium` or `Large`, the one the sheet counts), a feature, trait or feat key the character must not have (never the feat itself), a total level, a level in one class (`class_level`: the class's own levels, not the total), a Pact Boon the character has (`requires_pact`), a spell it knows (`requires_spell_key`: a cantrip, a known, a prepared or an always-prepared spell, or a granted spell that counts as known; never a spell cast from an item) and options it has picked (`requires_option_keys`, at most 10, each one asked).
The last four are the same conditions a table option asks (below), checked by the same field rules (`checkPrerequisiteFields`): a class and a level go together, the pact is a Pact Boon, the spell and the options exist.
The SRD states only ability minimums for feats (SRD 5.1, Feats, Grappler), and gates Eldritch Invocations by class level, Pact Boon and cantrip (Warlock, Eldritch Invocations); the table may gate a feat the same way.
Each key must exist, SRD or table; the table refuses a wrong one at its own field of `prerequisite`, when the master writes the feat and when a pack brings it.
`Content.Feats`, `FeatOptions(build)` and `CheckFeat` answer who qualifies and what they lack (`FeatUnmet`; the kinds `race`, `size`, `lacks_feature`, `class_level`, `pact`, `spell` and `option` are among them).
The Pact Boon and the options are judged on what the sheet owns, as `lacks_feature` is.
The guided level-up judges a lacked feature before the feat's own grants.
The sheet judges it on what the character owns (`lostFeats`).
A feat whose prerequisite the character loses later (a class level, a pact, a spell or an option no longer held) stays on the sheet, is not applied and shows the problem `feat_prerequisite`, as one that lost a score does today; it applies again once the character meets it.
The guided level-up refuses an unmet feat with `LEVEL_UP_REFUSAL_REASON_FEAT_PREREQUISITE`.
A feat chosen inside a level-up is refused with `LEVEL_UP_REFUSAL_REASON_FEATURE_CHOICE`.
The choice paths, feat choices at creation included, refuse it with `CHOICE_REFUSAL_REASON_PREREQUISITE_UNMET`.
A player never reads the name of a hidden race, feat or feature, in a key or in a text.
That holds for the player's copy of a feat, the level-up options and the texts of the feat-choice cards.
A feat that asks only for hidden races is not offered to a player and is not in their copy, because without the races its prerequisite would read as none.
A feat that asks for some visible races and some hidden ones names the visible ones only.
A condition on something the player may not read comes with `hidden` (`FeatUnmet.hidden`, `FeatOption.lacks_feature_hidden`) set and the key and name empty, so the app shows a neutral condition, never a name.
The `race` kind is hidden only when every asked race is.
The master's view is never hidden.
What a sheet has is named to it: the race, subrace, feat or feature it holds, and the traits, features and options of the entries it keeps.
That holds in the level-up options, the cards and the player's copies of the entries.
A condition on a hidden feature the sheet does not have reads as a text that names nothing, never as no condition.
The SRD's feat (Grappler, from `5e-SRD-Feats.json`, effects in `effects/feats.json`) is in the same `feats` map.
`Build.Feats` are the keys a character took: `Derive` adds their effects and lists each among the features (source "Talento").
A character that no longer meets the prerequisite of a feat it holds keeps the feat on the sheet with the issue `feat_prerequisite`, and its effects do not apply until it meets it again.

## Weapon

A table weapon (`weapon:<slug>@mesa`, `TableWeapon`, kind 11) is a weapon the SRD's equipment list lacks. Once the entry exists it is an equipment row of the weapon kind under its own key (`rules/overlay_weapon.go`): the sheet's weapon list, the attack lines, the proficiency by category and the `weapon_rule` and power attack filters by weapon property read it as they read an SRD weapon. It is mundane: a magic weapon is an item, a separate area.

| Field | Rule |
|---|---|
| `category` | `simple` or `martial`, required (SRD 5.1, Equipment, Weapons: the proficiency by category). |
| `ranged` | Ranged or melee, as the SRD's `range` column. |
| `damage`, `damage_type` | Dice of 1 to 20 dice of 4, 6, 8, 10, 12 or 20 sides, or a flat 1 to 99; a damage type of the content. |
| `two_handed_damage` | Required with the property `weapon-property:versatile` and refused without it. |
| `properties` | `weapon-property:` keys of the content, each once, at most 10. |
| `normal_range_ft`, `long_range_ft` | Feet, as the SRD's rows. Required for a ranged weapon and for a melee one with the property `thrown` (the long range at least the normal, both up to 1000); refused on any other melee weapon, whose reach is 5 feet, or 10 with `reach`. |
| `weight_oz`, `price_cp` | The table's notes (ounces up to 160000, copper pieces up to 100000000). The engine does not count them yet. |

Archiving or switching a weapon off takes it out of a player's catalog and `ListTableEntries`, unless a sheet of theirs carries it (it then stays, marked); a sheet that carries it keeps the attack line. The migration `00336` widens `campaign_content_kind_valid`.

## Spell

A table spell has spell level, school, casting time, range, components (with the material), duration, concentration, ritual, classes, text and "at higher levels", plus the target (`SpellTarget`): one creature, several (with one more per level above), an area (cone, cube, cylinder, line or sphere, in feet, in steps of 5; an area takes no spell attack) or only the caster.
Time, range, duration and components have input-only types without the fields `With` would ignore.
Optionally it has an attack, a saving throw (half or nothing), damage (extra dice per level above or per cantrip tier) and healing, whose dice are plain (`8d6`, no bonus) and of a die the table rolls (d4, d6, d8, d10, d12, d20 or d100, the dice `platform/dice` rolls).
`With` writes the tables in the SRD format and uses the same constructor, so `SpellDetails` equals the SRD spells' (`DamageAt`, `HealAt`) and combat resolves a table spell the same way.
The target is `SpellDetails.Target` (`IsArea()`, `AnyNumber()`, `MaxTargets(level, spellLevel)`); the engine stores the size in feet and writes the label (`LabelPT`, "Cone de 4,5 m").
How an SRD spell's target is decided is in [Characters](characters-table-content.md#spell-targets-and-the-magias-page).
A spell never crosses between cantrip and leveled spell on an edit (the sheet stores them in different lists); the server refuses that change.

A cantrip may be a melee weapon attack (`weapon_attack`, `rules/weaponcantrip.go`): damage on the hit (`hit`), on a second creature within 5 to 30 feet (`second`) and when the target moves (`on_move`), at least one.
Its dice grow by the cantrip tiers (character levels 1, 5, 11 and 17): `dice` at level 1, which may be empty, plus `per_tier` for each tier; only `second` may add the spellcasting modifier.
The spell is a cantrip of one action on one creature, at touch or a distance, with nothing else that resolves it.
`Derive` gives a caster one line per melee weapon line (carried weapons and a bow's melee use apart) and melee `pseudo_weapon`, never the unarmed strike or a `natural_attack`: the weapon's line with the key `<spell>@<weapon line>`, the shorter of the two reaches and what the spell adds (`CastAddsPT`, `CantripAdds`).
`Attack.WholeAction` answers for the economy: such a line takes the whole action, as an attack cantrip does.
It is readied as a spell (with concentration), is no opportunity attack and no extra action of Haste, and armor without proficiency disables it.
`RollAttack` rolls it as the weapon's attack and adds the `hit` dice ([Attacks and damage](play/attacks-and-damage.md#a-cantrip-made-with-a-weapon)); `RollDamage` rolls `second` on the creature picked ([The second creature](play/attacks-and-damage.md#the-second-creature)); `on_move` is not rolled with the attack: it is rolled when the marked creature moves ([The mark of a move](play/attacks-and-damage.md#the-mark-of-a-move)).

The spell-list question "is this spell on this class's list?" has one answer, `content.onList` (`spell.classes` plus the list the class reuses); `Derive` and level-up use it.
The catalogue answers from the other side, `spellClasses`.
`Validate` does not look at lists: an off-list spell is a `Derive` `Issue`.
Combat uses `Spellcasting.SpellList`, the list the caster reads: the class's or, for a third caster, the class the subclass casts from.

## Switches and hidden keys

The master switches classes, subclasses, races, subraces, backgrounds, spells, feats, options, class features and creatures on or off per campaign, SRD and table alike; everything is on by default.
The master switches creatures on the options screen, in its "Criaturas" group.
The creature editor has the same switch.
`Overlay.Off` carries the switched-off keys to `With`, which stores them on a copy and ignores a key that is not switchable (`Content.Switchable`).

- `Content.Off(key)` is the key's own switch.
- `Content.Hidden(key)` is what the player does not receive: archived, switched off, the subclass or subrace of a class or race that is switched off or archived, or a trait, feature, background feature or option of a hidden race, subrace, class, subclass or background (`Content.Owners` names those).
  A trait that several races share, and an option that several classes offer, is hidden once all its owners are.
  The children keep their own switch, so turning the class back on returns each subclass as it was.
- A parent only hides the children of whoever does not have it: `Content.OffKeys(build)` lists the switched-off keys a sheet uses, and a subclass (or subrace) under a switched-off class (or race) counts only when the sheet does not have that class (or race).
  A sheet that already has the switched-off class keeps reaching its subclass level; a new sheet cannot take the class, so not the subclass either.
- `Content.ForPlayer()` is the content as a player reads it: the feat-choice cards and the feats of the level-up options built from it name no hidden entry.
- `Content.AnyHidden()` lets a caller that only filters skip the work when nothing is hidden.

## "A classe mudou"

A change to table content takes effect at once, also on locked sheets.
`Content.ChangedSince(build, savedRevision, baselines)` lists the table entries a sheet uses that changed after the revision it was saved at; each entry stores the revision and date of its own last change (an archive is not a change).
`Derive` ties every notice to the table entries it depends on (`Issue.Keys`: the entry of the field it points to, and the entries the number is computed from, such as the classes in a skill count or all the keys in a formula that failed), so the server can show, for each changed entry, only the new notices whose keys include it.

`Issue` also carries `ChangeMessage` and `ChangeSubject`: the sentence of the same notice told as a change, without the entry's name, and the class or subclass it is about.
Only notices tied to a table entry have one.
The server builds the final sentence where the changed entry is known (`changeSentence`): the name enters only when the sentence is about the very entry that changed.
The sentences:

| Subject | Sentence |
| --- | --- |
| Skills | "Guardião do Vale agora dá 2 perícias no nível 1; esta ficha tem 3." (with another skill source: "O total de perícias para escolher agora é 4; esta ficha tem 3.") |
| Cantrips | "Mago agora conhece 3 truques; esta ficha tem 4." |
| Spells known | "… agora conhece 5 magias; esta ficha tem 6." |
| Spells prepared | "… agora prepara 4 magias; esta ficha tem 5." (the third caster is named by its subclass; with several sources: "O total de magias preparadas agora é 4; esta ficha tem 5.") |
| Subclass level | "Guardião do Vale agora escolhe a subclasse no nível 5; esta ficha tem nível 3 nela." |
| Multiclass | "Guardião do Vale agora pede outras habilidades para multiclasse; os desta ficha não cumprem." |
| SRD option no longer offered | "Guardião do Vale agora não oferece a escolha Estilo de Luta: Defesa; ela não vale mais nesta ficha." The notice is tied to the entry whose feature offers options of the same SRD set; if none offers it any more, there is no entry to blame and it does not appear in "A classe mudou". |

A sentence says what the entry gives today and what the sheet has, in the singular when it is 1.
Other notices (a spell that left the class list) use their own sentence.
The neutral sentence in `DerivedSheet.issues` keeps the notice's identity (`code`, field and sentence) and holds in a draft.

## The class editor's data

Two reads give the class editor everything it needs, so the browser computes nothing:

- **`TableDefaults`** returns the SRD proficiency bonus per level (+2 at levels 1 to 4 up to +6 at 17 to 20), the ability score improvement levels, the subclass level (3) and a 20-row table per casting type: none, full, half, pact and a third (the subclass's), each "knows" or "prepares".
  Each row is a `TableClassLevel` ready to be the class's `levels` (features empty): bonus, cantrips known, spells known and the nine slot counts.
  The numbers are read from the SRD itself, never from the campaign's content: full and third use the Wizard/Cleric's, half the Paladin's (starts at level 2), pact the Warlock's, "knows" the cantrips and spells known of the Sorcerer (full), the Ranger (half) and the Warlock; "prepares" has no spells known.
  The third caster, which SRD 5.1 lacks, is our default: the full table at a third of the level, rounded up, 2 cantrips (3 from level 10) and, for one that knows spells, 3 at levels 3 and 4 and one more every two levels; the master changes whatever they want.
- **`EffectMenu`** returns the effect types of the menu with their Portuguese names and sentences, each one's fields (required or not, the field's kind and list, a number's limits, `always_shown` for an optional field the editor never folds away), and every closed list with Portuguese names: modifier targets, modes, proficiency targets, levels, advantage modes and targets, senses, recharges, `events`, action economies, choice kinds, `ranged_attack_applies`, `damage_types`, `resistance_damage_types`, `resistance_kinds`, `resistance_conditions`, `conditions`, `granted_spell_abilities`, `state_ends`, `state_economies`, `weapon_filters`, `weapon_kinds`, `lackable_features`, `race_traits`, skills, languages, tools and tag prefixes.
  `lackable_features` is the SRD features, traits, background features and feats a feat's `lacks_feature_key` may name (each passes the same key check the server uses; the keys of options are not listed), with where it comes from in `hint_pt` ("Monge, nível 5", "traço do SRD", "talento do SRD"); the table's own entries are not in it, because the editor already holds them.
  `race_traits` is every trait of every SRD race, the keys a subrace of an SRD parent may name in `replaces_trait_keys`, with the Portuguese name, the race in `group` and the first sentence of the trait's Portuguese text in `hint_pt` (empty when it has none).
  The table's own races and traits are not in it, because the editor already holds them.
  Only the master reads the menu.
  It also carries the SRD option lists a "one option from a list" choice can offer, the formula functions with a sentence each, the class indexes `classLevel` accepts (SRD and table) and the limits.
  A test puts each value of each list in an effect and checks that `With` accepts it, so the menu never offers what the server refuses; it offers a subset of what the engine understands.

A field an effect type does not read is refused only when an entry is written (`Overlay.Strict`); in an entry already stored it is ignored on read, so a lost field never makes a campaign unreadable.
Every refusal of a class or subclass comes out with the exact field the editor draws, in the proto's names and with its indexes (`table_class.levels[4].slots[2]`, `table_class.casting.list_from`, `table_class.skill_from[2]`, `table_subclass.always_prepared[1].spell_key`), and a stable reason.

## Quality gate

ADR-0018 requires that a table class works end to end.
`TestLevelUpSweepTable` levels from 1 to 20, doing exactly what the options ask, one table class of each casting type (none, full that prepares, full that knows, half, pact) with subclasses (one with features, another with always-prepared spells) and the third casters of two SRD classes (the Fighter's Eldritch Knight, which knows, and the Rogue's Arcane Trickster, which prepares).
`TestLevelUpSweepTableMulticlass` repeats it with each of them together with an SRD class, in both orders.
No step may fail `CheckLevelUp` or `Validate`, leave an `Issue` or panic.
`TestDeriveTableCharacterGolden` pins a table character's sheet at levels 1, 5 and 11 (`testdata/golden/table-character.json`; rewrite with `go test ./internal/rules -update`).

## The area a spell keeps on the map

`TableSpell.Zone` (`TableSpellZone`: `Trigger` of `ZoneStartOfTurn`, `ZoneFirstEntry` or `ZoneBoth`, and `FollowsCaster`) is checked by `checkSpellZone` and kept in `Content.spellZones` (`Content.SpellZone`). Refused at `.zone.trigger` (not one of the three), `.zone.follows_caster` (needs the range Self if it follows, a distance if it does not) and `.zone` (a cantrip; a target that is not a sphere, a cylinder or a cube; not exactly one damage type; a spell attack or healing; neither a timed duration nor concentration). The combat reads it through `link.Spell.Zone` ([Spell zones](play/spell-zones.md)).

## The lasting effect of a spell

`TableSpell.Effect` (`TableSpellEffect`, `rules/overlay_spell_effect.go`) is what the spell leaves on its targets while it lasts.
`checkSpellEffect` turns it into the `EffectDef` of the spell's key.
`With` keeps it in `Content.tableSpellEffects`, so `Content.CombatSpellEffect` answers for a table spell as for an SRD one.
The whole of [Lasting effects](play/lasting-effects.md) then works unchanged: the clock, the concentration, the saves, the undo and the card.
An archived or switched-off spell has no effect.

- **Where it takes hold.**
  `applies` is `all` (the default), `failed_save` or `hit`.
  `failed_save` takes the targets that fail the spell's save, so the spell needs a `save`.
  `hit` takes the targets the spell attack hits, so the spell needs an `attack`.
  A spell whose target is Self applies `all` to its caster.
- **How long.**
  The spell's duration and concentration.
  An instantaneous spell has no effect (`.effect`).
- **What it is.**
  `conditions` are SRD condition keys, each once, at most 8.
  `modifiers` are at most 8.
  An effect with neither is refused.
- **The modifiers.**
  The kinds are those of `combat_effects.json` that fit a table spell, and nothing else.
  `ac_bonus`, `speed_add` and `speed_multiplier` change the numbers of the creature.
  `roll_die` adds a die as Bless does, `roll_bonus` a flat bonus on `attack`, `save` or `check`, and `check_bonus` a flat bonus on the checks of one skill.
  `save_advantage`, `check_advantage`, `attack_advantage`, `attack_disadvantage`, `save_disadvantage` and `check_disadvantage` give a roll a mode.
  `resistance` takes a `resistance_kind` (`resist`, `immune` or `vulnerable`) and `damage_types` as the feature effect does.
  `temp_hp` gives temporary hit points when the effect lands.
  `weapon_hit_damage` leaves extra damage on a hit of the caster, not on the targets (see [The damage a spell adds to the caster's hits](#the-damage-a-spell-adds-to-the-casters-hits)).
  `roll_bonus`, `temp_hp`, `resistance`, `attack_advantage`, `save_disadvantage`, `check_disadvantage` and `weapon_hit_damage` are kinds of the shared vocabulary: the SRD file may use them too.
  The table keeps no list of its own.
- **Refused, each at its field.**
  `base_ac`, `min_ac`, `climb_as_walk`, `extra_action`, `no_move`, `no_action`, `no_reaction`, `condition_immunity`, `turn_temp_hp`, `no_healing`, `attacked_advantage`, `choose` and `from_caster`, and `once` or `except_source` on `attack_disadvantage`.
  A number out of its range, at `.value` or `.die` (`checkModifier` has the ranges).
  An unknown condition, skill or damage type, at its own field.
  A repeated condition, ability or roll.
  A `weapon_hit_damage` with a field the other kinds use, or with a rule it breaks, at its own field (below).
  A `player_label_pt` over 30 characters.
  A `visibility` that is not `public` or `owner`.
  An `applies` the spell cannot honor, at `.effect.applies`.
  The path is `spells[i].effect...`, and `table_spell.effect...` in the API.
- **An aura.**
  `aura` (`TableEffectAura`: `radius_ft`, 5 to 120 in steps of 5, and `affects`) makes the effect an aura around the caster instead of an effect on the targets: `checkEffectAura`, and `tableEffectDef` puts a modifier of kind `aura` first.
  The spell must target the caster and last, `conditions` is empty, and the modifiers are only those a roll reads (`ac_bonus`, `min_ac`, `speed_add`, `speed_multiplier`, `climb_as_walk` and `temp_hp` are refused at `.effect.modifiers[i].kind`).
  Refused at `.effect.aura.radius_ft`, `.effect.aura.affects` or `.effect.aura`.
  `EffectTagsPT` writes "Aura de 9 m: aliados".
  How the play module reads it is in [Lasting effects](play/lasting-effects.md#auras).
- **A feature's aura.**
  `aura` is an effect type of a feature (`effectaura.go`): its own field `aura` is a `TableSpellEffect` that goes through the checks of a spell's effect (`checkLastingEffect(..., fromFeature)`), with the target the bearer and the duration the whole combat.
  Its refusals are at `effects[i].aura...` (the spell's `.effect` step is dropped).
  `roll_bonus` there may take its number from the bearer's ability: `value_ability` (an ability key) and `value_min` (required, 1 to 5), instead of `value`; both only on `roll_bonus`, and never together with `value`.
  A spell refuses them, and a feature's aura refuses `weapon_hit_damage`.
  The first aura effect of a feature whose `when` holds is the one that applies, so a level that widens the aura is a second effect with its own `when`.
  `EffectTagsPT` writes "Modificador de CAR (mín. +1) em resistências".
- **Tags.**
  `EffectTagsPT` writes the short Portuguese tags of the owner's card ("CA +2", "PV temporários: 5").
  `player_label_pt` is the label the other players read.

A feature's lasting effect is its owner's and needs no field of its own.
A `state` effect turns on the effects gated by `when active("name")` or `while` for its duration (see [States](#states)).

### The damage a spell adds to the caster's hits

`weapon_hit_damage` (`rules/weaponhitdamage.go`, `checkWeaponHitDamage`) is the one modifier that lands on the caster.
Its fields are the modifier's own:

| Field | Meaning | Refused at the field when |
| --- | --- | --- |
| `trigger` | `next_hit`, `next_melee_hit`, `each_hit` or `marked_target` | `trigger`: unset or unknown |
| `die` | The die: d4, d6, d8, d10 or d12 | `die`: any other number |
| `dice` | The dice at the spell's own slot level, 1 to 10 | `dice`: out of range |
| `per_slot_dice` | The dice added for each slot level above the spell's own, 0 to 5 | `per_slot_dice`: out of range |
| `max_dice` | The most dice there are at any slot, from `dice` to 20; 0 is no limit | `max_dice`: below `dice` or above 20, or negative |
| `damage_type` | An SRD damage type key; unset is the type of the attack, weapon or spell | `damage_type`: not an SRD damage type |
| `save` | The ability (`str` to `cha`) of the target's saving throw against the hit | `save`: not an ability |
| `on_fail_conditions` | SRD condition keys a failed save gives, each once, 1 to 8 | `on_fail_conditions`: a save with none, a list without a `save`, more than 8, an unknown or repeated key (at `[i]`) |
| `condition_duration` | `next_turn` (the default: until the end of the target's next turn) or `spell_end` | `condition_duration`: unknown, or without a `save` |
| `spell_attacks` | `marked_target` only: spell attacks that roll to hit and hit the marked creature carry the damage too; a spell with a saving throw never does; false is weapon hits only | `spell_attacks`: true with any other `trigger` |

- **A field of another kind is refused at that field.**
  `weapon_hit_damage` reads no `sign`, `value`, `applies_to`, `skill`, `abilities`, `conditions`, `except_source`, `once`, `choose`, `from_caster`, `allowed`, `max_weapon_attacks`, `resistance_kind`, `damage_types`, `claim` or `unclaimed` (`checkHitStrays`).
  Every other kind of modifier refuses `spell_attacks` at that field (`checkModifier`), in a table spell, a `hit_effect`, an aura and a feature alike.
- **What the spell must be.**
  The spell lasts: an instantaneous spell has no effect.
  `each_hit` and `marked_target` need a spell that asks for concentration, refused at `trigger` (`HitTriggerNeedsConcentration`).
  `marked_target` needs the target One creature with no extra targets per slot level, refused at `trigger` (`spellHitRefusal`); the cast also needs one target that is not the caster.
  `condition_duration` `spell_end` needs concentration, a timed duration or until dispelled, refused at `condition_duration`.
  A spell has one `weapon_hit_damage`: a second is refused at its `kind` ("a spell has one next-hit effect").
- **The dice per slot.**
  At a slot the dice are `dice` plus `per_slot_dice` for each level above the spell's own, never more than `max_dice` when it has one (0 is no limit, so at most 50 dice at the 9th slot).
  A critical hit doubles them, a resistance takes the damage by type, and the save is the target's against the spell's DC.
  How the hit uses all of this is in [Attacks and damage](play/attacks-and-damage.md#a-spells-hit-effect).
- **Tags.**
  `weaponHitTagPT` writes the card's tag ("+1d6 no próximo golpe com arma, +1d6 por nível acima, até 4d6"; "em cada golpe no alvo marcado" for `marked_target`).
- **Tests.**
  `weaponhitdamage_test.go` (`TestWeaponHitDamageRefusalsNameTheirField` tries every stray field and each refusal at its field, `TestMarkedTargetNeedsOneCreature`).

## Table spell summons

A `TableSpell` may carry a `summon` (`TableSummon`, `rules/overlay_summon.go`): the creatures it brings to its caster.
The spell is registered with the SRD's summoning spells, so `SummonSpells`, `SummonOptions` and `CheckSummon` read it like any other.

| Field | Meaning | Limits |
| --- | --- | --- |
| `creature_keys` | Table creatures or SRD creatures the caster picks from | 1 to 8 (`MaxTableSummonCreatures`), none twice, each one that exists |
| `count` | A formula of the caster and of `slot()`; one that fails when it runs counts as 1 | The sum with the per-circle part is clamped to 1 to 20 (`MaxTableSummonCount`); a formula that fails to compile is `formula` at `.summon.count`; a plain number above `max_live` (the number clamped to 20) is `value` at `.summon.max_live` |
| `count_per_slot_level` | Creatures added for each circle above the spell's own | 0 to 10 |
| `turn_mode` | `own_initiative` (the default), `owner_roll_group` or `owner_bonus_action`. In a combat, a creature of `owner_bonus_action` has no initiative and no turn: it acts on its owner's ([Creatures](play/creatures.md#a-creature-commanded-by-its-owner)) | `after_owner` is refused |
| `command_range_ft` | The most feet between the owner and the creature for a command | 0 (none) or 5 to 600, only with `owner_bonus_action`; `bad_value` at `.summon.command_range_ft` |
| `slot_min_level` | The lowest circle of a slot that may pay a feature's summon once its use is gone | Refused on a spell (`value` at `.summon.slot_min_level`); on a feature 0 (never) to 9 |
| `role` | `companion` | `mount` is refused |
| `max_live` | The most creatures of the spell the caster keeps; a casting that would pass it is refused; 0 is no limit of its own | 0 to 40 |
| `replaces` | `none` (the default) or `same_summon` | |
| `resource_key`, `resource_cost` | What a feature's summon spends | Refused on a spell (`value` at `.summon.resource_key`) |
| `casting_time`, `duration`, `concentration` | What a feature's summon takes to cast and how long it lasts | Refused on a spell, which has its own |

The spell is a leveled spell with only the caster as target, and with no attack, saving throw, damage, healing or area.
It is not a ritual: the cost of a summon is a slot (`value` at `.ritual`).
A refusal of a summon's own field is a violation at `.summon.<field>`.
The target is refused at `.target.kind`, and a cantrip or a spell with damage, healing, a saving throw, an attack or an area at `.summon`.
`slot()` is legal in a summon's count as in a creature's formulas, and nowhere else.
An archived or switched-off creature is not offered by a summoning spell and is refused in a cast (`ErrSummonCreature`); the creatures already made keep working.
A player reads the summon of a spell or a feature in `ListTableEntries` as a list of creature keys and nothing else.
Of those keys, a table creature stays only while a live creature of that key belongs to a character of the player; an SRD creature stays.
The count, its growth, the limit, the turn mode, the role, what is replaced, the cost and the timing are the master's.
A field that `TableSummon` gets later is the master's until it is named in `playerSummonFields` (`characters/tablecontent.go`).
The caster reads the creatures she may pick, with their key and name, in `GetSummonOptions`, before she holds one.
Tests: `TestATableSpellSummonsThroughTheSRDChecks`, `TestATableSummonIsRefusedAtTheFieldThatIsWrong`, `TestSlotInASummonCountOnlyInASummonCount`.

## Table feature summons

A `TableFeature` of a class, a subclass, a race trait or a background, and a `TableClassFeature` entry, may carry a `summon` (`TableFeature.Summon` or `TableClassFeature.summon`, a `TableSummon`).
It has the same creatures, count and limits as a spell's summon.
It is spent with a use of a resource instead of a slot.
An option carries none (`value` at `.summon`).
The holder casts it through the same options, checks, concentration, replacement, dismissal and undo.
It is not a spell of the holder's list: a sheet cannot list it.
No list, search or entry shows it.
Only the master and a player whose character has the feature's entry read its details.
The summon takes a spell key made from the feature's key.
If another entry already has that key, the feature is refused at `.key`, and the message names the key.

| Field | Meaning | Limits |
| --- | --- | --- |
| `resource_key` | The resource a casting spends a use of | A resource the feature's entry defines with a `resource` effect, or an SRD resource; otherwise `reference` at `.summon.resource_key` |
| `resource_cost` | Uses a casting spends | 0 or 1 |
| `casting_time` | Time to cast | An action by default |
| `duration`, `concentration` | How long the creatures last, and whether the holder concentrates | Instantaneous by default |
| `count_per_slot_level` | No slot is spent, so nothing is added for a higher circle | Must be 0 |
| `turn_mode`, `command_range_ft` | As in a spell's summon | |
| `slot_min_level` | The lowest circle of a slot that may pay once the use is gone ([Creatures](play/creatures.md)) | 0 (never) to 9 |

`slot()` is 0 in the count of a feature's summon and in the formulas of its creatures.
How the uses come back is the resource's `recharge` (short rest, long rest, dawn and the others the `resource` effect accepts).
A `role` of `mount` and a `turn_mode` of `after_owner` are refused as in a spell.
Tests: `TestATableFeatureSummonsThroughTheSpellChecks`, `TestTheSpellOfAFeatureSummonIsHidden`, `TestTheSpellOfAFeatureSummonIsNoChoiceOfASheet`, `TestAFeatureWithALongKeyKeepsASpellKeyWithinTheLimitAndATakenOneIsRefused`, `TestATableFeatureSummonIsRefusedAtTheFieldThatIsWrong`, `TestASpellSummonStillTakesNothingOfAFeatureSummon`.

## Entries the rules refuse on reading

A write is checked, so a stored entry is valid when it is saved.
A later revision of the effects, or a package, can make it invalid.
`TableSource` then builds the content again without the entries the rules refuse (`buildTolerant`).
It blames each violation that names an entry by its key, leaves that entry out and builds again.
Each build leaves out at least one live entry or ends the read, so a campaign takes at most one build more than it has entries.
The engine stops at the first entry it refuses, so 20 refused entries take 21 builds.
A subclass of a class left out fails the next pass with `dangling_reference` and is left out too.
A violation with no entry key, or one that names an entry that is not live, fails the read.
The read never returns a part.
A campaign with no refused entry costs one build.
`Content.Refused()` lists what was left out that the master still has to fix, and is cached with the content for its revision.
An archived entry is still left out of the content, but it is not listed, nor is what is out only because its class or race is archived.
A live child leaves with its archived parent only when every violation it has is the dangling reference to it; a violation of its own keeps it listed.
Archiving ("Remover" in the app) clears an entry from the list; fixing it in place does too.
`ListTableEntriesResponse.left_out` gives it to the master of the campaign and to nobody else.
A sheet that uses a left-out entry gets `unknown_key`, as for an entry that does not exist.
An entry stored with a key of another kind in a tool choice's `from` is not left out: it loads, the pool leaves the key out, and the master reads the key's field on the entry.
`ListTableEntriesResponse.loaded_with_issues` gives it to the master of the campaign and to nobody else.
A write that holds such a key is refused, and the master clears the issue by fixing the field.
A write of the master that repairs a left-out entry is accepted, as are archiving, unarchiving and the option switches; a write is refused for its own violations and for the healthy entries it breaks.
An import is checked over the stored entries as they are stored, so a pack that breaks one is refused.
Rows that cannot be decoded fail the listing, the export, the import and every write.
The deploy audit of the same rules is in the [runbook](../operations/runbook.md#entries-a-new-revision-would-leave-out).
Tests: `TestBuildTolerantLeavesOutManyRefusedEntries`, `TestTableSourceReadsWithoutTheEntriesTheRulesRefuse`, `TestTableContentWritesWorkWithARefusedEntryStored`, `TestListTableEntriesTellsOnlyTheMasterWhatIsLeftOut`, `TestAuditTableContentLogsWhatTheRulesWouldLeaveOut`.

## A two-handed weapon leaves the shield idle (notice)

A shield that is equipped does not count while an equipped weapon takes both hands (the property `weapon-property:two-handed`; a versatile weapon with a shield is held in one hand and raises nothing). `Derived.ShieldIdle` and a hint say it. When the weapon is one of the table's, `Derive` also raises a notice with the code `shield_idle` (board 580-16, state 8, "A arma mudou."), one for each such weapon, at the weapon's field (`full.weapon_keys[i]`) and tied to its key. It is a notice, not an issue: it is in `Derived.Notices`, never in `Derived.Issues`, so it is no part of `DerivedSheet.issues` (no "Pendências" row), of the level-up check or of `Validate`. `Derived.AllIssues()` gives the issues and then the notices; the characters service stores the identities of all of them (known issues, `Issue.ID`: for a notice the code, the list `full.weapon_keys` without the index, and `idle:` with the weapon's key, never a sentence) and flags a changed table entry with them (`flags`, `issuesTiedTo`, `carryFlags`). So the notice reaches the owner and the master, in `DerivedSheet.changed_content[].messages` of the weapon's entry, only when the master's edit put "Duas mãos" on a weapon of a sheet that had no such notice stored; a damage, a finesse, a range or a Versatile edit tells nothing, and the notice goes away when the owner stows the shield or the weapon (a save never clears it). The sentence is built for each reader (`ShieldIdle.SentencePT`, with the character's name, or "do personagem" for none): "A arma Machado de Lenhador passou a exigir as duas mãos. Com ela em uso, o escudo de Tor não conta na CA (CA 18 → 16)." (the weapon is named after the noun "arma", which settles gender and number for any name, and "ela" is that noun: nothing is derived from the name). The two armor classes are in the notice (`ShieldIdle.ACWith`, `ACWithout`); the proto has no field for them. The server keeps on each table weapon the revision at which it last became two-handed (`TableWeapon.two_handed_since_revision`, `Content.TwoHandedSince`: set by the write that puts the property on, at creation or by an edit or an import; kept by every other write while the property stays; cleared with it; never read from a request or from a package file: a package entry takes revision 1, that of the new campaign's table), and the notice is told for a changed weapon only when that revision is newer than the one the sheet fits (`told` in `characters/tablechoice.go`). So a sheet that already had the two-handed weapon and a shield, even one saved before the notice existed (no stored identity), is told nothing when the weapon is edited for damage or anything else, and is told the edit that puts "Duas mãos" on another weapon it has. A weapon stored before the server kept the revision has 0: it never tells until its property goes off and on again. The notice is raised for a weapon only when that weapon's own change is what moves the armor class: `shieldIdleNotices` derives the sheet once for each equipped table two-handed weapon with that weapon alone stowed, and the numbers are that armor class (`ShieldIdle.ACWith`, a magic shield's bonus counting in it) and the one the sheet shows. So a table weapon beside an equipped SRD greatsword, or beside another two-handed weapon, raises none (stowing it alone leaves the shield idle), and neither does an effect that sets the armor class; the same weapon alone with the shield raises it. Equipping or stowing another piece of gear (`SetEquipped`) stores only the identities that move brings, so a notice that is flagged stays flagged until the owner stows the shield or the weapon it names. Once it has ended it does not come back when the owner takes the gear up again: the move that ends it leaves its identity unflagged (`refreshKnownIssues` stores the identity of an issue a move brings, and a plain save resets the entry's baseline), so the sheet reads it as told. A character without shield training loses the shield's `armor_proficiency` issue while the shield is idle (the issue is raised for a shield in use only). `rules/shield_idle.go`.
