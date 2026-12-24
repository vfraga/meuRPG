import {
  CombatantKind,
  CombatantSide,
  CombatantState,
  CoverDegree,
  CreatureAttack,
  EncounterMode,
  OpportunityOfferSchema,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { create } from '@bufbuild/protobuf';
import { combatant, encounter } from './combat-testing';
import {
  COVER_CHOICES,
  clampSpend,
  coverLine,
  coverTargets,
  everyoneStanding,
  isTheatre,
  offerMovers,
  reactorRows,
  restamText,
  spendPlan,
} from './theatre';

/** The app writes a number and its unit with a non-breaking space. */
const nb = (text: string) => text.replace(/ /g, '\u00a0');

const toren = combatant({
  id: 't',
  label: 'Toren',
  kind: CombatantKind.PLAYER,
  side: CombatantSide.PARTY,
});
const g1 = combatant({ id: 'g1', label: 'Goblin 1' });
const cap = combatant({ id: 'cap', label: 'Capitão Goblin' });
const brisa = combatant({
  id: 'b',
  label: 'Brisa',
  kind: CombatantKind.PLAYER,
  side: CombatantSide.PARTY,
});

describe('combat without a map', () => {
  it("branches on the encounter's mode", () => {
    expect(isTheatre(encounter({ mode: EncounterMode.THEATRE }))).toBe(true);
    expect(isTheatre(encounter({ mode: EncounterMode.GRID }))).toBe(false);
    // A combat the server did not tell the mode of is a map one.
    expect(isTheatre(encounter())).toBe(false);
    expect(isTheatre(null)).toBe(false);
  });

  describe('the amount of "Gastar movimento"', () => {
    it('is never less than one step, never more than what is left', () => {
      expect(clampSpend(1, 30)).toBe(5);
      expect(clampSpend(35, 30)).toBe(30);
      // The last step may be shorter than 1,5 m: the server speaks whole feet and 7 ft is what is left.
      expect(clampSpend(10, 7)).toBe(7);
    });

    it('is nothing when nothing is left, and never more than the server accepts', () => {
      expect(clampSpend(10, 0)).toBe(0);
      expect(clampSpend(900, 1000)).toBe(600);
    });

    it("reads what is left, spent and in all from the server's numbers", () => {
      const plan = spendPlan({ speedDft: 300, movementLeftDft: 100, movementUsedDft: 200 });
      expect(plan.spent).toBe(nb('6,0 m'));
      expect(plan.left).toBe(nb('3,0 m'));
      expect(plan.total).toBe(nb('9,0 m'));
      expect(Math.round(plan.leftPercent)).toBe(33);
      expect(restamText(100)).toBe(`Restam ${nb('3,0 m')}`);
      expect(restamText(0)).toBe('Sem movimento');
    });
  });

  describe("the master's offer", () => {
    it('lists the other side of whoever is on turn, standing, in the order the combat has them', () => {
      const e = encounter({
        mode: EncounterMode.THEATRE,
        currentCombatantId: 'g1',
        combatants: [
          brisa,
          g1,
          toren,
          cap,
          combatant({ id: 'x', label: 'Goblin 3', defeated: true }),
        ],
      });
      expect(
        reactorRows(e, (c) => (c.id === 't' ? 'Guerreiro 4' : '')).map((r) => [
          r.id,
          r.sub,
          r.player,
          r.spent,
          r.offered,
        ]),
      ).toEqual([
        ['b', '', true, false, false],
        ['t', 'Guerreiro 4', true, false, false],
      ]);
    });

    it('says a spent reaction instead of hiding the row, and an ally NPC counts with the party', () => {
      const ally = combatant({ id: 'al', label: 'Aliado', side: CombatantSide.PARTY });
      const e = encounter({
        currentCombatantId: 'g1',
        combatants: [
          g1,
          combatant({
            id: 't',
            label: 'Toren',
            kind: CombatantKind.PLAYER,
            side: CombatantSide.PARTY,
            reactionUsed: true,
          }),
          ally,
        ],
      });
      const rows = reactorRows(e, () => '');
      expect(rows.map((r) => [r.id, r.spent])).toEqual([
        ['t', true],
        ['al', false],
      ]);
    });

    it('leaves out a character at 0 hit points (it cannot react) and marks the reactor that already has an offer from this mover', () => {
      const down = combatant({
        id: 'd',
        label: 'Caído',
        kind: CombatantKind.PLAYER,
        side: CombatantSide.PARTY,
        state: CombatantState.DOWN,
      });
      const offer = create(OpportunityOfferSchema, { id: 'o', moverId: 'g1', reactorId: 't' });
      const e = encounter({
        currentCombatantId: 'g1',
        combatants: [g1, toren, down],
        opportunityOffers: [offer],
      });
      expect(reactorRows(e, () => '').map((r) => [r.id, r.offered])).toEqual([['t', true]]);
    });

    it("is nothing in the master's turn", () => {
      expect(
        reactorRows(encounter({ currentCombatantId: '', combatants: [g1, toren] }), () => ''),
      ).toEqual([]);
    });
  });

  describe("the master's offer on a commanded creature (#874)", () => {
    const owner = combatant({
      id: 'n',
      label: 'Nádia',
      kind: CombatantKind.PLAYER,
      side: CombatantSide.PARTY,
      characterId: 'char-n',
    });
    const creature = (over = {}) =>
      combatant({
        id: 'c',
        label: 'Canhão',
        kind: CombatantKind.CREATURE,
        side: CombatantSide.PARTY,
        ownerCharacterId: 'char-n',
        actsOnOwnerBonus: true,
        commanded: true,
        ...over,
      });
    const familiar = combatant({
      id: 'f',
      label: 'Diabrete',
      kind: CombatantKind.CREATURE,
      side: CombatantSide.PARTY,
      creatureAttack: CreatureAttack.REACTION,
    });
    const at = (list = [owner, creature(), g1], over = {}) =>
      encounter({ currentCombatantId: 'n', combatants: list, ...over });

    it('names who can have left the reach: the one on turn, then each creature that took its order', () => {
      expect(offerMovers(at()).map((c) => c.id)).toEqual(['n', 'c']);
      expect(offerMovers(at([owner, creature({ commanded: false }), g1])).map((c) => c.id)).toEqual(
        ['n'],
      );
      expect(offerMovers(at([owner, creature({ defeated: true }), g1])).map((c) => c.id)).toEqual([
        'n',
      ]);
    });

    it('lists the other side of the creature, with the offers already made on it', () => {
      const e = at([owner, creature(), g1], {
        opportunityOffers: [
          create(OpportunityOfferSchema, { id: 'o', moverId: 'c', reactorId: 'g1' }),
        ],
      });
      expect(reactorRows(e, () => '', 'c').map((r) => [r.id, r.offered])).toEqual([['g1', true]]);
      expect(reactorRows(e, () => '').map((r) => [r.id, r.offered])).toEqual([['g1', false]]);
    });

    it('leaves out who is never a reactor: a commanded creature and a familiar with no attack of its own', () => {
      const e = encounter({
        currentCombatantId: 'g1',
        combatants: [g1, owner, creature(), familiar],
      });
      expect(reactorRows(e, () => '').map((r) => r.id)).toEqual(['n']);
    });
  });

  describe('cover', () => {
    it('has four rows and says each degree', () => {
      expect(COVER_CHOICES.map((c) => c.name)).toEqual([
        'Sem cobertura',
        'Meia cobertura',
        'Três quartos',
        'Total (não dá para mirar)',
      ]);
      expect(COVER_CHOICES.map((c) => c.sub)).toEqual([
        '',
        '+2 na CA e em Destreza',
        '+5 na CA e em Destreza',
        '',
      ]);
      expect(coverLine(CoverDegree.NONE)).toBe('Sem cobertura');
      expect(coverLine(CoverDegree.HALF)).toBe('Meia cobertura: +2 na CA');
      expect(coverLine(CoverDegree.THREE_QUARTERS)).toBe('Três quartos: +5 na CA');
      expect(coverLine(CoverDegree.TOTAL)).toBe('Total: não dá para mirar');
    });

    it("lists everyone standing when nobody is the single mover (the master's turn), for the cover opened from the order's menu", () => {
      const e = encounter({
        currentCombatantId: '',
        combatants: [toren, g1, combatant({ id: 'x', label: 'Goblin 3', defeated: true })],
      });
      expect(coverTargets(e).map((c) => c.label)).toEqual(['Toren', 'Goblin 1']);
      expect(everyoneStanding(e).map((c) => c.label)).toEqual(['Toren', 'Goblin 1']);
    });

    it('marks the targets of whoever is on turn: the other side, standing', () => {
      const e = encounter({ currentCombatantId: 't', combatants: [toren, g1, cap, brisa] });
      expect(coverTargets(e).map((c) => c.label)).toEqual(['Goblin 1', 'Capitão Goblin']);
    });
  });
});
