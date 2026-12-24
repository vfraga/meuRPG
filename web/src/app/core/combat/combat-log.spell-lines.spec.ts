import { create, type MessageInitShape } from '@bufbuild/protobuf';

import {
  AttackOutcome,
  CombatLogEntrySchema,
  CombatLogKind,
  DeathSaveOutcome,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { attackSpellLines } from './attack-spell-lines';
import { logLine } from './combat-log';
import type { LogContext } from './combat-log-types';
import { spellNotes } from './spell-notes';

const master: LogContext = { master: true, players: new Set(['Brisa']) };
const player: LogContext = { master: false, players: new Set(['Brisa']) };
const plain = (s?: string) => s?.replace(/\u00a0/g, ' ');
const line = (entry: MessageInitShape<typeof CombatLogEntrySchema>, ctx: LogContext) =>
  logLine(create(CombatLogEntrySchema, { id: 'e', actorLabel: 'Brisa', ...entry }), '', ctx)!;

describe('the log line of a spell attack', () => {
  it.each([AttackOutcome.HIT, AttackOutcome.MISS])(
    'has the lines of the attack for every reader (outcome %s)',
    (outcome) => {
      const entry = {
        kind: CombatLogKind.ATTACK,
        key: 'spell:chill-touch',
        targetLabel: 'Zumbi 1',
        outcome,
      };
      for (const ctx of [master, player]) {
        expect(line(entry, ctx).notes).toEqual(attackSpellLines('spell:chill-touch'));
      }
    },
  );

  it('adds nothing to a weapon attack', () => {
    const entry = { kind: CombatLogKind.ATTACK, key: 'attack:longsword', targetLabel: 'Zumbi 1' };
    expect(line(entry, master).notes).toEqual([]);
  });
});

describe('the log line of a cast', () => {
  const cast = { kind: CombatLogKind.SPELL_CAST, key: 'spell:slow', keyNamePt: 'Lentidão' };

  it('has the notes of the spell under it for the master', () => {
    expect(line(cast, master).notes).toEqual(spellNotes('spell:slow'));
  });

  it('keeps the text and the shape for a player', () => {
    const forPlayer = line(cast, player);
    expect(forPlayer.notes).toBeUndefined();
    expect(forPlayer.text).toBe(line(cast, master).text);
  });
});

describe('the log line of a death save', () => {
  const save = (outcome: DeathSaveOutcome, face: number) => ({
    kind: CombatLogKind.DEATH_SAVE,
    deathSave: {
      outcome,
      successes: 1,
      roll: { diceCount: 1, diceSides: 20, faces: [face], total: face },
    },
  });

  it('says a natural 20 that counts as a success, without a reason', () => {
    expect(plain(line(save(DeathSaveOutcome.SUCCESS, 20), player).text)).toBe(
      ' rola o teste contra a morte: 1d20 (20) = 20, 20 natural: conta como 1 sucesso, sem recuperar PV (1 sucesso, 0 falhas)',
    );
  });

  it('keeps the word of the other results', () => {
    expect(plain(line(save(DeathSaveOutcome.SUCCESS, 14), player).text)).toContain('= 14, sucesso');
    expect(plain(line(save(DeathSaveOutcome.REVIVED, 20), player).text)).toContain(
      'volta com 1 PV',
    );
  });
});
