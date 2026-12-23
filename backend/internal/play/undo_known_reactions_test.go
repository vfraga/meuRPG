package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// Snapshot scenarios (undoWatch) of actions that close a reaction window, an offer or a readied
// action, or that pass a turn.

// labelOnTurn is the label of the combatant on turn, or "" for none.
func labelOnTurn(e *playv1.Encounter) string {
	for _, c := range e.GetCombatants() {
		if c.GetId() == e.GetCurrentCombatantId() {
			return c.GetLabel()
		}
	}
	return ""
}

// leftByDamageThatClosesAnEndOfTurnSave is what the undo of TestUndoOfDamageThatClosesAnEndOfTurnSave leaves.
var leftByDamageThatClosesAnEndOfTurnSave = slices.Concat(
	deltaOf("+", "ana bia caio master", "", `combat.currentCombatantId=# | combat.turnGroupIds[0]=#`),
	deltaOf("+", "db", "combatants[#].", `turn_state=idle | turn_state=acting`),
	deltaOf("+", "db", "encounters[#].", `current_combatant_id=#`),
	deltaOf("+", "db", "reaction_windows[#].", `answered_at=set | closed_reason=trigger_gone | outcome={} | status=closed`),
	deltaOf("-", "ana bia caio", "", `combat.reactionWait.detailPt=O turno continua quando ele responder. | combat.reactionWait.titlePt=Esperando o mestre`),
	deltaOf("-", "db", "combatants[#].", `turn_state=ended | turn_state=idle`),
	deltaOf("-", "db", "encounters[#].", `current_combatant_id=#`),
	deltaOf("-", "db", "reaction_windows[#].", `answered_at=null | closed_reason=<nil> | outcome=<nil> | status=open`),
	deltaOf("-", "master", "", `combat.reactionWait.titlePt=Esperando a sua reação`),
	deltaOf("-", "master", "combat.reactionWindows[0].", `
		answerNow=true | effectSave.ability=wis | effectSave.abilityNamePt=Sabedoria | effectSave.bonusKnown=true
		effectSave.dc=10 | effectSave.effectId=# | effectSave.mode=normal | effectSave.modifier=7
		effectSave.phase=EFFECT_PHASE_END | effectSave.skippable=true | effectSave.sourceNamePt=Imobilizar Pessoa
		effectSave.textPt=Teste de resistência de Sabedoria. Se passar, o efeito acaba sobre você. Se falhar, ele continua.
		forYou=true | groupId=# | id=# | kind=REACTION_KIND_EFFECT_SAVE | reactorId=# | reactorLabel=Draco
		status=REACTION_WINDOW_STATUS_OPEN | trigger.actionKey=spell:hold-person | trigger.actionNamePt=Imobilizar Pessoa
		trigger.targetId=# | trigger.targetLabel=Draco`),
)

// A held dragon ended its turn and its save waits. The master takes it to 0 hit points, which closes
// the save and passes the turn: the undo gives the hit points back, and not the save nor the turn.
func TestUndoOfDamageThatClosesAnEndOfTurnSave(t *testing.T) {
	t.Parallel()
	a, e, _ := heldDragon(t)
	w := newUndoWatch(t, a)

	w.run(t, "a damage to 0 that closes the end-of-turn save", leftByDamageThatClosesAnEndOfTurnSave, func() {
		if _, err := a.adjustHP(t, e, "Draco", damageHP(999)); err != nil {
			t.Fatalf("AdjustCombatantHitPoints() error = %v", err)
		}
		if win := a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE); win != nil {
			t.Fatalf("the save window after the damage = %v, want none", win)
		}
		if got := labelOnTurn(a.get(t, a.master)); got == "" || got == "Draco" {
			t.Fatalf("on turn after the damage = %q, want the turn passed", got)
		}
	})
	if got := labelOnTurn(a.get(t, a.master)); got == "Draco" {
		t.Errorf("on turn after the undo = %q, want the turn to stay passed", got)
	}
}

