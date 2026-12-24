package leaktest

import (
	"testing"

	"google.golang.org/protobuf/proto"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// What the name of a concentration follows when the master chose nothing (RN-10, RN-22): an effect the master hid
// keeps the name from everyone but the master and the caster's owner.

// holdEffect has the caster concentrate on a Bless on the target, shown to the players or not, and returns the effect's ID.
func (n *nameTable) holdEffect(t *testing.T, caster, target string, visible bool, audience playv1.EffectAudience) string {
	t.Helper()
	return n.holdEffectOf(t, "spell:bless", caster, target, visible, audience)
}

// holdEffectOf is holdEffect with the spell of the effect.
func (n *nameTable) holdEffectOf(t *testing.T, spell, caster, target string, visible bool, audience playv1.EffectAudience) string {
	t.Helper()
	res := must(n.w.master.lasting.AddLastingEffect(t.Context(), rq(&playv1.AddLastingEffectRequest{
		CampaignId: n.w.campaign, EncounterId: n.w.encounter.GetId(), IdempotencyKey: newKey(), CatalogKey: spell,
		CasterId: caster, TargetIds: []string{target}, PlayerVisible: proto.Bool(visible), Audience: audience, Concentration: proto.Bool(true),
	})))
	return res.GetEffects()[0].GetId()
}

// showEffect shows the effect to every player, or hides it.
func (n *nameTable) showEffect(t *testing.T, effectID string, visible bool) {
	t.Helper()
	must(n.w.master.lasting.SetLastingEffectVisibility(t.Context(), rq(&playv1.SetLastingEffectVisibilityRequest{
		CampaignId: n.w.campaign, EncounterId: n.w.encounter.GetId(), IdempotencyKey: newKey(), EffectId: effectID,
		PlayerVisible: visible, Audience: playv1.EffectAudience_EFFECT_AUDIENCE_ALL,
	})))
}

// wantSeenNow checks what the master reads of whether the players read the bandit's concentration's name.
func (n *nameTable) wantSeenNow(t *testing.T, step string, want bool) {
	t.Helper()
	got := n.banditOf(t, n.reads(t)[n.w.master]).ConcentrationNameSeen
	if got == nil || *got != want {
		t.Errorf("%s: the master reads that the players read the name %v, want %v", step, got, want)
	}
}

func TestRN22_AnAllysConcentrationOnAHiddenEffectIsNotNamedUntilShown(t *testing.T) {
	n := newNameTable(t)
	n.makeAlly()
	effect := n.holdEffect(t, n.bandit, n.bandit, false, playv1.EffectAudience_EFFECT_AUDIENCE_ALL)
	n.compare(t, "hidden")
	n.wantSeenNow(t, "hidden", false)
	n.showEffect(t, effect, true)
	n.compare(t, "shown", n.w.ana, n.w.caio)
	n.wantSeenNow(t, "shown", true)
	n.showEffect(t, effect, false)
	n.compare(t, "hidden again")
	n.wantSeenNow(t, "hidden again", false)
}

func TestRN22_TheCastersOwnPlayerReadsTheNameOverAHiddenEffect(t *testing.T) {
	n := newNameTable(t)
	n.bandit = n.w.combatant(n.w.toren).GetId()
	effect := n.holdEffect(t, n.bandit, n.bandit, false, playv1.EffectAudience_EFFECT_AUDIENCE_ALL)
	n.compare(t, "a player's character, hidden", n.w.caio)
	n.showEffect(t, effect, true)
	n.compare(t, "a player's character, shown", n.w.ana, n.w.caio)
}

func TestRN22_TheMastersChoiceOfTheNameWinsOverTheEffect(t *testing.T) {
	n := newNameTable(t)
	n.makeAlly()
	effect := n.holdEffect(t, n.bandit, n.bandit, false, playv1.EffectAudience_EFFECT_AUDIENCE_ALL)
	n.choose(true)
	n.compare(t, "set to seen, hidden", n.w.ana, n.w.caio)
	n.showEffect(t, effect, true)
	n.choose(false)
	n.compare(t, "set to not seen, shown")
}

func TestRN22_AnEffectOnlyItsBearerReadsLeavesTheNameRead(t *testing.T) {
	n := newNameTable(t)
	n.makeAlly()
	n.holdEffect(t, n.bandit, n.w.combatant(n.w.toren).GetId(), true, playv1.EffectAudience_EFFECT_AUDIENCE_OWNER)
	n.compare(t, "a friend's own effect", n.w.ana, n.w.caio)
	n.wantSeenNow(t, "a friend's own effect", true)
}

func TestRN22_AnEffectOnlyItsBearerReadsThatTheMasterHidKeepsTheName(t *testing.T) {
	n := newNameTable(t)
	n.makeAlly()
	n.holdEffect(t, n.bandit, n.w.combatant(n.w.toren).GetId(), false, playv1.EffectAudience_EFFECT_AUDIENCE_OWNER)
	n.compare(t, "a friend's own effect, hidden")
	n.wantSeenNow(t, "a friend's own effect, hidden", false)
}

// A cast the party's caster carries into the combat, with an effect of its spell the master hid: another player reads the
// cast listed without the concentration until the effect is shown.
func TestRN10_ACarriedCastWithAHiddenEffectIsNotConcentratedOnForAnotherPlayer(t *testing.T) {
	w, castID := carriedCastOf(t, teiaKey, 2)
	n := &nameTable{w: w, bandit: w.combatant(w.toren).GetId()}
	effect := n.holdEffectOf(t, teiaKey, n.bandit, w.combatant(w.bandit).GetId(), false, playv1.EffectAudience_EFFECT_AUDIENCE_ALL)
	for _, shown := range []bool{false, true} {
		if shown {
			n.showEffect(t, effect, true)
		}
		for p, want := range map[*person]bool{w.master: true, w.caio: true, w.ana: shown} {
			got := w.castsOf(p)[castID]
			if got == nil || got.GetConcentrating() != want {
				t.Errorf("the effect shown %v: %s reads the cast %v, want it listed with concentrating %v", shown, p.name, got, want)
			}
		}
	}
}
