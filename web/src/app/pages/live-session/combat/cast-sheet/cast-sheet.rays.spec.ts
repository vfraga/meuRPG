// A spell that is several attack rolls, with physical dice: one typed d20 (or pair) for each ray (#947, RN-18).
import { create } from '@bufbuild/protobuf';
import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { MAT_DIALOG_DATA, MatDialogRef } from '@angular/material/dialog';
import { Code, ConnectError } from '@connectrpc/connect';

import { DiceMode, DicePreference } from '../../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import {
  CoverDegree,
  CoverSource,
  SpellCastSchema,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { RollMode } from '../../../../../gen/meurpg/play/v1/combat_rolls_pb';
import {
  ActionEconomy,
  MetamagicOptionSchema,
  SpellAttackType,
} from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { MasterRule } from '../../../../../gen/meurpg/play/v1/rule_warning_pb';
import { CombatClient } from '../../../../core/combat/combat-client';
import { fakeCombatClient } from '../../../../core/combat/combat-client-testing';
import { combatant, encounter } from '../../../../core/combat/combat-testing';
import { answerWarnings, warningError } from '../../../../shared/rule-warning/rule-warning-testing';
import { nextTurn } from '../../../../../test-settle';
import { SpellCatalog } from '../../../../core/combat/spell-catalog';
import { CastSheet, type CastSheetData } from './cast-sheet';

const plain = (t: string | null | undefined) => (t ?? '').replace(/\s+/g, ' ').trim();

function tgt(id: string, label: string, rollMode: RollMode = RollMode.NORMAL) {
  return {
    combatantId: id,
    label,
    state: 1,
    cover: CoverDegree.NONE,
    coverSource: CoverSource.UNSPECIFIED,
    tooFar: false,
    untargetable: false,
    distanceFt: 30,
    rollMode,
    sources: [],
    criticalOnHit: false,
  };
}

interface Opts {
  diceMode?: DiceMode;
  targets?: ReturnType<typeof tgt>[];
  /** A spell of several targets with one attack roll each, not Raio Ardente's rays. */
  multi?: boolean;
  /** A spell of one target and one attack roll, cast by a caster who knows Twinned Spell. */
  twinned?: boolean;
  /** What the server answers each cast with. */
  refusal?: unknown;
  /** The master casts, who may pick any mode. */
  master?: boolean;
}

/** The server's refusal of a ray's dice, word for word (`d20With`, backend/internal/play/combat_advantage.go; the ray it
 * names is asserted by `TestCastScorchingRayTakesTheFacesEachTargetsModeAsks` in ray_rolls_test.go, whose prone goblin
 * answers "ray_rolls[1]:"). */
const takes = (ray: number, n: 1 | 2) =>
  new ConnectError(
    `ray_rolls[${ray}]: the roll takes ${n} d20: type ${n} face(s) in d20_faces`,
    Code.InvalidArgument,
  );

