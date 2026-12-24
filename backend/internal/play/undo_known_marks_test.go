package play

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// Snapshot scenarios (undoWatch) of actions whose undo has marks, holds, clocks or records of its
// own to give back.

// A Hobgoblin holds Toren after its attack. The master takes the Hobgoblin to 0 hit points; the
// undo gives its hit points back, and the hold with its condition (#1476).
func TestUndoOfDefeatingAGrappler(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	c := a.arena(t, arenaPlan{})
	c.grappledByAttack(t, "Toren", 14)
	w := newUndoWatch(t, a)

	w.run(t, "defeating the creature that holds Toren", nil, func() {
		if _, err := a.adjustHP(t, c.refresh(t), c.hob, damageHP(99)); err != nil {
			t.Fatalf("AdjustCombatantHitPoints() error = %v", err)
		}
		if c.hasCondition(t, "Toren", condGrappled) || len(c.state(t, a.master).GetGrapples()) != 0 {
			t.Fatal("the grapple did not end when its grappler fell")
		}
	})
}

// leftByAnAttackWithARollModeAnswer is what the undo of TestUndoOfAnAttackWithARollModeAnswer leaves.
var leftByAnAttackWithARollModeAnswer = slices.Concat(
	deltaOf("+", "db", "roll_mode_requests[#].", `status=closed`),
	deltaOf("-", "caio master", "combat.rollModeRequests[0].", `
		attackKey=equipment:rapier | attackNamePt=Rapieira | combatantId=# | createdAt=set | decidedMode=ROLL_MODE_ADVANTAGE | id=#
		reason=ele está distraído | requestedMode=ROLL_MODE_ADVANTAGE | status=ROLL_MODE_REQUEST_STATUS_ANSWERED
		suggestedMode=ROLL_MODE_NORMAL | targetId=#`),
	deltaOf("-", "db", "roll_mode_requests[#].", `status=answered`),
)

// The master gives Toren advantage on a request, and Toren attacks with it. The undo of the attack
// leaves the request closed.
func TestUndoOfAnAttackWithARollModeAnswer(t *testing.T) {
	t.Parallel()
	a, e := rollsTable(t)
	e = a.passTo(t, e, "Toren")
	req, err := a.requestMode(t, a.caio, e, "Toren", rapier, "Goblin", playv1.RollMode_ROLL_MODE_ADVANTAGE, "ele está distraído")
	if err != nil {
		t.Fatalf("RequestRollMode() error = %v", err)
	}
	if err := a.answerMode(t, a.master, e, req.GetId(), playv1.RollMode_ROLL_MODE_ADVANTAGE); err != nil {
		t.Fatalf("AnswerRollModeRequest() error = %v", err)
	}
	use := func(r *playv1.RollAttackRequest) { r.RollModeRequestId, r.D20Faces = req.GetId(), []int32{4, 17} }
	w := newUndoWatch(t, a)

	w.run(t, "an attack with the master's roll mode answer", leftByAnAttackWithARollModeAnswer, func() {
		res := a.mustAttack(t, a.caio, e, "Toren", rapier, "Goblin", use)
		if got := res.GetRoll().GetMode(); got != playv1.RollMode_ROLL_MODE_ADVANTAGE {
			t.Fatalf("roll mode = %v, want the master's advantage", got)
		}
		for _, r := range a.get(t, a.master).GetRollModeRequests() {
			if r.GetId() == req.GetId() && r.GetStatus() == playv1.RollModeRequestStatus_ROLL_MODE_REQUEST_STATUS_ANSWERED {
				t.Fatal("the request is still answered after the attack used it")
			}
		}
	})
	_, err = a.attack(t, a.caio, a.get(t, a.master), "Toren", rapier, "Goblin", use)
	wantBlockedBy(t, "a second attack with the same answer", err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_ROLL_MODE_REQUEST_CLOSED)
}

// leftByDamageThatFellsADruidThroughItsBeastForm is what the undo of TestUndoOfDamageThatFellsADruidThroughItsBeastForm leaves.
var leftByDamageThatFellsADruidThroughItsBeastForm = slices.Concat(
	deltaOf("+", "ana bia caio master", "", `log R1 WILD_SHAPE id=# Sálvia>`),
)

