package play

import (
	"slices"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	campaignsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/campaigns/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// A creature that is Unconscious, Paralyzed, Petrified or Stunned fails Strength and Dexterity saving
// throws, and a character at 0 hit points is Unconscious (SRD 5.1): on a scene roll and a group
// check the save fails with no die. A test whose comment says "guard" fixes a rule that the others
// must not change.

const paralyzedC = "condition:paralyzed"

// helpless is how Toren comes to fail his Strength and Dexterity saves, and what each reads as the
// reason.
type helpless struct {
	prepare        func(t *testing.T, a *armed)
	master, player string
}

func paralyzedByRow(t *testing.T, a *armed, visible bool) {
	t.Helper()
	conditionByRow(t, a, paralyzedC, visible)
}

// conditionByRow puts the condition on Toren through an effect of the master's.
func conditionByRow(t *testing.T, a *armed, condition string, visible bool) {
	t.Helper()
	a.execSQL(t, `INSERT INTO character_effects (campaign_id, character_id, group_id, source_key, source_kind, condition_keys, duration_kind, player_visible)
		VALUES ($1, $2, gen_random_uuid(), 'effect:zero-hp', 'master', ARRAY[$4::TEXT], 'until_dismissed', $3)`, a.campaignID, a.toren.GetId(), visible, condition)
}

func inAFight(t *testing.T, a *armed) *playv1.Encounter {
	t.Helper()
	return a.threeAndAGoblin(t)
}

func helplessWays() map[string]helpless {
	return map[string]helpless{
		"paralyzed in a fight": {func(t *testing.T, a *armed) {
			t.Helper()
			a.setConditions(t, inAFight(t, a), "Toren", paralyzedC)
		}, "Paralisado", "Paralisado"},
		"paralyzed outside": {func(t *testing.T, a *armed) {
			t.Helper()
			paralyzedByRow(t, a, true)
		}, "Paralisado", "Paralisado"},
		"paralyzed by a hidden effect": {func(t *testing.T, a *armed) {
			t.Helper()
			paralyzedByRow(t, a, false)
		}, "Paralisado", "Outra fonte"},
		"at 0 in a fight": {func(t *testing.T, a *armed) {
			t.Helper()
			inAFight(t, a)
			a.correct(t, a.toren, hpIs(0))
		}, "A 0 pontos de vida", "A 0 pontos de vida"},
		"at 0 outside": {func(t *testing.T, a *armed) {
			t.Helper()
			a.correct(t, a.toren, hpIs(0))
		}, "A 0 pontos de vida", "A 0 pontos de vida"},
	}
}

// ---- scenes ----

// saveScene opens a scene with a Dexterity save of DC 1, a Wisdom save and Perception, and returns
// the action IDs.
func saveScene(t *testing.T, a *armed) []string {
	t.Helper()
	point, actions := a.h.newScene(a.mapID, "A ponte", true, 1,
		sceneSpec{"save:dex", new(int32(1))}, sceneSpec{"save:wis", new(int32(10))}, sceneSpec{"skill:perception", new(int32(10))})
	a.openScene(t, point)
	return actions
}

func actionView(t *testing.T, a *armed, u *user, id string) *playv1.SceneActionView {
	t.Helper()
	res, err := u.play.GetOpenScene(t.Context(), connect.NewRequest(&playv1.GetOpenSceneRequest{CampaignId: a.campaignID}))
	if err != nil {
		t.Fatalf("GetOpenScene() error = %v", err)
	}
	for _, v := range res.Msg.GetScene().GetActions() {
		if v.GetId() == id {
			return v
		}
	}
	t.Fatalf("no action %s", id)
	return nil
}

// sceneRollAny rolls an action in the app or with a typed d20.
func sceneRollAny(a *armed, u *user, action string, typed bool) (*playv1.RollSceneCheckResponse, error) {
	req := &playv1.RollSceneCheckRequest{Roll: &playv1.RollSceneCheckRequest_RollInApp{RollInApp: true}}
	if typed {
		req.Roll = &playv1.RollSceneCheckRequest_D20Face{D20Face: 20}
	}
	return sceneRollWith(a, u, a.campaignID, action, newKey(), req)
}

// wantAutoFailedRoll checks a scene roll that failed with no die, and that no die was drawn.
func wantAutoFailedRoll(t *testing.T, a *armed, taken int, res *playv1.RollSceneCheckResponse, err error, reason string) {
	t.Helper()
	if err != nil {
		t.Fatalf("RollSceneCheck() error = %v", err)
	}
	r := res.GetRoll()
	if !r.GetAutoFailed() || r.GetRoll() != nil || r.Passed == nil || r.GetPassed() || r.GetAutoFailReasonPt() != reason {
		t.Errorf("the roll = %v, want failed with no die, reason %q", r, reason)
	}
	if got := a.h.roller.taken(); got != taken {
		t.Errorf("dice drawn = %d, want none", got-taken)
	}
}

func TestZeroHPASceneSaveFailsWithNoDie(t *testing.T) {
	t.Parallel()
	for name, way := range helplessWays() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := newArmed(t)
			way.prepare(t, a)
			actions := saveScene(t, a)
			if v := actionView(t, a, a.caio, actions[0]); !v.GetAutoFail() || v.GetAutoFailReasonPt() != way.player {
				t.Errorf("the player's preview = %v, want an automatic failure for %q", v, way.player)
			}
			if v := actionView(t, a, a.caio, actions[1]); v.GetAutoFail() {
				t.Errorf("the Wisdom save preview = %v, want a die", v)
			}
			taken := a.h.roller.taken()
			res, err := sceneRollAny(a, a.caio, actions[0], false)
			wantAutoFailedRoll(t, a, taken, res, err, way.player)
			wantStoredAutoFail(t, "the player on a reread", openRollOfToren(t, a, a.caio), way.player)
			wantStoredAutoFail(t, "the master", openRollOfToren(t, a, a.master), way.master)
			if got := actionView(t, a, a.caio, actions[0]).GetAttemptsLeft(); got != 0 {
				t.Errorf("attempts left = %d, want 0: the failure uses one", got)
			}
		})
	}
}

