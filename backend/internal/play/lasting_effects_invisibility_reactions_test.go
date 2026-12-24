package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// The other ways of casting that end Invisibility: the reaction spells, Revivify and Ready; and the undo of a
// Shield.

// veilByHand has the master put Invisibility on the combatant, with the caster concentrating on it, for the
// fixtures whose casters do not have the spell.
func (a *armed) veilByHand(t *testing.T, e *playv1.Encounter, label, caster string) {
	t.Helper()
	a.mustAddEffect(t, e, veilKey, []string{label}, withCaster(t, a, caster))
	a.mustVeil(t, label, veilKey)
}

func TestCounterspellEndsTheReactorsInvisibility(t *testing.T) {
	t.Parallel()
	a := newArmedWith(t, func(a *armed) {
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:fighter", "race:human", 5,
			&rulesv1.AbilityScores{Strength: 16, Dexterity: 13, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 8}, []string{battleaxe}, nil)
		spells := []string{magicMissileSpell, counterspellSpell, veilKey}
		a.pens = a.ana.caster(t, a.campaignID, "Pensantus", "class:wizard", "race:gnome", 7,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 16, Wisdom: 10, Charisma: 8}, nil, []string{fireBolt}, spells, spells)
		a.bri = a.bia.caster(t, a.campaignID, "Brisa", "class:cleric", "race:human", 3,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 16, Constitution: 14, Intelligence: 10, Wisdom: 16, Charisma: 8}, []string{maceKey}, []string{sacredFlame}, nil,
			[]string{cureWounds})
	})
	id := a.master.bossCaster(t, a.campaignID, "Mago Sombrio", 7, []string{fireBolt}, []string{magicMissileSpell}, []string{magicMissileSpell})
	e := a.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: id}}, npcRolls: []int{20}, reveal: []string{"Mago Sombrio"},
		at:      map[string][2]int32{"Mago Sombrio": {2, 5}, "Pensantus": {5, 5}, "Toren": {6, 5}, "Brisa": {5, 6}},
		players: map[string]int32{"Pensantus": 10, "Toren": 9, "Brisa": 8},
	})
	e = a.passTo(t, e, "Pensantus")
	a.veil(t, e, "Pensantus")
	a.mustVeil(t, "Pensantus", veilKey)
	e = a.passTo(t, e, "Mago Sombrio")
	if _, err := a.cast(t, a.master, e, "Mago Sombrio", magicMissileSpell, slotOfLevel(1), []*playv1.SpellTarget{darts(a, t, "Toren", 3)}, noCastRoll); err != nil {
		t.Fatalf("CastSpell(the Mago Sombrio) error = %v", err)
	}
	w := a.windowOf(t, a.ana, playv1.ReactionKind_REACTION_KIND_COUNTERSPELL)
	if w == nil {
		t.Fatal("Pensantus has no Counterspell window")
	}
	a.mustAnswer(t, a.ana, e, w.GetId(), useAnswer(3))
	a.wantVeil(t, "Pensantus", veilKey, false)
	a.wantConcentrating(t, "")
}

func TestHellishRebukeEndsTheReactorsInvisibility(t *testing.T) {
	t.Parallel()
	a, e := reactorFight(t, pactWarlock)
	w := hurtReator(t, a, e)
	a.veilByHand(t, e, "Reator", "Brisa")
	a.mustAnswer(t, a.ana, e, w.GetId(), useWith(func(r *playv1.AnswerReactionRequest) {
		r.Slot = &playv1.SpellSlot{Level: 2, Pact: true}
	}))
	a.wantVeil(t, "Reator", veilKey, false)
}

func TestFeatherFallEndsTheReactorsInvisibility(t *testing.T) {
	t.Parallel()
	r, e := fallingRig(t)
	w := r.windowOf(t, r.ana, playv1.ReactionKind_REACTION_KIND_FEATHER_FALL)
	r.veilByHand(t, e, "Pensantus", "Toren")
	r.mustAnswer(t, r.ana, e, w.GetId(), useWith(func(q *playv1.AnswerReactionRequest) {
		q.Slot, q.CreatureIds = slotOfLevel(1), []string{r.id(t, "Toren")}
	}))
	r.wantVeil(t, "Pensantus", veilKey, false)
}

func TestRevivifyEndsTheCastersInvisibility(t *testing.T) {
	t.Parallel()
	a, e := newMortuary(t)
	a.dies(t, e, "Toren", a.toren)
	e = a.passTo(t, e, "Ilaria")
	a.veilByHand(t, e, "Ilaria", "Brisa")
	if _, err := a.castRevivify(t, a.ana, e, "Ilaria", "Toren"); err != nil {
		t.Fatalf("CastSpell(Revivify) error = %v", err)
	}
	a.wantVeil(t, "Ilaria", veilKey, false)
}

// Ready casts the spell now (SRD 5.1, "Ready"), so it ends the invisibility there.
func TestReadyingASpellEndsInvisibility(t *testing.T) {
	t.Parallel()
	a := newVeilers(t)
	e := a.veiledTurn(t, a.castersFight(t, 1), "Brisa")
	a.mustReady(t, a.bia, a.readySpell(t, e, "Brisa", guidingBolt, 1, "Goblin"))
	a.wantVeil(t, "Brisa", veilKey, false)
	a.wantConcentrating(t, "")
}

// Shield's answer is itself the action Desfazer takes back, with the invisibility it ended.
func TestUndoKindShieldGivesInvisibilityBack(t *testing.T) {
	t.Parallel()
	a := newVeilers(t)
	e := a.castersFight(t, 1)
	a.veil(t, e, "Pensantus")
	a.mustVeil(t, "Pensantus", veilKey)
	e = a.passTo(t, e, "Capitão Goblin")
	a.h.roller.queue(19, 19)
	hit := a.mustAttack(t, a.master, e, "Capitão Goblin", sword, "Pensantus", inAppRoll)
	if _, err := a.useReaction(t, a.ana, e, hit.GetPendingDamage().GetId(), slotOfLevel(1)); err != nil {
		t.Fatalf("UseReaction() error = %v", err)
	}
	a.wantVeil(t, "Pensantus", veilKey, false)
	if err := a.undo(t, a.master, e, a.log(t, a.master, e).GetUndoableEventId()); err != nil {
		t.Fatalf("UndoLastAction() error = %v", err)
	}
	a.wantVeil(t, "Pensantus", veilKey, true)
	a.wantConcentrating(t, veilKey)
}
