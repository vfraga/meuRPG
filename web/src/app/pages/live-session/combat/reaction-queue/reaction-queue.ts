import { NgTemplateOutlet } from '@angular/common';
import {
  ChangeDetectionStrategy,
  Component,
  ElementRef,
  Injector,
  afterNextRender,
  computed,
  effect,
  inject,
  input,
  linkedSignal,
  output,
  signal,
  untracked,
  viewChildren,
} from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';

import type { Encounter, ReactionWindow } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { CombatClient } from '../../../../core/combat/combat-client';
import {
  type ConcentrationAnswer,
  type ReactionAnswer,
} from '../../../../core/combat/combat-client-types';
import type { CombatState } from '../../../../core/combat/combat-state';
import { ofThe } from '../../../../core/combat/move-plan';
import { type QueueItem, masterQueue } from '../../../../core/combat/reaction-queue';
import { type QueueRow, type SlotOption } from '../../../../core/combat/reaction-master';
import { resistanceBox } from '../../../../core/combat/legendary-resistance-card';
import { ActionKey } from '../../../../core/connect/idempotency';
import {
  RollAnimator,
  type RollShow,
  showOfConcentration,
  showOfEffectSave,
  showOfReaction,
} from '../../../../shared/roll-overlay/roll-animator';
import { type EffectSaveAnswer, EffectsClient } from '../../../../core/effects/effects-client';
import { ExtraDiceState } from '../../../../core/effects/extra-dice-state';
import { ExtraDice } from '../../effects/extra-dice/extra-dice';
import { MultiRoll } from '../../../../shared/multi-roll/multi-roll';
import {
  concentrationSaid,
  effectSaveAbility,
  effectSaveSaid,
  heldWaitText,
  sayAnswer,
} from './reaction-queue-text';
import { ReadiedAimList } from '../readied-aim/readied-aim';
import { ReadiedAimState, type ReleaseRequest } from './readied-aim-state';
import { ParryOffer } from './parry-offer';
import { ResistanceBox } from './resistance-box';
import { ResistanceOffer } from './resistance-offer';
import { RollPicker } from '../../../../shared/roll-picker/roll-picker';
import { RULE_CANCELLED } from '../../../../core/combat/rule-warning';
import { MasterWarning } from '../../../../shared/rule-warning/master-warning';
import { masterAnsweringText } from '../../../../core/combat/readied-wait';
import { SpellCatalog } from '../../../../core/combat/spell-catalog';
import { ReadiedDetails } from '../readied-window-sheet/readied-details';
import { MasterReleaseCards } from './master-release-cards';
import { MasterReleases } from './master-releases';
import { QueueSteps, focusFirst, focusKey } from './queue-steps';
import { ReactionQueueWords } from './reaction-queue-words';
import { ReadiedWaitLine } from './readied-wait-line';
import { MasterReleaseStep } from './master-release-step';
import { answerWarned, spentSlotAnswer } from '../answer-warned';
import { goneError } from '../../../../core/combat/gone-errors';

let nextId = 0;

/**
 * The master's side of the reaction windows (PM-04b 8, PM-04c 9 and 12b, PM-04d 2): every open window of the combat,
 * as the server lists them, in the order they are answered. The windows of one action share a card ("Reações a uma
 * magia", "Reações a um ataque"), each row with its reactor, the "Jogador" or "NPC" tag and "Usar ..." with "Deixar
 * passar"; the one to answer now is first, the others wait grey ("Depois do Mago 1"). An NPC alone is a card of its
 * own ("Esperando a sua reação: ..."). A player's window reads "Respondendo no celular", and the master may answer
 * for them ("pelo jogador"). The second steps (the aggressor's saving throw of Repreensão Infernal, a concentration
 * save), and the "Sem reação" check of the table rule "Sempre", are cards too. Every answer carries its own key, made
 * once, so a repeated tap never answers twice. The numbers on these cards are the master's only (RN-20).
 */
