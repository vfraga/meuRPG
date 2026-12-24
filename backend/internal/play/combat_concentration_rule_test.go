package play

import (
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
)

func TestRN22_WhatTheNameFollowsWhenNothingIsChosen(t *testing.T) {
	t.Parallel()
	caster, other := "caster", "other"
	effect := func(source string, concentration, visible bool, audience string) []playdb.CombatantState {
		return []playdb.CombatantState{{Kind: stateEffect, SourceID: &source, Concentration: concentration, PlayerVisible: visible, Audience: audience}}
	}
	bless, web := "spell:bless", "spell:web"
	noCaster := func(spell string, visible bool) []playdb.CombatantState {
		return []playdb.CombatantState{{Kind: stateEffect, SourceKey: &spell, Concentration: true, PlayerVisible: visible, Audience: audienceAll}}
	}
	tests := map[string]struct {
		side   string
		chosen *bool
		states []playdb.CombatantState
		want   bool
	}{
		"an ally":                             {side: sidePartyKey, want: true},
		"an enemy":                            {side: "enemy"},
		"a hidden effect it holds":            {side: sidePartyKey, states: effect(caster, true, false, audienceAll)},
		"a hidden effect of its bearer's own": {side: sidePartyKey, states: effect(caster, true, false, audienceOwner)},
		"a shown effect of its bearer's own":  {side: sidePartyKey, states: effect(caster, true, true, audienceOwner), want: true},
		"a hidden effect of another caster":   {side: sidePartyKey, states: effect(other, true, false, audienceAll), want: true},
		"a hidden effect it does not hold":    {side: sidePartyKey, states: effect(caster, false, false, audienceAll), want: true},
		"chosen seen over a hidden effect":    {side: sidePartyKey, chosen: new(true), states: effect(caster, true, false, audienceAll), want: true},
		"chosen not seen":                     {side: sidePartyKey, chosen: new(false)},
		"a hidden effect with no caster kept": {side: sidePartyKey, states: noCaster(bless, false)},
		"no caster kept, another spell":       {side: sidePartyKey, states: noCaster(web, false), want: true},
		"no caster kept, shown":               {side: sidePartyKey, states: noCaster(bless, true), want: true},
	}
	for name, tc := range tests {
		c := playdb.Combatant{ID: caster, Side: tc.side, ConcentrationSpell: &bless, ConcentrationNameSeen: tc.chosen}
		if got := nameSeenByPlayers(c, tc.states); got != tc.want {
			t.Errorf("%s: nameSeenByPlayers() = %v, want %v", name, got, tc.want)
		}
	}
}
