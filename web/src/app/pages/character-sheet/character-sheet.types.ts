import {
  AbilityKey,
  CharacterKind,
  CharacterState,
  ReviewStatus,
} from '../../core/characters/characters.types';
import { DamageTypeKey, SkillProficiency } from '../../core/characters/character-labels';
import type { AttunementVm } from '../../core/characters/attunement';
import type { AmmunitionVm } from '../../core/characters/charges';
import type { GearVm, MarksVm } from '../../core/characters/gear';
import type { FullSheet as GenFullSheet } from '../../../gen/meurpg/characters/v1/characters_pb';
import type { SpellDetailsVm } from '../../shared/spell-details/spell-details.types';

/**
 * The view-model `CharacterSheetPage` renders. Phase 2 maps `GetCharacter`'s
 * response (a `characters.v1.Character`, carrying `sheet` and
 * `rules.v1.DerivedSheet`, plan §4) onto this shape; nothing below imports
 * from `../../../gen/...`, so that mapping is the only thing phase 2 adds —
 * this file, the component and its template do not change.
 *
 * The browser never computes a rule (ADR-0008): every number here is
 * exactly what the server sent, just formatted for display
 * (`character-labels.ts`'s `formatModifier`, `core/units.ts`).
 */

export interface AbilityScoreVm {
  readonly key: AbilityKey;
  readonly score: number;
  readonly modifier: number;
  /** The score a worn item gives the ability; 0 or absent when none does. */
  readonly itemScore?: number;
}

export interface SavingThrowVm {
  readonly key: AbilityKey;
  readonly bonus: number;
  readonly proficient: boolean;
}

export interface SkillVm {
  readonly key: string;
  /** From the server's `name_pt` — never a hand-copied list (plan §5). */
  readonly namePt: string;
  readonly ability: AbilityKey;
  readonly bonus: number;
  readonly proficiency: SkillProficiency;
}

/** `AttackKind`: whether an attack row is a weapon carried, or a damage
 * cantrip (integrator fix, phase 2 — `DerivedSheet.attacks` lists both, as
 * the official sheet does). */
export type AttackKindVm = 'weapon' | 'spell';

export interface AttackVm {
  readonly key: string;
  readonly namePt: string;
  readonly kind: AttackKindVm;
  /** The bonus to add to the d20. 0 for a spell that asks for a saving
   * throw instead (`kind === 'spell'` with `saveDc > 0`) — use `saveDc` /
   * `saveAbility` in that case, not `attackBonus`. */
  readonly attackBonus: number;
  /** The dice of the grip in use ("1d10 + 3"): a versatile weapon rolls the dice of how the server says it is held. */
  readonly damage: string;
  readonly damageTypePt: string;
  /** " + 3 frio": the damage of another type the attack adds; `''` or absent without one. */
  readonly bonusText?: string;
  /** The other grip of a versatile weapon, worded as on the combat rail ("Com duas mãos, sem o escudo: 1d8 + 3"); empty otherwise. */
  readonly versatileLine: string;
  /** "Arremesso: 6 m, até 18 m" for a thrown weapon; empty otherwise. */
  readonly throwText?: string;
  /** The condition of a bonus the damage already includes ("Inclui +2 de Estilo de Luta: Duelismo (sem outra arma na mão)"); absent or empty when there is none. */
  readonly damageNotePt?: string;
  /** > 0 only for a spell that asks for a saving throw. */
  readonly saveDc: number;
  readonly saveAbility: AbilityKey | null;
  /** How many attack rolls it makes in one action (Eldritch Blast: 1 to 4
   * beams); 0 for a weapon. */
  readonly beams: number;
  /** The counting magic bonus (0 to 3) inside `attackBonus` and the damage: 0 for a spell and for a weapon whose bonus does not count. */
  readonly magicBonus: number;
  /** A weapon's marks as the engine derived them (the sheet's mark or a table rule); absent for a spell. */
  readonly marks?: MarksVm;
}

