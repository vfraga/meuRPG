import type { Combatant } from '../../../gen/meurpg/play/v1/combat_pb';
import type { JumpLimits } from '../../../gen/meurpg/rules/v1/rules_pb';
import { metersFixed } from '../units';
import { creatureJump, creatureSubject } from './commanded-words';
import { HEIGHT_STEP_DFT, type JumpMode, limitFor, maxHeight } from './jump-plan';
import { SPEND_MAX_FT, SPEND_STEP_FT, clampSpend } from './theatre';

/**
 * "Gastar movimento" without a map, with its "Saltar" (#1170) and its crawl (#1164): the number, its stops and the words. The
 * limits are the server's (`options.jumps`), the movement left too (`movement_left_*`), and the server judges the request. What is
 * worked out here: a crawl costs one foot more per foot (`Combatant.crawling`), a jump costs its own length, and a player's jump
 * is at most the lower of its limit and the movement left (the master is held by the movement alone). Pure functions.
 */

/** Tenths of a foot in a foot. */
const DFT_PER_FT = 10;

/** A long jump steps one square (1,5 m), as the walk does; its last step is what is left up to the limit. */
const LONG_STEP_DFT = SPEND_STEP_FT * DFT_PER_FT;

export type SpendMode = 'walk' | 'jump';

/** What the player or the master chose. `heightDft: null` is the high jump's start: its maximum. */
export interface SpendPick {
  readonly mode: SpendMode;
  readonly kind: JumpMode;
  /** `null` until chosen: the server's `running_start` (false without a map, so "Parado"). */
  readonly running: boolean | null;
  /** How far was walked, crawled or jumped, in tenths of a foot (the walk reads it in whole feet). */
  readonly dft: number;
  readonly heightDft: number | null;
}

export const FIRST_PICK: SpendPick = {
  mode: 'walk',
  kind: 'long',
  running: null,
  dft: LONG_STEP_DFT,
  heightDft: null,
};

export type SpendSubject = Pick<Combatant, 'movementLeftDft' | 'movementLeftFt' | 'crawling'> &
  Partial<Pick<Combatant, 'actsOnOwnerBonus' | 'label'>>;

export interface SpendView {
  readonly jumping: boolean;
  readonly kind: JumpMode;
  readonly running: boolean;
  /** The "Saltar" segment exists (the creature has jump limits), and whether it is off (it must stand up first). */
  readonly hasJump: boolean;
  readonly jumpOff: boolean;
  readonly crawling: boolean;
  /** The amount now: whole feet walked or crawled, or the jump's length or height in tenths of a foot. */
  readonly ft: number;
  readonly jumpDft: number;
  /** The movement it costs, in tenths of a foot. */
  readonly costDft: number;
  /** "1,5 m". */
  readonly text: string;
  /** The line over the number. */
  readonly caption: string;
  /** "4,5 m com corrida": the jump's limit as the running start picked. */
  readonly limitText: string;
  readonly canLess: boolean;
  readonly canMore: boolean;
  /** Why the plus stopped, or `''`. The master's limit is the movement alone. */
  readonly stopLine: string;
  /** A crawl with too little left for one step: it reads as no movement left. */
  readonly spent: boolean;
  /** Something can be sent. */
  readonly can: boolean;
}

const runWord = (running: boolean) => (running ? 'com corrida' : 'parado');

/** What a jump is over the limits and the movement left: the most that can be chosen. */
function jumpCap(limitDft: number, leftDft: number, master: boolean): number {
  return Math.max(0, master ? leftDft : Math.min(limitDft, leftDft));
}

type ViewBase = Pick<
  SpendView,
  'jumping' | 'kind' | 'running' | 'hasJump' | 'jumpOff' | 'crawling'
>;

/** The walk, or the crawl: whole feet. */
function walkView(c: SpendSubject, pick: SpendPick, base: ViewBase): SpendView {
  const left = Math.max(0, c.movementLeftDft);
  // A crawl costs double, so it goes only as far as half of what is left.
  const limitFt = c.crawling ? Math.floor(left / (2 * DFT_PER_FT)) : Math.max(0, c.movementLeftFt);
  const ft = clampSpend(Math.floor(pick.dft / DFT_PER_FT), limitFt);
  const canMore = ft < Math.min(limitFt, SPEND_MAX_FT);
  const spent = c.crawling && limitFt === 0;
  let stopLine = !canMore && limitFt > 0 ? `Só restam ${metersFixed(left / DFT_PER_FT)}.` : '';
  if (spent) {
    stopLine = `${creatureSubject(c) || 'Você'} já gastou todo o movimento deste turno.`;
  }
  return {
    ...base,
    ft,
    jumpDft: 0,
    costDft: ft * DFT_PER_FT * (c.crawling ? 2 : 1),
    text: metersFixed(ft),
    caption: c.crawling ? 'Rastejando: o dobro · em passos de 1,5 m' : 'Em passos de 1,5 m',
    limitText: '',
    canLess: ft > SPEND_STEP_FT,
    canMore,
    stopLine,
    spent,
    can: ft > 0,
  };
}

