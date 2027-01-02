import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { MAT_DIALOG_DATA, MatDialogRef } from '@angular/material/dialog';
import { By } from '@angular/platform-browser';
import { create } from '@bufbuild/protobuf';
import { Code, ConnectError } from '@connectrpc/connect';

import { DiceMode, DicePreference } from '../../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import {
  AreaPlacement,
  CombatantKind,
  EncounterBlockedReason,
  EncounterBlockedSchema,
  PreviewSpellAreaResponseSchema,
  SpellTargetsSchema,
  TargetInReachSchema,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import {
  Ability,
  ActionEconomy,
  SpellAreaShape,
} from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { CombatClient } from '../../../../core/combat/combat-client';
import { combatant, encounter } from '../../../../core/combat/combat-testing';
import { SpellCatalog } from '../../../../core/combat/spell-catalog';
import { AreaMap } from '../../../../shared/area-picker/area-map';
import { CastSheet, type CastSheetData } from './cast-sheet';
import { fakeCombatClient } from '../../../../core/combat/combat-client-testing';
import { nextTurn, stubScrollIntoView } from '../../../../../test-settle';

const plain = (t: string | null | undefined) =>
  (t ?? '').replace(/ /g, ' ').replace(/\s+/g, ' ').trim();

const pensantus = combatant({
  id: 'p',
  label: 'Pensantus',
  kind: CombatantKind.PLAYER,
  mine: true,
  col: 2,
  row: 4,
});
const toren = combatant({ id: 't', label: 'Toren', kind: CombatantKind.PLAYER, col: 5, row: 4 });
const goblin = combatant({ id: 'g1', label: 'Goblin 1', col: 6, row: 3 });

const fireballTargets = create(SpellTargetsSchema, {
  spellKey: 'spell:fireball',
  placement: AreaPlacement.POINT,
  areaShape: SpellAreaShape.SPHERE,
  areaSizeFt: 20,
  rangeFt: 150,
  targets: [
    { combatantId: 't', label: 'Toren', distanceFt: 15 },
    { combatantId: 'g1', label: 'Goblin 1', distanceFt: 20 },
  ],
});

const fireball = {
  spell: { level: 3 },
  save: { ability: Ability.DEXTERITY },
  damage: [],
  healBySlotLevel: {},
  higherLevel: [],
};

function preview(targets: { id: string; label: string; ally?: boolean; self?: boolean }[]) {
  return create(PreviewSpellAreaResponseSchema, {
    origin: { col: 6, row: 4 },
    squares: [{ col: 6, row: 4 }],
    coverCounts: true,
    targets: targets.map((t) => ({
      combatantId: t.id,
      label: t.label,
      ally: t.ally ?? false,
      self: t.self ?? false,
      distanceFt: 5,
    })),
  });
}