@Component({
  selector: 'app-reaction-queue',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [
    ExtraDice,
    MasterReleaseCards,
    MasterReleaseStep,
    ReadiedWaitLine,
    MatButtonModule,
    MatIconModule,
    MultiRoll,
    NgTemplateOutlet,
    ParryOffer,
    ReadiedAimList,
    ResistanceBox,
    ResistanceOffer,
    RollPicker,
  ],
  templateUrl: './reaction-queue.html',
  styleUrl: './reaction-queue.scss',
})
export class ReactionQueue extends ReactionQueueWords {
  private readonly api = inject(CombatClient);
  private readonly warning = inject(MasterWarning);
  private readonly effects = inject(EffectsClient);
  private readonly animator = inject(RollAnimator);
  private readonly injector = inject(Injector);
  private readonly host = inject<ElementRef<HTMLElement>>(ElementRef);
  private readonly spellCatalog = inject(SpellCatalog);

  readonly encounter = input.required<Encounter>();
  readonly campaignId = input.required<string>();
  readonly state = input.required<CombatState>();
  /** The seconds left before a player's optional reaction passes by itself, by window id (the server passes it). */
  readonly autoLeft = input<Readonly<Record<string, number>>>({});

  protected readonly uid = `rq-${nextId++}-`;
  protected readonly busy = signal(false);
  /** The d4 an effect adds to a typed concentration save, asked for the window whose roll the server refused. */
  protected readonly extra = new ExtraDiceState();
  protected readonly extraWindow = signal('');
  protected readonly error = signal('');
  /** The window whose "Pular o teste" waits for the master's confirmation. */
  protected readonly skipAsked = signal('');
  /** What the last answer did, for the live region. */
  protected readonly said = linkedSignal(() => this.steps.said());
  /** The roll the master made for a player waits for the roller's question (a reroll rule): where it is and when he may answer. */
  private readonly heldAsked = signal<{ readonly window: string; readonly text: string } | null>(
    null,
  );
  /** The note stays while the window the roll was made for is still open: the roller's answer resolves it and the note goes. */
  protected readonly heldNote = computed(() => {
    const asked = this.heldAsked();
    return asked !== null && this.encounter().reactionWindows.some((w) => w.id === asked.window)
      ? asked.text
      : '';
  });
  protected readonly ofTheLabel = (label: string): string => ofThe([label]);
  /** The slot the master picked for an NPC's Counterspell, by window. */
  private readonly picks = signal<Readonly<Record<string, SlotOption>>>({});
  private readonly keys = new ActionKey();

  /** `late`: only the questions that came to the master after 10 s (they lead the "Turno"); `rest`: all the others. */
  readonly part = input<'all' | 'late' | 'rest'>('all');

  /** The master's queue: the windows he answers, "Agora" first, the others "Depois" (core/combat/reaction-queue). */
  protected readonly queue = computed(() => masterQueue(this.encounter()));
  protected readonly hint = computed(() => this.queue().hint);
  protected readonly count = computed(() => this.queue().count);

  protected readonly items = computed<readonly QueueItem[]>(() => {
    const part = this.part();
    return this.queue().items.filter(
      (i) => part === 'all' || (part === 'late') === (i.card.type === 'unanswered'),
    );
  });

  /**
   * The header stands over the first part of the queue that has a card, so it is drawn once: over "late" when the
   * Turno leads with a question that came to the master, otherwise over "rest" (or "all").
   */
  protected readonly showHeader = computed(() => {
    const part = this.part();
    if (this.count() === 0 || this.items().length === 0) {
      return false;
    }
    return part !== 'rest' || !this.queue().items.some((i) => i.card.type === 'unanswered');
  });

  protected readonly cards = computed(() => this.items().map((i) => i.card));

  /** The windows whose save the master asked to turn into a success if it fails ("Se falhar, usar Resistência Lendária"). */
  protected readonly lrTicked = signal<ReadonlySet<string>>(new Set());

  /** The box of an NPC's save, or `null` unless it has the trait and a use left. */
  protected lrBox(w: ReactionWindow) {
    return resistanceBox(this.encounter().combatants.find((c) => c.id === w.reactorId)?.legendary);
  }

  protected setLr(windowId: string, on: boolean): void {
    this.lrTicked.update((t) => {
      const next = new Set(t);
      if (on) {
        next.add(windowId);
      } else {
        next.delete(windowId);
      }
      return next;
    });
  }

  /** The answer with the master's choice added, only for a roll (a kept or skipped save has nothing to turn). */
  private withLr<T extends { readonly kind: string }>(w: ReactionWindow, how: T): T {
    return this.lrBox(w) !== null &&
      this.lrTicked().has(w.id) &&
      (how.kind === 'app' || how.kind === 'typed')
      ? ({ ...how, useLegendaryResistance: true } as T)
      : how;
  }

