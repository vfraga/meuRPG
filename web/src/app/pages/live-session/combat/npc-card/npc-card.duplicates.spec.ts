import { create } from '@bufbuild/protobuf';
import { Code, ConnectError } from '@connectrpc/connect';
import { TestBed } from '@angular/core/testing';

import {
  AttackOutcome,
  AttackRollSchema,
  DiceRollSchema,
  EncounterBlockedReason,
  EncounterBlockedSchema,
  TargetInReachSchema,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { DuplicateRollSchema } from '../../../../../gen/meurpg/play/v1/combat_rolls_pb';
import { CombatClient } from '../../../../core/combat/combat-client';
import { fakeCombatClient } from '../../../../core/combat/combat-client-testing';
import { CombatState } from '../../../../core/combat/combat-state';
import { RollAnimator } from '../../../../shared/roll-overlay/roll-animator';
import { combatant, encounter } from '../../../../core/combat/combat-testing';
import { settle as settled } from '../../../../../test-settle';
import { NpcCard } from './npc-card';

const plain = (t: string | null | undefined) => (t ?? '').replace(/\s+/g, ' ').trim();
const wight = combatant({ id: 'npc', label: 'Wight' });
const mage = combatant({ id: 'm', label: 'Pensantus' });
const options = (over: object = {}) =>
  ({
    options: {
      attacks: [
        {
          attack: {
            key: 'a1',
            saveDc: 0,
            attackBonus: 4,
            namePt: 'Espada longa',
            damage: '1d8',
            damageTypePt: 'cortante',
            rangeFt: 5,
            longRangeFt: 0,
          },
          enabled: true,
        },
      ],
    },
    attackTargets: [
      {
        attackKey: 'a1',
        targets: [
          create(TargetInReachSchema, {
            combatantId: 'm',
            label: 'Pensantus',
            distanceFt: 5,
            duplicates: 2,
            duplicateFrom: 8,
            ...over,
          }),
        ],
      },
    ],
    pendingDamages: [],
  }) as never;

const answer = (duplicateRoll?: object) => ({
  encounter: encounter({ combatants: [wight, mage] }),
  roll: create(AttackRollSchema, {
    attackerId: 'npc',
    targetId: 'm',
    attackKey: 'a1',
    outcome: AttackOutcome.MISS,
    targetArmorClass: 12,
    d20: create(DiceRollSchema, {
      diceSides: 20,
      diceCount: 1,
      faces: [15],
      modifier: 4,
      total: 19,
    }),
    duplicateRoll: duplicateRoll ? create(DuplicateRollSchema, duplicateRoll) : undefined,
  }),
  pending: undefined,
});

async function setup(api: object, row: object = {}, play?: (show: unknown) => void) {
  TestBed.resetTestingModule();
  TestBed.configureTestingModule({
    providers: [
      { provide: CombatClient, useValue: fakeCombatClient(api) },
      ...(play ? [{ provide: RollAnimator, useValue: { play } }] : []),
    ],
  });
  const fixture = TestBed.createComponent(NpcCard);
  fixture.componentRef.setInput('campaignId', 'c');
  fixture.componentRef.setInput('encounter', encounter({ combatants: [wight, mage] }));
  fixture.componentRef.setInput('subject', wight);
  fixture.componentRef.setInput('state', {
    apply: vi.fn(),
    removals: () => [],
    saves: () => [],
  } as unknown as CombatState);
  fixture.componentRef.setInput('options', options(row));
  const el = fixture.nativeElement as HTMLElement;
  const settle = () => settled(fixture);
  await settle();
  const button = (text: string) =>
    [...el.querySelectorAll('button')].find((b) => plain(b.textContent).includes(text))!;
  const type = (selector: string, value: string) => {
    const field = el.querySelector<HTMLInputElement>(selector)!;
    field.value = value;
    field.dispatchEvent(new Event('input'));
    fixture.detectChanges();
  };
  const reread = async (next: never) => {
    fixture.componentRef.setInput('options', next);
    await settle();
  };
  return { el, settle, button, type, reread, card: fixture.componentInstance };
}

const dup = '[data-duplicate] input';
const d20 = 'app-roll-picker input';

describe('NpcCard: a target with duplicates (Reflexos)', () => {
  it('warns above "Rolar ataque" and reads the duplicate first in the result, with no armor class', async () => {
    const rollAttack = vi
      .fn()
      .mockResolvedValue(answer({ face: 14, needed: 8, struck: true, destroyed: true, left: 2 }));
    const s = await setup({ rollAttack });
    const note = s.el.querySelector('[role="note"]')!;
    expect(plain(note.querySelector('p')!.textContent)).toContain('Pensantus tem 2 reflexos.');
    expect(s.button('Rolar ataque').getAttribute('aria-describedby')).toBe(note.id);
    s.button('Rolar ataque').click();
    await s.settle();
    const said = plain(s.el.querySelector('.res__said')!.textContent);
    expect(said).toContain('d20 dos reflexos: 14. O ataque foi num reflexo.');
    expect(said.indexOf('d20 dos reflexos')).toBeLessThan(said.indexOf('= 19'));
    expect(said).toContain('Acertou um reflexo');
    expect(said).toContain('O reflexo se desfez. Restam 2.');
    expect(said).not.toContain('contra CA');
    expect(s.el.querySelector('.pill--neutral')).not.toBeNull();
  });

  it('keeps "contra CA" when the attack went to the target', async () => {
    const rollAttack = vi.fn().mockResolvedValue(answer({ face: 4, left: 2 }));
    const s = await setup({ rollAttack });
    s.button('Rolar ataque').click();
    await s.settle();
    const said = plain(s.el.querySelector('.res__said')!.textContent);
    expect(said).toContain('O ataque foi no alvo.');
    expect(said).toContain('contra CA 12');
  });

  it('types the die of the duplicates first and sends both', async () => {
    const rollAttack = vi.fn().mockResolvedValue(answer({ face: 9, struck: true, left: 2 }));
    const s = await setup({ rollAttack });
    s.button('Digitar o resultado').click();
    await s.settle();
    expect(document.activeElement).toBe(s.el.querySelector(dup));
    s.type(d20, '15');
    s.button('Confirmar').click();
    await s.settle();
    expect(rollAttack).not.toHaveBeenCalled();
    s.type(dup, '9');
    s.button('Confirmar 15').click();
    await s.settle();
    expect(rollAttack.mock.calls[0][5]).toEqual({ face: 15 });
    expect(rollAttack.mock.calls[0][11].duplicateD20Face).toBe(9);
  });

  it('shows the field after the refusal of an older screen, with the focus, keeping the number', async () => {
    const rollAttack = vi.fn().mockRejectedValue(
      new ConnectError('dup', Code.FailedPrecondition, undefined, [
        {
          desc: EncounterBlockedSchema,
          value: { reason: EncounterBlockedReason.DUPLICATE_ROLL_NEEDED },
        },
      ]),
    );
    const turnOptions = vi.fn().mockResolvedValue(options());
    const s = await setup({ rollAttack, turnOptions }, { duplicates: 0, duplicateFrom: 0 });
    s.button('Digitar o resultado').click();
    await s.settle();
    s.type(d20, '15');
    s.button('Confirmar').click();
    await s.settle();
    await s.settle();
    expect(plain(s.el.querySelector('[role="alert"]')!.textContent)).toContain(
      'O alvo tem reflexos: digite também o d20 dos reflexos. Nada foi gasto.',
    );
    expect(s.el.querySelector('[role="note"]')).not.toBeNull();
    expect(document.activeElement).toBe(s.el.querySelector(dup));
    expect(s.el.querySelector<HTMLInputElement>(d20)!.value).toBe('15');
  });

  const refused = () =>
    new ConnectError('dup', Code.FailedPrecondition, undefined, [
      {
        desc: EncounterBlockedSchema,
        value: { reason: EncounterBlockedReason.DUPLICATE_ROLL_NEEDED },
      },
    ]);
  const none = { duplicates: 0, duplicateFrom: 0 };

  async function taught(rollAttack = vi.fn()) {
    rollAttack.mockRejectedValueOnce(refused());
    const turnOptions = vi.fn().mockResolvedValue(options());
    const s = await setup({ rollAttack, turnOptions }, none);
    s.button('Digitar o resultado').click();
    await s.settle();
    s.type(d20, '15');
    s.button('Confirmar').click();
    await s.settle();
    await s.settle();
    return s;
  }
  const noteText = (el: HTMLElement) => plain(el.querySelector('[role="note"] p')?.textContent);

  it('lets the live row decide again once it changes after a refusal', async () => {
    const s = await taught();
    expect(noteText(s.el)).toContain('2 reflexos');
    await s.reread(options({ duplicates: 1, duplicateFrom: 11 }));
    expect(noteText(s.el)).toContain('1 reflexo.');
    await s.reread(options(none));
    expect(s.el.querySelector('[role="note"]')).toBeNull();
    expect(s.el.querySelector(dup)).toBeNull();
  });

  it('drops what the refusal taught once a roll on that target succeeds', async () => {
    const rollAttack = vi
      .fn()
      .mockResolvedValue(answer({ face: 9, struck: true, destroyed: true, left: 1 }));
    const s = await taught(rollAttack);
    s.type(dup, '9');
    s.button('Confirmar 15').click();
    await s.settle();
    expect(s.el.querySelector('[role="note"]')).toBeNull();
    s.button('Digitar o resultado').click();
    await s.settle();
    expect(s.el.querySelector(dup)).toBeNull();
  });

  it('forgets the face typed when the target changes', async () => {
    const s = await setup({});
    const two = options() as unknown as { attackTargets: { targets: object[] }[] };
    two.attackTargets[0].targets.push(
      create(TargetInReachSchema, {
        combatantId: 'z',
        label: 'Arquimago',
        duplicates: 1,
        duplicateFrom: 11,
      }),
    );
    await s.reread(two as never);
    s.button('Digitar o resultado').click();
    await s.settle();
    s.type(dup, '9');
    (s.card as unknown as { pickTarget(id: string): void }).pickTarget('z');
    await s.settle();
    expect(s.el.querySelector<HTMLInputElement>(dup)!.value).toBe('');
    s.type(d20, '15');
    expect(s.button('Confirmar').classList).toContain('pick__main--off');
  });

  it('shows nothing and sends no face for a row with no duplicates', async () => {
    const rollAttack = vi.fn().mockResolvedValue(answer());
    const s = await setup({ rollAttack }, none);
    expect(s.el.querySelector('[role="note"]')).toBeNull();
    s.button('Digitar o resultado').click();
    await s.settle();
    expect(s.el.querySelector(dup)).toBeNull();
    s.type(d20, '15');
    s.button('Confirmar 15').click();
    await s.settle();
    expect(rollAttack.mock.calls[0][11]?.duplicateD20Face).toBeUndefined();
  });

  it("throws the duplicates' d20 first in the tray", async () => {
    const play = vi.fn();
    const rollAttack = vi.fn().mockResolvedValue(answer({ face: 9, struck: true, left: 2 }));
    const s = await setup({ rollAttack }, {}, play);
    s.button('Rolar ataque').click();
    await s.settle();
    expect(play.mock.calls[0][0].dice.map((d: { face: number }) => d.face)).toEqual([9, 15]);
  });
});