// leftByEndingAConcentrationInItsCreaturesTurn is what the undo of TestUndoOfEndingAConcentrationInItsCreaturesTurn leaves.
var leftByEndingAConcentrationInItsCreaturesTurn = slices.Concat(
	deltaOf("+", "ana bia caio master", "", `combat.currentCombatantId=# | combat.turnGroupIds[0]=#`),
	deltaOf("+", "db", "combatants[#].", `turn_state=acting`),
	deltaOf("+", "db", "encounters[#].", `current_combatant_id=#`),
	deltaOf("+", "db db", "combatants[#].", `turn_state=idle`),
	deltaOf("-", "ana bia caio master", "", `combat.currentCombatantId=# | combat.turnGroupIds[0]=# | combat.turnGroupIds[1]=#`),
	deltaOf("-", "db", "combatants[#].", `turn_state=idle`),
	deltaOf("-", "db", "encounters[#].", `current_combatant_id=#`),
	deltaOf("-", "db db", "combatants[#].", `turn_state=acting`),
)

// It is the wolves' turn and their druid ends the concentration, which dismisses them and passes the
// turn: the undo brings the wolves back, and the turn stays with the next one.
func TestUndoOfEndingAConcentrationInItsCreaturesTurn(t *testing.T) {
	t.Parallel()
	a := newSummoners(t)
	e := a.toSalvia(t, a.summonersFight(t))
	if _, err := a.summonWolves(t, a.bia, e, 13); err != nil {
		t.Fatalf("CastSpell() error = %v", err)
	}
	e = a.mustEndTurn(t, a.bia, e)
	wolves := a.get(t, a.master).GetCurrentCombatantId()
	if got := labelOnTurn(a.get(t, a.master)); got != "Lobo atroz 1" && got != "Lobo atroz 2" {
		t.Fatalf("on turn = %q, want a wolf", got)
	}
	w := newUndoWatch(t, a)

	w.run(t, "ending a concentration in the creatures' turn", leftByEndingAConcentrationInItsCreaturesTurn, func() {
		if _, err := a.conditions(t, a.bia, e, "Sálvia", nil, false, true); err != nil {
			t.Fatalf("SetCombatantConditions() error = %v", err)
		}
		now := a.get(t, a.master)
		if got := labelOnTurn(now); len(now.GetCombatants()) != 4 || got == "" {
			t.Fatalf("after ending the concentration: %d combatants, %q on turn, want the wolves out and the turn passed", len(now.GetCombatants()), got)
		}
	})
	if a.get(t, a.master).GetCurrentCombatantId() == wolves {
		t.Error("the wolves are on turn after the undo, want the turn to stay passed")
	}
}

