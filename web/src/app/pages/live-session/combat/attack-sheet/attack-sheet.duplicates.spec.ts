import { create } from '@bufbuild/protobuf';
import { Code, ConnectError } from '@connectrpc/connect';
import { TestBed } from '@angular/core/testing';
import { MAT_DIALOG_DATA, MatDialogRef } from '@angular/material/dialog';

import { DiceMode, DicePreference } from '../../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import {
  AttackOutcome,
  AttackRollSchema,
  CombatantKind,
  CombatantSide,
  DiceRollSchema,
  EncounterBlockedReason,
  EncounterBlockedSchema,
  EncounterMode,
  HeldRollKind,
  HeldRollOfferSchema,
  TargetInReachSchema,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { DuplicateRollSchema, RollMode } from '../../../../../gen/meurpg/play/v1/combat_rolls_pb';
import type { Attack } from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { CombatClient } from '../../../../core/combat/combat-client';
import { fakeCombatClient } from '../../../../core/combat/combat-client-testing';
import { CombatState } from '../../../../core/combat/combat-state';
import { combatant, encounter } from '../../../../core/combat/combat-testing';
import { heldAttackAnswer } from '../../../../core/held-rolls/held-roll-testing';
import { ResourceClient } from '../../../../core/resources/resources-client';
import { RollAnimator } from '../../../../shared/roll-overlay/roll-animator';
import { AttackSheet, type AttackSheetData } from './attack-sheet';

