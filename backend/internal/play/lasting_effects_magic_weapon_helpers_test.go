package play

import (
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// Magic Weapon (RN-22, SRD 5.1): while the caster concentrates, a weapon that is not magical yet
// gives +1 to its attack and damage (+2 from a 4th level slot, +3 from a 6th) and counts as magical.
// These tests need the database (MEURPG_TEST_DATABASE_URL). The fixture is Toren, a level 5 fighter
// with a battleaxe and a shortbow; Pensantus, a level 11 wizard with the spell; Brisa, a level 3
// wizard with the spell and a rapier.

const (
	magicWeaponKey   = "spell:magic-weapon"
	unarmedKey       = "attack:unarmed-strike"
	reasonIneligible = playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_WEAPON_NOT_ELIGIBLE
)

// armedSheet creates a fighter with these weapons; tweak changes the sheet before it is saved.
func (u *user) armedSheet(t *testing.T, campaignID, name string, kind charactersv1.CharacterKind, weapons []string, tweak func(*charactersv1.FullSheet)) *charactersv1.Character {
	t.Helper()
	full := &charactersv1.FullSheet{
		BaseScores: abilities(16, 12, 14, 10, 8), RaceKey: "race:human",
		Classes: []*charactersv1.ClassLevel{classLevel("class:fighter", 5, "")}, WeaponKeys: weapons,
	}
	if tweak != nil {
		tweak(full)
	}
	res, err := u.characters.CreateCharacter(t.Context(), connect.NewRequest(&charactersv1.CreateCharacterRequest{
		CampaignId: campaignID, Kind: kind, Name: name, Sheet: &charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Full{Full: full}},
	}))
	if err != nil {
		t.Fatalf("CreateCharacter(%s) error = %v", name, err)
	}
	return res.Msg.GetCharacter()
}

// weaponCasters makes Pensantus and Brisa, both with Magic Weapon.
func weaponCasters(t *testing.T, a *armed) {
	t.Helper()
	spells := []string{magicWeaponKey}
	a.pens = weaponCaster(t, a)
	a.bri = a.bia.caster(t, a.campaignID, "Brisa", "class:wizard", "race:human", 3, weaponScores(), []string{rapier}, []string{fireBolt}, spells, spells)
}

// weaponDruid is Brisa as a level 5 druid with a quarterstaff.
func weaponDruid(t *testing.T, a *armed) *charactersv1.Character {
	t.Helper()
	return a.bia.hero(t, a.campaignID, "Brisa", "class:druid", "race:human", 5,
		&rulesv1.AbilityScores{Strength: 12, Dexterity: 12, Constitution: 14, Intelligence: 10, Wisdom: 16, Charisma: 8}, []string{quarterstaffKey}, nil)
}

// weaponCaster is Pensantus alone, for a party whose Brisa is not a caster.
func weaponCaster(t *testing.T, a *armed) *charactersv1.Character {
	t.Helper()
	spells := []string{magicWeaponKey}
	return a.ana.caster(t, a.campaignID, "Pensantus", "class:wizard", "race:gnome", 11, weaponScores(), nil, []string{fireBolt}, spells, spells)
}

func weaponScores() *rulesv1.AbilityScores {
	return &rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 14, Intelligence: 16, Wisdom: 10, Charisma: 8}
}

// newWeaponParty is the fixture above; tweak changes Toren's sheet.
func newWeaponParty(t *testing.T, weapons []string, tweak func(*charactersv1.FullSheet)) *armed {
	t.Helper()
	return newArmedWith(t, func(a *armed) {
		a.toren = a.caio.armedSheet(t, a.campaignID, "Toren", charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, weapons, tweak)
		weaponCasters(t, a)
	})
}

func newEnchanters(t *testing.T) *armed {
	t.Helper()
	return newWeaponParty(t, []string{battleaxe, shortbowKey}, nil)
}

func onWeapon(key string) func(*playv1.CastSpellRequest) {
	return func(r *playv1.CastSpellRequest) { r.WeaponKey = key }
}