async function open(opts: Opts = {}) {
  TestBed.resetTestingModule();
  const castSpell = vi.fn().mockRejectedValue(opts.refusal ?? new Error('recusado'));
  const several = opts.multi || opts.twinned;
  const key = several ? 'spell:two-bolts' : 'spell:scorching-ray';
  const targets = opts.targets ?? [tgt('a', 'Goblin'), tgt('b', 'Esqueleto')];
  const combat = signal(
    encounter({ combatants: [combatant({ id: 'm', label: 'Mago' })] } as never),
  );
  const data = {
    campaignId: 'c',
    encounterId: 'enc',
    casterId: 'm',
    round: 1,
    spellKey: key,
    name: several ? 'Raio Duplo' : 'Raio Ardente',
    level: 2,
    concentration: false,
    cantripDice: '',
    economy: ActionEconomy.ACTION,
    slots: [{ level: 2, pact: false, free: 2 }],
    usage: [{ level: 2, total: 2, used: 0 }],
    pact: null,
    targets: {
      spellKey: key,
      targets,
      weaponBonuses: [],
      maxTargets: opts.multi ? 2 : opts.twinned ? 1 : 0,
      extraTargetPerLevel: false,
      darts: several ? [] : [{ slotLevel: 2, darts: 3 }],
    },
    metamagic: opts.twinned
      ? [
          create(MetamagicOptionSchema, {
            key: 'feature:metamagic-twinned-spell',
            namePt: 'Magia Duplicada',
            cost: 2,
            summaryPt: 'Um segundo alvo',
            allowed: true,
          }),
        ]
      : [],
    sorceryPoints: opts.twinned ? { left: 5, total: 5 } : null,
    shieldFree: null,
    shieldName: 'Escudo Arcano',
    attackBonus: 7,
    diceMode: opts.diceMode ?? DiceMode.PHYSICAL,
    preference: DicePreference.APP,
    master: opts.master,
    state: {
      encounter: combat,
      apply: vi.fn(),
    },
  } as unknown as CastSheetData;
  TestBed.configureTestingModule({
    providers: [
      { provide: MAT_DIALOG_DATA, useValue: data },
      { provide: MatDialogRef, useValue: { close: () => undefined } },
      { provide: CombatClient, useValue: fakeCombatClient({ castSpell }) },
      {
        provide: SpellCatalog,
        useValue: {
          details: () =>
            Promise.resolve({
              spell: { level: 2 },
              attackType: SpellAttackType.RANGED,
              healBySlotLevel: {},
              damage: [],
              higherLevel: [],
            }),
        },
      },
    ],
  });
  const fixture = TestBed.createComponent(CastSheet);
  const el = fixture.nativeElement as HTMLElement;
  const settle = async () => {
    fixture.detectChanges();
    await fixture.whenStable();
    fixture.detectChanges();
  };
  await settle();
  const buttons = () => [...el.querySelectorAll<HTMLButtonElement>('button')];
  const button = (name: string) =>
    buttons().find((b) => plain(b.textContent) === name || b.getAttribute('aria-label') === name);
  const press = async (name: string) => {
    button(name)!.click();
    await settle();
  };
  /** "Pôr um raio em X", `n` times. */
  const give = async (label: string, n: number) => {
    for (let i = 0; i < n; i++) {
      await press(`Pôr um raio em ${label}`);
    }
  };
  const take = (label: string) => press(`Tirar um raio de ${label}`);
  const pick = async (label: string) => {
    [...el.querySelectorAll<HTMLElement>('app-cast-targets label')]
      .find((l) => l.textContent!.includes(label))!
      .querySelector('input')!
      .click();
    await settle();
  };
  const mode = async (word: string) => {
    [...el.querySelectorAll<HTMLElement>('.radio')]
      .find((r) => r.textContent!.includes(word))!
      .querySelector('input')!
      .click();
    await settle();
  };
  const rows = () => [
    ...el.querySelectorAll<HTMLElement>('ul[aria-label="O d20 de cada raio"] li'),
  ];
  const fields = () => rows().flatMap((r) => [...r.querySelectorAll<HTMLInputElement>('input')]);
  const type = async (field: HTMLInputElement, value: string) => {
    field.value = value;
    field.dispatchEvent(new Event('input'));
    await settle();
  };
  const fillAll = async (values: readonly string[]) => {
    for (const [i, v] of values.entries()) {
      await type(fields()[i], v);
    }
  };
  const text = () => plain(el.textContent);
  const values = () => fields().map((f) => f.value);
  const reasonField = () => el.querySelector<HTMLInputElement>('.reason__field');
  /** Waits for the refused cast to be on screen. */
  const refused = async () => {
    confirm()!.click();
    await vi.waitFor(() => {
      fixture.detectChanges();
      expect(el.querySelector('[role="alert"]')).not.toBeNull();
    });
    await settle();
  };
  const alert = () =>
    plain(el.querySelector('[role="alert"]')?.textContent).replace(/^error ?/, '');
  const confirm = () => buttons().find((b) => plain(b.textContent).startsWith('Confirmar os'));
  /** The combat is read again: a new object with the same combatants. */
  const update = async () => {
    combat.set({ ...combat(), revision: combat().revision + 1 });
    await settle();
  };
  return {
    update,
    fixture,
    el,
    castSpell,
    button,
    press,
    give,
    take,
    pick,
    mode,
    rows,
    fields,
    type,
    fillAll,
    text,
    confirm,
    settle,
    values,
    reasonField,
    refused,
    alert,
  };
}

