package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	campaignsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/campaigns/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
)

// A bonus_damage option of dice: one die of the cast, taken by the first damage rolled of it. These tests need the
// database. The names are invented.

const iceStormSpell = "spell:ice-storm"

var (
	rayWizard     = optionCaster{class: "class:wizard", level: 3, subLevel: 2, cantrips: []string{fireBolt}, spells: []string{scorchingRay, magicMissileSpell, burningHands}}
	iceWizard     = optionCaster{class: "class:wizard", level: 7, subLevel: 2, cantrips: []string{fireBolt}, spells: []string{iceStormSpell}}
	dieCleric     = optionCaster{class: "class:cleric", level: 5, subLevel: 1, cantrips: []string{sacredFlame}, spells: []string{cureWounds, spiritGuardiansSpell}}
	capitaoShares = map[string]int32{"Capitão Goblin": 3}
)

// dieEffect adds 1d8 of the type (empty is the spell's own) to the spells that deal damage.
func dieEffect(damageType string) *rulesv1.TableEffect {
	return &rulesv1.TableEffect{Type: "spell_modifier", AppliesTo: rules.SpellAppliesDamageSpell, SpellChange: rules.SpellChangeBonusDamage, Dice: "1", DiceSides: 8, DamageType: damageType}
}

// diePartOf is the die's part among the parts offered, or nil.
func diePartOf(parts []*playv1.DamagePart, key string) *playv1.DamagePart {
	i := slices.IndexFunc(parts, func(p *playv1.DamagePart) bool { return p.GetKey() == combat.ExtraCastDie+key })
	if i < 0 {
		return nil
	}
	return parts[i]
}

// dieRollOf is the die's roll among the rolled parts, or nil.
func dieRollOf(rolls []*playv1.DamagePartRoll, key string) *playv1.DamagePartRoll {
	i := slices.IndexFunc(rolls, func(p *playv1.DamagePartRoll) bool { return p.GetPartKey() == combat.ExtraCastDie+key })
	if i < 0 {
		return nil
	}
	return rolls[i]
}

// offeredParts are the parts of a damage that waits, as Pensantus's player reads them now.
func (a *armed) offeredParts(t *testing.T, e *playv1.Encounter, pendingID string) []*playv1.DamagePart {
	t.Helper()
	for _, p := range a.mustOptions(t, a.ana, e, "Pensantus").GetPendingDamages() {
		if p.GetId() == pendingID {
			return p.GetParts()
		}
	}
	t.Fatalf("Pensantus's player reads no pending damage %s", pendingID)
	return nil
}

// wantDieOffered checks whether each damage still asks for the die.
func (g *optionTable) wantDieOffered(t *testing.T, e *playv1.Encounter, offered bool, ids ...string) {
	t.Helper()
	for _, id := range ids {
		if got := diePartOf(g.offeredParts(t, e, id), g.featureKey(t)) != nil; got != offered {
			t.Errorf("the damage %s offers the die = %v, want %v", id, got, offered)
		}
	}
}

// rays casts Scorching Ray (three rays) with the d20 faces and answers the pending damages, in ray order.
func (g *optionTable) rays(t *testing.T, e *playv1.Encounter, shares map[string]int32, order []string, faces []int, ticked ...*playv1.SpellOptionChoice) []*playv1.PendingDamage {
	t.Helper()
	g.h.roller.queue(faces...)
	cast := g.mustCast(t, g.ana, e, "Pensantus", scorchingRay, slotOfLevel(2), rayTargets(t, g.armed, shares, order...), func(r *playv1.CastSpellRequest) {
		poolInApp(r)
		r.SpellOptions = ticked
	})
	return cast.GetCast().GetPendingDamages()
}

func (g *optionTable) capitaoRays(t *testing.T, e *playv1.Encounter, faces ...int) []*playv1.PendingDamage {
	t.Helper()
	return g.rays(t, e, capitaoShares, []string{"Capitão Goblin"}, faces)
}

