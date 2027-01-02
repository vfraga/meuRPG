import { TestBed } from '@angular/core/testing';
import { MAT_DIALOG_DATA, MatDialogRef } from '@angular/material/dialog';
import { create } from '@bufbuild/protobuf';
import { Code, ConnectError } from '@connectrpc/connect';

import { DiceMode, DicePreference } from '../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import {
  EncounterBlockedReason,
  EncounterBlockedSchema,
} from '../../../../gen/meurpg/play/v1/combat_pb';
import {
  CheckOptionSchema,
  GroupCheckMemberViewSchema,
} from '../../../../gen/meurpg/play/v1/contest_types_pb';
import { ContestClient } from '../../../core/combat/contest-client';
import {
  FakeContestClient,
  checkRoll,
  groupCheck,
  textOf,
} from '../../../core/combat/contest-testing';
import { GroupCheckState } from '../../../core/combat/group-check-state';
import { GroupCheckSheet, type GroupCheckSheetData, groupCheckHeading } from './group-check-sheet';

const member = (over: object = {}) =>
  create(GroupCheckMemberViewSchema, { characterId: 'b', name: 'Brisa', ...over });

const asking = () =>
  groupCheck({
    youRoll: true,
    yourOption: create(CheckOptionSchema, { modifier: 7, known: true }),
    members: [member()],
  });

