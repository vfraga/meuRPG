import { TestBed } from '@angular/core/testing';
import { MAT_DIALOG_DATA, MatDialogRef } from '@angular/material/dialog';
import { Code, ConnectError } from '@connectrpc/connect';
import { create } from '@bufbuild/protobuf';

import { DiceMode, DicePreference } from '../../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import { CombatantKind } from '../../../../../gen/meurpg/play/v1/combat_pb';
import {
  CheckOptionSchema,
  type ContestAttackOption,
  ContestAttackOptionKind,
  ContestAttackOptionSchema,
  ContestKind,
  ContestPurpose,
  ContestSkill,
  ContestTargetReason,
  ContestTargetSchema,
} from '../../../../../gen/meurpg/play/v1/contest_types_pb';
import { CombatClient } from '../../../../core/combat/combat-client';
import { fakeCombatClient } from '../../../../core/combat/combat-client-testing';
import { CombatState } from '../../../../core/combat/combat-state';
import { combatant, encounter } from '../../../../core/combat/combat-testing';
import { ContestClient } from '../../../../core/combat/contest-client';
import { ContestState } from '../../../../core/combat/contest-state';
import { FakeContestClient, contestView, textOf } from '../../../../core/combat/contest-testing';
import { type NpcGrappleData, NpcGrappleSheet } from './npc-grapple-sheet';
import { answerWarnings, warningError } from '../../../../shared/rule-warning/rule-warning-testing';
import { MasterRule } from '../../../../../gen/meurpg/play/v1/rule_warning_pb';

function setup(
  over: Partial<NpcGrappleData> = {},
  turnOptions = vi.fn(async () => ({ contestAttackOptions: [] as ContestAttackOption[] })),
) {
  const api = new FakeContestClient();
  const e = encounter({
    combatants: [
      combatant({ id: 'b', label: 'Brisa', kind: CombatantKind.PLAYER }),
      combatant({ id: 't', label: 'Toren', kind: CombatantKind.PLAYER }),
      combatant({ id: 'hob', label: 'Hobgoblin' }),
      combatant({ id: 'cobra', label: 'Cobra constritora gigante' }),
      combatant({ id: 'dead', label: 'Goblin 9', defeated: true }),
    ],
  });
  api.encounterAnswer = encounter({ ...e, revision: 9 } as never);
  api.contest = contestView({ id: 'ct7' });
  const state = new CombatState();
  state.encounter.set(e);
  const contests = new ContestState();
  const close = vi.fn();
  const data: NpcGrappleData = {
    campaignId: 'camp',
    encounterId: 'enc',
    state,
    contests,
    diceMode: DiceMode.PLAYERS_CHOOSE,
    preference: DicePreference.APP,
    initiatorId: 'hob',
    attacks: [
      create(ContestAttackOptionSchema, {
        kind: ContestAttackOptionKind.GRAPPLE,
        rollOption: create(CheckOptionSchema, { modifier: 1, known: true }),
      }),
    ],
    ...over,
  };
  TestBed.configureTestingModule({
    providers: [
      { provide: ContestClient, useValue: api.as() },
      { provide: CombatClient, useValue: fakeCombatClient({ turnOptions }) },
      { provide: MAT_DIALOG_DATA, useValue: data },
      { provide: MatDialogRef, useValue: { close, disableClose: false } },
    ],
  });
  const fixture = TestBed.createComponent(NpcGrappleSheet);
  fixture.detectChanges();
  const el = fixture.nativeElement as HTMLElement;
  const button = (name: string) =>
    Array.from(el.querySelectorAll<HTMLButtonElement>('button')).find((b) =>
      textOf(b).includes(name),
    );
  const settle = async () => {
    for (let i = 0; i < 3; i++) {
      await fixture.whenStable();
      fixture.detectChanges();
    }
  };
  const radio = (label: string) =>
    Array.from(el.querySelectorAll<HTMLInputElement>('input[type="radio"]')).find((r) =>
      textOf(r.closest('label')!).startsWith(label),
    )!;
  return { api, fixture, el, button, settle, close, state, contests, radio };
}

