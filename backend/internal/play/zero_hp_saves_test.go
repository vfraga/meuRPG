package play

import (
	"slices"
	"strings"
	"testing"

	"connectrpc.com/connect"

	mapsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// A character at 0 hit points is Unconscious, stable or not: it fails Strength and Dexterity saving
// throws with no die, and attacks on it have advantage (SRD 5.1, "Unconscious"). A test whose comment
// says "guard" fixes a rule that the others must not change.

// atZero drops Toren, and makes him stable when stable is set.
func atZero(t *testing.T, a *armed, stable bool) {
	t.Helper()
	a.correct(t, a.toren, hpIs(0))
	if stable {
		a.execSQL(t, `UPDATE combatants SET death_successes = 3 WHERE id = $1`, a.id(t, "Toren"))
	}
}

// dyingAndStable are the two states of a character at 0: each name and whether it is stable.
func dyingAndStable() map[string]bool { return map[string]bool{"dying": false, "stable": true} }

// ---- the spell area ----

// burnToren has Pensantus cast Burning Hands on Toren alone, after prepare.
func burnToren(t *testing.T, prepare func(a *armed)) (*armed, *playv1.Encounter, *playv1.CastSpellResponse, int) {
	t.Helper()
	a := newCasters(t)
	e := a.castersFight(t, 1)
	a.put(t, "Goblin", 12, 9) // out of the cone
	prepare(a)
	taken := a.h.roller.taken()
	res := a.mustCast(t, a.ana, e, "Pensantus", burningHands, slotOfLevel(1), a.at(t, "Toren"), noCastRoll)
	return a, e, res, a.h.roller.taken() - taken
}

// masterSave is Toren's save against the cast as the master's log reads it.
func masterSave(t *testing.T, a *armed, e *playv1.Encounter) *playv1.SaveResult {
	t.Helper()
	for _, en := range logEntries(a.log(t, a.master, e)) {
		for _, tg := range en.GetSpell().GetTargets() {
			if tg.GetTargetLabel() == "Toren" {
				return tg.GetSave()
			}
		}
	}
	t.Fatal("no spell on Toren in the log")
	return nil
}

func TestZeroHPADexteritySaveOfASpellAreaFailsWithNoDie(t *testing.T) {
	t.Parallel()
	for name, stable := range dyingAndStable() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, e, res, drawn := burnToren(t, func(a *armed) { atZero(t, a, stable) })
			tg := res.GetCast().GetTargets()[0]
			if save := masterSave(t, a, e); save.GetOutcome() != playv1.SaveOutcome_SAVE_OUTCOME_FAILED || save.GetRoll() != nil || drawn != 0 {
				t.Errorf("the save = %v with %d dice, want failed with no die", save, drawn)
			}
			a.mustDamage(t, a.ana, e, tg.GetPendingDamageId(), inAppDamage)
			if _, err := a.settle(t, a.master, e, tg.GetPendingDamageId(), true); err != nil {
				t.Fatalf("ApplyPendingDamage() error = %v", err)
			}
			wantCounts(t, a, 0, 1)
		})
	}
}

// Guard: a character above 0 rolls the Dexterity save, and one at 0 rolls its Wisdom save against a
// spell.
func TestZeroHPGuardOtherSpellSavesAreRolled(t *testing.T) {
	t.Parallel()
	t.Run("Dexterity above 0", func(t *testing.T) {
		t.Parallel()
		a, e, _, drawn := burnToren(t, func(*armed) {})
		if save := masterSave(t, a, e); save.GetRoll() == nil || drawn != 1 {
			t.Errorf("the save = %v with %d dice, want one die", save, drawn)
		}
	})
	t.Run("Wisdom at 0", func(t *testing.T) {
		t.Parallel()
		a := newCasters(t)
		e := a.castersFight(t, 1)
		atZero(t, a, false)
		taken := a.h.roller.taken()
		a.mustCast(t, a.ana, e, "Pensantus", holdPerson, slotOfLevel(2), a.at(t, "Toren"), noCastRoll)
		if got := a.h.roller.taken() - taken; got != 1 {
			t.Errorf("dice drawn = %d, want 1", got)
		}
	})
}

// ---- traps ----

func bludgeon() *rulesv1.TrapDamage {
	return &rulesv1.TrapDamage{Dice: "1d6", DamageTypeKey: "damage-type:bludgeoning"}
}