// A druid in a beast form has 5 minutes of it left. Applying a pending damage fells the beast
// and takes the druid to 0; the undo gives the form back with those 5 minutes, and the line of its end stays.
func TestUndoOfDamageThatFellsADruidThroughItsBeastForm(t *testing.T) {
	t.Parallel()
	s := newShapers(t)
	a := s.armed
	s.fight(t)
	e := s.mustAssume(t, s.bia, s.bri, wolfKey).GetEncounter()
	s.correct(t, s.bri, func(r *playv1.AdjustCharacterVitalsRequest) {
		hpIs(5)(r)
		r.WildShapeHitPointsCurrent = new(int32(1))
	})
	s.setEndsRound(t, 51) // round 1: 50 rounds are 5 minutes
	hit := a.mustAttack(t, a.master, e, "Capitão Goblin", sword, "Sálvia", func(r *playv1.RollAttackRequest) {
		r.Roll = &playv1.RollAttackRequest_D20Face{D20Face: 15}
		r.AsReaction = true
	})
	id := a.mustDamage(t, a.master, e, hit.GetPendingDamage().GetId(), typedDamage(6)).GetPendingDamage().GetId()
	w := newUndoWatch(t, a)

	w.run(t, "a damage that fells the beast and the druid", leftByDamageThatFellsADruidThroughItsBeastForm, func() {
		if _, err := a.settle(t, a.master, e, id, true); err != nil {
			t.Fatalf("ApplyPendingDamage() error = %v", err)
		}
		if v := a.vitals(t, s.bri); v.GetWildShape() != nil || v.GetHitPointsCurrent() != 0 {
			t.Fatalf("Sálvia after the damage = %v, want her own shape at 0 hit points", v)
		}
		if round, _ := s.formClocks(t); round != -1 {
			t.Fatalf("the form's clock runs to round %d after the form ended, want none", round)
		}
	})
	if round, _ := s.formClocks(t); round != 51 {
		t.Errorf("the form's clock ends in round %d after the undo, want 51", round)
	}
}

// leftByATrapFiredByATeleportFromHiding is what the undo of TestUndoOfATrapFiredByATeleportFromHiding leaves.
var leftByATrapFiredByATeleportFromHiding = slices.Concat(
	deltaOf("+", "ana bia caio", "", `log R1 SPELL_CAST id=# Pensantus> key=spell:misty-step`),
	deltaOf("+", "ana bia caio master", "combat.combatants[1].", `col=9`),
	deltaOf("+", "ana master", "combat.combatants[1].", `bonusActionUsed=true`),
	deltaOf("+", "db", "character_vitals[#].", `spell_slots_used[1]=1`),
	deltaOf("+", "db", "combatants[#].", `bonus_action_used=true | bonus_spell_cast=true | grid_col=9`),
	deltaOf("+", "master", "", `log R1 SPELL_CAST id=# Pensantus> key=spell:misty-step undoable | log.undoable=#`),
	deltaOf("+", "vitals", "", `Pensantus.spellSlots[1].used=1`),
	deltaOf("-", "ana bia caio master", "combat.combatants[1].", `col=12`),
	deltaOf("-", "db", "character_vitals[#].", `spell_slots_used[1]=0`),
	deltaOf("-", "db", "combatants[#].", `bonus_action_used=false | bonus_spell_cast=false | grid_col=12`),
	deltaOf("-", "master", "", `log.undoable=`),
)

// A hidden Pensantus casts Misty Step onto a trap, which fires. The undo of the firing alone
// leaves her on the square and hides her again, while the cast that ended the hiding stands.
func TestUndoOfATrapFiredByATeleportFromHiding(t *testing.T) {
	t.Parallel()
	r := newTrapRigOn(t, newMistyCave(t))
	r.trap(t, "Fosso Dourado", 9, 7, pit("1d6"))
	c := &cx{armed: r.armed, e: r.areaFight(t)}
	c.mustResolveHide(t, c.mustHide(t, r.ana, "Pensantus", "", 14).GetId(), nil)
	if len(c.state(t, r.master).GetHiddenIds()) != 1 {
		t.Fatal("Pensantus is not hidden before the cast")
	}
	w := newUndoWatch(t, r.armed)

	w.run(t, "a trap fired by a Misty Step from hiding", leftByATrapFiredByATeleportFromHiding, func() {
		r.h.roller.queue(4)
		if _, err := r.misty(t, r.ana, at(9, 7)); err != nil {
			t.Fatalf("CastSpell(Misty Step) error = %v", err)
		}
		if len(r.trapDamages(t)) != 1 || len(c.state(t, r.master).GetHiddenIds()) != 0 {
			t.Fatal("the cast did not fire the trap and end the hiding")
		}
	})
	// The picture before the cast has her hidden too, so the difference cannot show the hiding.
	if got := len(c.state(t, r.master).GetHiddenIds()); got != 1 {
		t.Errorf("hidden combatants after the undo of the firing = %d, want Pensantus hidden again", got)
	}
	r.undoLast(t) // the cast
	if hidden, sq := len(c.state(t, r.master).GetHiddenIds()), r.squareOf(t, r.master, "Pensantus"); hidden != 1 || sq != [2]int32{12, 7} {
		t.Errorf("after the undo of the cast %d combatants are hidden and Pensantus is on %v, want her hidden on (12,7)", hidden, sq)
	}
}

