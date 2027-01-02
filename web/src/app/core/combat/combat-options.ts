import {
  type ActionOption,
  type Attack,
  type AttackOption,
  AttackKind,
  BonusAttackRule,
  type DisabledReason,
  DisabledReasonCode,
  type SpellGrantOption,
  type SpellOption,
  type TurnOptions,
  VersatileGrip,
} from '../../../gen/meurpg/rules/v1/rules_pb';
import type { Combatant } from '../../../gen/meurpg/play/v1/combat_pb';
import { ActionEconomy } from '../../../gen/meurpg/rules/v1/rules_pb';
import { type MarksVm, attackMarksFor, markWords } from '../characters/gear';
import { rechargeText } from './combat-errors';
import { cannotAct } from './conditions';
import { aboveOwnLevel, circleLabel } from './combat-grid';
import { SQUARE_FT, metersText } from '../units';
import { joinDots, tight } from '../format/text';

/**
 * What "Sua vez" says about the options the server works out
 * (`GetTurnOptions`): the Portuguese for every disabled reason, the line
 * under an attack, the groups by economy. Pure functions.
 */

export { circleLabel };

/** The reasons that read the same whatever the option, by code. */
const REASON_TEXT: Partial<Record<DisabledReasonCode, string>> = {
  [DisabledReasonCode.ACTION_USED]: 'Ação já usada',
  [DisabledReasonCode.BONUS_ACTION_USED]: 'Ação bônus já usada',
  [DisabledReasonCode.REACTION_USED]: 'Reação já usada',
  // Extra Attack: the attacks of this Attack action are all made.
  [DisabledReasonCode.ATTACKS_USED]: 'Ataques desta ação já usados',
  [DisabledReasonCode.WEAPON_LOADING]: 'Recarga: já disparou nesta ação',
  // Surto de ação: one use per turn, even with another use left.
  [DisabledReasonCode.ALREADY_USED_THIS_TURN]: 'Já usado neste turno',
  // A bonus action spell leaves no other spell this turn but a cantrip of 1 action.
  [DisabledReasonCode.BONUS_ACTION_SPELL_LIMIT]: 'Só um truque junto com uma magia de ação bônus',
  // Rajada de Golpes comes right after the Attack action.
  [DisabledReasonCode.ATTACK_ACTION_FIRST]: 'Só depois de atacar com a ação',
  // Short on purpose: it repeats on every spell row, and the slot rows above
  // the list are the one explanation of which circles are out (E8-02).
  [DisabledReasonCode.NO_SLOT]: 'Sem espaço',
  // Escudo Arcano is listed on the character's own turn, where it cannot be
  // cast: it waits for a hit (the app asks then).
  [DisabledReasonCode.REACTION_ONLY_WHEN_HIT]: 'Só fora da sua vez',
  [DisabledReasonCode.REACTION_ONLY]: 'Só quando o gatilho acontecer',
  [DisabledReasonCode.CASTING_TIME_TOO_LONG]: 'Demora demais para um combate',
  [DisabledReasonCode.NOT_YOUR_TURN]: 'Não é a sua vez',
  // The familiar of the Pact of the Chain attacks in place of one of its warlock's attacks.
  [DisabledReasonCode.FAMILIAR_NOT_OWNER_TURN]: 'Só na vez do bruxo',
  [DisabledReasonCode.FAMILIAR_NO_ATTACK_LEFT]: 'O bruxo não tem ataque para ceder',
  // A feature that picks creatures has none it can pick now; the server's `text_pt` is the same sentence.
  [DisabledReasonCode.NO_VALID_TARGET]: 'Sem alvo válido',
  [DisabledReasonCode.COMBAT_NOT_ACTIVE]: 'O combate não está em andamento',
  [DisabledReasonCode.COMBATANT_DOWN]: 'Caído: não pode agir',
  [DisabledReasonCode.COMBATANT_DEFEATED]: 'Derrotado: fora do combate',
  // A surprised combatant does not move, act or react until its first turn ends (W7-X, SRD 5.1, Surprise).
  [DisabledReasonCode.SURPRISED]: 'Surpresa',
  // A grappled combatant's speed is 0 (SRD 5.1, Conditions); the turn's own line says it by the character's gender.
  [DisabledReasonCode.GRAPPLED]: 'Em um agarrão',
  // An effect or a condition writes its own sentence (`text_pt`); these are the words if it came without.
  [DisabledReasonCode.INCAPACITATED]: 'Você não pode agir.',
  [DisabledReasonCode.EFFECT_LETHARGY]: 'Indisponível por um efeito',
  [DisabledReasonCode.SPEED_ZERO]: 'Indisponível: deslocamento 0',
  // Armor or a shield without proficiency stops every spell (SRD 5.1, "Armor").
  [DisabledReasonCode.ARMOR_NOT_PROFICIENT]: 'Armadura ou escudo sem proficiência',
  // A wall needs its shape, size and damaging side; the cast sheet's "Onde fica" sends them, so the server no longer lists the
  // spell with this reason. It stays so an answer that carries it still reads.
  [DisabledReasonCode.WALL_PLACEMENT_REQUIRED]: 'Falta dizer onde fica a muralha',
  // A creature commanded with its owner's bonus action.
  [DisabledReasonCode.COMMAND_OUT_OF_RANGE]: 'Longe demais de quem comanda',
  [DisabledReasonCode.COMMAND_OWNER_CANNOT_ACT]: 'Quem comanda não pode agir',
  [DisabledReasonCode.COMMAND_DONE]: 'Já agiu neste turno',
};

