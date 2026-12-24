package play

import (
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// The options of a summon say when the owner's bonus action commands the creatures (#874), for the feature's summon
// and for the table spell's.
func TestCannonCommandOptionsSayNoInitiative(t *testing.T) {
	t.Parallel()
	f := newCannoneers(t)
	if !f.option(t).GetActsOnOwnerBonus() {
		t.Error("the feature's option: acts_on_owner_bonus = false, want true")
	}

	a := newArmedWith(t, func(a *armed) {
		if _, err := a.master.table.CreateTableEntry(t.Context(), connect.NewRequest(&rulesv1.CreateTableEntryRequest{
			CampaignId: a.campaignID, Body: &rulesv1.CreateTableEntryRequest_TableCreature{TableCreature: &rulesv1.TableCreature{
				NamePt: "Lobo de Prata", BaseKey: "monster:wolf", HitPointsFormula: "8 + 4 * slot()",
			}},
		})); err != nil {
			t.Fatalf("CreateTableEntry(creature) error = %v", err)
		}
		spell := tableSummonSpell("Matilha Fiel", &rulesv1.TableSummon{
			CreatureKeys: []string{tableSilverWolf}, Count: "1", TurnMode: rulesv1.TableSummonTurnMode_TABLE_SUMMON_TURN_MODE_OWNER_BONUS_ACTION,
		})
		if err := addTableSpell(t, a, spell); err != nil {
			t.Fatalf("CreateTableEntry(spell) error = %v", err)
		}
		a.pens = a.ana.caster(t, a.campaignID, "Pensantus", "class:wizard", "race:gnome", 9,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 16, Wisdom: 10, Charisma: 8}, nil, []string{fireBolt}, []string{tablePackSpell}, []string{tablePackSpell})
	})
	for _, s := range a.summonOptions(t, a.ana, a.pens).GetSpells() {
		if want := s.GetSpellKey() == tablePackSpell; s.GetActsOnOwnerBonus() != want {
			t.Errorf("%s: acts_on_owner_bonus = %v, want %v", s.GetSpellKey(), !want, want)
		}
	}
}

// A client that sends the die anyway for a summon the bonus action commands reads what one that sends none reads, and
// the die is kept nowhere: the creature has its owner's initiative, and no event of the cast has a roll.
func TestCannonCommandSummonWithADieIgnoresIt(t *testing.T) {
	t.Parallel()
	f := newCannoneers(t)
	e := f.start(t, f.cannonPlan(true))
	opts := f.option(t)
	res, err := f.cast(t, f.ana, e, cannonOwner, opts.GetSpellKey(), nil, nil, func(r *playv1.CastSpellRequest) {
		r.GrantedBy = opts.GetGrantedBy()
		r.Roll = &playv1.CastSpellRequest_D20Face{D20Face: 13}
		r.Summon = &playv1.SummonChoice{CreatureKeys: []string{f.cannonKey}}
	})
	if err != nil {
		t.Fatalf("CastSpell(cannon) with a die: %v", err)
	}
	if n := len(res.GetSummonedCombatantIds()); n != 1 {
		t.Errorf("combatants summoned = %d, want 1", n)
	}
	if got := f.cannonOf(t, f.ana); got.Initiative != nil || got.InitiativeFace != nil {
		t.Errorf("the cannon = %v, want no initiative of its own", got)
	}
	if n := f.countOf(t, `SELECT count(*) FROM session_events WHERE payload ? 'summon_roll'`); n != 0 {
		t.Errorf("events with a summon roll = %d, want none", n)
	}
	if n := f.countOf(t, `SELECT count(*) FROM combatants WHERE acts_on_owner_bonus AND initiative_face = 13`); n != 0 {
		t.Errorf("creatures with the typed die = %d, want none", n)
	}
}
