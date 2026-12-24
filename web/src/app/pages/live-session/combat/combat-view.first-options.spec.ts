import {
  CombatantKind,
  CombatantSide,
  EncounterMode,
  ReadiedKind,
  ReadiedStatus,
} from '../../../../gen/meurpg/play/v1/combat_pb';
import { combatant, encounter, spellZone } from '../../../core/combat/combat-testing';
import { settle } from '../../../../test-settle';
import { PHONE_QUERY } from '../../../shared/map-view/media-query';
import { mountCombatView } from './combat-view-testing';

// The creature's card of the master's "Turno" grows when the first options of the turn come, and moves what stands under it. The
// controls there wait for them: a press never lands on a place the control just left.

const table = (turn: string, revision: number) =>
  encounter({
    mode: EncounterMode.THEATRE,
    mapId: '',
    gridColumns: 0,
    gridRows: 0,
    round: 2,
    revision,
    currentCombatantId: turn,
    combatants: [
      combatant({ id: 'z1', label: 'Zumbi 1', placed: false } as never),
      combatant({ id: 'z2', label: 'Zumbi 2', placed: false } as never),
      combatant({
        id: 'd',
        label: 'Dragão',
        placed: false,
        legendary: {
          actionsPerRound: 3,
          actionsLeft: 3,
          usableNow: true,
          options: [
            {
              key: 'detect',
              name: 'Detect',
              namePt: 'Detectar',
              cost: 1,
              kind: 'text',
              text: 'x',
              affordable: true,
              attackKey: '',
            },
          ],
        },
      } as never),
      combatant({
        id: 't',
        label: 'Toren',
        kind: CombatantKind.PLAYER,
        side: CombatantSide.PARTY,
        characterId: 'toren-c',
        placed: false,
        readied: {
          id: 'r1',
          triggerText: 'Quando o zumbi passar pela porta',
          kind: ReadiedKind.ATTACK,
          actionNamePt: 'Espada longa',
          targetCombatantId: 'z1',
          status: ReadiedStatus.WAITING,
        },
      } as never),
    ],
    zones: [spellZone({ id: 'zone', ownerCombatantId: 'z1' } as never)],
  } as never);

/** The master's phone with every `GetTurnOptions` held: `answer` and `fail` end the oldest one still out. */
async function held(turn = 'z1') {
  const out: { resolve: (v: unknown) => void; reject: (e: unknown) => void }[] = [];
  const m = mountCombatView({
    enc: table(turn, 1),
    master: true,
    matches: [PHONE_QUERY],
    api: {
      turnOptions: () => new Promise((resolve, reject) => out.push({ resolve, reject })),
      fireReadied: () => table(turn, 1),
    },
  });
  await settle(m.fixture, 2);
  const find = (text: string): HTMLButtonElement => {
    const all = Array.from(m.el.querySelectorAll<HTMLButtonElement>('button'));
    const found = all.find((b) => (b.getAttribute('aria-label') ?? b.textContent)?.includes(text));
    expect(found, text).toBeTruthy();
    return found!;
  };
  return {
    ...m,
    find,
    off: (text: string) => {
      const b = find(text);
      return b.disabled || b.getAttribute('aria-disabled') === 'true';
    },
    answer: async () => {
      out.shift()!.resolve({ attackTargets: [], spellTargets: [], pendingDamages: [] });
      await settle(m.fixture, 2);
    },
    fail: async () => {
      out.shift()!.reject(new Error('down'));
      await settle(m.fixture, 2);
    },
    change: async (to: string, revision: number) => {
      m.state.apply(table(to, revision));
      await settle(m.fixture, 2);
    },
  };
}

const FIRE = 'Disparar a ação de Toren';

describe('CombatView: what stands under the creature’s card waits for the first options of the turn', () => {
  it('keeps "Disparar" off, saying it waits, until they come, and then it fires', async () => {
    const t = await held();
    const fire = t.find(FIRE);
    expect(t.off(FIRE)).toBe(true);
    expect(fire.getAttribute('aria-busy')).toBe('true');
    const why = t.el.querySelector(`#${fire.getAttribute('aria-describedby')}`);
    expect(why?.textContent?.trim()).toBe('Carregando as opções da vez.');
    fire.click();
    await settle(t.fixture, 2);
    expect(t.callsOf('fireReadied')).toHaveLength(0);

    await t.answer();
    expect(t.off(FIRE)).toBe(false);
    expect(fire.getAttribute('aria-busy')).toBeNull();
    expect(fire.getAttribute('aria-describedby')).toBeNull();
    fire.click();
    await settle(t.fixture, 2);
    expect(t.callsOf('fireReadied')).toHaveLength(1);
  });

  it('does not wait again for a new read of the same turn, and does on the next one', async () => {
    const t = await held();
    await t.answer();
    await t.change('z1', 2);
    expect(t.callsOf('turnOptions')).toHaveLength(2);
    expect(t.off(FIRE)).toBe(false);
    await t.change('z2', 3);
    expect(t.off(FIRE)).toBe(true);
    await t.answer();
    // The answer of the turn that ended frees nothing: the one of this turn does.
    expect(t.off(FIRE)).toBe(true);
    await t.answer();
    expect(t.off(FIRE)).toBe(false);
  });

  it('is free when reading them fails', async () => {
    const t = await held();
    await t.fail();
    expect(t.off(FIRE)).toBe(false);
  });

  it.each(['Mais ações de Raio Lunar', 'Usar: Detectar', 'Agarrar ou empurrar por um NPC'])(
    'keeps "%s" off until they come',
    async (name) => {
      const t = await held();
      expect(t.off(name)).toBe(true);
      await t.answer();
      expect(t.off(name)).toBe(false);
    },
  );
});
