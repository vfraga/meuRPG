package play

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/PuraFome/meuRPG/backend/internal/authz"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
)

// sheetsOnly is a roster that reads a sheet with a weapon and nothing else.
type sheetsOnly struct{ CombatRoster }

func (sheetsOnly) CombatSheet(context.Context, pgx.Tx, string, string) (link.Sheet, error) {
	return link.Sheet{ArmorClass: 17, Attacks: []link.Attack{{Key: battleaxe, Carried: true}}}, nil
}

// The armor class of the combatants is read with no look at the states of the combat: the service
// here has no database, so any read of them fails the test.
func TestMagicWeaponIsNotReadForTheArmorClasses(t *testing.T) {
	t.Parallel()
	s := &Service{roster: sheetsOnly{}}
	d := &encounterData{cs: []playdb.Combatant{{ID: "combatant", EncounterID: "encounter", CharacterID: "character", Kind: kindPlayer}}}
	got := s.armorClasses(t.Context(), authz.Membership{Role: authz.RoleMaster}, d)
	if got["character"] != 17 {
		t.Errorf("armorClasses() = %v, want the sheet's 17", got)
	}
}
