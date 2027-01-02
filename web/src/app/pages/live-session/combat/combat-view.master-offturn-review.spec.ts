// The damage off turn (#1623), the cases its review found: a player character's damage still to roll, a damage with no
// attacker, the master acting in a joint turn, the phone's tag, and the turn passing while the answer is on the way.
import { create } from '@bufbuild/protobuf';

import {
  CombatantKind,
  CombatantState,
  type Encounter,
  EncounterMode,
  GetTurnOptionsResponseSchema,
  type GetTurnOptionsResponse,
  type PendingDamage,
  PendingDamageSchema,
  PendingDamageStatus,
} from '../../../../gen/meurpg/play/v1/combat_pb';
import { TurnOptionsSchema } from '../../../../gen/meurpg/rules/v1/rules_pb';
import { combatant, encounter } from '../../../core/combat/combat-testing';
import { settle } from '../../../../test-settle';
import { mountCombatView } from './combat-view-testing';

const plain = (t: string | null | undefined) =>
  (t ?? '')
    .replace(/\u00a0/g, ' ')
    .replace(/\s+/g, ' ')
    .trim();

const WIDE = ['(min-width: 1024px)'];

const toren = combatant({
  id: 't',
  label: 'Toren',
  kind: CombatantKind.PLAYER,
  characterId: 'toren-c',
  placed: false,
  initiative: 15,
  hitPointsCurrent: 31,
  hitPointsMax: 31,
});
const brisa = combatant({
  id: 'b',
  label: 'Brisa',
  kind: CombatantKind.PLAYER,
  characterId: 'brisa-c',
  placed: false,
  hitPointsCurrent: 20,
  hitPointsMax: 20,
});
const goblin = combatant({ id: 'g', label: 'Goblin 1', placed: false, initiative: 15 });
const second = combatant({ id: 'h', label: 'Goblin 2', placed: false });

function damage(
  id: string,
  attackerId: string,
  targetId: string,
  status = PendingDamageStatus.ROLLED,
): PendingDamage {
  return create(PendingDamageSchema, {
    id,
    status,
    attackerId,
    targetId,
    attackKey: 'attack:scimitar',
    damageTypePt: 'cortante',
    amount: status === PendingDamageStatus.ROLLED ? 5 : 0,
    diceCount: 1,
    diceSides: 6,
  });
}

const options = (pendingDamages: PendingDamage[]): GetTurnOptionsResponse =>
  create(GetTurnOptionsResponseSchema, {
    options: create(TurnOptionsSchema, {}),
    pendingDamages,
  });

const fight = (current: string, over: Partial<Encounter> = {}) =>
  encounter({
    combatants: [toren, brisa, goblin, second],
    currentCombatantId: current,
    revision: 1,
    ...over,
  });

const offturn = (el: HTMLElement) =>
  el.querySelector<HTMLElement>('[data-testid="offturn-damages"]');

const cards = (root: ParentNode) =>
  [...root.querySelectorAll('[role="group"][aria-label^="Dano "]')].map((g) =>
    g.getAttribute('aria-label'),
  );

const button = (root: ParentNode, text: string) =>
  [...root.querySelectorAll('button')].find((b) => plain(b.textContent).endsWith(text));

async function mount(enc: Encounter, pendings: PendingDamage[], matches = WIDE) {
  const view = mountCombatView({
    enc,
    master: true,
    matches,
    turnOptions: () => ({ pendingDamages: pendings }),
  });
  await settle(view.fixture);
  return view;
}

