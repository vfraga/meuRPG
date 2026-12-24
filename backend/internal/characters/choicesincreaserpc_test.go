package characters

import (
	"strings"
	"testing"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/proto"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/db"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// #1704: CompleteCharacterChoices makes an Ability Score Improvement on a locked sheet. A raise of
// Constitution raises the hit points maximum, the current ones keep their wound, the history gets its
// line, and the call is refused when repeated.
func TestCompletingAnIncreaseRaisesTheHitPoints(t *testing.T) {
	t.Parallel()
	tb := newChoiceTable(t)
	const increase = "feature:fighter-ability-score-improvement-1"
	sheet := func(constitution int32) *charactersv1.CharacterSheet {
		s := choiceSheet("race:human", "", "class:fighter", "subclass:champion", 4, "feature:fighter-fighting-style-defense")
		s.GetFull().ExtraAbilityBonuses = &rulesv1.AbilityScores{Constitution: constitution}
		return s
	}
	c := tb.openChoice(t, tb.ana, sheet(2), sheet(0))
	tb.h.lockSheets(tb.campaign)
	c = tb.ana.get(t, tb.campaign, c.GetId())
	// Constitution 14 (13 and the human's 1): 10 + 3 times 6 + 4 times 2.
	if got := c.GetDerived().GetHitPointsMax(); got != 36 {
		t.Fatalf("hit points maximum = %d, want 36", got)
	}
	wounded := int32(30)
	if err := db.InTx(t.Context(), tb.h.pool, func(tx pgx.Tx) error {
		_, _, err := tb.h.svc.AdjustVitals(t.Context(), tx, tb.campaign, c.GetId(), &playv1.AdjustCharacterVitalsRequest{HitPointsCurrent: &wounded})
		return err
	}); err != nil {
		t.Fatalf("AdjustVitals() error = %v", err)
	}

	done, err := tb.complete(tb.ana, c, pick(increase, "ability:con"))
	if err != nil {
		t.Fatalf("CompleteCharacterChoices: %v", err)
	}
	if got := done.GetDerived().GetHitPointsMax(); done.GetRevision() != c.GetRevision()+1 || got != 40 {
		t.Errorf("revision %d, maximum %d; want the next revision and 40 (Constitution 16)", done.GetRevision(), got)
	}
	vitals, err := tb.h.svc.GetVitals(t.Context(), tb.campaign, c.GetId())
	if err != nil {
		t.Fatalf("GetVitals() error = %v", err)
	}
	if got := vitals.GetHitPointsCurrent(); got != 34 {
		t.Errorf("current hit points = %d, want 34: the wound of 6 stays", got)
	}
	if len(tb.spy.events) != 1 || !strings.HasPrefix(tb.spy.events[0], "character_choices_completed ") || !strings.Contains(tb.spy.events[0], c.GetId()) {
		t.Errorf("history = %v, want one line for the character", tb.spy.events)
	}

	if _, err := tb.complete(tb.ana, c, pick(increase, "ability:con")); connect.CodeOf(err) != connect.CodeAborted {
		t.Errorf("a repeat with the revision read before = %v, want aborted", err)
	}
	_, err = tb.complete(tb.ana, done, pick(increase, "ability:con"))
	if r := choiceRefusal(t, "an improvement already made", err); r.GetReason() != charactersv1.ChoiceRefusalReason_CHOICE_REFUSAL_REASON_CHOICE_ALREADY_MADE {
		t.Errorf("refusal = %v, want CHOICE_ALREADY_MADE", r)
	}
	if len(tb.spy.events) != 1 {
		t.Errorf("a refused call wrote a line: %v", tb.spy.events)
	}
}

// #1704: a table race whose placed bonuses are not chosen takes no increase: saved alone it would be read as them.
// The refusal writes nothing, and the race's picks and the increase in one call are accepted.
func TestCompletingAnIncreaseBeforeTheRacesBonusesIsRefused(t *testing.T) {
	t.Parallel()
	tb := newChoiceTable(t)
	const increase = "feature:fighter-ability-score-improvement-1"
	race := tb.master.addEntry(t, tb.campaign, testRace("Goblin da Mesa")).GetKey() // +2 and +1 to place
	racePicks := []string{
		rules.ScopedChoice(rules.BonusChoiceKey(race, 2), "ability:dex"), rules.ScopedChoice(rules.BonusChoiceKey(race, 1), "ability:wis"),
	}
	sheet := func(strength int32, picks ...string) *charactersv1.CharacterSheet {
		s := choiceSheet(race, "", "class:fighter", "subclass:champion", 4, append([]string{"feature:fighter-fighting-style-defense"}, picks...)...)
		s.GetFull().ExtraAbilityBonuses = &rulesv1.AbilityScores{Strength: strength}
		return s
	}
	c := tb.openChoice(t, tb.ana, sheet(2, racePicks...), sheet(0))
	tb.h.lockSheets(tb.campaign)
	c = tb.ana.get(t, tb.campaign, c.GetId())

	_, err := tb.complete(tb.ana, c, pick(increase, "ability:str"))
	r := choiceRefusal(t, "an increase before the race's bonuses", err)
	if r.GetReason() != charactersv1.ChoiceRefusalReason_CHOICE_REFUSAL_REASON_RACE_FIRST {
		t.Errorf("reason = %v, want RACE_FIRST", r.GetReason())
	}
	if len(r.GetIssues()) != 1 || r.GetIssues()[0].GetChoiceKey() != increase {
		t.Errorf("issues = %v, want the increase's choice", r.GetIssues())
	}
	after := tb.ana.get(t, tb.campaign, c.GetId())
	if after.GetRevision() != c.GetRevision() || !proto.Equal(after.GetSheet(), c.GetSheet()) || len(tb.spy.events) != 0 {
		t.Errorf("a refused call wrote: revision %d (was %d), history %v", after.GetRevision(), c.GetRevision(), tb.spy.events)
	}

	done, err := tb.complete(tb.ana, c,
		pick(rules.BonusChoiceKey(race, 2), "ability:dex"), pick(rules.BonusChoiceKey(race, 1), "ability:wis"), pick(increase, "ability:str"))
	if err != nil {
		t.Fatalf("the race's bonuses and the increase in one call: %v", err)
	}
	if got := done.GetSheet().GetFull().GetExtraAbilityBonuses().GetStrength(); done.GetRevision() != c.GetRevision()+1 || got != 2 {
		t.Errorf("revision %d, strength bonus %d; want the next revision and 2", done.GetRevision(), got)
	}
}

// #1704: the master previews the choices of the reserved character they are making (for_player), as they
// preview its numbers; without the flag the master still cannot preview a player's sheet.
func TestPreviewChoicesOfAReservedCharacter(t *testing.T) {
	t.Parallel()
	tb := newChoiceTable(t)
	req := &charactersv1.PreviewChoicesRequest{
		CampaignId: tb.campaign, Kind: charactersv1.CharacterKind_CHARACTER_KIND_PLAYER,
		Sheet: choiceSheet("race:human", "", "class:fighter", "subclass:champion", 4),
	}
	if _, err := tb.master.api.PreviewChoices(t.Context(), connect.NewRequest(req)); connect.CodeOf(err) != connect.CodePermissionDenied {
		t.Errorf("without for_player = %v, want permission_denied", err)
	}
	req.ForPlayer = true
	res, err := tb.master.api.PreviewChoices(t.Context(), connect.NewRequest(req))
	if err != nil {
		t.Fatalf("the master previews a reserved character: %v", err)
	}
	if len(res.Msg.GetGroups()) == 0 {
		t.Error("no choices for a fighter of level 4")
	}
	if _, err := tb.ana.api.PreviewChoices(t.Context(), connect.NewRequest(req)); connect.CodeOf(err) != connect.CodePermissionDenied {
		t.Errorf("a player with for_player = %v, want permission_denied", err)
	}
}
