import { create } from '@bufbuild/protobuf';
import { TestBed } from '@angular/core/testing';

import { CombatantSchema } from '../../../../../gen/meurpg/play/v1/combat_pb';
import {
  ContestAttackOptionKind,
  ContestAttackOptionSchema,
} from '../../../../../gen/meurpg/play/v1/contest_types_pb';
import {
  ActionEconomy,
  ActionOptionSchema,
  AttackKind,
  AttackOptionSchema,
  DisabledReasonCode,
  SpellOptionSchema,
  TurnOptionsSchema,
} from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { ActionGroups } from './action-groups';

const text = (n: Element | null | undefined) => (n?.textContent ?? '').replace(/\s+/g, ' ').trim();
const spent = { enabled: false, reason: { code: DisabledReasonCode.ACTION_USED } };

function mount(master: boolean, off: boolean) {
  const state = off ? spent : { enabled: true };
  const fixture = TestBed.createComponent(ActionGroups);
  const ref = fixture.componentRef;
  ref.setInput(
    'options',
    create(TurnOptionsSchema, {
      attacks: [
        create(AttackOptionSchema, {
          ...state,
          attack: {
            key: 'attack:longsword',
            name: 'Longsword',
            namePt: 'Espada longa',
            kind: AttackKind.WEAPON,
            damage: '1d8',
          },
        }),
      ],
      spells: [
        create(SpellOptionSchema, {
          ...state,
          spell: { key: 'spell:bane', name: 'Bane', namePt: 'Perdição', level: 1 },
          economy: ActionEconomy.ACTION,
          slots: [{ level: 1, free: 1 }],
        }),
      ],
      standardActions: [
        create(ActionOptionSchema, {
          ...state,
          action: { key: 'action:dash', namePt: 'Disparada' },
        }),
      ],
    }),
  );
  ref.setInput('own', create(CombatantSchema, { label: 'Brisa', actionUsed: off }));
  ref.setInput('master', master);
  ref.setInput('contest', {
    grappled: true,
    canEscape: !off,
    escapeReason: off ? { code: DisabledReasonCode.ACTION_USED } : undefined,
    hideActions: [],
  });
  ref.setInput('contestAttacks', [
    create(ContestAttackOptionSchema, {
      ...state,
      kind: ContestAttackOptionKind.GRAPPLE,
      replacesAttack: true,
    }),
  ]);
  const pressed: string[] = [];
  const c = fixture.componentInstance;
  c.attack.subscribe(() => pressed.push('attack'));
  c.cast.subscribe(() => pressed.push('spell'));
  c.contestAttack.subscribe(() => pressed.push('contest'));
  c.action.subscribe(() => pressed.push('standard'));
  c.escape.subscribe(() => pressed.push('escape'));
  fixture.detectChanges();
  const el = fixture.nativeElement as HTMLElement;
  // With the action spent its rows wait behind the "Ação · Usada" lines.
  for (const fold of el.querySelectorAll<HTMLButtonElement>('.mr-fold__button')) {
    fold.click();
  }
  fixture.detectChanges();
  const row = (name: string) =>
    Array.from(el.querySelectorAll('app-action-row')).find(
      (r) => text(r.querySelector('.row__name')) === name,
    )!;
  const buttons = () => [
    row('Espada longa').querySelector('button')!,
    row('Perdição').querySelector('button')!,
    row('Agarrar').querySelector('button')!,
    row('Escapar').querySelector('button')!,
    Array.from(el.querySelectorAll<HTMLButtonElement>('.std__btn')).find(
      (b) => text(b) === 'Disparada',
    )!,
  ];
  const described = (n: Element) =>
    (n.getAttribute('aria-describedby') ?? '')
      .split(' ')
      .filter(Boolean)
      .map((id) => el.querySelector(`[id="${id}"]`));
  const gavels = () =>
    Array.from(el.querySelectorAll('mat-icon')).filter((i) => text(i) === 'gavel');
  const setContest = (over: object) => {
    ref.setInput('contest', { grappled: true, hideActions: [], ...over });
    fixture.detectChanges();
  };
  return { el, buttons, described, gavels, pressed, setContest };
}

describe('ActionGroups: the master acting with the action spent', () => {
  it('keeps the attack, spell, grapple, escape and standard rows on, with the gavel and the reason', () => {
    const { buttons, described, pressed } = mount(true, true);
    for (const button of buttons()) {
      expect(button.getAttribute('aria-disabled')).not.toBe('true');
      expect(button.disabled).toBe(false);
      const why = described(button);
      expect(why.length).toBeGreaterThan(0);
      expect(why).not.toContain(null);
      expect(why.map(text).join(' ')).toContain('gavelAção já usada');
      button.click();
    }
    expect(pressed).toEqual(['attack', 'spell', 'contest', 'escape', 'standard']);
  });

  it('keeps "Escapar" off for the master when the reason is not the economy of the turn', () => {
    const { el, pressed, setContest } = mount(true, false);
    setContest({ canEscape: false, escapeReason: { code: DisabledReasonCode.INCAPACITATED } });
    const escape = Array.from(el.querySelectorAll('app-action-row')).find(
      (r) => text(r.querySelector('.row__name')) === 'Escapar',
    )!;
    const button = escape.querySelector('button')!;
    expect(button.getAttribute('aria-disabled')).toBe('true');
    button.click();
    expect(pressed).toEqual([]);
    expect(text(escape)).not.toContain('gavel');
  });

  it('draws no gavel and no reason while the action is free', () => {
    const { el, buttons, gavels } = mount(true, false);
    for (const button of buttons()) {
      expect(button.getAttribute('aria-disabled')).not.toBe('true');
    }
    expect(gavels()).toEqual([]);
    expect(text(el)).not.toContain('Ação já usada');
  });

  it("turns a player's rows off, with the reason and no gavel", () => {
    const { buttons, described, gavels, pressed } = mount(false, true);
    for (const button of buttons()) {
      expect(button.getAttribute('aria-disabled')).toBe('true');
      expect(described(button).map(text).join(' ')).toContain('blockAção já usada');
      button.click();
    }
    expect(pressed).toEqual([]);
    expect(gavels()).toEqual([]);
  });
});