describe('NpcGrappleSheet, a creature grapples or shoves', () => {
  it('lists the creatures that attack and everyone else as the target, never the defeated', () => {
    const { el } = setup();
    const options = (id: string) =>
      Array.from(el.querySelectorAll<HTMLOptionElement>(`#${id} option`)).map((o) =>
        o.textContent?.trim(),
      );
    expect(options('npc-grapple-who')).toEqual(['Hobgoblin', 'Cobra constritora gigante']);
    expect(options('npc-grapple-target')).toEqual(['Brisa', 'Toren', 'Cobra constritora gigante']);
    expect(textOf(el)).toContain('Agarrar ou empurrar por um NPC');
    expect(textOf(el)).toContain('Teste de Força (Atletismo) pelo Hobgoblin.');
  });

  it('rolls Força (Atletismo) for the creature in the app and opens a contest', async () => {
    const { api, button, settle, close, state, contests } = setup();
    button('Rolar pelo Hobgoblin')!.click();
    await settle();
    expect(api.started).toHaveLength(1);
    expect(api.started[0].input).toEqual({
      campaignId: 'camp',
      encounterId: 'enc',
      initiatorId: 'hob',
      targetId: 'b',
      purpose: ContestPurpose.GRAPPLE,
      kind: ContestKind.CONTEST,
      skill: ContestSkill.ATHLETICS,
      die: { inApp: true },
    });
    expect(api.started[0].key).toEqual(expect.any(String));
    expect(state.encounter()?.revision).toBe(9);
    expect(contests.contest('ct7')).toBeTruthy();
    expect(close).toHaveBeenCalledWith({ contestId: 'ct7' });
  });

  it('sets the fixed escape DC of the creature: no roll, the DC is sent', async () => {
    const { api, el, button, settle, radio, fixture, close } = setup();
    radio('CD de escape').click();
    await settle();
    const text = textOf(el);
    expect(text).toContain('CD de escape (1 a 40)');
    expect(text).toContain(
      'Para escapar, faz um teste de Atletismo ou Acrobacia contra esta CD. Só você a vê.',
    );
    expect(button('Agarrar')!.disabled).toBe(true);
    const field = el.querySelector<HTMLInputElement>('#npc-grapple-dc')!;
    field.value = '16';
    field.dispatchEvent(new Event('input'));
    fixture.detectChanges();
    button('Agarrar')!.click();
    await settle();
    expect(api.started[0].input).toMatchObject({
      kind: ContestKind.ESCAPE_DC,
      purpose: ContestPurpose.GRAPPLE,
      escapeDc: 16,
    });
    expect(api.started[0].input.die).toBeUndefined();
    expect(close).toHaveBeenCalled();
  });

  it('refuses a DC out of 1 to 40', async () => {
    const { el, button, settle, radio, fixture } = setup();
    radio('CD de escape').click();
    await settle();
    const field = el.querySelector<HTMLInputElement>('#npc-grapple-dc')!;
    for (const bad of ['0', '41', 'x']) {
      field.value = bad;
      field.dispatchEvent(new Event('input'));
      fixture.detectChanges();
      expect(button('Agarrar')!.disabled).toBe(true);
    }
  });

  it('a shove is always a contest and never has an escape DC', async () => {
    const { api, el, button, settle, radio } = setup();
    radio('CD de escape').click();
    await settle();
    radio('Empurrar').click();
    await settle();
    expect(el.querySelector('#npc-grapple-dc')).toBeNull();
    expect(textOf(el)).not.toContain('CD de escape');
    button('Rolar pelo Hobgoblin')!.click();
    await settle();
    expect(api.started[0].input).toMatchObject({
      purpose: ContestPurpose.SHOVE,
      kind: ContestKind.CONTEST,
    });
  });

  it("says the server's refusal and stays open", async () => {
    const { api, el, button, settle, close } = setup();
    api.error = new ConnectError('far', Code.FailedPrecondition);
    button('Rolar pelo Hobgoblin')!.click();
    await settle();
    expect(el.querySelector('[role="alert"]')).toBeTruthy();
    expect(close).not.toHaveBeenCalled();
  });
});

describe('NpcGrappleSheet: the master’s warning', () => {
  it('"Cancelar" keeps the form open, a yes sends the listed rules', async () => {
    const { api, fixture, close } = setup();
    const warned = warningError([MasterRule.GRAPPLE_SIZE]);
    const start = vi
      .spyOn(api, 'start')
      .mockRejectedValueOnce(warned)
      .mockRejectedValueOnce(warned);
    answerWarnings(false, true);
    const cmp = fixture.componentInstance as unknown as {
      start(die: { inApp: true }): Promise<void>;
    };

    await cmp.start({ inApp: true });
    expect(start).toHaveBeenCalledTimes(1);
    expect(close).not.toHaveBeenCalled();

    await cmp.start({ inApp: true });
    expect(start.mock.lastCall?.[0].confirmedRules).toEqual([MasterRule.GRAPPLE_SIZE]);
    expect(close).toHaveBeenCalled();
  });
});