/** One magic bonus of a piece of gear or of a magic item on one number of the sheet (`DerivedSheet.item_modifiers`). */
export interface ItemModifierVm {
  /** "ac", "attack:<weapon key>", "damage:<weapon key>", "save.all", "initiative", "skill.all" or "spell_attack". */
  readonly target: string;
  readonly value: number;
  readonly sourceKey: string;
  readonly sourceNamePt: string;
  /** Whether the bonus is in the numbers of the sheet now. */
  readonly counts: boolean;
  /** Why it adds nothing now, in the server's words; empty when it counts. */
  readonly reasonPt: string;
}

/** One "Modificadores de itens" line: one number of one piece or magic item. */
export interface ItemModifierLineVm {
  /** Unique among the lines: two copies of one item share the source. */
  readonly id: string;
  readonly sourceKey: string;
  readonly value: number;
  readonly namePt: string;
  /** Where the bonus is added: "na CA", "no ataque e no dano". */
  readonly targetPt: string;
  readonly counts: boolean;
  readonly reasonPt: string;
}

export interface SpellcastingVm {
  readonly className: string;
  readonly ability: AbilityKey;
  readonly saveDc: number;
  readonly attackBonus: number;
  readonly cantripsKnown: number;
  /** The most spells the character can have prepared; 0 for a class that knows its spells. */
  readonly spellsPreparedMax: number;
  /** The most spells a class that knows them (Bard, Ranger, Sorcerer, Warlock) can know; 0 for a class that prepares. */
  readonly spellsKnownMax: number;
  /** A class with a spellbook (Wizard): its spells that are not prepared are in the book. */
  readonly spellbook: boolean;
}

/** A spell on the sheet, as the list shows it (`CharacterSpell`). */
export interface SheetSpellVm {
  readonly key: string;
  readonly namePt: string;
  /** 0 is a cantrip. */
  readonly level: number;
  /** Can be cast today: every cantrip, every spell of a class that knows its spells, and the prepared ones. */
  readonly prepared: boolean;
  /** A subclass of the character always prepares it: it does not count against the prepared limit. */
  readonly alwaysPrepared: boolean;
  /** That subclass's name ("Círculo da Terra"); empty unless `alwaysPrepared`. */
  readonly alwaysPreparedSourcePt: string;
  readonly ritual: boolean;
  readonly concentration: boolean;
  /** Casting time of a reaction (Shield). */
  readonly reaction: boolean;
}

/** A spell an entry of the character grants (`GrantedSpell`): cast through the grant, apart from the classes' lists. */
export interface GrantedSpellVm {
  readonly key: string;
  readonly namePt: string;
  /** 0 is a cantrip. */
  readonly level: number;
  /** The trait, feat or feature that grants it. */
  readonly sourcePt: string;
  readonly atWill: boolean;
  /** The resource each cast spends one of, and its Portuguese name; empty at will. */
  readonly resource: string;
  readonly resourceNamePt: string;
  readonly alsoWithSlot: boolean;
  readonly ritualOnly: boolean;
  readonly countsAsKnown: boolean;
  /** The grant waives the material components, and each cast spends this many uses of the resource (1 or more; 0 at will). */
  readonly noMaterialComponents: boolean;
  readonly usesCost: number;
  /** The level the spell is cast at (`GrantedSpell.cast_level`): the spell's own level when the grant sets none; 0 for a cantrip. */
  readonly castLevel: number;
  /** The casting ability; `null` while the player has not picked it (`abilityPending`). */
  readonly ability: AbilityKey | null;
  readonly abilityPending: boolean;
  readonly saveDc: number;
  readonly attackBonus: number;
}

export interface FeatureVm {
  /** Portuguese name (`Feature.name_pt`). */
  readonly name: string;
  /** Where it comes from, in Portuguese, e.g. "Mago 1" or "Gnomo"
   * (`Feature.source_pt`) — shown next to the name in the compact row. */
  readonly sourcePt: string;
  /** The SRD's English text (`Feature.description`), collapsed by default
   * behind a native `<details>`, after the Portuguese one. */
  readonly description: string;
  /** Our Portuguese translation of it (`Feature.description_pt`), shown first; empty while
   * `descriptionPtMissing`. `descriptionPtOnly`: a table feature, whose text is Portuguese already. */
  readonly descriptionPt: string;
  readonly descriptionPtMissing: boolean;
  readonly descriptionPtOnly: boolean;
  /** The rule in one line, in Portuguese (`Feature.summary_pt`), for an option the player picked (a fighting
   * style, an invocation, a pact boon); empty for the other features. */
  readonly summaryPt: string;
  /** For an option the character picked, the name of the feature, trait or feat that offers it (`Feature.option_of_pt`, and `option_of_key` for its key):
   * its row reads "Opção de <it>" and has no source on the right (board 580-05); empty for every other feature. */
  readonly optionOf: string;
  /** A feat or an option the sheet keeps whose prerequisite it no longer meets: it does not apply now (board 580-05). */
  readonly lost: boolean;
}

