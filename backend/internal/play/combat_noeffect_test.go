package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// A condition a ward or an immunity keeps off a creature's target says it had no effect (RN-39): who reads the condition
// reads that, the master alone reads why. These tests need the database (MEURPG_TEST_DATABASE_URL).

const (
	visageKey = "monster:ghost#horrifying-visage"
	guardKey  = "monster:shield-guardian"
)

// immuneToren gives Toren a table feat that makes him immune to the conditions.
func (a *armed) immuneToren(t *testing.T, conditions ...string) {
	t.Helper()
	entry, err := a.master.table.CreateTableEntry(t.Context(), connect.NewRequest(&rulesv1.CreateTableEntryRequest{
		CampaignId: a.campaignID, Body: &rulesv1.CreateTableEntryRequest_TableFeat{TableFeat: &rulesv1.TableFeat{
			NamePt: "Cabeça fria", DescPt: []string{"Um talento da mesa."},
			Effects: []*rulesv1.TableEffect{{Type: "condition_immunity", Conditions: conditions}},
		}},
	}))
	if err != nil {
		t.Fatalf("CreateTableEntry() error = %v", err)
	}
	cur := a.master.character(t, a.toren)
	sheet := cur.GetSheet()
	sheet.GetFull().FeatKeys = []string{entry.Msg.GetEntry().GetKey()}
	res, err := a.master.characters.UpdateCharacter(t.Context(), connect.NewRequest(&charactersv1.UpdateCharacterRequest{
		CampaignId: a.campaignID, CharacterId: cur.GetId(), Revision: cur.GetRevision(), Name: cur.GetName(), Sheet: sheet,
	}))
	if err != nil {
		t.Fatalf("UpdateCharacter() error = %v", err)
	}
	a.toren = res.Msg.GetCharacter()
}

// lineTarget is what the last creature action's line says of the target, as who reads it.
func (a *armed) lineTarget(t *testing.T, who *user, e *playv1.Encounter, label string) *playv1.CombatLogSpellTarget {
	t.Helper()
	var out *playv1.CombatLogSpellTarget
	for _, en := range logEntries(a.log(t, who, e)) {
		if en.GetCreatureAction() == nil {
			continue
		}
		out = nil
		for _, tg := range en.GetSpell().GetTargets() {
			if tg.GetTargetLabel() == label {
				out = tg
			}
		}
	}
	return out
}

func wantKeptOff(t *testing.T, who string, got *playv1.CombatLogSpellTarget, off bool, why string) {
	t.Helper()
	if got.GetNoEffect() != off || got.GetNoEffectReason() != why {
		t.Errorf("%s reads no_effect %v, reason %q; want %v, %q", who, got.GetNoEffect(), got.GetNoEffectReason(), off, why)
	}
}

// visage has the ghost use its Horrifying Visage on the targets, every save failing.
func visage(t *testing.T, a *armed, e *playv1.Encounter, ghost string, targets ...string) *playv1.UseCreatureActionResponse {
	t.Helper()
	for range targets {
		a.h.roller.queue(1)
	}
	return a.mustUseAction(t, a.master, e, ghost, visageKey, targets)
}

// keptOffToren checks every read of an action that Toren failed and kept nothing from, and returns what his player reads.
func keptOffToren(t *testing.T, a *armed, e *playv1.Encounter, res *playv1.UseCreatureActionResponse, why string) (*playv1.CombatLogSpellTarget, *playv1.CombatLogCreatureAction) {
	t.Helper()
	got := hitOn(res, a.id(t, "Toren"))
	if !got.GetNoEffect() || got.GetNoEffectReasonMaster() != why || got.GetConditionApplied() {
		t.Errorf("the answer = %v; want no effect, %q, nothing applied", got, why)
	}
	if res.GetResult().GetDurationText() != "" || res.GetResult().GetRepeatSave() {
		t.Errorf("the answer keeps the duration %q and repeat %v of a condition nobody got", res.GetResult().GetDurationText(), res.GetResult().GetRepeatSave())
	}
	wantKeptOff(t, "the master", a.lineTarget(t, a.master, e, "Toren"), true, why)
	if line := lastCreatureLine(t, a.log(t, a.master, e)); line.GetDurationText() != "" || line.GetRepeatSave() {
		t.Errorf("the master's line keeps the duration of a condition nobody got: %v", line)
	}
	mine := a.lineTarget(t, a.caio, e, "Toren")
	wantKeptOff(t, "Toren's player", mine, true, "")
	wantKeptOff(t, "another player", a.lineTarget(t, a.ana, e, "Toren"), false, "") // frightened has no outward sign
	return mine, lastCreatureLine(t, a.log(t, a.caio, e))
}

func TestRN39_ACreaturesConditionKeptOffByAWardOrAnImmunityHadNoEffect(t *testing.T) {
	t.Parallel()
	w, we, ghost := wardFight(t, newWarders(t), "monster:ghost", "Toren")
	warded, wardedLine := keptOffToren(t, w, we, visage(t, w, we, ghost, "Toren"), whyWarded)

	a := newWarders(t)
	a.immuneToren(t, "condition:frightened")
	a, e, ghost2 := creatureFightOf(t, a, true, "monster:ghost", false)
	immune, immuneLine := keptOffToren(t, a, e, visage(t, a, e, ghost2, "Toren"), whyImmune)

	warded.TargetId, immune.TargetId = "", ""
	if !proto.Equal(warded, immune) || !proto.Equal(wardedLine, immuneLine) {
		t.Errorf("a player tells a ward from an immunity: %v %v and %v %v", warded, wardedLine, immune, immuneLine)
	}
}

