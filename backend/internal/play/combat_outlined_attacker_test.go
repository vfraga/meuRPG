package play

import (
	"slices"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// Faerie Fire on the attacker (SRD 5.1: the outlined creature "can't benefit from being invisible"), read on the attack the
// outlined creature rolls itself (#1402): its invisibility gives no advantage, and a target that took the Dodge sees it.
func TestAnOutlinedInvisibleAttackerRollsAsOneThatIsSeen(t *testing.T) {
	t.Parallel()
	invisible := playv1.AdvantageSourceKind_ADVANTAGE_SOURCE_KIND_INVISIBLE_ATTACKER
	dodging := playv1.AdvantageSourceKind_ADVANTAGE_SOURCE_KIND_DODGING_TARGET
	for _, tc := range []struct {
		name             string
		outlined, dodged bool
		want             []playv1.AdvantageSourceKind
	}{
		{name: "invisible", want: []playv1.AdvantageSourceKind{invisible}},
		{name: "outlined", outlined: true},
		{name: "invisible against a dodge", dodged: true, want: []playv1.AdvantageSourceKind{invisible}},
		{name: "outlined against a dodge", outlined: true, dodged: true, want: []playv1.AdvantageSourceKind{dodging}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			runOutlinedAttacker(t, tc.outlined, tc.dodged, tc.want)
		})
	}
}

// runOutlinedAttacker has the invisible Toren attack the goblin and compares the sources the roll lists.
func runOutlinedAttacker(t *testing.T, outlined, dodged bool, want []playv1.AdvantageSourceKind) {
	t.Helper()
	a := newCasters(t)
	e := a.closeFight(t)
	a.setConditions(t, e, "Toren", "condition:invisible")
	if outlined {
		a.mustAddEffect(t, e, "spell:faerie-fire", []string{"Toren"}, a.rounds(t, 10, "Pensantus"))
	}
	if dodged {
		a.passTo(t, e, "Goblin")
		if _, err := a.action(t, a.master, e, "Goblin", actionDodge); err != nil {
			t.Fatalf("TakeAction(Dodge) error = %v", err)
		}
		a.passTo(t, e, "Toren")
	}
	res := a.mustAttack(t, a.caio, e, "Toren", battleaxe, "Goblin", inAppRoll)
	var got []playv1.AdvantageSourceKind
	for _, s := range res.GetRoll().GetSources() {
		got = append(got, s.GetKind())
	}
	if !slices.Equal(got, want) {
		t.Errorf("the sources of the roll = %v, want %v", got, want)
	}
}