// openRollOfToren is Toren's roll on the open scene as u reads it.
func openRollOfToren(t *testing.T, a *armed, u *user) *playv1.SceneRoll {
	t.Helper()
	res, err := u.play.GetOpenScene(t.Context(), connect.NewRequest(&playv1.GetOpenSceneRequest{CampaignId: a.campaignID}))
	if err != nil {
		t.Fatalf("GetOpenScene() error = %v", err)
	}
	for _, r := range res.Msg.GetScene().GetRolls() {
		if r.GetCharacterId() == a.toren.GetId() {
			return r
		}
	}
	t.Fatal("no roll of Toren on the open scene")
	return nil
}

func wantStoredAutoFail(t *testing.T, who string, r *playv1.SceneRoll, reason string) {
	t.Helper()
	if !r.GetAutoFailed() || r.GetRoll() != nil || r.GetPassed() || r.GetAutoFailReasonPt() != reason {
		t.Errorf("%s reads %v, want failed with no die, reason %q", who, r, reason)
	}
}

// Each of the conditions that fail a Dexterity save does so with no die, under its own name.
func TestZeroHPEachConditionFailsASceneSaveWithNoDie(t *testing.T) {
	t.Parallel()
	for condition, name := range map[string]string{
		paralyzedC: "Paralisado", "condition:petrified": "Petrificado", "condition:stunned": "Atordoado", unconsciousC: "Inconsciente",
	} {
		t.Run(condition, func(t *testing.T) {
			t.Parallel()
			a := newArmed(t)
			conditionByRow(t, a, condition, true)
			actions := saveScene(t, a)
			taken := a.h.roller.taken()
			res, err := sceneRollAny(a, a.caio, actions[0], false)
			wantAutoFailedRoll(t, a, taken, res, err, name)
		})
	}
}

// An automatic failure takes either form of roll, whatever the table's dice rule.
func TestZeroHPASceneSaveWithNoDieTakesEitherForm(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		mode  campaignsv1.DiceMode
		typed bool
	}{
		"in the app under physical dice": {campaignsv1.DiceMode_DICE_MODE_PHYSICAL, false},
		"typed under app dice":           {campaignsv1.DiceMode_DICE_MODE_APP, true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := newArmed(t)
			a.correct(t, a.toren, hpIs(0))
			actions := saveScene(t, a)
			a.forceDice(t, c.mode)
			taken := a.h.roller.taken()
			res, err := sceneRollAny(a, a.caio, actions[0], c.typed)
			wantAutoFailedRoll(t, a, taken, res, err, "A 0 pontos de vida")
		})
	}
}