describe("CombatView, the master and a player's damage still to roll off turn", () => {
  const hit = damage('p1', 't', 'g', PendingDamageStatus.AWAITING_ROLL);

  it('gives the master the roll, in the app and typed', async () => {
    const { el, fixture, callsOf } = await mount(fight('h'), [hit]);
    const place = offturn(el)!;
    expect(plain(place.textContent)).not.toContain('Esperando Toren rolar');
    expect(button(place, 'Rolar dano')).toBeDefined();
    expect(place.querySelectorAll('.pick button').length).toBe(2);
    button(place, 'Rolar dano')!.click();
    await settle(fixture);
    expect(callsOf('rollDamage')).toHaveLength(1);
  });

  it("heads a healing on the character's own turn as a healing", async () => {
    const cure = create(PendingDamageSchema, { ...hit, targetId: 'b', healing: true });
    const { el } = await mount(fight('t'), [cure]);
    expect(el.querySelector('#npc-title')?.textContent?.trim()).toBe('Cura de Toren');
    expect(button(el, 'Rolar cura')).toBeDefined();
  });

  it("moves on to Aplicar when the player rolls first, without the master's refused roll", async () => {
    let pendings = [damage('p1', 't', 'b', PendingDamageStatus.AWAITING_ROLL)];
    const enc = fight('h');
    const { el, fixture, state } = mountCombatView({
      enc,
      master: true,
      matches: WIDE,
      turnOptions: () => ({ pendingDamages: pendings }),
      api: {
        rollDamage: () => {
          throw new Error('already rolled');
        },
      },
    });
    await settle(fixture);
    button(offturn(el)!, 'Rolar dano')!.click();
    await settle(fixture);
    expect(offturn(el)!.querySelector('[role="alert"]')).not.toBeNull();
    pendings = [damage('p1', 't', 'b')];
    state.apply({ ...enc, revision: 2 });
    await settle(fixture);
    expect(button(offturn(el)!, 'Aplicar 5 de dano')).toBeDefined();
    expect(offturn(el)!.querySelector('[role="alert"]')).toBeNull();
  });
});

describe("CombatView, the master and a player's damage still to roll on that character's turn", () => {
  const hit = damage('p1', 't', 'g', PendingDamageStatus.AWAITING_ROLL);
  const states = [
    ['up', {}],
    ['at 0 hit points', { hitPointsCurrent: 0, state: CombatantState.DYING }],
    ['marked dead', { hitPointsCurrent: 0, state: CombatantState.DEAD }],
  ] as const;
  const layouts = [
    ['laptop', { matches: WIDE, over: {} }],
    ['phone', { matches: [] as string[], over: {} }],
    ['laptop without a map', { matches: WIDE, over: { mode: EncounterMode.THEATRE, mapId: '' } }],
  ] as const;
  const turnOf = (state: object, over: object) =>
    fight('t', { combatants: [{ ...toren, ...state }, brisa, goblin, second], ...over });
  const card = (el: HTMLElement) => el.querySelector<HTMLElement>('app-npc-card')!;

  describe.each(layouts)('%s', (_, { matches, over }) => {
    it.each(states)('rolls in the app and typed, the character %s', async (_, state) => {
      const { el, fixture, callsOf } = await mount(turnOf(state, over), [hit], [...matches]);
      expect(offturn(el)).toBeNull();
      expect(plain(card(el).textContent)).not.toContain('Esperando Toren rolar');
      button(card(el), 'Rolar dano')!.click();
      await settle(fixture);
      expect(callsOf('rollDamage').map((c) => [c.args[2], c.args[3]])).toEqual([
        ['p1', { inApp: true }],
      ]);
      button(card(el), 'Digitar o resultado')!.click();
      await settle(fixture);
      const field = card(el).querySelector('input')!;
      field.value = '4';
      field.dispatchEvent(new Event('input'));
      await settle(fixture);
      field.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter' }));
      await settle(fixture);
      expect(callsOf('rollDamage').map((c) => c.args[3])).toEqual([{ inApp: true }, { sum: 4 }]);
    });
  });

  it.each(states)(
    'then offers to apply the damage rolled on a player character, the character %s',
    async (_, state) => {
      let pendings = [damage('p1', 't', 'b', PendingDamageStatus.AWAITING_ROLL)];
      const enc = turnOf(state, {});
      const { el, fixture } = mountCombatView({
        enc,
        master: true,
        matches: WIDE,
        turnOptions: () => ({ pendingDamages: pendings }),
        api: {
          rollDamage: () => {
            pendings = [damage('p1', 't', 'b')];
            return { encounter: { ...enc, revision: 2 }, pending: pendings[0] };
          },
        },
      });
      await settle(fixture);
      button(card(el), 'Rolar dano')!.click();
      await settle(fixture);
      expect(button(card(el), 'Aplicar 5 de dano')).toBeDefined();
      expect(button(card(el), 'Não aplicar')).toBeDefined();
    },
  );

  it('keeps the held text while a reaction is awaited', async () => {
    const { el } = await mount(fight('t'), [
      damage('p1', 't', 'b', PendingDamageStatus.AWAITING_REACTION),
    ]);
    expect(plain(card(el).querySelector('.dmg__why')?.textContent)).toContain(
      'Espere a reação da Brisa.',
    );
  });
});

