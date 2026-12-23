package rules

import (
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/rules/srd51"
)

func TestTheCharmSpellsRows(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	person, ok := c.CombatSpellEffect("spell:charm-person")
	if !ok || !person.FightAdvantage || person.TargetType != TargetTypeHumanoid || person.MaxIntelligence != 0 {
		t.Errorf("Charm Person = %+v, %v", person, ok)
	}
	friend, ok := c.CombatSpellEffect("spell:animal-friendship")
	if !ok || friend.FightAdvantage || friend.TargetType != TargetTypeBeast || friend.MaxIntelligence != 3 {
		t.Errorf("Animal Friendship = %+v, %v", friend, ok)
	}
	wantCharm(t, person, friend)
	laughter, _ := c.CombatSpellEffect("spell:hideous-laughter")
	if laughter.EndSave == nil || !laughter.EndSave.DamageAdvantage {
		t.Errorf("Hideous Laughter's save = %+v, want the damage's advantage", laughter.EndSave)
	}
}

// wantCharm checks what both charms share.
func wantCharm(t *testing.T, defs ...*EffectDef) {
	t.Helper()
	for _, d := range defs {
		if d.EndsOnDamage != EndsOnCasterSideDamage || !d.PerTarget || d.Duration == nil || d.Duration.Kind != EffectDurationUntilDismissed {
			t.Errorf("%s = %+v, want an effect for each creature that ends by harm from the caster's side and no round", d.Key, d)
		}
	}
}

func TestTheNewEffectFieldsAreChecked(t *testing.T) {
	t.Parallel()
	c := &content{named: map[string]*srd51.Named{}}
	all := &combatEffects{conditions: map[string]ConditionInfo{}, spells: map[string]*EffectDef{}, effects: map[string]*EffectDef{}}
	for name, tc := range map[string]struct {
		mutate func(*EffectDef)
		bad    bool
	}{
		"a charm":                             {func(*EffectDef) {}, false},
		"an unknown end by damage":            {func(d *EffectDef) { d.EndsOnDamage = "yes" }, true},
		"an unknown target type":              {func(d *EffectDef) { d.TargetType = "undead" }, true},
		"a negative Intelligence":             {func(d *EffectDef) { d.MaxIntelligence = -1 }, true},
		"an Intelligence above 30":            {func(d *EffectDef) { d.MaxIntelligence = 31 }, true},
		"the fight's advantage with no save":  {func(d *EffectDef) { d.Applies = "all" }, true},
		"the damage's advantage with no save": {func(d *EffectDef) { d.EndSave = &EffectSave{Ability: "wis", DamageAdvantage: true} }, true},
		"an effect of a feature":              {func(d *EffectDef) { d.Kind = "feature" }, true},
	} {
		d := &EffectDef{Key: "spell:x", Kind: "spell", Applies: "failed_save", TargetType: TargetTypeBeast, MaxIntelligence: 3, FightAdvantage: true, EndsOnDamage: EndsOnCasterSideDamage}
		tc.mutate(d)
		if err := c.checkEffectDef("f.json", d, all); (err != nil) != tc.bad {
			t.Errorf("%s: %v, want a refusal %v", name, err, tc.bad)
		}
	}
}

func TestOnlyALongSpellSkipsItsClock(t *testing.T) {
	t.Parallel()
	open := &EffectDuration{Kind: EffectDurationUntilDismissed}
	for _, tc := range []struct {
		duration string
		ok       bool
	}{{"1 hour", true}, {"24 hours", true}, {"10 minutes", false}, {"1 minute", false}} {
		if err := checkRiderDuration(&srd51.Spell{Duration: tc.duration}, open); (err == nil) != tc.ok {
			t.Errorf("%s: %v, want ok %v", tc.duration, err, tc.ok)
		}
	}
}
