import { create } from '@bufbuild/protobuf';

import {
  AttackKind,
  AttackOptionSchema,
  AttackSchema,
  BonusAttackRule,
  DisabledReasonCode,
  DisabledReasonSchema,
  Recharge,
  VersatileGrip,
} from '../../../gen/meurpg/rules/v1/rules_pb';
import {
  attackDetail,
  versatileLine,
  throwLine,
  throwNote,
  beamSpentText,
  beamsLeftLine,
  stillToMakeWords,
  attacksLeftWords,
  bonusAttackLine,
  bonusSpentText,
  endTurnIsPrimary,
  featureUsesText,
  isBonusAttack,
  isReactionHint,
  magicBonusOf,
  reasonText,
  bonusPartsText,
  damageText,
} from './combat-options';

function reason(code: DisabledReasonCode, extra: { minLevel?: number; recharge?: Recharge } = {}) {
  return create(DisabledReasonSchema, { code, ...extra });
}

describe('the reasons an option is disabled', () => {
  it('says each code in Portuguese', () => {
    const cases: [DisabledReasonCode, string][] = [
      [DisabledReasonCode.ACTION_USED, 'Ação já usada'],
      [DisabledReasonCode.BONUS_ACTION_USED, 'Ação bônus já usada'],
      [DisabledReasonCode.REACTION_USED, 'Reação já usada'],
      [DisabledReasonCode.REACTION_ONLY_WHEN_HIT, 'Só fora da sua vez'],
      [DisabledReasonCode.ATTACK_ACTION_FIRST, 'Só depois de atacar com a ação'],
      [DisabledReasonCode.NOT_YOUR_TURN, 'Não é a sua vez'],
      [DisabledReasonCode.NO_VALID_TARGET, 'Sem alvo válido'],
      [DisabledReasonCode.COMBAT_NOT_ACTIVE, 'O combate não está em andamento'],
      [DisabledReasonCode.COMBATANT_DOWN, 'Caído: não pode agir'],
      [DisabledReasonCode.COMBATANT_DEFEATED, 'Derrotado: fora do combate'],
      // W7-X: a surprised combatant's options are all off for this reason.
      [DisabledReasonCode.SURPRISED, 'Surpresa'],
      [DisabledReasonCode.ARMOR_NOT_PROFICIENT, 'Armadura ou escudo sem proficiência'],
      [DisabledReasonCode.WALL_PLACEMENT_REQUIRED, 'Falta dizer onde fica a muralha'],
    ];
    for (const [code, text] of cases) {
      expect(reasonText(reason(code))).toBe(text);
    }
  });

  it('says "Sem espaço" and when the uses come back', () => {
    // The slot rows above the list say which circles are out, so the reason stays short.
    expect(reasonText(reason(DisabledReasonCode.NO_SLOT, { minLevel: 2 }))).toBe('Sem espaço');
    expect(reasonText(reason(DisabledReasonCode.NO_SLOT))).toBe('Sem espaço');
    expect(reasonText(reason(DisabledReasonCode.NO_USES, { recharge: Recharge.SHORT_REST }))).toBe(
      'Sem usos: volta num descanso curto',
    );
  });

  it('says a once-per-turn feature was already used in the turn', () => {
    expect(reasonText(reason(DisabledReasonCode.ALREADY_USED_THIS_TURN))).toBe(
      'Já usado neste turno',
    );
  });

  it('reads the sentence a spell reason carries, which names the spell, and the short word without one', () => {
    const own = create(DisabledReasonSchema, {
      code: DisabledReasonCode.BONUS_ACTION_SPELL_LIMIT,
      textPt:
        'Você já conjurou uma magia de ação bônus neste turno: Curar Ferimentos não cabe, só um truque de 1 ação.',
    });
    expect(reasonText(own)).toBe(own.textPt);
    expect(reasonText(own, true)).toBe(own.textPt);
    expect(reasonText(reason(DisabledReasonCode.NO_SLOT))).toBe('Sem espaço');
  });

  it('says a bonus action spell limits the turn’s other spells', () => {
    expect(reasonText(reason(DisabledReasonCode.BONUS_ACTION_SPELL_LIMIT))).toBe(
      'Só um truque junto com uma magia de ação bônus',
    );
  });

  it('has a word for every code, and an empty one for none', () => {
    expect(reasonText(undefined)).toBe('');
    for (const code of Object.values(DisabledReasonCode).filter(
      (c) => typeof c === 'number' && c > 0,
    )) {
      expect(reasonText(reason(code as DisabledReasonCode))).not.toBe('Indisponível agora');
    }
  });

  it('treats a reaction that waits to be hit as a hint, not a block', () => {
    expect(isReactionHint(reason(DisabledReasonCode.REACTION_ONLY_WHEN_HIT))).toBe(true);
    expect(isReactionHint(reason(DisabledReasonCode.ACTION_USED))).toBe(false);
  });
});

