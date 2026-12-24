import { TestBed } from '@angular/core/testing';

import { CombatantKind, CombatantState } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { combatant, encounter } from '../../../../core/combat/combat-testing';
import { OrderColumn } from './order-column';

describe('OrderColumn', () => {
  it("numbers the order, marks the turn and says a word for each, never an NPC's numbers", () => {
    const fixture = TestBed.createComponent(OrderColumn);
    fixture.componentRef.setInput(
      'encounter',
      encounter({
        currentCombatantId: 'pen',
        combatants: [
          combatant({ id: 'brisa', label: 'Brisa', kind: CombatantKind.PLAYER, initiative: 10 }),
          combatant({ id: 'cap', label: 'Capitão Goblin', state: CombatantState.HURT }),
          combatant({
            id: 'pen',
            label: 'Pensantus',
            kind: CombatantKind.PLAYER,
            initiative: 10,
            mine: true,
          }),
          combatant({
            id: 'g1',
            label: 'Goblin 1',
            defeated: true,
            state: CombatantState.DEFEATED,
          }),
        ],
      }),
    );
    fixture.detectChanges();
    const rows = Array.from((fixture.nativeElement as HTMLElement).querySelectorAll('.row'), (r) =>
      r.textContent?.replace(/\s+/g, ' ').trim(),
    );
    expect(rows).toHaveLength(4);
    expect(rows[0]).toMatch(/^1 .*Brisa Jogador$/);
    expect(rows[1]).toMatch(/Capitão Goblin Ferido$/);
    expect(rows[2]).toMatch(/Pensantus VezVocê$/);
    expect(rows[3]).toMatch(/^4.*Goblin 1 .*Derrotado$/);
    expect(
      (fixture.nativeElement as HTMLElement).querySelector('.row--turn')?.textContent,
    ).toContain('Pensantus');
  });

  it("says the person's own hit points in numbers and everyone else's in words (RN-20)", () => {
    const fixture = TestBed.createComponent(OrderColumn);
    fixture.componentRef.setInput(
      'encounter',
      encounter({
        currentCombatantId: 'pen',
        combatants: [
          combatant({
            id: 'pen',
            label: 'Pensantus',
            kind: CombatantKind.PLAYER,
            initiative: 10,
            mine: true,
            hitPointsCurrent: 23,
            hitPointsMax: 23,
          }),
          combatant({ id: 'cap', label: 'Capitão Goblin', state: CombatantState.HURT }),
        ],
      }),
    );
    fixture.detectChanges();
    const rows = Array.from((fixture.nativeElement as HTMLElement).querySelectorAll('.row'), (r) =>
      r.textContent?.replace(/\s+/g, ' ').trim(),
    );
    expect(rows[0]).toMatch(/Pensantus VezVocê · 23 de 23 PV$/);
    expect(rows[1]).toMatch(/Capitão Goblin Ferido$/);
    expect(rows[1]).not.toMatch(/PV|\d+ de \d+/);
  });

  it("takes the person's numbers from its vitals when the combatant carries none", () => {
    const fixture = TestBed.createComponent(OrderColumn);
    fixture.componentRef.setInput(
      'encounter',
      encounter({
        currentCombatantId: 'pen',
        combatants: [
          combatant({
            id: 'pen',
            label: 'Pensantus',
            kind: CombatantKind.PLAYER,
            initiative: 10,
            mine: true,
          }),
        ],
      }),
    );
    fixture.componentRef.setInput('hitPoints', { current: 19, max: 23 });
    fixture.detectChanges();
    expect((fixture.nativeElement as HTMLElement).querySelector('.row')?.textContent).toContain(
      'Você · 19 de 23 PV',
    );
  });

  it('says a creature of another player with only its owner and a state word, and the concentration to everyone', () => {
    const fixture = TestBed.createComponent(OrderColumn);
    fixture.componentRef.setInput(
      'encounter',
      encounter({
        currentCombatantId: 'tor',
        combatants: [
          combatant({
            id: 'sal',
            label: 'Sálvia',
            kind: CombatantKind.PLAYER,
            initiative: 10,
            characterId: 'sc',
            concentrating: true,
            concentrationSpell: 'spell:conjure-animals',
            concentrationSpellNamePt: 'Conjurar Animais',
          }),
          combatant({
            id: 'w1',
            label: 'Lobo atroz 1',
            kind: CombatantKind.CREATURE,
            initiative: 10,
            characterId: '',
            ownerCharacterId: 'sc',
            state: CombatantState.HURT,
          }),
          combatant({
            id: 'tor',
            label: 'Toren',
            kind: CombatantKind.PLAYER,
            initiative: 10,
            mine: true,
          }),
        ],
      }),
    );
    fixture.detectChanges();
    const rows = Array.from((fixture.nativeElement as HTMLElement).querySelectorAll('.row'), (r) =>
      r.textContent?.replace(/\s+/g, ' ').trim(),
    );
    expect(rows[0]).toContain('Concentração');
    // No numbers of its hit points, armor class or actions: the owner and a word.
    expect(rows[1]).toMatch(/Lobo atroz 1 .*da Sálvia · Ferido/);
    expect(rows[1]).not.toMatch(/PV|CA|\d+ de \d+/);
  });

  it("says another player's druid is a wolf with the state word, never the beast's pool (RN-20)", () => {
    const fixture = TestBed.createComponent(OrderColumn);
    fixture.componentRef.setInput(
      'encounter',
      encounter({
        currentCombatantId: 'tor',
        combatants: [
          combatant({
            id: 'sal',
            label: 'Sálvia',
            kind: CombatantKind.PLAYER,
            initiative: 10,
            wildShapeBeastKey: 'monster:wolf',
            wildShapeBeastNamePt: 'Lobo',
          }),
          combatant({
            id: 'tor',
            label: 'Toren',
            kind: CombatantKind.PLAYER,
            initiative: 10,
            mine: true,
          }),
        ],
      }),
    );
    fixture.detectChanges();
    const rows = Array.from((fixture.nativeElement as HTMLElement).querySelectorAll('.row'), (r) =>
      r.textContent?.replace(/\s+/g, ' ').trim(),
    );
    expect(rows[0]).toContain('Na forma de Lobo');
    expect(rows[0]).toContain('Jogador');
    expect(rows[0]).not.toMatch(/\d+ de \d+/);
  });

  it('says "Você · 7 de 11 PV (Lobo)" for the druid in a form, once: no tag and no chip beside it (584-02)', () => {
    const fixture = TestBed.createComponent(OrderColumn);
    fixture.componentRef.setInput(
      'encounter',
      encounter({
        currentCombatantId: 'sal',
        combatants: [
          combatant({
            id: 'sal',
            label: 'Sálvia',
            kind: CombatantKind.PLAYER,
            initiative: 10,
            mine: true,
            wildShapeBeastKey: 'monster:wolf',
            wildShapeBeastNamePt: 'Lobo',
            wildShapeHitPointsCurrent: 7,
            wildShapeHitPointsMax: 11,
          }),
          combatant({
            id: 'ana',
            label: 'Ana',
            kind: CombatantKind.PLAYER,
            initiative: 10,
            wildShapeBeastKey: 'monster:wolf',
            wildShapeBeastNamePt: 'Lobo',
          }),
        ],
      }),
    );
    fixture.componentRef.setInput('hitPoints', { current: 7, max: 11 });
    fixture.detectChanges();
    const rows = Array.from((fixture.nativeElement as HTMLElement).querySelectorAll('.row'), (r) =>
      r.textContent?.replace(/\s+/g, ' ').trim(),
    );
    expect(rows[0]).toMatch(/Sálvia VezVocê · 7 de 11 PV \(Lobo\)$/);
    expect(rows[0]).not.toContain('Na forma de');
    // Another player's druid says the form by name, and no number (RN-20).
    expect(rows[1]).toContain('Na forma de Lobo');
  });

  it('says the party member without initiative is awaited, and the joiner "Falta a iniciativa"', () => {
    const fixture = TestBed.createComponent(OrderColumn);
    fixture.componentRef.setInput(
      'encounter',
      encounter({
        currentCombatantId: 'g',
        combatants: [
          combatant({ id: 'g', label: 'Goblin 2', initiative: 19 }),
          combatant({ id: 'a', label: 'Brisa', kind: CombatantKind.PLAYER }),
          combatant({ id: 'm', label: 'Brom', kind: CombatantKind.PLAYER, mine: true }),
        ],
      }),
    );
    fixture.detectChanges();
    const words = Array.from(
      (fixture.nativeElement as HTMLElement).querySelectorAll('.row__word'),
      (w) => w.textContent?.replace(/\s+/g, ' ').trim(),
    );
    expect(words.slice(1)).toEqual(['Esperando a iniciativa', 'Você · Falta a iniciativa']);
  });

  it('says nothing different for an NPC with no number, which is only masked', () => {
    const fixture = TestBed.createComponent(OrderColumn);
    fixture.componentRef.setInput(
      'encounter',
      encounter({
        currentCombatantId: 'g',
        combatants: [combatant({ id: 'g', label: 'Goblin 2', state: CombatantState.UNHURT })],
      }),
    );
    fixture.detectChanges();
    const row = (fixture.nativeElement as HTMLElement).querySelector('.row__word');
    expect(row?.textContent?.trim()).toBe('Ileso');
  });
});
