import { create } from '@bufbuild/protobuf';

import {
  CombatantKind,
  type Encounter,
  HeldRollKind,
  ReactionKind,
  ReactionRollKind,
  ReactionWaitSchema,
  type ReactionWindow,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { masterWaitNote } from './auto-pass';
import { CastWaitWatch } from './cast-wait';
import { combatant, encounter, reactionWindow } from './combat-testing';
import { awaitedLine, heldReason } from './reaction-bar';

const player = (id: string, label: string) => combatant({ id, label, kind: CombatantKind.PLAYER });

/** In initiative order. */
const combatants = [
  player('t', 'Toren'),
  player('pen', 'Pensantus'),
  player('nael', 'Nael'),
  player('brisa', 'Brisa'),
  player('sal', 'Sálvia'),
  player('elo', 'Elowen'),
  combatant({ id: 'm1', label: 'Mago 1' }),
  combatant({ id: 'hob', label: 'Hobgoblin' }),
  ...[1, 2, 3, 4, 5].map((n) => combatant({ id: `g${n}`, label: `Goblin ${n}` })),
];

const labelOf = (id: string) => combatants.find((c) => c.id === id)!.label;

const windowOf = (reactorId: string, over: Record<string, unknown> = {}) =>
  reactionWindow({
    id: `w-${reactorId}`,
    kind: ReactionKind.COUNTERSPELL,
    reactorId,
    reactorLabel: labelOf(reactorId),
    reactorIsPlayer: !['m1', 'hob'].includes(reactorId) && !/^g\d$/.test(reactorId),
    ...over,
  } as never);

const late = (reactorId: string) => windowOf(reactorId, { unanswered: true });

/** Repreensão Infernal's aggressor's save: the master's own roll. */
const roll = windowOf('sal', {
  id: 'save',
  kind: ReactionKind.HELLISH_REBUKE,
  secondStep: true,
  prompt: { case: 'hellishRebukeSave', value: { aggressorLabel: 'Hobgoblin' } },
});

/** An opportunity offer and the window the server lists for it. */
function offer(reactorId: string, moverId = 'hob') {
  const id = `o-${reactorId}`;
  return {
    offer: {
      id,
      reactorId,
      reactorLabel: labelOf(reactorId),
      moverId,
      forYou: true,
    } as never,
    window: windowOf(reactorId, { id, kind: ReactionKind.OPPORTUNITY }),
  };
}

function table(windows: ReactionWindow[], offers: ReturnType<typeof offer>[] = []): Encounter {
  return encounter({
    combatants,
    reactionWindows: [...windows, ...offers.map((o) => o.window)],
    opportunityOffers: offers.map((o) => o.offer),
    reactionWait: create(ReactionWaitSchema, { titlePt: 'Esperando o mestre' }),
  } as never);
}

const band = (e: Encounter, left: Record<string, number> = {}) => masterWaitNote(e, left);

describe('who the table waits for', () => {
  it("puts the master's own roll before a late player, with no clock", () => {
    const e = table([late('pen'), roll]);
    expect(band(e, { 'w-pen': 5 })).toBe('Falta o teste do Hobgoblin e responder por Pensantus');
  });

  it("names a player who is not late next to the master's roll", () => {
    const e = table([windowOf('brisa'), roll]);
    expect(band(e, { 'w-brisa': 5 })).toBe('Falta o teste do Hobgoblin e a reação de Brisa');
  });

  it('names the players of two opportunity offers, by the character, with no clock', () => {
    const e = table([], [offer('brisa'), offer('t')]);
    expect(band(e)).toBe('Esperando a reação de Toren e Brisa');
  });

  /** A window on the roll of an offer's attack: `reactor` answers the hit of `actor`. */
  const onRoll = (reactor: string, actor: string) =>
    windowOf(reactor, {
      trigger: { actorId: actor, targetId: reactor, rollKind: ReactionRollKind.ATTACK },
    });

  it("names the reactor alone when a player's rolled offer waits on a window", () => {
    const e = table([onRoll('hob', 't')], [offer('t')]);
    expect(band(e)).toBe('Esperando a sua reação: Hobgoblin');
  });

  it("names the reactor alone when the master's rolled offer waits on a window", () => {
    const e = table([onRoll('brisa', 'm1')], [offer('m1', 'brisa')]);
    expect(band(e)).toBe('Esperando a reação de Brisa');
  });

  it('keeps an offer that waits on its roller own die', () => {
    const e = table([], [offer('t')]);
    e.combatants[0] = combatant({
      id: 't',
      label: 'Toren',
      kind: CombatantKind.PLAYER,
      heldRollOffer: { kind: HeldRollKind.WEAPON_ATTACK, targetId: 'hob' } as never,
    });
    expect(band(e)).toBe('Esperando a reação de Toren');
  });

  it('joins an offer and a window', () => {
    const e = table([windowOf('brisa')], [offer('t')]);
    expect(band(e)).toBe('Esperando a reação de Toren e Brisa');
  });

  it("joins the master's creature and a player", () => {
    const e = table([windowOf('brisa'), windowOf('m1')]);
    expect(band(e)).toBe('Falta a sua reação (Mago 1) e a reação de Brisa');
  });

  it("joins the master's question and a player", () => {
    const check = windowOf('m1', {
      id: 'check',
      kind: ReactionKind.MASTER_CHECK,
      reactorId: '',
      reactorLabel: '',
    });
    const e = table([check, windowOf('brisa')]);
    expect(band(e)).toBe('Falta a sua resposta e a reação de Brisa');
  });

  it('opens with the group of who comes first in initiative', () => {
    const e = table([late('brisa'), windowOf('t')]);
    expect(band(e)).toBe('Falta a reação de Toren e responder por Brisa');
  });

  it('counts in each group the ones of that group left out', () => {
    const e = table([
      late('pen'),
      ...['t', 'nael', 'brisa', 'sal', 'elo'].map((id) => windowOf(id)),
    ]);
    expect(band(e)).toBe('Falta a reação de Toren, Nael e mais 3, e responder por Pensantus');
  });

  it('gives each group its own room', () => {
    const e = table([late('pen'), ...['nael', 'brisa', 'sal', 'elo'].map((id) => windowOf(id))]);
    expect(band(e)).toBe('Falta responder por Pensantus e a reação de Nael, Brisa e mais 2');
  });

  it("cuts the names of the master's creatures too", () => {
    const goblins = [1, 2, 3, 4, 5].map((n) => windowOf(`g${n}`));
    expect(band(table(goblins))).toBe(
      'Esperando a sua reação: Goblin 1, Goblin 2, Goblin 3 e mais 2',
    );
    expect(band(table([...goblins, windowOf('brisa')]))).toBe(
      'Falta a sua reação (Goblin 1, Goblin 2, Goblin 3 e mais 2), e a reação de Brisa',
    );
  });

  it('says how many more when the names do not fit', () => {
    const ids = ['elo', 'sal', 'brisa', 'nael', 'pen', 't'];
    const e = table(ids.map((id) => windowOf(id)));
    expect(band(e)).toBe('Esperando a reação de Toren, Pensantus, Nael, Brisa e mais 2');
  });

  it('counts the ones left out after the roll and both groups', () => {
    const e = table([
      roll,
      late('t'),
      windowOf('pen'),
      windowOf('nael'),
      windowOf('brisa'),
      windowOf('sal'),
    ]);
    expect(band(e)).toBe(
      'Falta o teste do Hobgoblin, responder por Toren e a reação de Pensantus e mais 3',
    );
  });

  it('drops the line that names the readied player alone when another is awaited', () => {
    const readied = windowOf('pen', { kind: ReactionKind.READIED });
    const e = table([readied, windowOf('brisa')]);
    expect(band(e, { 'w-pen': 10, 'w-brisa': 24 })).toBe(
      'Esperando a reação de Pensantus e Brisa · passa sozinho em 10 s',
    );
  });

  it('holds an action with the same sentence when two are awaited', () => {
    const e = table([windowOf('brisa'), windowOf('pen')]);
    expect(heldReason(e)).toBe('Esperando a reação de Pensantus e Brisa.');
  });

  it("holds an action with the master's own roll sentence, also alone", () => {
    expect(heldReason(table([roll]))).toBe('Falta o teste do Hobgoblin.');
  });

  it('says the same on the band, on a sheet and on the card of a cast that waits', () => {
    const e = table([late('pen')], [offer('t')]);
    const said = 'Falta a reação de Toren e responder por Pensantus';
    expect(band(e)).toBe(said);
    expect(awaitedLine(e, true)).toBe(`${said}.`);
    const card = new CastWaitWatch(() => e, true);
    card.hold({ before: e, casterId: 't', release: false });
    expect(card.card()?.title).toBe(said);
  });
});
