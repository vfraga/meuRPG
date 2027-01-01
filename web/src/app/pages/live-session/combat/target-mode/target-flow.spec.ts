import { TestBed } from '@angular/core/testing';
import { create } from '@bufbuild/protobuf';
import { vi } from 'vitest';

import {
  AreaPlacement,
  CombatantKind,
  CombatantSide,
  CoverDegree,
  CoverSource,
  DartsAtSlotSchema,
  SpellTargetsSchema,
  TargetInReachSchema,
  WeaponBonusAtSlotSchema,
  WeaponChoiceSchema,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import {
  ContestAttackOptionKind,
  ContestAttackOptionSchema,
  ContestTargetReason,
  ContestTargetSchema,
} from '../../../../../gen/meurpg/play/v1/contest_types_pb';
import { AttackSchema, SlotChoiceSchema } from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { combatant, encounter } from '../../../../core/combat/combat-testing';
import type { AttackSheetData } from '../attack-sheet/attack-sheet-types';
import type { CastSheetData } from '../cast-sheet/cast-sheet-types';
import { TargetFlow, type TargetFlowDeps } from './target-flow';
import { TargetBar } from './target-bar';
import { TargetMode } from './target-mode';

const who = (id: string, over: Record<string, unknown> = {}) =>
  create(TargetInReachSchema, { combatantId: id, label: `Goblin ${id}`, ...over });

function flow(over: Partial<TargetFlowDeps> = {}) {
  const reveal = vi.fn();
  const mode = new TargetMode((run) => run());
  const deps: TargetFlowDeps = {
    onMap: () => true,
    placed: () => true,
    reveal,
    origin: () => null,
    ...over,
  };
  return { flow: new TargetFlow(mode, deps), mode, reveal };
}

const attackData = (targets = [who('1'), who('2', { tooFar: true })]) =>
  ({
    attack: create(AttackSchema, {
      key: 'spell:fire-bolt',
      name: 'Fire Bolt',
      namePt: 'Raio de Fogo',
      attackBonus: 5,
      damage: '1d10',
      damageTypePt: 'fogo',
      rangeFt: 120,
    }),
    targets,
  }) as unknown as AttackSheetData;

const castData = (over: Record<string, unknown> = {}) =>
  ({
    spellKey: 'spell:magic-missile',
    name: 'Mísseis Mágicos',
    casterId: 'me',
    level: 1,
    cantripDice: '',
    attackBonus: 0,
    slots: [create(SlotChoiceSchema, { level: 1, free: 2 })],
    usage: [],
    pact: null,
    map: null,
    targets: create(SpellTargetsSchema, {
      spellKey: 'spell:magic-missile',
      targets: [who('1'), who('2'), who('me', { label: 'Pensantus' })],
      darts: [create(DartsAtSlotSchema, { slotLevel: 1, darts: 3 })],
    }),
    ...over,
  }) as unknown as CastSheetData;

describe('TargetFlow: an attack', () => {
  it('starts the choice on the map, brings the map into view and dims what the server leaves out', () => {
    const { flow: f, mode, reveal } = flow();
    expect(
      f.attack(
        () => attackData(),
        () => '',
        vi.fn(),
      ),
    ).toBe(true);
    expect(reveal).toHaveBeenCalled();
    expect(mode.session()?.name).toBe('Raio de Fogo');
    expect(mode.session()?.detail).toBe('+5 para acertar · 1d10 de fogo');
    expect(mode.marks()?.map((m) => m.reason)).toEqual(['', 'fora de alcance']);
  });

  it('opens the sheet with the tapped target, or with none for the list', () => {
    const open = vi.fn();
    const { flow: f, mode } = flow();
    f.attack(
      () => attackData(),
      () => '',
      open,
    );
    mode.tap('1');
    mode.confirm();
    expect(open).toHaveBeenLastCalledWith('1');
    f.attack(
      () => attackData(),
      () => '',
      open,
    );
    mode.list();
    expect(open).toHaveBeenLastCalledWith(null);
  });

  it('keeps the sheet when there is no map, nobody to tap or nobody on the map', () => {
    expect(
      flow({ onMap: () => false }).flow.attack(
        () => attackData(),
        () => '',
        vi.fn(),
      ),
    ).toBe(false);
    expect(
      flow().flow.attack(
        () => attackData([]),
        () => '',
        vi.fn(),
      ),
    ).toBe(false);
    expect(
      flow().flow.attack(
        () =>
          attackData([
            who('1', {
              untargetable: true,
              cover: CoverDegree.TOTAL,
              coverSource: CoverSource.MAP,
            }),
          ]),
        () => '',
        vi.fn(),
      ),
    ).toBe(false);
    expect(
      flow({ placed: () => false }).flow.attack(
        () => attackData(),
        () => '',
        vi.fn(),
      ),
    ).toBe(false);
  });
});

describe('TargetFlow: a spell', () => {
  it('hands out the darts of the lowest slot, a tap each, and gives the sheet the count of each target', () => {
    const open = vi.fn();
    const { flow: f, mode } = flow();
    expect(
      f.cast(
        () => castData(),
        () => '',
        'darts',
        open,
      ),
    ).toBe(true);
    expect(mode.session()?.rule).toMatchObject({ kind: 'darts', max: 3 });
    expect(mode.marks()?.map((m) => m.id)).toEqual(['1', '2']);
    mode.tap('1');
    mode.tap('1');
    mode.tap('2');
    mode.confirm();
    expect(open).toHaveBeenCalledWith({
      chosen: [],
      dealt: new Map([
        ['1', 2],
        ['2', 1],
      ]),
    });
  });

  it('chooses one creature for a spell with one target', () => {
    const open = vi.fn();
    const { flow: f, mode } = flow();
    const data = castData({
      spellKey: 'spell:cure-wounds',
      targets: create(SpellTargetsSchema, {
        spellKey: 'spell:cure-wounds',
        maxTargets: 1,
        targets: [who('1'), who('me', { label: 'Pensantus' })],
      }),
    });
    expect(
      f.cast(
        () => data,
        () => '',
        'heal',
        open,
      ),
    ).toBe(true);
    expect(mode.marks()?.map((m) => m.label)).toEqual(['Goblin 1', 'Pensantus (você)']);
    expect(mode.session()?.foe).toBe(false);
    mode.tap('me');
    mode.confirm();
    expect(open).toHaveBeenCalledWith({ chosen: ['me'], dealt: new Map() });
  });

  it('lists the caster, as "(você)", among the rows of a spell attack (#1210)', () => {
    const { flow: f, mode } = flow();
    const data = castData({
      spellKey: 'spell:guiding-bolt',
      targets: create(SpellTargetsSchema, {
        spellKey: 'spell:guiding-bolt',
        maxTargets: 1,
        targets: [who('1'), who('me', { label: 'Pensantus' })],
      }),
    });
    expect(
      f.cast(
        () => data,
        () => '',
        'attack',
        vi.fn(),
      ),
    ).toBe(true);
    expect(mode.marks()?.map((m) => m.label)).toEqual(['Goblin 1', 'Pensantus (você)']);
  });

  it('lists the caster, as "(você)", among the rows of a cantrip attack, and the hint says "inimigo"', () => {
    const { flow: f, mode } = flow();
    const data = { ...attackData([who('1'), who('me', { label: 'Pensantus' })]), attackerId: 'me' };
    expect(
      f.attack(
        () => data as unknown as AttackSheetData,
        () => '',
        vi.fn(),
      ),
    ).toBe(true);
    expect(mode.marks()?.map((m) => m.label)).toEqual(['Goblin 1', 'Pensantus (você)']);
    expect(mode.session()?.foe).toBe(true);
  });

  it('says "inimigo" for a spell attack whose caster row is not listed', () => {
    const { flow: f, mode } = flow();
    expect(
      f.attack(
        () => ({ ...attackData(), attackerId: 'me' }) as unknown as AttackSheetData,
        () => '',
        vi.fn(),
      ),
    ).toBe(true);
    expect(mode.session()?.foe).toBe(true);
  });

  it('keeps the sheet for an area, a teleport and a spell on the caster', () => {
    const { flow: f } = flow();
    const area = create(SpellTargetsSchema, {
      spellKey: 'spell:fireball',
      maxTargets: 0,
      placement: AreaPlacement.POINT,
      targets: [who('1')],
    });
    expect(
      f.cast(
        () => castData({ targets: area }),
        () => '',
        'save',
        vi.fn(),
      ),
    ).toBe(false);
    expect(
      f.cast(
        () => castData({ targets: undefined }),
        () => '',
        'plain',
        vi.fn(),
      ),
    ).toBe(false);
    const self = create(SpellTargetsSchema, {
      spellKey: 'spell:shield',
      maxTargets: 0,
      targets: [who('me')],
    });
    expect(
      f.cast(
        () => castData({ targets: self }),
        () => '',
        'plain',
        vi.fn(),
      ),
    ).toBe(false);
    const jump = create(SpellTargetsSchema, {
      spellKey: 'spell:misty-step',
      maxTargets: 1,
      teleportRangeFt: 30,
      targets: [who('1')],
    });
    expect(
      f.cast(
        () => castData({ targets: jump }),
        () => '',
        'plain',
        vi.fn(),
      ),
    ).toBe(false);
  });
});

describe('TargetFlow: a grapple or a shove', () => {
  it('offers the creatures at reach, dims the ones that are too big and opens the sheet with the tapped one', () => {
    const open = vi.fn();
    const option = create(ContestAttackOptionSchema, {
      kind: ContestAttackOptionKind.GRAPPLE,
      targets: [
        create(ContestTargetSchema, { combatantId: '1', eligible: true }),
        create(ContestTargetSchema, { combatantId: '2', eligible: false }),
        create(ContestTargetSchema, {
          combatantId: '3',
          eligible: true,
          reason: ContestTargetReason.OUT_OF_REACH,
        }),
      ],
    });
    const { flow: f, mode } = flow();
    expect(
      f.contest(
        () => option,
        () => '',
        'Agarrar',
        (id) => `Goblin ${id}`,
        open,
      ),
    ).toBe(true);
    expect(mode.marks()?.map((m) => [m.id, m.reason])).toEqual([
      ['1', ''],
      ['2', 'grande demais'],
    ]);
    mode.tap('1');
    mode.confirm();
    expect(open).toHaveBeenCalledWith('1');
  });
});

// Magic Weapon (#971): the map refuses, with the cast sheet's own reasons, a creature that cannot bear the spell.
describe('TargetFlow: a spell cast on a weapon', () => {
  const weapon = (eligible: boolean) =>
    create(WeaponChoiceSchema, { key: eligible ? 'longsword' : 'dagger', eligible });

  const data = (master = false, onWeapon = true) =>
    castData({
      spellKey: 'spell:magic-weapon',
      level: 2,
      master,
      state: {
        encounter: () =>
          encounter({
            combatants: [
              combatant({ id: 'me', label: 'Pensantus', characterId: 'pc' }),
              combatant({ id: 'b', label: 'Bartolo', kind: CombatantKind.NPC }),
              combatant({ id: 'r', label: 'Ragna', kind: CombatantKind.PLAYER }),
              combatant({ id: 't', label: 'Toren', kind: CombatantKind.PLAYER }),
            ],
          }),
      },
      targets: create(SpellTargetsSchema, {
        spellKey: 'spell:magic-weapon',
        maxTargets: 1,
        weaponBonuses: onWeapon
          ? [create(WeaponBonusAtSlotSchema, { slotLevel: 2, bonus: 1 })]
          : [],
        targets: [
          who('b', { label: 'Bartolo', weaponChoices: [weapon(true)] }),
          who('r', { label: 'Ragna', weaponChoices: [weapon(false)] }),
          who('t', { label: 'Toren', weaponChoices: [weapon(true)] }),
          who('x', { label: 'Brisa', tooFar: true }),
        ],
      }),
    });

  it('refuses a player a tap on an NPC and on an ally with no weapon that fits, and takes one with it', () => {
    const open = vi.fn();
    const { flow: f, mode } = flow();
    expect(
      f.cast(
        () => data(),
        () => '',
        'plain',
        open,
      ),
    ).toBe(true);
    expect(mode.marks()?.map((m) => [m.id, m.reason])).toEqual([
      ['b', 'Só o mestre escolhe a arma de um NPC'],
      ['r', 'Sem arma que possa receber a magia'],
      ['t', ''],
      ['x', 'fora de alcance'],
    ]);
    mode.tap('b');
    expect(mode.note()?.text).toBe('Bartolo: Só o mestre escolhe a arma de um NPC');
    mode.tap('r');
    expect(mode.note()?.text).toBe('Ragna: Sem arma que possa receber a magia');
    expect(mode.picks()).toEqual([]);
    mode.tap('t');
    mode.confirm();
    expect(open).toHaveBeenCalledWith({ chosen: ['t'], dealt: new Map() });
  });

  it('treats an NPC as an ordinary creature for the master', () => {
    const open = vi.fn();
    const { flow: f, mode } = flow();
    f.cast(
      () => data(true),
      () => '',
      'plain',
      open,
    );
    mode.tap('b');
    mode.confirm();
    expect(open).toHaveBeenCalledWith({ chosen: ['b'], dealt: new Map() });
  });

  it('changes nothing for a spell with no weapon bonus', () => {
    const { flow: f, mode } = flow();
    f.cast(
      () => data(false, false),
      () => '',
      'plain',
      vi.fn(),
    );
    expect(mode.marks()?.map((m) => m.reason)).toEqual(['', '', '', 'fora de alcance']);
  });
});

describe('TargetFlow and the bar: a target out of the rules', () => {
  // jsdom's window is 1024 px wide, where target-bar.ts hides the phone bar.
  let phoneStyle: HTMLStyleElement;
  beforeEach(() => {
    phoneStyle = document.createElement('style');
    phoneStyle.textContent = '.bar { display: block !important; }';
    document.head.appendChild(phoneStyle);
  });
  afterEach(() => phoneStyle.remove());

  const grapple = () =>
    create(ContestAttackOptionSchema, {
      kind: ContestAttackOptionKind.GRAPPLE,
      targets: [
        create(ContestTargetSchema, { combatantId: '1', eligible: true }),
        create(ContestTargetSchema, { combatantId: '2', eligible: false }),
      ],
    });
  const starts = {
    'an attack': (f: TargetFlow) =>
      f.attack(
        () => attackData(),
        () => '',
        vi.fn(),
      ),
    'a grapple': (f: TargetFlow) =>
      f.contest(
        () => grapple(),
        () => '',
        'Agarrar',
        (id) => `Goblin ${id}`,
        vi.fn(),
      ),
  };
  const why = { 'an attack': 'fora de alcance', 'a grapple': 'grande demais' };

  function bar(mode: TargetMode) {
    const fixture = TestBed.createComponent(TargetBar);
    fixture.componentRef.setInput('mode', mode);
    fixture.componentRef.setInput('variant', 'bar');
    const draw = () => {
      fixture.detectChanges();
      const el = fixture.nativeElement as HTMLElement;
      return {
        hint: el.querySelector('.head__hint')!.textContent!.replace(/\s+/g, ' ').trim(),
        confirm: Array.from(el.querySelectorAll('button')).find((b) =>
          b.textContent?.includes('Confirmar'),
        )!,
      };
    };
    return draw;
  }

  for (const name of ['an attack', 'a grapple'] as const) {
    it(`lets the master tap the target of ${name}, and the bar has the gavel and the rule`, () => {
      const { flow: f, mode } = flow({ master: () => true });
      starts[name](f);
      const draw = bar(mode);
      mode.tap('2');
      const drawn = draw();
      expect(drawn.hint).toBe(`gavel Goblin 2: ${why[name]}`);
      expect(drawn.confirm.getAttribute('aria-disabled')).not.toBe('true');
    });

    it(`draws no gavel for the master's legal target of ${name}`, () => {
      const { flow: f, mode } = flow({ master: () => true });
      starts[name](f);
      const draw = bar(mode);
      mode.tap('1');
      expect(draw().hint).not.toContain('gavel');
    });

    it(`leaves the target of ${name} off for a player, with today's words`, () => {
      const { flow: f, mode } = flow();
      starts[name](f);
      const draw = bar(mode);
      mode.tap('2');
      const drawn = draw();
      expect(drawn.hint).toBe(`Goblin 2: ${why[name]}`);
      expect(drawn.confirm.getAttribute('aria-disabled')).toBe('true');
    });
  }
});

describe("TargetFlow: the attacker's side (#1925)", () => {
  const party = (id: string) => combatant({ id, label: id, side: CombatantSide.PARTY });
  const combatants = () => [party('me'), party('2'), combatant({ id: '1', label: '1' })];

  it('marks its own, and a spell attack that lists its caster still aims at an enemy', () => {
    const { flow: f, mode } = flow({ combatants });
    f.attack(
      () => ({ ...attackData([who('1'), who('2'), who('me')]), attackerId: 'me' }),
      () => '',
      vi.fn(),
    );
    expect(mode.marks()?.map((m) => m.ofSide ?? '')).toEqual(['', 'do seu lado', 'do seu lado']);
    expect(mode.words()?.hint).toBe('Toque num inimigo com anel. Aliados ficam sem anel.');
  });

  it('marks nothing on what helps, which the order of the list says', () => {
    const { flow: f, mode } = flow({ combatants });
    f.cast(
      () =>
        castData({
          targets: create(SpellTargetsSchema, {
            targets: [who('me'), who('2'), who('1')],
            darts: [create(DartsAtSlotSchema, { slotLevel: 1, darts: 3 })],
          }),
        }),
      () => '',
      'heal',
      vi.fn(),
    );
    expect(mode.marks()?.some((m) => m.ofSide)).toBe(false);
    expect(mode.session()?.foe).toBe(false);
  });
});
