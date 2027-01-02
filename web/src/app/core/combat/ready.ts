import { AttackKind } from '../../../gen/meurpg/rules/v1/rules_pb';
import { type GetTurnOptionsResponse, ReadiedKind } from '../../../gen/meurpg/play/v1/combat_pb';
import {
  ActionEconomy,
  DisabledReasonCode,
  type ActionOption,
  type AttackOption,
  type SpellOption,
  type TurnOptions,
} from '../../../gen/meurpg/rules/v1/rules_pb';
import { joinDots, tight } from '../format/text';
import { CHOICE_ASKS, type CastChoice } from './ready-choices';
import type { ReadyArgs } from './combat-client-ready';
import { conditionMissing, needsCondition } from '../effects/condition-choice';
import { circleLabel } from './combat-grid';
import { THEATRE_WHY } from './theatre';
import {
  attackDetail,
  attackName,
  damageText,
  rangeText,
  reasonText,
  spellLine,
  takesWholeAction,
  calledCantrip,
} from './combat-options';
import { cantripLineOf } from './cantrip-line';

/**
 * The words and the choices of "Preparar" (#582, boards 582-01, 582-02 and 582-09): the Ready sheet's kinds and lists, the
 * trigger's count, and the request it sends. Everything here is for DISPLAY and for building the call: the server checks
 * the call again (`ReadyAction`) and its refusal is the one that counts. Plain functions, no Angular.
 */

/** The most characters a trigger may have, once trimmed (`ReadyActionRequest.trigger_text`). */
export const READY_TRIGGER_MAX = 200;

/** The four things a combatant may hold. */
export type ReadyKind = 'attack' | 'spell' | 'move' | 'other';

/** What a kind button says and, when it cannot be chosen, why. */
export interface ReadyKindChoice {
  readonly key: ReadyKind;
  readonly label: string;
  readonly icon: string;
  /** Why the kind is off, in the sheet; `''` when it can be chosen. */
  readonly blocked: string;
}

/** One slot level a held spell may be cast with. */
export interface ReadySlot {
  readonly level: number;
  readonly text: string;
}

/** One card of the list under the kind: an attack, a spell or a standard action. */
export interface ReadyRow {
  /** The key sent as `action_key` (attack, standard action) or `spell_key`. */
  readonly id: string;
  readonly title: string;
  readonly sub: string;
  /** Why it cannot be held, written in the card; `''` when it can. */
  readonly blocked: string;
  /** A spell: its circle, 0 for a cantrip; and the slot levels it may be cast with (empty for a cantrip). */
  readonly level: number;
  readonly slots: readonly ReadySlot[];
  /** A spell whose energy holds the concentration: every one does (the held spell is the concentration). */
  readonly spell: boolean;
}

/** A spell that asks the caster an ability, creatures or a damage type: the Ready sheet leaves it off (#857), see `readyChoices`. */
export function choicePendingText(choice: CastChoice): string {
  return `Soltar pela janela ainda não dá para esta magia: ela pede ${CHOICE_ASKS[choice]} ao conjurar.`;
}
export const NO_ATTACK_TEXT = 'Você não tem um ataque para preparar.';
export const NO_OTHER_TEXT = 'Nenhuma outra ação pode ser preparada agora.';
export const EMPTY_TRIGGER_TEXT = 'Escreva quando a ação dispara.';
export const LONG_TRIGGER_TEXT = `Até ${READY_TRIGGER_MAX} caracteres.`;
export const TRIGGER_HINT = 'O mestre decide quando acontece.';
/** The refusal of a call that did not reach the server or failed for no reason the app knows: nothing was spent. */
export const READY_FAILED_TEXT = 'Não deu para preparar agora. Nada foi gasto. Tente de novo.';

/** The standard actions that cannot be held: Attack, Cast a Spell and Ready have their own routes, Hide and Help have their own
 * calls, Dash and Disengage last only for the turn they are taken on. The server refuses them too (`READY_ACTION`). */
