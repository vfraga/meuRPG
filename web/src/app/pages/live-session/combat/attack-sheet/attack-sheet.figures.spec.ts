import { create } from '@bufbuild/protobuf';
import { TestBed } from '@angular/core/testing';
import { MAT_DIALOG_DATA, MatDialogRef } from '@angular/material/dialog';
import { of } from 'rxjs';

import { DiceMode, DicePreference } from '../../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import {
  CombatantKind,
  GetTurnOptionsResponseSchema,
  OpportunityOfferSchema,
  PendingDamageSchema,
  PendingDamageStatus,
} from '../../../../../gen/meurpg/play/v1/combat_pb';
import {
  type Attack,
  AttackSchema,
  DamageFigureKind,
  DamageFigureSchema,
} from '../../../../../gen/meurpg/rules/v1/rules_pb';
import { CombatClient } from '../../../../core/combat/combat-client';
import { fakeCombatClient } from '../../../../core/combat/combat-client-testing';
import { CombatState } from '../../../../core/combat/combat-state';
import { combatant, creaturesProvider, encounter } from '../../../../core/combat/combat-testing';
import type { CombatSheetsContext } from '../combat-sheets-context';
import { ReactionSheets } from '../reaction-sheets';
import { AttackSheet, type AttackSheetData } from './attack-sheet';

const first = { damage: '1d8+2' };
const sword = create(AttackSchema, {
  key: 'sword',
  namePt: 'Espada longa',
  attackBonus: 4,
  damage: '1d8+2',
  damageTypePt: 'cortante',
  rangeFt: 5,
  figures: [first, { kind: DamageFigureKind.TWO_HANDS, damage: '1d10+2' }],
  figureInForce: first,
});

function open(attack: Attack, over: Partial<AttackSheetData> = {}) {
  const rollAttack = vi.fn().mockRejectedValue(new Error('stop'));
  const state = new CombatState();
  state.apply(
    encounter({
      combatants: [
        combatant({ id: 'w', label: 'Wight' }),
        combatant({ id: 'p', label: 'Brisa', kind: CombatantKind.PLAYER }),
        combatant({ id: 't', label: 'Vex' }),
      ],
    }),
  );
  const data = {
    campaignId: 'camp',
    encounterId: 'enc',
    attackerId: 'w',
    round: 1,
    attack,
    targets: [],
    diceMode: DiceMode.PLAYERS_CHOOSE,
    preference: DicePreference.APP,
    state,
    master: true,
    ...over,
  } as AttackSheetData;
  TestBed.resetTestingModule();
  TestBed.configureTestingModule({
    providers: [
      { provide: MAT_DIALOG_DATA, useValue: data },
      { provide: MatDialogRef, useValue: { close: () => undefined } },
      { provide: CombatClient, useValue: fakeCombatClient({ rollAttack }) },
      creaturesProvider(),
    ],
  });
  const fixture = TestBed.createComponent(AttackSheet);
  const sheet = fixture.componentInstance as unknown as {
    s: { targetId: { set(id: string): void }; stage: { set(v: string): void } };
    rollAttack(die: object): Promise<void>;
  };
  sheet.s.targetId.set('t');
  sheet.s.stage.set('roll');
  fixture.detectChanges();
  const el = fixture.nativeElement as HTMLElement;
  const chips = () =>
    Array.from(el.querySelectorAll<HTMLButtonElement>('app-attack-figure [role="radio"]'));
  return { fixture, el, sheet, chips, rollAttack };
}

