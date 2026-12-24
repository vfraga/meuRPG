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

describe("the master's line of a cast that may lay a zone", () => {
  const notes = (zoneLaid: boolean, master: boolean, failed = false) =>
    logLine(
      create(CombatLogEntrySchema, {
        id: 'x',
        kind: CombatLogKind.SPELL_CAST,
        key: 'spell:web',
        keyNamePt: 'Teia',
        spell: create(CombatLogSpellSchema, { zoneLaid, failed }),
      }),
      '',
      { master, players: new Set() },
    )?.notes;

  it('has the call when the cast laid no zone, and leaves it to the zone card when it did', () => {
    expect(notes(false, true)?.[0]).toContain('teia exposto ao fogo');
    expect(notes(true, true)).toBeUndefined();
    expect(notes(false, true, true)).toBeUndefined();
    expect(notes(false, false)).toBeUndefined();
  });
});
