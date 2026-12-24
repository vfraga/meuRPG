import { TestBed } from '@angular/core/testing';
import { MAT_DIALOG_DATA, MatDialogRef } from '@angular/material/dialog';
import { create } from '@bufbuild/protobuf';
import { Code, ConnectError } from '@connectrpc/connect';

import { DiceMode, DicePreference } from '../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import {
  CheckOptionSchema,
  GroupCheckMemberViewSchema,
  type GroupCheckView,
  type RollNote,
  RollNoteSchema,
} from '../../../../gen/meurpg/play/v1/contest_types_pb';
import { ContestClient } from '../../../core/combat/contest-client';
import { checkRoll, groupCheck, textOf } from '../../../core/combat/contest-testing';
import { GroupCheckState } from '../../../core/combat/group-check-state';
import { CONNECT_TRANSPORT } from '../../../core/connect/transport';
import { GroupCheckSheet, type GroupCheckSheetData } from './group-check-sheet';

const member = (over: object = {}) =>
  create(GroupCheckMemberViewSchema, { characterId: 'b', name: 'Duda', ...over });

const asking = (id = 'gc1') =>
  groupCheck({
    id,
    youRoll: true,
    yourOption: create(CheckOptionSchema, { modifier: 7, known: true }),
    members: [member()],
  });

const bonus = (labelPt: string): RollNote =>
  create(RollNoteSchema, { kind: 'effect_bonus', labelPt });

interface Sent {
  groupCheckId: string;
  idempotencyKey: string;
  roll: { roll: { case: string } };
  extraDieFaces?: number[];
}

