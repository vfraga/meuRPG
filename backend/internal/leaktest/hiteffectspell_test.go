package leaktest

import (
	"testing"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// The damage a marked_target table spell adds to the caster's spell attacks, with the save it asks of the target. Toren,
// a wizard here, marks a skeleton and hits it with a beam (Fire Bolt) or with a ray of Scorching Ray. The die, its dice, the
// sentence, the DC and the NPC's save are the master's and the caster's player's (RN-10), as for a weapon hit
// (hiteffect_test.go): Ana reads no part of the damage, no line of the save and none of the numbers. Each row has the twin
// whose audience is all players.

const (
	spellHitIntelligence = 20 // Toren's modifier +5, with the proficiency +3: the spell save DC is 16
	spellHitDC           = 8 + 3 + 5

	beamSpell = "spell:fire-bolt"
	raySpell  = "spell:scorching-ray"
)

// markHitSpell makes Toren a wizard with a marked_target table spell that adds 4d12 to his hits, spell attacks included,
// and returns its key.
func (rt *rollsTable) markHitSpell(name string, audience rulesv1.TableEffectAudience) string {
	ctx := rt.t.Context()
	entry := must(rt.master.table.CreateTableEntry(ctx, rq(&rulesv1.CreateTableEntryRequest{
		CampaignId: rt.campaign, Body: &rulesv1.CreateTableEntryRequest_TableSpell{TableSpell: &rulesv1.TableSpell{
			NamePt: name, Level: 1, SchoolKey: "school:evocation",
			CastingTime:   &rulesv1.TableSpellCastingTime{Unit: rulesv1.CastingTimeUnit_CASTING_TIME_UNIT_BONUS_ACTION, Amount: 1},
			Range:         &rulesv1.TableSpellRange{Kind: rulesv1.SpellRangeKind_SPELL_RANGE_KIND_RANGED, DistanceFt: 60},
			Duration:      &rulesv1.TableSpellDuration{Kind: rulesv1.SpellDurationKind_SPELL_DURATION_KIND_TIMED, Amount: 1, Unit: rulesv1.SpellDurationUnit_SPELL_DURATION_UNIT_MINUTE, UpTo: true},
			Components:    &rulesv1.TableSpellComponents{Verbal: true},
			Concentration: true,
			ClassKeys:     []string{"class:wizard"}, DescPt: []string{"Uma magia da mesa."},
			Target: &rulesv1.TableSpellTarget{Kind: rulesv1.TableSpellTargetKind_TABLE_SPELL_TARGET_KIND_CREATURE},
			Effect: &rulesv1.TableSpellEffect{Visibility: audience, Modifiers: []*rulesv1.TableEffectModifier{{
				Kind: rulesv1.TableEffectModifierKind_TABLE_EFFECT_MODIFIER_KIND_WEAPON_HIT_DAMAGE, Trigger: rulesv1.TableHitTrigger_TABLE_HIT_TRIGGER_MARKED_TARGET,
				Die: hitEffectSides, Dice: hitEffectDice, MaxDice: hitEffectDice + 6, SpellAttacks: true,
				Save: "wis", OnFailConditions: []string{"condition:frightened"}, ConditionDuration: rulesv1.TableHitConditionDuration_TABLE_HIT_CONDITION_DURATION_UNTIL_SPELL_END,
			}}},
		}},
	}))).GetEntry()
	sheet := rt.toren.GetSheet()
	full := sheet.GetFull()
	full.Classes = []*charactersv1.ClassLevel{{ClassKey: "class:wizard", Level: 5}}
	full.FeatureChoiceKeys, full.CantripKeys = nil, []string{beamSpell}
	full.KnownSpellKeys, full.PreparedSpellKeys = []string{entry.GetKey(), raySpell}, []string{entry.GetKey(), raySpell}
	full.BaseScores.Intelligence = spellHitIntelligence
	rt.toren = must(rt.master.characters.UpdateCharacter(ctx, rq(&charactersv1.UpdateCharacterRequest{
		CampaignId: rt.campaign, CharacterId: rt.toren.GetId(), Revision: rt.toren.GetRevision(), Name: rt.toren.GetName(), Sheet: sheet,
	}))).GetCharacter()
	return entry.GetKey()
}

// hasHitDie says the parts of a damage that waits list the effect's part with its dice.
func hasHitDie(parts []*playv1.DamagePart, key string) bool {
	for _, p := range parts {
		if p.GetKey() == key && p.GetDiceCount() == hitEffectDice && p.GetDiceSides() == hitEffectSides {
			return true
		}
	}
	return false
}

// castDamage is the damage of the leveled spell's line in the log, as p reads it.
func (rt *rollsTable) castDamage(p *person) *playv1.CombatLogDamage {
	for _, r := range rt.logOf(p).GetRounds() {
		for _, en := range r.GetEntries() {
			if en.GetKind() != playv1.CombatLogKind_COMBAT_LOG_KIND_SPELL_CAST {
				continue
			}
			for _, tg := range en.GetSpell().GetTargets() {
				if tg.GetDamage() != nil {
					return tg.GetDamage()
				}
			}
		}
	}
	return nil
}

// spellHitTable plays the hit of a spell attack on the marked skeleton, a ray (leveled) or a beam, and asks every read
// after each step. hidden says the effect's audience is its owner's alone.
func spellHitTable(t *testing.T, leveled, hidden bool) {
	t.Helper()
	var key, name string
	audience := rulesv1.TableEffectAudience_TABLE_EFFECT_AUDIENCE_PUBLIC
	if hidden {
		audience = rulesv1.TableEffectAudience_TABLE_EFFECT_AUDIENCE_OWNER
	}
	rt := newRollsTableWith(t, func(rt *rollsTable) {
		name = rt.secrets.public(kindHitEffectName)
		key = rt.markHitSpell(name, audience)
	})
	w, caio, ana := rt.world, rt.caio, rt.ana
	rt.buildRows()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("the table: %v", r)
		}
	}()
	w.secrets.id(kindHitEffectKey, key, caio, ana)
	w.secrets.add(&canary{needle: effectNote, kind: kindHitEffectNote, readers: names([]*person{caio})})
	w.secrets.add(&canary{needle: itoa(hitEffectSides), kind: kindHitEffectSides, numeric: true, value: hitEffectSides, fields: []string{"dice_sides"}, readers: names([]*person{caio})})
	w.secrets.add(&canary{needle: itoa(hitEffectDice), kind: kindHitEffectDice, numeric: true, value: hitEffectDice, fields: []string{"dice_count"}, readers: names([]*person{caio})})
	w.secrets.add(&canary{needle: itoa(spellHitDC), kind: kindHitEffectDC, numeric: true, value: spellHitDC, fields: []string{"dc"}})

	rt.toTurn(labelToren)
	mark := must(caio.combat.CastSpell(t.Context(), rq(&playv1.CastSpellRequest{
		CampaignId: w.campaign, EncounterId: rt.encounter.GetId(), CasterId: rt.ids[labelToren], SpellKey: key, Slot: &playv1.SpellSlot{Level: 1},
		Targets:        []*playv1.SpellTarget{{CombatantId: rt.ids["Esqueleto"]}},
		IdempotencyKey: newKey(), Roll: &playv1.CastSpellRequest_RollInApp{RollInApp: true},
	})))
	rt.keepReply(t, caio, "the mark", mark)
	rt.ask(t, "the skeleton is marked")
	rt.endTurn(caio)
	rt.toTurn(labelToren)

	pendingID := rt.hitBySpellAttack(t, leveled)
	rt.ask(t, "the hit waits for its damage")
	rt.wantWaitingDie(t, pendingID, key)
	rt.rollSpellHit(t, leveled, pendingID)
	rt.ask(t, "the damage is rolled")
	rt.wantSaveLines(t, key, name)
	if leveled {
		rt.wantRayLine(t)
		return
	}
	rt.wantBeamLine(t, key)
}