/** Why an option is disabled, in words, by code. `''` when there is none. */
export function reasonText(reason: DisabledReason | undefined, master = false): string {
  if (!reason) {
    return '';
  }
  // An effect, a condition or a spell writes its own sentence (RN-22), already without a cause the caller may not read.
  const own = master ? reason.textMasterPt || reason.textPt : reason.textPt;
  if (own) {
    return own;
  }
  if (reason.code === DisabledReasonCode.NO_USES) {
    return `Sem usos: ${rechargeText(reason.recharge)}`;
  }
  return REASON_TEXT[reason.code] ?? 'Indisponível agora';
}

/** A reaction row has no button by design: "Escudo" waits to be hit. Its
 * reason is a hint, not a block, so the row doesn't read as disabled. */
export function isReactionHint(reason: DisabledReason | undefined): boolean {
  return (
    reason?.code === DisabledReasonCode.REACTION_ONLY_WHEN_HIT ||
    reason?.code === DisabledReasonCode.REACTION_ONLY
  );
}

/** "1d8 + 3": the dice as the sheet writes them, with the sign spaced and a real minus. */
export function spacedDice(dice: string): string {
  return dice.replace(/\s*([+-])\s*/g, (_, sign: string) => ` ${sign === '-' ? '−' : '+'} `);
}

/** "1d10 + 3": the dice of the grip in use, written as the rail writes them (the character sheet's attack row too). */
export function gripDice(attack: Attack): string {
  return spacedDice(gripDamage(attack));
}

/** The damage dice the attack rolls: the server says how a versatile weapon is held, and the attack rolls the dice of that grip. */
export function gripDamage(attack: Attack): string {
  return attack.grip === VersatileGrip.TWO_HANDS ? attack.versatileDamage : attack.damage;
}

/** "1d4 + 2 perfurante" for a weapon, "1d10 de fogo" for a cantrip: the dice
 * as the sheet writes them, spaced, and the damage type. */
export function damageText(attack: Attack): string {
  const parts = (attack.bonusParts ?? []).map(
    (p) => ` + ${typed(String(p.amount), p.damageTypePt)}`,
  );
  return typed(gripDice(attack), attack.damageTypePt) + parts.join('');
}

/** A damage amount or its dice with the type: "1d4 + 2 perfurante", "1d10 de fogo". */
function typed(dice: string, type: string): string {
  const adjective = /^(cortante|perfurante|contundente)$/.test(type);
  if (!type) {
    return dice;
  }
  // A cantrip's dice grow with the level and have no modifier: "de fogo".
  return /[+−]/.test(dice) || adjective ? `${dice} ${type}` : `${dice} de ${type}`;
}

