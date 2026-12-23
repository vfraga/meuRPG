import { type MessageInitShape, create } from '@bufbuild/protobuf';

import {
  EffectModifierKind,
  EffectModifierSchema,
  EffectPhase,
  EffectRollKind,
  EffectSavePromptSchema,
  ExtraDieSchema,
  LastingEffectSchema,
  CharacterEffectSchema,
  WeaponHitDamageSchema,
} from '../../../gen/meurpg/play/v1/lasting_effects_pb';
import {
  characterCards,
  characterConditions,
  combatCards,
  dieFieldHint,
  dieFields,
  effectSaveView,
  exhaustionLabel,
  exhaustionLines,
  genericDieFields,
  labelTags,
  missingDice,
  noteParts,
  rollDiceOf,
  saveFormula,
  signed,
} from './effects';

const hold = create(LastingEffectSchema, {
  id: 'e1',
  sourceNamePt: 'Imobilizar Pessoa',
  originPt: 'De alguém que você não vê',
  clockTextPt: 'Resta o tempo da magia: acaba no turno de quem a conjurou, na rodada 12.',
  tagsPt: [],
  changesPt: ['Você não age nem se move, e não fala.'],
  endSave: { ability: 'wis', abilityNamePt: 'Sabedoria', phase: EffectPhase.END },
});

const bless = create(LastingEffectSchema, {
  id: 'e2',
  sourceNamePt: 'Bênção',
  originPt: 'De Tavo',
  tagsPt: ['+1d4 em ataques e resistências'],
  modifiers: [
    {
      kind: EffectModifierKind.ROLL_DIE,
      die: 4,
      sign: 1,
      appliesTo: [EffectRollKind.ATTACK, EffectRollKind.SAVE],
    },
  ],
});

describe('the cards of "Seus efeitos"', () => {
  it('carry the name, whose it is, the labels, the clock and what changes, and never a DC', () => {
    const [card] = combatCards([hold]);
    expect(card.name).toBe('Imobilizar Pessoa');
    expect(card.origin).toBe('De alguém que você não vê');
    expect(card.clock).toContain('rodada 12');
    expect(card.save).toBe('No fim de cada turno seu: teste de resistência de Sabedoria.');
    expect(card.changes).toEqual(['Você não age nem se move, e não fala.']);
    expect(JSON.stringify(card)).not.toMatch(/CD|dc/);
  });

  it('read a pending hit effect as the sentence of the card, a spent one as the server wrote it', () => {
    const hitRow = (spent: boolean) =>
      create(LastingEffectSchema, {
        id: 'h1',
        sourceNamePt: 'Clarão na Lâmina',
        changesPt: ['Algo do servidor.'],
        spent,
        modifiers: [
          create(EffectModifierSchema, {
            kind: EffectModifierKind.WEAPON_HIT_DAMAGE,
            hit: create(WeaponHitDamageSchema, {
              trigger: 'marked_target',
              die: 6,
              dice: 2,
              damageTypeKey: 'damage-type:radiant',
              damageTypePt: 'radiante',
            }),
          }),
        ],
      });
    expect(combatCards([hitRow(false)], () => 'Wight')[0].changes).toEqual([
      'Cada golpe com arma no Wight: +2d6 radiante.',
      'Algo do servidor.',
    ]);
    expect(combatCards([hitRow(true)], () => 'Wight')[0].changes).toEqual(['Algo do servidor.']);
  });

  it('say a save at the start of the turn as such, and none without one', () => {
    const start = create(LastingEffectSchema, {
      id: 'e3',
      sourceNamePt: 'Teia',
      startSave: { ability: 'dex', abilityNamePt: 'Destreza', phase: EffectPhase.START },
    });
    expect(combatCards([start])[0].save).toBe(
      'No começo de cada turno seu: teste de resistência de Destreza.',
    );
    expect(combatCards([bless])[0].save).toBe('');
    expect(combatCards(undefined)).toEqual([]);
  });

  it('read the time of an effect outside a combat from the character list, capitalized', () => {
    const outside = create(CharacterEffectSchema, {
      id: 'c1',
      sourceNamePt: 'Bênção',
      durationTextPt: 'dura 1 minuto',
      tagsPt: ['+1d4'],
      conditionNamesPt: ['Paralisado'],
    });
    expect(characterCards([outside])[0]).toMatchObject({
      name: 'Bênção',
      clock: 'Dura 1 minuto',
      origin: '',
      changes: [],
    });
    expect(characterConditions([outside, outside])).toEqual(['Paralisado']);
  });

  describe('the card of a potion effect', () => {
    const potion = create(CharacterEffectSchema, {
      id: 'e3',
      sourceNamePt: 'Poção de resistência',
      titlePt: 'Resistência a fogo',
      tagsPt: ['Resistência: fogo'],
      secondsLeft: 3480,
      totalDurationTextPt: 'por 1 hora',
      durationTextPt: 'Dura 58 minutos',
    });

    it('titles the card with the effect and names the potion, the whole length and the time left on one line', () => {
      expect(characterCards([potion])[0]).toMatchObject({
        name: 'Resistência a fogo',
        origin: 'Poção de resistência · por 1 hora · 58 min restantes',
        tags: ['Resistência: fogo'],
        clock: '',
      });
    });

    it('says the rounds left under a minute, in the words of the Wild Shape clock', () => {
      const late = create(CharacterEffectSchema, { ...potion, secondsLeft: 24 });
      expect(characterCards([late])[0].origin).toBe(
        'Poção de resistência · por 1 hora · Restam 4 rodadas',
      );
    });

    it('leaves the origin out when the source is the title, as a spell is', () => {
      const spell = create(CharacterEffectSchema, {
        id: 'e4',
        sourceNamePt: 'Escudo da Fé',
        titlePt: 'Escudo da Fé',
        secondsLeft: 600,
        totalDurationTextPt: 'por 10 minutos',
      });
      expect(characterCards([spell])[0].origin).toBe('por 10 minutos · 10 min restantes');
    });

    it('keeps the clock row of the server when the content gives no whole length', () => {
      const open = create(CharacterEffectSchema, {
        id: 'e5',
        sourceNamePt: 'Imobilizar Pessoa',
        titlePt: 'Imobilizar Pessoa',
        durationTextPt: 'Dura enquanto quem a conjurou se concentrar',
      });
      expect(characterCards([open])[0]).toMatchObject({
        name: 'Imobilizar Pessoa',
        origin: '',
        clock: 'Dura enquanto quem a conjurou se concentrar',
      });
      const timedNoTotal = create(CharacterEffectSchema, {
        id: 'e6',
        sourceNamePt: 'Poção de velocidade',
        titlePt: 'Velocidade',
        secondsLeft: 60,
        durationTextPt: 'Dura 1 minuto',
      });
      expect(characterCards([timedNoTotal])[0]).toMatchObject({
        origin: 'Poção de velocidade',
        clock: 'Dura 1 minuto',
      });
    });

    it('titles by the source for a server that sends no title', () => {
      const old = create(CharacterEffectSchema, { id: 'e7', sourceNamePt: 'Bênção' });
      expect(characterCards([old])[0]).toMatchObject({ name: 'Bênção', origin: '' });
    });
  });
});

