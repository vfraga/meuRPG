import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { MAT_DIALOG_DATA, MatDialogRef } from '@angular/material/dialog';
import { By } from '@angular/platform-browser';
import { create } from '@bufbuild/protobuf';
import { Code, ConnectError } from '@connectrpc/connect';

import { HiddenAreaHitRule } from '../../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import {
  AreaPlacement,
  CombatantKind,
  EncounterBlockedReason,
  EncounterBlockedSchema,
  EncounterStatus,
  ReactionWaitSchema,
  PreviewSpellAreaResponseSchema,
  ReactionKind,
  SpellTargetsSchema,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import { ActionEconomy, SpellAreaShape } from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { TableRulesClient } from '../../../../core/campaigns/table-rules';
import { CastHeld } from '../../../../core/combat/cast-wait';
import { CombatState } from '../../../../core/combat/combat-state';
import { CombatClient } from '../../../../core/combat/combat-client';
import { slotRows } from '../../../../core/combat/cast-flow';
import { combatant, encounter, reactionWindow } from '../../../../core/combat/combat-testing';
import { SpellCatalog } from '../../../../core/combat/spell-catalog';
import { AreaMap } from '../../../../shared/area-picker/area-map';
import { MasterAreaCast } from './master-area-cast';
import type { MasterAreaCastData } from './master-area-cast-data';
import { fakeCombatClient } from '../../../../core/combat/combat-client-testing';
import { MasterRule } from '../../../../../gen/meurpg/play/v1/rule_warning_pb';
import { answerWarnings, warningError } from '../../../../shared/rule-warning/rule-warning-testing';
import { nextTurn } from '../../../../../test-settle';

const plain = (t: string | null | undefined) =>
  (t ?? '').replace(/ /g, ' ').replace(/\s+/g, ' ').trim();

const zuk = combatant({ id: 'z', label: 'Zuk', col: 8, row: 1 });
const toren = combatant({ id: 't', label: 'Toren', kind: CombatantKind.PLAYER, col: 5, row: 4 });
const g3 = combatant({ id: 'g3', label: 'Goblin 3', hidden: true, col: 6, row: 5 });

async function open(
  rule: HiddenAreaHitRule,
  hiddenInside: boolean,
  grantedBy = '',
  slotless = false,
  send?: ReturnType<typeof vi.fn>,
  over: Partial<MasterAreaCastData> = {},
) {
  TestBed.resetTestingModule();
  const castSpell =
    send ?? vi.fn().mockResolvedValue({ encounter: encounter(), cast: { targets: [] } });
  const previewSpellArea = vi.fn().mockResolvedValue(
    create(PreviewSpellAreaResponseSchema, {
      origin: { col: 6, row: 4 },
      coverCounts: true,
      targets: [
        { combatantId: 't', label: 'Toren' },
        ...(hiddenInside
          ? [{ combatantId: 'g3', label: 'Goblin 3', ally: true, hidden: true }]
          : []),
      ],
    }),
  );
  const close = vi.fn();
  const data: MasterAreaCastData = {
    campaignId: 'c',
    encounterId: 'enc',
    caster: zuk,
    spellKey: 'spell:fireball',
    grantedBy,
    name: 'Bola de Fogo',
    level: slotless ? 4 : 3,
    slot: slotless ? null : { level: 3, pact: false },
    economy: ActionEconomy.ACTION,
    targets: create(SpellTargetsSchema, {
      placement: AreaPlacement.POINT,
      areaShape: SpellAreaShape.SPHERE,
      areaSizeFt: 20,
      rangeFt: 150,
    }),
    map: {
      image: { url: 'cave.png', width: 1200, height: 800 },
      mapName: 'A caverna',
      columns: 12,
      rows: 8,
      layers: null,
      fog: null,
    },
    state: {
      encounter: signal(encounter({ combatants: [zuk, toren, g3] })),
      apply: vi.fn(),
    } as never,
    ...over,
  };
  TestBed.configureTestingModule({
    providers: [
      { provide: CombatClient, useValue: fakeCombatClient({ castSpell, previewSpellArea }) },
      { provide: SpellCatalog, useValue: { details: () => Promise.resolve(null) } },
      {
        provide: TableRulesClient,
        useValue: { get: () => Promise.resolve({ saved: { hiddenAreaHits: rule } }) },
      },
      { provide: MAT_DIALOG_DATA, useValue: data },
      { provide: MatDialogRef, useValue: { close } },
    ],
  });
  const fixture = TestBed.createComponent(MasterAreaCast);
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
    )!;
  const regions = new Set(el.querySelectorAll('.mr-live[role="status"]'));
  // A sphere around the caster has nothing to place: the list is already open.
  if (data.targets.placement !== AreaPlacement.CASTER) {
    const map = fixture.debugElement.query(By.directive(AreaMap)).componentInstance as AreaMap;
    map.place.emit({ kind: 'point', square: { col: 6, row: 4 } });
    await settle();
    button('Confirmar local').click();
    await settle();
  } else {
    await nextTurn();
    await settle();
  }
  return { el, button, settle, castSpell, previewSpellArea, close, regions };
}

