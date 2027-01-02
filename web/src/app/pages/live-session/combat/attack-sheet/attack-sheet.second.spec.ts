import { create, type MessageInitShape } from '@bufbuild/protobuf';
import { TestBed } from '@angular/core/testing';
import { MAT_DIALOG_DATA, MatDialogRef } from '@angular/material/dialog';
import { Code, ConnectError } from '@connectrpc/connect';

import { DiceMode, DicePreference } from '../../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import {
  CombatantKind,
  EncounterMode,
  PendingDamageSchema,
  PendingDamageStatus,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import type { Attack } from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { CombatClient } from '../../../../core/combat/combat-client';
import { fakeCombatClient } from '../../../../core/combat/combat-client-testing';
import { CombatState } from '../../../../core/combat/combat-state';
import { combatant, encounter } from '../../../../core/combat/combat-testing';
import { AttackSheet, type AttackSheetData } from './attack-sheet';
import type { AttackState } from './attack-state';

const plain = (t: string | null | undefined) => (t ?? '').replace(/\s+/g, ' ').trim();

const cantrip = {
  key: 'spell:lamina-de-brasa@mesa@attack:dagger',
  name: 'Ember Blade with Dagger',
  namePt: 'Lâmina de Brasa com Adaga',
  attackBonus: 6,
  saveDc: 0,
  rangeFt: 5,
  longRangeFt: 0,
  damage: '1d4+3',
  damageTypePt: 'perfurante',
  castSpellKey: 'spell:lamina-de-brasa@mesa',
  kind: 0,
} as unknown as Attack;

const goblin2 = { combatantId: 'g2', label: 'Goblin 2', ally: false, player: false };
const goblin3 = { combatantId: 'g3', label: 'Goblin 3', ally: false, player: false };
const brasa = { combatantId: 'br', label: 'Brasa', ally: true, player: true };

type Init = MessageInitShape<typeof PendingDamageSchema>;

const damage = (more: Init = {}) =>
  create(PendingDamageSchema, {
    id: 'p1',
    attackerId: 't',
    targetId: 'g1',
    attackKey: cantrip.key,
    status: PendingDamageStatus.AWAITING_ROLL,
    diceCount: 2,
    diceSides: 8,
    bonus: 3,
    damageTypePt: 'perfurante',
    parts: [
      {
        key: 'weapon',
        labelPt: 'Adaga',
        diceCount: 1,
        diceSides: 4,
        flat: 3,
        damageTypeKey: 'damage-type:piercing',
        damageTypePt: 'perfurante',
      },
      {
        key: 'cantrip',
        labelPt: 'Lâmina de Brasa',
        diceCount: 1,
        diceSides: 8,
        damageTypeKey: 'damage-type:fire',
        damageTypePt: 'fogo',
      },
    ],
    secondCreatures: [goblin2],
    secondDice: { diceCount: 1, diceSides: 8, bonus: 3, damageTypePt: 'fogo' },
    secondWithinFt: 5,
    ...more,
  } as Init);

const secondRolled = (targetId: string, status = PendingDamageStatus.APPLIED) =>
  create(PendingDamageSchema, {
    id: 'p2',
    attackerId: 't',
    targetId,
    status,
    amount: 7,
    damageTypePt: 'fogo',
    roll: { diceCount: 1, diceSides: 8, faces: [4], modifier: 3, total: 7 },
  });