describe('exhaustion', () => {
  it('adds the levels up from the first to the current one', () => {
    expect(exhaustionLabel(4)).toBe('Exaustão 4');
    expect(exhaustionLines(0)).toEqual([]);
    expect(exhaustionLines(4)).toEqual([
      'Desvantagem em testes de habilidade',
      'Deslocamento pela metade',
      'Desvantagem em ataques e testes de resistência',
      'PV máximos pela metade',
    ]);
    expect(exhaustionLines(9)).toHaveLength(6);
  });
});

describe('the dice an effect adds', () => {
  it('lists the d4 an attack takes from the effects the caller reads, in their order', () => {
    expect(rollDiceOf([bless, hold], EffectRollKind.ATTACK)).toEqual([
      { name: 'Bênção', faces: 4, sign: 1 },
    ]);
    expect(rollDiceOf(undefined, EffectRollKind.SAVE)).toEqual([]);
  });

  it('words the field, its hint and the generic one a refusal asks for', () => {
    const [field] = dieFields(rollDiceOf([bless], EffectRollKind.ATTACK));
    expect(field.label).toBe('Resultado do d4 (Bênção)');
    expect(dieFieldHint(field)).toBe('Bênção soma 1d4 a esta jogada. Role um d4 além do d20.');
    expect(dieFieldHint({ ...field, sign: -1, name: 'Perdição' })).toBe(
      'Perdição subtrai 1d4 desta jogada. Role um d4 além do d20.',
    );
    expect(genericDieFields(2, 4).map((f) => f.label)).toEqual([
      'Resultado do d4 (Outra fonte)',
      'Resultado do d4 (Outra fonte)',
    ]);
  });

  it('reads how many dice a refusal wants', () => {
    expect(missingDice('the roll takes 2 more die(s): type their faces in extra_die_faces')).toBe(
      2,
    );
    expect(missingDice('something else')).toBe(0);
  });

  it('writes the formula of a save with its modifier and the dice added', () => {
    const die = create(ExtraDieSchema, { sourceNamePt: 'Bênção', faces: 4, sign: 1, face: 3 });
    expect(saveFormula({ d20: 12, modifier: 1, extraDice: [] })).toBe('1d20 (12) + 1');
    expect(saveFormula({ d20: 12, modifier: -1, extraDice: [die] })).toBe(
      '1d20 (12) − 1 + 1d4 (3)',
    );
    expect(signed(-2)).toBe('−2');
    expect(signed(1)).toBe('+1');
  });
});