/** A real problem with the sheet (`DerivedSheet.issues`): shown in the
 * warning notice under the header, titled from its stable `code`
 * (`sheet-format.ts`'s `issueTitle`). */
export interface IssueVm {
  readonly code: string;
  readonly field: string;
  readonly message: string;
}

/** A table entry the sheet uses that changed after the sheet was last saved, and what no longer fits because of
 * it (`DerivedSheet.changed_content`, RN-23 question 80): the sentences exactly as the server wrote them. Never who
 * changed it nor the history of its edits. */
export interface ChangedContentVm {
  readonly key: string;
  readonly namePt: string;
  /** When the entry last changed. */
  readonly changedAt: Date | null;
  readonly messages: readonly string[];
  /** The code of the issue each sentence comes from, one per sentence in the same order (`ChangedContent.codes`); empty or
   * shorter than `messages` for an answer from before the field. */
  readonly codes: readonly string[];
}

/** A situational reminder the numbers above cannot express, such as
 * advantage on a saving throw against magic (`DerivedSheet.hints`,
 * `rules.proto`'s `Hint`). Shown as a quiet "Lembretes" list in
 * "Características e traços", never with the issues, which are real
 * problems and go in the notice under the header. */
export interface HintVm {
  readonly sourceKey: string;
  readonly text: string;
}

/** The marks of one carried weapon (`FullSheet.weapon_marks`). */
export interface WeaponMarkVm extends MarksVm {
  readonly weaponKey: string;
}

export interface EquipmentItemVm {
  readonly name: string;
  readonly quantity: number;
}

export interface CoinsVm {
  readonly cp: number;
  readonly sp: number;
  readonly ep: number;
  readonly gp: number;
  readonly pp: number;
}

/** A player, enemy or boss sheet (`FullSheet`, plan §4). */
export interface PactSlotsVm {
  readonly level: number;
  readonly count: number;
}

