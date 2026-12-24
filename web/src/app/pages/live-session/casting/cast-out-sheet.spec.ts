import { create } from '@bufbuild/protobuf';
import { TestBed } from '@angular/core/testing';
import { MatBottomSheet } from '@angular/material/bottom-sheet';
import { MAT_DIALOG_DATA, MatDialog, MatDialogRef } from '@angular/material/dialog';
import { Code, ConnectError } from '@connectrpc/connect';

import { DiceMode, DicePreference } from '../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import {
  CastingDiceSchema,
  CastingEffectKind,
  CastingGrantSchema,
  CastingReachSchema,
  CastingTargetSchema,
  GetCastOptionsResponseSchema,
  OutsideCastStatus,
} from '../../../../gen/meurpg/play/v1/casting_pb';
import {
  EncounterBlockedReason,
  EncounterBlockedSchema,
} from '../../../../gen/meurpg/play/v1/combat_pb';
import { SlotChoiceSchema } from '../../../../gen/meurpg/rules/v1/rules_pb';
import { CastingClient } from '../../../core/casting/casting-client';
import {
  FakeCastingClient,
  castingSpell,
  castingTarget,
  outsideCast,
} from '../../../core/casting/casting-testing';
import { CastOutSheet, openCastOut, type CastOutData } from './cast-out-sheet';
import { nextTurn } from '../../../../test-settle';
import { answerWarnings, warningError } from '../../../shared/rule-warning/rule-warning-testing';
import { MasterRule } from '../../../../gen/meurpg/play/v1/rule_warning_pb';

const plain = (s: string | null | undefined) => (s ?? '').replace(/\s+/g, ' ').trim();

