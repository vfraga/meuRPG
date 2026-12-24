import { signal } from '@angular/core';

import {
  type Combatant,
  type CombatLogEntry,
  CombatLogKind,
  type CombatLogRound,
  type Encounter,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { type CommandKind, downText, playsNow, undoText } from './commanded';
import { ownerOf } from './creature-names';

/** What the watch remembers of one commanded creature of the player's. */
interface Seen {
  readonly creature: Combatant;
  /** The owner's turn it was seen in: a new one resets the order by itself, which is no undo. */
  readonly turn: string;
  /** What it did first this turn, as the log says it. */
  readonly kind: CommandKind | null;
}

const KINDS: Partial<Record<CombatLogKind, CommandKind>> = {
  [CombatLogKind.ATTACK]: 'attack',
  [CombatLogKind.MOVED]: 'walk',
  [CombatLogKind.SPELL_CAST]: 'action',
};

const lastKind = (entries: readonly CombatLogEntry[], id: string): CommandKind | null =>
  entries.reduce<CommandKind | null>(
    (kind, entry) => (entry.actorId === id ? (KINDS[entry.kind] ?? kind) : kind),
    null,
  );

/**
 * What happens to a player's commanded creatures without their asking (#874): the master undoes its order, and the
 * bonus action comes back; or it reaches 0 hit points and leaves the fight. The server tells neither as an event, so
 * each read of the combat is compared with the one before. The first read of a combat is the baseline, not news.
 */
export class CommandWatch {
  /** The sentence of each creature whose order was undone, by combatant id, until it is commanded again or the turn goes. */
  readonly undone = signal<ReadonlyMap<string, string>>(new Map());
  /** "O Canhão chegou a 0 PV e saiu do combate." of each creature that fell, by combatant id, until its "Entendi". */
  readonly down = signal<ReadonlyMap<string, string>>(new Map());
  private encounterId = '';
  private seen = new Map<string, Seen>();

  /** `actingId` is the character the master acts for; empty for a player. */
  read(e: Encounter, rounds: readonly CombatLogRound[], actingId = ''): void {
    if (e.id !== this.encounterId) {
      this.encounterId = e.id;
      this.seen = new Map();
      this.undone.set(new Map());
      this.down.set(new Map());
    }
    const turn = `${e.round}:${e.currentCombatantId}`;
    const entries = rounds.find((r) => r.round === e.round)?.entries ?? [];
    const creatures = e.combatants.filter((c) => c.actsOnOwnerBonus && playsNow(e, c, actingId));
    const undone = new Map(this.undone());
    const next = new Map<string, Seen>();
    for (const c of creatures) {
      const before = this.seen.get(c.id);
      this.readDown(c, before);
      const same = before?.turn === turn;
      const sentence = this.undoneSentence(e, c, same ? before : undefined, !!actingId);
      if (sentence) {
        undone.set(c.id, sentence);
      } else if (c.commanded || !same || ownerOf(e, c)?.bonusActionUsed) {
        undone.delete(c.id);
      }
      const kind = lastKind(entries, c.id) ?? (same ? before.kind : null);
      next.set(c.id, { creature: c, turn, kind });
    }
    this.readGone(next);
    this.seen = next;
    this.undone.set(undone);
  }

  dismiss(id: string): void {
    const down = new Map(this.down());
    if (down.delete(id)) {
      this.down.set(down);
    }
  }

  private undoneSentence(
    e: Encounter,
    c: Combatant,
    before: Seen | undefined,
    master: boolean,
  ): string {
    if (!before?.creature.commanded || c.commanded) {
      return '';
    }
    const owner = ownerOf(e, c);
    if (!owner || owner.bonusActionUsed) {
      return '';
    }
    const kind = before.kind ?? (before.creature.actionUsed ? 'attack' : 'walk');
    return undoText(c, kind, master ? owner.label : '');
  }

  private readDown(c: Combatant, before: Seen | undefined): void {
    if (before && !before.creature.defeated && c.defeated) {
      this.tell(c);
    } else if (!c.defeated) {
      this.dismiss(c.id);
    }
  }

  /** One that left the list at 0 hit points; one sent away with hit points is not news here. */
  private readGone(next: ReadonlyMap<string, Seen>): void {
    for (const [id, { creature }] of this.seen) {
      if (!next.has(id) && !creature.defeated && creature.hitPointsCurrent === 0) {
        this.tell(creature);
      }
    }
  }

  private tell(c: Combatant): void {
    this.down.set(new Map(this.down()).set(c.id, downText(c)));
  }
}
