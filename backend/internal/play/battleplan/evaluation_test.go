package battleplan

import (
	"slices"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

func TestEvaluation_WarnsOfAnEmptyParty(t *testing.T) {
	t.Parallel()
	content, err := rules.LoadSRD()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	out, err := Evaluation(content, Party{MaxCombatants: 40}, nil, nil)
	if err != nil {
		t.Fatalf("Evaluation() error = %v", err)
	}
	if !slices.Contains(out.GetWarnings(), playv1.EncounterWarning_ENCOUNTER_WARNING_NO_PARTY) {
		t.Errorf("warnings = %v, want no party", out.GetWarnings())
	}
}

func TestAddNpcs_RefusesAnNpcThatIsNotTheCampaigns(t *testing.T) {
	t.Parallel()
	extra := []*playv1.PartyNpc{{CharacterId: "11111111-1111-1111-1111-111111111111", Level: 3}}
	if _, _, err := AddNpcs(nil, nil, extra, nil); err == nil {
		t.Error("AddNpcs() error = nil, want a refusal")
	}
	members, levels, err := AddNpcs(nil, nil, []*playv1.PartyNpc{{Name: " Guia ", Level: 3}}, nil)
	if err != nil || len(members) != 1 || members[0].GetName() != "Guia" || !slices.Equal(levels, []int{3}) {
		t.Errorf("AddNpcs() = %v, %v, %v; want Guia at level 3", members, levels, err)
	}
}
