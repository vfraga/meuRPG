package play

import (
	"strings"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	campaignsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/campaigns/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The end of a concentration, told player by player: who gets the hint, and whose read of the combat is not the same after
// it. These need the database.

// wantTold runs the step and checks, for the three players, who is told the combat changed (told, by name) and whose read
// of it, the revision apart, is another (differs).
func (a *armed) wantTold(t *testing.T, told, differs string, step func()) {
	t.Helper()
	players := map[string]*user{"caio": a.caio, "ana": a.ana, "bia": a.bia}
	read := func(u *user) *playv1.Encounter {
		e := a.get(t, u)
		e.Revision = 0
		return e
	}
	before := map[string]*playv1.Encounter{}
	for name, u := range players {
		before[name] = read(u)
	}
	a.wantPlayersHeard(t, told, step)
	for name, u := range players {
		if after := read(u); !proto.Equal(before[name], after) != strings.Contains(differs, name) {
			t.Errorf("%s reads %v before and %v after, want another read for: %q", name, before[name], after, differs)
		}
	}
}

// endedCase is what the concentration holds, what else the case sets on its target ($1), and who is told of its end.
type endedCase struct {
	h             toldHolding
	sql           []string
	told, differs string
}

const (
	paralyzedByIt = `UPDATE combatants SET conditions = '{condition:paralyzed}', effect_conditions = '{condition:paralyzed}' WHERE id = $1`
	// paralyzedByAnother is a second effect, of no concentration, that gives the same condition.
	paralyzedByAnother = `INSERT INTO combatant_states (encounter_id, combatant_id, kind, started_round, created_at, group_id, source_key, source_kind, duration_kind, concentration, player_visible, audience, condition_keys)
		SELECT encounter_id, id, 'effect', 1, now(), gen_random_uuid(), 'spell:hold-monster', 'spell', 'until_dismissed', false, false, 'all', '{condition:paralyzed}' FROM combatants WHERE id = $1`
	withArmorBonus = `WITH bonus AS (UPDATE combatant_states SET modifiers = '[{"kind":"ac_bonus","value":2}]' WHERE combatant_id = $1 RETURNING combatant_id) UPDATE combatants SET effect_ac_bonus = 2 WHERE id = $1`
)

var endedCases = map[string]endedCase{
	"its owner's alone, on a character": {h: toldHolding{target: "Toren", visible: true, audience: "owner"}, told: "caio", differs: "caio"},
	"its owner's alone, with an outward condition, on a character": {
		h: toldHolding{target: "Toren", visible: true, audience: "owner", condition: "condition:paralyzed"}, sql: []string{paralyzedByIt},
		told: "caio", differs: "caio",
	},
	"everybody's, on a character": {
		h: toldHolding{target: "Toren", visible: true, condition: "condition:paralyzed"}, sql: []string{paralyzedByIt},
		told: everyPlayer, differs: everyPlayer,
	},
	"everybody's, on a creature in sight": {
		h: toldHolding{target: "Draco", visible: true, condition: "condition:paralyzed"}, sql: []string{paralyzedByIt},
		told: everyPlayer, differs: everyPlayer,
	},
	// An effect of the master's own, on a character and on a creature.
	"the master's, with an outward condition, on a character": {
		h: toldHolding{target: "Toren", condition: "condition:paralyzed"}, sql: []string{paralyzedByIt},
		told: "caio", differs: "caio",
	},
	"the master's, with an outward condition, on a creature": {
		h: toldHolding{target: "Draco", condition: "condition:paralyzed"}, sql: []string{paralyzedByIt},
		told: everyPlayer, // GetEncounter shows no difference, but the turn options do: the mode of an attack on it, from "Outra fonte"
	},
	"a condition another effect gives too, on a creature": {
		h: toldHolding{target: "Draco", condition: "condition:paralyzed"}, sql: []string{paralyzedByIt, paralyzedByAnother},
	},
	"the master's, with no number, on a character": {h: toldHolding{target: "Toren"}},
	"the master's, with a number, on a character": {
		h: toldHolding{target: "Toren"}, sql: []string{withArmorBonus}, told: "caio", differs: "caio",
	},
	"everybody's, a condition with no sign, on a creature": {h: toldHolding{target: "Draco", visible: true, condition: "condition:charmed"}},
}

func TestTheEndOfAHeldEffectIsToldPlayerByPlayer(t *testing.T) {
	t.Parallel()
	for name, tc := range endedCases {
		for _, road := range []string{"an asked save", "an answered save", "a condition", "hit points at zero", "the master ends it", "the master ends it with the conditions"} {
			t.Run(road+", "+name, func(t *testing.T) {
				t.Parallel()
				r := concentrationRoads[road]
				a, e := toldFight(t, r.caster, tc.h)
				for _, sql := range tc.sql {
					a.execSQL(t, sql, a.id(t, tc.h.target))
				}
				end := r.end(t, a, e)
				a.wantTold(t, tc.told, tc.differs, end)
			})
		}
		t.Run("the undo of an asked save, "+name, func(t *testing.T) {
			t.Parallel()
			a, e := toldFight(t, "Goblin", tc.h)
			for _, sql := range tc.sql {
				a.execSQL(t, sql, a.id(t, tc.h.target))
			}
			concentrationRoads["an asked save"].end(t, a, e)()
			a.wantTold(t, tc.told, tc.differs, func() { a.mustUndo(t, a.get(t, a.master)) })
		})
	}
}

// The end of a concentration on a map with the fog of war, the Capitão 11 squares away in the dark.
func TestTheEndOnAFogMap(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct{ caster, target string }{
		"the creature it is on":  {"Goblin 1", "Capitão Goblin"},
		"the creature that held": {"Capitão Goblin", ""},
	} {
		fight := func(t *testing.T) (*fogCave, *playv1.Encounter) {
			t.Helper()
			f := newFogCave(t)
			f.fight(t)
			f.stage(t)
			f.concentrate(t, tc.caster, "spell:hold-person")
			if tc.target != "" {
				f.execSQL(t, `UPDATE combatants SET hidden = true WHERE id = $1`, f.id(t, tc.caster))
				f.execSQL(t, `INSERT INTO combatant_states (encounter_id, combatant_id, kind, started_round, created_at, group_id, source_key, source_kind, duration_kind, concentration, source_id, player_visible, audience, condition_keys)
					SELECT encounter_id, id, 'effect', 1, now(), gen_random_uuid(), 'spell:hold-person', 'spell', 'concentration', true, $2, true, 'all', '{condition:paralyzed}' FROM combatants WHERE id = $1`,
					f.id(t, tc.target), f.id(t, tc.caster))
				f.execSQL(t, paralyzedByIt, f.id(t, tc.target))
			}
			e := f.get(t, f.master)
			return f, e
		}
		ask := func(t *testing.T, f *fogCave, e *playv1.Encounter) {
			t.Helper()
			f.h.roller.queue(1)
			if _, err := f.askConcentration(t, f.master, e, tc.caster, 30, newKey()); err != nil {
				t.Fatalf("AskConcentrationSave() error = %v", err)
			}
		}
		t.Run("an asked save, "+name, func(t *testing.T) {
			t.Parallel()
			f, e := fight(t)
			f.wantTold(t, "ana", "ana", func() { ask(t, f, e) })
		})
		t.Run("its undo, "+name, func(t *testing.T) {
			t.Parallel()
			f, e := fight(t)
			ask(t, f, e)
			f.wantTold(t, "ana", "ana", func() { f.mustUndo(t, f.get(t, f.master)) })
		})
		t.Run("a condition, "+name, func(t *testing.T) {
			t.Parallel()
			f, e := fight(t)
			f.wantTold(t, "ana", "ana", func() { f.setConditions(t, e, tc.caster, "condition:incapacitated") })
		})
		t.Run("the master ends it, "+name, func(t *testing.T) {
			t.Parallel()
			f, e := fight(t)
			f.wantTold(t, "ana", "ana", func() { f.endConcentrationOf(t, e, tc.caster) })
		})
	}
}

func (a *armed) endConcentrationOf(t *testing.T, e *playv1.Encounter, label string) {
	t.Helper()
	if _, err := a.master.combat.EndConcentration(t.Context(), connect.NewRequest(&playv1.EndConcentrationRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, label), IdempotencyKey: newKey(),
	})); err != nil {
		t.Fatalf("EndConcentration(%s) error = %v", label, err)
	}
}

