import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { MAT_DIALOG_DATA, MatDialogRef } from '@angular/material/dialog';
import { create } from '@bufbuild/protobuf';

import { DiceMode, DicePreference } from '../../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import {
  CombatantKind,
  SpellCastSchema,
  SpellTargetsSchema,
  TargetInReachSchema,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import {
  ActionEconomy,
  SpellAttackType,
  SpellDetailsSchema,
  SpellHitPointEffectKind,
  SpellOptionSchema,
} from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { CombatClient } from '../../../../core/combat/combat-client';
import { fakeCombatClient } from '../../../../core/combat/combat-client-testing';
import { combatant, encounter } from '../../../../core/combat/combat-testing';
import { SpellCatalog } from '../../../../core/combat/spell-catalog';
import { MasterRule } from '../../../../../gen/meurpg/play/v1/rule_warning_pb';
import { answerWarnings, warningError } from '../../../../shared/rule-warning/rule-warning-testing';
import { nextTurn, settle } from '../../../../../test-settle';
import { CastSheet, type CastSheetData } from './cast-sheet';
import { castSheetData } from './cast-sheet-data';

/** The cast sheet with an NPC as the caster (#1586), and the same sheet for a player, which reads as it did. */
describe('CastSheet: an NPC casts', () => {
  const combatants = [
    combatant({
      id: 'g',
      label: 'Fanático do culto',
      kind: CombatantKind.NPC,
      concentrationSpell: 'spell:shield-of-faith',
      concentrationSpellNamePt: 'Escudo da Fé',
    } as never),
    combatant({ id: 't', label: 'Toren', kind: CombatantKind.PLAYER } as never),
    combatant({ id: 'c', label: 'Cultista 2', kind: CombatantKind.NPC, hidden: true } as never),
  ];
  const targets = (rows: string[]) =>
    create(SpellTargetsSchema, {
      spellKey: 'spell:hold-person',
      maxTargets: 1,
      targets: rows.map((id) =>
        create(TargetInReachSchema, {
          combatantId: id,
          label: combatants.find((c) => c.id === id)!.label,
        }),
      ),
    });

  async function open(
    over: Record<string, unknown> = {},
    details: object = {},
    castSpell = vi.fn(),
  ) {
    TestBed.resetTestingModule();
    const data = {
      campaignId: 'c',
      encounterId: 'enc',
      casterId: 'g',
      npcName: 'Fanático do culto',
      round: 3,
      spellKey: 'spell:hold-person',
      name: 'Imobilizar Pessoa',
      level: 2,
      concentration: true,
      cantripDice: '',
      economy: ActionEconomy.ACTION,
      slots: [{ level: 2, free: 2, pact: false }],
      usage: [
        { level: 2, total: 3, used: 1 },
        { level: 3, total: 1, used: 1 },
      ],
      pact: null,
      targets: targets(['t', 'c', 'g']),
      shieldFree: null,
      shieldName: '',
      attackBonus: 5,
      master: true,
      theatre: true,
      diceMode: DiceMode.PLAYERS_CHOOSE,
      preference: DicePreference.APP,
      state: {
        encounter: signal(encounter({ combatants, currentCombatantId: 'g' })),
        apply: vi.fn(),
      },
      ...over,
    } as unknown as CastSheetData;
    TestBed.configureTestingModule({
      providers: [
        { provide: CombatClient, useValue: fakeCombatClient({ castSpell }) },
        {
          provide: SpellCatalog,
          useValue: {
            details: () => Promise.resolve(create(SpellDetailsSchema, details as never)),
          },
        },
        { provide: MAT_DIALOG_DATA, useValue: data },
        { provide: MatDialogRef, useValue: { close: vi.fn() } },
      ],
    });
    const fixture = TestBed.createComponent(CastSheet);
    await settle(fixture);
    const el = fixture.nativeElement as HTMLElement;
    const text = () => el.textContent!.replace(/\s+/g, ' ');
    return { fixture, el, text, castSpell };
  }
  const player = { npcName: undefined, master: false };
  const press = async (s: Awaited<ReturnType<typeof open>>, words: string) => {
    const button = Array.from(s.el.querySelectorAll('button')).find((b) =>
      b.textContent?.includes(words),
    )!;
    button.click();
    await nextTurn();
    await settle(s.fixture);
  };
  const pick = async (s: Awaited<ReturnType<typeof open>>, i = 0) => {
    s.el.querySelectorAll<HTMLInputElement>('app-cast-targets input')[i].click();
    await settle(s.fixture);
  };

  it('puts the NPC first in bold, its own slots, and what the cast ends', async () => {
    const s = await open();
    expect(s.el.querySelector('.frame__sub b')?.textContent).toBe('Fanático do culto');
    expect(s.text()).toContain('2 livres de 3');
    expect(s.text()).toContain('Sem espaço livre');
    expect(s.text()).toContain('Imobilizar Pessoa encerra a concentração em Escudo da Fé.');
  });

  it('lists everybody the master sees, hidden ones tagged and the caster named', async () => {
    const s = await open();
    expect(s.text()).toContain('Escolha o alvo (você vê todos)');
    expect(s.text()).toContain('Escondido');
    expect(s.text()).toContain('quem conjura');
    expect(s.text()).toContain(
      'Você decide quem está ao alcance. Sem mapa, o app não mostra distância.',
    );
  });

  it('says the same as before to a player', async () => {
    const s = await open(player);
    expect(s.text()).toContain('Escolha o alvo (só quem você vê)');
    expect(s.text()).not.toContain('Escondido');
    expect(s.text()).not.toContain('quem conjura');
    expect(s.text()).not.toContain('Você decide quem está ao alcance');
    expect(s.el.querySelector('.frame__sub b')).toBeNull();
  });

  const cast = (concentrating: boolean) =>
    vi.fn().mockResolvedValue({
      encounter: encounter(),
      cast: create(SpellCastSchema, {
        spellKey: 'spell:hold-person',
        slot: { level: 2 },
        concentrating,
        targets: [{ combatantId: 't' }],
      }),
    });

  it('ends on the NPC’s own lines, "você resolve o efeito" and "Fechar"', async () => {
    const s = await open({}, {}, cast(true));
    await pick(s);
    await press(s, 'Conjurar Imobilizar Pessoa');
    expect(s.el.querySelector('h2')?.textContent).toContain('Imobilizar Pessoa conjurada');
    expect(s.text()).toContain('Fanático do culto · 2º nível');
    expect(s.text()).toContain('Fanático do culto está concentrado em Imobilizar Pessoa.');
    expect(s.text()).toContain('A ação do Fanático do culto foi usada.');
    expect(s.text()).toContain('A magia foi conjurada: você resolve o efeito.');
    expect(s.text()).not.toContain('Adicionar combatentes');
    expect(s.text()).toContain('Fechar');
    expect(s.text()).not.toContain('Voltar à sua vez');
  });

  describe('a player’s cast by the turn (#1772)', () => {
    const toren = (turn: string, economy: ActionEconomy) => ({
      ...player,
      casterId: 't',
      economy,
      state: {
        encounter: signal(encounter({ combatants, currentCombatantId: turn })),
        apply: vi.fn(),
      },
    });
    const done = async (turn: string, economy: ActionEconomy) => {
      const s = await open(toren(turn, economy), {}, cast(false));
      await pick(s);
      await press(s, 'Conjurar Imobilizar Pessoa');
      return s;
    };

    it('says the reaction was used and offers "Fechar" off turn', async () => {
      const s = await done('g', ActionEconomy.REACTION);
      expect(s.text()).toContain('Sua reação foi usada.');
      expect(s.text()).toContain('Fechar');
      expect(s.text()).not.toContain('Voltar à sua vez');
    });

    it('reads as ever on the turn', async () => {
      const s = await done('t', ActionEconomy.ACTION);
      expect(s.text()).toContain('Sua ação foi usada.');
      expect(s.text()).toContain('Voltar à sua vez');
    });
  });

  it('adds where the creatures come from, for a summoning alone', async () => {
    const s = await open(
      { spellKey: 'spell:conjure-woodland-beings', targets: undefined, level: 0 },
      {},
      cast(false),
    );
    await press(s, 'Conjurar Imobilizar Pessoa');
    expect(s.text()).toContain('As criaturas entram por “Adicionar combatentes”.');
  });

  it('has "Conjurar" ready at once for a summoning spell, and sends no target', async () => {
    const key = 'spell:conjure-animals';
    const data = castSheetData({
      key,
      campaignId: 'c',
      encounter: encounter({ combatants }),
      caster: combatants[0],
      turn: {
        options: {
          attacks: [],
          spells: [
            create(SpellOptionSchema, {
              enabled: true,
              spell: { key, namePt: 'Conjurar Animais', level: 3 },
              slots: [{ level: 3, free: 1 }],
            }),
          ],
        },
        spellTargets: [targets(['t'])].map((t) => ({ ...t, spellKey: key })),
        npcSpellSlots: [{ level: 3, free: 1, total: 1, pact: false }],
      } as never,
      vitals: undefined,
      master: true,
      npc: true,
      diceMode: DiceMode.PLAYERS_CHOOSE,
      preference: DicePreference.APP,
      state: { encounter: signal(encounter({ combatants })), apply: vi.fn() } as never,
      map: null,
    });
    const s = await open({ ...data }, {}, cast(false));
    expect(s.el.querySelector('app-cast-targets')).toBeNull();
    await press(s, 'Conjurar Conjurar Animais');
    expect(s.castSpell.mock.calls[0][5]).toEqual([]);
  });

  it.each([
    ['spell:chamado@mesa', 'Chamado da Matilha'],
    ['spell:mirror-image', 'Reflexos'],
  ])('lists no target for a spell that stays on the NPC (%s)', async (key, name) => {
    // The server lists only the caster, and no number of targets (`spellTargetList`).
    const data = castSheetData({
      key,
      campaignId: 'c',
      encounter: encounter({ combatants }),
      caster: combatants[0],
      turn: {
        options: {
          attacks: [],
          spells: [
            create(SpellOptionSchema, {
              enabled: true,
              spell: { key, namePt: name, level: 2 },
              slots: [{ level: 2, free: 2 }],
            }),
          ],
        },
        spellTargets: [{ ...targets(['g']), spellKey: key, maxTargets: 0 }],
        npcSpellSlots: [{ level: 2, free: 2, total: 3, pact: false }],
      } as never,
      vitals: undefined,
      master: true,
      npc: true,
      diceMode: DiceMode.PLAYERS_CHOOSE,
      preference: DicePreference.APP,
      state: { encounter: signal(encounter({ combatants })), apply: vi.fn() } as never,
      map: null,
    });
    const s = await open({ ...data }, {}, cast(false));
    expect(s.el.querySelector('app-cast-targets')).toBeNull();
    const button = s.el.querySelector<HTMLButtonElement>('button.cast')!;
    expect(button.textContent).toContain(`Conjurar ${name}`);
    expect(button.getAttribute('aria-disabled')).not.toBe('true');
    expect(button.disabled).toBe(false);
    await press(s, `Conjurar ${name}`);
    expect(s.castSpell.mock.calls[0][5]).toEqual([]);
  });

  it('says the player’s words as before after a cast', async () => {
    const s = await open(player, {}, cast(true));
    await pick(s);
    await press(s, 'Conjurar Imobilizar Pessoa');
    expect(s.text()).toContain('Você conjurou Imobilizar Pessoa');
    expect(s.text()).toContain('Sua ação foi usada.');
    expect(s.text()).toContain('A magia foi conjurada: o mestre resolve o efeito.');
    expect(s.text()).toContain('Voltar à sua vez');
  });

  const fireBolt = {
    spellKey: 'spell:fire-bolt',
    name: 'Raio de Fogo',
    level: 0,
    concentration: false,
    slots: [],
    cantripDice: '2d10',
  };
  const attack = { attackType: SpellAttackType.RANGED };

  it('rolls the d20 of a stat block’s attack cantrip in the app, as the NPC', async () => {
    const s = await open({ ...fireBolt, targets: targets(['t']) }, attack, cast(false));
    await pick(s);
    await press(s, 'Conjurar e rolar no app');
    expect(s.castSpell.mock.calls[0][2]).toBe('g');
    expect(s.castSpell.mock.calls[0][6]).toEqual({ inApp: true });
  });

  it('totals a typed d20 with the NPC’s own attack bonus', async () => {
    const s = await open({ ...fireBolt, targets: targets(['t']) }, attack, cast(false));
    await pick(s);
    await press(s, 'Digitar o resultado');
    const field = s.el.querySelector<HTMLInputElement>('input.type__field')!;
    field.value = '10';
    field.dispatchEvent(new Event('input'));
    await settle(s.fixture);
    expect(s.el.querySelector('.type__sum')!.textContent).toContain('15');
  });

  it('"Cancelar" on the warning keeps the picks, and a yes casts as the NPC with the listed rules', async () => {
    const warned = warningError([MasterRule.SPELL_RANGE]);
    const castSpell = vi
      .fn()
      .mockRejectedValueOnce(warned)
      .mockRejectedValueOnce(warned)
      .mockResolvedValue({ encounter: encounter(), cast: create(SpellCastSchema, {}) });
    const s = await open({}, {}, castSpell);
    const { opened } = answerWarnings(false, true);
    await pick(s);
    await press(s, 'Conjurar Imobilizar Pessoa');
    expect(opened[0].subtitle).toBe('Fanático do culto · Imobilizar Pessoa');
    expect(opened[0].quiet).toContain('Só você vê.');
    expect(s.el.querySelector<HTMLInputElement>('app-cast-targets input')!.checked).toBe(true);
    expect(castSpell).toHaveBeenCalledTimes(1);

    await press(s, 'Conjurar Imobilizar Pessoa');
    expect(castSpell).toHaveBeenCalledTimes(3);
    const sent = castSpell.mock.calls[2];
    expect(sent[2]).toBe('g');
    expect(sent[5]).toEqual(castSpell.mock.calls[1][5]);
    expect(sent[12]).toMatchObject({ confirmedRules: [MasterRule.SPELL_RANGE] });
  });

  it.each(['Luz', 'Mísseis Mágicos', 'Bênção'])(
    'names the NPC and agrees nothing with "%s" on the done title',
    async (name) => {
      const s = await open({ name }, {}, cast(false));
      await pick(s);
      await press(s, `Conjurar ${name}`);
      expect(s.el.querySelector('h2')?.textContent?.trim()).toBe(
        `Fanático do culto conjurou ${name}`,
      );
    },
  );

  it('keeps the NPC’s name bold on the done step', async () => {
    const s = await open({}, {}, cast(false));
    await pick(s);
    await press(s, 'Conjurar Imobilizar Pessoa');
    expect(s.el.querySelector('.frame__sub b')?.textContent).toBe('Fanático do culto');
  });

  it('says only the board’s line about reach for an NPC’s area with no map', async () => {
    const area = create(SpellTargetsSchema, {
      spellKey: 'spell:sleep',
      maxTargets: 3,
      targets: [create(TargetInReachSchema, { combatantId: 't', label: 'Toren' })],
    });
    const sleep = {
      spellKey: 'spell:sleep',
      name: 'Sono',
      level: 1,
      concentration: false,
      targets: area,
    };
    const pool = {
      hitPointEffect: { kind: SpellHitPointEffectKind.POOL },
      healBySlotLevel: {},
      damage: [],
      higherLevel: [],
    };
    const npc = await open(sleep, pool);
    expect(npc.text()).toContain('Quem está na área da magia');
    expect(npc.text()).toContain('Você decide quem está ao alcance.');
    expect(npc.text()).not.toContain('O mestre confere');
    expect(npc.text()).not.toContain('pontos de vida dos inimigos');
    const theirs = await open({ ...sleep, ...player }, pool);
    expect(theirs.text()).toContain('O mestre confere quem está na área.');
  });

  it('says nothing of the map’s absence when the combat has one', async () => {
    const s = await open({ theatre: false });
    expect(s.text()).not.toContain('Você decide quem está ao alcance');
  });
});