export interface FullSheetVm {
  readonly kind: 'full';
  readonly abilities: readonly AbilityScoreVm[];
  readonly proficiencyBonus: number;
  readonly savingThrows: readonly SavingThrowVm[];
  readonly skills: readonly SkillVm[];
  readonly passivePerception: number;
  readonly passiveInvestigation: number;
  readonly passiveInsight: number;
  /** The load the character can carry, in pounds (15 times Strength, the size, then the table's modifiers). */
  readonly carryCapacityLb: number;
  readonly initiative: number;
  readonly armorClass: number;
  /** How `armorClass` was computed, in Portuguese, e.g. "Armadura de
   * couro + escudo", "Sem armadura", or the name of a feature such as
   * Unarmored Defense when it gives the better AC
   * (`DerivedSheet.armor_class_description`). */
  readonly armorClassDescription: string;
  /** Whether the stored sheet has body armor (`FullSheet.armor_key` is
   * set). "Equipamento" names the armor only then: without armor, the
   * description above may name a feature, not something carried. */
  readonly wearsArmor: boolean;
  /** Whether the stored sheet carries a shield (`FullSheet.shield`). */
  readonly hasShield: boolean;
  /** Whether the shield adds nothing to `armorClass` because a two-handed weapon is on the
   * sheet (`DerivedSheet.shield_idle`). */
  readonly shieldIdle: boolean;
  /** The gear, equipped and carried (`DerivedSheet.gear`). */
  readonly gear: readonly GearVm[];
  /** The magic bonuses of the gear on the sheet's numbers, in the server's order (`DerivedSheet.item_modifiers`). */
  readonly itemModifiers: readonly ItemModifierVm[];
  /** The magic items and the +N pieces a character can be attuned to, with the server's say on each (`FullSheet.magic_items`, `item_bonuses`). */
  readonly attunement: AttunementVm;
  /** The marks the sheet itself sets on its carried weapons (`FullSheet.weapon_marks`), for the "Marcar as armas" grid. */
  readonly weaponMarks: readonly WeaponMarkVm[];
  readonly hitPointsMax: number;
  readonly hitDice: string;
  readonly speedWalkFt: number;
  /** The speeds beyond walking and what the table lets the character do in water, as lines
   * of the Deslocamento box: "Voo 3 m (10 pés)", "Respira na água". Empty without any. */
  readonly speedExtras: readonly string[];
  readonly senses: readonly string[];
  readonly attacks: readonly AttackVm[];
  readonly spellcasting: readonly SpellcastingVm[];
  /** Index 0 is level 1. */
  readonly spellSlots: readonly number[];
  /** A Warlock's Pact Magic: the slots are all of one level, and are kept apart from `spellSlots` (null without the feature). */
  readonly pactSlots: PactSlotsVm | null;
  /** The cantrips and spells of the sheet, by level then name, as the server sorts them. */
  readonly spells: readonly SheetSpellVm[];
  /** The spells the character's entries grant, by level and name. */
  readonly grantedSpells: readonly GrantedSpellVm[];
  readonly features: readonly FeatureVm[];
  /** The dragonborn's Breath Weapon with the numbers of this sheet, the whole rule in one paragraph
   * (`DerivedSheet.breath_weapon.text_pt`); empty for every other character. */
  readonly breathWeapon: string;
  /** The damage types the character resists because of its race, trait choices and active magic items,
   * by their Portuguese names ("Fogo", "Veneno"); the sheet only shows them (`DerivedSheet.resistances`). */
  readonly resistances: readonly string[];
  readonly languages: readonly string[];
  readonly proficiencies: readonly string[];
  readonly equipment: readonly EquipmentItemVm[];
  /** The ammunition the app counts (`FullSheet.ammunition`); a kind with no row is not counted. */
  readonly ammunition: readonly AmmunitionVm[];
  /** The background's equipment as text: a table background's, or what the
   * player wrote for a custom ("Outro") background; empty otherwise. */
  readonly backgroundEquipment: string;
  readonly coins: CoinsVm;
  /** Locks with the rest of the sheet, unlike `CharacterStoryVm` (A3). */
  readonly customFeaturesText: string;
  readonly issues: readonly IssueVm[];
  /** "A classe mudou": the table's entries this sheet uses that changed and left it with a new issue. */
  readonly changedContent: readonly ChangedContentVm[];
  readonly hints: readonly HintVm[];
  /** The prepared spells the server compares with the classes' limit (`prepared_spells_counted`). */
  readonly preparedSpellsCounted: number;
  /** A druid with Wild Shape: the "Criaturas" panel exists for it before a first creature (MR-037). Display only. */
  readonly hasWildShape: boolean;
  /** Internal: never shown on the page (docs/design/README.md, "Nada interno na
   * tela"). */
  readonly contentVersion: string;
}

/** A minion or story-NPC sheet (`BasicSheet`, plan §4). */
export interface BasicSheetVm {
  readonly kind: 'basic';
  readonly hitPointsMax: number;
  readonly armorClass: number;
  readonly speedWalkFt: number;
  readonly initiativeBonus: number;
  /** At most three, as the master typed them. */
  readonly attacks: readonly BasicAttackVm[];
  /** The deprecated free-text damage of a sheet saved before the attacks list existed that
   * could not become an attack; empty otherwise. */
  readonly legacyDamage: string;
  readonly description: string;
}

/** One attack of a basic sheet (`BasicAttack`), ready to show:
 * "Cimitarra +4 · 1d6 + 2 cortante". */
export interface BasicAttackVm {
  readonly name: string;
  readonly attackBonus: number;
  readonly damageDiceCount: number;
  readonly damageDiceSides: number;
  readonly damageBonus: number;
  readonly damageType: DamageTypeKey;
}

