package play

import (
	"maps"
	"strings"
	"testing"

	campaignsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/campaigns/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The saving throw a damage roll asks of a creature no player has, which the roller's player does not see, is a window of the
// master's that holds nothing. These tests need the database (MEURPG_TEST_DATABASE_URL).

const (
	laughter = "spell:hideous-laughter"
	ogreKey  = "monster:ogre"
)

// askedSave is one of the two saves a damage asks.
type askedSave struct {
	name  string
	kind  playv1.ReactionKind
	setUp func(t *testing.T, a *armed, e *playv1.Encounter)
}

func askedSaves() []askedSave {
	return []askedSave{
		{"concentration", playv1.ReactionKind_REACTION_KIND_CONCENTRATION_SAVE, func(t *testing.T, a *armed, _ *playv1.Encounter) {
			t.Helper()
			a.concentrate(t, "Draco", webSpell)
		}},
		{"effect", playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE, func(t *testing.T, a *armed, e *playv1.Encounter) {
			t.Helper()
			a.mustAddEffect(t, e, laughter, []string{"Draco"}, a.rounds(t, 10, "Draco"))
		}},
	}
}

// ogreFight is quietFight with an ogre called Draco, hidden or not, that no area rule reveals.
func ogreFight(t *testing.T, hidden bool) (*armed, *playv1.Encounter) {
	t.Helper()
	var names []string
	if hidden {
		names = []string{"Draco"}
	}
	a, e := quietFightAgainst(t, ogreKey, names, "Draco")
	a.setRules(t, func(r *campaignsv1.TableRules) {
		r.HiddenAreaHits = campaignsv1.HiddenAreaHitRule_HIDDEN_AREA_HIT_RULE_KEEP_HIDDEN
	})
	return a, e
}

// burn has Pensantus cast Fireball on the Goblin and the creature named, both failing the save.
func burn(t *testing.T, a *armed, other string) {
	t.Helper()
	a.put(t, "Goblin", 18, 5)
	a.put(t, other, 18, 3) // a Large creature stands on two rows, north of the Goblin
	a.h.roller.queue(1, 1)
	if _, err := a.cast(t, a.ana, a.get(t, a.master), "Pensantus", fireball, slotOfLevel(3), nil, func(r *playv1.CastSpellRequest) {
		r.Area = &playv1.CastSpellRequest_Origin{Origin: at(18, 5)}
	}); err != nil {
		t.Fatalf("CastSpell() error = %v", err)
	}
}

// rollBurn is the caster's player rolling the area's damage.
func (a *armed) rollBurn(t *testing.T) {
	t.Helper()
	a.h.roller.queue(1, 1, 1, 1, 1, 1, 1, 1)
	a.rollGoblins(t, fire, inAppDamage)
}

func (a *armed) openSaves(t *testing.T) int {
	t.Helper()
	return a.count(t, `SELECT count(*) FROM reaction_windows WHERE status = 'open'`)
}

// quietSaveOf has the damage rolled on the unseen ogre and returns the master's window.
func quietSaveOf(t *testing.T, s askedSave) (*armed, *playv1.Encounter, *playv1.ReactionWindow) {
	t.Helper()
	a, e := ogreFight(t, true)
	s.setUp(t, a, e)
	burn(t, a, "Draco")
	a.rollBurn(t)
	w := a.windowOf(t, a.master, s.kind)
	if w == nil || !w.GetHoldsNothing() {
		t.Fatalf("window = %v, want one that holds nothing", w)
	}
	return a, e, w
}

func TestQuietDamage_TheTurnGoesOn(t *testing.T) {
	t.Parallel()
	for _, s := range askedSaves() {
		t.Run(s.name, func(t *testing.T) {
			t.Parallel()
			a, e, _ := quietSaveOf(t, s)
			for _, u := range []*user{a.ana, a.caio} {
				if got := a.get(t, u); len(got.GetReactionWindows()) != 0 || got.GetReactionWait() != nil {
					t.Errorf("a player reads the windows %v and the wait %v, want none", got.GetReactionWindows(), got.GetReactionWait())
				}
			}
			a.endTurnLeavingSaves(t, a.ana, e)
			a.endTurnLeavingSaves(t, a.master, e)
			if n := a.openSaves(t); n != 1 {
				t.Errorf("open windows = %d, want the save still open", n)
			}
		})
	}
}

func TestQuietDamage_TheMasterAnswersLate(t *testing.T) {
	t.Parallel()
	for _, s := range askedSaves() {
		kept := s.kind == playv1.ReactionKind_REACTION_KIND_CONCENTRATION_SAVE // a pass keeps a concentration and ends an effect
		for _, tc := range []struct {
			name string
			face int32
			held bool
		}{{"passed", 20, kept}, {"failed", 1, !kept}} {
			t.Run(s.name+" "+tc.name, func(t *testing.T) {
				t.Parallel()
				a, e, w := quietSaveOf(t, s)
				a.endTurnLeavingSaves(t, a.ana, e)
				a.answerSave(t, e, w, tc.face, tc.held)
				if n := a.openSaves(t); n != 0 {
					t.Errorf("open windows = %d, want 0", n)
				}
			})
		}
	}
}

// endTurnLeavingSaves ends the turn and leaves every open save as it is (mustEndTurn skips the effects' ones).
func (a *armed) endTurnLeavingSaves(t *testing.T, u *user, e *playv1.Encounter) {
	t.Helper()
	if _, err := a.endTurnRaw(t, u, e, false); err != nil {
		t.Fatalf("EndTurn() error = %v", err)
	}
}

// answerSave has the master answer the save with the face, and checks whether what it was about is still there.
func (a *armed) answerSave(t *testing.T, e *playv1.Encounter, w *playv1.ReactionWindow, face int32, held bool) {
	t.Helper()
	var there bool
	if w.GetKind() == playv1.ReactionKind_REACTION_KIND_CONCENTRATION_SAVE {
		if _, err := a.resolveConcentration(t, a.master, e, w.GetId(), concentrationFace(face)); err != nil {
			t.Fatalf("ResolveConcentrationSave() error = %v", err)
		}
		there = a.dragonConcentratesOn(t) != ""
	} else {
		if _, err := a.rollEffectSave(t, a.master, e, w.GetId(), twoEffectSaveFaces(face)); err != nil {
			t.Fatalf("RollEffectSave() error = %v", err)
		}
		there = cardOf(t, byLabel(t, a.get(t, a.master), "Draco"), laughter) != nil
	}
	if there != held {
		t.Errorf("what the save was about is still there = %v, want %v", there, held)
	}
}

// twoEffectSaveFaces answers the save a damage asks, which is rolled with advantage, with the face on both d20.
func twoEffectSaveFaces(face int32) func(*playv1.RollEffectSaveRequest) {
	return func(r *playv1.RollEffectSaveRequest) {
		effectSaveFace(face)(r)
		r.SecondD20Face = &face
	}
}

func TestQuietDamage_TheWindowClosesWithWhatItIsAbout(t *testing.T) {
	t.Parallel()
	for _, s := range askedSaves() {
		for _, tc := range []struct {
			name string
			end  func(t *testing.T, a *armed, e *playv1.Encounter)
		}{
			{"the damage undone", func(t *testing.T, a *armed, e *playv1.Encounter) {
				t.Helper()
				a.undoLast(t, e)
			}},
			{"the creature left", func(t *testing.T, a *armed, e *playv1.Encounter) {
				t.Helper()
				a.removeReactionCombatant(t, e, "Draco")
			}},
			{"the creature fell", func(t *testing.T, a *armed, e *playv1.Encounter) {
				t.Helper()
				if _, err := a.adjustHP(t, e, "Draco", damageHP(999)); err != nil {
					t.Fatalf("AdjustCombatantHitPoints() error = %v", err)
				}
			}},
		} {
			t.Run(s.name+" "+tc.name, func(t *testing.T) {
				t.Parallel()
				a, e, _ := quietSaveOf(t, s)
				tc.end(t, a, e)
				if n := a.openSaves(t); n != 0 {
					t.Errorf("open windows = %d, want 0", n)
				}
			})
		}
	}
}

// A damage on a creature the roller's player sees, on a player's hidden character, or dealt by a creature of the master's
// asks a save that holds the turn.
func TestQuietDamage_TheSavesThatHold(t *testing.T) {
	t.Parallel()
	const concentration = playv1.ReactionKind_REACTION_KIND_CONCENTRATION_SAVE
	for _, tc := range holdingSaves() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a, e := tc.damage(t)
			w := a.windowOf(t, a.master, concentration)
			if w == nil || w.GetHoldsNothing() {
				t.Fatalf("window = %v, want one that holds", w)
			}
			_, err := a.endTurnRaw(t, a.master, e, true)
			wantBlockedBy(t, "EndTurn", err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_CONCENTRATION_SAVE_PENDING)
		})
	}
}