async function open(
  over: {
    map?: boolean;
    targets?: typeof fireballTargets;
    answer?: ReturnType<typeof preview>;
    castSpell?: ReturnType<typeof vi.fn>;
    grant?: Record<string, unknown>;
    spellKey?: string;
  } = {},
) {
  TestBed.resetTestingModule();
  const previewSpellArea = vi.fn().mockResolvedValue(over.answer ?? preview([]));
  const castSpell =
    over.castSpell ??
    vi.fn().mockResolvedValue({
      encounter: encounter({ combatants: [pensantus, toren, goblin], currentCombatantId: 'p' }),
      cast: { targets: [], pendingDamages: [], metamagicKeys: [], slot: { level: 3, pact: false } },
      summoned: [],
    });
  const data = {
    campaignId: 'c',
    encounterId: 'enc',
    casterId: 'p',
    round: 2,
    spellKey: over.spellKey ?? 'spell:fireball',
    name: 'Bola de Fogo',
    level: 3,
    concentration: false,
    cantripDice: '',
    economy: ActionEconomy.ACTION,
    slots: [{ level: 3, free: 2, pact: false }],
    usage: [{ level: 3, total: 2, used: 0 }],
    pact: null,
    targets: over.targets ?? fireballTargets,
    grant: over.grant,
    shieldFree: null,
    shieldName: '',
    attackBonus: 0,
    diceMode: DiceMode.PLAYERS_CHOOSE,
    preference: DicePreference.APP,
    state: {
      encounter: signal(
        encounter({ combatants: [pensantus, toren, goblin], currentCombatantId: 'p' }),
      ),
      apply: vi.fn(),
    },
    map:
      over.map === false
        ? null
        : {
            image: { url: 'cave.png', width: 1200, height: 800 },
            mapName: 'A caverna',
            columns: 12,
            rows: 8,
            layers: null,
            fog: null,
          },
  } as unknown as CastSheetData;
  TestBed.configureTestingModule({
    providers: [
      { provide: CombatClient, useValue: fakeCombatClient({ castSpell, previewSpellArea }) },
      { provide: SpellCatalog, useValue: { details: () => Promise.resolve(fireball) } },
      { provide: MAT_DIALOG_DATA, useValue: data },
      { provide: MatDialogRef, useValue: { close: vi.fn() } },
    ],
  });
  const fixture = TestBed.createComponent(CastSheet);
  const settle = async () => {
    for (let i = 0; i < 3; i++) {
      fixture.detectChanges();
      await fixture.whenStable();
    }
    fixture.detectChanges();
  };
  await settle();
  const el = fixture.nativeElement as HTMLElement;
  const button = (label: string) =>
    Array.from(el.querySelectorAll<HTMLButtonElement>('button')).find((b) =>
      plain(b.textContent).includes(label),
    );
  const placeAt = async (col: number, row: number) => {
    const map = fixture.debugElement.query(By.directive(AreaMap)).componentInstance as AreaMap;
    map.place.emit({ kind: 'point', square: { col, row } });
    await settle();
  };
  return { fixture, el, button, placeAt, settle, castSpell, previewSpellArea };
}