describe('NpcGrappleSheet: the targets out of the rules', () => {
  const grapple = (targetId: string, reason: ContestTargetReason) =>
    create(ContestAttackOptionSchema, {
      kind: ContestAttackOptionKind.GRAPPLE,
      targets: [create(ContestTargetSchema, { combatantId: targetId, eligible: false, reason })],
    });
  const targetTexts = (el: HTMLElement) =>
    Array.from(el.querySelectorAll('#npc-grapple-target option')).map((o) =>
      o.textContent?.replace(/\s+/g, ' ').trim(),
    );
  const warn = (el: HTMLElement) => el.querySelector('#npc-grapple-warn')?.textContent?.trim();

  it('a target too big for the one who attacks says so in its option and under the field', () => {
    const { el } = setup({ attacks: [grapple('b', ContestTargetReason.TOO_BIG)] });
    expect(targetTexts(el)[0]).toBe('Brisa · grande demais');
    expect(warn(el)).toContain(
      'Grande demais: no máximo um tamanho acima do Hobgoblin. O app avisa antes de rolar.',
    );
    expect(el.querySelector('#npc-grapple-target')!.getAttribute('aria-describedby')).toBe(
      'npc-grapple-warn',
    );
  });

  it('a legal target has no mark and no line', () => {
    const { el } = setup({ attacks: [grapple('t', ContestTargetReason.TOO_BIG)] });
    expect(targetTexts(el)).toEqual([
      'Brisa',
      'Toren · grande demais',
      'Cobra constritora gigante',
    ]);
    expect(warn(el)).toBeUndefined();
  });

  it('a fixed escape DC measures nothing', async () => {
    const { el, radio, settle } = setup({ attacks: [grapple('b', ContestTargetReason.TOO_BIG)] });
    radio('CD de escape').click();
    await settle();
    expect(targetTexts(el)[0]).toBe('Brisa');
    expect(warn(el)).toBeUndefined();
  });

  it('reads the targets of another attacker when "Quem ataca" changes', async () => {
    const turnOptions = vi.fn(async () => ({
      contestAttackOptions: [grapple('b', ContestTargetReason.OUT_OF_REACH)],
    }));
    const { el, settle } = setup({}, turnOptions);
    const who = el.querySelector<HTMLSelectElement>('#npc-grapple-who')!;
    who.value = 'cobra';
    who.dispatchEvent(new Event('change'));
    await settle();
    expect(turnOptions).toHaveBeenCalledWith('camp', 'enc', 'cobra');
    expect(targetTexts(el)[0]).toBe('Brisa · fora do alcance');
    expect(warn(el)).toContain('Fora do alcance. O app avisa antes de rolar.');
  });

  it('a late answer for an attacker no longer chosen writes nothing', async () => {
    type Answer = { contestAttackOptions: ContestAttackOption[] };
    const answers: ((a: Answer) => void)[] = [];
    const turnOptions = vi.fn(() => new Promise<Answer>((resolve) => answers.push(resolve)));
    const e = [
      combatant({ id: 'b', label: 'Brisa', kind: CombatantKind.PLAYER }),
      combatant({ id: 'hob', label: 'Hobgoblin' }),
      combatant({ id: 'cobra', label: 'Cobra' }),
      combatant({ id: 'orc', label: 'Orc' }),
    ];
    const { el, settle, state, fixture } = setup({}, turnOptions);
    state.encounter.set(encounter({ combatants: e }));
    fixture.detectChanges();
    const who = el.querySelector<HTMLSelectElement>('#npc-grapple-who')!;
    for (const id of ['cobra', 'orc']) {
      who.value = id;
      who.dispatchEvent(new Event('change'));
      fixture.detectChanges();
    }
    answers[1]({ contestAttackOptions: [grapple('b', ContestTargetReason.OUT_OF_REACH)] });
    await settle();
    answers[0]({ contestAttackOptions: [] });
    await settle();
    expect(targetTexts(el)[0]).toBe('Brisa · fora do alcance');
  });
});