// hitBySpellAttack is Toren's hit on the marked skeleton, a ray or a beam, and answers its pending damage.
func (rt *rollsTable) hitBySpellAttack(t *testing.T, leveled bool) string {
	t.Helper()
	if !leveled {
		hit := rt.mustAttack(rt.caio, labelToren, beamSpell, "Esqueleto", []int32{19, 19}, nil)
		rt.keepReply(t, rt.caio, "the beam", hit)
		return hit.GetPendingDamage().GetId()
	}
	rt.dice.ScriptFor(t, 20, 19, 19, 1, 1, 1, 1) // the skeleton is beside him: two d20 a ray, and only the first hits
	ray := must(rt.caio.combat.CastSpell(t.Context(), rq(&playv1.CastSpellRequest{
		CampaignId: rt.campaign, EncounterId: rt.encounter.GetId(), CasterId: rt.ids[labelToren], SpellKey: raySpell, Slot: &playv1.SpellSlot{Level: 2},
		Targets:        []*playv1.SpellTarget{{CombatantId: rt.ids["Esqueleto"], Darts: 3}},
		IdempotencyKey: newKey(), Roll: &playv1.CastSpellRequest_RollInApp{RollInApp: true},
	})))
	rt.keepReply(t, rt.caio, "the rays", ray)
	if len(ray.GetCast().GetPendingDamages()) != 1 {
		t.Fatalf("the rays = %v, want one hit", ray.GetCast())
	}
	return ray.GetCast().GetPendingDamages()[0].GetId()
}