// A hidden Pensantus casts Misty Step onto a hidden creature, and the cast fails: its noise ends the hiding.
// The undo gives back the slot, the bonus action and the hiding.
func TestUndoOfAFailedTeleportFromHiding(t *testing.T) {
	t.Parallel()
	c0 := newMistyCave(t)
	c := &cx{armed: c0.armed, e: c0.areaFight(t)}
	c0.mustMove(t, c0.master, "Goblin 1", 9, 7)
	if _, err := c0.master.combat.SetCombatantHidden(t.Context(), connect.NewRequest(&playv1.SetCombatantHiddenRequest{
		CampaignId: c0.campaignID, EncounterId: c.e.GetId(), CombatantId: c0.id(t, "Goblin 1"), IdempotencyKey: newKey(), Hidden: true,
	})); err != nil {
		t.Fatalf("SetCombatantHidden() error = %v", err)
	}
	c.mustResolveHide(t, c.mustHide(t, c0.ana, "Pensantus", "", 14).GetId(), nil)
	w := newUndoWatch(t, c0.armed)

	w.run(t, "a failed Misty Step from hiding", nil, func() {
		res, err := c0.misty(t, c0.ana, at(9, 7))
		if err != nil || !res.GetCast().GetFailed() {
			t.Fatalf("CastSpell(Misty Step) = %v, %v, want a failed cast", res.GetCast(), err)
		}
		if len(c.state(t, c0.master).GetHiddenIds()) != 0 {
			t.Fatal("the failed cast left the caster hidden")
		}
	})
	if hidden, sq := len(c.state(t, c0.master).GetHiddenIds()), c0.squareOf(t, c0.master, "Pensantus"); hidden != 1 || sq != [2]int32{12, 7} {
		t.Errorf("after the undo %d combatants are hidden and Pensantus is on %v, want her hidden on (12,7)", hidden, sq)
	}
}

// leftByHealingADefeatedCreature is what the undo of TestUndoOfHealingADefeatedCreature leaves.
var leftByHealingADefeatedCreature = slices.Concat(
	deltaOf("+", "db", "combatants[#].", `death_order_index=1 | death_round=6 | revivify_blocked=false`),
	deltaOf("+", "master", "combat.deaths[0].", `deathRound=6 | revivifyBlocked=false`),
	deltaOf("-", "db", "combatants[#].", `death_order_index=0 | death_round=2 | revivify_blocked=true`),
	deltaOf("-", "master", "combat.deaths[0].", `deathRound=2 | revivifyBlocked=true`),
)

// A Goblin that fell in round 2, and that the master marked against Revivify, is healed by mistake
// in round 6. The undo makes it dead again as of now, with no mark.
func TestUndoOfHealingADefeatedCreature(t *testing.T) {
	t.Parallel()
	a, e := newMortuary(t)
	a.execSQL(t, `UPDATE encounters SET round = 2 WHERE id = $1`, e.GetId())
	if _, err := a.adjustHP(t, e, "Goblin", damageHP(99)); err != nil {
		t.Fatalf("AdjustCombatantHitPoints(damage) error = %v", err)
	}
	if _, err := a.master.revivify.SetRevivifyBlocked(t.Context(), connect.NewRequest(&playv1.SetRevivifyBlockedRequest{
		CampaignId: a.campaignID, Target: &playv1.SetRevivifyBlockedRequest_CombatantId{CombatantId: a.id(t, "Goblin")}, Blocked: true,
	})); err != nil {
		t.Fatalf("SetRevivifyBlocked() error = %v", err)
	}
	a.execSQL(t, `UPDATE encounters SET round = 6 WHERE id = $1`, e.GetId())
	e = a.passTo(t, a.get(t, a.master), "Ilaria") // another place in the order than the death's
	w := newUndoWatch(t, a)

	w.run(t, "a heal of a defeated creature", leftByHealingADefeatedCreature, func() {
		if _, err := a.adjustHP(t, e, "Goblin", healHP(5)); err != nil {
			t.Fatalf("AdjustCombatantHitPoints(heal) error = %v", err)
		}
		if byLabel(t, a.get(t, a.master), "Goblin").GetDefeated() {
			t.Fatal("the heal did not stand the Goblin up")
		}
	})
}

