package rules

import (
	"reflect"
	"slices"
	"testing"
)

const (
	ringKey      = "item:ring-of-protection"
	cloakKey     = "item:cloak-of-protection"
	bracersKey   = "item:bracers-of-defense"
	luckstoneKey = "item:stone-of-good-luck-luckstone"
	stoneKey     = "item:ioun-stone-of-protection"
)

// worn is the sheet of an unarmored level 1 wizard with the items attuned.
func worn(t *testing.T, mut func(*Build), keys ...string) Derived {
	t.Helper()
	b := standard("class:wizard", 1)
	for _, k := range keys {
		b.MagicItems = append(b.MagicItems, SheetMagicItem{Key: k, Attuned: true})
	}
	if mut != nil {
		mut(&b)
	}
	return Derive(b, loadForTest(t))
}

type numberLine struct {
	Target, Source string
	Value          int
	Counts         bool
	Reason         string
}

func numberLines(d Derived) []numberLine {
	var out []numberLine
	for _, m := range d.ItemModifiers {
		out = append(out, numberLine{m.Target, m.SourceKey, m.Value, m.Counts, m.ReasonPT})
	}
	return out
}

func counted(target, source string, value int) numberLine {
	return numberLine{target, source, value, true, ""}
}

func idle(target, source string, value int, reason string) numberLine {
	return numberLine{target, source, value, false, reason}
}

const (
	reasonAttune  = "Pede sintonização."
	reasonBracers = "Só vale sem armadura e sem escudo."
	reasonCopy    = "Outra cópia do item já conta."
)

func unattune(b *Build) {
	for i := range b.MagicItems {
		b.MagicItems[i].Attuned = false
	}
}

func TestMagicItemLines(t *testing.T) {
	t.Parallel()
	ringLines := []numberLine{counted("ac", ringKey, 1), counted("save.all", ringKey, 1)}
	cloakLines := []numberLine{counted("ac", cloakKey, 1), counted("save.all", cloakKey, 1)}
	for name, tt := range map[string]struct {
		keys []string
		mut  func(*Build)
		want []numberLine
		ac   int // armor class gained over the same sheet without the items
	}{
		"ring":    {[]string{ringKey}, nil, ringLines, 1},
		"cloak":   {[]string{cloakKey}, nil, cloakLines, 1},
		"bracers": {[]string{bracersKey}, nil, []numberLine{counted("ac", bracersKey, 2)}, 2},
		"bracers with armor": {
			[]string{bracersKey},
			func(b *Build) { b.Armor = "equipment:chain-mail" },
			[]numberLine{idle("ac", bracersKey, 2, reasonBracers)},
			0,
		},
		"bracers with a shield": {
			[]string{bracersKey},
			func(b *Build) { b.Shield = true },
			[]numberLine{idle("ac", bracersKey, 2, reasonBracers)},
			0,
		},
		"luckstone": {[]string{luckstoneKey}, nil, []numberLine{
			counted("save.all", luckstoneKey, 1), counted("initiative", luckstoneKey, 1), counted("skill.all", luckstoneKey, 1),
		}, 0},
		"ioun stone": {[]string{stoneKey}, nil, []numberLine{counted("ac", stoneKey, 1)}, 1},
		"unattuned": {
			[]string{ringKey},
			unattune,
			[]numberLine{idle("ac", ringKey, 1, reasonAttune), idle("save.all", ringKey, 1, reasonAttune)},
			0,
		},
		"unattuned bracers with armor": {
			[]string{bracersKey},
			func(b *Build) { unattune(b); b.Armor = "equipment:chain-mail" },
			[]numberLine{idle("ac", bracersKey, 2, reasonAttune)},
			0,
		},
		"two copies": {[]string{ringKey, ringKey}, nil, append(slices.Clone(ringLines),
			idle("ac", ringKey, 1, reasonCopy), idle("save.all", ringKey, 1, reasonCopy)), 1},
		"second copy attuned": {[]string{ringKey, ringKey}, func(b *Build) {
			if len(b.MagicItems) > 0 {
				b.MagicItems[0].Attuned = false
			}
		}, append([]numberLine{
			idle("ac", ringKey, 1, reasonAttune), idle("save.all", ringKey, 1, reasonAttune),
		}, ringLines...), 1},
		"cloak and ring stack": {[]string{cloakKey, ringKey}, nil, append(slices.Clone(cloakLines), ringLines...), 2},
		"family key":           {[]string{"item:ioun-stone"}, nil, nil, 0},
		"unknown key":          {[]string{"item:no-such-thing"}, nil, nil, 0},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			d := worn(t, tt.mut, tt.keys...)
			if got := numberLines(d); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("lines = %+v, want %+v", got, tt.want)
			}
			if got := d.ArmorClass - worn(t, tt.mut).ArmorClass; got != tt.ac {
				t.Errorf("AC gained %d, want %d", got, tt.ac)
			}
		})
	}
}

func TestMagicItemLinesComeBetweenGearAndFocus(t *testing.T) {
	t.Parallel()
	d := worn(t, func(b *Build) {
		b.Weapons = []string{sword}
		b.ItemBonuses = []ItemBonus{{Key: sword, Bonus: 1}}
	}, ringKey)
	var targets []string
	for _, m := range d.ItemModifiers {
		targets = append(targets, m.Target)
	}
	if want := []string{"attack:" + sword, "damage:" + sword, "ac", "save.all"}; !slices.Equal(targets, want) {
		t.Errorf("targets = %v, want %v", targets, want)
	}
	if len(d.ItemModifiers) < 3 || d.ItemModifiers[2].SourceNamePT != "Anel de proteção" {
		t.Errorf("lines = %+v, want the ring named", d.ItemModifiers)
	}
}

