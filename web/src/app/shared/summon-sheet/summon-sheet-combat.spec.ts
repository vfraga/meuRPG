import { TestBed } from '@angular/core/testing';
import { MAT_DIALOG_DATA, MatDialogRef } from '@angular/material/dialog';

import { DiceMode, DicePreference } from '../../../gen/meurpg/campaigns/v1/campaigns_pb';
import { CastHeld } from '../../core/combat/cast-wait';
import { CombatState } from '../../core/combat/combat-state';
import { CombatClient } from '../../core/combat/combat-client';
import { combatant, encounter } from '../../core/combat/combat-testing';
import { CreaturesClient } from '../../core/creatures/creatures-client';
import {
  FakeCreaturesClient,
  beastSpell,
  flat,
  isOff,
  summary,
  summonAnswer,
} from '../../core/creatures/creatures-testing';
import { summonCircle } from '../../core/creatures/summon-circle-testing';
import { SummonSheet, type SummonSheetData } from './summon-sheet';
import { nextTurn } from '../../../test-settle';
import { fakeCombatClient } from '../../core/combat/combat-client-testing';
import { EncounterStatus, ReactionWaitSchema } from '../../../gen/meurpg/play/v1/combat_pb';
import { create } from '@bufbuild/protobuf';
import { Code, ConnectError } from '@connectrpc/connect';
import { MasterRule } from '../../../gen/meurpg/play/v1/rule_warning_pb';
import { answerWarnings, warningError } from '../rule-warning/rule-warning-testing';

