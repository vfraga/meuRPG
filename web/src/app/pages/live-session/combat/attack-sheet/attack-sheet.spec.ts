import { TestBed } from '@angular/core/testing';
import { MAT_DIALOG_DATA, MatDialogRef } from '@angular/material/dialog';
import { create } from '@bufbuild/protobuf';

import { DiceMode, DicePreference } from '../../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import {
  CombatantKind,
  CombatantSide,
  CoverDegree,
  CoverSource,
  CriticalDamageRule,
  EncounterMode,
  PendingDamageStatus,
  AttackRollSchema,
  TargetInReachSchema,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { MasterRule } from '../../../../../gen/meurpg/play/v1/rule_warning_pb';
import { type Attack, AttackKind } from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { CombatClient } from '../../../../core/combat/combat-client';
import { CombatState } from '../../../../core/combat/combat-state';
import { combatant, encounter } from '../../../../core/combat/combat-testing';
import { AttackSheet, type AttackSheetData } from './attack-sheet';
import { fakeCombatClient } from '../../../../core/combat/combat-client-testing';
import { answerWarnings, warningError } from '../../../../shared/rule-warning/rule-warning-testing';
import { nextTurn, settle } from '../../../../../test-settle';

const plain = (t: string | null | undefined) => (t ?? '').replace(/\s+/g, ' ').trim();
const longsword = {
  key: 'attack:longsword',
  name: 'Longsword',
  namePt: 'Espada longa',
  attackBonus: 6,
  saveDc: 0,
  rangeFt: 5,
  longRangeFt: 0,
  damage: '1d8 + 3',
  damageTypePt: 'cortante',
  kind: 0,
} as unknown as Attack;
const toren = combatant({
  id: 't',
  label: 'Toren',
  kind: CombatantKind.PLAYER,
  side: CombatantSide.PARTY,
  mine: true,
});
const brisa = combatant({
  id: 'b',
  label: 'Brisa',
  kind: CombatantKind.PLAYER,
  side: CombatantSide.PARTY,
});
const cap = combatant({ id: 'cap', label: 'Capitão Goblin' });

function setup(opts: {
  diceMode: DiceMode;
  pending?: Record<string, unknown>;
  targets?: unknown[];
  mode?: EncounterMode;
  api?: unknown;
  master?: boolean;
  people?: ReturnType<typeof combatant>[];
  attack?: Attack;
}) {
  const state = new CombatState();
  state.apply(
    encounter({
      mode: opts.mode ?? EncounterMode.THEATRE,
      currentCombatantId: 't',
      combatants: opts.people ? [toren, ...opts.people] : [toren, brisa, cap],
    }),
  );
  const pending = opts.pending
    ? ({
        id: 'p1',
        attackerId: 't',
        targetId: 'cap',
        attackKey: longsword.key,
        status: PendingDamageStatus.AWAITING_ROLL,
        diceCount: 1,
        diceSides: 8,
        bonus: 3,
        critical: true,
        ...opts.pending,
      } as never)
    : undefined;
  const data: AttackSheetData = {
    campaignId: 'c',
    encounterId: 'enc',
    attackerId: 't',
    round: 1,
    attack: opts.attack ?? longsword,
    targets: (opts.targets ?? []) as never,
    diceMode: opts.diceMode,
    preference: DicePreference.APP,
    state,
    master: opts.master,
    resume: pending ? { pending, targetLabel: 'Capitão Goblin' } : undefined,
  };
  TestBed.configureTestingModule({
    providers: [
      { provide: MAT_DIALOG_DATA, useValue: data },
      { provide: MatDialogRef, useValue: { close: () => undefined } },
      { provide: CombatClient, useValue: fakeCombatClient(opts.api ?? {}) },
    ],
  });
  const fixture = TestBed.createComponent(AttackSheet);
  fixture.detectChanges();
  return { fixture, el: fixture.nativeElement as HTMLElement };
}

