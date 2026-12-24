package play

import (
	"errors"
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// A locked level 3 cleric takes Bless out and Shield of Faith in after a long rest, casts it in the session, and may
// not change the list again (SRD 5.1).

func newPreparingParty(t *testing.T) *armed {
	t.Helper()
	return newArmedWith(t, func(a *armed) {
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:fighter", "race:human", 2,
			&rulesv1.AbilityScores{Strength: 16, Dexterity: 13, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 8}, []string{battleaxe}, nil)
		a.pens = a.ana.hero(t, a.campaignID, "Pensantus", "class:wizard", "race:gnome", 1,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 16, Wisdom: 10, Charisma: 8}, nil, []string{fireBolt})
		prepared := []string{cureWounds, blessKey, healingWord}
		a.bri = a.bia.castingHero(t, a.campaignID, "Brisa", classLevel("class:cleric", 3, "subclass:life"),
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 16, Constitution: 14, Intelligence: 10, Wisdom: 16, Charisma: 8}, []string{sacredFlame}, nil, prepared, "")
		// The domain goes, so that Bless is a pick like the others.
		sheet := a.bri.GetSheet().GetFull()
		sheet.Classes[0].Subclass = nil
		res, err := a.master.characters.UpdateCharacter(t.Context(), connect.NewRequest(&charactersv1.UpdateCharacterRequest{
			CampaignId: a.campaignID, CharacterId: a.bri.GetId(), Revision: a.bri.GetRevision(), Name: a.bri.GetName(),
			Sheet: &charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Full{Full: sheet}},
		}))
		if err != nil {
			t.Fatalf("UpdateCharacter(no domain) error = %v", err)
		}
		a.bri = res.Msg.GetCharacter()
	})
}

func (a *armed) longRest(t *testing.T) {
	t.Helper()
	if _, err := a.master.resource.TakeRest(t.Context(), connect.NewRequest(&playv1.TakeRestRequest{CampaignId: a.campaignID, Kind: playv1.RestKind_REST_KIND_LONG, IdempotencyKey: newKey()})); err != nil {
		t.Fatalf("TakeRest(long) error = %v", err)
	}
}

func (a *armed) prepare(t *testing.T, u *user, keys ...string) (*charactersv1.Character, error) {
	t.Helper()
	got, err := u.characters.GetCharacter(t.Context(), connect.NewRequest(&charactersv1.GetCharacterRequest{CampaignId: a.campaignID, CharacterId: a.bri.GetId()}))
	if err != nil {
		t.Fatalf("GetCharacter() error = %v", err)
	}
	res, err := u.characters.SetPreparedSpells(t.Context(), connect.NewRequest(&charactersv1.SetPreparedSpellsRequest{
		CampaignId: a.campaignID, CharacterId: a.bri.GetId(), PreparedSpellKeys: keys, Revision: got.Msg.GetCharacter().GetRevision(),
	}))
	if err != nil {
		return nil, err
	}
	return res.Msg.GetCharacter(), nil
}

func (a *armed) preparedEvents(t *testing.T) int {
	t.Helper()
	var n int
	if err := a.h.pool.QueryRow(t.Context(), `SELECT count(*) FROM session_events WHERE kind = 'character_spells_prepared'`).Scan(&n); err != nil {
		t.Fatalf("count the events: %v", err)
	}
	return n
}

func TestAClericPreparesAfterALongRestAndCastsTheNewSpell(t *testing.T) {
	t.Parallel()
	a := newPreparingParty(t)
	a.longRest(t)
	if !a.vitals(t, a.bri).GetPrepareOpen() {
		t.Fatal("prepare_open = false after a long rest")
	}
	if _, err := a.castOut(t, a.bia, a.bri, shieldOfFaithKey, slotOfLevel(1), false, []*charactersv1.Character{a.bri}); err == nil {
		t.Fatal("cast a spell that was not prepared")
	}
	if _, err := a.prepare(t, a.bia, cureWounds, shieldOfFaithKey, healingWord); err != nil {
		t.Fatalf("SetPreparedSpells() error = %v", err)
	}
	a.mustCastOut(t, a.bia, a.bri, shieldOfFaithKey, slotOfLevel(1), false, []*charactersv1.Character{a.bri})
	if a.vitals(t, a.bri).GetPrepareOpen() {
		t.Error("prepare_open = true after the save")
	}
	_, err := a.prepare(t, a.bia, cureWounds, blessKey, healingWord)
	wantPreparedBlocked(t, "a second change", err, charactersv1.CharacterBlockedReason_CHARACTER_BLOCKED_REASON_PREPARE_NEEDS_LONG_REST)
	if n := a.preparedEvents(t); n != 1 {
		t.Errorf("%d events, want 1", n)
	}
}

func TestPreparingInACombatIsTheMastersAlone(t *testing.T) {
	t.Parallel()
	a := newPreparingParty(t)
	a.longRest(t)
	a.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: a.goblin.GetId()}}, npcRolls: []int{3},
		players: map[string]int32{"Toren": 15, "Pensantus": 12, "Brisa": 10},
	})
	_, err := a.prepare(t, a.bia, cureWounds, shieldOfFaithKey, healingWord)
	wantPreparedBlocked(t, "the owner in a combat", err, charactersv1.CharacterBlockedReason_CHARACTER_BLOCKED_REASON_PREPARE_IN_COMBAT)
	if _, err := a.prepare(t, a.master, cureWounds, shieldOfFaithKey, healingWord); err != nil {
		t.Fatalf("the master in a combat: %v", err)
	}
	if !a.vitals(t, a.bri).GetPrepareOpen() {
		t.Error("the master's change spent the owner's window")
	}
}

func wantPreparedBlocked(t *testing.T, call string, err error, reason charactersv1.CharacterBlockedReason) {
	t.Helper()
	if connect.CodeOf(err) != connect.CodeFailedPrecondition {
		t.Fatalf("%s error = %v, want failed_precondition %v", call, err, reason)
	}
	var ce *connect.Error
	if errors.As(err, &ce) {
		for _, d := range ce.Details() {
			if v, derr := d.Value(); derr == nil {
				if b, ok := v.(*charactersv1.CharacterBlocked); ok && b.GetReason() == reason {
					return
				}
			}
		}
	}
	t.Errorf("%s error = %v, want %v", call, err, reason)
}
