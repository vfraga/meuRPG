package advantage

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
)

func TestModeKeyRoundTripsAndReadsUnknownAsNormal(t *testing.T) {
	for _, m := range []combat.RollMode{combat.ModeNormal, combat.ModeAdvantage, combat.ModeDisadvantage} {
		if got := ModeOfKey(ModeKey(m)); got != m {
			t.Errorf("ModeOfKey(ModeKey(%v)) = %v", m, got)
		}
	}
	if got := ModeKey(combat.ModeAdvantage); got != "advantage" {
		t.Errorf("ModeKey(advantage) = %q: the database keeps this word", got)
	}
	if got := ModeOfKey("anything else"); got != combat.ModeNormal {
		t.Errorf("ModeOfKey(unknown) = %v, want normal", got)
	}
}

func TestModeFromProtoRefusesUnspecifiedAndMatchesTheMap(t *testing.T) {
	if _, ok := ModeFromProto(playv1.RollMode_ROLL_MODE_UNSPECIFIED); ok {
		t.Error("UNSPECIFIED must not read as a mode")
	}
	for m, p := range ModeToProto {
		if got, ok := ModeFromProto(p); !ok || got != m {
			t.Errorf("ModeFromProto(%v) = %v, %v, want %v", p, got, ok, m)
		}
	}
}

func TestSourceProtoHidesWhatTheViewerMayNotKnow(t *testing.T) {
	names := func(key string) string { return key }
	ctx := TextContext{Self: true, Names: names}
	sun := combat.Source{Kind: combat.SourceSunlightAttack, Effect: combat.ModeDisadvantage, Condition: combat.TraitSunlightWeakness}
	if got := SourceProto(sun, ctx, nil); got.GetTextPt() != "Luz do sol (Fraqueza à Luz do Sol)" {
		t.Errorf("the master reads %q", got.GetTextPt())
	}
	hidden := SourceProto(sun, ctx, HidesFromPlayers)
	if hidden.GetTextPt() != "Outra fonte: desvantagem" || hidden.GetKind() != playv1.AdvantageSourceKind_ADVANTAGE_SOURCE_KIND_OTHER_SOURCE {
		t.Errorf("a player reads %q (%v), want the anonymous source", hidden.GetTextPt(), hidden.GetKind())
	}
	if shown := ShownSourcesHiding([]combat.Source{sun}, names, nil); len(shown) != 1 || shown[0].GetTextPt() != "Luz do sol (Fraqueza à Luz do Sol)" {
		t.Errorf("ShownSourcesHiding for the master = %v", shown)
	}
	if shown := ShownSourcesHiding([]combat.Source{sun}, names, HidesFromPlayers); shown[0].GetTextPt() != "Outra fonte: desvantagem" {
		t.Errorf("ShownSourcesHiding for a player = %v", shown)
	}
}

// The roll that rests on the target's creature type (Blight on a plant) names the type to the master alone: a player reads the
// mode with "Outra fonte" and never the type (RN-10).
func TestSourceOfTheTargetCreatureTypeIsTheMastersAlone(t *testing.T) {
	names := func(key string) string { return key }
	ctx := TextContext{Self: true, Names: names}
	plant := combat.Source{Kind: combat.SourceTargetCreatureType, Effect: combat.ModeDisadvantage, Condition: "plant"}
	master := SourceProto(plant, ctx, nil)
	if master.GetTextPt() != "Criatura do tipo planta: desvantagem no teste de resistência" || master.GetKind() != playv1.AdvantageSourceKind_ADVANTAGE_SOURCE_KIND_TARGET_CREATURE_TYPE {
		t.Errorf("the master reads %q (%v)", master.GetTextPt(), master.GetKind())
	}
	player := SourceProto(plant, ctx, HidesFromPlayers)
	if player.GetTextPt() != "Outra fonte: desvantagem" || player.GetKind() != playv1.AdvantageSourceKind_ADVANTAGE_SOURCE_KIND_OTHER_SOURCE || player.GetEffect() != playv1.RollMode_ROLL_MODE_DISADVANTAGE {
		t.Errorf("a player reads %q (%v), want the anonymous source with the same mode", player.GetTextPt(), player.GetKind())
	}
	if got := (TextContext{Names: names}).Sentence(combat.Source{Kind: combat.SourceTargetCreatureType, Effect: combat.ModeAdvantage, Condition: "undead"}); got != "Criatura do tipo morto-vivo: vantagem no teste de resistência" {
		t.Errorf("the sentence of an advantage for an undead = %q", got)
	}
}

