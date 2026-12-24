import type { Encounter } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { arcaneShieldUp } from '../../../../core/combat/combat-effects';

/** Remembers each combatant's Escudo Arcano between two states of the combat, to name the ones that ended. */
export class ShieldWatch {
  private seen = new Set<string>();
  private encounterId = '';

  /** The labels whose Escudo Arcano ended on a combatant that is still there (not one that left the combat, or another combat). */
  update(e: Encounter): string[] {
    const ended: string[] = [];
    const seen = new Set<string>();
    for (const c of e.combatants) {
      const up = arcaneShieldUp(c);
      if (e.id === this.encounterId && this.seen.has(c.id) && !up) {
        ended.push(c.label);
      }
      if (up) {
        seen.add(c.id);
      }
    }
    this.seen = seen;
    this.encounterId = e.id;
    return ended;
  }
}