/** The number of a jump and its stops. A high one starts at the jump's own maximum, for the master too, who may go past it. */
function jumpAmount(limitDft: number, leftDft: number, pick: SpendPick, master: boolean) {
  const cap = jumpCap(limitDft, leftDft, master);
  if (pick.kind === 'high') {
    const max = maxHeight(cap);
    const chosen = pick.heightDft ?? maxHeight(Math.min(limitDft, leftDft));
    const dft = Math.min(max, Math.max(Math.min(HEIGHT_STEP_DFT, max), chosen));
    return { dft, canLess: dft > HEIGHT_STEP_DFT, canMore: dft < max, step: '0,3 m' };
  }
  const dft = Math.min(cap, Math.max(Math.min(LONG_STEP_DFT, cap), pick.dft));
  return { dft, canLess: dft > LONG_STEP_DFT, canMore: dft < cap, step: '1,5 m' };
}

function jumpView(
  c: SpendSubject,
  jumps: JumpLimits,
  pick: SpendPick,
  master: boolean,
  base: ViewBase,
): SpendView {
  const left = Math.max(0, c.movementLeftDft);
  const limitDft = limitFor({ ...jumps, runningStart: base.running }, pick.kind);
  const { dft, canLess, canMore, step } = jumpAmount(limitDft, left, pick, master);
  const limitText = `${metersFixed(limitDft / DFT_PER_FT)} ${runWord(base.running)}`;
  let stopLine = '';
  if (!master && !canMore && dft > 0) {
    stopLine =
      limitDft <= left
        ? `${creatureJump(c) || 'Seu salto'} vai até ${limitText}.`
        : `Só restam ${metersFixed(left / DFT_PER_FT)}.`;
  }
  return {
    ...base,
    ft: 0,
    jumpDft: dft,
    costDft: dft,
    text: metersFixed(dft / DFT_PER_FT),
    caption: master ? `Em passos de ${step}` : `Até ${limitText} · em passos de ${step}`,
    limitText,
    canLess,
    canMore,
    stopLine,
    spent: false,
    can: dft > 0,
  };
}

/** The view of one pick on a combatant: what the number is, where it stops and what it costs. */
export function spendView(
  c: SpendSubject,
  jumps: JumpLimits | null,
  pick: SpendPick,
  master = false,
): SpendView {
  const jumpOff = !!jumps?.standUpFirst;
  const jumping = pick.mode === 'jump' && !!jumps && !jumpOff;
  const base: ViewBase = {
    jumping,
    kind: pick.kind,
    running: pick.running ?? jumps?.runningStart ?? false,
    hasJump: !!jumps,
    jumpOff,
    crawling: c.crawling && !jumping,
  };
  return jumping ? jumpView(c, jumps, pick, master, base) : walkView(c, pick, base);
}

/** One step up or down from the view's number; a press at a stop changes nothing. */
export function stepPick(pick: SpendPick, view: SpendView, direction: -1 | 1): SpendPick {
  if (direction === 1 ? !view.canMore : !view.canLess) {
    return pick;
  }
  if (!view.jumping) {
    return { ...pick, dft: (view.ft + direction * SPEND_STEP_FT) * DFT_PER_FT };
  }
  if (view.kind === 'high') {
    return { ...pick, heightDft: view.jumpDft + direction * HEIGHT_STEP_DFT };
  }
  const steps = view.jumpDft / LONG_STEP_DFT;
  const next = direction === 1 ? Math.floor(steps) + 1 : Math.ceil(steps) - 1;
  return { ...pick, dft: next * LONG_STEP_DFT };
}

/** "Gastar 6,0 m", "Rastejar 1,5 m", "Saltar 3,0 m", "Saltar 1,8 m para cima". */
export function spendGoLabel(view: SpendView): string {
  if (view.jumping) {
    return view.kind === 'high' ? `Saltar ${view.text} para cima` : `Saltar ${view.text}`;
  }
  return `${view.crawling ? 'Rastejar' : 'Gastar'} ${view.text}`;
}
