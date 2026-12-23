import { type ComponentFixture, TestBed } from '@angular/core/testing';

import { CombatantKind } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { ActionEconomy, DisabledReasonCode } from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { CombatClient } from '../../../../core/combat/combat-client';
import { fakeCombatClient } from '../../../../core/combat/combat-client-testing';
import type { CombatState } from '../../../../core/combat/combat-state';
import { combatant, encounter } from '../../../../core/combat/combat-testing';
import { NpcCard } from './npc-card';
import { cantripAttack, off, slot, spell, turnOptions } from './npc-spells-testing';

const caster = (over: object = {}) => combatant({ id: 'f', label: 'Fanático', ...over });
const cast = () =>
  turnOptions(
    [
      spell('spell:light', 'Luz', 0),
      spell('spell:command', 'Comando', 1),
      spell('spell:spiritual-weapon', 'Arma Espiritual', 2, {
        economy: ActionEconomy.BONUS_ACTION,
      }),
      spell('spell:hold-person', 'Imobilizar Pessoa', 2, { concentration: true }),
    ],
    [cantripAttack('spell:fire-bolt', 'Raio de Fogo')],
    [slot(1, 2, 4), slot(2, 3, 3)],
  );

function render(options: unknown, subject = caster(), encounterId = 'e1') {
  const fixture = TestBed.createComponent(NpcCard);
  fixture.componentRef.setInput('campaignId', 'c');
  fixture.componentRef.setInput('encounter', encounter({ id: encounterId, combatants: [subject] }));
  fixture.componentRef.setInput('subject', subject);
  fixture.componentRef.setInput('state', {
    apply: vi.fn(),
    removals: () => [],
    saves: () => [],
  } as unknown as CombatState);
  fixture.componentRef.setInput('options', options);
  fixture.detectChanges();
  return fixture;
}

const el = (f: ComponentFixture<NpcCard>) => f.nativeElement as HTMLElement;
const text = (e: Element | null) => (e?.textContent ?? '').replace(/\s+/g, ' ').trim();
const tab = (f: ComponentFixture<NpcCard>, name: string) =>
  [...el(f).querySelectorAll<HTMLButtonElement>('[role="tab"]')].find((b) =>
    text(b).includes(name),
  )!;
const level = (f: ComponentFixture<NpcCard>, label: string) =>
  [...el(f).querySelectorAll<HTMLButtonElement>('app-npc-spells button[aria-expanded]')].find((b) =>
    b.getAttribute('aria-label')?.startsWith(label),
  )!;
const row = (f: ComponentFixture<NpcCard>, name: string) =>
  [...el(f).querySelectorAll<HTMLButtonElement>('app-npc-spells .sp')].find((b) =>
    b.getAttribute('aria-label')?.startsWith(`Conjurar ${name}`),
  )!;
const click = (f: ComponentFixture<NpcCard>, b: HTMLElement) => {
  b.click();
  f.detectChanges();
};

beforeEach(() => {
  TestBed.configureTestingModule({
    providers: [{ provide: CombatClient, useValue: fakeCombatClient({}) }],
  });
});

