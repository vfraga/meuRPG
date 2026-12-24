package play

import (
	"testing"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// When Invisibility ends for what does not happen at once on the bearer's turn: an attack held by
// a reaction window, an attack off the turn and a casting that takes time. The fixture is newVeilers.

// veilEndedLines counts the log's lines of the spell's end, as the master reads them.
func (a *armed) veilEndedLines(t *testing.T, e *playv1.Encounter) int {
	t.Helper()
	n := 0
	for _, l := range a.logEntries(t, a.master, e) {
		if l.GetEffect().GetSourceKey() == veilKey && l.GetEffect().GetChange() == playv1.CombatLogEffectChange_COMBAT_LOG_EFFECT_CHANGE_ENDED {
			n++
		}
	}
	return n
}

// The master's check ("Reações dos inimigos: Sempre") holds the attack before its d20: nothing is
// settled, so the invisibility stays until the answer releases it. The attacker is not seen, so no
// reaction of a creature could hold this roll.
func TestAnAttackHeldByAReactionWindowKeepsInvisibilityUntilItIsSettled(t *testing.T) {
	t.Parallel()
	a := newVeilers(t)
	a.setRules(t, enemyReactionsAlways)
	e := a.castersFight(t, 1)
	e = a.veiledTurn(t, e, "Toren")
	held := a.mustAttack(t, a.caio, e, "Toren", battleaxe, "Goblin", func(r *playv1.RollAttackRequest) { r.D20Faces = []int32{2, 3} })
	if !held.GetRoll().GetHeldForReaction() {
		t.Fatalf("the attack = %v, want it held for the master's check", held.GetRoll())
	}
	a.wantVeil(t, "Toren", veilKey, true)
	a.wantConcentrating(t, veilKey)
	w := a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_MASTER_CHECK)
	if w == nil {
		t.Fatalf("the master's windows = %v, want the check", a.windows(t, a.master))
	}
	a.mustAnswer(t, a.master, e, w.GetId(), passAnswer)
	a.wantVeil(t, "Toren", veilKey, false)
	a.wantConcentrating(t, "")
	if n := a.veilEndedLines(t, e); n != 1 {
		t.Errorf("the log has %d lines of the spell's end, want 1", n)
	}
}

// An opportunity attack is an attack, on the mover's turn and not the bearer's.
func TestAnOpportunityAttackEndsInvisibility(t *testing.T) {
	t.Parallel()
	a := newVeilers(t)
	e := a.castersFight(t, 1)
	a.veil(t, e, "Toren")
	a.mustVeil(t, "Toren", veilKey)
	e = a.passTo(t, e, "Goblin")
	offerID := a.mustOffer(t, e, "Goblin", "Toren").GetOpportunityOfferId()
	a.wantVeil(t, "Toren", veilKey, true)
	a.mustAttack(t, a.caio, e, "Toren", battleaxe, "Goblin", func(r *playv1.RollAttackRequest) {
		r.OpportunityOfferId, r.D20Faces = offerID, []int32{2, 3}
	})
	a.wantVeil(t, "Toren", veilKey, false)
	a.wantConcentrating(t, "")
}

// newPatientVeilers is Pensantus with Invisibility and Brisa with a spell that takes 10 minutes.
func newPatientVeilers(t *testing.T) *armed {
	t.Helper()
	return newArmedWith(t, func(a *armed) {
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:fighter", "race:human", 5,
			&rulesv1.AbilityScores{Strength: 16, Dexterity: 13, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 8}, []string{battleaxe}, nil)
		a.pens = a.ana.caster(t, a.campaignID, "Pensantus", "class:wizard", "race:gnome", 7,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 16, Wisdom: 10, Charisma: 8}, nil, []string{fireBolt}, []string{veilKey}, []string{veilKey})
		a.bri = a.bia.caster(t, a.campaignID, "Brisa", "class:cleric", "race:human", 3,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 16, Constitution: 14, Intelligence: 10, Wisdom: 16, Charisma: 8}, []string{maceKey}, []string{sacredFlame}, nil, []string{prayerKey})
	})
}

// A casting of a minute or more ends it when it starts, not when the spell takes effect.
func TestALongCastOutsideACombatEndsInvisibilityWhenItStarts(t *testing.T) {
	t.Parallel()
	a := newPatientVeilers(t)
	a.mustCastOut(t, a.ana, a.pens, veilKey, slotOfLevel(2), false, []*charactersv1.Character{a.bri})
	if n := a.effectRows(t, a.bri.GetId(), veilKey); n != 1 {
		t.Fatalf("Brisa has %d rows of the spell, want 1", n)
	}
	res := a.mustCastOut(t, a.bia, a.bri, prayerKey, slotOfLevel(2), false, []*charactersv1.Character{a.toren})
	if res.GetCast().GetStatus() != playv1.OutsideCastStatus_OUTSIDE_CAST_STATUS_CASTING {
		t.Fatalf("the cast = %v, want one that takes time", res.GetCast())
	}
	if n := a.effectRows(t, a.bri.GetId(), veilKey); n != 0 {
		t.Errorf("Brisa has %d rows of the spell while casting, want none", n)
	}
}
