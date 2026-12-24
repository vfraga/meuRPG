package leaktest

import (
	"testing"

	"google.golang.org/protobuf/proto"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	"github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1/charactersv1connect"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// The damage of another type a table feature adds to a cantrip (Attack.bonus_parts, and the part of the hit).
// The amount and the feature's name are read by the caster's player (Ana) and the master alone: the other
// player (Caio) and the table screen read neither, in the sheet, the turn options, the replies or the log.
//
// The canaries: the feature's name, and the amount, searched as a number in the fields that carry a part's amount.

const (
	cantripBonusAmount = 37

	kindCantripBonusName   = "cantrip-bonus-name"
	kindCantripBonusAmount = "cantrip-bonus-amount"
)

// cantripBonusCaster makes Ana's character a wizard whose table subclass adds cold damage to her cantrips.
func (rt *rollsTable) cantripBonusCaster(name string) {
	rt.cantripCasterWith(name, &rulesv1.TableEffect{Type: "spell_modifier", AppliesTo: "cantrip", SpellChange: "bonus_damage", Value: itoa(cantripBonusAmount), DamageType: "damage-type:cold"})
}

// cantripCasterWith is cantripBonusCaster with the subclass's effect.
func (rt *rollsTable) cantripCasterWith(name string, effect *rulesv1.TableEffect) {
	ctx := rt.t.Context()
	entry := must(rt.master.table.CreateTableEntry(ctx, rq(&rulesv1.CreateTableEntryRequest{
		CampaignId: rt.campaign, Body: &rulesv1.CreateTableEntryRequest_TableSubclass{TableSubclass: &rulesv1.TableSubclass{
			NamePt: "Guardiã do Gelo", ClassKey: "class:wizard", DescPt: []string{"Uma subclasse da mesa."},
			Levels: []*rulesv1.TableSubclassLevel{{Level: 2, Features: []*rulesv1.TableFeature{{
				NamePt: name, DescPt: []string{"Uma opção de magia."},
				Effects: []*rulesv1.TableEffect{effect},
			}}}},
		}},
	}))).GetEntry()
	sheet := rt.pens.GetSheet()
	full := sheet.GetFull()
	full.Classes = []*charactersv1.ClassLevel{{ClassKey: "class:wizard", Level: 3, Subclass: &charactersv1.ClassLevel_SubclassKey{SubclassKey: entry.GetKey()}}}
	full.CantripKeys = []string{"spell:fire-bolt"}
	full.BaseScores.Intelligence = 16
	rt.pens = must(rt.master.characters.UpdateCharacter(ctx, rq(&charactersv1.UpdateCharacterRequest{
		CampaignId: rt.campaign, CharacterId: rt.pens.GetId(), Revision: rt.pens.GetRevision(), Name: rt.pens.GetName(), Sheet: sheet,
	}))).GetCharacter()
}

func TestACantripsBonusOfAnotherTypeIsTheCastersAndTheMastersAlone(t *testing.T) {
	var name string
	rt := newRollsTableWith(t, func(rt *rollsTable) {
		name = rt.secrets.marker(kindCantripBonusName, rt.ana)
		rt.cantripBonusCaster(name)
	})
	w, m, caio, ana := rt.world, rt.master, rt.caio, rt.ana
	rt.buildRows()
	rt.rows = append(rt.rows, read{
		procedure: charactersv1connect.CharacterServiceGetCharacterProcedure, label: "Ana's character", allow: onlyAna,
		req: func(w *world) proto.Message {
			return &charactersv1.GetCharacterRequest{CampaignId: w.campaign, CharacterId: w.pens.GetId()}
		},
	})
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("the table: %v", r)
		}
	}()
	w.secrets.add(&canary{
		needle: itoa(cantripBonusAmount), kind: kindCantripBonusAmount, numeric: true, value: cantripBonusAmount,
		fields: []string{"amount", "flat"}, readers: names([]*person{ana}),
	})
	for _, label := range []string{labelToren, labelPens, "Lobo"} {
		w.secrets.id("cantrip-bonus-combatant", rt.ids[label], ana, caio)
	}

	rt.toTurn(labelPens)
	rt.ask(t, "the caster's turn")

	hit := rt.mustAttack(ana, labelPens, "spell:fire-bolt", "Lobo", []int32{19, 19}, nil) // a hostile creature within 5 feet: disadvantage, two dice
	rt.keepReply(t, ana, "the hit", hit)
	if hit.GetPendingDamage() == nil {
		t.Fatalf("the attack = %v, want a hit", hit.GetRoll())
	}
	rt.ask(t, "the hit waits for its damage")

	w.dice.ScriptFor(t, 10, 5)
	rolled := rt.damage(ana, hit.GetPendingDamage().GetId(), func(r *playv1.RollDamageRequest) {
		r.Roll = &playv1.RollDamageRequest_RollInApp{RollInApp: true}
	})
	rt.keepReply(t, ana, "the damage", rolled)
	rt.ask(t, "the damage is rolled")

	// The positive control: the caster and the master read the part; the other player reads the line without it.
	for who, p := range map[string]*person{"the master": m, "Ana": ana} {
		if line := rt.attackLine(p, labelPens, "Lobo"); line == nil || len(line.GetDamage().GetParts()) != 2 || line.GetDamage().GetParts()[1].GetFlat() != cantripBonusAmount {
			t.Errorf("%s reads the line %v, want the fire dice and the cold part", who, line)
		}
	}
	if line := rt.attackLine(caio, labelPens, "Lobo"); line == nil || len(line.GetDamage().GetParts()) != 0 {
		t.Errorf("Caio reads the line %v, want the damage with no part", line)
	}
	t.Run("canaries are reachable", func(t *testing.T) { checkCanariesAreReachable(t, w, rt.got) })
}

