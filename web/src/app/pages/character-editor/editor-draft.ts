import { computed, signal, untracked } from '@angular/core';
import { toSignal } from '@angular/core/rxjs-interop';

import { isFullSheetKind } from '../../core/characters/characters.types';
import { increasePoints } from '../../shared/ability-increases/increase-picks';
import type { ChoiceGroup } from '../../../gen/meurpg/characters/v1/characters_pb';
import type { CharacterFormValue } from './character-editor.types';
import type { EditorCatalog } from './editor-catalog';
import {
  type EditorField,
  type EditorStepKey,
  describeBonusesInUse,
  describeItemScoresInUse,
  mayHoldItemPart,
  describeInvalidFields,
} from './editor-labels';
import type { EditorCore } from './editor-core';
import { buildFullValue, classProblemsOf, invalidFullFieldsOf, rollProblemsOf } from './full-draft';
import { invalidBasicFields } from './npc-short-form/basic-form';
import { keepAvailable } from './spell-views';

const inUseLine = (inUse: string): string => (inUse ? `Em uso: ${inUse}.` : 'Nenhum em uso.');

/** What `EditorDraft` reads from the page. */
export interface EditorDraftHost extends EditorCore {
  readonly catalog: EditorCatalog;
  /** The server's newest answer about the draft, which says the points each increase asks. */
  readonly choiceGroupsNow: () => readonly ChoiceGroup[];
}

/** What the page holds, as values: compared with the same taken when it finished loading, it says whether the person typed. */
type Snapshot = Readonly<Record<string, unknown>>;

const sorted = (set: Iterable<string>): string[] => [...set].sort();

/** The rolls up to the last one typed: a field typed and emptied again leaves a 0 behind it. */
const rolled = (rolls: readonly number[]): readonly number[] => {
  let end = rolls.length;
  while (end > 0 && !rolls[end - 1]) {
    end--;
  }
  return rolls.slice(0, end);
};

/**
 * The draft on the page and what is wrong with it: the full sheet the form, the picks and the lists add up to,
 * the problems that have no control of their own (the class blocks, the rolls, the placing of the scores), the
 * fields a save tried and found invalid, and the summary above the buttons. A plain class the editor builds.
 */
export class EditorDraft {
  /** "Rolar 4d6" or "Conjunto padrão" with results still to place: saving
   * waits, so a half-placed roll never turns into six default 10s. */
  readonly abilitiesIncomplete = signal(false);
  /** What the table's way of making scores still lacks, in words ("role as habilidades"), `''` when it is complete. */
  readonly abilitiesProblem = signal('');
  /** Set by a submit with an invalid field: from then on, the notice above
   * the buttons lists what is still wrong, and the steps that have it are
   * marked, until everything is fixed. */
  readonly showErrors = signal(false);
  /** Physical dice typed and not yet kept by the server: they are in no control of the form. */
  readonly diceTyped = signal(false);
  private readonly baseline = signal<Snapshot | null>(null);
  private readonly fullFormValue;
  private readonly basicFormValue;

  /** What the class blocks still lack, in words ("Classe 2", "o nível total vai até 20"): not controls of the
   * form, so the page adds them to the invalid fields while they stand. */
  readonly classProblems = computed<string[]>(() =>
    classProblemsOf(this.host.picks.extraClasses(), this.host.catalog.totalLevelProblem()),
  );

  /** With "Rolado", the levels whose roll is empty or does not fit that level's die: the form keeps no control for
   * them, so the page adds them to the invalid fields while they stand. */
  readonly rollProblems = computed<string[]>(() => {
    const c = this.host.catalog;
    return rollProblemsOf(
      c.selectedHitPointsMethod() === 'rolled',
      c.hitDie(),
      c.rollsNeeded(),
      c.levelDice(),
      this.host.picks.hitPointsRolls(),
    );
  });

