package play

import (
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// #1258: the master's casts past a spell's range are warned. These tests need the database (MEURPG_TEST_DATABASE_URL).

// rangeFight is the wizard at (1,5) of a map of 48 columns and Toren on column toCol of the same row.
func rangeFight(t *testing.T, toCol int32) (*armed, *playv1.Encounter) {
	t.Helper()
	a := newArmed(t)
	a.useFlatMap(t, 48)
	e := a.wizardFight(t, false, map[string][2]int32{npcMage: {1, 5}, "Toren": {toCol, 5}, "Pensantus": {1, 7}, "Brisa": {1, 8}})
	return a, e
}

func TestIssue1258_TheMastersCastPastTheRangeIsWarned(t *testing.T) {
	t.Parallel()
	for name, state := range map[string]func(t *testing.T) (*armed, warned){
		"Hold Person at 100 ft": func(t *testing.T) (*armed, warned) {
			t.Helper()
			a, e := rangeFight(t, 21)
			return a, warned{
				actor: npcMage, call: a.listedCall(t, e, npcMage, holdPerson, 2, a.at(t, "Toren"), noCastRoll), kept: a.masterLines(e),
				breaks: []*playv1.MasterRuleBreak{brk(ruleSpellRange, 40, a.id(t, "Toren"))},
			}
		},
		"Fireball at a point 200 ft away": func(t *testing.T) (*armed, warned) {
			t.Helper()
			a, e := rangeFight(t, 3)
			c := &cave{armed: a}
			call := func(confirmed ...playv1.MasterRule) error {
				_, err := c.castArea(t, a.master, npcMage, fireball, slotOfLevel(3), at(41, 5), nil, confirmingCast(func(*playv1.CastSpellRequest) {}, confirmed))
				return err
			}
			return a, warned{actor: npcMage, call: call, kept: a.masterLines(e), breaks: []*playv1.MasterRuleBreak{brk(ruleSpellRange, 50, "")}}
		},
		"Fire Bolt at 150 ft": func(t *testing.T) (*armed, warned) {
			t.Helper()
			a, e := rangeFight(t, 31)
			return a, warned{
				actor: npcMage, call: a.attackCall(t, e, npcMage, fireBolt, "Toren", twoD20(15)), kept: a.masterLines(e), // beyond the range: disadvantage
				breaks: []*playv1.MasterRuleBreak{brk(ruleSpellRange, 30, a.id(t, "Toren"))},
			}
		},
		"Misty Step 35 ft away": func(t *testing.T) (*armed, warned) {
			t.Helper()
			a, e := rangeFight(t, 20)
			a.put(t, npcMage, 10, 5)
			c := &cave{armed: a}
			call := func(confirmed ...playv1.MasterRule) error {
				_, err := c.castArea(t, a.master, npcMage, mistyStep, slotOfLevel(2), nil, nil,
					confirmingCast(func(r *playv1.CastSpellRequest) { r.Destination = at(3, 5) }, confirmed))
				return err
			}
			return a, warned{actor: npcMage, call: call, kept: a.masterLines(e), breaks: []*playv1.MasterRuleBreak{brk(ruleSpellRange, 5, "")}}
		},
		"Cure Wounds outside a combat, for an NPC, at 30 ft": func(t *testing.T) (*armed, warned) {
			t.Helper()
			c, priest := priestAndToren(t)
			return c.armed, touchCall(t, c, priest)
		},
		"Cure Wounds outside a combat, for a player's cleric, at 30 ft": func(t *testing.T) (*armed, warned) {
			t.Helper()
			c := healerCave(t)
			c.standOn(t, c.bri, brisaSquare)
			c.standOn(t, c.toren, grid.Square{Col: 9, Row: 7})
			return c.armed, touchCall(t, c, c.bri)
		},
		"Revivify at 30 ft": func(t *testing.T) (*armed, warned) {
			t.Helper()
			a, e := mortuaryReach(t)
			e = a.passTo(t, e, "Irmã Lúcia")
			return a, warned{
				actor: "Irmã Lúcia", call: a.listedCall(t, e, "Irmã Lúcia", revivify, 3, a.deadTarget(t, "Goblin"), withDiamonds),
				kept: a.masterLines(e), breaks: []*playv1.MasterRuleBreak{brk(ruleSpellRange, 25, a.id(t, "Goblin"))},
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, w := state(t)
			a.statesWarning(t, w)
		})
	}
}

func TestIssue1258_TheMastersRevivifyListShowsTheFarCreatureAsTooFar(t *testing.T) {
	t.Parallel()
	a, e := mortuaryReach(t)
	pv, err := a.preview(t, a.master, e, "Irmã Lúcia")
	if err != nil {
		t.Fatalf("PreviewRevivify() error = %v", err)
	}
	goblin := a.id(t, "Goblin")
	for _, u := range pv.GetUnavailable() {
		if u.GetTargetId() == goblin && u.GetReason() == playv1.RevivifyUnavailableReason_REVIVIFY_UNAVAILABLE_REASON_TOO_FAR {
			return
		}
	}
	t.Errorf("the master's preview = %v, want the goblin unavailable as TOO_FAR", pv)
}

// priestAndToren is the healing cave with an NPC cleric on (3,7) and Toren 30 ft east of it.
func priestAndToren(t *testing.T) (*cave, *charactersv1.Character) {
	t.Helper()
	c := healerCave(t)
	priest := c.clericNPC(t, "Irmã Lúcia")
	c.onStage(t, priest)
	c.standOn(t, priest, brisaSquare)
	c.standOn(t, c.toren, grid.Square{Col: 9, Row: 7})
	return c, priest
}

// touchCall is the master's Cure Wounds at Toren, 30 ft away, outside a combat.
func touchCall(t *testing.T, c *cave, caster *charactersv1.Character) warned {
	t.Helper()
	return warned{
		call: c.outsideCall(t, caster, cureWounds, c.toren), kept: c.masterCasts(),
		breaks: []*playv1.MasterRuleBreak{brk(ruleSpellRange, 25, c.toren.GetId())},
	}
}

// mortuaryReach puts the dead-to-be goblin 30 ft from Ilaria, who stands at (3,4), and from an NPC cleric at (15,4).
func mortuaryReach(t *testing.T) (*armed, *playv1.Encounter) {
	t.Helper()
	a, e := newMortuary(t)
	priest := a.clericNPC(t, "Irmã Lúcia")
	a.h.roller.queue(1)
	if _, err := a.master.combat.AddCombatants(t.Context(), connect.NewRequest(&playv1.AddCombatantsRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), IdempotencyKey: newKey(), Participants: []*playv1.Participant{{CharacterId: priest.GetId()}},
	})); err != nil {
		t.Fatalf("AddCombatants() error = %v", err)
	}
	a.stand(t, map[string][2]int32{"Goblin": {9, 4}, "Irmã Lúcia": {15, 4}})
	if _, err := a.adjustHP(t, e, "Goblin", damageHP(99)); err != nil {
		t.Fatalf("AdjustCombatantHitPoints() error = %v", err)
	}
	return a, e
}

