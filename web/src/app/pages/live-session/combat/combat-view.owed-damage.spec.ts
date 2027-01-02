// A damage of the player's that waits, off their turn (#948, #1624): the turn card says it and opens the sheet at it.
import { create } from '@bufbuild/protobuf';
import { Code, ConnectError } from '@connectrpc/connect';

import {
  CombatantKind,
  CombatantState,
  type Encounter,
  EncounterBlockedReason,
  EncounterBlockedSchema,
  type PendingDamage,
  PendingDamageSchema,
  PendingDamageStatus,
} from '../../../../gen/meurpg/play/v1/combat_pb';
import { AttackKind, TurnOptionsSchema } from '../../../../gen/meurpg/rules/v1/rules_pb';
import { combatant, encounter } from '../../../core/combat/combat-testing';
import { settle } from '../../../../test-settle';
import { mountCombatView } from './combat-view-testing';

const plain = (t: string | null | undefined) =>
  (t ?? '')
    .replace(/\u00a0/g, ' ')
    .replace(/\s+/g, ' ')
    .trim();

const pen = combatant({
  id: 'p',
  label: 'Pensantus',
  kind: CombatantKind.PLAYER,
  characterId: 'pen-c',
  mine: true,
  placed: false,
  hitPointsCurrent: 23,
  hitPointsMax: 23,
});
const toren = combatant({ id: 't', label: 'Toren', kind: CombatantKind.PLAYER, placed: false });
const goblin = combatant({ id: 'g', label: 'Goblin 1', placed: false });
const second = combatant({ id: 'h', label: 'Goblin 2', placed: false });
const wolf = combatant({
  id: 'w',
  label: 'Lobo 1',
  kind: CombatantKind.CREATURE,
  controlledByMe: true,
  ownerCharacterId: 'pen-c',
  monsterKey: 'monster:wolf',
  placed: false,
});

function damage(id: string, over: Partial<PendingDamage> = {}): PendingDamage {
  const base = create(PendingDamageSchema, {
    id,
    attackerId: 'p',
    targetId: 'h',
    attackKey: 'attack:longbow',
    status: PendingDamageStatus.AWAITING_ROLL,
    diceCount: 1,
    diceSides: 8,
  });
  return Object.assign(base, over);
}

// A zone's damage comes with no cast_id; only a cast's does.
const spike = (id: string, targetId: string, diceCount: number) =>
  damage(id, { targetId, attackKey: 'spell:spike-growth', diceCount, diceSides: 4 });

const bite = damage('c', { attackerId: 'w', attackKey: 'attack:bite', actionNamePt: 'Mordida' });

const attacks = (key: string, namePt: string) =>
  create(TurnOptionsSchema, {
    attacks: [{ attack: { key, name: namePt, namePt, kind: AttackKind.WEAPON } }],
  });

interface Setup {
  readonly mine?: PendingDamage[];
  readonly creature?: PendingDamage[];
  readonly current?: string;
  readonly master?: boolean;
  readonly players?: ReturnType<typeof combatant>[];
  readonly matches?: readonly string[];
  readonly over?: Partial<Encounter>;
  readonly api?: Parameters<typeof mountCombatView>[0]['api'];
}

async function mount(setup: Setup) {
  const { mine = [], creature = [], current = 'g', master, players, matches, over, api } = setup;
  const view = mountCombatView({
    enc: encounter({
      combatants: players ?? [pen, toren, goblin, second, ...(creature.length ? [wolf] : [])],
      currentCombatantId: current,
      ...over,
    }),
    api,
    master: !!master,
    matches,
    creatures: { statBlock: async () => ({ armorClass: 13 }) },
    turnOptions: (id) =>
      id === 'w'
        ? { options: attacks('attack:bite', 'Mordida'), pendingDamages: creature }
        : {
            options: create(TurnOptionsSchema, {
              attacks: [
                { attack: { key: 'attack:longbow', name: 'Longbow', namePt: 'Arco longo' } },
              ],
              spells: [{ spell: { key: 'spell:spike-growth', namePt: 'Crescer Espinhos' } }],
            }),
            pendingDamages: mine,
          },
  });
  await settle(view.fixture);
  return view;
}