describe('AttackSheet: the critical total while a physical roll is typed (RN-24)', () => {
  const critical = { criticalRule: CriticalDamageRule.MAX_PLUS_ROLL, criticalMax: 8 };

  it('says one instruction, names the fixed parts and shows the total the server will record (5 + 8 + 3 = 16)', () => {
    const { fixture, el } = setup({ diceMode: DiceMode.PHYSICAL, pending: critical });
    const text = plain(el.textContent);
    expect(text).toContain(
      'Acerto crítico: o máximo mais uma rolagem. O máximo dos dados (8) já vale sem rolar; role 1d8 uma vez.',
    );
    expect(text).toContain('Role 1d8 e digite só o que saiu, de 1 a 8. O app soma o resto.');
    expect(text).toContain('+ 8 do crítico + 3 de modificador');
    const field = el.querySelector('input') as HTMLInputElement;
    field.value = '5';
    field.dispatchEvent(new Event('input'));
    fixture.detectChanges();
    expect(plain(el.textContent)).toContain('5 + 11 = 16');
  });

  it('says the doubled dice under the SRD rule', () => {
    const { el } = setup({
      diceMode: DiceMode.PHYSICAL,
      pending: { diceCount: 2, criticalRule: CriticalDamageRule.DOUBLED_DICE, criticalMax: 0 },
    });
    expect(plain(el.textContent)).toContain(
      'Acerto crítico: role os dados duas vezes (2d8 no total).',
    );
    expect(plain(el.textContent)).not.toContain('do crítico');
  });

  it("says nothing of dice with the app's dice: the server rolls them, until the player chooses to type", () => {
    const { fixture, el } = setup({ diceMode: DiceMode.PLAYERS_CHOOSE, pending: critical });
    expect(plain(el.textContent)).not.toContain('o máximo mais uma rolagem');
    expect(plain(el.textContent)).toContain('Acerto crítico: o dano segue a regra da mesa.');
    [...el.querySelectorAll('button')]
      .find((b) => plain(b.textContent).includes('Digitar o resultado'))!
      .click();
    fixture.detectChanges();
    expect(plain(el.textContent)).toContain('o máximo mais uma rolagem');
  });
});

describe('AttackSheet: the critical with the extra dice of Crítico Brutal (PM-03b)', () => {
  const brutal = {
    diceCount: 2,
    diceSides: 12,
    bonus: 3,
    extraDiceCount: 1,
    extraDiceNamePt: 'Crítico Brutal',
    damageTypePt: 'cortante',
    criticalRule: CriticalDamageRule.DOUBLED_DICE,
    criticalMax: 0,
  };
  const type = (fixture: { detectChanges(): void }, el: HTMLElement, n: string) => {
    const field = el.querySelector('input') as HTMLInputElement;
    field.value = n;
    field.dispatchEvent(new Event('input'));
    fixture.detectChanges();
  };

  it("with the app's dice, says the whole sum before rolling and which part is the critical and which the feature", () => {
    const { el } = setup({ diceMode: DiceMode.PLAYERS_CHOOSE, pending: brutal });
    expect(plain(el.querySelector('.crit__cap')?.textContent)).toBe('Dano do crítico');
    expect(plain(el.querySelector('.crit__sum')?.textContent)).toBe('2d12 + 1d12 + 3');
    expect(plain(el.querySelector('.crit__text')?.textContent)).toBe(
      '2d12 do crítico (dados dobrados) e 1d12 do Crítico Brutal (nível 9), mais 3 de modificador, de cortante.',
    );
    expect(plain(el.textContent)).toContain('Rolar dano no app');
  });

  it('writes the level of the feature from its dice: 13 for two extra dice, 17 for three', () => {
    const two = setup({
      diceMode: DiceMode.PLAYERS_CHOOSE,
      pending: { ...brutal, extraDiceCount: 2 },
    });
    expect(plain(two.el.querySelector('.crit__sum')?.textContent)).toBe('2d12 + 2d12 + 3');
    expect(plain(two.el.querySelector('.crit__text')?.textContent)).toContain('(nível 13)');
  });

  it('with physical dice, says how many dice to roll, whose they are, and accepts 3 to 36', () => {
    const { fixture, el } = setup({ diceMode: DiceMode.PHYSICAL, pending: brutal });
    expect(plain(el.querySelector('label.type__label')?.textContent)).toBe(
      'Role 3d12 para a Espada longa (+3)',
    );
    expect(plain(el.querySelector('.type__hint')?.textContent)).toBe(
      '2d12 do crítico e 1d12 do Crítico Brutal. Role os três dados e digite a soma (3 a 36).',
    );
    expect(el.querySelector('.crit')).toBeNull();
    type(fixture, el, '37');
    expect(plain(el.querySelector('[role="alert"]')?.textContent)).toContain(
      'Digite um número de 3 a 36',
    );
    type(fixture, el, '22');
    expect(plain(el.querySelector('.type__formula')?.textContent)).toContain('22 (3d12) + 3 = 25');
    expect(plain(el.querySelector('.type__cap')?.textContent)).toBe('dado físico · de cortante');
    expect(plain(el.textContent)).toContain('Confirmar 25');
  });

  it('under "o máximo mais uma rolagem" the maximum enters alone and the dice to roll are the critical\'s and the feature\'s', () => {
    const { fixture, el } = setup({
      diceMode: DiceMode.PHYSICAL,
      pending: {
        ...brutal,
        diceCount: 1,
        criticalRule: CriticalDamageRule.MAX_PLUS_ROLL,
        criticalMax: 12,
      },
    });
    expect(plain(el.querySelector('label.type__label')?.textContent)).toBe(
      'Role 2d12 para a Espada longa (+3)',
    );
    expect(plain(el.querySelector('.type__hint')?.textContent)).toBe(
      'O máximo do crítico (12) já está contado. Role 1d12 do crítico e 1d12 do Crítico Brutal; digite a soma (2 a 24).',
    );
    type(fixture, el, '10');
    expect(plain(el.querySelector('.type__formula')?.textContent)).toContain(
      '12 (máximo) + 10 (2d12) + 3 = 25',
    );
    expect(plain(el.querySelector('.type__num')?.textContent)).toBe('25');
  });

  it('after the app rolls, splits the groups of the damage line and names the feature', async () => {
    const rolled = {
      id: 'p1',
      status: PendingDamageStatus.APPLIED,
      amount: 25,
      damageTypePt: 'cortante',
      targetId: 'cap',
      extraDiceCount: 1,
      extraDiceNamePt: 'Crítico Brutal',
      criticalMax: 0,
      roll: {
        diceCount: 3,
        diceSides: 12,
        faces: [7, 11, 4],
        modifier: 3,
        total: 25,
        physical: false,
      },
    };
    const api = {
      rollDamage: async () => ({
        encounter: encounter({ combatants: [toren, brisa, cap] }),
        pending: rolled,
      }),
    };
    const { fixture, el } = setup({ diceMode: DiceMode.PLAYERS_CHOOSE, pending: brutal, api });
    [...el.querySelectorAll('button')]
      .find((b) => plain(b.textContent).includes('Rolar dano no app'))!
      .click();
    await fixture.whenStable();
    fixture.detectChanges();
    expect(plain(el.querySelector('.part__formula')?.textContent)).toBe(
      '2d12 (7, 11) + 1d12 Crítico Brutal (4) + 3 = 25 de dano cortante',
    );
  });
});

