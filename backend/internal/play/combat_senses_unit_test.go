package play

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
)

// Who sees whom (#1044, #1402), with no database: the reaction's eyes and the hostile-nearby rule,
// with a fake roster. The map has no fog, so only the conditions and the senses decide.

// sensesRosterFake gives every character the same senses.
type sensesRosterFake struct {
	CombatRoster
	senses link.Senses
}

func (r sensesRosterFake) CombatSheet(context.Context, pgx.Tx, string, string) (link.Sheet, error) {
	return link.Sheet{Senses: r.senses}, nil
}

// SRD 5.1: a blinded creature still perceives with blindsight; truesight and blindsight see the
// invisible; neither darkvision nor truesight helps the blinded. A sense counts within its range,
// and without a map every range counts.
func TestReactorSeesWithTheSensesOfItsStatBlock(t *testing.T) {
	t.Parallel()
	blind, invisible := "condition:blinded", "condition:invisible"
	tests := []struct {
		name            string
		reactor, actor  string // a condition, "" for none
		senses          link.Senses
		col             int32 // the actor's column: 5 ft per square from the reactor
		theatre, wantOK bool
	}{
		{name: "blinded with blindsight in range", reactor: blind, senses: link.Senses{BlindsightFt: 30}, col: 2, wantOK: true},
		{name: "blinded with blindsight out of range", reactor: blind, senses: link.Senses{BlindsightFt: 30}, col: 8},
		{name: "blinded with truesight", reactor: blind, senses: link.Senses{TruesightFt: 120}, col: 2},
		{name: "blinded with darkvision", reactor: blind, senses: link.Senses{DarkvisionFt: 60}, col: 2},
		{name: "blinded with blindsight and no map", reactor: blind, senses: link.Senses{BlindsightFt: 30}, col: 8, theatre: true, wantOK: true},
		{name: "invisible seen by truesight", actor: invisible, senses: link.Senses{TruesightFt: 120}, col: 2, wantOK: true},
		{name: "invisible seen by blindsight", actor: invisible, senses: link.Senses{BlindsightFt: 60}, col: 2, wantOK: true},
		{name: "invisible beyond blindsight", actor: invisible, senses: link.Senses{BlindsightFt: 10}, col: 6},
		{name: "invisible with darkvision only", actor: invisible, senses: link.Senses{DarkvisionFt: 60}, col: 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			reactor, actor := combatantAt("r", kindNPC, 0, 0), combatantAt("a", kindPlayer, tc.col, 0)
			reactor.Conditions, actor.Conditions = oneCondition(tc.reactor), oneCondition(tc.actor)
			c := &combatTx{session: playdb.GameSession{CampaignID: "campaign"}, q: playdb.New(noRows{})}
			if tc.theatre {
				c.enc.Mode = modeTheatre
			}
			s := &Service{roster: sensesRosterFake{senses: tc.senses}}
			_, ok, err := s.reactorSees(t.Context(), c, []playdb.Combatant{reactor, actor}, reactor, actor)
			if err != nil || ok != tc.wantOK {
				t.Errorf("reactorSees = %v (error %v), want %v", ok, err, tc.wantOK)
			}
		})
	}
}

func oneCondition(key string) []string {
	if key == "" {
		return nil
	}
	return []string{key}
}

// SRD 5.1, "Ranged Attacks": a foe within 5 ft that sees the attacker spoils the shot. Faerie
// Fire's outline lets the foe see an invisible attacker (#1402).
func TestAnOutlinedInvisibleAttackerIsSeenByTheFoeBesideIt(t *testing.T) {
	t.Parallel()
	for _, outlined := range []bool{false, true} {
		attacker, foe := combatantAt("a", kindPlayer, 0, 0), combatantAt("f", kindNPC, 1, 0)
		attacker.Side, foe.Side = "party", "enemy"
		attacker.Conditions = []string{"condition:invisible"}
		f := modeFacts{cs: []playdb.Combatant{attacker, foe}}
		if outlined {
			key := "spell:faerie-fire"
			f.states = map[string][]playdb.CombatantState{"a": {{Kind: stateEffect, SourceKey: &key}}}
		}
		if got := f.hostileNear(attacker, nil); got != outlined {
			t.Errorf("outlined %v: hostileNear = %v, want %v", outlined, got, outlined)
		}
	}
}
