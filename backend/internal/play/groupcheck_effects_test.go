package play

import (
	"strconv"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/encoding/protojson"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The effects on a character count in every roll it makes (RN-22): an asked check or saving throw takes the same
// dice and bonuses as a scene roll, and ends the effect a single roll spends. These tests use the app's dice and queue
// none, so the d20 comes up 10, a d4 4 and a d8 8. Each compares a roll with the same roll without the effect.

const (
	baneKey             = "spell:bane"
	passWithoutTraceKey = "spell:pass-without-trace"
	effectNoteKind      = "effect_bonus"
	investigationKey    = "skill:investigation"
)

// askAndRoll asks a check of the party, rolls u's own character in it, closes it and returns the roll as u read it.
func (a *armed) askAndRoll(t *testing.T, u *user, characterID, skill string) *playv1.CheckRoll {
	t.Helper()
	check := a.mustRequestGroup(t, func(r *playv1.RequestGroupCheckRequest) { r.SkillKey = skill })
	res, err := a.rollGroupWith(t, u, check.GetId(), rollIn())
	if err != nil {
		t.Fatalf("RollGroupCheck(%s) error = %v", skill, err)
	}
	a.mustCloseGroup(t, check.GetId())
	return memberOf(res.GetGroupCheck(), characterID).GetRoll()
}

// masterAsksAndRolls asks a check of the party, has the master roll for the character, closes it and returns the roll as
// the master read it.
func (a *armed) masterAsksAndRolls(t *testing.T, characterID, skill string) *playv1.CheckRoll {
	t.Helper()
	check := a.mustRequestGroup(t, func(r *playv1.RequestGroupCheckRequest) { r.SkillKey = skill })
	res, err := a.master.contests.RollForPlayer(t.Context(), connect.NewRequest(&playv1.RollForPlayerRequest{
		CampaignId: a.campaignID, IdempotencyKey: newKey(), GroupCheckId: check.GetId(), CharacterId: characterID, Roll: rollIn(),
	}))
	if err != nil {
		t.Fatalf("RollForPlayer(%s) error = %v", skill, err)
	}
	a.mustCloseGroup(t, check.GetId())
	return memberOf(res.Msg.GetGroupCheck(), characterID).GetRoll()
}

// effectNotes are the labels of what the effects added to the roll.
func effectNotes(roll *playv1.CheckRoll) []string {
	var out []string
	for _, n := range roll.GetNotes() {
		if n.GetKind() == effectNoteKind {
			out = append(out, n.GetLabelPt())
		}
	}
	return out
}

// wantAdded checks that the roll is the plain one plus delta, with the effect notes named and no other.
func wantAdded(t *testing.T, what string, roll, plain *playv1.CheckRoll, delta int32, notes ...string) {
	t.Helper()
	if got, want := roll.GetTotal(), plain.GetTotal()+delta; got != want {
		t.Errorf("%s: total = %d, want %d (%d without the effect)", what, got, want, plain.GetTotal())
	}
	if got := strings.Join(effectNotes(roll), "; "); got != strings.Join(notes, "; ") {
		t.Errorf("%s: effect notes = %q, want %q", what, got, strings.Join(notes, "; "))
	}
}

func (a *armed) wantEffectRows(t *testing.T, what, key string, want int) {
	t.Helper()
	if got := a.effectRows(t, a.toren.GetId(), key); got != want {
		t.Errorf("%s: %d effects of %s, want %d", what, got, key, want)
	}
}

func TestGuidanceAddsAD4ToAnAskedCheckAndThenEnds(t *testing.T) {
	t.Parallel()
	for name, skill := range map[string]string{"a skill": investigationKey, "an ability": "ability:int"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := newArmed(t)
			plain := a.askAndRoll(t, a.caio, a.toren.GetId(), skill)
			a.mustGiveEffect(t, guidanceKey, []*charactersv1.Character{a.toren})
			wantAdded(t, "the check with Guidance", a.askAndRoll(t, a.caio, a.toren.GetId(), skill), plain, 4, "Orientação +1d4: 4")
			a.wantEffectRows(t, "after the check", guidanceKey, 0)
			wantAdded(t, "the next check", a.askAndRoll(t, a.caio, a.toren.GetId(), skill), plain, 0)
		})
	}
}