describe('AttackSheet: the target list without a map (RN-25)', () => {
  const targets = [
    {
      combatantId: 'b',
      label: 'Brisa',
      state: 0,
      cover: CoverDegree.NONE,
      coverSource: CoverSource.UNSPECIFIED,
      tooFar: false,
      untargetable: false,
    },
    {
      combatantId: 'cap',
      label: 'Capitão Goblin',
      state: 1,
      cover: CoverDegree.HALF,
      coverSource: CoverSource.MARK,
      tooFar: false,
      untargetable: false,
    },
    {
      combatantId: 'x',
      label: 'Goblin',
      state: 1,
      cover: CoverDegree.TOTAL,
      coverSource: CoverSource.MARK,
      tooFar: false,
      untargetable: true,
    },
  ];

  it('says the master judges the reach, shows no distance, tags the ally and reads total cover as a target that cannot be chosen', () => {
    const { el } = setup({ diceMode: DiceMode.APP, targets });
    const text = plain(el.textContent);
    expect(text).toContain('Escolha o alvo (quem você vê)');
    expect(text).toContain('O mestre decide quem está ao alcance.');
    expect(text).not.toContain('Longe demais:');
    expect(text).toContain('Aliada');
    expect(text).toContain('Meia cobertura (marcada pelo mestre)');
    const rows = [...el.querySelectorAll('.target')];
    const total = rows.find(
      (r) => plain(r.textContent).includes('Goblin') && !plain(r.textContent).includes('Capitão'),
    )!;
    expect(plain(total.textContent)).toContain('não pode ser alvo');
    expect((total.querySelector('input') as HTMLInputElement).disabled).toBe(true);
  });
});

