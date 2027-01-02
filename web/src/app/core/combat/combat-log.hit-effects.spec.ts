import { type MessageInitShape, create } from '@bufbuild/protobuf';

import {
  CombatLogEffectChange,
  CombatLogEffectSchema,
  type CombatLogEntry,
  CombatLogEntrySchema,
  AttackOutcome,
  PendingDamageStatus,
  CombatLogKind,
  HitRiderChoice,
  HitRiderLogResult,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { logLine } from './combat-log';

const ctx = { master: false, players: new Set(['Brisa']) };
const clean = (s?: string) => s?.replace(/\u00a0/g, ' ');

describe('the log lines of a spell hit effect', () => {
  const rider = (over: object, entry: object = {}): CombatLogEntry =>
    create(CombatLogEntrySchema, {
      id: 'r',
      kind: CombatLogKind.HIT_RIDER,
      actorLabel: 'Brisa',
      targetLabel: 'Zumbi 1',
      key: 'spell:branding-smite',
      hitRider: { choice: HitRiderChoice.APPLY, ...over } as never,
      ...entry,
    });

  it('says a failed save of the effect, with the target as the subject (not the monk map)', () => {
    const line = logLine(
      rider({ result: HitRiderLogResult.FAILED }, { keyNamePt: 'Clarão na Lâmina' }),
      '',
      ctx,
    )!;
    expect(line.actor).toBe('');
    expect(clean(line.text)).toBe(
      'O Zumbi 1 falhou no teste de resistência contra o Clarão na Lâmina',
    );
  });

  it('names the ability of the save after the test when the entry carries it', () => {
    const line = logLine(
      rider(
        { result: HitRiderLogResult.FAILED, saveAbility: 'str', saveAbilityNamePt: 'Força' },
        { keyNamePt: 'Clarão na Lâmina' },
      ),
      '',
      ctx,
    )!;
    expect(clean(line.text)).toBe(
      'O Zumbi 1 falhou no teste de resistência de Força contra o Clarão na Lâmina',
    );
  });

  it('keeps the line without the ability when the entry carries no name', () => {
    const line = logLine(
      rider({ result: HitRiderLogResult.SAVED, saveAbility: 'str' }, { keyNamePt: 'Clarão' }),
      '',
      ctx,
    )!;
    expect(clean(line.text)).toBe('O Zumbi 1 passou no teste de resistência contra o Clarão');
  });

  it('says what a failed save gave and for how long', () => {
    const line = logLine(
      rider(
        {
          result: HitRiderLogResult.FAILED,
          conditionNamePt: 'Cego',
          durationText: 'até o fim do próximo turno dele',
        },
        { keyNamePt: 'Clarão na Lâmina' },
      ),
      '',
      ctx,
    )!;
    expect(clean(line.text)).toBe(
      'O Zumbi 1 falhou no teste de resistência contra o Clarão na Lâmina: fica Cego até o fim do próximo turno dele',
    );
  });

  it('puts the condition after the numbers the viewer reads', () => {
    const line = logLine(
      rider(
        {
          result: HitRiderLogResult.FAILED,
          numbers: true,
          d20: 5,
          saveTotal: 7,
          dc: 14,
          conditionNamePt: 'Cego',
          durationText: 'até o fim da magia',
        },
        { keyNamePt: 'Clarão na Lâmina' },
      ),
      '',
      ctx,
    )!;
    expect(clean(line.text)).toMatch(/\(.*= 7 contra CD 14\): fica Cego até o fim da magia$/);
  });

  it('says only the condition when the line has no duration', () => {
    const line = logLine(
      rider({ result: HitRiderLogResult.FAILED, conditionNamePt: 'Cego' }),
      '',
      ctx,
    )!;
    expect(clean(line.text)).toBe(
      'O Zumbi 1 falhou no teste de resistência contra o efeito: fica Cego',
    );
  });

  it('says a passed save, and keeps the numbers for whoever the server gave them to', () => {
    const line = logLine(
      rider(
        { result: HitRiderLogResult.SAVED, numbers: true, d20: 12, saveTotal: 15, dc: 14 },
        { keyNamePt: 'Clarão na Lâmina', targetLabel: 'Zumbi 2' },
      ),
      '',
      ctx,
    )!;
    expect(clean(line.text)).toMatch(
      /^O Zumbi 2 passou no teste de resistência contra o Clarão na Lâmina \(.*= 15 contra CD 14\)$/,
    );
  });

  it('does not invent a name when the entry has none', () => {
    const line = logLine(rider({ result: HitRiderLogResult.SAVED }), '', ctx)!;
    expect(clean(line.text)).toBe('O Zumbi 1 passou no teste de resistência contra o efeito');
  });

  it('names a player character without an article', () => {
    const line = logLine(
      rider({ result: HitRiderLogResult.FAILED }, { targetLabel: 'Brisa' }),
      '',
      ctx,
    )!;
    expect(clean(line.text)).toBe('Brisa falhou no teste de resistência contra o efeito');
  });

  const damageEntry = (parts: object[]): CombatLogEntry =>
    create(CombatLogEntrySchema, {
      id: 'a',
      kind: CombatLogKind.ATTACK,
      actorLabel: 'Brisa',
      targetLabel: 'Zumbi 1',
      keyNamePt: 'Rapieira',
      outcome: AttackOutcome.HIT,
      damage: { amount: 13, status: PendingDamageStatus.APPLIED, parts } as never,
    });
  const part = (partKey: string, labelPt: string, counted = true, hitEffect = false) => ({
    partKey,
    labelPt,
    counted,
    hitEffect,
    diceCount: 1,
    diceSides: 8,
    faces: [4],
    sum: 4,
  });

  it('adds "(<efeito> incluído)" after the total when the hit carried the spell part', () => {
    const text = clean(
      logLine(
        damageEntry([
          part('weapon', 'Rapieira'),
          part('spell:branding-smite', 'Clarão na Lâmina', true, true),
        ]),
        '',
        ctx,
      )?.text,
    );
    expect(text).toContain('13 de dano (Clarão na Lâmina incluído)');
  });

  it('says nothing for a hit with no spell part, or one that did not count', () => {
    for (const parts of [
      [part('weapon', 'Rapieira'), part('sneak-attack', 'Ataque Furtivo')],
      [part('weapon', 'Rapieira'), part('spell:x', 'Clarão', false, true)],
      // the key looks like a spell's, but the entry does not flag the part: only the flag says a spell is behind it
      [part('weapon', 'Rapieira'), part('spell:branding-smite', 'Clarão na Lâmina')],
      // a hidden effect: the part reads the row's id for a key and no flag, so the line says nothing of it
      [part('weapon', 'Rapieira'), part('7f3c9a52-0d41-4b8e-9d6a-1c2b3a4d5e6f', 'Outra fonte')],
      [],
    ]) {
      expect(logLine(damageEntry(parts), '', ctx)?.text).not.toContain('incluído');
    }
  });
});

describe('the ended line of a hit effect', () => {
  const ended = (fx: MessageInitShape<typeof CombatLogEffectSchema>): CombatLogEntry =>
    create(CombatLogEntrySchema, {
      id: 'e',
      kind: CombatLogKind.EFFECT,
      actorLabel: 'Brisa',
      effect: create(CombatLogEffectSchema, {
        sourceKey: 'spell:branding-smite',
        sourceNamePt: 'Clarão na Lâmina',
        targetLabels: ['Brisa'],
        change: CombatLogEffectChange.ENDED,
        reason: 'concentration',
        ...fx,
      }),
    });
  const text = (e: CombatLogEntry) => clean(logLine(e, '', ctx)?.text);

  it('says it ended with no hit when the server says it ended unused', () => {
    expect(text(ended({ unused: true }))).toBe(
      'O Clarão na Lâmina de Brisa acabou sem golpe: a concentração acabou',
    );
  });

  it('keeps the plain wording when a hit spent it or it is no on-hit effect', () => {
    expect(text(ended({ unused: false }))).toBe(
      'Clarão na Lâmina acabou em Brisa: a concentração acabou',
    );
  });

  it('says why an unused effect ended for another reason', () => {
    expect(text(ended({ unused: true, reason: 'duration' }))).toBe(
      'O Clarão na Lâmina de Brisa acabou sem golpe: o tempo da magia passou',
    );
  });

  describe('of a mark, whose caster is the actor of the entry', () => {
    const mark = (actorLabel: string, targetLabels: string[], master = false) => {
      const e = create(CombatLogEntrySchema, {
        id: 'm',
        kind: CombatLogKind.EFFECT,
        actorLabel,
        effect: create(CombatLogEffectSchema, {
          sourceKey: 'spell:hunters-mark',
          sourceNamePt: 'Marca do Caçador',
          targetLabels,
          change: CombatLogEffectChange.ENDED,
          reason: 'concentration',
          unused: true,
        }),
      });
      return clean(logLine(e, '', { master, players: new Set(['Pensantus']) })?.text);
    };
    const named = 'A Marca do Caçador de Pensantus acabou sem golpe: a concentração acabou';
    const marked = 'Marca do Caçador acabou no Goblin sem golpe: a concentração acabou';

    it('names the caster for who reads the caster row', () => {
      expect(mark('Pensantus', ['Goblin', 'Pensantus'], true)).toBe(named);
      expect(mark('Pensantus', ['Goblin', 'Pensantus'])).toBe(named);
    });

    it('gives another player the marked creature alone', () => {
      expect(mark('Pensantus', ['Goblin'])).toBe(marked);
    });

    it('names no caster for who does not see it', () => {
      expect(mark('', ['Goblin'])).toBe(marked);
    });
  });
});

describe('the log lines of a push or a pull a feature offered', () => {
  const offer = (over: object, entry: object = {}): CombatLogEntry =>
    create(CombatLogEntrySchema, {
      id: 'f',
      kind: CombatLogKind.HIT_RIDER,
      actorLabel: 'Brisa',
      targetLabel: 'Zumbi 1',
      key: 'feature',
      hitRider: {
        choice: HitRiderChoice.PUSH,
        result: HitRiderLogResult.APPLIED,
        sourceNamePt: 'Puxão Sombrio',
        pushedFt: 10,
        ...over,
      } as never,
      ...entry,
    });
  const text = (e: CombatLogEntry) => clean(logLine(e, '', ctx)!.text);
  const stop = 'que parou antes: parede, porta, borda do mapa ou criatura';

  it('says who used the feature and how far the push went', () => {
    expect(text(offer({}))).toBe(' usou Puxão Sombrio em Zumbi 1: empurrão de 3 m · 2 quadrados');
  });

  it('says a pull toward the attacker', () => {
    const line = offer({ choice: HitRiderChoice.PULL, pulled: true, pushedFt: 5 });
    expect(text(line)).toBe(' usou Puxão Sombrio em Zumbi 1: puxão de 1,5 m · 1 quadrado');
  });

  it('says a stop without saying what stopped it', () => {
    const line = offer({ pushedFt: 5, pushStopped: true });
    expect(text(line)).toBe(
      ` usou Puxão Sombrio em Zumbi 1: empurrão de 1,5 m · 1 quadrado, ${stop}`,
    );
  });

  it('says how the save ended, and nothing of the roll to who reads none', () => {
    expect(text(offer({ result: HitRiderLogResult.SAVED, pushedFt: 0 }))).toBe(
      ' usou Puxão Sombrio em Zumbi 1: Zumbi 1 passou no teste e não saiu do lugar',
    );
    expect(text(offer({ result: HitRiderLogResult.FAILED }))).toBe(
      ' usou Puxão Sombrio em Zumbi 1: Zumbi 1 falhou no teste; empurrão de 3 m · 2 quadrados',
    );
  });

  it('leaves the move to the master without a map', () => {
    expect(text(offer({ pushedFt: 0, pushNoMap: true }))).toBe(
      ' usou Puxão Sombrio em Zumbi 1: o mestre posiciona a criatura, porque o combate não tem mapa',
    );
  });

  it('says a refusal', () => {
    const line = offer({
      choice: HitRiderChoice.DECLINE,
      result: HitRiderLogResult.DECLINED,
      pushedFt: 0,
    });
    expect(text(line)).toBe(' dispensou Puxão Sombrio em Zumbi 1');
  });

  it('says a creature that did not move, with the same list of what stops it', () => {
    const line = offer({ choice: HitRiderChoice.PULL, pushedFt: 0, pushStopped: true });
    expect(text(line)).toBe(
      ' usou Puxão Sombrio em Zumbi 1: não saiu do lugar: parede, porta, borda do mapa ou criatura',
    );
  });

  it('says a refusal of an unnamed feature', () => {
    const line = offer({
      choice: HitRiderChoice.DECLINE,
      result: HitRiderLogResult.DECLINED,
      sourceNamePt: '',
      pushedFt: 0,
    });
    expect(text(line)).toBe(' dispensou uma característica em Zumbi 1');
  });

  it('keeps an unnamed feature of an NPC apart from the monk', () => {
    expect(text(offer({ sourceNamePt: '' }))).toBe(
      ' usou uma característica em Zumbi 1: empurrão de 3 m · 2 quadrados',
    );
  });
});

describe('the parts of a weapon cantrip hit in the log (#868)', () => {
  it('names the weapon alone, the spell having its own line', () => {
    const line = logLine(
      create(CombatLogEntrySchema, {
        id: 'a',
        kind: CombatLogKind.ATTACK,
        actorLabel: 'Brisa',
        targetLabel: 'Zumbi 1',
        key: 'spell:x@mesa@equipment:dagger',
        damage: {
          amount: 5,
          status: PendingDamageStatus.APPLIED,
          parts: [
            {
              partKey: 'weapon',
              labelPt: 'Lâmina de Brasa com Adaga',
              diceCount: 1,
              diceSides: 4,
              faces: [2],
              flat: 3,
              sum: 2,
              counted: true,
            },
          ],
        },
      }),
      '',
      ctx,
    )!;
    expect(line.notes?.map(clean)).toContain('Adaga 1d4 (2) + 3 = 5');
  });
});

describe('the log line of the lasting effect a feature offered on a hit (#869)', () => {
  const line = (over: object = {}, master = false) =>
    logLine(
      create(CombatLogEntrySchema, {
        id: 'f',
        kind: CombatLogKind.HIT_RIDER,
        actorLabel: 'Brisa',
        targetLabel: 'Goblin 2',
        key: 'feature',
        hitRider: {
          choice: HitRiderChoice.APPLY,
          result: HitRiderLogResult.APPLIED,
          sourceNamePt: 'Frio nos Ossos',
          ...over,
        } as never,
      }),
      '',
      { master, players: new Set(['Brisa']) },
    )!;

  it.each([
    [{}, ' usou Frio nos Ossos em Goblin 2: aplicado'],
    [
      { result: HitRiderLogResult.SAVED },
      ' usou Frio nos Ossos em Goblin 2: Goblin 2 passou no teste',
    ],
    [
      { result: HitRiderLogResult.FAILED },
      ' usou Frio nos Ossos em Goblin 2: Goblin 2 falhou no teste; aplicado',
    ],
    [{ sourceNamePt: '' }, ' usou uma característica em Goblin 2: aplicado'],
    [{ choice: HitRiderChoice.DECLINE }, ' dispensou Frio nos Ossos em Goblin 2'],
  ])('says what the effect did, with no move (%o)', (over, said) => {
    expect(clean(line(over).text)).toBe(said);
  });

  it("adds the reason an immune target got nothing on the master's line, which alone carries it", () => {
    expect(clean(line({ noEffectPt: 'o alvo é imune à condição' }, true).text)).toBe(
      ' usou Frio nos Ossos em Goblin 2: aplicado, sem efeito (o alvo é imune à condição)',
    );
  });

  it('adds the reason after a passed save too', () => {
    const over = { result: HitRiderLogResult.SAVED, noEffectPt: 'o alvo é imune à condição' };
    expect(clean(line(over, true).text)).toBe(
      ' usou Frio nos Ossos em Goblin 2: Goblin 2 passou no teste, sem efeito (o alvo é imune à condição)',
    );
  });

  it.each([
    [{ noEffect: true }, false, ' usou Frio nos Ossos em Goblin 2: não teve efeito'],
    [
      { noEffect: true, result: HitRiderLogResult.FAILED },
      false,
      ' usou Frio nos Ossos em Goblin 2: Goblin 2 falhou no teste; não teve efeito',
    ],
    [
      { noEffect: true, noEffectReasonMaster: 'o alvo está protegido' },
      true,
      ' usou Frio nos Ossos em Goblin 2: não teve efeito (o alvo está protegido)',
    ],
  ])("says a ward's effect had none (%o)", (over, master, said) => {
    expect(clean(line(over, master).text)).toBe(said);
  });
});
