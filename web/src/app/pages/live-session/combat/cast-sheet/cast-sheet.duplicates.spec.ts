import { create } from '@bufbuild/protobuf';
import { Code, ConnectError } from '@connectrpc/connect';
import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { MAT_DIALOG_DATA, MatDialogRef } from '@angular/material/dialog';

import { DiceMode, DicePreference } from '../../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import {
  AttackOutcome,
  DiceRollSchema,
  EncounterBlockedReason,
  EncounterBlockedSchema,
  SpellTargetResultSchema,
  TargetInReachSchema,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { DuplicateRollSchema } from '../../../../../gen/meurpg/play/v1/combat_rolls_pb';
import { ActionEconomy, SpellAttackType } from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { CombatClient } from '../../../../core/combat/combat-client';
import { fakeCombatClient } from '../../../../core/combat/combat-client-testing';
import { combatant, encounter } from '../../../../core/combat/combat-testing';
import { SpellCatalog } from '../../../../core/combat/spell-catalog';
import { RollAnimator } from '../../../../shared/roll-overlay/roll-animator';
import { CastSheet, type CastSheetData } from './cast-sheet';

const plain = (t: string | null | undefined) => (t ?? '').replace(/\s+/g, ' ').trim();
const people = [
  combatant({ id: 's', label: 'Sálvia' }),
  combatant({ id: 'm', label: 'Arquimago' }),
];
const attackSpell = {
  spell: { level: 0 },
  attackType: SpellAttackType.RANGED,
  damage: [],
  healBySlotLevel: {},
  higherLevel: [],
};
const row = (over: object = {}) =>
  create(TargetInReachSchema, {
    combatantId: 'm',
    label: 'Arquimago',
    duplicates: 2,
    duplicateFrom: 8,
    ...over,
  });
const d20 = (face: number) =>
  create(DiceRollSchema, {
    diceSides: 20,
    diceCount: 1,
    faces: [face],
    modifier: 7,
    total: face + 7,
  });
const result = (face: number, duplicate: object, outcome = AttackOutcome.MISS) =>
  create(SpellTargetResultSchema, {
    combatantId: 'm',
    outcome,
    attackRoll: d20(face),
    duplicateRoll: create(DuplicateRollSchema, duplicate),
  });

function open(
  opts: {
    diceMode?: DiceMode;
    target?: object;
    spellKey?: string;
    darts?: number;
    cast?: object;
    api?: object;
    play?: (show: unknown) => void;
    also?: object;
  } = {},
) {
  TestBed.resetTestingModule();
  const castSpell = vi.fn().mockResolvedValue({
    encounter: encounter({ combatants: people }),
    cast: {
      spellKey: opts.spellKey ?? 'spell:fire-bolt',
      targets: [],
      pendingDamages: [],
      metamagicKeys: [],
      concentrationEndedSpellKey: '',
      ...opts.cast,
    },
    summoned: [],
  });
  const spellKey = opts.spellKey ?? 'spell:fire-bolt';
  const data = {
    campaignId: 'c',
    encounterId: 'enc',
    casterId: 's',
    round: 1,
    spellKey,
    name: 'Raio de Fogo',
    level: opts.darts ? 2 : 0,
    concentration: false,
    cantripDice: '',
    economy: ActionEconomy.ACTION,
    slots: opts.darts ? [{ level: 2, free: 2, pact: false }] : [],
    usage: opts.darts ? [{ level: 2, total: 2, used: 0 }] : [],
    pact: null,
    targets: {
      weaponBonuses: [],
      spellKey,
      maxTargets: opts.darts ? 0 : 1,
      targets: [row(opts.target), ...(opts.also ? [row(opts.also)] : [])],
      darts: opts.darts ? [{ slotLevel: 2, darts: opts.darts }] : [],
    },
    shieldFree: null,
    shieldName: '',
    attackBonus: 7,
    diceMode: opts.diceMode ?? DiceMode.PLAYERS_CHOOSE,
    preference: DicePreference.APP,
    state: { encounter: signal(encounter({ combatants: people })), apply: vi.fn() },
  } as unknown as CastSheetData;
  TestBed.configureTestingModule({
    providers: [
      { provide: CombatClient, useValue: fakeCombatClient({ castSpell, ...opts.api }) },
      { provide: SpellCatalog, useValue: { details: () => Promise.resolve(attackSpell) } },
      { provide: RollAnimator, useValue: { play: opts.play ?? vi.fn() } },
      { provide: MAT_DIALOG_DATA, useValue: data },
      { provide: MatDialogRef, useValue: { close: vi.fn() } },
    ],
  });
  const fixture = TestBed.createComponent(CastSheet);
  const el = fixture.nativeElement as HTMLElement;
  const settle = async () => {
    for (let i = 0; i < 3; i++) {
      fixture.detectChanges();
      await fixture.whenStable();
    }
  };
  const button = (text: string) =>
    [...el.querySelectorAll('button')].find((b) => plain(b.textContent).includes(text))!;
  const type = (selector: string, value: string) => {
    const field = el.querySelector<HTMLInputElement>(selector)!;
    field.value = value;
    field.dispatchEvent(new Event('input'));
    fixture.detectChanges();
  };
  const choose = async () => {
    await settle();
    el.querySelector<HTMLInputElement>('app-cast-targets input')!.click();
    await settle();
  };
  return { el, castSpell, settle, button, type, choose };
}

