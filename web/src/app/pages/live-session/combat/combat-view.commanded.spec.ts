// The owner's page of a creature that acts with the owner's bonus action (#874).
import { create } from '@bufbuild/protobuf';
import { Code, ConnectError } from '@connectrpc/connect';

import {
  CombatantKind,
  CombatantSide,
  EncounterBlockedReason,
  EncounterBlockedSchema,
  OpportunityOfferSchema,
} from '../../../../gen/meurpg/play/v1/combat_pb';
import { combatant, encounter } from '../../../core/combat/combat-testing';
import { flat } from '../../../core/creatures/creatures-testing';
import { mountCombatView } from './combat-view-testing';

const nadia = combatant({
  id: 'b',
  label: 'Nádia',
  kind: CombatantKind.PLAYER,
  side: CombatantSide.PARTY,
  characterId: 'char-b',
  mine: true,
  controlledByMe: true,
});
const canhao = (over = {}) =>
  combatant({
    id: 'c',
    label: 'Canhão',
    kind: CombatantKind.CREATURE,
    ownerCharacterId: 'char-b',
    controlledByMe: true,
    actsOnOwnerBonus: true,
    hitPointsCurrent: 25,
    monsterKey: 'monster:canhao',
    ...over,
  });
const at = (over = {}, revision = 1) =>
  encounter({ revision, currentCombatantId: 'b', combatants: [nadia, canhao(over)] });
const creatures = { statBlock: async () => ({ armorClass: 18 }) };
const settle = async (f: { detectChanges(): void; whenStable(): Promise<unknown> }) => {
  f.detectChanges();
  await f.whenStable();
  f.detectChanges();
};

describe('CombatView: the owner of a commanded creature (#874)', () => {
  it("says it waits when the creature walked out of a reach: the owner's turn is held", async () => {
    const enc = {
      ...at(),
      combatants: [nadia, canhao(), combatant({ id: 'g', label: 'Goblin 1' })],
      opportunityOffers: [
        create(OpportunityOfferSchema, {
          id: 'o1',
          moverId: 'c',
          moverLabel: 'Canhão',
          reactorId: 'g',
          reactorLabel: 'Goblin 1',
        }),
      ],
    };
    const { fixture } = mountCombatView({ enc, creatures });
    await settle(fixture);
    expect(flat(fixture.nativeElement as HTMLElement)).toContain('Esperando a reação do mestre');
    expect(flat(fixture.nativeElement as HTMLElement)).toContain('O movimento do Canhão já valeu');
  });

  it('sends UseCreatureAction for a text action', async () => {
    const { view, callsOf } = mountCombatView({ enc: at(), creatures });
    await view.useTextAction('c', 'x#sinal');
    expect(callsOf('useCreatureAction')[0].args.slice(0, 5)).toEqual([
      'c',
      'enc',
      'c',
      'x#sinal',
      [],
    ]);
  });

  it('says the creature already acted when "Usar" comes late, not the player', async () => {
    const { view } = mountCombatView({
      enc: at(),
      creatures,
      api: {
        useCreatureAction: async () => {
          throw new ConnectError('used', Code.FailedPrecondition, undefined, [
            {
              desc: EncounterBlockedSchema,
              value: create(EncounterBlockedSchema, { reason: EncounterBlockedReason.ACTION_USED }),
            },
          ]);
        },
      },
    });
    await view.useTextAction('c', 'x#sinal');
    expect(view.calls.error()).toBe('O Canhão já agiu neste turno.');
  });

  it('keeps the move page open for the creature, which is in no turn', async () => {
    const { view, state, fixture } = mountCombatView({ enc: at(), creatures });
    view.moves.openCreature('c');
    await settle(fixture);
    expect(state.moving()).toBe(true);
  });

  it('says it left at 0 hit points, with Entendi, and goes back to the character', async () => {
    const { view, state, fixture } = mountCombatView({ enc: at(), creatures });
    await settle(fixture);
    view.tabId.set('c');
    await settle(fixture);
    state.apply(at({ defeated: true, hitPointsCurrent: 0 }, 2));
    await settle(fixture);
    const el = fixture.nativeElement as HTMLElement;
    const notice = el.querySelector('[data-testid="commanded-down"]')!;
    expect(flat(notice)).toContain('O Canhão chegou a 0 PV e saiu do combate.');
    expect(notice.closest('[role="status"]')).not.toBeNull();
    expect(view.tabId()).toBe('character');
    notice.querySelector('button')!.click();
    await settle(fixture);
    expect(el.querySelector('[data-testid="commanded-down"]')).toBeNull();
  });

  it("puts its row in the owner's class tab, which only opens its tab", async () => {
    const { view, fixture } = mountCombatView({ enc: at(), creatures });
    await settle(fixture);
    const el = fixture.nativeElement as HTMLElement;
    const row = el.querySelector('app-commanded-rows')!;
    // No class feature of her own: the tab is there for the row, and counts it.
    const panel = row.closest('[role="tabpanel"]')!;
    const button = el.querySelector(`#${panel.getAttribute('aria-labelledby')}`)!;
    expect(flat(button)).toContain('1');
    expect(flat(row)).toContain('Anda e ataca com a sua ação bônus.');
    row.querySelector('button')!.click();
    await settle(fixture);
    expect(view.tabId()).toBe('c');
  });

  const refusal = (reason: EncounterBlockedReason, over = {}) =>
    new ConnectError('refused', Code.FailedPrecondition, undefined, [
      {
        desc: EncounterBlockedSchema,
        value: create(EncounterBlockedSchema, { reason, ...over }),
      },
    ]);
  const moved = async (move: () => Promise<unknown>) => {
    const { view, fixture } = mountCombatView({ enc: at(), creatures, api: { move } });
    view.moves.openCreature('c');
    await settle(fixture);
    return view;
  };
  const ok = (over = {}) => ({ encounter: at({ movementUsedDft: 100 }, 2), ...over });

  it('says the creature jumped, not the player', async () => {
    const view = await moved(async () => ok());
    await view.moves.confirmJump({ kind: 'long', square: { col: 2, row: 1 } });
    expect(view.moves.moveNote()).toBe('O Canhão saltou 3,0\u00a0m.');
  });

  it('says the creature stopped short', async () => {
    const view = await moved(async () => ok({ stoppedEarly: true }));
    await view.moves.confirmMove({ col: 2, row: 1 });
    expect(view.moves.moveNote()).toBe('O Canhão parou antes: algo bloqueou o caminho.');
  });

  it("says the jump past its limit is the creature's", async () => {
    const view = await moved(async () => {
      throw refusal(EncounterBlockedReason.TOO_FAR, { jumpLimitDft: 100, missingDft: 50 });
    });
    await view.moves.confirmJump({ kind: 'long', square: { col: 9, row: 1 } });
    expect(view.moves.moveError()).toContain('Longe demais para o salto do Canhão: ele vai até');
  });

  it('says the creature did not leave its place at a locked door', async () => {
    const view = await moved(async () => {
      throw refusal(EncounterBlockedReason.DOOR_LOCKED);
    });
    await view.moves.confirmMove({ col: 2, row: 1 });
    expect(view.moves.moveError()).toContain('o Canhão não saiu do lugar');
  });

  it('says the creature already stands', async () => {
    const { view } = mountCombatView({
      enc: at(),
      creatures,
      api: {
        standUp: async () => {
          throw refusal(EncounterBlockedReason.NOT_PRONE);
        },
      },
    });
    await view.standUp('c');
    expect(view.calls.error()).toBe('O Canhão já está de pé. A tela foi atualizada.');
  });
});
