import { ApplicationRef } from '@angular/core';
import { create } from '@bufbuild/protobuf';
import { TestBed } from '@angular/core/testing';
import { MAT_DIALOG_DATA, MatDialog, MatDialogRef, MatDialogState } from '@angular/material/dialog';
import { Code, ConnectError } from '@connectrpc/connect';
import { timestampFromMs } from '@bufbuild/protobuf/wkt';

import { DiceMode, DicePreference } from '../../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import {
  AttackOutcome,
  AttackRollSchema,
  AttackTargetsSchema,
  CombatantState,
  GetTurnOptionsResponseSchema,
  HeldRollKind,
  PendingDamageSchema,
  PendingDamageStatus,
  EncounterBlockedReason,
  EncounterBlockedSchema,
  EncounterStatus,
  ReactionBusy,
  ReactionKind,
  ReadiedActionSchema,
  ReadiedKind,
  ReadiedStatus,
  SpellCastSchema,
  SpellTargetsSchema,
  TargetInReachSchema,
  CombatantSide,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import {
  EffectModifierKind,
  EffectRollKind,
  LastingEffectSchema,
} from '../../../../../gen/meurpg/play/v1/lasting_effects_pb';
import { AdvantageSourceSchema, RollMode } from '../../../../../gen/meurpg/play/v1/combat_rolls_pb';
import {
  AttackKind,
  AttackOptionSchema,
  SpellAttackType,
  SpellDetailsSchema,
  SpellHitPointEffectKind,
  TurnOptionsSchema,
} from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { MasterRule } from '../../../../../gen/meurpg/play/v1/rule_warning_pb';
import { CombatClient } from '../../../../core/combat/combat-client';
import { fakeCombatClient } from '../../../../core/combat/combat-client-testing';
import { CombatState as State } from '../../../../core/combat/combat-state';
import { combatant, encounter, reactionWindow } from '../../../../core/combat/combat-testing';
import {
  forgetAnsweredHere,
  markAnsweredHere,
} from '../../../../core/held-rolls/held-roll-controller';
import {
  askedAt,
  heldAnswer,
  heldAttackAnswer,
  heldLucky,
} from '../../../../core/held-rolls/held-roll-testing';
import { ResourceClient } from '../../../../core/resources/resources-client';
import { answerWarnings, warningError } from '../../../../shared/rule-warning/rule-warning-testing';
import { nextTurn } from '../../../../../test-settle';
import { SpellCatalog } from '../../../../core/combat/spell-catalog';
import { ReleaseAsking } from '../../../../core/combat/release-question';
import { ReadiedWindowSheet, type ReadiedWindowSheetData } from './readied-window-sheet';

const flat = (n: Element | null | undefined) =>
  n?.textContent
    ?.replace(/\s+/g, ' ')
    .replace(/\u00a0/g, ' ')
    .trim() ?? '';

const window = reactionWindow({
  id: 'w1',
  kind: ReactionKind.READIED,
  reactorId: 'caio',
  reactorLabel: 'Caio',
  reactorIsPlayer: true,
  forYou: true,
  openedAt: timestampFromMs(1000),
  openMs: 0n,
} as never);

const sleep = create(SpellDetailsSchema, {
  spell: { key: 'spell:sleep', level: 1 },
  hitPointEffect: {
    kind: SpellHitPointEffectKind.POOL,
    poolDiceCount: 5,
    poolDiceSides: 8,
    poolDicePerLevel: 2,
  },
} as never);

