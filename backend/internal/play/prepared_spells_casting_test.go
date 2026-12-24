package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// A casting under way finishes although its spell left the prepared list since (SRD 5.1: the list was checked when
// the casting started), and a new casting of the spell is refused. These tests need the database.

// startLong starts a long casting of Brisa's (on Toren, or on herself for Detect Magic) and returns its id.
func (a *armed) startLong(t *testing.T, spell string, slot *playv1.SpellSlot, ritual bool) string {
	t.Helper()
	targets := []*charactersv1.Character{a.toren}
	if spell == detectMagicKey {
		targets = nil // it reaches the caster alone
	}
	return a.mustCastOut(t, a.bia, a.bri, spell, slot, ritual, targets).GetCast().GetId()
}

func (a *armed) wantFinished(t *testing.T, id string, level2Used int32) *playv1.OutsideCast {
	t.Helper()
	done, err := a.finish(t, a.master, id)
	if err != nil {
		t.Fatalf("ConfirmCastTimePassed() error = %v", err)
	}
	v := a.vitals(t, a.bri)
	if done.GetCast().GetStatus() == playv1.OutsideCastStatus_OUTSIDE_CAST_STATUS_CASTING || usedSlots(v, 1) != 0 || usedSlots(v, 2) != level2Used {
		t.Errorf("status %v, slots used %d/%d; want the casting over and 0/%d", done.GetCast().GetStatus(), usedSlots(v, 1), usedSlots(v, 2), level2Used)
	}
	return done.GetCast()
}

func TestACastingUnderWayFinishesAfterTheOwnerTakesTheSpellOut(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		spell  string
		slot   *playv1.SpellSlot
		ritual bool
		used   int32
	}{
		{"a 10-minute casting with a slot", prayerKey, slotOfLevel(2), false, 1},
		{"a ritual", detectMagicKey, nil, true, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a := newCastingParty(t)
			a.longRest(t)
			id := a.startLong(t, tc.spell, tc.slot, tc.ritual)
			a.savePrepared(t, a.bia, a.bri.GetId(), tc.spell)
			a.hurt(t, a.toren, 20)
			a.h.roller.queue(4, 4)
			cast := a.wantFinished(t, id, tc.used)
			// The class's numbers: 2d8 at the slot's level, rolled 4 and 4, plus Wisdom +3.
			if tc.spell == prayerKey && (cast.GetDiceCount() != 2 || cast.GetRollTotal() != 11) {
				t.Errorf("roll = %d dice for %d, want 2 dice for 11", cast.GetDiceCount(), cast.GetRollTotal())
			}
		})
	}
}

func TestACastingUnderWayFinishesAfterTheMasterTakesTheSpellOut(t *testing.T) {
	t.Parallel()
	a := newCastingParty(t)
	id := a.startLong(t, prayerKey, slotOfLevel(2), false)
	a.takeOut(t, a.bri.GetId(), prayerKey)
	a.wantFinished(t, id, 1)
}

func TestANewCastingOfASpellTakenOutIsRefused(t *testing.T) {
	t.Parallel()
	a := newCastingParty(t)
	a.takeOut(t, a.bri.GetId(), prayerKey)
	a.takeOut(t, a.bri.GetId(), detectMagicKey)
	targets := []*charactersv1.Character{a.toren}
	_, err := a.castOut(t, a.bia, a.bri, prayerKey, slotOfLevel(2), false, targets)
	wantRefusal(t, "a new casting with a slot", err, connect.CodeInvalidArgument, "spell_key is not one of the caster's spells")
	_, err = a.castOut(t, a.bia, a.bri, detectMagicKey, nil, true, targets)
	wantCastingBlocked(t, "a new ritual", err, playv1.CastingBlockedReason_CASTING_BLOCKED_REASON_CLASS_CANNOT_RITUAL)
}

func TestACastingUnderWayStillNeedsAFreeSlot(t *testing.T) {
	t.Parallel()
	a := newCastingParty(t)
	id := a.startLong(t, prayerKey, slotOfLevel(2), false)
	a.takeOut(t, a.bri.GetId(), prayerKey)
	if _, err := a.master.play.AdjustCharacterVitals(t.Context(), connect.NewRequest(&playv1.AdjustCharacterVitalsRequest{
		CampaignId: a.campaignID, CharacterId: a.bri.GetId(), IdempotencyKey: newKey(), ExpectedRevision: a.master.revisionOf(t, a.campaignID, a.bri.GetId()),
		SpellSlotsUsed: []*playv1.SpellSlotsUsed{{Level: 2, Used: 2}},
	})); err != nil {
		t.Fatalf("AdjustCharacterVitals() error = %v", err)
	}
	_, err := a.finish(t, a.master, id)
	wantCastingBlocked(t, "finish with no free slot", err, playv1.CastingBlockedReason_CASTING_BLOCKED_REASON_NO_SLOT)
}

// The master edits Brisa into a fighter: no class of the sheet could cast the spell any more.
func TestACastingUnderWayIsRefusedWhenItsClassIsGone(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		spell  string
		slot   *playv1.SpellSlot
		ritual bool
		msg    string
	}{
		{"with a slot", prayerKey, slotOfLevel(2), false, "spell_key is not one of the caster's spells"},
		{"a ritual", detectMagicKey, nil, true, "the character cannot cast this spell as a ritual"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a := newCastingParty(t)
			id := a.startLong(t, tc.spell, tc.slot, tc.ritual)
			a.bri = a.editSheet(t, a.bri, func(s *charactersv1.FullSheet) {
				s.Classes = []*charactersv1.ClassLevel{classLevel("class:fighter", 3, "")}
				s.CantripKeys, s.PreparedSpellKeys = nil, nil
			})
			_, err := a.finish(t, a.master, id)
			wantRefusal(t, "finish with the class gone", err, connect.CodeInvalidArgument, tc.msg)
		})
	}
}

