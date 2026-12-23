import { CombatantKind, ReactionKind } from '../../../gen/meurpg/play/v1/combat_pb';
import { masterWaitNote } from './auto-pass';
import { combatant, encounter, reactionWindow } from './combat-testing';
import { legendaryResistanceCard } from './legendary-resistance-card';
import { heldReason, reactionCards, windowsBarText } from './reaction-master';
import { masterQueue } from './reaction-queue';
import { holdingWindows, openWindows } from './reactions';

const offer = (id: string) => ({
  combatantId: id,
  label: id,
  d20: 1,
  total: 7,
  dc: 14,
  usesLeft: 3,
  usesPerDay: 3,
});

function resistance(id: string, holdsNothing: boolean, offers = ['Draco']) {
  return reactionWindow({
    id,
    kind: ReactionKind.LEGENDARY_RESISTANCE,
    holdsNothing,
    answerNow: true,
    trigger: {
      actorId: 'pen',
      actorLabel: 'Pensantus',
      actionNamePt: 'Bola de Fogo',
      spellKey: 'fireball',
    } as never,
    prompt: { case: 'legendaryResistance', value: { offers: offers.map(offer) } },
  } as never);
}

const combatants = [
  combatant({ id: 'pen', label: 'Pensantus', kind: CombatantKind.PLAYER }),
  combatant({ id: 'ogr', label: 'Ogro' }),
];
const quiet = resistance('quiet', true);
const combat = (...windows: ReturnType<typeof resistance>[]) =>
  encounter({ combatants, reactionWindows: windows } as never);

describe('a window that holds nothing', () => {
  it('holds no button, bar or turn, and stays for the master to answer', () => {
    const e = combat(quiet);
    expect(openWindows(e).map((w) => w.id)).toEqual(['quiet']);
    expect(holdingWindows(e)).toEqual([]);
    expect(heldReason(e)).toBe('');
    expect(windowsBarText(e)).toBe('');
    expect(masterWaitNote(e, {}, () => '')).toBe('');
    const queue = masterQueue(e);
    expect(queue.count).toBe(0);
    expect(queue.items.map((i) => [i.card.id, i.badge, i.waiting])).toEqual([
      ['quiet', 'Agora', ''],
    ]);
  });

  it('neither waits behind a window that holds nor holds the one that does', () => {
    const e = combat(quiet, resistance('held', false, ['Ignis']));
    expect(holdingWindows(e).map((w) => w.id)).toEqual(['held']);
    expect(windowsBarText(e)).toBe('Esperando a sua resposta');
    const queue = masterQueue(e);
    expect(queue.count).toBe(1);
    expect(queue.items.map((i) => [i.card.id, i.badge, i.waiting])).toEqual([
      ['held', 'Agora', ''],
      ['quiet', 'Agora', ''],
    ]);
  });

  it.each([
    ['a concentration save', ReactionKind.CONCENTRATION_SAVE, { case: undefined }, ''],
    ['the save of an effect', ReactionKind.EFFECT_SAVE, { case: 'effectSave', value: {} }, ''],
    ['the save of a zone', ReactionKind.EFFECT_SAVE, { case: 'effectSave', value: {} }, 'zone'],
  ])('takes %s that holds nothing out of the count and the order', (_, kind, prompt, zoneId) => {
    const other = reactionWindow({
      id: 'other',
      kind,
      holdsNothing: true,
      answerNow: true,
      reactorId: 'ogr',
      trigger: { actorId: 'pen', actorLabel: 'Pensantus', actionNamePt: '' } as never,
      prompt: prompt.case ? ({ case: prompt.case, value: { zoneId } } as never) : prompt,
    } as never);
    const e = combat(other, resistance('held', false, ['Ignis']));
    const queue = masterQueue(e);
    expect(queue.count).toBe(1);
    expect(queue.items.map((i) => [i.card.id, i.badge, i.waiting])).toEqual([
      ['held', 'Agora', ''],
      ['other', 'Agora', ''],
    ]);
  });

  it.each([
    [true, 'Esperando a sua reação: o Ogro pode usar Desmontar.'],
    [
      false,
      'Esperando a sua reação: o Ogro pode usar Desmontar. O jogador de Pensantus lê só “Esperando o mestre”.',
    ],
  ])('tells of a wait on a single card only when it holds (holdsNothing %s)', (nothing, text) => {
    const dismount = reactionWindow({
      id: 'dis',
      kind: ReactionKind.DISMOUNT,
      holdsNothing: nothing,
      answerNow: true,
      reactorId: 'ogr',
      reactorLabel: 'Ogro',
      trigger: { actorId: 'pen', actorLabel: 'Pensantus', actionNamePt: '' } as never,
    } as never);
    expect(reactionCards(combat(dismount))).toMatchObject([{ type: 'single', text }]);
  });

  it('says the spell was cast, for one creature and for more', () => {
    const one = legendaryResistanceCard(quiet, true);
    expect(one?.source).toBe(
      'Bola de Fogo de Pensantus · teste de resistência, CD 14. A magia já foi lançada; a falha desta criatura espera a sua resposta.',
    );
    expect(one?.footer).toBe('');
    const two = legendaryResistanceCard(resistance('two', true, ['Draco', 'Ignis']), true);
    expect(two?.source).toContain(
      'A magia já foi lançada; as falhas destas criaturas esperam a sua resposta.',
    );
  });
});