func TestBlessAndBaneCountOnAnAskedSaveAndStay(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, key, note string
		delta           int32
	}{
		{"Bless", blessKey, "Bênção +1d4: 4", 4},
		{"Bane", baneKey, "Perdição -1d4: 4", -4},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			a := newArmed(t)
			plain := a.askAndRoll(t, a.caio, a.toren.GetId(), "save:wis")
			a.mustGiveEffect(t, c.key, []*charactersv1.Character{a.toren})
			wantAdded(t, "the save", a.askAndRoll(t, a.caio, a.toren.GetId(), "save:wis"), plain, c.delta, c.note)
			a.wantEffectRows(t, "after the save", c.key, 1)
		})
	}
}

func TestPassWithoutTraceAddsToAnAskedStealthCheck(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	plain := a.askAndRoll(t, a.caio, a.toren.GetId(), stealthKey)
	a.mustGiveEffect(t, passWithoutTraceKey, []*charactersv1.Character{a.toren})
	wantAdded(t, "the Stealth check", a.askAndRoll(t, a.caio, a.toren.GetId(), stealthKey), plain, 10, "Passos sem Pegadas +10")
	a.wantEffectRows(t, "after the check", passWithoutTraceKey, 1)
}

func TestTheMastersRollForAPlayerTakesTheEffectsOfTheCharacter(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, key, skill, note string
		delta                  int32
		left                   int
	}{
		{"a die spent", guidanceKey, investigationKey, "Orientação +1d4: 4", 4, 0},
		{"a die kept", blessKey, "save:wis", "Bênção +1d4: 4", 4, 1},
		{"a flat bonus", passWithoutTraceKey, stealthKey, "Passos sem Pegadas +10", 10, 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			a := newArmed(t)
			plain := a.masterAsksAndRolls(t, a.toren.GetId(), c.skill)
			a.mustGiveEffect(t, c.key, []*charactersv1.Character{a.toren})
			wantAdded(t, "the master's roll", a.masterAsksAndRolls(t, a.toren.GetId(), c.skill), plain, c.delta, c.note)
			a.wantEffectRows(t, "after the roll", c.key, c.left)
		})
	}
}

// A roll kept for the Bardic Inspiration die ends nothing while the question waits.
func TestAnAskedCheckKeptForTheBardicDieEndsGuidanceWithTheAnswer(t *testing.T) {
	t.Parallel()
	a := newResourceTable(t)
	plain := a.askAndRoll(t, a.caio, a.toren.GetId(), investigationKey)
	a.mustGiveEffect(t, guidanceKey, []*charactersv1.Character{a.toren})
	if _, err := a.giveOutside(t, a.bia, a.toren.GetId()); err != nil {
		t.Fatalf("give the die: %v", err)
	}
	check := a.mustRequestGroup(t, func(r *playv1.RequestGroupCheckRequest) { r.SkillKey = investigationKey })
	held, err := a.rollGroupWith(t, a.caio, check.GetId(), rollIn())
	if err != nil || held.GetHeldRollOffer().GetDie() == nil {
		t.Fatalf("RollGroupCheck() = %v, %v; want the die's question", held, err)
	}
	a.wantEffectRows(t, "while the question waits", guidanceKey, 1)
	if _, err := a.answerOutside(t, a.caio, held.GetHeldRollOffer().GetHoldId(), true, true, 0); err != nil {
		t.Fatalf("AnswerOutsideInspiration() error = %v", err)
	}
	roll := memberOf(a.groupView(t, a.caio), a.toren.GetId()).GetRoll()
	wantAdded(t, "the settled roll (the d8's 8 and the d4's 4)", roll, plain, 8+4, "Orientação +1d4: 4")
	a.wantEffectRows(t, "after the answer", guidanceKey, 0)
}

