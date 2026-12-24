import { type Injector, type Signal, type WritableSignal, afterNextRender } from '@angular/core';
import { Code, ConnectError } from '@connectrpc/connect';

import { characterBlockedMessage, contentRef } from '../../core/characters/character-errors';
import { isFullSheetKind } from '../../core/characters/characters.types';
import { isRateLimited } from '../../core/connect/connect-errors';
import type { AbilityIncreases } from '../../shared/ability-increases/ability-increases';
import {
  increasePoints,
  splitIncreases,
  type IncreaseBlock,
} from '../../shared/ability-increases/increase-picks';
import type { ChoiceGroups } from '../../shared/choice-groups/choice-groups';
import type { ChoiceGroup } from '../../../gen/meurpg/characters/v1/characters_pb';
import { offControlOf } from './catalog-changes';
import type { EditorCatalog } from './editor-catalog';
import type { EditorDraft } from './editor-draft';
import { EDITOR_STEP_LABELS, type EditorStepKey } from './editor-labels';
import type { EditorCore } from './editor-core';
import type { EditorStepper } from './editor-stepper/editor-stepper';
import type { SaveFlow } from './save-flow';

/** The codes of a call that got no reason from the server: the network, a time out, a fault on its side. */
const NO_REASON: ReadonlySet<Code> = new Set([
  Code.Unavailable,
  Code.Unknown,
  Code.Internal,
  Code.DeadlineExceeded,
  Code.Canceled,
  Code.DataLoss,
]);

/** What the person had in front of them when they tapped to save. */
interface SeenAtTap {
  readonly picks: ReturnType<EditorCore['picks']['increasePicks']>;
  readonly groups: readonly ChoiceGroup[];
  readonly points: string;
  readonly levels: string;
}

/** "o incremento do nível 4", "os incrementos dos níveis 4 e 8". */
function whichGone(blocks: readonly IncreaseBlock[]): string {
  const levels = blocks.map((b) => b.level).join(' e ');
  return blocks.length === 1
    ? `o incremento do nível ${levels}`
    : `os incrementos dos níveis ${levels}`;
}

/** What `EditorSubmit` reads from, and drives on, the page. */
export interface EditorSubmitHost extends EditorCore {
  readonly draft: EditorDraft;
  readonly views: EditorCatalog;
  readonly saving: SaveFlow;
  /** A choice is still open on a player's sheet: the button only leads to it. */
  readonly choicesBlocked: Signal<boolean>;
  readonly bonusesOpen: WritableSignal<boolean>;
  readonly itemScoresOpen: WritableSignal<boolean>;
  readonly stepper: () => EditorStepper | undefined;
  readonly choiceGroups: () => ChoiceGroups | undefined;
  /** The save waits for an ability score increase of the "Habilidades" step. */
  readonly increasesBlocked: Signal<boolean>;
  readonly increaseBlocks: () => AbilityIncreases | undefined;
  /** Waits for the server's answer about the form as it is, before a save writes the increases' points. */
  readonly freshIncreases: () => Promise<void>;
  /** Whether what the page shows of the choices is the server's answer about the form as it is. */
  readonly answerIsCurrent: () => boolean;
  /** The groups of the server's newest answer. */
  readonly answerGroups: () => readonly ChoiceGroup[];
  /** The points each pick adds, as the blocks show them now. */
  readonly shownPoints: () => Readonly<Record<string, number>>;
  /** Taken before a wait: whether the person is still on the page it began on. */
  readonly stillHere: () => () => boolean;
  readonly element: HTMLElement;
  readonly injector: Injector;
}

/**
 * The save button and what it does before the request: a choice still open leads to the "Escolhas" step, a field
 * to fix opens the step that has it, and a key the master switched off marks its field and gets the focus. A plain
 * class the editor builds; the request itself is `SaveFlow`.
 */
export class EditorSubmit {
  constructor(private readonly host: EditorSubmitHost) {}

  async submit(): Promise<void> {
    const h = this.host;
    const s = h.state();
    // The button stays focusable while it saves, so a second press reaches here.
    if (s.status !== 'ready' || h.saving.sending()) {
      return;
    }
    const isBasic = !isFullSheetKind(s.kind);
    const blocked = !isBasic && h.choicesBlocked();
    // What is missing is only known from an answer about the form as it is: an older one is asked about again first.
    const stale = blocked && !h.answerIsCurrent();
    // A choice still open: the button only leads to it (it is aria-disabled, not disabled, so it can be reached and activated).
    if (blocked && !stale) {
      this.focusWhatIsOpen();
      return;
    }
    if (!isBasic && (stale || h.picks.increasePicks().size > 0)) {
      // The form's own problems come first: the server would refuse them without saying which field.
      if (h.draft.hasProblems(isBasic)) {
        this.showProblems(isBasic);
        return;
      }
      if (this.readable() && !(await this.askBeforeSave())) {
        return;
      }
    }
    // The form is checked and sent from what it holds now, after any wait.
    const now = h.state();
    if (now.status !== 'ready') {
      return;
    }
    if (h.draft.hasProblems(isBasic)) {
      this.showProblems(isBasic);
      return;
    }
    await h.saving.run(now, isBasic);
  }

