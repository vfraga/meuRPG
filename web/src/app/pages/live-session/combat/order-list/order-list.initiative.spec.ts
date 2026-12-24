// The master's row of a character that has no initiative in a running fight.
import { TestBed } from '@angular/core/testing';
import { onTestFinished } from 'vitest';

import { CombatantKind } from '../../../../../gen/meurpg/play/v1/combat_pb';
import { combatant, encounter } from '../../../../core/combat/combat-testing';
import { HeldQuestions } from '../../../../core/held-rolls/held-questions';
import { heldLucky } from '../../../../core/held-rolls/held-roll-testing';
import { OrderList } from './order-list';

const plain = (t: string | null | undefined) => (t ?? '').replace(/\s+/g, ' ').trim();

const brom = (over: object = {}) =>
  combatant({
    id: 't',
    label: 'Brom',
    kind: CombatantKind.PLAYER,
    initiativeBonus: 3,
    armorClass: 15,
    hitPointsCurrent: 33,
    hitPointsMax: 33,
    ...over,
  });
const goblin = combatant({ id: 'g', label: 'Goblin 3', initiative: 6, armorClass: 15 });

function setup(me = brom(), inputs: Record<string, unknown> = {}) {
  const fixture = TestBed.createComponent(OrderList);
  const show = (who: ReturnType<typeof brom>) =>
    fixture.componentRef.setInput(
      'encounter',
      encounter({ currentCombatantId: 'g', combatants: [goblin, who] }),
    );
  show(me);
  for (const [name, value] of Object.entries(inputs)) {
    fixture.componentRef.setInput(name, value);
  }
  fixture.detectChanges();
  const el = fixture.nativeElement as HTMLElement;
  const row = () => el.querySelector<HTMLElement>('[data-combatant="t"]')!;
  const open = () => {
    row().querySelector<HTMLButtonElement>('.row__head')!.click();
    fixture.detectChanges();
  };
  const button = (text: string) =>
    [...row().querySelectorAll('button')].find((b) => plain(b.textContent).includes(text));
  const press = (text: string) => {
    button(text)!.click();
    fixture.detectChanges();
  };
  const type = (value: string) => {
    const field = row().querySelector('input')!;
    field.value = value;
    field.dispatchEvent(new Event('input'));
    fixture.detectChanges();
  };
  return { fixture, el, row, open, button, press, type, show };
}

describe('OrderList, a character without initiative', () => {
  it('says "Falta a iniciativa" with the hourglass where the initiative and armor class are', () => {
    const { row } = setup();
    const line = row().querySelector('.row__sub')!;
    expect(plain(line.textContent)).toBe('hourglass_emptyFalta a iniciativa');
    expect(line.querySelector('.row__wait mat-icon')?.textContent).toBe('hourglass_empty');
    expect(row().querySelector('[id="rowsay-t"]')?.textContent).toContain('Falta a iniciativa');
  });

  it("gives the opened row, first, the setup's two buttons with their icons", () => {
    const { row, open } = setup(brom(), { canRoll: true });
    open();
    const first = [...row().querySelectorAll('.row__open button')].slice(0, 2);
    expect(first.map((b) => plain(b.textContent))).toEqual([
      'casinoRolar por Brom',
      'editDigitar pelo jogador',
    ]);
  });

  it('offers only typing for physical dice, and for a creature', () => {
    const forced = setup(brom(), { canRoll: false });
    forced.open();
    expect(forced.button('Rolar por')).toBeUndefined();
    expect(forced.button('Digitar pelo jogador')).toBeTruthy();
    TestBed.resetTestingModule();
    const creature = setup(brom({ kind: CombatantKind.CREATURE }), { canRoll: true });
    creature.open();
    expect(creature.button('Rolar por')).toBeUndefined();
    expect(creature.button('Digitar pelo jogador')).toBeTruthy();
  });

  it("swaps the two for the setup's field, with its limits and words, and back on Cancelar", () => {
    const { row, open, press, type, button } = setup(brom(), { canRoll: true });
    open();
    press('Digitar pelo jogador');
    expect(button('Rolar por')).toBeUndefined();
    type('15');
    expect(plain(row().querySelector('label')?.textContent)).toBe(
      'Resultado do d20 de Brom 1d20 ( ) +3 = 18',
    );
    type('21');
    expect(row().querySelector('[role="alert"]')?.textContent).toBe('Digite um número de 1 a 20.');
    expect(button('Salvar')!.disabled).toBe(true);
    press('Cancelar');
    expect(row().querySelector('input')).toBeNull();
    expect(button('Digitar pelo jogador')).toBeTruthy();
  });

  it('drops the buttons and the field once the initiative exists', () => {
    const { fixture, row, open, press, button, show } = setup(brom(), { canRoll: true });
    open();
    press('Digitar pelo jogador');
    show(brom({ initiative: 18, initiativeFace: 15 }));
    fixture.detectChanges();
    expect(row().querySelector('input')).toBeNull();
    expect(button('Digitar pelo jogador')).toBeUndefined();
    expect(button('Rolar por')).toBeUndefined();
    expect(plain(row().querySelector('.row__sub')?.textContent)).toBe('Inic. 18 · CA 15');
  });

  it('shows the question of a kept d20 in the row', () => {
    const questions = new HeldQuestions({ send: () => Promise.reject(new Error('unused')) });
    onTestFinished(() => questions.dispose());
    questions.sync([heldLucky([1], 3, { combatantId: 't' })]);
    const { row } = setup(brom(), { heldQuestions: questions });
    expect(row().querySelector('app-held-question')).not.toBeNull();
  });
});