describe('CastSheet: an area spell placed on the map', () => {
  it('opens on the map, "Onde ela explode", with "Confirmar local" off and its reason, asking nothing yet', async () => {
    const { el, button, previewSpellArea } = await open();
    expect(plain(el.textContent)).toContain('Onde ela explode');
    expect(el.querySelector('[role="application"]')?.getAttribute('aria-label')).toBe(
      'Mapa: escolha o ponto da Bola de Fogo',
    );
    expect(button('Confirmar local')?.getAttribute('aria-disabled')).toBe('true');
    expect(plain(el.textContent)).toContain('Toque no mapa para escolher o ponto.');
    expect(plain(el.querySelector('.frame__sub')?.textContent)).toContain('esfera de 6 m de raio');
    expect(el.querySelector('app-cast-targets')).toBeNull();
    expect(previewSpellArea).not.toHaveBeenCalled();
  });

  it('asks the server once placed, then lists who is inside with the ally warning, and casts with the area', async () => {
    const { el, button, placeAt, settle, castSpell, previewSpellArea } = await open({
      answer: preview([
        { id: 't', label: 'Toren', ally: true },
        { id: 'g1', label: 'Goblin 1' },
      ]),
    });
    const regions = new Set(el.querySelectorAll('.mr-live[role="status"]'));
    expect(el.querySelector('app-area-notice')).toBeNull();
    await placeAt(6, 4);
    const warned = el.querySelector('app-area-notice')!;
    expect(regions.has(warned.parentElement!)).toBe(true);
    expect(warned.querySelector('.mr-notice')?.hasAttribute('role')).toBe(false);
    expect(previewSpellArea).toHaveBeenCalledWith(
      'c',
      'enc',
      'p',
      'spell:fireball',
      { level: 3, pact: false },
      { origin: { col: 6, row: 4 } },
    );
    button('Confirmar local')!.click();
    await settle();
    expect(plain(el.textContent)).toContain('Quem está na área');
    expect(warned.isConnected).toBe(true);
    expect(plain(warned.textContent)).toContain('Toren está na área.');
    expect(el.querySelectorAll('app-area-list li.row')).toHaveLength(2);
    expect(document.activeElement?.closest('app-area-step')).not.toBeNull();
    button('Conjurar Bola de Fogo')!.click();
    await settle();
    expect(castSpell).toHaveBeenCalledTimes(1);
    const call = castSpell.mock.calls[0] as unknown[];
    expect(call[5]).toEqual([]);
    expect(call[12]).toEqual({ area: { origin: { col: 6, row: 4 } } });
    expect(plain(el.querySelector('.frame__title')?.textContent)).toBe('Bola de Fogo conjurada');
    expect(button('Voltar à sua vez')).toBeDefined();
  });

  it('sends a retry of the same cast with the same key', async () => {
    const castSpell = vi
      .fn()
      .mockRejectedValueOnce(new ConnectError('lost', Code.Unavailable))
      .mockResolvedValue({
        encounter: encounter(),
        cast: { targets: [], pendingDamages: [], metamagicKeys: [] },
        summoned: [],
      });
    const { button, placeAt, settle } = await open({
      castSpell,
      answer: preview([{ id: 'g1', label: 'Goblin 1' }]),
    });
    await placeAt(6, 4);
    button('Confirmar local')!.click();
    await settle();
    button('Conjurar Bola de Fogo')!.click();
    await settle();
    button('Conjurar Bola de Fogo')!.click();
    await settle();
    expect(castSpell).toHaveBeenCalledTimes(2);
    expect(castSpell.mock.calls[1][7]).toBe(castSpell.mock.calls[0][7]);
  });

  it('asks in place when nobody the caster sees is inside, with the focus on "Mudar o local"', async () => {
    const { el, button, placeAt, settle, castSpell } = await open({ answer: preview([]) });
    await placeAt(6, 4);
    const regions = new Set(el.querySelectorAll('.mr-live[role="status"]'));
    button('Confirmar local')!.click();
    await settle();
    const notice = el.querySelector('app-area-notice')!;
    expect(regions.has(notice.parentElement!)).toBe(true);
    expect(plain(notice.textContent)).toContain(
      'Ninguém que você vê está na área. A magia gasta o espaço de 3º nível e a sua ação mesmo assim.',
    );
    expect(button('Conjurar Bola de Fogo')).toBeUndefined();
    expect(plain(document.activeElement?.textContent)).toContain('Mudar o local');
    expect(castSpell).not.toHaveBeenCalled();
    button('Conjurar mesmo assim')!.click();
    await settle();
    expect(castSpell).toHaveBeenCalledTimes(1);
  });

  it('says no slot is spent when the area is cast through a grant', async () => {
    const { el, button, placeAt, settle } = await open({
      answer: preview([]),
      grant: { sourceKey: 'feat:graca@mesa', alsoWithSlot: false, castLevel: 4 },
    });
    await placeAt(6, 4);
    button('Confirmar local')!.click();
    await settle();
    const text = plain(el.querySelector('app-area-notice')!.textContent);
    expect(text).toContain(
      'Ninguém que você vê está na área. A magia gasta a sua ação mesmo assim.',
    );
    expect(text).not.toContain('espaço');
  });

  it('"Mudar o local" goes back to the map with the point where it was, nothing spent', async () => {
    const { el, button, placeAt, settle, castSpell } = await open({
      answer: preview([{ id: 'g1', label: 'Goblin 1' }]),
    });
    await placeAt(6, 4);
    button('Confirmar local')!.click();
    await settle();
    button('Mudar o local')!.click();
    await settle();
    expect(plain(el.textContent)).toContain('Onde ela explode');
    expect(button('Confirmar local')?.getAttribute('aria-disabled')).not.toBe('true');
    expect(castSpell).not.toHaveBeenCalled();
  });
});

