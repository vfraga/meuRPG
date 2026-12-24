package rules

import (
	"slices"
	"strings"
)

// The spell list of the players' "Magias" page (MR-045): the SRD's spells and the
// table's together, found by name and filtered by class, circle and school. It is
// pure, so the filters have tests of their own; the characters module only adds
// who may see what.

// SpellFilter is what ListSpells filters by. Every field is optional and they add
// up: a spell passes all of them.
type SpellFilter struct {
	// Query is part of the Portuguese or English name, ignoring case and accents.
	Query string
	// Class is a class key (its list: the spells that name it, or the list it
	// reuses) or the key of a third caster's subclass (the list it casts from).
	Class string
	// Levels are the circles to list (0 is a cantrip); empty for all.
	Levels []int
	// Schools are school keys; empty for all.
	Schools []string
	// Learnable, when not nil, keeps the spells one of these lists has, up to the
	// highest circle of that list: what a character can learn.
	Learnable []SpellAccess
	// Hidden says whether an entry is left out (the table's archived spells for a
	// player; the switches of "Opções para os jogadores" later). Nil leaves none.
	Hidden func(key string) bool
}

// SpellAccess is a spell list a character reads and the highest circle it casts
// from it (0 when only cantrips).
type SpellAccess struct {
	// List is the class key whose list it is.
	List     string
	MaxLevel int
	// Class is the class of the sheet that reads the list (a third caster's is the Fighter or the Rogue), and Expanded
	// its subclass when the subclass's spells join that list (Spell Subclasses), "" otherwise.
	Class, Expanded string
}

// LearnableLists are the spell lists the character reads, one for each casting class of the sheet, each with the
// highest circle that class casts and the subclass that adds spells to it. It is empty, not nil, for a character
// that casts nothing: nil would mean any spell (SpellFilter.Learnable).
func (c *Content) LearnableLists(b Build) []SpellAccess {
	out := []SpellAccess{}
	for _, sc := range derive(b, c.c).Spellcasting {
		a := SpellAccess{List: sc.SpellList, MaxLevel: sc.MaxSpellLevel, Class: sc.Class}
		if a.List == "" {
			a.List = sc.Class
		}
		for _, cl := range b.Classes {
			if s := c.c.subclasses[cl.Subclass]; cl.Class == sc.Class && s != nil && s.ExpandedList && s.Class == cl.Class {
				a.Expanded = s.Key
			}
		}
		out = append(out, a)
	}
	return out
}

// SpellListOf is the class whose spell list the key names: the class itself, or
// the class a third caster's subclass casts from. It is false for a key that has no
// list (a class that never casts and reuses none, a subclass that does not cast, a
// key that is not a class).
func (c *Content) SpellListOf(key string) (string, bool) {
	if s, ok := c.c.subCasting[key]; ok {
		return s.list, s.list != ""
	}
	if _, ok := c.c.classes[key]; !ok {
		return "", false
	}
	// A class has a list when it casts (its own) or reuses one (a table class).
	if _, casts := c.c.casting[key]; casts || c.c.listFrom[key] != "" {
		return key, true
	}
	return "", false
}

// ClassCouldCast says a class of the sheet could cast the spell: it is on that class's spell list, or on its
// subclass's, at a level the class reaches alone.
func (c *Content) ClassCouldCast(d Derived, key string) bool {
	sp := c.c.spells[key]
	return sp != nil && slices.ContainsFunc(d.Spellcasting, func(sc Spellcasting) bool {
		return sp.Level <= sc.MaxSpellLevel && (c.c.onList(sp, sc.SpellList) || slices.ContainsFunc(d.Classes, func(dc DerivedClass) bool {
			return dc.ClassKey == sc.Class && slices.ContainsFunc(sp.Subclasses, func(sub string) bool { return c.c.namePT(sub) == dc.SubclassNamePT })
		}))
	})
}

// ListSpells lists the catalog's spells that pass the filter, sorted by
// Portuguese name (as Catalog().Spells is). The entries are shared: do not modify
// them. The expanded list of a subclass in Learnable counts as part of its class's
// list, in the class filter too.
func (c *Content) ListSpells(f SpellFilter) []SpellEntry {
	query := foldPT(strings.TrimSpace(f.Query))
	list := ""
	if f.Class != "" {
		l, ok := c.SpellListOf(f.Class)
		if !ok {
			return nil
		}
		list = l
	}
	var out []SpellEntry
	for _, e := range c.c.catalog.Spells {
		if c.spellPasses(f, e, query, list) {
			out = append(out, e)
		}
	}
	return out
}

// spellPasses says whether a spell passes every field of the filter; query
// is the folded query, and list the class list ("" for any).
func (c *Content) spellPasses(f SpellFilter, e SpellEntry, query, list string) bool {
	switch {
	case f.Hidden != nil && f.Hidden(e.Key):
		return false
	case !named(e, query):
		return false
	case list != "" && !slices.Contains(e.Classes, list) && !c.expandedInClass(f, e):
		return false
	case len(f.Levels) > 0 && !slices.Contains(f.Levels, e.Level):
		return false
	case len(f.Schools) > 0 && !slices.Contains(f.Schools, e.School):
		return false
	}
	return f.Learnable == nil || slices.ContainsFunc(f.Learnable, func(a SpellAccess) bool {
		return e.Level <= a.MaxLevel && (slices.Contains(e.Classes, a.List) || c.expands(a, e.Key))
	})
}

// named says the folded query is part of the spell's Portuguese or English name ("" is part of any).
func named(e SpellEntry, query string) bool {
	return strings.Contains(foldPT(e.NamePT), query) || strings.Contains(foldPT(e.Name), query)
}

// expandedInClass says the character's subclass adds the spell to the list the class filter names: a class's key, or a
// third caster's subclass's.
func (c *Content) expandedInClass(f SpellFilter, e SpellEntry) bool {
	return slices.ContainsFunc(f.Learnable, func(a SpellAccess) bool {
		return (a.Class == f.Class || a.Expanded == f.Class) && e.Level <= a.MaxLevel && c.expands(a, e.Key)
	})
}

// expands says the access's subclass adds the spell to its class's list.
func (c *Content) expands(a SpellAccess, spell string) bool {
	sp := c.c.spells[spell]
	return a.Expanded != "" && sp != nil && slices.Contains(sp.Subclasses, a.Expanded)
}