describe('AttackSheet: the damage figure', () => {
  afterEach(() => TestBed.resetTestingModule());

  it("offers the master the grip on an attack outside the NPC's turn and sends it with the roll", async () => {
    const t = open(sword, { asReaction: true });
    expect(t.chips()).toHaveLength(2);
    t.chips()[1].click();
    t.fixture.detectChanges();
    await t.sheet.rollAttack({ inApp: true });
    expect(t.rollAttack.mock.calls[0][11]).toMatchObject({ figure: DamageFigureKind.TWO_HANDS });
  });

  it('shows nothing and sends nothing for an attack without figures (a player’s)', async () => {
    const t = open(create(AttackSchema, { key: 'sword', namePt: 'Espada', damage: '1d8' }), {
      master: false,
    });
    expect(t.chips()).toHaveLength(0);
    await t.sheet.rollAttack({ inApp: true });
    expect(t.rollAttack.mock.calls[0][11]).not.toHaveProperty('figure');
  });

  it('says to the master that the text says more, and nothing to a player', () => {
    const drain = create(AttackSchema, { key: 'monster:shadow#drain', textSaysMore: true });
    const note = 'O texto diz algo que o app não calcula';
    expect(open(drain, { asReaction: true }).el.textContent).toContain(note);
    expect(open(drain, { master: false }).el.textContent).not.toContain(note);
  });

  it('sends nothing without a tap', async () => {
    const t = open(sword, { asReaction: true });
    await t.sheet.rollAttack({ inApp: true });
    expect(t.rollAttack.mock.calls[0][11]).not.toHaveProperty('figure');
  });

  it('names the group, and says "sem dano" and the dice of a throw', () => {
    const web = create(AttackSchema, { key: 'sword', namePt: 'Teia', attackBonus: 5, rangeFt: 30 });
    expect(open(web).el.textContent).toContain('sem dano');
    const thrown = create(DamageFigureSchema, { kind: DamageFigureKind.THROWN, damage: '1d6+2' });
    const t = open(create(AttackSchema, { ...sword, appFigure: thrown }), {
      targets: [{ combatantId: 't', label: 'Vex', thrownFigure: true }],
    } as unknown as Partial<AttackSheetData>);
    expect(
      t.el.querySelector('[role="radiogroup"][aria-label="Como o Wight segura a Espada longa"]'),
    ).not.toBeNull();
    expect(t.el.textContent!.replace(/\u00a0/g, ' ')).toContain(
      'Arremessada: 1d6 + 2 no lugar de 1d8 + 2.',
    );
  });

  it('asks no die of the flat damage of an opportunity attack of the master', () => {
    const t = open(sword, opportunityData(CombatantKind.NPC));
    flatHit(t);
    expect(t.el.querySelector('app-roll-picker')).toBeNull();
    expect(t.el.textContent).toContain('Dano fixo de 1: não há dado para rolar.');
  });

  it("leaves a player's character's flat damage as it was", () => {
    const t = open(sword, { attackerId: 'p' });
    flatHit(t);
    expect(t.el.querySelector('app-roll-picker')).not.toBeNull();
  });

  function flatHit(t: ReturnType<typeof open>) {
    const s = t.fixture.componentInstance as unknown as {
      s: { pending: { set(v: unknown): void }; stage: { set(v: string): void } };
    };
    s.s.pending.set(
      create(PendingDamageSchema, {
        id: 'p',
        bonus: 1,
        damageTypePt: 'perfurante',
        status: PendingDamageStatus.AWAITING_ROLL,
      }),
    );
    s.s.stage.set('damage');
    t.fixture.detectChanges();
  }
});

/** What the page's own function hands the sheet for an opportunity attack the master rolls. */
function opportunityData(kind: CombatantKind): Partial<AttackSheetData> {
  let data: AttackSheetData | undefined;
  const dialog = {
    open: (_c: unknown, config: { data: AttackSheetData }) => {
      data = config.data;
      return { afterClosed: () => of(undefined) };
    },
  };
  const enc = encounter({ combatants: [combatant({ id: 'w', label: 'Wight', kind })] });
  const ctx = {
    dialog,
    bottomSheet: {},
    campaignId: () => 'camp',
    encounter: () => enc,
    state: () => new CombatState(),
    diceMode: () => DiceMode.PLAYERS_CHOOSE,
    preference: () => DicePreference.APP,
  } as unknown as CombatSheetsContext;
  const offer = create(OpportunityOfferSchema, { id: 'o', reactorId: 'w', moverId: 't' });
  const options = create(GetTurnOptionsResponseSchema, {
    options: { attacks: [{ attack: sword }] },
  });
  new ReactionSheets(ctx, () => undefined).opportunityAttack(offer, sword.key, options, true);
  return { master: data!.master, opportunity: data!.opportunity, asReaction: data!.asReaction };
}