// Two targets, one kept off: the other is frightened, so the duration stays.
func TestRN39_OneOfTwoTargetsKeptOff(t *testing.T) {
	t.Parallel()
	a, e, ghost := wardFight(t, newWarders(t), "monster:ghost", "Toren")
	res := visage(t, a, e, ghost, "Toren", "Goblin")
	goblin := hitOn(res, a.id(t, "Goblin"))
	if goblin.GetNoEffect() || goblin.GetNoEffectReasonMaster() != "" || !goblin.GetConditionApplied() {
		t.Errorf("the Goblin's answer = %v, want the condition", goblin)
	}
	if res.GetResult().GetDurationText() == "" || !res.GetResult().GetRepeatSave() {
		t.Error("the duration of a condition the Goblin got is missing")
	}
	wantKeptOff(t, "the master", a.lineTarget(t, a.master, e, "Goblin"), false, "")
	wantKeptOff(t, "the master", a.lineTarget(t, a.master, e, "Toren"), true, whyWarded)
	if line := lastCreatureLine(t, a.log(t, a.master, e)); line.GetDurationText() == "" || !slices.Equal(line.GetConditionTargetIds(), []string{a.id(t, "Goblin")}) {
		t.Errorf("the master's line = %v, want the Goblin with the duration", line)
	}
}

// A stat block's immunity is the same, and a creature the players do not see is in their line not at all.
func TestRN10_AnUnseenCreatureKeptOffIsInNoPlayersLine(t *testing.T) {
	t.Parallel()
	for name, hidden := range map[string]bool{"seen": false, "hidden": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, e, ghost := creatureFight(t, true, "monster:ghost", false)
			added := a.mustAddMonsters(t, e, func(r *playv1.AddMonstersRequest) {
				r.CreatureKey, r.Count, r.Hidden = guardKey, 1, &hidden
			})
			guard := byLabelID(t, a.get(t, a.master), added.GetCombatantIds()[0])
			res := visage(t, a, e, ghost, guard)
			if got := hitOn(res, added.GetCombatantIds()[0]); !got.GetNoEffect() || got.GetNoEffectReasonMaster() != whyImmune {
				t.Errorf("the answer = %v, want no effect by immunity", got)
			}
			wantKeptOff(t, "the master", a.lineTarget(t, a.master, e, guard), true, whyImmune)
			for _, who := range []*user{a.caio, a.ana} {
				got := a.lineTarget(t, who, e, guard)
				if (got == nil) != hidden || got.GetNoEffect() || got.GetNoEffectReason() != "" {
					t.Errorf("a player reads %v of the guardian (hidden %v)", got, hidden)
				}
			}
		})
	}
}

// Nor when it had the condition already: a ward says nothing then.
func TestRN39_AConditionAlreadyThereIsNotKeptOff(t *testing.T) {
	t.Parallel()
	a, e, ghost := wardFight(t, newWarders(t), "monster:ghost", "Toren")
	a.setConditions(t, e, "Toren", "condition:frightened")
	got := hitOn(visage(t, a, e, ghost, "Toren"), a.id(t, "Toren"))
	if got.GetNoEffect() || got.GetNoEffectReasonMaster() != "" || got.GetConditionApplied() {
		t.Errorf("the answer = %v, want neither a new condition nor no effect", got)
	}
}

// wantRiderKeptOff applies a creature's rider on Toren, who is immune, and checks each reader's line.
func wantRiderKeptOff(t *testing.T, key, attack, condition string, faces ...int) {
	t.Helper()
	a := newCastingParty(t)
	a.immuneToren(t, condition)
	a, e, foe := creatureFightOf(t, a, true, key, false)
	a.land(t, e, a.hitFor(t, a.master, e, foe, attack, "Toren").GetId())
	offers := ridersOfKind(a.get(t, a.master), playv1.HitRiderKind_HIT_RIDER_KIND_CREATURE)
	if len(offers) != 1 {
		t.Fatalf("creature offers = %v, want one", offers)
	}
	a.h.roller.queue(faces...)
	if _, err := a.useRider(t, a.master, e, offers[0].GetId(), playv1.HitRiderChoice_HIT_RIDER_CHOICE_APPLY); err != nil {
		t.Fatalf("UseHitRider(apply) error = %v", err)
	}
	for who, want := range map[*user]string{a.master: whyImmune, a.caio: "", a.ana: ""} { // the condition has an outward sign
		line := a.lastRiderLineOf(t, who)
		if !line.GetNoEffect() || line.GetNoEffectReasonMaster() != want {
			t.Errorf("a reader has %v; want no effect, reason %q", line, want)
		}
		if line.GetConditionKey() != "" || line.GetDurationText() != "" || line.GetRepeatSave() {
			t.Errorf("a reader has %v of a condition that was not given", line)
		}
	}
}

func TestRN40_ARidersSaveOnAnImmuneTargetHadNoEffect(t *testing.T) {
	t.Parallel()
	wantRiderKeptOff(t, "monster:ghoul", "basic:1", "condition:paralyzed", 1)
}

func TestRN40_ARiderWithNoSaveOnAnImmuneTargetHadNoEffect(t *testing.T) {
	t.Parallel()
	wantRiderKeptOff(t, "monster:giant-crab", "basic:0", "condition:grappled")
}
