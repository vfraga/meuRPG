import { create } from '@bufbuild/protobuf';
import { Code, ConnectError } from '@connectrpc/connect';

import {
  EncounterStatus,
  HeldRollKind,
  HeldRollOfferSchema,
  ReactionKind,
  ReactionWaitSchema,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { CastBefore, CastHeld, type CastWait, CastWaitWatch, castWaitState } from './cast-wait';
import { combatant, encounter, reactionWindow } from './combat-testing';
import { RULE_CANCELLED } from './rule-warning';

const wait = create(ReactionWaitSchema, { titlePt: 'Esperando o mestre' });
const caster = (over: Record<string, unknown> = {}) =>
  combatant({ id: 'p', label: 'Elowen', mine: true, ...over });
const at = (over: Record<string, unknown> = {}, who = caster()) =>
  encounter({ id: 'e', reactionWait: wait, combatants: [who], ...over } as never);

const windowOf = (kind: ReactionKind, id = 'r', groupId = 'g', over: object = {}) =>
  reactionWindow({ id, kind, groupId, reactorIsPlayer: true, ...over } as never);
const asked = { reactionWindows: [windowOf(ReactionKind.COUNTERSPELL)] };

const held = (release = false, encounterAt = at()): CastWait => ({
  before: encounterAt,
  casterId: 'p',
  release,
});

const kind = (w: CastWait, now: ReturnType<typeof at> | null) => castWaitState(w, now).kind;

describe('castWaitState', () => {
  it('reads the combat the reply brought as any other copy: with no reaction_wait the wait is over', () => {
    const w = held(false, at({ reactionWait: undefined }));
    expect(kind(w, w.before)).toBe('answered');
  });

  it('waits while a newer combat still waits and the caster used nothing', () => {
    expect(kind(held(), at())).toBe('waiting');
  });

  const sent = (before: CastBefore, key: string, now: ReturnType<typeof at>, end: unknown) =>
    before
      .send(key, now, () =>
        end instanceof Error ? Promise.reject(end) : Promise.resolve(end as symbol),
      )
      .catch(() => undefined);
  const lost = new ConnectError('gone', Code.Unavailable);
  const refused = new ConnectError('no', Code.InvalidArgument);

  it('keeps the first copy of a key through its retries, and another key takes its own', async () => {
    const before = new CastBefore();
    const [first, later] = [at(), at({}, caster({ actionUsed: true }))];
    await sent(before, 'k', first, lost);
    await sent(before, 'k', later, new CastHeld(later));
    expect(before.of(later)).toBe(first);
    await sent(before, 'k2', later, lost);
    expect(before.of(first)).toBe(later);
  });

  it("keeps the copy after the server's own failure: the cast may be stored", async () => {
    const before = new CastBefore();
    const [first, later] = [at(), at({}, caster({ actionUsed: true }))];
    await sent(before, 'k', first, new ConnectError('internal', Code.Internal));
    await sent(before, 'k', later, new CastHeld(later));
    expect(before.of(later)).toBe(first);
  });

  it.each([
    ['a refusal', refused],
    ['a cancelled rule warning', RULE_CANCELLED],
  ])('forgets the copy after %s: the next send of the key takes its own', async (_, end) => {
    const before = new CastBefore();
    const [first, later] = [at(), at({}, caster({ actionUsed: true }))];
    await sent(before, 'k', first, end);
    await sent(before, 'k', later, lost);
    expect(before.of(first)).toBe(later);
  });

  it('is answered by a newer combat with no reaction_wait', () => {
    expect(kind(held(), at({ reactionWait: undefined }))).toBe('answered');
  });

  it.each([
    ['action', { actionUsed: true }],
    ['bonus action', { bonusActionUsed: true }],
  ])('is answered by the %s used since the cast, even with another wait open', (_, over) => {
    expect(kind(held(), at({}, caster(over)))).toBe('answered');
  });

  it('keeps waiting for what was already used at the cast', () => {
    const w = held(false, at({}, caster({ actionUsed: true })));
    expect(kind(w, at({}, caster({ actionUsed: true })))).toBe('waiting');
  });

  it('reads the reaction for a release, and only for a release', () => {
    const used = at({}, caster({ reactionUsed: true }));
    expect(kind(held(true), used)).toBe('answered');
    expect(kind(held(false), used)).toBe('waiting');
    expect(kind(held(true), at({}, caster({ actionUsed: true })))).toBe('waiting');
  });

  it("asks the caster's own d20 before anything else", () => {
    const offer = create(HeldRollOfferSchema, { holdId: 'h1', kind: HeldRollKind.SPELL_ATTACK });
    const state = castWaitState(
      held(),
      at({ reactionWait: undefined }, caster({ heldRollOffer: offer })),
    );
    expect(state).toEqual({ kind: 'question', offer });
  });

  it('leaves the question of another roll of the caster alone: it is not the cast’s', () => {
    const offer = create(HeldRollOfferSchema, { holdId: 'h2', kind: HeldRollKind.CONTEST });
    const state = castWaitState(
      held(),
      at({ reactionWait: undefined }, caster({ heldRollOffer: offer })),
    );
    expect(state).toEqual({ kind: 'answered' });
  });

  it.each([
    ['no combat', null],
    ['a combat that ended', at({ status: EncounterStatus.ENDED })],
    ['another combat', at({ id: 'other' })],
  ])('is over with %s', (_, now) => {
    expect(kind(held(), now)).toBe('ended');
  });
});

describe('CastWaitWatch', () => {
  it('has no card before a cast is held, then says the same words to any player, a release ending at "responder."', () => {
    const now = at();
    const watch = new CastWaitWatch(() => now, false);
    expect(watch.card()).toBeNull();
    watch.hold(held(false, now));
    expect(watch.card()).toEqual({
      icon: 'hourglass_top',
      title: 'Esperando o mestre',
      detail: 'A sua conjuração se resolve quando ele responder. Nada foi gasto até lá.',
    });
    const release = new CastWaitWatch(() => now, false);
    release.hold(held(true, now));
    expect(release.card()?.detail).toBe('A sua conjuração se resolve quando ele responder.');
  });

  it('says the same whatever holds the cast', () => {
    const cards = [
      'Esperando o mestre',
      'Esperando a reação de Sálvia',
      'Esperando a reação de Mago',
    ].map((titlePt) => {
      const now = at({ reactionWait: create(ReactionWaitSchema, { titlePt }) });
      const watch = new CastWaitWatch(() => now, false);
      watch.hold(held(false, now));
      return watch.card();
    });
    expect(cards[1]).toEqual(cards[0]);
    expect(cards[2]).toEqual(cards[0]);
  });

  it('names for the master who is awaited as the band does: initiative order, the NPC by name', () => {
    const of = (id: string, reactorId: string, reactorLabel: string) =>
      windowOf(ReactionKind.COUNTERSPELL, id, id, {
        reactorId,
        reactorLabel,
        reactorIsPlayer: false,
      });
    const now = at({
      reactionWait: create(ReactionWaitSchema, { titlePt: 'Esperando a sua reação' }),
      combatants: [
        combatant({ id: 'z', label: 'Mago 2' }),
        combatant({ id: 'a', label: 'Mago 1' }),
      ],
      reactionWindows: [of('w1', 'a', 'Mago 1'), of('w2', 'z', 'Mago 2')],
    });
    const master = new CastWaitWatch(() => now, true);
    master.hold(held(false, now));
    expect(master.card()?.title).toBe('Esperando a sua reação: Mago 2 e Mago 1');
  });

  it("gives the master the server's title with nobody listed, or a plain one, and the master's line", () => {
    const named = at({
      reactionWait: create(ReactionWaitSchema, { titlePt: 'Esperando a reação de Elowen' }),
    });
    const master = new CastWaitWatch(() => named, true);
    master.hold(held(false, named));
    expect(master.card()).toEqual({
      icon: 'hourglass_top',
      title: 'Esperando a reação de Elowen',
      detail: 'Nada foi gasto até a resposta.',
    });
    const quiet = at({ reactionWait: create(ReactionWaitSchema, {}) });
    const other = new CastWaitWatch(() => quiet, true);
    other.hold(held(false, quiet));
    expect(other.card()?.title).toBe('Esperando uma resposta');
  });

  const masterDetail = (release: boolean, over: Record<string, unknown>) => {
    const now = at(over);
    const watch = new CastWaitWatch(() => now, true);
    watch.hold(held(release, now));
    return watch.card()?.detail;
  };
  const question = 'A pergunta está em “Reações a uma magia”, no turno.';

  it('leaves "Nada foi gasto" out of the master’s line on a release: the slot went at the readying', () => {
    expect(masterDetail(true, asked)).toBe(question);
    expect(masterDetail(true, {})).toBe('');
  });

  it.each([
    ['nothing but the master’s check', [windowOf(ReactionKind.MASTER_CHECK)]],
    ['Cutting Words on the spell attack', [windowOf(ReactionKind.FEATURE)]],
    [
      'a Counterspell grouped under an attack’s title',
      [windowOf(ReactionKind.SHIELD, 'a'), windowOf(ReactionKind.COUNTERSPELL, 'b')],
    ],
  ])('does not send the master to “Reações a uma magia” with %s', (_, reactionWindows) => {
    expect(masterDetail(false, { reactionWindows })).toBe('Nada foi gasto até a resposta.');
  });

  it.each([
    ['an NPC counterspeller alone, a card with no heading', { reactorIsPlayer: false }],
    ['a player whose answer came to the master', { unanswered: true }],
  ])('does not send the master to the heading with %s', (_, over) => {
    const reactionWindows = [windowOf(ReactionKind.COUNTERSPELL, 'r', 'g', over)];
    expect(masterDetail(false, { reactionWindows })).toBe('Nada foi gasto até a resposta.');
  });

  it('says where the question is when one of the groups is the Counterspell’s', () => {
    const reactionWindows = [
      windowOf(ReactionKind.SHIELD, 'a', 'g1'),
      windowOf(ReactionKind.COUNTERSPELL, 'b', 'g2'),
    ];
    expect(masterDetail(false, { reactionWindows })).toBe(
      `Nada foi gasto até a resposta. ${question}`,
    );
  });

  it('says the answer came, and off turn says to go back to the session', () => {
    const cast = at();
    const done = at({ reactionWait: undefined });
    for (const [release, detail] of [
      [false, 'Volte à sua vez para ver como ficou.'],
      [true, 'Volte à sessão para ver como ficou.'],
    ] as const) {
      const watch = new CastWaitWatch(() => done, false);
      watch.hold(held(release, cast));
      expect(watch.card()).toEqual({ icon: 'info', title: 'A resposta veio', detail });
    }
  });
});