describe('CombatView, the master and a damage whose attacker left the fight', () => {
  const left = damage('p1', 'gone', 'g', PendingDamageStatus.AWAITING_ROLL);
  const bar = (el: HTMLElement) => plain(el.querySelector('app-combat-bar')?.textContent);

  it('says on whom it waits for the roll, and offers it', async () => {
    const { el } = await mount(fight('h'), [left]);
    expect(bar(el)).toContain('Falta rolar o dano em Goblin 1');
    expect(cards(offturn(el)!)).toEqual(['Dano em Goblin 1']);
    expect(plain(offturn(el)!.querySelector('.dmg__title')?.textContent)).toBe('Dano em Goblin 1');
    expect(button(offturn(el)!, 'Rolar dano')).toBeDefined();
  });

  it('says on whom each amount waits', async () => {
    const { el } = await mount(fight('h'), [
      damage('p1', 'gone', 't'),
      damage('p2', 'gone', 'b'),
      damage('p3', 'gone', 't'),
    ]);
    expect(bar(el)).toContain('Falta aplicar 10 de dano em Toren');
  });
});

describe('CombatView, the master and a damage with no attacker', () => {
  it('names the target in the card, its group and the bar', async () => {
    const { el } = await mount(fight('h'), [damage('p1', '', 't')]);
    const place = offturn(el)!;
    expect(cards(place)).toEqual(['Dano em Toren']);
    expect(plain(place.querySelector('.dmg__title')?.textContent)).toBe('Dano em Toren');
    expect(plain(el.querySelector('app-combat-bar')?.textContent)).toContain(
      'Falta aplicar 5 de dano em Toren',
    );
  });

  it('keeps several apart, by target', async () => {
    const { el } = await mount(fight('h'), [
      damage('p1', '', 't'),
      damage('p2', '', 'b'),
      damage('p3', '', 't'),
    ]);
    expect(cards(offturn(el)!)).toEqual(['Dano em Toren', 'Dano em Toren', 'Dano em Brisa']);
    expect(plain(el.querySelector('app-combat-bar')?.textContent)).toContain(
      'Falta aplicar 10 de dano em Toren',
    );
  });
});

describe('CombatView, the master acting for a character in a joint turn', () => {
  const joint = fight('t', { turnGroupIds: ['t', 'g'] });
  const hit = damage('p1', 't', 'h', PendingDamageStatus.AWAITING_ROLL);

  it("offers no roll from another combatant's options", async () => {
    const { el, view, fixture } = await mount(joint, [hit]);
    view.actFor.set('t');
    await settle(fixture);
    expect(el.querySelector('[data-testid="acting-band"]')).not.toBeNull();
    expect(button(el, 'Rolar o dano')).toBeUndefined();
  });

  it("offers it from the character's own options", async () => {
    const { el, view, fixture } = await mount(fight('t'), [hit]);
    view.actFor.set('t');
    await settle(fixture);
    expect(button(el, 'Rolar o dano')).toBeDefined();
  });
});

