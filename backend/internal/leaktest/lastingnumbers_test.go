package leaktest

import (
	"strings"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// Who reads that a creature regains no hit points (Chill Touch, on a player's character) and that the next attack against
// it has advantage (Guiding Bolt, on a monster): seen, the master and the bearer's player, and the others by its label; hidden by the master, nobody but
// the master, the bearer's and the attacker's player and the table screen included (RN-10, RN-22).

const (
	noHealWords = "Não recupera PV"
	noHealKind  = "EFFECT_MODIFIER_KIND_NO_HEALING"
	boltWords   = "O próximo ataque contra você tem vantagem"
	boltLabel   = "Envolto em luz"
	boltKind    = "EFFECT_MODIFIER_KIND_ATTACKED_ADVANTAGE"
	boltName    = "Raio Guiador"
)

// putChillAndBolt puts both effects on their creatures by the master's own hand, seen or hidden.
func (rt *rollsTable) putChillAndBolt(t *testing.T, seen bool) {
	t.Helper()
	for key, label := range map[string]string{"spell:chill-touch": labelToren, "spell:guiding-bolt": "Bandido"} {
		must(rt.master.lasting.AddLastingEffect(t.Context(), rq(&playv1.AddLastingEffectRequest{
			CampaignId: rt.campaign, EncounterId: rt.encounter.GetId(), IdempotencyKey: newKey(), CatalogKey: key,
			TargetIds: []string{rt.ids[label]}, CasterId: rt.ids[labelPens], PlayerVisible: &seen,
		})))
	}
}

// readsOf is everything p reads of the combat: the combatants with their effects, and the log. The list of the effects is the
// master's alone.
func (rt *rollsTable) readsOf(t *testing.T, p *person) string {
	t.Helper()
	return rt.asText(t, rt.encounterOf(p)) + rt.asText(t, rt.logOf(p))
}

func (rt *rollsTable) wantChillAndBolt(t *testing.T, seen bool) {
	t.Helper()
	screen := rt.asText(t, must(rt.master.screen.GetTableScreen(t.Context(), rq(&playv1.GetTableScreenRequest{CampaignId: rt.campaign}))))
	master := rt.readsOf(t, rt.master)
	for _, needle := range []string{noHealWords, noHealKind, boltWords, boltKind, boltLabel} {
		if !strings.Contains(master, needle) {
			t.Errorf("the master reads no %q: the needle is unreachable", needle)
		}
		if strings.Contains(screen, needle) { // the table screen shows no effect of anybody
			t.Errorf("the table screen reads %q", needle)
		}
	}
	bearer := rt.readsOf(t, rt.caio)
	// On another's character or a monster a player reads the effect's short label, never its card.
	for who, text := range map[string]string{"the bearer's player": bearer, "the other player": rt.readsOf(t, rt.ana)} {
		if seen != strings.Contains(text, boltLabel) || seen != strings.Contains(text, noHealWords) {
			t.Errorf("%s reads the labels %q and %q: want %v", who, boltLabel, noHealWords, seen)
		}
	}
	if seen != strings.Contains(bearer, noHealWords) {
		t.Errorf("the chilled character's player reads the effect: %v, want %v", !seen, seen)
	}
	if !seen {
		rt.wantNothingOfTheHidden(t, bearer)
	}
}

// wantNothingOfTheHidden wants the players to read nothing of the hidden effects, and the attacker's one the advantage.
func (rt *rollsTable) wantNothingOfTheHidden(t *testing.T, bearer string) {
	t.Helper()
	for who, text := range map[string]string{"the bearer's and attacker's player": bearer, "the other player": rt.readsOf(t, rt.ana)} {
		for _, needle := range []string{noHealWords, noHealKind, boltWords, boltKind, boltLabel} {
			if strings.Contains(text, needle) {
				t.Errorf("%s reads %q of a hidden effect", who, needle)
			}
		}
	}
	// The attacker's player reads the advantage, from a source it cannot name.
	to := rt.targetOf(rt.caio, labelToren, dagger, "Bandido")
	text := rt.asText(t, to)
	if to.GetRollMode() != playv1.RollMode_ROLL_MODE_ADVANTAGE || strings.Contains(text, boltName) || !strings.Contains(text, "Outra fonte") {
		t.Errorf("the attacker's player reads the target %s, want advantage from another source", text)
	}
}

func chillAndBoltTable(t *testing.T, seen bool) {
	t.Helper()
	rt := newRollsTable(t)
	w, m := rt.world, rt.master
	rt.encounter = rt.encounterOf(m)
	for label, col := range map[string]int32{labelToren: 8, "Bandido": 9} {
		must(m.combat.MoveCombatant(t.Context(), rq(&playv1.MoveCombatantRequest{
			CampaignId: w.campaign, EncounterId: rt.encounter.GetId(), CombatantId: rt.ids[label], IdempotencyKey: newKey(), Col: col, Row: 5, Forced: true,
		})))
	}
	rt.toTurn(labelToren)
	rt.putChillAndBolt(t, seen)
	rt.wantChillAndBolt(t, seen)
}

func TestASeenChillAndGuidingBoltReachTheirReaders(t *testing.T) {
	chillAndBoltTable(t, true)
}

func TestAHiddenChillAndGuidingBoltReachTheMasterAlone(t *testing.T) {
	chillAndBoltTable(t, false)
}