  private readonly invalidFullFields = computed(() => {
    this.fullFormValue();
    return this.showErrors() ? this.currentInvalidFullFields() : [];
  });
  private readonly invalidBasicFields = computed(() => {
    this.basicFormValue();
    return this.showErrors() ? invalidBasicFields(this.host.basicForm) : [];
  });
  /** "Básico: Nome do personagem, Raça. Habilidades: Força." — or `''` when
   * nothing needs fixing (or no submit was tried yet). */
  readonly invalidSummary = computed(() => {
    const s = this.host.state();
    if (s.status !== 'ready') {
      return '';
    }
    return describeInvalidFields(
      isFullSheetKind(s.kind) ? this.invalidFullFields() : this.invalidBasicFields(),
    );
  });
  private readonly stepsWithErrors = computed(
    () => new Set(this.invalidFullFields().map((field) => field.step)),
  );
  /** The third line of a closed fold, "Em uso: Constituição +1." or "Nenhum em uso.", so it says what it holds. */
  readonly bonusesState = computed(() =>
    inUseLine(describeBonusesInUse(this.host.catalog.bonusesValue())),
  );
  /** The same for "Valor com item": "Em uso: Força 19.". */
  readonly itemScoresState = computed(() =>
    inUseLine(describeItemScoresInUse(this.host.catalog.itemScoresValue())),
  );
  /** The muted line at the end of "Bônus manuais". */
  readonly mayHoldItemPart = computed(() =>
    mayHoldItemPart(this.host.catalog.bonusesValue(), this.host.catalog.itemScoresValue()),
  );

  /** Whether the page differs from what it loaded, or from the empty form: typed back is no difference. */
  readonly unsaved = computed(() => {
    const baseline = this.baseline();
    if (baseline === null) {
      return false;
    }
    this.fullFormValue();
    this.basicFormValue();
    return JSON.stringify(this.snapshot()) !== JSON.stringify(baseline);
  });

  constructor(private readonly host: EditorDraftHost) {
    this.fullFormValue = toSignal(host.fullForm.valueChanges);
    this.basicFormValue = toSignal(host.basicForm.valueChanges);
  }

  /** The page finished loading, or was saved: what it holds now is not typing. */
  markLoaded(): void {
    this.baseline.set(this.snapshot());
  }

  /** Another sheet is being read: there is nothing to compare with. */
  forget(): void {
    this.baseline.set(null);
    this.diceTyped.set(false);
  }

  /** A write of the page's own (not the person's): a page that was as loaded stays so. */
  keepClean(write: () => void): void {
    const clean = !untracked(this.unsaved);
    write();
    if (clean && untracked(this.baseline) !== null) {
      this.markLoaded();
    }
  }

  /** The table's way of making scores filled the six of them in when its step first opened: that is not typing. */
  absorbAbilities(): void {
    const { abilities } = this.host.fullForm.getRawValue();
    this.baseline.update((b) =>
      b === null ? null : { ...b, form: { ...(b['form'] as object), abilities } },
    );
  }

  private snapshot(): Snapshot {
    const s = this.host.state();
    if (s.status === 'ready' && !isFullSheetKind(s.kind)) {
      return { form: this.host.basicForm.getRawValue() };
    }
    const { picks, spellPicks } = this.host;
    const form = this.host.fullForm.getRawValue();
    return {
      form: { ...form, weaponKeys: sorted(form.weaponKeys ?? []) },
      skills: sorted(picks.selectedSkills()),
      backgroundSkills: sorted(picks.customBackgroundSkills()),
      backgroundProficiencies: sorted(picks.customBackgroundProficiencies()),
      extraClasses: picks.extraClasses(),
      expertise: sorted(picks.expertiseSkills()),
      rolls: rolled(picks.hitPointsRolls()),
      choices: sorted(picks.featureChoiceKeys()),
      increases: [...picks.increasePicks().values()]
        .map((pick) => [pick.choiceKey, ...[...pick.options].sort()])
        .sort(),
      choiceText: Object.entries(picks.featureChoiceText())
        .filter(([, text]) => text !== '')
        .sort(),
      feats: sorted(picks.featKeys()),
      featSlots: Object.entries(picks.featSlots()).sort(),
      cantrips: sorted(spellPicks.cantrips()),
      known: sorted(spellPicks.known()),
      prepared: sorted(spellPicks.prepared()),
      diceTyped: this.diceTyped(),
    };
  }