// grantToren gives Toren the Inspiration.
func grantToren(t *testing.T, a *armed) {
	t.Helper()
	if _, err := a.master.favor.GrantFavor(t.Context(), connect.NewRequest(&playv1.GrantFavorRequest{CampaignId: a.campaignID, CharacterId: a.toren.GetId(), IdempotencyKey: newKey()})); err != nil {
		t.Fatalf("GrantFavor() error = %v", err)
	}
}

func wantTorenKeepsInspiration(t *testing.T, a *armed) {
	t.Helper()
	res, err := a.caio.favor.GetFavor(t.Context(), connect.NewRequest(&playv1.GetFavorRequest{CampaignId: a.campaignID}))
	if err != nil {
		t.Fatalf("GetFavor() error = %v", err)
	}
	if !slices.ContainsFunc(res.Msg.GetHolders(), func(h *playv1.FavorHolder) bool { return h.GetCharacterId() == a.toren.GetId() }) {
		t.Error("Toren lost his Inspiration")
	}
}

// Spending the Inspiration on a save that fails with no die is refused, it is kept and the attempt
// is not used.
func TestZeroHPInspirationIsNotSpentOnASaveWithNoDie(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	a.correct(t, a.toren, hpIs(0))
	actions := saveScene(t, a)
	grantToren(t, a)
	_, err := sceneRollWith(a, a.caio, a.campaignID, actions[0], newKey(), &playv1.RollSceneCheckRequest{
		SpendFavor: true, Roll: &playv1.RollSceneCheckRequest_RollInApp{RollInApp: true},
	})
	wantFavorBlocked(t, "spend_favor on an automatic failure", err, playv1.FavorBlockedReason_FAVOR_BLOCKED_REASON_NOTHING_TO_ROLL)
	wantTorenKeepsInspiration(t, a)
	if got := actionView(t, a, a.caio, actions[0]).GetAttemptsLeft(); got != 1 {
		t.Errorf("attempts left = %d, want 1: the refusal uses none", got)
	}
}

func TestZeroHPInspirationIsNotSpentOnAGroupSaveWithNoDie(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	a.correct(t, a.toren, hpIs(0))
	asked := strengthGroup(t, a)
	grantToren(t, a)
	_, err := a.caio.contests.RollGroupCheck(t.Context(), connect.NewRequest(&playv1.RollGroupCheckRequest{
		CampaignId: a.campaignID, IdempotencyKey: newKey(), GroupCheckId: asked.GetId(), Roll: rollIn(), SpendFavor: true,
	}))
	wantFavorBlocked(t, "spend_favor on an automatic failure", err, playv1.FavorBlockedReason_FAVOR_BLOCKED_REASON_NOTHING_TO_ROLL)
	wantTorenKeepsInspiration(t, a)
	if m := memberOf(a.groupView(t, a.master), a.toren.GetId()); m.GetAnswered() {
		t.Errorf("Toren's row = %v, want unanswered after the refusal", m)
	}
}

// A Bardic Inspiration die is neither offered nor spent on a save that fails with no die.
func TestZeroHPABardicDieIsKeptOnASaveWithNoDie(t *testing.T) {
	t.Parallel()
	a := newResourceTable(t)
	if _, err := a.giveOutside(t, a.bia, a.toren.GetId()); err != nil {
		t.Fatalf("GiveBardicInspirationOutside() error = %v", err)
	}
	a.correct(t, a.toren, hpIs(0))
	actions := saveScene(t, a)
	taken := a.h.roller.taken()
	res, err := sceneRollAny(a, a.caio, actions[0], false)
	wantAutoFailedRoll(t, a, taken, res, err, "A 0 pontos de vida")
	if res.GetHeldRollOffer() != nil {
		t.Errorf("the offer = %v, want none", res.GetHeldRollOffer())
	}
	if a.outsideState(t, a.caio).GetMine() == nil {
		t.Error("Toren lost his Bardic Inspiration die")
	}
}

