package characters

import (
	"encoding/json"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"

	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/characters/charactersdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

func chillRider() *rulesv1.TableEffect {
	return &rulesv1.TableEffect{
		Type: "hit_rider", Lasts: "start_of_holder_turn", DurationRounds: "2",
		HitEffect: &rulesv1.TableSpellEffect{
			PlayerLabelPt: "Frio nos Ossos",
			Modifiers: []*rulesv1.TableEffectModifier{{
				Kind: rulesv1.TableEffectModifierKind_TABLE_EFFECT_MODIFIER_KIND_ATTACK_DISADVANTAGE, ExceptSource: true,
			}},
		},
	}
}

// The fields of a hit_rider's lasting effect reach the rules from the stored TableEffect.
func TestTheFieldsOfAHitEffectReachTheRules(t *testing.T) {
	t.Parallel()
	raw, err := json.Marshal(tableEffectsOf([]*rulesv1.TableEffect{chillRider()}))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"lasts":"start_of_holder_turn"`, `"duration_rounds":"2"`, `"hit_effect":{`, `"except_source":true`, `Frio nos Ossos`} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("effect = %s, want %s", raw, want)
		}
	}
}

// The rider of the sheet names the effect its hit leaves, for the combat to offer.
func TestTheSheetsHitRiderKeepsItsEffectKey(t *testing.T) {
	t.Parallel()
	got := hitRidersOf(rules.Derived{HitRiders: []rules.HitRider{{Key: "feature:x@mesa", EffectKey: "feature:x@mesa#hit1"}}})
	if len(got) != 1 || got[0].EffectKey != "feature:x@mesa#hit1" {
		t.Errorf("riders = %+v", got)
	}
}

// A pack file of the table keeps the three fields: exported and imported, the entry is the same.
func TestAHitEffectSurvivesAPackFile(t *testing.T) {
	t.Parallel()
	body := &rulesv1.TableSubclass{NamePt: "Guardião", Levels: []*rulesv1.TableSubclassLevel{{Level: 3, Features: []*rulesv1.TableFeature{{Effects: []*rulesv1.TableEffect{chillRider()}}}}}}
	pack := &rulesv1.TableContentPack{Format: PackFormat, Version: PackVersion, Entries: []*rulesv1.TableEntry{{
		Key: "subclass:guardiao@mesa", Kind: rulesv1.TableContentKind_TABLE_CONTENT_KIND_SUBCLASS,
		Body: &rulesv1.TableEntry_TableSubclass{TableSubclass: body},
	}}}
	file, err := storeJSON.Marshal(pack)
	if err != nil {
		t.Fatal(err)
	}
	read, unknown, err := readImportRequest(&rulesv1.ImportTableContentRequest{Mode: rulesv1.TableImportMode_TABLE_IMPORT_MODE_APPLY, PackJson: file})
	if err != nil {
		t.Fatal(err)
	}
	entries, violations := checkPack(read, unknown)
	if len(violations) != 0 || len(entries) != 1 || !proto.Equal(entries[0].body, body) {
		t.Errorf("entries = %v, violations = %v, want the body back", entries, violations)
	}
}

// A stored feature keeps the three fields, and a player does not read the label of the effect.
func TestAHitEffectIsStoredWholeAndItsLabelIsTheMasters(t *testing.T) {
	t.Parallel()
	body := &rulesv1.TableSubclass{Levels: []*rulesv1.TableSubclassLevel{{Level: 3, Features: []*rulesv1.TableFeature{{Effects: []*rulesv1.TableEffect{chillRider()}}}}}}
	raw, err := storeJSON.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	back := &rulesv1.TableSubclass{}
	if err := loadJSON.Unmarshal(raw, back); err != nil || !proto.Equal(back, body) {
		t.Fatalf("round trip = %v, %v; want %v", back, err, body)
	}
	seen := forPlayer(entryRow{kind: rulesv1.TableContentKind_TABLE_CONTENT_KIND_SUBCLASS, body: body}, nil, nil)
	ef := seen.body.(*rulesv1.TableSubclass).GetLevels()[0].GetFeatures()[0].GetEffects()[0]
	if ef.GetHitEffect().GetPlayerLabelPt() != "" || ef.GetHitEffect() == nil {
		t.Errorf("a player reads %v", ef)
	}
	if chill := body.GetLevels()[0].GetFeatures()[0].GetEffects()[0]; chill.GetHitEffect().GetPlayerLabelPt() == "" {
		t.Error("the master's entry lost its label")
	}
}

// markedForSpells is a table spell whose marked_target damage rides on spell attacks too.
func markedForSpells() *rulesv1.TableSpell {
	m := weaponHitModifier()
	m.SpellAttacks = true
	return effectTestSpell("Alvo de teste", &rulesv1.TableSpellEffect{Modifiers: []*rulesv1.TableEffectModifier{m}})
}

// spell_attacks reaches the rules, and a stored modifier without the key reads as no.
func TestSpellAttacksOfAHitModifierReachesTheRules(t *testing.T) {
	t.Parallel()
	body := markedForSpells()
	raw, err := storeJSON.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"spell_attacks":`) {
		t.Errorf("stored = %s, want the key spell_attacks", raw)
	}
	back := &rulesv1.TableSpell{}
	if err := loadJSON.Unmarshal(raw, back); err != nil || !proto.Equal(back, body) {
		t.Fatalf("round trip = %v, %v; want %v", back, err, body)
	}
	if !tableSpellEffectOf(back.GetEffect()).Modifiers[0].SpellAttacks {
		t.Error("spell_attacks is lost on the way to the rules")
	}
	old := &rulesv1.TableSpellEffect{}
	if err := loadJSON.Unmarshal([]byte(`{"modifiers":[{"kind":"TABLE_EFFECT_MODIFIER_KIND_WEAPON_HIT_DAMAGE","trigger":"TABLE_HIT_TRIGGER_MARKED_TARGET"}]}`), old); err != nil {
		t.Fatal(err)
	}
	if tableSpellEffectOf(old).Modifiers[0].SpellAttacks {
		t.Error("a modifier without the key reads as yes")
	}
}

// A pack file of the table keeps spell_attacks: exported and imported, the spell is the same.
func TestSpellAttacksSurvivesAPackFile(t *testing.T) {
	t.Parallel()
	body := markedForSpells()
	pack := &rulesv1.TableContentPack{Format: PackFormat, Version: PackVersion, Entries: []*rulesv1.TableEntry{{
		Key: "spell:alvo-de-teste@mesa", Kind: rulesv1.TableContentKind_TABLE_CONTENT_KIND_SPELL,
		Body: &rulesv1.TableEntry_TableSpell{TableSpell: body},
	}}}
	file, err := storeJSON.Marshal(pack)
	if err != nil {
		t.Fatal(err)
	}
	read, unknown, err := readImportRequest(&rulesv1.ImportTableContentRequest{Mode: rulesv1.TableImportMode_TABLE_IMPORT_MODE_APPLY, PackJson: file})
	if err != nil {
		t.Fatal(err)
	}
	entries, violations := checkPack(read, unknown)
	if len(violations) != 0 || len(entries) != 1 || !proto.Equal(entries[0].body, body) {
		t.Errorf("entries = %v, violations = %v, want the body back", entries, violations)
	}
}

// A refusal of spell_attacks names the modifier's own field in the request.
func TestSpellAttacksIsRefusedAtItsFieldOfTheRequest(t *testing.T) {
	t.Parallel()
	const key = "spell:alvo-de-teste@mesa"
	body := markedForSpells()
	body.Concentration = true
	body.Effect.Modifiers[0].Trigger = rulesv1.TableHitTrigger_TABLE_HIT_TRIGGER_NEXT_HIT
	srd, err := rules.LoadSRD()
	if err != nil {
		t.Fatal(err)
	}
	_, err = srd.With(rules.Overlay{Spells: []rules.TableSpell{tableSpellOf(rules.TableEntry{Key: key, NamePT: body.GetNamePt()}, body)}})
	if err == nil {
		t.Fatal("accepted")
	}
	idx := overlayIndex{"spells": {{kind: rulesv1.TableContentKind_TABLE_CONTENT_KIND_SPELL, row: charactersdb.CampaignContent{ContentKey: key}}}}
	v := violationsOf(err, idx, key)
	if len(v) != 1 || v[0].GetField() != "table_spell.effect.modifiers[0].spell_attacks" {
		t.Errorf("violations = %v", v)
	}
}
