/**
 * What an open attack sheet does while its turn's options change under it: it offers no roll while they are read, and
 * goes back to the targets when the one picked is offered no more. Call `watchTarget` in the sheet's injection context.
 */

import { offTurn } from '../../../../core/combat/joint-turn';
import { type Signal, computed, effect, untracked } from '@angular/core';

import type { Attack } from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { takesWholeAction } from '../../../../core/combat/combat-options';
import { OptionsReading } from '../../../../shared/sheet/options-reading';
import { sheetTargetRows } from './attack-sheet-view';
import { reopenedByReaction, spentOf } from './attack-spent';
import type { AttackState } from './attack-state';

export { OptionsReading };

/** What the attack spent, counted from the options as they were when it rolled. */
export function spentNow(s: AttackState, name: string, attack: Attack): Signal<string> {
  const whole = takesWholeAction(attack);
  // Read as the sheet opens: once the damage is rolled, no line waits any more.
  const byReaction = reopenedByReaction(s.data);
  return computed(() => {
    const off = offTurn(s.data.state.encounter(), s.data.attackerId);
    return spentOf({ ...s.data, ...s.far() }, name, whole, off, byReaction);
  });
}

/** The sheet's last button: on the turn it goes back to it; off turn, and on an opportunity attack, it closes. */
export function doneLabelOf(s: AttackState): Signal<string> {
  return computed(() =>
    s.data.opportunity || offTurn(s.data.state.encounter(), s.data.attackerId)
      ? 'Fechar'
      : 'Voltar à sua vez',
  );
}

/**
 * The options are read and the roll has not gone: not once sent, at a result or at the damage. An opportunity attack reads
 * its offer, not the options.
 */
export function readingOf(s: AttackState): Signal<string> {
  return computed(() => {
    const open =
      !s.data.opportunity && !s.sent() && (s.stage() === 'target' || s.stage() === 'roll');
    return (open && s.data.reading?.()) || '';
  });
}

/** The lines that say why the roll is off, or what it is. */
export function rollLinesOf(
  dups: { readonly describedBy: () => string },
  far: { readonly describedBy: () => string },
  reading: () => string,
): Signal<string> {
  return computed(() =>
    [dups.describedBy(), far.describedBy(), reading() ? 'attack-reading' : '']
      .filter(Boolean)
      .join(' '),
  );
}

/** The rows of the target list, as the options have the targets now. */
export function rowsOf(
  s: AttackState,
  thrown: boolean,
  attack: Parameters<typeof sheetTargetRows>[2],
): Signal<ReturnType<typeof sheetTargetRows>> {
  return computed(() => sheetTargetRows({ ...s.data, targets: s.far().targets }, thrown, attack));
}

/** The target picked left the list, or can no longer be attacked: back to the list, saying so. */
export function watchTarget(
  s: AttackState,
  target: () => { readonly blocked?: string } | null,
  reading: () => string,
  back: () => void,
): void {
  effect(() => {
    const gone = target();
    const lost = s.stage() === 'roll' && !s.data.opportunity;
    const read = !reading();
    untracked(() => {
      if (lost && read && (!gone || gone.blocked)) {
        back();
        s.targetId.set(null);
        s.error.set('O alvo escolhido não pode mais ser atacado. Escolha outro.');
      }
    });
  });
}