// wantWaitingDie is the part while it waits: the master's and Toren's player's (the positive control).
func (rt *rollsTable) wantWaitingDie(t *testing.T, pendingID, key string) {
	t.Helper()
	for who, p := range map[string]*person{"the master": rt.master, "Caio": rt.caio} {
		var parts []*playv1.DamagePart
		for _, pd := range rt.optionsOf(p, labelToren).GetPendingDamages() {
			if pd.GetId() == pendingID {
				parts = pd.GetParts()
			}
		}
		if !hasHitDie(parts, key) {
			t.Errorf("%s reads the parts %v, want the effect's with its dice", who, parts)
		}
	}
}

// rollSpellHit rolls the damage in the app, and with it the skeleton's save.
func (rt *rollsTable) rollSpellHit(t *testing.T, leveled bool, pendingID string) {
	t.Helper()
	sides := 10
	if leveled {
		sides = 6
	}
	rt.dice.ScriptFor(t, sides, 1, 1)
	rt.dice.ScriptFor(t, hitEffectSides, 1, 1, 1, 1) // the dice stay low: the skeleton lives, and so its save is rolled
	rt.dice.ScriptFor(t, 20, hitEffectSaveFace)
	rolled := rt.damage(rt.caio, pendingID, func(r *playv1.RollDamageRequest) {
		r.ExtrasChosen, r.Roll = true, &playv1.RollDamageRequest_RollInApp{RollInApp: true}
	})
	rt.keepReply(t, rt.caio, "the damage", rolled)
}

// wantSaveLines are the lines of the save: the master's with the DC, Toren's without the NPC's numbers, none for Ana.
func (rt *rollsTable) wantSaveLines(t *testing.T, key, name string) {
	t.Helper()
	lines := rt.saveLines(rt.master)
	if len(lines) != 1 || lines[0].GetHitRider().GetDc() != spellHitDC || lines[0].GetKey() != key || lines[0].GetKeyNamePt() != name {
		t.Fatalf("the master reads %v, want the save line with its DC and the spell: the canaries are unreachable", lines)
	}
	if got := rt.saveLines(rt.caio); len(got) != 1 || got[0].GetHitRider().GetDc() != 0 || got[0].GetHitRider().GetD20() != 0 {
		t.Errorf("Caio reads the save lines %v, want his own with no NPC number", got)
	}
	if got := rt.saveLines(rt.ana); len(got) != 0 {
		t.Errorf("Ana reads %d save lines of Toren's hit, want none", len(got))
	}
}

// wantRayLine is the spell's line: the master reads its dice, Ana no die and no part.
func (rt *rollsTable) wantRayLine(t *testing.T) {
	t.Helper()
	if d := rt.castDamage(rt.master); d.GetRoll() == nil {
		t.Errorf("the master reads the spell's damage %v, want its dice (the positive control)", d)
	}
	if d := rt.castDamage(rt.ana); d == nil || d.GetRoll() != nil || len(d.GetParts()) != 0 {
		t.Errorf("Ana reads the spell's damage %v, want it with no die and no part", d)
	}
}

// wantBeamLine is the beam's line: the part with its dice for the master and Toren's player, no part for Ana.
func (rt *rollsTable) wantBeamLine(t *testing.T, key string) {
	t.Helper()
	for who, p := range map[string]*person{"the master": rt.master, "Caio": rt.caio} {
		if line := rt.attackLine(p, labelToren, "Esqueleto"); line == nil || !hasHitEffectPart(line.GetDamage().GetParts(), key, hitEffectDice) {
			t.Errorf("%s reads the line %v, want the part of the effect with its dice (the positive control)", who, line)
		}
	}
	if line := rt.attackLine(rt.ana, labelToren, "Esqueleto"); line == nil || len(line.GetDamage().GetParts()) != 0 {
		t.Errorf("Ana reads the line %v, want the damage with no part", line)
	}
}

func TestABeamsHitEffectOfAnOwnersSpellIsTheAttackersAndTheMastersAlone(t *testing.T) {
	spellHitTable(t, false, true)
}

func TestABeamsHitEffectOfAPublicSpellKeepsItsNumbersFromThePlayers(t *testing.T) {
	spellHitTable(t, false, false)
}

func TestARaysHitEffectOfAnOwnersSpellIsTheAttackersAndTheMastersAlone(t *testing.T) {
	spellHitTable(t, true, true)
}

func TestARaysHitEffectOfAPublicSpellKeepsItsNumbersFromThePlayers(t *testing.T) {
	spellHitTable(t, true, false)
}