/** " + 3 frio": the damage of another type an attack adds, written after its dice and type; `''` without one. */
export function bonusPartsText(attack: Attack): string {
  return (attack.bonusParts ?? []).map((p) => ` + ${p.amount} ${p.damageTypePt}`).join('');
}

/** Whether an attack is made with the bonus action now (off hand, Artes Marciais, Rajada de Golpes, Frenesi, a trait of the stat block). */
export function isBonusAttack(o: AttackOption): boolean {
  return o.bonusRule !== BonusAttackRule.UNSPECIFIED;
}

/** The line under a bonus action attack that can be made now: which rule makes
 * it one. `''` for an attack of the action, and for one that cannot be made
 * (its reason says why). */
export function bonusAttackLine(o: AttackOption): string {
  if (!o.enabled) {
    return '';
  }
  switch (o.bonusRule) {
    case BonusAttackRule.OFF_HAND:
      return o.bonusDropsModifier
        ? 'Ataque com a outra mão, sem o modificador no dano'
        : 'Ataque com a outra mão';
    case BonusAttackRule.MARTIAL_ARTS:
      return 'Golpe desarmado das Artes Marciais';
    case BonusAttackRule.FLURRY_OF_BLOWS:
      return `Rajada de Golpes: ${flurryLeftText(o.bonusAttacksLeft)}`;
    case BonusAttackRule.FRENZY:
      return 'Frenesi: ataque corpo a corpo como ação bônus';
    case BonusAttackRule.TRAIT:
      return 'Característica da criatura: ataque como ação bônus';
    default:
      return '';
  }
}

/** What a bonus action attack spent, once it is made: the bonus action, or one
 * of the strikes of Rajada de Golpes (`left` is how many there were before it).
 * `''` for an attack of the action. */
export function bonusSpentText(rule: BonusAttackRule | undefined, left = 1): string {
  switch (rule) {
    case BonusAttackRule.FLURRY_OF_BLOWS:
      return left > 1
        ? `Rajada de Golpes: ${flurryLeftText(left - 1)}.`
        : 'Rajada de Golpes: acabaram os golpes.';
    case BonusAttackRule.OFF_HAND:
    case BonusAttackRule.MARTIAL_ARTS:
    case BonusAttackRule.FRENZY:
    case BonusAttackRule.TRAIT:
      return 'Sua ação bônus foi usada.';
    default:
      return '';
  }
}

/** "Rajada Mística: 2 raios restantes": the beams of a cantrip cast (Eldritch
 * Blast) still to fire, once the first one spent the action. `''` otherwise. */
export function beamsLeftLine(o: AttackOption): string {
  if (!o.enabled || o.beamsLeft <= 0 || !o.attack) {
    return '';
  }
  return `${attackName(o.attack)}: ${o.beamsLeft === 1 ? '1 raio restante' : `${o.beamsLeft} raios restantes`}`;
}

/** What both end buttons say while beams of a cantrip cast, or else strikes of Rajada de Golpes, are still to make. `''` when none is. */
export function stillToMakeWords(attacks: readonly AttackOption[]): string {
  const blast = attacks.find((o) => o.enabled && o.beamsLeft > 0 && o.attack);
  if (blast?.attack) {
    return leftWords(blast.beamsLeft, 'raio', 'raios', attackName(blast.attack));
  }
  const strike = attacks.find((o) => o.enabled && o.bonusAttacksLeft > 0);
  return strike ? leftWords(strike.bonusAttacksLeft, 'golpe', 'golpes', 'Rajada de Golpes') : '';
}

/**
 * What a part and the master's buttons say while attacks of the Attack action are still to make. `''` while the action
 * is free (the server counts all the attacks then), when none is left, or when the one cannot act.
 */
export function attacksLeftWords(
  own: Pick<Combatant, 'actionUsed' | 'bonusActionUsed'> & Partial<Pick<Combatant, 'conditions'>>,
  attacksLeft: number,
): string {
  if (!own.actionUsed || attacksLeft <= 0 || cannotAct(own)) {
    return '';
  }
  return `${leftCount(attacksLeft, 'ataque', 'ataques')} desta ação.`;
}