func TestOfCheckIsTheModeOfTheRoll(t *testing.T) {
	t.Parallel()
	for check, want := range map[combat.CheckMode]combat.RollMode{
		combat.CheckNormal: combat.ModeNormal, combat.CheckAdvantage: combat.ModeAdvantage, combat.CheckDisadvantage: combat.ModeDisadvantage,
	} {
		if got := OfCheck(check); got != want {
			t.Errorf("OfCheck(%v) = %v, want %v", check, got, want)
		}
	}
}

// The die that counts after Lucky changed a face: the mode's pick for a pair (the SRD's example: the 1 of "a 1
// and a 13" rolled again under advantage), and, when the path no longer rolls two dice, the pair's own mode read
// from the hold.
func TestCountedAfterLucky(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		before  []int
		counted int
		faces   []int
		mode    combat.RollMode
		want    int
	}{
		{"one d20", []int{1}, 0, []int{14}, combat.ModeNormal, 0},
		{"advantage, the dropped 1 rolled again higher", []int{1, 13}, 1, []int{15, 13}, combat.ModeAdvantage, 0},
		{"advantage, rolled again lower", []int{1, 13}, 1, []int{4, 13}, combat.ModeAdvantage, 1},
		{"disadvantage, the counted 1 rolled again", []int{1, 13}, 0, []int{15, 13}, combat.ModeDisadvantage, 1},
		{"disadvantage, both 1, the first rolled again", []int{1, 1}, 0, []int{9, 1}, combat.ModeDisadvantage, 1},
		{"the mode changed: advantage read from the hold", []int{1, 13}, 1, []int{15, 13}, combat.ModeNormal, 0},
		{"the mode changed: disadvantage read from the hold", []int{1, 13}, 0, []int{15, 13}, combat.ModeNormal, 1},
	}
	for _, tc := range cases {
		if got := CountedAfter(tc.before, tc.counted, tc.faces, tc.mode); got != tc.want {
			t.Errorf("%s: CountedAfter = %d, want %d", tc.name, got, tc.want)
		}
	}
}

// Two different dice say which of them counted; two equal ones say nothing, and count as the current mode when it rolls two
// dice, else as the higher.
func TestHeldModeReadsTheModeFromTheKeptDice(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		faces   []int
		counted int
		now     combat.RollMode
		want    combat.RollMode
	}{
		"one die":                              {[]int{7}, 0, combat.ModeAdvantage, combat.ModeNormal},
		"no die":                               {nil, 0, combat.ModeDisadvantage, combat.ModeNormal},
		"the first is the higher and counted":  {[]int{15, 5}, 0, combat.ModeNormal, combat.ModeAdvantage},
		"the second is the higher and counted": {[]int{5, 15}, 1, combat.ModeDisadvantage, combat.ModeAdvantage},
		"the first is the lower and counted":   {[]int{5, 15}, 0, combat.ModeNormal, combat.ModeDisadvantage},
		"the second is the lower and counted":  {[]int{15, 5}, 1, combat.ModeAdvantage, combat.ModeDisadvantage},
		"equal dice, advantage now":            {[]int{1, 1}, 0, combat.ModeAdvantage, combat.ModeAdvantage},
		"equal dice, disadvantage now":         {[]int{1, 1}, 1, combat.ModeDisadvantage, combat.ModeDisadvantage},
		"equal dice, a single die now":         {[]int{1, 1}, 0, combat.ModeNormal, combat.ModeAdvantage},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := HeldMode(tc.faces, tc.counted, tc.now); got != tc.want {
				t.Errorf("HeldMode(%v, %d, %v) = %v, want %v", tc.faces, tc.counted, tc.now, got, tc.want)
			}
		})
	}
}
