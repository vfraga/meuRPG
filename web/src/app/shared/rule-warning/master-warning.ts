import { afterNextRender, inject, Injectable, Injector } from '@angular/core';
import { DOCUMENT } from '@angular/common';
import { MatDialog } from '@angular/material/dialog';
import { firstValueFrom } from 'rxjs';

import {
  type Confirmed,
  type RuleCancelled,
  type RuleSubject,
  sendPastRules,
  type WarnedSend,
} from '../../core/combat/rule-warning';
import { Pending } from '../../core/connect/idempotency';
import { openRuleWarning } from './rule-warning-sheet';
import type { MasterRuleWarning } from '../../../gen/meurpg/play/v1/rule_warning_pb';

/**
 * The catch every call of the master's shares: it sends, shows the warning when the server answers with one, and sends again
 * on a yes (`sendPastRules`). After the dialog the focus goes back to the button that sent the call, also when that button was
 * disabled while it was open. A player never gets the warning, so for a player the call just goes through.
 */
@Injectable({ providedIn: 'root' })
export class MasterWarning {
  private readonly dialog = inject(MatDialog);
  private readonly injector = inject(Injector);
  private readonly doc = inject(DOCUMENT);
  /** The confirmed requests still without an answer, by the caller's key. */
  private readonly unanswered = new Pending<Confirmed>();

  /** `subject` is asked only when a warning comes, so it may read what is picked at that moment. */
  send<T>(
    subject: () => RuleSubject,
    key: string,
    send: WarnedSend<T>,
  ): Promise<T | RuleCancelled> {
    // Read before the call: the button is busy, and may be disabled, by the time the answer comes.
    const opener = this.doc.activeElement as HTMLElement | null;
    const sent: WarnedSend<T> = (rules, sentKey) => {
      const answer = send(rules, sentKey);
      // The button may stay disabled until a confirmed send ends: the focus is given back then too.
      return rules ? answer.finally(() => this.focusBack(opener)) : answer;
    };
    const ask = async (warning: MasterRuleWarning) => {
      const yes = await firstValueFrom(openRuleWarning(this.dialog, warning, subject()));
      this.focusBack(opener);
      return yes === true;
    };
    return sendPastRules(key, sent, ask, this.unanswered);
  }

  private focusBack(opener: HTMLElement | null): void {
    afterNextRender(
      () => {
        const now = this.doc.activeElement;
        if (opener?.isConnected && (!now || now === this.doc.body || now.contains(opener))) {
          opener.focus();
        }
      },
      { injector: this.injector },
    );
  }
}