describe("MasterAreaCast: the master casts an NPC's area spell", () => {
  it('names the caster, lists everyone with the hidden one marked, and starts the switch on for "Revelar"', async () => {
    const { el, button, settle, castSpell, close, regions } = await open(
      HiddenAreaHitRule.REVEAL,
      true,
    );
    const notice = el.querySelector('app-area-notice')!;
    expect(regions.has(notice.parentElement!)).toBe(true);
    expect(notice.querySelector('.mr-notice')?.hasAttribute('role')).toBe(false);
    expect(plain(el.querySelector('.frame__title')?.textContent)).toBe('Zuk conjura Bola de Fogo');
    expect(plain(el.textContent)).toContain('2 criaturas · 1 escondida');
    expect(plain(el.textContent)).toContain('Goblin 3 é aliado do Zuk.');
    expect(plain(el.querySelector('app-area-list')?.textContent)).toContain('Escondido');
    const sw = el.querySelector<HTMLButtonElement>('[role="switch"]')!;
    expect(sw.getAttribute('aria-checked')).toBe('true');
    expect(plain(el.textContent)).toContain(
      'Goblin 3 aparece para os jogadores depois da magia. Começa na regra da mesa (“Revelar”).',
    );
    button('Conjurar Bola de Fogo').click();
    await settle();
    expect(castSpell.mock.calls[0][12]).toEqual({
      area: { origin: { col: 6, row: 4 } },
      revealHidden: true,
    });
    expect(close).toHaveBeenCalledWith(true);
  });

  it('for a cast that lays a zone and hits nobody: no ally warning, the neutral note', async () => {
    const silent = create(SpellTargetsSchema, {
      placement: AreaPlacement.POINT,
      areaShape: SpellAreaShape.SPHERE,
      areaSizeFt: 20,
      rangeFt: 150,
      castHitsNobody: true,
    });
    const { el } = await open(HiddenAreaHitRule.REVEAL, true, '', false, undefined, {
      targets: silent,
    });
    const text = plain(el.textContent);
    expect(text).not.toContain('é aliado');
    expect(text).not.toContain('atinge todos');
    expect(text).not.toContain('cobertura');
    expect(el.querySelector('app-area-notice')).toBeNull();
    expect(plain(el.querySelector('[role="note"] strong')?.textContent)).toBe(
      'A conjuração não atinge ninguém.',
    );
  });

  it('starts the switch off for "Manter escondidas", and sends what the master turned it to', async () => {
    const { el, button, settle, castSpell } = await open(HiddenAreaHitRule.KEEP_HIDDEN, true);
    const sw = el.querySelector<HTMLButtonElement>('[role="switch"]')!;
    expect(sw.getAttribute('aria-checked')).toBe('false');
    sw.click();
    await settle();
    expect(sw.getAttribute('aria-checked')).toBe('true');
    button('Conjurar Bola de Fogo').click();
    await settle();
    expect(castSpell.mock.calls[0][12].revealHidden).toBe(true);
  });

  it('starts the switch on for "Perguntar a cada vez": the master decides here', async () => {
    const { el } = await open(HiddenAreaHitRule.ASK, true);
    expect(el.querySelector('[role="switch"]')?.getAttribute('aria-checked')).toBe('true');
  });

  it('has no switch and leaves the reveal out when no hidden creature is inside', async () => {
    const { el, button, settle, castSpell } = await open(HiddenAreaHitRule.KEEP_HIDDEN, false);
    expect(el.querySelector('[role="switch"]')).toBeNull();
    button('Conjurar Bola de Fogo').click();
    await settle();
    expect(castSpell.mock.calls[0][12].revealHidden).toBeUndefined();
  });

  it("previews and casts through the grant the spell is the NPC's through, with granted_by", async () => {
    const { button, settle, castSpell, previewSpellArea } = await open(
      HiddenAreaHitRule.KEEP_HIDDEN,
      false,
      'trait:inato',
    );
    expect(previewSpellArea.mock.calls.at(-1)?.[6]).toBe('trait:inato');
    button('Conjurar Bola de Fogo').click();
    await settle();
    expect(castSpell.mock.calls[0][12]).toMatchObject({ grantedBy: 'trait:inato' });
  });

  it('previews and casts a grant that allows no slot with a null slot', async () => {
    const { button, settle, castSpell, previewSpellArea, el } = await open(
      HiddenAreaHitRule.KEEP_HIDDEN,
      false,
      'trait:inato',
      true,
    );
    expect(previewSpellArea.mock.calls.at(-1)?.[4]).toBeNull();
    expect(plain(el.textContent)).not.toContain('espaço de');
    button('Conjurar Bola de Fogo').click();
    await settle();
    expect(castSpell.mock.calls[0][4]).toBeNull();
  });

  it("sends the NPC's own square for a spell that keeps an area around it", async () => {
    const around = create(SpellTargetsSchema, {
      placement: AreaPlacement.CASTER,
      areaShape: SpellAreaShape.SPHERE,
      areaSizeFt: 15,
      keepsArea: true,
    });
    const { button, settle, castSpell, previewSpellArea } = await open(
      HiddenAreaHitRule.REVEAL,
      false,
      '',
      false,
      undefined,
      { targets: around },
    );
    expect(previewSpellArea.mock.calls[0][5]).toEqual({ origin: { col: 8, row: 1 } });
    button('Conjurar Bola de Fogo').click();
    await settle();
    expect(castSpell.mock.calls[0][12]).toMatchObject({ area: { origin: { col: 8, row: 1 } } });
  });

  it('the warning: "Cancelar" casts nothing and keeps the list, a yes sends the same cast with the listed rules', async () => {
    const warned = warningError([MasterRule.ACTION_USED]);
    const send = vi
      .fn()
      .mockRejectedValueOnce(warned)
      .mockRejectedValueOnce(warned)
      .mockResolvedValue({ encounter: encounter(), cast: { targets: [] } });
    const { el, button, settle, close } = await open(
      HiddenAreaHitRule.KEEP_HIDDEN,
      true,
      '',
      false,
      send,
    );
    answerWarnings(false, true);
    const sw = () => el.querySelector<HTMLButtonElement>('[role="switch"]')!;
    sw().click();
    await settle();

    button('Conjurar Bola de Fogo').click();
    await nextTurn();
    await settle();
    expect(send).toHaveBeenCalledTimes(1);
    expect(el.querySelector('[role="alert"]')).toBeNull();
    expect(sw().getAttribute('aria-checked')).toBe('true');
    expect(close).not.toHaveBeenCalled();

    button('Conjurar Bola de Fogo').click();
    await nextTurn();
    await settle();
    expect(send).toHaveBeenCalledTimes(3);
    const [asked, sent] = [send.mock.calls[1], send.mock.calls[2]];
    expect(sent.slice(0, 7)).toEqual(asked.slice(0, 7));
    expect(sent.slice(8, 12)).toEqual(asked.slice(8, 12));
    expect(sent[12]).toEqual({ ...asked[12], confirmedRules: [MasterRule.ACTION_USED] });
    expect(close).toHaveBeenCalledWith(true);
  });

  const rows = slotRows(
    3,
    [{ level: 4, pact: false, free: 1 } as never, { level: 5, pact: false, free: 1 } as never],
    [
      { level: 3, total: 3, used: 3 },
      { level: 4, total: 2, used: 1 },
      { level: 5, total: 1, used: 0 },
    ],
  );
  const npcSlots = { slot: { level: 4, pact: false }, slotRows: rows };

  it("offers the NPC's slots above the map, the empty ones dashed, and casts with the picked one", async () => {
    const { el, button, settle, castSpell, previewSpellArea } = await open(
      HiddenAreaHitRule.REVEAL,
      false,
      '',
      false,
      undefined,
      npcSlots,
    );
    const picker = el.querySelector('.col app-slot-picker')!;
    expect(picker.compareDocumentPosition(el.querySelector('app-area-map')!)).toBe(
      Node.DOCUMENT_POSITION_FOLLOWING,
    );
    const radios = () => Array.from(picker.querySelectorAll<HTMLInputElement>('input'));
    expect(radios().map((r) => [r.disabled, r.checked])).toEqual([
      [true, false],
      [false, true],
      [false, false],
    ]);
    expect(previewSpellArea.mock.calls.at(-1)?.[4]).toEqual({ level: 4, pact: false });
    radios()[2].click();
    await settle();
    expect(plain(el.textContent)).toContain('espaço de 5º nível');
    button('Conjurar Bola de Fogo').click();
    await settle();
    expect(castSpell.mock.calls[0][4]).toEqual({ level: 5, pact: false });
  });

  const radios = (el: HTMLElement) =>
    Array.from(el.querySelectorAll<HTMLInputElement>('app-slot-picker input'));
  const answer = (...labels: string[]) =>
    create(PreviewSpellAreaResponseSchema, {
      origin: { col: 6, row: 4 },
      targets: labels.map((label) => ({ combatantId: label, label, hidden: true })),
    });
  const fog = (): Partial<MasterAreaCastData> => ({
    spellKey: 'spell:fog-cloud',
    name: 'Névoa Obscurecente',
    level: 1,
    slot: { level: 1, pact: false },
    slotRows: slotRows(
      1,
      [{ level: 1, pact: false, free: 1 } as never, { level: 3, pact: false, free: 1 } as never],
      [
        { level: 1, total: 1, used: 0 },
        { level: 3, total: 1, used: 0 },
      ],
    ),
    targets: create(SpellTargetsSchema, {
      placement: AreaPlacement.POINT,
      areaShape: SpellAreaShape.SPHERE,
      areaSizeFt: 20,
      rangeFt: 120,
    }),
  });
  const openFog = () => open(HiddenAreaHitRule.REVEAL, false, '', false, undefined, fog());

  it('asks again with a new slot: the list, the hidden ones and the size follow it, and "Conjurar" waits', async () => {
    const s = await openFog();
    expect(plain(s.el.textContent)).toContain('esfera de 6 m');
    let resolve!: (v: unknown) => void;
    s.previewSpellArea.mockReturnValueOnce(new Promise((r) => (resolve = r)));
    radios(s.el)[1].click();
    s.button('Conjurar Névoa').click();
    await nextTurn();
    expect(s.previewSpellArea.mock.calls.at(-1)?.slice(4, 6)).toEqual([
      { level: 3, pact: false },
      { origin: { col: 6, row: 4 } },
    ]);
    expect(s.button('Conjurar Névoa').disabled).toBe(true);
    expect(s.el.querySelector('app-area-list')).toBeNull();
    expect(s.castSpell).not.toHaveBeenCalled();
    resolve(answer('Goblin 3'));
    await s.settle();
    expect(plain(s.el.textContent)).toContain('esfera de 18 m');
    expect(plain(s.el.querySelector('app-area-list')?.textContent)).toContain('Goblin 3');
    expect(s.el.querySelector('[role="switch"]')).not.toBeNull();
    s.button('Conjurar Névoa').click();
    await s.settle();
    expect(s.castSpell.mock.calls[0][12].revealHidden).toBe(true);
  });

  it('never lets an older answer win over the one of the latest slot', async () => {
    const s = await openFog();
    let late!: (v: unknown) => void;
    s.previewSpellArea
      .mockReturnValueOnce(new Promise((r) => (late = r)))
      .mockResolvedValueOnce(answer('Toren'));
    radios(s.el)[1].click();
    await nextTurn();
    radios(s.el)[0].click();
    await s.settle();
    late(answer('Goblin 3'));
    await s.settle();
    expect(s.previewSpellArea).toHaveBeenCalledTimes(3);
    expect(plain(s.el.querySelector('app-area-list')?.textContent)).toContain('Toren');
    expect(plain(s.el.querySelector('app-area-list')?.textContent)).not.toContain('Goblin 3');
  });

  it('keeps the point and the step for a slot that leaves the area as it was', async () => {
    const s = await open(HiddenAreaHitRule.REVEAL, false, '', false, undefined, npcSlots);
    radios(s.el)[2].click();
    await s.settle();
    expect(s.previewSpellArea).toHaveBeenCalledTimes(2);
    expect(plain(s.el.textContent)).toContain('esfera de 6 m');
    expect(s.button('Mudar o local')).toBeDefined();
    expect(plain(s.el.querySelector('app-area-list')?.textContent)).toContain('Toren');
    s.button('Conjurar Bola de Fogo').click();
    await s.settle();
    expect(s.castSpell.mock.calls[0][12].area).toEqual({ origin: { col: 6, row: 4 } });
  });

  it('takes no other slot while the cast is on its way', async () => {
    const send = vi.fn().mockReturnValue(new Promise(() => undefined));
    const s = await open(HiddenAreaHitRule.REVEAL, false, '', false, send, npcSlots);
    s.button('Conjurar Bola de Fogo').click();
    await nextTurn();
    s.settle().catch(() => undefined);
    await nextTurn();
    expect(radios(s.el).every((r) => r.disabled)).toBe(true);
    expect(s.previewSpellArea).toHaveBeenCalledTimes(1);
  });

  it('sends a lost cast again under another key once the slot changes', async () => {
    const send = vi.fn().mockRejectedValue(new Error('lost'));
    const s = await open(HiddenAreaHitRule.REVEAL, false, '', false, send, npcSlots);
    s.button('Conjurar Bola de Fogo').click();
    await s.settle();
    radios(s.el)[2].click();
    await s.settle();
    s.button('Conjurar Bola de Fogo').click();
    await s.settle();
    expect(send.mock.calls[1][7]).not.toBe(send.mock.calls[0][7]);
  });

  it('names the picked slot when nobody is in the area', async () => {
    const s = await open(HiddenAreaHitRule.REVEAL, false, '', false, undefined, npcSlots);
    s.previewSpellArea.mockResolvedValueOnce(answer());
    radios(s.el)[2].click();
    await s.settle();
    expect(plain(s.el.textContent)).toContain('A magia gasta o espaço de 5º nível');
  });

  it('casts with the pact slot when that is the one picked', async () => {
    const s = await open(HiddenAreaHitRule.REVEAL, false, '', false, undefined, {
      slot: { level: 3, pact: false },
      slotRows: slotRows(
        3,
        [{ level: 3, pact: false, free: 1 } as never, { level: 3, pact: true, free: 2 } as never],
        [{ level: 3, total: 1, used: 0 }],
        { slotLevel: 3, total: 2, used: 0 },
      ),
    });
    radios(s.el)[1].click();
    await s.settle();
    s.button('Conjurar Bola de Fogo').click();
    await s.settle();
    expect(s.castSpell.mock.calls[0][4]).toEqual({ level: 3, pact: true });
  });

  it('lists every level as used up, with none picked, when the NPC has no slot free', async () => {
    const s = await open(HiddenAreaHitRule.REVEAL, false, '', false, undefined, {
      slot: { level: 3, pact: false },
      slotRows: slotRows(3, [], [{ level: 3, total: 2, used: 2 }]),
    });
    expect(radios(s.el).map((r) => [r.disabled, r.checked])).toEqual([[true, false]]);
    expect(plain(s.el.textContent)).toContain('Sem espaço livre');
  });

  it.each<[string, Partial<MasterAreaCastData>]>([
    ['a cantrip', { level: 0, slot: null, slotRows: [] }],
    ['a grant', { grantedBy: 'trait:inato', slot: null, slotRows: [] }],
    [
      'a release',
      {
        slot: null,
        release: {
          windowId: 'w1',
          readiedId: 'r1',
          reactorLabel: 'Pensantus',
          trigger: 'Quando o ogro passar',
          slotLevel: 3,
        },
        state: {
          encounter: signal(
            encounter({
              combatants: [zuk, toren],
              reactionWindows: [
                reactionWindow({ id: 'w1', kind: ReactionKind.READIED, reactorId: 'z' } as never),
              ],
            } as never),
          ),
          passedAlone: () => false,
          apply: vi.fn(),
        } as never,
      },
    ],
  ])('has no slot picker for %s', async (_, over) => {
    const { el } = await open(HiddenAreaHitRule.REVEAL, false, '', false, undefined, over);
    expect(el.querySelector('app-area-map')).not.toBeNull();
    expect(el.querySelector('app-slot-picker')).toBeNull();
  });
});

