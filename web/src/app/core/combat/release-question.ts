import { signal } from '@angular/core';
import { type Timestamp, timestampMs } from '@bufbuild/protobuf/wkt';

import {
  type Encounter,
  HeldRollKind,
  type HeldRollOffer,
  type ReactionWindow,
  type ReadiedAction,
  ReadiedKind,
} from '../../../gen/meurpg/play/v1/combat_pb';

/** What is known of one release of a readied action when a held roll's question is looked at. */
export interface ReleaseFacts {
  readonly readied: Pick<ReadiedAction, 'kind' | 'actionKey'> | undefined;
  /** The holds that came in the answers to the release sheet's own calls. */
  readonly answered: ReadonlySet<string>;
  /** When the wait of the release's window began. */
  readonly waitBeganAt: Timestamp | undefined;
  /** The creature the sheet sent the release at, when it sent one. */
  readonly sentTarget: string | undefined;
}

/**
 * Whether a held question is of this release (#938). It is when it came in the answer to the sheet's own call, or when it is the
 * readied weapon's (a spell's for a readied spell), held not before the window's wait began and aimed at the creature sent, when one
 * was. Any other is somebody else's to ask, an opportunity attack with the same weapon among them.
 *
 * The wait begins only at a mark, so a release sent with none has no wait to compare with. A spell's question is then the release's
 * all the same: no opportunity attack is made with a spell, so nothing else asks it. A weapon's is left to the attack sheet, which
 * asks any weapon's question, so nobody is left without it.
 */
export function isReleaseQuestion(offer: HeldRollOffer, release: ReleaseFacts): boolean {
  const { readied, answered, waitBeganAt, sentTarget } = release;
  if (answered.has(offer.holdId)) {
    return true;
  }
  const spell = offer.kind === HeldRollKind.SPELL_ATTACK && readied?.kind === ReadiedKind.SPELL;
  const ofAction = offer.attackKey ? offer.attackKey === readied?.actionKey : spell;
  if (!ofAction) {
    return false;
  }
  if (!waitBeganAt || !offer.createdAt) {
    if (!spell) {
      return false;
    }
  } else if (timestampMs(offer.createdAt) < timestampMs(waitBeganAt)) {
    return false;
  }
  return !sentTarget || !offer.targetId || offer.targetId === sentTarget;
}

/** The creature a release is aimed at, from the one picked in the list or the spell's picks; `''` when those are several, which
 * have no single name. */
export function releaseTarget(
  picked: string | null,
  chosen: readonly string[],
): string | undefined {
  const creatures = [...new Set(chosen)];
  return picked ?? (creatures.length > 1 ? '' : creatures[0]);
}

/** What one release sheet and the combat page share to tell whose a held question is. */
export class ReleaseAsking {
  /** A call of the sheet is on its way: its answer says what is asked. */
  readonly inAir = signal(false);
  private readonly answered = new Set<string>();
  private sentTarget: string | undefined;
  /** As last read: the window leaves the combat before its release is done with. */
  private waitBeganAt: Timestamp | undefined;

  constructor(
    private readonly readied: ReleaseFacts['readied'],
    private readonly window: Pick<ReactionWindow, 'id' | 'waitBeganAt'>,
  ) {
    this.waitBeganAt = window.waitBeganAt;
  }

  sending(target: string | undefined): void {
    this.sentTarget = target;
  }

  answeredWith(holdId: string): void {
    this.answered.add(holdId);
  }

  owns(offer: HeldRollOffer, encounter: Encounter | null): boolean {
    const open = encounter?.reactionWindows.find((w) => w.id === this.window.id);
    this.waitBeganAt = open?.waitBeganAt ?? this.waitBeganAt;
    return isReleaseQuestion(offer, {
      readied: this.readied,
      answered: this.answered,
      waitBeganAt: this.waitBeganAt,
      sentTarget: this.sentTarget,
    });
  }
}
