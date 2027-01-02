import type { PendingDamage } from '../../../gen/meurpg/play/v1/combat_pb';
import { DamageStepKind, type DamageStep } from '../../../gen/meurpg/play/v1/combat_rolls_pb';

/** The number of a damage that waits: what applying it lands, after resistance, vulnerability and immunity. The server
 * sends that only to the master and the damaged character's player; everyone else reads the rolled number. */
export function landingAmount(p: Pick<PendingDamage, 'amount' | 'amountAfterSteps'>): number {
  return p.amountAfterSteps ?? p.amount;
}

/** A step the master left out: every one of its sources is ignored. */
export function leftOut(s: DamageStep, ignored: readonly string[]): boolean {
  return s.sourceKeys.length > 0 && s.sourceKeys.every((k) => ignored.includes(k));
}

/** What a step still counted makes of the damage before it (resistance rounds down; a reduction stops at 0). */
function through(s: DamageStep, amount: number): number {
  switch (s.kind) {
    case DamageStepKind.IMMUNITY:
      return 0;
    case DamageStepKind.RESISTANCE:
      return Math.floor(amount / 2);
    case DamageStepKind.VULNERABILITY:
      return amount * 2;
    case DamageStepKind.REDUCTION:
      return Math.max(amount - (s.before - s.after), 0);
    default:
      return amount;
  }
}

/**
 * What "Aplicar" applies with the master's ignored sources left out: each damage type goes again through its steps,
 * in the server's order, from the damage before the first one. The reduction of the whole attack (a step with no
 * damage type) is taken off once; left out, its points go back before the steps of the only type they came from, or,
 * when the types cannot be told apart, stay in the sum without being halved or doubled. The server names only the
 * steps that counted, so a resistance under an ignored immunity is not known here; the server's own number is the
 * one that lands.
 */
export function amountIgnoring(
  p: Pick<PendingDamage, 'amount' | 'amountAfterSteps' | 'steps'>,
  ignored: readonly string[],
): number {
  if (ignored.length === 0) {
    return landingAmount(p);
  }
  const steps = p.steps.filter((s) => !s.ignored);
  const whole = steps.filter((s) => s.damageTypeKey === '');
  const types = new Map<string, DamageStep[]>();
  for (const s of steps.filter((x) => x.damageTypeKey !== '')) {
    types.set(s.damageTypeKey, [...(types.get(s.damageTypeKey) ?? []), s]);
  }
  let amount: number = p.amount;
  for (const w of whole.filter((x) => !leftOut(x, ignored))) {
    amount -= w.before - w.after;
  }
  const back = whole.filter((x) => leftOut(x, ignored));
  for (const chain of types.values()) {
    const first = chain[0].before;
    // The only type the reduction left anything of starts again from the damage before it.
    const at = back.findIndex((w) => w.after === first);
    const start = at < 0 ? first : back.splice(at, 1)[0].before;
    const result = chain.reduce((n, s) => (leftOut(s, ignored) ? n : through(s, n)), start);
    amount += result - start;
  }
  return Math.max(amount, 0);
}
