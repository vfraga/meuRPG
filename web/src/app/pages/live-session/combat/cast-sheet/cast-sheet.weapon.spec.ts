import { create } from '@bufbuild/protobuf';
import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { MAT_DIALOG_DATA, MatDialogRef } from '@angular/material/dialog';
import { Code, ConnectError } from '@connectrpc/connect';

import { DiceMode, DicePreference } from '../../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import {
  CombatantKind,
  CombatantState,
  EncounterBlockedReason,
  EncounterBlockedSchema,
  SpellCastSchema,
  SpellTargetsSchema,
  TargetInReachSchema,
  WeaponBonusAtSlotSchema,
  WeaponChoiceSchema,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import {
  ActionEconomy,
  SpellDetailsSchema,
  SpellRangeKind,
} from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { CombatClient } from '../../../../core/combat/combat-client';
import { fakeCombatClient } from '../../../../core/combat/combat-client-testing';
import { combatant, encounter } from '../../../../core/combat/combat-testing';
import { SpellCatalog } from '../../../../core/combat/spell-catalog';
import { settle as settled } from '../../../../../test-settle';
import { CastSheet, type CastSheetData } from './cast-sheet';

// Magic Weapon (#971): the cast sheet asks which weapon of the bearer gets the spell.

const flat = (n: Element | null | undefined) => n?.textContent?.replace(/\s+/g, ' ').trim() ?? '';

const weapon = (key: string, namePt: string, eligible = true) =>
  create(WeaponChoiceSchema, { key, namePt, eligible });

const sword = weapon('longsword', 'Espada longa');
const bow = weapon('light-crossbow', 'Besta leve');
const magicDagger = weapon('dagger', 'Adaga +1', false);

const reach = (id: string, label: string, choices = [sword, bow, magicDagger], tooFar = false) =>
  create(TargetInReachSchema, {
    combatantId: id,
    label,
    state: CombatantState.UNHURT,
    distanceFt: 5,
    weaponChoices: choices,
    tooFar,
  });

