import { type ElementRef, computed, inject } from '@angular/core';

import type { Encounter } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { CastBefore, CastWaitWatch } from '../../../../core/combat/cast-wait';
import type { RuleCancelled, RuleSubject, WarnedSend } from '../../../../core/combat/rule-warning';
import type { ReleaseWatch } from '../../../../core/combat/release-watch';
import { MasterWarning } from '../../../../shared/rule-warning/master-warning';
import { followCastWait, waitExit } from '../../../../shared/cast-wait/follow-cast-wait';
import type { MasterAreaCastData } from './master-area-cast-data';

/** The master's area cast that waits for somebody's answer (RN-31): the map and the list stay, the card takes the place of an
 * error, and the dialog closes by itself when the wait ends. Plain class the dialog builds, where there is an injection
 * context. */
export class MasterCastWaiting {
  readonly wait: CastWaitWatch;
  private readonly before = new CastBefore();
  private readonly warning = inject(MasterWarning);
  /** The window of a release went away under the map (the player answered first): the map goes and the one button is
   * "Voltar à sessão". A window that a held cast used did not go away. */
  readonly gone = computed(() => {
    const { watch, busy } = this.host;
    return watch && watch.gone() && !busy() && !this.wait.held() ? watch.view() : null;
  });
  /** Nothing of the choosing changes while a request is in the air or the cast waits. */
  readonly locked = computed(() => this.host.busy() || this.wait.held());
  /** The one way out: of a release whose window went away, or of a cast that waits. */
  readonly exit = computed(() => {
    if (this.gone()) {
      return { look: 'filled' as const, label: this.host.doneLabel, testid: 'release-done' };
    }
    const label = this.data.release ? this.host.doneLabel : 'Fechar';
    const out = waitExit(this.wait, label, label);
    return out ? { ...out, testid: null } : null;
  });

  constructor(
    private readonly data: MasterAreaCastData,
    private readonly host: {
      readonly watch: ReleaseWatch | null;
      readonly busy: () => boolean;
      readonly doneLabel: string;
      readonly close: () => void;
      readonly button: () => ElementRef<HTMLElement> | undefined;
    },
  ) {
    this.wait = new CastWaitWatch(() => data.state.encounter(), true);
    followCastWait(this.wait, { master: true, close: host.close, button: host.button });
  }

  /** `MasterWarning.send` of the cast: the combat on the page now is the one from before it (`CastBefore`). */
  send<T>(
    subject: () => RuleSubject,
    key: string,
    send: WarnedSend<T>,
  ): Promise<T | RuleCancelled> {
    return this.before.send(key, this.data.state.encounter(), () =>
      this.warning.send(subject, key, send),
    );
  }

  /** The cast was held. The dialog keeps its key, with nothing left to tap. */
  hold(reply: Encounter): void {
    const before = this.before.of(reply);
    this.data.state.apply(reply);
    this.wait.hold({ before, casterId: this.data.caster.id, release: !!this.data.release });
  }
}
