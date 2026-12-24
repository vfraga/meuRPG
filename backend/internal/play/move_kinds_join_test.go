package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// Who is in the air comes from the speeds a creature arrives with: joining,
// being summoned, taking and leaving a form. Nothing here writes airborne by
// SQL. These tests need the database (MEURPG_TEST_DATABASE_URL).

// newcomer is the label of the first combatant of after that before did not have.
func newcomer(t *testing.T, before, after *playv1.Encounter) string {
	t.Helper()
	had := labels(before)
	for _, l := range labels(after) {
		if !slices.Contains(had, l) {
			return l
		}
	}
	t.Fatalf("nobody joined: %v", labels(after))
	return ""
}

// joinedMonster is the cave's fight with one monster of the key added to it.
func joinedMonster(t *testing.T, key string) (*cave, string) {
	t.Helper()
	c := newCave(t)
	c.terrain.paintDifficult(grid.Square{Col: 10, Row: 7})
	e := c.fight(t)
	res := c.mustAddMonsters(t, e, func(r *playv1.AddMonstersRequest) { r.CreatureKey, r.Count = key, 1 })
	return c, newcomer(t, e, res.GetEncounter())
}

// An owl (walk 5 ft, fly 60 ft) in the air pays the line over difficult terrain.
func TestAFlyingMonsterPaysTheLine(t *testing.T) {
	t.Parallel()
	c, owl := joinedMonster(t, "monster:owl")
	c.mustMove(t, c.master, owl, 9, 7)
	c.passTo(t, c.get(t, c.master), owl)
	if _, err := c.move(t, c.master, owl, 10, 7); err != nil {
		t.Fatalf("MoveCombatant(%s) error = %v", owl, err)
	}
	if got := c.rideRowOf(t, owl).UsedDft; got != 50 {
		t.Errorf("the owl used %d, want 50", got)
	}
}

// An invisible stalker (walk 50 ft, fly 50 ft, hover, which the join keeps) has no way to choose: walking is invalid, its
// own square included.
func TestAHoveringMonsterHasNoWayToChoose(t *testing.T) {
	t.Parallel()
	c, stalker := joinedMonster(t, "monster:invisible-stalker")
	c.mustMove(t, c.master, stalker, 9, 7)
	c.passTo(t, c.get(t, c.master), stalker)
	options := func(m playv1.MoveMode) (*connect.Response[playv1.GetMoveOptionsResponse], error) {
		return c.master.combat.GetMoveOptions(t.Context(), connect.NewRequest(&playv1.GetMoveOptionsRequest{
			CampaignId: c.campaignID, EncounterId: c.get(t, c.master).GetId(), CombatantId: c.id(t, stalker), Mode: m,
		}))
	}
	_, err := options(modeWalk)
	wantCode(t, "a hovering creature's walking options", err, connect.CodeInvalidArgument)
	res, err := options(playv1.MoveMode_MOVE_MODE_UNSPECIFIED)
	if err != nil {
		t.Fatalf("GetMoveOptions error = %v", err)
	}
	if res.Msg.GetModeChoice() {
		t.Error("mode_choice = true, want false")
	}
	_, err = c.move(t, c.master, stalker, 10, 7, inMode(modeWalk))
	wantCode(t, "a hovering creature's walk", err, connect.CodeInvalidArgument)
	_, err = c.move(t, c.master, stalker, 9, 7, inMode(modeWalk))
	wantCode(t, "a hovering creature's landing", err, connect.CodeInvalidArgument)
}

// An NPC of the bestiary is in the air and hovers as its stat block says (SRD 5.1, "Speed"), at the fight's start and when it
// joins later. A swarm of bats has no walking speed and does not hover.
func TestAnNPCOfTheBestiaryJoinsInTheAirOrNotByItsStatBlock(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		key         string
		air, hovers bool
	}{
		{"monster:griffon", true, false},
		{"monster:swarm-of-bats", true, false},
		{"monster:ghost", true, true},
		{"monster:orc", false, false},
	} {
		t.Run(tc.key, func(t *testing.T) {
			t.Parallel()
			start := newCave(t)
			beastFight(t, start, tc.key)
			start.wantStatBlockAir(t, "at the start", beastLabel, tc.air, tc.hovers)
			later, label := joinedMonster(t, tc.key)
			later.wantStatBlockAir(t, "joining later", label, tc.air, tc.hovers)
		})
	}
}