/** Conjurar Animais in a combat (E9-12): the group's one initiative d20 follows the campaign's dice (RN-18). */
describe("SummonSheet in a combat: the group's initiative die", () => {
  async function setup(
    diceMode: DiceMode,
    preference: DicePreference,
    send?: ReturnType<typeof vi.fn>,
    spell = beastSpell(),
    slots: [number, number, number, boolean?][] = [[3, 2, 2]],
  ) {
    const api = new FakeCreaturesClient();
    api.options = summonAnswer([spell], slots);
    api.catalog = [summary('monster:wolf', 'Lobo', { challengeRating: '1/4' })];
    const castSpell =
      send ??
      vi.fn(async () => ({
        encounter: encounter({
          combatants: [combatant({ id: 'w1', label: 'Lobo 1', monsterKey: 'monster:wolf' })],
        }),
        cast: {},
        summoned: ['w1'],
      }));
    const state = { apply: vi.fn(), encounter: () => encounter() };
    const data: SummonSheetData = {
      campaignId: 'camp',
      characterId: 'char-1',
      spellKey: spell.spellKey,
      combat: {
        encounterId: 'enc',
        casterId: 'sal',
        diceMode,
        preference,
        state: state as never,
        concentrating: '',
      },
    };
    TestBed.configureTestingModule({
      providers: [
        { provide: CreaturesClient, useValue: api },
        { provide: CombatClient, useValue: fakeCombatClient({ castSpell }) },
        { provide: MAT_DIALOG_DATA, useValue: data },
        { provide: MatDialogRef, useValue: { close: vi.fn() } },
      ],
    });
    const fixture = TestBed.createComponent(SummonSheet);
    const settle = async () => {
      for (let i = 0; i < 5; i++) {
        fixture.detectChanges();
        await fixture.whenStable();
        await nextTurn();
      }
      fixture.detectChanges();
    };
    fixture.detectChanges();
    await settle();
    const el = fixture.nativeElement as HTMLElement;
    const go = () =>
      Array.from(el.querySelectorAll<HTMLButtonElement>('button')).find((b) =>
        flat(b)?.includes('Conjurar Animais'),
      )!;
    const choose = async () => {
      // Two wolves: the option of 2 beasts, then "Escolher" twice.
      el.querySelectorAll<HTMLInputElement>('input[name=option]')[1].click();
      await settle();
      const wolf = () =>
        el.querySelector<HTMLButtonElement>(
          'button[aria-label="Escolher Lobo"], button[aria-label="Mais Lobo"]',
        )!;
      wolf().click();
      await settle();
      wolf().click();
      await settle();
    };
    return { el, castSpell, go, choose, settle };
  }

  it('physical dice only: the face is asked for from the start, the cast waits for it and sends it', async () => {
    const { el, go, choose, castSpell, settle } = await setup(
      DiceMode.PHYSICAL,
      DicePreference.UNSPECIFIED,
    );
    expect(el.querySelector('#initiative-face')).not.toBeNull();
    await choose();
    expect(isOff(go())).toBe(true);
    const field = el.querySelector<HTMLInputElement>('#initiative-face')!;
    field.value = '14';
    field.dispatchEvent(new Event('input'));
    await settle();
    expect(isOff(go())).toBe(false);
    go().click();
    await settle();
    const die = (castSpell.mock.calls[0] as unknown[])[6];
    expect(die).toEqual({ face: 14 });
  });

  it.each([
    [DiceMode.PHYSICAL, DicePreference.UNSPECIFIED],
    [DiceMode.PLAYERS_CHOOSE, DicePreference.PHYSICAL],
    [DiceMode.PLAYERS_CHOOSE, DicePreference.APP],
  ])(
    'creatures that act on the bonus action: no d20 asked or spoken of (dice %s, %s)',
    async (mode, preference) => {
      const { el, go, choose, castSpell, settle } = await setup(
        mode,
        preference,
        undefined,
        beastSpell({ actsOnOwnerBonus: true }),
      );
      await choose();
      expect(el.querySelector('#initiative-face')).toBeNull();
      expect(el.querySelector('.roll__line')).toBeNull();
      expect(flat(el)).not.toContain('d20');
      expect(isOff(go())).toBe(false);
      go().click();
      await settle();
      expect((castSpell.mock.calls[0] as unknown[])[6]).toEqual({ inApp: true });
    },
  );

  it('app dice only: no field, and the server rolls it', async () => {
    const { el, go, choose, castSpell, settle } = await setup(
      DiceMode.APP,
      DicePreference.UNSPECIFIED,
    );
    expect(el.querySelector('#initiative-face')).toBeNull();
    await choose();
    go().click();
    await settle();
    expect((castSpell.mock.calls[0] as unknown[])[6]).toEqual({ inApp: true });
  });

  it("both allowed: the player's preference decides where it starts, and the other way is one tap away", async () => {
    const physical = await setup(DiceMode.PLAYERS_CHOOSE, DicePreference.PHYSICAL);
    expect(physical.el.querySelector('#initiative-face')).not.toBeNull();
    expect(flat(physical.el.querySelector('.roll__hint'))).toContain('Rolar no app');
    TestBed.resetTestingModule();
    const app = await setup(DiceMode.PLAYERS_CHOOSE, DicePreference.APP);
    expect(app.el.querySelector('#initiative-face')).toBeNull();
    expect(flat(app.el.querySelector('.roll__line'))).toContain('Digitar o d20 de um dado físico');
  });

  it('the slot and the quantity fold into one line once a creature is chosen, with "Mudar" to open them again', async () => {
    const { el, choose, settle } = await setup(DiceMode.APP, DicePreference.UNSPECIFIED);
    expect(el.querySelector('app-slot-picker')).not.toBeNull();
    await choose();
    expect(el.querySelector('app-slot-picker')).toBeNull();
    expect(flat(el.querySelector('.setup'))).toContain('3º nível · 2 feras de ND 1 ou menos');
    el.querySelector<HTMLButtonElement>('.setup__edit')!.click();
    await settle();
    expect(el.querySelector('app-slot-picker')).not.toBeNull();
  });

  it('the warning: "Cancelar" summons nothing and keeps the choice, a yes sends the same cast with the listed rules', async () => {
    const warned = warningError([MasterRule.ACTION_USED]);
    const send = vi
      .fn()
      .mockRejectedValueOnce(warned)
      .mockRejectedValueOnce(warned)
      .mockResolvedValue({ encounter: encounter(), cast: {}, summoned: [] });
    const { el, go, choose, settle } = await setup(DiceMode.APP, DicePreference.UNSPECIFIED, send);
    answerWarnings(false, true);
    await choose();
    const chosen = flat(el.querySelector('.setup'));

    go().click();
    await settle();
    expect(send).toHaveBeenCalledTimes(1);
    expect(el.querySelector('[role="alert"]')).toBeNull();
    expect(flat(el.querySelector('.setup'))).toBe(chosen);
    expect(isOff(go())).toBe(false);

    go().click();
    await settle();
    expect(send).toHaveBeenCalledTimes(3);
    const [asked, sent] = [send.mock.calls[1], send.mock.calls[2]];
    expect(sent.slice(0, 7)).toEqual(asked.slice(0, 7));
    expect(sent.slice(8, 12)).toEqual(asked.slice(8, 12));
    expect(sent[12]).toEqual({ ...asked[12], confirmedRules: [MasterRule.ACTION_USED] });
  });

  it("a feature's summon with no use left casts with the slot chosen and the feature (#874)", async () => {
    const feature = beastSpell({
      spellKey: 'spell:feature-chamado@mesa',
      namePt: 'Chamado da Matilha',
      level: 1,
      canCastWithSlot: false,
      grantedBy: 'feature:chamado@mesa',
      resourceKey: 'chamados',
      usesLeft: 0,
      slotMinLevel: 2,
      circles: [summonCircle(2, [{ count: 1, type: 'beast', maxCr: '1/4' }])],
    });
    const { el, castSpell, settle } = await setup(
      DiceMode.APP,
      DicePreference.UNSPECIFIED,
      undefined,
      feature,
      [[2, 2, 1, true]],
    );
    const radio = () => el.querySelector<HTMLInputElement>('app-slot-picker input[type=radio]')!;
    expect(radio()).not.toBeNull();
    radio().checked = true;
    radio().dispatchEvent(new Event('change'));
    await settle();
    // One creature: the list is a radio group, with no "Escolher" button.
    const wolf = el.querySelector<HTMLInputElement>('input[type=radio][value="monster:wolf"]')!;
    wolf.checked = true;
    wolf.dispatchEvent(new Event('change'));
    await settle();
    const go = Array.from(el.querySelectorAll<HTMLButtonElement>('button')).find((b) =>
      flat(b)?.includes('Conjurar Chamado da Matilha'),
    )!;
    expect(isOff(go)).toBe(false);
    go.click();
    await settle();
    const sent = castSpell.mock.calls[0] as unknown[];
    expect(sent[4]).toEqual({ level: 2, pact: true });
    expect(sent[12]).toEqual({ grantedBy: 'feature:chamado@mesa' });
  });
});

