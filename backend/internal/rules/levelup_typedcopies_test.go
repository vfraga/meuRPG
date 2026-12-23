package rules

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

// TestLevelUpRefusedWhileTypedCopiesPutTheClassOverItsNumber is row d (its own test): a tiefling warlock 5 -> 6 who
// typed Hellish Rebuke and Darkness beside six known spells is over its number of spells known, and the level-up to 6
// changes the number the issue names, so checkNewIssues sees a new issue; it levels up once the two copies are removed.
// Its typed Thaumaturgy raises the same off-list issue before and after, so it refuses nothing.
func TestLevelUpRefusedWhileTypedCopiesPutTheClassOverItsNumber(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	l0, l1, l2, l3 := spellsAt(c, "class:warlock", 0), spellsAt(c, "class:warlock", 1), spellsAt(c, "class:warlock", 2), spellsAt(c, "class:warlock", 3)
	typed := func(k string) bool { return k == "spell:darkness" || k == "spell:hellish-rebuke" }
	l1, l2, l3 = slices.DeleteFunc(l1, typed), slices.DeleteFunc(l2, typed), slices.DeleteFunc(l3, typed)
	own := cat(take(l1, 0, 2), take(l2, 0, 2), take(l3, 0, 2))
	before := spellBuild{
		race: "race:tiefling", classes: one("class:warlock", "subclass:fiend", 5), cantrips: cat(take(l0, 0, 2), []string{"spell:thaumaturgy"}),
		known: cat(own, []string{"spell:hellish-rebuke", "spell:darkness"}),
		picks: []string{"feature:pact-of-the-chain", "feature:eldritch-invocation-armor-of-shadows", "feature:eldritch-invocation-devils-sight", "feature:eldritch-invocation-beast-speech"},
	}.build()
	ch := LevelUpChoices{Class: "class:warlock", Spells: []string{l3[2]}, HitPoints: LevelUpHitPoints{Average: true}}

	err := CheckLevelUp(before, mustApply(t, c, before, ch), c)
	wantRefusal(t, err, LevelUpReasonSheetIssue, "full.known_spell_keys")
	if le, ok := errors.AsType[*LevelUpError](err); ok && le.Code != IssueSpellCount {
		t.Errorf("refusal = %s (%s), want the known count (%s)", le.Code, le.Message, IssueSpellCount)
	} else if ok && !strings.Contains(le.Message, "magias conhecidas") {
		t.Errorf("refusal message = %q, want the known count", le.Message)
	}

	before.SpellsKnown = own
	after := mustApply(t, c, before, ch)
	if err := CheckLevelUp(before, after, c); err != nil {
		t.Errorf("CheckLevelUp() after removing the typed copies = %v, want nil", err)
	}
	if left := countOrLevelIssues(after, c); len(left) != 0 {
		t.Errorf("the leveled sheet without the copies has %v, want none", left)
	}
}

// typedCopyRow is one sheet with a typed copy and the level-up it asks for: want is the field the level-up is
// refused at ("" when it passes with the copy still there), and fixed is the sheet with the copy removed.
type typedCopyRow struct {
	name   string
	before Build
	ch     LevelUpChoices
	want   string
	// msg is a part of the refusal's message: the issue that changed, so the row pins its cause.
	msg   string
	fixed func(b *Build)
	// over is the issue the sheet already has before the level-up, at overField ("" when there is none).
	overField, over string
	// keeps is a typed copy that the level-up leaves in the prepared spells.
	keeps string
}

// countOrLevelIssues are the spell_count and spell_level issues the sheet of a build raises.
func countOrLevelIssues(b Build, c *Content) []string {
	var out []string
	for _, i := range Derive(b, c).Issues {
		if i.Code == IssueSpellCount || i.Code == IssueSpellLevel {
			out = append(out, i.Field+" "+i.Code+": "+i.Message)
		}
	}
	return out
}

