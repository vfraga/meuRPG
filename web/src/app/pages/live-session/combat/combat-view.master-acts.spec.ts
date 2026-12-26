// The master acts for a player character on its turn (C8-01): "Agir por", the band, the character's economy and the end of its turn.
import { TestBed } from '@angular/core/testing';
import { MatBottomSheet } from '@angular/material/bottom-sheet';
import { MatDialog } from '@angular/material/dialog';
import { provideRouter } from '@angular/router';
import { create } from '@bufbuild/protobuf';
import {
  type AttackOption,
  AttackOptionSchema,
  TurnOptionsSchema,
} from '../../../../gen/meurpg/rules/v1/rules_pb';
import {
  DeathSaveVisibility,
  DiceMode,
  DicePreference,
} from '../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import {
  type Combatant,
  CombatantKind,
  CombatantSide,
  EncounterMode,
} from '../../../../gen/meurpg/play/v1/combat_pb';
import { TableRulesClient } from '../../../core/campaigns/table-rules';
import { CombatClient } from '../../../core/combat/combat-client';
import { CombatState } from '../../../core/combat/combat-state';
import { combatant, encounter } from '../../../core/combat/combat-testing';
import { CreaturesClient } from '../../../core/creatures/creatures-client';
import { MapState } from '../../../core/maps/map-state';
import { MapsClient } from '../../../core/maps/maps-client';
import { RosterClient } from '../../../core/maps/roster-client';
import { SpellCatalog } from '../../../core/combat/spell-catalog';
import { CombatView } from './combat-view';
import { PHONE_QUERY } from '../../../shared/map-view/media-query';
import { nextTurn } from '../../../../test-settle';
import { anyCallCombatClient } from '../../../core/combat/combat-client-testing';

// With --coverage test-setup.ts only hooks the first file of a worker, so the stubbed globals this file leaves on would
// reach the next file (a real setTimeout never fires on a fake clock).
afterEach(() => {
  vi.unstubAllGlobals();
});

const plain = (t: string | null | undefined) => (t ?? '').replace(/\s+/g, ' ').trim();
const pensantus = (over: Partial<Combatant> = {}) =>
  combatant({
    id: 'p',
    label: 'Pensantus',
    kind: CombatantKind.PLAYER,
    side: CombatantSide.PARTY,
    characterId: 'pensantus-c',
    placed: false,
    ...over,
  });
const goblin = combatant({ id: 'g', label: 'Goblin', placed: false });
const enc = (turn: string) =>
  encounter({
    mode: EncounterMode.THEATRE,
    mapId: '',
    gridColumns: 0,
    gridRows: 0,
    currentCombatantId: turn,
    combatants: [pensantus(), goblin],
  });

async function settle(fixture: { detectChanges: () => void; whenStable: () => Promise<unknown> }) {
  await fixture.whenStable();
  await nextTurn();
  await fixture.whenStable();
  fixture.detectChanges();
}

const beam = create(AttackOptionSchema, {
  attack: { key: 'spell:eldritch-blast', namePt: 'Rajada Mística' },
  enabled: true,
  beamsLeft: 1,
});
const strike = create(AttackOptionSchema, {
  attack: { key: 'unarmed', namePt: 'Golpe desarmado' },
  enabled: true,
  bonusAttacksLeft: 2,
});

interface Mounted {
  phone?: boolean;
  attacks?: AttackOption[];
  attacksLeft?: number;
  /** While it says `true` the options of the turn do not come back. */
  hold?: () => boolean;
}