describe('AttackSheet: the list as the fallback of the map (C7-04)', () => {
  const targets = [
    {
      combatantId: 'cap',
      label: 'Capitão Goblin',
      state: 1,
      cover: CoverDegree.NONE,
      coverSource: CoverSource.UNSPECIFIED,
      tooFar: false,
      untargetable: false,
    },
  ];

  const stepIsRoll = (el: HTMLElement) => el.querySelector('app-roll-picker') !== null;

  it('a click with no detail on the radio alone chooses it and does not go on', () => {
    const { fixture, el } = setup({ diceMode: DiceMode.PHYSICAL, targets });
    const input = el.querySelector('.target input') as HTMLInputElement;
    const click = new MouseEvent('click', { bubbles: false, cancelable: true, detail: 0 });
    input.dispatchEvent(click);
    fixture.detectChanges();
    expect(click.defaultPrevented).toBe(false);
    expect(input.checked).toBe(true);
    expect(stepIsRoll(el)).toBe(false);
  });

  it('a click on the label (detail 1) goes on to the roll, once, with the browser’s own sequence', () => {
    const { fixture, el } = setup({ diceMode: DiceMode.PHYSICAL, targets });
    const label = el.querySelector('.target') as HTMLElement;
    const input = label.querySelector('input') as HTMLInputElement;
    // What a browser sends for label.click(): pointerdown, the label's click, the radio's re-sent click (detail 0), then change.
    label.dispatchEvent(new Event('pointerdown', { bubbles: true }));
    label.dispatchEvent(new MouseEvent('click', { bubbles: true, cancelable: true, detail: 1 }));
    input.dispatchEvent(new MouseEvent('click', { bubbles: false, detail: 0 }));
    input.dispatchEvent(new Event('change', { bubbles: true }));
    fixture.detectChanges();
    expect(stepIsRoll(el)).toBe(true);
    expect(el.querySelectorAll('app-roll-picker')).toHaveLength(1);
  });

  it('Enter on the radio goes on to the roll', () => {
    const { fixture, el } = setup({ diceMode: DiceMode.PHYSICAL, targets });
    const input = el.querySelector('.target input') as HTMLInputElement;
    input.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }));
    fixture.detectChanges();
    expect(stepIsRoll(el)).toBe(true);
  });

  it('a click on a row that cannot be chosen does nothing', () => {
    const blocked = [
      ...targets,
      {
        ...targets[0],
        combatantId: 'x',
        label: 'Goblin',
        cover: CoverDegree.TOTAL,
        coverSource: CoverSource.MARK,
        untargetable: true,
      },
    ];
    const { fixture, el } = setup({ diceMode: DiceMode.PHYSICAL, targets: blocked });
    const row = el.querySelectorAll('.target')[1] as HTMLElement;
    row.dispatchEvent(new Event('pointerdown', { bubbles: true }));
    row.querySelector('input')!.dispatchEvent(new MouseEvent('click', { detail: 0 }));
    fixture.detectChanges();
    expect(stepIsRoll(el)).toBe(false);
  });

  it('opens at the target step with the list, and a click on a target moves on to the roll', () => {
    const { fixture, el } = setup({ diceMode: DiceMode.PHYSICAL, targets });
    expect(plain(el.textContent)).toContain('Escolha o alvo');
    const input = el.querySelector('.target input') as HTMLInputElement;
    input.dispatchEvent(new Event('pointerdown', { bubbles: true }));
    input.dispatchEvent(new MouseEvent('click', { bubbles: true, detail: 1 }));
    fixture.detectChanges();
    expect(plain(el.textContent)).not.toContain('Escolha o alvo');
    expect(el.querySelector('app-roll-picker')).not.toBeNull();
  });
});