describe('CastSheet: an area spell around the caster', () => {
  const around = (keepsArea: boolean) =>
    create(SpellTargetsSchema, {
      spellKey: 'spell:fireball',
      placement: AreaPlacement.CASTER,
      areaShape: SpellAreaShape.SPHERE,
      areaSizeFt: 15,
      keepsArea,
    });

  async function cast(keepsArea: boolean) {
    const opened = await open({
      targets: around(keepsArea),
      answer: preview([{ id: 'g1', label: 'Goblin 1' }]),
    });
    // A sphere around the caster has nothing to place: the list opens by itself.
    await nextTurn();
    await opened.settle();
    opened.button('Conjurar Bola de Fogo')!.click();
    await opened.settle();
    return opened;
  }

  it("sends the caster's own square when the spell keeps its area, in the preview and in the cast", async () => {
    const { castSpell, previewSpellArea } = await cast(true);
    expect(previewSpellArea.mock.calls[0][5]).toEqual({ origin: { col: 2, row: 4 } });
    expect((castSpell.mock.calls[0] as unknown[])[12]).toEqual({
      area: { origin: { col: 2, row: 4 } },
    });
  });

  it('sends no point for a spell that keeps no area', async () => {
    const { castSpell, previewSpellArea } = await cast(false);
    expect(previewSpellArea.mock.calls[0][5]).toBeNull();
    expect((castSpell.mock.calls[0] as unknown[])[12]).toEqual({ area: null });
  });
});

describe('CastSheet: a cast that lays a zone and hits nobody', () => {
  const inside = preview([
    { id: 'p', label: 'Pensantus', self: true, ally: true },
    { id: 't', label: 'Toren', ally: true },
  ]);

  const silent = (el: HTMLElement) => {
    const text = plain(el.textContent);
    expect(text).not.toContain('atinge você');
    expect(text).not.toContain('está na área.');
    expect(text).not.toContain('atinge aliados');
    expect(text).not.toContain('é aliado');
    expect(el.querySelector('app-area-notice')).toBeNull();
  };
  const note = (el: HTMLElement) => plain(el.querySelector('[role="note"] strong')?.textContent);

  it('around the caster: no warning, the neutral note, the caster in the list, no cover', async () => {
    const { el, button, settle } = await open({
      targets: create(SpellTargetsSchema, {
        spellKey: 'spell:fireball',
        placement: AreaPlacement.CASTER,
        areaShape: SpellAreaShape.SPHERE,
        areaSizeFt: 15,
        keepsArea: true,
        castHitsNobody: true,
      }),
      answer: inside,
    });
    await nextTurn();
    await settle();
    silent(el);
    expect(note(el)).toBe('A conjuração não atinge ninguém.');
    const list = plain(el.querySelector('app-area-list')?.textContent);
    expect(list).toContain('Pensantus (você)');
    expect(list).not.toContain('cobertura');
    expect(list).not.toContain('· a');
    expect(button('Conjurar Bola de Fogo')).toBeDefined();
  });

  it('at a point: no warning on either step', async () => {
    const { el, button, placeAt, settle } = await open({
      targets: create(SpellTargetsSchema, { ...fireballTargets, castHitsNobody: true }),
      answer: inside,
    });
    await placeAt(6, 4);
    silent(el);
    button('Confirmar local')!.click();
    await settle();
    silent(el);
    expect(note(el)).toBe('A conjuração não atinge ninguém.');
    expect(plain(el.querySelector('app-area-list')?.textContent)).toContain('a 1,5 m do ponto');
  });

  it('with nobody seen inside, asks as before and keeps the note after it', async () => {
    const { el, button, placeAt, settle } = await open({
      targets: create(SpellTargetsSchema, { ...fireballTargets, castHitsNobody: true }),
    });
    await placeAt(6, 4);
    button('Confirmar local')!.click();
    await settle();
    expect(plain(el.textContent)).toContain('Ninguém que você vê está na área.');
    expect(note(el)).toBe('A conjuração não atinge ninguém.');
    expect(button('Conjurar mesmo assim')).toBeDefined();
  });
});

