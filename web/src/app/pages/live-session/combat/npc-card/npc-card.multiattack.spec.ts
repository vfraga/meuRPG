import { TestBed } from '@angular/core/testing';
import { CombatantSide } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { provideRouter } from '@angular/router';
import { create } from '@bufbuild/protobuf';

import { CombatClient } from '../../../../core/combat/combat-client';
import { CombatUndone } from '../../../../core/combat/combat-undone';
import type { CombatState } from '../../../../core/combat/combat-state';
import { combatant, encounter } from '../../../../core/combat/combat-testing';
import { fakeCombatClient } from '../../../../core/combat/combat-client-testing';
import { CreaturesClient } from '../../../../core/creatures/creatures-client';
import {
  type Creature,
  CreatureActionSchema,
  CreatureMultiattackRoutineSchema,
  CreatureSchema,
  DisabledReasonCode,
} from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { settle } from '../../../../../test-settle';
import { NpcCard } from './npc-card';

const part = (name: string, count = 1, kind = 'melee') => ({ name, count, kind, countText: '' });
const act = (name: string, namePt: string, hasAttack: boolean, routines: object[][] = []) =>
  create(CreatureActionSchema, {
    name,
    namePt,
    hasAttack,
    multiattack: routines.map((attacks) =>
      create(CreatureMultiattackRoutineSchema, { attacks: attacks as never }),
    ),
  });

const armor = (): Creature =>
  create(CreatureSchema, {
    actions: [
      act('Multiattack', 'Ataques múltiplos', false, [[part('Slam', 2)]]),
      act('Slam', 'Pancada', true),
    ],
  });
const bear = (): Creature =>
  create(CreatureSchema, {
    actions: [
      act('Multiattack', 'Ataques múltiplos', false, [[part('Bite', 1, 'ability'), part('Claws')]]),
      act('Bite', 'Mordida', true),
      act('Claws', 'Garras', true),
    ],
  });
const naga = (): Creature =>
  create(CreatureSchema, {
    actions: [
      act('Multiattack', 'Ataques múltiplos', false, [
        [part('Longsword', 2)],
        [part('Longbow', 1, 'ranged')],
      ]),
      act('Longsword', 'Espada longa', true),
      act('Longbow', 'Arco longo', true),
    ],
  });

const attackOf = (key: string, namePt: string) => ({
  attack: {
    key,
    saveDc: 0,
    attackBonus: 4,
    namePt,
    damage: '1d6',
    damageTypePt: 'concussão',
    rangeFt: 5,
    longRangeFt: 0,
  },
});

/** The options of the turn: the attacks, one target for each, and the economy the server counts. */
function optionsOf(names: [string, string][], per: number, left: number, off?: Off, replaced = 0) {
  return {
    options: {
      attacks: names.map(([key, namePt]) => ({
        ...attackOf(key, namePt),
        enabled: !off,
        reason: off ? { code: DisabledReasonCode[off] } : undefined,
      })),
      spells: [],
      economy: { attacksPerAction: per, attacksLeft: left, attacksReplaced: replaced },
    },
    attackTargets: names.map(([key]) => ({
      attackKey: key,
      targets: [{ combatantId: 'toren', label: 'Toren' }],
    })),
    pendingDamages: [],
    spellTargets: [],
  } as never;
}

type Off = 'ACTION_USED' | 'ATTACKS_USED';

const rollAttack = vi.fn(async () => ({ encounter: undefined, roll: {}, pending: null }));

/** The next roll's answer waits for the returned call. */
function heldAnswer(): () => void {
  let answer!: () => void;
  rollAttack.mockImplementationOnce(
    () =>
      new Promise((resolve) => {
        answer = () => resolve({ encounter: undefined, roll: {}, pending: null });
      }),
  );
  return () => answer();
}