func dexSaveTrap(s *mapsv1.TrapSpec) {
	s.Effect = &rulesv1.TrapEffect{Save: &rulesv1.TrapSaveEffect{
		Ability: rulesv1.Ability_ABILITY_DEXTERITY, Dc: 1, AppliesTo: rulesv1.TrapSaveApplies_TRAP_SAVE_APPLIES_CAUGHT,
		OnFail: &rulesv1.TrapOnFail{Damage: []*rulesv1.TrapDamage{bludgeon()}}, OnPass: rulesv1.TrapPassOutcome_TRAP_PASS_OUTCOME_HALF,
	}}
}

func attackTrap(s *mapsv1.TrapSpec) {
	s.Effect = &rulesv1.TrapEffect{Attack: &rulesv1.TrapAttack{Bonus: 5, Count: 1, Damage: bludgeon()}}
}

// fireOnToren drops Toren on the trap's square, fires it by hand and returns what it caught and the
// dice it drew.
func fireOnToren(t *testing.T, effect func(*mapsv1.TrapSpec), fight, stable bool, faces ...int) (*playv1.TrapCaught, int) {
	t.Helper()
	r := newTrapRig(t)
	p := r.trap(t, "Poço", 12, 7, manualTrap, effect)
	r.place(t, r.toren.GetId(), 12, 7)
	target := r.toren.GetId()
	if fight {
		r.fight(t)
		target = r.id(t, "Toren")
	}
	r.correct(t, r.toren, hpIs(0))
	if stable {
		r.execSQL(t, `UPDATE combatants SET death_successes = 3 WHERE id = $1`, r.id(t, "Toren"))
	}
	taken := r.h.roller.taken()
	r.h.roller.queue(faces...)
	res, err := r.fireByHand(t, p, target)
	if err != nil {
		t.Fatalf("FireTrap() error = %v", err)
	}
	caught := res.GetFiring().GetCaught()
	if len(caught) != 1 {
		t.Fatalf("caught = %v, want Toren alone", caught)
	}
	return caught[0], r.h.roller.taken() - taken
}

// trapPlaces are a trap in a fight, on a dying and on a stable character, and one outside.
func trapPlaces() map[string][2]bool {
	return map[string][2]bool{"in a fight, dying": {true, false}, "in a fight, stable": {true, true}, "outside a fight": {false, false}}
}

func TestZeroHPADexteritySaveOfATrapFailsWithNoDie(t *testing.T) {
	t.Parallel()
	for name, c := range trapPlaces() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			caught, drawn := fireOnToren(t, dexSaveTrap, c[0], c[1], 3)
			save := caught.GetSave()
			if save.GetOutcome() != playv1.SaveOutcome_SAVE_OUTCOME_FAILED || save.GetRoll() != nil || drawn != 1 {
				t.Errorf("the save = %v with %d dice, want failed with no die and the damage die alone", save, drawn)
			}
			if d := caught.GetDamages(); len(d) != 1 || d[0].GetAmount() != 3 {
				t.Errorf("the damage = %v, want the whole 3", d)
			}
		})
	}
}

func TestZeroHPATrapsAttackOnACharacterAtZeroHasAdvantage(t *testing.T) {
	t.Parallel()
	for name, c := range trapPlaces() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			caught, _ := fireOnToren(t, attackTrap, c[0], c[1], 2, 18, 3)
			if len(caught.GetAttacks()) != 1 {
				t.Fatalf("attacks = %v, want one", caught.GetAttacks())
			}
			atk := caught.GetAttacks()[0]
			if atk.GetMode() != playv1.RollMode_ROLL_MODE_ADVANTAGE || !slices.Equal(atk.GetRoll().GetFaces(), []int32{2, 18}) {
				t.Errorf("the attack = %v, want advantage with 2 and 18", atk)
			}
		})
	}
}

func strengthSaveTrap(s *mapsv1.TrapSpec) {
	dexSaveTrap(s)
	s.Effect.Save.Ability = rulesv1.Ability_ABILITY_STRENGTH
}