  /** The draft has what the server needs to read it. */
  private readable(): boolean {
    return this.host.views.selectedRaceKey() !== '' && this.host.views.selectedClassKey() !== '';
  }

  /**
   * The save writes the points the block shows, so it waits for the server's answer about exactly this form. False
   * when nothing is to be saved: a refusal or no answer (the page says so), a pick or its points that are not what the
   * person saw when they tapped, or a choice open.
   */
  private async askBeforeSave(): Promise<boolean> {
    const h = this.host;
    const stillHere = h.stillHere();
    const seen = {
      picks: new Map(h.picks.increasePicks()),
      groups: h.answerGroups(),
      points: JSON.stringify(h.shownPoints()),
      levels: this.levelsNow(),
    };
    const aboutIncrease = h.increasesBlocked() || seen.picks.size > 0;
    h.saving.state.set({ status: 'saving' });
    try {
      await h.freshIncreases();
    } catch (err) {
      if (stillHere()) {
        this.refusedBeforeSave(err, aboutIncrease);
      }
      return false;
    }
    if (!stillHere()) {
      return false;
    }
    if (!this.stillAsSeen(seen)) {
      return false;
    }
    if (h.choicesBlocked()) {
      h.saving.state.set({ status: 'idle' });
      this.focusWhatIsOpen();
      return false;
    }
    return true;
  }

  /** The classes and levels the person entered, which decide the increases the sheet has. */
  private levelsNow(): string {
    const { className, level } = this.host.fullForm.getRawValue();
    return JSON.stringify([className, level, this.host.picks.extraClasses()]);
  }

  /**
   * Whether the picks still add what the person saw at the tap; when not, says so. An increase that went because they
   * changed the class or the level while the save waited is their own doing and stops nothing.
   */
  private stillAsSeen(seen: SeenAtTap): boolean {
    const h = this.host;
    const increases = splitIncreases(h.answerGroups()).increases;
    const has = new Set(increases.map((b) => b.choice.key));
    const gone = splitIncreases(seen.groups).increases.filter(
      (b) => seen.picks.has(b.choice.key) && !has.has(b.choice.key),
    );
    const kept = new Map(
      [...seen.picks].filter(([key]) => !gone.some((b) => b.choice.key === key)),
    );
    const points = gone.length ? JSON.stringify(increasePoints(kept, seen.groups)) : seen.points;
    const after = h.picks.increasePicks();
    const restSame =
      [...kept.keys()].every((key) => after.has(key)) && JSON.stringify(h.shownPoints()) === points;
    if (restSame && (gone.length === 0 || this.levelsNow() !== seen.levels)) {
      return true;
    }
    // Nothing to lead to when the increase is not on the sheet any more and no other one waits for its pick.
    const oneWaits = increases.some((b) => !after.has(b.choice.key));
    const nothingToShow = gone.length > 0 && !oneWaits && (restSame || increases.length === 0);
    h.saving.state.set({
      status: 'error',
      message: nothingToShow
        ? `O incremento mudou e nada foi salvo: a ficha não dá mais ${whichGone(gone)}. Salve de novo.`
        : 'O incremento mudou e nada foi salvo. Confira o passo "Habilidades" e salve de novo.',
    });
    if (!nothingToShow) {
      this.openStep('atributos');
      afterNextRender(() => h.increaseBlocks()?.focusBlock(), { injector: h.injector });
    }
    return false;
  }

  /** A refusal of the server is one of the save; only a failure with no reason says the check did not happen. */
  private refusedBeforeSave(err: unknown, aboutIncrease: boolean): void {
    const h = this.host;
    // A rate limit comes as `unavailable` too, but says how long to wait.
    if (!isRateLimited(err) && NO_REASON.has(ConnectError.from(err, Code.Unavailable).code)) {
      const what = aboutIncrease ? 'o incremento' : 'as escolhas';
      h.saving.state.set({
        status: 'error',
        message: `Não deu para conferir ${what}. Nada foi salvo: tente salvar de novo.`,
      });
      return;
    }
    h.saving.refused(err, h.draft.build(false));
  }