async function mount(first: ReturnType<typeof enc>, opts: Mounted = {}) {
  vi.stubGlobal('matchMedia', (query: string) => ({
    matches: opts.phone ? query === PHONE_QUERY : /min-width: 1024px/.test(query),
    media: query,
    addEventListener: () => undefined,
    removeEventListener: () => undefined,
    addListener: () => undefined,
    removeListener: () => undefined,
  }));
  const turnsEnded: string[] = [];
  const asked: string[] = [];
  const api = anyCallCombatClient((name) => {
    switch (name) {
      case 'turnOptions':
        return async (_c: string, _e: string, who: string) => {
          asked.push(who);
          if (opts.hold?.()) {
            await new Promise(() => undefined);
          }
          return {
            options: create(TurnOptionsSchema, {
              attacks: opts.attacks ?? [],
              economy: { attacksLeft: opts.attacksLeft ?? 0 },
            }),
            attackTargets: [],
            spellTargets: [],
            pendingDamages: [],
          };
        };
      case 'log':
        return async () => ({ rounds: [], undoableEventId: '' });
      case 'endTurn':
        return async (_c: string, _e: string, who: string) => {
          turnsEnded.push(who);
          return enc('g');
        };
      default:
        return async () => ({});
    }
  });
  const state = new CombatState();
  state.apply(first);
  TestBed.configureTestingModule({
    providers: [
      provideRouter([]),
      { provide: CombatClient, useValue: api },
      { provide: RosterClient, useValue: { list: async () => [] } },
      { provide: MapsClient, useValue: { layers: async () => ({}) } },
      { provide: SpellCatalog, useValue: { details: async () => null } },
      {
        provide: CreaturesClient,
        useValue: {
          list: async () => [],
          statBlock: async () => null,
          summonOptions: async () => [],
        },
      },
      {
        provide: TableRulesClient,
        useValue: {
          get: async () => ({ saved: { deathSaves: DeathSaveVisibility.VISIBLE_TO_ALL } }),
        },
      },
      {
        provide: MatDialog,
        useValue: { open: () => ({ afterClosed: () => ({ subscribe: () => undefined }) }) },
      },
      {
        provide: MatBottomSheet,
        useValue: { open: () => ({ afterDismissed: () => ({ subscribe: () => undefined }) }) },
      },
    ],
  });
  const fixture = TestBed.createComponent(CombatView);
  fixture.componentRef.setInput('campaignId', 'c');
  fixture.componentRef.setInput('isMaster', true);
  fixture.componentRef.setInput('state', state);
  fixture.componentRef.setInput('mapState', new MapState(async () => ({}) as never));
  fixture.componentRef.setInput('diceMode', DiceMode.PLAYERS_CHOOSE);
  fixture.componentRef.setInput('dicePreference', DicePreference.APP);
  fixture.detectChanges();
  await settle(fixture);
  return { fixture, state, el: fixture.nativeElement as HTMLElement, turnsEnded, asked };
}

const button = (el: HTMLElement, text: string) =>
  [...el.querySelectorAll('button')].find((b) => plain(b.textContent).includes(text)) as
    HTMLButtonElement | undefined;

describe('the master acts for a player character', () => {
  afterEach(() => TestBed.resetTestingModule());

  it('shows the character\'s card with "Agir por Pensantus" on its turn', async () => {
    const { el } = await mount(enc('p'));
    expect(plain(el.querySelector('[data-testid="act-as-card"] h2')?.textContent)).toBe(
      'Vez do Pensantus',
    );
    expect(button(el, 'Agir por Pensantus')).toBeDefined();
    expect(el.querySelector('[data-testid="acting-band"]')).toBeNull();
  });

  it('has no "Agir por" on an NPC\'s turn', async () => {
    const { el } = await mount(enc('g'));
    expect(button(el, 'Agir por')).toBeUndefined();
  });

  it('acting: the band, "Voltar ao mestre" and one end-of-turn button named for the character', async () => {
    const { fixture, el } = await mount(enc('p'));
    button(el, 'Agir por Pensantus')!.click();
    await settle(fixture);
    expect(plain(el.querySelector('[data-testid="acting-band"]')?.textContent)).toContain(
      'Você está agindo por Pensantus',
    );
    expect(button(el, 'Voltar ao mestre')).toBeDefined();
    expect(button(el, 'Próximo turno')).toBeUndefined();
    expect(el.querySelectorAll('button').length).toBeGreaterThan(0);
    expect(
      [...el.querySelectorAll('button')].filter((b) =>
        plain(b.textContent).includes('Encerrar o turno de Pensantus'),
      ),
    ).toHaveLength(1);
    expect(plain(el.querySelector('[data-testid="acting-chip"]')?.textContent)).toContain(
      'Você age por Pensantus',
    );
  });

  it("ends the character's own turn with its id", async () => {
    const { fixture, el, turnsEnded } = await mount(enc('p'));
    button(el, 'Agir por Pensantus')!.click();
    await settle(fixture);
    button(el, 'Encerrar o turno de Pensantus')!.click();
    await settle(fixture);
    expect(turnsEnded).toEqual(['p']);
  });

  it('"Voltar ao mestre" gives the rail back without ending the turn', async () => {
    const { fixture, el, turnsEnded } = await mount(enc('p'));
    button(el, 'Agir por Pensantus')!.click();
    await settle(fixture);
    button(el, 'Voltar ao mestre')!.click();
    await settle(fixture);
    expect(el.querySelector('[data-testid="acting-band"]')).toBeNull();
    expect(button(el, 'Agir por Pensantus')).toBeDefined();
    expect(turnsEnded).toEqual([]);
  });

  it('stops acting when the turn passes', async () => {
    const { fixture, el, state } = await mount(enc('p'));
    button(el, 'Agir por Pensantus')!.click();
    await settle(fixture);
    state.apply(enc('g'));
    await settle(fixture);
    expect(el.querySelector('[data-testid="acting-band"]')).toBeNull();
    state.apply(enc('p'));
    await settle(fixture);
    expect(el.querySelector('[data-testid="acting-band"]')).toBeNull();
    expect(button(el, 'Agir por Pensantus')).toBeDefined();
  });

  it("asks for the character's own turn options while acting", async () => {
    const { asked } = await mount(enc('p'));
    expect(asked).toContain('p');
  });
});