// leftByADeflectedMissileThrownBack is what the undo of TestUndoOfADeflectedMissileThrownBack leaves.
var leftByADeflectedMissileThrownBack = slices.Concat(
	deltaOf("+", "ana bia caio", "", `log R1 ATTACK id=# Goblin>Reator key=basic:1 outcome=ATTACK_OUTCOME_HIT damage=0/PENDING_DAMAGE_STATUS_ROLLED/false`),
	deltaOf("+", "db", "character_vitals[#].", `resources_used.ki=1`),
	deltaOf("+", "db", "pending_damages[#].", `amount=0 | physical=true | roll_total=0 | status=rolled`),
	deltaOf("+", "db", "reaction_holds[#].", `state=released`),
	deltaOf("+", "db", "reaction_windows[#].", `answered_at=set | outcome.reduction=14 | outcome.used=true | status=answered`),
	deltaOf("+", "master", "", `
		log R1 ATTACK id=# Goblin>Reator key=basic:1 outcome=ATTACK_OUTCOME_HIT undoable damage=0/PENDING_DAMAGE_STATUS_ROLLED/false
		log.undoable=#`),
	deltaOf("+", "vitals", "", `Reator.resources[0].used=1`),
	deltaOf("-", "ana bia caio master", "", `log R1 ATTACK id=# Goblin>Reator key=basic:1 outcome=ATTACK_OUTCOME_HIT damage=0/PENDING_DAMAGE_STATUS_AWAITING_ROLL/false`),
	deltaOf("-", "ana master", "combat.reactionWindows[0].", `
		deflectThrow.attackBonus=5 | deflectThrow.kiLeft=3 | deflectThrow.longRangeFt=60 | deflectThrow.missileNamePt=Arco curto
		deflectThrow.normalRangeFt=20 | forYou=true | groupId=# | id=# | kind=REACTION_KIND_DEFLECT_MISSILES | reactorId=#
		reactorIsPlayer=true | reactorLabel=Reator | secondStep=true | status=REACTION_WINDOW_STATUS_OPEN`),
	deltaOf("-", "bia caio", "", `combat.reactionWait.detailPt=O turno continua quando responder.`),
	deltaOf("-", "bia caio master", "", `combat.reactionWait.titlePt=Esperando a reação de Reator`),
	deltaOf("-", "db", "character_vitals[#].", `resources_used={}`),
	deltaOf("-", "db", "pending_damages[#].", `amount=<nil> | physical=false | roll_total=<nil> | status=awaiting_roll`),
	deltaOf("-", "db", "reaction_holds[#].", `state=held`),
	deltaOf("-", "db", "reaction_windows[#].", `answered_at=null | outcome=<nil> | status=open`),
	deltaOf("-", "master", "", `log.undoable=`),
	deltaOf("-", "master", "combat.reactionWindows[0].", `
		answerNow=true | trigger.actionKey=basic:1 | trigger.actionNamePt=Arco curto | trigger.actorId=#
		trigger.actorLabel=Goblin | trigger.distanceFt=5 | trigger.targetId=# | trigger.targetLabel=Reator`),
)

// A monk caught a missile and throws it back, spending 1 ki and closing the window: the undo of
// the throw leaves the ki spent and the window closed.
func TestUndoOfADeflectedMissileThrownBack(t *testing.T) {
	t.Parallel()
	a, e := reactorFight(t, monkThree)
	hit := a.mustAttack(t, a.master, e, "Goblin", shortBow, "Reator", disadvantage(15))
	a.mustDamage(t, a.master, e, hit.GetPendingDamage().GetId(), typedDamage(6))
	win := a.windowOf(t, a.ana, playv1.ReactionKind_REACTION_KIND_DEFLECT_MISSILES)
	a.mustAnswer(t, a.ana, e, win.GetId(), func(r *playv1.AnswerReactionRequest) {
		r.Answer, r.Roll = playv1.ReactionChoice_REACTION_CHOICE_USE, &playv1.AnswerReactionRequest_Typed{Typed: 8}
	})
	w := newUndoWatch(t, a)

	w.run(t, "the throw back of Deflect Missiles", leftByADeflectedMissileThrownBack, func() {
		if _, err := a.throwBack(t, a.ana, e, win.GetId(), "Reator", "Goblin", disadvantage(15)); err != nil {
			t.Fatalf("RollAttack(throw back) error = %v", err)
		}
		if got := a.windowOf(t, a.ana, playv1.ReactionKind_REACTION_KIND_DEFLECT_MISSILES); got != nil {
			t.Fatalf("the throw's window after the throw = %v, want none", got)
		}
	})
	_, err := a.throwBack(t, a.ana, e, win.GetId(), "Reator", "Goblin", disadvantage(15))
	wantBlockedBy(t, "a second throw", err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NOT_YOUR_TURN_TO_ANSWER)
}

// leftByAMeleeHitThatOffersStunningStrike is what the undo of TestUndoOfAMeleeHitThatOffersStunningStrike leaves.
var leftByAMeleeHitThatOffersStunningStrike = slices.Concat(
	deltaOf("+", "caio master", "combat.hitRiders[0].", `attackerId=# | id=# | kiLeft=5 | kind=HIT_RIDER_KIND_STUNNING_STRIKE | targetId=#`),
	deltaOf("+", "db", "hit_riders[#].", `
		action_key=<nil> | attacker_id=# | choice=<nil> | encounter_id=# | kind=stunning_strike | pending_id=<nil> | round=1
		target_id=# | used=false`),
)

