import { TestBed } from '@angular/core/testing';

import { CombatantKind, PendingDamageStatus } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { DamageStepKind } from '../../../../../gen/meurpg/play/v1/combat_rolls_pb';
import { CombatClient } from '../../../../core/combat/combat-client';
import { CombatState } from '../../../../core/combat/combat-state';
import { combatant, encounter } from '../../../../core/combat/combat-testing';
import { PendingDamages } from './pending-damages';
import { fakeCombatClient } from '../../../../core/combat/combat-client-testing';

describe('PendingDamages: the parts of a rolled damage and its resistance steps', () => {
  const pending = {
    id: 'p1',
    attackerId: 'cap',
    targetId: 'tie',
    status: PendingDamageStatus.ROLLED,
    diceCount: 1,
    diceSides: 8,
    bonus: 3,
    damageTypePt: 'fogo',
    amount: 10,
    amountAfterSteps: 5,
    roll: { diceCount: 1, diceSides: 8, faces: [7], modifier: 3, total: 10 },
    parts: [
      { key: 'weapon', labelPt: 'Espada', choosable: false },
      { key: 'sneak-attack', labelPt: 'Ataque Furtivo', choosable: true },
    ],
    partRolls: [
      {
        partKey: 'weapon',
        labelPt: 'Espada',
        diceCount: 1,
        diceSides: 8,
        faces: [7],
        flat: 3,
        sum: 7,
        counted: true,
        rerolled: [],
      },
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
    steps: [
      {
        kind: DamageStepKind.RESISTANCE,
        sourceKeys: ['race:tiefling'],
        labelPt: 'Resistência a fogo (tiefling)',
        before: 10,
        after: 5,
        ignored: false,
      },
    ],
  } as never;
  const enc = encounter({
    combatants: [
      combatant({ id: 'cap', label: 'Capitão Goblin' }),
      combatant({ id: 'tie', label: 'Kai', kind: CombatantKind.PLAYER }),
    ],
  } as never);
  const api = {
    removeDamagePart: vi.fn(),
    applyDamage: vi.fn(),
  };

  function setup() {
    TestBed.configureTestingModule({
      providers: [{ provide: CombatClient, useValue: fakeCombatClient(api) }],
    });
    const fixture = TestBed.createComponent(PendingDamages);
    fixture.componentRef.setInput('pendings', [pending]);
    fixture.componentRef.setInput('encounter', enc);
    fixture.componentRef.setInput('campaignId', 'camp');
    fixture.componentRef.setInput('state', new CombatState());
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    const plain = () => el.textContent!.replace(/\s+/g, ' ');
    const button = (name: string) =>
      Array.from(el.querySelectorAll('button')).find((b) => b.textContent?.includes(name))!;
    return { fixture, el, plain, button };
  }

  it('shows a row for each part and the resistance step, and applies the damage after it', () => {
    const { el, plain, button } = setup();
    expect(el.querySelectorAll('ul.rows > li')).toHaveLength(2);
    expect(plain()).toContain('Resistência a fogo (tiefling): 10 → 5');
    expect(button('Aplicar 5 de dano')).toBeTruthy();
  });

  it('offers "Tirar" only on the extra, asks how far the damage falls and sends the reason', async () => {
    api.removeDamagePart.mockResolvedValue({ encounter: enc, pending, cast: [] });
    const { fixture, el, plain, button } = setup();
    expect(el.querySelectorAll('.take')).toHaveLength(1);
    button('Tirar').click();
    fixture.detectChanges();
    expect(plain()).toContain('Tirar o Ataque Furtivo? O dano cai de 10 para 6.');
    const field = el.querySelector<HTMLInputElement>('.ask__field')!;
    field.value = 'a mesa não usa';
    field.dispatchEvent(new Event('input'));
    fixture.detectChanges();
    el.querySelector('.ask form, form.ask')!.dispatchEvent(new Event('submit'));
    await fixture.whenStable();
    expect(api.removeDamagePart).toHaveBeenCalledWith(
      'camp',
      expect.any(String),
      'p1',
      'sneak-attack',
      'a mesa não usa',
      expect.any(String),
    );
  });

  it('sends the sources of the resistances the master chose to ignore when it applies', async () => {
    api.applyDamage.mockResolvedValue({ encounter: enc, pending, cast: [] });
    const { fixture, el, button } = setup();
    el.querySelector<HTMLInputElement>('.step__toggle input')!.click();
    fixture.detectChanges();
    button('Aplicar 10 de dano').click();
    await fixture.whenStable();
    expect(api.applyDamage).toHaveBeenCalledWith(
      'camp',
      expect.any(String),
      'p1',
      undefined,
      expect.any(String),
      ['race:tiefling'],
    );
  });
});

describe('PendingDamages: a typed damage with more than one dice part', () => {
  function setup(rollDamage = vi.fn()) {
    TestBed.configureTestingModule({
      providers: [{ provide: CombatClient, useValue: fakeCombatClient({ rollDamage }) }],
    });
    const fixture = TestBed.createComponent(PendingDamages);
    fixture.componentRef.setInput('pendings', [
      {
        id: 'p1',
        attackerId: 'cap',
        targetId: 'tie',
        status: PendingDamageStatus.AWAITING_ROLL,
        diceCount: 2,
        diceSides: 6,
        bonus: 1,
        damageTypePt: 'fogo',
        parts: [
          {
            key: 'weapon',
            labelPt: 'Raio Ardente',
            diceCount: 2,
            diceSides: 6,
            flat: 1,
            damageTypeKey: 'damage-type:fire',
            damageTypePt: 'fogo',
            slotOptions: [],
          },
          {
            key: 'cast-die:x',
            labelPt: 'Foco Ardente',
            diceCount: 1,
            diceSides: 8,
            flat: 0,
            damageTypeKey: 'damage-type:fire',
            damageTypePt: 'fogo',
            slotOptions: [],
          },
        ],
        partRolls: [],
        steps: [],
      } as never,
    ]);
    fixture.componentRef.setInput(
      'encounter',
      encounter({
        combatants: [
          combatant({ id: 'cap', label: 'Capitão Goblin' }),
          combatant({ id: 'tie', label: 'Kai', kind: CombatantKind.PLAYER }),
        ],
      } as never),
    );
    fixture.componentRef.setInput('campaignId', 'camp');
    fixture.componentRef.setInput('state', new CombatState());
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    const type = () => {
      (fixture.componentInstance as unknown as { typing: { set(v: boolean): void } }).typing.set(
        true,
      );
      fixture.detectChanges();
    };
    return { fixture, el, type };
  }

  it('has no filled button: "Próximo turno" owns it', () => {
    const { fixture, el, type } = setup();
    const filled = () =>
      [...el.querySelectorAll('app-multi-roll .mat-mdc-unelevated-button')]
        .filter((b) => !b.matches('.pick__main--quiet, .pick__main--off'))
        .map((b) => b.textContent?.trim());
    expect(el.querySelectorAll('app-multi-roll button')).toHaveLength(2);
    expect(filled()).toEqual([]);
    type();
    for (const field of el.querySelectorAll<HTMLInputElement>('app-multi-roll input')) {
      field.value = '5';
      field.dispatchEvent(new Event('input'));
    }
    fixture.detectChanges();
    expect(filled()).toEqual([]);
  });

  it('draws one field for each part and sends the sums as typed_parts', async () => {
    const rollDamage = vi.fn().mockRejectedValue(new Error('lost'));
    const { fixture, el, type } = setup(rollDamage);
    type();
    const fields = el.querySelectorAll<HTMLInputElement>('app-multi-roll input');
    expect(fields).toHaveLength(2);
    fields[0].value = '7';
    fields[0].dispatchEvent(new Event('input'));
    fields[1].value = '5';
    fields[1].dispatchEvent(new Event('input'));
    fixture.detectChanges();
    el.querySelector('app-multi-roll form')!.dispatchEvent(new Event('submit'));
    await fixture.whenStable();
    expect(rollDamage).toHaveBeenCalledWith(
      'camp',
      expect.any(String),
      'p1',
      { parts: true },
      expect.any(String),
      {
        typedParts: [
          { damageType: 'damage-type:fire', sum: 7 },
          { partKey: 'cast-die:x', sum: 5 },
        ],
      },
    );
  });
});