// A Battle Master's die on a save that fails with no die is not spent, whether the roll with it is refused or
// goes through. Help applies to checks and attacks and never to a save, so the die is what a save can spend.
func TestZeroHPAManeuverDieIsKeptOnASaveWithNoDie(t *testing.T) {
	t.Parallel()
	g := newRollDiceTable(t, &rulesv1.TableFeature{NamePt: "Esquiva", DescPt: []string{"Um dado."}, Effects: []*rulesv1.TableEffect{
		{Type: "superiority_die", Applies: rules.ManeuverSave, Resource: rollDiceUses, Value: "6", Ability: "dex"},
	}})
	var duck string
	for _, d := range g.pens.GetDerived().GetRollDice() {
		if d.GetAbility() == "dex" {
			duck = d.GetKey()
		}
	}
	if duck == "" {
		t.Fatalf("the derived sheet lists the dice %v, want a Dexterity save die", g.pens.GetDerived().GetRollDice())
	}
	g.correct(t, g.pens, hpIs(0))
	actions := saveScene(t, g.armed)
	uses, taken := g.usesLeft(t), g.h.roller.taken()
	res, err := g.scene(t, actions[0], duck)
	if err != nil || !res.GetRoll().GetAutoFailed() {
		t.Errorf("the roll = %v, %v; want an automatic failure", res.GetRoll(), err)
	}
	if got := g.usesLeft(t); got != uses || g.h.roller.taken() != taken {
		t.Errorf("uses left = %d (was %d), dice drawn = %d; want the die kept and none drawn", got, uses, g.h.roller.taken()-taken)
	}
}

// Guard: what is no Strength or Dexterity save draws a die, and so does a creature that is fine.
func TestZeroHPGuardOtherRollsDrawADie(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		down   bool
		action int
	}{"Wisdom save at 0": {true, 1}, "Perception at 0": {true, 2}, "Dexterity save standing": {false, 0}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := newArmed(t)
			if c.down {
				a.correct(t, a.toren, hpIs(0))
			}
			actions := saveScene(t, a)
			taken := a.h.roller.taken()
			res, err := sceneRollAny(a, a.caio, actions[c.action], false)
			if err != nil || res.GetRoll().GetAutoFailed() || a.h.roller.taken() == taken {
				t.Errorf("the roll = %v, %v; want one die drawn", res.GetRoll(), err)
			}
		})
	}
}

// ---- group checks ----

// strengthGroup asks the party a Strength save of DC 10.
func strengthGroup(t *testing.T, a *armed) *playv1.GroupCheckView {
	t.Helper()
	return a.mustRequestGroup(t, func(r *playv1.RequestGroupCheckRequest) { r.SkillKey, r.Dc, r.ShowDc = "save:str", 10, true })
}

// finishGroup has the other two roll, one failing and one passing, and checks that the group fails:
// Toren's save counts as a failure.
func finishGroup(t *testing.T, a *armed, id string) {
	t.Helper()
	a.mustRollGroup(t, a.ana, id, 1)
	a.mustRollGroup(t, a.bia, id, 20)
	all := a.groupView(t, a.master)
	if all.GetPassedCount() != 1 || all.GetGroupPassed() {
		t.Errorf("the group = %d passed, verdict %v; want 1 and failed", all.GetPassedCount(), all.GetGroupPassed())
	}
}

func wantAutoFailedMember(t *testing.T, who string, v *playv1.GroupCheckView, characterID, reason string) {
	t.Helper()
	m := memberOf(v, characterID)
	r := m.GetRoll()
	if !r.GetAutoFailed() || len(r.GetFaces()) != 0 || r.GetAutoFailReasonPt() != reason || m.GetPassed() {
		t.Errorf("%s reads %v, want failed with no die, reason %q", who, m, reason)
	}
}

func TestZeroHPAGroupSaveFailsWithNoDie(t *testing.T) {
	t.Parallel()
	for name, way := range helplessWays() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := newArmed(t)
			way.prepare(t, a)
			asked := strengthGroup(t, a)
			if o := a.groupView(t, a.caio).GetYourOption(); !o.GetAutoFail() || o.GetAutoFailReasonPt() != way.player {
				t.Errorf("the player's option = %v, want an automatic failure for %q", o, way.player)
			}
			taken := a.h.roller.taken()
			res, err := a.rollGroupWith(t, a.caio, asked.GetId(), rollIn())
			if err != nil {
				t.Fatalf("RollGroupCheck() error = %v", err)
			}
			if a.h.roller.taken() != taken {
				t.Error("a die was drawn")
			}
			wantAutoFailedMember(t, "the player", res.GetGroupCheck(), a.toren.GetId(), way.player)
			wantAutoFailedMember(t, "the player on a reread", a.groupView(t, a.caio), a.toren.GetId(), way.player)
			wantAutoFailedMember(t, "the master", a.groupView(t, a.master), a.toren.GetId(), way.master)
			finishGroup(t, a, asked.GetId())
		})
	}
}