// A monk's melee hit offers Stunning Strike. The master undoes the attack; the offer stays, and
// the monk may still use it.
func TestUndoOfAMeleeHitThatOffersStunningStrike(t *testing.T) {
	t.Parallel()
	a := newArmedWith(t, func(a *armed) {
		a.toren = a.caio.heroWith(t, a.campaignID, "Toren", classLevel("class:monk", 5, ""), abilities(10, 16, 14, 14, 8), nil, nil, nil)
		a.pens = a.ana.hero(t, a.campaignID, "Pensantus", "class:wizard", "race:gnome", 1, abilities(10, 14, 12, 16, 8), nil, []string{fireBolt})
		a.bri = a.bia.hero(t, a.campaignID, "Brisa", "class:fighter", "race:human", 2, abilities(10, 16, 14, 10, 8), []string{rapier}, nil)
	})
	e := a.threeAndAGoblin(t)
	w := newUndoWatch(t, a)
	var offer string

	w.run(t, "a melee hit that offers Stunning Strike", leftByAMeleeHitThatOffersStunningStrike, func() {
		wantHit(t, "a melee hit", a.mustAttack(t, a.caio, e, "Toren", unarmed, "Goblin", d20(15)), hit)
		offers := ridersOfKind(a.get(t, a.caio), playv1.HitRiderKind_HIT_RIDER_KIND_STUNNING_STRIKE)
		if len(offers) != 1 {
			t.Fatalf("Stunning Strike offers = %v, want one", offers)
		}
		offer = offers[0].GetId()
	})
	// Hit again, the monk has an offer more; with that hit undone too no hit stands, and the first offer is good.
	a.mustAttack(t, a.caio, e, "Toren", unarmed, "Goblin", d20(15))
	if got := len(ridersOfKind(a.get(t, a.caio), playv1.HitRiderKind_HIT_RIDER_KIND_STUNNING_STRIKE)); got != 2 {
		t.Errorf("Stunning Strike offers after the undo and a second hit = %d, want 2", got)
	}
	a.undoLast(t, a.get(t, a.master))
	if _, err := a.useRider(t, a.caio, e, offer, playv1.HitRiderChoice_HIT_RIDER_CHOICE_STUN); err != nil {
		t.Errorf("UseHitRider(stun) of the undone hit error = %v, want it taken", err)
	}
}

// leftByAConditionThatClosesAShieldWindow is what the undo of TestUndoOfAConditionThatClosesAShieldWindow leaves.
var leftByAConditionThatClosesAShieldWindow = slices.Concat(
	deltaOf("+", "db", "pending_damages[#].", `status=awaiting_roll`),
	deltaOf("+", "db", "reaction_windows[#].", `answered_at=set | closed_reason=reactor_incapacitated | outcome={} | status=closed`),
	deltaOf("-", "ana master", "combat.reactionPrompts[0].", `
		attackNamePt=Cimitarra | attackerLabel=Capitão Goblin | pendingDamageId=# | spellKey=spell:shield
		spellNamePt=Escudo Arcano | targetId=#`),
	deltaOf("-", "ana master", "combat.reactionPrompts[0].slots[0].", `free=4 | level=1 | total=4`),
	deltaOf("-", "ana master", "combat.reactionPrompts[0].slots[1].", `free=2 | level=2 | total=2`),
	deltaOf("-", "ana master", "combat.reactionWindows[0].", `
		forYou=true | groupId=# | id=# | kind=REACTION_KIND_SHIELD | reactorId=# | reactorIsPlayer=true | reactorLabel=Pensantus
		shield.attackNamePt=Cimitarra | shield.attackerLabel=Capitão Goblin | shield.pendingDamageId=# | shield.slots[0].free=4
		shield.slots[0].level=1 | shield.slots[0].total=4 | shield.slots[1].free=2 | shield.slots[1].level=2
		shield.slots[1].total=2 | shield.spellNamePt=Escudo Arcano | status=REACTION_WINDOW_STATUS_OPEN`),
	deltaOf("-", "bia caio", "", `combat.reactionWait.detailPt=O turno continua quando responder.`),
	deltaOf("-", "bia caio master", "", `combat.reactionWait.titlePt=Esperando a reação de Pensantus`),
	deltaOf("-", "db", "pending_damages[#].", `status=awaiting_reaction`),
	deltaOf("-", "db", "reaction_windows[#].", `answered_at=null | closed_reason=<nil> | outcome=<nil> | status=open`),
	deltaOf("-", "master", "combat.reactionPrompts[0].", `attackerId=#`),
	deltaOf("-", "master", "combat.reactionWindows[0].", `
		answerNow=true | trigger.actionKey=basic:0 | trigger.actionNamePt=Cimitarra | trigger.actorId=#
		trigger.actorLabel=Capitão Goblin | trigger.armorClassWithShield=17 | trigger.attackTotal=13 | trigger.distanceFt=5
		trigger.targetArmorClass=12 | trigger.targetId=# | trigger.targetLabel=Pensantus`),
)