describe('CastSheet: the first step of an area at a point', () => {
  const at = (keepsArea: boolean, areaShape = SpellAreaShape.SPHERE) =>
    create(SpellTargetsSchema, { ...fireballTargets, areaShape, keepsArea });

  it('says where it appears for an area that stays, a sphere or a square', async () => {
    for (const shape of [SpellAreaShape.SPHERE, SpellAreaShape.CUBE]) {
      const { el } = await open({ targets: at(true, shape) });
      expect(plain(el.textContent)).toContain('Onde ela aparece');
      expect(plain(el.textContent)).not.toContain('Onde ela explode');
    }
  });

  it('says where it explodes for a sphere that hits once', async () => {
    const { el } = await open({ targets: at(false) });
    expect(plain(el.textContent)).toContain('Onde ela explode');
  });

  it('says where it appears for a square that hits once, which nothing makes explode', async () => {
    const { el } = await open({ targets: at(false, SpellAreaShape.CUBE) });
    expect(plain(el.textContent)).toContain('Onde ela aparece');
    expect(plain(el.textContent)).not.toContain('Onde ela explode');
  });
});

describe('CastSheet: an area spell without a map', () => {
  it('says a cast that hits nobody with the list, once', async () => {
    const { el } = await open({
      map: false,
      targets: create(SpellTargetsSchema, { ...fireballTargets, castHitsNobody: true }),
    });
    const notes = el.querySelectorAll('[role="note"]');
    expect(notes).toHaveLength(1);
    expect(plain(notes[0].textContent)).toContain('A conjuração não atinge ninguém.');
  });

  const headings: [string, string, Record<string, unknown>][] = [
    ['a spell that asks at the cast', 'spell:web', { keepsArea: true }],
    ['a spell that hits nobody', 'spell:moonbeam', { keepsArea: true, castHitsNobody: true }],
    ['a wall', 'spell:wall-of-fire', { keepsArea: true }],
  ];
  it.each(headings)('heads the list of %s "Quem está na área"', async (_name, spellKey, over) => {
    const { el } = await open({
      map: false,
      spellKey,
      targets: create(SpellTargetsSchema, { ...fireballTargets, ...over }),
    });
    expect(plain(el.querySelector('app-cast-targets .cap')?.textContent)).toBe(
      'Quem está na área (pode ser ninguém)',
    );
  });

  it('heads the list of a sphere with who is near it', async () => {
    const { el } = await open({
      map: false,
      spellKey: 'spell:flaming-sphere',
      targets: create(SpellTargetsSchema, {
        ...fireballTargets,
        keepsArea: true,
        castHitsNobody: true,
        nearFt: 5,
      }),
    });
    expect(plain(el.querySelector('app-cast-targets .cap')?.textContent)).toBe(
      'Quem você vê perto dela',
    );
  });

  it('keeps the list, and asks in place when nobody is ticked ("Ninguém está marcado.")', async () => {
    const { el, button, settle, castSpell } = await open({ map: false });
    expect(el.querySelector('[role="application"]')).toBeNull();
    expect(plain(el.textContent)).toContain('Quem a magia atinge (pode ser ninguém)');
    const regions = new Set(el.querySelectorAll('.mr-live[role="status"]'));
    expect(regions.size).toBeGreaterThan(0);
    expect([...regions].every((r) => !r.querySelector('.mr-notice'))).toBe(true);
    button('Conjurar Bola de Fogo')!.click();
    await settle();
    expect(castSpell).not.toHaveBeenCalled();
    const notice = el.querySelector('.mr-live[role="status"] .mr-notice')!;
    expect(regions.has(notice.parentElement!)).toBe(true);
    expect(notice.hasAttribute('role')).toBe(false);
    expect(plain(notice.querySelector('p')?.textContent)).toBe(
      'Ninguém está marcado. A magia gasta o espaço de 3º nível e a sua ação mesmo assim.',
    );
    expect(plain(document.activeElement?.textContent)).toBe('Voltar à lista');
    button('Voltar à lista')!.click();
    await settle();
    expect(el.querySelector('.mr-live .mr-notice')).toBeNull();
    button('Conjurar Bola de Fogo')!.click();
    await settle();
    button('Conjurar mesmo assim')!.click();
    await settle();
    expect(castSpell).toHaveBeenCalledTimes(1);
    expect((castSpell.mock.calls[0] as unknown[])[5]).toEqual([]);
  });
});

