import { computed, DestroyRef, inject, signal, type Signal } from '@angular/core';

import {
  CombatantState,
  ReactionBusy,
  ReadiedKind,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import type { CombatClient } from '../../../../core/combat/combat-client';
import { ownCombatant } from '../../../../core/combat/combat-view';
import {
  isOptionalReaction,
  playerChoosingText,
  playerRollingText,
} from '../../../../core/combat/reaction-autopass';
import { readiedGoneText } from '../../../../core/combat/reaction-readied';
import {
  otherDeviceRollingText,
  otherDeviceText,
  playerWaitText,
} from '../../../../core/combat/readied-wait';
import { ReleaseMark } from '../../../../core/combat/release-mark';
import { ReleaseWatch } from '../../../../core/combat/release-watch';
import type { ReadiedWindowSheetData } from './readied-window-data';

/** What the wait reads of the sheet around it. */
export interface ReadiedWaitScreen {
  /** The roll step is open on this screen. */
  readonly rollStep: Signal<boolean>;
  /** The release of this window opens the map. */
  readonly mapRelease: Signal<boolean>;
}

/**
 * The wait of a readied action's window as its sheet reads it (#857, #938): the one clock of 120 s counted from the first mark, the mark
 * of the dice step, the choosing of targets, the player's other device and, once the window went away, what became of it. Build it in an
 * injection context.
 */
export class ReadiedWindowWait {
  private readonly isMove: boolean;
  /**
   * The mark of the second step: the player is typing the dice (`busy: DICE`). It is the one wait of 120 s counted from the first mark,
   * which "Voltar" does not restart, and it comes off on every way out of the step.
   */
  private readonly mark: ReleaseMark;
  private readonly watch: ReleaseWatch;
  /** "Voltar" took the mark off and the clear has not come back yet: the window still reads as rolling, but not by another device. */
  private readonly leaving = signal(false);
  /** This sheet told the server the player is choosing (the first touch on the list of creatures or darts). */
  private readonly choosingMarked = signal(false);
  private choosingTold = false;

  constructor(
    private readonly api: CombatClient['attacks'],
    private readonly data: ReadiedWindowSheetData,
    private readonly screen: ReadiedWaitScreen,
  ) {
    const { campaignId, encounterId, readied } = data;
    const windowId = data.window.id;
    this.isMove = readied?.kind === ReadiedKind.MOVE;
    this.mark = new ReleaseMark(
      api,
      { campaignId, encounterId, windowId },
      (e) => data.state.apply(e),
      ReactionBusy.DICE,
    );
    this.watch = new ReleaseWatch(
      () => data.state.encounter(),
      (id) => data.state.passedAlone(id),
      {
        windowId,
        readiedId: readied?.id ?? '',
        reactorId: data.window.reactorId,
        spellName: readied?.kind === ReadiedKind.SPELL ? readied.actionNamePt : '',
        move: this.isMove,
      },
      (w) => this.mark.observe(w),
    );
    // Every way out of the step takes the mark off: also the sheet going away by Esc, the backdrop or the page.
    inject(DestroyRef).onDestroy(() => {
      if (this.mark.on() && !this.watch.gone()) {
        void this.mark.leave();
      }
    });
  }

  /** The window is no longer in the combat. */
  readonly gone = computed(() => this.watch.gone());
  readonly goneView = computed(() =>
    this.data.readied?.kind === ReadiedKind.SPELL || this.isMove ? this.watch.view() : null,
  );
  readonly goneText = computed(() => {
    const e = this.data.state.encounter();
    const own = e ? ownCombatant(e) : null;
    return readiedGoneText({
      reactionUsed: own?.reactionUsed ?? false,
      down: own?.state === CombatantState.DOWN,
      passedAlone: this.data.state.passedAlone(this.data.window.id),
      afterMap: this.watch.waitedOnMap(),
    });
  });

  /** The window is marked as the dice being typed by a screen that is not this one (the player's other device). */
  private readonly rollingElsewhere = computed(() => {
    const w = this.watch.window();
    return (
      !!w &&
      w.rolling &&
      w.busy === ReactionBusy.DICE &&
      !this.screen.rollStep() &&
      !this.mark.on() &&
      !this.leaving()
    );
  });
  /** The mark is set by another device (this sheet did not set it). */
  private readonly markedElsewhere = computed(
    () => this.watch.window()?.rolling === true && !this.choosingMarked(),
  );
  /** The player is on the map in another device: this sheet reads the wait as theirs, not as a prompt of its own. */
  readonly otherDevice = computed(
    () => this.markedElsewhere() && this.screen.mapRelease() && !this.rollingElsewhere(),
  );
  /** The line over the foot. */
  readonly line = computed(() => {
    const seconds = this.watch.secondsLeft();
    if (this.screen.rollStep()) {
      return playerRollingText(seconds);
    }
    if (this.rollingElsewhere()) {
      return otherDeviceRollingText(seconds);
    }
    if (this.otherDevice()) {
      return otherDeviceText(seconds);
    }
    // The mark also comes from choosing targets, on this device or another: the table waits the longer time for it.
    return this.choosingMarked() || this.markedElsewhere()
      ? playerChoosingText(seconds)
      : playerWaitText(seconds);
  });

  enterRoll(): void {
    void this.mark.enter();
  }

  leaveRoll(): void {
    this.leaving.set(true);
    // The mark comes off: a choice made before it no longer holds, and the next touch tells the server again.
    this.choosingMarked.set(false);
    this.choosingTold = false;
    void this.mark.leave().finally(() => this.leaving.set(false));
  }

  /** The server dropped the release: the window is open again. */
  reopen(): void {
    this.mark.reopen();
  }

  /** The release went through: the window is closed, and there is nothing to clear. */
  finish(): void {
    this.mark.finish();
  }

  /**
   * The player's first touch on the list of targets or darts: the master's clock would pass the window at 30 s in the middle of the
   * choice, so the server is told they are at it (`MarkReactionRolling`) and the longer wait counts from now. Best effort.
   */
  choosing(): void {
    if (this.choosingTold || !isOptionalReaction(this.data.window)) {
      return;
    }
    this.choosingTold = true;
    void this.tellChoosing();
  }

  private async tellChoosing(): Promise<void> {
    try {
      const e = await this.api.markReactionRolling(
        this.data.campaignId,
        this.data.encounterId,
        this.data.window.id,
      );
      this.data.state.apply(e);
      this.choosingMarked.set(true);
    } catch {
      // The window may have been answered meanwhile; the stream shows the truth.
      this.choosingTold = false;
    }
  }
}