  constructor() {
    super();
    effect(() => this.aim.readSpells());
    // The focus opens on the first button of the first window to answer, when it is a new one: the master's roll of a
    // save keeps the id of the window the player answered.
    let first = '';
    effect(() => {
      const id = focusKey(this.cards()[0]);
      if (id !== first) {
        first = id;
        if (id) {
          untracked(() =>
            afterNextRender(
              () => {
                // A step being typed in keeps the focus.
                if (!this.steps.releases.all().some((r) => r.beingTyped())) {
                  focusFirst(this.host.nativeElement);
                }
              },
              { injector: this.injector },
            ),
          );
        }
      }
    });
  }

  protected singleUseLabel(row: QueueRow): string {
    const slot = this.slotOf(row);
    return slot ? `${row.useLabel} (${slot.title})` : row.useLabel;
  }

  private slotOf(row: QueueRow): SlotOption | null {
    return row.slots.length === 0 ? null : (this.picks()[row.window.id] ?? row.slots[0]);
  }

  protected isSlot(windowId: string, option: SlotOption): boolean {
    const row = this.cards()
      .flatMap((c) =>
        c.type === 'queue' ? c.rows : c.type === 'single' || c.type === 'unanswered' ? [c.row] : [],
      )
      .find((r) => r.window.id === windowId);
    const chosen = row ? this.slotOf(row) : null;
    return (
      !!chosen &&
      chosen.slot.level === option.slot.level &&
      chosen.slot.pact === option.slot.pact &&
      chosen.slot.resource === option.slot.resource
    );
  }

  protected pickSlot(windowId: string, option: SlotOption): void {
    this.picks.update((p) => ({ ...p, [windowId]: option }));
  }

  protected readonly aim = new ReadiedAimState(
    () => this.encounter(),
    this.uid,
    () => new ReadiedDetails(this.spellCatalog, this.campaignId()),
    inject(MasterReleases).aimPicks,
  );
  private readonly aimLists = viewChildren(ReadiedAimList);
  /** The master's open roll steps (#938). */
  protected readonly steps = new QueueSteps({
    part: () => this.part(),
    listed: computed(
      () =>
        new Set(
          this.cards().flatMap((c) => (c.type === 'queue' ? c.rows.map((r) => r.window.id) : [])),
        ),
    ),
    headed: () => this.showHeader(),
    aimLists: () => this.aimLists(),
    element: this.host.nativeElement,
  });
  protected readonly answeringText = masterAnsweringText;
  /** The master releases a held spell that needs the map, or a held move, on the map: the screen opens it. */
  readonly release = output<ReleaseRequest>();

  protected use(row: QueueRow): Promise<void> {
    const w = row.window;
    const map = this.aim.mapRelease(row);
    if (map) {
      if (row.answerNow && !this.busy()) {
        this.release.emit({ window: w, plan: map.plan });
      }
      return Promise.resolve();
    }
    if (row.readied) {
      // The button may be off while `disabledInteractive` still lets the click through: nothing is sent then.
      const answer = this.aim.answerOf(row);
      if (!answer) {
        return Promise.resolve();
      }
      // What rolls gets the step in the row (board 938-05); the rest is answered at once.
      const picked = this.aim.rollPicked(row);
      if (picked) {
        if (row.answerNow && !this.busy()) {
          this.steps.emptied.set(false);
          this.steps.releases.start(w, picked, this.aim.unreadOf(row), {
            campaignId: this.campaignId(),
            state: this.state(),
          });
        }
        return Promise.resolve();
      }
      return this.answer(w, answer);
    }
    return this.answer(w, spentSlotAnswer(w, this.slotOf(row)));
  }

  protected pass(w: ReactionWindow): Promise<void> {
    return this.answer(w, { use: false });
  }

