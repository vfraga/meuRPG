import {
  ActionEconomy,
  DisabledReasonCode,
  Recharge,
} from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { cantripAttack, off, slot, spell, turnOptions } from './npc-spells-testing';
import { hasSpells, npcSpellView } from './npc-spells-view';

const bonus = { economy: ActionEconomy.BONUS_ACTION };
const limit = (name: string) => ({
  enabled: false,
  reason: {
    code: DisabledReasonCode.BONUS_ACTION_SPELL_LIMIT,
    textPt: `Você já conjurou uma magia de ação bônus neste turno: ${name} não cabe, só um truque de 1 ação.`,
  },
});
const innate = (atWill: boolean, usesLeft = 0) => ({
  slots: [],
  grant: {
    sourceKey: 'creature:drow#innate-spellcasting',
    sourceNamePt: 'Conjuração inata',
    atWill,
    usesLeft,
    usesCost: 1,
    alsoWithSlot: false,
  },
});

describe('npc spells view', () => {
  it('has spells when the options hold one, a save cantrip included, and none with attacks alone', () => {
    expect(hasSpells(null)).toBe(false);
    expect(hasSpells(turnOptions([], [cantripAttack('spell:fire-bolt', 'Raio de Fogo')]))).toBe(
      false,
    );
    expect(
      hasSpells(turnOptions([], [cantripAttack('spell:sacred-flame', 'Chama Sagrada', 11)])),
    ).toBe(true);
    expect(hasSpells(turnOptions([spell('spell:light', 'Luz', 0)]))).toBe(true);
  });

  it('groups by level with the save cantrips among the cantrips, and names each line in words', () => {
    const v = npcSpellView(
      turnOptions(
        [
          spell('spell:light', 'Luz', 0),
          spell('spell:command', 'Comando', 1),
          spell('spell:shield-of-faith', 'Escudo da Fé', 1, { ...bonus, concentration: true }),
        ],
        [cantripAttack('spell:sacred-flame', 'Chama Sagrada', 11)],
        [slot(1, 2, 4)],
      ),
    );
    expect(v.count).toBe(4);
    expect(v.groups.map((g) => g.title)).toEqual(['Truques', '1º']);
    expect(v.groups[0].rows.map((r) => r.name)).toEqual(['Chama Sagrada', 'Luz']);
    expect(v.groups[0]).toMatchObject({ unit: '', foldedLead: '2 magias' });
    expect(v.groups[0].openText).toBe('à vontade');
    expect(v.groups[1]).toMatchObject({ unit: 'nível,', foldedLead: '2 livres de 4, 2 magias' });
    expect(v.groups[1].dots).toEqual({ total: 4, used: 2 });
    expect(v.groups[1].openText).toBe('2 livres de 4');
    expect(v.groups[1].rows[1]).toMatchObject({
      words: '1º nível, ação bônus, concentração',
      marks: 'ação bônus, concentração',
    });
    expect(v.groups[0].rows[0]).toMatchObject({ words: 'truque, 1 ação', marks: '' });
    expect(v.groups[0].rows[0].ref).toBe('spell:sacred-flame');
  });

  it('keeps a row on with the gavel when only the economy is spent, and says why once', () => {
    const v = npcSpellView(
      turnOptions(
        [
          spell('spell:a', 'Arma Espiritual', 2, {
            ...bonus,
            ...off(DisabledReasonCode.BONUS_ACTION_USED),
          }),
          spell('spell:b', 'Imobilizar Pessoa', 2, limit('Imobilizar Pessoa')),
          spell('spell:c', 'Invisibilidade', 2, limit('Invisibilidade')),
        ],
        [],
        [slot(2, 3, 3)],
      ),
    );
    expect(v.warning).toBe(
      'Ação bônus já usada · Só um truque junto com uma magia de ação bônus. O app avisa antes de conjurar.',
    );
    expect(v.groups[0].rows.map((r) => [r.may, r.off, r.spent])).toEqual([
      [true, false, true],
      [true, false, false],
      [true, false, false],
    ]);
  });

  it('says where the slot comes from when a level has none free but a higher one has', () => {
    const v = npcSpellView(
      turnOptions(
        [
          spell('spell:command', 'Comando', 1, {
            slots: [{ level: 2, pact: false, free: 3, total: 3 }],
          }),
        ],
        [],
        [slot(1, 0, 4), slot(2, 3, 3)],
      ),
    );
    expect(v.groups[0].sub).toBe('Sem espaço de 1º: gasta um de 2º.');
    expect(v.groups[0].off).toBe(false);
  });

  it('mutes a level with no slot that serves, and turns its rows off', () => {
    const v = npcSpellView(
      turnOptions(
        [spell('spell:a', 'Arma Espiritual', 2, { slots: [], ...off(DisabledReasonCode.NO_SLOT) })],
        [],
        [slot(2, 0, 3)],
      ),
    );
    expect(v.groups[0]).toMatchObject({ off: true, sub: 'Sem espaço' });
    expect(v.groups[0].rows[0]).toMatchObject({ off: true, may: false, noSlot: true, note: '' });
  });

  it('turns a row off with its reason for what the warning does not cover', () => {
    const v = npcSpellView(
      turnOptions([spell('spell:light', 'Luz', 0, off(DisabledReasonCode.SURPRISED))]),
    );
    expect(v.groups[0].rows[0]).toMatchObject({ off: true, may: false, note: 'Surpresa' });
    expect(v.warning).toBe('');
  });

  it('groups innate casting by "À vontade" and "Por dia", with the uses on the row', () => {
    const v = npcSpellView(
      turnOptions([
        spell('spell:dancing-lights', 'Globos de Luz', 0, innate(true)),
        spell('spell:darkness', 'Escuridão', 2, innate(false, 1)),
        spell('spell:faerie-fire', 'Fogo das Fadas', 1, {
          ...innate(false, 0),
          enabled: false,
          reason: { code: DisabledReasonCode.NO_USES, recharge: Recharge.LONG_REST },
        }),
      ]),
    );
    expect(v.groups.map((g) => g.title)).toEqual(['À vontade', 'Por dia']);
    expect(v.groups[0].rows[0].note).toBe('');
    expect(v.groups[1].openText).toBe('usos de cada magia');
    expect(v.groups[1].rows[0].note).toBe('1 uso');
    expect(v.groups[1].rows[1]).toMatchObject({
      off: true,
      note: 'Sem usos: volta num descanso longo',
    });
  });

  it('keeps reactions, long casting times and attack cantrips out of the rows, under "Fora desta lista"', () => {
    const v = npcSpellView(
      turnOptions(
        [
          spell('spell:counterspell', 'Contramágica', 3, {
            economy: ActionEconomy.REACTION,
            ...off(DisabledReasonCode.REACTION_ONLY),
          }),
          spell('spell:shield', 'Escudo Arcano', 1, {
            economy: ActionEconomy.REACTION,
            ...off(DisabledReasonCode.REACTION_ONLY_WHEN_HIT),
          }),
          spell('spell:identify', 'Identificação', 1, {
            economy: ActionEconomy.UNSPECIFIED,
            ...off(DisabledReasonCode.CASTING_TIME_TOO_LONG),
          }),
        ],
        [
          cantripAttack('spell:fire-bolt', 'Raio de Fogo'),
          cantripAttack('spell:shocking-grasp', 'Toque Chocante'),
        ],
      ),
    );
    expect(v.groups).toEqual([]);
    expect(v.leftOutCount).toBe(5);
    expect(v.leftOut.map((l) => `${l.lead} ${l.text}`)).toEqual([
      'Em “Ataques e ações”: Raio de Fogo, Toque Chocante. Rolam ataque.',
      'Reação: Contramágica (3º). Só quando o gatilho acontecer.',
      'Reação: Escudo Arcano (1º). Quando ele for atingido, o app pergunta se quer usar.',
      'Demora demais para um combate: Identificação (1º).',
    ]);
  });

  it('says why on a row the level line does not speak for', () => {
    const none = { slots: [], ...off(DisabledReasonCode.NO_SLOT) };
    const v = npcSpellView(
      turnOptions(
        [
          spell('spell:command', 'Comando', 1, none),
          spell('spell:bless', 'Bênção', 1, { ...innate(false, 1), slots: [] }),
        ],
        [],
        [slot(1, 0, 4)],
      ),
    );
    const level = v.groups.find((g) => g.id === 'l1')!;
    expect(level.off).toBe(true);
    const mixed = npcSpellView(
      turnOptions(
        [
          spell('spell:command', 'Comando', 1, none),
          spell('spell:bless', 'Bênção', 1, {
            slots: [],
            grant: { sourceKey: 'item:x', sourceNamePt: 'Graça', usesLeft: 1, usesCost: 1 },
          }),
        ],
        [],
        [slot(1, 0, 4)],
      ),
    ).groups[0];
    expect(mixed).toMatchObject({ off: false, sub: '' });
    expect(mixed.rows[0]).toMatchObject({ off: true, noSlot: false, note: 'Sem espaço' });
  });

  it('lets a reason other than the slots win over "Sem espaço"', () => {
    const v = npcSpellView(
      turnOptions(
        [
          spell('spell:command', 'Comando', 1, {
            slots: [],
            ...off(DisabledReasonCode.INCAPACITATED),
          }),
        ],
        [],
        [slot(1, 0, 4)],
      ),
    );
    expect(v.groups[0]).toMatchObject({ off: false, sub: '' });
    expect(v.groups[0].rows[0]).toMatchObject({ noSlot: false, note: 'Você não pode agir.' });
  });

  it('keeps the sentence of Escudo Arcano when the turn gate turns everything off', () => {
    const v = npcSpellView(
      turnOptions([
        spell('spell:shield', 'Escudo Arcano', 1, {
          economy: ActionEconomy.REACTION,
          ...off(DisabledReasonCode.INCAPACITATED),
        }),
      ]),
    );
    expect(v.leftOut.map((l) => l.text)).toEqual([
      'Escudo Arcano (1º). Quando ele for atingido, o app pergunta se quer usar.',
    ]);
  });

  it('says what the pact slots give on a level without slots of its own', () => {
    const v = npcSpellView(
      turnOptions(
        [
          spell('spell:command', 'Comando', 1, {
            slots: [{ level: 3, pact: true, free: 1, total: 2 }],
          }),
        ],
        [],
        [{ ...slot(3, 1, 2), pact: true }],
      ),
    );
    expect(v.groups[0]).toMatchObject({
      openText: 'Espaços de pacto de 3º: 1 livre de 2',
      foldedLead: 'Espaços de pacto de 3º: 1 livre de 2, 1 magia',
      dots: null,
      sub: '',
    });
  });
});

describe("npc spells view and a stat block's spell attack (#1814)", () => {
  const touch = cantripAttack('monster:lamia#intoxicating-touch', 'Toque Inebriante');

  it('does not call it a cantrip left out of the list, nor count it', () => {
    const v = npcSpellView(
      turnOptions([], [touch, cantripAttack('spell:fire-bolt', 'Raio de Fogo')]),
    );
    expect(v.leftOut.map((l) => l.text)).toEqual(['Raio de Fogo. Rola ataque.']);
    expect(v.leftOutCount).toBe(1);
    expect(npcSpellView(turnOptions([], [touch])).leftOut).toEqual([]);
  });
});