// rollRay rolls a ray's damage in the app with the faces and checks the amount and whether the die was in it.
func (g *optionTable) rollRay(t *testing.T, e *playv1.Encounter, id string, faces []int, amount int32, die bool) *playv1.PendingDamage {
	t.Helper()
	g.h.roller.queue(faces...)
	p := g.mustDamage(t, g.ana, e, id, inAppDamage).GetPendingDamage()
	if got := dieRollOf(p.GetPartRolls(), g.featureKey(t)) != nil; p.GetAmount() != amount || got != die {
		t.Errorf("damage = %d with the die %v (parts %v), want %d with the die %v", p.GetAmount(), got, p.GetPartRolls(), amount, die)
	}
	return p
}

// firstRoll is which of the rays' damages is rolled first, after which ones the master discards.
type firstRoll struct {
	name    string
	faces   []int
	hits    int
	discard []int
	first   int
}

func TestTheFirstDamageRolledOfTheRaysTakesTheDie(t *testing.T) {
	t.Parallel()
	for _, tc := range []firstRoll{
		{"the first ray misses", []int{2, 15, 15}, 2, nil, 0},
		{"the second ray is rolled first", []int{15, 15, 15}, 3, nil, 1},
		{"a damage discarded before its roll", []int{15, 15, 15}, 3, []int{0}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			wantFirstRollTakesDie(t, tc)
		})
	}
}

func wantFirstRollTakesDie(t *testing.T, tc firstRoll) {
	t.Helper()
	g := newOptionTableOf(t, rayWizard, dieEffect(""))
	e := g.optionFight(t)
	pending := g.capitaoRays(t, e, tc.faces...)
	if len(pending) != tc.hits {
		t.Fatalf("pending damages = %v, want %d", pending, tc.hits)
	}
	var rest []string
	for i, p := range pending {
		if slices.Contains(tc.discard, i) {
			if _, err := g.settle(t, g.master, e, p.GetId(), false); err != nil {
				t.Fatalf("DiscardPendingDamage() error = %v", err)
			}
			continue
		}
		g.wantDieOffered(t, e, true, p.GetId())
		if i != tc.first {
			rest = append(rest, p.GetId())
		}
	}
	g.rollRay(t, e, pending[tc.first].GetId(), []int{3, 4, 5}, 12, true)
	g.wantDieOffered(t, e, false, rest...)
	_, err := g.damage(t, g.ana, e, rest[0], typedParts(&playv1.TypedPart{PartKey: combat.ExtraCastDie + g.featureKey(t), Sum: 5}))
	if connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Errorf("a typed sum for the taken die = %v, want invalid_argument", err)
	}
	g.rollRay(t, e, rest[0], []int{3, 4}, 7, false)
	if cur, _, _ := g.hp(t, "Capitão Goblin"); cur != 27-12-7 {
		t.Errorf("the Capitão has %d PV, want %d", cur, 27-12-7)
	}
}

func TestACriticalRayDoublesTheDie(t *testing.T) {
	t.Parallel()
	g := newOptionTableOf(t, rayWizard, dieEffect(""))
	e := g.optionFight(t)
	pending := g.capitaoRays(t, e, 20, 2, 2)
	if p := diePartOf(g.offeredParts(t, e, pending[0].GetId()), g.featureKey(t)); p.GetDiceCount() != 2 || p.GetDiceSides() != 8 {
		t.Fatalf("the die of a critical = %v, want 2d8", p)
	}
	g.rollRay(t, e, pending[0].GetId(), []int{1, 1, 1, 1, 7, 8}, 19, true)
}

// The die has its own typed field, and one of another type is a part of its own type on the hit.
func TestATypedRayDieIsAFieldOfItsOwn(t *testing.T) {
	t.Parallel()
	for name, typ := range map[string]string{"the spell's type": "", "another type": coldType} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			g := newOptionTableOf(t, rayWizard, dieEffect(typ))
			e := g.optionFight(t)
			id := g.capitaoRays(t, e, 15, 2, 2)[0].GetId()
			wantTypedDie(t, g, e, id, typ)
		})
	}
}

