import { TestBed } from '@angular/core/testing';

import { DiceMode, DicePreference } from '../../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import { CombatantKind, CombatantState } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { RollMode } from '../../../../../gen/meurpg/play/v1/combat_rolls_pb';
import { combatant } from '../../../../core/combat/combat-testing';
import { DeathSaveDue, type DeathSaveRoll } from './death-save-due';

const EXHAUSTION = 'Exaustão: desvantagem em testes de resistência';

const plain = (t: string | null | undefined) => (t ?? '').replace(/\s+/g, ' ').trim();

const toren = (mode: RollMode) =>
  combatant({
    id: 't',
    label: 'Toren',
    kind: CombatantKind.PLAYER,
    state: CombatantState.DOWN,
    deathSaveDue: true,
    deathSaveMode: mode,
    deathSaveSources:
      mode === RollMode.NORMAL ? [] : ([{ effect: mode, textPt: EXHAUSTION }] as never),
  });

function setup(mode: RollMode, diceMode = DiceMode.PLAYERS_CHOOSE) {
  const fixture = TestBed.createComponent(DeathSaveDue);
  fixture.componentRef.setInput('due', [toren(mode)]);
  fixture.componentRef.setInput('diceMode', diceMode);
  fixture.componentRef.setInput('dicePreference', DicePreference.APP);
  fixture.detectChanges();
  const el = fixture.nativeElement as HTMLElement;
  const rolls: DeathSaveRoll[] = [];
  fixture.componentInstance.roll.subscribe((r) => rolls.push(r));
  const click = (name: string) => {
    Array.from(el.querySelectorAll('button'))
      .find((b) => plain(b.textContent).includes(name))!
      .click();
    fixture.detectChanges();
  };
  const fields = () => Array.from(el.querySelectorAll<HTMLInputElement>('input'));
  const type = (i: number, value: string) => {
    fields()[i].value = value;
    fields()[i].dispatchEvent(new Event('input'));
    fixture.detectChanges();
  };
  const rule = () => plain(el.querySelector('.due__rule')?.textContent);
  return { el, click, fields, type, rolls, rule };
}

describe('the master card of a death save with two d20 (state 6)', () => {
  it('writes the source line and the rule of the lower die, and rolls in the app', () => {
    const { el, click, rolls, rule } = setup(RollMode.DISADVANTAGE);
    expect(plain(el.querySelector('.source .tag')?.textContent)).toContain('Desvantagem');
    expect(plain(el.querySelector('.source__text')?.textContent)).toBe(EXHAUSTION);
    expect(rule()).toBe(
      '2d20 sem modificador, vale o menor: 10 ou mais é sucesso; 1 conta duas falhas; 20 levanta Toren com 1 PV.',
    );
    click('Rolar por Toren');
    expect(rolls).toEqual([{ id: 't', die: { inApp: true } }]);
  });

  it('opens the two fields on "Digitar o resultado" and sends both faces', () => {
    const { el, click, fields, type, rolls } = setup(RollMode.DISADVANTAGE);
    expect(fields()).toHaveLength(0);
    click('Digitar o resultado');
    expect(fields()).toHaveLength(2);
    expect(plain(el.textContent)).toContain('Conta o menor.');
    type(0, '17');
    type(1, '8');
    click('Confirmar');
    expect(rolls).toEqual([{ id: 't', die: { faces: [17, 8] } }]);
  });

  it('says "vale o maior" with advantage, typed dice only', () => {
    const { el, fields, rule } = setup(RollMode.ADVANTAGE, DiceMode.PHYSICAL);
    expect(rule()).toContain('2d20 sem modificador, vale o maior:');
    expect(fields()).toHaveLength(2);
    expect(plain(el.textContent)).toContain('Conta o maior.');
  });

  it('stays the card of one d20 for a normal save', () => {
    const { el, click, fields, rule } = setup(RollMode.NORMAL);
    expect(el.querySelector('.source')).toBeNull();
    expect(rule()).toBe(
      '1d20 sem modificador: 10 ou mais é sucesso; 1 conta duas falhas; 20 levanta Toren com 1 PV.',
    );
    click('Digitar o resultado');
    expect(fields()).toHaveLength(1);
  });
});