func outsideOnWeapon(key string) func(*playv1.CastSpellOutsideCombatRequest) {
	return func(r *playv1.CastSpellOutsideCombatRequest) { r.WeaponKey = key }
}

// enchant has Pensantus, on his turn, cast Magic Weapon on the bearer's weapon, and stops the test
// when the cast left no card.
func (a *armed) enchant(t *testing.T, e *playv1.Encounter, slot int32, bearer, weapon string) {
	t.Helper()
	a.mustCast(t, a.ana, e, "Pensantus", magicWeaponKey, slotOfLevel(slot), a.at(t, bearer), onWeapon(weapon))
	a.mustMagic(t, bearer)
}

// mustMagic stops the test when the bearer has no card of the spell: the rest means nothing without it.
func (a *armed) mustMagic(t *testing.T, bearer string) *playv1.LastingEffect {
	t.Helper()
	card := cardOf(t, byLabel(t, a.get(t, a.master), bearer), magicWeaponKey)
	if card == nil {
		t.Fatalf("%s has no card of %s after the cast", bearer, magicWeaponKey)
	}
	return card
}

func (a *armed) magicCardOn(t *testing.T, bearer string) *playv1.LastingEffect {
	t.Helper()
	return cardOf(t, byLabel(t, a.get(t, a.master), bearer), magicWeaponKey)
}

// sheetLine is the attack line of the weapon as the sheet derives it, with no spell.
func sheetLine(t *testing.T, c *charactersv1.Character, key string) *rulesv1.Attack {
	t.Helper()
	for _, at := range c.GetDerived().GetAttacks() {
		if at.GetKey() == key {
			return at
		}
	}
	t.Fatalf("fixture: %s has no attack of %s", c.GetName(), key)
	return nil
}

// wantLine checks that the option of the weapon is the sheet's line plus the bonus.
func wantLine(t *testing.T, what string, o *playv1.GetTurnOptionsResponse, base *rulesv1.Attack, plus int32) {
	t.Helper()
	got := attackOption(o, base.GetKey()).GetAttack()
	if got == nil {
		t.Errorf("%s: no attack option of %s", what, base.GetKey())
		return
	}
	if got.GetAttackBonus() != base.GetAttackBonus()+plus || got.GetDamageDice().GetBonus() != base.GetDamageDice().GetBonus()+plus {
		t.Errorf("%s: %s attacks at %+d and damages with %+d, want %+d and %+d", what, base.GetKey(),
			got.GetAttackBonus(), got.GetDamageDice().GetBonus(), base.GetAttackBonus()+plus, base.GetDamageDice().GetBonus()+plus)
	}
	if v := base.GetVersatileDamageDice(); v != nil && got.GetVersatileDamageDice().GetBonus() != v.GetBonus()+plus {
		t.Errorf("%s: %s in two hands damages with %+d, want %+d", what, base.GetKey(), got.GetVersatileDamageDice().GetBonus(), v.GetBonus()+plus)
	}
}

// setWeapons is the master changing the weapons of a character's sheet.
func (a *armed) setWeapons(t *testing.T, c *charactersv1.Character, keys ...string) {
	t.Helper()
	got, err := a.master.characters.GetCharacter(t.Context(), connect.NewRequest(&charactersv1.GetCharacterRequest{CampaignId: a.campaignID, CharacterId: c.GetId()}))
	if err != nil {
		t.Fatalf("GetCharacter() error = %v", err)
	}
	cur := got.Msg.GetCharacter()
	sheet := proto.CloneOf(cur.GetSheet())
	sheet.GetFull().WeaponKeys = keys
	if _, err := a.master.characters.UpdateCharacter(t.Context(), connect.NewRequest(&charactersv1.UpdateCharacterRequest{
		CampaignId: a.campaignID, CharacterId: cur.GetId(), Revision: cur.GetRevision(), Name: cur.GetName(), Sheet: sheet,
	})); err != nil {
		t.Fatalf("UpdateCharacter(%s) error = %v", cur.GetName(), err)
	}
}