const plain = (text: string) => text.replace(/\u00a0/g, ' ');

describe('the line under an attack', () => {
  it('writes a cantrip and a close weapon', () => {
    const fireBolt = create(AttackSchema, {
      name: 'Fire Bolt',
      namePt: 'Raio de Fogo',
      attackBonus: 6,
      damage: '1d10',
      damageTypePt: 'fogo',
      kind: AttackKind.SPELL,
      rangeFt: 120,
    });
    expect(plain(attackDetail(fireBolt))).toBe('+6 para acertar · 1d10 de fogo · alcance 36 m');
    const dagger = create(AttackSchema, {
      name: 'Dagger',
      namePt: 'Adaga',
      attackBonus: 4,
      damage: '1d4+2',
      damageTypePt: 'perfurante',
      kind: AttackKind.WEAPON,
      rangeFt: 5,
      longRangeFt: 0,
    });
    expect(plain(attackDetail(dagger))).toBe(
      '+4 para acertar · 1d4 + 2 perfurante · corpo a corpo',
    );
    // The number, its unit and "alcance" never split across lines.
    expect(attackDetail(fireBolt)).toContain('alcance\u00a036\u00a0m');
    expect(plain(attackDetail(dagger, true))).toBe(
      '+4 para acertar · 1d4 + 2 perfurante · corpo a corpo, 1,5 m',
    );
  });
});

describe('the damage of another type on an attack', () => {
  it('is written after the dice and type, on the line and on the text', () => {
    const fireBolt = create(AttackSchema, {
      namePt: 'Raio de Fogo',
      attackBonus: 6,
      damage: '1d10',
      damageTypePt: 'fogo',
      kind: AttackKind.SPELL,
      rangeFt: 120,
      bonusParts: [{ damageTypeKey: 'damage-type:cold', damageTypePt: 'frio', amount: 3 }],
    });
    expect(plain(damageText(fireBolt))).toBe('1d10 de fogo + 3 de frio');
    expect(plain(attackDetail(fireBolt))).toContain('1d10 de fogo + 3 de frio');
    expect(bonusPartsText(fireBolt)).toBe(' + 3 frio');
  });
});