// The answer of the save that the late answer of a kept save opens ends a concentration that holds an effect on a
// character, read by its owner alone.
func TestTheEndByTheSaveOfALateAnswerOfAnOwnersEffectIsToldToItsOwner(t *testing.T) {
	t.Parallel()
	a, e := quietFightAgainst(t, blueDragon, []string{"Draco"}, "Draco")
	a.put(t, "Goblin", 11, 5)
	a.setRules(t, func(r *campaignsv1.TableRules) {
		r.HiddenAreaHits = campaignsv1.HiddenAreaHitRule_HIDDEN_AREA_HIT_RULE_KEEP_HIDDEN
	})
	a.concentrate(t, "Draco", "spell:hold-person")
	a.execSQL(t, `INSERT INTO combatant_states (encounter_id, combatant_id, kind, started_round, created_at, group_id, source_key, source_kind, duration_kind, concentration, source_id, audience)
		SELECT encounter_id, id, 'effect', 1, now(), gen_random_uuid(), 'spell:hold-person', 'spell', 'concentration', true, $2, 'owner' FROM combatants WHERE id = $1`,
		a.id(t, "Toren"), a.id(t, "Draco"))
	a.mustResist(t, fireballWithItsRoll(t, a))
	w := a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_CONCENTRATION_SAVE)
	// A difficulty the creature's 1 does not reach.
	a.execSQL(t, `UPDATE reaction_windows SET trigger = jsonb_set(trigger::jsonb, '{taken}', '100') WHERE id = $1`, w.GetId())
	a.wantPlayersHeard(t, "caio", func() {
		if _, err := a.resolveConcentration(t, a.master, e, w.GetId(), concentrationFace(1)); err != nil {
			t.Fatalf("ResolveConcentrationSave() error = %v", err)
		}
	})
	if n := a.count(t, `SELECT count(*) FROM combatant_states WHERE source_id = $1 AND concentration`, a.id(t, "Draco")); n != 0 {
		t.Errorf("effects held after the answer = %d, want 0", n)
	}
}

