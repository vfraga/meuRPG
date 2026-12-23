package play

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// The speeds the combatant has now (Combatant.speeds_now): exhaustion, an effect's feet, a Dash and a condition
// change each speed it has, and a kind it does not have stays 0. A griffon walks 30 ft and flies 80 ft.
func TestCombatantSpeedsNow(t *testing.T) {
	t.Parallel()
	griffon := playdb.Combatant{SpeedFt: 30, SpeedFlyFt: 80}
	swimmer := playdb.Combatant{SpeedFt: 30, SpeedFlyFt: 80, SpeedSwimFt: 40, SpeedClimbFt: 20, SpeedBurrowFt: 10}
	for _, tt := range []struct {
		name   string
		from   playdb.Combatant
		change func(*playdb.Combatant)
		want   [5]int32 // walk, fly, swim, climb, burrow
	}{
		{"as the sheet has them", swimmer, func(*playdb.Combatant) {}, [5]int32{300, 800, 400, 200, 100}},
		{"two levels of exhaustion", griffon, func(c *playdb.Combatant) { c.EffectSpeedPct = 50 }, [5]int32{150, 400, 0, 0, 0}},
		{"an effect of 10 ft", griffon, func(c *playdb.Combatant) { c.EffectSpeedAddFt = 10 }, [5]int32{400, 900, 0, 0, 0}},
		{"Dash", griffon, func(c *playdb.Combatant) { c.Dashed = true }, [5]int32{600, 1600, 0, 0, 0}},
		{"grappled", swimmer, func(c *playdb.Combatant) { c.Conditions = []string{"condition:grappled"} }, [5]int32{}},
	} {
		c := tt.from
		tt.change(&c)
		out := &playv1.Combatant{}
		shareEconomy(out, c, grid.SurfaceFloor)
		n := out.GetSpeedsNow()
		if got := [5]int32{n.GetWalkDft(), n.GetFlyDft(), n.GetSwimDft(), n.GetClimbDft(), n.GetBurrowDft()}; got != tt.want {
			t.Errorf("%s: speeds now = %v, want %v", tt.name, got, tt.want)
		}
	}
}
