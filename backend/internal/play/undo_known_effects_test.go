package play

import (
	"slices"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// Snapshot scenarios (undoWatch) of actions that end an effect, a state, a zone or a form.

// lastUndoable is the event the master may undo now, which must exist.
func lastUndoable(t *testing.T, a *armed) string {
	t.Helper()
	id := a.log(t, a.master, a.get(t, a.master)).GetUndoableEventId()
	if id == "" {
		t.Fatal("the log offers no event to undo")
	}
	return id
}

// wantChainClosed requires the log to offer no undo and the undo of the earlier event to be refused.
func wantChainClosed(t *testing.T, a *armed, earlier string) {
	t.Helper()
	e := a.get(t, a.master)
	if id := a.log(t, a.master, e).GetUndoableEventId(); id != "" {
		t.Errorf("the log offers the undo of %s, want none", id)
	}
	wantEncounterBlocked(t, a.undo(t, a.master, e, earlier), blockedNothingToUndo)
}

// leftByEndingAConcentrationThatTakesItsZoneAway is what the undo of TestUndoOfEndingAConcentrationThatTakesItsZoneAway leaves.
var leftByEndingAConcentrationThatTakesItsZoneAway = slices.Concat(
	deltaOf("+", "ana bia caio master", "", `log R1 EFFECT id=# Toren> key=spell:moonbeam effect=COMBAT_LOG_EFFECT_CHANGE_ENDED/concentration`),
	deltaOf("+", "master", "", `log R1 ATTACK id=# Pensantus>Ogro key=spell:fire-bolt outcome=ATTACK_OUTCOME_MISS | log.undoable=`),
	deltaOf("-", "ana bia", "combat.zones[0].", `detailsHidden=true`),
	deltaOf("-", "ana bia caio master", "combat.zones[0].", `
		concentration=true | id=# | movement=SPELL_ZONE_MOVEMENT_ACTION | origin.col=18 | origin.row=7 | ownerCombatantId=#
		ownerLabel=Toren | shape=SPELL_AREA_SHAPE_CYLINDER | sizeFt=5 | spellKey=spell:moonbeam | spellNamePt=Raio Lunar
		visibility=SPELL_ZONE_VISIBILITY_EVERYONE`),
	deltaOf("-", "ana bia caio master", "combat.zones[0].squares[0].", `col=18 | row=6`),
	deltaOf("-", "ana bia caio master", "combat.zones[0].squares[1].", `col=17 | row=7`),
	deltaOf("-", "ana bia caio master", "combat.zones[0].squares[2].", `col=18 | row=7`),
	deltaOf("-", "ana bia caio master", "combat.zones[0].squares[3].", `col=19 | row=7`),
	deltaOf("-", "ana bia caio master", "combat.zones[0].squares[4].", `col=18 | row=8`),
	deltaOf("-", "caio master", "combat.zones[0].", `
		damageDice=2d10 | damageTypeKey=damage-type:radiant | damageTypeNamePt=radiante | halfOnSave=true | roundsLeft=10
		saveAbility=con | saveDc=13`),
	deltaOf("-", "db", "spell_zones[#].", `
		cast_id=# | concentration=true | damage_dice=2d10 | damage_type=damage-type:radiant | def=<nil> | encounter_id=#
		ends_round=11 | hit_marks={} | origin_col=18 | origin_row=7 | owner_id=# | save_ability=con | save_dc=13 | slot_level=2
		spell_key=spell:moonbeam | squares[0][0]=18 | squares[0][1]=6 | squares[1][0]=17 | squares[1][1]=7 | squares[2][0]=18
		squares[2][1]=7 | squares[3][0]=19 | squares[3][1]=7 | squares[4][0]=18 | squares[4][1]=8 | started_round=1 | wall_dx=0
		wall_dy=0 | wall_length_ft=0 | wall_side=`),
	deltaOf("-", "master", "combat.zones[0].", `notes[0]=master_moonlight`),
	deltaOf("-", "master", "", `log R1 ATTACK id=# Pensantus>Ogro key=spell:fire-bolt outcome=ATTACK_OUTCOME_MISS undoable | log.undoable=#`),
)

// A druid holds a Moonbeam on the map and the last action was Pensantus's attack. The master ends
// the concentration: its undo gives the concentration back without the zone, and the line of the
// zone's end closes the chain, so the attack cannot be undone.
func TestUndoOfEndingAConcentrationThatTakesItsZoneAway(t *testing.T) {
	t.Parallel()
	c := druidCave(t)
	c.zoneFight(t)
	c.mustCastArea(t, c.caio, "Toren", moonbeamKey, slotOfLevel(2), at(18, 7), nil)
	e := c.passTo(t, c.get(t, c.master), "Pensantus")
	w := newUndoWatch(t, c.armed)
	c.mustAttack(t, c.ana, e, "Pensantus", fireBolt, "Ogro", d20(2))
	attack := lastUndoable(t, c.armed)
	c.oneZone(t, c.master, moonbeamKey)

	w.run(t, "ending the concentration of a Moonbeam", leftByEndingAConcentrationThatTakesItsZoneAway, func() {
		if _, err := c.conditions(t, c.master, e, "Toren", nil, false, true); err != nil {
			t.Fatalf("SetCombatantConditions() error = %v", err)
		}
		if zs := zonesOf(c.get(t, c.master), moonbeamKey); len(zs) != 0 {
			t.Fatalf("Moonbeam zones after ending the concentration = %v, want none", zs)
		}
	})
	wantChainClosed(t, c.armed, attack)
}

// leftByACastWhoseSaveSpendsResistance is what the undo of TestUndoOfACastWhoseSaveSpendsResistance leaves.
var leftByACastWhoseSaveSpendsResistance = slices.Concat(
	deltaOf("+", "ana bia caio", "", `log R1 CONDITIONS_CHANGED id=# >Brisa`),
	deltaOf("+", "caio master", "", `log R1 EFFECT id=# Brisa>Toren effect=COMBAT_LOG_EFFECT_CHANGE_ENDED/concentration`),
	deltaOf("+", "db", "combatants[#].", `concentration_spell=<nil>`),
	deltaOf("+", "master", "", `log R1 CONDITIONS_CHANGED id=# >Brisa undoable | log R1 HIT_POINTS_ADJUSTED id=# >Goblin hidden | log.undoable=#`),
	deltaOf("-", "ana bia caio master", "combat.combatants[2].", `concentrating=true | concentrationSpell=spell:resistance | concentrationSpellNamePt=Resistência`),
	deltaOf("-", "master", "combat.combatants[2].", `concentrationNameSeen=true`),
	deltaOf("-", "caio master", "combat.combatants[1].effects[0].", `
		casterId=# | clockTextPt=Restam 10 rodadas: acaba no turno de Brisa, na rodada 11. | concentration=true
		durationKind=EFFECT_DURATION_KIND_ROUNDS | encounterId=# | endsAt=set | groupId=# | id=#
		modifiers[0].appliesTo[0]=EFFECT_ROLL_KIND_SAVE | modifiers[0].die=4 | modifiers[0].kind=EFFECT_MODIFIER_KIND_ROLL_DIE
		modifiers[0].sign=1 | originPt=De Brisa | roundsLeft=10 | sourceKey=spell:resistance | sourceKind=EFFECT_SOURCE_KIND_SPELL
		sourceNamePt=Resistência | tagsPt[0]=+1d4 em um teste de resistência, uma vez | targetIds[0]=# | targetLabels[0]=Toren`),
	deltaOf("-", "db", "combatant_states[#].", `
		amount=0 | audience=owner | combatant_id=# | concentration=true | condition_keys=[] | duration_kind=rounds | encounter_id=#
		end_save_ability=<nil> | ends_combatant_id=# | ends_phase=start_of_turn | ends_round=11 | follows_key=<nil> | group_id=#
		kind=effect | modifiers[0].applies_to[0]=save | modifiers[0].die=4 | modifiers[0].kind=roll_die | modifiers[0].once=true
		modifiers[0].sign=1 | on_fail_effect=<nil> | player_label=<nil> | player_visible=true | save_dc=<nil> | source_id=#
		source_key=spell:resistance | source_kind=spell | start_save_ability=<nil> | started_round=1 | trigger_damage_type=<nil>
		trigger_dice=<nil> | trigger_max_triggers=<nil> | triggers_fired=0`),
	deltaOf("-", "db", "combatants[#].", `concentration_spell=spell:resistance`),
	deltaOf("-", "master", "", `log R1 HIT_POINTS_ADJUSTED id=# >Goblin undoable hidden | log.undoable=#`),
	deltaOf("-", "master", "combat.combatants[1].effects[0].", `audience=EFFECT_AUDIENCE_OWNER | endTextPt=Restam 10 rodadas: acaba no turno de Brisa, rodada 11. | playerVisible=true`),
)

// Brisa concentrates on Resistance on Toren and the last action was the master's damage on the
// Goblin. Toren's save against Hold Person spends the die: the undo of the cast leaves the effect and
// the concentration ended, a second undo gives the concentration back with no effect under it, and
// the damage cannot be undone.
func TestUndoOfACastWhoseSaveSpendsResistance(t *testing.T) {
	t.Parallel()
	a := newCasters(t)
	e := a.castersFight(t, 1)
	a.mustAddEffect(t, e, resistanceKey, []string{"Toren"}, withCaster(t, a, "Brisa"))
	if got := byLabel(t, a.get(t, a.master), "Brisa").GetConcentrationSpell(); got != resistanceKey {
		t.Fatalf("Brisa concentrates on %q, want Resistance", got)
	}
	w := newUndoWatch(t, a)
	if _, err := a.adjustHP(t, e, "Goblin", damageHP(1)); err != nil {
		t.Fatalf("AdjustCombatantHitPoints() error = %v", err)
	}
	damage := lastUndoable(t, a)

	w.run(t, "a save that spends Resistance", leftByACastWhoseSaveSpendsResistance, func() {
		a.h.roller.queue(15, 2) // Toren's d20 and the d4: he saves
		a.mustCast(t, a.ana, e, "Pensantus", holdPerson, slotOfLevel(2), a.at(t, "Toren"), noCastRoll)
		if cardOf(t, byLabel(t, a.get(t, a.master), "Toren"), resistanceKey) != nil {
			t.Fatal("Toren still has Resistance after the save")
		}
	})
	a.undoLast(t, a.get(t, a.master)) // the end of Brisa's concentration, an event of its own
	now := a.get(t, a.master)
	if got := byLabel(t, now, "Brisa").GetConcentrationSpell(); got != resistanceKey || cardOf(t, byLabel(t, now, "Toren"), resistanceKey) != nil {
		t.Errorf("after the second undo Brisa concentrates on %q, want Resistance with no effect on Toren", got)
	}
	wantChainClosed(t, a, damage)
}

// leftByAreaDamageThatEndsAnotherTargetsConcentration is what the undo of TestUndoOfAreaDamageThatEndsAnotherTargetsConcentration leaves.
var leftByAreaDamageThatEndsAnotherTargetsConcentration = slices.Concat(
	deltaOf("+", "ana bia caio master", "", `log R1 CONDITIONS_CHANGED id=# >Goblin 2`),
	deltaOf("+", "db", "combatants[#].", `concentration_spell=<nil>`),
	deltaOf("-", "ana bia caio master", "combat.combatants[4].", `concentrating=true`),
	deltaOf("-", "master", "combat.combatants[4].", `concentrationNameSeen=false | concentrationSpell=spell:hold-person | concentrationSpellNamePt=Imobilizar Pessoa`),
	deltaOf("-", "db", "combatants[#].", `concentration_spell=spell:hold-person`),
)

// Goblin 2 concentrates on Hold Person on Brisa, outside a Fireball. The damage rolled for
// Goblin 1 fells the Goblins: the undo gives the hit points and the Hold Person back, and not Goblin
// 2's concentration on it.
func TestUndoOfAreaDamageThatEndsAnotherTargetsConcentration(t *testing.T) {
	t.Parallel()
	c := newAreaCave(t)
	e := c.areaFight(t)
	c.mustAddEffect(t, e, holdPerson, []string{"Brisa"}, withCaster(t, c.armed, "Goblin 2"))
	c.h.roller.queue(1, 1, 1, 1) // the saves all fail
	cast := c.mustCastArea(t, c.ana, "Pensantus", fireball, slotOfLevel(3), at(20, 7), nil)
	pendings := cast.GetCast().GetPendingDamages()
	i := slices.IndexFunc(pendings, func(p *playv1.PendingDamage) bool { return p.GetTargetId() == c.id(t, "Goblin 1") })
	if i < 0 {
		t.Fatalf("no pending damage for Goblin 1 in %v", pendings)
	}
	w := newUndoWatch(t, c.armed)

	w.run(t, "a Fireball that kills the concentrating Goblin", leftByAreaDamageThatEndsAnotherTargetsConcentration, func() {
		c.h.roller.queue(2, 2, 2, 2, 2, 2, 2, 2)
		c.mustDamage(t, c.ana, e, pendings[i].GetId(), inAppDamage)
		now := c.get(t, c.master)
		if got := byLabel(t, now, "Goblin 2").GetConcentrationSpell(); got != "" {
			t.Fatalf("Goblin 2 concentrates on %q after the damage, want none", got)
		}
		if cardOf(t, byLabel(t, now, "Brisa"), holdPerson) != nil {
			t.Fatal("Brisa is still held after Goblin 2 fell")
		}
	})
}

// leftByDamageThatEndsAFrenziedRage is what the undo of TestUndoOfDamageThatEndsAFrenziedRage leaves.
var leftByDamageThatEndsAFrenziedRage = slices.Concat(
	deltaOf("+", "ana bia caio master", "", `log R1 STATE_CHANGED id=# Brisa>`),
	deltaOf("+", "bia master", "", `log R1 EXHAUSTION id=# Brisa> effect=COMBAT_LOG_EFFECT_CHANGE_UNSPECIFIED/frenzy`),
	deltaOf("+", "bia master", "combat.combatants[0].", `conditionNamesPt[0]=Exaustão | conditions[0]=condition:exhaustion | exhaustionLevel=1`),
	deltaOf("+", "db", "character_vitals[#].", `exhaustion_level=1`),
	deltaOf("+", "db", "combatants[#].", `conditions[0]=condition:exhaustion | effect_conditions[0]=condition:exhaustion | exhaustion_level=1 | took_damage=false`),
	deltaOf("+", "master", "", `
		log R1 ATTACK id=# Goblin>Brisa key=basic:0 outcome=ATTACK_OUTCOME_CRITICAL_HIT damage=14/PENDING_DAMAGE_STATUS_ROLLED/false
		log.undoable=`),
	deltaOf("+", "vitals", "", `Brisa.exhaustionLevel=1`),
	deltaOf("-", "ana bia caio master", "combat.combatants[0].states[0].", `
		effectPt=Resistência a concussão, perfurante e cortante · +2 no dano corpo a corpo com Força · vantagem em testes e testes de resistência de Força · não conjura nem se concentra. Acaba no fim da vez se não atacar uma criatura hostil nem sofrer dano. Em frenesi: um ataque corpo a corpo como ação bônus em cada turno seguinte; quando a fúria acabar, ganha 1 nível de exaustão.
		endsRound=11 | frenzy=true | id=# | kind=COMBATANT_STATE_KIND_RAGE | labelPt=Em frenesi`),
	deltaOf("-", "bia master", "combat.combatants[0].", `tookDamageSinceLastTurn=true`),
	deltaOf("-", "db", "character_vitals[#].", `exhaustion_level=0`),
	deltaOf("-", "db", "combatant_states[#].", `
		amount=2 | audience=all | combatant_id=# | concentration=false | condition_keys=[] | duration_kind=<nil> | encounter_id=#
		end_save_ability=<nil> | ends_combatant_id=<nil> | ends_phase=<nil> | ends_round=11 | follows_key=<nil> | group_id=<nil>
		kind=rage | modifiers=[] | on_fail_effect=<nil> | player_label=<nil> | player_visible=true | save_dc=<nil> | source_id=#
		source_key=<nil> | source_kind=<nil> | start_save_ability=<nil> | started_round=1 | trigger_damage_type=<nil>
		trigger_dice=<nil> | trigger_max_triggers=<nil> | triggers_fired=0`),
	deltaOf("-", "db", "combatants[#].", `conditions=[] | effect_conditions=[] | exhaustion_level=0 | took_damage=true`),
	deltaOf("-", "master", "", `
		log R1 ATTACK id=# Goblin>Brisa key=basic:0 outcome=ATTACK_OUTCOME_CRITICAL_HIT undoable damage=14/PENDING_DAMAGE_STATUS_ROLLED/false
		log.undoable=#`),
)

// Brisa rages in a frenzy with 5 hit points and no exhaustion, a damage since her last turn already
// counts to keep the rage, and a damage that takes her to 0 waits. The undo of applying it gives the
// hit points back, and not the rage, its mark of a damage taken nor the exhaustion the frenzy's end
// cost; the damage roll cannot be undone.
func TestUndoOfDamageThatEndsAFrenziedRage(t *testing.T) {
	t.Parallel()
	a, e := berserkerTable(t, 3, "subclass:berserker")
	if _, err := a.rage(t, e, true); err != nil {
		t.Fatalf("TakeAction(Rage, frenzy) error = %v", err)
	}
	a.mustAttack(t, a.bia, e, "Brisa", battleaxe, "Goblin", d20(2)) // an attack keeps the rage
	e = a.passTo(t, e, "Goblin")
	a.h.roller.queue(1)
	first := a.mustAttack(t, a.master, e, "Goblin", sword, "Brisa", d20(19)).GetPendingDamage().GetId()
	a.mustDamage(t, a.master, e, first, inAppDamage)
	if _, err := a.settle(t, a.master, e, first, true); err != nil {
		t.Fatalf("ApplyPendingDamage(the first) error = %v", err)
	}
	if !byLabel(t, a.get(t, a.master), "Brisa").GetTookDamageSinceLastTurn() {
		t.Fatal("the first damage did not count to keep the rage")
	}
	a.hurt(t, a.bri, 5)
	w := newUndoWatch(t, a)
	hit := a.mustAttack(t, a.master, e, "Goblin", sword, "Brisa", confirmingAttack(d20(20), []playv1.MasterRule{ruleActionUsed}))
	id := hit.GetPendingDamage().GetId()
	a.h.roller.queue(6, 6)
	a.mustDamage(t, a.master, e, id, inAppDamage) // halved by the rage, still more than 5
	roll := lastUndoable(t, a)

	w.run(t, "a damage that takes a frenzied barbarian to 0", leftByDamageThatEndsAFrenziedRage, func() {
		if _, err := a.settle(t, a.master, e, id, true); err != nil {
			t.Fatalf("ApplyPendingDamage() error = %v", err)
		}
		if hp, chip := a.vitals(t, a.bri).GetHitPointsCurrent(), frenzyChip(t, a.get(t, a.master)); hp != 0 || chip != nil {
			t.Fatalf("Brisa has %d hit points and rage %v, want 0 and no rage", hp, chip)
		}
		if got := a.brisasExhaustion(t); got != 1 {
			t.Fatalf("exhaustion after the frenzy ended = %d, want 1", got)
		}
	})
	wantChainClosed(t, a, roll)
}

// leftByUnconsciousThatEndsABeastForm is what the undo of TestUndoOfUnconsciousThatEndsABeastForm leaves.
var leftByUnconsciousThatEndsABeastForm = slices.Concat(
	deltaOf("+", "ana bia caio master", "", `log R1 WILD_SHAPE id=# Sálvia>`),
	deltaOf("+", "bia master", "combat.combatants[0].", `movementLeftDft=300 | movementLeftFt=30 | speedDft=300 | speedFt=30 | speedsNow.walkDft=300`),
	deltaOf("+", "db", "combatants[#].", `jump_high_dft=30 | jump_long_dft=110 | speed_ft=30`),
	deltaOf("+", "master", "combat.combatants[0].", `armorClass=11`),
	deltaOf("-", "ana bia caio master", "combat.combatants[0].", `wildShapeBeastKey=monster:wolf | wildShapeBeastNamePt=Lobo`),
	deltaOf("-", "bia master", "combat.combatants[0].", `
		movementLeftDft=400 | movementLeftFt=40 | speedDft=400 | speedFt=40 | speedsNow.walkDft=400 | wildShapeHitPointsCurrent=6
		wildShapeHitPointsMax=11`),
	deltaOf("-", "db", "", `character_wild_shapes[.beast=monster:wolf,.character_id=#,.hp=6]={}`),
	deltaOf("-", "db", "combatants[#].", `jump_high_dft=40 | jump_long_dft=120 | speed_ft=40`),
	deltaOf("-", "master", "combat.combatants[0].", `armorClass=13`),
	deltaOf("-", "vitals", "", `
		Sálvia.wildShape.armorClass=13 | Sálvia.wildShape.beastKey=monster:wolf | Sálvia.wildShape.beastNamePt=Lobo
		Sálvia.wildShape.hitPointsCurrent=6 | Sálvia.wildShape.hitPointsMax=11 | Sálvia.wildShape.secondsLeft=7200
		Sálvia.wildShape.secondsTotal=7200 | Sálvia.wildShape.timeLeftPt=2 h restantes`),
)

// A druid in a beast form, with hurt beast hit points, is made unconscious by the master. The undo
// gives back neither the form nor its hit points, and the form's clock runs again on a druid with no
// form (an accepted limit).
func TestUndoOfUnconsciousThatEndsABeastForm(t *testing.T) {
	t.Parallel()
	s := newShapers(t)
	e := s.fight(t)
	s.mustAssume(t, s.bia, s.bri, wolfKey)
	s.correct(t, s.bri, func(r *playv1.AdjustCharacterVitalsRequest) { r.WildShapeHitPointsCurrent = new(int32(6)) })
	w := newUndoWatch(t, s.armed)

	w.run(t, "Unconscious on a druid in a beast form", leftByUnconsciousThatEndsABeastForm, func() {
		s.setConditions(t, e, "Sálvia", unconscious)
		if got := s.vitals(t, s.bri).GetWildShape(); got != nil {
			t.Fatalf("Sálvia's form after Unconscious = %v, want none", got)
		}
		if round, _ := s.formClocks(t); round != -1 {
			t.Fatalf("the form's clock runs to round %d after the form ended, want none", round)
		}
	})
	if round, _ := s.formClocks(t); round == -1 {
		t.Error("the form has no clock after the undo, want its row back")
	}
}

// leftByPatientDefenseAfterADodge is what the undo of TestUndoOfPatientDefenseAfterADodge leaves.
var leftByPatientDefenseAfterADodge = slices.Concat(
	deltaOf("-", "ana bia caio master", "combat.combatants[0].states[0].", `
		effectPt=Ataques contra a criatura têm desvantagem se quem ataca é visto, e ela tem vantagem em testes de resistência de Destreza. Acaba no começo da próxima vez dela.
		endsCombatantId=# | endsPhase=STATE_PHASE_START_OF_TURN | id=# | kind=COMBATANT_STATE_KIND_DODGING | labelPt=Esquivando`),
	deltaOf("-", "db", "combatant_states[#].", `
		amount=0 | audience=all | combatant_id=# | concentration=false | condition_keys=[] | duration_kind=<nil> | encounter_id=#
		end_save_ability=<nil> | ends_combatant_id=# | ends_phase=start_of_turn | ends_round=<nil> | follows_key=<nil>
		group_id=<nil> | kind=dodging | modifiers=[] | on_fail_effect=<nil> | player_label=<nil> | player_visible=true
		save_dc=<nil> | source_id=<nil> | source_key=<nil> | source_kind=<nil> | start_save_ability=<nil> | started_round=1
		trigger_damage_type=<nil> | trigger_dice=<nil> | trigger_max_triggers=<nil> | triggers_fired=0`),
)

// A monk took the Dodge action and then Patient Defense. The undo of Patient Defense gives
// back the ki and the bonus action, and takes the first Dodge away too.
func TestUndoOfPatientDefenseAfterADodge(t *testing.T) {
	t.Parallel()
	c := monkCave(t)
	e := c.fight(t)
	if _, err := c.action(t, c.caio, e, "Toren", "standard:dodge"); err != nil {
		t.Fatalf("TakeAction(dodge) error = %v", err)
	}
	w := newUndoWatch(t, c.armed)

	w.run(t, "Patient Defense after a Dodge", leftByPatientDefenseAfterADodge, func() {
		if _, err := c.action(t, c.caio, e, "Toren", patient); err != nil {
			t.Fatalf("TakeAction(patient defense) error = %v", err)
		}
		if !c.who(t, c.master, "Toren").GetBonusActionUsed() {
			t.Fatal("Patient Defense did not spend the bonus action")
		}
	})
}

// leftByDamageThatEndsATableState is what the undo of TestUndoOfDamageThatEndsATableState leaves.
var leftByDamageThatEndsATableState = slices.Concat(
	deltaOf("+", "ana bia caio master", "", `log R1 STATE_CHANGED id=# Toren> key=feature:subclass-guardiao-de-test-fb3687--postura-firme@mesa#postura`),
	deltaOf("+", "caio master", "combat.combatants[0].", `movementLeftDft=300 | movementLeftFt=30 | speedDft=300 | speedFt=30 | speedsNow.walkDft=300`),
	deltaOf("+", "db", "characters[#].", `active_states=[]`),
	deltaOf("+", "db", "combatants[#].", `speed_ft=30`),
	deltaOf("+", "master", "combat.combatants[0].", `armorClass=12`),
	deltaOf("-", "caio master", "combat.combatants[0].", `movementLeftDft=400 | movementLeftFt=40 | speedDft=400 | speedFt=40 | speedsNow.walkDft=400`),
	deltaOf("-", "db", "characters[#].", `active_states[0].key=feature:subclass-guardiao-de-test-fb3687--postura-firme@mesa#postura | active_states[0].rounds_left=10`),
	deltaOf("-", "db", "combatants[#].", `speed_ft=40`),
	deltaOf("-", "master", "combat.combatants[0].", `armorClass=14`),
	deltaOf("-", "vitals", "", `
		Toren.activeStates[0].durationRounds=10 | Toren.activeStates[0].endsOn[0]=incapacitated
		Toren.activeStates[0].key=feature:subclass-guardiao-de-test-fb3687--postura-firme@mesa#postura
		Toren.activeStates[0].namePt=Postura Firme | Toren.activeStates[0].roundsLeft=10
		Toren.activeStates[0].textPt=Postura firme.`),
)

// Toren has a table state that ends when incapacitated. The undo of the damage that takes him to 0
// leaves the state off (an accepted limit).
func TestUndoOfDamageThatEndsATableState(t *testing.T) {
	t.Parallel()
	r := newStanceRig(t, stanceEffects("10", "incapacitated"))
	r.mustToggle(t, stanceName, false)
	e := r.a.passTo(t, r.a.get(t, r.a.master), "Goblin")
	r.a.hurt(t, r.a.toren, 1)
	id := r.a.mustAttack(t, r.a.master, e, "Goblin", sword, "Toren", d20(20)).GetPendingDamage().GetId()
	r.a.h.roller.queue(6, 6)
	r.a.mustDamage(t, r.a.master, e, id, inAppDamage)
	w := newUndoWatch(t, r.a)

	w.run(t, "a damage to 0 that ends a table state", leftByDamageThatEndsATableState, func() {
		if _, err := r.a.settle(t, r.a.master, e, id, true); err != nil {
			t.Fatalf("ApplyPendingDamage() error = %v", err)
		}
		if got := r.states(t); len(got) != 0 {
			t.Fatalf("states at 0 hit points = %v, want none", got)
		}
	})
}

// leftByAnAttackThatKeepsTheRage is what the undo of TestUndoOfAnAttackThatKeepsTheRage leaves.
var leftByAnAttackThatKeepsTheRage = slices.Concat(
	deltaOf("+", "bia master", "combat.combatants[0].", `attackedHostileSinceLastTurn=true`),
	deltaOf("+", "db", "combatants[#].", `attacked_hostile=true`),
	deltaOf("-", "db", "combatants[#].", `attacked_hostile=false`),
)

// A raging barbarian has not attacked or taken damage since her last turn. She attacks, the master
// undoes it and she ends the turn: the undone attack still counts, and the turn does not ask about
// the rage.
func TestUndoOfAnAttackThatKeepsTheRage(t *testing.T) {
	t.Parallel()
	a, e := berserkerTable(t, 3, "subclass:berserker")
	if _, err := a.rage(t, e, false); err != nil {
		t.Fatalf("TakeAction(Rage) error = %v", err)
	}
	a.mustAttack(t, a.bia, e, "Brisa", battleaxe, "Goblin", d20(2)) // keeps the rage past this turn
	e = a.passTo(t, a.mustEndTurnDiscarding(t, e), "Brisa")
	if byLabel(t, a.get(t, a.master), "Brisa").GetAttackedHostileSinceLastTurn() {
		t.Fatal("Brisa already counts as having attacked at the start of her turn")
	}
	w := newUndoWatch(t, a)

	w.run(t, "an attack by a raging barbarian", leftByAnAttackThatKeepsTheRage, func() {
		a.mustAttack(t, a.bia, e, "Brisa", battleaxe, "Goblin", d20(2))
		if !byLabel(t, a.get(t, a.master), "Brisa").GetAttackedHostileSinceLastTurn() {
			t.Fatal("the attack did not count to keep the rage")
		}
	})
	after, err := a.endTurn(t, a.bia, a.get(t, a.bia), false)
	if err != nil {
		t.Fatalf("EndTurn() error = %v", err)
	}
	if after.GetRagePendingCombatantId() != "" || frenzyChip(t, a.get(t, a.master)) == nil {
		t.Errorf("the turn ended with the rage question for %q, want it to pass with the rage on and no question", after.GetRagePendingCombatantId())
	}
}

// leftByADamageThatKeepsTheRage is what the undo of TestUndoOfADamageThatKeepsTheRage leaves.
var leftByADamageThatKeepsTheRage = slices.Concat(
	deltaOf("+", "bia master", "combat.combatants[0].", `tookDamageSinceLastTurn=true`),
	deltaOf("+", "db", "combatants[#].", `took_damage=true`),
	deltaOf("-", "db", "combatants[#].", `took_damage=false`),
)

// Brisa rages and has not attacked or taken damage since her last turn. The Goblin's damage does not
// fell her, the master undoes it and drops it, and she ends her turn without an attack: the undone
// damage still counts, and the turn does not ask about the rage.
func TestUndoOfADamageThatKeepsTheRage(t *testing.T) {
	t.Parallel()
	a, e := berserkerTable(t, 3, "subclass:berserker")
	if _, err := a.rage(t, e, false); err != nil {
		t.Fatalf("TakeAction(Rage) error = %v", err)
	}
	a.mustAttack(t, a.bia, e, "Brisa", battleaxe, "Goblin", d20(2)) // keeps the rage past this turn
	e = a.passTo(t, e, "Goblin")
	id := a.mustAttack(t, a.master, e, "Goblin", sword, "Brisa", d20(19)).GetPendingDamage().GetId()
	a.h.roller.queue(1)
	a.mustDamage(t, a.master, e, id, inAppDamage)
	if c := byLabel(t, a.get(t, a.master), "Brisa"); c.GetAttackedHostileSinceLastTurn() || c.GetTookDamageSinceLastTurn() {
		t.Fatal("Brisa already counts as having attacked or taken damage since her last turn")
	}
	w := newUndoWatch(t, a)

	w.run(t, "a damage on a raging barbarian", leftByADamageThatKeepsTheRage, func() {
		if _, err := a.settle(t, a.master, e, id, true); err != nil {
			t.Fatalf("ApplyPendingDamage() error = %v", err)
		}
		c := byLabel(t, a.get(t, a.master), "Brisa")
		if !c.GetTookDamageSinceLastTurn() || a.vitals(t, a.bri).GetHitPointsCurrent() == 0 {
			t.Fatal("the damage did not count to keep the rage, or felled her")
		}
	})
	if _, err := a.settle(t, a.master, e, id, false); err != nil {
		t.Fatalf("DiscardPendingDamage() error = %v", err)
	}
	a.passTo(t, a.get(t, a.master), "Brisa")
	after, err := a.endTurn(t, a.bia, a.get(t, a.bia), false)
	if err != nil {
		t.Fatalf("EndTurn() error = %v", err)
	}
	if after.GetRagePendingCombatantId() != "" || frenzyChip(t, a.get(t, a.master)) == nil {
		t.Errorf("the turn ended with the rage question for %q, want it to pass with the rage on and no question", after.GetRagePendingCombatantId())
	}
}
