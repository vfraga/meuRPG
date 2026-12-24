import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { create } from '@bufbuild/protobuf';

import {
  CombatantKind,
  GetTurnOptionsResponseSchema,
  type Combatant,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import {
  CombatantEffectSchema,
  CombatantStateKind,
} from '../../../../../gen/meurpg/play/v1/combat_rolls_pb';
import {
  HideAttemptStatus,
  HideObserverSchema,
} from '../../../../../gen/meurpg/play/v1/contest_types_pb';
import {
  ActionOptionSchema,
  DisabledReasonCode,
  DisabledReasonSchema,
} from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { CombatClient } from '../../../../core/combat/combat-client';
import { fakeCombatClient } from '../../../../core/combat/combat-client-testing';
import { CombatState } from '../../../../core/combat/combat-state';
import { combatant, encounter } from '../../../../core/combat/combat-testing';
import { ContestState } from '../../../../core/combat/contest-state';
import { hideAttempt } from '../../../../core/combat/contest-testing';
import { settle } from '../../../../../test-settle';
import { MasterRule } from '../../../../../gen/meurpg/play/v1/rule_warning_pb';
import { answerWarnings, warningError } from '../../../../shared/rule-warning/rule-warning-testing';
import { MasterHides } from '../contest-master/master-hides';
import { NpcCard } from './npc-card';

const plain = (t: string | null | undefined) => (t ?? '').replace(/\s+/g, ' ').trim();

const KEYS = [
  ['standard:attack', 'Atacar'],
  ['standard:dash', 'Disparada'],
  ['standard:disengage', 'Desengajar'],
  ['standard:dodge', 'Esquivar'],
  ['standard:help', 'Ajudar'],
  ['standard:hide', 'Esconder'],
] as const;

function options(reason?: { code: DisabledReasonCode; textMasterPt?: string }, attacks = 1) {
  return create(GetTurnOptionsResponseSchema, {
    options: {
      standardActions: KEYS.map(([key, namePt]) =>
        create(ActionOptionSchema, {
          action: { key, namePt },
          enabled: !reason,
          reason: reason ? create(DisabledReasonSchema, reason) : undefined,
        }),
      ),
      attacks: attacks
        ? [
            {
              enabled: true,
              attack: { key: 'attack:sword', namePt: 'Espada longa', damage: '1d8' },
            },
          ]
        : [],
    },
  });
}

function render(over: Partial<Combatant> = {}, turn = options(), takeAction = vi.fn()) {
  TestBed.resetTestingModule();
  TestBed.configureTestingModule({
    providers: [
      provideRouter([]),
      { provide: CombatClient, useValue: fakeCombatClient({ takeAction }) },
    ],
  });
  const subject = combatant({ id: 'npc', label: 'Wight', kind: CombatantKind.NPC, ...over });
  const others = [
    combatant({ id: 't', label: 'Vex' }),
    combatant({ id: 'b', label: 'Brisa' }),
    combatant({ id: 'p', label: 'Pensantus' }),
  ];
  const e = encounter({ combatants: [subject, ...others] });
  const state = new CombatState();
  state.apply(e);
  takeAction.mockResolvedValue({ encounter: e });
  const fixture = TestBed.createComponent(NpcCard);
  fixture.componentRef.setInput('campaignId', 'c1');
  fixture.componentRef.setInput('encounter', e);
  fixture.componentRef.setInput('subject', subject);
  fixture.componentRef.setInput('state', state);
  fixture.componentRef.setInput('options', turn);
  const sheets: string[] = [];
  fixture.componentInstance.standardSheet.subscribe((k) => sheets.push(k));
  fixture.detectChanges();
  const el = fixture.nativeElement as HTMLElement;
  const header = () =>
    Array.from(el.querySelectorAll<HTMLButtonElement>('button[aria-expanded]')).find((b) =>
      plain(b.textContent).includes('Ações padrão'),
    )!;
  const buttons = () => Array.from(el.querySelectorAll<HTMLButtonElement>('.std button'));
  const button = (name: string) => buttons().find((b) => plain(b.textContent).includes(name))!;
  const said = () => plain(el.querySelector('app-npc-status')?.textContent);
  return { fixture, el, header, buttons, button, said, sheets, takeAction, subject };
}

describe('NpcCard, "Ações padrão"', () => {
  afterEach(() => TestBed.resetTestingModule());

  it('is folded last in the body for an NPC with an attack', () => {
    const { header, buttons } = render();
    expect(header().getAttribute('aria-expanded')).toBe('false');
    expect(plain(header().textContent)).toContain('Disparada, Desengajar, Esquivar…');
    expect(buttons()).toEqual([]);
  });

  it('opens by itself for an NPC with no attack, with five buttons and their small lines', () => {
    const { header, buttons, el } = render({}, options(undefined, 0));
    expect(header().getAttribute('aria-expanded')).toBe('true');
    expect(buttons().map((b) => plain(b.querySelector('.std__name')?.textContent))).toEqual([
      'Disparada',
      'Desengajar',
      'Esquivar',
      'Ajudar',
      'Esconder-se',
    ]);
    expect(Array.from(el.querySelectorAll('.std small')).map((s) => plain(s.textContent))).toEqual([
      'dobra o movimento do turno',
      'sai de perto sem provocar ataque',
      'atacá-lo tem desvantagem',
      'vantagem para um aliado',
      'Furtividade contra Percepção passiva',
    ]);
    const describedBy = buttons()[0].getAttribute('aria-describedby')!;
    expect(plain(el.querySelector(`#${describedBy}`)?.textContent)).toBe(
      'dobra o movimento do turno',
    );
  });

  it('keeps what the master opened for that creature in the fight', () => {
    const first = render();
    first.header().click();
    first.fixture.detectChanges();
    const e = encounter({ combatants: [first.subject] });
    const again = TestBed.createComponent(NpcCard);
    again.componentRef.setInput('campaignId', 'c1');
    again.componentRef.setInput('encounter', e);
    again.componentRef.setInput('subject', first.subject);
    again.componentRef.setInput('state', new CombatState());
    again.componentRef.setInput('options', options());
    again.detectChanges();
    expect((again.nativeElement as HTMLElement).querySelectorAll('.std button').length).toBe(5);
  });

  it.each([
    ['Disparada', 'standard:dash'],
    ['Desengajar', 'standard:disengage'],
    ['Esquivar', 'standard:dodge'],
  ])('%s spends the action at once, the NPC the actor', async (name, key) => {
    const t = render({}, options(undefined, 0));
    t.button(name).click();
    await settle(t.fixture);
    expect(t.takeAction).toHaveBeenCalledWith('c1', 'enc', 'npc', key);
    expect(t.sheets).toEqual([]);
  });

  it('Ajudar and Esconder-se open their sheets', () => {
    const t = render({}, options(undefined, 0));
    t.button('Ajudar').click();
    t.button('Esconder-se').click();
    expect(t.sheets).toEqual(['standard:help', 'standard:hide']);
    expect(t.takeAction).not.toHaveBeenCalled();
  });

  it('with the action used keeps the buttons whole and says the app warns first', () => {
    const t = render({}, options({ code: DisabledReasonCode.ACTION_USED }, 0));
    const why = t.el.querySelector('.std__why')!;
    expect(plain(why.textContent)).toContain('gavel');
    expect(plain(why.textContent)).toContain('Ação já usada. O app avisa antes de usar.');
    for (const b of t.buttons()) {
      expect(b.getAttribute('aria-disabled')).not.toBe('true');
      expect(b.getAttribute('aria-describedby')).toContain(why.id);
    }
  });

  it('that cannot act has the buttons off but focusable, with the server’s reason', () => {
    const t = render(
      {},
      options(
        {
          code: DisabledReasonCode.INCAPACITATED,
          textMasterPt: 'Wight está Atordoado: não pode agir.',
        },
        0,
      ),
    );
    const why = t.el.querySelector('.std__why')!;
    expect(plain(why.textContent)).toContain('block');
    expect(plain(why.textContent)).toContain('Wight está Atordoado: não pode agir.');
    for (const b of t.buttons()) {
      expect(b.getAttribute('aria-disabled')).toBe('true');
      expect(b.disabled).toBe(false);
      b.click();
    }
    expect(t.takeAction).not.toHaveBeenCalled();
    expect(t.sheets).toEqual([]);
  });

  it('gives a reason that is one button’s to that button, and keeps the gavel line for the usable ones', () => {
    const turn = options({ code: DisabledReasonCode.ACTION_USED }, 0);
    for (const o of turn.options!.standardActions) {
      if (o.action?.key === 'standard:help' || o.action?.key === 'standard:hide') {
        o.reason = create(DisabledReasonSchema, {
          code: DisabledReasonCode.INCAPACITATED,
          textMasterPt: 'Carrega um cavaleiro: só Disparada, Desengajar e Esquivar.',
        });
      }
    }
    const t = render({}, turn);
    const said = (b: HTMLButtonElement) =>
      b
        .getAttribute('aria-describedby')!
        .split(' ')
        .map((id) => plain(t.el.querySelector(`#${id}`)?.textContent))
        .join(' | ');
    expect(plain(t.el.querySelector('.std__why')!.textContent)).toContain(
      'Ação já usada. O app avisa antes de usar.',
    );
    expect(said(t.button('Disparada'))).toContain('Ação já usada');
    expect(said(t.button('Disparada'))).not.toContain('cavaleiro');
    for (const name of ['Ajudar', 'Esconder-se']) {
      expect(t.button(name).getAttribute('aria-disabled')).toBe('true');
      expect(said(t.button(name))).toContain('Carrega um cavaleiro');
      expect(said(t.button(name))).not.toContain('Ação já usada');
    }
    expect(t.el.querySelectorAll('.std__off')).toHaveLength(2);
  });

  it('drops a failure when the card changes combatant', async () => {
    const takeAction = vi.fn();
    const t = render({}, options(undefined, 0), takeAction);
    takeAction.mockRejectedValue(new Error('boom'));
    t.button('Disparada').click();
    await settle(t.fixture);
    expect(t.el.querySelector('app-npc-standard [role="alert"]')).toBeTruthy();
    t.fixture.componentRef.setInput(
      'subject',
      combatant({ id: 'other', label: 'Goblin 2', kind: CombatantKind.NPC }),
    );
    await settle(t.fixture);
    expect(t.el.querySelector('app-npc-standard [role="alert"]')).toBeNull();
  });

  it('warns before the spent action: "Cancelar" calls nothing more, a yes sends the listed rules', async () => {
    const takeAction = vi.fn();
    const t = render({}, options({ code: DisabledReasonCode.ACTION_USED }, 0), takeAction);
    const warned = warningError([MasterRule.ACTION_USED]);
    takeAction.mockRejectedValueOnce(warned).mockRejectedValueOnce(warned);
    const { opened } = answerWarnings(false, true);
    t.button('Disparada').click();
    await settle(t.fixture);
    expect(opened).toHaveLength(1);
    expect(takeAction).toHaveBeenCalledTimes(1);
    expect(t.el.querySelector('app-npc-standard [role="alert"]')).toBeNull();
    t.button('Disparada').click();
    await settle(t.fixture);
    expect(takeAction).toHaveBeenCalledTimes(3);
    expect(takeAction.mock.calls[2].slice(0, 4)).toEqual(['c1', 'enc', 'npc', 'standard:dash']);
    expect(takeAction.mock.calls[2].at(-1)).toEqual([MasterRule.ACTION_USED]);
  });

  it('takes back what it said of a Dodge when the master undoes it', () => {
    const t = render({
      states: [create(CombatantEffectSchema, { kind: CombatantStateKind.DODGING })],
    });
    expect(t.said()).toContain('Wight está esquivando');
    t.fixture.componentRef.setInput(
      'subject',
      combatant({ id: 'npc', label: 'Wight', kind: CombatantKind.NPC }),
    );
    t.fixture.detectChanges();
    expect(t.said()).toBe('');
  });

  it('a player’s character has no fold on the master’s card', () => {
    const t = render({ kind: CombatantKind.PLAYER, label: 'Brisa' });
    expect(t.header()).toBeUndefined();
  });

  it('takes the Dodge line away while the creature cannot use it, and brings it back', () => {
    const states = [create(CombatantEffectSchema, { kind: CombatantStateKind.DODGING })];
    const t = render({ states, conditions: ['condition:stunned'] });
    const line = 'está esquivando';
    expect(t.said()).not.toContain(line);
    t.fixture.componentRef.setInput('subject', { ...t.subject, conditions: [] });
    t.fixture.detectChanges();
    expect(t.said()).toContain(line);
    const held = { walkDft: 0, flyDft: 0, swimDft: 0, climbDft: 0, burrowDft: 0 };
    t.fixture.componentRef.setInput('subject', { ...t.subject, conditions: [], speedsNow: held });
    t.fixture.detectChanges();
    expect(t.said()).not.toContain(line);
    const flying = { ...held, flyDft: 400 };
    t.fixture.componentRef.setInput('subject', { ...t.subject, conditions: [], speedsNow: flying });
    t.fixture.detectChanges();
    expect(t.said()).toContain(line);
  });

  it('says what was done, in a status that stays mounted', () => {
    expect(render().said()).toBe('');
    expect(render().el.querySelector('app-npc-status [role="status"]')).toBeTruthy();
    expect(render({ disengaged: true }).said()).toContain(
      'Wight usou Desengajar: os movimentos dele neste turno não provocam ataque de oportunidade.',
    );
    expect(
      render({
        states: [create(CombatantEffectSchema, { kind: CombatantStateKind.DODGING })],
      }).said(),
    ).toContain('Wight está esquivando até o começo do próximo turno dele.');
    expect(render({ dashed: true }).said()).toContain('Wight usou Disparada.');
  });

  function hideFacts(hidden: boolean, status = HideAttemptStatus.APPLIED) {
    const facts = new ContestState();
    facts.applyAttempt(
      hideAttempt({
        id: 'h1',
        hiderId: 'npc',
        status,
        observers: [
          create(HideObserverSchema, { combatantId: 't' }),
          create(HideObserverSchema, { combatantId: 'b' }),
          create(HideObserverSchema, { combatantId: 'p', noticed: true }),
        ],
      }),
    );
    if (hidden) {
      facts.data.update((d) => ({ ...d!, hiddenIds: ['npc'] }));
    }
    return facts;
  }

  it('after an applied Hide says who does not notice it, and that the players still see it', () => {
    const t = render({ label: 'Goblin 1' });
    TestBed.inject(MasterHides).current.set(hideFacts(true));
    t.fixture.detectChanges();
    expect(t.said()).toContain('Goblin 1 está escondido de Vex e Brisa.');
    expect(t.said()).toContain(
      'Os jogadores ainda veem o Goblin 1. Para tirá-lo da tela deles, use “Esconder” na ordem.',
    );
  });

  it('keeps both lines while the server says it is hidden, after a later try was refused', () => {
    const t = render({ label: 'Goblin 1' });
    TestBed.inject(MasterHides).current.set(hideFacts(true, HideAttemptStatus.REFUSED));
    t.fixture.detectChanges();
    expect(t.said()).toContain('Goblin 1 está escondido.');
    expect(t.said()).toContain('Os jogadores ainda veem o Goblin 1.');
    expect(t.el.querySelector('app-npc-status')!.classList).not.toContain('mr-visually-hidden');
  });

  it('drops the notice once the master hid it from the players, and both lines when the hiding ends', () => {
    const t = render({ label: 'Goblin 1', hidden: true });
    TestBed.inject(MasterHides).current.set(hideFacts(true));
    t.fixture.detectChanges();
    expect(t.said()).toContain('está escondido de');
    expect(t.said()).not.toContain('ainda veem');
    TestBed.inject(MasterHides).current.set(hideFacts(false));
    t.fixture.detectChanges();
    expect(t.said()).toBe('');
  });
});
