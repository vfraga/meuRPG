package play

import (
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The tiefling's Infernal Legacy at the table (#966). SRD 5.1, Tiefling, Infernal Legacy: the tiefling knows
// the Thaumaturgy cantrip; at 3rd level it casts Hellish Rebuke as a 2nd-level spell once with this trait and
// regains the ability on a long rest; at 5th level it casts Darkness once with this trait and regains the
// ability on a long rest; Charisma is the spellcasting ability. So at the 5th level the sheet casts Thaumaturgy
// at will and has one use of Hellish Rebuke and one of Darkness, each its own. These tests need the database
// (MEURPG_TEST_DATABASE_URL). The resource of each use is read from the sheet's own grant of the spell
// (the content decides its key); the sheet half of the checks is rules/trial_cr_966_test.go.

const (
	thaumaturgySpell = "spell:thaumaturgy"
	legacyLevel      = 5
)

// legacyGrant is how the sheet casts one of the Infernal Legacy's spells now.
type legacyGrant struct {
	source, resource, ability string
	atWill                    bool
	usesLeft, castLevel       int32
	saveDC                    int32
}

// tieflingFive is the Reator of reactorFight as a tiefling fighter of the 5th level: Charisma 14 and the
// tiefling's +2 make 16, modifier +3; proficiency +3.
func tieflingFive(t *testing.T, a *armed) *charactersv1.Character {
	t.Helper()
	return a.ana.hero(t, a.campaignID, "Reator", "class:fighter", "race:tiefling", legacyLevel, abilities(10, 14, 14, 10, 14), []string{rapier}, nil)
}

// tieflingParty is a party, with no combat, whose Ana plays the tiefling Reator (a.pens).
func tieflingParty(t *testing.T) *armed {
	defer costBuild(t)()

	t.Helper()
	return newArmedWith(t, func(a *armed) {
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:fighter", "race:human", 5, abilities(16, 13, 14, 10, 8), []string{battleaxe}, nil)
		a.pens = tieflingFive(t, a)
		a.bri = a.bia.caster(t, a.campaignID, "Brisa", "class:cleric", "race:human", 3, abilities(10, 16, 14, 16, 8), []string{maceKey}, []string{sacredFlame}, nil, []string{cureWounds})
	})
}

// legacyOf reads the grant of the spell from the casting options of the tiefling (listed in a combat too), or fails.
func (a *armed) legacyOf(t *testing.T, spell string) legacyGrant {
	t.Helper()
	res, err := a.ana.casting.GetCastOptions(t.Context(), connect.NewRequest(&playv1.GetCastOptionsRequest{CampaignId: a.campaignID, CharacterId: a.pens.GetId()}))
	if err != nil {
		t.Fatalf("GetCastOptions() error = %v", err)
	}
	for _, s := range res.Msg.GetSpells() {
		if s.GetSpell().GetKey() != spell {
			continue
		}
		if len(s.GetGrants()) != 1 {
			t.Fatalf("%s has %d grants in the casting options, want one", spell, len(s.GetGrants()))
		}
		g := s.GetGrants()[0]
		return legacyGrant{
			source: g.GetSourceKey(), resource: g.GetResource(), ability: g.GetAbility(), atWill: g.GetAtWill(),
			usesLeft: g.GetUsesLeft(), castLevel: g.GetCastLevel(), saveDC: g.GetSaveDc(),
		}
	}
	t.Fatalf("%s is not among the castable spells of the level %d tiefling: the Infernal Legacy does not give it", spell, legacyLevel)
	return legacyGrant{}
}

// legacyUsed is how many uses of the resource the tiefling has spent.
func (a *armed) legacyUsed(t *testing.T, resource string) int32 {
	t.Helper()
	used, _ := resourceUsed(a.vitals(t, a.pens), resource)
	return used
}

// At the 5th level the sheet casts the three with Charisma (DC 8 + 3 + 3 = 14): Thaumaturgy at will, and
// Hellish Rebuke (as a 2nd-level spell) and Darkness (2nd level) from one use each, which are two uses.
func TestTheInfernalLegacyGivesTheTieflingItsThreeSpellsToCast(t *testing.T) {
	t.Parallel()
	a := tieflingParty(t)
	thaum, rebuke, dark := a.legacyOf(t, thaumaturgySpell), a.legacyOf(t, spellHellishRebuke), a.legacyOf(t, darknessKey)
	for name, g := range map[string]legacyGrant{"Thaumaturgy": thaum, "Hellish Rebuke": rebuke, "Darkness": dark} {
		if g.ability != "cha" || g.saveDC != 14 {
			t.Errorf("%s: ability %q, DC %d; want cha and 14", name, g.ability, g.saveDC)
		}
	}
	if !thaum.atWill || thaum.resource != "" {
		t.Errorf("Thaumaturgy = %+v, want at will with no use", thaum)
	}
	if rebuke.atWill || dark.atWill || rebuke.usesLeft != 1 || dark.usesLeft != 1 || rebuke.resource == "" || dark.resource == "" {
		t.Errorf("Hellish Rebuke = %+v and Darkness = %+v, want one use each from a resource", rebuke, dark)
	}
	if rebuke.resource == dark.resource {
		t.Errorf("Hellish Rebuke and Darkness spend the same use %q, want one each", rebuke.resource)
	}
	if rebuke.castLevel != 2 || dark.castLevel != 2 {
		t.Errorf("cast levels = %d and %d, want both the 2nd (Hellish Rebuke is cast as a 2nd-level spell)", rebuke.castLevel, dark.castLevel)
	}
}

// Thaumaturgy is cast at will, outside a combat, and spends nothing: three casts, no use of the other two spent.
func TestThaumaturgyThroughTheInfernalLegacyIsCastAtWill(t *testing.T) {
	t.Parallel()
	a := tieflingParty(t)
	thaum, rebuke, dark := a.legacyOf(t, thaumaturgySpell), a.legacyOf(t, spellHellishRebuke), a.legacyOf(t, darknessKey)
	for range 3 {
		if _, err := a.castOut(t, a.ana, a.pens, thaumaturgySpell, nil, false, nil, grantedBy(thaum.source)); err != nil {
			t.Fatalf("CastSpellOutsideCombat(thaumaturgy through the trait) error = %v", err)
		}
	}
	if a.legacyUsed(t, rebuke.resource) != 0 || a.legacyUsed(t, dark.resource) != 0 {
		t.Errorf("uses spent = %d and %d after the cantrip, want none", a.legacyUsed(t, rebuke.resource), a.legacyUsed(t, dark.resource))
	}
}

// Darkness is cast outside a combat with no slot and spends its own use: the second cast is refused and
// Hellish Rebuke keeps its use ("casting one leaves the other available").
func TestDarknessThroughTheInfernalLegacySpendsOnlyItsOwnUse(t *testing.T) {
	t.Parallel()
	a := tieflingParty(t)
	rebuke, dark := a.legacyOf(t, spellHellishRebuke), a.legacyOf(t, darknessKey)
	if _, err := a.castOut(t, a.ana, a.pens, darknessKey, nil, false, nil, grantedBy(dark.source)); err != nil {
		t.Fatalf("CastSpellOutsideCombat(darkness through the trait) error = %v", err)
	}
	if a.legacyUsed(t, dark.resource) != 1 || a.legacyUsed(t, rebuke.resource) != 0 {
		t.Errorf("uses spent: Darkness %d, Hellish Rebuke %d; want 1 and 0", a.legacyUsed(t, dark.resource), a.legacyUsed(t, rebuke.resource))
	}
	_, err := a.castOut(t, a.ana, a.pens, darknessKey, nil, false, nil, grantedBy(dark.source))
	wantCastingBlocked(t, "the second Darkness of the day", err, playv1.CastingBlockedReason_CASTING_BLOCKED_REASON_NO_USES)
	if left := a.legacyOf(t, spellHellishRebuke).usesLeft; left != 1 {
		t.Errorf("Hellish Rebuke has %d uses left after Darkness, want 1", left)
	}
}

// A long rest gives both uses back and a short rest neither (SRD: "regains the ability when it finishes a long rest").
func TestTheInfernalLegacyUsesComeBackOnALongRestOnly(t *testing.T) {
	t.Parallel()
	a := tieflingParty(t)
	rebuke, dark := a.legacyOf(t, spellHellishRebuke), a.legacyOf(t, darknessKey)
	a.correct(t, a.pens, func(r *playv1.AdjustCharacterVitalsRequest) {
		r.ResourcesUsed = []*playv1.ResourceUsed{{Key: rebuke.resource, Used: 1}, {Key: dark.resource, Used: 1}}
	})
	for _, tc := range []struct {
		kind playv1.RestKind
		want int32
	}{
		{playv1.RestKind_REST_KIND_SHORT, 1},
		{playv1.RestKind_REST_KIND_LONG, 0},
	} {
		if _, err := a.master.resource.TakeRest(t.Context(), connect.NewRequest(&playv1.TakeRestRequest{CampaignId: a.campaignID, Kind: tc.kind, IdempotencyKey: newKey()})); err != nil {
			t.Fatalf("TakeRest(%v) error = %v", tc.kind, err)
		}
		if r, d := a.legacyUsed(t, rebuke.resource), a.legacyUsed(t, dark.resource); r != tc.want || d != tc.want {
			t.Errorf("after the %v rest: Hellish Rebuke used %d, Darkness used %d; want %d each", tc.kind, r, d, tc.want)
		}
	}
}

// In a combat Darkness is cast through the trait with no slot (a fighter has none) and keeps its zone on the map
// (RN-37): a sphere of 15 feet, 3 squares from its origin, held by concentration; it spends its own use.
func TestDarknessThroughTheInfernalLegacyInACombatKeepsItsZone(t *testing.T) {
	t.Parallel()
	a, e := reactorFight(t, tieflingFive)
	e = a.passTo(t, e, "Reator")
	rebuke, dark := a.legacyOf(t, spellHellishRebuke), a.legacyOf(t, darknessKey)
	cast := func(r *playv1.CastSpellRequest) {
		r.GrantedBy = dark.source
		r.Area = &playv1.CastSpellRequest_Origin{Origin: at(8, 5)}
	}
	if _, err := a.cast(t, a.ana, e, "Reator", darknessKey, nil, nil, cast); err != nil {
		t.Fatalf("CastSpell(darkness through the trait) error = %v", err)
	}
	zs := zonesOf(a.get(t, a.master), darknessKey)
	if len(zs) != 1 || farthest(zs[0], 8, 5) != 3 {
		t.Fatalf("the Darkness zones = %v, want one sphere reaching 3 squares (15 ft) from (8,5)", zs)
	}
	if a.legacyUsed(t, dark.resource) != 1 || a.legacyUsed(t, rebuke.resource) != 0 {
		t.Errorf("uses spent: Darkness %d, Hellish Rebuke %d; want 1 and 0", a.legacyUsed(t, dark.resource), a.legacyUsed(t, rebuke.resource))
	}
}

// racialOptionOf is the Infernal Legacy's option in a Hellish Rebuke window, or nil.
func racialOptionOf(w *playv1.ReactionWindow) *playv1.HellishRebukeOption {
	for _, o := range w.GetHellishRebuke().GetOptions() {
		if o.GetRacial() {
			return o
		}
	}
	return nil
}

// The Hellish Rebuke reaction spends the use of Hellish Rebuke and not Darkness's: the racial option is
// offered as a 2nd-level spell with its use, and after the answer that use is spent and the other is whole.
func TestTheHellishRebukeReactionSpendsItsOwnUseAndNotDarknesss(t *testing.T) {
	t.Parallel()
	a, e := reactorFight(t, tieflingFive)
	rebuke, dark := a.legacyOf(t, spellHellishRebuke), a.legacyOf(t, darknessKey)
	w := hurtReator(t, a, e)
	racial := racialOptionOf(w)
	if racial == nil || racial.GetLevel() != 2 || racial.GetUsesLeft() != 1 {
		t.Fatalf("the options = %v, want the Infernal Legacy at the 2nd level with one use", w.GetHellishRebuke().GetOptions())
	}
	a.mustAnswer(t, a.ana, e, w.GetId(), func(r *playv1.AnswerReactionRequest) {
		r.Answer, r.UseRacial = playv1.ReactionChoice_REACTION_CHOICE_USE, true
	})
	a.h.roller.queue(8, 9, 7) // the fire: 3d10
	save := a.windowOf(t, a.master, playv1.ReactionKind_REACTION_KIND_HELLISH_REBUKE)
	if save == nil || !save.GetSecondStep() {
		t.Fatalf("the master's window = %v, want the second step: the Goblin's save", save)
	}
	a.mustAnswer(t, a.master, e, save.GetId(), func(r *playv1.AnswerReactionRequest) {
		r.Answer, r.Roll = playv1.ReactionChoice_REACTION_CHOICE_USE, &playv1.AnswerReactionRequest_Typed{Typed: 3}
	})
	if a.legacyUsed(t, rebuke.resource) != 1 || a.legacyUsed(t, dark.resource) != 0 {
		t.Errorf("uses spent: Hellish Rebuke %d, Darkness %d; want 1 and 0", a.legacyUsed(t, rebuke.resource), a.legacyUsed(t, dark.resource))
	}
}

// The offer reads the right use: with Darkness's use spent the racial option still offers one use; with
// Hellish Rebuke's use spent no racial option is offered (the fighter has no slot either).
func TestTheHellishRebukeOfferReadsItsOwnUse(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name       string
		spend      func(rebuke, dark legacyGrant) string
		wantRacial bool
	}{
		{"Darkness's use spent", func(_, dark legacyGrant) string { return dark.resource }, true},
		{"Hellish Rebuke's use spent", func(rebuke, _ legacyGrant) string { return rebuke.resource }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a, e := reactorFight(t, tieflingFive)
			rebuke, dark := a.legacyOf(t, spellHellishRebuke), a.legacyOf(t, darknessKey)
			a.setResourceUsed(t, a.pens, tc.spend(rebuke, dark), 1)
			hit := a.mustAttack(t, a.master, e, "Goblin", sword, "Reator", d20(15))
			a.mustDamage(t, a.master, e, hit.GetPendingDamage().GetId(), typedDamage(3))
			if _, err := a.settle(t, a.master, e, hit.GetPendingDamage().GetId(), true); err != nil {
				t.Fatalf("ApplyPendingDamage() error = %v", err)
			}
			racial := racialOptionOf(a.windowOf(t, a.ana, playv1.ReactionKind_REACTION_KIND_HELLISH_REBUKE))
			if tc.wantRacial && (racial == nil || racial.GetUsesLeft() != 1) {
				t.Errorf("the racial option = %v, want it offered with one use", racial)
			}
			if !tc.wantRacial && racial != nil {
				t.Errorf("the racial option = %v, want none: its use is spent", racial)
			}
		})
	}
}
