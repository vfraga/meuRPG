import {
  type Combatant,
  type PendingDamage,
  PendingDamageStatus,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { ofOne } from './initiative-fix';
import { listNames } from './joint-turn';

/** What became of a member of a card: the number applied, or not applied at all. */
export type Done = number | 'skipped';

export interface CardMember {
  readonly p: PendingDamage;
  readonly done?: Done;
  /** It left the list and what became of it is not known (yet): not drawn, but remembered. */
  readonly away?: true;
}

/** One card of damage: the members of a roll that the server makes for all of them, or one damage alone. */
export interface DamageCard {
  readonly key: string;
  readonly group: boolean;
  readonly members: readonly CardMember[];
}

const HARM = {
  noun: 'dano',
  title: 'Dano',
  the: 'o dano',
  applied: 'aplicado',
  discarded: 'descartado',
  example: ' Por exemplo, metade por resistência.',
};
const HEAL = {
  noun: 'cura',
  title: 'Cura',
  the: 'a cura',
  applied: 'aplicada',
  discarded: 'descartada',
  example: '',
};

/** The words a damage's card says it with: a healing has its own. */
export function damageWords(healing: boolean): typeof HARM {
  return healing ? HEAL : HARM;
}

/** What the server rolls together: the cast, the type and whether it heals; `''` for a damage that is rolled alone. */
function rollKey(p: PendingDamage): string {
  return p.castId ? `${p.castId}:${p.damageTypeKey}:${p.healing}` : '';
}

/** The waiting damages that share a roll: those to roll while others of the same key are rolled are not among them. */
function sharedRolls(items: readonly PendingDamage[]): Map<string, PendingDamage[]> {
  const rolled = new Set(items.filter((p) => p.status === PendingDamageStatus.ROLLED).map(rollKey));
  const out = new Map<string, PendingDamage[]>();
  for (const p of items) {
    const key = rollKey(p);
    const shares =
      p.status === PendingDamageStatus.ROLLED ||
      (p.status === PendingDamageStatus.AWAITING_ROLL && !rolled.has(key));
    if (key && shares) {
      out.set(key, [...(out.get(key) ?? []), p]);
    }
  }
  return out;
}

/** The members of a group: those that wait now, and those the card already had that are done. */
function membersOf(
  waiting: readonly PendingDamage[],
  before: DamageCard | undefined,
  done: ReadonlyMap<string, Done>,
  order: readonly string[],
): CardMember[] {
  const ids = new Set(waiting.map((p) => p.id));
  const gone = (before?.members ?? [])
    .filter(({ p }) => !ids.has(p.id))
    .map(({ p }): CardMember => {
      const what = done.get(p.id);
      return what === undefined ? { p, away: true } : { p, done: what };
    });
  return [...waiting.map((p): CardMember => ({ p })), ...gone].sort(
    (a, b) => order.indexOf(a.p.targetId) - order.indexOf(b.p.targetId),
  );
}

/**
 * The cards of the damages listed. A card drawn with several stays that card while one of them waits, with its done rows;
 * `before` is what was drawn last, `done` what became of its members and `order` the ids of the order of the fight.
 */
export function damageCards(
  items: readonly PendingDamage[],
  before: readonly DamageCard[],
  done: ReadonlyMap<string, Done>,
  order: readonly string[],
): DamageCard[] {
  const shared = sharedRolls(items);
  const drawn = new Map(before.filter((c) => c.group).map((c) => [c.key, c]));
  const out = new Map<string, DamageCard>();
  for (const p of items) {
    const key = rollKey(p);
    const waiting = shared.get(key);
    if (waiting?.includes(p) && (waiting.length > 1 || drawn.has(key))) {
      out.set(key, {
        key,
        group: true,
        members: membersOf(waiting, drawn.get(key), done, order),
      });
    } else {
      out.set(p.id, { key: p.id, group: false, members: [{ p }] });
    }
  }
  return [...out.values()];
}

/** The title of a cast's card: "Cone de Frio do Ogro", with the target when it is one, or, with no name for the action,
 * "Dano do Ogro em 4". */
export function castTitle(
  p: PendingDamage,
  attacker: Combatant | undefined,
  targets: readonly string[],
): string {
  const of = attacker ? ` ${ofOne(attacker)}` : '';
  const one = targets.length === 1 ? targets[0] : '';
  if (p.actionNamePt) {
    return `${p.actionNamePt}${of}${one ? ` em ${one}` : ''}`;
  }
  return `${p.healing ? 'Cura' : 'Dano'}${of} em ${one || targets.length}`;
}

/** The two lines before the roll: who takes it all and who takes half, or who is healed. */
export function hitLines(
  rows: readonly { readonly label: string; readonly half: boolean }[],
  healing: boolean,
): { label: string; names: string }[] {
  const names = (half: boolean) =>
    listNames(rows.filter((r) => r.half === half).map((r) => r.label));
  return [
    { label: healing ? 'Cura' : 'Dano inteiro', names: names(false) },
    { label: 'Metade', names: names(true) },
  ].filter((l) => l.names);
}

/** "Aplicar nos 4", "Aplicar nos outros 3" once some are done, and the name of the last one. */
export function applyLabel(waiting: readonly string[], done: number): string {
  if (waiting.length === 1) {
    return `Aplicar em ${waiting[0]}`;
  }
  return done ? `Aplicar nos outros ${waiting.length}` : `Aplicar nos ${waiting.length}`;
}

/** The line that stays when every member is settled: who was applied. */
export function settledLine(applied: readonly string[], healing: boolean): string {
  const { title, applied: done } = damageWords(healing);
  if (!applied.length) {
    return `${title} não ${done}.`;
  }
  return `${title} ${done} em ${listNames(applied)}.`;
}