async function open(
  block: Creature | null,
  names: [string, string][],
  per: number,
  left: number,
  over = {},
  off?: Off,
) {
  TestBed.resetTestingModule();
  const statBlock = vi.fn(async () => {
    if (!block) {
      throw new Error('no stat block');
    }
    return block;
  });
  TestBed.configureTestingModule({
    providers: [
      provideRouter([]),
      { provide: CombatClient, useValue: fakeCombatClient({ rollAttack }) },
      { provide: CreaturesClient, useValue: { statBlock } },
    ],
  });
  const fixture = TestBed.createComponent(NpcCard);
  const npc = combatant({
    id: 'npc',
    label: 'Armadura 1',
    bestiaryCreatureKey: 'monster:animated-armor',
    actionUsed: left < per,
    ...over,
  });
  fixture.componentRef.setInput('campaignId', 'c');
  fixture.componentRef.setInput('encounter', encounter({ combatants: [npc] }));
  fixture.componentRef.setInput('subject', npc);
  fixture.componentRef.setInput('state', { apply: vi.fn() } as unknown as CombatState);
  fixture.componentRef.setInput('options', optionsOf(names, per, left, off));
  await settle(fixture);
  return { fixture, root: fixture.nativeElement as HTMLElement, statBlock };
}

const text = (root: HTMLElement) => (root.textContent ?? '').replace(/\s+/g, ' ');
const button = (root: HTMLElement, label: string) =>
  [...root.querySelectorAll('button')].find((b) => (b.textContent ?? '').includes(label));