// Outside a fight a trap's save fails with no die on a Strength save at 0, and on a Dexterity save of
// a character with one of the conditions.
func TestZeroHPATrapOutsideAFightFailsASaveByStrengthAndByCondition(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		effect  func(*mapsv1.TrapSpec)
		prepare func(t *testing.T, a *armed)
	}{
		"Strength at 0":       {strengthSaveTrap, func(t *testing.T, a *armed) { t.Helper(); a.correct(t, a.toren, hpIs(0)) }},
		"Dexterity paralyzed": {dexSaveTrap, func(t *testing.T, a *armed) { t.Helper(); paralyzedByRow(t, a, true) }},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := newTrapRig(t)
			p := r.trap(t, "Poço", 12, 7, manualTrap, c.effect)
			r.place(t, r.toren.GetId(), 12, 7)
			c.prepare(t, r.armed)
			taken := r.h.roller.taken()
			r.h.roller.queue(3)
			res, err := r.fireByHand(t, p, r.toren.GetId())
			if err != nil {
				t.Fatalf("FireTrap() error = %v", err)
			}
			caught := res.GetFiring().GetCaught()
			if len(caught) != 1 {
				t.Fatalf("caught = %v, want Toren alone", caught)
			}
			if save := caught[0].GetSave(); save.GetOutcome() != playv1.SaveOutcome_SAVE_OUTCOME_FAILED || save.GetRoll() != nil || r.h.roller.taken()-taken != 1 {
				t.Errorf("the save = %v with %d dice, want failed with no die and the damage die alone", save, r.h.roller.taken()-taken)
			}
		})
	}
}

// ---- a weapon rider ----

// openHandOnBrisa is a monk of the Open Hand whose three strikes hit Brisa, an enemy of his side at 0
// hit points next to him, and the offer of the knock-down.
func openHandOnBrisa(t *testing.T, stable bool) (*armed, *playv1.Encounter, string) {
	t.Helper()
	a := newArmedWith(t, func(a *armed) {
		a.toren = a.caio.heroWith(t, a.campaignID, "Toren", classLevel("class:monk", 5, "subclass:open-hand"), abilities(10, 16, 14, 14, 8), nil, nil, nil)
		a.pens = a.ana.hero(t, a.campaignID, "Pensantus", "class:wizard", "race:gnome", 1, abilities(10, 14, 12, 16, 8), nil, []string{fireBolt})
		a.bri = a.bia.hero(t, a.campaignID, "Brisa", "class:fighter", "race:human", 2, abilities(10, 16, 14, 10, 8), []string{rapier}, nil)
	})
	e := a.threeAndAGoblin(t)
	a.put(t, "Brisa", 3, 4)
	// A hit on the monk's own side offers no rider.
	a.execSQL(t, `UPDATE combatants SET side = 'enemy' WHERE id = $1`, a.id(t, "Brisa"))
	a.correct(t, a.bri, hpIs(0))
	if stable {
		a.execSQL(t, `UPDATE combatants SET death_successes = 3 WHERE id = $1`, a.id(t, "Brisa"))
	}
	strike := func() {
		a.h.roller.queue(15, 15)
		a.mustAttack(t, a.caio, e, "Toren", unarmed, "Brisa", inAppRoll)
	}
	strike()
	strike()
	if _, err := a.action(t, a.caio, e, "Toren", flurry); err != nil {
		t.Fatalf("Flurry of Blows error = %v", err)
	}
	strike()
	offers := ridersOfKind(a.get(t, a.caio), playv1.HitRiderKind_HIT_RIDER_KIND_OPEN_HAND)
	if len(offers) != 1 {
		t.Fatalf("offers = %v, want one Open Hand", a.get(t, a.caio).GetHitRiders())
	}
	return a, e, offers[0].GetId()
}

// The Open Hand's knock-down is a Dexterity save: a character at 0 fails it with no die.
func TestZeroHPAWeaponRidersDexteritySaveFailsWithNoDie(t *testing.T) {
	t.Parallel()
	for name, stable := range dyingAndStable() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, e, offer := openHandOnBrisa(t, stable)
			taken := a.h.roller.taken()
			if _, err := a.useRider(t, a.caio, e, offer, playv1.HitRiderChoice_HIT_RIDER_CHOICE_PRONE); err != nil {
				t.Fatalf("UseHitRider(prone) error = %v", err)
			}
			line := a.riderLineOf(t, playv1.HitRiderChoice_HIT_RIDER_CHOICE_PRONE)
			if line.GetResult() != playv1.HitRiderLogResult_HIT_RIDER_LOG_RESULT_FAILED || line.GetNumbers() || a.h.roller.taken() != taken {
				t.Errorf("the rider line = %v, numbers %v, %d dice; want a failure with no die", line.GetResult(), line.GetNumbers(), a.h.roller.taken()-taken)
			}
		})
	}
}

// ---- a zone ----