const NOT_HELD = /^standard:(attack|cast-a-spell|ready|hide|help|dash|disengage)$/;

/** Whether the standard action is the Ready action itself ("Preparar"). */
export function isReadyOption(o: ActionOption): boolean {
  return o.viaReadyAction;
}

/** The standard actions that stay buttons: everything but "Preparar", which has its own row. */
export function withoutReady(list: readonly ActionOption[]): ActionOption[] {
  return list.filter((a) => !isReadyOption(a));
}

export { holdsReadied } from './ready-card';

const KINDS: readonly Omit<ReadyKindChoice, 'blocked'>[] = [
  { key: 'attack', label: 'Ataque', icon: 'swords' },
  { key: 'spell', label: 'Magia', icon: 'auto_fix_high' },
  { key: 'move', label: 'Mover', icon: 'directions_walk' },
  { key: 'other', label: 'Outra', icon: 'more_horiz' },
];

/** The weapon and natural attacks that can be held; a cantrip that attacks is held as a spell. */
function heldAttacks(options: TurnOptions): readonly AttackOption[] {
  return options.attacks.filter((a) => a.attack && !takesWholeAction(a.attack));
}

/** The cantrips that attack or ask for a save: held as a spell, with no slot. */
function cantripAttacks(options: TurnOptions): readonly AttackOption[] {
  return options.attacks.filter((a) => a.attack && takesWholeAction(a.attack));
}

/** The standard actions the sheet offers under "Outra". */
function heldOthers(options: TurnOptions): readonly ActionOption[] {
  return options.standardActions.filter((a) => a.action && !NOT_HELD.test(a.action.key));
}

/**
 * How far the sheet says a readied move goes. The walking speed is not the readier's speed: the server holds the most of the
 * speeds on any surface (`readyMoveFt`), so a swimmer or a flier with 0 to walk can ready a move, and only the server refuses one.
 * The distance is written only when it is the walking speed (a Dash or another surface changes it: "até o seu deslocamento").
 */
export function readySpeed(walkFt: number, res: GetTurnOptionsResponse): number {
  const best = res.options?.economy?.movement?.speedFt;
  return best === undefined || best === walkFt ? walkFt : 0;
}

/** The kind buttons, in the board's order: "Magia" only for a combatant with spells; "Mover" only on a map, where the window moves the token (#856). */
export function readyKinds(
  options: TurnOptions,
  where: { readonly theatre: boolean },
): readonly ReadyKindChoice[] {
  const hasSpells = readySpellRows(options).length > 0;
  return KINDS.filter((k) => k.key !== 'spell' || hasSpells).map((k) => ({
    ...k,
    blocked: kindBlocked(k.key, options, where.theatre),
  }));
}

function kindBlocked(kind: ReadyKind, options: TurnOptions, theatre: boolean): string {
  switch (kind) {
    case 'attack':
      return heldAttacks(options).length === 0 ? NO_ATTACK_TEXT : '';
    case 'move':
      return theatre ? THEATRE_WHY : '';
    case 'other':
      return heldOthers(options).length === 0 ? NO_OTHER_TEXT : '';
    default:
      return '';
  }
}

/** The attacks: "Espada longa · +6 para acertar · 1d8 + 3 cortante · 1,5 m". Held whether or not the Attack action is free now. */
export function readyAttackRows(options: TurnOptions): readonly ReadyRow[] {
  return heldAttacks(options).map((o) => ({
    id: o.attack?.key ?? '',
    title: attackName(o.attack!),
    sub: attackDetail(o.attack!, true),
    blocked: '',
    level: 0,
    slots: [],
    spell: false,
  }));
}

/** "1º nível · restam 2": a slot level and how many are free. */
function slotText(level: number, free: number): string {
  const word = free === 1 ? 'resta 1' : `restam ${free}`;
  return `${level}º nível · ${word}`;
}

