package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// Barkskin (SRD 5.1): while the caster concentrates, up to 1 hour, the creature touched never has
// an armor class below 16. The floor is on the final number: armor, shield, cover and spells count
// inside it, never on top of it. These tests need the database (MEURPG_TEST_DATABASE_URL). The
// fixture is Toren, a level 5 fighter with no armor (armor class 12); Pensantus, a level 7 wizard
// with Shield, Mage Armor and Acid Arrow (12, or 10 with Dexterity 10); Brisa, a level 5 druid (11).

const (
	barkKey   = "spell:barkskin"
	barkFloor = 16
	barkCard  = "CA mínima 16"
	barkLabel = "Pele de Árvore"
)

// barkHeroes makes the three heroes; dex is Pensantus's Dexterity (14 for armor class 12).
func barkHeroes(t *testing.T, dex int32) func(a *armed) {
	t.Helper()
	return func(a *armed) {
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:fighter", "race:human", 5,
			&rulesv1.AbilityScores{Strength: 16, Dexterity: 13, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 8}, []string{battleaxe}, nil)
		spells := []string{shieldSpell, mageArmorKey, acidArrow}
		a.pens = a.ana.caster(t, a.campaignID, "Pensantus", "class:wizard", "race:gnome", 7,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: dex, Constitution: 12, Intelligence: 16, Wisdom: 10, Charisma: 8}, nil, []string{fireBolt}, spells, spells)
		a.bri = a.bia.caster(t, a.campaignID, "Brisa", "class:druid", "race:human", 5,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 12, Constitution: 14, Intelligence: 10, Wisdom: 16, Charisma: 8}, nil, nil, nil, []string{barkKey})
	}
}

func newBarkers(t *testing.T) *armed {
	t.Helper()
	return newArmedWith(t, barkHeroes(t, 14))
}

// barkskin has Brisa, on her turn, cast Barkskin on the combatant.
func (a *armed) barkskin(t *testing.T, e *playv1.Encounter, label string) *playv1.Encounter {
	t.Helper()
	e = a.passTo(t, e, "Brisa")
	a.mustCast(t, a.bia, e, "Brisa", barkKey, slotOfLevel(2), a.at(t, label), noCastRoll)
	return e
}

// mustBark stops the test when the cast left no card: the rest means nothing without it.
func (a *armed) mustBark(t *testing.T, label string) *playv1.LastingEffect {
	t.Helper()
	card := cardOf(t, byLabel(t, a.get(t, a.master), label), barkKey)
	if card == nil {
		t.Fatalf("%s has no card of %s after the cast", label, barkKey)
	}
	return card
}

// barkFight is the casters' fight with Barkskin on the combatant.
func (a *armed) barkFight(t *testing.T, label string) *playv1.Encounter {
	t.Helper()
	e := a.barkskin(t, a.castersFight(t, 1), label)
	a.mustBark(t, label)
	return e
}

// mustBarkOut has Brisa cast it outside a combat on c and stops the test without the floor.
func (a *armed) mustBarkOut(t *testing.T, c *charactersv1.Character) *playv1.OutsideCast {
	t.Helper()
	cast := a.mustCastOut(t, a.bia, a.bri, barkKey, slotOfLevel(2), false, []*charactersv1.Character{c}).GetCast()
	if got := a.vitals(t, c).GetArmorClassMin(); got != barkFloor {
		t.Fatalf("%s's vitals say armor_class_min %d after the cast, want %d", c.GetName(), got, barkFloor)
	}
	return cast
}

// goblinSwings brings the Goblin's next turn and has it attack the target with a typed d20 (+4).
func (a *armed) goblinSwings(t *testing.T, e *playv1.Encounter, target string, face int32) *playv1.AttackRoll {
	t.Helper()
	e = a.passTo(t, e, "Pensantus")
	e = a.passTo(t, e, "Goblin")
	return a.mustAttack(t, a.master, e, "Goblin", sword, target, d20(face)).GetRoll()
}

// wantSwing checks the armor class the master reads the attack was compared with, and its outcome.
func wantSwing(t *testing.T, what string, roll *playv1.AttackRoll, ac int32, hits bool) {
	t.Helper()
	if got := roll.GetTargetArmorClass(); got != ac {
		t.Errorf("%s: a total of %d was compared with armor class %d, want %d", what, roll.GetD20().GetTotal(), got, ac)
	}
	want := playv1.AttackOutcome_ATTACK_OUTCOME_MISS
	if hits {
		want = playv1.AttackOutcome_ATTACK_OUTCOME_HIT
	}
	if got := roll.GetOutcome(); got != want {
		t.Errorf("%s: a total of %d: outcome = %v, want %v", what, roll.GetD20().GetTotal(), got, want)
	}
}

// wantFloorOn checks what the user reads as armor_class_min of the combatant.
func (a *armed) wantFloorOn(t *testing.T, u *user, who, label string, want int32) {
	t.Helper()
	if got := byLabel(t, a.get(t, u), label).GetArmorClassMin(); got != want {
		t.Errorf("%s reads armor_class_min %d on %s, want %d", who, got, label, want)
	}
}

// wantBarkCard checks the card says the floor, in its number and in its words.
func wantBarkCard(t *testing.T, card *playv1.LastingEffect) {
	t.Helper()
	found := slices.ContainsFunc(card.GetModifiers(), func(m *playv1.EffectModifier) bool {
		return m.GetKind() == playv1.EffectModifierKind_EFFECT_MODIFIER_KIND_MIN_AC && m.GetValue() == barkFloor
	})
	if !found {
		t.Errorf("the card's modifiers = %v, want a minimum armor class of %d", card.GetModifiers(), barkFloor)
	}
	if !slices.Contains(card.GetTagsPt(), barkCard) && !slices.Contains(card.GetChangesPt(), barkCard) {
		t.Errorf("the card = tags %q, changes %q; want %q", card.GetTagsPt(), card.GetChangesPt(), barkCard)
	}
}

func (a *armed) dropBark(t *testing.T, e *playv1.Encounter) {
	t.Helper()
	if _, err := a.bia.combat.EndConcentration(t.Context(), connect.NewRequest(&playv1.EndConcentrationRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, "Brisa"), IdempotencyKey: newKey(),
	})); err != nil {
		t.Fatalf("EndConcentration() error = %v", err)
	}
}