describe('the two-handed line of a versatile weapon (board 580-14)', () => {
  const axe = (grip: VersatileGrip) =>
    create(AttackSchema, {
      name: 'Woodcutter axe',
      namePt: 'Machado de Lenhador',
      attackBonus: 4,
      damage: '1d6+3',
      versatileDamage: '1d8+3',
      grip,
      damageTypePt: 'cortante',
      kind: AttackKind.WEAPON,
      rangeFt: 5,
    });

  it('keeps the one-handed dice on the stats and says what two hands need, with a shield', () => {
    const a = axe(VersatileGrip.ONE_HAND_SHIELD);
    expect(plain(attackDetail(a))).toContain('1d6 + 3 cortante');
    expect(plain(versatileLine(a))).toBe('Com duas mãos, sem o escudo: 1d8 + 3');
  });

  it('says another weapon in hand is what stops the two hands', () => {
    expect(plain(versatileLine(axe(VersatileGrip.ONE_HAND_WEAPON)))).toBe(
      'Com duas mãos, sem a outra arma: 1d8 + 3',
    );
  });

  it('keeps the one-handed dice with the Dueling bonus on the stats, and the line gives the two-handed dice without it', () => {
    const a = axe(VersatileGrip.ONE_HAND_DUELING);
    a.damage = '1d6+5';
    expect(plain(attackDetail(a))).toContain('1d6 + 5 cortante');
    expect(plain(versatileLine(a))).toBe('Com duas mãos, sem o Duelismo: 1d8 + 3');
  });

  it('puts the two-handed dice on the stats and the one-handed ones on the line, with both hands free', () => {
    const a = axe(VersatileGrip.TWO_HANDS);
    expect(plain(attackDetail(a))).toContain('1d8 + 3 cortante');
    expect(plain(versatileLine(a))).toBe('Com duas mãos; com uma: 1d6 + 3');
    expect(versatileLine(a)).toContain('1d6\u00a0+\u00a03');
  });

  it('is empty for an attack with no grip', () => {
    expect(versatileLine(axe(VersatileGrip.UNSPECIFIED))).toBe('');
    expect(plain(attackDetail(axe(VersatileGrip.UNSPECIFIED)))).toContain('1d6 + 3 cortante');
  });
});

describe('a thrown weapon (boards 580-16 cards 9 and 10)', () => {
  const boleadeira = create(AttackSchema, {
    namePt: 'Boleadeira',
    attackBonus: 5,
    damage: '1d4+3',
    damageTypePt: 'concussão',
    kind: AttackKind.WEAPON,
    rangeFt: 20,
    longRangeFt: 60,
    thrown: true,
  });
  const bow = create(AttackSchema, { ...boleadeira, thrown: false });

  it('says the throw on the sheet row, in meters', () => {
    expect(plain(throwLine(boleadeira))).toBe('Arremesso: 6 m, até 18 m');
    expect(throwLine(bow)).toBe('');
  });

  it('leaves a thrown melee weapon (a dagger) as it was in combat: the throw is a side use, and the row stays short', () => {
    const dagger = create(AttackSchema, {
      ...boleadeira,
      namePt: 'Adaga',
      melee: true,
      rangeFt: 20,
      longRangeFt: 60,
    });
    expect(plain(attackDetail(dagger))).toBe('+5 para acertar · 1d4 + 3 concussão · alcance 6 m');
    expect(throwNote(dagger)).toBe('');
    expect(plain(throwLine(dagger))).toBe('Arremesso: 6 m, até 18 m');
  });

  it('says the distances and the disadvantage in combat, and that the throw spends no ammunition', () => {
    expect(plain(attackDetail(boleadeira))).toBe(
      '+5 para acertar · 1d4 + 3 concussão · 6 m; até 18 m com desvantagem',
    );
    expect(throwNote(boleadeira)).toBe('Arremesso: não gasta munição.');
    expect(plain(attackDetail(bow))).toContain('alcance 6 m');
    expect(throwNote(bow)).toBe('');
  });
});

describe('"Encerrar turno"', () => {
  it('is outlined while the action or the bonus action is available, filled when both are used', () => {
    expect(endTurnIsPrimary({ actionUsed: false, bonusActionUsed: false })).toBe(false);
    expect(endTurnIsPrimary({ actionUsed: true, bonusActionUsed: false })).toBe(false);
    expect(endTurnIsPrimary({ actionUsed: true, bonusActionUsed: true })).toBe(true);
  });
});

