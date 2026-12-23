package leaktest

import (
	"testing"

	"google.golang.org/protobuf/proto"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// How much of a blow the temporary hit points of a character at 0 took is the master's and its own player's: another player reads
// the line with the field empty, and the table screen reads nothing of it.
func TestWhatTemporaryHitPointsTookIsTheOwnersAndTheMasters(t *testing.T) {
	const temp, blow = 817, 821
	w := newWorld(t)
	w.withoutFog()
	toren, bandit := w.banditsTurn()
	hit := w.banditsBlow(toren, bandit) // while he stands: one d20
	must(w.master.play.AdjustCharacterVitals(t.Context(), rq(&playv1.AdjustCharacterVitalsRequest{
		CampaignId: w.campaign, CharacterId: w.toren.GetId(), IdempotencyKey: newKey(), ExpectedRevision: w.master.revisionOf(w, w.toren.GetId()),
		HitPointsCurrent: proto.Int32(0), HitPointsTemporary: proto.Int32(temp),
	})))
	w.applyBlow(hit, blow)

	for p, want := range map[*person]int32{w.master: temp, w.caio: temp, w.ana: 0} {
		line := w.appliedTo(p, toren)
		if line == nil {
			t.Errorf("%s reads no line of the blow", p.name)
		} else if line.GetTempHpAbsorbed() != want {
			t.Errorf("%s reads that the temporary hit points took %d, want %d", p.name, line.GetTempHpAbsorbed(), want)
		}
	}
	if anyHolds(w.reads(w.ana), "tempHpAbsorbed") {
		t.Error("Ana reads the field")
	}
	if screen := protojsonText(w.readScreen(t, "after the blow", w.tvReader(), nil)); contains([]byte(screen), "tempHpAbsorbed") {
		t.Error("the table screen carries the field")
	}
}

// appliedTo is the damage applied to the combatant, as the person reads its line of the log.
func (w *world) appliedTo(p *person, target *playv1.Combatant) *playv1.CombatLogDamage {
	for _, e := range w.logOfPerson(p) {
		if e.GetTargetId() == target.GetId() && e.GetDamage().GetStatus() == playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_APPLIED {
			return e.GetDamage()
		}
	}
	return nil
}

// anyHolds says whether one of the replies holds the text.
func anyHolds(rs []reply, s string) bool {
	for _, r := range rs {
		if contains(r.body, s) {
			return true
		}
	}
	return false
}