// TestATypedCopyRefusesALevelUpThatChangesOrBringsItsIssueAndPassesOneThatClearsIt: the level-up of a stored sheet is refused
// when a typed copy raises an issue that the level changes or that it makes appear, and that still stands after it
// (a cantrip count, a spell level, a first-time spells-known count, a first wizard level, a prepared count that
// moves from 9 over 7 to 9 over 8), and it passes once the copy is removed. Only two cases pass with the copy still there:
// row a, and row g after one of its two prepared copies is removed (its typed Hellish Rebuke stays and cleric 6 passes). In both the
// level clears the count: it brings the sheet within its prepared number.
func TestATypedCopyRefusesALevelUpThatChangesOrBringsItsIssueAndPassesOneThatClearsIt(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	cc, cw, cw2 := spellsAt(c, "class:cleric", 0), spellsAt(c, "class:cleric", 1), spellsAt(c, "class:cleric", 2)
	l0, l1, l2 := spellsAt(c, "class:warlock", 0), spellsAt(c, "class:warlock", 1), spellsAt(c, "class:warlock", 2)
	typed := func(k string) bool {
		return k == "spell:darkness" || k == "spell:hellish-rebuke" || k == "spell:thaumaturgy"
	}
	l0, l1, l2 = slices.DeleteFunc(l0, typed), slices.DeleteFunc(l1, typed), slices.DeleteFunc(l2, typed)
	cc, cw, cw2 = slices.DeleteFunc(cc, typed), slices.DeleteFunc(cw, typed), slices.DeleteFunc(cw2, typed)
	hp := LevelUpHitPoints{Average: true}
	clericOwn := cat(take(cw, 0, 4), take(cw2, 0, 3))
	rows := []typedCopyRow{
		{
			// a. A prepared caster: its number grows with the level and a level-up removes no prepared spell.
			name: "cleric 5 -> 6, one prepared over",
			before: spellBuild{
				race: "race:tiefling", classes: one("class:cleric", "", 5), cantrips: cat(take(cc, 0, 3), []string{"spell:thaumaturgy"}),
				prepared: cat(clericOwn, []string{"spell:hellish-rebuke"}),
			}.build(),
			ch: LevelUpChoices{Class: "class:cleric", HitPoints: hp},
			// The level grows the prepared number to the sheet's eight, so no count issue is left.
			overField: "full.prepared_spell_keys", over: "Há 8 magias preparadas; o personagem prepara 7.",
			keeps: "spell:hellish-rebuke",
		},
		{
			// b. A cantrip count: the level adds exactly its new cantrips, so 4 over 3 is a new issue.
			name: "warlock 3 -> 4, a typed cantrip",
			before: spellBuild{
				race: "race:tiefling", classes: one("class:warlock", "subclass:fiend", 3), cantrips: cat(take(l0, 0, 2), []string{"spell:thaumaturgy"}),
				known: cat(take(l1, 0, 2), take(l2, 0, 2)),
				picks: []string{"feature:pact-of-the-chain", "feature:eldritch-invocation-armor-of-shadows", "feature:eldritch-invocation-devils-sight"},
			}.build(),
			ch:   LevelUpChoices{Class: "class:warlock", Cantrips: []string{l0[2]}, Spells: []string{l2[2]}, AbilityIncrease: map[Ability]int{CHA: 2}, HitPoints: hp},
			want: "full.cantrip_keys", msg: "Há 4 truques; o personagem conhece 3",
			fixed: func(b *Build) {
				b.Cantrips = take(l0, 0, 2)
			},
		},
		{
			// c. A spell above the highest spell level the sheet casts: a paladin 1 casts none.
			name: "paladin 1 -> 2, a typed 2nd-level spell",
			before: spellBuild{
				race: "race:tiefling", classes: one("class:paladin", "", 1), prepared: []string{"spell:darkness"},
			}.build(),
			ch:   LevelUpChoices{Class: "class:paladin", FeatureChoices: []string{"feature:fighting-style-defense"}, HitPoints: hp},
			want: "full.prepared_spell_keys[0]", msg: "conjura até o 1º",
			fixed: func(b *Build) {
				b.SpellsPrepared = nil
			},
		},
		{
			// g. A prepared caster two over: the level grows the number by one, so the count issue stays and changes (9 over 8).
			name: "cleric 5 -> 6, two prepared over",
			before: spellBuild{
				race: "race:tiefling", classes: one("class:cleric", "", 5), cantrips: cat(take(cc, 0, 3), []string{"spell:thaumaturgy"}),
				prepared: cat(clericOwn, []string{"spell:hellish-rebuke", "spell:darkness"}),
			}.build(),
			ch:        LevelUpChoices{Class: "class:cleric", HitPoints: hp},
			overField: "full.prepared_spell_keys", over: "Há 9 magias preparadas; o personagem prepara 7.",
			want: "full.prepared_spell_keys", msg: "Há 9 magias preparadas; o personagem prepara 8.",
			fixed: func(b *Build) {
				b.SpellsPrepared = slices.DeleteFunc(b.SpellsPrepared, func(k string) bool { return k == "spell:darkness" })
			},
		},
		rangerOneRow(c, hp),
		fighterThreeRow(c, hp),
	}
	for _, r := range rows {
		t.Run(r.name, func(t *testing.T) {
			t.Parallel()
			checkTypedCopyRow(t, c, r)
		})
	}
}