export interface PersonalityVm {
  readonly traits: string;
  readonly ideals: string;
  readonly bonds: string;
  readonly flaws: string;
}

export interface AppearanceVm {
  readonly age: string;
  readonly height: string;
  readonly weight: string;
  readonly eyes: string;
  readonly skin: string;
  readonly hair: string;
  readonly description: string;
}

/**
 * `CharacterStory` (plan amendment A3): personality, appearance, backstory
 * and allies. Never locks — editable by the owning player or the master in
 * every `CharacterState`, through `UpdateCharacterStory`, independently of
 * `sheet` and RN-01.
 */
export interface CharacterStoryVm {
  readonly personality: PersonalityVm;
  readonly appearance: AppearanceVm;
  readonly backstory: string;
  readonly allies: string;
}

/** `Character.review` (RN-15): only the master and the owning player ever get it. */
export interface ReviewVm {
  readonly status: ReviewStatus;
  /** What the master asked, 1 to 500 characters; empty while `status` is `'awaiting'`. */
  readonly reason: string;
  readonly requestedAt: Date | null;
  readonly resubmittedAt: Date | null;
}

export interface CharacterSheetVm {
  readonly id: string;
  readonly campaignId: string;
  readonly characterKind: CharacterKind;
  readonly name: string;
  /** An NPC's portrait, a gallery image's ID, or empty (MR-031). Only the
   * master reads an NPC's sheet. */
  readonly portraitImageId: string;
  readonly state: CharacterState;
  /** `Character.can_edit`: true for the master always (except a dead NPC's
   * game data, which simply has no lock concept); true for the owning
   * player only while `state` is `'draft'` (RN-01). */
  readonly canEdit: boolean;
  readonly sheetLockedAt: Date | null;
  readonly diedAt: Date | null;
  /** When the master last brought the character back (`Character.revived_at`, "Reviver" or Revivify); only the master and the owner get it. */
  readonly revivedAt: Date | null;
  readonly revision: number;
  /** The stored full sheet as the server sent it, so a change of its marks is saved over the whole sheet and this `revision`. */
  readonly fullSheet?: GenFullSheet;
  readonly sheet: FullSheetVm | BasicSheetVm;
  /**
   * `Character.story` — present for every kind, including a basic-sheet
   * NPC (`BasicSheet.description` is a separate, shorter field, for quick
   * reference at the table). The type stays nullable for a source that has
   * none to report; `CharacterSheetSourceLive` always maps one.
   */
  readonly story: CharacterStoryVm | null;
  /**
   * Whether the current caller may edit `story` right now
   * (`Character.can_edit_story`, integrator amendment to A3, 29/09/2026).
   * The master's value is always `true` — the master can always edit the
   * story. For a player it mirrors the server's own rule ("draft/pending,
   * or the master unlocked it") — the browser never recomputes this, it
   * only reads the flag, so `canEditStory` alone decides whether "Editar
   * história" shows, for either role.
   */
  readonly canEditStory: boolean;
  /** The master's per-character toggle: whether the player may currently
   * edit the story (`Character.story_editing_allowed`). Only meaningful —
   * and only shown — when `canToggleStoryEditing` is true. */
  readonly storyEditingAllowed: boolean;
  /** Whether this caller may see and use the "Permitir editar a
   * história" / "Travar a história" toggle (`Character.can_set_story_editing`)
   * — true for the master, for a player character. */
  readonly canToggleStoryEditing: boolean;
  /** `Character.can_mark_dead`: the master, for a player character that
   * is not dead yet. Gates "Marcar como morto" — never `isMaster` alone,
   * since an NPC can't be marked dead this way (RN-04: its hit points
   * belong to each combat). */
  readonly canMarkDead: boolean;
  /** `Character.can_revive`: the master, for a dead player character. Gates "Reviver"; the server still answers
   * `LIVING_CHARACTER_EXISTS` when the player made another character since the death. */
  readonly canRevive: boolean;
  /** `Character.can_access_master_notes`: the master. Gates both the
   * "Notas do mestre" panel and the `getMasterNotes` call (RN-11). */
  readonly canAccessMasterNotes: boolean;
  /** `Character.can_approve`: the master, for a character waiting for
   * approval (`state === 'pending'`, RN-15 / MR-024). Gates "Aprovar
   * personagem" and "Recusar personagem". */
  readonly canApprove: boolean;
  /** `Character.can_request_changes`: the master, for a pending character. Gates "Pedir ajustes". */
  readonly canRequestChanges: boolean;
  /** `Character.can_resubmit`: the owning player, while the master's request for changes is open. Gates "Enviar de novo". */
  readonly canResubmit: boolean;
  /** `Character.review`: the master's request for changes on a pending character; `null` for anyone who may not read it. */
  readonly review: ReviewVm | null;
  readonly isMaster: boolean;
  readonly playerDisplayName: string | null;
  /** `Character.reserved`: made by the master for a player to claim, with no owner yet (MR-049). Only the master reads it. */
  readonly reserved?: boolean;
  readonly raceLabel: string;
  /** e.g. "Mago 3" (`CharacterSummary.class_summary`, plan §4). */
  readonly classSummary: string;
  readonly backgroundLabel: string;
  /**
   * `FullSheet.alignment`'s Portuguese label (the proto's own comments,
   * word for word — same labels the editor's select uses), or `''` when
   * unset or the sheet is a `BasicSheet` (integrator follow-up: the
   * official sheet's top block, read from the stored sheet — `DerivedSheet`
   * carries no alignment).
   */
  readonly alignmentLabel: string;
  /** `FullSheet.experience_points`, or `null` for a `BasicSheet` (an NPC
   * has no XP of its own). `0` is a real value (a fresh level-1 character)
   * and still shows — only `null` hides it. */
  readonly experiencePoints: number | null;
  /** `DerivedSheet.total_level` (0 when the sheet has no class yet): the XP block
   * says which level the next one is. */
  readonly totalLevel: number;
  /** `DerivedSheet.next_level_xp`: the XP that reaches the next level; 0 at level 20 or without a class. */
  readonly nextLevelXp: number;
  /** `Character.can_level_up` (RN-12): its XP reached the next level's, or the
   * master marked a milestone and its level has not gone up since. Only the
   * master and the owning player ever get it as true. */
  readonly canLevelUp: boolean;
  /** `Character.can_prepare_spells`: whether the caller may change the prepared list now. */
  readonly canPrepareSpells: boolean;
  /** Why it can (`Character.level_up_reason`): XP, or a milestone the master marked; null when it cannot. */
  readonly levelUpReason: 'xp' | 'milestone' | null;
  /** An enemy's, boss's or minion's challenge rating ("ND") and the XP it gives
   * when defeated: the master's, `''` and 0 for everyone else (RN-20). */
  readonly challengeRating: string;
  readonly xpValue: number;
}

