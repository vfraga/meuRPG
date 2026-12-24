import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { MAT_DIALOG_DATA, MatDialogRef } from '@angular/material/dialog';
import { By } from '@angular/platform-browser';
import { create } from '@bufbuild/protobuf';
import { Code, ConnectError } from '@connectrpc/connect';

import { DiceMode, HiddenAreaHitRule } from '../../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import {
  AreaPlacement,
  CombatantKind,
  EncounterBlockedReason,
  EncounterBlockedSchema,
  PreviewSpellAreaResponseSchema,
  ReactionKind,
  SpellTargetsSchema,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import {
  ActionEconomy,
  SpellAreaShape,
  SpellDetailsSchema,
  SpellHitPointEffectKind,
} from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { TableRulesClient } from '../../../../core/campaigns/table-rules';
import { CombatClient } from '../../../../core/combat/combat-client';
import { fakeCombatClient } from '../../../../core/combat/combat-client-testing';
import { combatant, encounter, reactionWindow } from '../../../../core/combat/combat-testing';
import { RULE_CANCELLED } from '../../../../core/combat/rule-warning';
import { SpellCatalog } from '../../../../core/combat/spell-catalog';
import { AreaMap } from '../../../../shared/area-picker/area-map';
import { MasterWarning } from '../../../../shared/rule-warning/master-warning';
import { SheetFrame } from '../../../../shared/sheet/sheet-frame/sheet-frame';
import { MasterAreaCast, type MasterAreaCastData } from './master-area-cast';

const plain = (t: string | null | undefined) =>
  (t ?? '')
    .replace(/\u00a0/g, ' ')
    .replace(/\s+/g, ' ')
    .trim();

const blocked = (reason: EncounterBlockedReason) =>
  new ConnectError('x', Code.FailedPrecondition, undefined, [
    { desc: EncounterBlockedSchema, value: create(EncounterBlockedSchema, { reason }) },
  ]);

const focused = () => vi.spyOn(HTMLElement.prototype, 'focus');
const focusedOn = (spy: ReturnType<typeof focused>, testid: string) =>
  spy.mock.contexts.some((c) => (c as HTMLElement).dataset?.['testid'] === testid);

const pen = combatant({
  id: 'pen',
  label: 'Pensantus',
  kind: CombatantKind.PLAYER,
  col: 2,
  row: 4,
});
const ogro = combatant({ id: 'og', label: 'Ogro', col: 6, row: 4 });
const live = reactionWindow({ id: 'w1', kind: ReactionKind.READIED, reactorId: 'pen' } as never);

/** A held spell that rolls a pool (Sono, Leque Cromático), released by the master for `reactor`. */
interface Pool {
  readonly spellKey: string;
  readonly name: string;
  readonly sides: number;
  readonly count: number;
  readonly slotLevel: number;
}

const sono: Pool = { spellKey: 'spell:sleep', name: 'Sono', sides: 8, count: 5, slotLevel: 1 };

const poolDetails = (pool: Pool) =>
  create(SpellDetailsSchema, {
    spell: { key: pool.spellKey, level: 1 },
    hitPointEffect: {
      kind: SpellHitPointEffectKind.POOL,
      poolDiceCount: pool.count,
      poolDiceSides: pool.sides,
      poolDicePerLevel: 2,
    },
  } as never);

/** The server warns on the first send; what the master confirms is sent once more. */
function warningStandIn(warns: 'confirm' | 'cancel' | undefined) {
  const send = async (
    _subject: unknown,
    key: string,
    call: (rules: string[] | undefined, key: string) => Promise<unknown>,
  ) => {
    await call(undefined, key).catch(() => undefined);
    return warns === 'cancel' ? RULE_CANCELLED : call(['RULE_X'], key);
  };
  return warns ? [{ provide: MasterWarning, useValue: { send } }] : [];
}

/** What makes the cast a release; an NPC's own cast has none. */
const releaseOf = (npc: boolean | undefined, reactorLabel: string, slotLevel: number) =>
  npc
    ? {}
    : {
        release: {
          windowId: 'w1',
          readiedId: 'r1',
          reactorLabel,
          trigger: 'Quando o ogro passar pela porta',
          slotLevel,
        },
      };

