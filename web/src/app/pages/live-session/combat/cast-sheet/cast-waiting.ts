import {
  ElementRef,
  Injector,
  afterNextRender,
  computed,
  effect,
  inject,
  signal,
  untracked,
} from '@angular/core';

import type { Encounter, HeldRollOffer } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { CastWaitWatch } from '../../../../core/combat/cast-wait';
import { circleLabel } from '../../../../core/combat/combat-grid';
import type { HeldFollow } from '../../../../core/held-rolls/held-follow';
import type { DonePart } from '../../../../shared/cast-wait/cast-done-parts';
import { followCastWait, waitExit } from '../../../../shared/cast-wait/follow-cast-wait';
import type { CastArea } from './cast-area';
import type { CastChoices } from './cast-choices';
import type { CastQuestions } from './cast-questions';
import { castTargetsOf } from './cast-sheet-view';
import type { CastState } from './cast-state';

/**
 * The cast sheet while the cast waits for somebody's answer (RN-31): what was chosen as done steps, the card, the sheet's
 * close button and, when the answer asks about the caster's own d20, that question in the card's place. Plain class the
 * cast sheet builds, where there is an injection context.
 */
export class CastWaiting {
  readonly wait: CastWaitWatch;
  /** What was chosen, as it was when the cast was held. */
  readonly parts = signal<readonly DonePart[]>([]);
  /** The cast waits and no result is on screen yet. */
  readonly on = computed(() => this.wait.held() && !this.s.done());
  /** The card; none under the question of the d20, or the line of a question the master answered. */
  readonly card = computed(() =>
    this.on() && !this.questions.held.offer() && !this.host.follow.vanish.notice()
      ? this.wait.card()
      : null,
  );
  /** The one way out: of a release whose window went away, or of a cast that waits (not under the question of the d20). */
  readonly exit = computed(() => {
    if (this.host.gone()) {
      return { look: 'filled' as const, label: this.host.doneLabel, testid: 'release-done' };
    }
    if (!this.on() || this.questions.held.offer()) {
      return null;
    }
    const out = waitExit(this.wait, this.closeLabel, this.closeLabel);
    return out && { ...out, testid: null };
  });
  private readonly closeLabel: string;

  private readonly element = inject<ElementRef<HTMLElement>>(ElementRef);
  private readonly injector = inject(Injector);
  private asked = '';

  constructor(
    private readonly s: CastState,
    private readonly ch: CastChoices,
    private readonly ar: CastArea,
    private readonly questions: CastQuestions,
    private readonly host: {
      readonly follow: HeldFollow;
      /** The sheet's close button, which takes the focus. */
      readonly button: () => ElementRef<HTMLElement> | undefined;
      readonly doneLabel: string;
      /** A release whose window went away. */
      readonly gone: () => unknown;
      readonly close: () => void;
      readonly finishRelease: () => void;
    },
  ) {
    const { data } = s;
    this.wait = new CastWaitWatch(() => data.state.encounter(), !!data.master);
    this.closeLabel = data.master && !data.release ? 'Fechar' : host.doneLabel;
    followCastWait(this.wait, { master: !!data.master, close: host.close, button: host.button });
    // The answer may bring a question about the caster's own d20: it takes the card's place, once.
    effect(() => {
      const state = this.wait.state();
      if (state?.kind === 'question' && this.on()) {
        untracked(() => this.ask(state.offer));
      }
    });
  }

  /** The cast was held: what was chosen stays as done steps, and nothing is left to cast with. */
  hold(reply: Encounter, before: Encounter): void {
    const { data } = this.s;
    this.parts.set(this.chosen());
    data.state.apply(reply);
    this.wait.hold({ before, casterId: data.casterId, release: !!data.release });
    this.s.typing.set(false);
    this.host.finishRelease();
    data.release?.onHeld?.(before);
  }

  private chosen(): DonePart[] {
    const parts: DonePart[] = [];
    const slot = this.s.slot();
    if (slot && !this.ch.viaGrant()) {
      parts.push({ cap: 'Espaço de magia', line: circleLabel(slot.level) });
    }
    if (this.ar.flow) {
      parts.push({ cap: 'Área', line: this.ar.count() });
      return parts;
    }
    if (this.ch.rule().kind === 'none') {
      return parts;
    }
    const combatants = this.s.data.state.encounter()?.combatants ?? [];
    const labels = new Map(combatants.map((c) => [c.id, c.label]));
    const names = castTargetsOf(
      false,
      this.ch.rule(),
      () => this.ch.dartShares(),
      this.s.chosen(),
      this.ch.beyondIds(),
    ).map((t) => labels.get(t.combatantId) ?? '');
    if (names.length) {
      parts.push({ cap: 'Alvos', names });
    }
    return parts;
  }

  private ask(offer: HeldRollOffer): void {
    const hold = `${offer.holdId}:${offer.question.case}`;
    if (this.asked === hold) {
      return;
    }
    this.asked = hold;
    this.questions.held.ask(offer);
    this.s.typing.set(false);
    // The focus goes to the question's title, as soon as it is drawn.
    afterNextRender(
      () => {
        const title =
          this.element.nativeElement.querySelector<HTMLElement>('app-held-roll-prompt h3');
        title?.setAttribute('tabindex', '-1');
        title?.focus();
      },
      { injector: this.injector },
    );
  }
}