const (
	longbow  = "equipment:longbow"
	shortbow = "equipment:shortbow"
)

func hintsFrom(d Derived, source string) []string {
	var out []string
	for _, h := range d.Hints {
		if h.Source == source {
			out = append(out, h.Mode)
		}
	}
	slices.Sort(out)
	return out
}

func TestMagicItemNewRows(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		key   string
		ac    int
		flags []string
		hints []string
	}{
		"ioun protection": {stoneKey, 1, nil, nil},
		"ioun awareness":  {"item:ioun-stone-of-awareness", 0, []string{FlagNeverSurprised}, nil},
		"elvenkind cloak": {"item:cloak-of-elvenkind", 0, nil, []string{"advantage", "note"}},
		"mind shielding":  {"item:ring-of-mind-shielding", 0, nil, []string{"note"}},
		"free action":     {"item:ring-of-free-action", 0, []string{FlagIgnoreDifficultTerrain}, []string{"note"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			d := worn(t, nil, tt.key)
			if got := d.ArmorClass - worn(t, nil).ArmorClass; got != tt.ac {
				t.Errorf("AC gained %d, want %d", got, tt.ac)
			}
			if !slices.Equal(d.Flags, tt.flags) {
				t.Errorf("flags = %v, want %v", d.Flags, tt.flags)
			}
			if got := hintsFrom(d, tt.key); !slices.Equal(got, tt.hints) {
				t.Errorf("hints = %v, want %v", got, tt.hints)
			}
		})
	}
}

func TestMagicItemBracersOfArchery(t *testing.T) {
	t.Parallel()
	const crossbow = "equipment:crossbow-light"
	bows := func(b *Build) { b.Weapons = []string{longbow, shortbow, crossbow, sword} }
	plain, with := worn(t, bows), worn(t, bows, "item:bracers-of-archery")
	for _, key := range []string{longbow, shortbow} {
		p, q := weaponLine(t, plain, key), weaponLine(t, with, key)
		if p.Proficient || !q.Proficient {
			t.Errorf("%s: proficient %v (plain %v), want true (false)", key, q.Proficient, p.Proficient)
		}
		if got := q.AttackBonus - p.AttackBonus; got != with.ProficiencyBonus {
			t.Errorf("%s: attack differs by %d, want %d", key, got, with.ProficiencyBonus)
		}
		if got := q.DamageDice.Bonus - p.DamageDice.Bonus; got != 2 {
			t.Errorf("%s: damage %q (plain %q), want +2", key, q.Damage, p.Damage)
		}
	}
	// No other weapon changes: not another ranged one, not a melee one.
	for _, key := range []string{crossbow, sword} {
		p, q := weaponLine(t, plain, key), weaponLine(t, with, key)
		if p.Proficient != q.Proficient || p.AttackBonus != q.AttackBonus || p.Damage != q.Damage {
			t.Errorf("%s: proficient %v, attack %d, damage %q with the bracers, want %v, %d, %q", key,
				q.Proficient, q.AttackBonus, q.Damage, p.Proficient, p.AttackBonus, p.Damage)
		}
	}
}

// The SRD asks attunement of both Ioun stones and of the Ring of Mind Shielding: unattuned they give nothing.
func TestMagicItemNewRowsAskAttunement(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	for _, key := range []string{stoneKey, "item:ioun-stone-of-awareness", "item:ring-of-mind-shielding"} {
		if m, _ := c.MagicItem(key); !m.Attunement {
			t.Errorf("%s: attunement not asked", key)
		}
		d := worn(t, unattune, key)
		var want []numberLine
		if key == stoneKey {
			want = []numberLine{idle("ac", stoneKey, 1, reasonAttune)}
		}
		if got := numberLines(d); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: lines = %+v, want %+v", key, got, want)
		}
		if len(d.Flags) != 0 || len(hintsFrom(d, key)) != 0 || d.ArmorClass != worn(t, nil).ArmorClass {
			t.Errorf("%s: flags %v, hints %v, AC %d, want nothing", key, d.Flags, hintsFrom(d, key), d.ArmorClass)
		}
	}
}

// The Bracers of Archery have a line for the damage of each bow of the sheet, with the reasons of every other line.
func TestMagicItemLinesOfTheBracersOfArchery(t *testing.T) {
	t.Parallel()
	const bracers = "item:bracers-of-archery"
	bows := func(b *Build) { b.Weapons = []string{longbow, sword, shortbow, longbow} }
	for name, tt := range map[string]struct {
		keys []string
		mut  func(*Build)
		want []numberLine
	}{
		"both bows": {[]string{bracers}, bows, []numberLine{counted("damage:"+longbow, bracers, 2), counted("damage:"+shortbow, bracers, 2)}},
		"no bow":    {[]string{bracers}, func(b *Build) { b.Weapons = []string{sword} }, nil},
		"unattuned": {[]string{bracers}, func(b *Build) { bows(b); unattune(b) }, []numberLine{
			idle("damage:"+longbow, bracers, 2, reasonAttune), idle("damage:"+shortbow, bracers, 2, reasonAttune),
		}},
		"two copies": {[]string{bracers, bracers}, func(b *Build) { b.Weapons = []string{longbow} }, []numberLine{
			counted("damage:"+longbow, bracers, 2), idle("damage:"+longbow, bracers, 2, reasonCopy),
		}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := numberLines(worn(t, tt.mut, tt.keys...)); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("lines = %+v, want %+v", got, tt.want)
			}
		})
	}
}