function leftWords(left: number, one: string, many: string, name: string): string {
  return `${leftCount(left, one, many)} de ${name}.`;
}

function leftCount(left: number, one: string, many: string): string {
  return left === 1 ? `Ainda falta 1 ${one}` : `Ainda faltam ${left} ${many}`;
}

/** What a beam spent, once it is fired: the beams still to fire, or the action
 * with the last one. `before` is how many beams were to fire before this one
 * (the option's `beamsLeft`, or the attack's `beams` for the first). */
export function beamSpentText(name: string, before: number): string {
  const left = before - 1;
  if (left <= 0) {
    return 'Sua ação foi usada.';
  }
  return `${name}: ${left === 1 ? '1 raio restante' : `${left} raios restantes`}.`;
}

/** The key of the monk's ki resource (`Action.resource_key`): its features spend 1 ki point each use. */
const KI_RESOURCE = 'ki';

/**
 * What a feature row says about its resource. A ki feature (Rajada de Golpes, Defesa Paciente, Passo do Vento)
 * says what one use costs and what is left, in ki points, not "N usos"; any other feature says its uses left.
 * `''` when there is nothing to say.
 */
export function featureUsesText(resourceKey: string, usesLeft: number): string {
  if (resourceKey === KI_RESOURCE) {
    return usesLeft > 0 ? `Gasta 1 ki · restam ${usesLeft}` : 'Gasta 1 ki · sem ki';
  }
  return usesLeft > 0 ? `${usesLeft} ${usesLeft === 1 ? 'uso' : 'usos'}` : '';
}

/** "2 golpes restantes", "1 golpe restante": the unarmed strikes of Rajada de Golpes still to make. */
export function flurryLeftText(left: number): string {
  return left === 1 ? '1 golpe restante' : `${left} golpes restantes`;
}

/** "corpo a corpo" for a close attack, "alcance 36 m" for the rest. With
 * `reach`, a close attack says its reach too ("corpo a corpo, 1,5 m"). */
export function rangeText(attack: Attack, reach = false): string {
  if (isRangedThrow(attack)) {
    return tight(
      `${metersText(attack.rangeFt)}; até ${metersText(attack.longRangeFt)} com desvantagem`,
    );
  }
  if (isMelee(attack)) {
    // A reach past the usual 1,5 m is always said.
    const said = reach || attack.rangeFt > SQUARE_FT;
    return said ? `corpo a corpo, ${metersText(attack.rangeFt || SQUARE_FT)}` : 'corpo a corpo';
  }
  return `alcance ${metersText(attack.rangeFt)}`;
}

/** A thrown weapon with its two distances (the server says it is thrown; a bow has the same two numbers and is not). */
function isThrow(attack: Attack): boolean {
  return attack.thrown && attack.kind !== AttackKind.SPELL && attack.longRangeFt > 0;
}

/** "Arremesso: 6 m, até 18 m": the line under a thrown weapon on the sheet; empty for any other attack. */
export function throwLine(attack: Attack): string {
  return isThrow(attack)
    ? tight(`Arremesso: ${metersText(attack.rangeFt)}, até ${metersText(attack.longRangeFt)}`)
    : '';
}

/** A weapon whose range IS the throw (the Boleadeira, a dart): board 580-16 card 10 draws its row with the distances and the
 * note. A thrown melee weapon (a dagger) keeps its short row: the throw is a side use of it. */
function isRangedThrow(attack: Attack): boolean {
  return isThrow(attack) && !attack.melee;
}

/** "Arremesso: não gasta munição.": the note under a ranged thrown weapon in combat; empty for any other attack. */
export function throwNote(attack: Attack): string {
  return isRangedThrow(attack) ? 'Arremesso: não gasta munição.' : '';
}

/** A close attack with no range of its own: the server's `melee`, whatever its reach, or one of
 * 1,5 m at most (a touch spell is not `melee`). */
export function isMelee(attack: Attack): boolean {
  return attack.longRangeFt === 0 && (attack.melee || attack.rangeFt <= SQUARE_FT);
}

