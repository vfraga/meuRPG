import { timestampFromMs } from '@bufbuild/protobuf/wkt';
// The step where the master rolls a player's readied action (#938), driven through the whole combat view: it survives the queue
// being drawn somewhere else, and while it is open the server holds its window's pass.
import { create } from '@bufbuild/protobuf';

import {
  AttackTargetsSchema,
  CombatantKind,
  CombatantSide,
  ReactionBusy,
  ReactionKind,
  ReadiedActionSchema,
  ReadiedKind,
  ReadiedStatus,
  TargetInReachSchema,
} from '../../../../gen/meurpg/play/v1/combat_pb';
import {
  AttackKind,
  AttackOptionSchema,
  TurnOptionsSchema,
} from '../../../../gen/meurpg/rules/v1/rules_pb';
import { combatant, encounter, reactionWindow } from '../../../core/combat/combat-testing';
import { settle } from '../../../../test-settle';
import { mountCombatView } from './combat-view-testing';

const plain = (t: string | null | undefined) => (t ?? '').replace(/\s+/g, ' ').trim();

const player = (id: string, label: string) =>
  combatant({
    id,
    label,
    kind: CombatantKind.PLAYER,
    side: CombatantSide.PARTY,
    placed: false,
    readied: create(ReadiedActionSchema, {
      id: `r-${id}`,
      triggerText: 'Quando o zumbi passar pela porta',
      kind: ReadiedKind.ATTACK,
      actionKey: 'equipment:longsword',
      actionNamePt: 'Espada longa',
      targetCombatantId: 'z1',
      status: ReadiedStatus.WAITING,
    }),
  } as never);

const released = (id: string, label: string, over: Record<string, unknown> = {}) =>
  reactionWindow({
    id: `w-${id}`,
    kind: ReactionKind.READIED,
    groupId: `fire-${id}`,
    reactorId: id,
    reactorLabel: label,
    reactorIsPlayer: true,
    answerNow: true,
    openedAt: timestampFromMs(1000),
    openMs: 0n,
    ...over,
  } as never);

/** A window of the master's own: it takes the queue to the top of the column. */
const shield = reactionWindow({
  id: 'w-npc',
  kind: ReactionKind.SHIELD,
  reactorId: 'z1',
  reactorLabel: 'Zumbi 1',
  answerNow: true,
  openedAt: timestampFromMs(1000),
  openMs: 0n,
});

const enc = (revision: number, windows: unknown[]) =>
  encounter({
    revision,
    combatants: [
      player('caio', 'Caio'),
      player('ana', 'Duda'),
      combatant({ id: 'z1', label: 'Zumbi 1', placed: false }),
    ],
    currentCombatantId: 'z1',
    reactionWindows: windows,
  } as never);

/** The creatures the sword reaches, by the options' read; `reach` is changed by the spec that takes one away. */
let reach = ['z1'];

function mount(windows: unknown[], matches = ['(min-width: 1024px)']) {
  const mounted: ReturnType<typeof mountCombatView> = mountCombatView({
    enc: enc(1, windows),
    master: true,
    matches,
    // The open step tells the server it is open, and the server answers the combat as it is.
    api: { markReactionRolling: () => mounted.state.encounter() },
    turnOptions: () => ({
      options: create(TurnOptionsSchema, {
        attacks: [
          create(AttackOptionSchema, {
            enabled: true,
            attack: {
              key: 'equipment:longsword',
              kind: AttackKind.WEAPON,
              melee: true,
              rangeFt: 5,
              attackBonus: 6,
            },
          } as never),
        ],
      }),
      attackTargets: [
        create(AttackTargetsSchema, {
          attackKey: 'equipment:longsword',
          targets: reach.map((id) =>
            create(TargetInReachSchema, {
              combatantId: id,
              label: `Zumbi ${id.slice(1)}`,
              distanceFt: 5,
            }),
          ),
        }),
      ],
    }),
  });
  return mounted;
}

