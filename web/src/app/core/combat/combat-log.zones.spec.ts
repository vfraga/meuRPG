import { type MessageInitShape, create } from '@bufbuild/protobuf';

import {
  CombatLogEffectChange,
  CombatLogEffectSchema,
  type CombatLogEntry,
  CombatLogEntrySchema,
  CombatLogKind,
  CombatLogZoneMembersSchema,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { logLine } from './combat-log';

const effect = (fields: MessageInitShape<typeof CombatLogEffectSchema>): CombatLogEntry =>
  create(CombatLogEntrySchema, {
    id: 'x',
    kind: CombatLogKind.EFFECT,
    effect: create(CombatLogEffectSchema, {
      sourceKey: 'spell:moonbeam',
      sourceNamePt: 'Raio Lunar',
      targetLabels: ['Bartolo'],
      ...fields,
    }),
  });

const text = (e: CombatLogEntry, master = false) =>
  logLine(e, '', { master, players: new Set(['Bartolo', 'Tor']) })?.text.replace(/ /g, ' ');

describe('the log lines of spell zones', () => {
  it('says who came into and left an area, and who is near the burning side', () => {
    const e = effect({ change: CombatLogEffectChange.ZONE_MEMBERS_SET });
    e.zoneMembers = create(CombatLogZoneMembersSchema, {
      addedIds: ['g3'],
      removedIds: ['g1'],
      nearIds: ['g2'],
    });
    const labels = new Map([
      ['g1', 'Goblin 1'],
      ['g2', 'Goblin 2'],
      ['g3', 'Goblin 3'],
    ]);
    expect(logLine(e, '', { master: true, players: new Set(), labels })?.text).toBe(
      'Raio Lunar: Goblin 3 entrou; Goblin 2 ficou perto do lado que queima; Goblin 1 saiu.',
    );
  });

  it('says a zone moved, naming its caster', () => {
    expect(text(effect({ change: CombatLogEffectChange.ZONE_MOVED }))).toBe(
      'Raio Lunar de Bartolo mudou de lugar',
    );
    expect(
      text(effect({ change: CombatLogEffectChange.ZONE_MOVED, targetLabels: ['Cultista 1'] })),
    ).toBe('Raio Lunar da Cultista 1 mudou de lugar');
  });

  it('says a creature began its turn in a zone, and how the save went', () => {
    const fail = effect({
      change: CombatLogEffectChange.SAVE_FAILED,
      reason: 'zone_start',
      targetLabels: ['Tor'],
      abilityNamePt: 'Constituição',
    });
    expect(text(fail)).toBe('Tor começou o turno no Raio Lunar e falhou no teste de Constituição');
    const pass = effect({
      change: CombatLogEffectChange.SAVED,
      reason: 'zone_start',
      sourceNamePt: 'Teia',
      targetLabels: ['Tor'],
      abilityNamePt: 'Destreza',
    });
    expect(text(pass)).toBe('Tor começou o turno na Teia e passou no teste de Destreza');
  });

  it('says a creature was in the area at the cast, or ended its turn in it', () => {
    const cast = effect({
      change: CombatLogEffectChange.SAVE_FAILED,
      reason: 'zone_cast',
      sourceNamePt: 'Área Escorregadia',
      targetLabels: ['Tor'],
      abilityNamePt: 'Destreza',
    });
    expect(text(cast)).toBe(
      'Tor estava na Área Escorregadia quando a magia foi conjurada e falhou no teste de Destreza',
    );
    const end = effect({
      change: CombatLogEffectChange.SAVED,
      reason: 'zone_end',
      sourceNamePt: 'Área Escorregadia',
      targetLabels: ['Tor'],
      abilityNamePt: 'Destreza',
    });
    expect(text(end)).toBe(
      'Tor terminou o turno na Área Escorregadia e passou no teste de Destreza',
    );
  });

  it.each([
    ['failed', CombatLogEffectChange.SAVE_FAILED, 'falhou'],
    ['passed', CombatLogEffectChange.SAVED, 'passou'],
  ])('ends the line of a %s save in the damage the server sent (#1682)', (_, change, verb) => {
    const line = (fields: MessageInitShape<typeof CombatLogEffectSchema>) =>
      text(
        effect({
          change,
          reason: 'zone_enter',
          targetLabels: ['Tor'],
          abilityNamePt: 'Constituição',
          ...fields,
        }),
      );
    const head = `Tor entrou no Raio Lunar e ${verb} no teste de Constituição`;
    const radiant = { amount: 5, damageTypePt: 'radiante' };
    expect(line(radiant)).toBe(`${head}: 5 de dano radiante`);
    expect(line({ damageTypePt: 'radiante', awaitsRoll: true })).toBe(
      `${head}: o dano ainda vai ser rolado`,
    );
    expect(line({ ...radiant, discarded: true })).toBe(`${head}: 5 de dano radiante descartado`);
    expect(line({ discarded: true })).toBe(`${head}: o dano foi descartado`);
    expect(line({})).toBe(head);
  });

  it('ends a save made a success by Resistência Lendária in the damage, with one colon (#1682)', () => {
    const e = effect({
      change: CombatLogEffectChange.SAVED,
      reason: 'zone_enter',
      targetLabels: ['Draco'],
      abilityNamePt: 'Constituição',
      resisted: true,
      resistedLeft: 2,
      amount: 5,
      damageTypePt: 'radiante',
    });
    expect(text(e, true)).toBe(
      'O Draco falhou no teste de Constituição contra Raio Lunar e usou Resistência Lendária: sucesso (restam 2), 5 de dano radiante',
    );
  });

  it('says a creature came into a zone, with the numbers only for the master', () => {
    const e = effect({
      change: CombatLogEffectChange.SAVE_FAILED,
      reason: 'zone_enter',
      targetLabels: ['Goblin 2'],
      abilityNamePt: 'Constituição',
      d20: 9,
      total: 12,
      dc: 14,
    });
    // The rolling player reads the DC only when the server sent it (the table rule decides).
    expect(text(e)).toBe(
      'O Goblin 2 entrou no Raio Lunar e falhou no teste de Constituição (CD 14)',
    );
    const bare = effect({
      change: CombatLogEffectChange.SAVE_FAILED,
      reason: 'zone_enter',
      targetLabels: ['Goblin 2'],
      abilityNamePt: 'Constituição',
    });
    expect(text(bare)).toBe('O Goblin 2 entrou no Raio Lunar e falhou no teste de Constituição');
    expect(text(e, true)).toBe(
      'O Goblin 2 entrou no Raio Lunar e falhou no teste de Constituição (d20 9, total 12 contra CD 14)',
    );
  });

  it('says the damage of a zone that asks no save, with the way the creature met it', () => {
    const e = effect({
      change: CombatLogEffectChange.DAMAGE,
      reason: 'zone_enter',
      sourceNamePt: 'Nuvem de Adagas',
      targetLabels: ['Tor'],
      amount: 11,
      damageTypePt: 'cortante',
    });
    expect(text(e)).toBe('Tor entrou na Nuvem de Adagas: 11 de dano cortante');
  });

  it('says the damage of a creature that travelled through a zone', () => {
    const e = effect({
      change: CombatLogEffectChange.DAMAGE,
      reason: 'zone_move',
      sourceNamePt: 'Crescer Espinhos',
      targetLabels: ['Tor'],
      amount: 7,
      damageTypePt: 'perfurante',
    });
    expect(text(e)).toBe('Tor andou no Crescer Espinhos: 7 de dano perfurante');
  });

  it.each([
    ['zone_move', 'Crescer Espinhos', 'Tor andou no Crescer Espinhos: o dano ainda vai ser rolado'],
    ['zone_enter', 'Nuvem de Adagas', 'Tor entrou na Nuvem de Adagas: o dano ainda vai ser rolado'],
  ])('says a damage not rolled yet, never 0: %s', (reason, sourceNamePt, line) => {
    const e = effect({
      change: CombatLogEffectChange.DAMAGE,
      reason,
      sourceNamePt,
      targetLabels: ['Tor'],
      awaitsRoll: true,
      damageTypePt: 'perfurante',
    });
    expect(text(e)).toBe(line);
  });

  it.each([
    [12, 'Tor andou no Crescer Espinhos: 12 de dano perfurante descartado'],
    [0, 'Tor andou no Crescer Espinhos: o dano foi descartado'],
  ])('says a damage was discarded, never 0: %s', (amount, line) => {
    const e = effect({
      change: CombatLogEffectChange.DAMAGE,
      reason: 'zone_move',
      sourceNamePt: 'Crescer Espinhos',
      targetLabels: ['Tor'],
      discarded: true,
      amount,
      damageTypePt: 'perfurante',
    });
    expect(text(e)).toBe(line);
  });

  // The damage a mark opens when its bearer moves ("moved") is no zone meeting: the line names the spell.
  it.each([
    [{ awaitsRoll: true }, 'Tor se moveu: o dano de Lâmina de Brasa ainda vai ser rolado'],
    [{ discarded: true }, 'Tor se moveu: o dano de Lâmina de Brasa foi descartado'],
    [
      { discarded: true, amount: 5 },
      'Tor se moveu: 5 de dano trovejante de Lâmina de Brasa descartado',
    ],
  ])('says the damage of a marked creature that moved: %o', (fields, line) => {
    const e = effect({
      change: CombatLogEffectChange.DAMAGE,
      reason: 'moved',
      sourceNamePt: 'Lâmina de Brasa',
      targetLabels: ['Tor'],
      damageTypePt: 'trovejante',
      ...fields,
    });
    expect(text(e)).toBe(line);
  });

  it.each([
    ['concentration', 'Raio Lunar acabou em Bartolo: a concentração acabou'],
    ['duration', 'Raio Lunar acabou em Bartolo: o tempo da magia passou'],
    ['ended_by_master', 'Raio Lunar acabou em Bartolo: o mestre a encerrou'],
    ['left_area', 'Raio Lunar acabou em Bartolo: saiu da área'],
  ])('says why a zone ended: %s', (reason, line) => {
    expect(text(effect({ change: CombatLogEffectChange.ENDED, reason }))).toBe(line);
  });

  it('says a zone ended because its caster began another concentration spell', () => {
    expect(
      text(effect({ change: CombatLogEffectChange.ENDED, reason: 'concentration_replaced' })),
    ).toBe('Raio Lunar de Bartolo acabou: Bartolo começou outra magia de concentração');
  });

  it('keeps the old lines for an effect that is no zone', () => {
    expect(text(effect({ change: CombatLogEffectChange.ENDED }))).toBe(
      'Raio Lunar acabou em Bartolo',
    );
    expect(text(effect({ change: CombatLogEffectChange.SAVED, abilityNamePt: 'Destreza' }))).toBe(
      'Bartolo passou no teste de Destreza contra Raio Lunar',
    );
  });
});

describe('the log lines of the Flaming Sphere', () => {
  const save = (reason: string) =>
    effect({
      change: CombatLogEffectChange.SAVE_FAILED,
      sourceKey: 'spell:flaming-sphere',
      sourceNamePt: 'Esfera Flamejante',
      targetLabels: ['Goblin 2'],
      ability: 'dex',
      abilityNamePt: 'Destreza',
      reason,
    });

  it('says a turn ended near it, never inside it', () => {
    expect(text(save('zone_end'))).toBe(
      'O Goblin 2 terminou o turno perto da Esfera Flamejante e falhou no teste de Destreza',
    );
  });

  it('says who the sphere ran into', () => {
    expect(text(save('zone_ram'))).toBe(
      'O Goblin 2 levou a batida da Esfera Flamejante e falhou no teste de Destreza',
    );
  });
});