// editSheet has the master save the character's sheet after edit, and returns the saved character.
func (a *armed) editSheet(t *testing.T, who *charactersv1.Character, edit func(*charactersv1.FullSheet)) *charactersv1.Character {
	t.Helper()
	got, err := a.master.characters.GetCharacter(t.Context(), connect.NewRequest(&charactersv1.GetCharacterRequest{CampaignId: a.campaignID, CharacterId: who.GetId()}))
	if err != nil {
		t.Fatalf("GetCharacter() error = %v", err)
	}
	c := got.Msg.GetCharacter()
	sheet := c.GetSheet().GetFull()
	edit(sheet)
	res, err := a.master.characters.UpdateCharacter(t.Context(), connect.NewRequest(&charactersv1.UpdateCharacterRequest{
		CampaignId: a.campaignID, CharacterId: c.GetId(), Revision: c.GetRevision(), Name: c.GetName(),
		Sheet: &charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Full{Full: sheet}},
	}))
	if err != nil {
		t.Fatalf("UpdateCharacter(%s) error = %v", c.GetName(), err)
	}
	return res.Msg.GetCharacter()
}

// tableSpellKey creates the table's spell and returns its key.
func (a *armed) tableSpellKey(t *testing.T, s *rulesv1.TableSpell) string {
	t.Helper()
	res, err := a.master.table.CreateTableEntry(t.Context(), connect.NewRequest(&rulesv1.CreateTableEntryRequest{
		CampaignId: a.campaignID, Body: &rulesv1.CreateTableEntryRequest_TableSpell{TableSpell: s},
	}))
	if err != nil {
		t.Fatalf("CreateTableEntry(%s) error = %v", s.GetNamePt(), err)
	}
	return res.Msg.GetEntry().GetKey()
}

// A ritual started as the character's own finishes with the class's numbers, not with those of a ritual-only grant of
// the same spell (Charisma -1, where Wisdom is +3), only because the list changed.
func TestARitualUnderWayDoesNotFinishThroughAGrantAfterTheListChanged(t *testing.T) {
	t.Parallel()
	a := newCastingParty(t)
	rite := tableSpell("Prece do Rito", 1, "class:cleric", rulesv1.SpellRangeKind_SPELL_RANGE_KIND_TOUCH, tableTarget(rulesv1.TableSpellTargetKind_TABLE_SPELL_TARGET_KIND_CREATURE))
	rite.Ritual, rite.Heal = true, &rulesv1.TableSpellHeal{Dice: "1d8", AddsModifier: true}
	key := a.tableSpellKey(t, rite)
	feat, err := a.master.table.CreateTableEntry(t.Context(), connect.NewRequest(&rulesv1.CreateTableEntryRequest{
		CampaignId: a.campaignID, Body: &rulesv1.CreateTableEntryRequest_TableFeat{TableFeat: &rulesv1.TableFeat{
			NamePt: "Rito de teste", DescPt: []string{"Um dom de teste."},
			Effects: []*rulesv1.TableEffect{{Type: "granted_spell", Spell: key, Ability: "cha", RitualOnly: true}},
		}},
	}))
	if err != nil {
		t.Fatalf("CreateTableEntry(feat) error = %v", err)
	}
	a.bri = a.editSheet(t, a.bri, func(s *charactersv1.FullSheet) {
		s.PreparedSpellKeys = append(s.PreparedSpellKeys, key)
		s.FeatKeys = []string{feat.Msg.GetEntry().GetKey()}
	})
	id := a.startLong(t, key, nil, true)
	a.takeOut(t, a.bri.GetId(), key)
	a.hurt(t, a.toren, 20)
	a.h.roller.queue(5)
	if got := a.wantFinished(t, id, 0).GetRollTotal(); got != 8 {
		t.Errorf("healing = %d, want 8 (5 and the Wisdom modifier)", got)
	}
}

// A ritual from the grimoire finishes too when the master takes the spell out of it meanwhile, and the summon, which
// reads the sheet again, brings the familiar.
func TestAFamiliarRitualUnderWayFinishesAfterTheMasterTakesItFromTheGrimoire(t *testing.T) {
	t.Parallel()
	a := newCastingParty(t)
	a.pens = a.editSheet(t, a.pens, func(s *charactersv1.FullSheet) { s.KnownSpellKeys = append(s.KnownSpellKeys, findFamiliar) })
	id := a.mustCastOut(t, a.ana, a.pens, findFamiliar, nil, true, nil).GetCast().GetId()
	a.pens = a.editSheet(t, a.pens, func(s *charactersv1.FullSheet) {
		s.KnownSpellKeys = slices.DeleteFunc(s.KnownSpellKeys, func(k string) bool { return k == findFamiliar })
	})
	done, err := a.finish(t, a.master, id, func(r *playv1.ConfirmCastTimePassedRequest) {
		r.Summon = &playv1.SummonChoice{CreatureKeys: []string{"monster:owl"}}
	})
	if err != nil {
		t.Fatalf("ConfirmCastTimePassed() error = %v", err)
	}
	made := a.mustCreatures(t, a.master, a.pens)
	if done.GetCast().GetStatus() == playv1.OutsideCastStatus_OUTSIDE_CAST_STATUS_CASTING || len(made) != 1 || made[0].GetMonsterKey() != "monster:owl" {
		t.Errorf("status %v, creatures %v; want the ritual over and the owl", done.GetCast().GetStatus(), made)
	}
}