describe('OrderList, the line of one that waits', () => {
  const sub = (el: HTMLElement) => el.querySelector('.row__sub')!;

  it('separates the shield from "Falta a iniciativa", in the line and in the button', () => {
    const { row } = setup(brom({ armorClassBonus: 5 }));
    const line = 'hourglass_emptyFalta a iniciativa · CA 15 + 5';
    expect(plain(sub(row()).textContent)).toBe(line);
    expect(plain(row().querySelector('.row__head')?.textContent)).toContain(line);
  });

  it('lets a waiting line wrap, and only that one', () => {
    const { el, row } = setup();
    expect(sub(row()).classList).toContain('row__sub--wait');
    expect(sub(el.querySelector('[data-combatant="g"]')!).classList).not.toContain(
      'row__sub--wait',
    );
  });

  it('keeps whose a waiting creature is', () => {
    const { fixture, row } = setup();
    fixture.componentRef.setInput(
      'encounter',
      encounter({
        currentCombatantId: 'g',
        combatants: [
          goblin,
          combatant({
            id: 's',
            label: 'Sálvia',
            kind: CombatantKind.PLAYER,
            characterId: 'cs',
            initiative: 9,
          }),
          brom({ label: 'Lobo', kind: CombatantKind.CREATURE, ownerCharacterId: 'cs' }),
        ],
      }),
    );
    fixture.detectChanges();
    expect(plain(sub(row()).textContent)).toBe('da Sálvia · hourglass_emptyFalta a iniciativa');
  });
});

describe('OrderList, where the focus goes around the initiative of one that waits', () => {
  const rolled = () => brom({ initiative: 18, initiativeFace: 15 });
  const named = () => plain(document.activeElement?.textContent);

  async function opened() {
    const s = setup(brom(), { canRoll: true });
    s.open();
    const settle = async () => {
      s.fixture.detectChanges();
      await s.fixture.whenStable();
    };
    const focusAndPress = async (text: string) => {
      s.button(text)!.focus();
      s.press(text);
      await settle();
    };
    const arrive = async () => {
      s.show(rolled());
      await settle();
    };
    return { ...s, settle, focusAndPress, arrive };
  }

  it('returns to "Digitar pelo jogador" after Cancelar', async () => {
    const { focusAndPress } = await opened();
    await focusAndPress('Digitar pelo jogador');
    await focusAndPress('Cancelar');
    expect(named()).toBe('editDigitar pelo jogador');
  });

  it('returns to "Digitar pelo jogador" after Escape', async () => {
    const { row, focusAndPress, settle } = await opened();
    await focusAndPress('Digitar pelo jogador');
    row()
      .querySelector('input')!
      .dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }));
    await settle();
    expect(named()).toBe('editDigitar pelo jogador');
  });

  it("goes to the row's head once a saved face sets the initiative", async () => {
    const { row, type, focusAndPress, arrive } = await opened();
    await focusAndPress('Digitar pelo jogador');
    type('15');
    await focusAndPress('Salvar');
    await arrive();
    expect(document.activeElement).toBe(row().querySelector('.row__head'));
  });

  it("goes to the row's head once the app's roll sets the initiative", async () => {
    const { row, focusAndPress, arrive } = await opened();
    await focusAndPress('Rolar por Brom');
    await arrive();
    expect(document.activeElement).toBe(row().querySelector('.row__head'));
  });

  it('leaves the focus where the master took it meanwhile', async () => {
    const { el, focusAndPress, arrive } = await opened();
    await focusAndPress('Rolar por Brom');
    const other = el.querySelector<HTMLButtonElement>('[data-combatant="g"] .row__head')!;
    other.focus();
    await arrive();
    expect(document.activeElement).toBe(other);
  });

  it('takes no focus for a press that did not hold it', async () => {
    const { press, settle, arrive } = await opened();
    (document.activeElement as HTMLElement | null)?.blur();
    press('Rolar por Brom');
    await settle();
    await arrive();
    expect(document.activeElement).toBe(document.body);
  });
});