// rangerOneRow (e) is a first-time count: a ranger knows no spells at 1 (no count issue yet, only the copy's own
// spell-level and off-list issues); ranger 2 gives it two, so the copy makes 3 known over 2, a new issue.
func rangerOneRow(c *Content, hp LevelUpHitPoints) typedCopyRow {
	picks := []string{
		ScopedChoice("feature:favored-enemy-1-type", "creature-type:giant"),
		ScopedChoice("feature:favored-enemy-1-type#language", "language:giant"),
		ScopedChoice("feature:natural-explorer-1-terrain-type", "terrain:forest"),
	}
	return typedCopyRow{
		name: "ranger 1 -> 2, a typed spell at the first spells known",
		before: spellBuild{
			race: "race:tiefling", classes: one("class:ranger", "", 1), known: []string{"spell:hellish-rebuke"}, picks: picks,
		}.build(),
		ch: LevelUpChoices{
			Class: "class:ranger", Spells: take(spellsAt(c, "class:ranger", 1), 0, 2),
			FeatureChoices: []string{"feature:ranger-fighting-style-archery"}, HitPoints: hp,
		},
		want: "full.known_spell_keys", msg: "Há 3 magias conhecidas; o personagem conhece 2.",
		overField: "full.known_spell_keys[0]", over: "conjura até o 0º",
		fixed: func(b *Build) { b.SpellsKnown = nil },
	}
}

// fighterThreeRow (f) is a multiclass: a Champion fighter casts no spell, so a typed Darkness is "2nd level over the 0th" there;
// the first wizard level lets it cast 1st level, and the issue names the 1st.
func fighterThreeRow(c *Content, hp LevelUpHitPoints) typedCopyRow {
	before := spellBuild{
		race: "race:tiefling", classes: one("class:fighter", "subclass:champion", 3), known: []string{"spell:darkness"},
		picks: []string{"feature:fighter-fighting-style-defense"},
	}.build()
	before.BaseScores[INT] = 13
	w1 := spellsAt(c, "class:wizard", 1)
	return typedCopyRow{
		name:   "fighter 3 -> wizard 1, a typed 2nd-level spell",
		before: before,
		ch: LevelUpChoices{
			Class: "class:wizard", Cantrips: take(spellsAt(c, "class:wizard", 0), 0, 3), Spells: take(w1, 0, 6), Prepared: take(w1, 0, 2), HitPoints: hp,
		},
		want: "full.known_spell_keys[0]", msg: "conjura até o 1º",
		overField: "full.known_spell_keys[0]", over: "conjura até o 0º",
		fixed: func(b *Build) { b.SpellsKnown = nil },
	}
}

