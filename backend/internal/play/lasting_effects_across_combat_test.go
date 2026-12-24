package play

import (
	"slices"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// The lasting spells across the end of a combat (RN-22): what is left on the character, what the next combat shows, and what
// a rest ends. Toren is a level 5 fighter; Pensantus a level 7 wizard; Brisa a level 5 druid with Barkskin.

type spellAcross struct {
	name, key, caster, bearer string
	slot                      int32
	rounds                    int32
	concentrates              bool
	kind                      string // the modifier the stored effect keeps, "" for the condition alone
}

func spellsAcross() []spellAcross {
	return []spellAcross{
		{"Invisibilidade", veilKey, "Pensantus", "Toren", 2, 600, true, ""},
		{"Invisibilidade Maior", greaterVeilKey, "Pensantus", "Toren", 4, 10, true, ""},
		{"Nublar", blurKey, "Pensantus", "Pensantus", 2, 10, true, rules.ModifierAttackedDisadvantage},
		{"Arma Mágica", magicWeaponKey, "Pensantus", "Toren", 2, 600, true, rules.ModifierWeaponBonus},
		{"Pele de Árvore", barkKey, "Brisa", "Toren", 2, 600, true, rules.ModifierMinAC},
		{"Proteção", protectionKey, "Pensantus", "Toren", 1, 100, true, rules.ModifierAttackedDisadvantage},
		{"Patas de Aranha", spiderClimbKey, "Pensantus", "Toren", 2, 600, true, rules.ModifierClimbAsWalk},
		{"Reflexos", mirrorKey, "Pensantus", "Pensantus", 2, 10, false, rules.ModifierDuplicates},
	}
}

func newAcrossParty(t *testing.T) *armed {
	t.Helper()
	return newArmedWith(t, func(a *armed) {
		a.toren = mirrorToren(t, a, "race:human")
		spells := []string{veilKey, greaterVeilKey, blurKey, magicWeaponKey, protectionKey, spiderClimbKey, mirrorKey}
		a.pens = a.ana.caster(t, a.campaignID, "Pensantus", "class:wizard", "race:gnome", 7,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 16, Wisdom: 10, Charisma: 8}, nil, []string{fireBolt}, spells, spells)
		a.bri = a.bia.caster(t, a.campaignID, "Brisa", "class:druid", "race:human", 5,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 12, Constitution: 14, Intelligence: 10, Wisdom: 16, Charisma: 8}, nil, nil, nil, []string{barkKey})
	})
}

// castAndEnd casts the spell in a combat and ends the combat; Reflexos loses one duplicate to Toren first.
func (a *armed) castAndEnd(t *testing.T, sp spellAcross) {
	t.Helper()
	e := a.castersFight(t, 1)
	e = a.passTo(t, e, sp.caster)
	var targets []*playv1.SpellTarget
	if sp.key != blurKey && sp.key != mirrorKey {
		targets = a.at(t, sp.bearer)
	}
	edit := noCastRoll
	if sp.key == magicWeaponKey {
		edit = onWeapon(battleaxe)
	}
	a.mustCast(t, map[string]*user{"Pensantus": a.ana, "Brisa": a.bia}[sp.caster], e, sp.caster, sp.key, slotOfLevel(sp.slot), targets, edit)
	if cardOf(t, byLabel(t, a.get(t, a.master), sp.bearer), sp.key) == nil {
		t.Fatalf("%s has no card of %s after the cast", sp.bearer, sp.key)
	}
	if sp.key == mirrorKey {
		e = a.passTo(t, e, "Toren")
		e = a.destroyDuplicates(t, e, 1)
	}
	a.endCombat(t, e)
}

func (a *armed) characterIDOf(bearer string) string {
	if bearer == "Pensantus" {
		return a.pens.GetId()
	}
	return a.toren.GetId()
}