// The creatures a concentration kept leave the combat with its end: who saw one is told, and nobody of a hidden one.
func TestTheEndOfASummonIsToldToWhoSawTheCreatures(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct{ sql, told string }{
		"seen":             {sql: `kind = 'player' AND label = 'Sálvia'`, told: everyPlayer},
		"marked as hidden": {sql: `kind = 'creature' OR label = 'Sálvia'`},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := newBarkSummoners(t)
			e := a.toSalvia(t, a.summonersFight(t))
			if _, err := a.summonWolves(t, a.bia, e, 11); err != nil {
				t.Fatalf("CastSpell(Conjure Animals) error = %v", err)
			}
			a.execSQL(t, `UPDATE combatants SET hidden = true WHERE `+tc.sql)
			a.wantPlayersHeard(t, tc.told, func() { a.endConcentrationOf(t, e, "Sálvia") })
			for _, c := range a.get(t, a.master).GetCombatants() {
				if strings.HasPrefix(c.GetLabel(), "Lobo") {
					t.Errorf("%s is still in the combat", c.GetLabel())
				}
			}
		})
	}
}

// waitEndingRoads are the ways the master ends the concentration of the creature whose save waits.
var waitEndingRoads = map[string]func(t *testing.T, a *armed, e *playv1.Encounter){
	"a condition": func(t *testing.T, a *armed, e *playv1.Encounter) {
		t.Helper()
		a.setConditions(t, e, "Dragão", "condition:incapacitated")
	},
	"hit points at zero": func(t *testing.T, a *armed, e *playv1.Encounter) {
		t.Helper()
		a.adjustForDC(t, e, "Dragão", newKey(), damageHP(500))
	},
	"the master ends it": func(t *testing.T, a *armed, e *playv1.Encounter) {
		t.Helper()
		a.endConcentrationOf(t, e, "Dragão")
	},
	"the master ends it with the conditions": func(t *testing.T, a *armed, e *playv1.Encounter) {
		t.Helper()
		if _, err := a.conditions(t, a.master, e, "Dragão", nil, false, true); err != nil {
			t.Fatalf("SetCombatantConditions() error = %v", err)
		}
	},
}

// The wait for the save of an NPC is read by who sees the NPC, and the ask that opens it and the end that closes it are told
// to those alone: everyone for one in sight, no player for one marked hidden or in the dark of a fog map.
func TestTheWaitAnEndClosesIsToldToWhoReadIt(t *testing.T) {
	t.Parallel()
	for road, end := range waitEndingRoads {
		for name, hidden := range map[string]bool{"in sight": false, "marked hidden": true} {
			t.Run(road+", "+name, func(t *testing.T) {
				t.Parallel()
				wantTheNPCsWaitToClose(t, hidden, end)
			})
		}
		t.Run(road+", in the dark", func(t *testing.T) {
			t.Parallel()
			f := lichInTheDark(t)
			e := f.get(t, f.master)
			f.wantPlayersHeard(t, "", func() {
				if _, err := f.askConcentration(t, f.master, e, "Dragão", 10, newKey()); err != nil {
					t.Fatalf("AskConcentrationSave() error = %v", err)
				}
			})
			f.wantTheWaitToClose(t, "", func() { end(t, f.armed, e) })
		})
	}
}

