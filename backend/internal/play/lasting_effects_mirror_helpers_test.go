package play

import (
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// Mirror Image (RN-22, SRD 5.1): three illusory duplicates; a d20 of 6, 8 or 11 or more (with 3, 2
// or 1 left) sends an attack roll to a duplicate, whose armor class is 10 plus the caster's
// Dexterity modifier. These tests need the database (MEURPG_TEST_DATABASE_URL). The fixture is
// Toren, a level 5 fighter (+6 to hit, two attacks) with a battleaxe and a shortbow; Pensantus, a
// level 7 wizard (Dexterity 14, armor class 12 without Mage Armor); Brisa, a level 3 wizard.

const (
	mirrorKey    = "spell:mirror-image"
	reasonNoFace = playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_DUPLICATE_ROLL_NEEDED
)

// mirrorToren makes the level 5 fighter of the race: Strength 16 or 17, so +6 to hit either way.
func mirrorToren(t *testing.T, a *armed, race string) *charactersv1.Character {
	t.Helper()
	return a.caio.hero(t, a.campaignID, "Toren", "class:fighter", race, 5,
		&rulesv1.AbilityScores{Strength: 16, Dexterity: 13, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 8}, []string{battleaxe, shortbowKey}, nil)
}

// mirrorCasters makes Pensantus, who has Mirror Image, and Brisa, who has the spells that attack him.
func mirrorCasters(t *testing.T, a *armed) {
	t.Helper()
	mirrorCastersOf(t, a, "race:human")
}

// mirrorCastersOf is mirrorCasters with Brisa of the race given.
func mirrorCastersOf(t *testing.T, a *armed, race string) {
	t.Helper()
	own := []string{mirrorKey, veilKey, shieldSpell, mageArmorKey}
	a.pens = a.ana.caster(t, a.campaignID, "Pensantus", "class:wizard", "race:gnome", 7,
		&rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 16, Wisdom: 10, Charisma: 8}, nil, []string{fireBolt}, own, own)
	theirs := []string{scorchingRay, acidArrow, magicMissileSpell, holdPerson, burningHands}
	a.bri = a.bia.caster(t, a.campaignID, "Brisa", "class:wizard", race, 3,
		&rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 14, Intelligence: 16, Wisdom: 10, Charisma: 8}, nil, []string{fireBolt}, theirs, theirs)
}

func mirrorHeroes(t *testing.T) func(a *armed) {
	t.Helper()
	return func(a *armed) {
		a.toren = mirrorToren(t, a, "race:human")
		mirrorCasters(t, a)
	}
}

func newMirrorers(t *testing.T) *armed {
	t.Helper()
	return newArmedWith(t, mirrorHeroes(t))
}

// mirror has Pensantus, on his turn, cast Mirror Image.
func (a *armed) mirror(t *testing.T, e *playv1.Encounter) {
	t.Helper()
	a.mustCast(t, a.ana, e, "Pensantus", mirrorKey, slotOfLevel(2), nil, noCastRoll)
}

// mustMirror stops the test when the cast left no card: the rest means nothing without it.
func (a *armed) mustMirror(t *testing.T) *playv1.LastingEffect {
	t.Helper()
	card := cardOf(t, byLabel(t, a.get(t, a.master), "Pensantus"), mirrorKey)
	if card == nil {
		t.Fatalf("Pensantus has no card of %s after the cast", mirrorKey)
	}
	return card
}

// mirrorFight is the casters' fight with Mirror Image on Pensantus, at Toren's turn.
func (a *armed) mirrorFight(t *testing.T) *playv1.Encounter {
	t.Helper()
	e := a.castersFight(t, 1)
	a.mirror(t, e)
	a.mustMirror(t)
	return a.passTo(t, e, "Toren")
}

// duplicatesOn is the number on the card of Pensantus, as the master reads it (0 with no card).
func (a *armed) duplicatesOn(t *testing.T) int32 {
	t.Helper()
	card := cardOf(t, byLabel(t, a.get(t, a.master), "Pensantus"), mirrorKey)
	for _, m := range card.GetModifiers() {
		if m.GetKind() == playv1.EffectModifierKind_EFFECT_MODIFIER_KIND_DUPLICATES {
			return m.GetValue()
		}
	}
	return 0
}

func (a *armed) wantDuplicates(t *testing.T, what string, want int32) {
	t.Helper()
	if got := a.duplicatesOn(t); got != want {
		t.Errorf("%s: %d duplicates on the card, want %d", what, got, want)
	}
}