describe('CastSheet: a typed d20 for each ray', () => {
  it('asks one d20 for each ray, in the order of the targets and of their rays', async () => {
    const s = await open();
    await s.give('Goblin', 2);
    await s.give('Esqueleto', 1);
    expect(s.text()).toContain('Role 3d20 para Raio Ardente (+7)');
    expect(s.text()).toContain('Um d20 para cada raio, na ordem dos raios (1 a 20 cada).');
    expect(s.rows().map((r) => plain(r.querySelector('.ray__n')?.textContent))).toEqual([
      'Raio 1 · Goblin',
      'Raio 2 · Goblin',
      'Raio 3 · Esqueleto',
    ]);
    expect(plain(s.rows()[0].textContent)).toContain('1 a 20');
    expect(s.confirm()!.getAttribute('aria-disabled')).toBe('true');
    expect(s.text()).toContain('Faltam o d20 do raio 1, o do raio 2 e o do raio 3.');

    await s.fillAll(['15', '24']);
    expect(plain(s.rows()[0].textContent)).toContain('15 + 7 = 22');
    expect(plain(s.rows()[1].textContent)).toContain('Digite um número de 1 a 20');
    expect(s.text()).toContain('Faltam o d20 do raio 2 e o do raio 3.');
    await s.fillAll(['15', '4']);
    expect(s.text()).toContain('Falta o d20 do raio 3.');
    await s.fillAll(['15', '4', '18']);
    expect(plain(s.confirm()!.textContent)).toBe('Confirmar os 3 raios');
    s.confirm()!.click();
    await s.settle();
    const args = s.castSpell.mock.calls[0];
    expect(args[5]).toEqual([
      { combatantId: 'a', darts: 2 },
      { combatantId: 'b', darts: 1 },
    ]);
    expect(args[6]).toEqual({ rays: [[15], [4], [18]] });
  });

  it('waits with the sheet’s sentence while not every ray has a target, showing the given ones', async () => {
    const s = await open();
    await s.give('Goblin', 2);
    expect(s.rows()).toHaveLength(2);
    await s.fillAll(['10', '11']);
    expect(s.confirm()!.getAttribute('aria-disabled')).toBe('true');
    expect(s.text()).toContain('Distribua todos os raios: 2 de 3.');
    s.confirm()!.click();
    expect(s.castSpell).not.toHaveBeenCalled();
  });

  it('empties only the field of the ray moved to another target', async () => {
    const s = await open();
    await s.give('Goblin', 2);
    await s.give('Esqueleto', 1);
    await s.fillAll(['15', '4', '18']);
    await s.take('Goblin');
    await s.give('Esqueleto', 1);
    expect(s.rows().map((r) => plain(r.querySelector('.ray__n')?.textContent))).toEqual([
      'Raio 1 · Goblin',
      'Raio 2 · Esqueleto',
      'Raio 3 · Esqueleto',
    ]);
    expect(s.fields().map((f) => f.value)).toEqual(['15', '18', '']);
  });

  it('asks two d20 a ray with advantage, saying which counts, and empties them on a new mode', async () => {
    const s = await open({
      targets: [tgt('a', 'Goblin', RollMode.ADVANTAGE)],
    });
    await s.give('Goblin', 3);
    expect(s.fields()).toHaveLength(6);
    expect(s.text()).toContain('Role 6d20 para Raio Ardente (+7)');
    await s.fillAll(['9', '15', '3', '4', '5', '6']);
    expect(plain(s.rows()[0].textContent)).toContain('Conta o maior: 15 + 7 = 22');
    await s.mode('Normal');
    const reason = s.el.querySelector<HTMLInputElement>('.reason__field')!;
    await s.type(reason, 'fumaça');
    expect(s.fields().map((f) => f.value)).toEqual(['', '', '']);
  });

  it('keeps what was typed after a refusal, and the retry key stays until the faces change', async () => {
    const s = await open();
    await s.give('Goblin', 3);
    await s.fillAll(['15', '4', '18']);
    /** Confirms and waits for the refused answer to be on screen, so the next tap is not dropped as busy. */
    const send = async () => {
      s.confirm()!.click();
      await vi.waitFor(() => {
        s.fixture.detectChanges();
        expect(s.confirm()!.getAttribute('aria-disabled')).not.toBe('true');
        expect(s.el.querySelector('[role="alert"]')).not.toBeNull();
      });
    };
    await send();
    expect(s.fields().map((f) => f.value)).toEqual(['15', '4', '18']);
    await send();
    await s.type(s.fields()[2], '19');
    await send();
    const keys = s.castSpell.mock.calls.map((c) => c[7]);
    expect(keys[1]).toBe(keys[0]);
    expect(keys[2]).not.toBe(keys[0]);
  });

  it('offers the two buttons first where the player chooses, and typing opens the rows', async () => {
    const s = await open({ diceMode: DiceMode.PLAYERS_CHOOSE });
    await s.give('Goblin', 3);
    expect(s.text()).toContain('Conjurar e rolar no app');
    expect(s.rows()).toHaveLength(0);
    await s.press('Digitar o resultado');
    expect(s.rows()).toHaveLength(3);
  });

  it('asks a d20 for each target of a spell that attacks several', async () => {
    const s = await open({ multi: true });
    await s.pick('Goblin');
    await s.pick('Esqueleto');
    await s.fillAll(['12', '8']);
    s.confirm()!.click();
    await s.settle();
    expect(s.castSpell.mock.calls[0][6]).toEqual({ rays: [[12], [8]] });
  });

  it('holds typed rays back while targets suggest different modes and none is picked', async () => {
    const s = await open({
      targets: [tgt('a', 'Goblin'), tgt('b', 'Esqueleto', RollMode.DISADVANTAGE)],
    });
    await s.give('Goblin', 2);
    await s.give('Esqueleto', 1);
    await s.fillAll(['12', '8', '3']);
    expect(s.confirm()!.getAttribute('aria-disabled')).toBe('true');
    expect(s.text()).toContain('Com dados físicos, escolha um alvo por vez.');
  });

  it('gives the ray the server names, and each one after it, the d20s it takes', async () => {
    const s = await open({
      targets: [tgt('a', 'Goblin', RollMode.DISADVANTAGE)],
      refusal: takes(1, 1),
    });
    await s.give('Goblin', 3);
    await s.fillAll(['17', '8', '2', '19', '5', '6']);
    await s.refused();
    expect(s.values()).toEqual(['17', '8', '', '']);
    expect(s.alert()).toBe('Os raios 2 e 3 levam só um d20 cada: digite de novo.');
    expect(s.text()).not.toContain('ray_rolls');
    expect(document.activeElement).toBe(s.fields()[2]);
    expect(s.text()).toContain('Role 4d20 para Raio Ardente (+7)');
    await s.fillAll(['17', '8', '12', '13']);
    await s.refused();
    const last = s.castSpell.mock.calls[s.castSpell.mock.calls.length - 1];
    expect(last[6]).toEqual({ rays: [[17, 8], [12], [13]] });
    expect(last[10]).toBeUndefined();
  });

  it('asks the second d20 the server says, keeping the face already typed for the rays after it', async () => {
    const s = await open({ targets: [tgt('a', 'Goblin')], refusal: takes(1, 2) });
    await s.give('Goblin', 3);
    await s.fillAll(['15', '4', '18']);
    await s.refused();
    expect(s.values()).toEqual(['15', '', '', '18', '']);
    expect(s.alert()).toBe('Os raios 2 e 3 levam dois d20 cada: digite os dois de cada um.');
    expect(document.activeElement).toBe(s.fields()[1]);
  });

  it('names one ray alone, and forgets the refusal when the rays change', async () => {
    const s = await open({
      targets: [tgt('a', 'Goblin', RollMode.ADVANTAGE), tgt('b', 'Esqueleto', RollMode.ADVANTAGE)],
      refusal: takes(2, 1),
    });
    await s.give('Goblin', 3);
    await s.fillAll(['1', '2', '3', '4', '5', '6']);
    await s.refused();
    expect(s.values()).toEqual(['1', '2', '3', '4', '']);
    expect(s.alert()).toBe('Este raio leva só um d20: digite de novo.');
    await s.take('Goblin');
    await s.give('Esqueleto', 1);
    expect(s.fields()).toHaveLength(6);
    expect(s.el.querySelector('[role="alert"]')).toBeNull();
  });

  it('keeps the sentence, the counts and the faces when the combat is read again', async () => {
    const s = await open({
      targets: [tgt('a', 'Goblin', RollMode.DISADVANTAGE)],
      refusal: takes(1, 1),
    });
    await s.give('Goblin', 3);
    await s.fillAll(['17', '8', '2', '19', '5', '6']);
    await s.refused();
    await s.fillAll(['17', '8', '12']);
    await s.update();
    expect(s.alert()).toBe('Os raios 2 e 3 levam só um d20 cada: digite de novo.');
    expect(s.values()).toEqual(['17', '8', '12', '']);
    expect(s.text()).toContain('Falta o d20 do raio 3.');
  });

  describe('a mode tapped away and back to what every target suggests', () => {
    /** A caster under Zombaria Viciosa: every target suggests disadvantage. */
    const mocked = [
      tgt('a', 'Goblin', RollMode.DISADVANTAGE),
      tgt('b', 'Esqueleto', RollMode.DISADVANTAGE),
    ];

    it.each([
      ['player', false],
      ['master', true],
    ])('goes as no mode with typed rays (%s)', async (_who, master) => {
      const s = await open({ targets: mocked, master });
      await s.give('Goblin', 3);
      await s.mode('Normal');
      await s.mode('Desvantagem');
      expect(s.reasonField()).toBeNull();
      await s.fillAll(['17', '8', '2', '19', '5', '6']);
      s.confirm()!.click();
      await s.settle();
      expect(s.castSpell).toHaveBeenCalledTimes(1);
      expect(s.castSpell.mock.calls[0][10]).toBeUndefined();
    });

    it.each([
      ['player', false],
      ['master', true],
    ])('goes as no mode with the app’s button (%s)', async (_who, master) => {
      const s = await open({ targets: mocked, master, diceMode: DiceMode.PLAYERS_CHOOSE });
      await s.give('Goblin', 3);
      await s.mode('Normal');
      await s.mode('Desvantagem');
      [...s.el.querySelectorAll<HTMLButtonElement>('button')]
        .find((b) => b.textContent!.includes('Conjurar e rolar no app'))!
        .click();
      await s.settle();
      expect(s.castSpell).toHaveBeenCalledTimes(1);
      expect(s.castSpell.mock.calls[0][10]).toBeUndefined();
    });
  });

  it('asks one more d20 for the second target of a Twinned Spell, after the first', async () => {
    const s = await open({
      twinned: true,
      targets: [tgt('a', 'Goblin'), tgt('b', 'Esqueleto')],
    });
    [
      ...s.el.querySelectorAll<HTMLInputElement>('app-metamagic-picker input[type=checkbox]'),
    ][0].click();
    await s.settle();
    await s.pick('Goblin');
    [...s.el.querySelectorAll<HTMLInputElement>('app-metamagic-picker app-resource-pick input')]
      .find((i) => i.closest('label')!.textContent!.includes('Esqueleto'))!
      .click();
    await s.settle();
    expect(s.rows().map((r) => plain(r.querySelector('.ray__n')?.textContent))).toEqual([
      'Raio 1 · Goblin',
      'Raio 2 · Esqueleto',
    ]);
    await s.fillAll(['12', '8']);
    s.confirm()!.click();
    await s.settle();
    expect(s.castSpell.mock.calls[0][5]).toEqual([{ combatantId: 'a', darts: 0 }]);
    expect(s.castSpell.mock.calls[0][6]).toEqual({ rays: [[12], [8]] });
  });

  it('keeps the rows, and the focus in the reason, while the mode waits for its reason', async () => {
    const s = await open({ diceMode: DiceMode.PLAYERS_CHOOSE });
    await s.give('Goblin', 3);
    await s.press('Digitar o resultado');
    await s.mode('Desvantagem');
    const reason = s.reasonField()!;
    reason.focus();
    for (const typed of ['f', 'fu']) {
      await s.type(reason, typed);
      await s.settle();
      expect(document.activeElement).toBe(reason);
      expect(s.rows()).toHaveLength(3);
    }
  });

  it('holds the confirm, with what it waits for, until the reason is written', async () => {
    const s = await open();
    await s.give('Goblin', 3);
    await s.mode('Desvantagem');
    expect(s.rows()).toHaveLength(3);
    await s.fillAll(['9', '15', '3', '4', '5', '6']);
    expect(s.confirm()!.getAttribute('aria-disabled')).toBe('true');
    expect(s.text()).toContain('Escreva o motivo antes de confirmar.');
  });

  /** The first target listed is disadvantaged, the other is not. */
  const mixedTargets = () =>
    open({
      targets: [tgt('a', 'Goblin', RollMode.DISADVANTAGE), tgt('b', 'Esqueleto')],
    });

  it('asks the reason of a pick that differs from any target’s suggested mode', async () => {
    const s = await mixedTargets();
    await s.give('Goblin', 2);
    await s.give('Esqueleto', 1);
    await s.mode('Desvantagem');
    expect(s.reasonField()).not.toBeNull();
    await s.fillAll(['12', '8', '3', '4', '5', '6']);
    expect(s.confirm()!.getAttribute('aria-disabled')).toBe('true');
    await s.type(s.reasonField()!, 'fumaça');
    expect(s.confirm()!.getAttribute('aria-disabled')).not.toBe('true');
  });

  it.each(['Normal', 'Vantagem'])(
    'blocks %s, better than what one of the targets suggests',
    async (word) => {
      const s = await mixedTargets();
      await s.give('Goblin', 2);
      await s.give('Esqueleto', 1);
      await s.mode(word);
      expect(s.text()).toContain(`Só o mestre dá ${word} aqui.`);
      await s.fillAll(['12', '8', '3', '4', '5', '6'].slice(0, s.fields().length));
      expect(s.confirm()!.getAttribute('aria-disabled')).toBe('true');
    },
  );

  it('says under the steppers that every ray has a target', async () => {
    const s = await open();
    await s.give('Goblin', 3);
    expect(s.text()).toContain('3 de 3 raios distribuídos.');
  });

  it('says above the app’s button how many rays still have no target', async () => {
    const s = await open({ diceMode: DiceMode.PLAYERS_CHOOSE });
    await s.give('Goblin', 2);
    expect(plain(s.el.querySelector('.missing')?.textContent)).toContain(
      'Distribua todos os raios: 2 de 3.',
    );
  });

  it('empties the fields when the mode goes back to the suggested one, with no reason to write', async () => {
    const s = await open({ targets: [tgt('a', 'Goblin', RollMode.ADVANTAGE)] });
    await s.give('Goblin', 3);
    await s.fillAll(['9', '15', '3', '4', '5', '6']);
    await s.mode('Normal');
    await s.mode('Vantagem');
    expect(s.values()).toEqual(['', '', '', '', '', '']);
  });

  it('keeps no face when a suggested single d20 becomes a pair', async () => {
    const s = await open();
    await s.give('Goblin', 3);
    await s.fillAll(['15', '4', '18']);
    await s.mode('Desvantagem');
    expect(s.values()).toEqual(['', '', '', '', '', '']);
  });

  it('sends the targets in the order they are listed, however the rays were dealt', async () => {
    const s = await open();
    await s.give('Esqueleto', 1);
    await s.give('Goblin', 2);
    await s.fillAll(['15', '4', '18']);
    s.confirm()!.click();
    await s.settle();
    expect(s.castSpell.mock.calls[0][5]).toEqual([
      { combatantId: 'a', darts: 2 },
      { combatantId: 'b', darts: 1 },
    ]);
  });
});