/** The levels a spell can be held with, one entry each: pact and plain slots of one level count together. */
function slotsOf(o: SpellOption): readonly ReadySlot[] {
  const free = new Map<number, number>();
  for (const s of o.slots) {
    if (!s.resource) {
      free.set(s.level, (free.get(s.level) ?? 0) + s.free);
    }
  }
  return [...free.entries()]
    .filter(([, n]) => n > 0)
    .sort(([a], [b]) => a - b)
    .map(([level, n]) => ({ level, text: slotText(level, n) }));
}

/** Why a spell cannot be held, in the card; `''` when it can. Only a spell of 1 action can (SRD 5.1, "Ready"). */
function spellBlocked(o: SpellOption): string {
  if (o.economy === ActionEconomy.REACTION) {
    return 'É uma reação: só uma magia de 1 ação pode ser preparada.';
  }
  if (o.economy === ActionEconomy.BONUS_ACTION) {
    return 'É uma ação bônus: só uma magia de 1 ação pode ser preparada.';
  }
  if (o.economy !== ActionEconomy.ACTION) {
    return 'Demora mais de 1 ação: só uma magia de 1 ação pode ser preparada.';
  }
  if (!o.enabled) {
    return o.reason?.code === DisabledReasonCode.NO_SLOT
      ? `Sem espaços de ${o.spell?.level ?? 1}º nível.`
      : reasonText(o.reason);
  }
  return '';
}

/** Why the window cannot release a spell that asks the caster a choice (an ability, creatures, a damage type); `''` when it asks none. */
function choiceBlocked(choices: ReadonlyMap<string, CastChoice>, key: string): string {
  const choice = choices.get(key);
  return choice ? choicePendingText(choice) : '';
}

/** "1º nível · 1 ação · Evocação ...": the line under a spell's name. */
function spellSub(o: SpellOption, level: number, summaries: ReadonlyMap<string, string>): string {
  const line = spellLine(o, summaries.get(o.spell?.key ?? '') ?? '');
  const action = o.economy === ActionEconomy.ACTION ? '1 ação' : '';
  return tight(joinDots([circleLabel(level), action, line].filter(Boolean)));
}

/**
 * The spells: the cantrips that attack, then the spells of the list the server sends. A spell a feature grants is not offered (the
 * server holds the class spells only). A spell that is not of 1 action, or has no slot, is listed with its reason, and so is one that
 * asks a choice at the cast (`choices`, see `readyChoices`). A spell placed on the map is held like any other: the window releases it there.
 */
export function readySpellRows(
  options: TurnOptions,
  summaries: ReadonlyMap<string, string> = new Map(),
  choices: ReadonlyMap<string, CastChoice> = new Map(),
): readonly ReadyRow[] {
  const cantrips: ReadyRow[] = cantripAttacks(options).map((o) => ({
    id: o.attack?.key ?? '',
    title: attackName(o.attack!),
    sub: tight(
      joinDots(
        [
          calledCantrip(o.attack!) ? circleLabel(0) : '',
          o.attack!.saveDc > 0
            ? `CD ${o.attack!.saveDc}`
            : o.attack!.kind === AttackKind.SPELL
              ? 'ataque de magia'
              : '',
          damageText(o.attack!),
          rangeText(o.attack!),
          cantripLineOf(o.attack!).note,
        ].filter(Boolean),
      ),
    ),
    blocked: '',
    level: 0,
    slots: [],
    spell: true,
  }));
  const spells: ReadyRow[] = options.spells
    .filter((o) => o.spell && !o.grant)
    .map((o) => {
      const level = o.spell?.level ?? 0;
      return {
        id: o.spell?.key ?? '',
        title: o.spell?.namePt || o.spell?.name || '',
        sub: spellSub(o, level, summaries),
        blocked: spellBlocked(o) || choiceBlocked(choices, o.spell?.key ?? ''),
        level,
        slots: level > 0 ? slotsOf(o) : [],
        spell: true,
      };
    });
  return [...cantrips, ...spells];
}

