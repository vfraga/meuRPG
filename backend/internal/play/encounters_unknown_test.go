package play

import (
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// A group that names no creature is refused as an unknown one is, and is never read as an encounter
// without monsters.
func TestAnEncounterEntryWithoutACreatureIsRefused(t *testing.T) {
	t.Parallel()
	m := newMirathel(t)
	for name, key := range map[string]string{"no key": "", "a key the SRD does not have": "monster:zorvak"} {
		_, err := m.master.encounters.EvaluateEncounter(t.Context(), connect.NewRequest(&playv1.EvaluateEncounterRequest{
			CampaignId: m.campaignID, Entries: []*playv1.MonsterGroup{{CreatureKey: bandit, Count: 3}, {CreatureKey: key, Count: 2}},
		}))
		wantBuildBlocked(t, name, err, playv1.EncounterBuildBlockedReason_ENCOUNTER_BUILD_BLOCKED_REASON_UNKNOWN_CREATURE)
	}
}
