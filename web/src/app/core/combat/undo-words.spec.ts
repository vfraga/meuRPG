import { create } from '@bufbuild/protobuf';

import {
  AttackOutcome,
  CombatLogDamageSchema,
  CombatLogEffectChange,
  CombatLogEffectSchema,
  CombatLogEntrySchema,
  CombatLogKind,
  CombatLogResourceSchema,
  CombatLogSpellSchema,
  CombatLogSpellTargetSchema,
  PendingDamageStatus,
  SaveResultSchema,
  TrapFiringSchema,
  UndoStepKind,
  UndoStepSchema,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { undoWords, type UndoWho } from './undo-words';

const who = new Map<string, UndoWho>([
  ['t', { name: 'Toren', player: true }],
  ['b', { name: 'Brisa', player: true }],
  ['p', { name: 'Pensantus', player: true }],
  ['g1', { name: 'Goblin 1', player: false }],
  ['a', { name: 'Aranha', player: false }],
]);

type Step = Parameters<typeof create<typeof UndoStepSchema>>[1];
type Entry = Parameters<typeof create<typeof CombatLogEntrySchema>>[1];

const words = (step: Step | null, entry: Entry | null, turnIds: string[] = []) =>
  undoWords(
    step ? create(UndoStepSchema, step) : undefined,
    entry ? create(CombatLogEntrySchema, entry) : null,
    who,
    turnIds,
  );

const attack = (actorId: string, actorLabel: string, more: Entry = {}): Entry => ({
  kind: CombatLogKind.ATTACK,
  actorId,
  actorLabel,
  targetId: 't',
  targetLabel: 'Toren',
  outcome: AttackOutcome.HIT,
  ...more,
});
const spell = (targets: Parameters<typeof create<typeof CombatLogSpellSchema>>[1] = {}): Entry => ({
  kind: CombatLogKind.SPELL_CAST,
  actorId: 'p',
  actorLabel: 'Pensantus',
  keyNamePt: 'Bola de Fogo',
  spell: create(CombatLogSpellSchema, targets),
});
const save = () => create(SaveResultSchema, {});
const damaged = (over: { outcome?: AttackOutcome; save?: ReturnType<typeof save> } = {}) => ({
  targets: [
    create(CombatLogSpellTargetSchema, {
      targetId: 't',
      damage: create(CombatLogDamageSchema, { status: PendingDamageStatus.ROLLED }),
      ...over,
    }),
  ],
});
const step = (kind: UndoStepKind, more: Step = {}): Step => ({
  kind,
  actorCombatantId: 'g1',
  targetCombatantId: 't',
  amount: 5,
  ...more,
});

describe('undoWords: the attack', () => {
  it('names a miss and leaves no second line', () => {
    expect(words(null, attack('g1', 'Goblin 1', { outcome: AttackOutcome.MISS }))).toEqual({
      what: 'o ataque do Goblin 1 ao Toren (errou)',
      stays: '',
    });
  });

  it('says nothing of a hit stays, whatever the damage', () => {
    for (const outcome of [AttackOutcome.HIT, AttackOutcome.CRITICAL_HIT]) {
      const damage = create(CombatLogDamageSchema, {
        status: PendingDamageStatus.APPLIED,
        amount: 5,
      });
      expect(words(null, attack('g1', 'Goblin 1', { outcome, damage }))).toEqual({
        what: 'o ataque do Goblin 1 ao Toren',
        stays: 'Não fica nada deste ataque.',
      });
    }
  });
});

describe('undoWords: the damage steps', () => {
  const entry = attack('g1', 'Goblin 1');
  const both = 'Ficam o ataque do Goblin 1 e o dano rolado.';

  it('names the damage the master applied', () => {
    expect(words(step(UndoStepKind.DAMAGE_APPLIED), entry)).toEqual({
      what: 'o dano de 5 aplicado em Toren',
      stays: both,
    });
  });

  it('names a roll that waits for the master', () => {
    expect(words(step(UndoStepKind.DAMAGE_ROLLED), entry)).toEqual({
      what: 'a rolagem do dano de 5 em Toren',
      stays: 'Fica o ataque do Goblin 1, que acertou.',
    });
  });

  it('names a roll that landed at once, on a creature with its article', () => {
    expect(
      words(
        step(UndoStepKind.DAMAGE_ROLLED, {
          actorCombatantId: 't',
          targetCombatantId: 'g1',
          amount: 13,
          appliedAtOnce: true,
        }),
        attack('t', 'Toren', { targetId: 'g1', targetLabel: 'Goblin 1' }),
      ),
    ).toEqual({ what: 'o dano de 13 no Goblin 1', stays: 'Fica o ataque do Toren, que acertou.' });
    expect(
      words(
        step(UndoStepKind.DAMAGE_ROLLED, { targetCombatantId: 'a', appliedAtOnce: true }),
        entry,
      ).what,
    ).toBe('o dano de 5 na Aranha');
  });

  it('names "Não aplicar"', () => {
    expect(words(step(UndoStepKind.DAMAGE_DISCARDED), entry)).toEqual({
      what: 'o descarte do dano de 5 em Toren',
      stays: both,
    });
  });

  it('names only the hit when the damage dropped was never rolled', () => {
    const dropped = step(UndoStepKind.DAMAGE_DISCARDED, {
      targetCombatantId: 'g1',
      amount: 0,
      notRolled: true,
    });
    expect(
      words(dropped, attack('t', 'Toren', { targetId: 'g1', targetLabel: 'Goblin 1' })),
    ).toEqual({
      what: 'o descarte do dano no Goblin 1',
      stays: 'Fica o ataque do Toren, que acertou.',
    });
    expect(words(dropped, spell(damaged())).stays).toBe('Fica a magia do Pensantus.');
  });

  it('calls a cure dropped a cure, with its number only when it was rolled', () => {
    const cure = { heal: true, targetCombatantId: 'b' };
    expect(
      words(step(UndoStepKind.DAMAGE_DISCARDED, { ...cure, amount: 8 }), spell(damaged())),
    ).toEqual({ what: 'o descarte da cura de 8 em Brisa', stays: 'Fica a magia do Pensantus.' });
    expect(
      words(
        step(UndoStepKind.DAMAGE_DISCARDED, { ...cure, amount: 0, notRolled: true }),
        spell(damaged()),
      ),
    ).toEqual({ what: 'o descarte da cura em Brisa', stays: 'Fica a magia do Pensantus.' });
  });

  it('writes the 0 of a damage that was rolled, and no host with no name', () => {
    expect(words(step(UndoStepKind.DAMAGE_APPLIED, { amount: 0 }), null).what).toBe(
      'o dano de 0 aplicado em Toren',
    );
    expect(words(step(UndoStepKind.DAMAGE_ROLLED), attack('', '')).stays).toBe('');
    expect(
      words(step(UndoStepKind.LEGENDARY_SAVE_ANSWERED), { ...spell(), actorLabel: '' }).stays,
    ).toBe('');
  });
});

describe('undoWords: a spell, a trap, an area, a reaction', () => {
  it('keeps the magic in the second line', () => {
    expect(words(step(UndoStepKind.DAMAGE_APPLIED), spell(damaged())).stays).toBe(
      'Ficam a magia do Pensantus e o dano rolado.',
    );
    expect(
      words(step(UndoStepKind.DAMAGE_ROLLED), spell(damaged({ outcome: AttackOutcome.HIT }))).stays,
    ).toBe('Fica a magia do Pensantus, que acertou.');
    expect(words(step(UndoStepKind.DAMAGE_ROLLED), spell(damaged({ save: save() }))).stays).toBe(
      'Fica a magia do Pensantus.',
    );
  });

  it('names one roll for several by the spell, with the saves it asked', () => {
    const one = step(UndoStepKind.DAMAGE_ROLLED, { targetCombatantId: '', amount: 28 });
    expect(words(one, spell(damaged({ save: save() })))).toEqual({
      what: 'a rolagem do dano de 28 da Bola de Fogo',
      stays: 'Fica a magia do Pensantus, com os testes de resistência.',
    });
    expect(words(one, spell(damaged())).stays).toBe('Fica a magia do Pensantus.');
  });

  it('names a heal', () => {
    expect(
      words(step(UndoStepKind.DAMAGE_ROLLED, { heal: true, amount: 8 }), spell(damaged())),
    ).toEqual({ what: 'a cura de 8 em Toren', stays: 'Fica a magia do Pensantus.' });
  });

  it('names the whole cast, and says when nothing of it stays', () => {
    expect(words(null, spell(damaged()))).toEqual({
      what: 'a magia Bola de Fogo do Pensantus',
      stays: 'Não fica nada desta magia.',
    });
    expect(words(null, spell()).stays).toBe('');
  });

  it('keeps the trap, the area and the reaction', () => {
    const trap: Entry = {
      kind: CombatLogKind.TRAP_TRIGGERED,
      trap: create(TrapFiringSchema, { name: 'Fosso' }),
    };
    const area: Entry = {
      kind: CombatLogKind.EFFECT,
      effect: create(CombatLogEffectSchema, { sourceNamePt: 'Nuvem de Adagas' }),
    };
    const rebuke: Entry = { kind: CombatLogKind.REACTION, actorId: 'g1', actorLabel: 'Goblin 1' };
    expect(words(step(UndoStepKind.DAMAGE_APPLIED), trap).stays).toBe(
      'Fica a armadilha disparada.',
    );
    expect(words(step(UndoStepKind.DAMAGE_APPLIED), area).stays).toBe('Fica a área.');
    expect(words(step(UndoStepKind.DAMAGE_ROLLED), rebuke).stays).toBe(
      'Fica a reação do Goblin 1.',
    );
    expect(
      words(step(UndoStepKind.DAMAGE_ROLLED, { targetCombatantId: '', amount: 9 }), area).what,
    ).toBe('a rolagem do dano de 9 da Nuvem de Adagas');
  });

  it('names the answer about Legendary Resistance', () => {
    expect(words(step(UndoStepKind.LEGENDARY_SAVE_ANSWERED), spell(damaged()))).toEqual({
      what: 'a resposta sobre a Resistência Lendária',
      stays: 'Fica a magia do Pensantus, e a pergunta volta.',
    });
  });
});

describe('undoWords: the answers and the other steps', () => {
  const entry = attack('g1', 'Goblin 1');

  it('names a question let pass', () => {
    expect(words(step(UndoStepKind.REACTION_DECLINED, { actorCombatantId: 'b' }), entry)).toEqual({
      what: 'o "Deixar passar" de Brisa',
      stays: 'A pergunta volta para Brisa.',
    });
    expect(words(step(UndoStepKind.REACTION_DECLINED), entry)).toEqual({
      what: 'o "Deixar passar" do Goblin 1',
      stays: 'A pergunta volta para o Goblin 1.',
    });
  });

  it('names an opportunity offer turned down', () => {
    expect(
      words(step(UndoStepKind.OPPORTUNITY_DECLINED, { actorCombatantId: 't' }), entry),
    ).toEqual({
      what: 'a resposta de Toren ao ataque de oportunidade',
      stays: 'A oferta volta para Toren.',
    });
  });

  it('names a move and a concentration that ended', () => {
    expect(words(step(UndoStepKind.MOVE, { actorCombatantId: 't' }), entry)).toEqual({
      what: 'o movimento do Toren',
      stays: '',
    });
    expect(
      words(
        step(UndoStepKind.CONCENTRATION_ENDED, {
          actorCombatantId: 'b',
          targetCombatantId: '',
        }),
        entry,
      ),
    ).toEqual({ what: 'o fim da concentração da Brisa', stays: '' });
  });

  it('keeps the words of a change of conditions', () => {
    expect(words(null, { kind: CombatLogKind.CONDITIONS_CHANGED, targetLabel: 'Brisa' }).what).toBe(
      'a mudança de condições da Brisa',
    );
  });

  it('names the use of a class resource by its feature', () => {
    for (const [key, name] of [
      ['feature:lay-on-hands', 'Cura pelas Mãos'],
      ['feature:bardic-inspiration', 'Inspiração de Bardo'],
      ['feature:flexible-casting-creating-spell-slots', 'Conjuração Flexível'],
      ['feature:flexible-casting-converting-spell-slot', 'Conjuração Flexível'],
    ]) {
      const used: Entry = {
        kind: CombatLogKind.RESOURCE,
        resource: create(CombatLogResourceSchema, { key }),
      };
      expect(words(step(UndoStepKind.RESOURCE_USED, { actorCombatantId: 't' }), used)).toEqual({
        what: `o uso de ${name} do Toren`,
        stays: '',
      });
    }
  });

  it('reads "a última ação" for another step, a kind it does not know and no entry', () => {
    const last = { what: 'a última ação', stays: '' };
    expect(words(step(UndoStepKind.OTHER), entry)).toEqual(last);
    expect(words(step(99 as UndoStepKind), entry)).toEqual(last);
    expect(words(step(UndoStepKind.UNSPECIFIED), entry)).toEqual(last);
    expect(words(null, null)).toEqual(last);
  });
});

describe('undoWords: the end of a turn', () => {
  const end = (actorCombatantId: string) => step(UndoStepKind.TURN_ENDED, { actorCombatantId });
  const part = (actorCombatantId: string) =>
    step(UndoStepKind.TURN_PART_ENDED, { actorCombatantId });

  it('names whose turn comes back and says what stays spent', () => {
    expect(words(end('b'), null)).toEqual({
      what: 'o fim do turno da Brisa',
      stays: 'A vez volta para Brisa. O que Brisa já gastou continua gasto.',
    });
    expect(words(end('g1'), null)).toEqual({
      what: 'o fim do turno do Goblin 1',
      stays: 'A vez volta para o Goblin 1. O que o Goblin 1 já gastou continua gasto.',
    });
  });

  it('names the part of a joint turn, with no turn coming back', () => {
    expect(words(part('b'), null, ['b', 't'])).toEqual({
      what: 'o fim da parte da Brisa',
      stays: 'O que Brisa já gastou continua gasto.',
    });
    // The group on turn is another one: the page cannot tell, and keeps the word the server sent.
    expect(words(part('b'), null, ['g1']).what).toBe('o fim da parte da Brisa');
  });

  it('calls a part of a group of one a turn', () => {
    expect(words(part('b'), null, ['b'])).toEqual({
      what: 'o fim do turno da Brisa',
      stays: 'A vez volta para Brisa. O que Brisa já gastou continua gasto.',
    });
  });
});

describe('undoWords: a removal from the fight', () => {
  const left = (actorLabel: string, leftWith: string[] = []): Entry => ({
    kind: CombatLogKind.COMBATANT_LEFT,
    actorLabel,
    leftWith,
  });
  const back = 'Volta como estava, no mesmo lugar da ordem.';
  const allBack = 'Voltam como estavam, no mesmo lugar da ordem.';

  it('names who left', () => {
    expect(words(null, left('Goblin 1'))).toEqual({ what: 'a saída do Goblin 1', stays: back });
    expect(words(null, left('Brisa'))).toEqual({ what: 'a saída da Brisa', stays: back });
  });

  it('names the creature that left with them, and says both come back', () => {
    expect(words(null, left('Folha', ['Lobo Sombrio']))).toEqual({
      what: 'a saída da Folha, com o Lobo Sombrio',
      stays: allBack,
    });
  });

  it('counts the creatures of one casting', () => {
    const wolves = ['Lobo Sombrio 1', 'Lobo Sombrio 2', 'Lobo Sombrio 3'];
    expect(words(null, left('Folha', wolves))).toEqual({
      what: 'a saída da Folha, com os 3 Lobos Sombrios',
      stays: allBack,
    });
  });
});

describe('undoWords: the end of an effect or of an area', () => {
  const ended = (sourceNamePt: string, targetLabels: string[], key = ''): Entry => ({
    kind: CombatLogKind.EFFECT,
    key,
    effect: create(CombatLogEffectSchema, {
      change: CombatLogEffectChange.ENDED,
      sourceNamePt,
      targetLabels,
    }),
  });
  const what = (entry: Entry) => words(null, entry).what;

  it('names the effect and whom it was on, with no second line', () => {
    expect(words(null, ended('Teia', ['Goblin 1', 'Goblin 2']))).toEqual({
      what: 'o fim de Teia no Goblin 1 e no Goblin 2',
      stays: '',
    });
    expect(what(ended('Bênção', ['Toren']))).toBe('o fim de Bênção em Toren');
  });

  it('names two of more, then how many more', () => {
    expect(what(ended('Teia', ['Goblin 1', 'Toren', 'Goblin 2']))).toBe(
      'o fim de Teia no Goblin 1, em Toren e mais 1',
    );
    const five = ['Goblin 1', 'Goblin 2', 'Goblin 3', 'Goblin 4', 'Goblin 5'];
    expect(what(ended('Teia', five))).toBe('o fim de Teia no Goblin 1, no Goblin 2 e mais 3');
  });

  it('names a target the players do not see, which the master reads', () => {
    expect(what(ended('Teia', ['Assassino Oculto']))).toBe('o fim de Teia no Assassino Oculto');
  });

  it('names an area alone, never its caster', () => {
    expect(words(null, ended('Névoa', ['Pensantus'], 'spell:fog-cloud'))).toEqual({
      what: 'o fim de Névoa',
      stays: '',
    });
  });

  it('reads "a última ação" with no name of the source, or no effect on the entry', () => {
    expect(what(ended('', ['Goblin 1']))).toBe('a última ação');
    // A condition marked by hand: the entry says who, and carries no effect.
    expect(what({ kind: CombatLogKind.EFFECT, actorLabel: 'Goblin 1' })).toBe('a última ação');
  });
});

describe('undoWords: a step with no creature of its own', () => {
  it('reads "a última ação", with nothing under it', () => {
    const none = { actorCombatantId: '', targetCombatantId: '' };
    for (const kind of [
      UndoStepKind.TURN_ENDED,
      UndoStepKind.TURN_PART_ENDED,
      UndoStepKind.MOVE,
      UndoStepKind.RESOURCE_USED,
      UndoStepKind.CONCENTRATION_ENDED,
      UndoStepKind.REACTION_DECLINED,
      UndoStepKind.OPPORTUNITY_DECLINED,
    ]) {
      expect(words(step(kind, none), null)).toEqual({ what: 'a última ação', stays: '' });
    }
  });
});

describe('undoWords: a creature that is no longer listed', () => {
  it('takes the label of the entry with the same id, else "alguém"', () => {
    const gone = step(UndoStepKind.DAMAGE_APPLIED, { targetCombatantId: 'x' });
    expect(words(gone, attack('g1', 'Goblin 1', { targetId: 'x', targetLabel: 'Ogro' })).what).toBe(
      'o dano de 5 aplicado no Ogro',
    );
    expect(words(gone, attack('g1', 'Goblin 1')).what).toBe('o dano de 5 aplicado em alguém');
    expect(words(step(UndoStepKind.MOVE, { actorCombatantId: 'x' }), null).what).toBe(
      'o movimento de alguém',
    );
  });
});