  stepHasError(step: EditorStepKey): boolean {
    return this.stepsWithErrors().has(step);
  }

  /** Only the selected keys that are still in the (class-filtered) catalog
   * list — see `build`'s comment. */
  intersectWithAvailable(
    selected: ReadonlySet<string>,
    available: readonly { readonly key: string }[],
  ): string[] {
    return keepAvailable(selected, available, this.host.catalog.catalog()?.spells ?? []);
  }

  /** What the person entered, as text, whatever the lists offer: the form and the raw picks (no list is read). */
  personInput(): string {
    const { picks, spellPicks } = this.host;
    const sorted = (set: ReadonlySet<string>) => [...set].sort();
    return JSON.stringify([
      this.host.fullForm.getRawValue(),
      sorted(picks.selectedSkills()),
      sorted(picks.customBackgroundSkills()),
      picks.customBackgroundProficiencies(),
      picks.extraClasses(),
      sorted(picks.expertiseSkills()),
      picks.hitPointsRolls(),
      picks.featureChoiceKeys(),
      picks.featureChoiceText(),
      [...picks.increasePicks()],
      picks.featKeys(),
      picks.featSlots(),
      sorted(spellPicks.cantrips()),
      sorted(spellPicks.known()),
      sorted(spellPicks.prepared()),
    ]);
  }

  /** The sheet the draft stands for; `withIncreases: false` leaves the picked increases out of the manual bonuses
   * (the server is asked about them apart). */
  build(withIncreases = true): CharacterFormValue {
    const { catalog, picks, spellPicks } = this.host;
    const form = this.host.fullForm.getRawValue();
    if (withIncreases) {
      const points = increasePoints(picks.increasePicks(), this.host.choiceGroupsNow());
      const bonuses = { ...form.extraAbilityBonuses };
      for (const key of Object.keys(points) as (keyof typeof points)[]) {
        bonuses[key] += points[key];
      }
      form.extraAbilityBonuses = bonuses;
    }
    return buildFullValue({
      form,
      customBackgroundSkills: picks.customBackgroundSkills(),
      customBackgroundProficiencies: picks.customBackgroundProficiencies(),
      extraClasses: picks.extraClasses(),
      chosenSkills: catalog.chosenSkills(),
      expertiseSkills: picks.expertiseSkills(),
      hitPointsRolls: picks.hitPointsRolls(),
      rollsNeeded: catalog.rollsNeeded(),
      isCaster: catalog.isCaster(),
      cantrips: this.intersectWithAvailable(spellPicks.cantrips(), catalog.availableCantrips()),
      spellsKnown: this.intersectWithAvailable(spellPicks.known(), catalog.availableSpells()),
      spellsPrepared: this.intersectWithAvailable(spellPicks.prepared(), catalog.availableSpells()),
      featureChoiceKeys: picks.featureChoiceKeys(),
      featureChoiceText: picks.featureChoiceText(),
      feats: catalog.master() ? { keys: picks.featKeys(), slots: picks.featSlots() } : null,
    });
  }

  /** The full sheet's invalid fields right now, plus the placing that is not finished (it has no control of its
   * own: see `abilitiesIncomplete`). */
  currentInvalidFullFields(): EditorField[] {
    return invalidFullFieldsOf(this.host.fullForm, this.classProblems(), this.rollProblems(), {
      incomplete: this.abilitiesIncomplete(),
      problem: this.abilitiesProblem(),
    });
  }

  /** The form of the kind being saved is invalid, or what the full sheet keeps outside its controls is unfinished. */
  hasProblems(isBasic: boolean): boolean {
    if (isBasic) {
      return this.host.basicForm.invalid;
    }
    return (
      this.host.fullForm.invalid ||
      this.abilitiesIncomplete() ||
      this.classProblems().length > 0 ||
      this.rollProblems().length > 0
    );
  }
}
