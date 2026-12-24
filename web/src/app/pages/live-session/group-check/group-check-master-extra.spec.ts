import { TestBed } from '@angular/core/testing';
import { create } from '@bufbuild/protobuf';
import { Code, ConnectError } from '@connectrpc/connect';

import { DiceMode, DicePreference } from '../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import {
  GroupCheckMemberViewSchema,
  RollNoteSchema,
} from '../../../../gen/meurpg/play/v1/contest_types_pb';
import {
  ResourceBlockedReason,
  ResourceBlockedSchema,
} from '../../../../gen/meurpg/play/v1/resources_pb';
import { ContestClient } from '../../../core/combat/contest-client';
import { checkRoll, groupCheck, textOf } from '../../../core/combat/contest-testing';
import { CONNECT_TRANSPORT } from '../../../core/connect/transport';
import { heldDie } from '../../../core/held-rolls/held-roll-testing';
import { GroupCheckMaster } from './group-check-master';

const member = (characterId: string, name: string, over: object = {}) =>
  create(GroupCheckMemberViewSchema, { characterId, name, ...over });

const openCheck = (id = 'gc1') =>
  groupCheck({ id, members: [member('r', 'Ragna'), member('t', 'Toren')] });

interface Sent {
  characterId: string;
  groupCheckId: string;
  idempotencyKey: string;
  roll: { roll: { case: string } };
  extraDieFaces?: number[];
}

