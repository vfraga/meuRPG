// The window's own sheet asks for the damage of a readied attack that hits: the page opens no second one (#938, #948).
import { create } from '@bufbuild/protobuf';

import {
  CombatantKind,
  type PendingDamage,
  PendingDamageSchema,
  PendingDamageStatus,
  ReactionKind,
} from '../../../../gen/meurpg/play/v1/combat_pb';
import { AttackKind, TurnOptionsSchema } from '../../../../gen/meurpg/rules/v1/rules_pb';
import { combatant, encounter, reactionWindow } from '../../../core/combat/combat-testing';
import { settle } from '../../../../test-settle';
import { AttackSheet } from './attack-sheet/attack-sheet';
import { ReadiedWindowSheet } from './readied-window-sheet/readied-window-sheet';
import { mountCombatView } from './combat-view-testing';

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
const goblin = combatant({ id: 'g', label: 'Goblin 1', placed: false });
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
    targetId: 'g',
    attackKey: 'attack:longbow',
    status: PendingDamageStatus.AWAITING_ROLL,
    diceCount: 1,
    diceSides: 8,
  });
  return Object.assign(base, over);
}

const bite = damage('c', { attackerId: 'w', attackKey: 'attack:bite', actionNamePt: 'Mordida' });

async function mount(setup: { reactor?: 'p' | 'w'; before?: PendingDamage[] }) {
  const reactor = setup.reactor ?? 'p';
  const combatants = [pen, goblin, ...(reactor === 'w' ? [wolf] : [])];
  const table = { damages: setup.before ?? [] };
  const window = reactionWindow({
    id: 'w1',
    kind: ReactionKind.READIED,
    reactorId: reactor,
    reactorLabel: reactor === 'w' ? 'Lobo 1' : 'Pensantus',
    reactorIsPlayer: true,
  });
  const view = mountCombatView({
    enc: encounter({
      revision: 1,
      combatants,
      currentCombatantId: 'g',
      reactionWindows: [window],
    }),
    master: false,
    creatures: { statBlock: async () => ({ armorClass: 13 }) },
    turnOptions: (id) => ({
      options: create(TurnOptionsSchema, {
        attacks: [
          {
            attack:
              id === 'w'
                ? { key: 'attack:bite', name: 'Bite', namePt: 'Mordida', kind: AttackKind.WEAPON }
                : { key: 'attack:longbow', name: 'Longbow', namePt: 'Arco longo' },
          },
        ],
        spells: [{ spell: { key: 'spell:spike-growth', namePt: 'Crescer Espinhos' } }],
      }),
      pendingDamages: table.damages.filter((d) => (id === 'w') === (d.attackerId === 'w')),
    }),
  });
  await settle(view.fixture);
  let revision = 1;
  /** The combat changed: the server's next revision, with what now waits. */
  const refresh = async (damages: PendingDamage[] = table.damages) => {
    table.damages = damages;
    view.state.apply(encounter({ revision: ++revision, combatants, currentCombatantId: 'g' }));
    await settle(view.fixture);
  };
  /** The window's sheet is closed after a use that went through. */
  const release = async (damages: PendingDamage[]) => {
    const sheet = view.opened[0];
    expect(sheet.component).toBe(ReadiedWindowSheet);
    table.damages = damages;
    view.state.apply(encounter({ revision: ++revision, combatants, currentCombatantId: 'g' }));
    sheet.close();
    await settle(view.fixture);
  };
  return { ...view, release, refresh };
}

const resumeId = (data: Record<string, unknown>) =>
  (data['resume'] as { pending: PendingDamage }).pending.id;

describe('CombatView, the damage of a released readied action', () => {
  it('opens nothing by itself after the window closed on a hit: the notice says the damage and opens its one sheet', async () => {
    const view = await mount({});
    await view.release([damage('a')]);
    await view.refresh();
    expect(view.opened).toHaveLength(1);
    expect(view.el.textContent).toContain('Falta rolar o dano');
    const roll = [...view.el.querySelectorAll<HTMLButtonElement>('button')].find((b) =>
      b.textContent?.includes('Rolar o dano'),
    );
    roll!.click();
    await settle(view.fixture);
    expect(view.opened).toHaveLength(2);
    expect(view.opened[1].component).toBe(AttackSheet);
    expect(resumeId(view.opened[1].config.data)).toBe('a');
  });

  it('says nothing after a miss', async () => {
    const view = await mount({});
    await view.release([]);
    expect(view.opened).toHaveLength(1);
    expect(view.el.textContent).not.toContain('Falta rolar o dano');
  });

  it("opens nothing by itself for a creature's hit", async () => {
    const view = await mount({ reactor: 'w' });
    await view.release([bite]);
    await view.refresh();
    expect(view.opened).toHaveLength(1);
  });

  it('keeps the notice when the sheet of a release of darts is closed with the damage owed', async () => {
    const view = await mount({});
    await view.release([damage('d', { attackKey: 'spell:magic-missile', diceSides: 4 })]);
    expect(view.opened).toHaveLength(1);
    expect(view.el.querySelector('[data-testid=owed-damage]')?.textContent).toContain(
      'Falta rolar o dano',
    );
  });
});
