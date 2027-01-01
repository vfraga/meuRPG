package play

import (
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// What the master's "Desfazer" of a turn's end also gives back.

func TestUndoTurnEnd_APassedOverOfferWaitsAgain(t *testing.T) {
	t.Parallel()
	a, e := theatreTable(t)
	if _, err := a.offer(t, a.master, e, current(a.get(t, a.master)), "Goblin"); err != nil {
		t.Fatalf("OfferOpportunity() error = %v", err)
	}
	w := newUndoWatch(t, a)
	theEndGoesBack(t, a, e, w, waitsFromTheUndo...)
	a.wantWritten(t, `SELECT count(*) FROM opportunity_offers WHERE state = 'pending'`)
}

// waitsFromTheUndo is all that differs after the undo of an end that passed an offer over: its wait begins again (RN-31).
var waitsFromTheUndo = []string{"+ db/opportunity_offers[#1].answered_at=set", "- db/opportunity_offers[#1].answered_at=null"}

// theEndInto ends turns until label is on turn, undoes the last end, requires what was before and ends it again.
func theEndInto(t *testing.T, a *armed, e *playv1.Encounter, label, written string) {
	t.Helper()
	w := newUndoWatch(t, a)
	before := endsInto(t, a, e, w, label)
	a.wantWritten(t, written)
	theLastEndGoesBack(t, a, e, w, before)
	a.wantWritten(t, written)
}

func TestUndoTurnEnd_WhatTheNextStartWroteInTheVitalsComesBack(t *testing.T) {
	t.Parallel()
	for name, run := range map[string]func(t *testing.T){
		"a table state ticked":                          aStateTicks,
		"a table state ended by the count":              aStateRunsOut,
		"Heroism's temporary hit points":                heroismGrants,
		"temporary hit points of a creature":            aCreatureIsGranted,
		"one pool lost and another gained":              aPoolGivesWayToAnother,
		"a familiar's sight":                            aSightEnds,
		"a familiar dismissed since does not refuse it": aSightOfADismissedFamiliar,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			run(t)
		})
	}
}

func aStateTicks(t *testing.T) {
	t.Helper()
	r := newStanceRig(t, stanceEffects("2", "dismiss"))
	r.mustToggle(t, stanceName, false)
	theEndInto(t, r.a, r.a.get(t, r.a.master), "Toren", `SELECT count(*) FROM characters WHERE active_states::text LIKE '%"rounds_left": 1%'`)
}

func aStateRunsOut(t *testing.T) {
	t.Helper()
	r := newStanceRig(t, stanceEffects("2", "dismiss"))
	r.mustToggle(t, stanceName, false)
	e := r.a.passTo(t, r.a.get(t, r.a.master), "Goblin")
	e = r.a.passTo(t, e, "Toren")
	e = r.a.passTo(t, e, "Goblin")
	theEndInto(t, r.a, e, "Toren", `SELECT count(*) FROM session_events WHERE kind = 'state_changed' AND payload->>'state_reason' = 'duration'`)
}

func heroismGrants(t *testing.T) {
	t.Helper()
	s, e := formWolfFight(t, 0)
	s.mustAddEffect(t, e, heroismSpell, []string{"Sálvia"}, withCaster(t, s.armed, "Pensantus"))
	theEndInto(t, s.armed, e, "Sálvia", `SELECT count(*) FROM character_vitals WHERE hit_points_temporary > 0`)
}

func aCreatureIsGranted(t *testing.T) {
	t.Helper()
	a := newCasters(t)
	e := a.closeFight(t)
	a.mustAddEffect(t, e, heroismSpell, []string{"Goblin"}, withCaster(t, a, "Pensantus"))
	theEndInto(t, a, e, "Goblin", `SELECT count(*) FROM combatants WHERE kind = 'npc' AND hp_temp > 0`)
}