describe('GroupCheckMaster: the d4 an effect adds to a roll typed for a player', () => {
  async function setup(diceMode = DiceMode.PHYSICAL, view = openCheck()) {
    const sent: Sent[] = [];
    const server = { view, lost: 0, held: false, pending: false };
    TestBed.configureTestingModule({
      providers: [ContestClient, { provide: CONNECT_TRANSPORT, useValue: {} }],
    });
    (TestBed.inject(ContestClient) as unknown as { client: unknown }).client = {
      getGroupCheck: () => Promise.resolve({ groupCheck: server.view }),
      rollForPlayer: (req: Sent) => {
        sent.push(req);
        if (server.pending) {
          return Promise.reject(
            new ConnectError('pending', Code.FailedPrecondition, undefined, [
              {
                desc: ResourceBlockedSchema,
                value: create(ResourceBlockedSchema, {
                  reason: ResourceBlockedReason.INSPIRATION_PENDING,
                }),
              },
            ]),
          );
        }
        if (server.lost > 0) {
          server.lost--;
          return Promise.reject(new ConnectError('gone', Code.Unavailable));
        }
        if (req.roll.roll.case !== 'rollInApp' && (req.extraDieFaces ?? []).length !== 1) {
          return Promise.reject(
            new ConnectError(
              'the roll takes 1 more die(s): type their faces in extra_die_faces',
              Code.InvalidArgument,
            ),
          );
        }
        return Promise.resolve(
          server.held ? { heldRollOffer: heldDie(11) } : { groupCheck: server.view },
        );
      },
    };
    const fixture = TestBed.createComponent(GroupCheckMaster);
    const ref = fixture.componentRef;
    ref.setInput('campaignId', 'camp');
    ref.setInput('tick', 0);
    ref.setInput('diceMode', diceMode);
    ref.setInput('preference', DicePreference.PHYSICAL);
    const el = fixture.nativeElement as HTMLElement;
    const settle = async () => {
      for (let i = 0; i < 4; i++) {
        fixture.detectChanges();
        await fixture.whenStable();
      }
      fixture.detectChanges();
    };
    await settle();
    const form = () => el.querySelector<HTMLElement>('.row__form')!;
    const d4 = () => form().querySelector<HTMLInputElement>('app-extra-dice input');
    const d20 = () =>
      Array.from(form().querySelectorAll<HTMLInputElement>('input[type="text"]')).find(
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
    const tick = async (n: number) => {
      ref.setInput('tick', n);
      await settle();
    };
    return { el, sent, server, settle, tick, d4, d20, fill, press, alert };
  }

  it('asks for the die the refusal says, next to the d20, and sends it under a new key', async () => {
    const { el, sent, d4, d20, fill, press, alert } = await setup();
    await press('Rolar por Ragna');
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
    expect(sent[1]).toMatchObject({
      characterId: 'r',
      roll: { roll: { case: 'd20Faces', value: { faces: [11] } } },
      extraDieFaces: [3],
    });
    expect(sent[1].idempotencyKey).not.toBe(sent[0].idempotencyKey);
  });

  it('holds a typed roll back while the d4 asked for is empty', async () => {
    const { sent, d20, fill, press, alert } = await setup();
    await press('Rolar por Ragna');
    fill(d20(), '11');
    await press('Confirmar');
    await press('Confirmar');
    expect(sent).toHaveLength(1);
    expect(alert()).toContain('Digite o resultado do d4 antes de confirmar.');
  });

  it('keeps the key when the same request is retried', async () => {
    const { sent, server, d4, d20, fill, press } = await setup();
    await press('Rolar por Ragna');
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
    const { el, sent, settle, d4, d20, fill, press } = await setup(DiceMode.PLAYERS_CHOOSE);
    await press('Rolar por Ragna');
    await press('Digitar o resultado');
    fill(d20(), '11');
    await press('Confirmar');
    fill(d4()!, '3');
    el.querySelector<HTMLButtonElement>('.type__back')!.click();
    await settle();
    expect(el.querySelector('app-extra-dice')).toBeNull();
    el.querySelector<HTMLButtonElement>('.row__form app-roll-picker button')!.click();
    expect(sent[1].roll.roll.case).toBe('rollInApp');
    expect(sent[1].extraDieFaces).toBeUndefined();
  });

  it('never carries a die over to another character', async () => {
    const { el, sent, d4, d20, fill, press } = await setup();
    await press('Rolar por Ragna');
    fill(d20(), '11');
    await press('Confirmar');
    fill(d4()!, '3');
    await press('Rolar por Toren');
    expect(el.querySelector('app-extra-dice')).toBeNull();
    expect(el.querySelector('[role="alert"]')).toBeNull();
    fill(d20(), '9');
    await press('Confirmar');
    expect(sent[1].characterId).toBe('t');
    expect(sent[1].extraDieFaces).toBeUndefined();
  });

  it('never carries a die over to another check', async () => {
    const { el, sent, server, tick, d4, d20, fill, press } = await setup();
    await press('Rolar por Ragna');
    fill(d20(), '11');
    await press('Confirmar');
    fill(d4()!, '3');
    server.view = openCheck('gc2');
    await tick(1);
    expect(el.querySelector('app-extra-dice')).toBeNull();
    fill(d20(), '9');
    await press('Confirmar');
    expect(sent[1].groupCheckId).toBe('gc2');
    expect(sent[1].extraDieFaces).toBeUndefined();
  });

  const answered = () =>
    member('r', 'Ragna', {
      answered: true,
      roll: checkRoll({
        faces: [11],
        modifier: 1,
        total: 15,
        notes: [create(RollNoteSchema, { kind: 'effect_bonus', labelPt: 'Orientação +1d4: 3' })],
      }),
    });

  // The master always reads the effect's name, hidden from the players or not.
  it('lists the effect by its name in the member’s row', async () => {
    const view = groupCheck({ members: [answered()] });
    const { el } = await setup(DiceMode.PHYSICAL, view);
    expect(textOf(el.querySelector('.row')!)).toContain('Orientação +1d4: 3');
  });

  const refused = async () => {
    const s = await setup();
    await s.press('Rolar por Ragna');
    s.fill(s.d20(), '11');
    await s.press('Confirmar');
    expect(s.alert()).toContain('Esta rolagem leva mais um d4');
    return s;
  };

  it('closes the form and drops the alert when the player rolls first', async () => {
    const { el, server, tick } = await refused();
    server.view = groupCheck({ members: [answered(), member('t', 'Toren')] });
    await tick(1);
    expect(el.querySelector('.row__form')).toBeNull();
    expect(el.querySelector('[role="alert"]')).toBeNull();
  });

  it('drops the alert when another check takes its place', async () => {
    const { el, server, tick } = await refused();
    server.view = openCheck('gc2');
    await tick(1);
    expect(el.querySelector('app-extra-dice')).toBeNull();
    expect(el.querySelector('[role="alert"]')).toBeNull();
  });

  it('drops the alert when the check is closed, and keeps no form for the next one', async () => {
    const { el, server, tick } = await refused();
    server.view = groupCheck({ id: 'gc1', open: false, members: [member('r', 'Ragna')] });
    await tick(1);
    expect(el.querySelector('[role="alert"]')).toBeNull();
    server.view = openCheck('gc2');
    await tick(2);
    expect(el.querySelector('.row__form')).toBeNull();
  });

  it('closes the form with no error when the roll waits for an answer, and lists the effect once it is written', async () => {
    const { el, sent, server, tick, d4, fill, press } = await refused();
    fill(d4()!, '3');
    server.held = true;
    await press('Confirmar');
    expect(sent).toHaveLength(2);
    expect(el.querySelector('.row__form')).toBeNull();
    expect(el.querySelector('[role="alert"]')).toBeNull();

    server.view = groupCheck({ members: [answered(), member('t', 'Toren')] });
    await tick(1);
    expect(textOf(el.querySelector('.row')!)).toContain('Orientação +1d4: 3');
  });

  const waitingOnQuestion = async () => {
    const s = await setup();
    s.server.pending = true;
    await s.press('Rolar por Ragna');
    s.fill(s.d20(), '11');
    await s.press('Confirmar');
    expect(s.alert()).toContain('Responda primeiro à pergunta da Inspiração de Bardo.');
    return s;
  };

  it('drops the pending-question alert once the character has the roll', async () => {
    const { el, server, tick, alert } = await waitingOnQuestion();
    await tick(1);
    expect(alert()).toContain('Responda primeiro');
    server.view = groupCheck({ members: [answered(), member('t', 'Toren')] });
    await tick(2);
    expect(el.querySelector('[role="alert"]')).toBeNull();
  });

  it('drops the pending-question alert once its check is closed', async () => {
    const { el, server, tick } = await waitingOnQuestion();
    server.view = groupCheck({ id: 'gc1', open: false, members: [member('r', 'Ragna')] });
    await tick(1);
    expect(el.querySelector('[role="alert"]')).toBeNull();
  });
});