const region = (el: HTMLElement) =>
  el.querySelector<HTMLElement>('app-turn-panel [data-testid="owed-damages"]');
const notices = (el: HTMLElement) => [
  ...el.querySelectorAll<HTMLElement>('[data-testid="owed-damage"]'),
];
const texts = (notice: HTMLElement) =>
  [...notice.querySelectorAll('p strong, p span')].map((x) => plain(x.textContent));
const button = (notice: HTMLElement) => notice.querySelector('button')!;

describe('CombatView, a damage that waits off the player’s turn', () => {
  it('keeps an empty status region in the card when nothing waits', async () => {
    const { el } = await mount({});
    expect(region(el)?.getAttribute('role')).toBe('status');
    expect(plain(region(el)?.textContent)).toBe('');
  });

  it('says a weapon’s hit, above the reaction line, with a button', async () => {
    const { el } = await mount({ mine: [damage('a')] });
    const [only] = notices(el);
    expect(notices(el)).toHaveLength(1);
    expect(texts(only)).toEqual(['Falta rolar o dano', 'Arco longo em Goblin 2']);
    expect(plain(button(only).textContent)).toBe('Rolar o dano');
    expect(button(only).hasAttribute('aria-label')).toBe(false);
    const react = el.querySelector('app-turn-panel .turn__react')!;
    expect(
      region(el)!.compareDocumentPosition(react) & Node.DOCUMENT_POSITION_FOLLOWING,
    ).toBeTruthy();
  });

  it('opens the attack sheet at that damage', async () => {
    const { el, opened } = await mount({ mine: [damage('a')] });
    button(notices(el)[0]).click();
    expect(opened).toHaveLength(1);
    expect((opened[0].config.data['resume'] as { pending: PendingDamage }).pending.id).toBe('a');
  });

  it('says one cast with two targets once, and opens the cast sheet at both', async () => {
    const { el, opened } = await mount({ mine: [spike('a', 'h', 6), spike('b', 'g', 2)] });
    expect(notices(el)).toHaveLength(1);
    expect(texts(notices(el)[0])).toEqual([
      'Falta rolar o dano',
      'Crescer Espinhos em Goblin 2: 6d4',
      'Crescer Espinhos em Goblin 1: 2d4',
    ]);
    button(notices(el)[0]).click();
    expect((opened[0].config.data['resume'] as PendingDamage[]).map((p) => p.id)).toEqual([
      'a',
      'b',
    ]);
  });

  it("says a creature's hit with its name, and opens the sheet with it as the attacker", async () => {
    const { el, opened } = await mount({ creature: [bite] });
    const [only] = notices(el);
    expect(texts(only)).toEqual(['Falta rolar o dano', 'Lobo 1: Mordida em Goblin 2']);
    expect(button(only).getAttribute('aria-label')).toBe('Rolar o dano: Lobo 1');
    button(only).click();
    expect(opened[0].config.data['attackerId']).toBe('w');
    expect((opened[0].config.data['resume'] as { pending: PendingDamage }).pending.id).toBe('c');
  });

  it('gives each of two notices its own button, each opening its own sheet', async () => {
    const second = damage('b', { targetId: 'g' });
    const { el, opened } = await mount({ mine: [damage('a'), second], creature: [bite] });
    expect(notices(el).map((n) => button(n).getAttribute('aria-label'))).toEqual([
      'Rolar o dano: Arco longo em Goblin 2',
      'Rolar o dano: Arco longo em Goblin 1',
      'Rolar o dano: Lobo 1',
    ]);
    button(notices(el)[1]).click();
    button(notices(el)[0]).click();
    expect(
      opened.map((o) => (o.config.data['resume'] as { pending: PendingDamage }).pending.id),
    ).toEqual(['b', 'a']);
  });

  it('opens the cast sheet with only the damages of that cast', async () => {
    const other = damage('z', { attackKey: 'spell:spike-growth', castId: 'other', targetId: 't' });
    const { el, opened } = await mount({ mine: [spike('a', 'h', 6), other] });
    button(notices(el)[1]).click();
    button(notices(el)[0]).click();
    expect(
      opened.map((o) => (o.config.data['resume'] as PendingDamage[]).map((p) => p.id)),
    ).toEqual([['z'], ['a']]);
  });

  it('drops the line of a target already rolled and keeps the notice', async () => {
    const rolled = { ...spike('a', 'h', 6), status: PendingDamageStatus.APPLIED };
    const { el } = await mount({ mine: [rolled, spike('b', 'g', 2)] });
    expect(notices(el).map(texts)).toEqual([
      ['Falta rolar o dano', 'Crescer Espinhos em Goblin 1: 2d4'],
    ]);
  });

  const cure = (over: Partial<PendingDamage> = {}) =>
    damage('h', {
      targetId: 't',
      attackKey: 'spell:cure-wounds',
      actionNamePt: 'Curar Ferimentos',
      healing: true,
      bonus: 3,
      castId: 'cure',
      ...over,
    });

  it('says a healing that waits for its roll', async () => {
    const { el, opened } = await mount({ mine: [cure()] });
    expect(texts(notices(el)[0])).toEqual([
      'Falta rolar a cura',
      'Curar Ferimentos em Toren: 1d8 + 3',
    ]);
    expect(plain(button(notices(el)[0]).textContent)).toBe('Rolar a cura');
    button(notices(el)[0]).click();
    expect((opened[0].config.data['resume'] as PendingDamage[]).map((p) => p.id)).toEqual(['h']);
  });

  it('waits for the master on a rolled healing', async () => {
    const { el } = await mount({
      mine: [cure({ status: PendingDamageStatus.ROLLED, amount: 8 })],
    });
    const wait = region(el)!.querySelector('app-master-wait')!;
    expect(plain(wait.textContent)).toContain('Esperando o mestre aplicar 8 de cura');
    expect(plain(wait.textContent)).toContain('Curar Ferimentos em Toren');
  });

  it('names a healing button for what and whom, beside a damage', async () => {
    const { el } = await mount({ mine: [damage('a'), cure()] });
    expect(notices(el).map((n) => button(n).getAttribute('aria-label'))).toEqual([
      'Rolar o dano: Arco longo em Goblin 2',
      'Rolar a cura: Curar Ferimentos em Toren',
    ]);
  });

  it('gives two hits on the same target two names', async () => {
    const { el } = await mount({ mine: [damage('a'), damage('b')] });
    expect(notices(el).map((n) => button(n).getAttribute('aria-label'))).toEqual([
      'Rolar o dano: Arco longo em Goblin 2',
      'Rolar o dano: Arco longo em Goblin 2 (2)',
    ]);
  });

  it("tells a creature's two hits apart", async () => {
    const { el } = await mount({
      creature: [bite, damage('d', { ...bite, id: 'd', targetId: 'g' })],
    });
    expect(notices(el).map((n) => button(n).getAttribute('aria-label'))).toEqual([
      'Rolar o dano: Lobo 1, Mordida em Goblin 2',
      'Rolar o dano: Lobo 1, Mordida em Goblin 1',
    ]);
  });

  it('keeps the notice of a character down on their own turn', async () => {
    const down = { ...pen, hitPointsCurrent: 0, state: CombatantState.DYING };
    const { el } = await mount({
      mine: [damage('a')],
      players: [down, goblin, second],
      current: 'p',
    });
    expect(notices(el).map(texts)).toEqual([['Falta rolar o dano', 'Arco longo em Goblin 2']]);
  });

  // Such a player always gets the creature's page: its banner says the first hit, the notice the others.
  it("shows a creature's hits to a player whose character is not in the fight", async () => {
    const more = damage('d', { ...bite, id: 'd', targetId: 'g' });
    const { el } = await mount({ creature: [bite, more], players: [goblin, second, wolf] });
    expect(el.querySelector('app-creature-block .owed')).not.toBeNull();
    expect(notices(el).map(texts)).toEqual([['Falta rolar o dano', 'Lobo 1: Mordida em Goblin 1']]);
  });

  it('asks for the sum again', async () => {
    const { el } = await mount({
      mine: [damage('a', { status: PendingDamageStatus.AWAITING_GROUP_SUM })],
    });
    expect(texts(notices(el)[0])).toEqual([
      'Falta digitar de novo a soma do dano',
      'Arco longo em Goblin 2. O mestre tirou uma parte.',
    ]);
    expect(plain(button(notices(el)[0]).textContent)).toBe('Digitar a soma');
  });

  it('waits for the master on a rolled damage of a character, with no button and no second region', async () => {
    const { el } = await mount({
      mine: [damage('a', { targetId: 't', status: PendingDamageStatus.ROLLED, amount: 12 })],
    });
    const wait = region(el)!.querySelector('app-master-wait')!;
    expect(plain(wait.textContent)).toContain('Esperando o mestre aplicar 12 de dano');
    expect(plain(wait.textContent)).toContain('Arco longo em Toren');
    expect(region(el)!.querySelector('button')).toBeNull();
    expect(region(el)!.querySelector('[role="status"], [aria-live]')).toBeNull();
  });

  it('holds the button while the page is busy', async () => {
    const { el, view, fixture, opened } = await mount({ mine: [damage('a')] });
    view.calls.busy.set(true);
    fixture.detectChanges();
    expect(button(notices(el)[0]).getAttribute('aria-disabled')).toBe('true');
    button(notices(el)[0]).click();
    expect(opened).toEqual([]);
  });

  it('keeps the notice for a fallen character', async () => {
    const down = { ...pen, hitPointsCurrent: 0, state: CombatantState.DYING };
    const { el } = await mount({ mine: [damage('a')], players: [down, goblin, second] });
    expect(notices(el)).toHaveLength(1);
  });

  it('draws nothing for a target the page does not have', async () => {
    const { el } = await mount({ mine: [damage('a', { targetId: 'nobody' })] });
    expect(notices(el)).toEqual([]);
    expect(plain(region(el)?.textContent)).toBe('');
  });

  it('says nothing of the character’s own on the player’s own turn', async () => {
    const { el } = await mount({ mine: [damage('a')], current: 'p' });
    expect(plain(region(el)?.textContent)).toBe('');
    expect(notices(el)).toEqual([]);
  });

  it('shows the master nothing new', async () => {
    const { el } = await mount({ mine: [damage('a')], master: true });
    expect(notices(el)).toEqual([]);
  });

  it('shows another player nothing of it', async () => {
    const { el } = await mount({ mine: [damage('a', { attackerId: 't' })] });
    expect(notices(el)).toEqual([]);
    expect(plain(region(el)?.textContent)).toBe('');
  });
});