/** "+6 para acertar · 1d10 de fogo · alcance 36 m". */
export function attackDetail(attack: Attack, reach = false, noDamage = ''): string {
  // A cantrip that asks for a saving throw has no roll to hit: it has a DC.
  const bonus =
    attack.saveDc > 0
      ? `CD ${attack.saveDc}`
      : `${attack.attackBonus < 0 ? '−' : '+'}${Math.abs(attack.attackBonus)} para acertar`;
  return tight(joinDots([bonus, damageText(attack) || noDamage, rangeText(attack, reach)]));
}

/**
 * The second line under the stats of a versatile weapon (board 580-14, canvas H), by the grip the server worked out
 * from the gear. One hand, because a shield or another weapon is in hand: "Com duas mãos, sem o escudo: 1d8 + 3" (the
 * stats line keeps the one-handed dice). One hand with nothing else in it, because the Dueling style's bonus needs the
 * one hand: "Com duas mãos, sem o Duelismo: 1d10 + 3" (the stats line keeps the one-handed dice with the bonus). Both hands: "Com duas mãos; com uma: 1d6 + 3" (the stats line shows the
 * two-handed dice). Empty for any other attack.
 */
export function versatileLine(attack: Attack): string {
  // The dice stay on one line ("1d10 + 3" never breaks before the "+ 3").
  const block = (dice: string) => spacedDice(dice).replace(/ ([+−]) /g, '\u00a0$1\u00a0');
  switch (attack.grip) {
    case VersatileGrip.ONE_HAND_SHIELD:
      return `Com duas mãos, sem o escudo: ${block(attack.versatileDamage)}`;
    case VersatileGrip.ONE_HAND_WEAPON:
      return `Com duas mãos, sem a outra arma: ${block(attack.versatileDamage)}`;
    case VersatileGrip.ONE_HAND_DUELING:
      return `Com duas mãos, sem o Duelismo: ${block(attack.versatileDamage)}`;
    case VersatileGrip.TWO_HANDS:
      return `Com duas mãos; com uma: ${block(attack.damage)}`;
    default:
      return '';
  }
}

/** "Cimitarra +5": the master's radio rows. */
export function attackTitle(attack: Attack): string {
  return `${attack.namePt || attack.name} ${attack.attackBonus < 0 ? '−' : '+'}${Math.abs(attack.attackBonus)}`;
}

/** An attack's name for a button and a sentence: the server's Portuguese name (a creature's attacks included), the English one when there is none. */
export function attackName(attack: Attack): string {
  return attack.namePt || attack.name;
}

/** A cantrip's key is a spell's ("spell:…"); a creature's attack is "monster:…" or "creature:…@mesa#…". */
export function isCantripKey(key: string): boolean {
  return key.startsWith('spell:');
}

/** A spell's attack cantrip. A stat block's attack may be rolled as a spell attack and is no cantrip. */
export function isCantrip(attack: Attack): boolean {
  return attack.kind === AttackKind.SPELL && isCantripKey(attack.key);
}

/** Whether the screens call the line "Truque": an attack cantrip, or a cantrip made with a weapon. */
export function calledCantrip(attack: Attack): boolean {
  return isCantrip(attack) || !!attack.castSpellKey;
}

/** Whether the line costs what a cantrip costs, and may be made when one may: a spell attack, a stat block's included, or a cantrip made with a weapon. */
export function takesWholeAction(attack: Attack): boolean {
  return attack.kind === AttackKind.SPELL || !!attack.castSpellKey;
}

/** An attack an extra action may make: a weapon's, with no saving throw and not the whole action. */
export function isExtraWeapon(attack: Attack | undefined): boolean {
  return attack?.kind === AttackKind.WEAPON && !takesWholeAction(attack) && attack.saveDc === 0;
}

/**
 * Where a granted spell comes from and what it costs: "Graça · À vontade", "Graça · 1 uso", "Graça · gasta 2 · 3 usos".
 * A grant that casts above the spell's own level (`spellLevel`) says so at the end: "Legado · 1 uso · no 2º nível".
 */