// A second Heroism, written by hand, goes on while the first ends at the start of the Goblin's turn.
func aPoolGivesWayToAnother(t *testing.T) {
	t.Helper()
	a := newCasters(t)
	e := a.closeFight(t)
	a.mustAddEffect(t, e, heroismSpell, []string{"Goblin"}, withCaster(t, a, "Pensantus"))
	a.execSQL(t, `UPDATE combatant_states SET ends_combatant_id = $1, ends_phase = 'start_of_turn', ends_round = 1 WHERE kind = 'effect'`, a.id(t, "Goblin"))
	a.execSQL(t, `INSERT INTO combatant_states SELECT (jsonb_populate_record(s, jsonb_build_object('id', gen_random_uuid(), 'ends_round', 9))).*
		FROM combatant_states s WHERE s.kind = 'effect'`)
	a.execSQL(t, `UPDATE combatants SET hp_temp = 1 WHERE id = $1`, a.id(t, "Goblin"))
	theEndInto(t, a, e, "Goblin", `SELECT count(*) FROM combatants WHERE kind = 'npc' AND hp_temp > 1`)
	a.wantWritten(t, `SELECT count(*) FROM session_events WHERE kind = 'lasting_effect_ended'`)
}

func sightFight(t *testing.T) (*shapers, *playv1.Encounter) {
	t.Helper()
	s := newShapers(t)
	s.nanquim(t)
	e := s.pensantusFirst(t, nil)
	s.mustSight(t, s.ana, s.pens, true)
	e = s.passTo(t, e, "Nanquim")
	return s, e
}

func aSightEnds(t *testing.T) {
	t.Helper()
	s, e := sightFight(t)
	theEndInto(t, s.armed, e, "Pensantus", `SELECT count(*) FROM session_events WHERE kind = 'familiar_sight' AND payload->>'sight' = 'stop'`)
}

func aSightOfADismissedFamiliar(t *testing.T) {
	t.Helper()
	s, e := sightFight(t)
	e = s.passTo(t, e, "Pensantus")
	s.execSQL(t, `UPDATE character_creatures SET dismissed_at = now(), dismissed_reason = 'dismissed'`)
	if err := s.undo(t, s.master, e, s.log(t, s.master, e).GetUndoableEventId()); err != nil {
		t.Fatalf("UndoLastAction(the end) error = %v", err)
	}
}

func TestUndoTurnEnd_TheDamageOfAnEffectAtTheStartGoesBack(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct{ on, before string }{
		"a character's, waiting for the master":       {on: "Pensantus"},
		"a creature's, applied":                       {on: "Goblin"},
		"a creature it drops":                         {on: "Goblin", before: `hp_current = 1`},
		"a concentration it asks or breaks":           {on: "Goblin", before: `concentration_spell = 'spell:bless'`},
		"the last time of an effect, which then ends": {on: "Pensantus"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, e := turnsFight(t)
			a.effectEnding(t, e, "Goblin", "end_of_turn")
			a.execSQL(t, `UPDATE combatant_states SET combatant_id = $1, ends_round = 5, ends_phase = 'start_of_turn', trigger_dice = '1d4',
				trigger_damage_type = 'damage-type:fire', trigger_max_triggers = 5 WHERE kind = 'effect'`, a.id(t, tc.on))
			a.execSQL(t, `UPDATE combatants SET effect_conditions = CASE WHEN id = $1 THEN ARRAY['condition:paralyzed'] ELSE '{}' END,
				conditions = CASE WHEN id = $1 THEN ARRAY['condition:paralyzed'] ELSE '{}' END WHERE encounter_id = $2`, a.id(t, tc.on), e.GetId()) // as the rows moved by hand would leave them
			if name == "the last time of an effect, which then ends" {
				a.execSQL(t, `UPDATE combatant_states SET trigger_max_triggers = 1`)
			}
			if tc.before != "" {
				a.execSQL(t, `UPDATE combatants SET `+tc.before+` WHERE id = $1`, a.id(t, tc.on))
			}
			theEndInto(t, a, e, tc.on, `SELECT count(*) FROM pending_damages`)
		})
	}
}

func TestUndoTurnEnd_AnAreaOutOfTimeComesBack(t *testing.T) {
	t.Parallel()
	for name, concentration := range map[string]bool{"held by a concentration": true, "with no concentration": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := druidCave(t)
			e := c.zoneFight(t)
			c.mustCastArea(t, c.caio, "Toren", moonbeamKey, slotOfLevel(2), at(18, 7), nil)
			c.execSQL(t, `UPDATE spell_zones SET ends_round = 1, concentration = $1`, concentration)
			e = c.passTo(t, e, "Goblin")
			theEndInto(t, c.armed, e, "Toren", `SELECT count(*) FROM session_events WHERE kind = 'lasting_effect_ended' AND payload->'lasting'->>'reason' = 'duration'
				AND NOT EXISTS (SELECT 1 FROM spell_zones WHERE ended_at IS NULL)`)
		})
	}
}