// checkTypedCopyRow runs one row: the issue before the level-up, the refusal with the copy, or the pass that leaves no
// count issue, and the pass with the copy removed.
func checkTypedCopyRow(t *testing.T, c *Content, r typedCopyRow) {
	t.Helper()
	if r.over != "" {
		got := issuesAt(Derive(r.before, c), r.overField)
		if !slices.ContainsFunc(got, func(s string) bool { return strings.Contains(s, r.over) }) {
			t.Errorf("issues before the level-up at %s = %v, want one with %q", r.overField, got, r.over)
		}
	}
	after := mustApply(t, c, r.before, r.ch)
	if r.keeps != "" && !slices.Contains(after.SpellsPrepared, r.keeps) {
		t.Errorf("prepared spells after the level-up = %v, want the typed copy %s kept", after.SpellsPrepared, r.keeps)
	}
	err := CheckLevelUp(r.before, after, c)
	if r.want == "" {
		if err != nil {
			t.Errorf("CheckLevelUp() with the copy = %v, want nil", err)
		}
		// The level brought the sheet within its number: it has no count issue left.
		if left := countOrLevelIssues(after, c); len(left) != 0 {
			t.Errorf("the leveled sheet with the copy has %v, want none", left)
		}
		return
	}
	wantRefusal(t, err, LevelUpReasonSheetIssue, r.want)
	if le, ok := errors.AsType[*LevelUpError](err); ok && !strings.Contains(le.Message, r.msg) {
		t.Errorf("refusal message = %q, want it to contain %q", le.Message, r.msg)
	}
	r.fixed(&r.before)
	after = mustApply(t, c, r.before, r.ch)
	if err := CheckLevelUp(r.before, after, c); err != nil {
		t.Errorf("CheckLevelUp() with the copy removed = %v, want nil", err)
	}
	if left := countOrLevelIssues(after, c); len(left) != 0 {
		t.Errorf("the leveled sheet with the copy removed has %v, want none", left)
	}
}

// TestAPickOfAGrantedSpellExemptsItsTypedCopy: a tiefling warlock with the Pact of the Tome who picked Thaumaturgy as a
// Tome cantrip is given it by the pick (collectPicks), so a typed copy of it is exempt from the class's list; the same
// sheet without the pick gets the off-list issue.
func TestAPickOfAGrantedSpellExemptsItsTypedCopy(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	l0 := slices.DeleteFunc(spellsAt(c, "class:warlock", 0), func(k string) bool { return k == "spell:thaumaturgy" })
	tome := "feature:pact-of-the-tome#cantrips"
	build := func(picks ...string) Build {
		return spellBuild{
			race: "race:tiefling", classes: one("class:warlock", "", 3), cantrips: cat(take(l0, 0, 2), []string{"spell:thaumaturgy"}),
			picks: append([]string{"feature:pact-of-the-tome"}, picks...),
		}.build()
	}
	offList := func(b Build) bool {
		return slices.ContainsFunc(issuesAt(Derive(b, c), "full.cantrip_keys[2]"), func(s string) bool { return strings.HasPrefix(s, IssueSpellNotOnList+": ") })
	}
	if offList(build(ScopedChoice(tome, "spell:thaumaturgy"))) {
		t.Errorf("a typed Thaumaturgy picked as a Tome cantrip raised %v, want no off-list issue", issuesAt(Derive(build(ScopedChoice(tome, "spell:thaumaturgy")), c), "full.cantrip_keys[2]"))
	}
	if !offList(build()) {
		t.Errorf("a typed Thaumaturgy without the pick raised %v, want the off-list issue", issuesAt(Derive(build(), c), "full.cantrip_keys[2]"))
	}
}

