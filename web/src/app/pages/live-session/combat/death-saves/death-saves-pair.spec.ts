import { TestBed } from '@angular/core/testing';
import { create } from '@bufbuild/protobuf';

import { DiceMode, DicePreference } from '../../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import {
  CombatantKind,
  CombatantState,
  DeathSaveOutcome,
  DeathSaveSchema,
  HeldRollOfferSchema,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { RollMode } from '../../../../../gen/meurpg/play/v1/combat_rolls_pb';
import type { DeathSaveDie } from '../../../../core/combat/combat-client-types';
import { combatant } from '../../../../core/combat/combat-testing';
import { saveAnnouncement } from '../../../../core/combat/death-saves';
import { DeathSaves } from './death-saves';

// A death save with advantage or disadvantage takes two d20: the card says why, asks for both and shows the one that does not count.

const EXHAUSTION = 'Exaustão: desvantagem em testes de resistência';

const plain = (t: string | null | undefined) => (t ?? '').replace(/\s+/g, ' ').trim();

const down = (mode: RollMode, sources: { effect: RollMode; textPt: string }[] = []) =>
  combatant({
    id: 'b',
    label: 'Brisa',
    kind: CombatantKind.PLAYER,
    state: CombatantState.DOWN,
    mine: true,
    deathSaveDue: true,
    deathSaveMode: mode,
    deathSaveSources: sources as never,
  });
const exhausted = down(RollMode.DISADVANTAGE, [
  { effect: RollMode.DISADVANTAGE, textPt: EXHAUSTION },
]);

function setup(inputs: Record<string, unknown>) {
  const fixture = TestBed.createComponent(DeathSaves);
  const all = { diceMode: DiceMode.PLAYERS_CHOOSE, dicePreference: DicePreference.APP, ...inputs };
  for (const [k, v] of Object.entries(all)) {
    fixture.componentRef.setInput(k, v);
  }
  fixture.detectChanges();
  const el = fixture.nativeElement as HTMLElement;
  const rolls: DeathSaveDie[] = [];
  fixture.componentInstance.roll.subscribe((d) => rolls.push(d));
  const button = (name: string) =>
    Array.from(el.querySelectorAll<HTMLButtonElement>('button')).find((b) =>
      plain(b.textContent).includes(name),
    );
  const fields = () => Array.from(el.querySelectorAll<HTMLInputElement>('input[type="text"]'));
  const type = (i: number, value: string) => {
    fields()[i].value = value;
    fields()[i].dispatchEvent(new Event('input'));
    fixture.detectChanges();
  };
  const click = (name: string) => {
    button(name)!.click();
    fixture.detectChanges();
  };
  const sourceRows = () =>
    Array.from(el.querySelectorAll('.source')).map((s) => ({
      tag: plain(s.querySelector('.tag')?.textContent),
      text: plain(s.querySelector('.source__text')?.textContent),
    }));
  return { fixture, el, button, click, fields, type, rolls, sourceRows };
}

const rule = (el: HTMLElement) => plain(el.querySelector('.rule')?.textContent);

