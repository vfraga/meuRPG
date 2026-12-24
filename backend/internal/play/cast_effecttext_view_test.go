package play

import (
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// Who reads the line of what a spell did to a target (RN-20): the master, the caster's player and the target's
// player. It needs no database.
func TestEffectTextIsReadByTheMasterTheCasterAndTheTarget(t *testing.T) {
	t.Parallel()
	content, err := rules.LoadSRD()
	if err != nil {
		t.Fatalf("LoadSRD() error = %v", err)
	}
	casterUser, targetUser := "ana", "caio"
	caster := playdb.Combatant{ID: "caster", Kind: kindPlayer, UserID: &casterUser}
	target := playdb.Combatant{ID: "target", Label: "Toren", Kind: kindPlayer, UserID: &targetUser}
	ev := actionEvent{Key: "spell:barkskin", Slot: &slotRef{Level: 2}}
	const line = "CA mínima 16 por até 1 hora."
	applied := castHit{Target: "target", Lasting: lastingApplied}
	for name, tc := range map[string]struct {
		v    combatViewer
		h    castHit
		want string
	}{
		"the master":              {combatViewer{master: true}, applied, line},
		"the caster's player":     {combatViewer{userID: "ana"}, applied, line},
		"the target's player":     {combatViewer{userID: "caio"}, applied, line},
		"a third player":          {combatViewer{userID: "bia"}, applied, ""},
		"a target with no effect": {combatViewer{master: true}, castHit{Target: "target", Lasting: lastingNoEffect}, ""},
		"a hit nothing applied":   {combatViewer{master: true}, castHit{Target: "target"}, ""},
	} {
		if got := targetResultProto(content, ev, tc.h, tc.v, caster, target).GetEffectTextPt(); got != tc.want {
			t.Errorf("%s reads %q, want %q", name, got, tc.want)
		}
	}
}

// A retry after the target left the combat has nobody to name.
func TestEffectTextOfATargetThatLeftTheCombatIsEmpty(t *testing.T) {
	t.Parallel()
	content, err := rules.LoadSRD()
	if err != nil {
		t.Fatalf("LoadSRD() error = %v", err)
	}
	ev := actionEvent{Key: veilKey, Slot: &slotRef{Level: 2}}
	hit := castHit{Target: "gone", Lasting: lastingApplied}
	if got := targetResultProto(content, ev, hit, combatViewer{master: true}, playdb.Combatant{ID: "caster"}, playdb.Combatant{}).GetEffectTextPt(); got != "" {
		t.Errorf("the line of a target that left = %q, want none", got)
	}
}

// A cast stored before the line existed put no effect on its target, so its result has no line.
func TestEffectTextOfAnOlderOutsideCastIsEmpty(t *testing.T) {
	t.Parallel()
	content, err := rules.LoadSRD()
	if err != nil {
		t.Fatalf("LoadSRD() error = %v", err)
	}
	l := castLens{master: true, content: content, name: content.NamePT, chars: map[string]link.Character{"toren": {ID: "toren", Name: "Toren", Player: true}}}
	for stored, want := range map[string]string{
		`[{"id":"toren","effect":"narrated"}]`:             "",
		`[{"id":"toren","effect":"narrated","said":true}]`: "CA mínima 16 por até 1 hora.",
	} {
		got := l.view(playdb.SpellCast{SpellKey: barkKey, Targets: []byte(stored)}).GetTargets()
		if len(got) != 1 || got[0].GetEffectTextPt() != want {
			t.Errorf("the cast stored as %s reads %v, want the line %q", stored, got, want)
		}
	}
}