// The same for a die of bonus damage: its part, with the feature's name, is the caster's and the master's.
func TestACantripsBonusDieIsTheCastersAndTheMastersAlone(t *testing.T) {
	var name string
	rt := newRollsTableWith(t, func(rt *rollsTable) {
		name = rt.secrets.marker(kindCantripBonusName, rt.ana)
		rt.cantripCasterWith(name, &rulesv1.TableEffect{Type: "spell_modifier", AppliesTo: "cantrip", SpellChange: "bonus_damage", Dice: "1", DiceSides: 8, DamageType: "damage-type:cold"})
	})
	w, m, caio, ana := rt.world, rt.master, rt.caio, rt.ana
	rt.buildRows()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("the table: %v", r)
		}
	}()
	for _, label := range []string{labelToren, labelPens, "Lobo"} {
		w.secrets.id("cantrip-bonus-combatant", rt.ids[label], ana, caio)
	}
	rt.toTurn(labelPens)
	hit := rt.mustAttack(ana, labelPens, "spell:fire-bolt", "Lobo", []int32{19, 19}, nil)
	rt.keepReply(t, ana, "the hit", hit)
	if hit.GetPendingDamage() == nil {
		t.Fatalf("the attack = %v, want a hit", hit.GetRoll())
	}
	rt.ask(t, "the hit waits for its damage")

	w.dice.ScriptFor(t, 10, 5)
	w.dice.ScriptFor(t, 8, 3)
	rolled := rt.damage(ana, hit.GetPendingDamage().GetId(), func(r *playv1.RollDamageRequest) {
		r.Roll = &playv1.RollDamageRequest_RollInApp{RollInApp: true}
	})
	rt.keepReply(t, ana, "the damage", rolled)
	rt.ask(t, "the damage is rolled")

	for who, p := range map[string]*person{"the master": m, "Ana": ana} {
		if line := rt.attackLine(p, labelPens, "Lobo"); line == nil || len(line.GetDamage().GetParts()) != 2 || line.GetDamage().GetParts()[1].GetDiceSides() != 8 {
			t.Errorf("%s reads the line %v, want the fire dice and the cold die", who, line)
		}
	}
	if line := rt.attackLine(caio, labelPens, "Lobo"); line == nil || len(line.GetDamage().GetParts()) != 0 {
		t.Errorf("Caio reads the line %v, want the damage with no part", line)
	}
	t.Run("canaries are reachable", func(t *testing.T) { checkCanariesAreReachable(t, w, rt.got) })
}
