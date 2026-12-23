import {
  type ActionOption,
  type AttackOption,
  type DisabledReason,
  DisabledReasonCode,
  type SpellOption,
} from '../../../gen/meurpg/rules/v1/rules_pb';
import { AMMUNITION } from './ammunition-line';

/**
 * What of the turn's economy the server lets the master go past with a warning (#1260). A use of the turn already spent
 * and "the Attack action first" pass with no warning, so they are not here.
 */
export function warnsOnEconomy(reason: DisabledReason | undefined): boolean {
  switch (reason?.code) {
    case DisabledReasonCode.ACTION_USED:
    case DisabledReasonCode.BONUS_ACTION_USED:
    case DisabledReasonCode.REACTION_USED:
    case DisabledReasonCode.ATTACKS_USED:
    case DisabledReasonCode.BONUS_ACTION_SPELL_LIMIT:
      return true;
    default:
      return false;
  }
}

/** Whether the turn's economy alone turns the spell off: there is still a slot or a grant to cast it with. */
export function onlyEconomy(s: SpellOption): boolean {
  const g = s.grant;
  const castable = g
    ? g.atWill || g.usesLeft >= Math.max(g.usesCost, 1) || s.slots.length > 0
    : s.spell?.level === 0 || s.slots.length > 0;
  return castable && warnsOnEconomy(s.reason);
}

/** Which rows of "Sua vez" the master keeps on, with a warning, while `on` (the master acts and nothing locks the turn). */
export class MasterRows {
  constructor(
    private readonly master: () => boolean,
    private readonly locked: () => string,
  ) {}

  private on(): boolean {
    return this.master() && !this.locked();
  }

  /** The server marked the feature's row as one the master may use anyway, and nothing locks it. */
  overridable(a: ActionOption): boolean {
    return a.masterMayOverride && !this.locked();
  }

  /** A row off only for a part of the turn the server lets the master go past. */
  row(o: { readonly enabled: boolean; readonly reason?: DisabledReason }): boolean {
    return this.on() && !o.enabled && warnsOnEconomy(o.reason);
  }

  attack(a: AttackOption): boolean {
    return this.row(a) && !(a.attack && AMMUNITION.empty(a.attack));
  }

  spell(s: SpellOption): boolean {
    return this.row(s) && onlyEconomy(s);
  }

  /** A feature the server marked as usable anyway, when it also warns about it. */
  feature(a: ActionOption): boolean {
    return this.on() && a.masterMayOverride && warnsOnEconomy(a.reason);
  }

  /** The end of an overridable feature's button name: only what the server warns about says so. */
  words(a: ActionOption): string {
    return this.feature(a) ? ': o app avisa antes de usar' : ': o mestre pode usar mesmo assim';
  }

  /** A standard action: the server warns the master about the action used, and nothing else. */
  usable(a: ActionOption): boolean {
    return a.enabled || (this.row(a) && a.reason?.code === DisabledReasonCode.ACTION_USED);
  }

  /** The icon of the line that says why the first disabled standard action is off. */
  icon(standard: readonly ActionOption[]): 'gavel' | 'block' {
    const first = standard.find((a) => !a.enabled);
    return first && this.usable(first) ? 'gavel' : 'block';
  }
}