describe('CastSheet: Flaming Sphere', () => {
  const sphereTargets = create(SpellTargetsSchema, {
    spellKey: 'spell:flaming-sphere',
    placement: AreaPlacement.POINT,
    areaShape: SpellAreaShape.SPHERE,
    areaSizeFt: 5,
    rangeFt: 60,
    keepsArea: true,
    castHitsNobody: true,
    nearFt: 5,
  });

  it('says where it appears, lists who is near with no ally warning and asks no confirmation of nobody', async () => {
    const { el, button, placeAt, settle } = await open({
      targets: sphereTargets,
      answer: preview([{ id: 't', label: 'Toren', ally: true }]),
    });
    expect(plain(el.textContent)).toContain('Onde ela aparece');
    expect(plain(el.textContent)).toContain('Toque num espaço livre a até 18 m de você.');
    await placeAt(6, 4);
    button('Confirmar local')!.click();
    await settle();
    const text = plain(el.textContent);
    expect(text).toContain('Quem está perto dela');
    expect(plain(el.querySelector('app-area-list')?.textContent)).toContain(
      'Quem você vê perto dela',
    );
    expect(text).toContain('a 1,5 m da esfera');
    expect(text).toContain('Aliado');
    expect(el.querySelector('app-area-notice')).toBeNull();
    expect(plain(el.querySelector('[role="note"]')?.textContent)).toContain(
      'A conjuração não atinge ninguém. Quem terminar o turno a até 1,5 m da esfera faz o teste.',
    );
  });

  it('with nobody near, says so and casts without "mesmo assim"', async () => {
    const { el, button, placeAt, settle } = await open({ targets: sphereTargets });
    await placeAt(6, 4);
    button('Confirmar local')!.click();
    await settle();
    expect(plain(el.querySelector('app-area-list')?.textContent)).toContain(
      'Ninguém que você vê está perto dela.',
    );
    expect(plain(el.textContent)).not.toContain('na área');
    expect(button('Conjurar mesmo assim')).toBeUndefined();
    expect(button('Conjurar Bola de Fogo')).toBeDefined();
  });

  it('after the cast, counts nobody and does not leave the effect to the master', async () => {
    const { el, button, placeAt, settle } = await open({ targets: sphereTargets });
    await placeAt(6, 4);
    button('Confirmar local')!.click();
    await settle();
    button('Conjurar Bola de Fogo')!.click();
    await settle();
    const text = plain(el.textContent);
    expect(text).toContain('conjurada');
    expect(text).not.toContain('0 criaturas');
    expect(text).not.toContain('o mestre resolve o efeito');
  });

  it('goes back to the map when the cast refuses the square', async () => {
    const scroll = stubScrollIntoView();
    const castSpell = vi.fn().mockRejectedValue(
      new ConnectError('held', Code.FailedPrecondition, undefined, [
        {
          desc: EncounterBlockedSchema,
          value: create(EncounterBlockedSchema, {
            reason: EncounterBlockedReason.SQUARE_OCCUPIED,
            combatantIds: ['g1'],
          }),
        },
      ]),
    );
    const { el, button, placeAt, settle } = await open({ targets: sphereTargets, castSpell });
    await placeAt(6, 4);
    button('Confirmar local')!.click();
    await settle();
    button('Conjurar Bola de Fogo')!.click();
    await settle();
    expect(plain(el.querySelector('[role="alert"]')?.textContent)).toContain(
      'Goblin 1 está nesse espaço. Escolha um espaço livre.',
    );
    expect(button('Confirmar local')!.getAttribute('aria-disabled')).toBe('true');
    // The map pushes the notice below the fold of the sheet.
    expect(scroll).toHaveBeenCalledWith({ block: 'nearest' });
  });

  it('words the list as near, not inside, without a map', async () => {
    const { el } = await open({
      map: false,
      targets: create(SpellTargetsSchema, {
        ...sphereTargets,
        placement: AreaPlacement.UNSPECIFIED,
        targets: [create(TargetInReachSchema, { combatantId: 'g1', label: 'Goblin 1' })],
      }),
    });
    const text = plain(el.textContent);
    expect(text).toContain('Quem você vê perto dela');
    expect(text).toContain('Quem terminar o turno a até 1,5 m da esfera faz o teste.');
    expect(text).not.toContain('na área');
  });
});
