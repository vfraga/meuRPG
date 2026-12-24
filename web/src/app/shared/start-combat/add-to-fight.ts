import { Code, ConnectError } from '@connectrpc/connect';

import { type Encounter, EncounterBlockedReason } from '../../../gen/meurpg/play/v1/combat_pb';
import type { CombatClient } from '../../core/combat/combat-client';
import type { JoinSpec, MonsterHp } from '../../core/combat/combat-client-types';
import { encounterBlocked } from '../../core/combat/combat-errors';
import { newKey } from '../../core/connect/idempotency';
import { namesList } from '../../core/effects/effects-text';
import type { PickedMonster } from './start-combat.types';

/** No answer from the server: the call may have been made, so it is repeated as it was. */
const NO_ANSWER: readonly Code[] = [
  Code.Unavailable,
  Code.Unknown,
  Code.DeadlineExceeded,
  Code.Canceled,
  Code.Internal,
];

/** The server answered and said no, so what the dialog shows may be old. */
export function wasRefused(err: unknown): boolean {
  return !NO_ANSWER.includes(ConnectError.from(err, Code.Unavailable).code);
}

/** The combat's sentence for a list that changed while the master chose. */
const LIST_CHANGED = 'O combate mudou enquanto você agia. A tela foi atualizada; tente de novo.';

/** What a refusal says once the group and the fight were read again: a NotFound with the fight still there is a character that left
 * the list, not the fight; who is found in the fight is named. */
export function refusalText(
  err: unknown,
  read: { readonly names: readonly string[]; readonly found: boolean },
  message: string,
): string {
  const gone = read.found && ConnectError.from(err).code === Code.NotFound;
  return alreadyInFightText(err, read.names) ?? (gone ? LIST_CHANGED : message);
}

/** The checked characters that are still to enter. */
export function withoutEntered(
  included: ReadonlySet<string>,
  specs: readonly JoinSpec[],
): ReadonlySet<string> {
  const sent = new Set(specs.map((s) => s.characterId));
  return new Set([...included].filter((id) => !sent.has(id)));
}

/** The NPCs' counts, less the copies that entered, which may be fewer than chosen since. */
export function countsLeft(
  counts: ReadonlyMap<string, number>,
  specs: readonly JoinSpec[],
): ReadonlyMap<string, number> {
  const sent = new Map(specs.map((s) => [s.characterId, s.count ?? 1]));
  return new Map([...counts].map(([id, n]) => [id, Math.max(0, n - (sent.get(id) ?? 0))]));
}

/** The picked creatures, less the ones that entered. */
export function pickedLeft(
  picked: readonly PickedMonster[],
  key: string,
  count: number,
): readonly PickedMonster[] {
  return picked
    .map((m) => (m.key === key ? { ...m, count: m.count - count } : m))
    .filter((m) => m.count > 0);
}

/** "Tamsin já está no combate. Nada foi mudado.", or `null` when the refusal is another or nobody can be named. */
function alreadyInFightText(err: unknown, names: readonly string[]): string | null {
  const reason = encounterBlocked(err)?.reason;
  if (reason !== EncounterBlockedReason.CHARACTER_ALREADY_IN_FIGHT || names.length === 0) {
    return null;
  }
  const verb = names.length > 1 ? 'estão' : 'está';
  return `${namesList(names)} já ${verb} no combate. Nada foi mudado.`;
}

/** What the dialog is told as each part enters. */
export interface Entrances {
  readonly entered: (specs: readonly JoinSpec[], encounter: Encounter) => void;
  readonly monsterEntered: (key: string, count: number, encounter: Encounter) => void;
}

/** What "Adicionar" sends. */
export interface Addition {
  readonly specs: readonly JoinSpec[];
  readonly monsters: readonly PickedMonster[];
  readonly hp: MonsterHp;
  readonly hidden: boolean;
}

/** One call, with its arguments and key fixed; it tells the dialog what it brought in. */
type Call = (on: Entrances) => Promise<Encounter>;

/** The calls of one dialog's "Adicionar": the characters and NPCs through `AddCombatants`, then each picked creature through
 * `AddMonsters`. A call whose answer was lost is kept whole and sent again unchanged (`replay`) before anything else, so the server
 * answers with what it did and nobody enters twice. Every other call has a key of its own. */
export class FightAdder {
  private unanswered: Call | null = null;

  constructor(
    private readonly combat: CombatClient,
    private readonly campaignId: string,
    private readonly encounterId: string,
  ) {}

  /** Sends the kept call again; answers with nothing when there is none. The choice must be read after it. */
  async replay(on: Entrances): Promise<Encounter | undefined> {
    return this.unanswered ? this.make(this.unanswered, on) : undefined;
  }

  /** Answers with the last encounter. */
  async send(a: Addition, on: Entrances): Promise<Encounter | undefined> {
    let last: Encounter | undefined;
    if (a.specs.length > 0) {
      last = await this.make(this.addCall(a.specs), on);
    }
    for (const m of a.monsters) {
      last = await this.make(this.monsterCall(m, a), on);
    }
    return last;
  }

  private addCall(specs: readonly JoinSpec[]): Call {
    const key = newKey();
    return async (on) => {
      const encounter = await this.combat.moves.add(this.campaignId, this.encounterId, specs, key);
      on.entered(specs, encounter);
      return encounter;
    };
  }

  private monsterCall(m: PickedMonster, a: Addition): Call {
    const add = { creatureKey: m.key, count: m.count, name: '', hp: a.hp, hidden: a.hidden };
    const key = newKey();
    return async (on) => {
      const made = await this.combat.turn.addMonsters(this.campaignId, this.encounterId, add, key);
      on.monsterEntered(m.key, m.count, made.encounter);
      return made.encounter;
    };
  }

  /** The call stays kept until the server answers it, with a yes or a no. */
  private async make(call: Call, on: Entrances): Promise<Encounter> {
    this.unanswered = call;
    try {
      const encounter = await call(on);
      this.unanswered = null;
      return encounter;
    } catch (err) {
      if (wasRefused(err)) {
        this.unanswered = null;
      }
      throw err;
    }
  }
}