func wantTypedDie(t *testing.T, g *optionTable, e *playv1.Encounter, id, typ string) {
	t.Helper()
	parts := g.offeredParts(t, e, id)
	die := diePartOf(parts, g.featureKey(t))
	want := typ
	if want == "" {
		want = fireType
	}
	if len(parts) != 2 || die.GetDamageTypeKey() != want || die.GetLabelPt() != emberFeature || die.GetDiceCount() != 1 || die.GetDiceSides() != 8 {
		t.Fatalf("offered parts = %v, want the ray's dice and a 1d8 of %s named %s", parts, want, emberFeature)
	}
	// The die's field is its own: the base dice are typed by their damage type or by their key.
	base := func(dieSum int32) func(*playv1.RollDamageRequest) {
		return typedParts(&playv1.TypedPart{DamageType: fireType, Sum: 7}, &playv1.TypedPart{PartKey: die.GetKey(), Sum: dieSum})
	}
	if _, err := g.damage(t, g.ana, e, id, base(9)); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Errorf("a typed 9 on a d8 = %v, want invalid_argument", err)
	}
	if got := g.mustDamage(t, g.ana, e, id, base(5)).GetPendingDamage().GetAmount(); got != 12 {
		t.Errorf("damage = %d, want 7 and 5", got)
	}
}

// Decision 8: a cast with the die, the roll that took it undone, and the next roll of the cast takes it.
func TestTheUndoOfTheRollThatTookTheDieGivesItToTheNextRoll(t *testing.T) {
	t.Parallel()
	g := newOptionTableOf(t, rayWizard, dieEffect(""))
	e := g.optionFight(t)
	pending := g.capitaoRays(t, e, 15, 15, 2)
	g.undoes(t, "the roll that takes the die", func() {
		g.rollRay(t, e, pending[0].GetId(), []int{3, 4, 5}, 12, true)
	})
	g.wantDieOffered(t, e, true, pending[0].GetId(), pending[1].GetId())
	g.rollRay(t, e, pending[1].GetId(), []int{3, 4, 5}, 12, true)
	g.wantDieOffered(t, e, false, pending[0].GetId())
}

// Shield turns the first ray into a miss: the die waits for the next one.
func TestShieldAgainstARayLeavesTheDieForTheNext(t *testing.T) {
	t.Parallel()
	g := newOptionTableOf(t, rayWizard, dieEffect(""))
	_, e := monsterFightOn(t, g.armed, mageKey, "Mago")
	e = g.passTo(t, e, "Pensantus")
	g.rays(t, e, map[string]int32{"Mago": 1, "Goblin": 2}, []string{"Mago", "Goblin"}, []int{9, 15, 15})
	// The Mage can counter the cast, which holds it before any ray: it lets it through.
	counter := g.windowOf(t, g.master, playv1.ReactionKind_REACTION_KIND_COUNTERSPELL)
	if counter == nil {
		t.Fatal("the Mage has no Counterspell window")
	}
	g.mustAnswer(t, g.master, e, counter.GetId(), passAnswer)
	window := g.windowOf(t, g.master, playv1.ReactionKind_REACTION_KIND_SHIELD)
	if window == nil {
		t.Fatal("the Mage has no Shield window")
	}
	g.mustAnswer(t, g.master, e, window.GetId(), useAnswer(1))
	var ids []string
	for _, p := range g.mustOptions(t, g.ana, e, "Pensantus").GetPendingDamages() {
		if p.GetTargetId() == g.id(t, "Goblin") {
			ids = append(ids, p.GetId())
		}
	}
	if len(ids) != 2 {
		t.Fatalf("damages on the Goblin = %v, want two", ids)
	}
	g.wantDieOffered(t, e, true, ids...)
	g.rollRay(t, e, ids[0], []int{1, 1, 1}, 3, true)
	g.wantDieOffered(t, e, false, ids[1])
}