// Guard: a group check that is no Strength or Dexterity save draws a die from a helpless member, and
// nobody reads that it fails.
func TestZeroHPGuardOtherGroupRollsDrawADie(t *testing.T) {
	t.Parallel()
	ways := helplessWays()
	for _, key := range []string{"save:wis", "skill:perception"} {
		for _, name := range []string{"at 0 outside", "paralyzed outside"} {
			t.Run(key+" "+name, func(t *testing.T) {
				t.Parallel()
				a := newArmed(t)
				ways[name].prepare(t, a)
				asked := a.mustRequestGroup(t, func(r *playv1.RequestGroupCheckRequest) { r.SkillKey, r.Dc, r.ShowDc = key, 10, true })
				if o := a.groupView(t, a.caio).GetYourOption(); o.GetAutoFail() {
					t.Errorf("the player's option = %v, want a die", o)
				}
				wantWillFail(t, a, false, "")
				taken := a.h.roller.taken()
				res := a.mustRollGroup(t, a.caio, asked.GetId(), 10)
				if r := memberOf(res, a.toren.GetId()).GetRoll(); r.GetAutoFailed() || a.h.roller.taken() != taken+1 {
					t.Errorf("the roll = %v with %d dice, want one die", r, a.h.roller.taken()-taken)
				}
			})
		}
	}
}

// The master's roll for a player fails with no die too.
func TestZeroHPTheMastersGroupRollFailsWithNoDie(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	a.correct(t, a.toren, hpIs(0))
	asked := strengthGroup(t, a)
	taken := a.h.roller.taken()
	if _, err := a.master.contests.RollForPlayer(t.Context(), connect.NewRequest(&playv1.RollForPlayerRequest{
		CampaignId: a.campaignID, IdempotencyKey: newKey(), GroupCheckId: asked.GetId(), CharacterId: a.toren.GetId(), Roll: rollIn(),
	})); err != nil {
		t.Fatalf("RollForPlayer() error = %v", err)
	}
	if a.h.roller.taken() != taken {
		t.Error("a die was drawn")
	}
	wantAutoFailedMember(t, "the master", a.groupView(t, a.master), a.toren.GetId(), "A 0 pontos de vida")
}

// ---- what the others read ----

// wantNothingOfToren checks that a player's read says nothing of why Toren fails a save.
func wantNothingOfToren(t *testing.T, where string, msg proto.Message) {
	t.Helper()
	read := asJSON(t, msg)
	for _, word := range []string{"Paralisado", "paralyzed", "Outra fonte", "zero-hp", "autoFail", "auto_fail"} {
		if strings.Contains(read, word) {
			t.Errorf("%s reads %q: %s", where, word, read)
		}
	}
}

// Guard: a third player reads neither the name of a hidden effect nor that there is one, on a
// scene roll and on a group check.
func TestZeroHPGuardAThirdPlayerReadsNothingOfAHiddenEffect(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	paralyzedByRow(t, a, false)
	actions := saveScene(t, a)
	if _, err := sceneRollAny(a, a.caio, actions[0], false); err != nil {
		t.Fatalf("RollSceneCheck() error = %v", err)
	}
	scene, err := a.ana.play.GetOpenScene(t.Context(), connect.NewRequest(&playv1.GetOpenSceneRequest{CampaignId: a.campaignID}))
	if err != nil {
		t.Fatalf("GetOpenScene() error = %v", err)
	}
	wantNothingOfToren(t, "another player's scene", scene.Msg)

	asked := strengthGroup(t, a)
	wantNothingOfToren(t, "another player's open check", a.groupView(t, a.ana))
	if _, err := a.rollGroupWith(t, a.caio, asked.GetId(), rollIn()); err != nil {
		t.Fatalf("RollGroupCheck() error = %v", err)
	}
	wantNothingOfToren(t, "another player's answered check", a.groupView(t, a.ana))
}