describe('GroupCheckSheet: the d4 an effect adds to a physical roll', () => {
  beforeEach(() => {
    Element.prototype.scrollTo = vi.fn() as never;
  });

  function setup(diceMode = DiceMode.PHYSICAL, view: GroupCheckView = asking()) {
    const sent: Sent[] = [];
    const server = { taking: 1, lost: 0 };
    const state = new GroupCheckState();
    state.apply(view);
    const data: GroupCheckSheetData = {
      campaignId: 'c',
      diceMode,
      preference: DicePreference.PHYSICAL,
      state,
    };
    TestBed.configureTestingModule({
      providers: [
        ContestClient,
        { provide: CONNECT_TRANSPORT, useValue: {} },
        { provide: MAT_DIALOG_DATA, useValue: data },
        { provide: MatDialogRef, useValue: { close: vi.fn(), disableClose: false } },
      ],
    });
    (TestBed.inject(ContestClient) as unknown as { client: unknown }).client = {
      getGroupCheck: () => Promise.resolve({ groupCheck: state.view() }),
      rollGroupCheck: (req: Sent) => {
        sent.push(req);
        if (server.lost > 0) {
          server.lost--;
          return Promise.reject(new ConnectError('gone', Code.Unavailable));
        }
        if (
          req.roll.roll.case !== 'rollInApp' &&
          (req.extraDieFaces ?? []).length !== server.taking
        ) {
          return Promise.reject(
            new ConnectError(
              `the roll takes ${server.taking} more die(s): type their faces in extra_die_faces`,
              Code.InvalidArgument,
            ),
          );
        }
        return Promise.resolve({ groupCheck: state.view() });
      },
    };
    const fixture = TestBed.createComponent(GroupCheckSheet);
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    const settle = async () => {
      for (let i = 0; i < 3; i++) {
        await fixture.whenStable();
        fixture.detectChanges();
      }
    };
    const d4 = () => el.querySelector<HTMLInputElement>('app-extra-dice input');
    const d20 = () =>
      Array.from(el.querySelectorAll<HTMLInputElement>('input[type="text"]')).find(
        (i) => i !== d4(),
      )!;
    const fill = (field: HTMLInputElement, text: string) => {
      field.value = text;
      field.dispatchEvent(new Event('input'));
      fixture.detectChanges();
    };
    const press = async (name: string) => {
      Array.from(el.querySelectorAll<HTMLButtonElement>('button'))
        .find((b) => textOf(b).includes(name))!
        .click();
      await settle();
    };
    const alert = () => textOf(el.querySelector('[role="alert"]') ?? document.createElement('p'));
    return { el, sent, server, state, settle, d4, d20, fill, press, alert };
  }

  it('sends nothing extra until the server says the roll takes a die, then asks for it under a new key', async () => {
    const { el, sent, d4, d20, fill, press, alert } = setup();
    expect(el.querySelector('app-extra-dice')).toBeNull();
    fill(d20(), '11');
    await press('Confirmar');
    expect(sent[0].extraDieFaces).toBeUndefined();
    expect(alert()).toContain('Esta rolagem leva mais um d4: role-o e digite o resultado.');
    expect(textOf(el.querySelector('app-check-roll-form app-extra-dice label')!)).toBe(
      'Resultado do d4 (Outra fonte)',
    );
    expect(d20().value).toBe('11');

    fill(d4()!, '3');
    await press('Confirmar');
    expect(sent).toHaveLength(2);
    expect(sent[1]).toMatchObject({
      roll: { roll: { case: 'd20Faces', value: { faces: [11] } } },
      extraDieFaces: [3],
    });
    expect(sent[1].idempotencyKey).not.toBe(sent[0].idempotencyKey);
  });

  it('holds a typed roll back while the d4 asked for is empty', async () => {
    const { sent, d20, fill, press, alert } = setup();
    fill(d20(), '11');
    await press('Confirmar');
    await press('Confirmar');
    expect(sent).toHaveLength(1);
    expect(alert()).toContain('Digite o resultado do d4 antes de confirmar.');
  });

  it('keeps the key when the same request is retried', async () => {
    const { sent, server, d4, d20, fill, press } = setup();
    fill(d20(), '11');
    await press('Confirmar');
    fill(d4()!, '3');
    server.lost = 1;
    await press('Confirmar');
    await press('Confirmar');
    expect(sent).toHaveLength(3);
    expect(sent[2].extraDieFaces).toEqual([3]);
    expect(sent[2].idempotencyKey).toBe(sent[1].idempotencyKey);
  });

  it('sends nothing extra with the app’s dice, after a die was typed', async () => {
    const { el, sent, settle, d4, d20, fill, press } = setup(DiceMode.PLAYERS_CHOOSE);
    await press('Digitar o resultado');
    fill(d20(), '11');
    await press('Confirmar');
    fill(d4()!, '3');
    el.querySelector<HTMLButtonElement>('.type__back')!.click();
    await settle();
    expect(el.querySelector('app-extra-dice')).toBeNull();
    await press('Rolar no app');
    expect(sent[1].roll.roll.case).toBe('rollInApp');
    expect(sent[1].extraDieFaces).toBeUndefined();
  });

  it('never carries a die over to another check', async () => {
    const { el, sent, state, settle, d4, d20, fill, press } = setup();
    fill(d20(), '11');
    await press('Confirmar');
    fill(d4()!, '3');
    state.apply(asking('gc2'));
    await settle();
    expect(el.querySelector('app-extra-dice')).toBeNull();
    fill(d20(), '9');
    await press('Confirmar');
    expect(sent[1].groupCheckId).toBe('gc2');
    expect(sent[1].extraDieFaces).toBeUndefined();
  });

  const refused = async () => {
    const s = setup();
    s.fill(s.d20(), '11');
    await s.press('Confirmar');
    expect(s.alert()).toContain('Esta rolagem leva mais um d4');
    return s;
  };

  it('drops the alert and the field on the result, when somebody else rolled for the character', async () => {
    const { el, state, settle } = await refused();
    state.apply(
      groupCheck({
        youRoll: true,
        members: [member({ answered: true, roll: checkRoll({ faces: [9], total: 16 }) })],
      }),
    );
    await settle();
    expect(el.querySelector('app-extra-dice')).toBeNull();
    expect(el.querySelector('[role="alert"]')).toBeNull();
  });

  it('drops the alert when another check takes its place', async () => {
    const { el, state, settle } = await refused();
    state.apply(asking('gc2'));
    await settle();
    expect(el.querySelector('app-extra-dice')).toBeNull();
    expect(el.querySelector('[role="alert"]')).toBeNull();
  });

  it('drops the alert and the field when the check is closed', async () => {
    const { el, state, settle } = await refused();
    state.apply(groupCheck({ ...asking(), open: false }));
    await settle();
    expect(el.querySelector('app-extra-dice')).toBeNull();
    expect(el.querySelector('[role="alert"]')).toBeNull();
  });

  it.each(['Orientação +1d4: 3', 'Outra fonte +1d4: 3'])(
    'lists "%s" in the result',
    async (line) => {
      const view = groupCheck({
        members: [
          member({
            answered: true,
            roll: checkRoll({ faces: [11], modifier: 7, total: 21, notes: [bonus(line)] }),
          }),
        ],
      });
      const { el, settle } = setup(DiceMode.PHYSICAL, view);
      await settle();
      expect(Array.from(el.querySelectorAll('.why li'), (li) => textOf(li))).toEqual([line]);
    },
  );
});
