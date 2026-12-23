package rules

import (
	"slices"
	"testing"
)

func TestLoadCombatEffectsChecksPoolSpells(t *testing.T) {
	t.Parallel()
	conds := allConditionsJSON("")
	fixture := func() *content {
		c := combatEffectsFixture()
		c.spellEffects = map[string]spellEffectDef{"spell:bless": {base: SpellEffect{Kind: SpellKindHPPool, Condition: "condition:unconscious"}}}
		return c
	}
	good := fixture()
	if err := good.loadCombatEffects(fixtureFile(conds, `"spell:bless":{"applies":"pool","per_target":true,"ends_on_damage":true}`, `"effect:x":{"visibility":"public"}`)); err != nil {
		t.Fatalf("a good pool spell: %v", err)
	}
	if got := good.combatEffects.spells["spell:bless"].Conditions; !slices.Equal(got, []string{"condition:unconscious"}) {
		t.Errorf("the condition = %v, want the spell's", got)
	}
	for name, spells := range map[string]string{
		"pool on a spell with no pool": `"spell:vicious-mockery":{"applies":"pool"}`,
		"a condition stated twice":     `"spell:bless":{"applies":"pool","conditions":["condition:unconscious"]}`,
		"per_target with no pool":      `"spell:bless":{"per_target":true}`,
	} {
		if err := fixture().loadCombatEffects(fixtureFile(conds, spells, `"effect:x":{"visibility":"public"}`)); err == nil {
			t.Errorf("%s: the loader accepted it", name)
		}
	}
	for _, field := range []string{`"applies":"pool"`, `"per_target":true`, `"ends_on_damage":true`} {
		if err := fixture().loadCombatEffects(fixtureFile(conds, ``, `"effect:x":{`+field+`}`)); err == nil {
			t.Errorf("an effect that is no spell's with %s: the loader accepted it", field)
		}
	}
}
