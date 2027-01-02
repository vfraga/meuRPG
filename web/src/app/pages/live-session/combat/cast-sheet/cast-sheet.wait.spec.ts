// A cast that waits for somebody's answer (RN-31): the sheet keeps what was chosen, the card says it waits, every control that
// casts is gone, and the end of the wait is read from the combat.
import { TestBed } from '@angular/core/testing';
import { MAT_DIALOG_DATA, MatDialogRef } from '@angular/material/dialog';
import { create } from '@bufbuild/protobuf';
import { Code, ConnectError } from '@connectrpc/connect';

import { DiceMode, DicePreference } from '../../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import {
  AreaPlacement,
  CombatantKind,
  EncounterStatus,
  HeldRollKind,
  PreviewSpellAreaResponseSchema,
  ReactionKind,
  ReactionWaitSchema,
  SpellCastSchema,
  SpellTargetsSchema,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { RollMode } from '../../../../../gen/meurpg/play/v1/combat_rolls_pb';
import {
  ActionEconomy,
  SpellAreaShape,
  SpellAttackType,
  SpellHitPointEffectKind,
} from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { CastHeld } from '../../../../core/combat/cast-wait';
import { CombatClient } from '../../../../core/combat/combat-client';
import { fakeCombatClient } from '../../../../core/combat/combat-client-testing';
import { CombatState } from '../../../../core/combat/combat-state';
import { combatant, encounter, reactionWindow } from '../../../../core/combat/combat-testing';
import { SpellCatalog } from '../../../../core/combat/spell-catalog';
import { heldAnswer, heldLucky } from '../../../../core/held-rolls/held-roll-testing';
import { ResourceClient } from '../../../../core/resources/resources-client';
import { nextTurn } from '../../../../../test-settle';
import { CastSheet, type CastSheetData } from './cast-sheet';

const flat = (n: Element | null | undefined) =>
  (n?.textContent ?? '')
    .replace(/\u00a0/g, ' ')
    .replace(/\s+/g, ' ')
    .trim();

const mine = (over: Record<string, unknown> = {}) =>
  combatant({ id: 's', label: 'Sálvia', kind: CombatantKind.PLAYER, mine: true, ...over });
const goblin = combatant({ id: 'g1', label: 'Goblin 1' });

const wait = (titlePt: string) => create(ReactionWaitSchema, { titlePt });
const combat = (over: Record<string, unknown> = {}, me = mine()) =>
  encounter({
    id: 'enc',
    revision: 1,
    currentCombatantId: me.id,
    reactionWait: wait('Esperando o mestre'),
    combatants: [me, goblin],
    ...over,
  } as never);

const reach = (rollMode = RollMode.NORMAL) => ({
  combatantId: 'g1',
  label: 'Goblin 1',
  distanceFt: 10,
  tooFar: false,
  rollMode,
  sources: [],
});

const targetsOf = (over: Record<string, unknown> = {}) =>
  create(SpellTargetsSchema, {
    spellKey: 'spell:x',
    maxTargets: 1,
    targets: [reach()],
    ...over,
  } as never);

const details = (over: Record<string, unknown> = {}) => ({
  spell: { level: 1 },
  damage: [],
  healBySlotLevel: {},
  higherLevel: [],
  ...over,
});

interface Over {
  data?: Record<string, unknown>;
  details?: unknown;
  client?: Record<string, unknown>;
  answerHeldRoll?: ReturnType<typeof vi.fn>;
}