describe("NpcCard: the creature's Multiattack", () => {
  it('shows the routine of the animated armor, "Ataques múltiplos: 2 × Pancada", and the action still available', async () => {
    const { root, statBlock } = await open(armor(), [['basic:0', 'Pancada']], 2, 2);
    expect(statBlock).toHaveBeenCalledWith('c', 'monster:animated-armor');
    expect(text(root)).toContain('Ataques múltiplos: 2 × Pancada');
    expect(button(root, 'Encerrar os ataques')).toBeUndefined(); // nothing made yet
  });

  it('after the first slam the action is under way, not "Usada", and the second slam is offered with "Encerrar os ataques"', async () => {
    const { root } = await open(armor(), [['basic:0', 'Pancada']], 2, 1);
    const chips = text(root);
    expect(chips).not.toContain('Ação Usada');
    expect(chips).toContain('Ação 1 de 2');
    expect(text(root)).toContain('1 de 2 ataques feitos');
    expect(root.querySelector('app-roll-picker')).not.toBeNull(); // the next roll
    expect(button(root, 'Encerrar os ataques')).toBeDefined();
  });

  it('when the routine is done the action reads "Usada" and the form stays for one more attack, which the card warns about', async () => {
    const { root } = await open(armor(), [['basic:0', 'Pancada']], 2, 0, {}, 'ATTACKS_USED');
    expect(text(root)).toContain('Ação Usada');
    expect(text(root)).toContain('Ataques múltiplos concluídos');
    expect(root.querySelector('app-roll-picker')).not.toBeNull();
    expect(root.querySelector('#rule-warn')?.textContent).toContain(
      'Ataques já feitos. O app avisa antes de rolar.',
    );
    expect(button(root, 'Rolar ataque')?.getAttribute('aria-describedby')).toBe('rule-warn');
    expect(button(root, 'Encerrar os ataques')).toBeUndefined();
  });

  it('a step that is no attack took the action first: the routine is under way with every attack still to make', async () => {
    const { root } = await open(armor(), [['basic:0', 'Pancada']], 2, 2, { actionUsed: true });
    expect(text(root)).toContain('Ação 0 de 2');
    expect(text(root)).toContain('0 de 2 ataques feitos');
    expect(button(root, 'Encerrar os ataques')).toBeDefined();
    expect(root.querySelector('#rule-warn')).toBeNull();
  });

  it('a step that took the place of an attack is not counted as made (the chimera after its breath)', async () => {
    const chimera = create(CreatureSchema, {
      actions: [
        act('Multiattack', 'Ataques múltiplos', false, [
          [part('Bite'), part('Horns'), part('Claws')],
        ]),
        act('Bite', 'Mordida', true),
        act('Horns', 'Chifres', true),
        act('Claws', 'Garras', true),
      ],
    });
    const names: [string, string][] = [['basic:0', 'Mordida']];
    const { fixture, root } = await open(chimera, names, 3, 2, { actionUsed: true });
    fixture.componentRef.setInput('options', optionsOf(names, 3, 2, undefined, 1));
    await settle(fixture);
    expect(text(root)).toContain('Ação 0 de 2');
    expect(text(root)).toContain('0 de 2 ataques feitos');

    fixture.componentRef.setInput('options', optionsOf(names, 3, 1, undefined, 1));
    await settle(fixture);
    expect(text(root)).toContain('1 de 2 ataques feitos');

    fixture.componentRef.setInput('options', optionsOf(names, 3, 0, undefined, 1));
    await settle(fixture);
    expect(text(root)).toContain('Ataques múltiplos concluídos');
  });

  it('"Encerrar os ataques" is said for one creature: another on the joint turn keeps its routine', async () => {
    const { fixture, root } = await open(armor(), [['basic:0', 'Pancada']], 2, 1);
    button(root, 'Encerrar os ataques')?.click();
    await settle(fixture);
    fixture.componentRef.setInput(
      'subject',
      combatant({
        id: 'other',
        label: 'Armadura 2',
        bestiaryCreatureKey: 'monster:animated-armor',
        actionUsed: true,
      }),
    );
    fixture.componentRef.setInput('options', optionsOf([['basic:0', 'Pancada']], 2, 2));
    await settle(fixture);
    expect(text(root)).not.toContain('Ataques encerrados');
    expect(button(root, 'Encerrar os ataques')).toBeDefined();
  });

  it('"Encerrar os ataques" counts the action as used before the routine is done, and an undo brings the rolls back', async () => {
    const { fixture, root } = await open(armor(), [['basic:0', 'Pancada']], 2, 1);
    button(root, 'Encerrar os ataques')?.click();
    await settle(fixture);
    expect(text(root)).toContain('Ação Usada');
    expect(root.querySelector('#rule-warn')).toBeNull(); // the server still allows the attack

    TestBed.inject(CombatUndone).mark();
    await settle(fixture);
    expect(text(root)).toContain('Ação 1 de 2');
    expect(root.querySelector('app-roll-picker')).not.toBeNull();
  });

  it('a new turn starts the routine again', async () => {
    const { fixture, root } = await open(armor(), [['basic:0', 'Pancada']], 2, 1);
    button(root, 'Encerrar os ataques')?.click();
    await settle(fixture);
    fixture.componentRef.setInput('options', optionsOf([['basic:0', 'Pancada']], 2, 2));
    fixture.componentRef.setInput(
      'subject',
      combatant({ id: 'npc', label: 'Armadura 1', bestiaryCreatureKey: 'monster:animated-armor' }),
    );
    await settle(fixture);
    expect(text(root)).toContain('Ação Disponível');
    expect(root.querySelector('app-roll-picker')).not.toBeNull();
  });

  it('the brown bear shows bite and claws in one routine', async () => {
    const { root } = await open(
      bear(),
      [
        ['basic:0', 'Mordida'],
        ['basic:1', 'Garras'],
      ],
      2,
      2,
    );
    expect(text(root)).toContain('Ataques múltiplos: 1 × Mordida + 1 × Garras');
  });

  it('a creature with a choice between routines lets the master pick one, and a shorter routine is done sooner', async () => {
    const { fixture, root } = await open(
      naga(),
      [
        ['basic:0', 'Espada longa'],
        ['basic:1', 'Arco longo'],
      ],
      2,
      1,
    );
    const card = fixture.componentInstance as unknown as {
      turn: { routineIdx: { set(i: number): void } };
    };
    expect(root.querySelector('[data-routine-select]')).not.toBeNull();
    expect(text(root)).toContain('2 × Espada longa'); // the first routine, selected
    card.turn.routineIdx.set(1);
    await settle(fixture);
    expect(text(root)).toContain('1 × Arco longo');
    // One attack was made and the bow's routine has one: it is done.
    expect(text(root)).toContain('Ação Usada');
  });

  it('a creature without Multiattack, or with no stat block to read, keeps the card as it was', async () => {
    const plain = create(CreatureSchema, { actions: [act('Slam', 'Pancada', true)] });
    for (const block of [plain, null]) {
      const { root } = await open(block, [['basic:0', 'Pancada']], 1, 0);
      expect(text(root)).not.toContain('Ataques múltiplos');
      expect(text(root)).toContain('Ação Usada');
      expect(button(root, 'Encerrar os ataques')).toBeUndefined();
      expect(root.querySelector('app-roll-picker')).not.toBeNull();
    }
  });
});