describe('MasterAreaCast: the title of the first step', () => {
  it('says where it appears for an area that stays on the map', async () => {
    const targets = create(SpellTargetsSchema, {
      placement: AreaPlacement.POINT,
      areaShape: SpellAreaShape.CUBE,
      areaSizeFt: 20,
      rangeFt: 60,
      keepsArea: true,
    });
    const { el, button, settle } = await open(
      HiddenAreaHitRule.REVEAL,
      false,
      '',
      false,
      undefined,
      { targets },
    );
    button('Mudar o local').click();
    await settle();
    expect(plain(el.textContent)).toContain('Onde ela aparece');
  });
});

describe('MasterAreaCast: Flaming Sphere', () => {
  const targets = create(SpellTargetsSchema, {
    placement: AreaPlacement.POINT,
    areaShape: SpellAreaShape.SPHERE,
    areaSizeFt: 5,
    rangeFt: 60,
    keepsArea: true,
    castHitsNobody: true,
    nearFt: 5,
  });
  const held = () =>
    new ConnectError('held', Code.FailedPrecondition, undefined, [
      {
        desc: EncounterBlockedSchema,
        value: create(EncounterBlockedSchema, {
          reason: EncounterBlockedReason.SQUARE_OCCUPIED,
          combatantIds: ['t'],
        }),
      },
    ]);

  it('goes back to the map when the cast refuses the square, and names who holds it', async () => {
    const send = vi.fn().mockRejectedValue(held());
    const { el, button, settle } = await open(HiddenAreaHitRule.REVEAL, false, '', false, send, {
      targets,
    });
    button('Conjurar').click();
    await settle();
    const alert = el.querySelector('[role="alert"]');
    expect(plain(alert?.textContent)).toContain(
      'Toren está nesse espaço. Escolha um espaço livre.',
    );
    expect(el.querySelector('.cm__frame--refused')).not.toBeNull();
    expect(button('Confirmar local')).toBeDefined();
  });

  it('drops the refusal of a cast when the master goes back to the map', async () => {
    const send = vi.fn().mockRejectedValue(new ConnectError('down', Code.Unavailable));
    const { el, button, settle } = await open(HiddenAreaHitRule.REVEAL, false, '', false, send, {
      targets,
    });
    button('Conjurar').click();
    await settle();
    expect(el.querySelector('[role="alert"]')).not.toBeNull();
    button('Mudar o local').click();
    await settle();
    expect(el.querySelector('[role="alert"]')).toBeNull();
  });

  it("has the sphere's words, no ally warning and no switch for the hidden one near it", async () => {
    const { el } = await open(HiddenAreaHitRule.REVEAL, true, '', false, undefined, { targets });
    const text = plain(el.textContent);
    expect(text).toContain('Onde ela aparece');
    expect(text).toContain('Quem está perto dela');
    expect(text).toContain('Quem você vê perto dela');
    expect(text).toContain('a 1,5 m da esfera');
    expect(text).toContain('Quem terminar o turno a até 1,5 m da esfera faz o teste.');
    expect(text).not.toContain('na área');
    expect(el.querySelector('[role="switch"]')).toBeNull();
    expect(el.querySelector('app-area-notice')).toBeNull();
  });
});

