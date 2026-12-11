import { CuttingWordsAsk } from '../../../gen/meurpg/characters/v1/characters_pb';
import { askLabel } from '../../core/characters/cutting-words';
import type { CuttingWordsAskKey } from './character-editor.types';

/** The bard's "Perguntar" choices for Palavras de Interrupção: the labels are the combat's own (`askLabel`). */
export const CUTTING_WORDS_OPTIONS: readonly {
  readonly value: CuttingWordsAskKey;
  readonly label: string;
}[] = [
  { value: 'all', label: askLabel(CuttingWordsAsk.ALL) },
  { value: 'only-attacks', label: askLabel(CuttingWordsAsk.ONLY_ATTACKS) },
  { value: 'never', label: askLabel(CuttingWordsAsk.NEVER) },
];