describe('CombatView, a damage of a creature that left the fight', () => {
  // The wolf is gone from the order; the character's own options still list its bite.
  const gone = damage('x', {
    attackerId: 'gone-wolf',
    targetId: 'g',
    attackKey: 'attack:bite',
    actionNamePt: 'Mordida',
  });

  it.each([
    ['off the turn', 'g', []],
    ['on the own turn, on a phone', 'p', []],
    ['on the own turn, on a computer', 'p', ['(min-width: 1024px)']],
  ])('says it %s and opens the sheet at it', async (_, current, matches) => {
    const { el, opened } = await mount({ mine: [damage('a'), gone], current, matches });
    const said = notices(el).map(texts);
    expect(said).toContainEqual(['Falta rolar o dano', 'Mordida em Goblin 1']);
    // The character's own is said by the actions on their turn, never a second time here.
    expect(said).toHaveLength(current === 'p' ? 1 : 2);
    button(notices(el).at(-1)!).click();
    expect(opened).toHaveLength(1);
    expect(opened[0].config.data['attackerId']).toBe('gone-wolf');
    expect((opened[0].config.data['resume'] as { pending: PendingDamage }).pending.id).toBe('x');
  });

  it('is not the panel’s on the master’s page', async () => {
    const { el } = await mount({ mine: [gone], master: true, current: 'p' });
    expect(notices(el)).toEqual([]);
  });
});