// A ticked die spends its use at the cast, also when every ray misses; not ticked, there is no die.
func TestAPaidDieSpendsItsUseAtTheCast(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		ticked bool
		faces  []int
		uses   int32
	}{
		{"ticked and every ray misses", true, []int{2, 2, 2}, 1},
		{"not ticked", false, []int{15, 2, 2}, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			paid := dieEffect("")
			paid.Resource = emberUses
			g := newOptionTableOf(t, rayWizard, emberResource(), paid)
			e := g.optionFight(t)
			var ticked []*playv1.SpellOptionChoice
			if tc.ticked {
				ticked = append(ticked, &playv1.SpellOptionChoice{Key: g.featureKey(t)})
			}
			pending := g.rays(t, e, capitaoShares, []string{"Capitão Goblin"}, tc.faces, ticked...)
			if got := g.usesLeft(t); got != tc.uses {
				t.Errorf("uses left = %d, want %d", got, tc.uses)
			}
			for _, p := range pending {
				g.wantDieOffered(t, e, false, p.GetId())
			}
		})
	}
}

// An area with a saving throw: one roll for every target, the die in it, halved with the rest.
func TestTheDieOfASpellWithASaveIsInTheOneRollAndHalved(t *testing.T) {
	t.Parallel()
	g := newOptionTableOf(t, rayWizard, dieEffect(""))
	e := g.optionFight(t)
	g.stand(t, map[string][2]int32{"Goblin": {5, 3}, "Capitão Goblin": {5, 2}})
	g.h.roller.queue(1, 20) // the Goblin fails, the Capitão passes
	cast := g.mustCast(t, g.ana, e, "Pensantus", burningHands, slotOfLevel(1), g.at(t, "Goblin", "Capitão Goblin"), noCastRoll)
	pending := cast.GetCast().GetPendingDamages()
	if len(pending) != 2 {
		t.Fatalf("pending damages = %v, want one for each target", pending)
	}
	g.wantDieOffered(t, e, true, pending[0].GetId(), pending[1].GetId())
	g.h.roller.queue(2, 2, 2, 5)
	res := g.mustDamage(t, g.ana, e, pending[0].GetId(), inAppDamage)
	if dieRollOf(res.GetPendingDamage().GetPartRolls(), g.featureKey(t)) == nil || res.GetPendingDamage().GetRoll() == nil {
		t.Errorf("the roll = %v, want the die in it", res.GetPendingDamage())
	}
	if cur, _, _ := g.hp(t, "Capitão Goblin"); cur != 27-5 {
		t.Errorf("the Capitão has %d PV, want %d: half of 11", cur, 27-5)
	}
	if _, _, defeated := g.hp(t, "Goblin"); !defeated {
		t.Error("the Goblin took 11 and is not defeated")
	}
}

func TestADieOfAnotherTypeOnASpellWithASaveIsADamageOfItsOwn(t *testing.T) {
	t.Parallel()
	g := newOptionTableOf(t, rayWizard, dieEffect(coldType))
	e := g.optionFight(t)
	cast, err := g.burn(t, e, 1)
	if err != nil {
		t.Fatalf("CastSpell() error = %v", err)
	}
	fire, cold := pendingOf(cast, fireType), pendingOf(cast, coldType)
	if fire.GetDiceCount() != 3 || fire.GetDiceSides() != 6 || cold.GetDiceCount() != 1 || cold.GetDiceSides() != 8 || cold.GetBonus() != 0 {
		t.Fatalf("pending damages = %v, want 3d6 of fire and 1d8 of cold", cast.GetCast().GetPendingDamages())
	}
	g.wantDieOffered(t, e, false, fire.GetId())
}