// TestTheCantripSwapAndATypedCopyOverTheCantripNumber pins what the level-up's cantrip swap does today with a typed
// Thaumaturgy over a tiefling warlock's cantrip number. At a level that adds a cantrip the swap gives the copy up, but
// it asks for one new cantrip more than the level gives, so the sheet ends over its number again and the level-up is
// refused (s1). At an improvement level that adds none (warlock 7 -> 8) the level-up passes with the swap, which
// trades the copy for another cantrip, and passes without it, the copy kept; the 4 over 3 is the issue the sheet already had (s2).
func TestTheCantripSwapAndATypedCopyOverTheCantripNumber(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	typed := func(k string) bool {
		return k == "spell:darkness" || k == "spell:hellish-rebuke" || k == "spell:thaumaturgy"
	}
	l0, l1, l2, l3 := spellsAt(c, "class:warlock", 0), spellsAt(c, "class:warlock", 1), spellsAt(c, "class:warlock", 2), spellsAt(c, "class:warlock", 3)
	l0, l1, l2, l3 = slices.DeleteFunc(l0, typed), slices.DeleteFunc(l1, typed), slices.DeleteFunc(l2, typed), slices.DeleteFunc(l3, typed)
	picks := []string{"feature:pact-of-the-chain", "feature:eldritch-invocation-armor-of-shadows", "feature:eldritch-invocation-devils-sight"}
	hp := LevelUpHitPoints{Average: true}
	swap := PickSwap{Group: SwapGroupCantrip, From: "spell:thaumaturgy", To: l0[4]}

	t.Run("s1 warlock 3 -> 4, the copy given up with the level's cantrip taken", func(t *testing.T) {
		t.Parallel()
		before := spellBuild{
			race: "race:tiefling", classes: one("class:warlock", "subclass:fiend", 3), cantrips: cat(take(l0, 0, 2), []string{"spell:thaumaturgy"}),
			known: cat(take(l1, 0, 2), take(l2, 0, 2)), picks: picks,
		}.build()
		ch := LevelUpChoices{Class: "class:warlock", Cantrips: []string{l0[2]}, Spells: []string{l2[2]}, AbilityIncrease: map[Ability]int{CHA: 2}, HitPoints: hp, Swap: swap}
		after := mustApply(t, c, before, ch)
		if slices.Contains(after.Cantrips, "spell:thaumaturgy") {
			t.Errorf("cantrips after the swap = %v, want the typed copy gone", after.Cantrips)
		}
		err := CheckLevelUp(before, after, c)
		wantRefusal(t, err, LevelUpReasonSheetIssue, "full.cantrip_keys")
		if le, ok := errors.AsType[*LevelUpError](err); ok && le.Message != "Há 4 truques; o personagem conhece 3." {
			t.Errorf("refusal message = %q, want the 4 over 3 cantrip count", le.Message)
		}
	})

	t.Run("s2 warlock 7 -> 8, an improvement level with no new cantrip", func(t *testing.T) {
		t.Parallel()
		l4 := slices.DeleteFunc(spellsAt(c, "class:warlock", 4), typed)
		invocations := append(slices.Clone(picks), "feature:eldritch-invocation-beast-speech", "feature:eldritch-invocation-fiendish-vigor")
		before := spellBuild{
			race: "race:tiefling", classes: one("class:warlock", "subclass:fiend", 7), cantrips: cat(take(l0, 0, 3), []string{"spell:thaumaturgy"}),
			known: cat(take(l1, 0, 2), take(l2, 0, 3), take(l3, 0, 2), take(l4, 0, 1)), picks: invocations,
		}.build()
		ch := LevelUpChoices{Class: "class:warlock", Spells: []string{l4[1]}, AbilityIncrease: map[Ability]int{CHA: 2}, HitPoints: hp}
		swapped := ch
		swapped.Swap = PickSwap{Group: SwapGroupCantrip, From: "spell:thaumaturgy", To: l0[4]}

		checkSwapAtAnImprovementLevel(t, c, before, ch, swapped)
	})
}

// checkSwapAtAnImprovementLevel runs s2's level-up with and without the swap: both pass, the swap removes the typed
// copy, and either sheet still has 4 cantrips over its 3, an issue the sheet had before the level.
func checkSwapAtAnImprovementLevel(t *testing.T, c *Content, before Build, ch, swapped LevelUpChoices) {
	t.Helper()
	wantOver := func(what string, b Build) {
		t.Helper()
		if left := countOrLevelIssues(b, c); len(left) != 1 || !strings.Contains(left[0], "Há 4 truques; o personagem conhece 3") {
			t.Errorf("the leveled sheet %s has %v, want the 4 over 3 cantrip count", what, left)
		}
	}
	after := mustApply(t, c, before, swapped)
	if slices.Contains(after.Cantrips, "spell:thaumaturgy") {
		t.Errorf("cantrips after the swap = %v, want the typed copy gone", after.Cantrips)
	}
	if err := CheckLevelUp(before, after, c); err != nil {
		t.Errorf("CheckLevelUp() with the swap = %v, want nil", err)
	}
	// The swap trades one cantrip for another: the count does not move.
	wantOver("after the swap", after)

	kept := mustApply(t, c, before, ch)
	if !slices.Contains(kept.Cantrips, "spell:thaumaturgy") {
		t.Errorf("cantrips without the swap = %v, want the typed copy kept", kept.Cantrips)
	}
	if err := CheckLevelUp(before, kept, c); err != nil {
		t.Errorf("CheckLevelUp() without the swap = %v, want nil", err)
	}
	// The copy's 4 over 3 stands unchanged across the level, so it is no new issue.
	wantOver("without the swap", kept)
}