/** What `GetSpellDetails` answers: the spell's own, unless the test says otherwise. */
function readerOf(pool: Pool | undefined, read: (() => Promise<unknown>) | undefined) {
  const details = pool
    ? poolDetails(pool)
    : create(SpellDetailsSchema, { spell: { key: 'spell:fireball', level: 3 } } as never);
  return read ?? (() => Promise.resolve(details));
}

async function open(
  over: {
    refuse?: boolean;
    castRefusal?: unknown;
    pool?: Pool;
    nobody?: boolean;
    warns?: 'confirm' | 'cancel';
    npc?: boolean;
    diceMode?: DiceMode;
    /** What `GetSpellDetails` answers, in place of the spell's own. */
    details?: () => Promise<unknown>;
  } = {},
) {
  TestBed.resetTestingModule();
  const castSpell = over.castRefusal
    ? vi.fn().mockRejectedValue(over.castRefusal)
    : vi.fn().mockResolvedValue({ encounter: encounter(), cast: { targets: [] } });
  const { pool } = over;
  const reactor = pool ? 'Duda' : 'Pensantus';
  const previewSpellArea = vi.fn().mockResolvedValue(
    create(PreviewSpellAreaResponseSchema, {
      origin: { col: 6, row: 4 },
      coverCounts: true,
      targets: over.nobody ? [] : [{ combatantId: 'og', label: 'Ogro' }],
    }),
  );
  const began = encounter({
    revision: 2,
    combatants: [pen, ogro],
    reactionWindows: [live],
  } as never);
  const markReactionRolling = over.refuse
    ? vi.fn().mockRejectedValue(new Error('not found'))
    : vi.fn().mockResolvedValue(began);
  const close = vi.fn();
  const enc = signal(encounter({ combatants: [pen, ogro], reactionWindows: [live] } as never));
  const data: MasterAreaCastData = {
    campaignId: 'c',
    encounterId: 'enc',
    caster: pen,
    spellKey: pool?.spellKey ?? 'spell:fireball',
    name: pool?.name ?? 'Bola de Fogo',
    level: pool ? 1 : 3,
    slot: null,
    economy: ActionEconomy.REACTION,
    targets: create(SpellTargetsSchema, {
      placement: AreaPlacement.POINT,
      areaShape: SpellAreaShape.SPHERE,
      areaSizeFt: 20,
      rangeFt: 150,
    }),
    map: {
      image: { url: 'c.png', width: 1200, height: 800 },
      mapName: 'Cripta',
      columns: 12,
      rows: 8,
      layers: null,
      fog: null,
    },
    state: { encounter: enc, apply: vi.fn((e) => enc.set(e)), passedAlone: () => false } as never,
    ...releaseOf(over.npc, reactor, pool?.slotLevel ?? 3),
    // The dialog takes no dice mode: the master types at every table.
    ...(over.diceMode === undefined ? {} : { diceMode: over.diceMode }),
  };
  const readDetails = readerOf(pool, over.details);
  TestBed.configureTestingModule({
    providers: [
      {
        provide: CombatClient,
        useValue: fakeCombatClient({ castSpell, previewSpellArea, markReactionRolling }),
      },
      { provide: SpellCatalog, useValue: { details: readDetails } },
      ...warningStandIn(over.warns),
      {
        provide: TableRulesClient,
        useValue: {
          get: () => Promise.resolve({ saved: { hiddenAreaHits: HiddenAreaHitRule.REVEAL } }),
        },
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
    );
  return {
    fixture,
    el,
    button,
    settle,
    castSpell,
    previewSpellArea,
    markReactionRolling,
    close,
    enc,
  };
}

describe('MasterAreaCast: the master releases a readied spell for the player (#857, 857-07)', () => {
  it('says "Soltar Bola de Fogo por Pensantus", the band, and that the player may still answer', async () => {
    const { el, button } = await open();
    expect(plain(el.querySelector('.frame__title')?.textContent)).toBe(
      'Soltar Bola de Fogo por Pensantus',
    );
    expect(plain(el.querySelector('.frame__sub')?.textContent)).toContain(
      'Reação · a ação preparada de Pensantus · você responde por Pensantus',
    );
    expect(plain(el.querySelector('[data-testid=release-band]')?.textContent)).toContain(
      'Preparada: “Quando o ogro passar pela porta”',
    );
    expect(plain(el.querySelector('[data-testid=release-foot]')?.textContent)).toBe(
      'Pensantus ainda pode responder no próprio aparelho: vale a primeira resposta.',
    );
    expect(button('Voltar')).toBeDefined();
    expect(button('Cancelar')).toBeUndefined();
  });

  it("leaves the window's wait to the opening (ReleaseSheets calls it), on open and on close", async () => {
    const { markReactionRolling, button, settle, close } = await open();
    expect(markReactionRolling).not.toHaveBeenCalled();
    button('Voltar')!.click();
    await settle();
    expect(close).toHaveBeenCalledWith(false);
    expect(markReactionRolling).not.toHaveBeenCalled();
  });

  it('draws the subtitle with the filled marker and a bold "Reação" (857-04)', async () => {
    const { el } = await open();
    const sub = el.querySelector('.frame__sub');
    expect(sub?.querySelector('.frame__mark')?.getAttribute('aria-hidden')).toBe('true');
    expect(plain(sub?.querySelector('b')?.textContent)).toBe('Reação');
    expect(plain(sub?.textContent)).toBe(
      'Reação · a ação preparada de Pensantus · você responde por Pensantus',
    );
  });

  it('shows the band under the header, and the body is not scrolled past it when the list opens', async () => {
    const { el, button, fixture, settle } = await open();
    const map = fixture.debugElement.query(By.directive(AreaMap)).componentInstance as AreaMap;
    map.place.emit({ kind: 'point', square: { col: 6, row: 4 } });
    await settle();
    button('Confirmar local')!.click();
    await settle();
    expect(el.querySelector('app-release-band')).not.toBeNull();
    const focus = vi.spyOn(HTMLElement.prototype, 'focus');
    const scrollTop = vi.spyOn(SheetFrame.prototype, 'scrollToTop');
    try {
      button('Mudar o local')!.click();
      await settle();
      button('Confirmar local')!.click();
      await settle();
      const heading = focus.mock.contexts.findIndex(
        (c, i) =>
          (c as HTMLElement).closest('app-area-step') !== null &&
          (focus.mock.calls[i]?.[0] as FocusOptions | undefined)?.preventScroll === true,
      );
      expect(heading).toBeGreaterThanOrEqual(0);
      expect(scrollTop).toHaveBeenCalled();
    } finally {
      focus.mockRestore();
      scrollTop.mockRestore();
    }
  });

  it('puts the back arrow on "Voltar" and none on "Mudar o local" in the release foot (857-04)', async () => {
    const { el, button, fixture, settle } = await open();
    const map = fixture.debugElement.query(By.directive(AreaMap)).componentInstance as AreaMap;
    map.place.emit({ kind: 'point', square: { col: 6, row: 4 } });
    await settle();
    button('Confirmar local')!.click();
    await settle();
    expect(button('Voltar')?.querySelector('mat-icon')?.textContent?.trim()).toBe('arrow_back');
    expect(button('Mudar o local')?.querySelector('mat-icon')).toBeNull();
    expect(el.querySelector('[data-testid=release-foot]')).not.toBeNull();
  });

  it('previews and casts with no slot, then closes with the cast', async () => {
    const { fixture, button, settle, castSpell, previewSpellArea, close } = await open();
    const map = fixture.debugElement.query(By.directive(AreaMap)).componentInstance as AreaMap;
    map.place.emit({ kind: 'point', square: { col: 6, row: 4 } });
    await settle();
    expect((previewSpellArea.mock.calls[0] as unknown[])[4]).toBeNull();
    button('Confirmar local')!.click();
    await settle();
    button('Conjurar Bola de Fogo')!.click();
    await settle();
    expect((castSpell.mock.calls[0] as unknown[])[4]).toBeNull();
    expect(close).toHaveBeenCalledWith(true);
  });

  it('drops the map when the player answered first: the notice and "Voltar à sessão" only', async () => {
    const { el, button, settle, enc } = await open();
    enc.set(encounter({ revision: 9, combatants: [pen, ogro], reactionWindows: [] } as never));
    await settle();
    expect(el.querySelector('[role="application"]')).toBeNull();
    expect(plain(el.querySelector('[data-testid=release-gone]')?.textContent)).toContain(
      'A janela fechou',
    );
    expect(button('Voltar à sessão')).toBeDefined();
    expect(button('Conjurar')).toBeUndefined();
  });

  it('reads the master form of a window that went away: the reactor named, no "você" or "sua" (S1)', async () => {
    const { el, settle, enc } = await open();
    enc.set(
      encounter({
        revision: 9,
        combatants: [{ ...pen, reactionUsed: true } as never, ogro],
        reactionWindows: [],
      } as never),
    );
    await settle();
    const said = plain(el.querySelector('[data-testid=release-gone] p')?.textContent);
    expect(said).toBe('A janela fechou e a reação de Pensantus foi usada.');
    expect(said).not.toMatch(/\b(você|sua)\b/i);
  });

  it('takes the focus to "Voltar à sessão" when the window goes away (S2)', async () => {
    const { settle, enc } = await open();
    const spy = focused();
    try {
      enc.set(encounter({ revision: 9, combatants: [pen, ogro], reactionWindows: [] } as never));
      await settle();
      expect(focusedOn(spy, 'release-done')).toBe(true);
    } finally {
      spy.mockRestore();
    }
  });

  it('shows the gone state, not "Não é a sua vez.", when the server refuses the cast as a closed window (S3)', async () => {
    const { el, fixture, button, settle, castSpell, enc } = await open({
      castRefusal: blocked(EncounterBlockedReason.NOT_YOUR_TURN),
    });
    const map = fixture.debugElement.query(By.directive(AreaMap)).componentInstance as AreaMap;
    map.place.emit({ kind: 'point', square: { col: 6, row: 4 } });
    await settle();
    button('Confirmar local')!.click();
    await settle();
    button('Conjurar Bola de Fogo')!.click();
    await settle();
    expect(castSpell).toHaveBeenCalledTimes(1);
    expect(el.querySelector('[data-testid=release-gone]')).toBeNull();
    expect(button('Voltar à sessão')).toBeDefined();
    enc.set(encounter({ revision: 9, combatants: [pen, ogro], reactionWindows: [] } as never));
    await settle();
    expect(plain(el.querySelector('[data-testid=release-gone] p')?.textContent)).toBe(
      'A janela fechou. A Bola de Fogo não saiu; a magia preparada e o espaço dela se perderam.',
    );
    expect(el.querySelector('[role=alert]')).toBeNull();
    expect(plain(el.textContent)).not.toContain('Não é a sua vez');
    expect(button('Voltar à sessão')).toBeDefined();
  });

  it('reads the reaction used with the reactor named, not "sua vez" (S1b)', async () => {
    const { el, fixture, button, settle } = await open({
      castRefusal: blocked(EncounterBlockedReason.REACTION_USED),
    });
    const map = fixture.debugElement.query(By.directive(AreaMap)).componentInstance as AreaMap;
    map.place.emit({ kind: 'point', square: { col: 6, row: 4 } });
    await settle();
    button('Confirmar local')!.click();
    await settle();
    button('Conjurar Bola de Fogo')!.click();
    await settle();
    expect(plain(el.querySelector('[role=alert]')?.textContent)).toContain(
      'A reação de Pensantus já foi usada: ela volta no começo da vez de Pensantus.',
    );
    expect(plain(el.querySelector('[role=alert]')?.textContent)).not.toMatch(/\b(você|sua)\b/i);
  });
});

describe('MasterAreaCast: the master types the dice of a released pool spell (#938)', () => {
  type Screen = Awaited<ReturnType<typeof open>>;
  const colorSpray: Pool = {
    spellKey: 'spell:color-spray',
    name: 'Leque Cromático',
    sides: 10,
    count: 6,
    slotLevel: 2,
  };

  /** The point placed and confirmed: step 2 is on the screen. */
  async function toList(s: Screen) {
    const map = s.fixture.debugElement.query(By.directive(AreaMap)).componentInstance as AreaMap;
    map.place.emit({ kind: 'point', square: { col: 6, row: 4 } });
    await s.settle();
    s.button('Confirmar local')!.click();
    await s.settle();
  }
  async function press(s: Screen, label: string) {
    const b = s.button(label);
    expect(b, `the button "${label}"`).toBeDefined();
    b!.click();
    await s.settle();
  }
  const field = (s: Screen) => s.el.querySelector<HTMLInputElement>('input.type__field')!;
  async function type(s: Screen, value: string) {
    await press(s, 'Digitar por Duda');
    field(s).value = value;
    field(s).dispatchEvent(new Event('input'));
    await s.settle();
  }
  const sentDie = (s: Screen) => s.castSpell.mock.calls.map((c) => (c as unknown[])[6]);
  const sentKey = (s: Screen) => s.castSpell.mock.calls.map((c) => (c as unknown[])[7]);

  it('offers the two ways of the row in place of "Conjurar Sono", with no dice mode to choose', async () => {
    const s = await open({ pool: sono });
    await toList(s);
    expect(plain(s.el.textContent)).toContain('Role 5d8 para Sono: some os dados');
    expect(s.button('Rolar no app')).toBeDefined();
    expect(s.button('Digitar por Duda')).toBeDefined();
    expect(s.button('Conjurar Sono')).toBeUndefined();
    const back = Array.from(s.el.querySelectorAll('button')).filter(
      (b) => plain(b.textContent).replace('arrow_back', '').trim() === 'Voltar',
    );
    expect(back).toHaveLength(1);
    expect(s.button('Mudar o local')).toBeDefined();
  });

  it('sends the typed sum as pool_sum, with the words and the range of the row', async () => {
    const s = await open({ pool: sono });
    await toList(s);
    await type(s, '23');
    expect(plain(s.el.querySelector('.type__label')?.textContent)).toBe(
      'Role 5d8 para Sono: some os dados',
    );
    expect(plain(s.el.querySelector('.type__hint')?.textContent)).toBe(
      'Digite a soma dos dados de Duda, de 5 a 40.',
    );
    await press(s, 'Confirmar 23');
    expect(sentDie(s)).toEqual([{ poolSum: 23 }]);
    expect(s.close).toHaveBeenCalledWith(true);
  });

  it('gives another key to another number, and the same one to the same number', async () => {
    const s = await open({ pool: sono, castRefusal: new ConnectError('no', Code.Internal) });
    await toList(s);
    await type(s, '23');
    await press(s, 'Confirmar 23');
    await press(s, 'Confirmar 23');
    field(s).value = '24';
    field(s).dispatchEvent(new Event('input'));
    await s.settle();
    await press(s, 'Confirmar 24');
    const [a, b, c] = sentKey(s);
    expect(b).toBe(a);
    expect(c).not.toBe(a);
  });

  it('lets the app roll at a physical table', async () => {
    const s = await open({ pool: sono, diceMode: DiceMode.PHYSICAL });
    await toList(s);
    await press(s, 'Rolar no app');
    expect(sentDie(s)).toEqual([{ inApp: true }]);
  });

  it('offers typing too at a table of the app’s dice', async () => {
    const s = await open({ pool: sono, diceMode: DiceMode.APP });
    await toList(s);
    await type(s, '12');
    await press(s, 'Confirmar 12');
    expect(sentDie(s)).toEqual([{ poolSum: 12 }]);
  });

  it('asks the dice of the slot the spell was readied with, as Leque Cromático does', async () => {
    const s = await open({ pool: colorSpray });
    await toList(s);
    await type(s, '81');
    expect(plain(s.el.querySelector('.type__hint')?.textContent)).toBe(
      'Digite a soma dos dados de Duda, de 8 a 80.',
    );
    expect(plain(s.el.querySelector('.type__label')?.textContent)).toBe(
      'Role 8d10 para Leque Cromático: some os dados',
    );
  });

  it('sends nothing for a sum out of range', async () => {
    const s = await open({ pool: sono });
    await toList(s);
    await type(s, '41');
    expect(plain(s.el.querySelector('[role=alert]')?.textContent)).toContain(
      'Digite um número de 5 a 40',
    );
    s.button('Confirmar')!.click();
    await s.settle();
    expect(s.castSpell).not.toHaveBeenCalled();
  });

  it('keeps the typed sum when the warning is cancelled', async () => {
    const s = await open({
      pool: sono,
      warns: 'cancel',
      castRefusal: new Error('warned'),
    });
    await toList(s);
    await type(s, '23');
    await press(s, 'Confirmar 23');
    expect(sentDie(s)).toEqual([{ poolSum: 23 }]);
    expect(field(s).value).toBe('23');
  });

  it('sends the same sum again when the warning is confirmed, and keeps it', async () => {
    const s = await open({ pool: sono, warns: 'confirm', castRefusal: new Error('warned') });
    await toList(s);
    await type(s, '23');
    await press(s, 'Confirmar 23');
    expect(sentDie(s)).toEqual([{ poolSum: 23 }, { poolSum: 23 }]);
    expect(field(s).value).toBe('23');
  });

  it('keeps the typed sum on a refusal, which is read where it was', async () => {
    const s = await open({
      pool: sono,
      castRefusal: blocked(EncounterBlockedReason.REACTION_USED),
    });
    await toList(s);
    await type(s, '23');
    await press(s, 'Confirmar 23');
    expect(plain(s.el.querySelector('.mr-notice--danger')?.textContent)).toContain(
      'A reação de Duda já foi usada',
    );
    expect(field(s).value).toBe('23');
  });

  it('keeps the typed sum through "Mudar o local" and back', async () => {
    const s = await open({ pool: sono });
    await toList(s);
    await type(s, '23');
    await press(s, 'Mudar o local');
    expect(s.button('Confirmar 23')?.closest('[hidden]')).toBeTruthy();
    await press(s, 'Confirmar local');
    expect(s.button('Confirmar 23')?.closest('[hidden]')).toBeNull();
    expect(field(s).value).toBe('23');
  });

  it('turns the fields and the buttons off while the call is on its way', async () => {
    const s = await open({ pool: sono });
    s.castSpell.mockReturnValue(new Promise(() => undefined));
    await toList(s);
    await type(s, '23');
    s.button('Confirmar 23')!.click();
    s.fixture.detectChanges();
    expect(s.button('Confirmar 23')!.getAttribute('aria-disabled')).toBe('true');
    expect(s.button('Mudar o local')!.disabled).toBe(true);
    expect(s.button('Voltar')!.disabled).toBe(true);
    s.button('Confirmar 23')!.click();
    expect(s.castSpell).toHaveBeenCalledTimes(1);
  });

  it('accepts an area with nobody first, and then shows the two ways, sending nothing', async () => {
    const s = await open({ pool: sono, nobody: true });
    await toList(s);
    expect(s.button('Rolar no app')).toBeUndefined();
    await press(s, 'Conjurar mesmo assim');
    expect(s.castSpell).not.toHaveBeenCalled();
    expect(s.button('Conjurar')).toBeUndefined();
    expect(s.button('Rolar no app')).toBeDefined();
    expect(s.button('Digitar por Duda')).toBeDefined();
  });

  it('asks nothing for an NPC’s own Sono: one button, and the app rolls', async () => {
    const s = await open({ pool: sono, npc: true });
    await toList(s);
    expect(s.button('Digitar por')).toBeUndefined();
    await press(s, 'Conjurar Sono');
    expect(sentDie(s)).toEqual([{ inApp: true }]);
  });

  it('brings the typed sum back after "Rolar no app" closed the field', async () => {
    const s = await open({ pool: sono });
    await toList(s);
    await type(s, '23');
    await press(s, 'Rolar no app');
    expect(field(s)).toBeNull();
    await press(s, 'Digitar por Duda');
    expect(field(s).value).toBe('23');
    expect(s.castSpell).not.toHaveBeenCalled();
  });

  it('brings the typed sum back after a refusal that arrived with the field closed', async () => {
    const s = await open({ pool: sono });
    let refuse: (err: unknown) => void = () => undefined;
    s.castSpell.mockReturnValue(new Promise((_, reject) => (refuse = reject)));
    await toList(s);
    await type(s, '23');
    s.button('Confirmar 23')!.click();
    s.fixture.detectChanges();
    s.button('Rolar no app')!.click();
    s.fixture.detectChanges();
    refuse(new ConnectError('no', Code.Internal));
    await s.settle();
    await press(s, 'Digitar por Duda');
    expect(field(s).value).toBe('23');
  });

  const sendButton = (s: Screen, label: string) => s.button(label) as HTMLButtonElement | undefined;

  it('sends nothing while the spell is still being read', async () => {
    const s = await open({ pool: sono, details: () => new Promise(() => undefined) });
    await toList(s);
    expect(sendButton(s, 'Conjurar Sono')?.disabled).toBe(true);
    sendButton(s, 'Conjurar Sono')!.click();
    await s.settle();
    expect(s.castSpell).not.toHaveBeenCalled();
    expect(plain(s.el.textContent)).not.toContain('Não deu para ler a magia.');
  });

  it('says the spell could not be read, sends nothing, and asks the dice after "Tentar de novo"', async () => {
    const details = vi.fn().mockResolvedValueOnce(null).mockResolvedValue(poolDetails(sono));
    const s = await open({ pool: sono, details });
    await toList(s);
    expect(plain(s.el.textContent)).toContain('Não deu para ler a magia.');
    expect(sendButton(s, 'Conjurar Sono')?.disabled).toBe(true);
    sendButton(s, 'Conjurar Sono')!.click();
    await s.settle();
    expect(s.castSpell).not.toHaveBeenCalled();
    await press(s, 'Tentar de novo');
    expect(details).toHaveBeenCalledTimes(2);
    expect(plain(s.el.textContent)).not.toContain('Não deu para ler a magia.');
    expect(s.button('Rolar no app')).toBeDefined();
    expect(s.button('Digitar por Duda')).toBeDefined();
  });

  it('keeps the focus on "Tentar de novo" while it reads, and says a second failure', async () => {
    let fail: (spell: null) => void = () => undefined;
    const details = vi
      .fn()
      .mockResolvedValueOnce(null)
      .mockReturnValueOnce(new Promise<null>((resolve) => (fail = resolve)));
    const s = await open({ pool: sono, details });
    await toList(s);
    const retry = s.button('Tentar de novo')!;
    const line = s.el.querySelector('.unread [role=status]')!;
    retry.focus();
    retry.click();
    await s.settle();
    expect(retry.disabled).toBe(false);
    expect(retry.getAttribute('aria-disabled')).toBe('true');
    // The line changes, so that the failure that follows is said again.
    expect(plain(line.textContent)).toBe('Lendo a magia…');
    retry.click();
    await s.settle();
    expect(details).toHaveBeenCalledTimes(2);
    fail(null);
    await s.settle();
    expect(s.el.querySelector('.unread [role=status]')).toBe(line);
    expect(plain(line.textContent)).toBe('Não deu para ler a magia.');
    expect(retry.getAttribute('aria-disabled')).toBeNull();
    expect(document.activeElement).toBe(retry);
  });

  it('moves the focus to the first way once "Tentar de novo" read the spell', async () => {
    const details = vi.fn().mockResolvedValueOnce(null).mockResolvedValue(poolDetails(sono));
    const s = await open({ pool: sono, details });
    await toList(s);
    s.button('Tentar de novo')!.focus();
    await press(s, 'Tentar de novo');
    expect(document.activeElement).toBe(s.button('Rolar no app'));
  });

  it('moves the focus to "Conjurar" after "Tentar de novo" for a spell with no dice to choose', async () => {
    const details = vi
      .fn()
      .mockResolvedValueOnce(null)
      .mockResolvedValue(
        create(SpellDetailsSchema, { spell: { key: 'spell:fireball', level: 3 } } as never),
      );
    const s = await open({ details });
    await toList(s);
    s.button('Tentar de novo')!.focus();
    await press(s, 'Tentar de novo');
    expect(document.activeElement).toBe(s.button('Conjurar Bola de Fogo'));
  });

  it('keeps "Conjurar mesmo assim" off while the spell could not be read', async () => {
    const s = await open({ pool: sono, nobody: true, details: () => Promise.resolve(null) });
    await toList(s);
    expect(sendButton(s, 'Conjurar mesmo assim')?.disabled).toBe(true);
    sendButton(s, 'Conjurar mesmo assim')!.click();
    await s.settle();
    expect(s.castSpell).not.toHaveBeenCalled();
  });

  it('puts the focus on the open field after "Conjurar mesmo assim"', async () => {
    const s = await open({ pool: sono });
    await toList(s);
    await type(s, '23');
    await press(s, 'Mudar o local');
    s.previewSpellArea.mockResolvedValue(
      create(PreviewSpellAreaResponseSchema, {
        origin: { col: 6, row: 4 },
        coverCounts: true,
        targets: [],
      }),
    );
    await toList(s);
    const spy = focused();
    try {
      await press(s, 'Conjurar mesmo assim');
      expect(spy.mock.contexts).toContain(field(s));
    } finally {
      spy.mockRestore();
    }
  });
});