// A spell of two damage types: the die goes on the damage of its type, the first one's when it names none.
func TestTheDieGoesOnTheSpellsDamageOfItsType(t *testing.T) {
	t.Parallel()
	const bludgeoning = "damage-type:bludgeoning"
	for name, tc := range map[string]struct{ die, on, off string }{
		"no type":       {"", bludgeoning, coldType},
		"the other one": {coldType, coldType, bludgeoning},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			g := newOptionTableOf(t, iceWizard, dieEffect(tc.die))
			e := g.optionFight(t)
			g.h.roller.queue(1)
			cast := g.mustCast(t, g.ana, e, "Pensantus", iceStormSpell, slotOfLevel(4), g.at(t, "Goblin"), noCastRoll)
			if len(cast.GetCast().GetPendingDamages()) != 2 {
				t.Fatalf("pending damages = %v, want the two of Ice Storm", cast.GetCast().GetPendingDamages())
			}
			g.wantDieOffered(t, e, true, pendingOf(cast, tc.on).GetId())
			g.wantDieOffered(t, e, false, pendingOf(cast, tc.off).GetId())
		})
	}
}

func TestAHealAndADartNeverTakeTheDie(t *testing.T) {
	t.Parallel()
	t.Run("a healing roll", func(t *testing.T) {
		t.Parallel()
		g := newOptionTableOf(t, dieCleric, dieEffect(""))
		e := g.optionFight(t)
		g.stand(t, map[string][2]int32{"Toren": {6, 5}})
		cast := g.mustCast(t, g.ana, e, "Pensantus", cureWounds, slotOfLevel(1), g.at(t, "Toren"), noCastRoll)
		wantNoDie(t, g, e, cast)
	})
	t.Run("Magic Missile", func(t *testing.T) {
		t.Parallel()
		g := newOptionTableOf(t, rayWizard, dieEffect(""))
		e := g.optionFight(t)
		cast := g.mustCast(t, g.ana, e, "Pensantus", magicMissileSpell, slotOfLevel(1), []*playv1.SpellTarget{darts(g.armed, t, "Goblin", 3)}, noCastRoll)
		wantNoDie(t, g, e, cast)
	})
}

// wantNoDie checks that the cast opened damage and none of it asks for the die.
func wantNoDie(t *testing.T, g *optionTable, e *playv1.Encounter, cast *playv1.CastSpellResponse) {
	t.Helper()
	pending := cast.GetCast().GetPendingDamages()
	if len(pending) == 0 {
		t.Fatalf("the cast opened no damage: %v", cast.GetCast())
	}
	for _, p := range pending {
		g.wantDieOffered(t, e, false, p.GetId())
	}
}

// A lasting area's later rolls never take the die: the cast alone would have.
func TestTheLaterRollOfALastingAreaTakesNoDie(t *testing.T) {
	t.Parallel()
	g := newOptionTableOf(t, dieCleric, dieEffect(""))
	e := g.optionFight(t)
	// The area stays on the map only when the cast names its point: the caster's square.
	g.mustCast(t, g.ana, e, "Pensantus", spiritGuardiansSpell, slotOfLevel(3), nil, func(r *playv1.CastSpellRequest) {
		r.Area = &playv1.CastSpellRequest_Origin{Origin: at(5, 5)}
	})
	g.h.roller.queue(1, 1, 1, 1) // the Goblin's save, then 3d8
	g.passTo(t, e, "Goblin")
	if cur, _, _ := g.hp(t, "Goblin"); cur != 7-3 {
		t.Errorf("the Goblin has %d PV, want %d: 3d8 and no die", cur, 7-3)
	}
}

// halvedRoll is the damage of the target that passed its save, rolled first: the whole roll halved once, rounded down.
type halvedRoll struct {
	label  string
	start  func(t *testing.T, g *optionTable) *playv1.Encounter
	amount int32
	hp     int32
}