async function open(over: Over = {}) {
  TestBed.resetTestingModule();
  const state = new CombatState();
  state.apply(combat({ reactionWait: undefined }));
  const data = {
    campaignId: 'c',
    encounterId: 'enc',
    casterId: 's',
    round: 2,
    spellKey: 'spell:x',
    name: 'Feitiço',
    level: 1,
    concentration: false,
    cantripDice: '',
    economy: ActionEconomy.ACTION,
    slots: [{ level: 1, free: 2, pact: false }],
    usage: [{ level: 1, total: 4, used: 2 }],
    pact: null,
    targets: targetsOf(),
    shieldFree: null,
    shieldName: '',
    attackBonus: 5,
    diceMode: DiceMode.PLAYERS_CHOOSE,
    preference: DicePreference.APP,
    state,
    ...over.data,
  } as unknown as CastSheetData;
  const close = vi.fn();
  const castSpell = vi.fn(async () => {
    throw new CastHeld(combat({ revision: 2 }));
  });
  TestBed.configureTestingModule({
    providers: [
      { provide: CombatClient, useValue: fakeCombatClient({ castSpell, ...over.client }) },
      { provide: ResourceClient, useValue: { answerHeldRoll: over.answerHeldRoll ?? vi.fn() } },
      {
        provide: SpellCatalog,
        useValue: { details: () => Promise.resolve(over.details ?? details()) },
      },
      { provide: MAT_DIALOG_DATA, useValue: data },
      { provide: MatDialogRef, useValue: { close } },
    ],
  });
  const fixture = TestBed.createComponent(CastSheet);
  const el = fixture.nativeElement as HTMLElement;
  const settle = async () => {
    for (let i = 0; i < 4; i++) {
      fixture.detectChanges();
      await fixture.whenStable();
      await nextTurn();
    }
    fixture.detectChanges();
  };
  await settle();
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  const sheet = fixture.componentInstance as any;
  const buttons = () => Array.from(el.querySelectorAll<HTMLButtonElement>('button'));
  const button = (label: string) => buttons().find((b) => flat(b).endsWith(label));
  const casts = () => buttons().filter((b) => flat(b).includes('Conjurar'));
  const hold = async (encounterAt = combat({ revision: 2 })) => {
    sheet.waiting.hold(encounterAt, combat({ reactionWait: undefined }));
    await settle();
  };
  /** A newer combat arrives. */
  const newer = async (over2: Record<string, unknown> = {}, me = mine()) => {
    state.apply(combat({ revision: 3, ...over2 }, me));
    await settle();
  };
  const status = () =>
    Array.from(el.querySelectorAll('[role="status"]')).map(flat).filter(Boolean).join(' | ');
  return {
    fixture,
    el,
    sheet,
    state,
    close,
    castSpell,
    settle,
    buttons,
    button,
    casts,
    hold,
    newer,
    status,
  };
}

beforeEach(() => {
  Element.prototype.scrollTo = vi.fn();
});

/** Every control that casts, and the sheet that draws it. */
const CONTROLS: [string, string, Over, (el: HTMLElement) => boolean][] = [
  [
    'the dice of a pool spell',
    'app-roll-picker',
    {
      details: details({
        hitPointEffect: {
          kind: SpellHitPointEffectKind.POOL,
          poolDiceCount: 5,
          poolDicePerLevel: 2,
          poolDiceSides: 8,
        },
      }),
      data: { targets: undefined },
    },
    (el) => !!el.querySelector('app-roll-picker'),
  ],
  [
    'the rays',
    'app-cast-rays',
    {
      details: details({ attackType: SpellAttackType.RANGED }),
      data: {
        spellKey: 'spell:scorching-ray',
        diceMode: DiceMode.PHYSICAL,
        targets: targetsOf({
          spellKey: 'spell:scorching-ray',
          maxTargets: 0,
          darts: [{ slotLevel: 1, darts: 3 }],
        }),
      },
    },
    (el) => !!el.querySelector('app-cast-rays'),
  ],
  [
    'the pair of d20',
    'app-multi-roll',
    {
      details: details({ attackType: SpellAttackType.RANGED }),
      data: {
        preset: { chosen: ['g1'], dealt: new Map() },
        targets: targetsOf({ targets: [reach(RollMode.ADVANTAGE)] }),
      },
    },
    (el) => !!el.querySelector('app-multi-roll'),
  ],
  [
    'the single d20',
    'app-roll-picker',
    {
      details: details({ attackType: SpellAttackType.RANGED }),
      data: { preset: { chosen: ['g1'], dealt: new Map() } },
    },
    (el) => !!el.querySelector('app-roll-picker'),
  ],
  [
    'the foot of an area',
    '.actions',
    {
      data: {
        targets: targetsOf({
          placement: AreaPlacement.CASTER,
          areaShape: SpellAreaShape.SPHERE,
          areaSizeFt: 15,
          targets: [],
        }),
      },
      client: {
        previewSpellArea: () =>
          Promise.resolve(
            create(PreviewSpellAreaResponseSchema, {
              targets: [{ combatantId: 'g1', label: 'Goblin 1' }],
            }),
          ),
      },
    },
    (el) => !!el.querySelector('[foot] .actions'),
  ],
  ['the plain foot', '.actions', {}, (el) => !!el.querySelector('[foot] .actions')],
];