describe("CastSheet: the master's warning over the typed rays", () => {
  it('warns first, "Cancelar" keeps what was typed and a yes sends the same faces with the rules', async () => {
    const warned = warningError([MasterRule.SPELL_RANGE]);
    const s = await open({ master: true });
    s.castSpell
      .mockReset()
      .mockRejectedValueOnce(warned)
      .mockRejectedValueOnce(warned)
      .mockResolvedValue({ encounter: encounter(), cast: create(SpellCastSchema, {}) });
    answerWarnings(false, true);
    await s.give('Goblin', 2);
    await s.give('Esqueleto', 1);
    await s.fillAll(['15', '4', '18']);

    const send = async () => {
      s.confirm()!.click();
      await nextTurn();
      await s.settle();
    };
    await send();
    expect(s.castSpell).toHaveBeenCalledTimes(1);
    expect(s.values()).toEqual(['15', '4', '18']);
    expect(s.el.querySelector('[role="alert"]')).toBeNull();

    await send();
    expect(s.castSpell).toHaveBeenCalledTimes(3);
    const [asked, sent] = [s.castSpell.mock.calls[1], s.castSpell.mock.calls[2]];
    expect(sent[6]).toEqual({ rays: [[15], [4], [18]] });
    expect(sent[6]).toEqual(asked[6]);
    expect(sent[12]).toEqual({ ...asked[12], confirmedRules: [MasterRule.SPELL_RANGE] });
  });
});

describe('CastSheet: the master hands out rays past the number of the slot', () => {
  it('asks a typed row for each ray dealt, and says the count only once', async () => {
    const s = await open({ master: true });
    await s.give('Goblin', 3);
    await s.give('Esqueleto', 1);
    expect(s.rows()).toHaveLength(4);
    expect(plain(s.confirm()!.textContent)).toBe('Confirmar os 4 raios');
    expect(s.text()).toContain('Alvos demais para este espaço: no máximo 3');
    expect(s.text()).not.toContain('raios distribuídos');
    expect(s.text()).not.toContain('Distribua todos os raios');
  });
});
