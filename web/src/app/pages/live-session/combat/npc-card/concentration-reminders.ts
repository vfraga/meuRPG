import { computed, signal } from '@angular/core';

import type { Encounter, PendingDamage } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { article } from '../../../../core/combat/combat-log';

/** The whole damage the concentration save of this apply is for, as the server's open question says it (what the
 * temporary hit points absorbed and the other damages of the same cast included), or `undefined` with no question. */
function blowOf(e: Encounter, p: PendingDamage, applied: PendingDamage): number | undefined {
  return (e.reactionWindows ?? [])
    .flatMap((w) =>
      w.reactorId === p.targetId && w.prompt.case === 'concentrationSave' ? [w.prompt.value] : [],
    )
    .filter((q) => q.dc === applied.concentrationDc)
    .at(-1)?.damageTaken;
}

/** "Toren está concentrado em Bênção. Teste de Constituição, 30 de dano, CD 15. ..." */
function reminderFor(
  dc: number | undefined,
  target:
    { label: string; concentrationSpellNamePt: string; hitPointsCurrent?: number } | undefined,
  damage: number | undefined,
): string {
  // At 0 hit points the concentration has ended: there is nothing to remind of.
  if (dc === undefined || !target?.concentrationSpellNamePt || target.hitPointsCurrent === 0) {
    return '';
  }
  const he = article(target.label) === 'a' ? 'ela' : 'ele';
  const blow = damage === undefined ? '' : `${damage} de dano, `;
  return `${target.label} está concentrad${article(target.label) === 'a' ? 'a' : 'o'} em ${target.concentrationSpellNamePt}. Teste de Constituição, ${blow}CD ${dc}. O app só lembra: se ${he} falhar, encerre a concentração em "Condições…".`;
}

interface Reminder {
  readonly targetId: string;
  readonly dc: number | undefined;
  readonly text: string;
  /** The server's question for it was seen open: once it is gone, it is answered. */
  readonly asked?: boolean;
}

/** One reminder for each target and DC, kept until its question is answered or the turn passes. */
export class Reminders {
  private readonly kept = signal<readonly Reminder[]>([]);
  readonly texts = computed(() => this.kept().map((r) => r.text));

  add(
    e: Encounter,
    p: PendingDamage,
    applied: PendingDamage,
    target: Parameters<typeof reminderFor>[1],
  ): void {
    const dc = applied.concentrationDc;
    const text = reminderFor(dc, target, blowOf(e, p, applied));
    if (text) {
      this.kept.update((all) => [
        ...all.filter((r) => r.targetId !== p.targetId || r.dc !== dc),
        { targetId: p.targetId, dc, text },
      ]);
    }
  }

  /** What the combat says now of the questions. */
  follow(e: Encounter): void {
    const open = (r: Reminder) =>
      (e.reactionWindows ?? []).some(
        (w) =>
          w.reactorId === r.targetId &&
          w.prompt.case === 'concentrationSave' &&
          w.prompt.value.dc === r.dc,
      );
    this.kept.update((all) =>
      all.flatMap((r) => (open(r) ? [{ ...r, asked: true }] : r.asked ? [] : [r])),
    );
  }

  clear(): void {
    this.kept.set([]);
  }
}