// A hit on Pensantus waits for Shield. The master stuns him, which closes the window and lets the hit
// go on: the undo of the condition leaves the window closed.
func TestUndoOfAConditionThatClosesAShieldWindow(t *testing.T) {
	t.Parallel()
	a := newCasters(t)
	e := a.castersFightNPCFirst(t)
	id := a.mustAttack(t, a.master, e, "Capitão Goblin", sword, "Pensantus", d20(9)).GetPendingDamage().GetId()
	if a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_SHIELD) == nil {
		t.Fatalf("windows = %v, want Pensantus's Shield", a.windows(t, a.master))
	}
	w := newUndoWatch(t, a)

	w.run(t, "a condition that closes a Shield window", leftByAConditionThatClosesAShieldWindow, func() {
		if _, err := a.conditions(t, a.master, e, "Pensantus", []string{"condition:stunned"}, true, false); err != nil {
			t.Fatalf("SetCombatantConditions() error = %v", err)
		}
		if win := a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_SHIELD); win != nil {
			t.Fatalf("the Shield window after the condition = %v, want none", win)
		}
	})
	_, err := a.useReaction(t, a.ana, e, id, slotOfLevel(1))
	wantBlockedBy(t, "UseReaction(Shield) after the undo", err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NOT_AWAITING_REACTION)
}

// shieldWindows are the open Shield windows the master reads.
func shieldWindows(t *testing.T, a *armed) []*playv1.ReactionWindow {
	t.Helper()
	var out []*playv1.ReactionWindow
	for _, w := range a.windows(t, a.master) {
		if w.GetKind() == playv1.ReactionKind_REACTION_KIND_SHIELD {
			out = append(out, w)
		}
	}
	return out
}

// leftByShieldAgainstOneOfTwoRays is what the undo of TestUndoOfShieldAgainstOneOfTwoRays leaves.
// The zero in the Mage's count of slots is another action's too.
var leftByShieldAgainstOneOfTwoRays = slices.Concat(
	deltaNPCSlotsZero,
	deltaOf("+", "db", "pending_damages[#].", `status=awaiting_roll`),
	deltaOf("+", "db", "reaction_windows[#].", `answered_at=set | closed_reason=reaction_spent | outcome={} | status=closed`),
	deltaOf("-", "db", "pending_damages[#].", `status=awaiting_reaction`),
	deltaOf("-", "db", "reaction_windows[#].", `answered_at=null | closed_reason=<nil> | outcome=<nil> | status=open`),
	deltaOf("-", "master", "combat.reactionPrompts[1].", `attackerId=# | attackerLabel=Pensantus | pendingDamageId=# | spellKey=spell:shield | spellNamePt=Escudo Arcano | targetId=#`),
	deltaOf("-", "master", "combat.reactionPrompts[1].slots[0].", `free=4 | level=1 | total=4`),
	deltaOf("-", "master", "combat.reactionPrompts[1].slots[1].", `free=3 | level=2 | total=3`),
	deltaOf("-", "master", "combat.reactionPrompts[1].slots[2].", `free=3 | level=3 | total=3`),
	deltaOf("-", "master", "combat.reactionPrompts[1].slots[3].", `free=3 | level=4 | total=3`),
	deltaOf("-", "master", "combat.reactionPrompts[1].slots[4].", `free=1 | level=5 | total=1`),
	deltaOf("-", "master", "combat.reactionWindows[1].", `
		answerNow=true | forYou=true | groupId=# | id=# | kind=REACTION_KIND_SHIELD | reactorId=# | reactorLabel=Mago
		shield.attackerLabel=Pensantus | shield.pendingDamageId=# | shield.slots[0].free=4 | shield.slots[0].level=1
		shield.slots[0].total=4 | shield.slots[1].free=3 | shield.slots[1].level=2 | shield.slots[1].total=3
		shield.slots[2].free=3 | shield.slots[2].level=3 | shield.slots[2].total=3 | shield.slots[3].free=3
		shield.slots[3].level=4 | shield.slots[3].total=3 | shield.slots[4].free=1 | shield.slots[4].level=5
		shield.slots[4].total=1 | shield.spellNamePt=Escudo Arcano | status=REACTION_WINDOW_STATUS_OPEN
		trigger.actionKey=spell:scorching-ray | trigger.actionNamePt=Raio Ardente | trigger.actorId=#
		trigger.actorLabel=Pensantus | trigger.armorClassWithShield=19 | trigger.attackTotal=17 | trigger.distanceFt=10
		trigger.targetArmorClass=14 | trigger.targetId=# | trigger.targetLabel=Mago`),
)