describe('the master ends the turn of a character with something still to make', () => {
  afterEach(() => TestBed.resetTestingModule());

  const end = 'Encerrar o turno de Pensantus';

  it.each([
    ['laptop bar', false, 'app-combat-bar', beam, 'Ainda falta 1 raio de Rajada Mística.'],
    ['laptop bar', false, 'app-combat-bar', strike, 'Ainda faltam 2 golpes de Rajada de Golpes.'],
    ['phone bar', true, '.phone__bar', beam, 'Ainda falta 1 raio de Rajada Mística.'],
    ['phone bar', true, '.phone__bar', strike, 'Ainda faltam 2 golpes de Rajada de Golpes.'],
  ])('asks from the %s (%#)', async (_, phone, host, attack, words) => {
    const { fixture, el, turnsEnded } = await mount(enc('p'), { phone, attacks: [attack] });
    button(el, 'Agir por Pensantus')!.click();
    await settle(fixture);
    el.querySelector<HTMLButtonElement>(`${host} app-next-turn .next`)!.click();
    await settle(fixture);
    const ask = el.querySelector<HTMLElement>(`${host} app-next-turn [role="alertdialog"]`)!;
    expect(plain(ask?.textContent)).toContain(`${words} Encerrar mesmo?`);
    expect(turnsEnded).toEqual([]);
    button(ask, end)!.click();
    await settle(fixture);
    expect(turnsEnded).toEqual(['p']);
  });

  it.each([
    ['laptop', false, 'app-combat-bar'],
    ['phone', true, '.phone__bar'],
  ])(
    'the %s bar waits for the options of after a change before it ends the turn',
    async (_, phone, host) => {
      let held = false;
      const { fixture, el, state, turnsEnded } = await mount(enc('p'), { phone, hold: () => held });
      button(el, 'Agir por Pensantus')!.click();
      await settle(fixture);
      held = true;
      state.apply({ ...enc('p'), revision: 9 });
      await settle(fixture);
      el.querySelector<HTMLButtonElement>(`${host} app-next-turn .next`)!.click();
      await settle(fixture);
      expect(turnsEnded).toEqual([]);
    },
  );

  it.each([
    ['laptop bar', false, 'app-combat-bar'],
    ['phone bar', true, '.phone__bar'],
  ])('asks from the %s about the attack still to make', async (_, phone, host) => {
    const spent = { ...enc('p'), combatants: [pensantus({ actionUsed: true }), goblin] };
    const { fixture, el, turnsEnded } = await mount(spent, { phone, attacksLeft: 1 });
    button(el, 'Agir por Pensantus')!.click();
    await settle(fixture);
    el.querySelector<HTMLButtonElement>(`${host} app-next-turn .next`)!.click();
    await settle(fixture);
    const ask = el.querySelector<HTMLElement>(`${host} app-next-turn [role="alertdialog"]`)!;
    expect(plain(ask?.textContent)).toContain('Ainda falta 1 ataque desta ação. Encerrar mesmo?');
    expect(turnsEnded).toEqual([]);
  });

  it('"Próximo turno" on a turn the master did not take passes at once', async () => {
    const { fixture, el, turnsEnded } = await mount(enc('g'), { attacks: [beam] });
    button(el, 'Próximo turno')!.click();
    await settle(fixture);
    expect(el.querySelector('app-next-turn [role="alertdialog"]')).toBeNull();
    expect(turnsEnded).toEqual(['g']);
  });
});