// leftByEndingAConcentrationOnTenCreatures is what the undo of TestUndoOfEndingAConcentrationOnTenCreatures
// leaves: the lethargy on each of them and its line, and the line of the end.
func leftByEndingAConcentrationOnTenCreatures() undoDelta {
	out := slices.Concat(
		deltaOf("+", "master", "", `log.undoable= | log R1 HIT_POINTS_ADJUSTED id=# >Goblin 1 hidden
			log R1 EFFECT id=# Pensantus>Goblin 4 hidden effect=COMBAT_LOG_EFFECT_CHANGE_ENDED/concentration`),
		deltaOf("-", "master", "", `log.undoable=# | log R1 HIT_POINTS_ADJUSTED id=# >Goblin 1 undoable hidden`),
	)
	player := map[string]string{"Pensantus": "ana ", "Toren": "caio ", "Brisa": "bia "}
	order := []string{"Pensantus", "Toren", "Brisa", "Goblin 1", "Goblin 2", "Goblin 3", "Goblin 4", "Goblin 5", "Goblin 6", "Goblin 7"}
	for i, label := range order {
		speed, round, left := "600", "1", "0"
		if label == "Pensantus" { // the one on turn: a gnome, whose next turn ends in round 2
			speed, round, left = "500", "2", "1"
		}
		readers, path := player[label]+"master", fmt.Sprintf("combat.combatants[%d].", i)
		out = append(out, slices.Concat(
			deltaOf("+", "ana bia caio master", "", "log R1 EFFECT id=# Pensantus>"+label+" effect=COMBAT_LOG_EFFECT_CHANGE_ADDED/"),
			deltaOf("+", readers, path+"effects[1].", `
				casterId=# | clockTextPt=Até o fim do turno de `+label+`, na rodada `+round+`. | durationKind=EFFECT_DURATION_KIND_UNTIL_END_OF_TURN_OF
				encounterId=# | endsAt=set | groupId=# | id=# | modifiers[0].kind=EFFECT_MODIFIER_KIND_NO_MOVE
				modifiers[1].kind=EFFECT_MODIFIER_KIND_NO_ACTION | originPt=O fim de Velocidade de Pensantus | roundsLeft=`+left+`
				sourceKey=effect:lethargy | sourceKind=EFFECT_SOURCE_KIND_FEATURE | sourceNamePt=Letargia
				tagsPt[0]=Não se move nem age | targetIds[0]=# | targetLabels[0]=`+label),
			deltaOf("+", "master", path+"effects[1].", `
				audience=EFFECT_AUDIENCE_ALL | endTextPt=Até o fim do turno de `+label+`, rodada `+round+`. | playerVisible=true`),
			deltaOf("-", readers, path, "movementLeftDft="+speed+" | movementLeftFt="+speed[:2]+" | speedDft="+speed+" | speedsNow.walkDft="+speed),
			deltaOf("+", readers, path, "speedsNow={}"),
			deltaOf("+", "db", "combatants[#].", `effect_no_action=true | effect_no_move=true`),
			deltaOf("-", "db", "combatants[#].", `effect_no_action=false | effect_no_move=false`),
			deltaOf("+", "db", "combatant_states[#].", `
				amount=0 | audience=all | combatant_id=# | concentration=false | condition_keys=[] | duration_kind=until_end_of_turn_of
				encounter_id=# | end_save_ability=<nil> | ends_combatant_id=# | ends_phase=end_of_turn | ends_round=`+round+`
				follows_key=spell:haste | group_id=# | kind=effect | modifiers[0].kind=no_move | modifiers[1].kind=no_action
				on_fail_effect=<nil> | player_label=<nil> | player_visible=true | save_dc=<nil> | source_id=# | source_key=effect:lethargy
				source_kind=feature | start_save_ability=<nil> | started_round=1 | trigger_damage_type=<nil> | trigger_dice=<nil>
				trigger_max_triggers=<nil> | triggers_fired=0`),
		)...)
	}
	return out
}