type Mounted = ReturnType<typeof mount>;
const step = (m: Mounted) => m.el.querySelector<HTMLElement>('[data-testid=master-step]');
const button = (root: Element, text: string) =>
  Array.from(root.querySelectorAll('button')).find((b) => plain(b.textContent).endsWith(text))!;
async function click(m: Mounted, root: Element, text: string) {
  button(root, text).click();
  await settle(m.fixture, 2);
}
async function openStep(m: Mounted) {
  await settle(m.fixture, 2);
  await click(m, m.el, 'Atacar por Caio');
}

describe('CombatView, the step of the master who rolls for a player (#938)', () => {
  beforeEach(() => (reach = ['z1']));
  afterEach(() => vi.useRealTimers());

  async function move(m: Mounted, revision: number, windows: unknown[]) {
    m.state.apply(enc(revision, windows));
    await settle(m.fixture, 3);
  }
  // The creatures of the row's list only: the turn's card has radios of its own (the roll mode).
  const radios = (m: Mounted) =>
    Array.from(m.el.querySelectorAll<HTMLInputElement>('app-readied-aim input[type=radio]'));
  const checked = (m: Mounted) => radios(m).findIndex((r) => r.checked);
  const sentAt = (m: Mounted) =>
    m.callsOf('answerReaction').map((c) => (c.args[3] as { creatureIds?: string[] }).creatureIds);

  for (const moment of ['with the step open', 'with no step open'] as const) {
    it(`keeps the creature the master picked when the queue moves ${moment}`, async () => {
      reach = ['z1', 'z2'];
      const m = mount([released('caio', 'Caio')]);
      await settle(m.fixture, 2);
      radios(m)[1].click();
      await settle(m.fixture, 2);
      if (moment === 'with the step open') {
        await click(m, m.el, 'Atacar por Caio');
      }
      await move(m, 2, [released('caio', 'Caio'), shield]);
      await move(m, 3, [released('caio', 'Caio')]);
      if (moment === 'with the step open') {
        await click(m, step(m)!, 'Voltar');
      }
      expect(checked(m)).toBe(1);
      await click(m, m.el, 'Atacar por Caio');
      await click(m, step(m)!, 'Rolar no app');
      expect(sentAt(m)).toEqual([['z2']]);
    });
  }

  it('picks nobody when the creature the master picked can no longer be aimed at', async () => {
    reach = ['z1', 'z2'];
    const m = mount([released('caio', 'Caio')]);
    await settle(m.fixture, 2);
    radios(m)[1].click();
    await settle(m.fixture, 2);
    reach = ['z1'];
    await move(m, 2, [released('caio', 'Caio'), shield]);
    await move(m, 3, [released('caio', 'Caio')]);
    expect(checked(m)).toBe(-1);
    expect(button(m.el, 'Atacar por Caio').classList.contains('btn--off')).toBe(true);
  });

  it('gives the focus back to the field he was typing in after the queue is redrawn', async () => {
    const m = mount([released('caio', 'Caio')]);
    await openStep(m);
    await click(m, step(m)!, 'Digitar por Caio');
    const field = step(m)!.querySelector('input')!;
    field.focus();
    field.value = '14';
    field.dispatchEvent(new Event('input'));
    for (const [revision, windows] of [
      [2, [released('caio', 'Caio'), shield]],
      [3, [released('caio', 'Caio')]],
    ] as const) {
      await move(m, revision, [...windows]);
      expect(document.activeElement).toBe(step(m)!.querySelector('input'));
    }
  });

  it('keeps the field through a press outside that takes no focus, as a scroll drag', async () => {
    const m = mount([released('caio', 'Caio')]);
    await openStep(m);
    await click(m, step(m)!, 'Digitar por Caio');
    const field = step(m)!.querySelector('input')!;
    field.focus();
    field.value = '14';
    field.dispatchEvent(new Event('input'));
    document.body.dispatchEvent(new Event('pointerdown', { bubbles: true }));
    await move(m, 2, [released('caio', 'Caio'), shield]);
    expect(document.activeElement).toBe(step(m)!.querySelector('input'));
  });

  it('does not let a step with nothing being typed in stop the focus on a new window', async () => {
    const m = mount([released('caio', 'Caio')]);
    await openStep(m);
    await move(m, 2, [released('caio', 'Caio'), shield]);
    expect((document.activeElement as HTMLElement).hasAttribute('data-initial')).toBe(true);
  });

  it('keeps the step and the typed number while the queue moves to the top and back', async () => {
    const m = mount([released('caio', 'Caio')]);
    await openStep(m);
    await click(m, step(m)!, 'Digitar por Caio');
    const field = step(m)!.querySelector('input')!;
    field.value = '14';
    field.dispatchEvent(new Event('input'));
    for (const [revision, windows] of [
      [2, [released('caio', 'Caio'), shield]],
      [3, [released('caio', 'Caio')]],
    ] as const) {
      m.state.apply(enc(revision, [...windows]));
      await settle(m.fixture, 3);
      expect(m.el.querySelectorAll('[data-testid=master-step]')).toHaveLength(1);
      expect(step(m)!.querySelector('input')?.value).toBe('14');
    }
    expect(m.callsOf('answerReaction')).toHaveLength(0);
  });

  it('counts the window of the open step past 0 without sending a pass, and gives it 30 s after "Voltar"', async () => {
    vi.useFakeTimers();
    const m = mount([released('caio', 'Caio'), released('ana', 'Duda')]);
    await openStep(m);
    await vi.advanceTimersByTimeAsync(12_000);
    await settle(m.fixture);
    // The server passes the window once this screen stops saying the step is open, so the line says how long is left.
    expect(plain(m.el.textContent)).toMatch(/Você responde por Caio · passa sozinho em 1[78] s/);
    await vi.advanceTimersByTimeAsync(20_000);
    await settle(m.fixture);
    expect(plain(m.el.textContent)).toContain('Você responde por Caio · o tempo acabou');
    expect(plain(m.el.textContent)).not.toContain('o relógio espera');
    // A real clock has moved since the last tick; on the fake one it has to be moved, or the count is not read again.
    await vi.advanceTimersByTimeAsync(500);
    await click(m, step(m)!, 'Voltar');
    expect(plain(m.el.textContent)).toContain('Esperando Caio · passa sozinho em 30 s');
    await vi.advanceTimersByTimeAsync(1500);
    await settle(m.fixture);
    expect(plain(m.el.textContent)).toContain('Esperando Caio · passa sozinho em 29 s');
    await vi.advanceTimersByTimeAsync(32_000);
    expect(m.callsOf('answerReaction')).toHaveLength(0);
  });

  it('parts the phone bar’s wait at the "·", with the words a screen reader reads kept whole', async () => {
    const m = mount([released('caio', 'Caio')], []);
    await openStep(m);
    const chip = m.el.querySelector('.phone__bar > .mr-tag')!;
    const parts = Array.from(chip.querySelectorAll('.phone__wait > span'), (e) => e);
    expect(parts.map((e) => plain(e.textContent))).toEqual([
      'Você responde por Caio',
      '·',
      'passa sozinho em 30 s',
    ]);
    expect(parts[1].classList.contains('phone__sep')).toBe(true);
    expect(plain(chip.textContent?.replace('hourglass_top', ''))).toBe(
      'Você responde por Caio · passa sozinho em 30 s',
    );
  });

  it('draws the die on the band while the player types', async () => {
    const m = mount([released('caio', 'Caio', { rolling: true, busy: ReactionBusy.DICE })]);
    await settle(m.fixture, 2);
    const chip = Array.from(m.el.querySelectorAll('app-combat-bar .bar__pending')).find((c) =>
      plain(c.textContent).includes('Caio rola o dado'),
    )!;
    expect(chip.querySelector('mat-icon')?.textContent?.trim()).toBe('casino');
  });
});