// wantStatBlockAir checks what the row keeps: whether the creature is in the air and whether it hovers.
func (a *armed) wantStatBlockAir(t *testing.T, when, label string, air, hovers bool) {
	t.Helper()
	var gotAir, gotHovers bool
	if err := a.h.pool.QueryRow(t.Context(), `SELECT airborne, hovers FROM combatants WHERE id = $1`, a.id(t, label)).Scan(&gotAir, &gotHovers); err != nil {
		t.Fatalf("read the row of %s: %v", label, err)
	}
	if gotAir != air || gotHovers != hovers {
		t.Errorf("%s: airborne = %v, hovers = %v; want %v and %v", when, gotAir, gotHovers, air, hovers)
	}
}

// A character whose fly speed comes from the sheet joins in the air when it flies
// at least as fast as it walks (30 ft). Red for 60 ft; control for 15 ft.
func TestACharacterJoinsInTheAirOrNotByItsSpeeds(t *testing.T) {
	t.Parallel()
	for fly, air := range map[string]bool{"15": false, "60": true} {
		t.Run(fly, func(t *testing.T) {
			t.Parallel()
			a := fxTable(t, fxTrait("Asas da Mesa", &rulesv1.TableEffect{Type: "modifier", Target: "speed.fly", Mode: "set", Value: fly}))
			fxFight(t, a)
			who := byLabel(t, a.get(t, a.master), "Ragna")
			if who.GetSpeedFlyFt() == 0 {
				t.Fatal("premise: Ragna joined with no fly speed")
			}
			if who.GetAirborne() != air {
				t.Errorf("fly %s: airborne = %v, want %v", fly, who.GetAirborne(), air)
			}
		})
	}
}

// Red: a summoned giant eagle (walk 10 ft, fly 80 ft) arrives in the air.
func TestASummonedFlierIsInTheAir(t *testing.T) {
	t.Parallel()
	a := newSummoners(t)
	e := a.toSalvia(t, a.summonersFight(t))
	const eagle = "monster:giant-eagle"
	res, err := a.cast(t, a.bia, e, "Sálvia", conjureAnimals, slotOfLevel(3), nil, func(r *playv1.CastSpellRequest) {
		r.Roll = &playv1.CastSpellRequest_D20Face{D20Face: 10}
		r.Summon = &playv1.SummonChoice{Option: 1, CreatureKeys: []string{eagle, eagle}}
	})
	if err != nil {
		t.Fatalf("CastSpell(Conjure Animals) error = %v", err)
	}
	label := newcomer(t, e, res.GetEncounter())
	a.wantStatBlockAir(t, "summoned", label, true, false)
}

// owlDruid is the shapers' fight with a druid of level 8, who may take a flying
// form, turned into an owl.
func owlDruid(t *testing.T) (*shapers, *playv1.Encounter) {
	t.Helper()
	s := newShapersAt(t, 8)
	e := s.fight(t)
	s.mustAssume(t, s.bia, s.bri, "monster:owl")
	return s, e
}

func wantDruidAir(t *testing.T, s *shapers, what string, air bool) {
	t.Helper()
	if got := byLabel(t, s.get(t, s.master), "Sálvia").GetAirborne(); got != air {
		t.Errorf("%s: airborne = %v, want %v", what, got, air)
	}
}

// Red: taking a form and leaving it set airborne from the new speeds, and each
// undo puts the old one back.
func TestAFormSetsWhoIsInTheAir(t *testing.T) {
	t.Parallel()
	s, e := owlDruid(t)
	wantDruidAir(t, s, "as an owl", true)
	s.mustLeave(t, s.bia, s.bri)
	wantDruidAir(t, s, "back in her own form", false)
	s.undoLast(t, e)
	wantDruidAir(t, s, "the leaving undone", true)
	s.undoLast(t, e)
	wantDruidAir(t, s, "the form undone", false)
}

// Red: the undo of leaving a form gives back the airborne of the form as it was,
// an owl that had landed, not the one its speeds would give.
func TestTheUndoOfLeavingAFormKeepsItLanded(t *testing.T) {
	t.Parallel()
	s, e := owlDruid(t)
	wantDruidAir(t, s, "as an owl", true)
	if _, err := s.master.combat.MoveCombatant(t.Context(), connect.NewRequest(&playv1.MoveCombatantRequest{
		CampaignId: s.campaignID, EncounterId: e.GetId(), CombatantId: s.id(t, "Sálvia"), IdempotencyKey: newKey(), Col: 6, Row: 4, Forced: true, Mode: modeWalk,
	})); err != nil {
		t.Fatalf("MoveCombatant() error = %v", err)
	}
	wantDruidAir(t, s, "landed", false)
	s.mustLeave(t, s.bia, s.bri)
	s.undoLast(t, e)
	wantDruidAir(t, s, "the leaving undone", false)
}