// Half for a save is on the damage of the roll's own target too: what lands on it and what its caster reads.
func TestTheTargetThatSavedAndIsRolledTakesHalfOfTheRollWithTheDie(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]halvedRoll{
		"no resistance, an odd total": {"Capitão Goblin", func(t *testing.T, g *optionTable) *playv1.Encounter {
			t.Helper()
			e := g.optionFight(t)
			g.stand(t, map[string][2]int32{"Goblin": {12, 8}, "Capitão Goblin": {5, 3}})
			return e
		}, 5, 27 - 5},
		"an NPC that resists the type": {"Veterano meio-dragão vermelho", func(t *testing.T, g *optionTable) *playv1.Encounter {
			t.Helper()
			_, e := monsterFightOn(t, g.armed, "monster:half-red-dragon-veteran", "Veterano meio-dragão vermelho")
			g.stand(t, map[string][2]int32{"Toren": {5, 3}, "Brisa": {5, 2}}) // off the cone to the Veteran
			return g.passTo(t, e, "Pensantus")
		}, 5, 65 - 2},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			g := newOptionTableOf(t, rayWizard, dieEffect(""))
			wantHalvedRoll(t, g, tc.start(t, g), tc)
		})
	}
}

func wantHalvedRoll(t *testing.T, g *optionTable, e *playv1.Encounter, tc halvedRoll) {
	t.Helper()
	g.h.roller.queue(20) // the target passes
	cast := g.mustCast(t, g.ana, e, "Pensantus", burningHands, slotOfLevel(1), g.at(t, tc.label), noCastRoll)
	g.h.roller.queue(2, 2, 2, 5) // 11, halved to 5
	res := g.mustDamage(t, g.ana, e, cast.GetCast().GetPendingDamages()[0].GetId(), inAppDamage)
	if got := res.GetPendingDamage().GetAmount(); got != tc.amount {
		t.Errorf("the caster reads %d, want %d", got, tc.amount)
	}
	if got := res.GetPendingDamage().GetRoll().GetTotal(); got != 11 {
		t.Errorf("the roll the caster reads totals %d, want the whole 11", got)
	}
	if cur, _, _ := g.hp(t, tc.label); cur != tc.hp {
		t.Errorf("%s has %d PV, want %d", tc.label, cur, tc.hp)
	}
}

// One roll for two targets: what each one lists after it, to the caster and to the master, holds the die its total counts.
func TestAGroupRollWithTheDieListsItInEveryTargetsDamage(t *testing.T) {
	t.Parallel()
	g := newOptionTableOf(t, rayWizard, dieEffect(""))
	e := g.optionFight(t)
	g.stand(t, map[string][2]int32{"Goblin": {12, 8}, "Toren": {5, 3}, "Brisa": {5, 2}})
	g.h.roller.queue(1, 1) // both fail
	cast := g.mustCast(t, g.ana, e, "Pensantus", burningHands, slotOfLevel(1), g.at(t, "Toren", "Brisa"), noCastRoll)
	pending := cast.GetCast().GetPendingDamages()
	g.h.roller.queue(2, 2, 2, 5)
	g.mustDamage(t, g.ana, e, pending[0].GetId(), inAppDamage)
	for who, u := range map[string]*user{"the caster": g.ana, "the master": g.master} {
		listed := g.mustOptions(t, u, e, "Pensantus").GetPendingDamages()
		if len(listed) != 2 {
			t.Fatalf("%s lists %v, want the two targets", who, listed)
		}
		for _, p := range listed {
			if diePartOf(p.GetParts(), g.featureKey(t)) == nil {
				t.Errorf("%s reads the damage of %s with %v, want the die among its parts", who, p.GetTargetId(), p.GetParts())
			}
		}
	}
}

// A save the master answers after the area's roll takes that roll, the die in it, halved when it passes.
func TestALateSaveLandsTheRollWithTheDie(t *testing.T) {
	t.Parallel()
	g := newOptionTableOf(t, optionCaster{class: "class:wizard", level: 5, subLevel: 2, cantrips: []string{fireBolt}, spells: []string{fireball}}, dieEffect(""))
	a, e := resistFightIn(t, g.armed, lichKey, "Draco")
	a.setHidden(t, e, "Draco")
	w := areaAt(t, a, fireball, 3)
	a.h.roller.queue(3, 3, 3, 3, 3, 3, 3, 3, 5) // 8d6 and the die
	a.rollGoblins(t, fire, inAppDamage)
	a.mustResist(t, w, "Draco")
	if n := a.landed(t, "Draco", fire, 29, 14, true); n != 1 || a.waiting(t, "Draco") != 0 {
		t.Errorf("landed = %d, waiting = %d; want 1 and 0: half of 29", n, a.waiting(t, "Draco"))
	}
}