describe('MasterAreaCast: an area spell that waits for an answer', () => {
  const waiting = (title: string, over: Record<string, unknown> = {}) =>
    encounter({
      id: 'enc',
      reactionWait: create(ReactionWaitSchema, { titlePt: title }),
      reactionWindows: [
        reactionWindow({
          id: 'cs',
          kind: ReactionKind.COUNTERSPELL,
          reactorId: 't',
          reactorLabel: 'Toren',
          reactorIsPlayer: true,
        } as never),
      ],
      combatants: [zuk, toren, g3],
      ...over,
    } as never);

  async function held() {
    const state = new CombatState();
    state.apply(encounter({ id: 'enc', combatants: [zuk, toren, g3] } as never));
    const send = vi.fn(async () => {
      throw new CastHeld(waiting('Esperando a reação de Toren', { revision: 2 }));
    });
    const h = await open(HiddenAreaHitRule.REVEAL, true, '', false, send, { state });
    h.button('Conjurar Bola de Fogo').click();
    await h.settle();
    return { ...h, state };
  }

  it('keeps the map and the list, puts the card where the error would be, and leaves only "Fechar"', async () => {
    const { el, button, castSpell, close } = await held();
    expect(plain(el.textContent)).toContain('Esperando a reação de Toren');
    expect(plain(el.textContent)).toContain(
      'Nada foi gasto até a resposta. A pergunta está em “Reações a uma magia”, no turno.',
    );
    expect(el.querySelector('app-area-map')).not.toBeNull();
    expect(el.querySelector('app-area-list')).not.toBeNull();
    expect(el.querySelector('[role="alert"]')).toBeNull();
    expect(button('Conjurar')).toBeUndefined();
    expect(button('Mudar o local')).toBeUndefined();
    expect(button('Cancelar')).toBeUndefined();
    expect(button('Fechar').classList.contains('mat-mdc-outlined-button')).toBe(true);
    expect(el.querySelector('[role="switch"]')!.hasAttribute('disabled')).toBe(true);
    expect(plain(el.querySelector('.frame__title')?.textContent)).toBe('Zuk conjura Bola de Fogo');
    expect(castSpell).toHaveBeenCalledTimes(1);
    expect(close).not.toHaveBeenCalled();
  });

  it('closes by itself when the wait ends, and when the fight does', async () => {
    const answered = await held();
    answered.state.apply(waiting('', { revision: 3, reactionWait: undefined }));
    await answered.settle();
    expect(answered.close).toHaveBeenCalled();

    const ended = await held();
    ended.state.apply(
      waiting('Esperando o mestre', { revision: 3, status: EncounterStatus.ENDED }),
    );
    await ended.settle();
    expect(ended.close).toHaveBeenCalled();
  });
});

