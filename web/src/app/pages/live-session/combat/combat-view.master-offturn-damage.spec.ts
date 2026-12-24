// The damage of a creature that is not on turn (#1623): the master reads every open damage of the fight in the turn options of
// whoever acts, and the screen draws the others' in a place of their own, over that turn. The card of the combatant on turn
// keeps to its own damage.
import { create } from '@bufbuild/protobuf';

import {
  CombatantKind,
  type PendingDamage,
  PendingDamageSchema,
  PendingDamageStatus,
} from '../../../../gen/meurpg/play/v1/combat_pb';
import { combatant, encounter } from '../../../core/combat/combat-testing';
import { settle } from '../../../../test-settle';
import { mountCombatView } from './combat-view-testing';

const plain = (t: string | null | undefined) =>
  (t ?? '')
    .replace(/\u00a0/g, ' ')
    .replace(/\s+/g, ' ')
    .trim();

const toren = combatant({
  id: 't',
  label: 'Toren',
  kind: CombatantKind.PLAYER,
  characterId: 'toren-c',
  placed: false,
  hitPointsCurrent: 31,
  hitPointsMax: 31,
});
const goblin = combatant({ id: 'g', label: 'Goblin 1', placed: false });
const second = combatant({ id: 'h', label: 'Goblin 2', placed: false });

function damage(
  id: string,
  attackerId: string,
  status = PendingDamageStatus.ROLLED,
  amount = 5,
): PendingDamage {
  return create(PendingDamageSchema, {
    id,
    status,
    attackerId,
    targetId: 't',
    attackKey: 'attack:scimitar',
    damageTypePt: 'cortante',
    amount: status === PendingDamageStatus.ROLLED ? amount : 0,
    diceCount: 1,
    diceSides: 6,
  });
}

/** The view while `current` is on turn and the options of that turn list `pendings`. */
async function mount(current: string, pendings: PendingDamage[], master = true) {
  const enc = encounter({
    combatants: [{ ...toren, mine: !master }, goblin, second],
    currentCombatantId: current,
  });
  const view = mountCombatView({
    enc,
    master,
    matches: ['(min-width: 1024px)'],
    turnOptions: () => ({ pendingDamages: pendings }),
  });
  await settle(view.fixture);
  return view;
}

const offturn = (el: HTMLElement) =>
  el.querySelector<HTMLElement>('[data-testid="offturn-damages"]');

/** The damage cards inside `root`, by their accessible name, in the order drawn. */
const cards = (root: ParentNode) =>
  [...root.querySelectorAll('[role="group"][aria-label^="Dano de "]')].map((g) =>
    g.getAttribute('aria-label'),
  );

const buttons = (root: ParentNode) =>
  [...root.querySelectorAll('button')].map((b) => plain(b.textContent));

describe('CombatView, the master and the damage of a creature off turn', () => {
  it("draws a creature's rolled damage over a player's turn, with its name and the actions", async () => {
    const { el } = await mount('t', [damage('p1', 'g')]);
    const place = offturn(el);
    expect(place).not.toBeNull();
    expect(cards(place!)).toEqual(['Dano de Goblin 1 em Toren']);
    expect(plain(place!.textContent)).toContain('Goblin 1');
    expect(buttons(place!)).toEqual(expect.arrayContaining(['Aplicar 5 de dano', 'Não aplicar']));
    expect(cards(el)).toEqual(['Dano de Goblin 1 em Toren']);
  });

  it("offers the roll of a creature's damage still to roll", async () => {
    const { el } = await mount('t', [damage('p1', 'g', PendingDamageStatus.AWAITING_ROLL)]);
    const place = offturn(el);
    expect(place).not.toBeNull();
    expect(cards(place!)).toEqual(['Dano de Goblin 1 em Toren']);
    expect(buttons(place!).some((b) => b.endsWith('Rolar dano'))).toBe(true);
  });

  it('draws one card per attacker, oldest first', async () => {
    const { el } = await mount('t', [damage('p1', 'h'), damage('p2', 'g')]);
    const place = offturn(el);
    expect(place).not.toBeNull();
    expect(cards(place!)).toEqual(['Dano de Goblin 2 em Toren', 'Dano de Goblin 1 em Toren']);
  });

  it('keeps the damage of the one on turn in its own card and the others over it, neither twice', async () => {
    const { el } = await mount('g', [damage('p1', 'g'), damage('p2', 'h')]);
    const place = offturn(el);
    expect(place).not.toBeNull();
    expect(cards(place!)).toEqual(['Dano de Goblin 2 em Toren']);
    expect(cards(el.querySelector('app-npc-card')!)).toEqual(['Dano de Goblin 1 em Toren']);
    expect(cards(el).sort()).toEqual(['Dano de Goblin 1 em Toren', 'Dano de Goblin 2 em Toren']);
  });

  it('keeps the place while the master acts for the character', async () => {
    const { el, view, fixture } = await mount('t', [damage('p1', 'g')]);
    view.actFor.set('t');
    await settle(fixture);
    expect(el.querySelector('[data-testid="acting-band"]')).not.toBeNull();
    expect(offturn(el)).not.toBeNull();
    expect(cards(el)).toEqual(['Dano de Goblin 1 em Toren']);
  });

  it('has no place while no damage is open', async () => {
    const { el } = await mount('t', []);
    expect(offturn(el)).toBeNull();
  });

  it('never draws it for a player', async () => {
    const { el } = await mount('t', [damage('p1', 'g')], false);
    expect(offturn(el)).toBeNull();
  });

  it('says in the bar whose damage is owed', async () => {
    const { el } = await mount('t', [damage('p1', 'g')]);
    expect(plain(el.querySelector('app-combat-bar')?.textContent)).toContain(
      'Falta aplicar 5 de dano de Goblin 1',
    );
  });

  it("does not draw the card of the player on turn for another creature's damage", async () => {
    const { el } = await mount('t', [damage('p1', 'g')]);
    expect(el.querySelector('[data-testid="act-as-card"]')).not.toBeNull();
    expect(el.querySelector('app-npc-card')).toBeNull();
  });
});