// A readied cantrip is cast by its release, as the reaction: the die goes on its hit. The Capitão stands next to
// Pensantus, so the ray is at a disadvantage and takes two d20.
func TestAReadiedCantripTakesTheDie(t *testing.T) {
	t.Parallel()
	g := newOptionTableOf(t, rayWizard, dieEffect(""))
	e := g.castersFight(t, 1)
	g.mustReady(t, g.ana, g.readySpell(t, e, "Pensantus", fireBolt, 0, "Capitão Goblin"))
	e = g.mustEndTurn(t, g.master, e)
	w := g.mustFire(t, e, "Pensantus")
	g.h.roller.queue(19, 19)
	g.mustAnswer(t, g.ana, e, w.GetId(), useSpellAnswer)
	listed := g.mustOptions(t, g.ana, e, "Pensantus").GetPendingDamages()
	if len(listed) != 1 || diePartOf(listed[0].GetParts(), g.featureKey(t)) == nil {
		t.Fatalf("pending damages = %v, want the Fire Bolt's with the die", listed)
	}
	g.rollRay(t, e, listed[0].GetId(), []int{4, 5}, 9, true) // 1d10 and the die
	if cur, _, _ := g.hp(t, "Capitão Goblin"); cur != 27-9 {
		t.Errorf("the Capitão has %d PV, want %d", cur, 27-9)
	}
}

// The roll of the first ray that the master's check holds has the die already: the next ray is not offered it, waits for
// the answer as anything does, and is rolled without it. The answer lands the first ray with the die.
func TestAHeldDamageRollKeepsTheDie(t *testing.T) {
	t.Parallel()
	g := newOptionTableOf(t, rayWizard, dieEffect(""))
	e := g.optionFight(t)
	pending := g.capitaoRays(t, e, 15, 15, 2)
	g.setRules(t, enemyReactionsAlways)
	g.h.roller.queue(3, 4, 5)
	if held := g.mustDamage(t, g.ana, e, pending[0].GetId(), inAppDamage).GetPendingDamage(); held != nil {
		t.Fatalf("the first ray = %v, want its roll held for the master's check", held)
	}
	g.wantDieOffered(t, e, false, pending[1].GetId())
	_, err := g.damage(t, g.ana, e, pending[1].GetId(), inAppDamage)
	wantEncounterBlocked(t, err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_REACTION_PENDING)
	check := g.windowOf(t, g.master, playv1.ReactionKind_REACTION_KIND_MASTER_CHECK)
	if check == nil {
		t.Fatal("the master has no check of the held damage")
	}
	g.mustAnswer(t, g.master, e, check.GetId(), passAnswer)
	if cur, _, _ := g.hp(t, "Capitão Goblin"); cur != 27-12 {
		t.Errorf("the Capitão has %d PV, want %d: 2d6 and the die", cur, 27-12)
	}
	g.setRules(t, func(r *campaignsv1.TableRules) {
		r.EnemyReactions = campaignsv1.EnemyReactionsRule_ENEMY_REACTIONS_RULE_ONLY_WHEN_POSSIBLE
	})
	g.rollRay(t, e, pending[1].GetId(), []int{3, 4}, 7, false)
}