describe('CombatView, a damage that waits with a creature’s tab open', () => {
  const combatants = [pen, toren, goblin, second, wolf];
  const tabRegion = (el: HTMLElement) =>
    el.querySelector<HTMLElement>('app-combat-player-turn [data-testid="owed-damages"]');

  async function mountOnWolf(setup: Setup) {
    const view = await mount({ ...setup, current: 'w', players: combatants });
    expect(view.el.querySelector('app-creature-hero')).not.toBeNull();
    return view;
  }

  async function passTurn(view: Awaited<ReturnType<typeof mount>>) {
    view.state.apply(encounter({ combatants, currentCombatantId: 'g' }));
    await settle(view.fixture);
    expect(view.el.querySelector('app-creature-hero')).not.toBeNull();
  }

  it('keeps an empty status region when nothing waits', async () => {
    const { el } = await mountOnWolf({});
    expect(tabRegion(el)?.getAttribute('role')).toBe('status');
    expect(plain(tabRegion(el)?.textContent)).toBe('');
  });

  it('says the character’s damage on the creature’s turn and after it', async () => {
    const view = await mountOnWolf({ mine: [damage('a')] });
    expect(notices(view.el).map(texts)).toEqual([['Falta rolar o dano', 'Arco longo em Goblin 2']]);
    await passTurn(view);
    expect(notices(view.el).map(texts)).toEqual([['Falta rolar o dano', 'Arco longo em Goblin 2']]);
    button(notices(view.el)[0]).click();
    expect((view.opened[0].config.data['resume'] as { pending: PendingDamage }).pending.id).toBe(
      'a',
    );
  });

  it('does not say again what the creature’s own banner says', async () => {
    const more = damage('d', { ...bite, id: 'd', targetId: 'g' });
    const view = await mountOnWolf({ mine: [damage('a')], creature: [bite, more] });
    await passTurn(view);
    expect(notices(view.el).map(texts)).toEqual([
      ['Falta rolar o dano', 'Arco longo em Goblin 2'],
      ['Falta rolar o dano', 'Lobo 1: Mordida em Goblin 1'],
    ]);
    const names = [...view.el.querySelectorAll('button')]
      .map((b) => b.getAttribute('aria-label') ?? '')
      .filter((n) => n.startsWith('Rolar o dano'));
    expect(names).toContain('Rolar o dano: Lobo 1, Mordida em Goblin 1');
    expect(new Set(names).size).toBe(3);
  });
});

