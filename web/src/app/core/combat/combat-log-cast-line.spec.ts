import { create } from '@bufbuild/protobuf';

import {
  CombatLogEntrySchema,
  CombatLogKind,
  CombatLogSpellSchema,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { logLine } from './combat-log';

const failedCast = (failedWhyPt: string) =>
  create(CombatLogEntrySchema, {
    id: 'x',
    kind: CombatLogKind.SPELL_CAST,
    actorLabel: 'Pensantus',
    keyNamePt: 'Passo Nebuloso',
    spell: create(CombatLogSpellSchema, { failed: true, failedWhyPt }),
  });

const text = (failedWhyPt: string) =>
  logLine(failedCast(failedWhyPt), '', { master: !!failedWhyPt, players: new Set() })?.text;

describe('the log line of a cast that failed', () => {
  it('says the spell failed', () => {
    expect(text('')).toBe(' conjura Passo Nebuloso. A magia falhou.');
  });

  it('adds the cause the server sends', () => {
    expect(text('Havia uma parede no espaço escolhido.')).toBe(
      ' conjura Passo Nebuloso. A magia falhou. Havia uma parede no espaço escolhido.',
    );
  });
});
