import { create } from '@bufbuild/protobuf';
import { timestampFromMs } from '@bufbuild/protobuf/wkt';

import {
  HeldRollKind,
  HeldRollOfferSchema,
  ReadiedActionSchema,
  ReadiedKind,
} from '../../../gen/meurpg/play/v1/combat_pb';
import {
  isReleaseQuestion,
  type ReleaseFacts,
  ReleaseAsking,
  releaseTarget,
} from './release-question';
import { encounter, reactionWindow } from './combat-testing';

const sword = create(ReadiedActionSchema, {
  kind: ReadiedKind.ATTACK,
  actionKey: 'equipment:longsword',
});
const bolt = create(ReadiedActionSchema, {
  kind: ReadiedKind.SPELL,
  actionKey: 'spell:guiding-bolt',
});

const offer = (over: object = {}) =>
  create(HeldRollOfferSchema, {
    holdId: 'h1',
    kind: HeldRollKind.WEAPON_ATTACK,
    attackKey: 'equipment:longsword',
    targetId: 'z1',
    createdAt: timestampFromMs(3000),
    ...over,
  });
const spellOffer = (over: object = {}) =>
  offer({ kind: HeldRollKind.SPELL_ATTACK, attackKey: '', targetId: '', ...over });

const facts = (over: Partial<ReleaseFacts> = {}): ReleaseFacts => ({
  readied: sword,
  answered: new Set(),
  waitBeganAt: timestampFromMs(2000),
  sentTarget: undefined,
  ...over,
});

describe('isReleaseQuestion (#938)', () => {
  it("takes the question that came in the answer to the sheet's own call, whatever it says", () => {
    const held = offer({ attackKey: 'equipment:dagger', createdAt: timestampFromMs(1) });
    expect(isReleaseQuestion(held, facts({ answered: new Set(['h1']) }))).toBe(true);
  });

  it("takes the readied weapon's question held after the wait began", () => {
    expect(isReleaseQuestion(offer(), facts())).toBe(true);
    expect(isReleaseQuestion(offer({ createdAt: timestampFromMs(2000) }), facts())).toBe(true);
  });

  it('leaves a question held before the wait began, or with no wait begun or no time', () => {
    expect(isReleaseQuestion(offer({ createdAt: timestampFromMs(1000) }), facts())).toBe(false);
    expect(isReleaseQuestion(offer(), facts({ waitBeganAt: undefined }))).toBe(false);
    expect(isReleaseQuestion(offer({ createdAt: undefined }), facts())).toBe(false);
  });

  it('leaves another attack, and another target than the one sent', () => {
    expect(isReleaseQuestion(offer({ attackKey: 'equipment:dagger' }), facts())).toBe(false);
    expect(isReleaseQuestion(offer(), facts({ sentTarget: 'z2' }))).toBe(false);
    expect(isReleaseQuestion(offer(), facts({ sentTarget: 'z1' }))).toBe(true);
  });

  it("takes a spell's question for a readied spell held after the wait began", () => {
    expect(isReleaseQuestion(spellOffer(), facts({ readied: bolt, sentTarget: 'z1' }))).toBe(true);
  });

  it("takes a readied spell's question when the release has no wait or no time: nothing else asks it", () => {
    const noWait = facts({ readied: bolt, waitBeganAt: undefined });
    expect(isReleaseQuestion(spellOffer(), noWait)).toBe(true);
    const noTime = spellOffer({ createdAt: undefined });
    expect(isReleaseQuestion(noTime, facts({ readied: bolt }))).toBe(true);
  });

  it("leaves a spell's question for a weapon, for a wait that had not begun, or of another kind", () => {
    expect(isReleaseQuestion(spellOffer(), facts())).toBe(false);
    const before = spellOffer({ createdAt: timestampFromMs(1000) });
    expect(isReleaseQuestion(before, facts({ readied: bolt }))).toBe(false);
    const save = spellOffer({ kind: HeldRollKind.CONCENTRATION_SAVE });
    expect(isReleaseQuestion(save, facts({ readied: bolt }))).toBe(false);
    expect(isReleaseQuestion(spellOffer(), facts({ readied: undefined }))).toBe(false);
  });
});

describe('ReleaseAsking (#938)', () => {
  const window = (waitBeganAt?: ReturnType<typeof timestampFromMs>) =>
    reactionWindow({ id: 'w1', waitBeganAt } as never);

  it("reads the window's wait from the combat, and keeps it once the window is gone", () => {
    const release = new ReleaseAsking(sword, window());
    expect(release.owns(offer(), null)).toBe(false);
    const open = encounter({ reactionWindows: [window(timestampFromMs(2000))] } as never);
    expect(release.owns(offer(), open)).toBe(true);
    expect(release.owns(offer(), encounter({ reactionWindows: [] } as never))).toBe(true);
  });

  it('remembers the target sent and the holds its calls answered with', () => {
    const release = new ReleaseAsking(sword, window(timestampFromMs(2000)));
    release.sending('z2');
    expect(release.owns(offer(), null)).toBe(false);
    release.answeredWith('h1');
    expect(release.owns(offer(), null)).toBe(true);
  });
});

describe('releaseTarget (#938)', () => {
  it('is the creature picked, else the only one chosen, and none of several', () => {
    expect(releaseTarget('z1', ['z2', 'z3'])).toBe('z1');
    expect(releaseTarget(null, ['z2', 'z2'])).toBe('z2');
    expect(releaseTarget(null, ['z2', 'z3'])).toBe('');
    expect(releaseTarget(null, [])).toBeUndefined();
  });
});