/** How the campaign levels (RN-09), as the sheet needs it: whether it counts XP. */
export type CampaignXpMode = 'enemies' | 'gold' | 'milestones';

/** A change of the gear saved in one request: the weapon marks, and/or the magic bonus of one piece (0 removes it). */
export interface GearChange {
  readonly marks?: readonly WeaponMarkVm[];
  readonly bonus?: { readonly key: string; readonly bonus: number };
}

/**
 * The port `CharacterSheetPage` depends on. Phase 2 provides a concrete
 * implementation wrapping the generated `CharacterService` client
 * (`meurpg.characters.v1`) — see this file's top comment.
 */
export abstract class CharacterSheetSource {
  /** How the campaign levels, to know whether the sheet has an XP block (a
   * milestones campaign has none) or only the "Pode subir de nível" tag. */
  abstract loadSpellDetails(campaignId: string, spellKey: string): Promise<SpellDetailsVm>;

  abstract getXpMode(campaignId: string): Promise<CampaignXpMode>;
  /** Equips or stows one piece (`SetEquipped`); the page reads the sheet again for the new numbers. */
  abstract setEquipped(
    campaignId: string,
    characterId: string,
    key: string,
    equipped: boolean,
  ): Promise<void>;
  /** Saves a change of the gear over the whole stored sheet (`UpdateCharacter`, at `revision`): the owner while the sheet
   * is editable, the master always. The server refuses a stale revision. */
  abstract saveGear(
    campaignId: string,
    characterId: string,
    revision: number,
    name: string,
    sheet: GenFullSheet,
    change: GearChange,
  ): Promise<CharacterSheetVm>;
  /** Saves the sheet's magic items over the whole stored sheet (`UpdateCharacter`, at `revision`): adding or removing one is a
   * full-sheet save, and the server keeps the ids and the attunement of the entries it already has. `id` is empty for a new one. */
  abstract setMagicItems(
    campaignId: string,
    characterId: string,
    revision: number,
    name: string,
    sheet: GenFullSheet,
    items: readonly { readonly id: string; readonly key: string }[],
  ): Promise<CharacterSheetVm>;
  /** Saves the sheet's magic items over the whole stored sheet (`UpdateCharacter`, at `revision`): adding or removing one is a
   * full-sheet save, and the server keeps the ids and the attunement of the entries it already has. `id` is empty for a new one. */
  abstract setMagicItems(
    campaignId: string,
    characterId: string,
    revision: number,
    name: string,
    sheet: GenFullSheet,
    items: readonly { readonly id: string; readonly key: string }[],
  ): Promise<CharacterSheetVm>;
  abstract getCharacterSheet(campaignId: string, characterId: string): Promise<CharacterSheetVm>;
  /** Called only when `isMaster` — never for a player (RN-11). */
  abstract getMasterNotes(campaignId: string, characterId: string): Promise<string>;
  abstract updateMasterNotes(campaignId: string, characterId: string, notes: string): Promise<void>;
  /** `MarkCharacterDeadRequest` carries no revision — it is idempotent and
   * never changes one (characters.proto). */
  abstract markCharacterDead(campaignId: string, characterId: string): Promise<CharacterSheetVm>;
  abstract updateCharacterStory(
    campaignId: string,
    characterId: string,
    revision: number,
    story: CharacterStoryVm,
  ): Promise<CharacterSheetVm>;
  /** Master only: flips `story_editing_allowed` for this character
   * (`SetStoryEditing`). No revision: the proto's `SetStoryEditingRequest`
   * does not take one, and the call never changes `Character.revision`. */
  abstract setStoryEditingAllowed(
    campaignId: string,
    characterId: string,
    allowed: boolean,
  ): Promise<CharacterSheetVm>;
  /** Master only (MR-024): the pending character becomes a draft, and its
   * player a member of the campaign (`ApproveCharacter`). */
  abstract approveCharacter(campaignId: string, characterId: string): Promise<CharacterSheetVm>;
  /** Master only (MR-024): the pending character is deleted, and its
   * player's pending membership too (`RejectCharacter`). Nothing comes
   * back: the character is gone. */
  abstract rejectCharacter(campaignId: string, characterId: string): Promise<void>;
  /** Master only (RN-15): the pending character goes back to its player with
   * a reason (`RequestCharacterChanges`); it stays pending. */
  abstract requestCharacterChanges(
    campaignId: string,
    characterId: string,
    reason: string,
    idempotencyKey: string,
  ): Promise<CharacterSheetVm>;
  /** Master only: a dead player character lives again with 1 hit point (`ReviveCharacter`). A refusal because
   * the player made another living character throws the error `livingRefusal` reads. */
  abstract reviveCharacter(
    campaignId: string,
    characterId: string,
    idempotencyKey: string,
  ): Promise<CharacterSheetVm>;
  /** Whether the caller already has a living player character in the campaign (`ListCharacters`: a player gets
   * only their own): "E agora?" offers a new one only when not (RN-03). */
  abstract hasLivingCharacter(campaignId: string): Promise<boolean>;
  /** Owning player only: sends the pending character again after the
   * master's request (`ResubmitCharacter`). */
  abstract resubmitCharacter(
    campaignId: string,
    characterId: string,
    idempotencyKey: string,
  ): Promise<CharacterSheetVm>;
  /** How many selections of the character's class and race choices are still open (PM-05), for "Esta ficha tem N
   * escolhas pendentes": the master's and the owner's to know. 0 when there are none and for a sheet that has no choices. */
  abstract getPendingChoiceCount(campaignId: string, characterId: string): Promise<number>;
}