// TestASwapThatMovesTheTypedCopyKeepsItsIssueKnown: applySwap deletes the cantrip given up and appends the new one, so a
// swap of a cantrip listed before a tiefling warlock 7's typed Thaumaturgy moves the copy from cantrip_keys[3] to [2].
// Its off-list issue is the same one in another place, so the level-up 7 -> 8 passes with the swap and without it.
func TestASwapThatMovesTheTypedCopyKeepsItsIssueKnown(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	typed := func(k string) bool {
		return k == "spell:darkness" || k == "spell:hellish-rebuke" || k == "spell:thaumaturgy"
	}
	l0, l1, l2 := spellsAt(c, "class:warlock", 0), spellsAt(c, "class:warlock", 1), spellsAt(c, "class:warlock", 2)
	l3, l4 := spellsAt(c, "class:warlock", 3), spellsAt(c, "class:warlock", 4)
	l0, l1, l2 = slices.DeleteFunc(l0, typed), slices.DeleteFunc(l1, typed), slices.DeleteFunc(l2, typed)
	l3, l4 = slices.DeleteFunc(l3, typed), slices.DeleteFunc(l4, typed)
	picks := []string{
		"feature:pact-of-the-chain", "feature:eldritch-invocation-armor-of-shadows", "feature:eldritch-invocation-devils-sight",
		"feature:eldritch-invocation-beast-speech", "feature:eldritch-invocation-fiendish-vigor",
	}
	before := spellBuild{
		race: "race:tiefling", classes: one("class:warlock", "subclass:fiend", 7), cantrips: cat(take(l0, 0, 3), []string{"spell:thaumaturgy"}),
		known: cat(take(l1, 0, 2), take(l2, 0, 3), take(l3, 0, 2), take(l4, 0, 1)), picks: picks,
	}.build()
	ch := LevelUpChoices{
		Class: "class:warlock", Spells: []string{l4[1]}, AbilityIncrease: map[Ability]int{CHA: 2}, HitPoints: LevelUpHitPoints{Average: true},
	}

	if err := CheckLevelUp(before, mustApply(t, c, before, ch), c); err != nil {
		t.Errorf("CheckLevelUp() without the swap = %v, want nil", err)
	}
	ch.Swap = PickSwap{Group: SwapGroupCantrip, From: l0[0], To: l0[4]}
	after := mustApply(t, c, before, ch)
	if i := slices.Index(after.Cantrips, "spell:thaumaturgy"); i != 2 {
		t.Errorf("cantrips after the swap = %v, want the typed copy at index 2", after.Cantrips)
	}
	if err := CheckLevelUp(before, after, c); err != nil {
		t.Errorf("CheckLevelUp() with the swap = %v, want nil", err)
	}
}

// allIssues are all the issues of a derived sheet as field, code and message.
func allIssues(d Derived) []string {
	var out []string
	for _, i := range d.Issues {
		out = append(out, i.Field+" "+i.Code+": "+i.Message)
	}
	return out
}

// swampOrForestDruid is a tiefling Circle of the Land druid 3 of one land with five prepared spells (the number it prepares),
// none of them a land's always-prepared spell, and a typed Darkness after them when typed is set.
func swampOrForestDruid(c *Content, land string, typed bool) Build {
	own := func(k string) bool {
		return k != "spell:acid-arrow" && k != "spell:barkskin" && k != "spell:spider-climb"
	}
	second := slices.DeleteFunc(spellsAt(c, "class:druid", 2), func(k string) bool { return !own(k) })
	prepared := cat(take(spellsAt(c, "class:druid", 1), 0, 3), take(second, 0, 2))
	if typed {
		prepared = append(prepared, "spell:darkness")
	}
	return spellBuild{
		race: "race:tiefling", classes: one("class:druid", "subclass:land", 3), cantrips: take(spellsAt(c, "class:druid", 0), 0, 2),
		prepared: prepared, picks: []string{land},
	}.build()
}