const dup = '[data-duplicate] input';
const attack = 'app-roll-picker input';

describe('CastSheet: a spell attack against a target with duplicates', () => {
  it('shows the count on the target and warns above the roll, which points to the notice', async () => {
    const s = open();
    await s.choose();
    expect(plain(s.el.querySelector('app-cast-targets')!.textContent)).toContain('2 reflexos');
    const note = s.el.querySelector('[role="note"]')!;
    expect(plain(note.querySelector('p')!.textContent)).toContain('Arquimago tem 2 reflexos.');
    expect(s.button('Conjurar e rolar no app').getAttribute('aria-describedby')).toBe(note.id);
  });

  it('types the die of the duplicates before the spell d20 and sends both', async () => {
    const s = open({ diceMode: DiceMode.PHYSICAL });
    await s.choose();
    s.type(attack, '12');
    s.button('Confirmar').click();
    await s.settle();
    expect(s.castSpell).not.toHaveBeenCalled();
    s.type(dup, '5');
    s.button('Confirmar 12').click();
    await s.settle();
    expect(s.castSpell.mock.calls[0][12].duplicateD20Face).toBe(5);
  });

  describe('typed rays', () => {
    const rays = { spellKey: 'spell:scorching-ray', darts: 2, diceMode: DiceMode.PHYSICAL };
    const give = async (s: ReturnType<typeof open>, n: number) => {
      await s.settle();
      for (let i = 0; i < n; i++) {
        s.el.querySelector<HTMLButtonElement>('button[aria-label^="Pôr um raio"]')!.click();
        await s.settle();
      }
    };
    const rows = (s: ReturnType<typeof open>) =>
      [...s.el.querySelectorAll('app-ray-roll li .ray__n')].map((r) => plain(r.textContent));
    const fill = (s: ReturnType<typeof open>, faces: string[]) =>
      faces.forEach((face, i) => {
        const field = s.el.querySelectorAll<HTMLInputElement>('app-ray-roll input')[i];
        field.value = face;
        field.dispatchEvent(new Event('input'));
      });

    it('asks the d20 of the duplicates before each ray, each once, under one notice', async () => {
      const s = open(rays);
      await give(s, 2);
      expect(rows(s)).toEqual([
        'Reflexos · raio 1, Arquimago',
        'Raio 1 · Arquimago',
        'Reflexos · raio 2, Arquimago',
        'Raio 2 · Arquimago',
      ]);
      expect(s.el.querySelectorAll('app-duplicates-notice')).toHaveLength(1);
      expect(s.el.querySelector('app-extra-dice')).toBeNull();
      fill(s, ['14', '9', '3', '17']);
      await s.settle();
      s.button('Confirmar os 2 raios').click();
      await s.settle();
      expect(s.castSpell.mock.calls[0][6]).toEqual({ rays: [[9], [17]], duplicates: [14, 3] });
      expect(s.castSpell.mock.calls[0][12]?.duplicateD20Face).toBeUndefined();
    });

    it('draws the rows after the refusal of an older screen, and keeps the d20 typed', async () => {
      const castSpell = vi.fn().mockRejectedValue(
        new ConnectError('dup', Code.FailedPrecondition, undefined, [
          {
            desc: EncounterBlockedSchema,
            value: { reason: EncounterBlockedReason.DUPLICATE_ROLL_NEEDED },
          },
        ]),
      );
      const turnOptions = vi.fn().mockResolvedValue({
        spellTargets: [{ spellKey: 'spell:scorching-ray', targets: [row()] }],
      });
      const s = open({
        ...rays,
        target: { duplicates: 0, duplicateFrom: 0 },
        api: { castSpell, turnOptions },
      });
      await give(s, 2);
      fill(s, ['9', '17']);
      await s.settle();
      s.button('Confirmar os 2 raios').click();
      await s.settle();
      await s.settle();
      expect(plain(s.el.querySelector('[role="alert"]')!.textContent)).toContain(
        'digite também o d20 dos reflexos',
      );
      expect(
        [...s.el.querySelectorAll<HTMLInputElement>('app-ray-roll input')].map((f) => f.value),
      ).toEqual(['', '9', '', '17']);
      expect(s.el.querySelectorAll('app-duplicates-notice')).toHaveLength(1);
      expect(document.activeElement).toBe(s.el.querySelector('app-ray-roll input'));
    });
  });

  it('shows the field after the refusal of an older screen, with the focus', async () => {
    const castSpell = vi.fn().mockRejectedValue(
      new ConnectError('dup', Code.FailedPrecondition, undefined, [
        {
          desc: EncounterBlockedSchema,
          value: { reason: EncounterBlockedReason.DUPLICATE_ROLL_NEEDED },
        },
      ]),
    );
    const turnOptions = vi
      .fn()
      .mockResolvedValue({ spellTargets: [{ spellKey: 'spell:fire-bolt', targets: [row()] }] });
    const s = open({
      diceMode: DiceMode.PHYSICAL,
      target: { duplicates: 0, duplicateFrom: 0 },
      api: { castSpell, turnOptions },
    });
    await s.choose();
    expect(s.el.querySelector(dup)).toBeNull();
    s.type(attack, '12');
    s.button('Confirmar').click();
    await s.settle();
    await s.settle();
    expect(plain(s.el.querySelector('[role="alert"]')!.textContent)).toContain(
      'O alvo tem reflexos: digite também o d20 dos reflexos. Nada foi gasto.',
    );
    expect(s.el.querySelector('[role="note"]')).not.toBeNull();
    expect(document.activeElement).toBe(s.el.querySelector(dup));
    expect(s.el.querySelector<HTMLInputElement>(attack)!.value).toBe('12');
  });

  it('tells a hit duplicate in the result, with no damage', async () => {
    const s = open({
      cast: {
        targets: [result(14, { face: 14, struck: true, destroyed: true, left: 1 })],
      },
    });
    await s.choose();
    s.button('Conjurar e rolar no app').click();
    await s.settle();
    const text = plain(s.el.querySelector('app-cast-result')!.textContent);
    expect(text).toContain('d20 dos reflexos: 14. O ataque foi num reflexo.');
    expect(text).toContain('Acertou um reflexo');
    expect(text).toContain('O reflexo se desfez. Resta 1.');
    expect(text).toContain('Sem dano: o ataque foi num reflexo.');
  });

  it('lists each ray in two lines, under one head with the duplicates left', async () => {
    const s = open({
      spellKey: 'spell:scorching-ray',
      darts: 3,
      cast: {
        spellKey: 'spell:scorching-ray',
        targets: [
          result(15, { face: 14, struck: true, destroyed: true, left: 2 }),
          result(4, { face: 9, struck: true, left: 2 }),
          result(18, { face: 3, left: 2 }, AttackOutcome.HIT),
        ],
      },
    });
    await s.settle();
    for (let i = 0; i < 3; i++) {
      s.el.querySelector<HTMLButtonElement>('[aria-label="Pôr um raio em Arquimago"]')!.click();
      await s.settle();
    }
    expect(s.el.querySelectorAll('[role="note"]')).toHaveLength(1);
    expect(s.el.querySelector(dup)).toBeNull();
    s.button('Conjurar e rolar no app').click();
    await s.settle();
    const text = plain(s.el.querySelector('app-cast-result')!.textContent);
    expect(text).toContain('Arquimagogroup2 reflexos');
    expect(text).toContain('Raio 1 · d20 dos reflexos: 14, foi num reflexo');
    expect(text).toContain('15 + 7 = 22 · acertou o reflexo, que se desfez');
    expect(text).toContain('4 + 7 = 11 · errou');
    expect(text).toContain('Raio 3 · d20 dos reflexos: 3, foi no alvo');
    expect(text).toContain('18 + 7 = 25 · acertou');
  });

  it('shows nothing and sends no face for a row with no duplicates', async () => {
    const s = open({ diceMode: DiceMode.PHYSICAL, target: { duplicates: 0, duplicateFrom: 0 } });
    await s.choose();
    expect(plain(s.el.querySelector('app-cast-targets')!.textContent)).not.toContain('reflexo');
    expect(s.el.querySelector('[role="note"]')).toBeNull();
    expect(s.el.querySelector(dup)).toBeNull();
    s.type(attack, '12');
    s.button('Confirmar 12').click();
    await s.settle();
    expect(s.castSpell.mock.calls[0][12].duplicateD20Face).toBeUndefined();
  });

  it('forgets the face typed when the target changes', async () => {
    const s = open({ diceMode: DiceMode.PHYSICAL, also: { combatantId: 's', label: 'Sálvia' } });
    await s.choose();
    s.type(dup, '5');
    s.el.querySelectorAll<HTMLInputElement>('app-cast-targets input')[1].click();
    await s.settle();
    expect(s.el.querySelector<HTMLInputElement>(dup)!.value).toBe('');
    s.type(attack, '12');
    expect(s.button('Confirmar').classList).toContain('pick__main--off');
  });

  const faces = (play: ReturnType<typeof vi.fn>) =>
    play.mock.calls[0][0].dice.map((d: { face: number }) => d.face);

  it("throws the duplicates' d20 first in the tray", async () => {
    const play = vi.fn();
    const s = open({ play, cast: { targets: [result(14, { face: 9, struck: true, left: 2 })] } });
    await s.choose();
    s.button('Conjurar e rolar no app').click();
    await s.settle();
    expect(faces(play)).toEqual([9, 14]);
  });

  it("throws each ray's duplicates' d20 right before its own d20", async () => {
    const play = vi.fn();
    const s = open({
      play,
      cast: {
        targets: [
          result(15, { face: 14, struck: true, left: 2 }),
          result(4, { face: 9, struck: true, left: 2 }),
        ],
      },
    });
    await s.choose();
    s.button('Conjurar e rolar no app').click();
    await s.settle();
    expect(faces(play)).toEqual([14, 15, 9, 4]);
    expect(play.mock.calls[0][0].line).toBe('d20 dos reflexos: 14, 9');
  });
});
