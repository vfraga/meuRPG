package rules

import "slices"

// SRD 5.1, Bard, Ranger, Sorcerer and Warlock, "Spellcasting" (Pact Magic): at a level of the class one spell the
// character knows from it may be replaced by another of its list, of a level it has slots for.

// knownSpellSwap is that swap for the class at index idx of b (the sheet before), in the level that o describes, with
// bare the sheet at the new level. It is zero for a class that does not know its spells, at the class's first level of
// casting (there is nothing of the class to give up) and where there is nothing to take.
func (c *content) knownSpellSwap(b, bare Build, idx int, dBefore Derived, o LevelUpOffer) SwapGroup {
	if o.NewClass || spellcastingOf(dBefore, o.Class) == nil {
		return SwapGroup{}
	}
	cast, ok := c.castingFor(o.Class, c.subclasses[bare.Classes[idx].Subclass])
	if !ok || preparation(cast.effect) != PreparationKnown {
		return SwapGroup{}
	}
	patron := patronOf(bare, o.Class, c)
	g := SwapGroup{Group: SwapGroupKnownSpell, NamePT: "Magia conhecida"}
	g.Picks = c.keysNamed(c.spellsOfTheClass(b, idx, dBefore, o.SpellList, patron), nil)
	for _, k := range c.sortedSpellKeys() {
		s := c.spells[k]
		if s.Level >= 1 && s.Level <= o.MaxSpellLevel && !c.offList(k, o.SpellList, patron) && !slices.Contains(b.SpellsKnown, k) {
			g.Pool = append(g.Pool, NamedKey{Key: k, NamePT: c.namePT(k)})
		}
	}
	if len(g.Picks) == 0 || len(g.Pool) == 0 {
		return SwapGroup{}
	}
	return g
}

// spellsOfTheClass are the known spells of b that the class at index idx may give up. The sheet does not record which
// class knows a spell: with another class that keeps known spells or a spellbook they are the ones on the class's list
// or its patron's; with none, every one of them is the class's (a Bard's Magical Secrets too). Beside a class that keeps
// a spellbook, a spell on the sheet's prepared list stays out: it may be prepared from the book, which is the same list.
func (c *content) spellsOfTheClass(b Build, idx int, dBefore Derived, list, patron string) []string {
	shared := c.anotherClassKeepsSpells(b, idx, dBefore, PreparationKnown, PreparationSpellbook)
	book := c.anotherClassKeepsSpells(b, idx, dBefore, PreparationSpellbook)
	var out []string
	for _, k := range b.SpellsKnown {
		if book && slices.Contains(b.SpellsPrepared, k) {
			continue
		}
		if s := c.spells[k]; s != nil && s.Level >= 1 && (!shared || !c.offList(k, list, patron)) {
			out = append(out, k)
		}
	}
	return out
}

// anotherClassKeepsSpells says a class of b other than the one at index idx casts in one of these ways.
func (c *content) anotherClassKeepsSpells(b Build, idx int, d Derived, kinds ...string) bool {
	for i, cl := range b.Classes {
		if i == idx || spellcastingOf(d, cl.Class) == nil {
			continue
		}
		if cast, ok := c.castingFor(cl.Class, c.subclasses[cl.Subclass]); ok && slices.Contains(kinds, preparation(cast.effect)) {
			return true
		}
	}
	return false
}