export function grantLine(g: SpellGrantOption, spellLevel: number): string {
  const left = g.usesLeft === 1 ? '1 uso' : `${g.usesLeft} usos`;
  const uses = g.atWill ? 'À vontade' : g.usesCost > 1 ? `gasta ${g.usesCost} · ${left}` : left;
  const line = `${g.sourceNamePt} · ${uses}`;
  return `${line}${aboveOwnLevel(g.castLevel, spellLevel)}`;
}

/** The tags under a spell's name: its circle, and the economy when it is not
 * an action ("Reação", "Ação bônus"): the spells of every economy share one
 * list in the server's order (E8-02). */
export function spellTags(o: SpellOption): string[] {
  const tags = [circleLabel(o.spell?.level ?? 0)];
  if (o.spell?.concentration) {
    tags.push('Concentração');
  }
  if (o.spell?.ritual) {
    tags.push('Ritual');
  }
  if (o.economy === ActionEconomy.BONUS_ACTION) {
    tags.push('Ação bônus');
  } else if (o.economy === ActionEconomy.REACTION) {
    tags.push('Reação');
  }
  return tags;
}

/** What the "Reação" spell does for the line under its name: Escudo asks when
 * a hit lands, so it says so instead of its school. */
export function spellLine(o: SpellOption, summary = ''): string {
  if (o.spell?.key === 'spell:shield') {
    return 'Quando você for atingido, o app pergunta se quer usar.';
  }
  const level = o.spell?.level ?? 0;
  // A granted spell says where it comes from before anything else: the same spell may stand twice in the list.
  const parts = [o.grant ? grantLine(o.grant, level) : '', summary || o.spell?.schoolNamePt || ''];
  const free = o.slots.reduce((sum, s) => sum + s.free, 0);
  if (level > 0 && o.enabled && free === 1 && !o.grant) {
    parts.push(`gasta o último espaço de ${circleLabel(o.slots[0].level)}`);
  }
  return tight(joinDots(parts.filter(Boolean)));
}

/** The economy a group of the screen stands for. */
export type EconomyGroup = 'action' | 'bonus' | 'reaction';

export function groupOf(economy: ActionEconomy): EconomyGroup | null {
  switch (economy) {
    case ActionEconomy.ACTION:
      return 'action';
    case ActionEconomy.BONUS_ACTION:
      return 'bonus';
    case ActionEconomy.REACTION:
      return 'reaction';
    default:
      return null;
  }
}

/** The options of one economy, split the way the screen draws them. */
export interface GroupOptions {
  readonly spells: readonly SpellOption[];
  readonly features: readonly ActionOption[];
}

export function optionsFor(options: TurnOptions, group: EconomyGroup): GroupOptions {
  return {
    spells: options.spells.filter((s) => groupOf(s.economy) === group),
    // A feature that costs nothing (Surto de Ação) is used during the turn: it
    // stands with the Ação's abilities rather than in a group of its own.
    features: options.featureActions.filter((a) => {
      const economy = a.action?.economy ?? 0;
      return groupOf(economy) === group || (group === 'action' && economy === ActionEconomy.FREE);
    }),
  };
}

/** The word on a group's pill. */
export function groupState(used: boolean): string {
  return used ? 'Usada' : 'Disponível';
}

/** "Encerrar turno" is outlined while the action or the bonus action is
 * still available, and the filled button once both are used (timeline.md,
 * shared decision 2). */
export function endTurnIsPrimary(own: { actionUsed: boolean; bonusActionUsed: boolean }): boolean {
  return own.actionUsed && own.bonusActionUsed;
}

/** The counting magic bonus (0 to 3) the server says is inside an attack option's numbers; 0 when it says none. */
export function magicBonusOf(o: AttackOption | undefined): number {
  return o?.magicBonus ?? 0;
}

/** The marks of a weapon attack, for its chip beside the name; none for a spell or a creature's attack.
 * A counting +N (`bonus`) takes the place of "Mágica". */
export function attackMarksOf(a: Attack | undefined, bonus = 0): MarksVm | null {
  if (a?.kind !== AttackKind.WEAPON) {
    return null;
  }
  const marks = attackMarksFor(
    { silvered: a.silvered, adamantine: a.adamantine, magical: a.magical },
    bonus,
  );
  return markWords(marks).length > 0 ? (marks ?? null) : null;
}
