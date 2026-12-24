import { TestBed } from '@angular/core/testing';
import { MatDialog } from '@angular/material/dialog';

import { DiceMode } from '../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import {
  CastEffect,
  OutsideCastEnd,
  OutsideCastStatus,
} from '../../../../gen/meurpg/play/v1/casting_pb';
import { CastingClient } from '../../../core/casting/casting-client';
import { FakeCastingClient, outsideCast } from '../../../core/casting/casting-testing';
import { RosterClient } from '../../../core/maps/roster-client';
import { CastingPanel } from './casting-panel';
import { MasterRule } from '../../../../gen/meurpg/play/v1/rule_warning_pb';
import { nextTurn } from '../../../../test-settle';

const plain = (s: string | null | undefined) => (s ?? '').replace(/\s+/g, ' ').trim();

describe('CastingPanel (MR-048)', () => {
  async function setup(
    master: boolean,
    build: (api: FakeCastingClient) => void,
    diceMode = DiceMode.APP,
  ) {
    const api = new FakeCastingClient();
    build(api);
    TestBed.configureTestingModule({
      providers: [
        { provide: CastingClient, useValue: api },
        { provide: RosterClient, useValue: { list: () => Promise.resolve([]) } },
      ],
    });
    const fixture = TestBed.createComponent(CastingPanel);
    fixture.componentRef.setInput('campaignId', 'c');
    fixture.componentRef.setInput('master', master);
    fixture.componentRef.setInput('characterId', master ? '' : 'ilaria');
    fixture.componentRef.setInput('characterName', 'Ilaria');
    fixture.componentRef.setInput('diceMode', diceMode);
    const el = fixture.nativeElement as HTMLElement;
    const waiting: number[] = [];
    fixture.componentInstance.castsWaiting.subscribe((n) => waiting.push(n));
    const settle = async () => {
      for (let i = 0; i < 4; i++) {
        await fixture.whenStable();
        await nextTurn();
        fixture.detectChanges();
      }
    };
    fixture.detectChanges();
    await settle();
    const press = async (text: string) => {
      const b = Array.from(el.querySelectorAll('button')).find((x) =>
        plain(x.textContent).includes(text),
      );
      expect(b, text).toBeTruthy();
      b!.click();
      await settle();
    };
    return { el, api, fixture, settle, press, waiting };
  }

  const casting = outsideCast({
    id: 'long',
    spellNamePt: 'Oração de Cura',
    status: OutsideCastStatus.CASTING,
    castingMinutes: 10,
    concentrating: true,
  });

  it('a player waits for the master and may stop the casting', async () => {
    const { el, api, press } = await setup(false, (a) => (a.active = [casting]));
    expect(plain(el.textContent)).toContain('Conjurando');
    expect(plain(el.textContent)).toContain('Esperando o mestre concluir');
    expect(plain(el.textContent)).not.toContain('Concluir conjuração');
    await press('Parar a conjuração');
    expect(api.stopped).toEqual(['long']);
  });

  it('tells the page how many casts wait, for the count on "Grupo"', async () => {
    const { waiting } = await setup(true, (a) => (a.active = [casting]));
    expect(waiting.at(-1)).toBe(1);
  });

  it('the master completes the cast, with the dice in the app', async () => {
    const { el, api, press } = await setup(true, (a) => (a.active = [casting]));
    expect(plain(el.textContent)).toContain('Conjurar como NPC');
    await press('Concluir');
    expect(api.finished).toHaveLength(1);
    expect(api.finished[0]).toMatchObject({ castId: 'long', dice: { inApp: true } });
  });

  it("the master's queue card reads as the board draws it: the title, the line, and the note that there is no clock", async () => {
    const ritual = outsideCast({
      id: 'r',
      spellNamePt: 'Alarme',
      casterName: 'Pensantus',
      status: OutsideCastStatus.CASTING,
      ritual: true,
      castingMinutes: 11,
    });
    const { el } = await setup(true, (a) => (a.active = [ritual]));
    expect(plain(el.querySelector('.wait__text b')?.textContent)).toBe(
      'Pensantus conjura Alarme como ritual.',
    );
    expect(plain(el.querySelector('.wait__text')?.textContent)).toBe(
      'Pensantus conjura Alarme como ritual. 11 minutos. Um ritual não gasta espaço de magia.',
    );
    expect(plain(el.querySelector('[role="note"] p')?.textContent)).toBe(
      'Fora do combate não há relógio: a conjuração termina quando você confirma que o tempo passou.',
    );
  });

  it('a player reads one line under "Magias" and has one outlined way to cast outside a combat (C6-09)', async () => {
    const { el } = await setup(false, () => undefined);
    expect(plain(el.querySelector('.casting__status')?.textContent)).toBe(
      'Nada sendo conjurado agora. Concentração: nenhuma.',
    );
    const cast = el.querySelector('button.casting__cast');
    expect(plain(cast?.textContent)).toContain('Conjurar fora do combate');
    expect(el.querySelector('button.mdc-button--unelevated')).toBeNull();
  });

  it('says the cast going on and the concentration held in that line', async () => {
    const holding = outsideCast({
      id: 'b',
      spellNamePt: 'Bênção',
      status: OutsideCastStatus.ACTIVE,
      concentrating: true,
    });
    const { el } = await setup(false, (a) => (a.active = [casting, holding]));
    expect(plain(el.querySelector('.casting__status')?.textContent)).toBe(
      'Conjurando Oração de Cura. Concentração: Bênção.',
    );
  });

  it('the master has no player line and no "Conjurar fora do combate"', async () => {
    const { el } = await setup(true, () => undefined);
    expect(el.querySelector('.casting__status')).toBeNull();
    expect(el.querySelector('.casting__cast')).toBeNull();
  });

  it('the player has no queue note: they only wait for the master', async () => {
    const { el } = await setup(false, (a) => (a.active = [casting]));
    expect(el.querySelector('[role="note"]')).toBeNull();
  });

  it('with physical dice the master types the sum, and it goes along', async () => {
    const { el, api, press, settle } = await setup(
      true,
      (a) => (a.active = [casting]),
      DiceMode.PHYSICAL,
    );
    const field = el.querySelector<HTMLInputElement>('.cast__sum input')!;
    field.value = '9';
    field.dispatchEvent(new Event('input'));
    await settle();
    await press('Concluir');
    expect(api.finished[0].dice).toEqual({ typedSum: 9 });
  });

  it('lists the spells that last with their duration in game time and the note, never a clock', async () => {
    const bless = outsideCast({ lasts: true, durationSeconds: 60, concentrating: true });
    const mage = outsideCast({
      id: 'armor',
      spellNamePt: 'Armadura Arcana',
      casterName: 'Pensantus',
      casterId: 'pensantus',
      lasts: true,
      durationSeconds: 8 * 3600,
    });
    const { el } = await setup(true, (a) => (a.active = [bless, mage]));
    const text = plain(el.textContent);
    expect(text).toContain('Magias ativas');
    expect(text).toContain('concentração · até 1 minuto');
    expect(text).toContain('dura 8 horas');
    expect(text).toContain('descanso longo do mestre');
    expect(text).not.toMatch(/\d{1,2}:\d{2}/);
  });

  it('asks before ending a spell and ends it only when confirmed', async () => {
    const bless = outsideCast({ lasts: true, durationSeconds: 60, concentrating: true });
    const { api, press, settle } = await setup(false, (a) => (a.active = [bless]));
    await press('Encerrar');
    const dialog = document.querySelector('app-cast-confirm-sheet');
    expect(plain(dialog?.textContent)).toContain('Encerrar Bênção de Ilaria?');
    expect(api.ended).toEqual([]);
    (
      Array.from(dialog!.querySelectorAll('button')).find((b) =>
        b.textContent?.includes('Cancelar'),
      ) as HTMLElement
    ).click();
    await settle();
    expect(api.ended).toEqual([]);
    await press('Encerrar');
    const again = document.querySelector('app-cast-confirm-sheet')!;
    (
      Array.from(again.querySelectorAll('button')).find(
        (b) => plain(b.textContent) === 'Encerrar',
      ) as HTMLElement
    ).click();
    await settle();
    expect(api.ended).toEqual(['cast-1']);
    TestBed.inject(MatDialog).closeAll();
  });

  it('reads the log, and a failed cast says it spent nothing', async () => {
    const failed = outsideCast({
      id: 'f',
      spellNamePt: 'Oração de Cura',
      status: OutsideCastStatus.FAILED,
      endReason: OutsideCastEnd.INTERRUPTED,
    });
    const { el } = await setup(false, (a) => (a.log = [failed]));
    expect(plain(el.querySelector('.casting__log')?.textContent)).toContain('espaço não foi gasto');
  });

  it('says nothing was cast when the log is empty', async () => {
    const { el } = await setup(false, () => undefined);
    expect(plain(el.textContent)).toContain('Nada foi conjurado nesta sessão ainda.');
  });

  const past = (el: HTMLElement) =>
    Array.from(el.querySelectorAll('app-rules-past-line'), (l) => plain(l.textContent));
  const cast = (extra: Parameters<typeof outsideCast>[0]) =>
    outsideCast({ id: 'r', casterName: 'Brisa', spellNamePt: 'Perdição', ...extra });

  it('the master reads the rules a cast went past, and who else does', async () => {
    const { el, press } = await setup(true, (a) => {
      a.log = [
        cast({ rulesPassed: [MasterRule.SPELL_RANGE] }),
        cast({ id: 'n', casterIsNpc: true, rulesPassed: [MasterRule.TARGET_COUNT] }),
        cast({ id: 'none' }),
      ];
    });
    await press('O que foi conjurado nesta sessão');
    expect(past(el)).toEqual([
      'gavel O mestre seguiu mesmo assim: fora do alcance da magia visibilityVocê e o dono de Brisa veem',
      'gavel O mestre seguiu mesmo assim: alvos demais para este espaço visibility_offSó você vê',
    ]);
  });

  it("the caster's player reads it, and a cast with none has no line", async () => {
    const { el } = await setup(false, (a) => {
      a.log = [cast({ rulesPassed: [MasterRule.SPELL_RANGE] }), cast({ id: 'none' })];
    });
    expect(past(el)).toEqual([
      'gavel O mestre seguiu mesmo assim: fora do alcance da magia visibilitySó você e o mestre veem',
    ]);
  });

  // Mending on a creature (#874): the cast being made carries its dice, and the log says what was recovered.
  it('asks the master for the sum by the dice of the cast, and sends it', async () => {
    const mending = outsideCast({
      id: 'mend',
      spellKey: 'spell:mending',
      spellNamePt: 'Consertar',
      status: OutsideCastStatus.CASTING,
      castingMinutes: 1,
      diceCount: 2,
      diceSides: 6,
    });
    const { el, api, press, settle } = await setup(
      true,
      (a) => (a.active = [mending]),
      DiceMode.PHYSICAL,
    );
    expect(plain(el.querySelector('.cast__sum')?.textContent)).toContain('2d6');
    const field = el.querySelector<HTMLInputElement>('.cast__sum input')!;
    field.value = '9';
    field.dispatchEvent(new Event('input'));
    await settle();
    await press('Concluir');
    expect(api.finished[0].dice).toEqual({ typedSum: 9 });
  });

  it('reads the casts again after a refused finish, so it asks for the dice of now', async () => {
    const mendingNow = (diceCount: number, diceSides: number) =>
      outsideCast({ ...casting, diceCount, diceSides });
    const { el, api, press } = await setup(
      true,
      (a) => (a.active = [mendingNow(2, 6)]),
      DiceMode.PHYSICAL,
    );
    api.failWith = new Error('refused');
    api.active = [mendingNow(3, 4)];
    await press('Concluir');
    expect(plain(el.textContent)).toContain('Soma dos dados de 3d4');
    expect(el.querySelector('[role="alert"]')).not.toBeNull();
  });

  const mended = (amount: number) =>
    outsideCast({
      spellKey: 'spell:mending',
      spellNamePt: 'Consertar',
      status: OutsideCastStatus.ENDED,
      targets: [{ name: 'Relógio', effect: CastEffect.HEAL, amount }],
    });

  it.each([
    ['master', true],
    ['owner', false],
  ])('says in the log how much the creature recovered, to the %s', async (_, master) => {
    const { el, press } = await setup(master, (a) => (a.log = [mended(9)]));
    if (master) {
      await press('O que foi conjurado nesta sessão');
    }
    expect(plain(el.querySelector('.casting__log')?.textContent)).toContain(
      'Relógio recuperou 9 PV.',
    );
  });
});