// TestASwampDruidsDarknessTypedAsACopyCountsAgainstNothingAForestDruidsCountsAgainstItsPreparedNumber:
// Darkness is always prepared for a swamp druid (Circle of the Land, class level 3), so a typed Darkness in its
// prepared spells adds no spell_count issue: the always-prepared rule exempts it from the prepared count, which is
// what this pins. (Darkness is also on a Land druid's list through subclass:land, so the copy raises no off-list
// issue either way; that reading is the defect of issue #1526, every land's circle spells on every Land druid's list, and the row
// does not pin it.) The sheet has the same issues (code, field and message) with and
// without the copy; for a forest druid the same typed Darkness is one more prepared spell and raises the spell_count
// issue.
func TestASwampDruidsDarknessTypedAsACopyCountsAgainstNothingAForestDruidsCountsAgainstItsPreparedNumber(t *testing.T) {
	t.Parallel()
	c := loadForTest(t)
	swamp := "feature:circle-of-the-land-swamp"
	with, without := Derive(swampOrForestDruid(c, swamp, true), c), Derive(swampOrForestDruid(c, swamp, false), c)
	if got := issuesAt(with, "full.prepared_spell_keys[5]"); len(got) != 0 {
		t.Errorf("issues at the typed Darkness = %v, want none", got)
	}
	if got := issuesAt(with, "full.prepared_spell_keys"); len(got) != 0 {
		t.Errorf("prepared count issues with the copy = %v, want none", got)
	}
	// The issues themselves (code, field and message), not their number, must be the same with and without the copy.
	if got, want := allIssues(with), allIssues(without); !slices.Equal(got, want) {
		t.Errorf("issues with the copy = %q, without it = %q, want the same", got, want)
	}
	forest := Derive(swampOrForestDruid(c, "feature:circle-of-the-land-forest", true), c)
	want := "spell_count: Há 6 magias preparadas; o personagem prepara 5."
	if got := issuesAt(forest, "full.prepared_spell_keys"); !slices.Equal(got, []string{want}) {
		t.Errorf("forest druid prepared count issues = %q, want %q", got, want)
	}
}

// TestATableNoteThatGrantsDarknessExemptsAClericsTypedDarkness is row h: it pins that the spell a table feat's note grants counts as
// granted (collectGranted): a tiefling cleric 5 who typed Darkness as an 8th prepared spell over its 7 gets no
// spell_count issue and no off-list issue at the copy, while the same sheet without the note is one over its number.
func TestATableNoteThatGrantsDarknessExemptsAClericsTypedDarkness(t *testing.T) {
	t.Parallel()
	feat := inventedFeat("pacto-das-sombras", "Pacto das sombras", Effect{Type: "note", Spells: []string{"spell:darkness"}})
	c := withOverlay(t, Overlay{Revision: 1, Feats: []TableFeat{feat}})
	cc, cw, cw2 := spellsAt(c, "class:cleric", 0), spellsAt(c, "class:cleric", 1), spellsAt(c, "class:cleric", 2)
	typed := func(k string) bool {
		return k == "spell:darkness" || k == "spell:hellish-rebuke" || k == "spell:thaumaturgy"
	}
	cc, cw, cw2 = slices.DeleteFunc(cc, typed), slices.DeleteFunc(cw, typed), slices.DeleteFunc(cw2, typed)
	b := spellBuild{
		race: "race:tiefling", classes: one("class:cleric", "", 5), cantrips: cat(take(cc, 0, 3), []string{"spell:thaumaturgy"}),
		prepared: cat(take(cw, 0, 4), take(cw2, 0, 3), []string{"spell:darkness"}),
	}.build()
	without := Derive(b, c)
	want := []string{"spell_count: Há 8 magias preparadas; o personagem prepara 7."}
	if got := issuesAt(without, "full.prepared_spell_keys"); !slices.Equal(got, want) {
		t.Errorf("prepared count issues without the note = %q, want %q", got, want)
	}
	b.Feats = []string{feat.Key}
	with := Derive(b, c)
	if got := issuesAt(with, "full.prepared_spell_keys"); len(got) != 0 {
		t.Errorf("prepared count issues with the note = %q, want none", got)
	}
	if got := issuesAt(with, "full.prepared_spell_keys[7]"); len(got) != 0 {
		t.Errorf("issues at the typed Darkness with the note = %q, want none", got)
	}
}