describe('SummonSheet in a combat: a summoning that waits for an answer', () => {
  const after = (over: Record<string, unknown> = {}) =>
    encounter({
      id: 'enc',
      revision: 2,
      reactionWait: create(ReactionWaitSchema, { titlePt: 'Esperando o mestre' }),
      combatants: [combatant({ id: 'sal', label: 'Sálvia', mine: true })],
      ...over,
    } as never);

  async function held(master = false, send?: ReturnType<typeof vi.fn>) {
    const api = new FakeCreaturesClient();
    api.options = summonAnswer([beastSpell()], [[3, 2, 2]]);
    api.catalog = [summary('monster:wolf', 'Lobo', { challengeRating: '1/4' })];
    const state = new CombatState();
    state.apply(after({ revision: 1, reactionWait: undefined }));
    const castSpell =
      send ??
      vi.fn(async () => {
        throw new CastHeld(after());
      });
    const close = vi.fn();
    const data: SummonSheetData = {
      campaignId: 'camp',
      characterId: 'char-1',
      spellKey: beastSpell().spellKey,
      combat: {
        encounterId: 'enc',
        casterId: 'sal',
        diceMode: DiceMode.APP,
        preference: DicePreference.APP,
        state,
        concentrating: '',
        master,
      },
    };
    TestBed.configureTestingModule({
      providers: [
        { provide: CreaturesClient, useValue: api },
        { provide: CombatClient, useValue: fakeCombatClient({ castSpell }) },
        { provide: MAT_DIALOG_DATA, useValue: data },
        { provide: MatDialogRef, useValue: { close } },
      ],
    });
    const fixture = TestBed.createComponent(SummonSheet);
    const settle = async () => {
      for (let i = 0; i < 5; i++) {
        fixture.detectChanges();
        await fixture.whenStable();
        await nextTurn();
      }
      fixture.detectChanges();
    };
    fixture.detectChanges();
    await settle();
    const el = fixture.nativeElement as HTMLElement;
    const buttons = () => Array.from(el.querySelectorAll<HTMLButtonElement>('button'));
    const button = (label: string) => buttons().find((b) => flat(b) === label);
    el.querySelectorAll<HTMLInputElement>('input[name=option]')[1].click();
    await settle();
    for (let i = 0; i < 2; i++) {
      el.querySelector<HTMLButtonElement>(
        'button[aria-label="Escolher Lobo"], button[aria-label="Mais Lobo"]',
      )!.click();
      await settle();
    }
    buttons()
      .find((b) => flat(b)?.includes('Conjurar Animais'))!
      .click();
    await settle();
    return { el, state, button, buttons, close, castSpell, settle };
  }

  it('keeps the creatures as a done step, the card, and "Fechar" outlined', async () => {
    const h = await held();
    expect(flat(h.el.querySelector('app-cast-done-parts'))).toContain('Criaturas 2 Lobos');
    expect(flat(h.el.querySelector('app-cast-wait'))).toContain('Esperando o mestre');
    expect(h.el.querySelector('input[name=option]')).toBeNull();
    expect(h.el.querySelector('[role="alert"]')).toBeNull();
    expect(h.buttons().some((b) => flat(b)?.includes('Conjurar'))).toBe(false);
    expect(h.button('Cancelar')).toBeUndefined();
    expect(h.button('Fechar')!.classList.contains('mat-mdc-outlined-button')).toBe(true);
    expect(h.castSpell).toHaveBeenCalledTimes(1);
  });

  it('says the answer came, and closes when the fight ends', async () => {
    const h = await held();
    h.state.apply(after({ revision: 3, reactionWait: undefined }));
    await h.settle();
    expect(flat(h.el)).toContain('A resposta veio');
    expect(h.button('Voltar à sua vez')!.classList.contains('mat-mdc-unelevated-button')).toBe(
      true,
    );
    h.state.apply(after({ revision: 4, status: EncounterStatus.ENDED }));
    await h.settle();
    expect(h.close).toHaveBeenCalled();
  });

  const lateSend = () =>
    vi
      .fn()
      .mockRejectedValueOnce(new ConnectError('gone', Code.Unavailable))
      .mockRejectedValueOnce(new CastHeld(after({ revision: 3, reactionWait: undefined })));
  const again = async (h: Awaited<ReturnType<typeof held>>) => {
    h.buttons()
      .find((b) => flat(b)?.includes('Conjurar Animais'))!
      .click();
    await h.settle();
  };

  it('says the answer came on a retry answered late', async () => {
    const h = await held(false, lateSend());
    await again(h);
    expect(h.castSpell).toHaveBeenCalledTimes(2);
    expect(flat(h.el)).toContain('A resposta veio');
    expect(h.button('Voltar à sua vez')!.classList.contains('mat-mdc-unelevated-button')).toBe(
      true,
    );
  });

  it('closes the master’s sheet on a retry answered late', async () => {
    const h = await held(true, lateSend());
    await again(h);
    expect(h.close).toHaveBeenCalled();
  });

  const spent = () =>
    after({
      combatants: [combatant({ id: 'sal', label: 'Sálvia', mine: true, actionUsed: true })],
    });

  async function sentTwice(first: unknown) {
    const send = vi.fn().mockRejectedValueOnce(first).mockRejectedValueOnce(new CastHeld(spent()));
    const h = await held(false, send);
    h.state.apply(spent());
    await h.settle();
    await again(h);
    expect(send).toHaveBeenCalledTimes(2);
    return h;
  }

  it('reads what was used from before the first request, past a read that showed it spent', async () => {
    const h = await sentTwice(new ConnectError('gone', Code.Unavailable));
    expect(flat(h.el)).toContain('A resposta veio');
  });

  it('compares with the fresh copy after a refusal, which stored nothing', async () => {
    const h = await sentTwice(new ConnectError('no', Code.FailedPrecondition));
    expect(flat(h.el.querySelector('app-cast-wait'))).toContain('Esperando o mestre');
    expect(flat(h.el)).not.toContain('A resposta veio');
  });

  it('closes the master’s sheet when the wait ends', async () => {
    const h = await held(true);
    expect(h.close).not.toHaveBeenCalled();
    h.state.apply(after({ revision: 3, reactionWait: undefined }));
    await h.settle();
    expect(h.close).toHaveBeenCalled();
  });
});