const WIDE = ['(min-width: 1024px)'];
const names = (el: HTMLElement) =>
  [...el.querySelectorAll('button')]
    .map((b) => b.getAttribute('aria-label') || plain(b.textContent))
    .filter((n) => n.startsWith('Rolar o dano'));

describe('CombatView, a damage of a creature on its player’s own turn', () => {
  it.each([
    ['a phone', []],
    ['a computer', WIDE],
  ])('says it on %s and opens it where it opens off turn', async (_, matches) => {
    const { el, opened } = await mount({ creature: [bite], current: 'p', matches });
    expect(notices(el).map(texts)).toEqual([['Falta rolar o dano', 'Lobo 1: Mordida em Goblin 2']]);
    button(notices(el)[0]).click();
    expect(opened[0].config.data['attackerId']).toBe('w');
    expect((opened[0].config.data['resume'] as { pending: PendingDamage }).pending.id).toBe('c');
  });

  it('keeps the character’s own to the actions’ banner, beside the creature’s notice', async () => {
    const { el } = await mount({ mine: [damage('a')], creature: [bite], current: 'p' });
    expect(el.querySelector('.groups__pending')).not.toBeNull();
    expect(notices(el).map(texts)).toEqual([['Falta rolar o dano', 'Lobo 1: Mordida em Goblin 2']]);
    expect(names(el).sort()).toEqual(['Rolar o dano', 'Rolar o dano: Lobo 1']);
  });

  it('says two creatures in the server’s order, each button saying whose', async () => {
    const bear = combatant({ ...wolf, id: 'u', label: 'Urso 1' });
    const view = mountCombatView({
      enc: encounter({
        combatants: [pen, goblin, second, wolf, bear],
        currentCombatantId: 'p',
      }),
      turnOptions: (id) => ({
        pendingDamages:
          id === 'w' ? [bite] : id === 'u' ? [damage('e', { ...bite, attackerId: 'u' })] : [],
      }),
    });
    await settle(view.fixture);
    expect(names(view.el)).toEqual(['Rolar o dano: Lobo 1', 'Rolar o dano: Urso 1']);
  });

  it('shows a rolled damage that waits for the master', async () => {
    const rolled = { ...bite, targetId: 't', status: PendingDamageStatus.ROLLED, amount: 5 };
    const { el } = await mount({ creature: [rolled], current: 'p' });
    expect(plain(region(el)?.querySelector('app-master-wait')?.textContent)).toContain(
      'Esperando o mestre aplicar 5 de dano',
    );
  });

  it('says a creature that acts in the same turn once: here, or on its own page', async () => {
    const view = await mount({
      creature: [bite],
      current: 'p',
      players: [pen, goblin, second, wolf],
      over: { turnGroupIds: ['p', 'w'] },
      matches: WIDE,
    });
    expect(names(view.el)).toEqual(['Rolar o dano: Lobo 1']);
    const tab = [...view.el.querySelectorAll<HTMLElement>('app-mine-tabs button')].find((b) =>
      plain(b.textContent).includes('Lobo 1'),
    )!;
    tab.click();
    await settle(view.fixture);
    expect(view.el.querySelector('app-creature-hero')).not.toBeNull();
    expect(names(view.el)).toHaveLength(1);
  });
});

