// The "Morte instantânea" mark on the master's damage card, one test for each state of the board.
import { TestBed } from '@angular/core/testing';

import { CombatantKind, PendingDamageStatus } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { DamageStepKind } from '../../../../../gen/meurpg/play/v1/combat_rolls_pb';
import { CombatClient } from '../../../../core/combat/combat-client';
import { fakeCombatClient } from '../../../../core/combat/combat-client-testing';
import { CombatState } from '../../../../core/combat/combat-state';
import { combatant, encounter, reactionWindow } from '../../../../core/combat/combat-testing';
import { totalOf } from './pending-damage-card';
import { PendingDamages } from './pending-damages';

const flat = (n: Element | null | undefined) => (n?.textContent ?? '').replace(/\s+/g, ' ').trim();

describe('PendingDamages: "Morte instantânea" (RN-03)', () => {
  const rolled = (over: Record<string, unknown> = {}) =>
    ({
      id: 'p1',
      attackerId: 'wig',
      targetId: 'bri',
      status: PendingDamageStatus.ROLLED,
      diceCount: 2,
      diceSides: 10,
      bonus: 2,
      amount: 20,
      // 15 maximum and 4 current: 19 kills outright.
      instantDeath: { fromAmount: 19, hitPointsMax: 15 },
      ...over,
    }) as never;

  function setup(pending = rolled(), hp = 4, api: unknown = {}) {
    TestBed.configureTestingModule({
      providers: [{ provide: CombatClient, useValue: fakeCombatClient(api as never) }],
    });
    const fixture = TestBed.createComponent(PendingDamages);
    const enc = encounter({
      combatants: [
        combatant({ id: 'wig', label: 'Wight' }),
        combatant({
          id: 'bri',
          label: 'Brisa',
          kind: CombatantKind.PLAYER,
          hitPointsCurrent: hp,
          hitPointsMax: 15,
        }),
      ],
    });
    fixture.componentRef.setInput('pendings', [pending]);
    fixture.componentRef.setInput('encounter', enc);
    fixture.componentRef.setInput('campaignId', 'camp');
    fixture.componentRef.setInput('state', new CombatState());
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    const region = () => el.querySelector('app-instant-death-mark')!;
    const click = (text: string) => {
      [...el.querySelectorAll('button')].find((b) => flat(b) === text)!.click();
      fixture.detectChanges();
    };
    const type = (text: string) => {
      const field = el.querySelector<HTMLInputElement>('.other__field input')!;
      field.value = text;
      field.dispatchEvent(new Event('input'));
      fixture.detectChanges();
    };
    return { fixture, el, region, click, type, enc };
  }

  it('says what is left over and what applying does, between the hit points line and the buttons', () => {
    const { el, region } = setup();
    expect(region().getAttribute('role')).toBe('status');
    expect(flat(region())).toContain('Morte instantânea: sobram 16 de dano, o máximo é 15 PV.');
    expect(flat(region())).toContain(
      'Ao aplicar, Brisa fica a 0 PV com três falhas, e você decide a morte.',
    );
    expect(region().querySelector('mat-icon')?.textContent?.trim()).toBe('skull');
    const children = [...el.querySelector('.dmg')!.children];
    const at = children.indexOf(region());
    expect(at).toBeGreaterThan(children.indexOf(el.querySelector('.dmg__line')!));
    expect(at).toBeLessThan(children.indexOf(el.querySelector('.dmg__buttons')!));
  });

  it('says the same for a character already at 0 hit points, without the drop to 0', () => {
    const { region } = setup(
      rolled({ amount: 16, instantDeath: { fromAmount: 15, hitPointsMax: 15 } }),
      0,
    );
    expect(flat(region())).toContain('sobram 16 de dano, o máximo é 15 PV.');
    expect(flat(region())).toContain(
      'Ao aplicar, Brisa fica com três falhas, e você decide a morte.',
    );
  });

  it('is an empty region that takes no room on a common damage', () => {
    const { region } = setup(rolled({ amount: 7 }));
    expect(flat(region())).toBe('');
    expect(region().classList).toContain('mr-visually-hidden');
  });

  it('has no mark for a target the server sends none for (an NPC), however big the damage', () => {
    const { region, click, type } = setup(rolled({ instantDeath: undefined }));
    expect(flat(region())).toBe('');
    click('Aplicar outro valor');
    type('1');
    expect(flat(region())).toBe('');
  });

  it('has no mark and no region while the sum of a damage type is awaited', () => {
    const { region } = setup(
      rolled({
        status: PendingDamageStatus.AWAITING_GROUP_SUM,
        parts: [],
        partRolls: [],
        instantDeath: undefined,
      }),
    );
    expect(region()).toBeNull();
  });

  it('takes the mark away for a lowered amount, and says so to a screen reader in the same region', () => {
    const { region, click, type } = setup();
    const before = region();
    click('Aplicar outro valor');
    type('10');
    expect(region()).toBe(before);
    expect(flat(region())).toBe('Com 10 de dano não há morte instantânea.');
    expect(region().classList).toContain('mr-visually-hidden');
    click('Voltar');
    expect(region()).toBe(before);
    expect(flat(region())).toContain('sobram 16 de dano');
  });

  it('keeps the mark, with the new sum, for a typed amount that still reaches the maximum', () => {
    const { el, region, click, type } = setup();
    click('Aplicar outro valor');
    type('19');
    expect(flat(region())).toContain('sobram 15 de dano, o máximo é 15 PV.');
    const children = [...el.querySelector('.dmg')!.children];
    expect(children.indexOf(region())).toBeGreaterThan(
      children.indexOf(el.querySelector('.other__field')!),
    );
    expect(children.indexOf(region())).toBeLessThan(
      children.indexOf(el.querySelector('.dmg__buttons')!),
    );
  });

  it('says nothing for an empty or invalid field', () => {
    const { region, click, type } = setup();
    click('Aplicar outro valor');
    for (const text of ['', 'abc']) {
      type(text);
      expect(flat(region())).toBe('');
    }
  });

  it('reads the damage after resistance, the one "Aplicar" applies', () => {
    const { region } = setup(rolled({ amountAfterSteps: 10 }));
    expect(flat(region())).toBe('');
  });

  const step = (kind: DamageStepKind, before: number, after: number) => ({
    kind,
    sourceKeys: ['race:x'],
    labelPt: 'Traço',
    before,
    after,
    damageTypeKey: 'damage-type:fire',
    ignored: false,
  });
  const tick = (el: HTMLElement, fixture: { detectChanges(): void }) => {
    el.querySelector<HTMLInputElement>('.step__toggle input')!.click();
    fixture.detectChanges();
  };

  it('brings the mark and the whole amount when the master ignores a resistance', () => {
    const { fixture, el, region } = setup(
      rolled({
        amount: 30,
        amountAfterSteps: 15,
        steps: [step(DamageStepKind.RESISTANCE, 30, 15)],
      }),
    );
    expect(flat(region())).toBe('');
    tick(el, fixture);
    expect(flat(region())).toContain('sobram 26 de dano');
    expect([...el.querySelectorAll('button')].map(flat)).toContain('Aplicar 30 de dano');
    expect(flat(el.querySelector('.after'))).toBe('Dano depois dos ajustes: 30');
  });

  it('carries the ignored source into the typed field and the discard question', () => {
    const { fixture, el, click } = setup(
      rolled({
        amount: 30,
        amountAfterSteps: 15,
        steps: [step(DamageStepKind.RESISTANCE, 30, 15)],
      }),
    );
    tick(el, fixture);
    click('Aplicar outro valor');
    expect(el.querySelector<HTMLInputElement>('.other__field input')!.value).toBe('30');
    click('Voltar');
    click('Não aplicar');
    expect(flat(el.querySelector('.ask__text'))).toBe('Descartar o dano de 30?');
  });

  it('says what the server applied, even when the card expected another number', async () => {
    const { fixture, el, click, enc } = setup(rolled(), 4, {
      applyDamage: async () => ({ encounter: enc, pending: { amount: 20, appliedAmount: 10 } }),
    });
    click('Aplicar 20 de dano');
    await fixture.whenStable();
    fixture.detectChanges();
    expect(flat(el.querySelector('.settled'))).toContain('Dano de 10 aplicado.');
  });

  it('counts what landed once the damage is applied', () => {
    const p = { status: PendingDamageStatus.APPLIED, amountAfterSteps: 10 };
    expect(totalOf(rolled({ ...p, appliedAmount: 20, amount: 30 }))).toBe(20);
    // The server leaves `applied_amount` out when the rolled amount is what landed.
    expect(totalOf(rolled({ ...p, amount: 30 }))).toBe(30);
  });

  it('takes the mark away when the master ignores a vulnerability', () => {
    const { fixture, el, region } = setup(
      rolled({
        amount: 10,
        amountAfterSteps: 20,
        steps: [step(DamageStepKind.VULNERABILITY, 10, 20)],
      }),
    );
    expect(flat(region())).toContain('Morte instantânea:');
    tick(el, fixture);
    expect(flat(region())).toBe('');
    expect([...el.querySelectorAll('button')].map(flat)).toContain('Aplicar 10 de dano');
  });

  it.each([
    ['at 0 hit points after the apply', { concentrationSpellNamePt: 'Teia', hitPointsCurrent: 0 }],
    ['with no spell held', { concentrationSpellNamePt: '', hitPointsCurrent: 4 }],
  ])('gives no concentration reminder %s', async (_name, over) => {
    const after = encounter({
      combatants: [combatant({ id: 'bri', label: 'Brisa', kind: CombatantKind.PLAYER, ...over })],
    });
    const { fixture, el, click } = setup(rolled(), 4, {
      applyDamage: async () => ({ encounter: after, pending: { concentrationDc: 15 } }),
    });
    click('Aplicar 20 de dano');
    await fixture.whenStable();
    fixture.detectChanges();
    expect(flat(el)).not.toContain('está concentrad');
  });

  it('reminds of the concentration save with the whole damage of the open question', async () => {
    const after = encounter({
      combatants: [
        combatant({
          id: 'bri',
          label: 'Brisa',
          kind: CombatantKind.PLAYER,
          concentrationSpellNamePt: 'Teia',
        }),
      ],
      reactionWindows: [
        reactionWindow({
          id: 'w1',
          reactorId: 'bri',
          prompt: { case: 'concentrationSave', value: { dc: 15, damageTaken: 30 } as never },
        }),
      ],
    } as never);
    const { fixture, el, click } = setup(rolled(), 4, {
      applyDamage: async () => ({ encounter: after, pending: { concentrationDc: 15 } }),
    });
    click('Aplicar 20 de dano');
    await fixture.whenStable();
    fixture.detectChanges();
    expect(flat(el)).toContain(
      'Brisa está concentrada em Teia. Teste de Constituição, 30 de dano, CD 15.',
    );
  });
});