describe('NpcCard: the two tabs', () => {
  it('has them only when the options hold a spell', () => {
    const plain = render(turnOptions([], [cantripAttack('spell:fire-bolt', 'Raio de Fogo')]));
    expect(el(plain).querySelector('[role="tablist"]')).toBeNull();
    expect(el(plain).querySelector('app-npc-spells')).toBeNull();

    const f = render(cast());
    expect(text(tab(f, 'Ataques e ações'))).toContain('Ataques e ações');
    expect(tab(f, 'Magias').getAttribute('aria-label')).toBe('Magias 4, 4 magias');
    expect(tab(f, 'Ataques').getAttribute('aria-selected')).toBe('true');
  });

  it("shows none on a player's turn, spells or not", () => {
    const f = render(cast(), caster({ kind: CombatantKind.PLAYER }));
    expect(el(f).querySelector('[role="tablist"]')).toBeNull();
    expect(el(f).querySelector('app-npc-spells')).toBeNull();
    expect(el(f).querySelector('.conc')).toBeNull();
  });

  it('keeps both panels mounted and remembers the tab and the open levels for each combatant and combat', () => {
    const f = render(cast());
    expect(el(f).querySelectorAll('[role="tabpanel"]')).toHaveLength(2);
    click(f, tab(f, 'Magias'));
    click(f, level(f, '2º nível'));
    f.destroy();

    const again = render(cast());
    expect(tab(again, 'Magias').getAttribute('aria-selected')).toBe('true');
    expect(level(again, '2º nível').getAttribute('aria-expanded')).toBe('true');
    expect(level(again, '1º nível').getAttribute('aria-expanded')).toBe('false');
    again.destroy();

    const other = render(cast(), caster({ id: 'g' }));
    expect(tab(other, 'Ataques').getAttribute('aria-selected')).toBe('true');
    other.destroy();
    const fight = render(cast(), caster(), 'e2');
    expect(tab(fight, 'Ataques').getAttribute('aria-selected')).toBe('true');
  });

  it('starts the only group open', () => {
    const f = render(turnOptions([spell('spell:command', 'Comando', 1)]));
    expect(level(f, '1º nível').getAttribute('aria-expanded')).toBe('true');
  });

  it('says the concentration under the chips, on both tabs, and nothing without one', () => {
    const f = render(cast(), caster({ concentrationSpellNamePt: 'Escudo da Fé' }));
    expect(text(el(f).querySelector('.conc'))).toContain('Concentração: Escudo da Fé');
    expect(el(f).querySelector('.conc')!.closest('[role="tabpanel"]')).toBeNull();
    expect(render(cast()).nativeElement.querySelector('.conc')).toBeNull();
  });

  it('says "Truque" first in the detail of an attack cantrip', () => {
    const f = render(cast());
    expect(text(el(f).querySelector('.atk__detail'))).toMatch(/^Truque · 4d10 de fogo/);
  });

  it('has no "Magias de área" any more', () => {
    expect(text(el(render(cast())))).not.toContain('Magias de área');
  });
});

describe('NpcCard: a row of a spell', () => {
  it('hands the cast reference to the page', () => {
    const f = render(cast());
    const sent: string[] = [];
    f.componentInstance.castSpell.subscribe((r) => sent.push(r));
    click(f, level(f, '2º nível'));
    click(f, row(f, 'Imobilizar Pessoa'));
    expect(sent).toEqual(['spell:hold-person']);
  });

  it('sends nothing from a row that is off, which keeps its focus stop', () => {
    const f = render(
      turnOptions([spell('spell:light', 'Luz', 0, off(DisabledReasonCode.SURPRISED))]),
    );
    const sent: string[] = [];
    f.componentInstance.castSpell.subscribe((r) => sent.push(r));
    const b = row(f, 'Luz');
    click(f, b);
    expect(sent).toEqual([]);
    expect(b.getAttribute('aria-disabled')).toBe('true');
    expect(b.disabled).toBe(false);
    expect(
      el(f).querySelector(`[id="${b.getAttribute('aria-describedby')}"]`)?.textContent,
    ).toContain('Surpresa');
  });

  it('gives the focus back to the row, else its level, else the "Magias" tab', () => {
    const f = render(cast());
    document.body.appendChild(el(f));
    click(f, tab(f, 'Magias'));
    click(f, level(f, '2º nível'));
    click(f, row(f, 'Imobilizar Pessoa'));

    f.componentInstance.focusSpell('spell:hold-person');
    expect(document.activeElement).toBe(row(f, 'Imobilizar Pessoa'));

    click(f, level(f, '2º nível'));
    f.componentInstance.focusSpell('spell:hold-person');
    expect(document.activeElement).toBe(level(f, '2º nível'));

    f.componentRef.setInput('options', turnOptions([spell('spell:light', 'Luz', 0)]));
    f.detectChanges();
    f.componentInstance.focusSpell('spell:hold-person');
    expect(document.activeElement).toBe(tab(f, 'Magias'));
    el(f).remove();
  });
});