describe('GroupCheckSheet (board W7-Xc 10)', () => {
  let api: FakeContestClient;
  let close: ReturnType<typeof vi.fn>;

  beforeEach(() => {
    Element.prototype.scrollTo = vi.fn() as never;
  });

  function setup(view = asking(), over: Partial<GroupCheckSheetData> = {}) {
    api = new FakeContestClient();
    close = vi.fn();
    const state = new GroupCheckState();
    state.apply(view);
    const data: GroupCheckSheetData = {
      campaignId: 'c',
      diceMode: DiceMode.PLAYERS_CHOOSE,
      preference: DicePreference.APP,
      state,
      ...over,
    };
    TestBed.configureTestingModule({
      providers: [
        { provide: ContestClient, useValue: api.as() },
        { provide: MAT_DIALOG_DATA, useValue: data },
        { provide: MatDialogRef, useValue: { close, disableClose: false } },
      ],
    });
    const fixture = TestBed.createComponent(GroupCheckSheet);
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    const settle = async () => {
      for (let i = 0; i < 3; i++) {
        await fixture.whenStable();
        fixture.detectChanges();
      }
    };
    const button = (name: string) =>
      Array.from(el.querySelectorAll<HTMLButtonElement>('button')).find((b) =>
        textOf(b).includes(name),
      );
    return { fixture, el, button, settle, text: () => textOf(el), state };
  }

  it('says what the master asked, the player’s own bonus and the two ways to roll', () => {
    const { el, text, button } = setup();
    expect(textOf(el.querySelector('h2')!)).toBe('Teste em grupo');
    expect(text()).toContain('Furtividade');
    expect(text()).toContain('O mestre pediu um teste de Furtividade de todo o grupo.');
    expect(text()).toContain('Seu teste: +7.');
    expect(button('Rolar no app')).toBeTruthy();
    expect(button('Digitar o resultado')).toBeTruthy();
    expect(Array.from(el.querySelectorAll('.steps__name')).map((n) => n.textContent)).toEqual([
      'Rolar',
      'Resultado',
    ]);
    // Never the DC.
    expect(text()).not.toMatch(/CD/);
  });

  it('rolls the own d20 once, under one key, and waits for the master', async () => {
    const { el, button, settle, text, state } = setup();
    api.group = groupCheck({
      youRoll: false,
      members: [
        member({
          answered: true,
          roll: checkRoll({
            skill: 0,
            skillKey: 'skill:stealth',
            faces: [12],
            modifier: 7,
            total: 19,
          }),
        }),
      ],
    });
    button('Rolar no app')!.click();
    await settle();
    expect(api.groupRolls).toHaveLength(1);
    expect(api.groupRolls[0].die).toEqual({ inApp: true });
    expect(api.groupRolls[0].key).toMatch(/^[0-9a-f-]{36}$/);
    expect(el.querySelector('.roll__box')?.textContent).toBe('12');
    expect(el.querySelector('.roll__total')?.textContent).toBe('19');
    expect(textOf(el.querySelector('.roll__formula')!)).toBe('1d20 (12) + 7');
    expect(textOf(el.querySelector('[data-testid="group-wait"]')!)).toBe(
      'Esperando o mestre. O resultado do grupo fica com o mestre.',
    );
    expect(button('Fechar a folha')).toBeTruthy();
    expect(state.own()?.answered).toBe(true);
    // Only with the DC shown is there a result of the group to wait for.
    state.apply({ ...state.view()!, showDc: true });
    await settle();
    expect(textOf(el.querySelector('[data-testid="group-wait"]')!)).toBe(
      'Esperando o mestre. O resultado do grupo aparece quando ele encerrar o teste.',
    );
    expect(text()).not.toMatch(/passou|falhou/i);
  });

  it('sends the typed d20', async () => {
    const { el, button, settle } = setup();
    button('Digitar o resultado')!.click();
    await settle();
    const field = el.querySelector<HTMLInputElement>('input[type="text"]')!;
    field.value = '12';
    field.dispatchEvent(new Event('input'));
    await settle();
    button('Confirmar')!.click();
    await settle();
    expect(api.groupRolls[0].die).toEqual({ faces: [12] });
  });

  it('follows the campaign’s dice mode: forced app offers only "Rolar no app" and sends no typed value', async () => {
    const { el, button, settle } = setup(asking(), { diceMode: DiceMode.APP });
    expect(button('Digitar o resultado')).toBeUndefined();
    expect(el.querySelector('input[type="text"]')).toBeNull();
    button('Rolar no app')!.click();
    await settle();
    expect(api.groupRolls[0].die).toEqual({ inApp: true });
  });

  it('follows the campaign’s dice mode: forced physical offers only the typed entry and sends the face, never the total', async () => {
    const { el, button, settle } = setup(asking(), { diceMode: DiceMode.PHYSICAL });
    expect(button('Rolar no app')).toBeUndefined();
    const field = el.querySelector<HTMLInputElement>('input[type="text"]')!;
    field.value = '12';
    field.dispatchEvent(new Event('input'));
    await settle();
    button('Confirmar')!.click();
    await settle();
    // The player's +7 is not added: 19 is never sent.
    expect(api.groupRolls[0].die).toEqual({ faces: [12] });
  });

  it('says "Passou" and the group’s verdict only when the master showed the DC and closed the check', () => {
    const closed = groupCheck({
      open: false,
      showDc: true,
      verdictKnown: true,
      groupPassed: false,
      members: [
        member({
          answered: true,
          roll: checkRoll({ faces: [12], modifier: 7, total: 19 }),
          passedKnown: true,
          passed: true,
        }),
      ],
    });
    const { text } = setup(closed);
    expect(text()).toContain('Passou');
    expect(text()).toContain('O grupo falhou.');
  });

  it('says the result stays with the master for an open check judged one by one', () => {
    const { el } = setup(groupCheck({ group: false, members: [member({ answered: true })] }));
    expect(textOf(el.querySelector('[data-testid="group-wait"]')!)).toBe(
      'Esperando o mestre. O resultado fica com o mestre.',
    );
  });

  it('says the result of a closed check stays with the master when the DC does', () => {
    const closed = groupCheck({
      open: false,
      members: [
        member({ answered: true, roll: checkRoll({ faces: [12], modifier: 7, total: 19 }) }),
      ],
    });
    const { text, el } = setup(closed);
    expect(text()).toContain('O resultado do grupo fica com o mestre.');
    expect(text()).not.toContain('O mestre encerrou o teste.');
    expect(text()).not.toMatch(/passou|falhou/i);
    expect(el.querySelector('[data-testid="group-wait"]')).toBeNull();
  });

  it('reads the check again when the roll is refused because the check changed', async () => {
    const { button, settle, text } = setup();
    api.error = new Error('closed');
    button('Rolar no app')!.click();
    await settle();
    expect(api.calls).toContain('groupCheck');
    expect(text()).toContain('Não deu para rolar o teste');
  });

  it('names a one-person request "Teste", never "Teste em grupo"', async () => {
    const { text, settle } = setup(
      groupCheck({
        group: false,
        youRoll: true,
        yourOption: create(CheckOptionSchema, { modifier: 7, known: true }),
        members: [member()],
      }),
    );
    await settle();
    expect(text()).not.toContain('em grupo');
    expect(groupCheckHeading(groupCheck({ group: false }))).toBe('Teste');
    expect(groupCheckHeading(groupCheck({ group: false, save: true }))).toBe(
      'Teste de resistência',
    );
    expect(groupCheckHeading(groupCheck())).toBe('Teste em grupo');
  });

  it('hides on "Fechar a folha"', async () => {
    const { button, settle } = setup(
      groupCheck({
        members: [
          member({ answered: true, roll: checkRoll({ faces: [12], modifier: 7, total: 19 }) }),
        ],
      }),
    );
    await settle();
    button('Fechar a folha')!.click();
    expect(close).toHaveBeenCalledWith(true);
  });

  describe('a save that fails by itself', () => {
    const save = (over: object = {}) =>
      groupCheck({
        skillKey: 'save:dex',
        skillNamePt: 'Teste de resistência de Destreza',
        youRoll: true,
        yourOption: create(CheckOptionSchema, {
          modifier: 3,
          known: true,
          autoFail: true,
          autoFailReasonPt: 'Paralisado',
        }),
        members: [member()],
        ...over,
      });

    it('keeps what was asked and the steps, and has the reason and "Continuar" in place of the roll', () => {
      const { el, button, text } = setup(save());
      expect(text()).toContain(
        'O mestre pediu um teste de resistência de Destreza de todo o grupo.',
      );
      expect(textOf(el.querySelector('[data-testid="auto-fail"] p')!)).toBe(
        'Falha automática. Não há d20 a rolar neste teste de resistência de Destreza.',
      );
      expect(textOf(el.querySelector('[data-testid="auto-fail-reason"] span')!)).toBe(
        'Paralisado: falha sem rolar nos testes de resistência de Força e de Destreza.',
      );
      expect(button('Continuar')).toBeTruthy();
      expect(text()).not.toContain('Seu teste');
      expect(el.querySelector('app-check-roll-form')).toBeNull();
      expect(button('Deixar o mestre rolar por mim')).toBeUndefined();
    });

    it('writes the failure and waits, with "Falhou" and "Sem rolagem." in the region that was already there', async () => {
      const { el, button, settle, text } = setup(save());
      api.group = save({
        youRoll: false,
        members: [
          member({
            answered: true,
            roll: checkRoll({ faces: [], total: 0, autoFailed: true }),
          }),
        ],
      });
      const region = el.querySelector('app-auto-fail-result')!;
      expect(region.textContent).toBe('');
      button('Continuar')!.click();
      await settle();
      expect(api.groupRolls[0].die).toEqual({ inApp: true });
      expect(el.querySelector('app-auto-fail-result')).toBe(region);
      expect(textOf(region.querySelector('p')!)).toBe('Sem rolagem.');
      expect(region.textContent).toContain('Falhou');
      expect(el.querySelector('app-contest-roll')).toBeNull();
      expect(text()).toContain('Esperando o mestre.');
      expect(button('Fechar a folha')).toBeTruthy();
    });

    it('sends no Inspiração that was ticked before the save failed by itself', async () => {
      const { button, fixture, settle } = setup(save());
      const sheet = fixture.componentInstance as unknown as { fav: { spend: () => boolean } };
      vi.spyOn(sheet.fav, 'spend').mockReturnValue(true);
      button('Continuar')!.click();
      await settle();
      expect(api.groupRolls).toHaveLength(1);
      expect(api.groupRolls[0].spendFavor).toBeUndefined();
    });

    it('turns into the roll form when the check read again says the save no longer fails', () => {
      const { el, button, fixture, state } = setup(save());
      state.apply(save({ yourOption: create(CheckOptionSchema, { modifier: 3, known: true }) }));
      fixture.detectChanges();
      expect(el.querySelector('[data-testid="auto-fail"]')).toBeNull();
      expect(button('Continuar')).toBeUndefined();
      expect(button('Rolar no app')).toBeTruthy();
    });

    it('reads the check again, with no error, when "Continuar" gets the wrong-dice-mode answer', async () => {
      const { el, button, settle } = setup(save(), { diceMode: DiceMode.PHYSICAL });
      api.group = save({ yourOption: create(CheckOptionSchema, { modifier: 3, known: true }) });
      api.rollGroupCheck = () =>
        Promise.reject(
          new ConnectError('x', Code.FailedPrecondition, undefined, [
            {
              desc: EncounterBlockedSchema,
              value: create(EncounterBlockedSchema, {
                reason: EncounterBlockedReason.WRONG_DICE_MODE,
              }),
            },
          ]),
        );
      button('Continuar')!.click();
      await settle();
      expect(el.querySelector('[role="alert"]')).toBeNull();
      expect(el.querySelector('[data-testid="auto-fail"]')).toBeNull();
      expect(el.querySelector('app-check-roll-form')).not.toBeNull();
    });

    it('focuses "Fechar a folha" once the failure is written', async () => {
      const { button, settle } = setup(save());
      api.group = save({
        youRoll: false,
        members: [member({ answered: true, roll: checkRoll({ faces: [], autoFailed: true }) })],
      });
      button('Continuar')!.click();
      await settle();
      expect(document.activeElement?.textContent).toContain('Fechar a folha');
    });

    it('says "Falhou" once, with no second line, after the master closes the check and shows the DC', () => {
      const { el, text } = setup(
        save({
          open: false,
          showDc: true,
          youRoll: false,
          members: [
            member({
              answered: true,
              roll: checkRoll({ faces: [], autoFailed: true }),
              passedKnown: true,
              passed: false,
            }),
          ],
        }),
      );
      expect(el.querySelector('.line b')).toBeNull();
      expect(text().match(/Falhou/g)).toHaveLength(1);
    });

    it('is today’s sheet for a save the server rolls a die for', () => {
      const { el, button } = setup(
        save({ yourOption: create(CheckOptionSchema, { modifier: 3, known: true }) }),
      );
      expect(el.querySelector('[data-testid="auto-fail"]')).toBeNull();
      expect(button('Rolar no app')).toBeTruthy();
      expect(button('Continuar')).toBeUndefined();
    });
  });
});