func TestIssue1258_APlayersRevivifyPastTheTouchIsStillRefused(t *testing.T) {
	t.Parallel()
	a, e := mortuaryReach(t)
	e = a.passTo(t, e, "Ilaria")
	_, err := a.castRevivify(t, a.ana, e, "Ilaria", "Goblin")
	wantCode(t, "a player's Revivify at 30 ft", err, connect.CodeFailedPrecondition)
	a.stand(t, map[string][2]int32{"Ilaria": {8, 4}}) // 5 ft from the goblin
	if _, err := a.castRevivify(t, a.ana, e, "Ilaria", "Goblin"); err != nil {
		t.Fatalf("a player's Revivify at 5 ft error = %v", err)
	}
}

func TestIssue1258_APlayersHoldPersonPastTheRangeIsStillRefused(t *testing.T) {
	t.Parallel()
	c := newCaveWith(t, 5, []string{holdPerson})
	e := c.passTo(t, c.fight(t), "Pensantus")
	c.aim(t, map[string][2]int32{"Pensantus": {1, 7}, "Toren": {21, 7}})
	_, err := c.cast(t, c.ana, e, "Pensantus", holdPerson, slotOfLevel(2), c.at(t, "Toren"), noCastRoll)
	wantEncounterBlocked(t, err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_TARGET_OUT_OF_REACH)
}

func TestIssue1258_WithoutAMapTheMastersCastsGoWithNoWarning(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.wizardFight(t, true, nil)
	a.mustCast(t, a.master, e, npcMage, holdPerson, slotOfLevel(2), a.at(t, "Toren"), noCastRoll)
}

func TestIssue1258_ATargetWithNoSquareGoesWithNoWarning(t *testing.T) {
	t.Parallel()
	a, e := rangeFight(t, 3)
	a.h.roller.queue(1)
	a.mustAddMonsters(t, e, func(r *playv1.AddMonstersRequest) {
		r.CreatureKey, r.Count, r.Name, r.Hidden = bandit, 1, "Salteador", new(false)
	})
	a.mustCast(t, a.master, e, npcMage, holdPerson, slotOfLevel(2), a.at(t, "Salteador"), noCastRoll)
}

func TestIssue1258_ACastAtTheRangeGoesWithNoWarning(t *testing.T) {
	t.Parallel()
	a, e := rangeFight(t, 13) // 60 ft
	a.mustCast(t, a.master, e, npcMage, holdPerson, slotOfLevel(2), a.at(t, "Toren"), noCastRoll)
}