const gargoyle = (): Creature => bear(); // bite and claws in one routine, like the brown and the black bear
const PAIR: [string, string][] = [
  ['basic:0', 'Mordida'],
  ['basic:1', 'Garras'],
];
type Fixture = Awaited<ReturnType<typeof open>>['fixture'];

const chosen = (root: HTMLElement) =>
  root.querySelector<HTMLInputElement>('input[name="npc-attack"]:checked')?.value;

/** The attack rows of the card, tapped as the master would. */
async function pick(fixture: Fixture, key: string) {
  const root = fixture.nativeElement as HTMLElement;
  root.querySelector<HTMLInputElement>(`input[name="npc-attack"][value="${key}"]`)!.click();
  await settle(fixture);
}

async function roll(fixture: Fixture) {
  const card = fixture.componentInstance as unknown as { rollApp(): Promise<void> };
  await card.rollApp();
  await settle(fixture);
}

/** What the server says after: the options with what is left, and then the log. */
async function counted(fixture: Fixture, names: [string, string][], per: number, left: number) {
  fixture.componentRef.setInput('options', optionsOf(names, per, left));
  await settle(fixture);
}

async function logged(fixture: Fixture, keys: string[]) {
  // Newest first; a line keeps its id as newer ones come in above it.
  const lines = keys.map((key, i) => ({ id: `line-${keys.length - i}`, key }));
  fixture.componentRef.setInput('attacksLogged', lines);
  await settle(fixture);
}

