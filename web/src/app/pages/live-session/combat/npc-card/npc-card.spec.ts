import { type ComponentFixture, TestBed } from '@angular/core/testing';
import { MatDialog } from '@angular/material/dialog';
import { Subject } from 'rxjs';

import {
  type Combatant,
  CombatantKind,
  CombatantSide,
  CombatantState,
  CoverDegree,
  CoverSource,
  PendingDamageStatus,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { AdvantageSourceKind, RollMode } from '../../../../../gen/meurpg/play/v1/combat_rolls_pb';
import { CombatUndone } from '../../../../core/combat/combat-undone';
import { CombatClient } from '../../../../core/combat/combat-client';
import { CombatState } from '../../../../core/combat/combat-state';
import { combatant, encounter } from '../../../../core/combat/combat-testing';
import { NpcCard } from './npc-card';
import { DisabledReasonCode } from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { MasterRule } from '../../../../../gen/meurpg/play/v1/rule_warning_pb';
import { answerWarnings, warningError } from '../../../../shared/rule-warning/rule-warning-testing';
import { nextTurn, settle } from '../../../../../test-settle';
import { fakeCombatClient } from '../../../../core/combat/combat-client-testing';

describe('NpcCard: the idempotency key follows the target', () => {
  const opts = (targets: string[]) =>
    ({
      options: {
        attacks: [
          {
            attack: {
              key: 'a1',
              saveDc: 0,
              attackBonus: 4,
              namePt: 'Espada',
              damage: '1d6',
              damageTypePt: 'cortante',
              rangeFt: 5,
              longRangeFt: 0,
            },
          },
        ],
      },
      attackTargets: [
        { attackKey: 'a1', targets: targets.map((id) => ({ combatantId: id, label: id })) },
      ],
      pendingDamages: [],
    }) as never;

  it('sends a new key when an options refresh moves the target after a failed roll', async () => {
    TestBed.resetTestingModule();
    const rollAttack = vi
      .fn()
      .mockRejectedValueOnce(new Error('lost'))
      .mockRejectedValue(new Error('lost again'));
    TestBed.configureTestingModule({
      providers: [{ provide: CombatClient, useValue: fakeCombatClient({ rollAttack }) }],
    });
    const fixture = TestBed.createComponent(NpcCard);
    fixture.componentRef.setInput('campaignId', 'c');
    fixture.componentRef.setInput(
      'encounter',
      encounter({ combatants: [combatant({ id: 'npc', label: 'Goblin' })] }),
    );
    fixture.componentRef.setInput('subject', combatant({ id: 'npc', label: 'Goblin' }));
    fixture.componentRef.setInput('state', {
      apply: vi.fn(),
      removals: () => [],
      movedAwayText: () => '',
      saves: () => [],
    } as unknown as CombatState);
    fixture.componentRef.setInput('options', opts(['t1', 't2']));
    fixture.detectChanges();
    await fixture.whenStable();
    const card = fixture.componentInstance as unknown as {
      targetId(): string;
      rollApp(): Promise<void>;
    };
    expect(card.targetId()).toBe('t1');

    await card.rollApp();
    expect(rollAttack).toHaveBeenCalledTimes(1);

    // The options refresh: t1 is gone, the effect picks t2 by itself.
    fixture.componentRef.setInput('options', opts(['t2', 't3']));
    fixture.detectChanges();
    await fixture.whenStable();
    expect(card.targetId()).toBe('t2');

    await card.rollApp();
    expect(rollAttack).toHaveBeenCalledTimes(2);
    const [first, second] = rollAttack.mock.calls;
    expect(first[4]).toBe('t1');
    expect(second[4]).toBe('t2');
    expect(second[6]).not.toBe(first[6]);
  });

  it('starts aimed at the nearest creature in reach, keeping the list in its order (the sword out of reach of the first)', async () => {
    TestBed.resetTestingModule();
    TestBed.configureTestingModule({
      providers: [{ provide: CombatClient, useValue: fakeCombatClient({}) }],
    });
    const fixture = TestBed.createComponent(NpcCard);
    fixture.componentRef.setInput('campaignId', 'c');
    fixture.componentRef.setInput(
      'encounter',
      encounter({ combatants: [combatant({ id: 'npc', label: 'Espada voadora 2' })] }),
    );
    fixture.componentRef.setInput('subject', combatant({ id: 'npc', label: 'Espada voadora 2' }));
    fixture.componentRef.setInput('state', {
      apply: vi.fn(),
      removals: () => [],
      movedAwayText: () => '',
      saves: () => [],
    } as unknown as CombatState);
    const options = opts(['toren', 'pensantus', 'brisa']);
    const [row] = (
      options as unknown as { attackTargets: { targets: Record<string, unknown>[] }[] }
    ).attackTargets;
    row.targets[0] = { ...row.targets[0], distanceFt: 10, tooFar: true };
    row.targets[1] = { ...row.targets[1], distanceFt: 5, tooFar: false };
    row.targets[2] = { ...row.targets[2], distanceFt: 5, tooFar: false };
    fixture.componentRef.setInput('options', options);
    fixture.detectChanges();
    await fixture.whenStable();
    const card = fixture.componentInstance as unknown as {
      targetId(): string;
      targets(): { combatantId: string }[];
    };
    expect(card.targetId()).toBe('pensantus');
    expect(card.targets().map((t) => t.combatantId)).toEqual(['toren', 'pensantus', 'brisa']);
  });

  it('never drops a roll silently: with no target left it says the options changed, and the buttons are off', async () => {
    TestBed.resetTestingModule();
    const rollAttack = vi.fn();
    TestBed.configureTestingModule({
      providers: [{ provide: CombatClient, useValue: fakeCombatClient({ rollAttack }) }],
    });
    const fixture = TestBed.createComponent(NpcCard);
    fixture.componentRef.setInput('campaignId', 'c');
    fixture.componentRef.setInput(
      'encounter',
      encounter({ combatants: [combatant({ id: 'npc', label: 'Goblin' })] }),
    );
    fixture.componentRef.setInput('subject', combatant({ id: 'npc', label: 'Goblin' }));
    fixture.componentRef.setInput('state', {
      apply: vi.fn(),
      removals: () => [],
      movedAwayText: () => '',
      saves: () => [],
    } as unknown as CombatState);
    fixture.componentRef.setInput('options', opts([]));
    fixture.detectChanges();
    await fixture.whenStable();
    fixture.detectChanges();
    const card = fixture.componentInstance as unknown as {
      rollApp(): Promise<void>;
      canRoll(): boolean;
    };
    expect(card.canRoll()).toBe(false);
    await card.rollApp();
    fixture.detectChanges();
    expect(rollAttack).not.toHaveBeenCalled();
    expect((fixture.nativeElement as HTMLElement).textContent).toContain(
      'O ataque ou o alvo mudou enquanto você confirmava.',
    );
  });

  it('does not roll a second attack while a hit of this attacker still has its damage open, and says why', async () => {
    TestBed.resetTestingModule();
    const rollAttack = vi.fn();
    TestBed.configureTestingModule({
      providers: [{ provide: CombatClient, useValue: fakeCombatClient({ rollAttack }) }],
    });
    const fixture = TestBed.createComponent(NpcCard);
    fixture.componentRef.setInput('campaignId', 'c');
    fixture.componentRef.setInput(
      'encounter',
      encounter({ combatants: [combatant({ id: 'npc', label: 'Goblin' })] }),
    );
    fixture.componentRef.setInput('subject', combatant({ id: 'npc', label: 'Goblin' }));
    fixture.componentRef.setInput('state', {
      apply: vi.fn(),
      removals: () => [],
      movedAwayText: () => '',
      saves: () => [],
    } as unknown as CombatState);
    const open = {
      ...(opts(['t1']) as object),
      pendingDamages: [{ id: 'p1', attackerId: 'npc', status: PendingDamageStatus.AWAITING_ROLL }],
    } as never;
    fixture.componentRef.setInput('options', open);
    fixture.detectChanges();
    await fixture.whenStable();
    fixture.detectChanges();
    const card = fixture.componentInstance as unknown as { rollApp(): Promise<void> };
    await card.rollApp();
    expect(rollAttack).not.toHaveBeenCalled();
    expect(
      (fixture.nativeElement as HTMLElement).querySelector('#roll-why')?.textContent,
    ).toContain('dano do ataque anterior');
    // Once the damage is applied the options carry none, and the attack rolls again.
    rollAttack.mockRejectedValue(new Error('stop'));
    fixture.componentRef.setInput('options', opts(['t1']));
    fixture.detectChanges();
    await card.rollApp();
    expect(rollAttack).toHaveBeenCalledTimes(1);
    expect((fixture.nativeElement as HTMLElement).querySelector('#roll-why')).toBeNull();
  });

  it('names the healing that holds the next attack when only a healing is open', async () => {
    TestBed.resetTestingModule();
    TestBed.configureTestingModule({
      providers: [{ provide: CombatClient, useValue: fakeCombatClient({}) }],
    });
    const fixture = TestBed.createComponent(NpcCard);
    fixture.componentRef.setInput('campaignId', 'c');
    fixture.componentRef.setInput(
      'encounter',
      encounter({ combatants: [combatant({ id: 'npc', label: 'Goblin' })] }),
    );
    fixture.componentRef.setInput('subject', combatant({ id: 'npc', label: 'Goblin' }));
    fixture.componentRef.setInput('state', {
      apply: vi.fn(),
      removals: () => [],
      movedAwayText: () => '',
      saves: () => [],
    } as unknown as CombatState);
    const healing = {
      id: 'h1',
      attackerId: 'npc',
      status: PendingDamageStatus.AWAITING_ROLL,
      healing: true,
    };
    const why = async (pendingDamages: object[]) => {
      fixture.componentRef.setInput('options', { ...(opts(['t1']) as object), pendingDamages });
      fixture.detectChanges();
      await fixture.whenStable();
      fixture.detectChanges();
      return (fixture.nativeElement as HTMLElement).querySelector('#roll-why')?.textContent?.trim();
    };
    expect(await why([healing])).toContain('Role a cura anterior antes de rolar outro ataque.');
    expect(await why([healing, { ...healing, id: 'p2', healing: false }])).toContain(
      'Role ou aplique o dano do ataque anterior antes de rolar outro.',
    );
  });

  it('rolls the next attack while the options list the applied damage a take-out could undo', async () => {
    TestBed.resetTestingModule();
    const rollAttack = vi.fn().mockRejectedValue(new Error('stop'));
    TestBed.configureTestingModule({
      providers: [{ provide: CombatClient, useValue: fakeCombatClient({ rollAttack }) }],
    });
    const fixture = TestBed.createComponent(NpcCard);
    fixture.componentRef.setInput('campaignId', 'c');
    fixture.componentRef.setInput(
      'encounter',
      encounter({ combatants: [combatant({ id: 'npc', label: 'Goblin' })] }),
    );
    fixture.componentRef.setInput('subject', combatant({ id: 'npc', label: 'Goblin' }));
    fixture.componentRef.setInput('state', {
      apply: vi.fn(),
      removals: () => [],
      movedAwayText: () => '',
      saves: () => [],
    } as unknown as CombatState);
    const listed = {
      ...(opts(['t1']) as object),
      pendingDamages: [{ id: 'p1', status: PendingDamageStatus.APPLIED, amount: 4 }],
    } as never;
    fixture.componentRef.setInput('options', listed);
    fixture.detectChanges();
    await fixture.whenStable();
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    expect(el.querySelector('#roll-why')).toBeNull();
    expect(el.textContent).not.toContain('dano do ataque anterior');
    const card = fixture.componentInstance as unknown as {
      rollApp(): Promise<void>;
      pendings(): unknown[];
    };
    expect(card.pendings()).toHaveLength(0);
    await card.rollApp();
    expect(rollAttack).toHaveBeenCalledTimes(1);
  });

  it('says in the result that the attack put the two beside each other (now_beside)', async () => {
    TestBed.resetTestingModule();
    const fight = encounter({
      combatants: [
        combatant({ id: 'npc', label: 'Goblin' }),
        combatant({ id: 't1', label: 'Lira' }),
      ],
    });
    const rollAttack = vi.fn(async () => ({
      roll: {
        d20: { total: 12, faces: [8], modifier: 4, diceCount: 1, diceSides: 20, countedIndex: 0 },
        outcome: 2,
        sources: [],
        bonusDice: [],
      },
      pending: undefined,
      encounter: fight,
      nowBeside: true,
    }));
    TestBed.configureTestingModule({
      providers: [{ provide: CombatClient, useValue: fakeCombatClient({ rollAttack }) }],
    });
    const fixture = TestBed.createComponent(NpcCard);
    fixture.componentRef.setInput('campaignId', 'c');
    fixture.componentRef.setInput('encounter', fight);
    fixture.componentRef.setInput('subject', combatant({ id: 'npc', label: 'Goblin' }));
    fixture.componentRef.setInput('state', {
      apply: vi.fn(),
      removals: () => [],
      movedAwayText: () => '',
      saves: () => [],
    } as unknown as CombatState);
    fixture.componentRef.setInput('options', opts(['t1']));
    fixture.detectChanges();
    await fixture.whenStable();
    await (fixture.componentInstance as unknown as { rollApp(): Promise<void> }).rollApp();
    fixture.detectChanges();
    const said = (fixture.nativeElement as HTMLElement).querySelector('.res__said[role="status"]');
    expect(said?.textContent).toContain('Goblin e Lira agora estão juntos.');
  });

  it("says under the NPC's result why no extra comes out of a damage that hurt a second creature", async () => {
    TestBed.resetTestingModule();
    const damage = {
      id: 'p1',
      attackerId: 'npc',
      targetId: 't1',
      status: PendingDamageStatus.ROLLED,
      amount: 9,
      parts: [{ key: 'sneak-attack', labelPt: 'Ataque Furtivo', choosable: true }],
      partRolls: [
        {
          partKey: 'sneak-attack',
          labelPt: 'Ataque Furtivo',
          diceCount: 1,
          diceSides: 6,
          faces: [4],
          flat: 0,
          sum: 4,
          counted: true,
          rerolled: [],
        },
      ],
      steps: [],
      secondDice: { diceCount: 1, diceSides: 8, bonus: 3, damageTypePt: 'fogo' },
    };
    const enc = encounter({
      combatants: [
        combatant({ id: 'npc', label: 'Goblin' }),
        combatant({ id: 't1', label: 'Kai' }),
      ],
    });
    const rollAttack = vi.fn(async () => ({
      roll: {
        attackerId: 'npc',
        targetId: 't1',
        d20: { total: 18, faces: [14], modifier: 4 },
        outcome: 1,
        heldForReaction: false,
      },
      pending: damage,
      encounter: enc,
    }));
    TestBed.configureTestingModule({
      providers: [{ provide: CombatClient, useValue: fakeCombatClient({ rollAttack }) }],
    });
    const fixture = TestBed.createComponent(NpcCard);
    fixture.componentRef.setInput('campaignId', 'c');
    fixture.componentRef.setInput('encounter', enc);
    fixture.componentRef.setInput('subject', combatant({ id: 'npc', label: 'Goblin' }));
    fixture.componentRef.setInput('state', new CombatState());
    fixture.componentRef.setInput('options', opts(['t1']));
    fixture.detectChanges();
    await fixture.whenStable();
    const card = fixture.componentInstance as unknown as { rollApp(): Promise<void> };
    await card.rollApp();
    fixture.componentRef.setInput('options', {
      ...(opts(['t1']) as object),
      pendingDamages: [damage],
    });
    fixture.detectChanges();
    await fixture.whenStable();
    const box = (fixture.nativeElement as HTMLElement).querySelector('app-pending-damages')!;
    expect(box.textContent!.replace(/\s+/g, ' ')).toContain(
      'Este dano também atingiu outra criatura. Para tirar um extra, desfaça o dano e role de novo.',
    );
    expect(box.querySelectorAll('.take')).toHaveLength(0);
  });

  it('clears the result card of the last roll when the master undoes an action (R4)', async () => {
    TestBed.resetTestingModule();
    const rollAttack = vi.fn(async () => ({
      roll: {
        attackerId: 'npc',
        targetId: 't1',
        d20: { total: 12, rolls: [8, 19], modifier: 4, count: 2, sides: 20, keep: 'highest' },
        outcome: 2,
        heldForReaction: false,
      },
      pending: undefined,
      encounter: encounter({ combatants: [combatant({ id: 'npc', label: 'Goblin' })] }),
    }));
    TestBed.configureTestingModule({
      providers: [{ provide: CombatClient, useValue: fakeCombatClient({ rollAttack }) }],
    });
    const fixture = TestBed.createComponent(NpcCard);
    fixture.componentRef.setInput('campaignId', 'c');
    fixture.componentRef.setInput(
      'encounter',
      encounter({ combatants: [combatant({ id: 'npc', label: 'Goblin' })] }),
    );
    fixture.componentRef.setInput('subject', combatant({ id: 'npc', label: 'Goblin' }));
    fixture.componentRef.setInput('state', {
      apply: vi.fn(),
      removals: () => [],
      movedAwayText: () => '',
      saves: () => [],
    } as unknown as CombatState);
    fixture.componentRef.setInput('options', opts(['t1']));
    fixture.detectChanges();
    await fixture.whenStable();
    const card = fixture.componentInstance as unknown as {
      rollApp(): Promise<void>;
      last(): unknown;
    };
    await card.rollApp();
    expect(card.last()).not.toBeNull();

    TestBed.inject(CombatUndone).mark();
    fixture.detectChanges();
    await fixture.whenStable();
    expect(card.last()).toBeNull();
  });
});

describe('NpcCard: the typed d20 follows the roll mode of the target', () => {
  const opts = (rollMode: RollMode, sources: unknown[] = []) =>
    ({
      options: {
        attacks: [
          {
            attack: {
              key: 'a1',
              saveDc: 0,
              attackBonus: 4,
              namePt: 'Garras',
              damage: '2d4',
              damageTypePt: 'cortante',
              rangeFt: 5,
              longRangeFt: 0,
            },
          },
        ],
      },
      attackTargets: [
        { attackKey: 'a1', targets: [{ combatantId: 't1', label: 'Iolanda', rollMode, sources }] },
      ],
      pendingDamages: [],
    }) as never;

  async function render(rollMode: RollMode, sources: unknown[] = []) {
    TestBed.resetTestingModule();
    const rollAttack = vi.fn().mockRejectedValue(new Error('stop'));
    TestBed.configureTestingModule({
      providers: [{ provide: CombatClient, useValue: fakeCombatClient({ rollAttack }) }],
    });
    const fixture = TestBed.createComponent(NpcCard);
    fixture.componentRef.setInput('campaignId', 'c');
    fixture.componentRef.setInput(
      'encounter',
      encounter({ combatants: [combatant({ id: 'npc', label: 'Carniçal' })] }),
    );
    fixture.componentRef.setInput('subject', combatant({ id: 'npc', label: 'Carniçal' }));
    fixture.componentRef.setInput('state', {
      apply: vi.fn(),
      removals: () => [],
      movedAwayText: () => '',
      saves: () => [],
    } as unknown as CombatState);
    fixture.componentRef.setInput('options', opts(rollMode, sources));
    fixture.detectChanges();
    await fixture.whenStable();
    fixture.detectChanges();
    return { fixture, rollAttack, el: fixture.nativeElement as HTMLElement };
  }

  it('asks for two d20 against a target that gives advantage (a restrained one) and sends the pair', async () => {
    const { fixture, rollAttack, el } = await render(RollMode.ADVANTAGE);
    expect(el.querySelector('app-roll-picker')).toBeNull();
    expect(el.querySelector('app-multi-roll')).not.toBeNull();
    const card = fixture.componentInstance as unknown as {
      rollTypedPair(faces: number[]): Promise<void>;
    };
    await card.rollTypedPair([18, 4]);
    expect(rollAttack.mock.calls[0][5]).toEqual({ faces: [18, 4] });
  });

  it('asks for two d20 against a disadvantage too, counting the lower', async () => {
    const { fixture, el } = await render(RollMode.DISADVANTAGE);
    expect(el.querySelector('app-multi-roll')).not.toBeNull();
    const card = fixture.componentInstance as unknown as { pairHint(): string };
    expect(card.pairHint()).toContain('Conta o menor');
  });

  it('says why the roll has advantage, so the master knows which die counts', async () => {
    const { el } = await render(RollMode.ADVANTAGE, [
      {
        kind: AdvantageSourceKind.UNSEEN_ATTACKER,
        effect: RollMode.ADVANTAGE,
        textPt: 'atacante não visto',
      },
    ]);
    expect(el.textContent).toContain('Como rolar o d20');
    expect(el.textContent).toContain('atacante não visto');
  });

  it('offers the three modes with the suggested one marked', async () => {
    const { el } = await render(RollMode.ADVANTAGE);
    const radios = Array.from(el.querySelectorAll('.radio'));
    expect(radios.map((r) => r.querySelector('.radio__word')?.textContent?.trim())).toEqual([
      'Normal',
      'Vantagem',
      'Desvantagem',
    ]);
    expect(el.querySelector('.radio__sug')?.parentElement?.textContent).toContain('Vantagem');
  });

  it('rolls with the mode the master picked, with its reason, and sends nothing when the suggestion stands', async () => {
    const { fixture, rollAttack, el } = await render(RollMode.NORMAL);
    const card = fixture.componentInstance as unknown as {
      rollTyped(face: number): Promise<void>;
      rollTypedPair(faces: number[]): Promise<void>;
      mode: { picked: { set(m: RollMode): void }; reason: { set(r: string): void } };
    };
    await card.rollTyped(12);
    expect(rollAttack.mock.calls[0][9]).toBeUndefined();
    card.mode.picked.set(RollMode.DISADVANTAGE);
    card.mode.reason.set('esta atordoado');
    fixture.detectChanges();
    expect(el.querySelector('app-multi-roll')).not.toBeNull();
    await card.rollTypedPair([5, 17]);
    expect(rollAttack.mock.calls[1][9]).toEqual({
      mode: RollMode.DISADVANTAGE,
      reason: 'esta atordoado',
    });
  });

  it('keeps one d20 when the roll is normal', async () => {
    const { el } = await render(RollMode.NORMAL);
    expect(el.querySelector('app-roll-picker')).not.toBeNull();
    expect(el.querySelector('app-multi-roll')).toBeNull();
  });
});

describe('NpcCard: Levantar-se of a prone NPC', () => {
  const card = (over: object) => {
    TestBed.resetTestingModule();
    TestBed.configureTestingModule({ providers: [{ provide: CombatClient, useValue: {} }] });
    const fixture = TestBed.createComponent(NpcCard);
    const goblin = combatant({
      id: 'npc',
      label: 'Goblin 2',
      conditions: ['condition:prone'],
      standUpCostDft: 150,
      movementLeftDft: 300,
      ...over,
    });
    fixture.componentRef.setInput('campaignId', 'c');
    fixture.componentRef.setInput('encounter', encounter({ combatants: [goblin] }));
    fixture.componentRef.setInput('subject', goblin);
    fixture.componentRef.setInput('state', {
      apply: vi.fn(),
      removals: () => [],
      movedAwayText: () => '',
      saves: () => [],
    } as unknown as CombatState);
    fixture.detectChanges();
    return fixture.nativeElement as HTMLElement;
  };

  it('offers it to a prone NPC with the movement', () => {
    expect(card({}).textContent).toContain('Levantar-se');
  });

  it('does not offer it to an incapacitated one (Riso Histérico keeps it prone)', () => {
    expect(
      card({ conditions: ['condition:prone', 'condition:incapacitated'] }).textContent,
    ).not.toContain('Levantar-se');
  });
});

describe('NpcCard: compact in the rail (C7-02)', () => {
  const card = (framed: boolean) => {
    TestBed.resetTestingModule();
    TestBed.configureTestingModule({ providers: [{ provide: CombatClient, useValue: {} }] });
    const fixture = TestBed.createComponent(NpcCard);
    const goblin = combatant({
      id: 'npc',
      label: 'Goblin 1',
      hitPointsCurrent: 7,
      hitPointsMax: 7,
    });
    fixture.componentRef.setInput('campaignId', 'c');
    fixture.componentRef.setInput('encounter', encounter({ combatants: [goblin] }));
    fixture.componentRef.setInput('subject', goblin);
    fixture.componentRef.setInput('state', {
      apply: vi.fn(),
      removals: () => [],
      movedAwayText: () => '',
      saves: () => [],
    } as unknown as CombatState);
    fixture.componentRef.setInput('framed', framed);
    fixture.detectChanges();
    return fixture.nativeElement as HTMLElement;
  };

  it('names the card for a screen reader ("Ações do Goblin 1") and does not draw it, since the bar says "Vez do Goblin 1"', () => {
    const el = card(false);
    const title = el.querySelector('h2')!;
    // Not "Vez do…": the bar above says it, and one text on the screen must not say it twice.
    expect(title.textContent?.replace(/\u00a0/g, ' ')).toContain('Ações do Goblin 1');
    expect(title.classList).toContain('mr-visually-hidden');
    expect(el.querySelector('section')!.classList).toContain('card--bare');
  });

  it('draws the big heading in a frame (the phone, the middle column of a combat without a map)', () => {
    expect(card(true).querySelector('h2')!.classList).not.toContain('mr-visually-hidden');
  });

  it("draws the heading of the card that only holds a player character's damage, in the rail too: it has no other line to say whose turn it is", () => {
    TestBed.resetTestingModule();
    TestBed.configureTestingModule({ providers: [{ provide: CombatClient, useValue: {} }] });
    const fixture = TestBed.createComponent(NpcCard);
    const mage = combatant({
      id: 'pc',
      label: 'Pensantus',
      kind: CombatantKind.PLAYER,
      hitPointsCurrent: 18,
      hitPointsMax: 23,
    });
    fixture.componentRef.setInput('campaignId', 'c');
    fixture.componentRef.setInput('encounter', encounter({ combatants: [mage] }));
    fixture.componentRef.setInput('subject', mage);
    fixture.componentRef.setInput('state', {
      apply: vi.fn(),
      removals: () => [],
      movedAwayText: () => '',
      saves: () => [],
    } as unknown as CombatState);
    fixture.componentRef.setInput('framed', false);
    fixture.detectChanges();
    const title = (fixture.nativeElement as HTMLElement).querySelector('h2')!;
    expect(title.textContent).toContain('Dano de Pensantus');
    expect(title.classList).not.toContain('mr-visually-hidden');
  });
});

describe('NpcCard: the target an NPC attack starts on (G3)', () => {
  const armor = () =>
    combatant({ id: 'armor', label: 'Armadura animada', side: CombatantSide.ENEMY });
  /** The party's characters. The server sends no state for them in the target list: the fall is in the combat. */
  const character = (id: string, label: string) =>
    combatant({ id, label, side: CombatantSide.PARTY, kind: CombatantKind.PLAYER });
  const everyone = () => [
    armor(),
    combatant({ id: 'espada', label: 'Espada voadora 2', side: CombatantSide.ENEMY }),
    character('toren', 'Toren'),
    character('pens', 'Pensantus'),
    character('brisa', 'Brisa'),
    combatant({ id: 'guarda', label: 'Guarda', side: CombatantSide.PARTY }),
  ];
  type Change = Record<string, Partial<Combatant>>;
  const changed = (change: Change) =>
    encounter({ combatants: everyone().map((c) => ({ ...c, ...change[c.id] })) });
  const down = { state: CombatantState.DOWN };
  /** The options of the armor's "Pancada": each target with its distance in feet and whether it is out of reach. */
  const withDistances = (rows: [string, number | undefined, boolean, object?][]) =>
    ({
      options: {
        attacks: [
          {
            attack: {
              key: 'a1',
              saveDc: 0,
              attackBonus: 4,
              namePt: 'Pancada',
              damage: '2d6',
              damageTypePt: 'contundente',
              rangeFt: 5,
              longRangeFt: 0,
            },
          },
        ],
      },
      attackTargets: [
        {
          attackKey: 'a1',
          targets: rows.map(([id, distanceFt, tooFar, extra]) => ({
            combatantId: id,
            label: id,
            distanceFt,
            tooFar,
            ...extra,
          })),
        },
      ],
      pendingDamages: [],
    }) as never;

  const rolled = { encounter: undefined, roll: {}, pending: null };

  async function mount(
    options: never,
    rollAttack = vi.fn(async () => rolled),
    change: Change = {},
  ) {
    TestBed.resetTestingModule();
    TestBed.configureTestingModule({
      providers: [{ provide: CombatClient, useValue: fakeCombatClient({ rollAttack }) }],
    });
    const fixture = TestBed.createComponent(NpcCard);
    fixture.componentRef.setInput('campaignId', 'c');
    fixture.componentRef.setInput('encounter', changed(change));
    fixture.componentRef.setInput('subject', armor());
    fixture.componentRef.setInput('state', {
      apply: vi.fn(),
      removals: () => [],
      movedAwayText: () => '',
      saves: () => [],
    } as unknown as CombatState);
    fixture.componentRef.setInput('options', options);
    fixture.detectChanges();
    await fixture.whenStable();
    const card = fixture.componentInstance as unknown as {
      targetId(): string;
      pickTarget(id: string): void;
      rollApp(): Promise<void>;
    };
    const turnOf = async (id: string) => {
      fixture.componentRef.setInput(
        'subject',
        everyone().find((c) => c.id === id),
      );
      fixture.detectChanges();
      await fixture.whenStable();
    };
    const refresh = async (next: never) => {
      fixture.componentRef.setInput('options', next);
      fixture.detectChanges();
      await fixture.whenStable();
    };
    /** The combat is read again, with the target list as it is. */
    const combat = async (next: Change) => {
      fixture.componentRef.setInput('encounter', changed(next));
      fixture.detectChanges();
      await fixture.whenStable();
    };
    return { card, refresh, turnOf, combat };
  }

  /** Toren in reach and nearest, the others farther. */
  const torenNearest = () =>
    withDistances([
      ['toren', 5, false],
      ['pens', 10, false],
    ]);
  const pensNearer = (toren: object = {}) =>
    withDistances([
      ['toren', 10, false, toren],
      ['pens', 5, false],
    ]);

  /** The same options with the server's count of the turn's attacks: `left` of `per` still to make. */
  const counted = (options: never, left: number, per = 1) => {
    const o = options as { options: object };
    return {
      ...o,
      options: { ...o.options, economy: { attacksPerAction: per, attacksLeft: left } },
    } as never;
  };

  it('starts on a standing creature, not on a nearer one that fell', async () => {
    const { card } = await mount(
      withDistances([
        ['toren', 5, false],
        ['pens', 10, false],
      ]),
      undefined,
      { toren: down },
    );
    expect(card.targetId()).toBe('pens');
  });

  it('with no map, both beside, starts on the one that stands though the first of the list fell', async () => {
    const { card } = await mount(
      withDistances([
        ['toren', undefined, false, { beside: true }],
        ['pens', undefined, false, { beside: true }],
      ]),
      undefined,
      { toren: down },
    );
    expect(card.targetId()).toBe('pens');
  });

  it('when all have fallen starts on the best of them', async () => {
    const { card } = await mount(torenNearest(), undefined, { toren: down, pens: down });
    expect(card.targetId()).toBe('toren');
  });

  it('passes over a defeated NPC of the party', async () => {
    const { card } = await mount(
      withDistances([
        ['guarda', 5, false, { state: CombatantState.DEFEATED }],
        ['pens', 10, false],
      ]),
      undefined,
      { guarda: { defeated: true, state: CombatantState.DEFEATED } },
    );
    expect(card.targetId()).toBe('pens');
  });

  it('leaves the target that fell at the first of three attacks, though the list is the same', async () => {
    const list = counted(torenNearest(), 3, 3);
    const { card, refresh, combat } = await mount(list);
    await card.rollApp();
    await combat({ toren: down });
    expect(card.targetId()).toBe('pens');
    await refresh(counted(torenNearest(), 2, 3));
    expect(card.targetId()).toBe('pens');
  });

  it('holds again the one healed between two attacks, once it is rolled at', async () => {
    const { card, refresh, combat } = await mount(counted(torenNearest(), 3, 3));
    await card.rollApp();
    await combat({ toren: down });
    expect(card.targetId()).toBe('pens');
    await combat({});
    expect(card.targetId()).toBe('toren');
    await card.rollApp();
    await refresh(counted(pensNearer(), 1, 3));
    expect(card.targetId()).toBe('toren');
  });

  it('keeps passing over one that was stabilised at 0 between two attacks', async () => {
    const { card, combat } = await mount(counted(torenNearest(), 3, 3));
    await card.rollApp();
    await combat({ toren: { state: CombatantState.DYING } });
    expect(card.targetId()).toBe('pens');
    await combat({ toren: { state: CombatantState.STABLE } });
    expect(card.targetId()).toBe('pens');
  });

  it('with no map starts on the one beside, though it is second in the list', async () => {
    const { card } = await mount(
      withDistances([
        ['toren', undefined, false, { beside: false }],
        ['pens', undefined, false, { beside: true }],
      ]),
    );
    expect(card.targetId()).toBe('pens');
  });

  it('keeps the target rolled at when another comes nearer, through two reads', async () => {
    const { card, refresh } = await mount(torenNearest());
    await card.rollApp();
    await refresh(pensNearer());
    expect(card.targetId()).toBe('toren');
    await refresh(pensNearer());
    expect(card.targetId()).toBe('toren');
  });

  it('follows the creature before the first roll', async () => {
    const { card, refresh } = await mount(torenNearest());
    await refresh(pensNearer());
    expect(card.targetId()).toBe('pens');
  });

  it('does not hold the target of a roll the server refused', async () => {
    const refused = vi.fn().mockRejectedValue(new Error('lost'));
    const { card, refresh } = await mount(torenNearest(), refused);
    await card.rollApp();
    await refresh(pensNearer());
    expect(card.targetId()).toBe('pens');
  });

  it('leaves the held target when it falls, and does not hold the new one', async () => {
    const { card, refresh, combat } = await mount(torenNearest());
    await card.rollApp();
    await combat({ toren: down });
    await refresh(pensNearer());
    expect(card.targetId()).toBe('pens');
    await combat({});
    await refresh(torenNearest());
    expect(card.targetId()).toBe('toren');
  });

  it.each([
    ['becomes untargetable', pensNearer({ untargetable: true })],
    ['leaves the list', withDistances([['pens', 5, false]])],
  ])('leaves the held target when it %s', async (_, next) => {
    const { card, refresh } = await mount(torenNearest());
    await card.rollApp();
    await refresh(next);
    expect(card.targetId()).toBe('pens');
  });

  it('leaves the held target when the attack does not reach it and reaches another that stands', async () => {
    const { card, refresh } = await mount(torenNearest());
    await card.rollApp();
    await refresh(
      withDistances([
        ['toren', 10, true],
        ['pens', 5, false],
      ]),
    );
    expect(card.targetId()).toBe('pens');
  });

  it('keeps the held target out of reach when the attack reaches no other that stands', async () => {
    const { card, refresh, combat } = await mount(torenNearest());
    await card.rollApp();
    await combat({ pens: down });
    await refresh(
      withDistances([
        ['toren', 40, true],
        ['pens', 5, false],
        ['brisa', 30, true],
      ]),
    );
    expect(card.targetId()).toBe('toren');
  });

  it('keeps the target picked by hand when it falls', async () => {
    const { card, refresh, combat } = await mount(torenNearest());
    card.pickTarget('toren');
    await combat({ toren: down });
    await refresh(pensNearer());
    expect(card.targetId()).toBe('toren');
  });

  it('starts clean on a new turn', async () => {
    const { card, refresh, turnOf } = await mount(torenNearest());
    await card.rollApp();
    await turnOf('espada');
    await refresh(pensNearer());
    expect(card.targetId()).toBe('pens');
  });

  it('holds nothing for the new turn when the answer arrives after the turn moved', async () => {
    let answer!: () => void;
    const late = vi.fn(
      () => new Promise<typeof rolled>((resolve) => (answer = () => resolve(rolled))),
    );
    const { card, refresh, turnOf } = await mount(torenNearest(), late);
    const sent = card.rollApp();
    await turnOf('espada');
    answer();
    await sent;
    await refresh(pensNearer());
    expect(card.targetId()).toBe('pens');
  });

  it('frees the target when the only attack of a creature with no routine is undone', async () => {
    const { card, refresh } = await mount(counted(torenNearest(), 1));
    await card.rollApp();
    await refresh(counted(torenNearest(), 0));
    await refresh(counted(torenNearest(), 1));
    await refresh(counted(pensNearer(), 1));
    expect(card.targetId()).toBe('pens');
  });

  it('keeps the target when only the second of two attacks is undone', async () => {
    const { card, refresh } = await mount(counted(torenNearest(), 2, 2));
    await card.rollApp();
    await refresh(counted(torenNearest(), 1, 2));
    await card.rollApp();
    await refresh(counted(torenNearest(), 0, 2));
    await refresh(counted(pensNearer(), 1, 2));
    expect(card.targetId()).toBe('toren');
  });

  it('holds the target rolled at while the count is still the one from before the roll', async () => {
    const { card, refresh } = await mount(counted(torenNearest(), 1));
    await card.rollApp();
    await refresh(counted(pensNearer(), 1));
    expect(card.targetId()).toBe('toren');
    await refresh(counted(pensNearer(), 0));
    expect(card.targetId()).toBe('toren');
  });

  it('does not hold a target the roll was not made at, when the answer arrives after it moved', async () => {
    let answer!: () => void;
    const late = vi.fn(
      () => new Promise<typeof rolled>((resolve) => (answer = () => resolve(rolled))),
    );
    const { card, refresh } = await mount(torenNearest(), late);
    const sent = card.rollApp();
    await refresh(pensNearer());
    answer();
    await sent;
    await refresh(torenNearest());
    expect(card.targetId()).toBe('toren');
  });

  it('starts on a player character in reach, not on its own ally standing first in the list', async () => {
    const { card } = await mount(
      withDistances([
        ['espada', 5, false],
        ['toren', 5, false],
        ['pens', 5, false],
        ['brisa', 5, false],
      ]),
    );
    expect(card.targetId()).toBe('toren');
  });

  it('follows the creature when it moves: the party comes into reach and the ally goes out of it', async () => {
    const { card, refresh } = await mount(
      withDistances([
        ['espada', 5, false],
        ['toren', 80, true],
        ['pens', 90, true],
        ['brisa', 70, true],
      ]),
    );
    // None of the party is in reach: the nearest of them, not the ally at 1,5 m.
    expect(card.targetId()).toBe('brisa');
    await refresh(
      withDistances([
        ['espada', 40, true],
        ['toren', 5, false],
        ['pens', 5, false],
        ['brisa', 5, false],
      ]),
    );
    expect(card.targetId()).toBe('toren');
  });

  it('keeps the target the master picked by hand when the creature moves', async () => {
    const { card, refresh } = await mount(
      withDistances([
        ['espada', 5, false],
        ['toren', 5, false],
        ['pens', 5, false],
        ['brisa', 5, false],
      ]),
    );
    card.pickTarget('pens');
    await refresh(
      withDistances([
        ['espada', 5, false],
        ['toren', 10, false],
        ['pens', 15, false],
        ['brisa', 5, false],
      ]),
    );
    expect(card.targetId()).toBe('pens');
  });

  it('aims at an ally only when no other creature exists', async () => {
    const { card } = await mount(withDistances([['espada', 5, false]]));
    expect(card.targetId()).toBe('espada');
  });
});

describe('NpcCard: a roll out of the rules', () => {
  const options = (tooFar: boolean, untargetable: boolean, spent: boolean) =>
    ({
      options: {
        attacks: [
          {
            enabled: !spent,
            reason: spent ? { code: DisabledReasonCode.ACTION_USED } : undefined,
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
          },
        ],
      },
      attackTargets: [
        {
          attackKey: 'a1',
          targets: [
            {
              combatantId: 'toren',
              label: 'Toren',
              tooFar,
              untargetable,
              cover: untargetable ? CoverDegree.TOTAL : CoverDegree.UNSPECIFIED,
              coverSource: untargetable ? CoverSource.MAP : CoverSource.UNSPECIFIED,
            },
          ],
        },
      ],
      pendingDamages: [],
    }) as never;

  async function mount(opts: never, rollAttack = vi.fn()) {
    TestBed.resetTestingModule();
    TestBed.configureTestingModule({
      providers: [{ provide: CombatClient, useValue: fakeCombatClient({ rollAttack }) }],
    });
    const fixture = TestBed.createComponent(NpcCard);
    const wight = combatant({ id: 'npc', label: 'Wight', side: CombatantSide.ENEMY });
    const toren = combatant({ id: 'toren', label: 'Toren', side: CombatantSide.PARTY });
    fixture.componentRef.setInput('campaignId', 'c');
    fixture.componentRef.setInput('encounter', encounter({ combatants: [wight, toren] }));
    fixture.componentRef.setInput('subject', wight);
    fixture.componentRef.setInput('state', {
      apply: vi.fn(),
      removals: () => [],
      movedAwayText: () => '',
      saves: () => [],
    } as unknown as CombatState);
    fixture.componentRef.setInput('options', opts);
    await settle(fixture);
    return { fixture, root: fixture.nativeElement as HTMLElement };
  }

  const line = (root: HTMLElement) => root.querySelector('#rule-warn')?.textContent?.trim();
  const rollButton = (root: HTMLElement) =>
    [...root.querySelectorAll('button')].find((b) => b.textContent?.includes('Rolar ataque'))!;

  async function openTargets(fixture: ComponentFixture<NpcCard>, root: HTMLElement) {
    root.querySelector<HTMLElement>('.aim .mat-mdc-select-trigger')!.click();
    await settle(fixture);
    return document.querySelector('mat-option')!;
  }

  it('says nothing in legal play', async () => {
    const { fixture, root } = await mount(options(false, false, false));
    expect(line(root)).toBeUndefined();
    expect(rollButton(root).getAttribute('aria-describedby')).toBeNull();
    expect((await openTargets(fixture, root)).querySelector('.aim__gavel')).toBeNull();
  });

  it('says what a far target in total cover breaks, with the gavel on its option', async () => {
    const { fixture, root } = await mount(options(true, true, false));
    expect(line(root)).toContain(
      'Fora do alcance · Cobertura total (do mapa). O app avisa antes de rolar.',
    );
    expect(rollButton(root).getAttribute('aria-describedby')).toBe('rule-warn');
    const option = await openTargets(fixture, root);
    expect(option.querySelector('.aim__gavel')).not.toBeNull();
    // The closed field keeps the words of the option, never the icon's ligature.
    expect(root.querySelector('.mat-mdc-select-value')?.textContent).not.toContain('gavel');
  });

  it('says the action is spent', async () => {
    const { root } = await mount(options(false, false, true));
    expect(line(root)).toContain('Ação já usada. O app avisa antes de rolar.');
  });

  it('says the bonus action is spent', async () => {
    const opts = options(false, false, true) as unknown as {
      options: { attacks: { reason: { code: DisabledReasonCode } }[] };
    };
    opts.options.attacks[0].reason.code = DisabledReasonCode.BONUS_ACTION_USED;
    const { root } = await mount(opts as never);
    expect(line(root)).toContain('Ação bônus já usada. O app avisa antes de rolar.');
  });

  it('a result answered after the turn moved is not shown under the other creature', async () => {
    const rollAttack = vi
      .fn()
      .mockRejectedValueOnce(warningError([MasterRule.ACTION_USED]))
      .mockResolvedValue({ encounter: encounter(), roll: { targetId: 'toren' } });
    const { fixture, root } = await mount(options(false, false, true), rollAttack);
    const answer = new Subject<boolean>();
    vi.spyOn(TestBed.inject(MatDialog), 'open').mockReturnValue({
      afterClosed: () => answer,
    } as never);
    rollButton(root).click();
    await nextTurn();
    fixture.componentRef.setInput(
      'subject',
      combatant({ id: 'other', label: 'Orc', side: CombatantSide.ENEMY }),
    );
    await settle(fixture);
    answer.next(true);
    answer.complete();
    await nextTurn();
    await settle(fixture);

    expect(rollAttack).toHaveBeenCalledTimes(2);
    expect(rollAttack.mock.lastCall?.[2]).toBe('npc');
    expect(root.querySelector('.res')).toBeNull();
  });

  it('the warning: "Cancelar" rolls nothing, a yes sends the listed rules', async () => {
    const warned = warningError([MasterRule.ACTION_USED]);
    const rollAttack = vi
      .fn()
      .mockRejectedValueOnce(warned)
      .mockRejectedValueOnce(warned)
      .mockRejectedValue(new Error('lost'));
    const { fixture, root } = await mount(options(false, false, true), rollAttack);
    const { opened } = answerWarnings(false, true);
    const roll = async () => {
      rollButton(root).click();
      await nextTurn();
      await settle(fixture);
    };

    await roll();
    expect(rollAttack).toHaveBeenCalledTimes(1);
    expect(opened).toHaveLength(1);
    expect(root.querySelector('[role="alert"]')).toBeNull();

    await roll();
    expect(rollAttack).toHaveBeenCalledTimes(3);
    expect(rollAttack.mock.lastCall?.at(-1)).toEqual({ confirmedRules: [MasterRule.ACTION_USED] });
  });
});

describe('NpcCard: an NPC squeezed (#973)', () => {
  it('shows "Espremido" on the card', () => {
    TestBed.resetTestingModule();
    TestBed.configureTestingModule({ providers: [{ provide: CombatClient, useValue: {} }] });
    const fixture = TestBed.createComponent(NpcCard);
    const ogre = combatant({
      id: 'o',
      label: 'Ogro',
      effectLabels: [{ effectId: 'squeezed', textPt: 'Espremido' }] as never,
    });
    fixture.componentRef.setInput('campaignId', 'c');
    fixture.componentRef.setInput('encounter', encounter({ combatants: [ogre] }));
    fixture.componentRef.setInput('subject', ogre);
    fixture.componentRef.setInput('state', {
      apply: vi.fn(),
      removals: () => [],
      saves: () => [],
      encounter: () => encounter({ combatants: [ogre] }),
    } as unknown as CombatState);
    fixture.detectChanges();
    const states = (fixture.nativeElement as HTMLElement).querySelector('.card__states')!;
    expect(states.querySelector('mat-icon')?.textContent).toBe('compress');
  });

  it('keeps the arrows\' ligature out of the closed "Alvo" field with a squeezed target', async () => {
    TestBed.resetTestingModule();
    TestBed.configureTestingModule({
      providers: [{ provide: CombatClient, useValue: fakeCombatClient({}) }],
    });
    const fixture = TestBed.createComponent(NpcCard);
    const wight = combatant({ id: 'npc', label: 'Wight', side: CombatantSide.ENEMY });
    const toren = combatant({
      id: 'toren',
      label: 'Toren',
      side: CombatantSide.PARTY,
      effectLabels: [{ effectId: 'squeezed', textPt: 'Espremido' }] as never,
    });
    fixture.componentRef.setInput('campaignId', 'c');
    fixture.componentRef.setInput('encounter', encounter({ combatants: [wight, toren] }));
    fixture.componentRef.setInput('subject', wight);
    fixture.componentRef.setInput('state', {
      apply: vi.fn(),
      removals: () => [],
      saves: () => [],
    } as unknown as CombatState);
    fixture.componentRef.setInput('options', {
      options: {
        attacks: [
          {
            attack: {
              key: 'a1',
              saveDc: 0,
              attackBonus: 4,
              namePt: 'Garra',
              damage: '1d6',
              damageTypePt: 'cortante',
              rangeFt: 5,
              longRangeFt: 0,
            },
          },
        ],
      },
      attackTargets: [{ attackKey: 'a1', targets: [{ combatantId: 'toren', label: 'Toren' }] }],
      pendingDamages: [],
    });
    await settle(fixture);
    const root = fixture.nativeElement as HTMLElement;
    const closed = () =>
      root.querySelector('.aim .mat-mdc-select-value')?.textContent?.replace(/\s+/g, ' ').trim();
    expect(closed()).toBe('Toren Espremido');
    root.querySelector<HTMLElement>('.aim .mat-mdc-select-trigger')!.click();
    await settle(fixture);
    expect(document.querySelector('mat-option mat-icon')?.textContent).toBe('compress');
    expect(closed()).toBe('Toren Espremido');
  });
});