// The form of a landed owl ends by itself (the beast falls, the druid drops to 0 hit points): the undo of the damage gives
// the owl back on the ground, not in the air its speeds would say. The undo of a condition brings no form back.
func TestTheUndoOfAFormThatEndedByItselfKeepsItLanded(t *testing.T) {
	t.Parallel()
	for name, own := range map[string]int32{
		"the beast falls": 38,
		"the druid drops": 5,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s, e := owlDruid(t)
			landDruid(t, s.armed, e)
			s.correct(t, s.bri, func(r *playv1.AdjustCharacterVitalsRequest) { r.HitPointsCurrent = new(own) })
			hitDruid(t, s.armed)
			wantDruidAir(t, s, "the form ended", false)
			if got := s.vitals(t, s.bri); got.GetWildShape() != nil || (got.GetHitPointsCurrent() == 0) != (own == 5) {
				t.Fatalf("premise: vitals = %v, want no form, and 0 hit points only for the druid of 5", got)
			}
			s.undoLast(t, s.get(t, s.master))
			if s.vitals(t, s.bri).GetWildShape() == nil {
				t.Fatal("premise: the undo brought no form back")
			}
			wantDruidAir(t, s, "the end undone", false)
		})
	}
}

// A massive damage ends the landed form and kills the druid outright: its undo takes the failures back and gives the owl back,
// on the ground.
func TestTheUndoOfAnInstantDeathThroughALandedFormGivesBothBack(t *testing.T) {
	t.Parallel()
	s, e := owlDruid(t)
	landDruid(t, s.armed, e)
	hit := s.mustAttack(t, s.master, s.get(t, s.master), "Capitão Goblin", sword, "Sálvia", func(r *playv1.RollAttackRequest) {
		r.Roll = &playv1.RollAttackRequest_D20Face{D20Face: 15}
		r.AsReaction = true
	})
	id := hit.GetPendingDamage().GetId()
	actionsRestRolled(t, s.armed, e, id, 4)
	zeroHPApply(t, s.armed, e, id, 500)
	wantFallen(t, s, 3)
	wantDruidAir(t, s, "killed outright", false)
	s.undoLast(t, s.get(t, s.master))
	if v, c := s.vitals(t, s.bri), byLabel(t, s.get(t, s.master), "Sálvia"); v.GetWildShape() == nil || v.GetHitPointsCurrent() == 0 || c.GetDeathFailures() != 0 {
		t.Errorf("after the undo: vitals %v, %d failures; want the owl back, hit points and no failure", v, c.GetDeathFailures())
	}
	wantDruidAir(t, s, "the death undone", false)
}

// hitDruid has the Capitão hit Sálvia for 8.
func hitDruid(t *testing.T, a *armed) {
	t.Helper()
	e := a.get(t, a.master)
	hit := a.mustAttack(t, a.master, e, "Capitão Goblin", sword, "Sálvia", func(r *playv1.RollAttackRequest) {
		r.Roll = &playv1.RollAttackRequest_D20Face{D20Face: 15}
		r.AsReaction = true
	})
	dmg := a.mustDamage(t, a.master, e, hit.GetPendingDamage().GetId(), typedDamage(6)).GetPendingDamage()
	if _, err := a.settle(t, a.master, e, dmg.GetId(), true); err != nil {
		t.Fatalf("ApplyPendingDamage() error = %v", err)
	}
}

// landDruid puts Sálvia's flying form on the ground by the master's forced move.
func landDruid(t *testing.T, a *armed, e *playv1.Encounter) {
	t.Helper()
	if _, err := a.master.combat.MoveCombatant(t.Context(), connect.NewRequest(&playv1.MoveCombatantRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, "Sálvia"), IdempotencyKey: newKey(), Col: 6, Row: 4, Forced: true, Mode: modeWalk,
	})); err != nil {
		t.Fatalf("MoveCombatant() error = %v", err)
	}
}

