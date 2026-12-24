import { signal } from '@angular/core';

import {
  type Combatant,
  type Encounter,
  EncounterBlockedReason,
  MoveMode,
} from '../../../../gen/meurpg/play/v1/combat_pb';
import { encounterBlocked } from '../../../core/combat/combat-errors';
import type { Square } from '../../../core/combat/combat-grid';
import { article } from '../../../core/combat/combat-log';
import { metersFixed } from '../../../core/units';
import type { CombatClient } from '../../../core/combat/combat-client';
import type { MoveResult } from '../../../core/combat/combat-client-types';
import type { JumpRequest } from './move-page/move-page';

/**
 * The jump's call (E9-06): a long jump goes to the square, a high one stays where it is and rises. The same jump again (a lost answer)
 * is a retry: it keeps its `key` and is not charged twice.
 */
export function jumpCall(
  api: Pick<CombatClient, 'moves'>,
  campaignId: string,
  e: Encounter,
  own: Combatant,
  req: JumpRequest,
  key: string,
  mode = MoveMode.UNSPECIFIED,
): Promise<MoveResult> {
  const to = req.kind === 'long' ? req.square : own;
  const jump =
    req.kind === 'long'
      ? ({ kind: 'long' } as const)
      : ({ kind: 'high', heightDft: req.heightDft } as const);
  // A creature that may choose jumps on foot (`mode`): the way is sent only when there is one.
  const args: Parameters<CombatClient['moves']['move']> = [
    campaignId,
    e.id,
    own.id,
    to.col,
    to.row,
    jump,
    key,
  ];
  if (mode) {
    args.push(false, '', false, mode);
  }
  return api.moves.move(...args);
}

/**
 * The walk's call of the "Mover" page. The master's page of a readied move ("Usar pelo jogador") sends `release_readied`, so the walk is the
 * release; every other walk is plain, and a master's drag of the readier stays one (#857).
 */
export function walkCall(
  api: Pick<CombatClient, 'moves'>,
  campaignId: string,
  e: Encounter,
  own: Combatant,
  to: { readonly col: number; readonly row: number },
  releasing: boolean,
  mode = MoveMode.UNSPECIFIED,
): Promise<MoveResult> {
  const args: Parameters<CombatClient['moves']['move']> = [
    campaignId,
    e.id,
    own.id,
    to.col,
    to.row,
  ];
  if (releasing || mode) {
    args.push(undefined, undefined, false, '', releasing);
  }
  if (mode) {
    args.push(mode);
  }
  return api.moves.move(...args);
}

/** How the master drags a token: forced, as a legendary move, or in the way chosen for the creature on turn. */
export interface DragOptions {
  readonly forced: boolean;
  readonly legendary: string;
  readonly way: MoveMode;
}

/** The master's drag: a plain move, with the way of a creature that may choose only when there is one. */
export function dragCall(
  api: Pick<CombatClient, 'moves'>,
  campaignId: string,
  encounterId: string,
  combatantId: string,
  to: { readonly col: number; readonly row: number },
  how: DragOptions,
): Promise<MoveResult> {
  const args: Parameters<CombatClient['moves']['move']> = [
    campaignId,
    encounterId,
    combatantId,
    to.col,
    to.row,
    undefined,
    undefined,
    how.forced,
    how.legendary,
  ];
  if (how.way) {
    args.push(false, how.way);
  }
  return api.moves.move(...args);
}

/** What the live region says of a forced drag. */
export function forcedText(label: string): string {
  const moved = article(label) === 'a' ? 'movida' : 'movido';
  return `${label} foi ${moved} à força. Ninguém recebeu oferta de ataque de oportunidade.`;
}

/** How much a drag refused as too far lacks ("Mover mesmo assim?"), or `null` for any other refusal (a jump's included). */
function lackedBy(err: unknown): string | null {
  const blocked = encounterBlocked(err);
  if (blocked?.reason !== EncounterBlockedReason.TOO_FAR || blocked.jumpLimitDft > 0) {
    return null;
  }
  return metersFixed((blocked.missingDft || blocked.missingFt * 10) / 10);
}

/** An NPC dragged past the movement it has left: the question "Mover mesmo assim?" and the drag it is about. */
export class OverAsk {
  readonly ask = signal<{ readonly label: string; readonly missing: string } | null>(null);
  private drag: { readonly combatantId: string; readonly drop: Square } | null = null;

  /** Asks instead of telling off, when the refusal is a drag too far. */
  offer(c: Combatant, drop: Square, err: unknown): boolean {
    const missing = lackedBy(err);
    if (missing === null) {
      return false;
    }
    this.ask.set({ label: c.label, missing });
    this.drag = { combatantId: c.id, drop: { col: drop.col, row: drop.row } };
    return true;
  }

  /** The drag asked about, which is asked no more. */
  take(): { readonly combatantId: string; readonly drop: Square } | null {
    const drag = this.drag;
    this.ask.set(null);
    this.drag = null;
    return drag;
  }
}

/** "Você saltou 3,0 m.", with what the jump spent, in the server's own numbers; `who` is a commanded creature. */
export function jumpedText(kind: JumpRequest['kind'], spentDft: number, who = ''): string {
  return `${who || 'Você'} saltou ${metersFixed(spentDft / 10)}${kind === 'long' ? '' : ' para cima'}.`;
}

/** What stopped the master's drag short, in the page's notice; `''` when nothing did. */
export function stoppedText(res: MoveResult): string {
  if (res.lockedDoor) {
    // The master walks through closed doors but a locked one stops them too (RN-26).
    return 'Uma porta trancada parou o movimento. Destranque a porta (toque nela no mapa) e mova de novo.';
  }
  // A barred or secret door stops it too: the token stands where it stopped.
  return res.stoppedEarly
    ? 'Uma grade levadiça ou uma porta secreta parou o movimento. Abra a porta (toque nela no mapa) e mova de novo.'
    : '';
}
