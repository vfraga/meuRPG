// The master rolls or types, from the order, the initiative of a character that came into a running fight.
import { Code, ConnectError } from '@connectrpc/connect';

import {
  CombatantKind,
  EncounterBlockedReason,
  EncounterBlockedSchema,
} from '../../../../gen/meurpg/play/v1/combat_pb';
import { combatant, encounter } from '../../../core/combat/combat-testing';
import { settle } from '../../../../test-settle';
import { mountCombatView, type MountOptions } from './combat-view-testing';

const plain = (t: string | null | undefined) => (t ?? '').replace(/\s+/g, ' ').trim();

const fight = encounter({
  currentCombatantId: 'g',
  combatants: [
    combatant({ id: 'g', label: 'Goblin 2', initiative: 19 }),
    combatant({ id: 't', label: 'Brom', kind: CombatantKind.PLAYER, initiativeBonus: 3 }),
  ],
});

async function open(opts: Partial<MountOptions> = {}) {
  const view = mountCombatView({ enc: fight, master: true, ...opts });
  await settle(view.fixture);
  const row = () => view.el.querySelector<HTMLElement>('[data-combatant="t"]')!;
  const press = async (text: string) => {
    [...row().querySelectorAll('button')].find((b) => plain(b.textContent).includes(text))!.click();
    await settle(view.fixture);
  };
  row().querySelector<HTMLButtonElement>('.row__head')!.click();
  await settle(view.fixture);
  return { ...view, row, press };
}

describe('CombatView, the master and a character without initiative', () => {
  it("rolls in the app and saves a typed face with the setup's calls", async () => {
    const view = await open();
    await view.press('Rolar por Brom');
    await view.press('Digitar pelo jogador');
    const field = view.row().querySelector('input')!;
    field.value = '15';
    field.dispatchEvent(new Event('input'));
    await settle(view.fixture);
    await view.press('Salvar');
    expect(view.callsOf('submitInitiative').map((c) => c.args.slice(2))).toEqual([
      ['t', { inApp: true }],
      ['t', { face: 15 }],
    ]);
  });

  it.each(['roll', 'typed face'])(
    'says once, naming the combatant, that the initiative was rolled (%s)',
    async (way) => {
      const view = await open({
        api: {
          submitInitiative: () => {
            throw new ConnectError('refused', Code.FailedPrecondition, undefined, [
              {
                desc: EncounterBlockedSchema,
                value: { reason: EncounterBlockedReason.INITIATIVE_ALREADY_SET },
              },
            ]);
          },
        },
      });
      if (way === 'roll') {
        await view.press('Rolar por Brom');
      } else {
        await view.press('Digitar pelo jogador');
        const field = view.row().querySelector('input')!;
        field.value = '15';
        field.dispatchEvent(new Event('input'));
        await settle(view.fixture);
        await view.press('Salvar');
      }
      const alerts = [...view.el.querySelectorAll('[role="alert"] p')];
      expect(alerts.map((a) => plain(a.textContent))).toEqual([
        'A iniciativa de Brom já foi rolada.',
      ]);
    },
  );
});