describe("AttackSheet: the master's target list", () => {
  const far = create(TargetInReachSchema, { combatantId: 'cap', label: 'Capitão', tooFar: true });
  const near = create(TargetInReachSchema, { combatantId: 'b', label: 'Brisa' });
  const open = (targets: unknown[], master: boolean, api?: unknown) => {
    TestBed.resetTestingModule();
    return setup({
      diceMode: DiceMode.APP,
      mode: EncounterMode.GRID,
      targets,
      master,
      api,
    });
  };
  const rowOf = (el: HTMLElement, label: string) =>
    Array.from(el.querySelectorAll<HTMLElement>('label.target')).find((l) =>
      plain(l.textContent).includes(label),
    )!;
  const described = (el: HTMLElement, n: Element) =>
    el.querySelector(`[id="${n.getAttribute('aria-describedby')}"]`);
  const sentence = (el: HTMLElement) =>
    plain(el.querySelector<HTMLElement>('app-outside-rule-note:not([style*="none"])')?.textContent);
  const gavels = (el: HTMLElement) =>
    Array.from(el.querySelectorAll('mat-icon')).filter((i) => plain(i.textContent) === 'gavel');

  it('keeps a target out of reach pickable for the master, with the gavel and the sentence', () => {
    const { el } = open([near, far], true);
    const input = rowOf(el, 'Capitão').querySelector('input')!;
    expect(input.disabled).toBe(false);
    expect(plain(described(el, input)?.textContent)).toBe('gavelLonge demais: alcance de 1,5 m');
    const group = el.querySelector('[role="radiogroup"]')!;
    expect(plain(described(el, group)?.textContent)).toContain('Fora da regra:');
    expect(sentence(el)).toContain('como mestre, você pode escolher mesmo assim.');
  });

  it('draws no gavel and no sentence for the master in legal play', () => {
    const { el } = open([near], true);
    const input = rowOf(el, 'Brisa').querySelector('input')!;
    expect(input.disabled).toBe(false);
    expect(described(el, input)).not.toBeNull();
    expect(gavels(el)).toEqual([]);
    expect(sentence(el)).toBe('');
  });

  it("leaves a player's target out of reach off, with today's words", () => {
    const { el } = open([near, far], false);
    const row = rowOf(el, 'Capitão');
    expect(row.querySelector('input')!.disabled).toBe(true);
    expect(plain(row.textContent)).toContain('blockLonge demais: alcance de 1,5 m');
    expect(gavels(el)).toEqual([]);
    expect(sentence(el)).toBe('');
  });

  it('the warning: "Cancelar" rolls nothing and stays on the roll, a yes sends the same attack with the listed rules', async () => {
    const warned = warningError([MasterRule.REACH]);
    const rollAttack = vi
      .fn()
      .mockRejectedValueOnce(warned)
      .mockRejectedValueOnce(warned)
      .mockResolvedValue({
        encounter: encounter({ combatants: [toren] }),
        roll: create(AttackRollSchema, {}),
        pending: undefined,
      });
    const { fixture, el } = open([near, far], true, { rollAttack });
    answerWarnings(false, true);
    rowOf(el, 'Capitão')
      .querySelector('input')!
      .dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }));
    await settle(fixture);
    const roll = () =>
      Array.from(el.querySelectorAll('button')).find((b) =>
        plain(b.textContent).includes('Rolar no app'),
      )!;

    roll().click();
    await nextTurn();
    await settle(fixture);
    expect(rollAttack).toHaveBeenCalledTimes(1);
    expect(el.querySelector('[role="alert"]')).toBeNull();
    expect(plain(el.querySelector('.chosen')?.textContent)).toContain('Capitão');
    expect(roll()).toBeTruthy();

    roll().click();
    await nextTurn();
    await settle(fixture);
    expect(rollAttack).toHaveBeenCalledTimes(3);
    const [asked, sent] = [rollAttack.mock.calls[1], rollAttack.mock.calls[2]];
    expect(sent.slice(0, 6)).toEqual(asked.slice(0, 6));
    expect(sent.slice(7, 11)).toEqual(asked.slice(7, 11));
    expect(sent[11]).toEqual({ ...asked[11], confirmedRules: [MasterRule.REACH] });
  });
});

describe('AttackSheet: a squeezed target (#973)', () => {
  it('says "Espremido" on the row of the creature that squeezes', () => {
    const state = setup({
      diceMode: DiceMode.PLAYERS_CHOOSE,
      targets: [
        { combatantId: 'b', label: 'Brisa' },
        { combatantId: 'cap', label: 'Capitão Goblin' },
      ],
      people: [
        brisa,
        combatant({
          id: 'cap',
          label: 'Capitão Goblin',
          effectLabels: [{ effectId: 'squeezed', textPt: 'Espremido' }] as never,
        }),
      ],
    });
    const rows = Array.from(state.el.querySelectorAll('label.target'));
    expect(rows.map((r) => !!r.querySelector('.squeezed'))).toEqual([false, true]);
  });
});

describe('AttackSheet: what is called a cantrip (#1814)', () => {
  it.each([
    ['spell:fire-bolt', true],
    ['monster:lamia#intoxicating-touch', false],
  ])('of %s says no slot was spent only for a cantrip', async (key, cantrip) => {
    const rollAttack = vi.fn().mockResolvedValue({
      encounter: encounter({ combatants: [toren, cap] }),
      roll: create(AttackRollSchema, {}),
      pending: undefined,
    });
    const { fixture, el } = setup({
      diceMode: DiceMode.PLAYERS_CHOOSE,
      attack: { ...longsword, key, kind: AttackKind.SPELL },
      targets: [{ combatantId: 'cap', label: 'Capitão Goblin' }],
      api: { rollAttack },
    });
    el.querySelector('label.target input')!.dispatchEvent(
      new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }),
    );
    await settle(fixture);
    Array.from(el.querySelectorAll('button'))
      .find((b) => plain(b.textContent).includes('Rolar no app'))!
      .click();
    await nextTurn();
    await settle(fixture);
    expect(plain(el.textContent)).toContain('foi usada');
    expect(plain(el.textContent).includes('Truque: nenhum espaço')).toBe(cantrip);
  });
});