// wantTheNPCsWaitToClose asks the save of an NPC in sight, then marks it hidden or not, ends its concentration by the road
// and checks the wait closes, read and told as the mark says.
func wantTheNPCsWaitToClose(t *testing.T, hidden bool, end func(t *testing.T, a *armed, e *playv1.Encounter)) {
	t.Helper()
	a, e := toldFight(t, "Dragão", toldHolding{})
	a.execSQL(t, `UPDATE combatants SET hidden = false WHERE id = $1`, a.id(t, "Dragão"))
	a.wantPlayersHeard(t, everyPlayer, func() {
		if _, err := a.askConcentration(t, a.master, e, "Dragão", 10, newKey()); err != nil {
			t.Fatalf("AskConcentrationSave() error = %v", err)
		}
	})
	a.execSQL(t, `UPDATE combatants SET hidden = $2 WHERE id = $1`, a.id(t, "Dragão"), hidden)
	readers := everyPlayer
	if hidden {
		readers = ""
	}
	a.wantTheWaitToClose(t, readers, func() { end(t, a, e) })
}

// lichInTheDark is the cave with a concentrating creature of Legendary Resistance, called Dragão, where the first goblin
// stood: no player sees it.
func lichInTheDark(t *testing.T) *fogCave {
	t.Helper()
	f := newFogCave(t)
	f.fight(t)
	f.stage(t)
	at := byLabel(t, f.get(t, f.master), "Goblin 1")
	col, row := at.GetCol(), at.GetRow()
	f.removeReactionCombatant(t, f.get(t, f.master), "Goblin 1")
	f.h.roller.queue(1)
	f.mustAddMonsters(t, f.get(t, f.master), func(r *playv1.AddMonstersRequest) {
		r.CreatureKey, r.Count, r.Name, r.Hidden = "monster:lich", 1, "Dragão", new(false)
	})
	f.mustMove(t, f.master, "Dragão", col, row)
	f.concentrate(t, "Dragão", "spell:hold-person")
	for name, u := range map[string]*user{"caio": f.caio, "ana": f.ana, "bia": f.bia} {
		if f.seesSquare(t, u, int(col), int(row)) {
			t.Fatalf("%s sees %d,%d", name, col, row)
		}
	}
	return f
}

// wantTheWaitToClose runs the step and checks that the players of readers, and no other, read a wait before it, that they are
// the ones told, and that no player reads a wait after it.
func (a *armed) wantTheWaitToClose(t *testing.T, readers string, step func()) {
	t.Helper()
	players := map[string]*user{"caio": a.caio, "ana": a.ana, "bia": a.bia}
	for name, u := range players {
		if reads := a.get(t, u).GetReactionWait() != nil; reads != strings.Contains(readers, name) {
			t.Fatalf("%s reads a wait = %v, want the readers %q", name, reads, readers)
		}
	}
	a.wantPlayersHeard(t, readers, step)
	for name, u := range players {
		if got := a.get(t, u).GetReactionWait(); got != nil {
			t.Errorf("%s still reads the wait %v", name, got)
		}
	}
}

// A turn that waited for the save of an NPC no player sees passes when the end of its concentration closes that wait, and
// every player is told.
func TestTheTurnThatPassesWhenAnEndClosesAWaitIsToldToEveryPlayer(t *testing.T) {
	t.Parallel()
	a, e := toldFight(t, "Dragão", toldHolding{})
	a.execSQL(t, `UPDATE combatants SET hidden = false WHERE id = $1`, a.id(t, "Dragão"))
	if _, err := a.askConcentration(t, a.master, e, "Dragão", 10, newKey()); err != nil {
		t.Fatalf("AskConcentrationSave() error = %v", err)
	}
	a.execSQL(t, `UPDATE combatants SET hidden = true WHERE id = $1`, a.id(t, "Dragão"))
	a.execSQL(t, `UPDATE combatants SET turn_state = 'ended' WHERE encounter_id = $1 AND turn_state = 'acting'`, e.GetId())
	before := a.get(t, a.master)
	a.wantPlayersHeard(t, everyPlayer, func() { a.endConcentrationOf(t, e, "Dragão") })
	after := a.get(t, a.master)
	if after.GetRound() == before.GetRound() && after.GetCurrentCombatantId() == before.GetCurrentCombatantId() {
		t.Errorf("the turn did not pass: round %d, current %q", after.GetRound(), after.GetCurrentCombatantId())
	}
}

