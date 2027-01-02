// A release with no dice of its own (darts, a saving throw) still rolls its damage in the window's sheet (#938).
import { ApplicationRef } from '@angular/core';
import { create } from '@bufbuild/protobuf';
import { Code, ConnectError } from '@connectrpc/connect';
import { TestBed } from '@angular/core/testing';
import { MAT_DIALOG_DATA, MatDialogRef } from '@angular/material/dialog';

import { DiceMode, DicePreference } from '../../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import {
  GetTurnOptionsResponseSchema,
  PendingDamageSchema,
  PendingDamageStatus,
  ReactionKind,
  ReadiedActionSchema,
  ReadiedKind,
  ReadiedStatus,
  SaveOutcome,
  SpellCastSchema,
  SpellTargetsSchema,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { LastingEffectOutcome } from '../../../../../gen/meurpg/play/v1/lasting_effects_pb';
import { SpellDetailsSchema, TurnOptionsSchema } from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { CombatClient } from '../../../../core/combat/combat-client';
import { fakeCombatClient } from '../../../../core/combat/combat-client-testing';
import { CombatState as State } from '../../../../core/combat/combat-state';
import { combatant, encounter, reactionWindow } from '../../../../core/combat/combat-testing';
import { SpellCatalog } from '../../../../core/combat/spell-catalog';
import { ResourceClient } from '../../../../core/resources/resources-client';
import { ReadiedWindowSheet, type ReadiedWindowSheetData } from './readied-window-sheet';

const flat = (n: Element | null | undefined) =>
  n?.textContent
    ?.replace(/\s+/g, ' ')
    .replace(/\u00a0/g, ' ')
    .trim() ?? '';

const window = reactionWindow({
  id: 'w1',
  kind: ReactionKind.READIED,
  reactorId: 'caio',
  reactorLabel: 'Caio',
  reactorIsPlayer: true,
  forYou: true,
} as never);

const combatants = () => [
  combatant({ id: 'caio', label: 'Caio', mine: true }),
  combatant({ id: 'z1', label: 'Zumbi 1' }),
];

const damage = (attackKey: string, over: object = {}) =>
  create(PendingDamageSchema, {
    id: 'p1',
    attackerId: 'caio',
    targetId: 'z1',
    attackKey,
    status: PendingDamageStatus.AWAITING_ROLL,
    diceCount: 2,
    diceSides: 4,
    ...over,
  } as never);

interface Spell {
  readonly key: string;
  readonly name: string;
  readonly spellTargets: object;
}

const missiles: Spell = {
  key: 'spell:magic-missile',
  name: 'Mísseis Mágicos',
  spellTargets: {
    spellKey: 'spell:magic-missile',
    maxTargets: 3,
    darts: [{ slotLevel: 1, darts: 3 }],
    targets: [{ combatantId: 'z1', label: 'Zumbi 1' }],
  },
};

const flame: Spell = {
  key: 'spell:sacred-flame',
  name: 'Chama Sagrada',
  spellTargets: {
    spellKey: 'spell:sacred-flame',
    maxTargets: 1,
    targets: [{ combatantId: 'z1', label: 'Zumbi 1' }],
  },
};

