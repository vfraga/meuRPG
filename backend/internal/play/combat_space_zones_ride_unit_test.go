package play

import (
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
)

// With no zone that asks, nothing is read for a rider (the queries are nil).
func TestSpaceZonesNoZoneReadsNoMount(t *testing.T) {
	t.Parallel()
	mount := "mount"
	rider := playdb.Combatant{ID: "rider", MountedOnID: &mount}
	cs, err := mountsOf(t.Context(), nil, "encounter", rider, silencing([]*zone{{}}))
	if err != nil || cs != nil {
		t.Errorf("mountsOf = %v, %v, want nothing read", cs, err)
	}
}
