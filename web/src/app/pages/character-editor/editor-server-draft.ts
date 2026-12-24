import { type Signal, computed, effect, signal, untracked } from '@angular/core';

import { isFullSheetKind } from '../../core/characters/characters.types';
import {
  countsWithoutIncreases,
  increasePoints,
  keepLaidPicks,
  missingIncreaseSentence,
  openIncreaseSentence,
  splitIncreases,
} from '../../shared/ability-increases/increase-picks';
import { missingSentence, pendingLabels } from '../../shared/choice-groups/choice-picks';
import type {
  AbilityTableVm,
  CharacterEditorSource,
  CharacterFormValue,
  ChoicesPreviewVm,
  PreviewCharacterInput,
} from './character-editor.types';
import type { EditorCatalog } from './editor-catalog';
import { EDITOR_STEP_LABELS } from './editor-labels';
import type { EditorPicks } from './editor-picks';
import { type PageState, type ReadyState, previewInputOf } from './editor-state';
import { choicesAfterAnswer, serverDraftNeeded } from './full-draft';
import { ServerHitPoints } from './hit-points-server';
import { ServerChoices } from './server-choices';

/** The server cannot derive a draft while the page has no lists to read it by. */
function pageNotReady(): Promise<never> {
  return Promise.reject(new Error('the page is not ready'));
}

/** What `EditorServerDraft` reads from the page. */
export interface ServerDraftHost {
  readonly source: Pick<
    CharacterEditorSource,
    'previewCharacter' | 'previewChoices' | 'storedOpenIncreases'
  >;
  readonly state: Signal<PageState>;
  readonly views: EditorCatalog;
  readonly picks: EditorPicks;
  readonly abilityTable: Signal<AbilityTableVm | null>;
  /** The full sheet the draft stands for now. */
  readonly build: () => CharacterFormValue;
  /** The same without the picked increases, which `PreviewChoices` takes apart. */
  readonly buildForChoices: () => CharacterFormValue;
  /** What the person entered, as text: the form and the raw picks. */
  readonly personInput: () => string;
  /** A read took a pick back: the page says the table's content changed. */
  readonly noteContentChanged: () => void;
  /** Runs a write of the server's answer: a page that was as loaded stays so (`EditorDraft.keepClean`). */
  readonly keepClean?: (write: () => void) => void;
}

/**
 * What the server says about the draft on screen: the hit points and the spell numbers (`PreviewCharacter`) while the
 * "Pontos de vida" box or the "Magias" step is on screen, and the choices (`PreviewChoices`) the "Escolhas" step shows
 * with what is still open. A plain class the editor builds in its injection context: it keeps the effects that ask
 * again when the draft changes and the pick the draft stores that no choice offers any more, with a note when the
 * read that takes it was asked for the input of the answer before it.
 */
