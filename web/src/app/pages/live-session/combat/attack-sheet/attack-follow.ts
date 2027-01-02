import { DestroyRef, effect, inject, untracked } from '@angular/core';

import { CombatLogKind, PendingDamageStatus } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { openPendingDamages } from '../../../../core/combat/attack-flow';
import type { CombatClient } from '../../../../core/combat/combat-client';
import { watchUndoneRoll } from '../../../../core/combat/undone-watch';
import { readersTurn, sheetNotice } from '../sheet-undone';
import { watchGroupSum } from './group-sum-follow';
import { watchLostFocus } from './second-refusal';
import type { AttackSheetData } from './attack-sheet-types';
import type { AttackState } from './attack-state';

/** What an open attack sheet follows of the server besides its options. Call it in the sheet's injection context. */
export function followServer(s: AttackState, api: CombatClient): void {
  inject(DestroyRef).onDestroy(() => s.reread.clear());
  watchGroupSum(s, api);
  watchLostFocus(s);
  followUndo(s, api);
}

function watched(data: AttackSheetData, s: AttackState) {
  return {
    encounterId: data.encounterId,
    actorId: data.attackerId,
    kind: CombatLogKind.ATTACK,
    // The monk's throw back is an attack the server builds, with its own key.
    key: data.catchWindowId ? '' : data.attack.key,
    targetId: () => s.targetId() ?? data.resume?.pending.targetId ?? null,
    sent: () => s.sent() || s.roll() !== null,
    resumed: !!data.resume,
    heldOpen: !!data.held,
    attacksLeft: data.attacksLeft,
    attacksPerAction: data.attacksPerAction,
  };
}

/** A sheet that is not of the player's turn, or with something rolled, has nothing to hear of a turn that left. */
function rolled({ data, sent, roll }: AttackState): boolean {
  const offTurn = data.opportunity || data.asReaction || data.catchWindowId || data.held;
  return !!offTurn || !!data.resume || sent() || roll() !== null;
}

function followUndo(s: AttackState, api: CombatClient): void {
  const { data } = s;
  if (!data.undo) {
    return;
  }
  const undone = watchUndoneRoll(data.undo.log, () => data.state.encounter(), watched(data, s));
  s.notice = sheetNotice({
    lead: 'O mestre desfez este ataque.',
    undone,
    turnLeft: data.undo.turnLeft,
    mine: () => readersTurn(data.state.encounter()),
    rolled: () => rolled(s),
  });
  effect(() => {
    const u = undone();
    if (u?.kind === 'damage') {
      untracked(() => void rollAgain(s, api, u.n));
    }
  });
}

/** The damage waits for its roll, or for the sum of its group, again: read as it is now, with a new key for the new roll. */
async function rollAgain(s: AttackState, api: CombatClient, n: number): Promise<void> {
  const id = s.damage()?.id ?? s.pending()?.id;
  try {
    const res = await api.moves.turnOptions(
      s.data.campaignId,
      s.data.encounterId,
      s.data.attackerId,
    );
    const now = openPendingDamages(res.pendingDamages).find((p) => p.id === id);
    if (now) {
      s.redone.set(n);
      // A group sum is asked in its field (`watchGroupSum`), whichever of the two reads lands last.
      s.typing.set(now.status === PendingDamageStatus.AWAITING_GROUP_SUM);
      s.secondTaken.set(null);
      s.damage.set(null);
      s.pending.set(now);
      s.stage.set('damage');
    }
  } catch {
    // The sheet keeps what it shows.
  }
}