describe('the saving throw of an effect', () => {
  const prompt = (over: MessageInitShape<typeof EffectSavePromptSchema> = {}) =>
    create(EffectSavePromptSchema, {
      effectId: 'e1',
      sourceNamePt: 'Imobilizar Pessoa',
      ability: 'wis',
      abilityNamePt: 'Sabedoria',
      phase: EffectPhase.END,
      modifier: 1,
      bonusKnown: true,
      mode: 'normal',
      textPt:
        'Teste de resistência de Sabedoria. Se passar, o efeito acaba sobre você. Se falhar, ele continua.',
      ...over,
    });

  it('reads the ability, the modifier and what a pass does, never a DC', () => {
    const v = effectSaveView(prompt(), 3);
    expect(v).toMatchObject({
      title: 'Fim do seu turno',
      subtitle: 'Imobilizar Pessoa',
      ability: 'Sabedoria',
      consequence: 'Se passar, o efeito acaba sobre você. Se falhar, ele continua.',
      modifier: 'Seu modificador: +1.',
      mode: 'normal',
      autoFail: false,
    });
    expect(v.modeLine).toBe('Você não tem vantagem nem desvantagem neste teste.');
  });

  it('reads the ability and "Outra fonte" alone when the server sends no phase', () => {
    const v = effectSaveView(
      prompt({
        effectId: '',
        phase: EffectPhase.UNSPECIFIED,
        sourceNamePt: 'Outra fonte',
        textPt: 'Teste de resistência de Sabedoria.',
      }),
      3,
    );
    expect(v).toMatchObject({
      title: 'Teste de resistência',
      subtitle: 'Outra fonte',
      consequence: '',
    });
  });

  it('says the start of the turn, advantage with its sources and an unknown bonus', () => {
    const v = effectSaveView(
      prompt({
        phase: EffectPhase.START,
        mode: 'advantage',
        modeSourcesPt: ['Esquivando: vantagem'],
        bonusKnown: false,
      }),
      3,
    );
    expect(v.title).toBe('Começo do seu turno');
    expect(v.modeLine).toBe('Você tem vantagem neste teste (Esquivando: vantagem).');
    expect(v.modifier).toBe('');
    expect(effectSaveView(prompt({ mode: 'disadvantage' }), 3).modeLine).toBe(
      'Você tem desvantagem neste teste.',
    );
  });
});

describe('the words around the turn', () => {
  it('splits a note at its first sentence', () => {
    expect(noteParts('Você está Paralisada. Não age nem se move neste turno.')).toEqual({
      lead: 'Você está Paralisada.',
      rest: 'Não age nem se move neste turno.',
    });
    expect(noteParts('Sem pontos')).toEqual({ lead: 'Sem pontos', rest: '' });
  });

  it('lists the labels of the order once, after the conditions', () => {
    expect(
      labelTags(['Paralisado'], [{ textPt: 'Paralisado' }, { textPt: 'Preso numa teia' }]),
    ).toEqual(['Paralisado', 'Preso numa teia']);
    expect(labelTags([], undefined)).toEqual([]);
  });

  it('lists the mark of a marked target by its name alone', () => {
    expect(labelTags([], [{ textPt: 'Sinal da Presa' }])).toEqual(['Sinal da Presa']);
  });

  it('drops the label that only joins the names of conditions the combatant already has', () => {
    expect(
      labelTags(
        ['Envenenado', 'Derrubado'],
        [{ textPt: 'Envenenado, Derrubado' }, { textPt: 'Bênção' }],
      ),
    ).toEqual(['Envenenado', 'Derrubado', 'Bênção']);
    expect(labelTags(['Envenenado'], [{ textPt: 'Envenenado, Cego' }])).toEqual([
      'Envenenado',
      'Envenenado, Cego',
    ]);
  });
});

describe('how to break free', () => {
  it('says the action and the ability, never a DC', () => {
    const [card] = combatCards([
      create(LastingEffectSchema, { id: 'w', sourceNamePt: 'Teia', breakFreeAbility: 'str' }),
    ]);
    expect(card.breakFree).toBe(
      'Para se soltar: use a ação e faça um teste de Força contra a CD da magia.',
    );
  });

  it('says nothing for an effect with no break free', () => {
    const [card] = combatCards([create(LastingEffectSchema, { id: 'b', sourceNamePt: 'Bênção' })]);
    expect(card.breakFree).toBe('');
  });
});