// A roll kept for Lucky ends nothing while the question waits. The d4 may be rolled before or after the answer, so the
// test takes its face from the note.
func TestAnAskedCheckKeptForLuckyEndsGuidanceWithTheAnswer(t *testing.T) {
	t.Parallel()
	a := newResourceTable(t)
	dalila, dalilaID := joinDalila(t, a.h, a.master, a.campaignID)
	plain := a.askAndRoll(t, dalila, dalilaID, investigationKey)
	a.mustGiveEffect(t, guidanceKey, []*charactersv1.Character{{Id: dalilaID}})
	check := a.mustRequestGroup(t, func(r *playv1.RequestGroupCheckRequest) { r.SkillKey = investigationKey })
	a.h.roller.queue(1, 1) // the d20 shows a 1 whichever die is rolled first
	held, err := a.rollGroupWith(t, dalila, check.GetId(), rollIn())
	if err != nil || held.GetHeldRollOffer().GetLucky() == nil {
		t.Fatalf("RollGroupCheck() = %v, %v; want Lucky's question", held, err)
	}
	if got := a.effectRows(t, dalilaID, guidanceKey); got != 1 {
		t.Errorf("while the question waits: %d effects of Guidance, want 1", got)
	}
	if _, err := answerOutsideLucky(t, dalila, a.campaignID, held.GetHeldRollOffer().GetHoldId(), outsideRerollTyped(14)); err != nil {
		t.Fatalf("AnswerOutsideLucky() error = %v", err)
	}
	roll := memberOf(a.groupView(t, dalila), dalilaID).GetRoll()
	const prefix = "Orientação +1d4: "
	notes := strings.Join(effectNotes(roll), "; ")
	die, err := strconv.Atoi(strings.TrimPrefix(notes, prefix))
	if !strings.HasPrefix(notes, prefix) || err != nil {
		t.Fatalf("effect notes = %q, want the d4 of Guidance", notes)
	}
	// The plain roll counted a 10; this one counts the 14.
	wantAdded(t, "the settled roll", roll, plain, 4+clamp32(die, 1, 4), notes)
	if got := a.effectRows(t, dalilaID, guidanceKey); got != 0 {
		t.Errorf("after the answer: %d effects of Guidance, want 0", got)
	}
}

// RN-20: what an effect the master hides adds counts, and the player reads "Outra fonte": no name and no key of the effect
// in what comes back to them. The master reads the name.
func TestAHiddenEffectOnAnAskedCheckReadsAsAnotherSource(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, key, skill, ofPlayer, ofMaster string
		delta                                int32
	}{
		{"a die", guidanceKey, investigationKey, "Outra fonte +1d4: 4", "Orientação +1d4: 4", 4},
		{"a flat bonus", passWithoutTraceKey, stealthKey, "Outra fonte +10", "Passos sem Pegadas +10", 10},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			a := newArmed(t)
			plain := a.askAndRoll(t, a.caio, a.toren.GetId(), c.skill)
			a.mustGiveEffect(t, c.key, []*charactersv1.Character{a.toren}, func(r *playv1.AddCharacterEffectRequest) { r.PlayerVisible = new(false) })
			check := a.mustRequestGroup(t, func(r *playv1.RequestGroupCheckRequest) { r.SkillKey = c.skill })
			res, err := a.rollGroupWith(t, a.caio, check.GetId(), rollIn())
			if err != nil {
				t.Fatalf("RollGroupCheck() error = %v", err)
			}
			wantAdded(t, "the player's read", memberOf(res.GetGroupCheck(), a.toren.GetId()).GetRoll(), plain, c.delta, c.ofPlayer)
			name, _, _ := strings.Cut(c.ofMaster, " +")
			body, err := protojson.Marshal(res)
			if err != nil || strings.Contains(string(body), name) || strings.Contains(string(body), c.key) {
				t.Errorf("the player's answer names the hidden effect (%v): %s", err, body)
			}
			roll := memberOf(a.groupView(t, a.master), a.toren.GetId()).GetRoll()
			wantAdded(t, "the master's read", roll, plain, c.delta, c.ofMaster)
		})
	}
}

func TestAnAskedSaveThatFailsWithNoDieSpendsNoEffect(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	a.mustGiveEffect(t, "condition:paralyzed", []*charactersv1.Character{a.toren})
	a.mustGiveEffect(t, resistanceKey, []*charactersv1.Character{a.toren})
	roll := a.askAndRoll(t, a.caio, a.toren.GetId(), "save:dex")
	if !roll.GetAutoFailed() || len(roll.GetFaces()) != 0 || len(effectNotes(roll)) != 0 {
		t.Errorf("the save = %v, want a failure with no die and nothing added", roll)
	}
	a.wantEffectRows(t, "after the save", resistanceKey, 1)
}

// In a running combat the Guidance is a state of the combatant: it counts and ends there.
func TestGuidanceOfARunningCombatCountsOnAnAskedCheck(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.closeFight(t)
	plain := a.askAndRoll(t, a.caio, a.toren.GetId(), investigationKey)
	a.mustAddEffect(t, e, guidanceKey, []string{"Toren"}, withCaster(t, a, "Pensantus"))
	wantAdded(t, "the check in the combat", a.askAndRoll(t, a.caio, a.toren.GetId(), investigationKey), plain, 4, "Orientação +1d4: 4")
	if f := cardOf(t, byLabel(t, a.get(t, a.master), "Toren"), guidanceKey); f != nil {
		t.Errorf("Toren still has %v after the check", f)
	}
}