const plain = (t: string | null | undefined) => (t ?? '').replace(/\s+/g, ' ').trim();
const sword = {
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
const mage = combatant({ id: 'm', label: 'Arquimago' });
const target = (over: object = {}) =>
  create(TargetInReachSchema, {
    combatantId: 'm',
    label: 'Arquimago',
    distanceFt: 5,
    duplicates: 2,
    duplicateFrom: 8,
    ...over,
  });

const refusal = () =>
  new ConnectError('roll the d20 of the duplicates', Code.FailedPrecondition, undefined, [
    {
      desc: EncounterBlockedSchema,
      value: { reason: EncounterBlockedReason.DUPLICATE_ROLL_NEEDED },
    },
  ]);

const answer = (duplicateRoll?: object, outcome = AttackOutcome.MISS) => ({
  encounter: encounter({ combatants: [toren, mage], currentCombatantId: 't' }),
  roll: create(AttackRollSchema, {
    attackerId: 't',
    targetId: 'm',
    attackKey: sword.key,
    outcome,
    d20: create(DiceRollSchema, {
      diceSides: 20,
      diceCount: 1,
      faces: [14],
      modifier: 6,
      total: 20,
      physical: true,
    }),
    duplicateRoll: duplicateRoll ? create(DuplicateRollSchema, duplicateRoll) : undefined,
  }),
  pending: undefined,
});

// jsdom has no scrolling: the sheet scrolls its body to the top when an error shows.
Element.prototype.scrollTo ??= () => undefined;

function setup(
  opts: {
    diceMode?: DiceMode;
    target?: object;
    result?: unknown;
    api?: object;
    opportunity?: boolean;
    play?: (show: unknown) => void;
    answerHeldRoll?: unknown;
  } = {},
) {
  const state = new CombatState();
  state.apply(
    encounter({
      mode: EncounterMode.THEATRE,
      currentCombatantId: 't',
      combatants: [toren, mage],
    }),
  );
  const rollAttack = vi.fn().mockResolvedValue(opts.result ?? answer());
  const data: AttackSheetData = {
    campaignId: 'c',
    encounterId: 'enc',
    attackerId: 't',
    round: 1,
    attack: sword,
    targets: [target(opts.target)],
    diceMode: opts.diceMode ?? DiceMode.PLAYERS_CHOOSE,
    preference: DicePreference.APP,
    state,
    ...(opts.opportunity
      ? {
          asReaction: true,
          opportunity: { targetId: 'm', targetLabel: 'Arquimago', offerId: 'o', byMaster: false },
        }
      : {}),
  };
  TestBed.configureTestingModule({
    providers: [
      { provide: MAT_DIALOG_DATA, useValue: data },
      { provide: MatDialogRef, useValue: { close: () => undefined } },
      { provide: CombatClient, useValue: fakeCombatClient({ rollAttack, ...opts.api }) },
      ...(opts.play ? [{ provide: RollAnimator, useValue: { play: opts.play } }] : []),
      { provide: ResourceClient, useValue: { answerHeldRoll: opts.answerHeldRoll } },
    ],
  });
  const fixture = TestBed.createComponent(AttackSheet);
  fixture.detectChanges();
  const el = fixture.nativeElement as HTMLElement;
  const button = (text: string) =>
    [...el.querySelectorAll('button')].find((b) => plain(b.textContent).includes(text));
  const s = {
    fixture,
    el,
    rollAttack,
    button,
    async settle() {
      await fixture.whenStable();
      fixture.detectChanges();
    },
    choose() {
      if (!opts.opportunity) {
        el.querySelector<HTMLInputElement>('input[name="attack-target"]')!.click();
        el.querySelector<HTMLInputElement>('input[name="attack-target"]')!.dispatchEvent(
          new KeyboardEvent('keydown', { key: 'Enter' }),
        );
      }
      fixture.detectChanges();
    },
    type(selector: string, value: string) {
      const field = el.querySelector<HTMLInputElement>(selector)!;
      field.value = value;
      field.dispatchEvent(new Event('input'));
      fixture.detectChanges();
    },
  };
  return s;
}

const notice =
  'Arquimago tem 2 reflexos. O d20 dos reflexos vem antes do ataque: com 8 ou mais, o ataque vai num reflexo.';
const dup = '[data-duplicate] input';
const attack = 'app-roll-picker input';

describe('AttackSheet: a target with duplicates (Reflexos)', () => {
  it('shows the count on the row and on the chosen target', () => {
    const s = setup();
    expect(plain(s.el.querySelector('.target')!.textContent)).toContain('2 reflexos');
    s.choose();
    expect(plain(s.el.querySelector('.chosen')!.textContent)).toContain('2 reflexos');
  });

  it("warns above the app's roll, which points to the notice, and sends no face", async () => {
    const s = setup();
    s.choose();
    const note = s.el.querySelector('[role="note"]')!;
    expect(plain(note.querySelector('p')!.textContent)).toBe(notice);
    expect(s.button('Rolar no app')!.getAttribute('aria-describedby')).toBe(note.id);
    expect(s.el.querySelector(dup)).toBeNull();
    s.button('Rolar no app')!.click();
    await s.settle();
    expect(s.rollAttack.mock.calls[0][11].duplicateD20Face).toBeUndefined();
  });

  it('asks for the die before the attack, waits for it and sends both', async () => {
    const s = setup({ diceMode: DiceMode.PHYSICAL });
    s.choose();
    const field = s.el.querySelector(dup)!;
    expect(plain(s.el.querySelector('[data-duplicate]')!.textContent)).toContain(
      'd20 dos reflexos Role este d20 antes do d20 do ataque. De 1 a 20.',
    );
    expect(field.getAttribute('aria-describedby')).toContain(
      s.el.querySelector('[role="note"]')!.id,
    );
    s.type(attack, '14');
    expect(s.button('Confirmar')!.textContent!.trim()).toBe('Confirmar');
    s.button('Confirmar')!.click();
    await s.settle();
    expect(s.rollAttack).not.toHaveBeenCalled();
    s.type(dup, '9');
    s.button('Confirmar 14')!.click();
    await s.settle();
    expect(s.rollAttack.mock.calls[0][5]).toEqual({ face: 14 });
    expect(s.rollAttack.mock.calls[0][11].duplicateD20Face).toBe(9);
  });

  it('says "dos d20" above the two d20 of advantage', () => {
    const s = setup({ diceMode: DiceMode.PHYSICAL, target: { rollMode: RollMode.ADVANTAGE } });
    s.choose();
    expect(plain(s.el.querySelector('[data-duplicate]')!.textContent)).toContain(
      'Role este d20 antes dos d20 do ataque.',
    );
  });

  it('takes "Digitar o resultado" to the die of the duplicates', async () => {
    const s = setup();
    s.choose();
    s.button('Digitar o resultado')!.click();
    await s.settle();
    expect(document.activeElement).toBe(s.el.querySelector(dup));
  });

  describe('a refusal on a screen older than the combat', () => {
    const run = async (row: object | null) => {
      const turnOptions = vi.fn().mockResolvedValue({
        attackTargets: row ? [{ attackKey: sword.key, targets: [target(row)] }] : [],
      });
      const s = setup({
        diceMode: DiceMode.PHYSICAL,
        target: { duplicates: 0, duplicateFrom: 0 },
        api: { turnOptions, rollAttack: vi.fn().mockRejectedValue(refusal()) },
      });
      s.choose();
      expect(s.el.querySelector(dup)).toBeNull();
      s.type(attack, '14');
      s.button('Confirmar')!.click();
      await s.settle();
      await s.settle();
      return s;
    };

    it('says why, shows the notice and the field with the focus, and keeps the number typed', async () => {
      const s = await run({});
      expect(plain(s.el.querySelector('[role="alert"]')!.textContent)).toContain(
        'O alvo tem reflexos: digite também o d20 dos reflexos. Nada foi gasto.',
      );
      expect(plain(s.el.querySelector('[role="note"] p')!.textContent)).toBe(notice);
      expect(document.activeElement).toBe(s.el.querySelector(dup));
      expect(s.el.querySelector<HTMLInputElement>(attack)!.value).toBe('14');
    });

    it('shows the field alone while the count is not known', async () => {
      const s = await run(null);
      expect(s.el.querySelector(dup)).not.toBeNull();
      expect(s.el.querySelector('[role="note"]')).toBeNull();
    });
  });

  it('has the notice and the field from the start on an opportunity attack', () => {
    const s = setup({ opportunity: true, diceMode: DiceMode.PHYSICAL });
    expect(plain(s.el.querySelector('[role="note"] p')!.textContent)).toBe(notice);
    expect(s.el.querySelector(dup)).not.toBeNull();
    expect(plain(s.el.querySelector('.chosen')!.textContent)).toContain('2 reflexos');
  });

  it('holds "Confirmar" of the two d20 until the die of the duplicates is there', async () => {
    const s = setup({ target: { rollMode: RollMode.ADVANTAGE } });
    s.choose();
    const id = s.el.querySelector('[role="note"]')!.id;
    for (const text of ['Rolar 2d20 no app', 'Digitar o resultado']) {
      expect(s.button(text)!.getAttribute('aria-describedby')).toBe(id);
    }
    s.button('Digitar o resultado')!.click();
    await s.settle();
    expect(document.activeElement).toBe(s.el.querySelector(dup));
    const [first, second] = s.el.querySelectorAll<HTMLInputElement>('app-multi-roll input');
    for (const [field, value] of [
      [first, '4'],
      [second, '14'],
    ] as const) {
      field.value = value;
      field.dispatchEvent(new Event('input'));
    }
    s.fixture.detectChanges();
    const confirm = s.button('Confirmar')!;
    expect(confirm.classList).toContain('pick__main--off');
    expect(s.el.querySelector('.type__num')).toBeNull();
    confirm.click();
    await s.settle();
    expect(s.rollAttack).not.toHaveBeenCalled();
    expect(plain(s.el.querySelector('[role="alert"]')!.textContent)).toContain(
      'O alvo tem reflexos: digite também o d20 dos reflexos. Nada foi gasto.',
    );
    s.type(dup, '9');
    expect(confirm.classList).not.toContain('pick__main--off');
    confirm.click();
    await s.settle();
    expect(s.rollAttack.mock.calls[0][5]).toEqual({ faces: [4, 14] });
    expect(s.rollAttack.mock.calls[0][11].duplicateD20Face).toBe(9);
  });

  it('forgets the face typed when the target is chosen again', async () => {
    const s = setup({ diceMode: DiceMode.PHYSICAL });
    s.choose();
    s.type(dup, '9');
    s.button('Trocar')!.click();
    await s.settle();
    s.choose();
    await s.settle();
    expect(s.el.querySelector<HTMLInputElement>(dup)!.value).toBe('');
  });

  it('makes another key when the face of the duplicates changes, the same when it does not', async () => {
    const rollAttack = vi.fn().mockRejectedValue(new ConnectError('lost', Code.Unavailable));
    const s = setup({ diceMode: DiceMode.PHYSICAL, api: { rollAttack } });
    s.choose();
    s.type(attack, '14');
    for (const face of ['9', '9', '10']) {
      s.type(dup, face);
      s.button('Confirmar 14')!.click();
      await s.settle();
    }
    const keys = rollAttack.mock.calls.map((c) => c[6]);
    expect(keys[1]).toBe(keys[0]);
    expect(keys[2]).not.toBe(keys[0]);
  });

  it('shows nothing and sends no face for a row with no duplicates', async () => {
    const s = setup({ diceMode: DiceMode.PHYSICAL, target: { duplicates: 0, duplicateFrom: 0 } });
    const label = 'app-duplicates-label:not([hidden])';
    expect(s.el.querySelector(label)).toBeNull();
    s.choose();
    expect(s.el.querySelector('[role="note"]')).toBeNull();
    expect(s.el.querySelector(dup)).toBeNull();
    expect(s.el.querySelector(label)).toBeNull();
    s.type(attack, '14');
    s.button('Confirmar')!.click();
    await s.settle();
    expect(s.rollAttack.mock.calls[0][11].duplicateD20Face).toBeUndefined();
  });

  it("throws the duplicates' d20 first in the tray", async () => {
    const play = vi.fn();
    const rolled = answer({ face: 9, struck: true, left: 2 });
    rolled.roll.d20!.physical = false;
    const s = setup({ result: rolled, play });
    s.choose();
    s.button('Rolar no app')!.click();
    await s.settle();
    expect(play.mock.calls[0][0].dice.map((d: { face: number }) => d.face)).toEqual([9, 14]);
  });

  it("throws the duplicates' d20 first when the answer of a held attack brings it", async () => {
    const play = vi.fn();
    const offer = create(HeldRollOfferSchema, {
      holdId: 'h',
      kind: HeldRollKind.WEAPON_ATTACK,
      d20: create(DiceRollSchema, {
        diceSides: 20,
        diceCount: 1,
        faces: [1],
        modifier: 6,
        total: 7,
      }),
      question: { case: 'lucky', value: { luckyIndex: 0 } },
      attackKey: sword.key,
      targetId: 'm',
    });
    const after = answer({ face: 9, struck: true, left: 2 });
    after.roll.d20 = create(DiceRollSchema, {
      diceSides: 20,
      diceCount: 1,
      faces: [12],
      modifier: 6,
      total: 18,
      rerolled: [{ index: 0, from: 1, to: 12, sourceKey: 'trait:lucky' }],
    });
    const answerHeldRoll = vi.fn().mockResolvedValue(heldAttackAnswer(after));
    const held = { ...answer(), roll: create(AttackRollSchema, { d20: offer.d20 }), held: offer };
    const s = setup({ result: held, play, answerHeldRoll, diceMode: DiceMode.APP });
    s.choose();
    s.button('Rolar no app')!.click();
    await s.settle();
    play.mockClear();
    s.button('Rolar de novo')!.click();
    await s.settle();
    expect(play.mock.calls[0][0].dice.map((d: { face: number }) => d.face)).toEqual([9, 12]);
  });

  describe('the result', () => {
    const rolled = async (duplicateRoll: object | undefined, outcome = AttackOutcome.MISS) => {
      const s = setup({ result: answer(duplicateRoll, outcome) });
      s.choose();
      s.button('Rolar no app')!.click();
      await s.settle();
      return { s, text: plain(s.el.querySelector('.result')!.textContent) };
    };

    it('says a duplicate was hit, with the neutral pill and no damage', async () => {
      const { s, text } = await rolled({
        face: 14,
        needed: 8,
        struck: true,
        destroyed: true,
        left: 1,
      });
      expect(text).toContain('Reflexosd20 dos reflexos: 14. O ataque foi num reflexo.');
      expect(plain(s.el.querySelector('.pill')!.textContent)).toBe('groupAcertou um reflexo');
      expect(s.el.querySelector('.pill--neutral')).not.toBeNull();
      expect(text).toContain('O reflexo se desfez. Resta 1.');
      expect(text).toContain('Sem dano: o ataque foi num reflexo.');
      expect(s.el.querySelector('.dmg')).toBeNull();
    });

    it('says a duplicate was struck and missed', async () => {
      const { text } = await rolled({ face: 11, struck: true, left: 2 });
      expect(text).toContain('Nenhum reflexo se desfez. Restam 2.');
      expect(text).toContain('Errou');
    });

    it('says the attack went to the target', async () => {
      const { text } = await rolled({ face: 4, left: 2 });
      expect(text).toContain('d20 dos reflexos: 4. O ataque foi no alvo.');
      expect(text).toContain('Sem dano: o ataque errou.');
      expect(text).not.toContain('Restam');
    });

    it('says the last one ended the spell', async () => {
      const { text } = await rolled({ face: 15, struck: true, destroyed: true, left: 0 });
      expect(text).toContain('Era o último reflexo: a magia acabou.');
    });

    it('reads an ordinary miss for who may not read the effect', async () => {
      const s = setup({ target: { duplicates: 0, duplicateFrom: 0 } });
      s.choose();
      expect(s.el.querySelector('[role="note"]')).toBeNull();
      s.button('Rolar no app')!.click();
      await s.settle();
      const text = plain(s.el.textContent);
      expect(text).toContain('Errou');
      expect(text).not.toContain('reflexo');
    });
  });
});
