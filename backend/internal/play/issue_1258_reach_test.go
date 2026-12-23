package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// TestIssue1258_TheMastersMageArmorListTellsTheArmorBeforeTheDistance: a creature in armor past the touch reads the armor to
// the master, because the cast refuses it; the player who casts reads the distance.
func TestIssue1258_TheMastersMageArmorListTellsTheArmorBeforeTheDistance(t *testing.T) {
	t.Parallel()
	a := newCastingParty(t)
	extra := a.h.newUser("Dani")
	a.h.join(a.master, a.campaignID, extra)
	armored := extra.castingHero(t, a.campaignID, "Ilha", classLevel("class:fighter", 2, ""),
		&rulesv1.AbilityScores{Strength: 14, Dexterity: 14, Constitution: 12, Intelligence: 10, Wisdom: 10, Charisma: 8}, nil, nil, nil, leatherArmorKey)
	if _, err := a.h.pool.Exec(t.Context(), `UPDATE game_sessions SET current_map_id = $2 WHERE campaign_id = $1 AND ended_at IS NULL`, a.campaignID, a.mapID); err != nil {
		t.Fatal(err)
	}
	step := 10000 / gridColumns
	a.h.placeToken(a.mapID, a.pens.GetId(), step/2, 5000)
	a.h.placeToken(a.mapID, armored.GetId(), 6*step+step/2, 5000)

	for _, c := range []struct {
		name string
		who  *user
		want string
	}{
		{"the master", a.master, "Está de armadura: a Armadura Arcana não funciona."},
		{"the caster's player", a.ana, "Fora do alcance do toque (1,5 m)."},
	} {
		o, err := a.casting(t, c.who, a.pens)
		if err != nil {
			t.Fatal(err)
		}
		got := reachRead(o.GetSpells(), mageArmorKey, armored.GetId())
		if got == nil || got.GetInRange() || got.GetReasonPt() != c.want {
			t.Errorf("%s reads %v, want %q", c.name, got, c.want)
		}
	}
}

// reachRead is what the options say of one spell's reach to one target, or nil when they say nothing.
func reachRead(spells []*playv1.CastingSpell, key, targetID string) *playv1.CastingReach {
	for _, s := range spells {
		for _, r := range s.GetReach() {
			if s.GetSpell().GetKey() == key && r.GetCharacterId() == targetID {
				return r
			}
		}
	}
	return nil
}