// A character at 0 that starts its turn in a web is asked a save that says it fails by itself, and
// answering it restrains the character with no die.
func TestZeroHPAZonesDexteritySaveFailsWithNoDie(t *testing.T) {
	t.Parallel()
	for name, stable := range dyingAndStable() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := zoneCave(t)
			e := c.zoneFight(t)
			c.passTo(t, e, "Pensantus")
			c.mustMove(t, c.master, "Ogro", 20, 3)
			c.mustMove(t, c.master, "Brisa", 14, 7) // out of the web
			if _, err := c.castAt(t, c.ana, "Pensantus", webKey, 2, at(5, 7)); err != nil {
				t.Fatalf("CastSpell(Web) error = %v", err)
			}
			atZero(t, c.armed, stable)
			taken := c.h.roller.taken()
			c.passRaw(t, "Toren")
			w := c.windowOf(t, c.caio, playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE)
			if w == nil || !w.GetEffectSave().GetAutoFail() {
				t.Fatalf("Toren's player's question = %v, want an automatic failure", w)
			}
			wantFailsByItself(t, c.armed, e, w)
			toren := byLabel(t, c.get(t, c.master), "Toren")
			if !slices.Contains(toren.GetConditions(), "condition:restrained") || c.h.roller.taken() != taken {
				t.Errorf("Toren's conditions = %v with %d dice, want restrained with no die", toren.GetConditions(), c.h.roller.taken()-taken)
			}
		})
	}
}

// wantFailsByItself answers Toren's save and checks that it failed with no success.
func wantFailsByItself(t *testing.T, a *armed, e *playv1.Encounter, w *playv1.ReactionWindow) {
	t.Helper()
	res, err := a.rollEffectSave(t, a.caio, e, w.GetId(), func(r *playv1.RollEffectSaveRequest) {
		r.Roll = &playv1.RollEffectSaveRequest_RollInApp{RollInApp: true}
	})
	if err != nil {
		t.Fatalf("RollEffectSave() error = %v", err)
	}
	if r := res.GetResult(); !r.GetAutoFail() || r.GetSaved() {
		t.Errorf("the result = %v, want failed by itself", r)
	}
}

// ---- a stable character outside a fight ----

// stableOutside is a trap on Toren, who became stable with three successes in a fight that is over.
func stableOutside(t *testing.T, effect func(*mapsv1.TrapSpec), faces ...int) (*playv1.TrapCaught, int) {
	t.Helper()
	r := newTrapRig(t)
	p := r.trap(t, "Poço", 12, 7, manualTrap, effect)
	e := r.fight(t)
	r.passTo(t, e, "Pensantus")
	torenSaves(t, r.armed, e, 12, 12, 12)
	r.endCombat(t, e)
	if got := r.vitals(t, r.toren).GetHitPointsCurrent(); got != 0 {
		t.Fatalf("Toren has %d hit points after the fight, want 0", got)
	}
	r.place(t, r.toren.GetId(), 12, 7)
	taken := r.h.roller.taken()
	r.h.roller.queue(faces...)
	res, err := r.fireByHand(t, p, r.toren.GetId())
	if err != nil {
		t.Fatalf("FireTrap() error = %v", err)
	}
	caught := res.GetFiring().GetCaught()
	if len(caught) != 1 {
		t.Fatalf("caught = %v, want Toren alone", caught)
	}
	return caught[0], r.h.roller.taken() - taken
}

func TestZeroHPAStableCharacterOutsideAFightFailsATrapsDexteritySave(t *testing.T) {
	t.Parallel()
	caught, drawn := stableOutside(t, dexSaveTrap, 3)
	if save := caught.GetSave(); save.GetOutcome() != playv1.SaveOutcome_SAVE_OUTCOME_FAILED || save.GetRoll() != nil || drawn != 1 {
		t.Errorf("the save = %v with %d dice, want failed with no die and the damage die alone", save, drawn)
	}
}

func TestZeroHPATrapsAttackOnAStableCharacterOutsideAFightHasAdvantage(t *testing.T) {
	t.Parallel()
	caught, _ := stableOutside(t, attackTrap, 2, 18, 3)
	if len(caught.GetAttacks()) != 1 {
		t.Fatalf("attacks = %v, want one", caught.GetAttacks())
	}
	if atk := caught.GetAttacks()[0]; atk.GetMode() != playv1.RollMode_ROLL_MODE_ADVANTAGE || !slices.Equal(atk.GetRoll().GetFaces(), []int32{2, 18}) {
		t.Errorf("the attack = %v, want advantage with 2 and 18", atk)
	}
}

// ---- a lasting effect's repeated save ----

