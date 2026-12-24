import { Directive, type InputSignal } from '@angular/core';

import type { Encounter, ReactionWindow } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { autoPassText, rollingText } from '../../../../core/combat/reaction-autopass';
import { zoneCasterLabel } from '../../../../core/effects/zone-save';
import type { RollField } from '../../../../shared/multi-roll/multi-roll';
import {
  bonusWord,
  concentrationBonus,
  concentrationDice,
  concentrationMasterText,
  concentrationMode,
  concentrationModeLine,
  concentrationRule,
  concentrationTitle,
  effectSaveAbility,
  effectSaveBonus,
  effectSaveByRule,
  effectSaveMode,
  effectSavePairHint,
  effectSaveRule,
  effectSaveSkippable,
  effectSaveText,
  effectSaveTitle,
  effectSaveWho,
  zoneIdOf,
  rebukeAggressor,
  rebukeBonus,
  rebukeModifier,
  rebukeText,
  rebukeTitle,
} from './reaction-queue-text';

/** What the cards of the master's queue say (`reaction-queue-text.ts`), under the names its template reads. */
@Directive()
export abstract class ReactionQueueWords {
  abstract readonly encounter: InputSignal<Encounter>;

  protected readonly autoText = autoPassText;
  protected readonly rollingText = rollingText;

  /** The two d20 of an effect save with advantage or disadvantage, in the order they are rolled. */
  protected readonly pair: readonly RollField[] = [
    { key: 'd20-1', label: 'Primeiro d20', min: 1, max: 20 },
    { key: 'd20-2', label: 'Segundo d20', min: 1, max: 20 },
  ];

  // What the cards say (`reaction-queue-text.ts`), under the names the template reads.
  protected readonly effectSaveMode = effectSaveMode;
  protected readonly effectSavePairHint = effectSavePairHint;
  protected readonly effectSaveAbility = effectSaveAbility;
  protected effectSaveTitle(w: ReactionWindow): string {
    return effectSaveTitle(w, zoneCasterLabel(this.encounter(), zoneIdOf(w)));
  }
  protected readonly effectSaveText = effectSaveText;
  protected readonly effectSaveRule = effectSaveRule;
  protected readonly effectSaveWho = effectSaveWho;
  protected readonly effectSaveBonus = effectSaveBonus;
  protected readonly effectSaveByRule = effectSaveByRule;
  protected readonly effectSaveSkippable = effectSaveSkippable;
  protected readonly rebukeTitle = rebukeTitle;
  protected readonly rebukeAggressor = rebukeAggressor;
  protected readonly rebukeText = rebukeText;
  protected readonly rebukeBonus = rebukeBonus;
  protected readonly rebukeModifier = rebukeModifier;
  protected readonly concentrationTitle = concentrationTitle;
  protected readonly concentrationMasterText = concentrationMasterText;
  protected readonly concentrationRule = concentrationRule;
  protected readonly concentrationMode = concentrationMode;
  protected readonly concentrationDice = concentrationDice;
  protected readonly concentrationModeLine = concentrationModeLine;
  protected readonly concentrationBonus = concentrationBonus;
  protected readonly bonusWord = bonusWord;
}
