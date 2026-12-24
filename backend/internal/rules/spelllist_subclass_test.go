package rules

import (
	"slices"
	"testing"
)

// expandedCleric is a cleric subclass whose spells join the cleric's list (Spell Subclasses, #1125).
func expandedCleric(slug, name string, spells ...string) TableSubclass {
	s := TableSubclass{
		Key: "subclass:" + slug + tableSuffix, NamePT: name, Class: "class:cleric", DescPT: []string{"Texto."},
		Levels:         []TableSubclassLevel{{Level: 1, Features: []TableFeature{{Key: "feature:traco-" + slug + tableSuffix, NamePT: "Traço de " + name, DescPT: []string{"Texto."}}}}},
		SpellsExpanded: true,
	}
	for _, sp := range spells {
		s.AlwaysPrepared = append(s.AlwaysPrepared, TableAlwaysPrepared{ClassLevel: 1, Spell: sp})
	}
	return s
}

func TestListSpellsOfTheCharactersExpandedList(t *testing.T) {
	t.Parallel()
	mine := expandedCleric("forja-fria", "Domínio da Forja Fria", "spell:burning-hands", "spell:fireball")
	other := expandedCleric("muralha", "Muralha", "spell:shield")
	c := withOverlay(t, Overlay{Subclasses: []TableSubclass{mine, other}})
	b := clericBuild(3)
	b.Classes[0].Subclass = mine.Key
	b.Classes = append(b.Classes, ClassLevel{Class: "class:wizard", Level: 1})
	lists := c.LearnableLists(b)
	for _, f := range []SpellFilter{{Learnable: lists}, {Class: "class:cleric", Learnable: lists}} {
		keys := spellKeys(c.ListSpells(f))
		if !slices.Contains(keys, "spell:burning-hands") {
			t.Errorf("class %q: no spell of the character's expanded list", f.Class)
		}
		if slices.Contains(keys, "spell:fireball") {
			t.Errorf("class %q: a circle the cleric does not cast", f.Class)
		}
	}
	// The other class's list takes nothing from the cleric's subclass, and another subclass adds nothing.
	wizard := spellKeys(c.ListSpells(SpellFilter{Class: "class:wizard", Learnable: lists}))
	cleric := spellKeys(c.ListSpells(SpellFilter{Class: "class:cleric", Learnable: lists}))
	if slices.Contains(cleric, "spell:shield") || !slices.Contains(wizard, "spell:shield") {
		t.Error("the wizard's shield is on the cleric's list")
	}
	// With no character the class's list is its own.
	if keys := spellKeys(c.ListSpells(SpellFilter{Class: "class:cleric"})); slices.Contains(keys, "spell:burning-hands") {
		t.Error("the cleric's list has a subclass's spell")
	}
	hidden := func(key string) bool { return key == "spell:burning-hands" }
	if keys := spellKeys(c.ListSpells(SpellFilter{Learnable: lists, Class: "class:cleric", Hidden: hidden})); slices.Contains(keys, "spell:burning-hands") {
		t.Error("a hidden spell came with the expanded list")
	}
}