type holdingSave struct {
	name   string
	damage func(t *testing.T) (*armed, *playv1.Encounter)
}

func holdingSaves() []holdingSave {
	return []holdingSave{
		{"a creature the roller sees", func(t *testing.T) (*armed, *playv1.Encounter) {
			t.Helper()
			a, e := ogreFight(t, false)
			a.concentrate(t, "Draco", webSpell)
			burn(t, a, "Draco")
			a.rollBurn(t)
			return a, e
		}},
		{"a player's hidden character", func(t *testing.T) (*armed, *playv1.Encounter) {
			t.Helper()
			a, e := ogreFight(t, true)
			a.execSQL(t, `UPDATE combatants SET hidden = true WHERE id = $1`, a.id(t, "Toren"))
			a.concentrate(t, "Toren", webSpell)
			burn(t, a, "Toren")
			a.rollBurn(t)
			if _, err := a.settle(t, a.master, e, a.pendingIDOf(t, "Toren", fire), true); err != nil {
				t.Fatalf("ApplyPendingDamage() error = %v", err)
			}
			return a, e
		}},
		{"a damage of the master's creature", func(t *testing.T) (*armed, *playv1.Encounter) {
			t.Helper()
			a, e := ogreFight(t, true)
			a.concentrate(t, "Draco", webSpell)
			e = a.passTo(t, e, "Goblin")
			a.put(t, "Goblin", 18, 5)
			a.put(t, "Draco", 18, 3)
			hit := a.mustAttack(t, a.master, e, "Goblin", shortBow, "Draco", d20(19))
			a.h.roller.queue(3)
			a.mustDamage(t, a.master, e, hit.GetPendingDamage().GetId(), inAppDamage)
			return a, e
		}},
	}
}

