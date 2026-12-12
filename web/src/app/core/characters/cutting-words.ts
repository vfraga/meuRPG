import { Injectable, inject } from '@angular/core';
import { createClient } from '@connectrpc/connect';

import { CharacterService, CuttingWordsAsk } from '../../../gen/meurpg/characters/v1/characters_pb';
import { CONNECT_TRANSPORT } from '../connect/transport';

/** The name of the feature, as the glossary has it. */
export const CUTTING_WORDS_NAME = 'Palavras de Interrupção';

/** The label of the allies switch (menu, sheet, editor). */
export const ALLIES_SWITCH = 'Também nas jogadas de aliados';

/** The refusal of the allies switch (combat sheet and editor): what was not saved and the value the switch went back to. */
export function alliesRefusal(before: boolean): string {
  return `Não deu para salvar. O servidor não respondeu, e ${alliesBack(before)}. Tente de novo.`;
}

/** The part of the refusal that names the allies switch and its value. */
export function alliesBack(before: boolean): string {
  return `"${ALLIES_SWITCH}" voltou a ${before ? 'ligado' : 'desligado'}`;
}

/** The three values of "Perguntar": its label (menu, sheet, editor) and the row's sentence. */
export interface CuttingWordsAskOption {
  readonly value: CuttingWordsAsk;
  readonly label: string;
  readonly sentence: string;
}

export const CUTTING_WORDS_ASKS: readonly CuttingWordsAskOption[] = [
  {
    value: CuttingWordsAsk.ALL,
    label: 'Em ataques, testes e dano',
    sentence: 'Pergunta em ataques, testes e dano',
  },
  {
    value: CuttingWordsAsk.ONLY_ATTACKS,
    label: 'Só em ataques',
    sentence: 'Pergunta só em ataques',
  },
  { value: CuttingWordsAsk.NEVER, label: 'Nunca', sentence: 'Não pergunta' },
];

/** The value the server reads for the unspecified one. */
export function effectiveAsk(ask: CuttingWordsAsk): CuttingWordsAsk {
  return ask === CuttingWordsAsk.UNSPECIFIED ? CuttingWordsAsk.ONLY_ATTACKS : ask;
}

function optionOf(ask: CuttingWordsAsk): CuttingWordsAskOption {
  const value = effectiveAsk(ask);
  return CUTTING_WORDS_ASKS.find((o) => o.value === value) ?? CUTTING_WORDS_ASKS[1];
}

/** The label of a "Perguntar" value: "Só em ataques". */
export function askLabel(ask: CuttingWordsAsk): string {
  return optionOf(ask).label;
}

/** The row's sentence: "Pergunta só em ataques · aliados também"; "Não pergunta" never takes the allies. */
export function cuttingWordsSentence(ask: CuttingWordsAsk, allies: boolean): string {
  const base = optionOf(ask).sentence;
  return allies && effectiveAsk(ask) !== CuttingWordsAsk.NEVER ? `${base} · aliados também` : base;
}

/** The line of the master's row: "Palavras de Interrupção: pergunta só em ataques · aliados também". */
export function cuttingWordsLine(ask: CuttingWordsAsk, allies: boolean): string {
  const s = cuttingWordsSentence(ask, allies);
  return `${CUTTING_WORDS_NAME}: ${s.charAt(0).toLowerCase()}${s.slice(1)}`;
}

/** What the visually hidden status says when the master changed the setting. */
export function masterChangedNote(ask: CuttingWordsAsk, allies: boolean): string {
  return `O mestre mudou ${cuttingWordsLine(ask, allies).replace(' · ', ', ')}.`;
}

/** Why the settings do not change: the bard is dead (the control and the master's row say it the same way). */
export function cuttingWordsDeadReason(label: string): string {
  return `${label} morreu: os ajustes não mudam.`;
}

/** The two settings a call changes: only what changed is set. */
export interface CuttingWordsChange {
  readonly ask?: CuttingWordsAsk;
  readonly allies?: boolean;
}

/** `SetCuttingWords`: the bard's owner or the master changes "Perguntar" and the allies switch. `providedIn: 'root'`;
 * tests replace it with `{ provide: CuttingWordsClient, useValue }`. */
@Injectable({ providedIn: 'root' })
export class CuttingWordsClient {
  private readonly characters = createClient(CharacterService, inject(CONNECT_TRANSPORT));

  /** Sends only the settings the change names; a refusal is a `ConnectError`. Resolves with the sheet's new revision. */
  async change(
    campaignId: string,
    characterId: string,
    change: CuttingWordsChange,
  ): Promise<number> {
    const res = await this.characters.setCuttingWords({
      campaignId,
      characterId,
      ...(change.ask !== undefined ? { ask: change.ask } : {}),
      ...(change.allies !== undefined ? { allies: change.allies } : {}),
    });
    return res.revision;
  }

  /** `change`, for a caller that has no use for the revision. */
  async set(campaignId: string, characterId: string, change: CuttingWordsChange): Promise<void> {
    await this.change(campaignId, characterId, change);
  }
}