  private focusWhatIsOpen(): void {
    if (this.host.increasesBlocked()) {
      this.focusFirstPending('atributos', () => this.host.increaseBlocks()?.focusFirstPending());
    } else {
      this.focusFirstPendingChoice();
    }
  }

  /** The index of the stepper's step with that label; -1 when the page has no stepper or the step. */
  private stepIndexOf(label: string): number {
    return (
      this.host
        .stepper()
        ?.steps.toArray()
        .findIndex((step) => step.label === label) ?? -1
    );
  }

  /** The server refused for an increase: "Habilidades" opens and the focus goes to the block, asked for again when
   * the page had no answer to draw it from. */
  async showIncrease(): Promise<void> {
    const h = this.host;
    this.openStep('atributos');
    await h.freshIncreases().catch(() => undefined);
    afterNextRender(() => h.increaseBlocks()?.focusFirstPending(), { injector: h.injector });
  }

  /** The blocked "Criar personagem": the "Escolhas" step opens and the focus goes to the first choice still open. */
  focusFirstPendingChoice(): void {
    this.focusFirstPending('escolhas', () => this.host.choiceGroups()?.focusFirstPending());
  }

  private focusFirstPending(step: EditorStepKey, focus: () => void): void {
    const stepper = this.host.stepper();
    const index = this.stepIndexOf(EDITOR_STEP_LABELS[step]);
    if (!stepper || index < 0) {
      return;
    }
    if (index === stepper.selectedIndex) {
      focus();
      return;
    }
    stepper.goTo(index);
    afterNextRender(focus, { injector: this.host.injector });
  }

  /** Opens a step by its key; nothing when the page has no stepper or the step. */
  openStep(step: EditorStepKey): void {
    const stepper = this.host.stepper();
    const index = this.stepIndexOf(EDITOR_STEP_LABELS[step]);
    if (stepper && index >= 0 && index !== stepper.selectedIndex) {
      stepper.goTo(index);
    }
  }

  /** After a submit with an invalid field: opens the step of the first one, and every fold ("Bônus manuais",
   * "Valor com item") that holds one, so each field and its error message are on screen. */
  openFirstInvalidStep(): void {
    const invalid = this.host.draft.currentInvalidFullFields();
    const [first] = invalid;
    if (!first?.step) {
      return;
    }
    if (invalid.some((field) => field.path.startsWith('extraAbilityBonuses.'))) {
      this.host.bonusesOpen.set(true);
    }
    if (invalid.some((field) => field.path.startsWith('itemAbilityScores.'))) {
      this.host.itemScoresOpen.set(true);
    }
    const stepper = this.host.stepper();
    const index = this.stepIndexOf(EDITOR_STEP_LABELS[first.step]);
    if (stepper && index >= 0 && index !== stepper.selectedIndex) {
      stepper.goTo(index);
    }
  }

  /** A save with something to fix: every field says so, the notice lists them and the first step opens. */
  private showProblems(isBasic: boolean): void {
    const h = this.host;
    (isBasic ? h.basicForm : h.fullForm).markAllAsTouched();
    h.saving.state.set({ status: 'idle' });
    h.draft.showErrors.set(true);
    if (!isBasic) {
      this.openFirstInvalidStep();
    }
  }

  /**
   * The server refused a key the master switched off: its field gets the error (`switchedOff`, so it is invalid, red and
   * `aria-invalid`), the step is marked "(com erro)", the editor opens it and the focus goes to the field. Returns false when
   * no field holds the key (a spell, say): the notice above the buttons says it by name instead.
   */
  markSwitchedOff(key: string): boolean {
    const h = this.host;
    const control = offControlOf(key, h.fullForm.getRawValue());
    if (!control) {
      return false;
    }
    const ref = contentRef(key, (k) => h.views.nameOfKey(k));
    h.fullForm.controls[control].setErrors({
      switchedOff: characterBlockedMessage('switched_off_content', { ...ref, step: '' }),
    });
    h.fullForm.controls[control].markAsTouched();
    h.draft.showErrors.set(true);
    h.saving.state.set({ status: 'idle' });
    this.openFirstInvalidStep();
    afterNextRender(
      () => h.element.querySelector<HTMLElement>(`[formcontrolname="${control}"]`)?.focus(),
      { injector: h.injector },
    );
    return true;
  }

  /** The sentence of a switched-off option on its field, for the template. */
  switchedOff(control: 'className' | 'race' | 'subrace' | 'subclassName' | 'background'): string {
    return (this.host.fullForm.controls[control].getError('switchedOff') as string | null) ?? '';
  }
}
