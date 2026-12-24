package leaktest

import (
	"testing"

	mapsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1/playv1connect"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// A source of a roll that comes from an effect the master hides reads "Outra fonte" to whoever rolls, on every road that shows a
// roll's sources, for the conditions the effect gives and for the advantage or disadvantage it gives by itself. The same effect
// left in the open is the control: the sentence is named.

// sourceEffect is an effect and the sentence of the source it puts on a roll.
type sourceEffect struct {
	kind  string
	put   func(w *world, on *playv1.Combatant, visible bool)
	named string
}

func restrainedEffect(named string) sourceEffect {
	return sourceEffect{"a condition", func(w *world, on *playv1.Combatant, visible bool) {
		w.putTableEffect(on, &rulesv1.TableSpellEffect{
			Visibility: rulesv1.TableEffectAudience_TABLE_EFFECT_AUDIENCE_PUBLIC, Conditions: []string{"condition:restrained"},
		}, visible)
	}, named}
}

func modifierEffect(kind rulesv1.TableEffectModifierKind, named string, abilities ...string) sourceEffect {
	return sourceEffect{"an effect's modifier", func(w *world, on *playv1.Combatant, visible bool) {
		w.putTableEffect(on, &rulesv1.TableSpellEffect{
			Visibility: rulesv1.TableEffectAudience_TABLE_EFFECT_AUDIENCE_PUBLIC,
			Modifiers:  []*rulesv1.TableEffectModifier{{Kind: kind, Abilities: abilities}},
		}, visible)
	}, named}
}

func faerieFire() sourceEffect {
	return sourceEffect{"Faerie Fire", func(w *world, on *playv1.Combatant, visible bool) {
		must(w.master.lasting.AddLastingEffect(w.t.Context(), rq(&playv1.AddLastingEffectRequest{
			CampaignId: w.campaign, EncounterId: w.encounter.GetId(), IdempotencyKey: newKey(), CatalogKey: "spell:faerie-fire",
			TargetIds: []string{on.GetId()}, CasterId: w.combatant(w.pens).GetId(), PlayerVisible: &visible,
			Duration: &playv1.EffectDurationChoice{Kind: playv1.EffectDurationKind_EFFECT_DURATION_KIND_ROUNDS, Rounds: 10, AnchorCombatantId: w.combatant(w.pens).GetId()},
		})))
	}, "Alvo delineado"}
}

const (
	saveAdvantageKind  = rulesv1.TableEffectModifierKind_TABLE_EFFECT_MODIFIER_KIND_SAVE_ADVANTAGE
	checkAdvantageKind = rulesv1.TableEffectModifierKind_TABLE_EFFECT_MODIFIER_KIND_CHECK_ADVANTAGE
	restrainedSaveText = "desvantagem em testes de resistência de Destreza"
	effectSaveText     = "Efeito ativo: vantagem no teste de resistência"
	effectCheckText    = "Efeito ativo: vantagem em testes de habilidade"
)

// arrowTrap is a trap that attacks, on the fog map.
func (w *world) arrowTrap() *mapsv1.MapPoint {
	return w.point(w.fogMap, mapsv1.MapPointKind_MAP_POINT_KIND_TRAP, "Seteira do teste", "uma seteira", 10, 14, func(r *mapsv1.CreateMapPointRequest) {
		r.Trap = &mapsv1.TrapSpec{
			NoticeDc: trapNotice, FindDc: trapFind, AreaSize: 1, Trigger: rulesv1.TrapTrigger_TRAP_TRIGGER_MANUAL,
			Effect: &rulesv1.TrapEffect{Attack: &rulesv1.TrapAttack{Bonus: 3, Count: 1, Damage: &rulesv1.TrapDamage{Dice: "1d4", DamageTypeKey: "damage-type:piercing"}}},
		}
	})
}

// ok fails the test when the reply is an error.
func (w *world) ok(what string, r reply) reply {
	w.t.Helper()
	if !r.ok() {
		w.t.Fatalf("%s: status %d %s", what, r.status, r.body)
	}
	return r
}

// openWindow is the reply that holds the open window of the kind as the person reads the combat.
func (w *world) openWindow(p *person, kind playv1.ReactionKind) reply {
	w.t.Helper()
	r := w.ok(p.name+" GetEncounter", p.call(playv1connect.CombatServiceGetEncounterProcedure, &playv1.GetEncounterRequest{CampaignId: w.campaign}))
	if !contains(r.body, kind.String()) {
		w.t.Fatalf("%s reads no window %v", p.name, kind)
	}
	return r
}

// sourceRoad is a road that shows a roll's sources: play puts the effect on the creature that rolls (or is attacked) and returns
// what is read then, by reader.
type sourceRoad struct {
	name    string
	effects []sourceEffect
	play    func(w *world, put func(on *playv1.Combatant)) (roller, others, master []reply)
}

func TestRN10_ASourceFromAHiddenEffectReadsAsAnotherSourceOnEveryRoad(t *testing.T) {
	for _, road := range []sourceRoad{
		{"the save of a trap", []sourceEffect{restrainedEffect(restrainedSaveText), modifierEffect(saveAdvantageKind, effectSaveText, "dex")}, func(w *world, put func(*playv1.Combatant)) (roller, others, master []reply) {
			toren := w.combatant(w.toren)
			put(toren)
			fireByHand(w, toren.GetId())
			return []reply{trapLog(w, w.caio)}, []reply{trapLog(w, w.ana)}, []reply{trapLog(w, w.master)}
		}},
		{"the attack of a trap", []sourceEffect{restrainedEffect("Alvo Impedido"), faerieFire()}, func(w *world, put func(*playv1.Combatant)) (roller, others, master []reply) {
			toren, trap := w.combatant(w.toren), w.arrowTrap()
			put(toren)
			must(w.master.play.FireTrap(w.t.Context(), rq(&playv1.FireTrapRequest{
				CampaignId: w.campaign, MapId: w.fogMap, PointId: trap.GetId(), TargetIds: []string{toren.GetId()}, IdempotencyKey: newKey(),
			})))
			return []reply{trapLog(w, w.caio)}, []reply{trapLog(w, w.ana)}, []reply{trapLog(w, w.master)}
		}},
		// Outside a combat the outline of Faerie Fire is no circumstance.
		{"the attack of a trap outside a combat", []sourceEffect{restrainedEffect("Alvo Impedido")}, func(w *world, put func(*playv1.Combatant)) (roller, others, master []reply) {
			put(w.combatant(w.toren))
			trap := w.arrowTrap()
			must(w.master.combat.EndEncounter(w.t.Context(), rq(&playv1.EndEncounterRequest{CampaignId: w.campaign, EncounterId: w.encounter.GetId(), IdempotencyKey: newKey()})))
			must(w.master.play.FireTrap(w.t.Context(), rq(&playv1.FireTrapRequest{
				CampaignId: w.campaign, MapId: w.fogMap, PointId: trap.GetId(), TargetIds: []string{w.toren.GetId()}, IdempotencyKey: newKey(),
			})))
			activity := func(p *person) []reply {
				return []reply{w.ok(p.name+" ListTrapActivity", p.call(playv1connect.PlayServiceListTrapActivityProcedure, &playv1.ListTrapActivityRequest{CampaignId: w.campaign}))}
			}
			return activity(w.caio), activity(w.ana), activity(w.master)
		}},
		{"the question of an area's save", []sourceEffect{restrainedEffect(restrainedSaveText), modifierEffect(saveAdvantageKind, effectSaveText, "dex")}, func(w *world, put func(*playv1.Combatant)) (roller, others, master []reply) {
			w.torenInGrease(put)
			const kind = playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE
			return []reply{w.openWindow(w.caio, kind)}, w.reads(w.ana), []reply{w.openWindow(w.master, kind)}
		}},
		// No condition gives a mode to a Constitution save.
		{"the question of a concentration save", []sourceEffect{modifierEffect(saveAdvantageKind, effectSaveText, "con")}, func(w *world, put func(*playv1.Combatant)) (roller, others, master []reply) {
			toren, bandit := w.banditsTurn()
			put(toren)
			w.hurtToren(toren, bandit)
			const kind = playv1.ReactionKind_REACTION_KIND_CONCENTRATION_SAVE
			return []reply{w.openWindow(w.caio, kind)}, w.reads(w.ana), []reply{w.openWindow(w.master, kind)}
		}},
		{"the answer to a spell that asks a save", []sourceEffect{restrainedEffect(restrainedSaveText), modifierEffect(saveAdvantageKind, effectSaveText, "dex")}, func(w *world, put func(*playv1.Combatant)) (roller, others, master []reply) {
			pens, _ := w.sacredFlameFight() // Ana is the one who reads the save too: the flame falls on her own character
			put(pens)
			w.scriptD20(20)
			cast := w.ok("Ana's cast", w.ana.call(playv1connect.CombatServiceCastSpellProcedure, &playv1.CastSpellRequest{
				CampaignId: w.campaign, EncounterId: w.encounter.GetId(), CasterId: pens.GetId(), SpellKey: "spell:sacred-flame", IdempotencyKey: newKey(),
				Targets: []*playv1.SpellTarget{{CombatantId: pens.GetId()}},
			}))
			return []reply{cast}, nil, nil
		}},
		{"a trap search in a combat", []sourceEffect{poisonedEffect(), modifierEffect(checkAdvantageKind, effectCheckText, "int")}, func(w *world, put func(*playv1.Combatant)) (roller, others, master []reply) {
			toren := w.combatant(w.toren)
			w.onTurnOf(toren.GetId())
			put(toren)
			return []reply{w.torenSearches()}, nil, nil
		}},
		{"a trap search outside a combat", []sourceEffect{poisonedEffect(), modifierEffect(checkAdvantageKind, effectCheckText, "int")}, func(w *world, put func(*playv1.Combatant)) (roller, others, master []reply) {
			put(w.combatant(w.toren))
			must(w.master.combat.EndEncounter(w.t.Context(), rq(&playv1.EndEncounterRequest{CampaignId: w.campaign, EncounterId: w.encounter.GetId(), IdempotencyKey: newKey()})))
			return []reply{w.torenSearches()}, nil, nil
		}},
	} {
		for _, e := range road.effects {
			t.Run(road.name+"/"+e.kind+"/in the open", func(t *testing.T) { road.check(t, e, true) })
			t.Run(road.name+"/"+e.kind+"/hidden", func(t *testing.T) { road.check(t, e, false) })
		}
	}
}

func (road sourceRoad) check(t *testing.T, e sourceEffect, visible bool) {
	t.Helper()
	w := newWorld(t)
	roller, others, master := road.play(w, func(on *playv1.Combatant) { e.put(w, on, visible) })
	if anyHolds(roller, e.named) != visible {
		t.Errorf("whoever rolls reads %q = %v, want %v", e.named, !visible, visible)
	}
	if !visible && !anyHolds(roller, "Outra fonte") {
		t.Errorf("whoever rolls reads no \"Outra fonte\"")
	}
	if !visible && anyHolds(others, e.named) {
		t.Errorf("another player reads %q", e.named)
	}
	if len(master) > 0 && !anyHolds(master, e.named) {
		t.Errorf("the master does not read %q", e.named)
	}
}

func poisonedEffect() sourceEffect {
	return sourceEffect{"a condition", func(w *world, on *playv1.Combatant, visible bool) {
		w.putTableEffect(on, &rulesv1.TableSpellEffect{
			Visibility: rulesv1.TableEffectAudience_TABLE_EFFECT_AUDIENCE_PUBLIC, Conditions: []string{"condition:poisoned"},
		}, visible)
	}, "desvantagem em testes de habilidade"}
}

// torenSearches is Caio's search for traps with Investigation, an Intelligence check.
func (w *world) torenSearches() reply {
	req := w.searchRequest("investigation", highFace)
	req.Roll, req.D20Face_2, req.D20Faces = nil, nil, []int32{highFace, highFace}
	return w.ok("Caio's search", w.caio.call(playv1connect.PlayServiceSearchForTrapsProcedure, req))
}

// torenInGrease puts the effect on Toren and has Ana's grease ask him its save.
func (w *world) torenInGrease(put func(*playv1.Combatant)) {
	w.t.Helper()
	pens, _ := w.greaseFight() // the dragon stays on 6,11 to 8,13, clear of this grease
	toren := w.combatant(w.toren)
	w.placeForced(w.master, w.encounter.GetId(), placement{toren.GetId(), 13, 13})
	put(toren)
	w.ok("Ana's grease", w.greaseCast(pens, 13, 13))
}

// torenHeld puts the effect on Toren, holds him with Hold Person in the open and ends his turn, which asks him to save again.
func (w *world) torenHeld(put func(*playv1.Combatant)) {
	w.t.Helper()
	toren, visible := w.combatant(w.toren), true
	w.onTurnOf(toren.GetId())
	put(toren)
	must(w.master.lasting.AddLastingEffect(w.t.Context(), rq(&playv1.AddLastingEffectRequest{
		CampaignId: w.campaign, EncounterId: w.encounter.GetId(), IdempotencyKey: newKey(), CatalogKey: "spell:hold-person",
		TargetIds: []string{toren.GetId()}, CasterId: w.combatant(w.seenNPC).GetId(), PlayerVisible: &visible, // not who gave him the die
		Duration: &playv1.EffectDurationChoice{Kind: playv1.EffectDurationKind_EFFECT_DURATION_KIND_ROUNDS, Rounds: 10, AnchorCombatantId: toren.GetId()},
	})))
	must(w.master.combat.EndTurn(w.t.Context(), rq(&playv1.EndTurnRequest{
		CampaignId: w.campaign, EncounterId: w.encounter.GetId(), IdempotencyKey: newKey(), ExpectedCombatantId: toren.GetId(), DiscardPendingDamage: true,
	})))
}

// The dice of a save's question follow the reader (RN-10): the die of an effect the master hides reads "Outra fonte", with no key,
// to whoever rolls, as the answer to the same save writes it, and the master reads the effect.
func TestRN10_TheDiceOfASavesQuestionFollowTheReader(t *testing.T) {
	for name, ask := range map[string]func(*world, func(*playv1.Combatant)){
		"an area's save": (*world).torenInGrease, "a repeated effect's save": (*world).torenHeld,
	} {
		for _, visible := range []bool{true, false} {
			t.Run(name+"/"+map[bool]string{true: "in the open", false: "hidden"}[visible], func(t *testing.T) { checkSaveDice(t, ask, visible) })
		}
	}
}

func checkSaveDice(t *testing.T, ask func(*world, func(*playv1.Combatant)), visible bool) {
	t.Helper()
	w := newWorld(t)
	ask(w, func(on *playv1.Combatant) {
		must(w.master.lasting.AddLastingEffect(t.Context(), rq(&playv1.AddLastingEffectRequest{
			CampaignId: w.campaign, EncounterId: w.encounter.GetId(), IdempotencyKey: newKey(), CatalogKey: "spell:bless",
			TargetIds: []string{on.GetId()}, CasterId: w.combatant(w.hiddenNPC).GetId(), PlayerVisible: &visible, // a caster no player sees
			Duration: &playv1.EffectDurationChoice{Kind: playv1.EffectDurationKind_EFFECT_DURATION_KIND_ROUNDS, Rounds: 10, AnchorCombatantId: on.GetId()},
		})))
	})
	const kind = playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE
	win := windowOfKind(w.caio, w, kind)
	if win == nil {
		t.Fatal("Toren's save is not asked")
	}
	bless := [2]string{"spell:bless", "Bênção"}
	mine := bless
	if !visible {
		mine = [2]string{"", "Outra fonte"}
		if r := w.openWindow(w.caio, kind); contains(r.body, bless[0]) || contains(r.body, bless[1]) {
			t.Errorf("whoever rolls reads the effect somewhere in the combat")
		}
	}
	wantDie(t, "whoever rolls, asked", win.GetEffectSave().GetExtraDice(), mine)
	wantDie(t, "the master, asked", windowOfKind(w.master, w, kind).GetEffectSave().GetExtraDice(), bless)
	answer := must(w.caio.lasting.RollEffectSave(t.Context(), rq(&playv1.RollEffectSaveRequest{
		CampaignId: w.campaign, EncounterId: w.encounter.GetId(), WindowId: win.GetId(), IdempotencyKey: newKey(), Roll: &playv1.RollEffectSaveRequest_RollInApp{RollInApp: true},
	})))
	wantDie(t, "whoever rolls, answered", answer.GetResult().GetExtraDice(), mine)
}

// wantDie checks that the roll has one die of an effect, with the source's key and name.
func wantDie(t *testing.T, who string, dice []*playv1.ExtraDie, source [2]string) {
	t.Helper()
	if len(dice) != 1 || dice[0].GetSourceKey() != source[0] || dice[0].GetSourceNamePt() != source[1] {
		t.Errorf("%s: the dice are %v, want one of %q", who, dice, source)
	}
}