describe('the bonus action attacks', () => {
  const option = (over: {
    enabled?: boolean;
    attack?: { key: string; namePt: string };
    beamsLeft?: number;
    bonusRule?: BonusAttackRule;
    bonusAttacksLeft?: number;
    bonusDropsModifier?: boolean;
  }) => create(AttackOptionSchema, { enabled: true, ...over });

  it('tells which attacks are made with the bonus action', () => {
    expect(isBonusAttack(option({}))).toBe(false);
    expect(isBonusAttack(option({ bonusRule: BonusAttackRule.OFF_HAND }))).toBe(true);
  });

  it('says why in one line: the off hand with or without the modifier, Artes Marciais, Rajada de Golpes counting down', () => {
    expect(
      bonusAttackLine(option({ bonusRule: BonusAttackRule.OFF_HAND, bonusDropsModifier: true })),
    ).toBe('Ataque com a outra mão, sem o modificador no dano');
    expect(bonusAttackLine(option({ bonusRule: BonusAttackRule.OFF_HAND }))).toBe(
      'Ataque com a outra mão',
    );
    expect(bonusAttackLine(option({ bonusRule: BonusAttackRule.MARTIAL_ARTS }))).toBe(
      'Golpe desarmado das Artes Marciais',
    );
    const flurry = (bonusAttacksLeft: number) =>
      bonusAttackLine(option({ bonusRule: BonusAttackRule.FLURRY_OF_BLOWS, bonusAttacksLeft }));
    expect(flurry(2)).toBe('Rajada de Golpes: 2 golpes restantes');
    expect(flurry(1)).toBe('Rajada de Golpes: 1 golpe restante');
  });

  it('adds no line to an attack of the action, or to one that cannot be made', () => {
    expect(bonusAttackLine(option({}))).toBe('');
    expect(bonusAttackLine(option({ enabled: false, bonusRule: BonusAttackRule.OFF_HAND }))).toBe(
      '',
    );
  });

  it('says what the attack spent once it is made', () => {
    expect(bonusSpentText(BonusAttackRule.OFF_HAND)).toBe('Sua ação bônus foi usada.');
    expect(bonusSpentText(BonusAttackRule.MARTIAL_ARTS)).toBe('Sua ação bônus foi usada.');
    expect(bonusSpentText(BonusAttackRule.FLURRY_OF_BLOWS, 2)).toBe(
      'Rajada de Golpes: 1 golpe restante.',
    );
    expect(bonusSpentText(BonusAttackRule.FLURRY_OF_BLOWS, 1)).toBe(
      'Rajada de Golpes: acabaram os golpes.',
    );
    expect(bonusSpentText(BonusAttackRule.UNSPECIFIED)).toBe('');
  });
});

describe('the beams of a cantrip cast', () => {
  const blast = (over: { enabled?: boolean; beamsLeft?: number }) =>
    create(AttackOptionSchema, {
      attack: { key: 'spell:eldritch-blast', namePt: 'Rajada Mística' },
      enabled: true,
      ...over,
    });

  it('counts the beams still to fire in one line, down to the last', () => {
    expect(beamsLeftLine(blast({ beamsLeft: 2 }))).toBe('Rajada Mística: 2 raios restantes');
    expect(beamsLeftLine(blast({ beamsLeft: 1 }))).toBe('Rajada Mística: 1 raio restante');
  });

  it('says nothing before the first beam or once the cantrip is off', () => {
    expect(beamsLeftLine(blast({ beamsLeft: 0 }))).toBe('');
    expect(beamsLeftLine(blast({ beamsLeft: 1, enabled: false }))).toBe('');
  });

  it('says what a beam spent: the beams left, or the action with the last one', () => {
    expect(beamSpentText('Rajada Mística', 3)).toBe('Rajada Mística: 2 raios restantes.');
    expect(beamSpentText('Rajada Mística', 2)).toBe('Rajada Mística: 1 raio restante.');
    expect(beamSpentText('Rajada Mística', 1)).toBe('Sua ação foi usada.');
  });
});