describe('the master ends a part in a joint turn of two players', () => {
  afterEach(() => TestBed.resetTestingModule());

  const brisa = pensantus({ id: 'b', label: 'Brisa', characterId: 'brisa-c' });
  const group = (ids: string[], over = {}) => ({
    ...encounter({
      mode: EncounterMode.THEATRE,
      mapId: '',
      gridColumns: 0,
      gridRows: 0,
      currentCombatantId: 'p',
      turnGroupIds: ids,
      combatants: [pensantus(), brisa, goblin],
    }),
    ...over,
  });
  const end = 'Encerrar a parte do Pensantus';
  const card = (el: HTMLElement) => el.querySelector<HTMLElement>('app-joint-card')!;
  const question = (el: HTMLElement) => card(el).querySelector<HTMLElement>('[role="alertdialog"]');

  it.each([
    ['laptop', false],
    ['phone', true],
  ])('asks before it ends the part of the one the master acts for (%s)', async (_, phone) => {
    const { fixture, el, turnsEnded } = await mount(group(['p', 'b']), { phone, attacks: [beam] });
    button(el, 'Agir por Pensantus')!.click();
    await settle(fixture);
    button(card(el), end)!.click();
    await settle(fixture);
    expect(plain(question(el)?.textContent)).toContain('Ainda falta 1 raio de Rajada Mística.');
    expect(turnsEnded).toEqual([]);
    button(question(el)!, end)!.click();
    await settle(fixture);
    expect(turnsEnded).toEqual(['p']);
  });

  it('asks about the attack still to make of the one the master acts for', async () => {
    const acted = group(['p', 'b'], {
      combatants: [pensantus({ actionUsed: true }), brisa, goblin],
    });
    const { fixture, el, turnsEnded } = await mount(acted, { attacksLeft: 1 });
    button(el, 'Agir por Pensantus')!.click();
    await settle(fixture);
    button(card(el), end)!.click();
    await settle(fixture);
    expect(plain(question(el)?.textContent)).toContain('Ainda falta 1 ataque desta ação.');
    expect(turnsEnded).toEqual([]);
  });

  it('names the beam, not the attack, when both are still to make', async () => {
    const acted = group(['p', 'b'], {
      combatants: [pensantus({ actionUsed: true }), brisa, goblin],
    });
    const { fixture, el } = await mount(acted, { attacks: [beam], attacksLeft: 1 });
    button(el, 'Agir por Pensantus')!.click();
    await settle(fixture);
    button(card(el), end)!.click();
    await settle(fixture);
    expect(plain(question(el)?.textContent)).toContain('Ainda falta 1 raio de Rajada Mística.');
    expect(plain(question(el)?.textContent)).not.toContain('desta ação');
  });

  it("never says another's attacks: with an NPC's options on screen it asks nothing of them", async () => {
    const acted = [pensantus({ actionUsed: true }), brisa, goblin];
    const { fixture, el, state, turnsEnded } = await mount(
      group(['p', 'b'], { combatants: acted }),
      { attacksLeft: 1 },
    );
    button(el, 'Agir por Pensantus')!.click();
    await settle(fixture);
    state.apply(group(['p', 'b', 'g'], { combatants: acted, revision: 9 }));
    await settle(fixture);
    button(card(el), end)!.click();
    await settle(fixture);
    expect(question(el)).toBeNull();
    expect(turnsEnded).toEqual(['p']);
  });

  it("never says another's words: with an NPC's options on screen it asks nothing of them", async () => {
    const { fixture, el, state, turnsEnded } = await mount(group(['p', 'b']), { attacks: [beam] });
    button(el, 'Agir por Pensantus')!.click();
    await settle(fixture);
    state.apply(group(['p', 'b', 'g'], { revision: 9 }));
    await settle(fixture);
    button(card(el), end)!.click();
    await settle(fixture);
    expect(question(el)).toBeNull();
    expect(turnsEnded).toEqual(['p']);
  });
});
