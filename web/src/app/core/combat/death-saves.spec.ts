import { DeathSaveOutcome } from '../../../gen/meurpg/play/v1/combat_pb';
import { RollMode } from '../../../gen/meurpg/play/v1/combat_rolls_pb';
import { conditionName, conditionTags, CONDITIONS, listNames, sameKeys } from './conditions';
import { countsSentence, countText, marks, outcomeText, saveAnnouncement } from './death-saves';

const roll = (face: number) =>
  ({
    diceCount: 1,
    diceSides: 20,
    faces: [face],
    modifier: 0,
    total: face,
    physical: false,
  }) as never;

describe('the death saves (E6-13, RN-03)', () => {
  it('draws three marks of one kind', () => {
    expect(marks(1)).toEqual([true, false, false]);
    expect(countText(0)).toBe('0 de 3');
    expect(countsSentence(1, 1)).toBe('1 sucesso, 1 falha');
    expect(countsSentence(2, 0)).toBe('2 sucessos, 0 falhas');
  });

  it('announces each result', () => {
    expect(
      saveAnnouncement(
        { roll: roll(14), outcome: DeathSaveOutcome.SUCCESS, successes: 1, failures: 1 } as never,
        'Brisa',
      ),
    ).toBe('Teste contra a morte: 1d20 (14) = 14. Sucesso.');
    expect(
      saveAnnouncement({ roll: roll(20), outcome: DeathSaveOutcome.REVIVED } as never, 'Brisa'),
    ).toBe('Teste contra a morte: 1d20 (20) = 20. Brisa volta com 1 PV.');
    expect(
      saveAnnouncement(
        { roll: roll(1), outcome: DeathSaveOutcome.CRITICAL_FAILURE, failures: 3 } as never,
        'Brisa',
      ),
    ).toBe('Teste contra a morte: 1d20 (1) = 1. Falha: um 1 conta duas falhas. Três falhas.');
    expect(
      saveAnnouncement(
        { roll: roll(12), outcome: DeathSaveOutcome.SUCCESS, successes: 3, stable: true } as never,
        'Brisa',
      ),
    ).toContain('Estável: não rola mais.');
    expect(
      saveAnnouncement(
        { roll: roll(5), outcome: DeathSaveOutcome.FAILURE, failures: 3 } as never,
        'Brisa',
      ),
    ).toBe('Teste contra a morte: 1d20 (5) = 5. Falha. Três falhas.');
    expect(
      saveAnnouncement(
        { roll: roll(5), outcome: DeathSaveOutcome.FAILURE, failures: 2 } as never,
        'Brisa',
      ),
    ).toBe('Teste contra a morte: 1d20 (5) = 5. Falha.');
    expect(outcomeText(DeathSaveOutcome.FAILURE)).toBe('Falha');
  });

  it('says a natural 20 that only counts as a success gives no hit points', () => {
    const save = { roll: roll(20), outcome: DeathSaveOutcome.SUCCESS, successes: 1 };
    expect(saveAnnouncement(save as never, 'Brisa')).toBe(
      'Teste contra a morte: 1d20 (20) = 20. 20 natural: conta como 1 sucesso, sem recuperar PV.',
    );
    expect(saveAnnouncement({ ...save, successes: 3, stable: true } as never, 'Brisa')).toContain(
      'sem recuperar PV. Estável: não rola mais.',
    );
  });
});

describe('the conditions (E6-29)', () => {
  it('has the 15 of the SRD in alphabetical order, prone as "Derrubado" (question 43)', () => {
    expect(CONDITIONS).toHaveLength(15);
    expect(CONDITIONS.map((c) => c.name)).toEqual(
      [...CONDITIONS.map((c) => c.name)].sort((a, b) => a.localeCompare(b, 'pt')),
    );
    expect(conditionName('condition:prone')).toBe('Derrubado');
  });

  it('takes the tags from the names the server sends, then from the keys', () => {
    expect(
      conditionTags({ conditions: ['condition:prone'], conditionNamesPt: ['Derrubado'] }),
    ).toEqual(['Derrubado']);
    expect(conditionTags({ conditions: ['condition:poisoned'], conditionNamesPt: [] })).toEqual([
      'Envenenado',
    ]);
  });

  it('compares sets without order, and reads names aloud', () => {
    expect(sameKeys(['a', 'b'], ['b', 'a'])).toBe(true);
    expect(sameKeys(['a'], ['a', 'b'])).toBe(false);
    expect(listNames(['Cego', 'Surdo', 'Impedido'])).toBe('Cego, Surdo e Impedido');
    expect(listNames(['Cego'])).toBe('Cego');
  });
});

