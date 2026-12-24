import { computed, signal } from '@angular/core';

import {
  type Encounter,
  type ReactionWindow,
  ReadiedKind,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import type { CombatClient } from '../../../../core/combat/combat-client';
import type { CombatState } from '../../../../core/combat/combat-state';
import type { ReleaseWatch } from '../../../../core/combat/release-watch';
import { goneSentence, passWasLogged, usedText, wasUsed } from './master-release-reads';
import type { MasterReleasePicked } from './master-release-picked';

/** What the step says of a window that left the combat (#938): used, let pass (the log does not say by whom), or the window's own sentence. */
export class MasterReleaseGone {
  /** Whether the readied action was used when the window went away; kept, as a new turn frees the reaction. */
  private readonly used = signal<boolean | null>(null);
  /** Nothing was sent from here and the log has the pass. */
  private readonly passed = signal(false);

  readonly text = computed(() => {
    if (this.used()) {
      return usedText(this.window.reactorLabel);
    }
    if (this.passed() && !this.host.state.passedAlone(this.window.id)) {
      return `A ação preparada de ${this.window.reactorLabel} foi deixada passar.`;
    }
    return goneSentence(this.watch().view(), this.chosen().readied.kind === ReadiedKind.SPELL);
  });

  constructor(
    private readonly window: ReactionWindow,
    private readonly host: {
      readonly api: Pick<CombatClient, 'turn'>;
      readonly campaignId: string;
      readonly state: Pick<CombatState, 'passedAlone'>;
    },
    private readonly encounterId: string,
    private readonly chosen: () => MasterReleasePicked,
    private readonly watch: () => ReleaseWatch,
  ) {}

  /** The window left the combat: read once what became of it. `sent`: this step sent an answer the server took. */
  see(combat: Encounter, sent: boolean): void {
    if (this.used() !== null) {
      return;
    }
    const { id } = this.chosen().readied;
    const used = wasUsed(combat, this.window.reactorId, id);
    this.used.set(used);
    if (!used && !sent && this.window.reactorIsPlayer) {
      const { api, campaignId } = this.host;
      void passWasLogged(api, campaignId, this.encounterId, id).then((p) => this.passed.set(p));
    }
  }
}
