import { create } from '@bufbuild/protobuf';
import { Code, ConnectError } from '@connectrpc/connect';
import { TestBed } from '@angular/core/testing';
import { timestampFromMs } from '@bufbuild/protobuf/wkt';
import { vi } from 'vitest';
import { MAT_DIALOG_DATA, MatDialogRef } from '@angular/material/dialog';

import {
  GetTurnOptionsResponseSchema,
  HeldRollKind,
  HeldRollOfferSchema,
  ManeuverDieOptionSchema,
  OpportunityOfferSchema,
  ReactionKind,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { CombatClient } from '../../../../core/combat/combat-client';
import { combatant, encounter, reactionWindow } from '../../../../core/combat/combat-testing';
import { CombatState } from '../../../../core/combat/combat-state';
import { OpportunitySheet, type OpportunitySheetData } from './opportunity-sheet';
import { mountCombatView } from '../combat-view-testing';
import { UNARY_DEADLINE_MS } from '../../../../core/connect/transport';
import { fakeCombatClient } from '../../../../core/combat/combat-client-testing';

const plain = (t: string | null | undefined) =>
  (t ?? '')
    .replace(/\u00a0/g, ' ')
    .replace(/\s+/g, ' ')
    .trim();

// Goblin 2 leaves Toren's reach (E9-13, frames C and G).
const offer = create(OpportunityOfferSchema, {
  id: 'o1',
  moverId: 'g2',
  moverLabel: 'Goblin 2',
  reactorId: 'toren',
  reactorLabel: 'Toren',
  forYou: true,
});

function setup(
  opts: {
    present?: boolean;
    fail?: boolean;
    dice?: { uses: number; name: string; pool?: string }[];
    attacks?: { key: string; name: string; detail: string; attack: null }[];
    /** The age of the offer's window at the read, and how long after it the sheet opens. */
    openMs?: bigint;
    later?: number;
    gone?: boolean;
    load?: OpportunitySheetData['load'];
  } = {},
) {
  const state = new CombatState();
  state.apply(
    encounter({
      combatants: [combatant({ id: 'g2', label: 'Goblin 2' })],
      opportunityOffers: opts.present === false ? [] : [offer],
      reactionWindows: opts.openMs
        ? [
            reactionWindow({
              id: offer.id,
              kind: ReactionKind.OPPORTUNITY,
              openedAt: timestampFromMs(1000),
              openMs: opts.openMs,
            } as never),
          ]
        : [],
    }),
  );
  const declined: string[] = [];
  const closed: unknown[] = [];
  const data: OpportunitySheetData = {
    campaignId: 'c',
    encounterId: 'enc',
    offer,
    round: 2,
    load: async () => {
      if (opts.load) {
        return opts.load();
      }
      if (opts.fail) {
        throw new Error('down');
      }
      return {
        attacks: opts.attacks ?? [
          {
            key: 'attack:longsword',
            name: 'Espada longa',
            detail: 'Espada longa +5 · 1d8 + 3 cortante',
            attack: null,
          },
        ],
        options: create(GetTurnOptionsResponseSchema, {
          maneuverDice: (opts.dice ?? []).map((d) =>
            create(ManeuverDieOptionSchema, {
              die: { namePt: d.name, sides: 8 },
              resourceNamePt: d.pool ?? 'Reserva de Golpes',
              usesLeft: d.uses,
            }),
          ),
        }),
      };
    },
    state,
  };
  TestBed.configureTestingModule({
    providers: [
      { provide: MAT_DIALOG_DATA, useValue: data },
      { provide: MatDialogRef, useValue: { close: (r: unknown) => closed.push(r) } },
      {
        provide: CombatClient,
        useValue: fakeCombatClient({
          declineOpportunity: async (_c: string, _e: string, id: string) => {
            if (opts.gone) {
              throw new ConnectError('x', Code.Aborted);
            }
            declined.push(id);
            return encounter({ opportunityOffers: [] });
          },
        }),
      },
    ],
  });
  if (opts.later) {
    vi.advanceTimersByTime(opts.later);
  }
  const fixture = TestBed.createComponent(OpportunitySheet);
  fixture.detectChanges();
  return { fixture, el: fixture.nativeElement as HTMLElement, state, declined, closed };
}

/** The page's own `load` for this offer, and `answer`: the server's answer to its call number `call`, `afterMs` after
 * the call began. As over the app's transport, a call whose deadline passed first fails (the app's default deadline
 * when the call sets none). */
function pageLoad() {
  const calls: ((afterMs: number) => void)[] = [];
  const answer = { options: { attacks: [{ attack: { key: 'scimitar', namePt: 'Cimitarra' } }] } };
  const { opened } = mountCombatView({
    enc: encounter({
      combatants: [
        combatant({ id: 'g2', label: 'Goblin 2' }),
        combatant({ id: 'toren', label: 'Toren' }),
      ],
      opportunityOffers: [
        { ...offer, attacks: [{ key: 'scimitar', namePt: 'Cimitarra' } as never] },
      ],
    }),
    api: {
      turnOptions: (...args) =>
        new Promise((resolve, reject) =>
          calls.push((afterMs) =>
            afterMs < ((args[3] as number | undefined) ?? UNARY_DEADLINE_MS)
              ? resolve(create(GetTurnOptionsResponseSchema, answer))
              : reject(new ConnectError('late', Code.DeadlineExceeded)),
          ),
        ),
    },
  });
  const load = opened[0].config.data['load'] as OpportunitySheetData['load'];
  TestBed.resetTestingModule();
  return { load, answer: (call: number, afterMs: number) => calls[call](afterMs) };
}

/** A `load` that never answers, and how many times it was asked. */
function hanging() {
  const answers: ((name: string) => void)[] = [];
  const load: OpportunitySheetData['load'] = () =>
    new Promise((resolve) =>
      answers.push((name) =>
        resolve({
          attacks: [{ key: name, name, detail: `${name} +5`, attack: null }],
          options: create(GetTurnOptionsResponseSchema),
        }),
      ),
    );
  return { answers, load };
}

describe('OpportunitySheet', () => {
  const buttonsOf = (el: HTMLElement) =>
    Array.from(el.querySelectorAll('.stack .btn'), (b) => plain(b.textContent));

  afterEach(() => vi.useRealTimers());

  it('lists the attacks that the page’s own read brings after 11 s', async () => {
    const { load, answer } = pageLoad();
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] });
    const { fixture, el } = setup({ load });
    await vi.advanceTimersByTimeAsync(11_000);
    fixture.detectChanges();
    expect(buttonsOf(el)).toEqual(['Não atacar', 'Tentar de novo']);
    answer(0, 11_000);
    await vi.advanceTimersByTimeAsync(0);
    fixture.detectChanges();
    expect(buttonsOf(el)).toEqual(['Não atacar', 'Atacar com Cimitarra']);
  });

  it('after "Tentar de novo", lists the first answer of either of the page’s reads, once', async () => {
    const { load, answer } = pageLoad();
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] });
    const { fixture, el } = setup({ load });
    await vi.advanceTimersByTimeAsync(10_000);
    fixture.detectChanges();
    el.querySelectorAll<HTMLButtonElement>('.stack .btn')[1].click();
    await vi.advanceTimersByTimeAsync(1_000);
    answer(0, 11_000);
    await vi.advanceTimersByTimeAsync(0);
    fixture.detectChanges();
    expect(buttonsOf(el)).toEqual(['Não atacar', 'Atacar com Cimitarra']);
    answer(1, 2_000);
    await vi.advanceTimersByTimeAsync(60_000);
    fixture.detectChanges();
    expect(el.querySelectorAll('.weapons li')).toHaveLength(1);
    expect(buttonsOf(el)).toEqual(['Não atacar', 'Atacar com Cimitarra']);
  });

  it('reads again when the live connection comes back, without putting the button off', async () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] });
    const { answers, load } = hanging();
    const { fixture, el, state } = setup({ load });
    expect(answers).toHaveLength(1);
    await vi.advanceTimersByTimeAsync(5_000);
    state.touchLog();
    fixture.detectChanges();
    expect(answers).toHaveLength(2);
    await vi.advanceTimersByTimeAsync(5_000);
    fixture.detectChanges();
    expect(buttonsOf(el)).toEqual(['Não atacar', 'Tentar de novo']);
    // Once the sentence is up, coming back reads behind it: only a press starts the 10 s again.
    state.touchLog();
    fixture.detectChanges();
    expect(answers).toHaveLength(3);
    expect(plain(el.textContent)).toContain('Não deu para ler os seus ataques.');
    expect(buttonsOf(el)).toEqual(['Não atacar', 'Tentar de novo']);
    answers[1]('Adaga');
    await vi.advanceTimersByTimeAsync(0);
    fixture.detectChanges();
    expect(buttonsOf(el)).toEqual(['Não atacar', 'Atacar com Adaga']);
    state.touchLog();
    fixture.detectChanges();
    expect(answers).toHaveLength(3);
  });

  /** The sheet past its 10 s, with `focused` of its stacked buttons focused when the attacks come. */
  async function answeredWithFocusOn(focused: number) {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] });
    const { answers, load } = hanging();
    const { fixture, el } = setup({ load });
    await vi.advanceTimersByTimeAsync(10_000);
    fixture.detectChanges();
    el.querySelectorAll<HTMLButtonElement>('.stack .btn')[focused].focus();
    answers[0]('Adaga');
    await vi.advanceTimersByTimeAsync(0);
    fixture.detectChanges();
    await fixture.whenStable();
    return { el, focus: () => plain(document.activeElement?.textContent) };
  }

  it('moves the focus to "Não atacar" when the list takes the focused "Tentar de novo" off', async () => {
    const { el, focus } = await answeredWithFocusOn(1);
    expect(document.activeElement).toBe(el.querySelector('[data-initial-focus]'));
    expect(focus()).toBe('Não atacar');
  });

  it('leaves the focus where it is when the list comes and it was elsewhere', async () => {
    const outside = document.body.appendChild(document.createElement('button'));
    try {
      vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] });
      const { answers, load } = hanging();
      const { fixture } = setup({ load });
      await vi.advanceTimersByTimeAsync(10_000);
      fixture.detectChanges();
      outside.focus();
      answers[0]('Adaga');
      await vi.advanceTimersByTimeAsync(0);
      fixture.detectChanges();
      await fixture.whenStable();
      expect(document.activeElement).toBe(outside);
    } finally {
      outside.remove();
    }
  });

  it('reads nothing when the connection comes back after the offer is gone', () => {
    const { answers, load } = hanging();
    const { fixture, state } = setup({ load, present: false });
    state.touchLog();
    fixture.detectChanges();
    expect(answers).toHaveLength(1);
  });

  it('counts from the server’s start, also when it opens late or after a reload', () => {
    vi.useFakeTimers({ toFake: ['Date', 'setInterval', 'clearInterval', 'performance'] });
    try {
      const { el } = setup({ openMs: 5000n, later: 15_000 });
      expect(plain(el.textContent)).toContain('passa sozinho em 10 s.');
    } finally {
      vi.useRealTimers();
    }
  });

  it('asks the player, names the weapon with its numbers and the cost, and never shows an armor class', async () => {
    const { fixture, el } = setup();
    await fixture.whenStable();
    fixture.detectChanges();
    const text = plain(el.textContent);
    expect(text).toContain('Ataque de oportunidade');
    expect(text).toContain('Goblin 2 · Rodada 2');
    expect(text).toContain('O Goblin 2 está saindo do seu alcance. Ataque de oportunidade?');
    expect(text).toContain('Gasta a sua reação: ela só volta no começo do seu próximo turno.');
    expect(plain(el.querySelector('.weapons li')?.textContent)).toBe(
      'Espada longa +5 · 1d8 + 3 cortante',
    );
    expect(text).not.toMatch(/CA \d/);
  });

  it('stacks the answers, "Não atacar" first and marked for the initial focus, one filled button, and no close button', async () => {
    const { fixture, el } = setup({
      attacks: [
        {
          key: 'a',
          name: 'Espada longa',
          detail: 'Espada longa +5 · 1d8 + 3 cortante',
          attack: null,
        },
        { key: 'b', name: 'Adaga', detail: 'Adaga +5 · 1d4 + 3 perfurante', attack: null },
      ],
    });
    await fixture.whenStable();
    fixture.detectChanges();
    const buttons = Array.from(el.querySelectorAll<HTMLButtonElement>('.stack .btn'));
    expect(buttons.map((b) => plain(b.textContent))).toEqual([
      'Não atacar',
      'Atacar com Espada longa',
      'Atacar com Adaga',
    ]);
    expect(buttons[0].hasAttribute('data-initial-focus')).toBe(true);
    // The same width (full) for all, and one filled button: the first weapon's.
    expect(buttons.every((b) => b.classList.contains('btn'))).toBe(true);
    expect(el.querySelectorAll('.stack .mat-mdc-unelevated-button').length).toBe(1);
    expect(buttons[1].classList.contains('mat-mdc-unelevated-button')).toBe(true);
    expect(el.querySelector('[aria-label="Fechar"]')).toBeNull();
  });

  it('keeps the attack buttons off until the attacks are read, and says why', () => {
    const { el } = setup();
    expect(plain(el.textContent)).toContain('Lendo os seus ataques…');
    const attack = Array.from(el.querySelectorAll<HTMLButtonElement>('.stack .btn')).find(
      (b) => plain(b.textContent) === 'Atacar',
    )!;
    expect(attack.disabled || attack.getAttribute('aria-disabled') === 'true').toBe(true);
  });

  it('never leaves the offer stuck when the read fails: "Tentar de novo", and "Não atacar" still works', async () => {
    const { fixture, el, declined } = setup({ fail: true });
    await fixture.whenStable();
    fixture.detectChanges();
    expect(plain(el.textContent)).toContain('Não deu para ler os seus ataques.');
    const names = Array.from(el.querySelectorAll('.stack .btn'), (b) => plain(b.textContent));
    expect(names).toEqual(['Não atacar', 'Tentar de novo']);
    el.querySelector<HTMLButtonElement>('.stack .btn')!.click();
    await fixture.whenStable();
    expect(declined).toEqual(['o1']);
  });

  it('says after 10 s that the attacks did not come, reads again on a press, and lists the first answer once', async () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] });
    try {
      const answers: ((name: string) => void)[] = [];
      const load: OpportunitySheetData['load'] = () =>
        new Promise((resolve) =>
          answers.push((name) =>
            resolve({
              attacks: [{ key: name, name, detail: `${name} +5`, attack: null }],
              options: create(GetTurnOptionsResponseSchema),
            }),
          ),
        );
      const { fixture, el } = setup({ load });
      const names = () =>
        Array.from(el.querySelectorAll('.stack .btn'), (b) => plain(b.textContent));
      await vi.advanceTimersByTimeAsync(9_999);
      fixture.detectChanges();
      expect(plain(el.textContent)).toContain('Lendo os seus ataques…');
      await vi.advanceTimersByTimeAsync(1);
      fixture.detectChanges();
      expect(plain(el.textContent)).toContain('Não deu para ler os seus ataques.');
      expect(names()).toEqual(['Não atacar', 'Tentar de novo']);
      el.querySelectorAll<HTMLButtonElement>('.stack .btn')[1].click();
      expect(answers).toHaveLength(2);
      // The first read answers late: its attacks are listed, and the second answer adds nothing.
      answers[0]('Espada longa');
      await vi.advanceTimersByTimeAsync(0);
      answers[1]('Adaga');
      await vi.advanceTimersByTimeAsync(60_000);
      fixture.detectChanges();
      expect(el.querySelectorAll('.weapons li')).toHaveLength(1);
      expect(names()).toEqual(['Não atacar', 'Atacar com Espada longa']);
    } finally {
      vi.useRealTimers();
    }
  });

  it('turns the offer down, and hands the attack over on "Atacar"', async () => {
    const { fixture, el, declined, closed } = setup();
    await fixture.whenStable();
    fixture.detectChanges();
    const [no, yes] = Array.from(el.querySelectorAll<HTMLButtonElement>('.stack .btn'));
    yes.click();
    expect(closed).toEqual([
      { attackKey: 'attack:longsword', options: create(GetTurnOptionsResponseSchema) },
    ]);
    no.click();
    await fixture.whenStable();
    expect(declined).toEqual(['o1']);
    expect(closed[1]).toBeNull();
  });

  it('says the offer is gone, not the combat, when it was taken back', async () => {
    const { fixture, el } = setup({ gone: true });
    el.querySelector<HTMLButtonElement>('.stack .btn')!.click();
    await fixture.whenStable();
    fixture.detectChanges();
    expect(plain(el.textContent)).toContain('Essa oferta não existe mais.');
    expect(plain(el.textContent)).not.toContain('A tela foi atualizada');
  });

  it('says so when the master answered first, and only closes', () => {
    const { el } = setup({ present: false });
    expect(plain(el.textContent)).toContain('O mestre respondeu por você');
    expect(Array.from(el.querySelectorAll('.btn'), (b) => plain(b.textContent))).toEqual([
      'Fechar',
    ]);
  });

  describe('the table die line', () => {
    const line = (el: HTMLElement) => plain(el.querySelector('.mr-die-note')?.textContent);
    async function opened(dice?: { uses: number; name: string; pool?: string }[]) {
      const r = setup({ dice });
      await r.fixture.whenStable();
      r.fixture.detectChanges();
      return r;
    }

    it('says under the weapons that the die may join this attack, with the uses left, the icon hidden', async () => {
      const { el } = await opened([{ uses: 2, name: 'Golpe Certeiro' }]);
      expect(line(el)).toContain(
        'Golpe Certeiro (d8) pode entrar neste ataque: você marca ao rolar. Restam 2.',
      );
      expect(el.querySelector('.mr-die-note mat-icon')?.getAttribute('aria-hidden')).toBe('true');
      expect(el.querySelector('.mr-die-note button, .mr-die-note input')).toBeNull();
    });

    it('says "Resta 1." in the singular for one use', async () => {
      const { el } = await opened([{ uses: 1, name: 'Golpe Certeiro' }]);
      expect(line(el)).toContain('você marca ao rolar. Resta 1.');
    });

    it('says "Sem usos." at zero, without claiming a recharge', async () => {
      const { el } = await opened([{ uses: 0, name: 'Golpe Certeiro' }]);
      expect(line(el)).toContain('você marca ao rolar. Sem usos.');
      expect(line(el)).not.toMatch(/descanso/);
    });

    it('names both dice in the plural', async () => {
      const { el } = await opened([
        { uses: 1, name: 'Golpe Certeiro' },
        { uses: 1, name: 'Ataque Firme' },
      ]);
      expect(line(el)).toContain(
        'Golpe Certeiro (d8) e Ataque Firme (d8) podem entrar neste ataque',
      );
    });

    it('is absent without dice (the master answering for an NPC), and "Não atacar" stays first', async () => {
      const { el } = await opened();
      expect(el.querySelector('.mr-die-note')).toBeNull();
      expect(plain(el.querySelector('.stack .btn')?.textContent)).toBe('Não atacar');
    });
  });

  it('gives way to a die of the reactor that came with no sheet of its own', async () => {
    const { fixture, state, closed } = setup();
    await fixture.whenStable();
    const heldRollOffer = create(HeldRollOfferSchema, {
      holdId: 'h1',
      kind: HeldRollKind.WEAPON_ATTACK,
      attackKey: 'attack:shortbow',
      targetId: 'x',
      question: { case: 'die' as const, value: { sides: 8, fromName: 'Orla' } },
    });
    state.apply(
      encounter({
        revision: 2,
        combatants: [
          combatant({ id: 'toren', label: 'Toren', mine: true, heldRollOffer }),
          combatant({ id: 'g2', label: 'Goblin 2' }),
        ],
        opportunityOffers: [offer],
      }),
    );
    fixture.detectChanges();
    await fixture.whenStable();
    expect(closed).toEqual([null]);
  });
});