export class EditorServerDraft {
  /** The hit points the server derives for the draft while the "Pontos de vida" box is on screen. */
  readonly hitPoints = new ServerHitPoints(() => {
    const s = this.host.state();
    return s.status === 'ready'
      ? this.host.source.previewCharacter(previewInputOf(s, this.host.build(), true))
      : pageNotReady();
  });
  /** The choices the server reads in the draft while the "Escolhas" step may be on screen. */
  readonly choices = new ServerChoices(
    () => {
      const input = this.choicesInput();
      return input ? this.host.source.previewChoices(input) : pageNotReady();
    },
    () => this.host.personInput(),
    {
      requestKey: () => JSON.stringify(this.choicesInput()),
      landed: (answer) => this.answerLanded(answer),
    },
  );
  /** An edit only: the increases the stored sheet has open, `undefined` while the page does not know. */
  private readonly baseline = signal<readonly string[] | undefined>(undefined);
  /** The edited character, what the person's input was when its sheet opened, and whether its baseline was asked. */
  private edited: { id: string; input: string; asked: boolean } | null = null;
  /** What the server said about the draft's feats (a prerequisite not met), by feat key. */
  readonly featIssues = computed(() => this.hitPoints.answer()?.featIssues ?? {});
  /** What the server says the effects add to the hit points of the draft; `null` while it has no answer (the box adds up by itself). */
  readonly hitPointsFromEffects = computed(
    () => this.hitPoints.answer()?.hitPointsFromEffects ?? null,
  );
  readonly choicesAnswer = this.choices.answer.asReadonly();
  private readonly allGroups = computed(() => this.choicesAnswer()?.groups ?? []);
  private readonly split = computed(() => splitIncreases(this.allGroups()));
  /** The choices of the "Escolhas" step: the ability score increases have their own blocks on "Habilidades". */
  readonly choiceGroups = computed(() => this.split().others);
  /** The groups the blocks read; empty when the draft reached no increase, and for an NPC, who is never asked. */
  readonly increaseGroups = computed(() => {
    const s = this.host.state();
    return s.status === 'ready' && s.kind === 'player' && this.split().increases.length > 0
      ? this.allGroups()
      : [];
  });
  /** "Escolhas feitas: done de total", without the increases; `null` while there is no answer. */
  readonly counts = computed(() => {
    const answer = this.choicesAnswer();
    return answer ? countsWithoutIncreases(answer.groups, answer.done, answer.total) : null;
  });
  /** The step exists only when the race or a class asks a choice (a human rogue 1 has none). */
  readonly choicesStep = computed(() => this.choiceGroups().length > 0);
  private readonly pending = computed(() => pendingLabels(this.choiceGroups()));
  /** The open choices that stop a player's sheet: the languages and tools only warn. */
  private readonly blocking = computed(() => pendingLabels(this.choiceGroups(), false));
  /** "Habilidades: falta o incremento do nível 4.", `''` when this save opens none. An edit keeps what the stored
   * sheet had open, and leaves the save to the server when the page does not know what that was. */
  private readonly increaseSentence = computed(() => {
    const s = this.host.state();
    if (s.status !== 'ready') {
      return '';
    }
    const groups = this.increaseGroups();
    if (s.mode === 'create') {
      return missingIncreaseSentence(groups);
    }
    const stored = this.baseline();
    return stored
      ? missingIncreaseSentence(
          groups.map((g) => ({
            ...g,
            choices: g.choices.filter((c) => !stored.includes(c.key)),
          })),
        )
      : '';
  });
  /** The tab carries the "!" while a choice or an increase is open. */
  readonly pendingSteps = computed(() => [
    ...(splitIncreases(this.increaseGroups()).increases.some((b) => b.choice.missing > 0)
      ? [EDITOR_STEP_LABELS.atributos]
      : []),
    ...(this.choicesStep() && this.pending().length > 0 ? [EDITOR_STEP_LABELS.escolhas] : []),
  ]);
  /** The steps built from the start: the ones whose content the save depends on. */
  readonly eagerSteps = computed(() => [
    ...(this.host.abilityTable() || this.increaseGroups().length > 0
      ? [EDITOR_STEP_LABELS.atributos]
      : []),
    ...(this.choicesStep() ? [EDITOR_STEP_LABELS.escolhas] : []),
  ]);
  private readonly playerGated = computed(() => {
    const s = this.host.state();
    return s.status === 'ready' && s.kind === 'player' && !s.catalog.viewerIsMaster;
  });
  /** A player's sheet cannot be saved with an increase the save opens (the button leads to its block). */
  readonly increasesBlocked = computed(() => this.playerGated() && this.increaseSentence() !== '');
  /** A player's sheet cannot be saved with a choice open (the server refuses it); the master's NPCs and edits can. */
  readonly choicesBlocked = computed(
    () => this.increasesBlocked() || (this.playerGated() && this.blocking().length > 0),
  );
  /** "Falta uma escolha: Estilo de Luta.", the description of the blocked button. */
  readonly missingText = computed(() =>
    this.choices.failed()
      ? 'Não deu para conferir o que falta. Toque para tentar de novo.'
      : [this.increaseSentence(), missingSentence(this.choiceGroups())].filter((t) => t).join(' '),
  );
  /** What the master reads under the button: the sheet saves with the increase open. */
  readonly openIncreaseNote = computed(() => {
    const s = this.host.state();
    return s.status === 'ready' && s.catalog.viewerIsMaster
      ? openIncreaseSentence(this.increaseGroups(), s.mode === 'create' ? 'criar' : 'salvar')
      : '';
  });

  constructor(private readonly host: ServerDraftHost) {
    // While the "Pontos de vida" box or the "Magias" step is on screen, the server derives the draft (a race and a
    // class at least): the box adds up what the effects give, and the spell pickers count against the class's numbers.
    effect(() => {
      const { views, picks, state } = this.host;
      const boxOn = serverDraftNeeded({
        ready: state().status === 'ready',
        rolledBox:
          views.selectedHitPointsMethod() === 'rolled' &&
          views.rollsNeeded() > 0 &&
          views.hitDie() > 0,
        caster: views.isCaster(),
        feats: views.master() && picks.featKeys().length > 0,
      });
      if (!boxOn) {
        untracked(() => this.hitPoints.stop());
        return;
      }
      const ready = this.draftReady();
      untracked(() => this.hitPoints.draftChanged(ready));
    });
    // The server reads the draft for its choices (a race and a class at least) and the "Escolhas" step shows them.
    effect(() => {
      const s = this.host.state();
      if (s.status !== 'ready' || !isFullSheetKind(s.kind)) {
        untracked(() => this.forget());
        return;
      }
      untracked(() => this.follow(s));
      // Reading what is asked, the increase picks included, makes every signal of it a reason to ask again.
      const ready = this.draftReady(false) && this.choicesInput() !== null;
      untracked(() => this.choices.draftChanged(ready, s));
    });
  }