// A damage with no attacker, here an effect's as the creature's turn starts, asks a save that holds, seen or not.
func TestQuietDamage_ADamageWithNoAttackerAsksASaveThatHolds(t *testing.T) {
	t.Parallel()
	a, e := ogreFight(t, true)
	a.mustAddEffect(t, e, "spell:bless", []string{"Draco"}, a.rounds(t, 10, "Pensantus"))
	a.execSQL(t, `UPDATE combatant_states SET trigger_dice = '1d4', trigger_damage_type = 'damage-type:fire', trigger_max_triggers = 2 WHERE combatant_id = $1`, a.id(t, "Draco"))
	a.concentrate(t, "Draco", webSpell)
	a.h.roller.queue(3)
	a.passTo(t, e, "Draco")
	w := a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_CONCENTRATION_SAVE)
	if w == nil || w.GetHoldsNothing() {
		t.Fatalf("window = %v, want one that holds", w)
	}
}

// The quiet save a damage asked of an effect leaves the save of the end of the creature's turn to open, and that one holds.
func TestQuietDamage_TheEndOfTurnSaveStillOpensAndHolds(t *testing.T) {
	t.Parallel()
	a, e, quiet := quietSaveOf(t, askedSaves()[1])
	for range 8 {
		if a.get(t, a.master).GetCurrentCombatantId() == a.id(t, "Draco") {
			break
		}
		a.endTurnLeavingSaves(t, a.master, e)
	}
	a.endTurnLeavingSaves(t, a.master, e)
	var holdingSave []string
	for _, w := range a.get(t, a.master).GetReactionWindows() {
		if w.GetKind() == quiet.GetKind() && !w.GetHoldsNothing() {
			holdingSave = append(holdingSave, w.GetReactorId())
		}
	}
	if len(holdingSave) != 1 || holdingSave[0] != a.id(t, "Draco") || a.openSaves(t) != 2 {
		t.Errorf("the saves that hold are of %v, with %d open; want the creature's alone, beside the quiet one", holdingSave, a.openSaves(t))
	}
}

// One cast over a concentrating creature the roller sees and one they do not asks a save that holds and one that does not.
func TestQuietDamage_OneCastAsksASaveOfEachKind(t *testing.T) {
	t.Parallel()
	a, e := quietFightAgainst(t, ogreKey, []string{"Draco"}, "Draco", "Brutus")
	a.setRules(t, func(r *campaignsv1.TableRules) {
		r.HiddenAreaHits = campaignsv1.HiddenAreaHitRule_HIDDEN_AREA_HIT_RULE_KEEP_HIDDEN
	})
	a.concentrate(t, "Draco", webSpell)
	a.concentrate(t, "Brutus", webSpell)
	a.put(t, "Goblin", 18, 5)
	a.put(t, "Draco", 18, 3)
	a.put(t, "Brutus", 18, 6)
	a.h.roller.queue(1, 1, 1)
	if _, err := a.cast(t, a.ana, e, "Pensantus", fireball, slotOfLevel(3), nil, func(r *playv1.CastSpellRequest) {
		r.Area = &playv1.CastSpellRequest_Origin{Origin: at(18, 5)}
	}); err != nil {
		t.Fatalf("CastSpell() error = %v", err)
	}
	a.rollBurn(t)
	quiet := map[string]bool{}
	for _, w := range a.get(t, a.master).GetReactionWindows() {
		quiet[w.GetReactorId()] = w.GetHoldsNothing()
	}
	want := map[string]bool{a.id(t, "Draco"): true, a.id(t, "Brutus"): false}
	if !maps.Equal(quiet, want) {
		t.Errorf("the saves that hold nothing, by creature = %v, want %v", quiet, want)
	}
}

// The master's Desfazer on the damage that asked the save leaves the combat as before it, but for the window, kept closed.
func TestUndoOfADamageThatAskedAQuietSave(t *testing.T) {
	t.Parallel()
	a, e := ogreFight(t, true)
	a.concentrate(t, "Draco", webSpell)
	burn(t, a, "Draco")
	w := newUndoWatch(t, a)
	before := w.picture(t)
	a.rollBurn(t)
	if win := a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_CONCENTRATION_SAVE); win == nil || !win.GetHoldsNothing() {
		t.Fatalf("window = %v, want one that holds nothing", win)
	}
	a.undoLast(t, e)
	for _, line := range difference(before, w.picture(t)) {
		if !strings.HasPrefix(line, "+ db/reaction_windows[") {
			t.Errorf("the undo leaves %s", line)
		}
	}
	if n := a.openSaves(t); n != 0 {
		t.Errorf("open windows = %d, want 0", n)
	}
}