// The undo of a move never puts in the air a creature that lost its fly speed since: the form ended in between.
func TestTheUndoOfAMoveDoesNotLiftACreatureWithNoFlySpeed(t *testing.T) {
	t.Parallel()
	s, e := owlDruid(t)
	landDruid(t, s.armed, e) // its From is in the air
	s.setConditions(t, e, "Sálvia", unconscious)
	s.undoLast(t, e) // the condition: the form stays ended
	s.undoLast(t, e) // the move
	wantDruidAir(t, s, "with no fly speed", false)
}

// The undo of a damage that only took the beast's hit points leaves a landed form on the ground.
func TestTheUndoOfADamageKeepsALandedFormOnTheGround(t *testing.T) {
	t.Parallel()
	s := newShapersAt(t, 8)
	e := s.fight(t)
	s.mustAssume(t, s.bia, s.bri, "monster:giant-owl")
	s.put(t, "Irmã", 9, 9) // off the squares the 2 x 2 owl lands on
	landDruid(t, s.armed, e)
	hitDruid(t, s.armed)
	if s.vitals(t, s.bri).GetWildShape() == nil {
		t.Fatal("premise: the hit ended the form")
	}
	s.undoLast(t, s.get(t, s.master))
	wantDruidAir(t, s, "the damage undone", false)
}

// Palavra de Poder Matar ends the form as any damage does: its undo gives the landed owl back on the ground.
func TestTheUndoOfPowerWordKillKeepsTheFormLanded(t *testing.T) {
	t.Parallel()
	a, e := newFormCasters(t, 8, "monster:owl")
	landDruid(t, a, e)
	a.mustCast(t, a.ana, e, "Pensantus", wordKill, slotOfLevel(9), a.at(t, "Sálvia"), noCastRoll)
	a.undoLast(t, a.get(t, a.master))
	if got := byLabel(t, a.get(t, a.master), "Sálvia"); got.GetAirborne() || got.GetSpeedFlyFt() == 0 {
		t.Errorf("airborne %v, fly %d; want the owl back, on the ground", got.GetAirborne(), got.GetSpeedFlyFt())
	}
}

// A landed creature whose walking speed alone is raised and lowered stays landed.
func TestAChangeOfTheWalkingSpeedDoesNotLiftALandedCreature(t *testing.T) {
	t.Parallel()
	c := modeCave(t, 30, 30)
	c.setAirborne(t, "Toren", false)
	q := playdb.New(c.h.pool)
	for _, walk := range []int32{40, 30} {
		if err := q.SetCombatantBody(t.Context(), playdb.SetCombatantBodyParams{ID: c.id(t, "Toren"), SpeedFt: walk, SpeedFlyFt: 30, Size: "medium"}); err != nil {
			t.Fatalf("SetCombatantBody() error = %v", err)
		}
		wantAir(t, c, false)
	}
}

// A trap's damage that fells the beast ends the form: its undo gives the landed owl back on the ground.
func TestTheUndoOfATrapThatEndedAFormKeepsItLanded(t *testing.T) {
	t.Parallel()
	s, e := owlDruid(t)
	landDruid(t, s.armed, e)
	r := newTrapRigOn(t, &cave{armed: s.armed})
	statue := r.trap(t, "Estátua de Ensaio", 15, 12, pit("1d6"))
	r.h.roller.queue(4)
	if _, err := r.fireByHand(t, statue, r.id(t, "Sálvia")); err != nil {
		t.Fatalf("FireTrap() error = %v", err)
	}
	waiting := r.trapDamages(t)
	if len(waiting) != 1 {
		t.Fatalf("trap damages = %v, want one", waiting)
	}
	if _, err := r.master.combat.ApplyPendingDamage(t.Context(), connect.NewRequest(&playv1.ApplyPendingDamageRequest{
		CampaignId: r.campaignID, EncounterId: e.GetId(), PendingDamageId: waiting[0].GetId(), IdempotencyKey: newKey(),
	})); err != nil {
		t.Fatalf("ApplyPendingDamage() error = %v", err)
	}
	if s.vitals(t, s.bri).GetWildShape() != nil {
		t.Fatal("premise: the trap ended no form")
	}
	s.undoLast(t, s.get(t, s.master))
	if s.vitals(t, s.bri).GetWildShape() == nil {
		t.Fatal("premise: the undo brought no form back")
	}
	wantDruidAir(t, s, "the trap's damage undone", false)
}