// A creature its player conjured attacks with its own attack: the player's options add nothing to it.
func TestTheCreaturesOwnAttackTakesNoDie(t *testing.T) {
	t.Parallel()
	druid := optionCaster{class: "class:druid", level: 5, subLevel: 2, cantrips: []string{}, spells: []string{conjureAnimals}}
	g := newOptionTableOf(t, druid, dieEffect(""))
	e := g.optionFight(t)
	g.mustCast(t, g.ana, e, "Pensantus", conjureAnimals, slotOfLevel(3), nil, func(r *playv1.CastSpellRequest) {
		r.Roll = &playv1.CastSpellRequest_D20Face{D20Face: 12}
		r.Summon = &playv1.SummonChoice{Option: 1, CreatureKeys: []string{direWolf, direWolf}}
	})
	g.stand(t, map[string][2]int32{"Lobo atroz 1": {6, 2}, "Lobo atroz 2": {12, 2}})
	e = g.passTo(t, e, "Lobo atroz 1")
	res := g.mustAttack(t, g.ana, e, "Lobo atroz 1", direWolfBite, "Goblin", d20(15))
	parts := res.GetPendingDamage().GetParts()
	if res.GetPendingDamage() == nil || diePartOf(parts, g.featureKey(t)) != nil {
		t.Errorf("the wolf's bite = %v, want its damage with no die", res.GetPendingDamage())
	}
}

// The answer of a cast lists each damage as the caster reads it right after: the parts, the die's among them. The
// same holds for the master casting for the player, who is the only other one that receives it.
func TestTheAnswerOfACastListsTheDiePartOfEachDamage(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		asMaster bool
		cast     func(t *testing.T, g *optionTable, e *playv1.Encounter, u *user) *playv1.CastSpellResponse
		damages  int
	}{
		"a spell with a save, by the player": {false, castBurningHandsOnTwo, 2},
		"a spell with a save, by the master": {true, castBurningHandsOnTwo, 2},
		"each ray of a spell, by the player": {false, castThreeRays, 3},
		"each ray of a spell, by the master": {true, castThreeRays, 3},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			g := newOptionTableOf(t, rayWizard, dieEffect(""))
			e := g.optionFight(t)
			g.stand(t, map[string][2]int32{"Goblin": {12, 8}, "Toren": {5, 3}, "Brisa": {5, 2}})
			u := g.ana
			if tc.asMaster {
				u = g.master
			}
			wantAnswerListsTheDie(t, g, e, u, tc.cast(t, g, e, u), tc.damages)
		})
	}
}

func castBurningHandsOnTwo(t *testing.T, g *optionTable, e *playv1.Encounter, u *user) *playv1.CastSpellResponse {
	t.Helper()
	g.h.roller.queue(1, 1) // both fail
	return g.mustCast(t, u, e, "Pensantus", burningHands, slotOfLevel(1), g.at(t, "Toren", "Brisa"), noCastRoll)
}

func castThreeRays(t *testing.T, g *optionTable, e *playv1.Encounter, u *user) *playv1.CastSpellResponse {
	t.Helper()
	g.h.roller.queue(15, 15, 15)
	return g.mustCast(t, u, e, "Pensantus", scorchingRay, slotOfLevel(2), rayTargets(t, g.armed, capitaoShares, "Capitão Goblin"), poolInApp)
}

// wantAnswerListsTheDie checks each damage of the answer against the one its reader lists in the turn's options.
func wantAnswerListsTheDie(t *testing.T, g *optionTable, e *playv1.Encounter, u *user, cast *playv1.CastSpellResponse, damages int) {
	t.Helper()
	answered := cast.GetCast().GetPendingDamages()
	if len(answered) != damages {
		t.Fatalf("pending damages of the answer = %v, want %d", answered, damages)
	}
	listed := g.mustOptions(t, u, e, "Pensantus").GetPendingDamages()
	for _, p := range answered {
		if diePartOf(p.GetParts(), g.featureKey(t)) == nil {
			t.Errorf("the answer's damage = %v, want the die among its parts", p)
		}
		i := slices.IndexFunc(listed, func(l *playv1.PendingDamage) bool { return l.GetId() == p.GetId() })
		if i < 0 || !proto.Equal(listed[i], p) {
			t.Errorf("the answer's damage = %v, the options list %v", p, listed)
		}
	}
}