describe('CastSheet: the weapon of Magic Weapon', () => {
  const castSpell = vi.fn();
  const scrolled: string[] = [];
  const scrollIntoView = Element.prototype.scrollIntoView;
  const mounted: HTMLElement[] = [];

  afterEach(() => {
    Element.prototype.scrollIntoView = scrollIntoView;
    mounted.splice(0).forEach((el) => el.remove());
  });

  beforeEach(() => {
    castSpell.mockReset();
    scrolled.length = 0;
    Element.prototype.scrollIntoView = function (this: Element) {
      scrolled.push(this.tagName.toLowerCase());
    };
  });

  async function open(
    over: {
      targets?: ReturnType<typeof reach>[];
      master?: boolean;
      concentrating?: boolean;
      plain?: boolean;
      preset?: string;
    } = {},
  ) {
    TestBed.resetTestingModule();
    const caster = combatant({
      id: 'p',
      label: 'Pensantus',
      mine: true,
      characterId: 'pc',
      ...(over.concentrating
        ? { concentrationSpell: 'spell:bless', concentrationSpellNamePt: 'Bênção' }
        : {}),
    });
    const npc = combatant({ id: 'b', label: 'Bartolo', kind: CombatantKind.NPC });
    const data = {
      campaignId: 'c',
      encounterId: 'enc',
      casterId: 'p',
      round: 2,
      spellKey: 'spell:magic-weapon',
      name: 'Arma Mágica',
      level: 2,
      concentration: true,
      cantripDice: '',
      economy: ActionEconomy.BONUS_ACTION,
      slots: [
        { level: 2, free: 3, pact: false },
        { level: 4, free: 1, pact: false },
      ],
      usage: [],
      pact: null,
      targets: create(SpellTargetsSchema, {
        spellKey: 'spell:magic-weapon',
        maxTargets: 1,
        weaponBonuses: over.plain
          ? []
          : [
              create(WeaponBonusAtSlotSchema, { slotLevel: 2, bonus: 1 }),
              create(WeaponBonusAtSlotSchema, { slotLevel: 4, bonus: 2 }),
            ],
        targets: over.targets ?? [reach('t', 'Toren'), reach('r', 'Ragna', [sword])],
      }),
      shieldFree: null,
      shieldName: '',
      attackBonus: 0,
      diceMode: DiceMode.PLAYERS_CHOOSE,
      preference: DicePreference.APP,
      state: { encounter: signal(encounter({ combatants: [caster, npc] })), apply: vi.fn() },
      master: over.master,
      ...(over.preset ? { preset: { chosen: [over.preset], dealt: new Map() } } : {}),
    } as unknown as CastSheetData;
    TestBed.configureTestingModule({
      providers: [
        { provide: CombatClient, useValue: fakeCombatClient({ castSpell }) },
        {
          provide: SpellCatalog,
          useValue: {
            details: () =>
              Promise.resolve(
                create(SpellDetailsSchema, { range: { kind: SpellRangeKind.TOUCH } }),
              ),
          },
        },
        { provide: MAT_DIALOG_DATA, useValue: data },
        { provide: MatDialogRef, useValue: { close: vi.fn(), disableClose: false } },
      ],
    });
    const fixture = TestBed.createComponent(CastSheet);
    const el = fixture.nativeElement as HTMLElement;
    document.body.appendChild(el);
    mounted.push(el);
    const settle = () => settled(fixture);
    await settle();
    const radio = (scope: string, label: string) =>
      Array.from(el.querySelectorAll<HTMLInputElement>(`${scope} input[type=radio]`)).find((x) =>
        flat(x.closest('label')).includes(label),
      );
    const pick = async (scope: string, label: string) => {
      const r = radio(scope, label)!;
      r.focus();
      r.checked = true;
      r.dispatchEvent(new Event('change'));
      await settle();
    };
    const bearer = (name: string) => pick('app-cast-targets', name);
    const arm = (name: string) => pick('app-weapon-picker', name);
    const line = () => flat(el.querySelector('[foot] .missing'));
    const button = () =>
      Array.from(el.querySelectorAll('button')).find((b) =>
        flat(b).includes('Conjurar Arma Mágica'),
      )!;
    return { el, settle, pick, bearer, arm, radio, line, button };
  }

  it('asks "Qual arma?" only once a bearer is chosen, with the weapon that cannot take the spell off', async () => {
    const s = await open();
    expect(s.el.querySelector('app-weapon-picker app-choice-cards')).toBeNull();
    await s.bearer('Toren');
    const picker = s.el.querySelector('app-weapon-picker')!;
    expect(flat(picker.querySelector('.cap'))).toBe('Qual arma?');
    expect(picker.querySelector('[role="radiogroup"]')).toBeTruthy();
    expect(s.radio('app-weapon-picker', 'Espada longa')!.disabled).toBe(false);
    const off = s.radio('app-weapon-picker', 'Adaga +1')!;
    expect(off.disabled).toBe(true);
    expect(flat(off.closest('label'))).toContain('Esta arma não pode receber a magia');
  });

  it('says "Escolha a arma." with the button off, then the weapon and the bonus of the slot', async () => {
    const s = await open();
    expect(s.line()).toContain('Escolha o alvo.');
    await s.bearer('Toren');
    expect(s.el.querySelector('[foot] .missing')!.getAttribute('role')).toBe('status');
    expect(s.line()).toBe('blockEscolha a arma.');
    expect(s.button().classList).toContain('cast--off');
    await s.arm('Espada longa');
    expect(s.line()).toBe('auto_awesomeEspada longa de Toren: +1 no ataque e no dano');
    expect(s.button().classList).not.toContain('cast--off');
    await s.arm('Besta leve');
    expect(s.line()).toContain('Besta leve de Toren: +1');
    await s.pick('app-slot-picker', '4º nível');
    expect(s.line()).toContain('Besta leve de Toren: +2 no ataque e no dano');
  });

  it('keeps the line about the concentration it ends next to the weapon line', async () => {
    const s = await open({ concentrating: true });
    await s.bearer('Toren');
    await s.arm('Espada longa');
    expect(flat(s.el.querySelector('[foot] .ends'))).toContain('encerra a concentração em Bênção');
    expect(s.line()).toContain('Espada longa de Toren');
  });

  it('clears the weapon when the bearer changes', async () => {
    const s = await open();
    await s.bearer('Toren');
    await s.arm('Espada longa');
    await s.bearer('Ragna');
    expect(s.line()).toContain('Escolha a arma.');
  });

  it('scrolls to "Qual arma?" when a bearer is chosen and leaves the focus on the bearer', async () => {
    const s = await open();
    await s.bearer('Toren');
    expect(scrolled).toContain('app-weapon-picker');
    expect(document.activeElement).toBe(s.radio('app-cast-targets', 'Toren'));
  });

  it('sends the weapon with the cast', async () => {
    castSpell.mockResolvedValue({
      encounter: encounter(),
      cast: create(SpellCastSchema, { spellKey: 'spell:magic-weapon', targets: [] }),
      summoned: [],
    });
    const s = await open();
    await s.bearer('Toren');
    await s.arm('Espada longa');
    s.button().click();
    await s.settle();
    expect(castSpell.mock.calls[0][12]).toMatchObject({ weaponKey: 'longsword' });
  });

  it('blocks an NPC for a player and a bearer with no weapon that fits', async () => {
    const s = await open({
      targets: [
        reach('t', 'Toren'),
        reach('r', 'Ragna', [magicDagger]),
        reach('b', 'Bartolo', []),
        reach('x', 'Brisa', [], true),
      ],
    });
    const why = (name: string) =>
      flat(s.radio('app-cast-targets', name)!.closest('label')!.querySelector('.why'));
    expect(why('Ragna')).toContain('Sem arma que possa receber a magia');
    expect(why('Bartolo')).toContain('Só o mestre escolhe a arma de um NPC');
    expect(why('Brisa')).toContain('Longe demais');
    expect(s.radio('app-cast-targets', 'Bartolo')!.disabled).toBe(true);
  });

  it('lets the master pick an armed bearer out of reach, and never one with no weapon that fits', async () => {
    const s = await open({
      master: true,
      targets: [
        reach('t', 'Toren', [sword], true),
        reach('x', 'Brisa', [], true),
        reach('r', 'Ragna', [magicDagger]),
      ],
    });
    expect(s.radio('app-cast-targets', 'Toren')!.disabled).toBe(false);
    expect(s.radio('app-cast-targets', 'Ragna')!.disabled).toBe(true);
    const brisa = s.radio('app-cast-targets', 'Brisa')!;
    expect(brisa.disabled).toBe(true);
    expect(flat(brisa.closest('label'))).toContain('Sem arma que possa receber a magia');
    expect(flat(brisa.closest('label'))).not.toContain('Longe demais');
  });

  it('treats an NPC as an ordinary target for the master', async () => {
    const s = await open({ master: true, targets: [reach('b', 'Bartolo', [sword])] });
    await s.bearer('Bartolo');
    expect(s.radio('app-weapon-picker', 'Espada longa')).toBeTruthy();
  });

  it('says nobody near has a weapon that can take it', async () => {
    const s = await open({ targets: [reach('r', 'Ragna', [magicDagger])] });
    const targets = s.el.querySelector('app-cast-targets')!;
    expect(flat(targets)).toContain('Ninguém ao alcance tem uma arma que possa receber a magia.');
    expect(flat(targets)).not.toContain('Não há ninguém ao alcance.');
    expect(targets.querySelectorAll('input')).toHaveLength(0);
    expect(s.el.querySelector('app-weapon-picker app-choice-cards')).toBeNull();
  });

  it('opens with the bearer tapped on the map chosen and "Qual arma?" there', async () => {
    const s = await open({ preset: 't' });
    expect(s.radio('app-cast-targets', 'Toren')!.checked).toBe(true);
    expect(s.radio('app-weapon-picker', 'Espada longa')).toBeTruthy();
    expect(s.line()).toContain('Escolha a arma.');
  });

  it('keeps the rows and their reasons while an NPC in reach may have a weapon', async () => {
    const s = await open({
      targets: [reach('r', 'Ragna', [magicDagger]), reach('b', 'Bartolo', [])],
    });
    const targets = s.el.querySelector('app-cast-targets')!;
    expect(flat(targets)).not.toContain('Ninguém ao alcance tem uma arma');
    expect(flat(targets)).toContain('Só o mestre escolhe a arma de um NPC');
    expect(flat(targets)).toContain('Sem arma que possa receber a magia');
  });

  it('takes another weapon and another key after the server refuses the first', async () => {
    castSpell.mockRejectedValueOnce(
      new ConnectError('x', Code.FailedPrecondition, undefined, [
        {
          desc: EncounterBlockedSchema,
          value: create(EncounterBlockedSchema, {
            reason: EncounterBlockedReason.WEAPON_NOT_ELIGIBLE,
          }),
        },
      ]),
    );
    castSpell.mockResolvedValue({
      encounter: encounter(),
      cast: create(SpellCastSchema, { spellKey: 'spell:magic-weapon', targets: [] }),
      summoned: [],
    });
    const s = await open();
    await s.bearer('Toren');
    await s.arm('Espada longa');
    s.button().click();
    await s.settle();
    const refusal = 'Esta arma não pode receber a magia. Nada foi gasto.';
    expect(flat(s.el.querySelector('[role="alert"]'))).toContain(refusal);
    await s.arm('Besta leve');
    expect(flat(s.el)).not.toContain(refusal);
    s.button().click();
    await s.settle();
    expect(castSpell.mock.calls[1][12]).toMatchObject({ weaponKey: 'light-crossbow' });
    expect(castSpell.mock.calls[1][7]).not.toBe(castSpell.mock.calls[0][7]);
  });

  it('changes nothing for a spell that is not cast on a weapon', async () => {
    const s = await open({ plain: true, targets: [reach('r', 'Ragna', [])] });
    await s.bearer('Ragna');
    expect(s.el.querySelector('app-weapon-picker app-choice-cards')).toBeNull();
    expect(s.line()).toBe('');
    expect(s.button().classList).not.toContain('cast--off');
  });
});