describe('AttackSheet: the second creature of a weapon cantrip (#868)', () => {
  const rollDamage = vi.fn();
  const turnOptions = vi.fn();
  const state = new CombatState();

  function open(pending = damage(), mode = EncounterMode.GRID, diceMode = DiceMode.APP) {
    state.apply(
      encounter({
        mode,
        currentCombatantId: 't',
        combatants: [
          combatant({ id: 't', label: 'Toren', kind: CombatantKind.PLAYER, mine: true }),
          combatant({ id: 'g1', label: 'Goblin 1' }),
          combatant({ id: 'g2', label: 'Goblin 2' }),
        ],
      }),
    );
    const data: AttackSheetData = {
      campaignId: 'c',
      encounterId: 'enc',
      attackerId: 't',
      round: 1,
      attack: cantrip,
      diceMode,
      preference: DicePreference.APP,
      state,
      targets: [],
      resume: { pending, targetLabel: 'Goblin 1' },
    };
    TestBed.resetTestingModule();
    TestBed.configureTestingModule({
      providers: [
        { provide: MAT_DIALOG_DATA, useValue: data },
        { provide: MatDialogRef, useValue: { close: () => undefined } },
        { provide: CombatClient, useValue: fakeCombatClient({ rollDamage, turnOptions }) },
      ],
    });
    const fixture = TestBed.createComponent(AttackSheet);
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    const settle = async () => {
      for (let i = 0; i < 4; i++) {
        await fixture.whenStable();
        fixture.detectChanges();
      }
    };
    const text = () => plain(el.textContent);
    const button = (name: string) =>
      Array.from(el.querySelectorAll('button')).find((b) => plain(b.textContent).includes(name))!;
    const cards = () =>
      Array.from(el.querySelectorAll('app-choice-cards label')).map((l) =>
        plain(
          Array.from(l.querySelectorAll('.row__title, .row__detail'), (x) => x.textContent).join(
            ' ',
          ),
        ),
      );
    const radio = (name: string) =>
      Array.from(el.querySelectorAll('app-choice-cards label'))
        .find((l) => plain(l.textContent).startsWith(name))!
        .querySelector('input')!;
    const checked = () =>
      Array.from(el.querySelectorAll<HTMLInputElement>('app-choice-cards input'))
        .filter((i) => i.checked)
        .map((i) => plain(i.closest('label')!.textContent));
    const choose = async (name: string) => {
      radio(name).click();
      await settle();
    };
    const type = async (index: number, value: string) => {
      const field = el.querySelectorAll<HTMLInputElement>('input.type__field')[index];
      field.value = value;
      field.dispatchEvent(new Event('input'));
      await settle();
    };
    const labels = () =>
      Array.from(el.querySelectorAll('.type__label')).map((l) => plain(l.textContent));
    const sheet = (fixture.componentInstance as unknown as { s: AttackState }).s;
    return { el, sheet, settle, text, button, cards, checked, choose, type, labels };
  }

  const roll = 'Rolar 1d4 + 1d8 + 3 no app';

  function answers(cast = [secondRolled('g2')]) {
    rollDamage.mockResolvedValue({
      encounter: state.encounter()!,
      pending: damage({ status: PendingDamageStatus.APPLIED, amount: 12 }),
      cast,
    });
  }

  const scrollIntoView = Element.prototype.scrollIntoView;
  afterEach(() => {
    Element.prototype.scrollIntoView = scrollIntoView;
    vi.restoreAllMocks();
  });

  beforeEach(() => {
    Element.prototype.scrollTo = vi.fn();
    rollDamage.mockReset();
    turnOptions.mockReset();
  });

  it('names the spell in the title and the weapon under it', () => {
    const { el } = open();
    expect(plain(el.querySelector('.sheet__title')!.textContent)).toBe(
      'Atacar com Lâmina de Brasa',
    );
    expect(plain(el.querySelector('.sheet__sub')!.textContent)).toContain(
      'Toren · com Adaga · +6 · 1d4 + 3 perfurante',
    );
  });

  it('1: asks with one enemy already chosen, and sends it with one tap', async () => {
    const { text, cards, checked, button } = open();
    expect(text()).toContain('Quem mais é atingido? Uma criatura a até 1,5 m de Goblin 1.');
    expect(cards()).toEqual(['Goblin 2 1d8 + 3 de fogo', 'Ninguém']);
    expect(checked()).toHaveLength(1);
    answers();
    button(roll).click();
    expect(JSON.stringify(rollDamage.mock.calls[0])).toContain('"targetId":"g2"');
  });

  it('2: says on a critical hit that the second dice do not double', () => {
    const { cards } = open(damage({ critical: true }));
    expect(cards()[0]).toContain('1d8 + 3 de fogo · o crítico não dobra');
  });

  it('3 and typed: one more field, the last, and the total is the target alone', async () => {
    const { text, button, type, labels, settle } = open(
      damage(),
      EncounterMode.GRID,
      DiceMode.PHYSICAL,
    );
    expect(labels().at(-1)).toBe('Lâmina de Brasa em Goblin 2: 1d8');
    expect(text()).toContain('Sem o + 3: o app soma o bônus, em Goblin 1 e em Goblin 2.');
    await type(0, '3');
    await type(1, '6');
    await type(2, '4');
    expect(button('Aplicar 12 de dano')).toBeTruthy();
    answers();
    button('Aplicar 12 de dano').click();
    await settle();
    expect(JSON.stringify(rollDamage.mock.calls[0])).toContain('"sum":4');
    expect(JSON.stringify(rollDamage.mock.calls[0])).toContain('"targetId":"g2"');
  });

  it('typed: the field goes with "Ninguém" and keeps its value between creatures', async () => {
    const { el, choose, type, labels } = open(
      damage({ secondCreatures: [goblin2, goblin3] }),
      EncounterMode.GRID,
      DiceMode.PHYSICAL,
    );
    await choose('Goblin 2');
    await type(2, '4');
    await choose('Ninguém');
    expect(labels()).toHaveLength(2);
    await choose('Goblin 3');
    expect(labels().at(-1)).toBe('Lâmina de Brasa em Goblin 3: 1d8');
    expect(el.querySelectorAll<HTMLInputElement>('input.type__field')[2].value).toBe('4');
  });

  it('4: chooses nothing with an ally near, and the roll waits, focusable, with its reason', async () => {
    const { el, cards, checked, button, choose } = open(
      damage({ secondCreatures: [goblin2, brasa] }),
    );
    expect(cards()[1]).toContain('Jogador · 1d8 + 3 de fogo');
    expect(cards().at(-1)).toContain('Ninguém');
    expect(checked()).toEqual([]);
    const b = button(roll);
    expect(b.getAttribute('aria-disabled')).toBe('true');
    expect(b.hasAttribute('disabled')).toBe(false);
    const why = el.querySelector('#' + b.getAttribute('aria-describedby'))!;
    expect(why.getAttribute('role')).toBe('status');
    expect(plain(why.textContent)).toContain('Escolha uma criatura ou “Ninguém”.');
    b.click();
    expect(rollDamage).not.toHaveBeenCalled();
    await choose('Ninguém');
    answers([]);
    button(roll).click();
    expect(rollDamage).toHaveBeenCalled();
    expect(JSON.stringify(rollDamage.mock.calls[0])).not.toContain('targetId');
  });

  it('4: an ally alone is never chosen', () => {
    const { cards, checked } = open(damage({ secondCreatures: [brasa] }));
    expect(cards()).toHaveLength(2);
    expect(checked()).toEqual([]);
  });

  it('6: the result says what the second creature took', async () => {
    const { text, button, settle } = open();
    answers();
    button(roll).click();
    await settle();
    expect(text()).toContain('Também em Goblin 2: 7 de fogo · 1d8 (4) + 3');
    expect(text()).not.toContain('espera o mestre');
  });

  it('7: a player character waits for the master', async () => {
    const { text, button, choose, settle } = open(damage({ secondCreatures: [brasa] }));
    await choose('Brasa');
    answers([secondRolled('br', PendingDamageStatus.ROLLED)]);
    button(roll).click();
    await settle();
    expect(text()).toContain('Também em Brasa: 7 de fogo');
    expect(text()).not.toContain('7 de fogo · 1d8');
    expect(text()).toContain('O dano em Brasa espera o mestre.');
  });

  it('says for both creatures the number that applying takes, resistance and all', async () => {
    const { el, text, button, choose, settle } = open(damage({ secondCreatures: [brasa] }));
    await choose('Brasa');
    const halved = secondRolled('br', PendingDamageStatus.ROLLED);
    halved.amountAfterSteps = 3;
    rollDamage.mockResolvedValue({
      encounter: state.encounter()!,
      pending: damage({ status: PendingDamageStatus.ROLLED, amount: 12, amountAfterSteps: 6 }),
      cast: [halved],
    });
    button(roll).click();
    await settle();
    expect(plain(el.querySelector('.part__num')!.textContent)).toBe('6');
    expect(text()).toContain('Também em Brasa: 3 de fogo');
  });

  it('8: without a map the master judges the distance, and nothing is chosen', () => {
    const { text, checked } = open(damage({ secondWithinFt: 10 }), EncounterMode.THEATRE);
    expect(text()).toContain('Quem mais é atingido? O mestre decide quem está a 3 m de Goblin 1.');
    expect(checked()).toEqual([]);
  });

  it('9: with nobody to pick the sheet is as it was', async () => {
    const { el, text, button } = open(damage({ secondCreatures: [] }));
    expect(el.querySelector('app-choice-cards')).toBeNull();
    expect(text()).not.toContain('Quem mais é atingido?');
    expect(button(roll).getAttribute('aria-disabled')).not.toBe('true');
  });

  it('says the refusal of a creature that left the list, reads it again and chooses nothing', async () => {
    const { text, button, cards, checked, settle } = open();
    rollDamage.mockRejectedValue(new ConnectError('combatant not found', Code.NotFound));
    turnOptions.mockResolvedValue({ pendingDamages: [damage({ secondCreatures: [goblin3] })] });
    button(roll).click();
    await settle();
    expect(text()).toContain('Essa criatura não está mais na lista. Nada foi rolado.');
    expect(cards()[0]).toContain('Goblin 3');
    expect(checked()).toEqual([]);
  });
  const noDice = (more: Init = {}) =>
    damage({ parts: [], diceCount: 1, diceSides: 4, bonus: 3, ...more });

  it('no hit dice: asks too, with one enemy chosen, and sends it', () => {
    const { text, cards, checked, button } = open(noDice());
    expect(text()).toContain('Quem mais é atingido?');
    expect(cards()).toEqual(['Goblin 2 1d8 + 3 de fogo', 'Ninguém']);
    expect(checked()).toHaveLength(1);
    answers();
    button('no app').click();
    expect(JSON.stringify(rollDamage.mock.calls[0])).toContain('"targetId":"g2"');
  });

  it('no hit dice: with two enemies the roll waits, and "Ninguém" sends no target', async () => {
    const { el, checked, button, choose } = open(noDice({ secondCreatures: [goblin2, goblin3] }));
    expect(checked()).toEqual([]);
    const b = button('no app');
    expect(b.getAttribute('aria-disabled')).toBe('true');
    expect(
      plain(el.querySelector('#' + b.getAttribute('aria-describedby'))!.textContent),
    ).toContain('Escolha uma criatura ou “Ninguém”.');
    await choose('Ninguém');
    answers([]);
    button('no app').click();
    expect(JSON.stringify(rollDamage.mock.calls[0])).not.toContain('targetId');
  });

  it('no hit dice: an ally is asked about and never chosen, and with no map the master judges', () => {
    expect(open(noDice({ secondCreatures: [brasa] })).checked()).toEqual([]);
    const { text, checked } = open(noDice(), EncounterMode.THEATRE);
    expect(text()).toContain('O mestre decide quem está a 1,5 m de Goblin 1.');
    expect(checked()).toEqual([]);
  });

  it('no hit dice, typed: the sum of the weapon and the second creature last', async () => {
    const { button, type, labels, settle } = open(noDice(), EncounterMode.GRID, DiceMode.PHYSICAL);
    expect(labels()).toHaveLength(2);
    expect(labels().at(-1)).toBe('Lâmina de Brasa em Goblin 2: 1d8');
    await type(0, '3');
    await type(1, '4');
    answers();
    button('Aplicar 6 de dano').click();
    await settle();
    const sent = JSON.stringify(rollDamage.mock.calls[0]);
    expect(sent).toContain('"sum":3');
    expect(sent).toContain('"sum":4');
    expect(sent).toContain('"targetId":"g2"');
  });

  it('keeps the other picks and the typed sums after the creature left the list', async () => {
    const extra = {
      key: 'sneak-attack',
      labelPt: 'Ataque Furtivo',
      diceCount: 2,
      diceSides: 6,
      damageTypeKey: 'damage-type:piercing',
      damageTypePt: 'perfurante',
      choosable: true,
      available: true,
    };
    const parts = [...damage().parts, extra] as never;
    const { el, button, type, settle } = open(
      damage({ parts }),
      EncounterMode.GRID,
      DiceMode.PHYSICAL,
    );
    const box = () => el.querySelector<HTMLInputElement>('app-damage-parts input[type=checkbox]')!;
    box().click();
    await settle();
    expect(box().checked).toBe(true);
    const values = () =>
      Array.from(el.querySelectorAll<HTMLInputElement>('input.type__field'), (i) => i.value);
    const count = values().length;
    for (let i = 0; i < count; i++) {
      await type(i, '4');
    }
    const before = values();
    rollDamage.mockRejectedValue(new ConnectError('combatant not found', Code.NotFound));
    turnOptions.mockResolvedValue({
      pendingDamages: [damage({ parts, secondCreatures: [goblin3] })],
    });
    button('Aplicar').click();
    await settle();
    expect(box().checked).toBe(true);
    // Only the second creature's choice is cleared: its field goes with it.
    expect(values()).toEqual(before.slice(0, -1));
  });

  it('keeps its own words for a refusal that is not about the second creature', async () => {
    const { text, button, settle } = open();
    rollDamage.mockRejectedValue(new ConnectError('pending damage not found', Code.NotFound));
    turnOptions.mockResolvedValue({ pendingDamages: [] });
    button(roll).click();
    await settle();
    expect(text()).not.toContain('Essa criatura não está mais na lista');
    expect(text()).toContain('Você não pode mais rolar esse dano.');
  });

  /** The refusal of the second creature, with the read of the list held until the test lets it answer. */
  function heldRead() {
    let answer!: (now: ReturnType<typeof damage>) => void;
    rollDamage.mockRejectedValue(new ConnectError('combatant not found', Code.NotFound));
    turnOptions.mockReturnValue(
      new Promise((done) => (answer = (now) => done({ pendingDamages: [now] }))),
    );
    return (now = damage({ secondCreatures: [goblin3] })) => answer(now);
  }

  it('stays busy while the list is read again, then says the sentence', async () => {
    const { el, text, button, settle } = open();
    const answer = heldRead();
    button(roll).click();
    await settle();
    expect(el.querySelector<HTMLButtonElement>('.sheet__close')!.disabled).toBe(true);
    expect(button(roll).getAttribute('aria-disabled')).toBe('true');
    answer();
    await settle();
    expect(text()).toContain('Essa criatura não está mais na lista.');
    expect(el.querySelector<HTMLButtonElement>('.sheet__close')!.disabled).toBe(false);
  });

  it.each([
    ['a second roll', (s: AttackState) => s.pending.set(damage({ id: 'p9' }))],
    ['the sheet moved on', (s: AttackState) => s.stage.set('done')],
  ])('a late answer after %s changes nothing', async (_, move) => {
    const { sheet, text, button, settle } = open();
    const answer = heldRead();
    button(roll).click();
    await settle();
    move(sheet);
    const pending = sheet.pending();
    answer();
    await settle();
    expect(sheet.pending()).toBe(pending);
    expect(text()).not.toContain('Nada foi rolado');
  });

  const tryAgain = 'Não foi possível falar com o servidor agora. Tente de novo em instantes.';

  it.each([
    ['the list cannot be read', () => turnOptions.mockRejectedValue(new Error('offline'))],
    [
      'the creature is still listed',
      () => turnOptions.mockResolvedValue({ pendingDamages: [damage()] }),
    ],
  ])('asks to try again, keeping what was typed, when %s', async (_, read) => {
    const { el, text, button, type, settle } = open(
      damage(),
      EncounterMode.GRID,
      DiceMode.PHYSICAL,
    );
    for (const [i, v] of ['3', '6', '4'].entries()) {
      await type(i, v);
    }
    rollDamage.mockRejectedValue(new ConnectError('combatant not found', Code.NotFound));
    read();
    button('Aplicar').click();
    await settle();
    expect(text()).toContain(tryAgain);
    expect(text()).not.toContain('Recarregue');
    expect(
      Array.from(el.querySelectorAll<HTMLInputElement>('input.type__field'), (i) => i.value),
    ).toEqual(['3', '6', '4']);
  });

  it('says only what happened when nobody is left to pick', async () => {
    const { el, text, button, settle } = open();
    rollDamage.mockRejectedValue(new ConnectError('combatant not found', Code.NotFound));
    turnOptions.mockResolvedValue({ pendingDamages: [damage({ secondCreatures: [] })] });
    button(roll).click();
    await settle();
    expect(el.querySelector('app-choice-cards')).toBeNull();
    expect(text()).toContain('Goblin 2 não está mais ao alcance. Nada foi rolado.');
    expect(text()).not.toContain('Escolha de novo');
  });

  it.each([
    ['the question', [goblin3], 'app-choice-cards input'],
    ['the roll button', [], 'app-multi-roll button.pick__main'],
  ])(
    'moves the focus to %s when the refusal takes away the field it was in',
    async (_, left, to) => {
      const { el, button, choose, type, settle } = open(
        damage({ secondCreatures: [goblin2, goblin3] }),
        EncounterMode.GRID,
        DiceMode.PHYSICAL,
      );
      await choose('Goblin 2');
      for (const [i, v] of ['3', '6', '4'].entries()) {
        await type(i, v);
      }
      rollDamage.mockRejectedValue(new ConnectError('combatant not found', Code.NotFound));
      turnOptions.mockResolvedValue({
        pendingDamages: [damage({ secondCreatures: left as never })],
      });
      el.querySelectorAll<HTMLInputElement>('input.type__field')[2].focus();
      el.querySelector('form.type')!.dispatchEvent(new Event('submit'));
      await settle();
      expect(button('Aplicar')).toBeTruthy();
      expect(document.activeElement).toBe(el.querySelector(to));
    },
  );

  it('says why the roll waits right above the dashed button', () => {
    const { el, button } = open(damage({ secondCreatures: [goblin2, goblin3] }));
    const b = button(roll);
    expect(b.previousElementSibling).toBe(
      el.querySelector('#' + b.getAttribute('aria-describedby')),
    );
  });

  it('names the weapon alone among what goes into the damage', () => {
    const parts = damage().parts.map((x) =>
      x.key === 'weapon' ? { ...x, labelPt: 'Lâmina de Brasa com Adaga' } : x,
    );
    const { el, labels } = open(
      damage({ parts: parts as never }),
      EncounterMode.GRID,
      DiceMode.PHYSICAL,
    );
    expect(labels()[0]).toContain('Adaga');
    expect(labels()[0]).not.toContain('com Adaga');
    expect(plain(el.querySelector('app-damage-parts')!.textContent)).not.toContain('com Adaga');
  });

  it('scrolls the body alone to the fields when typing opens, so the head stays', async () => {
    const intoView = vi.fn();
    Element.prototype.scrollIntoView = intoView;
    vi.spyOn(Element.prototype, 'getBoundingClientRect').mockImplementation(function (
      this: Element,
    ) {
      const top = this.classList.contains('type__fields') ? 300 : 0;
      return { top: this.classList.contains('sheet__body') ? 100 : top } as DOMRect;
    });
    const { el, button, settle } = open(damage(), EncounterMode.GRID, DiceMode.UNSPECIFIED);
    const body = el.querySelector('.sheet__body')!;
    Object.defineProperty(body, 'scrollTop', { writable: true, value: 10 });
    button('Digitar o resultado').click();
    await settle();
    expect(body.scrollTop).toBe(210);
    expect(intoView).not.toHaveBeenCalled();
  });

  it('names the weapon alone in the breakdown of the damage rolled', async () => {
    const { el, button, settle } = open();
    rollDamage.mockResolvedValue({
      encounter: state.encounter()!,
      pending: damage({
        status: PendingDamageStatus.APPLIED,
        amount: 12,
        partRolls: [
          {
            partKey: 'weapon',
            labelPt: 'Lâmina de Brasa com Adaga',
            diceCount: 1,
            diceSides: 4,
            faces: [2],
            flat: 3,
            sum: 2,
            counted: true,
          },
          {
            partKey: 'cantrip',
            labelPt: 'Lâmina de Brasa',
            diceCount: 1,
            diceSides: 8,
            faces: [7],
            sum: 7,
            counted: true,
          },
        ],
      }),
      cast: [],
    });
    button(roll).click();
    await settle();
    const breakdown = plain(el.querySelector('app-damage-breakdown')!.textContent);
    expect(breakdown).toContain('Adaga');
    expect(breakdown).not.toContain('com Adaga');
  });

  it('shows the dice of a second damage that did not wait, a player character or not', async () => {
    const { text, button, choose, settle } = open(damage({ secondCreatures: [brasa] }));
    await choose('Brasa');
    answers([secondRolled('br')]);
    button(roll).click();
    await settle();
    expect(text()).toContain('Também em Brasa: 7 de fogo · 1d8 (4) + 3');
    expect(text()).not.toContain('espera o mestre');
  });
});