describe('CastSheet: a held cast takes every way of casting away', () => {
  it.each(CONTROLS)('%s goes', async (_, selector, over, drawn) => {
    const h = await open(over);
    expect(drawn(h.el)).toBe(true);
    await h.hold();
    expect(h.el.querySelector(selector)).toBeNull();
    expect(h.casts()).toEqual([]);
    expect(h.button('Mudar o local')).toBeUndefined();
    expect(flat(h.el)).toContain('Esperando o mestre');
  });
});

describe('CastSheet: while the cast waits', () => {
  async function cast() {
    const h = await open({ data: { preset: { chosen: ['g1'], dealt: new Map() } } });
    h.button('Conjurar Feitiço')!.click();
    await h.settle();
    return h;
  }

  it('keeps what was chosen, says nothing was spent, and offers only the close button, outlined', async () => {
    const h = await cast();
    expect(flat(h.el.querySelector('.frame__title'))).toBe('Feitiço');
    const done = flat(h.el.querySelector('app-cast-done-parts'));
    expect(done).toContain('Espaço de magia 1º nível');
    expect(done).toContain('Alvos Goblin 1');
    expect(h.status()).toContain(
      'Esperando o mestre. A sua conjuração se resolve quando ele responder. Nada foi gasto até lá.',
    );
    expect(h.el.querySelector('[role="alert"]')).toBeNull();
    expect(h.el.querySelector('app-master-wait [role="status"], app-master-wait[role]')).toBeNull();
    const back = h.button('Voltar à sua vez')!;
    expect(back.classList.contains('mat-mdc-outlined-button')).toBe(true);
    expect(h.casts()).toEqual([]);
    expect(h.castSpell).toHaveBeenCalledTimes(1);
  });

  it('keeps waiting through a newer combat that still waits', async () => {
    const h = await cast();
    await h.newer();
    expect(flat(h.el)).toContain('Esperando o mestre');
  });

  it.each([
    ['no wait', { reactionWait: undefined }, mine()],
    ['the action used', {}, mine({ actionUsed: true })],
    ['the bonus action used', {}, mine({ bonusActionUsed: true })],
  ])('says the answer came with %s, the filled button focused', async (_, over, me) => {
    const h = await cast();
    await h.newer(over, me);
    expect(h.status()).toContain('A resposta veio. Volte à sua vez para ver como ficou.');
    expect(flat(h.el)).not.toContain('Esperando');
    const back = h.button('Voltar à sua vez')!;
    expect(back.classList.contains('mat-mdc-unelevated-button')).toBe(true);
    expect(document.activeElement).toBe(back);
    back.click();
    expect(h.close).toHaveBeenCalledWith(false);
  });

  it('asks the question about the caster’s own d20 in the card’s place', async () => {
    const h = await cast();
    const offer = heldLucky([1], 5, {
      holdId: 'hold-cast-wait',
      kind: HeldRollKind.SPELL_ATTACK,
    });
    await h.newer({ reactionWait: undefined }, mine({ heldRollOffer: offer }));
    expect(h.el.querySelector('app-held-roll-prompt')).not.toBeNull();
    expect(flat(h.el)).not.toContain('A resposta veio');
    expect(flat(h.el)).not.toContain('Esperando');
    expect(document.activeElement).toBe(h.el.querySelector('app-held-roll-prompt h3'));
  });

  it('shows the result once that question is answered', async () => {
    const answerHeldRoll = vi.fn().mockResolvedValue(
      heldAnswer({
        result: {
          case: 'spellCast',
          value: {
            encounter: combat({ revision: 4, reactionWait: undefined }),
            cast: create(SpellCastSchema, {}),
          },
        },
      }),
    );
    const h = await open({
      data: { preset: { chosen: ['g1'], dealt: new Map() } },
      answerHeldRoll,
    });
    h.button('Conjurar Feitiço')!.click();
    await h.settle();
    const offer = heldLucky([1], 5, {
      holdId: 'hold-cast-wait-2',
      kind: HeldRollKind.SPELL_ATTACK,
    });
    await h.newer({ reactionWait: undefined }, mine({ heldRollOffer: offer }));
    h.button('Ficar com o 1')!.click();
    await h.settle();
    expect(answerHeldRoll.mock.calls[0].slice(0, 2)).toEqual(['c', 'hold-cast-wait-2']);
    expect(h.el.querySelector('app-cast-result')).not.toBeNull();
    expect(h.el.querySelector('app-held-roll-prompt')).toBeNull();
    expect(flat(h.el)).not.toContain('Esperando');
  });

  it('closes when the fight ends', async () => {
    const h = await cast();
    await h.newer({ status: EncounterStatus.ENDED });
    expect(h.close).toHaveBeenCalled();
  });

  it('reads the same whatever holds it: the master, a player or an NPC', async () => {
    const screens: string[] = [];
    for (const title of [
      'Esperando o mestre',
      'Esperando a reação de Toren',
      'Esperando a reação de Mago',
    ]) {
      const h = await open({ data: { preset: { chosen: ['g1'], dealt: new Map() } } });
      await h.hold(combat({ revision: 2, reactionWait: wait(title) }));
      screens.push(flat(h.el));
    }
    expect(screens[1]).toBe(screens[0]);
    expect(screens[2]).toBe(screens[0]);
  });

  it('for the master reads who is awaited and his line, and closes when the wait ends', async () => {
    const h = await open({ data: { master: true, npcName: 'Sálvia' } });
    await h.hold(
      combat({
        revision: 2,
        reactionWait: wait('Esperando a reação de Toren'),
        reactionWindows: [
          reactionWindow({
            id: 'cs',
            kind: ReactionKind.COUNTERSPELL,
            reactorLabel: 'Toren',
            reactorIsPlayer: true,
          } as never),
        ],
      }),
    );
    expect(h.status()).toContain(
      'Esperando a reação de Toren. Nada foi gasto até a resposta. A pergunta está em “Reações a uma magia”, no turno.',
    );
    expect(h.button('Fechar')!.classList.contains('mat-mdc-outlined-button')).toBe(true);
    expect(h.close).not.toHaveBeenCalled();
    await h.newer({ reactionWait: undefined });
    expect(h.close).toHaveBeenCalled();
  });

  it('for a release ends at "responder.", goes back to the session and is not "gone" when the window is used', async () => {
    const onHeld = vi.fn();
    const h = await open({
      data: {
        slots: [],
        release: {
          onHeld,
          windowId: 'w1',
          readiedId: 'r1',
          reactorLabel: 'Sálvia',
          trigger: 'Quando o goblin andar',
          slotLevel: 1,
        },
      },
      client: { markReactionRolling: () => Promise.resolve(combat()) },
    });
    await h.hold();
    expect(onHeld).toHaveBeenCalledWith(expect.objectContaining({ revision: 1 }));
    expect(flat(h.el)).toContain('A sua conjuração se resolve quando ele responder.');
    expect(flat(h.el)).not.toContain('Nada foi gasto');
    expect(h.el.querySelector('[data-testid="release-gone"]')).toBeNull();
    expect(h.button('Voltar à sessão')).toBeDefined();
    await h.newer({ reactionWait: undefined }, mine({ reactionUsed: true }));
    expect(flat(h.el)).toContain('Volte à sessão para ver como ficou.');
    expect(h.el.querySelector('[data-testid="release-gone"]')).toBeNull();
  });
});