// wantWillFail checks what the master's row of the unanswered Toren says.
func wantWillFail(t *testing.T, a *armed, fails bool, reason string) {
	t.Helper()
	m := memberOf(a.groupView(t, a.master), a.toren.GetId())
	if m.GetAutoFail() != fails || m.GetAutoFailReasonPt() != reason {
		t.Errorf("the master's row = %v, want auto_fail %v for %q", m, fails, reason)
	}
}

func TestZeroHPTheMasterReadsAMemberThatWillFailWithNoDie(t *testing.T) {
	t.Parallel()
	for name, way := range helplessWays() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := newArmed(t)
			way.prepare(t, a)
			asked := strengthGroup(t, a)
			wantWillFail(t, a, true, way.master)
			if _, err := a.rollGroupWith(t, a.caio, asked.GetId(), rollIn()); err != nil {
				t.Fatalf("RollGroupCheck() error = %v", err)
			}
			wantWillFail(t, a, false, "")
		})
	}
}

// Guard: no player reads who will fail with no die, the member's own included. Another player reads
// their own row alone, with no such mark.
func TestZeroHPGuardNoPlayerReadsWhoWillFailWithNoDie(t *testing.T) {
	t.Parallel()
	for name, way := range helplessWays() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := newArmed(t)
			way.prepare(t, a)
			strengthGroup(t, a)
			wantUnmarkedRow(t, "the member's player", a.groupView(t, a.caio), a.toren.GetId())
			other := a.groupView(t, a.ana)
			wantUnmarkedRow(t, "another player", other, a.pens.GetId())
			if m := memberOf(other, a.toren.GetId()); m != nil {
				t.Errorf("another player reads Toren's row %v", m)
			}
		})
	}
}

// wantUnmarkedRow checks that the view has the character's row, with no automatic failure.
func wantUnmarkedRow(t *testing.T, who string, v *playv1.GroupCheckView, characterID string) {
	t.Helper()
	m := memberOf(v, characterID)
	if m == nil || m.GetAutoFail() || m.GetAutoFailReasonPt() != "" {
		t.Errorf("%s reads %v, want the member with no automatic failure", who, m)
	}
}

// The mark follows the conditions while the check is open: when the condition ends the member rolls.
func TestZeroHPAnAutomaticFailureGoesWithItsCondition(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		reason       string
		begin, ended func(t *testing.T, a *armed)
	}{
		"0 hit points": {
			"A 0 pontos de vida",
			func(t *testing.T, a *armed) { t.Helper(); a.correct(t, a.toren, hpIs(0)) },
			func(t *testing.T, a *armed) { t.Helper(); a.correct(t, a.toren, hpIs(5)) },
		},
		"a condition": {
			"Paralisado",
			func(t *testing.T, a *armed) { t.Helper(); a.setConditions(t, inAFight(t, a), "Toren", paralyzedC) },
			func(t *testing.T, a *armed) { t.Helper(); a.setConditions(t, a.get(t, a.master), "Toren") },
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := newArmed(t)
			c.begin(t, a)
			asked := strengthGroup(t, a)
			wantWillFail(t, a, true, c.reason)
			c.ended(t, a)
			wantWillFail(t, a, false, "")
			taken := a.h.roller.taken()
			res, err := a.rollGroupWith(t, a.caio, asked.GetId(), rollIn())
			if err != nil {
				t.Fatalf("RollGroupCheck() error = %v", err)
			}
			r := memberOf(res.GetGroupCheck(), a.toren.GetId()).GetRoll()
			if r.GetAutoFailed() || a.h.roller.taken() != taken+1 {
				t.Errorf("the roll = %v with %d dice, want one die", r, a.h.roller.taken()-taken)
			}
		})
	}
}

// Outside a fight a condition that a visible effect gives too is read by its name, a hidden one beside it or not.
func TestZeroHPAConditionOfAVisibleAndAHiddenEffectReadsItsName(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	paralyzedByRow(t, a, true)
	paralyzedByRow(t, a, false)
	actions := saveScene(t, a)
	if v := actionView(t, a, a.caio, actions[0]); v.GetAutoFailReasonPt() != "Paralisado" {
		t.Errorf("the player's preview = %v, want the reason Paralisado", v)
	}
}