describe('CombatView, what the master waits for comes before the damage off turn', () => {
  const owesSave = fight('b', {
    combatants: [toren, { ...brisa, deathSaveDue: true, hitPointsCurrent: 0 }, goblin, second],
  });

  it("says the wait in the phone's tag", async () => {
    const { el } = await mount(owesSave, [damage('p1', 'g', 't')], []);
    const tags = plain(el.querySelector('.phone__bar .mr-tag')?.textContent);
    expect(tags).toContain('teste contra a morte');
  });

  it('says both in the laptop bar', async () => {
    const { el } = await mount(owesSave, [damage('p1', 'g', 't')]);
    const bar = plain(el.querySelector('app-combat-bar')?.textContent);
    expect(bar).toContain('teste contra a morte');
    expect(bar).toContain('Falta aplicar 5 de dano de Goblin 1');
  });
});

describe('CombatView, the turn passes while the damage off turn is on screen', () => {
  const hit = damage('p1', 'g', 't', PendingDamageStatus.AWAITING_ROLL);

  /** On Brisa's turn; the answer for the next one, Goblin 2, is held until `answer`. */
  async function held() {
    let answer!: (r: GetTurnOptionsResponse) => void;
    const next = new Promise<GetTurnOptionsResponse>((resolve) => (answer = resolve));
    const enc = fight('b');
    const view = mountCombatView({
      enc,
      master: true,
      matches: WIDE,
      api: {
        turnOptions: (...args) => (args[2] === 'b' ? Promise.resolve(options([hit])) : next),
      },
    });
    await settle(view.fixture);
    button(offturn(view.el)!, 'Digitar o resultado')!.click();
    await settle(view.fixture);
    const field = offturn(view.el)!.querySelector('input')!;
    document.body.appendChild(view.el);
    field.focus();
    field.value = '4';
    field.dispatchEvent(new Event('input'));
    return { ...view, enc, field, answer };
  }

  const bar = (el: HTMLElement) => plain(el.querySelector('app-combat-bar')?.textContent);

  it('keeps the card, the typed sum, the focus and the note until the answer', async () => {
    const { el, fixture, state, enc, field, answer } = await held();
    state.apply({ ...enc, currentCombatantId: 'h', revision: 2 });
    await settle(fixture);
    expect(offturn(el)?.querySelector('input')).toBe(field);
    expect(field.value).toBe('4');
    expect(document.activeElement).toBe(field);
    expect(bar(el)).toContain('Falta rolar o dano de Goblin 1');
    answer(options([]));
    await settle(fixture);
    expect(offturn(el)).toBeNull();
    expect(bar(el)).not.toContain('Falta rolar');
    el.remove();
  });

  it("never carries it to another combat's screen", async () => {
    const { el, fixture, state, enc } = await held();
    state.apply({ ...enc, id: 'other', currentCombatantId: 'h' });
    await settle(fixture);
    expect(offturn(el)).toBeNull();
    el.remove();
  });

  it("never carries it to another campaign's screen", async () => {
    const { el, fixture, state, enc } = await held();
    fixture.componentRef.setInput('campaignId', 'other');
    state.apply({ ...enc, currentCombatantId: 'h', revision: 2 });
    await settle(fixture);
    expect(offturn(el)).toBeNull();
    el.remove();
  });
});

describe('CombatView, the question before the fight ends with a damage waiting', () => {
  const question = async (pendings: PendingDamage[], matches: string[]) => {
    const { el, fixture } = await mount(fight('h'), pendings, matches);
    button(el, 'Encerrar combate')!.click();
    await settle(fixture);
    return plain(el.querySelector('#end-text')?.textContent);
  };

  it.each([
    ['laptop', WIDE],
    ['phone', ['(max-width: 767.98px)']],
  ])('names what is discarded and whose it is (%s)', async (_, matches) => {
    const text = await question([damage('p1', 'g', 't'), damage('p2', 'h', 'b')], matches);
    expect(text).toContain('Será descartado: 5 de dano em Toren e 5 de dano em Brisa.');
    expect(text).toContain('Não dá para voltar ao combate.');
  });

  it('is the bare question with nothing waiting', async () => {
    expect(await question([], WIDE)).not.toContain('descartado');
  });
});