// The master's save of a creature in a web waits, holding nothing, while the web's time runs out.
func TestUndoTurnEnd_TheQuestionOfAnAreaOutOfTimeWaitsAgain(t *testing.T) {
	t.Parallel()
	c := greaseCave(t)
	e := c.hideVampire(t)
	c.mustMove(t, c.master, "Pensantus", 18, 7)
	c.mustCastArea(t, c.ana, "Pensantus", webKey, slotOfLevel(2), at(18, 3), nil)
	c.passTo(t, e, "Toren")
	c.mustMove(t, c.master, "Vampiro", 18, 3)
	if w := c.windowOf(t, c.master, playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE); w == nil || !w.GetHoldsNothing() {
		t.Fatalf("the master's window = %v, want the vampire's save in the web, holding nothing", w)
	}
	c.execSQL(t, `UPDATE spell_zones SET ends_round = 2`)
	theEndInto(t, c.armed, e, "Pensantus", `SELECT count(*) FROM reaction_windows w WHERE w.status = 'closed' AND EXISTS
		(SELECT 1 FROM spell_zones z WHERE z.ended_at IS NOT NULL)`)
}

// An effect that runs out at a turn's start takes something off the character's sheet: the undo of the end gives it back.
func TestUndoTurnEnd_WhatARunOutEffectTookOffTheSheetComesBack(t *testing.T) {
	t.Parallel()
	for name, run := range map[string]func(t *testing.T){"Mage Armor's armor class": mageArmorRunsOut, "a Wild Shape": aWildShapeRunsOut} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			run(t)
		})
	}
}

func mageArmorRunsOut(t *testing.T) {
	t.Helper()
	a, e := turnsFight(t)
	a.mustAddEffect(t, e, mageArmorKey, []string{"Pensantus"}, nil)
	a.execSQL(t, `UPDATE combatant_states SET ends_combatant_id = $1, ends_phase = 'start_of_turn', ends_round = 1 WHERE source_key = $2`, a.id(t, "Pensantus"), mageArmorKey)
	theEndGoesBack(t, a, e, newUndoWatch(t, a))
	a.wantWritten(t, `SELECT count(*) FROM session_events WHERE kind = 'lasting_effect_ended'`)
}

// The beast is hurt, and its clock runs out as the druid's next turn starts.
func aWildShapeRunsOut(t *testing.T) {
	t.Helper()
	s, e := formWolfFight(t, 0)
	s.strikeSalvia(t, e, 3)
	s.execSQL(t, `UPDATE combatant_states SET ends_combatant_id = $1, ends_phase = 'start_of_turn', ends_round = 2 WHERE source_key = $2`, s.id(t, "Sálvia"), wildShapeEffect)
	theEndInto(t, s.armed, e, "Sálvia", `SELECT count(*) FROM session_events WHERE kind = 'wild_shape_ended'`)
}

func TestUndoTurnEnd_ARollModeRequestTheEndClosedIsOpenAgain(t *testing.T) {
	t.Parallel()
	for name, answered := range map[string]bool{"waiting for the master": false, "answered and not used": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, e := distanceFight(t)
			id := a.requestFar(t, e, farInReach)
			if answered {
				if err := a.answerMode(t, a.master, e, id, rolledAdvantage); err != nil {
					t.Fatalf("AnswerRollModeRequest() error = %v", err)
				}
			}
			theEndGoesBack(t, a, e, newUndoWatch(t, a))
			a.wantWritten(t, `SELECT count(*) FROM roll_mode_requests WHERE status <> 'closed'`)
		})
	}
}