describe('CastSheet: a retry answered late', () => {
  const lost = new ConnectError('gone', Code.Unavailable);
  const late = (over: Record<string, unknown> = {}, me = mine()) =>
    combat({ revision: 3, reactionWait: undefined, ...over }, me);

  async function retried(
    reply = late(),
    data: Record<string, unknown> = {},
    between?: () => object,
  ) {
    const castSpell = vi
      .fn()
      .mockRejectedValueOnce(lost)
      .mockRejectedValueOnce(new CastHeld(reply));
    const h = await open({
      data: { preset: { chosen: ['g1'], dealt: new Map() }, ...data },
      client: { castSpell },
    });
    h.button('Conjurar Feitiço')!.click();
    await h.settle();
    if (between) {
      h.state.apply(between() as never);
      await h.settle();
    }
    h.button('Conjurar Feitiço')!.click();
    await h.settle();
    expect(castSpell).toHaveBeenCalledTimes(2);
    expect(castSpell.mock.calls[1][7]).toBe(castSpell.mock.calls[0][7]);
    return h;
  }

  it('says the answer came to the player, with the filled button', async () => {
    const h = await retried();
    expect(h.status()).toContain('A resposta veio. Volte à sua vez para ver como ficou.');
    expect(flat(h.el)).not.toContain('Esperando');
    expect(h.button('Voltar à sua vez')!.classList.contains('mat-mdc-unelevated-button')).toBe(
      true,
    );
  });

  it('closes the master’s', async () => {
    const h = await retried(late(), { master: true, npcName: 'Sálvia' });
    expect(h.close).toHaveBeenCalled();
  });

  it('reads what was used from before the first request, past a read that showed it spent', async () => {
    const after = () => combat({ revision: 3 }, mine({ actionUsed: true }));
    const h = await retried(after(), {}, after);
    expect(h.status()).toContain('A resposta veio. Volte à sua vez para ver como ficou.');
    expect(flat(h.el)).not.toContain('Esperando');
  });

  it('compares with the fresh copy after a refusal, which stored nothing', async () => {
    const spent = () => combat({ revision: 2 }, mine({ actionUsed: true }));
    const castSpell = vi
      .fn()
      .mockRejectedValueOnce(new ConnectError('no', Code.FailedPrecondition))
      .mockRejectedValueOnce(new CastHeld(spent()));
    const h = await open({
      data: { preset: { chosen: ['g1'], dealt: new Map() } },
      client: { castSpell },
    });
    h.button('Conjurar Feitiço')!.click();
    await h.settle();
    h.state.apply(spent() as never);
    await h.settle();
    h.button('Conjurar Feitiço')!.click();
    await h.settle();
    expect(castSpell.mock.calls[1][7]).toBe(castSpell.mock.calls[0][7]);
    expect(flat(h.el)).toContain('Esperando o mestre');
    expect(flat(h.el)).not.toContain('A resposta veio');
  });

  it('asks the d20 question the reply’s own copy carries', async () => {
    const offer = heldLucky([1], 5, {
      holdId: 'hold-late',
      kind: HeldRollKind.SPELL_ATTACK,
    });
    const h = await retried(late({}, mine({ heldRollOffer: offer })));
    expect(h.el.querySelector('app-held-roll-prompt')).not.toBeNull();
    expect(flat(h.el)).not.toContain('A resposta veio');
  });
});