// wantStored checks the record of the effect on the character: its concentration mark, clock and modifiers.
func (a *armed) wantStored(t *testing.T, sp spellAcross) {
	t.Helper()
	var concentrates bool
	var seconds *int32
	var body []byte
	if err := a.h.pool.QueryRow(t.Context(), `SELECT concentration, seconds_left, modifiers FROM character_effects WHERE character_id = $1 AND source_key = $2`,
		a.characterIDOf(sp.bearer), sp.key).Scan(&concentrates, &seconds, &body); err != nil {
		t.Fatalf("read the effect on %s: %v", sp.bearer, err)
	}
	if concentrates != sp.concentrates || seconds == nil || *seconds != sp.rounds*rules.SecondsPerRound {
		t.Errorf("the stored effect = concentration %v, seconds %v; want %v and %d", concentrates, seconds, sp.concentrates, sp.rounds*rules.SecondsPerRound)
	}
	mods := modifiersOf(body)
	i := slices.IndexFunc(mods, func(m rules.EffectModifier) bool { return m.Kind == sp.kind })
	if sp.kind != "" && i < 0 {
		t.Fatalf("the stored modifiers = %v, want %s", mods, sp.kind)
	}
	if sp.key == mirrorKey && mods[i].Value != 2 {
		t.Errorf("the stored duplicates = %d, want the 2 left", mods[i].Value)
	}
	if sp.key == magicWeaponKey && (mods[i].Value != 1 || mods[i].WeaponKey != battleaxe) {
		t.Errorf("the stored weapon bonus = %v, want +1 on the battleaxe", mods[i])
	}
}

func TestTheLastingSpellsAcrossTheEndOfACombat(t *testing.T) {
	t.Parallel()
	for _, sp := range spellsAcross() {
		t.Run(sp.name, func(t *testing.T) {
			t.Parallel()
			a := newAcrossParty(t)
			a.castAndEnd(t, sp)
			a.wantStored(t, sp)
			var casts int
			if err := a.h.pool.QueryRow(t.Context(), `SELECT count(*) FROM spell_casts WHERE campaign_id = $1`, a.campaignID).Scan(&casts); err != nil {
				t.Fatalf("count the casts: %v", err)
			}
			// fix/concentration-and-falling changes this for the spells that concentrate: it keeps a running cast of each.
			if casts != 0 {
				t.Errorf("%d casts are running after the combat, want none", casts)
			}
			a.wantInTheNextCombat(t, sp)
		})
	}
}

func (a *armed) wantInTheNextCombat(t *testing.T, sp spellAcross) {
	t.Helper()
	e := a.castersFight(t, 1)
	card := cardOf(t, byLabel(t, a.get(t, a.master), sp.bearer), sp.key)
	if card == nil {
		t.Fatalf("the next combat has no card of %s on %s", sp.key, sp.bearer)
	}
	if card.GetRoundsLeft() != sp.rounds || card.GetConcentration() != sp.concentrates {
		t.Errorf("the next combat's card = %d rounds, concentration %v; want %d and %v", card.GetRoundsLeft(), card.GetConcentration(), sp.rounds, sp.concentrates)
	}
	// fix/concentration-and-falling changes this for the spells that concentrate: the caster concentrates on the spell again.
	if got := byLabel(t, a.get(t, a.master), sp.caster).GetConcentrationSpell(); got != "" {
		t.Errorf("%s concentrates on %q in the next combat, want nothing", sp.caster, got)
	}
	switch sp.key {
	case mirrorKey:
		a.wantDuplicates(t, "in the next combat", 2)
	case magicWeaponKey:
		e = a.passTo(t, e, "Toren")
		wantLine(t, "in the next combat", a.mustOptions(t, a.caio, e, "Toren"), sheetLine(t, a.toren, battleaxe), 1)
	}
}

// Every one of them lasts an hour or less: the short rest ends it, and so does the long one.
func TestARestEndsTheLastingSpellsAfterACombat(t *testing.T) {
	t.Parallel()
	for _, sp := range spellsAcross() {
		for name, kind := range map[string]playv1.RestKind{"short": playv1.RestKind_REST_KIND_SHORT, "long": playv1.RestKind_REST_KIND_LONG} {
			t.Run(sp.name+"/"+name, func(t *testing.T) {
				t.Parallel()
				a := newAcrossParty(t)
				a.castAndEnd(t, sp)
				if n := a.effectRows(t, a.characterIDOf(sp.bearer), sp.key); n != 1 {
					t.Fatalf("%d rows before the rest, want 1", n)
				}
				a.rest(t, kind)
				if n := a.effectRows(t, a.characterIDOf(sp.bearer), sp.key); n != 0 {
					t.Errorf("%d rows after the rest, want none", n)
				}
			})
		}
	}
}