describe('the death save and an on_event hook (a failed save)', () => {
  it('says the hook stood the character up, and that no failure was added', () => {
    expect(
      saveAnnouncement(
        {
          roll: roll(4),
          outcome: DeathSaveOutcome.FAILURE,
          failures: 1,
          hook: { sourceNamePt: 'Reserva de Teste', healed: 6 },
        } as never,
        'Brisa',
      ),
    ).toBe(
      'Teste contra a morte: 1d20 (4) = 4. Falha, mas o traço Reserva de Teste entrou em ação: você volta com 6 PV. Nenhuma falha entra na conta.',
    );
  });

  it('keeps the failure words when the hook did not heal, and adds what it did', () => {
    expect(
      saveAnnouncement(
        {
          roll: roll(4),
          outcome: DeathSaveOutcome.FAILURE,
          failures: 1,
          hook: { sourceNamePt: 'Reserva de Teste', tempHpGained: 3 },
        } as never,
        'Brisa',
      ),
    ).toBe(
      'Teste contra a morte: 1d20 (4) = 4. Falha. O traço Reserva de Teste entrou em ação: ganha 3 PV temporários.',
    );
  });
});

describe('the death save of two d20', () => {
  const pair = (over: Record<string, unknown> = {}) =>
    ({
      diceCount: 2,
      diceSides: 20,
      faces: [17, 8],
      countedIndex: 1,
      modifier: 0,
      total: 8,
      physical: false,
      ...over,
    }) as never;
  const say = (roll: never, mode: RollMode, outcome = DeathSaveOutcome.FAILURE) =>
    saveAnnouncement({ roll, mode, outcome } as never, 'Brisa');

  it('reads both faces and the lower one with disadvantage, the higher one with advantage', () => {
    expect(say(pair(), RollMode.DISADVANTAGE)).toBe(
      'Teste contra a morte: 2d20 (17, 8), vale o menor: 8. Falha.',
    );
    expect(
      say(pair({ countedIndex: 0, total: 17 }), RollMode.ADVANTAGE, DeathSaveOutcome.SUCCESS),
    ).toBe('Teste contra a morte: 2d20 (17, 8), vale o maior: 17. Sucesso.');
  });

  it('writes the added die after the face that counts, and marks typed dice', () => {
    expect(say(pair({ modifier: 3, total: 11 }), RollMode.DISADVANTAGE)).toContain(
      '2d20 (17, 8), vale o menor: 8 + 3 = 11.',
    );
    expect(say(pair({ physical: true }), RollMode.DISADVANTAGE)).toBe(
      'Teste contra a morte: 2d20 (17, 8), vale o menor: 8 · dado físico. Falha.',
    );
  });

  it('says what a feature raised the counted die to, before the bonus and the total', () => {
    const raised = {
      faces: [5, 17],
      countedIndex: 0,
      treatedAs: 10,
      treatedAsSourceName: 'Olho Aguçado',
    };
    expect(
      say(pair({ ...raised, total: 10 }), RollMode.DISADVANTAGE, DeathSaveOutcome.SUCCESS),
    ).toBe(
      'Teste contra a morte: 2d20 (5, 17), vale o menor: 5 → 10 (Olho Aguçado) = 10. Sucesso.',
    );
    expect(say(pair({ ...raised, modifier: 3, total: 13 }), RollMode.DISADVANTAGE)).toContain(
      'vale o menor: 5 → 10 (Olho Aguçado) + 3 = 13.',
    );
    // The higher die counts and was not the one raised: nothing to say.
    expect(
      say(
        pair({ ...raised, countedIndex: 1, total: 17 }),
        RollMode.ADVANTAGE,
        DeathSaveOutcome.SUCCESS,
      ),
    ).toBe('Teste contra a morte: 2d20 (5, 17), vale o maior: 17. Sucesso.');
  });

  it('takes the natural 1 and the natural 20 from the outcome', () => {
    expect(
      say(
        pair({ faces: [1, 8], countedIndex: 0, total: 1 }),
        RollMode.DISADVANTAGE,
        DeathSaveOutcome.CRITICAL_FAILURE,
      ),
    ).toBe('Teste contra a morte: 2d20 (1, 8), vale o menor: 1. Falha: um 1 conta duas falhas.');
    expect(
      say(
        pair({ faces: [20, 8], countedIndex: 0, total: 20 }),
        RollMode.ADVANTAGE,
        DeathSaveOutcome.REVIVED,
      ),
    ).toBe('Teste contra a morte: 2d20 (20, 8), vale o maior: 20. Brisa volta com 1 PV.');
  });
});