describe('ReadiedWindowSheet: the damage of a release with no dice of its own (#938)', () => {
  const answerReaction = vi.fn();
  const rollDamage = vi.fn();
  const close = vi.fn();

  beforeEach(() => {
    answerReaction.mockReset();
    rollDamage.mockReset();
    close.mockReset();
  });

  function setup(spell: Spell, mode = DiceMode.PHYSICAL, pendings: () => object[] = () => []) {
    const row = create(ReadiedActionSchema, {
      id: 'r1',
      triggerText: 'Quando o zumbi passar pela porta',
      kind: ReadiedKind.SPELL,
      actionKey: spell.key,
      actionNamePt: spell.name,
      targetCombatantId: 'z1',
      slotLevel: 1,
      status: ReadiedStatus.WAITING,
    } as never);
    const state = new State();
    state.apply(
      encounter({
        combatants: [
          combatant({ id: 'caio', label: 'Caio', mine: true, readied: row }),
          combatant({ id: 'z1', label: 'Zumbi 1' }),
        ],
        reactionWindows: [window],
      } as never),
    );
    const data: ReadiedWindowSheetData = {
      campaignId: 'c',
      encounterId: 'enc',
      window,
      round: 2,
      readied: row,
      reactorLabel: 'Caio',
      state,
      diceMode: mode,
      preference: mode === DiceMode.APP ? DicePreference.APP : DicePreference.PHYSICAL,
    };
    TestBed.resetTestingModule();
    TestBed.configureTestingModule({
      providers: [
        { provide: MAT_DIALOG_DATA, useValue: data },
        { provide: MatDialogRef, useValue: { close, disableClose: false } },
        {
          provide: SpellCatalog,
          useValue: {
            details: async () =>
              create(SpellDetailsSchema, { spell: { key: spell.key, level: 1 } } as never),
          },
        },
        { provide: ResourceClient, useValue: {} },
        {
          provide: CombatClient,
          useValue: fakeCombatClient({
            answerReaction,
            rollDamage,
            markReactionRolling: async () =>
              encounter({
                revision: 2,
                combatants: combatants(),
                reactionWindows: [window],
              } as never),
            turnOptions: async () =>
              create(GetTurnOptionsResponseSchema, {
                pendingDamages: pendings() as never,
                options: create(TurnOptionsSchema, {}),
                spellTargets: [create(SpellTargetsSchema, spell.spellTargets as never)],
              }),
          }),
        },
      ],
    });
    const fixture = TestBed.createComponent(ReadiedWindowSheet);
    fixture.detectChanges();
    TestBed.inject(ApplicationRef).tick();
    const el = fixture.nativeElement as HTMLElement;
    const settle = async () => {
      await TestBed.inject(ApplicationRef).whenStable();
      fixture.detectChanges();
      TestBed.inject(ApplicationRef).tick();
    };
    const button = (text: string) =>
      Array.from(el.querySelectorAll('button')).find((b) => flat(b).includes(text))!;
    return { el, settle, button, state };
  }

  /** The release, with the darts placed when the spell has them. */
  async function release(s: ReturnType<typeof setup>) {
    await s.settle();
    for (let i = 0; i < 3; i++) {
      (
        s.el.querySelector('button[aria-label^="Pôr um dardo"]') as HTMLButtonElement | null
      )?.click();
      await s.settle();
    }
    (s.el.querySelector('[data-use]') as HTMLButtonElement).click();
    await s.settle();
  }

  const cast = (spell: Spell, pendings: object[]) => ({
    encounter: encounter({ revision: 5, combatants: combatants() } as never),
    cast: create(SpellCastSchema, {
      spellKey: spell.key,
      targets: [{ combatantId: 'z1' }],
      pendingDamages: pendings,
    } as never),
  });

  const rolled = (spell: Spell) => ({
    encounter: encounter({ revision: 6, combatants: combatants() } as never),
    pending: damage(spell.key, { status: PendingDamageStatus.APPLIED, amount: 5 }),
    cast: [],
  });

  async function typeSum(s: ReturnType<typeof setup>, sum: string) {
    const field = s.el.querySelector('app-roll-picker input') as HTMLInputElement;
    field.value = sum;
    field.dispatchEvent(new Event('input'));
    await s.settle();
    s.button(`Confirmar ${sum}`).click();
    await s.settle();
  }

  for (const spell of [missiles, flame]) {
    it(`asks the damage of a held ${spell.name} in the sheet, and rolls the sum typed`, async () => {
      answerReaction.mockResolvedValue(cast(spell, [damage(spell.key)]));
      rollDamage.mockResolvedValue(rolled(spell));
      const s = setup(spell);
      await release(s);
      expect(close).not.toHaveBeenCalled();
      expect(flat(s.el.querySelector('.body'))).toContain('Role 2d4 para o dano');
      await typeSum(s, '5');
      expect(rollDamage.mock.calls[0]).toContain('p1');
      expect(rollDamage.mock.calls[0]).toContainEqual({ sum: 5 });
      expect(s.button('Voltar à sessão')).toBeTruthy();
    });
  }

  it('rolls the damage of the darts in the app at a table where the app rolls', async () => {
    answerReaction.mockResolvedValue(cast(missiles, [damage(missiles.key)]));
    rollDamage.mockResolvedValue(rolled(missiles));
    const s = setup(missiles, DiceMode.APP);
    await release(s);
    expect(close).not.toHaveBeenCalled();
    s.button('Rolar 2d4 no app').click();
    await s.settle();
    expect(rollDamage.mock.calls[0]).toContainEqual({ inApp: true });
  });

  it('names the condition the failed save gave, which the target did not have before (#1934)', async () => {
    const held = cast(flame, [damage(flame.key)]);
    answerReaction.mockResolvedValue({
      encounter: encounter({
        revision: 5,
        combatants: [
          combatant({ id: 'caio', label: 'Caio', mine: true }),
          combatant({ id: 'z1', label: 'Zumbi 1', conditionNamesPt: ['Paralisado'] }),
        ],
      } as never),
      cast: create(SpellCastSchema, {
        spellKey: flame.key,
        targets: [
          {
            combatantId: 'z1',
            save: { outcome: SaveOutcome.FAILED },
            lastingEffect: LastingEffectOutcome.APPLIED,
          },
        ],
        pendingDamages: held.cast.pendingDamages,
      } as never),
    });
    const s = setup(flame);
    await release(s);
    expect(flat(s.el.querySelector('app-cast-result'))).toContain('Condição Paralisado.');
  });

  it('names none of the conditions the target gained between a refused send and the one that landed', async () => {
    const held = cast(flame, [damage(flame.key)]);
    const zombie = (conditionNamesPt: string[]) =>
      encounter({
        revision: conditionNamesPt.length + 5,
        combatants: [
          combatant({ id: 'caio', label: 'Caio', mine: true }),
          combatant({ id: 'z1', label: 'Zumbi 1', conditionNamesPt }),
        ],
        reactionWindows: [window],
      } as never);
    answerReaction.mockRejectedValueOnce(new ConnectError('no', Code.FailedPrecondition));
    const s = setup(flame);
    await release(s);
    s.state.apply(zombie(['Cego']));
    await s.settle();
    answerReaction.mockResolvedValue({
      encounter: zombie(['Cego', 'Paralisado']),
      cast: create(SpellCastSchema, {
        spellKey: flame.key,
        targets: [
          {
            combatantId: 'z1',
            save: { outcome: SaveOutcome.FAILED },
            lastingEffect: LastingEffectOutcome.APPLIED,
          },
        ],
        pendingDamages: held.cast.pendingDamages,
      } as never),
    });
    await release(s);
    expect(flat(s.el.querySelector('app-cast-result'))).toContain('Condição Paralisado.');
  });

  it('closes on the answer when the cast left nothing to roll', async () => {
    answerReaction.mockResolvedValue(
      cast(flame, [damage(flame.key, { status: PendingDamageStatus.DISCARDED })]),
    );
    const s = setup(flame);
    await release(s);
    expect(close).toHaveBeenCalled();
  });

  /** The answer waits for other reactions; the window then leaves the combat with `made` owed. */
  async function waitThen(made: object[]) {
    answerReaction.mockResolvedValue({
      encounter: encounter({
        revision: 5,
        combatants: combatants(),
        reactionWindows: [window],
        reactionWait: { titlePt: 'Esperando o mestre' },
      } as never),
      result: { used: false },
    });
    let pendings: object[] = [];
    const s = setup(missiles, DiceMode.PHYSICAL, () => pendings);
    await release(s);
    pendings = made;
    s.state.apply(
      encounter({ revision: 9, combatants: combatants(), reactionWindows: [] } as never),
    );
    await s.settle();
    await s.settle();
    return s;
  }

  it('asks the damage of the darts after the wait for other reactions', async () => {
    const s = await waitThen([damage(missiles.key)]);
    expect(close).not.toHaveBeenCalled();
    expect(flat(s.el.querySelector('.body'))).toContain('Role 2d4 para o dano');
    expect(s.el.querySelector('app-attack-result')).toBeNull();
  });

  it('closes after the wait when the release left no damage', async () => {
    await waitThen([]);
    expect(close).toHaveBeenCalled();
  });
});
