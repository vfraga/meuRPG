import { AttackOutcome } from '../../../../../gen/meurpg/play/v1/combat_pb';
import {
  awaitsReaction,
  openPendingDamages,
  stageAfterRoll,
} from '../../../../core/combat/attack-flow';
import type { CombatClient } from '../../../../core/combat/combat-client';
import type { AttackState } from './attack-state';

/** Reads the attacker's pending damages again: the hit that waited for a reaction is now a damage to roll, or gone
 * (the reaction stopped it: a miss). The player learns only that: never the armor class or the NPC's numbers (RN-10). */
export async function followReaction(
  s: AttackState,
  api: Pick<CombatClient, 'moves'>,
): Promise<void> {
  const waiting = s.pending();
  if (!waiting) {
    return;
  }
  try {
    const res = await api.moves.turnOptions(
      s.data.campaignId,
      s.data.encounterId,
      s.data.attackerId,
    );
    const now = openPendingDamages(res.pendingDamages).find((p) => p.id === waiting.id);
    if (s.pending()?.id !== waiting.id || awaitsReaction(now)) {
      return;
    }
    if (now) {
      s.pending.set(now);
      s.stage.set(stageAfterRoll(s.roll()?.outcome ?? AttackOutcome.HIT, now));
      return;
    }
    const r = s.roll();
    if (r) {
      // A protobuf-es message is a plain object: the same roll, now a miss.
      s.roll.set({ ...r, outcome: AttackOutcome.MISS });
    }
    s.pending.set(null);
    s.stage.set('done');
  } catch {
    // The sheet keeps what it shows; the next change of the combat asks again.
  }
}