describe('CastOutSheet (MR-048)', () => {
  async function setup(build: (api: FakeCastingClient) => void, data: Partial<CastOutData> = {}) {
    const api = new FakeCastingClient();
    build(api);
    const close = vi.fn();
    TestBed.configureTestingModule({
      providers: [
        { provide: CastingClient, useValue: api },
        { provide: MatDialogRef, useValue: { close } },
        {
          provide: MAT_DIALOG_DATA,
          useValue: {
            campaignId: 'c',
            casterId: 'ilaria',
            casterName: 'Ilaria',
            master: false,
            diceMode: DiceMode.APP,
            preference: DicePreference.APP,
            ...data,
          } satisfies CastOutData,
        },
      ],
    });
    const fixture = TestBed.createComponent(CastOutSheet);
    const el = fixture.nativeElement as HTMLElement;
    const settle = async () => {
      for (let i = 0; i < 4; i++) {
        await fixture.whenStable();
        await nextTurn();
        fixture.detectChanges();
      }
    };
    fixture.detectChanges();
    await settle();
    const click = async (selector: string, text?: string) => {
      const all = Array.from(el.querySelectorAll<HTMLElement>(selector));
      const target = text ? all.find((e) => plain(e.textContent).includes(text)) : all[0];
      expect(target, `${selector} ${text ?? ''}`).toBeTruthy();
      target!.click();
      await settle();
    };
    return { el, api, close, settle, click };
  }

  const cure = castingSpell('spell:cure-wounds', 'Curar Ferimentos', 1, {
    effect: CastingEffectKind.HEAL,
    rollsDice: true,
    rollDice: '1d8',
    maxTargets: 1,
    rangeKind: 'touch',
    reach: [
      create(CastingReachSchema, { characterId: 'toren', inRange: true }),
      create(CastingReachSchema, {
        characterId: 'brisa',
        inRange: false,
        reasonPt: 'Fora do alcance do toque (1,5 m).',
      }),
    ],
  });
  const alarm = castingSpell('spell:alarm', 'Alarme', 1, {
    ritualAllowed: true,
    ritualMinutes: 11,
    castingMinutes: 1,
    castingTimePt: '1 minuto',
    effect: CastingEffectKind.NARRATED,
  });
  const people = [
    castingTarget('toren', 'Toren'),
    castingTarget('brisa', 'Brisa'),
    castingTarget('ilaria', 'Ilaria'),
  ];

  function withSpells(...spells: ReturnType<typeof castingSpell>[]) {
    return (api: FakeCastingClient) => {
      api.options_ = create(GetCastOptionsResponseSchema, { spells, targets: people });
    };
  }

  it('lists the spells and, once one is picked, asks for a slot and one target as a radio group', async () => {
    const { el, click } = await setup(withSpells(cure, alarm));
    expect(plain(el.querySelector('.cap')?.textContent)).toBe('Magia');
    await click('label.row', 'Curar Ferimentos');
    expect(plain(el.querySelector('.frame__title')?.textContent)).toBe('Curar Ferimentos');
    expect(el.querySelectorAll('input[type="radio"]').length).toBeGreaterThan(1);
    expect(plain(el.textContent)).toContain('Quem você toca (uma criatura, até 1,5 m)');
  });

  it('says a character in armor it is not proficient with casts nothing, and lists no spell', async () => {
    const { el } = await setup((api) => {
      api.options_ = create(GetCastOptionsResponseSchema, {
        spells: [cure],
        targets: people,
        armorNotProficient: true,
      });
    });
    expect(plain(el.textContent)).toContain('sem proficiência não se conjura');
    expect(el.querySelectorAll('label.row')).toHaveLength(0);
  });

  it('disables a target out of reach and says why', async () => {
    const { el, click } = await setup(withSpells(cure));
    await click('label.row', 'Curar Ferimentos');
    const brisa = Array.from(el.querySelectorAll('label.row')).find((r) =>
      r.textContent?.includes('Brisa'),
    );
    expect(brisa?.classList.contains('row--off')).toBe(true);
    expect(plain(brisa?.textContent)).toContain('Fora do alcance do toque');
  });

  describe('the target cards for the master', () => {
    const card = (el: HTMLElement, name: string) =>
      Array.from(el.querySelectorAll('label.row')).find((r) => r.textContent?.includes(name))!;
    const described = (el: HTMLElement, n: Element) =>
      el.querySelector(`[id="${n.getAttribute('aria-describedby')}"]`);
    const gavels = (el: HTMLElement) =>
      Array.from(el.querySelectorAll('mat-icon')).filter((i) => plain(i.textContent) === 'gavel');

    it('keeps a target out of reach pickable, with the gavel, its reason and the sentence', async () => {
      const { el, click } = await setup(withSpells(cure), { master: true });
      await click('label.row', 'Curar Ferimentos');
      const input = card(el, 'Brisa').querySelector('input')!;
      expect(input.disabled).toBe(false);
      expect(plain(described(el, input)?.textContent)).toBe(
        'gavelFora do alcance do toque (1,5 m).',
      );
      const group = input.closest('[role="radiogroup"]')!;
      expect(plain(described(el, group)?.textContent)).toContain('Fora da regra:');
    });

    it('draws no gavel and no sentence while every target is in reach', async () => {
      const reachable = castingSpell('spell:cure-wounds', 'Curar Ferimentos', 1, {
        effect: CastingEffectKind.HEAL,
        maxTargets: 1,
        rangeKind: 'touch',
        reach: [create(CastingReachSchema, { characterId: 'brisa', inRange: true })],
      });
      const { el, click } = await setup(withSpells(reachable), { master: true });
      await click('label.row', 'Curar Ferimentos');
      expect(card(el, 'Brisa').querySelector('input')!.disabled).toBe(false);
      expect(gavels(el)).toEqual([]);
      expect(plain(el.textContent)).not.toContain('Fora da regra');
    });

    it("leaves a player's target off, with no gavel and no sentence", async () => {
      const { el, click } = await setup(withSpells(cure));
      await click('label.row', 'Curar Ferimentos');
      expect(card(el, 'Brisa').querySelector('input')!.disabled).toBe(true);
      expect(plain(card(el, 'Brisa').textContent)).toContain('blockFora do alcance do toque');
      expect(gavels(el)).toEqual([]);
      expect(plain(el.textContent)).not.toContain('Fora da regra');
    });
  });

  it('says the count past the slot at the foot, over the buttons, once', async () => {
    const longer = castingSpell('spell:longstrider', 'Passos Longos', 1, {
      maxTargets: 1,
      targetsPerLevel: 1,
      rangeKind: 'touch',
      reach: ['brisa', 'toren'].map((characterId) =>
        create(CastingReachSchema, { characterId, inRange: true }),
      ),
    });
    const { el, click } = await setup(withSpells(longer), { master: true });
    await click('label.row', 'Passos Longos');
    await click('label.row', '1º nível');
    await click('label.row', 'Brisa');
    await click('label.row', 'Toren');
    const lines = [...el.querySelectorAll('app-over-limit')];
    expect(lines).toHaveLength(1);
    expect(lines[0].closest('[foot]')).not.toBeNull();
    expect(plain(lines[0].textContent)).toContain('Alvos demais para este espaço: no máximo 1');
    const group = el.querySelector('app-choice-cards [role="group"]')!;
    expect(group.getAttribute('aria-describedby')).toContain(lines[0].id);
  });

  it('casts with the slot and the target under one key, and shows what it did', async () => {
    const { el, api, click } = await setup(withSpells(cure), {});
    api.cast_ = outsideCast({
      spellNamePt: 'Curar Ferimentos',
      status: OutsideCastStatus.ENDED,
      targets: [{ characterId: 'toren', name: 'Toren', effect: 2, amount: 9 }],
    });
    await click('label.row', 'Curar Ferimentos');
    await click('label.row', '1º nível');
    await click('label.row', 'Toren');
    expect(plain(el.querySelector('.missing')?.textContent ?? '')).toBe('');
    await click('.roll-picker, button', 'Conjurar e rolar no app');
    expect(api.casts).toHaveLength(1);
    const { req, key } = api.casts[0];
    expect(req).toMatchObject({
      spellKey: 'spell:cure-wounds',
      asRitual: false,
      slot: { level: 1, pact: false },
      targetIds: ['toren'],
      dice: { inApp: true },
    });
    expect(key).toBeTruthy();
    expect(plain(el.textContent)).toContain('Toren recuperou 9 PV.');
  });

  it('asks whether a chosen target is beyond reach where the distance is unknown, and sends the mark (#1475)', async () => {
    const { el, api, click } = await setup(withSpells(cure), {});
    api.cast_ = outsideCast({ spellNamePt: 'Curar Ferimentos', status: OutsideCastStatus.ENDED });
    await click('label.row', 'Curar Ferimentos');
    await click('label.row', '1º nível');
    expect(el.querySelector('[aria-label^="Distância de"]')).toBeNull();
    await click('label.row', 'Toren');
    const group = el.querySelector('[role="radiogroup"][aria-label="Distância de Toren"]');
    expect(group, 'the mark of Toren').toBeTruthy();
    expect(plain(group?.textContent)).toMatch(/Ao alcance.*A mais de 1,5 m/);
    await click('[aria-label="Distância de Toren"] [role="radio"]', 'A mais de 1,5 m');
    await click('.roll-picker, button', 'Conjurar e rolar no app');
    expect(api.casts[0].req).toMatchObject({ targetIds: ['toren'], beyondIds: ['toren'] });
  });

  it('sends no mark for a target left "ao alcance"', async () => {
    const { api, click } = await setup(withSpells(cure), {});
    api.cast_ = outsideCast({ spellNamePt: 'Curar Ferimentos', status: OutsideCastStatus.ENDED });
    await click('label.row', 'Curar Ferimentos');
    await click('label.row', '1º nível');
    await click('label.row', 'Toren');
    await click('.roll-picker, button', 'Conjurar e rolar no app');
    expect(api.casts[0].req.beyondIds).toBeUndefined();
  });

  it('asks no mark for a spell attack, which the mark never holds back (#1475)', async () => {
    const bolt = castingSpell('spell:guiding-bolt', 'Raio Guia', 1, {
      maxTargets: 1,
      rangeKind: 'ranged',
      rangeFt: 120,
      attackRoll: true,
      reach: [create(CastingReachSchema, { characterId: 'toren', inRange: true })],
    });
    const { el, click } = await setup(withSpells(bolt), {});
    await click('label.row', 'Raio Guia');
    await click('label.row', '1º nível');
    await click('label.row', 'Toren');
    expect(el.querySelector('[aria-label^="Distância de"]')).toBeNull();
  });

  it('draws nothing under the targets when no row gets the mark (#1475)', async () => {
    const bolt = castingSpell('spell:guiding-bolt', 'Raio Guia', 1, {
      maxTargets: 1,
      rangeKind: 'ranged',
      rangeFt: 120,
      attackRoll: true,
      reach: [create(CastingReachSchema, { characterId: 'toren', inRange: true })],
    });
    const { el, click } = await setup(withSpells(bolt), {});
    await click('label.row', 'Raio Guia');
    await click('label.row', '1º nível');
    await click('label.row', 'Toren');
    expect(el.querySelector('app-reach-marks')).toBeNull();
  });

  it("draws the mark in the target's row, under the chosen target (#1475)", async () => {
    const { el, click } = await setup(withSpells(cure), {});
    await click('label.row', 'Curar Ferimentos');
    await click('label.row', '1º nível');
    await click('label.row', 'Toren');
    const group = el.querySelector('[aria-label="Distância de Toren"]')!;
    const prev = group.closest('app-reach-marks')!.previousElementSibling;
    expect(plain(prev?.textContent)).toContain('Toren');
  });

  it('a summoning spell (Convocar Familiar) asks for no target and hands over to the creature sheet', async () => {
    const familiar = castingSpell('spell:find-familiar', 'Convocar Familiar', 1, {
      summons: true,
      effect: CastingEffectKind.SUMMON,
      ritualAllowed: true,
      ritualMinutes: 70,
      castingMinutes: 60,
      castingTimePt: '1 hora',
      maxTargets: 1,
      rangeKind: 'ranged',
      rangeFt: 10,
    });
    const { el, api, click } = await setup(withSpells(familiar));
    await click('label.row', 'Convocar Familiar');
    const text = plain(el.textContent);
    expect(text).toContain('não tem alvo');
    expect(text).not.toContain('Quem recebe');
    expect(el.querySelector('input[type="radio"][name]')).toBeNull();
    expect(plain(el.querySelector('button.cast')?.textContent)).toBe('Escolher a criatura');
    expect(api.casts).toHaveLength(0);
  });

  it('casts a ritual with no slot, 10 minutes more', async () => {
    const { el, api, click } = await setup(withSpells(alarm));
    await click('label.row', 'Alarme');
    expect(plain(el.textContent)).toContain('Como ritual');
    await click('label.row', 'Como ritual');
    expect(plain(el.textContent)).toContain('1 minuto + 10 = 11 minutos');
    expect(el.querySelector('app-slot-picker')).toBeNull();
    await click('button.cast');
    expect(api.casts[0].req).toMatchObject({ asRitual: true, slot: null });
  });

  it('a spell that is only a ritual for this caster says so, with its time, and spends no slot', async () => {
    const book = castingSpell('spell:alarm', 'Alarme', 1, {
      canCast: false,
      ritualAllowed: true,
      ritualMinutes: 11,
      castingMinutes: 1,
      castingTimePt: '1 minuto',
      slots: [],
    });
    const { el, api, click } = await setup(withSpells(book));
    await click('label.row', 'Alarme');
    const way = plain(el.querySelector('app-choice-cards:nth-of-type(1)')?.textContent);
    expect(way).toContain('Como ritual');
    expect(plain(el.textContent)).toContain('1 minuto + 10 = 11 minutos');
    expect(el.querySelector('app-slot-picker')).toBeNull();
    await click('button.cast');
    expect(api.casts[0].req).toMatchObject({ asRitual: true, slot: null });
  });

  describe('the dice of a cast above the spell’s level, typed from physical dice', () => {
    const diceByLevel = [1, 2, 3].map((level) =>
      create(CastingDiceSchema, { level, dice: `${level}d8` }),
    );
    const upcast = (extra: Record<string, unknown> = {}) =>
      castingSpell('spell:cure-wounds', 'Curar Ferimentos', 1, {
        effect: CastingEffectKind.HEAL,
        rollsDice: true,
        rollDice: '1d8',
        diceByLevel,
        maxTargets: 1,
        slots: [1, 3].map((level) => create(SlotChoiceSchema, { level, free: 1 })),
        ...extra,
      });
    const physical = { diceMode: DiceMode.PHYSICAL, preference: DicePreference.PHYSICAL };

    it('reads 1d8 at the 1st-level slot and 3d8 once the 3rd-level slot is picked, with the sum between the count and the highest face', async () => {
      const { el, click } = await setup(withSpells(upcast()), physical);
      await click('label.row', 'Curar Ferimentos');
      await click('label.row', '1º nível');
      expect(plain(el.textContent)).toContain('Role 1d8 para Curar Ferimentos: some os dados');
      expect(plain(el.textContent)).toContain('Digite a soma dos dados, de 1 a 8.');
      await click('label.row', '3º nível');
      expect(plain(el.textContent)).toContain('Role 3d8 para Curar Ferimentos: some os dados');
      expect(plain(el.textContent)).toContain('Digite a soma dos dados, de 3 a 24.');
      expect(plain(el.textContent)).not.toContain('1d8');
    });

    it('sends the sum typed for the dice of the slot’s level', async () => {
      const { el, api, click, settle } = await setup(withSpells(upcast()), physical);
      await click('label.row', 'Curar Ferimentos');
      await click('label.row', '3º nível');
      await click('label.row', 'Toren');
      const field = el.querySelector<HTMLInputElement>('input.type__field');
      expect(field).toBeTruthy();
      field!.value = '20';
      field!.dispatchEvent(new Event('input'));
      await settle();
      await click('button', 'Confirmar');
      expect(api.casts[0].req).toMatchObject({ slot: { level: 3 }, dice: { typedSum: 20 } });
    });

    it('falls back to the spell’s own dice when the options list none for the level', async () => {
      const { el, click } = await setup(withSpells(upcast({ diceByLevel: [] })), physical);
      await click('label.row', 'Curar Ferimentos');
      await click('label.row', '3º nível');
      expect(plain(el.textContent)).toContain('Role 1d8 para Curar Ferimentos');
    });

    it('takes the dice of the level a grant casts at', async () => {
      const raised = create(CastingGrantSchema, {
        sourceKey: 'feat:graca@mesa',
        sourceNamePt: 'Graça de teste',
        atWill: true,
        ready: true,
        ability: 'cha',
        castLevel: 3,
      });
      const { el, click } = await setup(
        withSpells(upcast({ canCast: false, slots: [], grants: [raised] })),
        physical,
      );
      await click('label.row', 'Curar Ferimentos');
      expect(plain(el.textContent)).toContain('Role 3d8 para Curar Ferimentos: some os dados');
      expect(plain(el.textContent)).toContain('Digite a soma dos dados, de 3 a 24.');
    });
  });

  describe('a spell a granted effect gives', () => {
    const grant = (extra: Record<string, unknown> = {}) =>
      create(CastingGrantSchema, {
        sourceKey: 'feat:graca@mesa',
        sourceNamePt: 'Graça de teste',
        atWill: true,
        ready: true,
        ability: 'cha',
        attackBonus: 6,
        saveDc: 14,
        ...extra,
      });
    const bless = (grants: ReturnType<typeof grant>[], extra: Record<string, unknown> = {}) =>
      castingSpell('spell:bless', 'Bênção', 1, { grants, maxTargets: 3, ...extra });

    it('casts it through the grant with no slot, naming the grant and showing its numbers', async () => {
      const { el, api, click } = await setup(
        withSpells(bless([grant()], { canCast: false, slots: [] })),
      );
      await click('label.row', 'Bênção');
      expect(el.querySelector('app-slot-picker')).toBeNull();
      expect(plain(el.textContent)).toContain('Carisma · CD 14 · ataque +6');
      await click('label.row', 'Toren');
      await click('button.cast');
      expect(api.casts[0].req).toMatchObject({
        grantedBy: 'feat:graca@mesa',
        asRitual: false,
        slot: null,
      });
    });

    it('takes the targets of the level the grant casts at, and of the slot’s when a slot is used', async () => {
      const raised = grant({ castLevel: 2, alsoWithSlot: true });
      const { el, click } = await setup(
        withSpells(
          bless([raised], {
            canCast: false,
            targetsPerLevel: 3,
            slots: [create(SlotChoiceSchema, { level: 1, free: 1 })],
            effect: CastingEffectKind.MAX_HIT_POINTS,
          }),
        ),
      );
      await click('label.row', 'Bênção');
      expect(plain(el.textContent)).toContain('até 6 criaturas');
      await click('label.row', 'com espaço de magia');
      await click('app-slot-picker label.row');
      expect(plain(el.textContent)).toContain('até 3 criaturas');
    });

    it('offers the class way and each grant, with the uses left, and sends the one picked', async () => {
      const limited = grant({ atWill: false, resource: 'usos', usesLeft: 1 });
      const { el, api, click } = await setup(withSpells(bless([limited])));
      await click('label.row', 'Bênção');
      expect(plain(el.textContent)).toContain('Com espaço de magia');
      expect(plain(el.textContent)).toContain('Graça de teste');
      expect(plain(el.textContent)).toContain('1 uso restante');
      await click('label.row', 'Graça de teste');
      expect(el.querySelector('app-slot-picker')).toBeNull();
      await click('label.row', 'Toren');
      await click('button.cast');
      expect(api.casts[0].req).toMatchObject({ grantedBy: 'feat:graca@mesa', slot: null });
    });

    it('turns a grant with no use left off, and the spell stays castable by the class', async () => {
      const spent = grant({ atWill: false, resource: 'usos', usesLeft: 0, ready: false });
      const { el, click } = await setup(withSpells(bless([spent])));
      await click('label.row', 'Bênção');
      const row = Array.from(el.querySelectorAll('label.row')).find((r) =>
        r.textContent?.includes('Graça de teste'),
      );
      expect(row?.classList.contains('row--off')).toBe(true);
      expect(plain(row?.textContent)).toContain('Sem usos restantes');
    });

    it('casts through a grant with a slot only when the grant allows one, spending no use', async () => {
      const both = grant({
        alsoWithSlot: true,
        atWill: false,
        resource: 'usos',
        usesLeft: 0,
        ready: false,
      });
      const { el, api, click } = await setup(
        withSpells(
          bless([both], {
            canCast: false,
            slots: [create(SlotChoiceSchema, { level: 1, free: 1 })],
          }),
        ),
      );
      await click('label.row', 'Bênção');
      await click('label.row', 'com espaço de magia');
      expect(el.querySelector('app-slot-picker')).not.toBeNull();
      await click('app-slot-picker label.row');
      await click('label.row', 'Toren');
      await click('button.cast');
      expect(api.casts[0].req).toMatchObject({
        grantedBy: 'feat:graca@mesa',
        slot: { level: 1, pact: false },
      });
    });

    it('casts a ritual-only grant as a ritual', async () => {
      const ritual = grant({ ritualOnly: true });
      const { el, api, click } = await setup(
        withSpells(
          castingSpell('spell:alarm', 'Alarme', 1, {
            canCast: false,
            slots: [],
            grants: [ritual],
            ritualMinutes: 11,
            castingMinutes: 1,
          }),
        ),
      );
      await click('label.row', 'Alarme');
      await click('button.cast');
      expect(api.casts[0].req).toMatchObject({
        grantedBy: 'feat:graca@mesa',
        asRitual: true,
        slot: null,
      });
      expect(el.querySelector('app-slot-picker')).toBeNull();
    });

    it('lists a spell that has only an at-will grant as castable', async () => {
      const { el } = await setup(withSpells(bless([grant()], { canCast: false, slots: [] })));
      const row = el.querySelector('label.row');
      expect(row?.classList.contains('row--off')).toBe(false);
    });
  });

  it('asks before a concentration ends another one, and casts nothing if cancelled', async () => {
    const bless = castingSpell('spell:bless', 'Bênção', 1, {
      lasts: true,
      durationSeconds: 60,
      maxTargets: 3,
      targetsPerLevel: 1,
    });
    bless.spell!.concentration = true;
    const { api, click, settle } = await setup((a) => {
      withSpells(bless)(a);
      a.options_.concentrating = outsideCast({ spellNamePt: 'Escudo da Fé', concentrating: true });
    });
    await click('label.row', 'Bênção');
    await click('label.row', '1º nível');
    await click('label.row', 'Toren');
    await click('button.cast');
    const dialog = document.querySelector('app-cast-confirm-sheet');
    expect(plain(dialog?.textContent)).toContain('Isso encerra Escudo da Fé');
    expect(api.casts).toHaveLength(0);
    (
      Array.from(dialog!.querySelectorAll('button')).find((b) =>
        b.textContent?.includes('Cancelar'),
      ) as HTMLElement
    ).click();
    await settle();
    expect(api.casts).toHaveLength(0);
  });

  it('says a refusal in words and keeps the sheet open', async () => {
    const { el, api, click } = await setup(withSpells(alarm));
    api.failWith = new ConnectError('boom', Code.Internal);
    await click('label.row', 'Alarme');
    await click('label.row', '1º nível');
    await click('button.cast');
    const alert = plain(el.querySelector('[role="alert"]')?.textContent);
    expect(alert).not.toBe('');
    expect(alert).not.toContain('boom');
  });

  it('a master picks who casts before anything else', async () => {
    const { el, api, click } = await setup(withSpells(alarm), {
      master: true,
      casterId: '',
      casterName: '',
      npcCasters: [{ id: 'lich', name: 'Lich', detail: 'Mago 18' }],
    });
    expect(plain(el.querySelector('.cap')?.textContent)).toBe('Quem conjura');
    await click('label.row', 'Lich');
    expect(plain(el.querySelector('.cap')?.textContent)).toBe('Magia');
    expect(api.casts).toHaveLength(0);
  });

  it('asks which ability Aprimorar Habilidade is for and casts with it', async () => {
    const enhance = castingSpell('spell:enhance-ability', 'Aprimorar Habilidade', 2, {
      lasts: true,
      durationSeconds: 3600,
      maxTargets: 1,
      rangeKind: 'touch',
    });
    enhance.spell!.concentration = true;
    const { el, api, click } = await setup(withSpells(enhance));
    await click('label.row', 'Aprimorar Habilidade');
    await click('label.row', '2º nível');
    await click('label.row', 'Toren');
    expect(plain(el.querySelector('.missing')?.textContent)).toContain('Escolha a habilidade.');
    expect(plain(el.querySelector('app-ability-picker')?.textContent)).toContain('Águia');
    expect(el.querySelector('button.cast')?.getAttribute('aria-disabled')).toBe('true');
    await click('app-ability-picker label.row', 'Carisma');
    expect(el.querySelector('.missing')).toBeNull();
    await click('button.cast');
    expect(api.casts[0].req).toMatchObject({
      spellKey: 'spell:enhance-ability',
      abilityKey: 'cha',
    });
  });

  it('sends no ability for a spell that does not ask for one', async () => {
    const { el, api, click } = await setup(withSpells(alarm));
    await click('label.row', 'Alarme');
    await click('label.row', '1º nível');
    expect(el.querySelector('app-ability-picker')).toBeNull();
    await click('button.cast');
    expect(api.casts[0].req.abilityKey).toBeUndefined();
  });

  it('says what is still missing, slot first and then the target, and a cantrip needs no slot', async () => {
    const light = castingSpell('spell:sacred-flame', 'Chama Sagrada', 0, {
      effect: CastingEffectKind.HEAL,
      maxTargets: 1,
      rangeKind: 'ranged',
      rangeFt: 60,
    });
    const twoSlots = castingSpell('spell:cure-wounds', 'Curar Ferimentos', 1, {
      effect: CastingEffectKind.HEAL,
      maxTargets: 1,
      rangeKind: 'touch',
      slots: [
        create(SlotChoiceSchema, { level: 1, free: 2 }),
        create(SlotChoiceSchema, { level: 2, free: 1 }),
      ],
    });
    const { el, click } = await setup(withSpells(twoSlots, light));
    await click('label.row', 'Curar Ferimentos');
    expect(plain(el.querySelector('.missing')?.textContent)).toContain(
      'Escolha o espaço de magia.',
    );
    await click('label.row', '1º nível');
    expect(plain(el.querySelector('.missing')?.textContent)).toContain(
      'Escolha em quem a magia age.',
    );
    await click('button', 'Outra magia');
    expect(plain(el.querySelector('.cap')?.textContent)).toBe('Magia');
    await click('label.row', 'Chama Sagrada');
    expect(el.querySelector('app-slot-picker')).toBeNull();
    expect(plain(el.querySelector('.missing')?.textContent)).toContain(
      'Escolha em quem a magia age.',
    );
  });

  it('turns a spell off in the list when there is neither a slot nor a ritual for it', async () => {
    const spent = castingSpell('spell:shield', 'Escudo', 1, { canCast: false, slots: [] });
    const { el } = await setup(withSpells(spent, alarm));
    const rows = Array.from(el.querySelectorAll('label.row'));
    const off = rows.find((r) => r.textContent?.includes('Escudo'));
    expect(off?.classList.contains('row--off')).toBe(true);
    expect(plain(off?.textContent)).toContain('Sem espaço de magia livre.');
    expect(
      rows.find((r) => r.textContent?.includes('Alarme'))?.classList.contains('row--off'),
    ).toBe(false);
  });

  it('picks the only free slot by itself, and the spell opened on from the sheet', async () => {
    const one = castingSpell('spell:alarm', 'Alarme', 1, {
      ritualAllowed: true,
      ritualMinutes: 11,
      castingMinutes: 1,
      effect: CastingEffectKind.NARRATED,
    });
    const { el, api, click } = await setup(withSpells(one), { spellKey: 'spell:alarm' });
    expect(plain(el.querySelector('.frame__title')?.textContent)).toBe('Alarme');
    expect(el.querySelector('.missing')).toBeNull();
    await click('label.row', 'Como ritual');
    await click('label.row', 'Com espaço de magia');
    expect(el.querySelector('.missing')).toBeNull();
    await click('button.cast');
    expect(api.casts[0].req).toMatchObject({ asRitual: false, slot: { level: 1, pact: false } });
  });

  it('casts after the confirmation that ends a concentration, naming both spells', async () => {
    const bless = castingSpell('spell:bless', 'Bênção', 1, {
      lasts: true,
      durationSeconds: 60,
      maxTargets: 3,
      targetsPerLevel: 1,
    });
    bless.spell!.concentration = true;
    const { api, click, settle } = await setup((a) => {
      withSpells(bless)(a);
      a.options_.concentrating = outsideCast({ spellNamePt: 'Escudo da Fé', concentrating: true });
    });
    await click('label.row', 'Bênção');
    await click('label.row', '1º nível');
    await click('label.row', 'Toren');
    await click('button.cast');
    const dialog = document.querySelector('app-cast-confirm-sheet');
    expect(plain(dialog?.textContent)).toContain(
      'Conjurar Bênção encerra a concentração em Escudo da Fé, e os efeitos dela terminam.',
    );
    (
      Array.from(dialog!.querySelectorAll('button')).find((b) =>
        b.textContent?.includes('Encerrar Escudo da Fé e conjurar'),
      ) as HTMLElement
    ).click();
    await settle();
    expect(api.casts).toHaveLength(1);
    expect(api.casts[0].req).toMatchObject({ spellKey: 'spell:bless', targetIds: ['toren'] });
  });

  it('titles the master casting as an NPC until one is picked, then by its name', async () => {
    const { el, click } = await setup(withSpells(alarm), {
      master: true,
      casterId: '',
      casterName: '',
      npcCasters: [{ id: 'lich', name: 'Lich', detail: 'Mago 18' }],
    });
    expect(plain(el.querySelector('.frame__title')?.textContent)).toBe('Conjurar: como NPC');
    await click('label.row', 'Lich');
    expect(plain(el.querySelector('.frame__title')?.textContent)).toBe('Conjurar: Lich');
  });

  it('on a phone keeps the sheet under the confirmation and says there what the cast did', async () => {
    vi.stubGlobal('matchMedia', () => ({
      matches: true,
      addEventListener: () => undefined,
      removeEventListener: () => undefined,
      addListener: () => undefined,
      removeListener: () => undefined,
    }));
    const api = new FakeCastingClient();
    const blur = castingSpell('spell:blur', 'Nublar', 2, { lasts: true, durationSeconds: 60 });
    blur.spell!.concentration = true;
    withSpells(blur)(api);
    api.options_.concentrating = outsideCast({
      spellNamePt: 'Invisibilidade',
      concentrating: true,
    });
    TestBed.configureTestingModule({ providers: [{ provide: CastingClient, useValue: api }] });
    const sheets = TestBed.inject(MatBottomSheet);
    try {
      openCastOut(TestBed.inject(MatDialog), sheets, {
        campaignId: 'c',
        casterId: 'ilaria',
        casterName: 'Ilaria',
        master: false,
        diceMode: DiceMode.APP,
        preference: DicePreference.APP,
      });
      const settle = async () => {
        for (let i = 0; i < 4; i++) {
          TestBed.tick();
          await nextTurn();
        }
      };
      const click = async (selector: string, text: string) => {
        const found = Array.from(document.querySelectorAll<HTMLElement>(selector)).find((e) =>
          plain(e.textContent).includes(text),
        );
        expect(found, `${selector} ${text}`).toBeTruthy();
        found!.click();
        await settle();
      };
      await settle();
      await click('label.row', 'Nublar');
      await click('label.row', '2º nível');
      await click('button.cast', '');
      await click('app-cast-confirm-sheet button', 'Encerrar Invisibilidade e conjurar');
      expect(api.casts).toHaveLength(1);
      expect(document.querySelector('app-cast-confirm-sheet')).toBeNull();
      expect(document.querySelector('app-cast-out-sheet .result')).not.toBeNull();
    } finally {
      sheets.dismiss();
      TestBed.inject(MatDialog).closeAll();
      vi.unstubAllGlobals();
    }
  });

  describe('Magic Weapon (#971)', () => {
    const magic = castingSpell('spell:magic-weapon', 'Arma Mágica', 2, {
      maxTargets: 1,
      rangeKind: 'touch',
      effect: CastingEffectKind.NARRATED,
      slots: [
        { level: 2, free: 3 },
        { level: 4, free: 1 },
      ],
      weaponBonuses: [
        { slotLevel: 2, bonus: 1 },
        { slotLevel: 4, bonus: 2 },
      ],
    });
    const armed = [
      create(CastingTargetSchema, {
        characterId: 'toren',
        name: 'Toren',
        weaponChoices: [
          { key: 'longsword', namePt: 'Espada longa', eligible: true },
          { key: 'dagger', namePt: 'Adaga +1', eligible: false },
          { key: 'mace', namePt: 'Maça', eligible: true },
        ],
      }),
      create(CastingTargetSchema, {
        characterId: 'brisa',
        name: 'Brisa',
        weaponChoices: [{ key: 'longsword', namePt: 'Espada longa', eligible: true }],
      }),
    ];
    const open = async () => {
      const s = await setup((api) => {
        api.options_ = create(GetCastOptionsResponseSchema, { spells: [magic], targets: armed });
      });
      await s.click('label.row', 'Arma Mágica');
      await s.click('label.row', '2º nível');
      const status = () => s.el.querySelector('[foot] .missing');
      const button = () =>
        Array.from(s.el.querySelectorAll('button')).find((b) =>
          plain(b.textContent).startsWith('Conjurar'),
        )!;
      const off = () => button().getAttribute('aria-disabled') === 'true' || button().disabled;
      return { ...s, status, button, off };
    };

    it('asks which weapon of the chosen one, and waits for it', async () => {
      const s = await open();
      expect(plain(s.el.textContent)).not.toContain('Qual arma?');
      expect(plain(s.status()?.textContent)).toBe('blockEscolha em quem a magia age.');
      await s.click('label.row', 'Toren');
      expect(plain(s.el.textContent)).toContain('Qual arma?');
      expect(plain(s.el.textContent)).toContain('Esta arma não pode receber a magia');
      expect(plain(s.status()?.textContent)).toBe('blockEscolha a arma.');
      expect(s.status()?.getAttribute('role')).toBe('status');
      expect(s.off()).toBe(true);
      await s.click('label.row', 'Espada longa');
      expect(plain(s.status()?.textContent)).toBe(
        'auto_awesomeEspada longa de Toren: +1 no ataque e no dano',
      );
      expect(s.off()).toBe(false);
      await s.click('label.row', 'Brisa');
      expect(plain(s.status()?.textContent)).toBe('blockEscolha a arma.');
    });

    it('says the bonus of the slot picked', async () => {
      const s = await open();
      await s.click('label.row', 'Toren');
      await s.click('label.row', 'Espada longa');
      expect(plain(s.status()?.textContent)).toContain('+1 no ataque e no dano');
      await s.click('label.row', '4º nível');
      expect(plain(s.status()?.textContent)).toContain('Espada longa de Toren: +2 no ataque');
    });

    it('takes another weapon and another key after the server refuses the first', async () => {
      const s = await open();
      s.api.failWith = new ConnectError('x', Code.FailedPrecondition, undefined, [
        {
          desc: EncounterBlockedSchema,
          value: create(EncounterBlockedSchema, {
            reason: EncounterBlockedReason.WEAPON_NOT_ELIGIBLE,
          }),
        },
      ]);
      const keys: string[] = [];
      const cast = s.api.cast.bind(s.api);
      vi.spyOn(s.api, 'cast').mockImplementation((req, key) => {
        keys.push(key);
        return cast(req, key);
      });
      await s.click('label.row', 'Toren');
      await s.click('label.row', 'Espada longa');
      s.button().click();
      await s.settle();
      const refusal = 'Esta arma não pode receber a magia. Nada foi gasto.';
      expect(plain(s.el.querySelector('[role="alert"]')?.textContent)).toContain(refusal);
      s.api.failWith = null;
      await s.click('label.row', 'Maça');
      expect(plain(s.el.textContent)).not.toContain(refusal);
      s.button().click();
      await s.settle();
      expect(s.api.casts[0].req.weaponKey).toBe('mace');
      expect(keys).toHaveLength(2);
      expect(keys[1]).not.toBe(keys[0]);
    });

    it('sends the weapon with the cast', async () => {
      const s = await open();
      await s.click('label.row', 'Toren');
      await s.click('label.row', 'Espada longa');
      s.button().click();
      await s.settle();
      expect(s.api.casts[0].req.weaponKey).toBe('longsword');
    });
  });

  it('asks the master first: "Cancelar" keeps the picks, a yes sends the listed rules', async () => {
    const { el, api, click } = await setup(withSpells(cure), { master: true });
    const warned = warningError([MasterRule.SPELL_RANGE]);
    const cast = vi.spyOn(api, 'cast').mockRejectedValueOnce(warned).mockRejectedValueOnce(warned);
    api.cast_ = outsideCast({ spellNamePt: 'Curar Ferimentos', status: OutsideCastStatus.ENDED });
    const dialog = answerWarnings(false, true);
    await click('label.row', 'Curar Ferimentos');
    await click('label.row', '1º nível');
    await click('label.row', 'Toren');

    await click('.roll-picker, button', 'Conjurar e rolar no app');
    expect(dialog.opened[0].subtitle).toBe('Ilaria · Curar Ferimentos');
    expect(cast).toHaveBeenCalledTimes(1);
    expect(el.querySelector('.mr-notice--danger')).toBeNull();

    await click('.roll-picker, button', 'Conjurar e rolar no app');
    expect(cast.mock.lastCall?.[0].confirmedRules).toEqual([MasterRule.SPELL_RANGE]);
    expect(cast.mock.lastCall?.[0].targetIds).toEqual(['toren']);
  });

  // Mending on the caster's own creatures (#874): the server offers them as targets with `creatureId`.
  describe('Mending on the creatures of the caster', () => {
    const mending = castingSpell('spell:mending', 'Consertar', 0, {
      maxTargets: 0,
      castingMinutes: 1,
      castingTimePt: '1 minuto',
    });
    const own = (creatureId: string, name: string, disabledReasonPt = '') =>
      create(CastingTargetSchema, { creatureId, name, disabledReasonPt });
    const full = 'Já está com todos os pontos de vida.';
    const targets = [
      ...people,
      own('cr-a', 'Relógio'),
      own('cr-b', 'Sino', full),
      own('cr-c', 'Corda'),
    ];
    const offer = (spell: ReturnType<typeof castingSpell>) => (api: FakeCastingClient) => {
      api.options_ = create(GetCastOptionsResponseSchema, { spells: [spell], targets });
    };
    const rowOf = (el: HTMLElement, name: string) =>
      Array.from(el.querySelectorAll('label.row')).find((r) => r.textContent?.includes(name));
    const castIt = (click: (s: string, t?: string) => Promise<void>) => click('button.cast');

    it('shows each creature as a target card, the full one off with its reason', async () => {
      const { el, click } = await setup(offer(mending));
      await click('label.row', 'Consertar');
      expect(rowOf(el, 'Relógio')?.querySelector('input')?.disabled).toBe(false);
      expect(rowOf(el, 'Sino')?.querySelector('input')?.disabled).toBe(true);
      expect(plain(rowOf(el, 'Sino')?.textContent)).toContain(full);
    });

    it('takes one creature and sends it as the creature target', async () => {
      const { api, click } = await setup(offer(mending));
      await click('label.row', 'Consertar');
      await click('label.row', 'Relógio');
      await click('label.row', 'Corda');
      await castIt(click);
      expect(api.casts[0].req).toMatchObject({ creatureIds: ['cr-c'], targetIds: [] });
    });

    // Passes today: a guard. No creature picked is Mending as it was.
    it('casts with no creature picked', async () => {
      const { api, click } = await setup(offer(mending));
      await click('label.row', 'Consertar');
      await castIt(click);
      expect(api.casts).toHaveLength(1);
      expect(api.casts[0].req.targetIds).toEqual([]);
    });

    it('says the one minute it takes', async () => {
      const { el, click } = await setup(offer(mending));
      await click('label.row', 'Consertar');
      expect(plain(el.textContent)).toContain('Leva 1 minuto.');
    });

    it('shows no roll line while the minute runs', async () => {
      const { el, api, click } = await setup(offer(mending));
      api.cast_ = outsideCast({
        spellKey: 'spell:mending',
        spellNamePt: 'Consertar',
        status: OutsideCastStatus.CASTING,
        castingMinutes: 1,
        diceCount: 2,
        diceSides: 6,
      });
      await click('label.row', 'Consertar');
      await click('label.row', 'Relógio');
      await castIt(click);
      expect(plain(el.textContent)).toContain('Conjurando (1 min).');
      expect(el.querySelector('p.roll')).toBeNull();
    });

    it('offers no creature for another spell', async () => {
      const { el, click } = await setup(offer(cure));
      await click('label.row', 'Curar Ferimentos');
      expect(rowOf(el, 'Toren')).toBeTruthy();
      expect(rowOf(el, 'Relógio')).toBeUndefined();
    });
  });

  it('asks Cego or Surdo for Cegueira/Surdez and casts with it', async () => {
    const blind = castingSpell('spell:blindness-deafness', 'Cegueira/Surdez', 2, {
      maxTargets: 1,
    });
    const { el, api, click } = await setup(withSpells(blind));
    api.cast_ = outsideCast({ spellNamePt: 'Cegueira/Surdez', status: OutsideCastStatus.ENDED });
    await click('label.row', 'Cegueira/Surdez');
    await click('label.row', '2º nível');
    await click('label.row', 'Toren');
    expect(plain(el.querySelector('.missing')?.textContent)).toContain('Escolha Cego ou Surdo.');
    await click('label.row', 'Surdo');
    await click('button', 'Conjurar Cegueira/Surdez');
    expect(api.casts[0].req).toMatchObject({ conditionKey: 'condition:deafened' });
  });

  it('sends no condition for a spell that does not ask for one', async () => {
    const { api, click } = await setup(withSpells(cure));
    api.cast_ = outsideCast({ spellNamePt: 'Curar Ferimentos', status: OutsideCastStatus.ENDED });
    await click('label.row', 'Curar Ferimentos');
    await click('label.row', '1º nível');
    await click('label.row', 'Toren');
    await click('.roll-picker, button', 'Conjurar e rolar no app');
    expect(api.casts[0].req.conditionKey).toBeUndefined();
  });

  const trace = castingSpell('spell:pass-without-trace', 'Passos sem Pegadas', 2, {
    maxTargets: 0,
    rangeKind: 'self',
    effect: CastingEffectKind.NARRATED,
  });

  it('asks at least one and at most 10 creatures of a spell with no count, the caster picked by hand', async () => {
    const { el, api, click } = await setup(withSpells(trace));
    api.cast_ = outsideCast({ spellNamePt: 'Passos sem Pegadas', status: OutsideCastStatus.ENDED });
    await click('label.row', 'Passos sem Pegadas');
    await click('label.row', '2º nível');
    expect(plain(el.textContent)).toContain('Quem recebe (até 10 criaturas)');
    expect(el.querySelectorAll('input[type="checkbox"]:checked')).toHaveLength(0);
    expect(plain(el.querySelector('.missing')?.textContent)).toContain(
      'Escolha em quem a magia age.',
    );
    await click('label.row', 'Ilaria');
    await click('button', 'Conjurar Passos sem Pegadas');
    expect(api.casts[0].req).toMatchObject({ targetIds: ['ilaria'] });
  });

  it('still asks no target of an area with no count', async () => {
    const fog = castingSpell('spell:fog-cloud', 'Névoa', 1, {
      maxTargets: 0,
      effect: CastingEffectKind.NARRATED,
    });
    const { el, click } = await setup(withSpells(fog));
    await click('label.row', 'Névoa');
    await click('label.row', '1º nível');
    expect(el.querySelectorAll('input[type="checkbox"]')).toHaveLength(0);
    expect(el.querySelector('.missing')).toBeNull();
  });
});
