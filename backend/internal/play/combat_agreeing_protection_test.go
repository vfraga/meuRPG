package play

import (
	"slices"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/sight"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
)

// Protection joins an attack after its mode was worked out, and the list still gives the mode (RN-10). No call of the
// API shows a player the list of an attack that a reaction held, so this asks the mode itself. No database.
func TestProtectionOnAPerceivedInvisibleTargetReadsAsTheModeRolled(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		hidden bool
		line   string
	}{
		"a bearer the player sees":         {line: "PROTECTION DISADVANTAGE"},
		"a bearer the player does not see": {hidden: true, line: "OTHER_SOURCE DISADVANTAGE"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			player := "player"
			attacker := playdb.Combatant{ID: "attacker", Label: "Toren", Kind: kindPlayer, UserID: &player, Side: "party"}
			target := playdb.Combatant{ID: "target", Label: "Vigia", Kind: kindNPC, Side: "enemy", Conditions: []string{veilCondition}}
			bearer := playdb.Combatant{ID: "bearer", Label: "Guarda", Kind: kindNPC, Side: "enemy", Hidden: tc.hidden}
			facts := modeFacts{
				cs: []playdb.Combatant{attacker, target, bearer}, theatre: true,
				seen: sight.Pair{TargetPerceived: true},
			}
			v := combatViewer{userID: player}
			names := func(k string) string {
				t.Helper()
				return k
			}
			shape := attackShape{Melee: true, Weapon: true, RangeFt: meleeReachFt, MeleeReachFt: meleeReachFt}
			got := facts.attackMode(attacker, target, link.Traits{}, shape, true, v, names).protectionMode(bearer, v)
			want := []string{"INVISIBLE_TARGET DISADVANTAGE", tc.line}
			slices.Sort(want)
			if lines := sourceLines(got.Shown); got.Mode != combat.ModeDisadvantage || !slices.Equal(lines, want) {
				t.Errorf("mode %v, list %v; want disadvantage, %v", got.Mode, lines, want)
			}
			if resolved(got.Shown) != playv1.RollMode_ROLL_MODE_DISADVANTAGE {
				t.Errorf("the list %v does not give the mode", got.Shown)
			}
		})
	}
}
