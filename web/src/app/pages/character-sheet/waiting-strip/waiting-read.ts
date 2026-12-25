import { DestroyRef, inject, signal } from '@angular/core';

import type { Encounter } from '../../../../gen/meurpg/play/v1/combat_pb';
import type { ContestView } from '../../../../gen/meurpg/play/v1/contest_types_pb';
import { CombatClient } from '../../../core/combat/combat-client';
import { ContestClient } from '../../../core/combat/contest-client';
import {
  type WaitingQuestion,
  contestQuestion,
  waitingContestId,
  waitingQuestion,
} from '../../../core/combat/waiting-question';

/**
 * Reads the fight for the question that waits: one read at a time, so a burst of events causes one more read and not one
 * each. A failed read keeps what is shown; `clear` empties it and drops the answer of a read still in flight.
 */
export class WaitingRead {
  private readonly shown = signal<WaitingQuestion | null>(null);
  readonly question = this.shown.asReadonly();
  private reading = false;
  private again = false;
  private running = Promise.resolve(true);
  private generation = 0;

  constructor(
    private readonly read: (campaignId: string) => Promise<Encounter | null>,
    private readonly contests: (
      campaignId: string,
      encounterId: string,
    ) => Promise<readonly ContestView[]>,
  ) {}

  /** What the stream of the session is handed for the combat; nothing for the master, who is never told. */
  follower(
    campaignId: string,
    master: boolean,
  ): ((over: boolean) => void | Promise<boolean>) | undefined {
    return master ? undefined : (over) => (over ? this.clear() : this.refresh(campaignId));
  }

  /** Whether the last read of the burst worked. */
  refresh(campaignId: string): Promise<boolean> {
    if (this.reading) {
      this.again = true;
    } else {
      this.reading = true;
      this.running = this.run(campaignId, this.generation);
    }
    return this.running;
  }

  clear(): void {
    this.generation++;
    this.reading = false;
    this.again = false;
    this.shown.set(null);
  }

  /** The fight, and the contests too only when a grapple or a shove is all that may wait for the caller. */
  private async ask(campaignId: string): Promise<WaitingQuestion | null> {
    const e = await this.read(campaignId);
    const contest = waitingContestId(e);
    if (!e || !contest) {
      return waitingQuestion(e);
    }
    return contestQuestion(e, await this.contests(campaignId, e.id));
  }

  private async run(campaignId: string, generation: number): Promise<boolean> {
    let worked: boolean;
    do {
      this.again = false;
      try {
        const question = await this.ask(campaignId);
        if (generation === this.generation) {
          this.shown.set(question);
        }
        worked = true;
      } catch {
        // The next event, reconnection or lost hint reads again.
        worked = false;
      }
    } while (generation === this.generation && this.again);
    if (generation === this.generation) {
      this.reading = false;
    }
    return worked;
  }
}

/** The reader of a page: the fight as `CombatClient` reads it. */
export function injectWaitingRead(): WaitingRead {
  const combat = inject(CombatClient);
  const contests = inject(ContestClient);
  const waiting = new WaitingRead(
    (campaignId) => combat.turn.get(campaignId),
    async (campaignId, encounterId) => (await contests.state(campaignId, encounterId)).contests,
  );
  // The page is gone: a burst in flight reads no more.
  inject(DestroyRef).onDestroy(() => waiting.clear());
  return waiting;
}
