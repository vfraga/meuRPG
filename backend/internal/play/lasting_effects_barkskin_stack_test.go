package play

import (
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// Nothing adds on top of the floor: the armor class is the larger of 16 and the real sum.

// giveShield puts a shield (+2) on Toren's sheet, before any combat.
func (a *armed) giveShield(t *testing.T) {
	t.Helper()
	c := a.caio.character(t, a.toren)
	sheet := c.GetSheet()
	sheet.GetFull().Shield = true
	if _, err := a.master.characters.UpdateCharacter(t.Context(), connect.NewRequest(&charactersv1.UpdateCharacterRequest{
		CampaignId: a.campaignID, CharacterId: c.GetId(), Revision: c.GetRevision(), Name: c.GetName(), Sheet: sheet,
	})); err != nil {
		t.Fatalf("UpdateCharacter() error = %v", err)
	}
}

func (a *armed) halfCover(t *testing.T, e *playv1.Encounter, label string) {
	t.Helper()
	if _, err := a.master.combat.SetCombatantCover(t.Context(), connect.NewRequest(&playv1.SetCombatantCoverRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, label), IdempotencyKey: newKey(), Cover: playv1.CoverDegree_COVER_DEGREE_HALF,
	})); err != nil {
		t.Fatalf("SetCombatantCover() error = %v", err)
	}
}

// Toren's real sum with each of the three is 14: stacked on the floor it would be 18, and a total
// of 16 would miss.
func TestNothingAddsOnTopOfBarkskin(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name          string
		before, after func(t *testing.T, a *armed, e *playv1.Encounter)
	}{
		{name: "Shield of Faith", after: func(t *testing.T, a *armed, e *playv1.Encounter) {
			t.Helper()
			a.mustAddEffect(t, e, shieldOfFaithKey, []string{"Toren"}, a.rounds(t, 10, "Toren"))
			if got := byLabel(t, a.get(t, a.master), "Toren").GetArmorClassBonus(); got != 2 {
				t.Fatalf("fixture: Toren's armor class bonus = %d, want 2 from Shield of Faith", got)
			}
		}},
		{name: "a shield", before: func(t *testing.T, a *armed, _ *playv1.Encounter) { t.Helper(); a.giveShield(t) }},
		{name: "half cover", after: func(t *testing.T, a *armed, e *playv1.Encounter) { t.Helper(); a.halfCover(t, e, "Toren") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a := newBarkers(t)
			if tc.before != nil {
				tc.before(t, a, nil)
			}
			e := a.barkFight(t, "Toren")
			if tc.after != nil {
				tc.after(t, a, e)
			}
			wantSwing(t, "one short", a.goblinSwings(t, e, "Toren", 11), barkFloor, false)
			wantSwing(t, "on the floor", a.goblinSwings(t, e, "Toren", 12), barkFloor, true)
		})
	}
}

// Mage Armor (15) and half cover make 17: above the floor the real sum counts, unchanged.
func TestASumAboveSixteenIsUsedAsItIsUnderBarkskin(t *testing.T) {
	t.Parallel()
	a := newBarkers(t)
	a.mustCastOut(t, a.ana, a.pens, mageArmorKey, slotOfLevel(1), false, []*charactersv1.Character{a.pens})
	e := a.barkFight(t, "Pensantus")
	a.halfCover(t, e, "Pensantus")
	swing := func(face int32) *playv1.AttackRoll {
		t.Helper()
		e = a.passTo(t, e, "Toren")
		e = a.passTo(t, e, "Goblin")
		return a.mustAttack(t, a.master, e, "Goblin", sword, "Pensantus", d20(face)).GetRoll()
	}
	a.put(t, "Goblin", 4, 5)
	wantSwing(t, "one short of 17", swing(12), 17, false)
	wantSwing(t, "17", swing(13), 17, true)
}