// webQuestion is Toren at 0 hit points at the start of his turn in a web, and the save it asks.
func webQuestion(t *testing.T, stable bool) (*armed, *playv1.Encounter, *playv1.ReactionWindow) {
	t.Helper()
	a := newCasters(t)
	e := a.castersFight(t, 1)
	a.mustAddEffect(t, e, webSpell, []string{"Toren"}, a.rounds(t, 10, "Pensantus"))
	atZero(t, a, stable)
	if _, err := a.endTurnRaw(t, a.master, e, true); err != nil {
		t.Fatalf("EndTurn() error = %v", err)
	}
	w := a.windowOf(t, a.caio, playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE)
	if w == nil {
		t.Fatalf("Toren's windows = %v, want the web's save", a.windows(t, a.caio))
	}
	return a, e, w
}

// The web's Dexterity save at the start of the turn: the question says it fails by itself, and
// answering it draws no die.
func TestZeroHPALastingEffectsRepeatedDexteritySaveFailsWithNoDie(t *testing.T) {
	t.Parallel()
	for name, stable := range dyingAndStable() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, e, w := webQuestion(t, stable)
			if !w.GetEffectSave().GetAutoFail() {
				t.Errorf("the question = %v, want an automatic failure", w.GetEffectSave())
			}
			taken := a.h.roller.taken()
			res, err := a.rollEffectSave(t, a.caio, e, w.GetId(), func(r *playv1.RollEffectSaveRequest) {
				r.Roll = &playv1.RollEffectSaveRequest_RollInApp{RollInApp: true}
			})
			if err != nil {
				t.Fatalf("RollEffectSave() error = %v", err)
			}
			if r := res.GetResult(); !r.GetAutoFail() || r.GetSaved() || a.h.roller.taken() != taken {
				t.Errorf("the result = %v with %d dice, want failed with no die", r, a.h.roller.taken()-taken)
			}
		})
	}
}

// attackSourcesOutside fires the attack trap at Toren outside a fight and returns the sources of its
// attack as his player and the master read them.
func attackSourcesOutside(t *testing.T, prepare func(t *testing.T, a *armed)) (player, master []*playv1.AdvantageSource) {
	t.Helper()
	r := newTrapRig(t)
	p := r.trap(t, "Poço", 12, 7, manualTrap, attackTrap)
	r.place(t, r.toren.GetId(), 12, 7)
	prepare(t, r.armed)
	r.h.roller.queue(2, 18, 3)
	if _, err := r.fireByHand(t, p, r.toren.GetId()); err != nil {
		t.Fatalf("FireTrap() error = %v", err)
	}
	return firedSources(t, r, r.caio), firedSources(t, r, r.master)
}

func firedSources(t *testing.T, r *trapRig, u *user) []*playv1.AdvantageSource {
	t.Helper()
	res, err := u.play.ListTrapActivity(t.Context(), connect.NewRequest(&playv1.ListTrapActivityRequest{CampaignId: r.campaignID}))
	if err != nil {
		t.Fatalf("ListTrapActivity() error = %v", err)
	}
	for _, line := range res.Msg.GetActivity() {
		if caught := line.GetFiring().GetCaught(); len(caught) == 1 && len(caught[0].GetAttacks()) == 1 {
			return caught[0].GetAttacks()[0].GetSources()
		}
	}
	t.Fatalf("activity = %v, want the firing with its attack", res.Msg.GetActivity())
	return nil
}

func wantSource(t *testing.T, who string, got []*playv1.AdvantageSource, word string) {
	t.Helper()
	if len(got) != 1 || !strings.Contains(got[0].GetTextPt(), word) {
		t.Errorf("%s reads %v, want the one source with %q", who, got, word)
	}
}

// The condition of an effect the master hides is "Outra fonte" to the target's player, outside a
// fight too.
func TestZeroHPAHiddenEffectsSourceOfATrapOutsideAFightIsOtherSourceToThePlayer(t *testing.T) {
	t.Parallel()
	player, master := attackSourcesOutside(t, func(t *testing.T, a *armed) { t.Helper(); paralyzedByRow(t, a, false) })
	wantSource(t, "Toren's player", player, "Outra fonte")
	wantSource(t, "the master", master, "Paralisado")
}

// At 0 hit points the unconscious is the table's to see, whatever a hidden effect says too.
func TestZeroHPAHiddenUnconsciousAtZeroReadsUnconsciousToThePlayer(t *testing.T) {
	t.Parallel()
	player, master := attackSourcesOutside(t, func(t *testing.T, a *armed) {
		t.Helper()
		conditionByRow(t, a, unconsciousC, false)
		a.correct(t, a.toren, hpIs(0))
	})
	wantSource(t, "Toren's player", player, "Inconsciente")
	wantSource(t, "the master", master, "Inconsciente")
}