  /** What `PreviewChoices` is asked with now; `null` while the page has no lists. */
  private choicesInput(): PreviewCharacterInput | null {
    const s = this.host.state();
    return s.status === 'ready'
      ? previewInputOf(s, this.host.buildForChoices(), true, [
          ...this.host.picks.increasePicks().values(),
        ])
      : null;
  }

  private forget(): void {
    this.choices.stop();
    this.edited = null;
    this.baseline.set(undefined);
  }

  /** Remembers the input an edited sheet opened with. */
  private follow(s: ReadyState): void {
    const id = s.mode === 'edit' ? s.characterId : null;
    if (id === (this.edited?.id ?? null)) {
      return;
    }
    this.edited = id ? { id, input: this.host.personInput(), asked: false } : null;
    this.baseline.set(undefined);
  }

  /**
   * An answer about the draft as it is: the picks it did not lay go, and the texts of picks no choice offers; the page
   * says so when the person had changed nothing since the previous answer.
   */
  private answerLanded(answer: ChoicesPreviewVm): void {
    this.askBaseline(answer);
    const { featureChoiceKeys, featureChoiceText } = this.host.picks;
    this.keepIncreases(answer);
    const next = choicesAfterAnswer(answer, featureChoiceKeys(), featureChoiceText());
    this.host.keepClean?.(() => {
      if (next.keys) {
        featureChoiceKeys.set(next.keys);
      }
      if (next.texts) {
        featureChoiceText.set(next.texts);
      }
    });
    // A pick taken back by a read asked for the input of the answer before it: the table changed under it.
    if ((next.keys || next.texts) && this.choices.sameInput) {
      this.host.noteContentChanged();
    }
  }

  /**
   * A player's edit needs what the stored sheet had open only once a draft shows an increase open. A draft that is
   * still the stored sheet and shows none says it had none.
   */
  private askBaseline(answer: ChoicesPreviewVm): void {
    const s = this.host.state();
    const edited = this.edited;
    if (s.status !== 'ready' || !edited || edited.asked || !this.playerGated()) {
      return;
    }
    if (!splitIncreases(answer.groups).increases.some((b) => b.choice.missing > 0)) {
      if (this.host.personInput() === edited.input) {
        edited.asked = true;
        this.baseline.set([]);
      }
      return;
    }
    edited.asked = true;
    this.host.source.storedOpenIncreases(s.campaignId, edited.id).then(
      (open) => {
        if (this.edited === edited) {
          this.baseline.set(open);
        }
      },
      () => undefined,
    );
  }

  /** Drops the increase the answer did not lay. */
  private keepIncreases(answer: ChoicesPreviewVm): void {
    const { increasePicks } = this.host.picks;
    const kept = keepLaidPicks(increasePicks(), answer.groups);
    if (kept) {
      increasePicks.set(kept);
    }
  }

  /** The points each pick adds, as the blocks show them now. */
  shownPoints(): ReturnType<typeof increasePoints> {
    return increasePoints(this.host.picks.increasePicks(), this.choicesAnswer()?.groups ?? []);
  }

  /** Whether the choices and increases on screen are about the form as it is. */
  answerIsCurrent(): boolean {
    return this.choices.isCurrent();
  }

  /** The answer about the form as it is, asked for when the page does not have it. */
  async freshIncreases(): Promise<void> {
    await this.choices.fresh();
  }

  /** The page is gone: nothing more is asked, and no late answer lands. */
  stop(): void {
    this.choices.stop();
    this.hitPoints.stop();
  }

  /** The draft has what the server needs to read it (a race and a class at least). Reading the draft here makes
   * every signal it is built from a reason to ask again. */
  private draftReady(withIncreases = true): boolean {
    const { views } = this.host;
    views.formChanges();
    const ready = views.selectedRaceKey() !== '' && views.selectedClassKey() !== '';
    if (ready) {
      // The hit points add the increases' points. The choices are asked with the sheet without them and the picks
      // apart (`choicesInput`), so an answer that moves the points changes nothing they are asked with.
      (withIncreases ? this.host.build : this.host.buildForChoices)();
    }
    return ready;
  }
}