// typedBoth is a physical roll: the duplicates' d20 and the attack's.
func typedBoth(duplicate, attack int32) func(*playv1.RollAttackRequest) {
	return func(r *playv1.RollAttackRequest) {
		d20(attack)(r)
		r.DuplicateD20Face = duplicate
	}
}

// axePensantus is Toren's battleaxe on Pensantus with the two typed dice, by his player.
func (a *armed) axePensantus(t *testing.T, e *playv1.Encounter, duplicate, attack int32) *playv1.RollAttackResponse {
	t.Helper()
	return a.mustAttack(t, a.caio, e, "Toren", battleaxe, "Pensantus", typedBoth(duplicate, attack))
}

// torenAgain ends Toren's turn and comes back to it.
func (a *armed) torenAgain(t *testing.T, e *playv1.Encounter) *playv1.Encounter {
	t.Helper()
	e = a.passTo(t, e, "Pensantus")
	return a.passTo(t, e, "Toren")
}

// destroyDuplicates has Toren destroy n duplicates, two attacks a turn, and returns the combat on a
// turn of his that still has an attack.
func (a *armed) destroyDuplicates(t *testing.T, e *playv1.Encounter, n int32) *playv1.Encounter {
	t.Helper()
	for i := range n {
		if i > 0 && i%2 == 0 {
			e = a.torenAgain(t, e)
		}
		a.axePensantus(t, e, 20, 15)
	}
	if n > 0 && n%2 == 0 {
		e = a.torenAgain(t, e)
	}
	a.wantDuplicates(t, "after the setup", 3-n)
	return e
}

// wantStruck checks what the roll says of the duplicates.
func wantStruck(t *testing.T, what string, got *playv1.DuplicateRoll, struck, destroyed bool, left int32) {
	t.Helper()
	if got == nil {
		t.Errorf("%s: no duplicate_roll", what)
		return
	}
	if got.GetStruck() != struck || got.GetDestroyed() != destroyed || got.GetLeft() != left {
		t.Errorf("%s: duplicate_roll = struck %v, destroyed %v, left %d; want %v, %v, %d", what, got.GetStruck(), got.GetDestroyed(), got.GetLeft(), struck, destroyed, left)
	}
}

// wantFace checks the face, the number needed and where the die came from.
func wantFace(t *testing.T, what string, got *playv1.DuplicateRoll, face, needed int32, physical bool) {
	t.Helper()
	if got.GetFace() != face || got.GetNeeded() != needed || got.GetPhysical() != physical {
		t.Errorf("%s: duplicate_roll = face %d, needed %d, physical %v; want %d, %d, %v", what, got.GetFace(), got.GetNeeded(), got.GetPhysical(), face, needed, physical)
	}
}

// newestAttack is the latest attack line of the log as u reads it (the log lists the newest first).
func (a *armed) newestAttack(t *testing.T, u *user, e *playv1.Encounter) *playv1.CombatLogEntry {
	t.Helper()
	for _, l := range logEntries(a.log(t, u, e)) {
		if l.GetKind() == playv1.CombatLogKind_COMBAT_LOG_KIND_ATTACK {
			return l
		}
	}
	t.Fatal("the log has no attack line")
	return nil
}

// hideCard is the master hiding the card from the players.
func (a *armed) hideCard(t *testing.T, e *playv1.Encounter, effectID string) {
	t.Helper()
	if _, err := a.master.lasting.SetLastingEffectVisibility(t.Context(), connect.NewRequest(&playv1.SetLastingEffectVisibilityRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), IdempotencyKey: newKey(), EffectId: effectID,
		PlayerVisible: false, Audience: playv1.EffectAudience_EFFECT_AUDIENCE_ALL,
	})); err != nil {
		t.Fatalf("SetLastingEffectVisibility() error = %v", err)
	}
}

// wantOthersRead checks that a player who does not own Pensantus reads the label of his effect and no card of it.
func (a *armed) wantOthersRead(t *testing.T, key, label string) {
	t.Helper()
	seen := byLabel(t, a.get(t, a.caio), "Pensantus")
	labels := seen.GetEffectLabels()
	if len(labels) != 1 || labels[0].GetTextPt() != label || cardOf(t, seen, key) != nil {
		t.Errorf("another player reads labels %v and card %v, want %q and no card", labels, cardOf(t, seen, key), label)
	}
}