// Two rays of Scorching Ray hit a Mage, each with a Shield window. It answers one with Shield, which
// closes the other: the undo opens the first alone.
func TestUndoOfShieldAgainstOneOfTwoRays(t *testing.T) {
	t.Parallel()
	a, e := monsterFightOn(t, newTableCasters(t), mageKey, "Mago")
	e = a.passTo(t, e, "Pensantus")
	a.h.roller.queue(10, 10, 2) // two rays at the Mage hit, the one at the Goblin misses
	a.mustCast(t, a.ana, e, "Pensantus", scorchingRay, slotOfLevel(2), []*playv1.SpellTarget{darts(a, t, "Mago", 2), darts(a, t, "Goblin", 1)}, poolInApp)
	counter := a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_COUNTERSPELL)
	a.mustAnswer(t, a.master, e, counter.GetId(), passAnswer) // the Mage may counter the cast: it does not
	open := shieldWindows(t, a)
	if len(open) != 2 {
		t.Fatalf("Shield windows = %v, want one for each ray on the Mage", a.windows(t, a.master))
	}
	w := newUndoWatch(t, a)

	w.run(t, "Shield against one of two rays", leftByShieldAgainstOneOfTwoRays, func() {
		a.mustAnswer(t, a.master, e, open[0].GetId(), useAnswer(1))
		if got := shieldWindows(t, a); len(got) != 0 {
			t.Fatalf("Shield windows after Shield = %v, want none", got)
		}
	})
	if got := shieldWindows(t, a); len(got) != 1 || got[0].GetId() != open[0].GetId() {
		t.Errorf("Shield windows after the undo = %v, want the first ray's alone", got)
	}
}

// leftByDefeatingTheReactorOfAnOffer is what the undo of TestUndoOfDefeatingTheReactorOfAnOffer leaves.
var leftByDefeatingTheReactorOfAnOffer = slices.Concat(
	deltaOf("+", "db", "opportunity_offers[#].", `answered_at=set | state=skipped`),
	deltaOf("-", "caio", "", `combat.reactionWait.detailPt=O turno continua quando ele responder. | combat.reactionWait.titlePt=Esperando o mestre`),
	deltaOf("-", "caio master", "combat.opportunityOffers[0].", `id=# | moverId=# | moverLabel=Toren | reactorId=# | reactorLabel=Goblin 1`),
	deltaOf("-", "db", "opportunity_offers[#].", `answered_at=null | state=pending`),
	deltaOf("-", "master", "", `combat.reactionWait.titlePt=Esperando a sua reação`),
	deltaOf("-", "master", "combat.opportunityOffers[0].", `forYou=true | leftCol=6 | leftRow=7`),
	deltaOf("-", "master", "combat.opportunityOffers[0].attacks[0].", `key=basic:0 | namePt=Cimitarra`),
	deltaOf("-", "master", "combat.reactionWindows[0].", `
		answerNow=true | forYou=true | groupId=# | id=# | kind=REACTION_KIND_OPPORTUNITY | reactorId=# | reactorLabel=Goblin 1
		status=REACTION_WINDOW_STATUS_OPEN | trigger.actorId=# | trigger.actorLabel=Toren | trigger.targetId=#
		trigger.targetLabel=Goblin 1`),
)

