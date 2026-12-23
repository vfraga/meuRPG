// A readied attack that hits opens the damage's sheet at once for the readier's player (#948).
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
import { CastSheet } from './cast-sheet/cast-sheet';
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

async function mount(setup: { reactor?: 'p' | 'w'; master?: boolean; before?: PendingDamage[] }) {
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
    master: !!setup.master,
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
  /** The window's sheet answers with a use that went through (or closes with nothing). */
  const release = async (damages: PendingDamage[], answered = true) => {
    const sheet = view.opened[0];
    expect(sheet.component).toBe(ReadiedWindowSheet);
    if (answered) {
      (sheet.config.data['releasing'] as (() => void) | undefined)?.();
    }
    table.damages = damages;
    view.state.apply(encounter({ revision: ++revision, combatants, currentCombatantId: 'g' }));
    sheet.close(answered ? { released: reactor, revision } : undefined);
    await settle(view.fixture);
  };
  return { ...view, release, refresh };
}

const resumeId = (data: Record<string, unknown>) =>
  (data['resume'] as { pending: PendingDamage }).pending.id;

afterEach(() => document.querySelectorAll('[data-fake-dialog]').forEach((d) => d.remove()));

describe('CombatView, the damage of a released readied action', () => {
  it('opens the damage of a hit at once, once, and leaves the notice when it is closed', async () => {
    const view = await mount({});
    await view.release([damage('a')]);
    expect(view.opened).toHaveLength(2);
    expect(view.opened[1].component).toBe(AttackSheet);
    expect(resumeId(view.opened[1].config.data)).toBe('a');
    view.opened[1].close();
    await view.refresh();
    expect(view.opened).toHaveLength(2);
    expect(view.el.textContent).toContain('Falta rolar o dano');
  });

  it('opens nothing for a miss, and nothing for a damage that comes later', async () => {
    const view = await mount({});
    await view.release([]);
    await view.refresh([damage('a')]);
    expect(view.opened).toHaveLength(1);
  });

  it('opens nothing for a damage that already waited', async () => {
    const view = await mount({ before: [damage('old')] });
    await view.release([damage('old')]);
    expect(view.opened).toHaveLength(1);
  });

  it('opens nothing when the sheet closes with no release (passed or held)', async () => {
    const view = await mount({});
    await view.release([damage('a')], false);
    expect(view.opened).toHaveLength(1);
  });

  it('opens nothing for a hit that waits for a reaction', async () => {
    const view = await mount({});
    await view.release([damage('a', { status: PendingDamageStatus.AWAITING_REACTION })]);
    await view.refresh([damage('a')]);
    expect(view.opened).toHaveLength(1);
  });

  it("opens the cast sheet at a spell's damage", async () => {
    const view = await mount({});
    await view.release([damage('s', { attackKey: 'spell:spike-growth' })]);
    expect(view.opened).toHaveLength(2);
    expect(view.opened[1].component).toBe(CastSheet);
    expect((view.opened[1].config.data['resume'] as PendingDamage[]).map((p) => p.id)).toEqual([
      's',
    ]);
  });

  it("opens a creature's damage with the creature as the attacker", async () => {
    const view = await mount({ reactor: 'w' });
    await view.release([bite]);
    expect(view.opened).toHaveLength(2);
    expect(view.opened[1].component).toBe(AttackSheet);
    expect(view.opened[1].config.data['attackerId']).toBe('w');
    expect(resumeId(view.opened[1].config.data)).toBe('c');
  });

  it('opens nothing over another sheet, then or later', async () => {
    const view = await mount({});
    const other = document.createElement('div');
    other.setAttribute('role', 'dialog');
    other.setAttribute('data-fake-dialog', '');
    document.body.append(other);
    await view.release([damage('a')]);
    other.remove();
    await view.refresh();
    expect(view.opened).toHaveLength(1);
    expect(view.el.textContent).toContain('Falta rolar o dano');
  });

  it("opens nothing on the master's page", async () => {
    const view = await mount({ master: true });
    await view.refresh([damage('a')]);
    expect(view.opened).toHaveLength(0);
  });
});