  protected async answer(w: ReactionWindow, answer: ReactionAnswer): Promise<void> {
    if (this.busy()) {
      return;
    }
    this.busy.set(true);
    this.error.set('');
    try {
      const res = await answerWarned(
        this.warning,
        this.api.attacks,
        () => this.encounter(),
        'Reação',
        {
          campaignId: this.campaignId(),
          encounterId: this.encounter().id,
          window: w,
          answer,
          key: this.keys.keyFor({ window: w.id, answer }),
          beyondFt: (id) => this.aim.distancesOf({ window: w }).get(id)?.beyondFt,
        },
      );
      if (res === RULE_CANCELLED) {
        return;
      }
      this.state().apply(res.encounter);
      this.said.set(sayAnswer(w, answer, res.result?.result));
      this.play(() => showOfReaction(res.result));
    } catch (err) {
      this.error.set(this.aim.refusalText(err, { window: w }, 'responder a reação'));
    } finally {
      this.busy.set(false);
    }
  }

  protected async concentrate(w: ReactionWindow, how: ConcentrationAnswer): Promise<void> {
    if (this.busy()) {
      return;
    }
    const extra = this.extraWindow() === w.id ? this.extra.take(how.kind === 'typed') : [];
    if (extra === null) {
      this.error.set(this.extra.missingText());
      return;
    }
    const sent: ConcentrationAnswer = this.withLr(
      w,
      how.kind === 'typed' && extra.length > 0 ? { ...how, extra } : how,
    );
    this.busy.set(true);
    this.error.set('');
    this.heldAsked.set(null);
    try {
      const res = await this.api.attacks.resolveConcentrationSave(
        this.campaignId(),
        this.encounter().id,
        w.id,
        sent,
        this.keys.keyFor({ window: w.id, how: sent }),
      );
      this.state().apply(res.encounter);
      if (res.held) {
        // The roller's reroll question waits: nothing was written, and the question is in the roller's row.
        this.heldAsked.set({ window: w.id, text: heldWaitText(res.held) });
        return;
      }
      const r = res.result;
      this.play(() => showOfConcentration(r));
      this.said.set(concentrationSaid(w, how, r));
    } catch (err) {
      const more = this.extra.fromRefusal(err);
      if (more) {
        this.extraWindow.set(w.id);
      }
      this.error.set(more || goneError('question', err, 'resolver o teste de concentração'));
    } finally {
      this.busy.set(false);
    }
  }

  /** The master's answer to an effect's saving throw (RN-22): the d20 in the app, a typed one, or skipping the save. */
  protected async effectSave(w: ReactionWindow, how: EffectSaveAnswer): Promise<void> {
    if (this.busy()) {
      return;
    }
    const extra = this.extraWindow() === w.id ? this.extra.take(how.kind === 'typed') : [];
    if (extra === null) {
      this.error.set(this.extra.missingText());
      return;
    }
    const sent: EffectSaveAnswer = this.withLr(w, how.kind === 'typed' ? { ...how, extra } : how);
    this.busy.set(true);
    this.error.set('');
    this.heldAsked.set(null);
    try {
      const res = await this.effects.rollEffectSave(
        this.campaignId(),
        this.encounter().id,
        w.id,
        sent,
        this.keys.keyFor({ window: w.id, how: sent }),
      );
      this.state().apply(res.encounter);
      if (res.held) {
        this.heldAsked.set({ window: w.id, text: heldWaitText(res.held) });
        return;
      }
      this.play(() =>
        showOfEffectSave(`Teste de resistência de ${effectSaveAbility(w)}`, res.result),
      );
      this.skipAsked.set('');
      this.said.set(effectSaveSaid(w, how));
    } catch (err) {
      const more = this.extra.fromRefusal(err);
      if (more) {
        this.extraWindow.set(w.id);
      }
      this.error.set(more || goneError('question', err, 'resolver o teste de resistência'));
    } finally {
      this.busy.set(false);
    }
  }

  /** The dice tumble; whatever happens here never turns an answered window into an error. */
  private play(make: () => RollShow | null): void {
    try {
      const show = make();
      if (show) {
        this.animator.play(show);
      }
    } catch {
      // The animation is a nicety: the result is already on the screen.
    }
  }

  /** "Confirmar" of the two typed d20 (advantage or disadvantage): the server takes both faces. */
  protected effectSaveTyped(w: ReactionWindow, faces: readonly number[]): Promise<void> {
    return this.effectSave(w, {
      kind: 'typed',
      face: faces[0],
      ...(faces.length > 1 ? { second: faces[1] } : {}),
      extra: [],
    });
  }
}
