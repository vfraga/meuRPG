import { signal } from '@angular/core';
import { type ComponentFixture, TestBed } from '@angular/core/testing';
import { MAT_DIALOG_DATA, MatDialogRef } from '@angular/material/dialog';
import { create } from '@bufbuild/protobuf';
import { Code, ConnectError } from '@connectrpc/connect';

import {
  EncounterBlockedReason,
  EncounterBlockedSchema,
  EncounterStatus,
  ReactionWaitSchema,
  SpellSlotSchema,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import {
  PreviewRevivifyResponseSchema,
  RevivifyUnavailableReason,
  RevivifyUnavailableSchema,
  RevivifyRequestSchema,
  RevivifyRequestStatus,
  RevivifyTargetSchema,
} from '../../../../../gen/meurpg/play/v1/revivify_pb';
import { CastHeld } from '../../../../core/combat/cast-wait';
import { CombatClient } from '../../../../core/combat/combat-client';
import { CombatState } from '../../../../core/combat/combat-state';
import { combatant, encounter } from '../../../../core/combat/combat-testing';
import { RevivifyClient } from '../../../../core/revivify/revivify-client';
import { RevivifySheet, type RevivifySheetData } from './revivify-sheet';
import { nextTurn } from '../../../../../test-settle';
import { fakeCombatClient } from '../../../../core/combat/combat-client-testing';
import { MasterRule } from '../../../../../gen/meurpg/play/v1/rule_warning_pb';
import { answerWarnings, warningError } from '../../../../shared/rule-warning/rule-warning-testing';

const text = (el: Element | null | undefined) =>
  (el?.textContent ?? '').replace(/\s+/g, ' ').trim();

const combatPreview = create(PreviewRevivifyResponseSchema, {
  targets: [
    create(RevivifyTargetSchema, {
      targetId: 'toren',
      name: 'Toren',
      deathRound: 3,
      roundsSinceDeath: 5,
    }),
    create(RevivifyTargetSchema, {
      targetId: 'goblin',
      name: 'Goblin 2',
      deathRound: 6,
      roundsSinceDeath: 2,
    }),
  ],
  slot: create(SpellSlotSchema, { level: 3 }),
  slotsFree: 2,
  countsTime: true,
});
const outsidePreview = create(PreviewRevivifyResponseSchema, {
  targets: [
    create(RevivifyTargetSchema, {
      targetId: 'toren',
      name: 'Toren',
      needsMasterConfirmation: true,
    }),
  ],
  slot: create(SpellSlotSchema, { level: 3 }),
  slotsFree: 2,
});

interface Harness {
  readonly state: CombatState;
  readonly fixture: ComponentFixture<RevivifySheet>;
  readonly el: HTMLElement;
  readonly reload: ReturnType<typeof signal<number>>;
  readonly closed: ReturnType<typeof vi.fn>;
  readonly cast: ReturnType<typeof vi.fn>;
  readonly endTurn: ReturnType<typeof vi.fn>;
  readonly preview: ReturnType<typeof vi.fn>;
  readonly request: ReturnType<typeof vi.fn>;
  readonly list: ReturnType<typeof vi.fn>;
}

async function settle(h: Pick<Harness, 'fixture'>): Promise<void> {
  await h.fixture.whenStable();
  await nextTurn();
  await h.fixture.whenStable();
  h.fixture.detectChanges();
}

async function mount(
  inCombat: boolean,
  over: {
    cast?: () => Promise<unknown>;
    list?: () => Promise<unknown>;
    noSlot?: boolean;
    master?: boolean;
    preview?: () => Promise<unknown>;
    endTurnWords?: (err: unknown) => string;
  } = {},
): Promise<Harness> {
  const reload = signal(0);
  const state = new CombatState();
  state.apply(
    encounter({
      id: 'enc',
      currentCombatantId: 'i',
      combatants: [combatant({ id: 'i', label: 'Ilaria', mine: true })],
    }),
  );
  const data: RevivifySheetData = {
    campaignId: 'c',
    casterName: 'Ilaria',
    classes: 'Clérigo 5',
    combat: inCombat
      ? {
          encounterId: 'enc',
          casterId: 'i',
          round: 8,
          state,
          master: over.master,
          endTurnWords: over.endTurnWords,
        }
      : null,
    casterCharacterId: 'ilaria',
    reload,
  };
  const closed = vi.fn();
  const cast = vi.fn(
    over.cast ??
      (() =>
        Promise.resolve({
          encounter: encounter({
            id: 'enc',
            currentCombatantId: 'i',
            combatants: [combatant({ id: 'i', label: 'Ilaria', mine: true })],
          }),
          cast: {},
          summoned: [],
        })),
  );
  const endTurn = vi.fn(() =>
    Promise.resolve(
      encounter({
        id: 'enc',
        currentCombatantId: 'b',
        combatants: [combatant({ id: 'b', label: 'Brisa' })],
      }),
    ),
  );
  const base = inCombat ? combatPreview : outsidePreview;
  const preview = vi.fn(
    over.preview ??
      (() =>
        Promise.resolve(
          over.noSlot ? create(PreviewRevivifyResponseSchema, { ...base, slot: undefined }) : base,
        )),
  );
  const request = vi.fn(() =>
    Promise.resolve(
      create(RevivifyRequestSchema, { id: 'r1', status: RevivifyRequestStatus.PENDING }),
    ),
  );
  const list = vi.fn(over.list ?? (() => Promise.resolve([])));
  TestBed.configureTestingModule({
    providers: [
      { provide: MAT_DIALOG_DATA, useValue: data },
      { provide: MatDialogRef, useValue: { close: closed, disableClose: false } },
      { provide: CombatClient, useValue: fakeCombatClient({ castRevivify: cast, endTurn }) },
      { provide: RevivifyClient, useValue: { preview, request, list } },
    ],
  });
  const fixture = TestBed.createComponent(RevivifySheet);
  const h = {
    state,
    fixture,
    el: fixture.nativeElement as HTMLElement,
    reload,
    closed,
    cast,
    endTurn,
    preview,
    request,
    list,
  };
  fixture.detectChanges();
  await settle(h);
  return h;
}

const button = (h: Harness, label: string) =>
  Array.from(h.el.querySelectorAll<HTMLButtonElement>('button')).find((b) => text(b) === label);
const click = async (h: Harness, label: string) => {
  button(h, label)?.click();
  await settle(h);
};
const tick = async (h: Harness) => {
  const box = h.el.querySelector<HTMLInputElement>('input[type=checkbox]');
  box?.click();
  await settle(h);
};

describe('RevivifySheet in a combat', () => {
  it('lists only who the server says the spell reaches, with the header and the steps', async () => {
    const h = await mount(true);
    expect(h.preview).toHaveBeenCalledWith('c', { encounterId: 'enc', casterId: 'i' });
    expect(text(h.el.querySelector('.frame__title'))).toBe('Revivificar');
    expect(text(h.el.querySelector('.frame__sub'))).toBe(
      '3º nível · 1 ação · toque · Ilaria, Clérigo 5',
    );
    expect(text(h.el.querySelector('.steps'))).toBe('1 Alvo 2 Confirmar 3 Resultado');
    const rows = Array.from(h.el.querySelectorAll('.row'));
    expect(rows).toHaveLength(2);
    expect(text(rows[0].querySelector('.row__title'))).toBe('Toren');
    expect(text(rows[0].querySelector('.row__detail'))).toBe(
      'Ao lado · morreu na rodada 3, há 5 rodadas',
    );
    expect(text(rows[0].querySelector('.tag'))).toContain('Pode ser revivido');
    expect(text(rows[1].querySelector('.row__title'))).toBe('Goblin 2');
    expect(text(rows[1].querySelector('.row__detail'))).toBe(
      'Ao lado · morreu na rodada 6, há 2 rodadas',
    );
    expect(text(h.el)).toContain('Só aparece quem a magia pode alcançar agora.');
    expect(text(h.el)).not.toContain('Encerrar turno');
  });

  it('asks for the diamonds before it casts, and casts once with the dead target and the slot', async () => {
    const h = await mount(true);
    await click(h, 'Próximo');
    expect(text(h.el.querySelector('.frame__title'))).toBe('Revivificar em Toren');
    expect(text(h.el.querySelector('.frame__sub'))).toBe('Toren volta à vida com 1 PV.');
    expect(text(h.el)).toContain('Gasta um espaço de 3º nível (você tem 2) e a sua ação.');
    const go = button(h, 'Conjurar Revivificar')!;
    expect(go.getAttribute('aria-disabled')).toBe('true');
    expect(go.hasAttribute('disabled')).toBe(false);
    expect(text(h.el)).toContain('Marque que você tem os diamantes');
    await click(h, 'Conjurar Revivificar');
    expect(h.cast).not.toHaveBeenCalled();

    await tick(h);
    expect(button(h, 'Conjurar Revivificar')!.getAttribute('aria-disabled')).not.toBe('true');
    expect(text(h.el)).not.toContain('Marque que você tem os diamantes');
    await click(h, 'Conjurar Revivificar');
    expect(h.cast).toHaveBeenCalledTimes(1);
    expect(h.cast.mock.calls[0].slice(0, 5)).toEqual([
      'c',
      'enc',
      'i',
      { level: 3, pact: false },
      'toren',
    ]);
    const result = text(h.el.querySelector('[role=status].live'));
    expect(result).toContain(
      'Toren voltou à vida. Está com 1 PV, acordado e sem testes contra a morte.',
    );
    expect(result).toContain('Você gastou um espaço de 3º nível (restam 1 de 2) e a sua ação.');
    expect(result).toContain('Diamantes de 300 PO gastos, como você confirmou.');
    expect(button(h, 'Encerrar turno')).toBeDefined();
  });

  it('has its live region on the page, empty, while no notice is due', async () => {
    const h = await mount(true);
    const region = h.el.querySelector('p.mr-visually-hidden[role="status"]');
    expect(region).not.toBeNull();
    expect(region?.textContent).toBe('');
  });

  it('says the missing slot through the live region that was already there', async () => {
    const h = await mount(true, { noSlot: true });
    const region = h.el.querySelector('p.mr-visually-hidden[role="status"]')!;
    expect(region.textContent).toBe('');
    await click(h, 'Próximo');
    await tick(h);
    expect(h.el.querySelector('p.mr-visually-hidden[role="status"]')).toBe(region);
    expect(text(region)).not.toBe('');
    expect(text(h.el.querySelector('.mr-notice--warning p')!)).toBe(text(region));
    expect(h.el.querySelector('.mr-notice--warning')?.hasAttribute('role')).toBe(false);
  });

  it('"Voltar" goes back a step and keeps the target', async () => {
    const h = await mount(true);
    await click(h, 'Próximo');
    await click(h, 'Voltar');
    expect(h.el.querySelectorAll('.row')).toHaveLength(2);
    expect(h.el.querySelector<HTMLInputElement>('input[type=radio]')?.checked).toBe(true);
  });

  it('"Encerrar turno" ends the turn and closes the sheet', async () => {
    const h = await mount(true);
    await click(h, 'Próximo');
    await tick(h);
    await click(h, 'Conjurar Revivificar');
    await click(h, 'Encerrar turno');
    expect(h.endTurn).toHaveBeenCalledWith('c', 'enc', 'i', false, 8);
    expect(h.closed).toHaveBeenCalledWith(true);
  });

  it('says the words the page has for a refused end of turn', async () => {
    const h = await mount(true, {
      endTurnWords: () => 'Falta rolar o dano: Lobo, Mordida em Goblin.',
    });
    h.endTurn.mockRejectedValueOnce(new Error('held'));
    await click(h, 'Próximo');
    await tick(h);
    await click(h, 'Conjurar Revivificar');
    await click(h, 'Encerrar turno');
    expect(text(h.el)).toContain('Falta rolar o dano: Lobo, Mordida em Goblin.');
  });

  it('says "searching" and then "nobody" from a status region that was there before, with no role of its own', async () => {
    let release!: (r: unknown) => void;
    const gate = new Promise((r) => (release = r));
    const h = await mount(true, { preview: () => gate });
    const status = h.el.querySelector('.mr-live[role="status"]')!;
    expect(text(status)).toBe('Procurando quem morreu por perto…');
    expect(status.querySelector('[role]')).toBeNull();
    release(create(PreviewRevivifyResponseSchema, { targets: [] }));
    await settle(h);
    expect(h.el.querySelector('.mr-live[role="status"]')).toBe(status);
    expect(text(status)).toContain('Ninguém');
    expect(status.querySelector('[role]')).toBeNull();
  });

  it('says the refusal from an alert region that was there before, and the notice has no role', async () => {
    const h = await mount(true, {
      cast: () => Promise.reject(new ConnectError('x', Code.FailedPrecondition)),
    });
    const alert = h.el.querySelector('.mr-live[role="alert"]')!;
    expect(alert.textContent?.trim()).toBe('');
    await click(h, 'Próximo');
    await tick(h);
    await click(h, 'Conjurar Revivificar');
    expect(h.el.querySelector('.mr-live[role="alert"]')).toBe(alert);
    const notice = alert.querySelector('.mr-notice--danger')!;
    expect(text(notice)).toContain('Não dá para reviver esta criatura agora.');
    expect(notice.hasAttribute('role')).toBe(false);
  });

  it('says one generic sentence when the target is refused, and reads the list again', async () => {
    const h = await mount(true, {
      cast: () =>
        Promise.reject(
          new ConnectError('that creature cannot be revived now', Code.FailedPrecondition),
        ),
    });
    await click(h, 'Próximo');
    await tick(h);
    await click(h, 'Conjurar Revivificar');
    expect(text(h.el.querySelector('[role=alert]'))).toContain(
      'Não dá para reviver esta criatura agora.',
    );
    expect(h.preview).toHaveBeenCalledTimes(2);
    expect(h.el.querySelectorAll('.row')).toHaveLength(2);
    expect(text(h.el)).not.toMatch(/longe|escondid|bloquead|1 minuto/i);
  });

  it('keeps the combat refusals that have their own words', async () => {
    const blocked = new ConnectError('x', Code.FailedPrecondition, undefined, [
      {
        desc: EncounterBlockedSchema,
        value: create(EncounterBlockedSchema, { reason: EncounterBlockedReason.ACTION_USED }),
      },
    ]);
    const h = await mount(true, { cast: () => Promise.reject(blocked) });
    await click(h, 'Próximo');
    await tick(h);
    await click(h, 'Conjurar Revivificar');
    expect(text(h.el.querySelector('[role=alert]'))).toContain(
      'Sua ação já foi usada neste turno.',
    );
  });
});

describe('RevivifySheet for the master', () => {
  const unavailable = (targetId: string, name: string, reason: RevivifyUnavailableReason) =>
    create(RevivifyUnavailableSchema, {
      targetId,
      name,
      reason,
      deathRound: 4,
      roundsSinceDeath: 4,
    });
  const farPreview = create(PreviewRevivifyResponseSchema, {
    targets: [],
    unavailable: [
      unavailable('far', 'Capitão Goblin', RevivifyUnavailableReason.TOO_FAR),
      unavailable('late', 'Goblin 1', RevivifyUnavailableReason.TOO_LONG_AGO),
    ],
    slot: create(SpellSlotSchema, { level: 3 }),
    slotsFree: 2,
    countsTime: true,
  });
  const preview = () => Promise.resolve(farPreview);

  it('lists a creature that is only too far, pickable, with the gavel and the reason', async () => {
    const h = await mount(true, { preview });
    const rows = Array.from(h.el.querySelectorAll('.row'));
    expect(rows.map((r) => text(r.querySelector('.row__title')))).toEqual(['Capitão Goblin']);
    expect(text(rows[0].querySelector('app-row-reason'))).toBe(
      'gavelLonge demais: alcance de 1,5 m',
    );
    const radio = rows[0].querySelector('input')!;
    expect(radio.disabled).toBe(false);
    expect(radio.getAttribute('aria-describedby')).toBe(
      rows[0].querySelector('app-row-reason')!.id,
    );
    expect(text(h.el.querySelector('app-outside-rule-note'))).toContain('Fora da regra:');
    expect(text(h.el)).not.toContain('Só aparece quem a magia pode alcançar agora.');
    expect(text(rows[0])).not.toContain('Ao lado');
  });

  it('warns, and a yes sends the same cast with the rules', async () => {
    const warned = warningError([MasterRule.REACH]);
    const answer = {
      encounter: encounter({ id: 'enc', currentCombatantId: 'i' }),
      cast: {},
      summoned: [],
    };
    const h = await mount(true, {
      preview,
      cast: vi.fn().mockRejectedValueOnce(warned).mockResolvedValue(answer),
    });
    const dialog = answerWarnings(true);
    h.el.querySelector<HTMLInputElement>('.row input')!.click();
    await settle(h);
    await click(h, 'Próximo');
    await tick(h);
    await click(h, 'Conjurar Revivificar');
    expect(dialog.opened[0].subtitle).toBe('Ilaria · Revivificar');
    expect(h.cast).toHaveBeenCalledTimes(2);
    const [first, second] = h.cast.mock.calls;
    expect(second.slice(0, 5)).toEqual(first.slice(0, 5));
    expect(second[4]).toBe('far');
    expect(second[6]).toEqual([MasterRule.REACH]);
    expect(text(h.el)).toContain('Capitão Goblin voltou à vida.');
  });

  it('"Cancelar" leaves the sheet on the confirmation with no error', async () => {
    const h = await mount(true, {
      preview,
      cast: () => Promise.reject(warningError([MasterRule.REACH])),
    });
    answerWarnings(false);
    h.el.querySelector<HTMLInputElement>('.row input')!.click();
    await settle(h);
    await click(h, 'Próximo');
    await tick(h);
    await click(h, 'Conjurar Revivificar');
    expect(h.cast).toHaveBeenCalledTimes(1);
    expect(button(h, 'Conjurar Revivificar')).toBeDefined();
    expect(h.el.querySelector('.mr-notice--danger')).toBeNull();
  });
});

describe('RevivifySheet outside a combat', () => {
  it('shows the master confirms the time and asks for the character', async () => {
    const h = await mount(false);
    expect(h.preview).toHaveBeenCalledWith('c', { casterCharacterId: 'ilaria' });
    expect(text(h.el)).toContain('O mestre confirma que faz menos de 1 minuto.');
    expect(text(h.el.querySelector('p.mr-visually-hidden[role="status"]')!)).toContain(
      'O mestre confirma que faz menos de 1 minuto.',
    );
    expect(h.el.querySelector('.mr-notice--warning')?.hasAttribute('role')).toBe(false);
    expect(text(h.el)).toContain(
      'Fora de combate o app não conta o tempo: ao conjurar, o mestre responde.',
    );
    expect(text(h.el)).toContain('Ao lado · morreu fora de combate');
    expect(text(h.el)).not.toContain('Pode ser revivido');
  });

  async function waiting(over: Parameters<typeof mount>[1] = {}): Promise<Harness> {
    const h = await mount(false, over);
    await click(h, 'Próximo');
    expect(text(h.el)).toContain('Gasta um espaço de 3º nível (você tem 2).');
    expect(text(h.el)).not.toContain('a sua ação');
    await tick(h);
    await click(h, 'Conjurar Revivificar');
    return h;
  }

  it('waits for the master with nothing spent', async () => {
    const h = await waiting();
    expect(h.request).toHaveBeenCalledWith(
      'c',
      'ilaria',
      'toren',
      { level: 3, pact: false },
      expect.any(String),
    );
    expect(h.cast).not.toHaveBeenCalled();
    const live = h.el.querySelector('[role=status].live')!;
    expect(text(live)).toContain('Esperando o mestre');
    expect(text(h.el)).not.toContain('voltou à vida');
    expect(button(h, 'Encerrar turno')).toBeUndefined();
  });

  it('shows the result when the master says yes, with no action and no end of turn', async () => {
    let answer: unknown[] = [];
    const h = await waiting({ list: () => Promise.resolve(answer) });
    answer = [
      create(RevivifyRequestSchema, {
        id: 'r1',
        status: RevivifyRequestStatus.CONFIRMED,
        targetName: 'Toren',
        slot: create(SpellSlotSchema, { level: 3 }),
        slotsLeft: 1,
      }),
    ];
    h.reload.set(1);
    await settle(h);
    const result = text(h.el.querySelector('[role=status].live'));
    expect(result).toContain('Toren voltou à vida.');
    expect(result).toContain('Você gastou um espaço de 3º nível (restam 1 de 2).');
    expect(result).toContain('Diamantes de 300 PO gastos, como você confirmou.');
    expect(result).not.toContain('a sua ação');
    expect(button(h, 'Encerrar turno')).toBeUndefined();
    expect(button(h, 'Voltar à sessão')).toBeDefined();
  });

  it('shows only "O mestre disse que não dá." when he says no', async () => {
    let answer: unknown[] = [];
    const h = await waiting({ list: () => Promise.resolve(answer) });
    answer = [create(RevivifyRequestSchema, { id: 'r1', status: RevivifyRequestStatus.DENIED })];
    h.reload.set(1);
    await settle(h);
    const said = text(h.el.querySelector('[role=status].live'));
    expect(said).toContain('O mestre disse que não dá.');
    expect(said).not.toMatch(/gastou|espaço|diamantes|voltou/i);
    expect(text(h.el)).not.toContain('Esperando o mestre');
  });
});

describe('RevivifySheet: a Revivificar that waits for an answer', () => {
  const after = (over: Record<string, unknown> = {}) =>
    encounter({
      id: 'enc',
      revision: 2,
      reactionWait: create(ReactionWaitSchema, { titlePt: 'Esperando o mestre' }),
      combatants: [combatant({ id: 'i', label: 'Ilaria', mine: true })],
      ...over,
    } as never);

  async function held(master = false, cast?: () => Promise<unknown>) {
    const h = await mount(true, {
      master,
      cast: cast ?? (() => Promise.reject(new CastHeld(after()))),
    });
    await click(h, 'Próximo');
    await tick(h);
    await click(h, 'Conjurar Revivificar');
    return h;
  }

  it('keeps the slot as a done step, the card, and the close button the sheet has, outlined', async () => {
    const h = await held();
    expect(text(h.el.querySelector('.frame__title'))).toBe('Revivificar em Toren');
    expect(text(h.el.querySelector('app-cast-done-parts'))).toContain(
      'Espaço de magia 3º nível, com os diamantes',
    );
    expect(text(h.el.querySelector('app-cast-wait'))).toContain(
      'Esperando o mestre. A sua conjuração se resolve quando ele responder. Nada foi gasto até lá.',
    );
    expect(h.el.querySelector('input[type=checkbox]')).toBeNull();
    expect(button(h, 'Conjurar Revivificar')).toBeUndefined();
    expect(h.el.querySelector('.mr-notice--danger')).toBeNull();
    const back = button(h, 'Voltar à sessão')!;
    expect(back.classList.contains('mat-mdc-outlined-button')).toBe(true);
    expect(h.cast).toHaveBeenCalledTimes(1);
  });

  it('says the answer came, with the filled button focused', async () => {
    const h = await held();
    h.state.apply(after({ revision: 3, reactionWait: undefined }));
    await settle(h);
    expect(text(h.el)).toContain('A resposta veio. Volte à sua vez para ver como ficou.');
    const back = button(h, 'Voltar à sua vez')!;
    expect(back.classList.contains('mat-mdc-unelevated-button')).toBe(true);
    expect(document.activeElement).toBe(back);
  });

  it('tells no result under the title while it waits, nor once the answer came', async () => {
    const h = await held();
    const sub = () => text(h.el.querySelector('.frame__sub'));
    expect(sub()).toBe('3º nível · 1 ação · toque · Ilaria, Clérigo 5');
    h.state.apply(after({ revision: 3, reactionWait: undefined }));
    await settle(h);
    expect(sub()).toBe('3º nível · 1 ação · toque · Ilaria, Clérigo 5');
  });

  const lateCast = () => {
    const send = vi
      .fn()
      .mockRejectedValueOnce(new ConnectError('gone', Code.Unavailable))
      .mockRejectedValueOnce(new CastHeld(after({ revision: 3, reactionWait: undefined })));
    return () => send();
  };

  it('says the answer came on a retry answered late', async () => {
    const h = await held(false, lateCast());
    await click(h, 'Conjurar Revivificar');
    expect(h.cast).toHaveBeenCalledTimes(2);
    expect(text(h.el)).toContain('A resposta veio. Volte à sua vez para ver como ficou.');
    const back = button(h, 'Voltar à sua vez')!;
    expect(back.classList.contains('mat-mdc-unelevated-button')).toBe(true);
  });

  it('closes the master’s sheet on a retry answered late', async () => {
    const h = await held(true, lateCast());
    await click(h, 'Conjurar Revivificar');
    expect(h.closed).toHaveBeenCalled();
  });

  const spent = () =>
    after({ combatants: [combatant({ id: 'i', label: 'Ilaria', mine: true, actionUsed: true })] });

  async function sentTwice(first: unknown) {
    const send = vi.fn().mockRejectedValueOnce(first).mockRejectedValueOnce(new CastHeld(spent()));
    const h = await held(false, () => send());
    h.state.apply(spent());
    await settle(h);
    await click(h, 'Conjurar Revivificar');
    expect(h.cast).toHaveBeenCalledTimes(2);
    return h;
  }

  it('reads what was used from before the first request, past a read that showed it spent', async () => {
    const h = await sentTwice(new ConnectError('gone', Code.Unavailable));
    expect(text(h.el)).toContain('A resposta veio. Volte à sua vez para ver como ficou.');
  });

  it('compares with the fresh copy after a refusal, which stored nothing', async () => {
    const h = await sentTwice(new ConnectError('no', Code.InvalidArgument));
    expect(text(h.el.querySelector('app-cast-wait'))).toContain('Esperando o mestre');
    expect(text(h.el)).not.toContain('A resposta veio');
  });

  it('closes when the fight ends, and the master’s when the wait does', async () => {
    const ended = await held();
    ended.state.apply(after({ revision: 3, status: EncounterStatus.ENDED }));
    await settle(ended);
    expect(ended.closed).toHaveBeenCalled();

    TestBed.resetTestingModule();
    const master = await held(true);
    expect(master.closed).not.toHaveBeenCalled();
    master.state.apply(after({ revision: 3, reactionWait: undefined }));
    await settle(master);
    expect(master.closed).toHaveBeenCalled();
  });
});