// sizeWithFollowUps is how many bytes the event of the last conditions set takes in Go's encoding with
// the lethargies in it, the last undo helper this event has to drop when it is over undoHelpersBudget.
func sizeWithFollowUps(t *testing.T, a *armed) int {
	t.Helper()
	var body []byte
	if err := a.h.pool.QueryRow(t.Context(), `SELECT payload FROM session_events WHERE kind = $1 ORDER BY seq DESC LIMIT 1`, eventConditionsSet).Scan(&body); err != nil {
		t.Fatalf("read the event: %v", err)
	}
	var ev actionEvent
	if err := json.Unmarshal(body, &ev); err != nil {
		t.Fatalf("decode the event: %v", err)
	}
	if ev.FollowUps != nil || ev.EndedLines != nil || ev.FollowUpLines != nil {
		t.Fatal("the event kept its undo helpers, want one over the budget")
	}
	rows, err := a.h.pool.Query(t.Context(), `SELECT id::text, combatant_id::text FROM combatant_states WHERE source_key = 'effect:lethargy'`)
	if err != nil {
		t.Fatalf("read the lethargies: %v", err)
	}
	if ev.FollowUps, err = pgx.CollectRows(rows, pgx.RowToStructByPos[effectRef]); err != nil {
		t.Fatalf("read the lethargies: %v", err)
	}
	if body, err = json.Marshal(ev); err != nil {
		t.Fatalf("encode the event: %v", err)
	}
	return len(body)
}

// Pensantus concentrates on Haste on ten creatures, more than an event keeps undo helpers for. The
// ten rows have fixed times with no fraction of a second, the shortest a time is written, and even so
// the event is over the budget by more than 500 bytes: no clock brings it under. The master ends it
// and sets nine conditions in the same call: the undo gives the effects back, and leaves the lethargy
// and the lines, which close the chain (an accepted limit).
func TestUndoOfEndingAConcentrationOnTenCreatures(t *testing.T) {
	t.Parallel()
	a := newCasters(t)
	e := a.castersFight(t, 7)
	targets := []string{"Toren", "Pensantus", "Brisa", "Goblin 1", "Goblin 2", "Goblin 3", "Goblin 4", "Goblin 5", "Goblin 6", "Goblin 7"}
	a.mustAddEffect(t, e, "spell:haste", targets, func(r *playv1.AddLastingEffectRequest) {
		withCaster(t, a, "Pensantus")(r)
		r.PlayerLabel = strings.Repeat("<", 30) // the longest label, which every row keeps, of a sign JSON writes in 6 bytes
	})
	// The line of the end names the group's first row: Goblin 4's is the oldest.
	a.execSQL(t, `UPDATE combatant_states SET created_at = CASE WHEN combatant_id = $1 THEN TIMESTAMPTZ '2026-01-02 03:04:00Z' ELSE TIMESTAMPTZ '2026-01-02 03:05:00Z' END WHERE kind = 'effect'`, a.id(t, "Goblin 4"))
	conditions := []string{"condition:blinded", "condition:charmed", "condition:deafened", "condition:frightened", "condition:invisible", "condition:poisoned", "condition:prone", "condition:restrained", "condition:exhaustion"}
	w := newUndoWatch(t, a)
	if _, err := a.adjustHP(t, e, "Goblin 1", damageHP(1)); err != nil {
		t.Fatalf("AdjustCombatantHitPoints() error = %v", err)
	}
	damage := lastUndoable(t, a)

	w.run(t, "ending a concentration on ten creatures", leftByEndingAConcentrationOnTenCreatures(), func() {
		if _, err := a.conditions(t, a.master, e, "Pensantus", conditions, true, true); err != nil {
			t.Fatalf("SetCombatantConditions() error = %v", err)
		}
		if cardOf(t, byLabel(t, a.get(t, a.master), "Goblin 7"), "spell:haste") != nil {
			t.Fatal("Goblin 7 still has Haste")
		}
		if n := sizeWithFollowUps(t, a); n < undoHelpersBudget+500 {
			t.Fatalf("the event takes %d bytes with the lethargies, want over the budget of %d by 500", n, undoHelpersBudget)
		}
	})
	wantChainClosed(t, a, damage)
}

// The familiar's attack takes the warlock's action and an attack of it, and the familiar's reaction: the undo puts
// them all back, when the call took the Attack action and when the warlock had already made one of two attacks.
func TestUndoOfAPactFamiliarsAttack(t *testing.T) {
	t.Parallel()
	for name, setup := range map[string]chainSetup{"the action free": loneWarlock(), "the second of two attacks": twoAttackWarlock()} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := newChainTable(t, setup)
			if len(setup.classes) > 1 {
				if _, err := c.warlockAttacks(t); err != nil {
					t.Fatalf("the warlock's first attack error = %v", err)
				}
			}
			w := newUndoWatch(t, c.armed)
			w.run(t, "the familiar's attack", nil, func() { c.mustFamiliar(t, 1) })
		})
	}
}