/** "Esquivar", "Procurar", "Usar um objeto": the standard actions that are worth holding. */
export function readyOtherRows(options: TurnOptions): readonly ReadyRow[] {
  return heldOthers(options).map((o) => ({
    id: o.action?.key ?? '',
    title: o.action?.namePt ?? '',
    sub: '',
    blocked: o.enabled ? '' : reasonText(o.reason),
    level: 0,
    slots: [],
    spell: false,
  }));
}

/** What the Ready sheet says when the pick it had goes: with the reason its card still writes, or asking for another. */
export function readyGoneText(why: string): string {
  const gone = 'O que você escolheu não pode mais ser preparado';
  return why
    ? `${gone}: ${why.charAt(0).toLowerCase()}${why.slice(1).replace(/\.$/, '')}.`
    : `${gone}. Escolha de novo.`;
}

/** The trigger as the field stands: how many characters it has (trimmed, as the server counts) and what the field says about it. */
export function triggerState(
  text: string,
  touched: boolean,
): { readonly count: number; readonly error: string } {
  const count = [...text.trim()].length; // runes, as the server counts (utf8.RuneCount)
  if (count > READY_TRIGGER_MAX) {
    return { count, error: LONG_TRIGGER_TEXT };
  }
  return { count, error: touched && count === 0 ? EMPTY_TRIGGER_TEXT : '' };
}

/** The wire kind of a sheet kind. */
export function wireKind(kind: ReadyKind): ReadiedKind {
  switch (kind) {
    case 'attack':
      return ReadiedKind.ATTACK;
    case 'spell':
      return ReadiedKind.SPELL;
    case 'move':
      return ReadiedKind.MOVE;
    default:
      return ReadiedKind.OTHER;
  }
}

/** What the player picked. */
export interface ReadyPick {
  readonly kind: ReadyKind;
  /** The key of the attack, the standard action or the spell; `''` for a move. */
  readonly key: string;
  /** A leveled spell: the slot level; 0 otherwise. */
  readonly slotLevel: number;
  /** The creature the trigger names, or `''`. */
  readonly targetId: string;
  readonly trigger: string;
  /** Cego or Surdo, for Cegueira/Surdez; `''` until picked. */
  readonly conditionKey?: string;
}

/** The arguments of `ReadyAction`, as the call takes them: the key goes to `action_key` or to `spell_key` by the kind. */
export function readyArgs(
  pick: ReadyPick,
): Pick<
  ReadyArgs,
  | 'kind'
  | 'actionKey'
  | 'spellKey'
  | 'slotLevel'
  | 'targetCombatantId'
  | 'triggerText'
  | 'conditionKey'
> {
  const spell = pick.kind === 'spell';
  return {
    kind: wireKind(pick.kind),
    actionKey: pick.kind === 'attack' || pick.kind === 'other' ? pick.key : '',
    spellKey: spell ? pick.key : '',
    slotLevel: spell ? pick.slotLevel : 0,
    targetCombatantId: pick.targetId,
    triggerText: pick.trigger.trim(),
    ...(spell && needsCondition(pick.key) ? { conditionKey: pick.conditionKey } : {}),
  };
}

/** Why "Preparar" is not ready yet, in words; `''` when it is. */
export function readyMissing(
  pick: ReadyPick,
  row: ReadyRow | undefined,
  kindBlockedText: string,
): string {
  if (kindBlockedText) {
    return kindBlockedText;
  }
  if (pick.kind !== 'move' && (!row || row.blocked)) {
    return row?.blocked || 'Escolha o que preparar.';
  }
  if (pick.kind === 'spell' && row && row.level > 0 && pick.slotLevel === 0) {
    return 'Escolha o espaço de magia.';
  }
  const condition =
    pick.kind === 'spell' ? conditionMissing(pick.key, pick.conditionKey ?? '') : '';
  if (condition) {
    return condition;
  }
  const t = triggerState(pick.trigger, true);
  return t.count === 0 ? EMPTY_TRIGGER_TEXT : t.error;
}

export { heldName } from './ready-held';