// Toren walked out of a goblin's reach and the goblin's offer waits. The master takes the goblin to
// 0 hit points: the undo gives the goblin back, and its offer stays skipped.
func TestUndoOfDefeatingTheReactorOfAnOffer(t *testing.T) {
	t.Parallel()
	c := newCave(t)
	e := c.oppFight(t)
	c.leaveGoblin(t)
	offers := c.offersOf(t, c.master)
	if len(offers) != 1 {
		t.Fatalf("offers = %v, want Goblin 1's", offers)
	}
	w := newUndoWatch(t, c.armed)

	w.run(t, "a damage to 0 on the reactor of an offer", leftByDefeatingTheReactorOfAnOffer, func() {
		if _, err := c.adjustHP(t, e, "Goblin 1", damageHP(999)); err != nil {
			t.Fatalf("AdjustCombatantHitPoints() error = %v", err)
		}
		if got := c.offersOf(t, c.master); len(got) != 0 {
			t.Fatalf("offers after the goblin fell = %v, want none", got)
		}
	})
	if err := c.decline(t, c.master, offers[0].GetId()); connect.CodeOf(err) != connect.CodeAborted {
		t.Errorf("DeclineOpportunity() after the undo error = %v, want it refused: the offer stays skipped", err)
	}
}

// leftByDefeatingAReadier is what the undo of TestUndoOfDefeatingAReadier leaves.
var leftByDefeatingAReadier = slices.Concat(
	deltaOf("+", "ana bia caio master", "", `log R1 READIED_LOST id=# Goblin>`),
	deltaOf("+", "db", "readied_actions[#].", `status=lost`),
	deltaOf("+", "master", "", `log R1 ACTION_READIED id=# Goblin> key=standard:ready | log.undoable=`),
	deltaOf("-", "db", "readied_actions[#].", `status=waiting`),
	deltaOf("-", "master", "", `log R1 ACTION_READIED id=# Goblin> key=standard:ready undoable | log.undoable=#`),
	deltaOf("-", "master", "combat.combatants[3].", `
		readied.actionKey=basic:0 | readied.actionNamePt=Cimitarra | readied.id=# | readied.kind=READIED_KIND_ATTACK
		readied.round=1 | readied.status=READIED_STATUS_WAITING | readied.targetCombatantId=#
		readied.triggerText=Se o goblin sair de trás da caixa`),
)

// A goblin readied an attack. The master takes it to 0 hit points, which loses the readied action;
// the undo gives the goblin back without it, and the Ready can no longer be undone (an accepted limit).
func TestUndoOfDefeatingAReadier(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.passTo(t, a.threeAndAGoblin(t), "Goblin")
	w := newUndoWatch(t, a)
	a.mustReady(t, a.master, &playv1.ReadyActionRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, "Goblin"), IdempotencyKey: newKey(),
		TriggerText: readyTrigger, Kind: playv1.ReadiedKind_READIED_KIND_ATTACK, ActionKey: sword, TargetCombatantId: a.id(t, "Toren"),
	})
	ready := lastUndoable(t, a)

	w.run(t, "a damage to 0 on a readier", leftByDefeatingAReadier, func() {
		if _, err := a.adjustHP(t, e, "Goblin", damageHP(999)); err != nil {
			t.Fatalf("AdjustCombatantHitPoints() error = %v", err)
		}
		if got := a.readiedStatus(t, "Goblin"); got != readiedLost {
			t.Fatalf("the goblin's readied rows = %q, want one lost", got)
		}
	})
	wantChainClosed(t, a, ready)
}