describe('NpcCard: the next attack of the routine', () => {
  it('the gargoyle bites and the card has Garras chosen, before the log arrives and after it', async () => {
    const { fixture, root } = await open(gargoyle(), PAIR, 2, 2);
    expect(chosen(root)).toBe('basic:0');
    await roll(fixture);
    await counted(fixture, PAIR, 2, 1);
    expect(chosen(root)).toBe('basic:1');
    await logged(fixture, ['basic:0']);
    expect(chosen(root)).toBe('basic:1');
    expect(text(root)).toContain('1 de 2 ataques feitos');
  });

  it('keeps the same attack until its count is done', async () => {
    const claws = create(CreatureSchema, {
      actions: [
        act('Multiattack', 'Ataques múltiplos', false, [[part('Claws', 2), part('Bite')]]),
        act('Claws', 'Garras', true),
        act('Bite', 'Mordida', true),
      ],
    });
    const { fixture, root } = await open(claws, PAIR, 3, 3);
    expect(chosen(root)).toBe('basic:1');
    await logged(fixture, ['basic:1']);
    await counted(fixture, PAIR, 3, 2);
    expect(chosen(root)).toBe('basic:1');
    await logged(fixture, ['basic:1', 'basic:1']);
    await counted(fixture, PAIR, 3, 1);
    expect(chosen(root)).toBe('basic:0');
  });

  it('a choice made by hand stands until that attack is rolled, then the card goes on', async () => {
    const { fixture, root } = await open(gargoyle(), PAIR, 2, 2);
    await pick(fixture, 'basic:1');
    await counted(fixture, PAIR, 2, 2);
    expect(chosen(root)).toBe('basic:1');
    await roll(fixture);
    await counted(fixture, PAIR, 2, 1);
    expect(chosen(root)).toBe('basic:0');
  });

  it('the next attack of the routine keeps the target rolled at, though another is nearer', async () => {
    const { fixture } = await open(gargoyle(), PAIR, 2, 2, { side: CombatantSide.ENEMY });
    const npc = combatant({
      id: 'npc',
      label: 'Gárgula',
      bestiaryCreatureKey: 'monster:gargoyle',
      side: CombatantSide.ENEMY,
    });
    const party = ['toren', 'brisa'].map((id) =>
      combatant({ id, label: id, side: CombatantSide.PARTY }),
    );
    fixture.componentRef.setInput('encounter', encounter({ combatants: [npc, ...party] }));
    const options = (left: number, toren: number, brisa: number) => ({
      ...(optionsOf(PAIR, 2, left) as object),
      attackTargets: PAIR.map(([key]) => ({
        attackKey: key,
        targets: [
          { combatantId: 'toren', label: 'Toren', distanceFt: toren },
          { combatantId: 'brisa', label: 'Brisa', distanceFt: brisa },
        ],
      })),
    });
    fixture.componentRef.setInput('options', options(2, 5, 10));
    await settle(fixture);
    const card = fixture.componentInstance as unknown as { targetId(): string };
    expect(card.targetId()).toBe('toren');
    await roll(fixture);
    fixture.componentRef.setInput('options', options(1, 10, 5));
    await settle(fixture);
    expect(chosen(fixture.nativeElement)).toBe('basic:1');
    expect(card.targetId()).toBe('toren');
  });

  it('an undo gives the part back', async () => {
    const { fixture, root } = await open(gargoyle(), PAIR, 2, 2);
    await roll(fixture);
    await counted(fixture, PAIR, 2, 1);
    TestBed.inject(CombatUndone).mark();
    await settle(fixture);
    await counted(fixture, PAIR, 2, 2);
    expect(chosen(root)).toBe('basic:0');
  });

  it('after a reload the log says what was made; with no log yet, the first part', async () => {
    const { fixture, root } = await open(gargoyle(), PAIR, 2, 1);
    expect(chosen(root)).toBe('basic:0');
    await logged(fixture, ['basic:0']);
    expect(chosen(root)).toBe('basic:1');
    expect(text(root)).toContain('1 de 2 ataques feitos');
  });

  it('a step that took the place of an attack is not counted as made', async () => {
    const { fixture, root } = await open(gargoyle(), PAIR, 2, 2);
    fixture.componentRef.setInput('options', optionsOf(PAIR, 2, 1, undefined, 1));
    await settle(fixture);
    expect(chosen(root)).toBe('basic:0');
  });

  it('a new turn starts at the first part, with no hand choice left', async () => {
    const { fixture, root } = await open(gargoyle(), PAIR, 2, 1);
    await logged(fixture, ['basic:0']);
    await pick(fixture, 'basic:1');
    const npc = combatant({ id: 'npc', label: 'Gárgula', bestiaryCreatureKey: 'monster:gargoyle' });
    fixture.componentRef.setInput('encounter', encounter({ combatants: [npc], round: 2 }));
    await logged(fixture, []);
    await counted(fixture, PAIR, 2, 2);
    expect(chosen(root)).toBe('basic:0');
  });

  it('a routine done leaves the choice where it is', async () => {
    const { fixture, root } = await open(gargoyle(), PAIR, 2, 1);
    await logged(fixture, ['basic:0']);
    await roll(fixture);
    await counted(fixture, PAIR, 2, 0);
    expect(chosen(root)).toBe('basic:1');
  });

  it('a choice of routines with the same total goes by the parts of the chosen one', async () => {
    const either = create(CreatureSchema, {
      actions: [
        act('Multiattack', 'Ataques múltiplos', false, [
          [part('Bite'), part('Claws')],
          [part('Claws', 2)],
        ]),
        act('Bite', 'Mordida', true),
        act('Claws', 'Garras', true),
      ],
    });
    const { fixture, root } = await open(either, PAIR, 2, 1);
    await logged(fixture, ['basic:1']);
    expect(chosen(root)).toBe('basic:0');
    const card = fixture.componentInstance as unknown as {
      turn: { routineIdx: { set(i: number): void } };
    };
    card.turn.routineIdx.set(1);
    await settle(fixture);
    expect(chosen(root)).toBe('basic:1');
    expect(text(root)).toContain('1 de 2 ataques feitos');
  });

  it('a creature without Multiattack keeps the attack chosen', async () => {
    const plain = create(CreatureSchema, {
      actions: [act('Bite', 'Mordida', true), act('Claws', 'Garras', true)],
    });
    const { fixture, root } = await open(plain, PAIR, 1, 1);
    await pick(fixture, 'basic:1');
    await roll(fixture);
    await logged(fixture, ['basic:1']);
    await counted(fixture, PAIR, 1, 0);
    expect(chosen(root)).toBe('basic:1');
  });

  const dragon = (): Creature =>
    create(CreatureSchema, {
      actions: [
        act('Multiattack', 'Ataques múltiplos', false, [[part('Bite'), part('Claw', 2)]]),
        act('Bite', 'Mordida', true),
        act('Claw', 'Garra', true),
        act('Tail', 'Cauda', true),
      ],
    });
  const DRAGON: [string, string][] = [
    ['basic:0', 'Mordida'],
    ['basic:1', 'Garra'],
    ['basic:2', 'Cauda'],
  ];

  it('an attack of earlier in the round does not hide the one just rolled: after the tail, the bite goes on to the claw', async () => {
    const { fixture, root } = await open(dragon(), DRAGON, 3, 3);
    await logged(fixture, ['basic:2']);
    await roll(fixture);
    await counted(fixture, DRAGON, 3, 2);
    expect(chosen(root)).toBe('basic:1');
    await logged(fixture, ['basic:0', 'basic:2']);
    expect(chosen(root)).toBe('basic:1');
  });

  it('an attack the log already has is counted once: after one claw and a grapple, the scorpion claws again', async () => {
    const scorpion = create(CreatureSchema, {
      actions: [
        act('Multiattack', 'Ataques múltiplos', false, [[part('Claw', 2), part('Sting')]]),
        act('Claw', 'Pinça', true),
        act('Sting', 'Ferrão', true),
      ],
    });
    const names: [string, string][] = [
      ['basic:0', 'Pinça'],
      ['basic:1', 'Ferrão'],
    ];
    const { fixture, root } = await open(scorpion, names, 3, 3);
    await roll(fixture);
    await counted(fixture, names, 3, 2);
    await logged(fixture, ['basic:0']);
    // The grapple takes one attack and leaves no attack line.
    await counted(fixture, names, 3, 1);
    expect(chosen(root)).toBe('basic:0');
  });

  it('a log ahead of the count does not bring back a part already made', async () => {
    const { fixture, root } = await open(dragon(), DRAGON, 3, 3);
    await roll(fixture);
    await counted(fixture, DRAGON, 3, 2);
    await logged(fixture, ['basic:0']);
    await roll(fixture);
    await logged(fixture, ['basic:1', 'basic:0']);
    expect(chosen(root)).toBe('basic:1');
    await counted(fixture, DRAGON, 3, 1);
    expect(chosen(root)).toBe('basic:1');
  });

  it('at the last part, a log ahead of the count leaves the choice where it is', async () => {
    const { fixture, root } = await open(gargoyle(), PAIR, 2, 2);
    await roll(fixture);
    await counted(fixture, PAIR, 2, 1);
    await logged(fixture, ['basic:0']);
    await roll(fixture);
    await logged(fixture, ['basic:1', 'basic:0']);
    expect(chosen(root)).toBe('basic:1');
    await counted(fixture, PAIR, 2, 0);
    expect(chosen(root)).toBe('basic:1');
  });

  it('after an undo, a log not read again yet does not bring back a part made', async () => {
    const { fixture, root } = await open(gargoyle(), PAIR, 2, 2);
    await roll(fixture);
    await counted(fixture, PAIR, 2, 1);
    await logged(fixture, ['basic:0']);
    await roll(fixture);
    await counted(fixture, PAIR, 2, 0);
    await logged(fixture, ['basic:1', 'basic:0']);
    TestBed.inject(CombatUndone).mark();
    await settle(fixture);
    await counted(fixture, PAIR, 2, 1);
    expect(chosen(root)).toBe('basic:1');
    await logged(fixture, ['basic:0']);
    expect(chosen(root)).toBe('basic:1');
  });

  it('a log that arrives late does not move the attack of a d20 being typed', async () => {
    const { fixture, root } = await open(gargoyle(), PAIR, 2, 1);
    button(root, 'Digitar o resultado')!.click();
    await settle(fixture);
    await logged(fixture, ['basic:0']);
    expect(chosen(root)).toBe('basic:0');
  });

  it('in a joint turn a pick by hand stands while the master looks at another creature', async () => {
    const { fixture, root } = await open(gargoyle(), PAIR, 2, 2);
    await pick(fixture, 'basic:1');
    const of = (id: string) =>
      combatant({ id, label: id, bestiaryCreatureKey: 'monster:gargoyle' });
    fixture.componentRef.setInput('subject', of('other'));
    await settle(fixture);
    expect(chosen(root)).toBe('basic:0');
    fixture.componentRef.setInput('subject', of('npc'));
    await settle(fixture);
    expect(chosen(root)).toBe('basic:1');
  });

  const vampire = (): Creature =>
    create(CreatureSchema, {
      actions: [
        act('Multiattack', 'Ataques múltiplos', false, [[part('Unarmed Strike'), part('Bite')]]),
        act('Unarmed Strike', 'Golpe desarmado', true),
        act('Bite', 'Mordida', true),
      ],
    });

  it('a bite rolled before the log is read, after a legendary unarmed strike, goes on to the unarmed strike', async () => {
    const names: [string, string][] = [
      ['basic:0', 'Golpe desarmado'],
      ['basic:1', 'Mordida'],
    ];
    const { fixture, root } = await open(vampire(), names, 2, 2);
    await pick(fixture, 'basic:1');
    const answer = heldAnswer();
    const card = fixture.componentInstance as unknown as { rollApp(): Promise<void> };
    const rolling = card.rollApp();
    // The log is read while the answer is on its way, before the options that count the bite.
    await logged(fixture, ['basic:1', 'basic:0']);
    answer();
    await rolling;
    await settle(fixture);
    expect(chosen(root)).toBe('basic:0');
    await counted(fixture, names, 2, 1);
    expect(chosen(root)).toBe('basic:0');
  });

  it('a roll held for a reaction is not made yet: the card stays, and the log says when it is', async () => {
    rollAttack.mockResolvedValueOnce({
      encounter: undefined,
      roll: { heldForReaction: true },
      pending: null,
    });
    const { fixture, root } = await open(gargoyle(), PAIR, 2, 2);
    await roll(fixture);
    await counted(fixture, PAIR, 2, 2);
    expect(chosen(root)).toBe('basic:0');
    await counted(fixture, PAIR, 2, 1);
    await logged(fixture, ['basic:0']);
    expect(chosen(root)).toBe('basic:1');
  });

  it('in a joint turn an answer that arrives after a switch spends the pick of the creature that rolled', async () => {
    const { fixture, root } = await open(gargoyle(), PAIR, 2, 2);
    await pick(fixture, 'basic:1');
    const answer = heldAnswer();
    const card = fixture.componentInstance as unknown as { rollApp(): Promise<void> };
    const rolling = card.rollApp();
    const of = (id: string) =>
      combatant({ id, label: id, bestiaryCreatureKey: 'monster:gargoyle' });
    fixture.componentRef.setInput('subject', of('other'));
    await settle(fixture);
    answer();
    await rolling;
    fixture.componentRef.setInput('subject', of('npc'));
    await counted(fixture, PAIR, 2, 1);
    expect(chosen(root)).toBe('basic:0');
  });

  /** The gargoyle with Garras picked by hand, its roll held for a reaction. */
  async function heldClaws(lines: string[] | null) {
    rollAttack.mockResolvedValueOnce({
      encounter: undefined,
      roll: { heldForReaction: true },
      pending: null,
    });
    const opened = await open(gargoyle(), PAIR, 2, 2);
    if (lines) {
      await logged(opened.fixture, lines);
    }
    await pick(opened.fixture, 'basic:1');
    await roll(opened.fixture);
    return opened;
  }

  it('a pick by hand is over when the line of its held roll arrives', async () => {
    const { fixture, root } = await heldClaws([]);
    expect(chosen(root)).toBe('basic:1');
    await counted(fixture, PAIR, 2, 1);
    await logged(fixture, ['basic:1']);
    expect(chosen(root)).toBe('basic:0');
  });

  it('a held roll that is dropped writes no line: the pick stays', async () => {
    const { fixture, root } = await heldClaws([]);
    await counted(fixture, PAIR, 2, 2);
    await logged(fixture, []);
    expect(chosen(root)).toBe('basic:1');
  });

  it('a pick made before the log is read is over at the first line of its attack that is of this turn', async () => {
    const { fixture, root } = await heldClaws(null);
    // A line of earlier in the round, with nothing counted this turn, is not the held roll's.
    await logged(fixture, ['basic:1']);
    expect(chosen(root)).toBe('basic:1');
    await counted(fixture, PAIR, 2, 1);
    await logged(fixture, ['basic:1', 'basic:1']);
    expect(chosen(root)).toBe('basic:0');
  });
});
