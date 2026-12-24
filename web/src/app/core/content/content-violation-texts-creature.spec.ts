import { violationText } from './content-violations';

// The paths and reasons of the entry's own numbers, backend/internal/rules/overlay_creature_numbers.go.
const CASES: [field: string, reason: string, text: string][] = [
  [
    'table_creature.ability_scores.strength',
    'bad_value',
    'Cada valor de habilidade vai de 1 a 30 (0 é o da base).',
  ],
  [
    'table_creature.speeds.walk_ft',
    'bad_value',
    'Cada deslocamento vai de 0 a 180 m (vazio é o da base).',
  ],
  ['table_creature.size', 'bad_value', 'Escolha um tamanho da lista, ou deixe o da base.'],
  [
    'table_creature.text_actions',
    'limit',
    'No máximo 8 ações em texto. Remova uma para pôr outra.',
  ],
  ['table_creature.text_actions[1].name_pt', 'bad_name', 'O nome tem de 1 a 80 letras.'],
  [
    'table_creature.text_actions[0].text_pt',
    'bad_text',
    'O texto da ação tem de 1 a 4.000 letras.',
  ],
  [
    'table_creature.mending_dice',
    'bad_value',
    'Consertar devolve de 1 a 20 dados (d4, d6, d8, d10, d12, d20 ou d100), sem bônus, como 2d6.',
  ],
];

describe("the sentence of a refusal at a table creature's own numbers", () => {
  it.each(CASES)('%s (%s)', (field, reason, text) => {
    expect(violationText({ field, reason }, { aOne: 'uma criatura' })).toBe(text);
  });
});