func TestUndoTurnEnd_AnAreaThatDriftedGoesBack(t *testing.T) {
	t.Parallel()
	c := zoneCave(t)
	e := c.passTo(t, c.zoneFight(t), "Pensantus")
	c.mustCastArea(t, c.ana, "Pensantus", cloudkillKey, slotOfLevel(5), at(17, 7), nil)
	e = c.passTo(t, e, "Brisa")
	c.execSQL(t, `UPDATE combatants SET grid_col = 22 WHERE label = 'Ogro'`) // the cloud reaches it only where it drifts to
	theEndInto(t, c.armed, e, "Pensantus", `SELECT count(*) FROM spell_zones z, combatants c
		WHERE c.label = 'Ogro' AND z.hit_marks::jsonb ? c.id::text AND (z.origin_col, z.origin_row) <> (17, 7)`)
	c.wantWritten(t, `SELECT count(*) FROM session_events WHERE kind = '`+eventZoneMoved+`'`)
}

const frenzyWritten = `SELECT count(*) FROM session_events WHERE kind = 'exhaustion_changed' AND payload->'lasting'->>'reason' = 'frenzy'`

// The rage nobody fed ends with the turn, and its Frenzy's level of exhaustion with it.
func TestUndoTurnEnd_TheExhaustionOfAFrenzyGoesBack(t *testing.T) {
	t.Parallel()
	for name, level := range map[string]int32{"the first level": 0, "the level that halves the hit points": 3, "the level that kills": 5} {
		t.Run("a character's, "+name, func(t *testing.T) {
			t.Parallel()
			a, e := berserkerTable(t, 3, "subclass:berserker")
			exhaust(t, a, e, "Brisa", level)
			e, err := a.rage(t, e, true)
			if err != nil {
				t.Fatalf("rage: %v", err)
			}
			theEndGoesBack(t, a, e, newUndoWatch(t, a))
			a.wantWritten(t, frenzyWritten)
		})
		t.Run("a creature's, "+name, func(t *testing.T) {
			t.Parallel()
			a, e := berserkerCreature(t)
			exhaust(t, a, e, "Bruta", level)
			rageAsCreature(t, a, e)
			theEndGoesBack(t, a, e, newUndoWatch(t, a))
			a.wantWritten(t, frenzyWritten)
		})
	}
}

// berserkerCreature is a fight with an NPC whose full sheet is a Berserker's, on turn.
func berserkerCreature(t *testing.T) (*armed, *playv1.Encounter) {
	t.Helper()
	a := newArmed(t)
	res, err := a.master.characters.CreateCharacter(t.Context(), connect.NewRequest(&charactersv1.CreateCharacterRequest{
		CampaignId: a.campaignID, Kind: charactersv1.CharacterKind_CHARACTER_KIND_BOSS, Name: "Bruta",
		Sheet: &charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Full{Full: &charactersv1.FullSheet{
			BaseScores: abilities(16, 14, 14, 10, 8), RaceKey: "race:human",
			Classes: []*charactersv1.ClassLevel{classLevel("class:barbarian", 3, "subclass:berserker")}, WeaponKeys: []string{battleaxe},
		}}},
	}))
	if err != nil {
		t.Fatalf("CreateCharacter() error = %v", err)
	}
	e := a.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: res.Msg.GetCharacter().GetId()}}, npcRolls: []int{1},
		players: map[string]int32{"Toren": 20, "Pensantus": 15, "Brisa": 10}, reveal: []string{"Bruta"},
		at: map[string][2]int32{"Toren": {3, 3}, "Bruta": {4, 3}, "Pensantus": {8, 3}, "Brisa": {3, 4}},
	})
	e = a.passTo(t, e, "Bruta")
	return a, e
}

// rageAsCreature has the master take Fúria, in a frenzy, for the creature.
func rageAsCreature(t *testing.T, a *armed, e *playv1.Encounter) {
	t.Helper()
	if _, err := a.master.combat.TakeAction(t.Context(), connect.NewRequest(&playv1.TakeActionRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, "Bruta"), ActionKey: "feature:rage", IdempotencyKey: newKey(), Frenzy: true,
	})); err != nil {
		t.Fatalf("TakeAction(feature:rage) error = %v", err)
	}
}

func exhaust(t *testing.T, a *armed, e *playv1.Encounter, label string, level int32) {
	t.Helper()
	if level == 0 {
		return
	}
	if _, err := a.setExhaustion(t, e, label, level, 0, false); err != nil {
		t.Fatalf("SetExhaustion(%s) error = %v", label, err)
	}
}
