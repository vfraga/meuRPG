import {
  type Combatant,
  CombatantKind,
  type TargetInReach,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { article } from '../format/article';
import { isHostile } from './attack-flow';

/** The attacker's own side among the creatures offered: who is on it, and the heading that says so. */
export interface TargetSide {
  readonly own: ReadonlySet<string>;
  readonly heading: string;
}

/** What a row of that side says of itself; the first one carries the heading. */
export interface Sided {
  readonly ofSide?: string;
  readonly head?: string;
}

/** "do Goblin 1", "da Aranha", "de Brisa": the article goes with a creature's name alone. */
function ofName(who: Combatant): string {
  const of = who.kind === CombatantKind.PLAYER ? 'de' : article(who.label) === 'a' ? 'da' : 'do';
  return `${of} ${who.label}`;
}

/**
 * Told from who attacks, never from who reads. `null` for what helps: the server lists the other side first for what harms
 * (`attacks` for an attack, which harms whatever the list holds). `master` reads whose side it is.
 */
export function targetSide(
  all: readonly Combatant[],
  attackerId: string,
  offered: readonly string[],
  master: boolean,
  attacks = false,
): TargetSide | null {
  const who = all.find((c) => c.id === attackerId);
  const first = all.find((c) => c.id === offered[0]);
  if (!who || !(attacks || (first && isHostile(who.side, first.side)))) {
    return null;
  }
  const own = all.filter((c) => offered.includes(c.id) && !isHostile(who.side, c.side));
  return {
    own: new Set(own.map((c) => c.id)),
    heading: master ? `Do lado ${ofName(who)}` : 'Do seu lado',
  };
}

/** The rows with the other side first, then the attacker's own. */
export function sided<T extends { readonly id: string }>(
  rows: readonly T[],
  side: TargetSide | null,
): (T & Sided)[] {
  if (!side) {
    return [...rows];
  }
  const said = `d${side.heading.slice(1)}`;
  return [
    ...rows.filter((r) => !side.own.has(r.id)),
    ...rows
      .filter((r) => side.own.has(r.id))
      .map((r, i) => ({ ...r, ofSide: said, ...(i ? {} : { head: side.heading }) })),
  ];
}

/** What the master's map draws of a monster's attack: who is ringed, who is dimmed, and the legend of the ring. */
export interface MapAim {
  readonly ring: ReadonlySet<string>;
  readonly dim: ReadonlySet<string>;
  readonly legend: string;
}

/** Open, the other side in reach is ringed and who is out of it dimmed; closed, the target in force alone. */
export function mapAim(
  all: readonly Combatant[],
  attackerId: string,
  targets: readonly TargetInReach[],
  targetId: string,
  open: boolean,
): MapAim | null {
  const who = all.find((c) => c.id === attackerId);
  if (!who || !targetId) {
    return null;
  }
  const near = (t: TargetInReach) => !t.tooFar && !t.untargetable;
  const own = targetSide(
    all,
    attackerId,
    targets.map((t) => t.combatantId),
    true,
    true,
  )!.own;
  const ids = (list: readonly TargetInReach[]) => new Set(list.map((t) => t.combatantId));
  return open
    ? {
        ring: ids(targets.filter((t) => near(t) && !own.has(t.combatantId))),
        dim: ids(targets.filter((t) => !near(t))),
        legend: `Alvo ao alcance ${ofName(who)}`,
      }
    : { ring: new Set([targetId]), dim: new Set(), legend: `Alvo ${ofName(who)}` };
}