describe('MasterAreaCast: a retry answered late', () => {
  const lost = new ConnectError('gone', Code.Unavailable);
  const late = encounter({ id: 'enc', revision: 3, combatants: [zuk, toren, g3] } as never);

  it('closes by itself: the reply’s own combat says nothing waits', async () => {
    const state = new CombatState();
    state.apply(encounter({ id: 'enc', combatants: [zuk, toren, g3] } as never));
    const send = vi.fn().mockRejectedValueOnce(lost).mockRejectedValueOnce(new CastHeld(late));
    const h = await open(HiddenAreaHitRule.REVEAL, false, '', false, send, { state });
    h.button('Conjurar Bola de Fogo').click();
    await h.settle();
    expect(h.close).not.toHaveBeenCalled();
    h.button('Conjurar Bola de Fogo').click();
    await h.settle();
    expect(send).toHaveBeenCalledTimes(2);
    expect(h.close).toHaveBeenCalled();
  });

  const spent = () =>
    encounter({
      id: 'enc',
      revision: 2,
      reactionWait: create(ReactionWaitSchema, { titlePt: 'Esperando o mestre' }),
      combatants: [{ ...zuk, actionUsed: true }, toren, g3],
    } as never);

  async function sentTwice(first: unknown) {
    const state = new CombatState();
    state.apply(encounter({ id: 'enc', combatants: [zuk, toren, g3] } as never));
    const send = vi.fn().mockRejectedValueOnce(first).mockRejectedValueOnce(new CastHeld(spent()));
    const h = await open(HiddenAreaHitRule.REVEAL, false, '', false, send, { state });
    h.button('Conjurar Bola de Fogo').click();
    await h.settle();
    state.apply(spent());
    await h.settle();
    h.button('Conjurar Bola de Fogo').click();
    await h.settle();
    expect(send).toHaveBeenCalledTimes(2);
    return h;
  }

  it('reads what was used from before the first request, past a read that showed it spent', async () => {
    const h = await sentTwice(lost);
    expect(h.close).toHaveBeenCalled();
  });

  it('compares with the fresh copy after a refusal, which stored nothing', async () => {
    const h = await sentTwice(new ConnectError('no', Code.FailedPrecondition));
    expect(h.close).not.toHaveBeenCalled();
    expect(plain(h.el.textContent)).toContain('Esperando o mestre');
  });
});