describe('ReadiedWindowSheet: the roll step of the release (#938, boards 938-01 to 938-07)', () => {
  const answerReaction = vi.fn();
  const markReactionRolling = vi.fn();
  const rollDamage = vi.fn();
  const close = vi.fn();
  const answerHeldRoll = vi.fn();

  interface Opts {
    mode?: DiceMode;
    preference?: DicePreference;
    rollMode?: RollMode;
    sources?: object[];
    row?: Record<string, unknown>;
    window?: Record<string, unknown>;
    spellTargets?: Record<string, unknown>;
    effects?: object[];
    details?: unknown;
    failOptions?: () => boolean;
    pendings?: () => object[];
    onHeld?: (holdId: string) => void;
    /** The question the combat already has on Caio when the sheet opens. */
    held?: object;
    /** What the sheet shares with the page about its own release. */
    asking?: ReleaseAsking;
    /** What the row of the zombie says of its duplicates (Reflexos), each time the options are read. */
    images?: () => object;
    /** A second creature the sword reaches. */
    second?: boolean;
    /** The sword no longer reaches the zombie (it fell). */
    gone?: () => boolean;
    /** Opened in a real dialog as the page opens it, an alert: Esc and the backdrop are the dialog's own. */
    real?: boolean;
  }

  function setup(opts: Opts = {}) {
    const row = create(ReadiedActionSchema, {
      id: 'r1',
      triggerText: 'Quando o zumbi passar pela porta',
      kind: ReadiedKind.ATTACK,
      actionKey: 'equipment:longsword',
      actionNamePt: 'Espada longa',
      targetCombatantId: 'z1',
      status: ReadiedStatus.WAITING,
      ...opts.row,
    } as never);
    const win = { ...window, ...opts.window } as typeof window;
    const state = new State();
    state.apply(
      encounter({
        combatants: [
          combatant({
            id: 'caio',
            label: 'Caio',
            side: CombatantSide.PARTY,
            mine: true,
            readied: row,
            heldRollOffer: opts.held as never,
            effects: (opts.effects ?? []).map((e) => create(LastingEffectSchema, e as never)),
          }),
          combatant({ id: 'z1', label: 'Zumbi 1' }),
          ...(opts.second ? [combatant({ id: 'z2', label: 'Zumbi 2' })] : []),
        ],
        reactionWindows: [win],
      } as never),
    );
    const data: ReadiedWindowSheetData = {
      campaignId: 'c',
      encounterId: 'enc',
      window: win,
      round: 2,
      readied: row,
      reactorLabel: 'Caio',
      state,
      diceMode: opts.mode ?? DiceMode.PHYSICAL,
      preference: opts.preference ?? DicePreference.PHYSICAL,
      onHeld: opts.onHeld,
      asking: opts.asking,
    };
    TestBed.resetTestingModule();
    TestBed.configureTestingModule({
      providers: [
        ...(opts.real
          ? []
          : [
              { provide: MAT_DIALOG_DATA, useValue: data },
              { provide: MatDialogRef, useValue: { close, disableClose: false } },
            ]),
        {
          provide: SpellCatalog,
          useValue: { details: async () => (opts.details === undefined ? sleep : opts.details) },
        },
        { provide: ResourceClient, useValue: { answerHeldRoll } },
        {
          provide: CombatClient,
          useValue: fakeCombatClient({
            answerReaction,
            markReactionRolling,
            rollDamage,
            turnOptions: async () => {
              if (opts.failOptions?.()) {
                throw new ConnectError('down', Code.Unavailable);
              }
              return create(GetTurnOptionsResponseSchema, {
                pendingDamages: (opts.pendings?.() ?? []).map((p) =>
                  create(PendingDamageSchema, p as never),
                ),
                options: create(TurnOptionsSchema, {
                  attacks: [
                    // The caster's spell attack cantrip: the sheet takes the spell attack bonus from it.
                    create(AttackOptionSchema, {
                      enabled: true,
                      attack: {
                        key: 'spell:fire-bolt',
                        namePt: 'Raio de Fogo',
                        kind: AttackKind.SPELL,
                        attackBonus: 7,
                      },
                    } as never),
                    create(AttackOptionSchema, {
                      enabled: true,
                      attack: {
                        key: 'equipment:longsword',
                        namePt: 'Espada longa',
                        kind: AttackKind.WEAPON,
                        melee: true,
                        rangeFt: 5,
                        attackBonus: 6,
                      },
                    } as never),
                  ],
                }),
                spellTargets: opts.spellTargets
                  ? [create(SpellTargetsSchema, opts.spellTargets as never)]
                  : [],
                attackTargets: [
                  // An attack cantrip is listed with the weapons.
                  create(AttackTargetsSchema, {
                    attackKey: 'spell:fire-bolt',
                    targets: [
                      create(TargetInReachSchema, {
                        combatantId: 'z1',
                        label: 'Zumbi 1',
                        state: CombatantState.UNHURT,
                        distanceFt: 30,
                      }),
                    ],
                  }),
                  create(AttackTargetsSchema, {
                    attackKey: 'equipment:longsword',
                    // The zombie that fell leaves the list; the second one stays.
                    targets: [
                      ...(opts.gone?.()
                        ? []
                        : [
                            create(TargetInReachSchema, {
                              combatantId: 'z1',
                              label: 'Zumbi 1',
                              state: CombatantState.UNHURT,
                              distanceFt: 5,
                              ...opts.images?.(),
                              rollMode: opts.rollMode ?? RollMode.NORMAL,
                              sources: (opts.sources ?? []).map((s) =>
                                create(AdvantageSourceSchema, s as never),
                              ),
                            }),
                          ]),
                      ...(opts.second
                        ? [
                            create(TargetInReachSchema, {
                              combatantId: 'z2',
                              label: 'Zumbi 2',
                              state: CombatantState.UNHURT,
                              distanceFt: 5,
                            }),
                          ]
                        : []),
                    ],
                  }),
                ],
              });
            },
            moveOptions: async () => ({ movementLeftDft: 300 }),
          }),
        },
      ],
    });
    const ref = opts.real
      ? TestBed.inject(MatDialog).open(ReadiedWindowSheet, { data, disableClose: true })
      : null;
    const fixture = ref ? null : TestBed.createComponent(ReadiedWindowSheet);
    fixture?.detectChanges();
    TestBed.inject(ApplicationRef).tick();
    const el = (fixture?.nativeElement ??
      document.querySelector('app-readied-window-sheet')) as HTMLElement;
    const settle = async () => {
      await TestBed.inject(ApplicationRef).whenStable();
      fixture?.detectChanges();
      TestBed.inject(ApplicationRef).tick();
    };
    const button = (text: string) =>
      Array.from(el.querySelectorAll('button')).find((b) => flat(b).includes(text))!;
    const field = () =>
      el.querySelector('input[type=number], input[inputmode=numeric]') as HTMLInputElement;
    const type = async (n: string, i = 0) => {
      const f = el.querySelectorAll('[data-roll] input, app-attack-damage-step input')[
        i
      ] as HTMLInputElement;
      f.value = n;
      f.dispatchEvent(new Event('input'));
      await settle();
    };
    return { el, settle, button, state, field, type, ref };
  }

  const marked = (busy: ReactionBusy | undefined, wait: object = {}) =>
    encounter({
      revision: 3,
      combatants: [
        combatant({ id: 'caio', label: 'Caio', side: CombatantSide.PARTY, mine: true }),
        combatant({ id: 'z1', label: 'Zumbi 1' }),
      ],
      reactionWindows: [
        {
          ...window,
          rolling: busy !== undefined,
          busy,
          waitBeganAt: timestampFromMs(Date.now()),
          ...wait,
        },
      ],
    } as never);

  beforeEach(() => {
    answerReaction.mockReset();
    rollDamage.mockReset();
    markReactionRolling.mockReset();
    markReactionRolling.mockResolvedValue(marked(ReactionBusy.DICE));
    close.mockReset();
    answerHeldRoll.mockReset();
    forgetAnsweredHere();
  });

  const needsImages = () =>
    new ConnectError('dup', Code.FailedPrecondition, undefined, [
      {
        desc: EncounterBlockedSchema,
        value: { reason: EncounterBlockedReason.DUPLICATE_ROLL_NEEDED },
      },
    ]);
  const three = { duplicates: 3, duplicateFrom: 6 };

  describe('at a creature with duplicates (Reflexos)', () => {
    it('warns over the dice, asks their d20 first and sends the two', async () => {
      answerReaction.mockResolvedValue({ encounter: encounter({ revision: 5 } as never) });
      const s = await toStepTwo({ images: () => three });
      const step = s.el.querySelector('[data-roll]')!;
      expect(flat(step)).toContain(
        'Zumbi 1 tem 3 reflexos. O d20 dos reflexos vem antes do ataque: com 6 ou mais, o ataque vai num reflexo.',
      );
      const first = step.querySelector('input')!;
      expect(first.closest('[data-duplicate]')).not.toBeNull();
      expect(document.activeElement).toBe(first);
      await s.type('15', 1);
      s.button('Confirmar').click();
      await s.settle();
      expect(answerReaction).not.toHaveBeenCalled();
      await s.type('14', 0);
      s.button('Confirmar 15').click();
      await s.settle();
      expect(answerReaction.mock.calls[0]).toContainEqual(
        expect.objectContaining({ duplicateD20Face: 14, die: { typed: 15 } }),
      );
    });

    it('asks it once with the two d20 of disadvantage', async () => {
      answerReaction.mockResolvedValue({ encounter: encounter({ revision: 5 } as never) });
      const s = await toStepTwo({ images: () => three, rollMode: RollMode.DISADVANTAGE });
      expect(s.el.querySelectorAll('[data-roll] input')).toHaveLength(3);
      for (const [i, face] of ['14', '15', '9'].entries()) {
        await s.type(face, i);
      }
      s.button('Confirmar').click();
      await s.settle();
      expect(answerReaction.mock.calls[0]).toContainEqual(
        expect.objectContaining({ duplicateD20Face: 14, die: { d20Faces: [15, 9] } }),
      );
    });

    it('brings the field after the refusal of an older screen, with the focus and the d20 kept', async () => {
      let now = {};
      const s = await toStepTwo({ images: () => now });
      expect(s.el.querySelector('[data-duplicate]')).toBeNull();
      await s.type('15');
      now = three;
      answerReaction.mockRejectedValueOnce(needsImages());
      s.button('Confirmar 15').click();
      await s.settle();
      await s.settle();
      expect(flat(s.el.querySelector('[role=alert]'))).toContain(
        'O alvo tem reflexos: digite também o d20 dos reflexos. Nada foi gasto.',
      );
      const fields = s.el.querySelectorAll<HTMLInputElement>('[data-roll] input');
      expect([...fields].map((f) => f.value)).toEqual(['', '15']);
      expect(document.activeElement).toBe(fields[0]);
      answerReaction.mockResolvedValue({ encounter: encounter({ revision: 5 } as never) });
      await s.type('14', 0);
      s.button('Confirmar 15').click();
      await s.settle();
      expect(answerReaction.mock.calls[1]).toContainEqual(
        expect.objectContaining({ duplicateD20Face: 14, die: { typed: 15 } }),
      );
    });
  });

  async function toStepTwo(opts: Opts = {}) {
    const s = setup(opts);
    await s.settle();
    s.button('Atacar o Zumbi 1').click();
    await s.settle();
    return s;
  }

  describe('step 2 of a held weapon attack at a table that types its dice', () => {
    it('does not answer on "Atacar": it opens the step, marks the window as the dice and keeps the header', async () => {
      const { el, settle, button, field } = await toStepTwo();
      await settle();
      expect(answerReaction).not.toHaveBeenCalled();
      expect(markReactionRolling).toHaveBeenCalledWith('c', 'enc', 'w1', false, ReactionBusy.DICE);
      expect(flat(el.querySelector('h2'))).toBe('Ação preparada');
      expect(flat(el.querySelector('[data-roll]'))).toContain('Role 1d20 para Espada longa (+6)');
      expect(document.activeElement).toBe(field());
      expect(button('Voltar')).toBeTruthy();
      expect(flat(el.querySelector('[data-testid=readied-clock]'))).toMatch(
        /^Você está rolando: a mesa espera [\w ]+\. Depois disso a reação passa sozinha\.$/,
      );
    });

    it('answers with the number typed, once, on "Confirmar"', async () => {
      answerReaction.mockResolvedValue({
        encounter: encounter({ revision: 5 } as never),
        attackRoll: create(AttackRollSchema, {
          outcome: AttackOutcome.MISS,
          d20: { total: 9 },
        } as never),
      });
      const { settle, button, type } = await toStepTwo();
      await type('14');
      button('Confirmar 14').click();
      await settle();
      expect(answerReaction).toHaveBeenCalledTimes(1);
      expect(answerReaction.mock.calls[0]).toContainEqual(
        expect.objectContaining({ use: true, die: { typed: 14 } }),
      );
    });

    it('says the number is out of range in danger colours and keeps "Confirmar" off', async () => {
      const { el, settle, button, type } = await toStepTwo();
      await type('21');
      await settle();
      expect(flat(el.querySelector('[role=alert]'))).toContain('Digite um número de 1 a 20');
      button('Confirmar').click();
      await settle();
      expect(answerReaction).not.toHaveBeenCalled();
    });

    it('asks the pair of d20 with the mode tag and the sentence of the server, with no mode chooser', async () => {
      const { el } = await toStepTwo({
        rollMode: RollMode.DISADVANTAGE,
        sources: [{ effect: RollMode.DISADVANTAGE, textPt: 'Zumbi a mais de 1,5 m' }],
      });
      expect(flat(el.querySelector('.sources'))).toContain('Desvantagem');
      expect(flat(el.querySelector('.sources'))).toContain('Zumbi a mais de 1,5 m');
      expect(el.querySelector('input[type=radio][name*=mode]')).toBeNull();
      expect(el.querySelectorAll('[data-roll] input[type=number], [data-roll] input').length).toBe(
        2,
      );
    });
  });

  describe("the master's warning over a typed release", () => {
    it('warns first, "Cancelar" keeps what was typed and a yes sends the same face with the rules', async () => {
      const warned = warningError([MasterRule.REACH]);
      answerReaction
        .mockRejectedValueOnce(warned)
        .mockRejectedValueOnce(warned)
        .mockResolvedValue({ encounter: encounter({ revision: 5 } as never) });
      const { el, settle, button, type, field } = await toStepTwo();
      answerWarnings(false, true);
      await type('14');

      button('Confirmar 14').click();
      await nextTurn();
      await settle();
      expect(answerReaction).toHaveBeenCalledTimes(1);
      expect(field().value).toBe('14');
      expect(el.querySelector('[role=alert]')).toBeNull();

      button('Confirmar 14').click();
      await nextTurn();
      await settle();
      expect(answerReaction).toHaveBeenCalledTimes(3);
      const [asked, sent] = [answerReaction.mock.calls[1], answerReaction.mock.calls[2]];
      expect(sent[3]).toEqual({ ...asked[3], confirmedRules: [MasterRule.REACH] });
      expect(sent[3]).toEqual(expect.objectContaining({ die: { typed: 14 } }));
    });
  });

  describe('"Voltar"', () => {
    it('returns to step 1 with the pick kept, sends nothing, takes the mark off and puts the focus on the use button', async () => {
      const { el, settle, button } = await toStepTwo();
      markReactionRolling.mockResolvedValue(marked(undefined));
      button('Voltar').click();
      await settle();
      expect(answerReaction).not.toHaveBeenCalled();
      expect(markReactionRolling).toHaveBeenLastCalledWith('c', 'enc', 'w1', true);
      expect(el.querySelector('[data-roll]')).toBeNull();
      expect(flat(el.querySelector('input[type=radio]:checked')?.closest('label'))).toContain(
        'Zumbi 1',
      );
      expect(flat(document.activeElement)).toContain('Atacar o Zumbi 1');
    });

    it('on a held window, tells a choice once, nothing more after "Voltar", and again on the next touch', async () => {
      markReactionRolling.mockResolvedValue(marked(undefined));
      const { el, settle, button } = setup({ second: true, window: { openedAt: undefined } });
      await settle();
      const choose = async (i: number) => {
        el.querySelectorAll<HTMLInputElement>('input[type=radio]')[i].click();
        await settle();
      };
      await choose(1);
      await choose(0);
      expect(markReactionRolling.mock.calls).toEqual([['c', 'enc', 'w1']]);
      button('Atacar o Zumbi 1').click();
      await settle();
      markReactionRolling.mockClear();
      button('Voltar').click();
      await settle();
      expect(markReactionRolling.mock.calls).toEqual([['c', 'enc', 'w1', true]]);
      await choose(1);
      expect(markReactionRolling.mock.calls.slice(1)).toEqual([['c', 'enc', 'w1']]);
    });

    it('does not restart the one wait: the second visit to step 2 marks again but the clock goes on from the first mark', async () => {
      const first = {
        waitBeganAt: timestampFromMs(Date.now() - 48_000),
        waitedMs: 48_000n,
        openMs: 48_000n,
      };
      // The server keeps the first mark's time, whatever marks come after it.
      markReactionRolling.mockImplementation(async (_c, _e, _w, clear?: boolean) =>
        marked(clear ? undefined : ReactionBusy.DICE, first),
      );
      const { el, settle, button } = await toStepTwo({ window: first });
      expect(flat(el.querySelector('[data-testid=readied-clock]'))).toMatch(
        /1 min 1\d s|1 min 2\d s/,
      );
      button('Voltar').click();
      await settle();
      button('Atacar o Zumbi 1').click();
      await settle();
      expect(flat(el.querySelector('[data-testid=readied-clock]'))).toMatch(/1 min \d+ s/);
    });
  });

  describe('the sheet of the second device', () => {
    it('stays on step 1 and says the player is rolling on another device', async () => {
      const { el, settle } = setup({
        window: {
          rolling: true,
          busy: ReactionBusy.DICE,
          waitBeganAt: timestampFromMs(Date.now() - 29_000),
          waitedMs: 29_000n,
          openMs: 29_000n,
        },
      });
      await settle();
      expect(flat(el.querySelector('[data-testid=readied-clock]'))).toMatch(
        /^Você está rolando em outro aparelho\. Passa sozinho em 1 min \d+ s\.$/,
      );
      expect(el.querySelector('[data-roll]')).toBeNull();
      expect(markReactionRolling).not.toHaveBeenCalled();
    });
  });

  describe('the states', () => {
    it('says the window is gone when the 120 s end while the player types, sends nothing and offers "Fechar"', async () => {
      const { el, settle, button, state } = await toStepTwo();
      state.apply(
        encounter({
          revision: 9,
          combatants: [
            combatant({ id: 'caio', label: 'Caio', side: CombatantSide.PARTY, mine: true }),
          ],
          reactionWindows: [],
        } as never),
      );
      await settle();
      expect(el.querySelector('[data-testid=readied-gone]')).not.toBeNull();
      expect(answerReaction).not.toHaveBeenCalled();
      expect(button('Fechar')).toBeTruthy();
    });

    it('writes the refusal at the top, keeps the number and leaves both buttons live', async () => {
      answerReaction.mockRejectedValue(
        new ConnectError('A reação já foi usada.', Code.FailedPrecondition),
      );
      const { el, settle, button, type } = await toStepTwo();
      await type('14');
      button('Confirmar 14').click();
      await settle();
      expect(flat(el.querySelector('.body [role=alert]'))).toContain(
        'Não foi possível falar com o servidor agora.',
      );
      expect((el.querySelector('[data-roll] input') as HTMLInputElement).value).toBe('14');
      expect(button('Voltar').disabled).toBe(false);
      expect(button('Confirmar 14').disabled).toBe(false);
    });
  });

  describe('after the answer', () => {
    const hit = () => ({
      encounter: encounter({ revision: 5 } as never),
      attackRoll: create(AttackRollSchema, {
        outcome: AttackOutcome.HIT,
        d20: { total: 17 },
      } as never),
      pendingDamage: create(PendingDamageSchema, {
        id: 'p1',
        attackerId: 'caio',
        targetId: 'z1',
        attackKey: 'equipment:longsword',
        status: PendingDamageStatus.AWAITING_ROLL,
        diceCount: 1,
        diceSides: 8,
        bonus: 3,
      } as never),
    });

    it('shows the result in the same sheet, asks the damage on a hit, and drops the clock and "Voltar"', async () => {
      answerReaction.mockResolvedValue(hit());
      const { el, settle, button, type } = await toStepTwo();
      await type('11');
      button('Confirmar 11').click();
      await settle();
      expect(close).not.toHaveBeenCalled();
      expect(el.querySelector('[data-testid=readied-clock]')).toBeNull();
      expect(Array.from(el.querySelectorAll('button')).some((b) => flat(b) === 'Voltar')).toBe(
        false,
      );
      expect(flat(el.querySelector('.body'))).toContain('Acertou');
      expect(document.activeElement).toBe(el.querySelector('h2'));
      // The answer closed the window: the mark has nothing to clear.
      expect(markReactionRolling).toHaveBeenCalledTimes(1);
    });

    it('rolls the damage with RollDamage on the pending damage, and ends on "Voltar à sessão"', async () => {
      answerReaction.mockResolvedValue(hit());
      rollDamage.mockResolvedValue({
        encounter: encounter({ revision: 6 } as never),
        pending: create(PendingDamageSchema, {
          id: 'p1',
          status: PendingDamageStatus.APPLIED,
        } as never),
      });
      const { el, settle, button, type } = await toStepTwo();
      await type('11');
      button('Confirmar 11').click();
      await settle();
      expect(flat(el.querySelector('.body'))).toContain('Acertou: role o dano.');
      expect(flat(el.querySelector('.body'))).toContain('Role 1d8 para o dano');
      expect(flat(el.querySelector('app-sheet-frame'))).toContain(
        'O ataque já saiu e a reação foi usada. O dano não tem relógio.',
      );
      await type('5');
      button('Confirmar 8').click();
      await settle();
      expect(rollDamage).toHaveBeenCalledTimes(1);
      expect(rollDamage.mock.calls[0]).toContain('p1');
      expect(button('Voltar à sessão')).toBeTruthy();
    });

    it('draws the title of the damage compact, as the d20’s', async () => {
      answerReaction.mockResolvedValue(hit());
      const { el, settle, button, type } = await toStepTwo();
      await type('11');
      button('Confirmar 11').click();
      await settle();
      expect(el.querySelector('app-attack-damage-step .type--compact')).not.toBeNull();
    });

    it('draws the title of a damage of several types compact', async () => {
      const hitOf = hit();
      answerReaction.mockResolvedValue({
        ...hitOf,
        pendingDamage: create(PendingDamageSchema, {
          ...hitOf.pendingDamage,
          parts: [
            {
              key: 'sword',
              labelPt: 'Espada longa',
              diceCount: 1,
              diceSides: 8,
              flat: 3,
              damageTypeKey: 'damage-type:slashing',
              damageTypePt: 'cortante',
            },
            {
              key: 'frost',
              labelPt: 'Geada no Punho',
              diceCount: 1,
              diceSides: 6,
              flat: 0,
              damageTypeKey: 'damage-type:cold',
              damageTypePt: 'frio',
            },
          ],
        } as never),
      });
      const { el, settle, button, type } = await toStepTwo();
      await type('11');
      button('Confirmar 11').click();
      await settle();
      // A physical table has the fields open already.
      expect(el.querySelector('app-multi-roll .type--compact')).not.toBeNull();
    });

    it('ends a miss on "Voltar à sessão", which closes the sheet', async () => {
      answerReaction.mockResolvedValue({
        encounter: encounter({ revision: 5 } as never),
        attackRoll: create(AttackRollSchema, {
          outcome: AttackOutcome.MISS,
          d20: { total: 4 },
        } as never),
      });
      const { settle, button, type } = await toStepTwo();
      await type('3');
      button('Confirmar 3').click();
      await settle();
      button('Voltar à sessão').click();
      expect(close).toHaveBeenCalled();
    });
  });

  describe("an effect's die (board 938-06, card 7)", () => {
    const blessing = {
      id: 'e1',
      sourceNamePt: 'Bênção',
      modifiers: [
        {
          kind: EffectModifierKind.ROLL_DIE,
          die: 4,
          sign: 1,
          appliesTo: [EffectRollKind.ATTACK],
        },
      ],
    };

    it('asks the d4 above the d20, puts the total on the button and sends both faces', async () => {
      answerReaction.mockResolvedValue({ encounter: encounter({ revision: 5 } as never) });
      const { el, settle, button, type } = await toStepTwo({ effects: [blessing] });
      expect(flat(el.querySelector('[data-roll]'))).toContain('Resultado do d4 (Bênção)');
      await type('3', 0);
      await type('14', 1);
      button('Confirmar 23').click();
      await settle();
      expect(answerReaction.mock.calls[0]).toContainEqual(
        expect.objectContaining({ die: { typed: 14 }, extraDieFaces: [3] }),
      );
    });

    it('asks the die only after the server refuses the roll for it, with no name, and sends it then', async () => {
      answerReaction.mockRejectedValueOnce(
        new ConnectError('the roll takes 1 more die(s): type their faces', Code.InvalidArgument),
      );
      answerReaction.mockResolvedValue({ encounter: encounter({ revision: 5 } as never) });
      const { el, settle, button, type } = await toStepTwo();
      expect(el.querySelector('app-extra-dice')).toBeNull();
      await type('14');
      button('Confirmar 14').click();
      await settle();
      expect(flat(el.querySelector('.body [role=alert]'))).toContain(
        'Esta rolagem leva mais um d4: role-o e digite o resultado.',
      );
      expect(flat(el.querySelector('app-extra-dice'))).not.toContain('Bênção');
      await type('2', 0);
      button('Confirmar 22').click();
      await settle();
      expect(answerReaction.mock.calls[1]).toContainEqual(
        expect.objectContaining({ die: { typed: 14 }, extraDieFaces: [2] }),
      );
    });
  });

  describe('a held Raio Ardente (board 938-06, card 6)', () => {
    const raysRow = {
      kind: ReadiedKind.SPELL,
      actionKey: 'spell:scorching-ray',
      actionNamePt: 'Raio Ardente',
      targetCombatantId: 'z1',
      slotLevel: 2,
    };
    const opts = {
      row: raysRow,
      spellTargets: {
        spellKey: 'spell:scorching-ray',
        maxTargets: 3,
        darts: [{ slotLevel: 2, darts: 3 }],
        targets: [{ combatantId: 'z1', label: 'Zumbi 1' }],
      },
    };

    it('asks two d20 a ray under disadvantage, with the spell attack bonus', async () => {
      const s = await toRays({
        spellTargets: {
          ...opts.spellTargets,
          targets: [{ combatantId: 'z1', label: 'Zumbi 1', rollMode: RollMode.DISADVANTAGE }],
        },
      });
      expect(s.el.querySelectorAll('[data-roll] input').length).toBe(6);
      await typeRays(s, ['15', '9', '4', '5', '6', '7']);
      expect(flat(s.el.querySelector('[data-roll]'))).toContain('Conta o menor: 9 + 7 = 16');
    });

    async function toRays(extra: Opts = {}) {
      const s = setup({ ...opts, ...extra });
      await s.settle();
      // The three rays on the one creature of the list.
      const plus = () =>
        Array.from(s.el.querySelectorAll('button')).find((b) =>
          b.getAttribute('aria-label')?.startsWith('Pôr um raio'),
        )!;
      for (let i = 0; i < 3; i++) {
        plus().click();
        await s.settle();
      }
      s.button('Soltar').click();
      await s.settle();
      return s;
    }

    async function typeRays(s: Awaited<ReturnType<typeof toRays>>, faces: string[]) {
      for (const [i, face] of faces.entries()) {
        await s.type(face, i);
      }
    }

    it('asks one d20 for each ray, holds the button until every one is typed, and sends them in order', async () => {
      answerReaction.mockResolvedValue({ encounter: encounter({ revision: 5 } as never) });
      const s = await toRays();
      const step = () => flat(s.el.querySelector('[data-roll]'));
      expect(step()).toContain('3 raios no Zumbi 1');
      expect(step()).toContain('Role 3d20 para Raio Ardente');
      expect(step()).toContain('Faltam o d20 do raio 1, o do raio 2 e o do raio 3.');
      await typeRays(s, ['15', '4']);
      expect(step()).toContain('Falta o d20 do raio 3.');
      s.button('Confirmar os 3 raios').click();
      await s.settle();
      expect(answerReaction).not.toHaveBeenCalled();
      await s.type('18', 2);
      s.button('Confirmar os 3 raios').click();
      await s.settle();
      expect(answerReaction.mock.calls[0]).toContainEqual(
        expect.objectContaining({ die: { rays: [[15], [4], [18]] } }),
      );
    });

    it('asks the d20 of the duplicates before each ray at who has them', async () => {
      answerReaction.mockResolvedValue({ encounter: encounter({ revision: 5 } as never) });
      const s = await toRays({
        spellTargets: {
          ...opts.spellTargets,
          targets: [{ combatantId: 'z1', label: 'Zumbi 1', ...three }],
        },
      });
      expect(s.el.querySelectorAll('[data-roll] app-duplicates-notice')).toHaveLength(1);
      await typeRays(s, ['14', '15', '2', '4', '20', '18']);
      s.button('Confirmar os 3 raios').click();
      await s.settle();
      expect(answerReaction.mock.calls[0]).toContainEqual(
        expect.objectContaining({ die: { rays: [[15], [4], [18]], duplicates: [14, 2, 20] } }),
      );
    });

    it('keeps the refusal and the pairs it asked after the combat is read again', async () => {
      answerReaction.mockRejectedValue(
        new ConnectError('ray_rolls[1]: the roll takes 2 d20', Code.InvalidArgument),
      );
      const s = await toRays();
      await typeRays(s, ['15', '4', '18']);
      s.button('Confirmar os 3 raios').click();
      await s.settle();
      const sentence = 'Os raios 2 e 3 levam dois d20 cada: digite os dois de cada um.';
      expect(flat(s.el.querySelector('[data-roll] [role=alert]'))).toContain(sentence);
      s.state.apply({ ...s.state.encounter()!, revision: 40 });
      await s.settle();
      expect(flat(s.el.querySelector('[data-roll] [role=alert]'))).toContain(sentence);
      expect(s.el.querySelectorAll('[data-roll] input').length).toBe(5);
    });

    it('asks each hit ray its damage after the answer, then ends on "Voltar à sessão"', async () => {
      const pending = (id: string, status: PendingDamageStatus) =>
        create(PendingDamageSchema, {
          id,
          attackerId: 'caio',
          targetId: 'z1',
          status,
          diceCount: 2,
          diceSides: 6,
        } as never);
      answerReaction.mockResolvedValue({
        encounter: encounter({ revision: 5 } as never),
        cast: create(SpellCastSchema, {
          spellKey: 'spell:scorching-ray',
          targets: [{ combatantId: 'z1', outcome: AttackOutcome.HIT, pendingDamageId: 'p1' }],
          pendingDamages: [pending('p1', PendingDamageStatus.AWAITING_ROLL)],
        } as never),
      });
      rollDamage.mockResolvedValue({
        encounter: encounter({ revision: 6 } as never),
        pending: pending('p1', PendingDamageStatus.APPLIED),
        cast: [],
      });
      const s = await toRays();
      await typeRays(s, ['15', '4', '18']);
      s.button('Confirmar os 3 raios').click();
      await s.settle();
      expect(flat(s.el.querySelector('.body'))).toContain('Role 2d6 para o dano');
      const field = s.el.querySelector('app-roll-picker input') as HTMLInputElement;
      field.value = '7';
      field.dispatchEvent(new Event('input'));
      await s.settle();
      s.button('Confirmar 7').click();
      await s.settle();
      expect(rollDamage.mock.calls[0]).toContain('p1');
      expect(s.button('Voltar à sessão')).toBeTruthy();
    });

    it('opens the damage field of the next ray empty, with the compact title of the d20', async () => {
      const pending = (id: string, status: PendingDamageStatus) =>
        create(PendingDamageSchema, {
          id,
          attackerId: 'caio',
          targetId: 'z1',
          status,
          diceCount: 2,
          diceSides: 6,
        } as never);
      answerReaction.mockResolvedValue({
        encounter: encounter({ revision: 5 } as never),
        cast: create(SpellCastSchema, {
          spellKey: 'spell:scorching-ray',
          targets: [{ combatantId: 'z1', outcome: AttackOutcome.HIT, pendingDamageId: 'p1' }],
          pendingDamages: [
            pending('p1', PendingDamageStatus.AWAITING_ROLL),
            pending('p2', PendingDamageStatus.AWAITING_ROLL),
          ],
        } as never),
      });
      rollDamage.mockResolvedValue({
        encounter: encounter({ revision: 6 } as never),
        pending: pending('p1', PendingDamageStatus.APPLIED),
        cast: [],
      });
      // The second ray is still owed when the sheet reads the combat again.
      const s = await toRays({
        pendings: () => [
          {
            id: 'p2',
            attackerId: 'caio',
            targetId: 'z1',
            status: PendingDamageStatus.AWAITING_ROLL,
            diceCount: 2,
            diceSides: 6,
          },
        ],
      });
      await typeRays(s, ['15', '4', '18']);
      s.button('Confirmar os 3 raios').click();
      await s.settle();
      const field = () => s.el.querySelector('app-roll-picker input') as HTMLInputElement;
      expect(s.el.querySelector('app-roll-picker .type--compact')).not.toBeNull();
      field().value = '7';
      field().dispatchEvent(new Event('input'));
      await s.settle();
      s.button('Confirmar 7').click();
      await s.settle();
      await s.settle();
      expect(field().value).toBe('');
    });

    it('never calls a damage it just rolled a miss when the rays come back from a hold', async () => {
      const found = {
        id: 'p1',
        attackerId: 'caio',
        targetId: 'z1',
        attackKey: 'spell:scorching-ray',
        status: PendingDamageStatus.AWAITING_ROLL,
        diceCount: 2,
        diceSides: 6,
      };
      let pendings: object[] = [];
      answerReaction.mockResolvedValue({
        encounter: encounter({
          revision: 5,
          reactionWindows: [window],
          reactionWait: { titlePt: 'Esperando o mestre' },
        } as never),
        result: { used: false },
      });
      rollDamage.mockResolvedValue({
        encounter: encounter({ revision: 10, combatants: both() } as never),
        pending: create(PendingDamageSchema, {
          ...found,
          status: PendingDamageStatus.APPLIED,
          amount: 7,
        } as never),
        cast: [],
      });
      const s = await toRays({ pendings: () => pendings });
      await typeRays(s, ['15', '4', '18']);
      s.button('Confirmar os 3 raios').click();
      await s.settle();
      pendings = [found];
      s.state.apply(encounter({ revision: 9, combatants: both(), reactionWindows: [] } as never));
      await s.settle();
      await s.settle();
      const field = s.el.querySelector('app-roll-picker input') as HTMLInputElement;
      field.value = '7';
      field.dispatchEvent(new Event('input'));
      await s.settle();
      s.button('Confirmar 7').click();
      await s.settle();
      await s.settle();
      expect(flat(s.el.querySelector('.body'))).not.toContain('errou');
      expect(flat(s.el.querySelector('.body'))).toContain('Zumbi 1 · Raio Ardente: dano 7');
      expect(s.button('Voltar à sessão')).toBeTruthy();
    });

    it('keeps the target and the action when the damage it found is rolled by somebody else', async () => {
      const found = {
        id: 'p1',
        attackerId: 'caio',
        targetId: 'z1',
        attackKey: 'spell:scorching-ray',
        status: PendingDamageStatus.AWAITING_ROLL,
        diceCount: 2,
        diceSides: 6,
      };
      let pendings: object[] = [];
      answerReaction.mockResolvedValue({
        encounter: encounter({
          revision: 5,
          reactionWindows: [window],
          reactionWait: { titlePt: 'Esperando o mestre' },
        } as never),
        result: { used: false },
      });
      const s = await toRays({ pendings: () => pendings });
      await typeRays(s, ['15', '4', '18']);
      s.button('Confirmar os 3 raios').click();
      await s.settle();
      pendings = [found];
      s.state.apply(encounter({ revision: 9, combatants: both(), reactionWindows: [] } as never));
      await s.settle();
      await s.settle();
      pendings = [];
      s.state.apply(encounter({ revision: 11, combatants: both(), reactionWindows: [] } as never));
      await s.settle();
      await s.settle();
      expect(flat(s.el.querySelector('app-readied-release-view'))).toContain(
        'Zumbi 1 · Raio Ardente',
      );
      expect(s.button('Voltar à sessão')).toBeTruthy();
    });
  });

  describe('a held pool spell in a combat without a map', () => {
    const sleepRow = {
      kind: ReadiedKind.SPELL,
      actionKey: 'spell:sleep',
      actionNamePt: 'Sono',
      targetCombatantId: '',
      slotLevel: 1,
    };

    it('asks the sum of the dice, in the words of the pool', async () => {
      const s = setup({
        row: sleepRow,
        spellTargets: { spellKey: 'spell:sleep', maxTargets: 0, targets: [] },
      });
      await s.settle();
      s.button('Soltar').click();
      await s.settle();
      expect(flat(s.el.querySelector('[data-roll]'))).toContain(
        'Role 5d8 para Sono: some os dados',
      );
      expect(answerReaction).not.toHaveBeenCalled();
    });
  });

  const pendingFor = (
    id: string,
    attackKey: string,
    status = PendingDamageStatus.AWAITING_ROLL,
  ) => ({
    id,
    attackerId: 'caio',
    targetId: 'z1',
    attackKey,
    status,
    diceCount: 1,
    diceSides: 8,
    bonus: 3,
  });
  const rollOf = (outcome: AttackOutcome, total = 9) =>
    create(AttackRollSchema, { outcome, d20: { total } } as never);
  const both = () => [
    combatant({ id: 'caio', label: 'Caio', side: CombatantSide.PARTY, mine: true }),
    combatant({ id: 'z1', label: 'Zumbi 1' }),
  ];
  const answered = (over: object) => ({
    encounter: encounter({ revision: 5, combatants: both() } as never),
    ...over,
  });

  const bolt = create(SpellDetailsSchema, {
    spell: { key: 'spell:guiding-bolt', level: 1 },
    attackType: SpellAttackType.RANGED,
  } as never);
  const boltOpts = (mode = RollMode.NORMAL): Opts => ({
    row: {
      kind: ReadiedKind.SPELL,
      actionKey: 'spell:guiding-bolt',
      actionNamePt: 'Raio Guia',
      slotLevel: 1,
    },
    details: bolt,
    spellTargets: {
      spellKey: 'spell:guiding-bolt',
      maxTargets: 1,
      targets: [{ combatantId: 'z1', label: 'Zumbi 1', distanceFt: 30, rollMode: mode }],
    },
  });

  async function toSpellStep(opts: Opts) {
    const s = setup(opts);
    await s.settle();
    (s.el.querySelector('[data-use]') as HTMLButtonElement).click();
    await s.settle();
    return s;
  }

  describe('a held spell attack of one roll (the server lists it in spell_targets)', () => {
    it('asks the typed d20 of a Guiding Bolt with the spell attack bonus and sends it', async () => {
      answerReaction.mockResolvedValue(answered({}));
      const { el, settle, button, type } = await toSpellStep(boltOpts());
      expect(answerReaction).not.toHaveBeenCalled();
      expect(flat(el.querySelector('[data-roll]'))).toContain('Role 1d20 para Raio Guia (+7)');
      expect(flat(el.querySelector('[data-roll]'))).toContain('Raio Guia no Zumbi 1');
      await type('14');
      button('Confirmar 14').click();
      await settle();
      expect(answerReaction.mock.calls[0]).toContainEqual(
        expect.objectContaining({ die: { typed: 14 } }),
      );
    });

    it('asks the pair of a Guiding Bolt under disadvantage', async () => {
      answerReaction.mockResolvedValue(answered({}));
      const s = await toSpellStep(boltOpts(RollMode.DISADVANTAGE));
      expect(s.el.querySelectorAll('[data-roll] input').length).toBe(2);
      await s.type('4', 0);
      await s.type('17', 1);
      s.button('Confirmar').click();
      await s.settle();
      expect(answerReaction.mock.calls[0]).toContainEqual(
        expect.objectContaining({ die: { d20Faces: [4, 17] } }),
      );
    });

    it('shows the result of a hit and asks its damage in the same sheet', async () => {
      answerReaction.mockResolvedValue(
        answered({
          cast: create(SpellCastSchema, {
            spellKey: 'spell:guiding-bolt',
            targets: [{ combatantId: 'z1', outcome: AttackOutcome.HIT, pendingDamageId: 'p1' }],
            pendingDamages: [
              create(PendingDamageSchema, pendingFor('p1', 'spell:guiding-bolt') as never),
            ],
          } as never),
        }),
      );
      const s = await toSpellStep(boltOpts());
      await s.type('14');
      s.button('Confirmar 14').click();
      await s.settle();
      expect(close).not.toHaveBeenCalled();
      expect(flat(s.el.querySelector('.body'))).toContain('Role 1d8 para o dano');
    });
  });

  it('asks the damage of a held Raio de Fogo in the same sheet and rolls it there', async () => {
    answerReaction.mockResolvedValue(
      answered({
        attackRoll: rollOf(AttackOutcome.HIT),
        pendingDamage: create(PendingDamageSchema, pendingFor('p1', 'spell:fire-bolt') as never),
      }),
    );
    rollDamage.mockResolvedValue({
      encounter: encounter({ revision: 6 } as never),
      pending: create(PendingDamageSchema, {
        id: 'p1',
        status: PendingDamageStatus.APPLIED,
      } as never),
    });
    const s = await toSpellStep({
      row: { kind: ReadiedKind.SPELL, actionKey: 'spell:fire-bolt', actionNamePt: 'Raio de Fogo' },
    });
    await s.type('14');
    s.button('Confirmar 14').click();
    await s.settle();
    await s.type('5');
    s.button('Confirmar 8').click();
    await s.settle();
    expect(rollDamage.mock.calls[0]).toContain('p1');
    expect(s.button('Voltar à sessão')).toBeTruthy();
  });

  describe('a roll that waits for a question (Lucky, the Inspiration die)', () => {
    const offer = heldLucky([1], 6, { attackKey: 'equipment:longsword', targetId: 'z1' });

    it('shows no outcome, asks in the sheet, and shows the result once answered', async () => {
      answerReaction.mockResolvedValue(
        answered({
          result: { used: true },
          // The combat that comes back carries the question on the roller's row.
          encounter: encounter({
            revision: 5,
            combatants: [
              combatant({
                id: 'caio',
                label: 'Caio',
                side: CombatantSide.PARTY,
                mine: true,
                luckyOffer: { holdId: 'h1', d20: offer.d20, luckyIndex: 0 } as never,
              }),
              combatant({ id: 'z1', label: 'Zumbi 1' }),
            ],
          } as never),
          attackRoll: rollOf(AttackOutcome.UNSPECIFIED, 7),
          held: offer,
        }),
      );
      answerHeldRoll.mockResolvedValue(
        heldAttackAnswer({
          encounter: encounter({ revision: 6 } as never),
          roll: rollOf(AttackOutcome.HIT, 7),
          pending: undefined,
        }),
      );
      const onHeld = vi.fn();
      const { el, settle, button, type } = await toStepTwo({ onHeld });
      await type('1');
      button('Confirmar 1').click();
      await settle();
      expect(onHeld).toHaveBeenCalledWith('h1');
      expect(close).not.toHaveBeenCalled();
      expect(el.querySelector('app-held-roll-prompt')).not.toBeNull();
      expect(flat(el.querySelector('.body'))).not.toContain('Errou');
      expect(flat(el.querySelector('.body'))).not.toContain('o ataque errou');
      button('Ficar com o 1').click();
      await settle();
      expect(answerHeldRoll).toHaveBeenCalledTimes(1);
      expect(flat(el.querySelector('.body'))).toContain('Acertou');
    });
  });

  describe('a roll held for other reactions', () => {
    // A held roll leaves the window open.
    const heldOut = () => ({
      encounter: encounter({
        revision: 5,
        combatants: both(),
        reactionWindows: [window],
        reactionWait: { titlePt: 'Esperando o mestre' },
      } as never),
      result: { used: false },
    });
    const emptied = () =>
      encounter({
        revision: 9,
        combatants: [
          combatant({ id: 'caio', label: 'Caio', side: CombatantSide.PARTY, mine: true }),
        ],
        reactionWindows: [],
      } as never);

    it('gives way to the held sentence with nothing to confirm, then asks the damage here', async () => {
      answerReaction.mockResolvedValue(heldOut());
      let pendings: object[] = [];
      const { el, settle, button, type, state } = await toStepTwo({ pendings: () => pendings });
      await type('14');
      button('Confirmar 14').click();
      await settle();
      expect(el.querySelector('[data-roll]')).toBeNull();
      expect(flat(el.querySelector('.body [role=status]'))).toContain(
        'A sua jogada espera as reações de outros.',
      );
      const ways = Array.from(el.querySelectorAll('app-sheet-frame button'));
      expect(ways.map((b) => b.getAttribute('aria-label'))).toEqual(['Fechar']);
      pendings = [pendingFor('p1', 'equipment:longsword')];
      state.apply(emptied());
      await settle();
      await settle();
      expect(close).not.toHaveBeenCalled();
      expect(flat(el.querySelector('.body'))).toContain('Role 1d8 para o dano');
    });

    it('closes when the hold ends and the result cannot be had', async () => {
      answerReaction.mockResolvedValue(heldOut());
      const { settle, button, type, state } = await toStepTwo();
      await type('14');
      button('Confirmar 14').click();
      await settle();
      state.apply(emptied());
      await settle();
      await settle();
      expect(close).toHaveBeenCalled();
    });
  });

  describe('a roll the server drops after holding it', () => {
    const DROPPED = 'A sua jogada não aconteceu. Dá para enviar de novo.';
    /** The window is still listed; `waiting` while another window holds the roll. */
    const listed = (revision: number, waiting: boolean) =>
      encounter({
        revision,
        combatants: both(),
        reactionWindows: [window],
        reactionWait: waiting
          ? { titlePt: 'Esperando o mestre', detailPt: 'O turno continua quando ele responder.' }
          : undefined,
      } as never);
    const value = (el: HTMLElement) =>
      el.querySelector<HTMLInputElement>('[data-roll] input')?.value;

    async function sendAndHold(opts: Opts = {}) {
      answerReaction.mockResolvedValue({ encounter: listed(5, true), result: { used: false } });
      const s = await toStepTwo(opts);
      await s.type('14');
      s.button('Confirmar 14').click();
      await s.settle();
      return s;
    }
    async function drop(s: Awaited<ReturnType<typeof toStepTwo>>, revision = 7) {
      s.state.apply(listed(revision, false));
      await s.settle();
      await s.settle();
      await s.settle();
    }

    it('gives the fields back at once when a retry answered late brings the use dropped', async () => {
      answerReaction
        .mockRejectedValueOnce(new ConnectError('gone', Code.Unavailable))
        .mockResolvedValue({ encounter: listed(7, false), result: { used: false } });
      const s = await toStepTwo();
      await s.type('14');
      s.button('Confirmar 14').click();
      await s.settle();
      s.button('Confirmar 14').click();
      await s.settle();
      await s.settle();
      await s.settle();
      expect(answerReaction).toHaveBeenCalledTimes(2);
      expect(flat(s.el.querySelector('[role=alert]'))).toContain(DROPPED);
      expect(flat(s.el.querySelector('.body'))).not.toContain('A sua jogada espera');
      expect(value(s.el)).toBe('14');
    });

    it('gives the fields back with the typed number after a wait for reactions, and sends again', async () => {
      const s = await sendAndHold();
      s.state.apply(listed(6, true));
      await s.settle();
      expect(flat(s.el.querySelector('.body'))).toContain('A sua jogada espera');
      await drop(s);
      expect(flat(s.el.querySelector('[role=alert]'))).toContain(DROPPED);
      expect(flat(s.el.querySelector('.body'))).not.toContain('A sua jogada espera');
      expect(value(s.el)).toBe('14');
      expect(markReactionRolling).toHaveBeenCalledTimes(2);
      s.button('Confirmar 14').click();
      await s.settle();
      expect(answerReaction).toHaveBeenCalledTimes(2);
    });

    it('gives them back after a held question that left no roll', async () => {
      const die = heldLucky([1], 6, {
        holdId: 'h-weapon',
        kind: HeldRollKind.WEAPON_ATTACK,
        attackKey: 'equipment:longsword',
        targetId: 'z1',
      });
      const asked = encounter({
        revision: 5,
        combatants: [
          combatant({
            id: 'caio',
            label: 'Caio',
            side: CombatantSide.PARTY,
            mine: true,
            heldRollOffer: die as never,
          }),
          combatant({ id: 'z1', label: 'Zumbi 1' }),
        ],
        reactionWindows: [window],
      } as never);
      answerReaction.mockResolvedValue({ encounter: asked, result: { used: true }, held: die });
      const s = await toStepTwo();
      await s.type('14');
      s.button('Confirmar 14').click();
      await s.settle();
      await drop(s);
      expect(s.el.querySelector('app-held-roll-prompt')).toBeNull();
      expect(flat(s.el.querySelector('[role=alert]'))).toContain(DROPPED);
      expect(value(s.el)).toBe('14');
    });

    it('goes back to step 1 with the line when the target cannot be aimed at any more', async () => {
      let fallen = false;
      const s = await sendAndHold({ gone: () => fallen });
      fallen = true;
      await drop(s);
      expect(s.el.querySelector('[data-roll]')).toBeNull();
      expect(flat(s.el.querySelector('[role=alert]'))).toContain(DROPPED);
      expect(s.button('Deixar passar')).toBeTruthy();
    });

    it('is an alert again once the step is back: Esc and the backdrop leave it open', async () => {
      const s = await sendAndHold({ real: true });
      expect(s.ref!.disableClose).toBe(false);
      await drop(s);
      expect(flat(s.el.querySelector('[role=alert]'))).toContain(DROPPED);
      document.body.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
      (document.querySelector('.cdk-overlay-backdrop') as HTMLElement).click();
      await s.settle();
      expect(s.ref!.getState()).toBe(MatDialogState.OPEN);
      s.ref!.close();
    });

    it('does not bring back the old error of the held question on the next send', async () => {
      const die = heldLucky([1], 6, {
        holdId: 'h-weapon',
        kind: HeldRollKind.WEAPON_ATTACK,
        attackKey: 'equipment:longsword',
        targetId: 'z1',
      });
      const asked = encounter({
        revision: 5,
        combatants: [
          combatant({
            id: 'caio',
            label: 'Caio',
            side: CombatantSide.PARTY,
            mine: true,
            heldRollOffer: die as never,
          }),
          combatant({ id: 'z1', label: 'Zumbi 1' }),
        ],
        reactionWindows: [window],
      } as never);
      answerReaction.mockResolvedValueOnce({ encounter: asked, result: { used: true }, held: die });
      answerReaction.mockResolvedValue({ encounter: listed(9, true), result: { used: false } });
      answerHeldRoll.mockRejectedValue(new ConnectError('down', Code.Unavailable));
      const s = await toStepTwo();
      await s.type('14');
      s.button('Confirmar 14').click();
      await s.settle();
      s.button('Ficar com o 1').click();
      await s.settle();
      expect(s.el.querySelector('[role=alert]')).not.toBeNull();
      await drop(s);
      s.button('Confirmar 14').click();
      await s.settle();
      expect(answerReaction).toHaveBeenCalledTimes(2);
      expect(flat(s.el.querySelector('.body'))).toContain('A sua jogada espera');
      expect(s.el.querySelector('[role=alert]')).toBeNull();
    });

    it('reads the creatures again at an app-only table, and leaves a fallen one unpicked', async () => {
      let fallen = false;
      answerReaction.mockResolvedValue({ encounter: listed(5, true), result: { used: false } });
      const s = setup({
        mode: DiceMode.APP,
        preference: DicePreference.APP,
        second: true,
        gone: () => fallen,
      });
      await s.settle();
      s.button('Atacar o Zumbi 1').click();
      await s.settle();
      fallen = true;
      await drop(s);
      await s.settle();
      expect(flat(s.el.querySelector('[role=alert]'))).toContain(DROPPED);
      expect(flat(s.el.querySelector('app-readied-aim'))).not.toContain('Zumbi 1');
      expect(flat(s.el.querySelector('app-readied-aim'))).toContain('Zumbi 2');
      const use = s.el.querySelector('[data-use]') as HTMLButtonElement;
      expect(flat(use)).toBe('Atacar');
      use.click();
      await s.settle();
      expect(answerReaction).toHaveBeenCalledTimes(1);
      expect(markReactionRolling).not.toHaveBeenCalled();
    });

    it('keeps the list pickable, unpicked, and offers "Tentar de novo" when that read fails', async () => {
      let fallen = false;
      let down = false;
      answerReaction.mockResolvedValue({ encounter: listed(5, true), result: { used: false } });
      const s = setup({
        mode: DiceMode.APP,
        preference: DicePreference.APP,
        second: true,
        gone: () => fallen,
        failOptions: () => down,
      });
      await s.settle();
      s.button('Atacar o Zumbi 1').click();
      await s.settle();
      fallen = true;
      down = true;
      // The combat names the second zombie too, so the button can say which one is aimed at.
      s.state.apply(
        encounter({
          revision: 7,
          combatants: [...both(), combatant({ id: 'z2', label: 'Zumbi 2' })],
          reactionWindows: [window],
        } as never),
      );
      await s.settle();
      await s.settle();
      await s.settle();
      await s.settle();
      const list = () => flat(s.el.querySelector('app-readied-aim'));
      const use = () => s.el.querySelector('[data-use]') as HTMLButtonElement;
      expect(list()).toContain('Não deu para ler quem está ao alcance.');
      expect(list()).toContain('Zumbi 2');
      expect(s.el.querySelector('app-readied-aim input:checked')).toBeNull();
      expect(flat(use())).toBe('Atacar');
      expect(use().getAttribute('aria-disabled')).toBe('true');
      const radios = s.el.querySelectorAll<HTMLInputElement>('app-readied-aim input[type=radio]');
      radios[radios.length - 1].click();
      await s.settle();
      expect(flat(use())).toBe('Atacar o Zumbi 2');
      expect(use().getAttribute('aria-disabled')).not.toBe('true');
      down = false;
      s.button('Tentar de novo').click();
      await s.settle();
      await s.settle();
      expect(list()).not.toContain('Não deu para ler');
      expect(list()).not.toContain('Zumbi 1');
      // The creature picked on the old list is in the new one, so it stays.
      expect(flat(use())).toBe('Atacar o Zumbi 2');
      expect(s.button('Tentar de novo')).toBeUndefined();
    });
  });

  describe('a held weapon cantrip with a second creature (#868)', () => {
    const second = (ally: boolean, player: boolean, id: string, label: string) => ({
      combatantId: id,
      label,
      ally,
      player,
    });
    const cantripHit = (creature = second(true, true, 'br', 'Brisa'), critical = false) => ({
      encounter: encounter({ revision: 5 } as never),
      attackRoll: create(AttackRollSchema, {
        outcome: critical ? AttackOutcome.CRITICAL_HIT : AttackOutcome.HIT,
        d20: { total: 17 },
      } as never),
      pendingDamage: create(PendingDamageSchema, {
        id: 'p1',
        attackerId: 'caio',
        targetId: 'z1',
        attackKey: 'equipment:longsword',
        status: PendingDamageStatus.AWAITING_ROLL,
        critical,
        diceCount: 2,
        diceSides: 8,
        bonus: 3,
        damageTypePt: 'cortante',
        parts: [
          {
            key: 'weapon',
            labelPt: 'Lâmina de Brasa com Espada longa',
            diceCount: 1,
            diceSides: 8,
            flat: 3,
            damageTypeKey: 'damage-type:slashing',
            damageTypePt: 'cortante',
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
        secondCreatures: [creature],
        secondDice: { diceCount: 1, diceSides: 8, bonus: 3, damageTypePt: 'fogo' },
        secondWithinFt: 5,
      } as never),
    });
    const rolled = (targetId: string, status: PendingDamageStatus) => ({
      encounter: encounter({ revision: 6 } as never),
      pending: create(PendingDamageSchema, {
        id: 'p1',
        status: PendingDamageStatus.APPLIED,
        amount: 12,
      } as never),
      cast: [
        create(PendingDamageSchema, {
          id: 'p2',
          targetId,
          status,
          amount: 7,
          damageTypePt: 'fogo',
          roll: { diceCount: 1, diceSides: 8, faces: [4], modifier: 3, total: 7 },
        } as never),
      ],
    });

    const cards = (s: ReturnType<typeof setup>) =>
      flat(s.el.querySelector('app-attack-damage-step app-choice-cards'));

    /** The release in an app-only table: the answer comes with the hit, and the damage step is on screen. */
    async function hitInApp(hit: ReturnType<typeof cantripHit>) {
      answerReaction.mockResolvedValue(hit);
      const s = setup({ mode: DiceMode.APP, preference: DicePreference.APP });
      await s.settle();
      s.button('Atacar o Zumbi 1').click();
      await s.settle();
      return s;
    }
    const choose = async (s: ReturnType<typeof setup>, name: string) => {
      Array.from(s.el.querySelectorAll('app-choice-cards label'))
        .find((l) => flat(l).startsWith(name))!
        .querySelector('input')!
        .click();
      await s.settle();
    };
    const rollInApp = async (s: ReturnType<typeof setup>) => {
      Array.from(s.el.querySelectorAll('app-attack-damage-step button'))
        .find((b) => flat(b).includes('no app'))!
        .dispatchEvent(new Event('click'));
      await s.settle();
    };

    it('says that the second damage waits for the master', async () => {
      rollDamage.mockResolvedValue(rolled('br', PendingDamageStatus.ROLLED));
      const s = await hitInApp(cantripHit());
      await choose(s, 'Brisa');
      await rollInApp(s);
      expect(flat(s.el.querySelector('.body'))).toContain('Também em Brisa: 7 de fogo');
      expect(flat(s.el.querySelector('[data-testid=hit-waiting]'))).toBe(
        'O dano em Brisa espera o mestre.',
      );
    });

    for (const critical of [false, true]) {
      const hit = critical ? 'a critical hit' : 'a hit';

      it(`rolls the second damage in the app with the hit's, on ${hit}`, async () => {
        rollDamage.mockResolvedValue(rolled('z2', PendingDamageStatus.APPLIED));
        const s = await hitInApp(cantripHit(second(false, false, 'z2', 'Zumbi 2'), critical));
        expect(cards(s).includes('o crítico não dobra')).toBe(critical);
        await rollInApp(s);
        expect(rollDamage.mock.calls[0]).toContainEqual({ targetId: 'z2' });
        expect(flat(s.el.querySelector('.body'))).toContain('Também em Zumbi 2: 7 de fogo');
        expect(s.el.querySelector('[data-testid=hit-waiting]')).toBeNull();
      });

      it(`sends the typed parts and the second creature's sum last, on ${hit}`, async () => {
        answerReaction.mockResolvedValue(
          cantripHit(second(false, false, 'z2', 'Zumbi 2'), critical),
        );
        rollDamage.mockResolvedValue(rolled('z2', PendingDamageStatus.APPLIED));
        const s = await toStepTwo({
          row: { actionNamePt: 'Lâmina de Brasa com Espada longa' },
        });
        await s.type('14');
        s.button('Confirmar 14').click();
        await s.settle();
        expect(cards(s).includes('o crítico não dobra')).toBe(critical);
        const labels = Array.from(
          s.el.querySelectorAll('app-attack-damage-step .type__label'),
          (l) => flat(l),
        );
        expect(labels).toHaveLength(3);
        expect(labels.at(-1)).toBe('Lâmina de Brasa em Zumbi 2: 1d8');
        const fields = s.el.querySelectorAll<HTMLInputElement>('input.type__field');
        for (const [i, sum] of ['5', '6', '4'].entries()) {
          fields[i].value = sum;
          fields[i].dispatchEvent(new Event('input'));
        }
        await s.settle();
        s.el.querySelector('app-attack-damage-step form')!.dispatchEvent(new Event('submit'));
        await s.settle();
        expect(rollDamage).toHaveBeenCalledTimes(1);
        expect(rollDamage.mock.calls[0]).toContainEqual({ parts: true });
        expect(rollDamage.mock.calls[0]).toContainEqual({ targetId: 'z2', sum: 4 });
        expect(rollDamage.mock.calls[0]).toContainEqual(
          expect.objectContaining({
            typedParts: [
              { damageType: 'damage-type:slashing', sum: 5 },
              { damageType: 'damage-type:fire', sum: 6 },
            ],
          }),
        );
        expect(flat(s.el.querySelector('.body'))).toContain('Também em Zumbi 2: 7 de fogo');
      });
    }
  });

  describe('the result', () => {
    const hitWith = (status = PendingDamageStatus.AWAITING_ROLL) =>
      answered({
        attackRoll: rollOf(AttackOutcome.HIT, 17),
        pendingDamage: create(
          PendingDamageSchema,
          pendingFor('p1', 'equipment:longsword', status) as never,
        ),
      });

    async function toResult(res: object, opts: Opts = {}) {
      answerReaction.mockResolvedValue(res);
      const s = await toStepTwo(opts);
      await s.type('11');
      s.button('Confirmar 11').click();
      await s.settle();
      return s;
    }

    const closeButton = (el: HTMLElement) =>
      el.querySelector('button[aria-label=Fechar]') as HTMLButtonElement | null;

    it('can be closed while the damage is owed, and stops asking when the damage is gone', async () => {
      let pendings: object[] = [pendingFor('p1', 'equipment:longsword')];
      const s = await toResult(hitWith(), { pendings: () => pendings });
      expect(closeButton(s.el)).not.toBeNull();
      expect(TestBed.inject(MatDialogRef).disableClose).toBe(false);
      pendings = [];
      s.state.apply(
        encounter({
          revision: 8,
          combatants: [
            combatant({ id: 'caio', label: 'Caio', side: CombatantSide.PARTY, mine: true }),
          ],
        } as never),
      );
      await s.settle();
      await s.settle();
      expect(flat(s.el.querySelector('.body'))).not.toContain('Role 1d8');
      expect(flat(s.el.querySelector('.body'))).not.toContain('errou');
      expect(s.button('Voltar à sessão')).toBeTruthy();
    });

    it('stops asking the damage when the combat is over', async () => {
      const s = await toResult(hitWith(), {
        pendings: () => [pendingFor('p1', 'equipment:longsword')],
      });
      s.state.apply(encounter({ revision: 8, status: EncounterStatus.ENDED } as never));
      await s.settle();
      expect(s.button('Voltar à sessão')).toBeTruthy();
    });

    it('turns a hit that waited for a reaction into the miss', async () => {
      let pendings: object[] = [
        pendingFor('p1', 'equipment:longsword', PendingDamageStatus.AWAITING_REACTION),
      ];
      const s = await toResult(hitWith(PendingDamageStatus.AWAITING_REACTION), {
        pendings: () => pendings,
      });
      expect(flat(s.el.querySelector('.body'))).toContain('Esperando o mestre.');
      pendings = [];
      s.state.apply({ ...s.state.encounter()!, revision: 40 });
      await s.settle();
      await s.settle();
      expect(flat(s.el.querySelector('.body'))).toContain('Errou');
    });

    it('names the target with the action, and says after a miss when the reaction comes back', async () => {
      const s = await toResult(answered({ attackRoll: rollOf(AttackOutcome.MISS, 4) }));
      expect(flat(s.el.querySelector('.body'))).toContain('Zumbi 1 · Espada longa');
      expect(flat(s.el.querySelector('.body'))).toContain(
        'A reação foi usada; ela volta no começo da sua vez.',
      );
    });

    it('moves the focus to "Voltar à sessão" once the damage is rolled', async () => {
      rollDamage.mockResolvedValue({
        encounter: encounter({ revision: 6 } as never),
        pending: create(PendingDamageSchema, {
          id: 'p1',
          status: PendingDamageStatus.APPLIED,
        } as never),
      });
      const s = await toResult(hitWith(), {
        pendings: () => [pendingFor('p1', 'equipment:longsword')],
      });
      await s.type('5');
      s.button('Confirmar 8').click();
      await s.settle();
      await s.settle();
      expect(document.activeElement).toBe(s.button('Voltar à sessão'));
    });
  });

  describe('what became of the release, read from the combat (#938)', () => {
    // The wait of the window began before the release's own questions were held.
    const began = Date.now();
    const fired = { waitBeganAt: timestampFromMs(began) };
    const windowsOpen = (offer: object | null, revision: number) =>
      encounter({
        revision,
        combatants: [
          combatant({
            id: 'caio',
            label: 'Caio',
            side: CombatantSide.PARTY,
            mine: true,
            heldRollOffer: (offer ?? undefined) as never,
          }),
          combatant({ id: 'z1', label: 'Zumbi 1' }),
        ],
        reactionWindows: [{ ...window, ...fired }],
      } as never);
    /** The roll was resolved: the window left the combat with it. */
    const resolved = (revision: number) => ({
      ...windowsOpen(null, revision),
      reactionWindows: [],
    });
    const weaponDie = heldLucky([1], 6, {
      holdId: 'h-weapon',
      kind: HeldRollKind.WEAPON_ATTACK,
      attackKey: 'equipment:longsword',
      targetId: 'z1',
      ...askedAt(began + 1000),
    });
    const spellDie = heldLucky([1], 7, {
      holdId: 'h-spell',
      kind: HeldRollKind.SPELL_ATTACK,
      attackKey: '',
      targetId: '',
      ...askedAt(began + 1000),
    });
    const prompt = (el: HTMLElement) => el.querySelector('app-held-roll-prompt');
    const heldForReaction = () => ({ encounter: windowsOpen(null, 5), result: { used: false } });

    // At a table that rolls in the app, with the creature named at "Preparar", no mark is made and the window has no wait.
    const unmarked: Opts = { ...boltOpts(), mode: DiceMode.APP, preference: DicePreference.APP };

    it('asks a held spell question with no wait begun on reading the screen again or on another device', async () => {
      const s = setup({ ...unmarked, held: spellDie });
      await s.settle();
      await s.settle();
      expect(prompt(s.el)).not.toBeNull();
    });

    it('asks it on the sheet already open when the master releases the spell for the player', async () => {
      const s = setup(unmarked);
      await s.settle();
      expect(prompt(s.el)).toBeNull();
      const e = windowsOpen(spellDie, 6);
      s.state.apply({ ...e, reactionWindows: [window] });
      await s.settle();
      await s.settle();
      expect(prompt(s.el)).not.toBeNull();
    });

    async function toHeld(s: Awaited<ReturnType<typeof toStepTwo>>) {
      await s.type('14');
      s.button('Confirmar 14').click();
      await s.settle();
    }

    it('asks the die question of a held weapon that comes after a reaction hold', async () => {
      answerReaction.mockResolvedValue(heldForReaction());
      const s = await toStepTwo();
      await toHeld(s);
      s.state.apply(windowsOpen(weaponDie, 6));
      await s.settle();
      await s.settle();
      expect(prompt(s.el)).not.toBeNull();
      expect(flat(s.el.querySelector('.body'))).not.toContain('espera as reações');
    });

    it('asks the die question of a held spell that comes after a reaction hold', async () => {
      answerReaction.mockResolvedValue(heldForReaction());
      const s = await toSpellStep(boltOpts());
      await toHeld(s);
      s.state.apply(windowsOpen(spellDie, 6));
      await s.settle();
      await s.settle();
      expect(prompt(s.el)).not.toBeNull();
    });

    it('tells the page its call is in the air until the answer is back', async () => {
      let answer!: (r: object) => void;
      answerReaction.mockReturnValue(new Promise((resolve) => (answer = resolve)));
      const asking = new ReleaseAsking({ kind: ReadiedKind.ATTACK, actionKey: 'x' }, window);
      const s = await toStepTwo({ asking });
      await toHeld(s);
      expect(asking.inAir()).toBe(true);
      answer({ encounter: windowsOpen(null, 5) });
      await s.settle();
      await s.settle();
      expect(asking.inAir()).toBe(false);
    });

    it('asks once when the stream brings the question before the answer does', async () => {
      let answer!: (r: object) => void;
      answerReaction.mockReturnValue(new Promise((resolve) => (answer = resolve)));
      const s = await toStepTwo();
      await toHeld(s);
      s.state.apply(windowsOpen(weaponDie, 5));
      await s.settle();
      answer({ encounter: windowsOpen(weaponDie, 5), result: { used: true }, held: weaponDie });
      await s.settle();
      await s.settle();
      expect(s.el.querySelectorAll('app-held-roll-prompt').length).toBe(1);
    });

    it('clears a question answered on another device and keeps a way on', async () => {
      answerReaction.mockResolvedValue({
        encounter: windowsOpen(weaponDie, 5),
        result: { used: true },
        held: weaponDie,
      });
      const s = await toStepTwo();
      await toHeld(s);
      s.state.apply(resolved(6));
      await s.settle();
      await s.settle();
      expect(prompt(s.el)).toBeNull();
      expect(s.button('Voltar à sessão')).toBeTruthy();
    });

    it('clears a question this browser answered somewhere else and keeps a way on', async () => {
      answerReaction.mockResolvedValue({
        encounter: windowsOpen(weaponDie, 5),
        result: { used: true },
        held: weaponDie,
      });
      const s = await toStepTwo();
      await toHeld(s);
      markAnsweredHere(weaponDie);
      s.state.apply(resolved(6));
      await s.settle();
      await s.settle();
      expect(prompt(s.el)).toBeNull();
      expect(s.button('Voltar à sessão')).toBeTruthy();
    });

    const boltCast = (status: PendingDamageStatus) =>
      answered({
        cast: create(SpellCastSchema, {
          spellKey: 'spell:guiding-bolt',
          targets: [{ combatantId: 'z1', outcome: AttackOutcome.HIT, pendingDamageId: 'p1' }],
          pendingDamages: [
            create(PendingDamageSchema, pendingFor('p1', 'spell:guiding-bolt', status) as never),
          ],
        } as never),
      });

    async function boltWaiting(pendings: () => object[]) {
      answerReaction.mockResolvedValue(boltCast(PendingDamageStatus.AWAITING_REACTION));
      const s = await toSpellStep({ ...boltOpts(), pendings });
      await toHeld(s);
      return s;
    }

    it("asks a cast's damage here once the target's reaction is answered", async () => {
      let status = PendingDamageStatus.AWAITING_REACTION;
      const s = await boltWaiting(() => [pendingFor('p1', 'spell:guiding-bolt', status)]);
      expect(flat(s.el.querySelector('.body'))).not.toContain('Role 1d8');
      status = PendingDamageStatus.AWAITING_ROLL;
      s.state.apply({ ...s.state.encounter()!, revision: 40 });
      await s.settle();
      await s.settle();
      expect(flat(s.el.querySelector('.body'))).toContain('Role 1d8 para o dano');
    });

    it("ends a cast's damage that the target's reaction stopped", async () => {
      let pendings: object[] = [
        pendingFor('p1', 'spell:guiding-bolt', PendingDamageStatus.AWAITING_REACTION),
      ];
      const s = await boltWaiting(() => pendings);
      expect(flat(s.el.querySelector('.body'))).toContain('Esperando o mestre.');
      pendings = [];
      s.state.apply({ ...s.state.encounter()!, revision: 40 });
      await s.settle();
      await s.settle();
      expect(flat(s.el.querySelector('.body'))).not.toContain('Esperando o mestre.');
      expect(flat(s.el.querySelector('.body'))).not.toContain('Role 1d8');
      expect(s.button('Voltar à sessão')).toBeTruthy();
    });

    it('leaves a question held before the window fired (the same weapon), and the window can still be used', async () => {
      const onHeld = vi.fn();
      const before = heldLucky([1], 6, {
        holdId: 'h-opportunity',
        kind: HeldRollKind.WEAPON_ATTACK,
        attackKey: 'equipment:longsword',
        targetId: 'z1',
        ...askedAt(began - 1000),
      });
      const s = setup({ window: fired, held: before, onHeld });
      await s.settle();
      await s.settle();
      expect(prompt(s.el)).toBeNull();
      expect(onHeld).not.toHaveBeenCalled();
      s.button('Atacar o Zumbi 1').click();
      await s.settle();
      expect(s.el.querySelector('[data-roll]')).not.toBeNull();
    });

    const reloaded = (held: object, opts: Opts) =>
      setup({ window: fired, held, second: true, ...opts });
    const head = (el: HTMLElement) => flat(el.querySelector('app-readied-release-view p.what'));

    it('names the target of the question it asked from the combat, on a weapon result', async () => {
      answerHeldRoll.mockResolvedValue(
        heldAttackAnswer({
          encounter: encounter({ revision: 6, combatants: both() } as never),
          roll: rollOf(AttackOutcome.MISS, 4),
          pending: undefined,
        }),
      );
      const s = reloaded(weaponDie, { row: { targetCombatantId: '' } });
      await s.settle();
      await s.settle();
      expect(prompt(s.el)).not.toBeNull();
      s.button('Ficar com o 1').click();
      await s.settle();
      expect(flat(s.el.querySelector('.body'))).toContain('Zumbi 1 · Espada longa');
    });

    const twoBolts = (targets: readonly string[]) =>
      create(SpellCastSchema, {
        spellKey: 'spell:guiding-bolt',
        targets: targets.map((combatantId) => ({ combatantId, outcome: AttackOutcome.MISS })),
      } as never);

    it('names the target of a spell the sheet asked from the combat, on its result', async () => {
      answerHeldRoll.mockResolvedValue(
        heldAnswer({ result: { case: 'spellCast', value: { cast: twoBolts(['z1']) } } }),
      );
      const s = reloaded(spellDie, {
        ...boltOpts(),
        row: { ...boltOpts().row, targetCombatantId: '' },
      });
      await s.settle();
      await s.settle();
      s.button('Ficar com o 1').click();
      await s.settle();
      expect(head(s.el)).toBe('Zumbi 1 · Raio Guia');
    });

    it('heads the result of a spell with two targets with its name alone', async () => {
      answerReaction.mockResolvedValue(answered({ cast: twoBolts(['z1', 'z2']) }));
      const s = await toSpellStep(boltOpts());
      await toHeld(s);
      expect(head(s.el)).toBe('Raio Guia');
    });

    it("names target and action on a spell's miss, and says when the reaction comes back", async () => {
      answerReaction.mockResolvedValue(
        answered({
          cast: create(SpellCastSchema, {
            spellKey: 'spell:guiding-bolt',
            targets: [{ combatantId: 'z1', outcome: AttackOutcome.MISS }],
          } as never),
        }),
      );
      const s = await toSpellStep(boltOpts());
      await toHeld(s);
      expect(flat(s.el.querySelector('.body'))).toContain('Zumbi 1 · Raio Guia');
      expect(flat(s.el.querySelector('.body'))).toContain(
        'A reação foi usada; ela volta no começo da sua vez.',
      );
    });

    it('stops asking a damage that is rolled and waits for the master', async () => {
      let status = PendingDamageStatus.AWAITING_ROLL;
      answerReaction.mockResolvedValue(
        answered({
          attackRoll: rollOf(AttackOutcome.HIT, 17),
          pendingDamage: create(
            PendingDamageSchema,
            pendingFor('p1', 'equipment:longsword') as never,
          ),
        }),
      );
      const s = await toStepTwo({
        pendings: () => [pendingFor('p1', 'equipment:longsword', status)],
      });
      await toHeld(s);
      status = PendingDamageStatus.ROLLED;
      s.state.apply({ ...s.state.encounter()!, revision: 40 });
      await s.settle();
      await s.settle();
      expect(flat(s.el.querySelector('.body'))).not.toContain('Role 1d8');
      expect(s.button('Voltar à sessão')).toBeTruthy();
    });

    it("forgets the server's count of d20 when the target changes", async () => {
      answerReaction.mockRejectedValue(
        new ConnectError('the roll takes 2 d20', Code.InvalidArgument),
      );
      const s = setup({ second: true });
      // The mark's answer is the combat as it is: both creatures stay in it.
      markReactionRolling.mockImplementation(async () => s.state.encounter()!);
      await s.settle();
      s.button('Atacar o Zumbi 1').click();
      await s.settle();
      await toHeld(s);
      expect(s.el.querySelectorAll('[data-roll] input').length).toBe(2);
      s.button('Voltar').click();
      await s.settle();
      const other = Array.from(s.el.querySelectorAll('input[type=radio]')).find((r) =>
        flat(r.closest('label') ?? r.parentElement).includes('Zumbi 2'),
      ) as HTMLInputElement;
      other.click();
      await s.settle();
      s.button('Atacar o Zumbi 2').click();
      await s.settle();
      expect(s.el.querySelectorAll('[data-roll] input').length).toBe(1);
    });

    it('never reads a result with no outcome yet as a miss', async () => {
      answerReaction.mockResolvedValue(
        answered({ attackRoll: rollOf(AttackOutcome.UNSPECIFIED, 7) }),
      );
      const s = await toStepTwo();
      await toHeld(s);
      expect(flat(s.el.querySelector('.body'))).not.toContain('Errou');
      expect(flat(s.el.querySelector('.body'))).not.toContain('errou');
    });
  });

  it('closes on the answer of a release with no roll, as on main', async () => {
    answerReaction.mockResolvedValue(
      answered({ cast: create(SpellCastSchema, { spellKey: 'spell:bless' } as never) }),
    );
    const s = setup({
      row: {
        kind: ReadiedKind.SPELL,
        actionKey: 'spell:bless',
        actionNamePt: 'Bênção',
        slotLevel: 1,
      },
      spellTargets: {
        spellKey: 'spell:bless',
        maxTargets: 3,
        targets: [{ combatantId: 'z1', label: 'Zumbi 1' }],
      },
      details: create(SpellDetailsSchema, { spell: { key: 'spell:bless', level: 1 } } as never),
    });
    await s.settle();
    (s.el.querySelector('[data-use]') as HTMLButtonElement).click();
    await s.settle();
    expect(close).toHaveBeenCalled();
  });

  it('puts the clock line above "Voltar" and "Confirmar"', async () => {
    const { el } = await toStepTwo();
    const clock = el.querySelector('[data-testid=readied-clock]')!;
    const back = Array.from(el.querySelectorAll('button')).find((b) => flat(b).includes('Voltar'))!;
    expect(clock.compareDocumentPosition(back) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
  });

  it('reads the line of the state now after "Voltar", even when the list was touched', async () => {
    const s = setup({
      window: {},
    });
    await s.settle();
    (s.el.querySelector('input[type=radio]') as HTMLInputElement).click();
    markReactionRolling.mockResolvedValue(marked(ReactionBusy.DICE));
    await s.settle();
    s.button('Atacar o Zumbi 1').click();
    await s.settle();
    markReactionRolling.mockResolvedValue(marked(undefined));
    s.button('Voltar').click();
    await s.settle();
    expect(flat(s.el.querySelector('[data-testid=readied-clock]'))).not.toContain('escolhendo');
  });

  describe('a refusal for the number of d20', () => {
    it('changes to two fields, keeps what was typed and says the sentence', async () => {
      answerReaction.mockRejectedValue(
        new ConnectError('the roll takes 2 d20', Code.InvalidArgument),
      );
      const s = await toStepTwo();
      await s.type('14');
      s.button('Confirmar 14').click();
      await s.settle();
      expect(flat(s.el.querySelector('.body [role=alert]'))).toContain(
        'O ataque leva dois d20: digite os dois.',
      );
      const inputs = s.el.querySelectorAll<HTMLInputElement>('[data-roll] input');
      expect(inputs.length).toBe(2);
      expect(inputs[0].value).toBe('14');
    });

    it('changes to one field', async () => {
      answerReaction.mockRejectedValue(
        new ConnectError('the roll takes 1 d20', Code.InvalidArgument),
      );
      const s = await toStepTwo({ rollMode: RollMode.DISADVANTAGE });
      await s.type('4', 0);
      await s.type('9', 1);
      s.button('Confirmar').click();
      await s.settle();
      expect(flat(s.el.querySelector('.body [role=alert]'))).toContain(
        'O ataque leva só um d20: digite de novo.',
      );
      expect(s.el.querySelectorAll('[data-roll] input').length).toBe(1);
    });
  });

  describe('a failed load at a table that may type its dice', () => {
    it('keeps the use button off and offers "Tentar de novo", never rolling in the app', async () => {
      let down = true;
      const s = setup({ failOptions: () => down });
      await s.settle();
      expect(
        (s.el.querySelector('[data-use]') as HTMLButtonElement).getAttribute('aria-disabled'),
      ).toBe('true');
      down = false;
      s.button('Tentar de novo').click();
      await s.settle();
      s.button('Atacar o Zumbi 1').click();
      await s.settle();
      expect(s.el.querySelector('[data-roll]')).not.toBeNull();
      expect(answerReaction).not.toHaveBeenCalled();
    });

    it('waits the same way for the details of a held spell', async () => {
      const s = setup({ ...boltOpts(), details: null });
      await s.settle();
      await s.settle();
      expect(flat(s.el.querySelector('.body'))).toContain('Não deu para ler a magia.');
      expect(s.button('Tentar de novo')).toBeTruthy();
      expect(
        (s.el.querySelector('[data-use]') as HTMLButtonElement).getAttribute('aria-disabled'),
      ).toBe('true');
    });
  });

  it('answers at once at a table where the app rolls', async () => {
    answerReaction.mockResolvedValue({ encounter: encounter({ revision: 5 } as never) });
    const { settle, button, el } = setup({ mode: DiceMode.APP, preference: DicePreference.APP });
    await settle();
    button('Atacar o Zumbi 1').click();
    await settle();
    expect(answerReaction).toHaveBeenCalledTimes(1);
    expect(el.querySelector('[data-roll]')).toBeNull();
  });

  it('draws the picker with both buttons where the players choose, the preference first', async () => {
    const { el } = await toStepTwo({
      mode: DiceMode.PLAYERS_CHOOSE,
      preference: DicePreference.APP,
    });
    const names = Array.from(el.querySelectorAll('[data-roll] button')).map((b) => flat(b));
    expect(names[0]).toContain('Rolar');
    expect(names.at(-1)).toContain('Voltar');
  });

  describe('the titles and the foot of step 2 (#938, drawings card 9 and 938-02)', () => {
    const textOfStep = (el: HTMLElement) => flat(el.querySelector('[data-roll]'));
    const disadvantage: Opts = {
      rollMode: RollMode.DISADVANTAGE,
      sources: [{ effect: RollMode.DISADVANTAGE, textPt: 'Zumbi a mais de 1,5 m' }],
    };
    const choose: Opts = { mode: DiceMode.PLAYERS_CHOOSE, preference: DicePreference.APP };
    const expectTitleBefore = (el: HTMLElement, title: string, next: string) => {
      const text = textOfStep(el);
      expect(text).toContain(title);
      expect(text.indexOf(title)).toBeLessThan(text.indexOf(next));
    };
    const releaseStep = async (opts: Opts, plus = 0) => {
      const s = setup(opts);
      await s.settle();
      for (let i = 0; i < plus; i++) {
        Array.from(s.el.querySelectorAll('button'))
          .find((b) => b.getAttribute('aria-label')?.startsWith('Pôr um raio'))!
          .click();
        await s.settle();
      }
      s.button('Soltar').click();
      await s.settle();
      return s;
    };

    it('writes the title of the pair above its sentence', async () => {
      const { el } = await toStepTwo(disadvantage);
      expectTitleBefore(el, 'Role 2d20 para Espada longa (+6)', 'Role os dois d20');
    });

    it('draws no foot when the step holds the buttons itself', async () => {
      const s = setup();
      await s.settle();
      expect(s.el.querySelector('.frame__foot')!.childElementCount).toBe(1);
      s.button('Atacar o Zumbi 1').click();
      await s.settle();
      expect(s.el.querySelector('.frame__foot')!.childElementCount).toBe(0);
    });

    it('writes the title above the two ways of one d20', async () => {
      const { el } = await toStepTwo(choose);
      expectTitleBefore(el, 'Role 1d20 para Espada longa (+6)', 'Rolar no app');
    });

    it('writes the title above the two ways of a pair', async () => {
      const { el } = await toStepTwo({ ...choose, ...disadvantage });
      expectTitleBefore(el, 'Role 2d20 para Espada longa (+6)', 'Rolar 2d20 no app');
    });

    it('writes the title above the two ways of a pool', async () => {
      const { el } = await releaseStep({
        ...choose,
        row: {
          kind: ReadiedKind.SPELL,
          actionKey: 'spell:sleep',
          actionNamePt: 'Sono',
          targetCombatantId: '',
          slotLevel: 1,
        },
        spellTargets: { spellKey: 'spell:sleep', maxTargets: 0, targets: [] },
      });
      expectTitleBefore(el, 'Role 5d8 para Sono: some os dados', 'Rolar no app');
    });

    it('writes the title above the two ways of the rays', async () => {
      const { el } = await releaseStep(
        {
          ...choose,
          row: {
            kind: ReadiedKind.SPELL,
            actionKey: 'spell:scorching-ray',
            actionNamePt: 'Raio Ardente',
            targetCombatantId: 'z1',
            slotLevel: 2,
          },
          spellTargets: {
            spellKey: 'spell:scorching-ray',
            maxTargets: 3,
            darts: [{ slotLevel: 2, darts: 3 }],
            targets: [{ combatantId: 'z1', label: 'Zumbi 1' }],
          },
        },
        3,
      );
      expectTitleBefore(el, 'Role 3d20 para Raio Ardente (+7)', 'Rolar no app');
    });
  });
});