describe('what a feature row says about its resource', () => {
  it('says 1 ki and the ki left for the monk\'s bonus actions, not "N usos"', () => {
    expect(featureUsesText('ki', 3)).toBe('Gasta 1 ki · restam 3');
    expect(featureUsesText('ki', 1)).toBe('Gasta 1 ki · restam 1');
    expect(featureUsesText('ki', 0)).toBe('Gasta 1 ki · sem ki');
  });

  it('keeps the uses of any other resource', () => {
    expect(featureUsesText('second_wind', 1)).toBe('1 uso');
    expect(featureUsesText('rage', 2)).toBe('2 usos');
    expect(featureUsesText('', 0)).toBe('');
  });
});

describe('the magic bonus of an attack option', () => {
  it('reads what the server says, and 0 for an option without one', () => {
    expect(magicBonusOf(create(AttackOptionSchema, { magicBonus: 2 }))).toBe(2);
    expect(magicBonusOf(create(AttackOptionSchema, {}))).toBe(0);
    expect(magicBonusOf(undefined)).toBe(0);
  });
});

describe('what "Encerrar turno" says is still to make', () => {
  const blast = (beamsLeft: number, enabled = true) =>
    create(AttackOptionSchema, {
      attack: { key: 'spell:eldritch-blast', namePt: 'Rajada Mística' },
      enabled,
      beamsLeft,
    });
  const strikes = (bonusAttacksLeft: number, enabled = true) =>
    create(AttackOptionSchema, {
      attack: { key: 'unarmed', namePt: 'Golpe desarmado' },
      enabled,
      bonusRule: BonusAttackRule.FLURRY_OF_BLOWS,
      bonusAttacksLeft,
    });

  it('names the beams of the cantrip, by its own name', () => {
    expect(stillToMakeWords([blast(1)])).toBe('Ainda falta 1 raio de Rajada Mística.');
    expect(stillToMakeWords([blast(2)])).toBe('Ainda faltam 2 raios de Rajada Mística.');
  });

  it('names the strikes of Rajada de Golpes, after any beams', () => {
    expect(stillToMakeWords([strikes(1)])).toBe('Ainda falta 1 golpe de Rajada de Golpes.');
    expect(stillToMakeWords([strikes(2)])).toBe('Ainda faltam 2 golpes de Rajada de Golpes.');
    expect(stillToMakeWords([strikes(2), blast(1)])).toContain('raio de Rajada Mística');
  });

  it('names the strikes an attack of Extra Attack carries beside it, with no bonus rule', () => {
    const attack = create(AttackOptionSchema, {
      attack: { key: 'unarmed', namePt: 'Golpe desarmado' },
      enabled: true,
      bonusAttacksLeft: 2,
    });
    expect(stillToMakeWords([attack])).toBe('Ainda faltam 2 golpes de Rajada de Golpes.');
  });

  it('says nothing when nothing is left, or the option cannot be used', () => {
    expect(stillToMakeWords([])).toBe('');
    expect(stillToMakeWords([blast(0), strikes(0)])).toBe('');
    expect(stillToMakeWords([blast(2, false), strikes(2, false)])).toBe('');
  });
});

describe('attacksLeftWords', () => {
  const spent = { actionUsed: true, bonusActionUsed: false };

  it('names the attacks of the action still to make', () => {
    expect(attacksLeftWords(spent, 1)).toBe('Ainda falta 1 ataque desta ação.');
    expect(attacksLeftWords(spent, 2)).toBe('Ainda faltam 2 ataques desta ação.');
  });

  it('says nothing while the action is free, when none is left, or when the one cannot act', () => {
    expect(attacksLeftWords({ actionUsed: false, bonusActionUsed: false }, 2)).toBe('');
    expect(attacksLeftWords(spent, 0)).toBe('');
    expect(attacksLeftWords({ ...spent, conditions: ['condition:paralyzed'] }, 1)).toBe('');
  });
});