const refused = () => {
  throw new ConnectError('refused', Code.FailedPrecondition, undefined, [
    { desc: EncounterBlockedSchema, value: { reason: EncounterBlockedReason.OPPORTUNITY_PENDING } },
  ]);
};
const USUAL = 'Um ataque de oportunidade ainda espera resposta.';

describe('CombatView, the refused end of the turn of a player who owes a roll', () => {
  const spent = { ...pen, actionUsed: true, bonusActionUsed: true };
  const said = (el: HTMLElement) =>
    plain(el.querySelector('.mr-notice--danger, [role="alert"]')?.textContent ?? el.textContent);

  async function end(view: Awaited<ReturnType<typeof mount>>, label = 'Encerrar turno') {
    const press = [...view.el.querySelectorAll('button')].find((b) =>
      plain(b.textContent).endsWith(label),
    )!;
    press.click();
    await settle(view.fixture);
  }

  const players = [spent, toren, goblin, second, wolf];
  const api = { endTurn: refused };

  it('says which roll is owed, with the names this player reads', async () => {
    const view = await mount({ creature: [bite], current: 'p', players, api });
    await end(view);
    expect(said(view.el)).toContain('Falta rolar o dano: Lobo 1, Mordida em Goblin 2.');
    expect(view.el.textContent).not.toContain(USUAL);
  });

  it('says how many more when several are owed, and not the ones that wait for the master', async () => {
    const waits = damage('r', { targetId: 't', status: PendingDamageStatus.ROLLED, amount: 3 });
    const view = await mount({
      mine: [waits],
      creature: [bite, damage('d', { ...bite, id: 'd', targetId: 'g' })],
      current: 'p',
      players,
      api,
    });
    await end(view);
    expect(said(view.el)).toContain('Falta rolar o dano: Lobo 1, Mordida em Goblin 2, e mais 1.');
  });

  it('keeps the usual words for a player whose damage only waits for the master', async () => {
    const waits = damage('r', { targetId: 't', status: PendingDamageStatus.ROLLED, amount: 3 });
    const view = await mount({ mine: [waits], current: 'p', players, api });
    await end(view);
    expect(view.el.textContent).toContain(USUAL);
  });

  it('keeps the usual words for a player who owes nothing', async () => {
    const view = await mount({ current: 'p', players, api });
    await end(view);
    expect(view.el.textContent).toContain(USUAL);
  });

  it('never names a target the page no longer has', async () => {
    const zorvak = combatant({ id: 'z', label: 'Zorvak', placed: false });
    const hit = damage('y', { ...bite, id: 'y', targetId: 'z' });
    const gone = encounter({ combatants: players, currentCombatantId: 'p', revision: 99 });
    const view = await mount({
      creature: [bite, hit],
      current: 'p',
      players: [...players, zorvak],
      api: { ...api, get: () => gone },
    });
    view.state.apply(gone);
    await settle(view.fixture);
    await end(view);
    expect(said(view.el)).toContain('Falta rolar o dano: Lobo 1, Mordida em Goblin 2.');
    expect(view.el.textContent).not.toContain('Zorvak');
  });

  it('says it on a creature’s page too', async () => {
    const acting = [toren, goblin, second, spent, { ...wolf, actionUsed: true }];
    const view = await mount({ mine: [damage('a')], current: 'w', players: acting, api });
    await end(view, 'Encerrar a vez do Lobo 1');
    expect(said(view.el)).toContain('Falta rolar o dano: Arco longo em Goblin 2.');
  });

  it('says it when the rage question ends the turn', async () => {
    const view = await mount({
      creature: [bite],
      current: 'p',
      players,
      over: { ragePendingCombatantId: 'p' },
      api: {
        ...api,
        answerRageEnd: () => encounter({ combatants: players, currentCombatantId: 'p' }),
      },
    });
    await end(view, 'Deixar a fúria acabar');
    expect(said(view.el)).toContain('Falta rolar o dano: Lobo 1, Mordida em Goblin 2.');
  });

  it('takes the refusal away when the player rolls from the notice', async () => {
    const view = await mount({ creature: [bite], current: 'p', players, api });
    await end(view);
    expect(said(view.el)).toContain('Falta rolar o dano');
    button(notices(view.el)[0]).click();
    await settle(view.fixture);
    expect(view.el.textContent).not.toContain('Falta rolar o dano: ');
  });

  it('gives Revivificar the same words', async () => {
    const view = await mount({ creature: [bite], current: 'p', players, api });
    await (view.view as unknown as { sheets: { cast(key: string): Promise<void> } }).sheets.cast(
      'spell:revivify',
    );
    const { combat } = view.opened[0].config.data as {
      combat: { endTurnWords: (err: unknown) => string };
    };
    let err: unknown;
    try {
      refused();
    } catch (e) {
      err = e;
    }
    expect(combat.endTurnWords(err)).toContain('Falta rolar o dano: Lobo 1, Mordida em Goblin 2.');
  });

  it('keeps the usual words on the master’s page', async () => {
    const view = await mount({ creature: [bite], current: 'p', players, master: true, api });
    await end(view, 'Próximo turno');
    expect(view.el.textContent).toContain(USUAL);
  });
});
