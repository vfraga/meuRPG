import { create } from '@bufbuild/protobuf';

import { CuttingWordsAsk } from '../../../../gen/meurpg/characters/v1/characters_pb';
import {
  CombatantCuttingWordsSchema,
  CombatantKind,
  CombatantSide,
  CombatantState,
  ReactionKind,
  type Encounter,
} from '../../../../gen/meurpg/play/v1/combat_pb';
import { combatant, encounter, reactionWindow } from '../../../core/combat/combat-testing';
import { mountCombatView } from './combat-view-testing';

// Where the bard's Palavras de Interrupção row stands in the combat view (#1524): the rail from 1024 px, the turn card under it,
// one status region for the master's change on the page, and the window of this bard.

const LAPTOP = '(min-width: 1024px)';
const words = create(CombatantCuttingWordsSchema, {
  ask: CuttingWordsAsk.ONLY_ATTACKS,
  allies: false,
  usesLeft: 2,
});
const bard = combatant({
  id: 't',
  label: 'Toren',
  kind: CombatantKind.PLAYER,
  side: CombatantSide.PARTY,
  characterId: 'toren-c',
  mine: true,
  placed: false,
  cuttingWords: words,
} as never);
const plain = { ...bard, cuttingWords: undefined } as typeof bard;
const goblin = combatant({ id: 'g', label: 'Goblin', placed: false });

const offTurn = (own = bard, over: Partial<Encounter> = {}) =>
  encounter({ currentCombatantId: 'g', combatants: [own, goblin], ...over });

const rows = (el: HTMLElement) => [...el.querySelectorAll('app-cutting-words-row')];
const shown = (el: HTMLElement) => rows(el).filter((r) => r.querySelector('app-action-row'));
const statuses = (el: HTMLElement) => el.querySelectorAll('app-cutting-words-row [role="status"]');

describe("CombatView: the bard's Palavras de Interrupção row", () => {
  it('stands in the rail from 1024 px off turn, the one row and the one status region on the page', () => {
    const { el, view } = mountCombatView({ enc: offTurn(), matches: [LAPTOP] });
    expect(view.offRail()?.id).toBe('t');
    expect(shown(el)).toHaveLength(1);
    expect(el.querySelector('.player__blocks app-cutting-words-row app-action-row')).not.toBeNull();
    expect(el.querySelector('app-turn-panel app-cutting-words-row app-action-row')).toBeNull();
    expect(statuses(el)).toHaveLength(1);
  });

  it('stands in the turn card under 1024 px, with one status region', () => {
    const { el } = mountCombatView({ enc: offTurn(), matches: [] });
    expect(shown(el)).toHaveLength(1);
    expect(el.querySelector('app-turn-panel app-cutting-words-row app-action-row')).not.toBeNull();
    expect(statuses(el)).toHaveLength(1);
  });

  it('keeps the rail for a bard that is down, without the reaction line', () => {
    const down = { ...bard, state: CombatantState.DOWN } as typeof bard;
    const { el, view } = mountCombatView({ enc: offTurn(down), matches: [LAPTOP] });
    expect(view.offRail()?.id).toBe('t');
    expect(view.offReaction()).toBeNull();
    expect(el.querySelector<HTMLElement>('.offturn')!.hidden).toBe(true);
  });

  it('has no row and no status region for a character that is no bard', () => {
    const { el, view } = mountCombatView({ enc: offTurn(plain), matches: [LAPTOP] });
    expect(view.offRail()?.id).toBe('t');
    expect(shown(el)).toHaveLength(0);
    expect(statuses(el)).toHaveLength(0);
    expect(el.querySelector('.offturn')).not.toBeNull();
  });

  it("is not in the rail on the player's own turn (the Bardo tab has it)", () => {
    const { view } = mountCombatView({
      enc: offTurn(bard, { currentCombatantId: 't' }),
      matches: [LAPTOP],
    });
    expect(view.offRail()).toBeNull();
  });

  it('knows a Cutting Words window of this bard is open, once for every place', () => {
    const open = reactionWindow({
      id: 'w1',
      kind: ReactionKind.CUTTING_WORDS,
      reactorId: 't',
      prompt: {
        case: 'cuttingWords',
        value: { rollerLabel: 'Hobgoblin', dieSides: 8, usesLeft: 2 },
      } as never,
    } as never);
    expect(mountCombatView({ enc: offTurn() }).view.cuttingWindow()).toBe(false);
    expect(
      mountCombatView({ enc: offTurn(bard, { reactionWindows: [open] }) }).view.cuttingWindow(),
    ).toBe(true);
  });
});
