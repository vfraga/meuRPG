package advantage

import (
	"slices"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
)

// The list a player reads always gives the mode they read; it holds what they know to be true, then the fewest "Outra
// fonte" lines, and leaves out a line only when no line added can make the two agree.
func TestAgreeingList(t *testing.T) {
	t.Parallel()
	const none, adv, dis = combat.ModeNormal, combat.ModeAdvantage, combat.ModeDisadvantage
	invisibleAttacker := combat.Source{Kind: combat.SourceInvisibleAttacker, Effect: adv}
	invisibleTarget := combat.Source{Kind: combat.SourceInvisibleTarget, Effect: dis}
	blur := combat.Source{Kind: combat.SourceTargetEffect, Effect: dis, Condition: "spell:blur"}
	restrained := combat.Source{Kind: combat.SourceRestrainedTarget, Effect: adv}
	poisoned := combat.Source{Kind: combat.SourcePoisonedAttacker, Effect: dis}
	dodge := combat.Source{Kind: combat.SourceDodgingTarget, Effect: dis}
	for name, tc := range map[string]struct {
		expected, known, lines []combat.Source
		other                  combat.RollMode
	}{
		"nothing differs":                          {[]combat.Source{restrained}, []combat.Source{restrained}, []combat.Source{restrained}, none},
		"attacker perceived":                       {[]combat.Source{invisibleAttacker}, nil, []combat.Source{invisibleAttacker}, dis},
		"attacker perceived, another advantage":    {[]combat.Source{invisibleAttacker, restrained}, []combat.Source{restrained}, []combat.Source{invisibleAttacker, restrained}, none},
		"attacker perceived, poisoned":             {[]combat.Source{invisibleAttacker, poisoned}, []combat.Source{poisoned}, []combat.Source{poisoned}, none},
		"invisible target perceived by the reader": {[]combat.Source{invisibleTarget}, nil, []combat.Source{invisibleTarget}, adv},
		"invisible target perceived, restrained":   {[]combat.Source{restrained, invisibleTarget}, []combat.Source{restrained}, []combat.Source{restrained}, none},
		"attacker spared from Blur":                {[]combat.Source{blur}, nil, []combat.Source{blur}, adv},
		"attacker spared from Blur, restrained":    {[]combat.Source{restrained, blur}, []combat.Source{restrained}, []combat.Source{restrained}, none},
		"a line the reader did not expect":         {nil, []combat.Source{dodge}, nil, dis},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			lines, other := AgreeingList(tc.expected, tc.known)
			if !slices.Equal(lines, tc.lines) || other != tc.other {
				t.Errorf("AgreeingList() = %v, %v; want %v, %v", lines, other, tc.lines, tc.other)
			}
			all := append(slices.Clone(lines), combat.Source{Effect: other})
			if got, want := combat.Resolve(all), combat.Resolve(tc.known); got != want {
				t.Errorf("the list gives %v, the mode is %v", got, want)
			}
		})
	}
}

func TestReaderListKeepsTheSenseNoteForTheMaster(t *testing.T) {
	t.Parallel()
	expected := []combat.Source{{Kind: combat.SourceTargetEffect, Effect: combat.ModeDisadvantage, Condition: "spell:blur"}}
	ctx := TextContext{Names: func(string) string { return "Nublar" }}
	master := ReaderList(expected, nil, true, ctx, nil)
	if len(master) != 1 || master[0].GetKind() != playv1.AdvantageSourceKind_ADVANTAGE_SOURCE_KIND_PERCEIVES_INVISIBLE {
		t.Errorf("the master reads %v, want the sense note alone", master)
	}
	player := ReaderList(expected, nil, false, ctx, nil)
	if len(player) != 2 || player[1].GetKind() != playv1.AdvantageSourceKind_ADVANTAGE_SOURCE_KIND_OTHER_SOURCE || player[1].GetTextPt() != "Outra fonte: vantagem" {
		t.Errorf("the player reads %v, want the blur and one other source", player)
	}
}

// A circumstance the player may not read is nothing they know to be true: hidden and false, it is no line; hidden and
// holding, it is one "Outra fonte" (RN-10).
func TestReaderListLeavesOutAHiddenSourceThatDoesNotHold(t *testing.T) {
	t.Parallel()
	blur := combat.Source{Kind: combat.SourceTargetEffect, Effect: combat.ModeDisadvantage, Condition: "spell:blur"}
	veil := combat.Source{Kind: combat.SourceInvisibleTarget, Effect: combat.ModeDisadvantage, Condition: "condition:invisible"}
	restrained := combat.Source{Kind: combat.SourceRestrainedTarget, Effect: combat.ModeAdvantage, Condition: "condition:restrained"}
	const otherDis = "Outra fonte: desvantagem"
	for name, tc := range map[string]struct {
		expected, known []combat.Source
		want            []string
	}{
		"hidden blur a sense beats":              {[]combat.Source{blur}, nil, nil},
		"hidden invisibility a sense beats":      {[]combat.Source{veil}, nil, nil},
		"hidden invisibility beaten, restrained": {[]combat.Source{veil, restrained}, []combat.Source{restrained}, []string{"restrained"}},
		"hidden blur that holds":                 {[]combat.Source{blur}, []combat.Source{blur}, []string{otherDis}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			hide := func(s combat.Source) bool {
				t.Helper()
				return s != restrained
			}
			ctx := TextContext{Names: func(k string) string {
				t.Helper()
				return k
			}}
			var got []string
			for _, s := range ReaderList(tc.expected, tc.known, false, ctx, hide) {
				if s.GetKind() == playv1.AdvantageSourceKind_ADVANTAGE_SOURCE_KIND_RESTRAINED_TARGET {
					got = append(got, "restrained")
					continue
				}
				got = append(got, s.GetTextPt())
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("ReaderList() = %v, want %v", got, tc.want)
			}
		})
	}
}