describe('DeathSaves with two d20', () => {
  it('state 1, app dice: one source line with its tag, the same button and the rule of the lower die', () => {
    const { el, click, rolls, sourceRows } = setup({ own: exhausted });
    expect(sourceRows()).toEqual([{ tag: 'arrow_downwardDesvantagem', text: EXHAUSTION }]);
    expect(rule(el)).toBe('Role 2d20: vale o menor. 10 ou mais é um sucesso');
    expect(el.querySelector('app-roll-mode-picker')).toBeNull();
    expect(plain(el.querySelector('.type__back')?.textContent)).toBe('Digitar o resultado');
    click('Rolar teste contra a morte');
    expect(rolls).toEqual([{ inApp: true }]);
  });

  it('writes one line for each source, and says "vale o maior" with advantage', () => {
    const { el, sourceRows } = setup({
      own: down(RollMode.ADVANTAGE, [
        { effect: RollMode.ADVANTAGE, textPt: 'Outra fonte' },
        { effect: RollMode.ADVANTAGE, textPt: 'Bênção do farol: vantagem' },
      ]),
    });
    expect(sourceRows().map((r) => r.text)).toEqual(['Outra fonte', 'Bênção do farol: vantagem']);
    expect(rule(el)).toBe('Role 2d20: vale o maior. 10 ou mais é um sucesso');
  });

  it('state 2, a normal save: no source line, even when sources cancel out, and one d20', () => {
    for (const mode of [RollMode.NORMAL, RollMode.UNSPECIFIED]) {
      const { el, click, fields, sourceRows } = setup({
        own: down(mode, [
          { effect: RollMode.ADVANTAGE, textPt: 'Outra fonte' },
          { effect: RollMode.DISADVANTAGE, textPt: EXHAUSTION },
        ]),
      });
      expect(sourceRows()).toEqual([]);
      expect(rule(el)).toBe('Role 1d20: 10 ou mais é um sucesso');
      click('Digitar o resultado');
      expect(fields()).toHaveLength(1);
    }
  });

  it('state 4, typed dice with one number: both fields, the hint and "Confirmar" waiting', () => {
    const { el, click, button, type, fields, rolls, sourceRows } = setup({ own: exhausted });
    click('Digitar o resultado');
    const labels = Array.from(el.querySelectorAll('label')).map((l) => plain(l.textContent));
    expect(labels).toEqual(['Primeiro d20', 'Segundo d20']);
    expect(plain(el.textContent)).toContain(
      'Role os dois d20 e digite os dois números, na ordem em que saíram (1 a 20 cada). Conta o menor.',
    );
    expect(sourceRows()).toHaveLength(1);
    type(0, '17');
    expect(fields()).toHaveLength(2);
    expect(button('Confirmar')!.getAttribute('aria-disabled')).toBe('true');
    expect(plain(el.textContent)).toContain(
      'O total aparece quando todos os números forem digitados.',
    );
    click('Confirmar');
    expect(rolls).toEqual([]);
    expect(button('Rolar teste contra a morte')).toBeDefined();
  });

  it('state 5, typed dice with both: the total is the lower one and both faces are sent', () => {
    const { el, click, type, rolls } = setup({ own: exhausted, diceMode: DiceMode.PHYSICAL });
    type(0, '17');
    type(1, '8');
    expect(plain(el.querySelector('.type__num')?.textContent)).toBe('8');
    expect(plain(el.querySelector('.type__cap')?.textContent)).toBe(
      'Teste contra a morte · dado físico',
    );
    click('Confirmar');
    expect(rolls).toEqual([{ faces: [17, 8] }]);
  });

  it('state 3, the result: the sentence, both faces with the one that does not count, and the source', () => {
    const save = create(DeathSaveSchema, {
      roll: { diceCount: 2, diceSides: 20, faces: [17, 8], countedIndex: 1, total: 8 },
      mode: RollMode.DISADVANTAGE,
      sources: [{ effect: RollMode.DISADVANTAGE, textPt: EXHAUSTION }],
      outcome: DeathSaveOutcome.FAILURE,
      failures: 2,
    });
    const { el } = setup({
      own: { ...exhausted, deathSaveDue: false, deathFailures: 2 },
      result: saveAnnouncement(save, 'Brisa'),
      save,
    });
    expect(plain(el.querySelector('[role="status"]')?.textContent)).toBe(
      'Teste contra a morte: 2d20 (17, 8), vale o menor: 8. Falha.',
    );
    expect(el.querySelector('.d20__faces')?.getAttribute('aria-label')).toBe(
      '17 descartado, 8 vale',
    );
    expect(plain(el.querySelector('.d20__src')?.textContent)).toBe(`Desvantagem: ${EXHAUSTION}`);
  });

  it('draws nothing under the sentence of a save of one d20, even when its sources cancel out', () => {
    const { el } = setup({
      own: { ...down(RollMode.NORMAL), deathSaveDue: false },
      result: 'Teste contra a morte: 1d20 (14) = 14. Sucesso.',
      save: create(DeathSaveSchema, {
        roll: { diceCount: 1, diceSides: 20, faces: [14], total: 14 },
        mode: RollMode.NORMAL,
        sources: [
          { effect: RollMode.ADVANTAGE, textPt: 'Outra fonte' },
          { effect: RollMode.DISADVANTAGE, textPt: EXHAUSTION },
        ],
        outcome: DeathSaveOutcome.SUCCESS,
      }),
    });
    expect(el.querySelector('app-d20-faces')).toBeNull();
  });

  it('shows only the sentence of a hidden save that has no roll', () => {
    const save = create(DeathSaveSchema, { outcome: DeathSaveOutcome.SUCCESS });
    const { el } = setup({
      own: { ...exhausted, deathSaveDue: false },
      result: saveAnnouncement(save, 'Brisa'),
      save,
    });
    expect(plain(el.querySelector('[role="status"]')?.textContent)).toBe(
      'Teste contra a morte. Sucesso.',
    );
    expect(el.querySelector('.d20')).toBeNull();
  });

  it('leaves the held question alone: no source line and no dice of the save', () => {
    const { el, sourceRows } = setup({
      own: exhausted,
      held: create(HeldRollOfferSchema, { holdId: 'h' }),
    });
    expect(el.querySelector('app-held-roll-prompt')).not.toBeNull();
    expect(sourceRows()).toEqual([]);
    expect(el.querySelector('app-multi-roll')).toBeNull();
  });
});