// The damage of a kept save's late answer ends a concentration that holds an effect on a character, read by its owner
// alone: who is told is who reads the end and who sees the creature the answer hit.
func TestTheEndByTheDamageOfALateAnswerIsToldPlayerByPlayer(t *testing.T) {
	t.Parallel()
	const ownersEffect = `INSERT INTO combatant_states (encounter_id, combatant_id, kind, started_round, created_at, group_id, source_key, source_kind, duration_kind, concentration, source_id, audience)
		SELECT encounter_id, id, 'effect', 1, now(), gen_random_uuid(), 'spell:hold-person', 'spell', 'concentration', true, $2, 'owner' FROM combatants WHERE id = $1`
	held := func(t *testing.T, a *armed) {
		t.Helper()
		a.concentrate(t, "Draco", "spell:hold-person")
		a.execSQL(t, ownersEffect, a.id(t, "Toren"), a.id(t, "Draco"))
		a.execSQL(t, `UPDATE combatants SET hp_current = 1 WHERE id = $1`, a.id(t, "Draco"))
	}
	answer := func(t *testing.T, a *armed, w *playv1.ReactionWindow) {
		t.Helper()
		a.wantPlayersHeard(t, "caio", func() { a.mustResist(t, w) })
		if n := a.count(t, `SELECT count(*) FROM combatant_states WHERE source_id = $1 AND concentration`, a.id(t, "Draco")); n != 0 {
			t.Errorf("effects held after the answer = %d, want 0", n)
		}
	}
	t.Run("marked hidden", func(t *testing.T) {
		t.Parallel()
		a, _ := quietFightAgainst(t, blueDragon, []string{"Draco"}, "Draco")
		a.put(t, "Goblin", 11, 5)
		a.setRules(t, func(r *campaignsv1.TableRules) {
			r.HiddenAreaHits = campaignsv1.HiddenAreaHitRule_HIDDEN_AREA_HIT_RULE_KEEP_HIDDEN
		})
		held(t, a)
		answer(t, a, fireballWithItsRoll(t, a))
	})
	// Toren's player sees the dragon and the caster's player does not.
	t.Run("in the dark", func(t *testing.T) {
		t.Parallel()
		f := lateAnswerOnAFogMap(t, held)
		answer(t, f.armed, f.windowOf(t, f.master, resistKind))
	})
}

// lateAnswerOnAFogMap is the cave with a blue dragon called Draco that a Fireball hit and whose kept save waits for its
// late answer; before is what the scene sets up before the cast.
func lateAnswerOnAFogMap(t *testing.T, before func(t *testing.T, a *armed)) *fogCave {
	t.Helper()
	f := newFogCaveWith(t, newCaveWith(t, 5, []string{fireball}))
	e := f.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: f.ogre.GetId()}}, npcRolls: []int{1},
		players: map[string]int32{"Pensantus": 20, "Toren": 10, "Brisa": 5}, reveal: []string{"Ogro"}, setup: true,
		at: map[string][2]int32{"Pensantus": {12, 8}, "Toren": {22, 2}, "Brisa": {1, 7}, "Ogro": {1, 8}},
	})
	f.h.roller.queue(1)
	f.mustAddMonsters(t, e, func(r *playv1.AddMonstersRequest) {
		r.CreatureKey, r.Count, r.Name, r.Hidden = blueDragon, 1, "Draco", new(false)
	})
	f.begin(t, f.get(t, f.master))
	f.put(t, "Draco", 19, 2) // three squares a side, none of them one the caster's player sees
	f.put(t, "Ogro", 18, 7)  // in the area, so the area's one damage roll is made before the answer
	f.setRules(t, func(r *campaignsv1.TableRules) {
		r.HiddenAreaHits = campaignsv1.HiddenAreaHitRule_HIDDEN_AREA_HIT_RULE_KEEP_HIDDEN
	})
	before(t, f.armed)
	wantNPCs(t, "the caster's player", f.get(t, f.ana), "Ogro")
	f.h.roller.queue(1, 1)
	f.mustCastArea(t, f.ana, "Pensantus", fireball, slotOfLevel(3), at(17, 7), nil)
	pending := f.mustOptions(t, f.master, f.get(t, f.master), "Pensantus").GetPendingDamages()
	if len(pending) != 1 {
		t.Fatalf("pending damages = %v, want the Ogro's", pending)
	}
	f.h.roller.queue(3, 3, 3, 3, 3, 3, 3, 3)
	f.mustDamage(t, f.master, f.get(t, f.master), pending[0].GetId(), inAppDamage)
	return f
}
