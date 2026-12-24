package play

import (
	"slices"
	"strings"
	"testing"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// Who reads the floor (RN-20): the master and the bearer's player the number, the others the name
// of the spell alone.

// withoutLabels is the combatant as u reads it, without the effect labels.
func (a *armed) withoutLabels(t *testing.T, u *user, label string) *playv1.Combatant {
	t.Helper()
	c := proto.Clone(byLabel(t, a.get(t, u), label)).(*playv1.Combatant)
	c.EffectLabels = nil
	return c
}

// wantOnlyTheLabel checks u reads the spell's name on the combatant and no number of it: with
// before, the rest of the combatant is what it was before the cast, field by field.
func (a *armed) wantOnlyTheLabel(t *testing.T, u *user, who, label string, before *playv1.Combatant) {
	t.Helper()
	e := a.get(t, u)
	c := byLabel(t, e, label)
	if !slices.ContainsFunc(c.GetEffectLabels(), func(l *playv1.EffectLabel) bool { return l.GetTextPt() == barkLabel }) {
		t.Errorf("%s reads the labels %v on %s, want %q", who, c.GetEffectLabels(), label, barkLabel)
	}
	if c.GetArmorClassMin() != 0 || c.ArmorClass != nil || c.GetArmorClassBonus() != 0 {
		t.Errorf("%s reads armor_class_min %d, armor_class %v, bonus %d on %s; want none", who, c.GetArmorClassMin(), c.ArmorClass, c.GetArmorClassBonus(), label)
	}
	if before != nil {
		if got := a.withoutLabels(t, u, label); !proto.Equal(got, before) {
			t.Errorf("%s reads more than the label after the cast:\n%v\nbefore:\n%v", who, got, before)
		}
	}
	for what, m := range map[string]proto.Message{"the combat": e, "the log": a.log(t, u, e)} {
		raw, err := protojson.Marshal(m)
		if err != nil {
			t.Fatalf("Marshal() error = %v", err)
		}
		if strings.Contains(string(raw), "CA mínima") || strings.Contains(string(raw), "armorClassMin") {
			t.Errorf("%s reads the floor in %s: %s", who, what, raw)
		}
	}
}

func TestOnlyTheMasterAndTheBearersPlayerReadTheFloor(t *testing.T) {
	t.Parallel()
	a := newBarkers(t)
	e := a.passTo(t, a.castersFight(t, 1), "Brisa")
	seen := a.withoutLabels(t, a.ana, "Toren")
	a.barkskin(t, e, "Toren")
	wantBarkCard(t, a.mustBark(t, "Toren"))
	mine := cardOf(t, byLabel(t, a.get(t, a.caio), "Toren"), barkKey)
	if mine == nil {
		t.Fatal("Toren's player reads no card of the spell")
	}
	wantBarkCard(t, mine)
	a.wantFloorOn(t, a.master, "the master", "Toren", barkFloor)
	a.wantFloorOn(t, a.caio, "Toren's player", "Toren", barkFloor)
	a.wantOnlyTheLabel(t, a.ana, "Pensantus's player", "Toren", seen)
	a.wantOnlyTheLabel(t, a.bia, "the caster's player", "Toren", nil)
	for _, v := range a.ana.liveSession(t, a.campaignID).GetVitals() {
		if v.GetArmorClassMin() != 0 {
			t.Errorf("another player reads armor_class_min %d in the vitals of %s", v.GetArmorClassMin(), v.GetCharacterId())
		}
	}
}
