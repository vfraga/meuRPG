package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// The list a player reads gives the mode they read, also with what joins the roll afterwards (the Inspiration) and with
// what they may not read (RN-10, RN-22, RN-43). A trap relies on no sight, so Blur does nothing against it (SRD 5.1).
// These tests need the database (MEURPG_TEST_DATABASE_URL).

const (
	spiderKey       = "monster:giant-wolf-spider" // blindsight of 10 ft
	inspirationLine = "FAVOR ADVANTAGE"
)

// newSpiderCave is the cave of the Blur fixture with Brisa a druid in the form of a Giant Wolf Spider: a player's
// attacker with blindsight.
func newSpiderCave(t *testing.T) *cave {
	t.Helper()
	pair := blurPair(t)
	c := newCaveFrom(t, func(a *armed) {
		t.Helper()
		pair(a)
		a.bri = a.bia.hero(t, a.campaignID, "Brisa", "class:druid", "race:human", 5,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 16, Constitution: 14, Intelligence: 10, Wisdom: 16, Charisma: 8}, nil, nil)
	})
	c.mustAssume(t, c.bia, c.bri, spiderKey)
	return c
}

// grantInspiration has the master give the character the Inspiration.
func (a *armed) grantInspiration(t *testing.T, characterID string) {
	t.Helper()
	if _, err := a.master.favor.GrantFavor(t.Context(), connect.NewRequest(&playv1.GrantFavorRequest{
		CampaignId: a.campaignID, CharacterId: characterID, IdempotencyKey: newKey(),
	})); err != nil {
		t.Fatalf("GrantFavor() error = %v", err)
	}
}

func inAppWithFavor(r *playv1.RollAttackRequest) {
	inAppRoll(r)
	r.SpendFavor = true
}

// wantAgreeing checks the mode, the exact lines and that the lines give the mode.
func wantAgreeing(t *testing.T, what string, mode playv1.RollMode, sources []*playv1.AdvantageSource, want playv1.RollMode, lines ...string) {
	t.Helper()
	slices.Sort(lines)
	if got := sourceLines(sources); mode != want || !slices.Equal(got, lines) {
		t.Errorf("%s: mode %v, list %v; want %v, %v", what, mode, got, want, lines)
	}
	if got := resolved(sources); got != mode {
		t.Errorf("%s: the list gives %v, the mode read is %v", what, got, mode)
	}
}

// spiderBites is the druid's attack in the form, as its player reads the options and then rolls it.
func (c *cave) spiderBites(t *testing.T, e *playv1.Encounter, target string, roll func(*playv1.RollAttackRequest), want playv1.RollMode, options, lines []string) {
	t.Helper()
	lists := c.mustOptions(t, c.bia, e, "Brisa").GetAttackTargets()
	if len(lists) == 0 {
		t.Fatal("the spider form has no attack")
	}
	key := lists[0].GetAttackKey()
	tg := targetOf(c.mustOptions(t, c.bia, e, "Brisa"), key, target)
	if tg == nil {
		t.Fatalf("the bite has no target %s", target)
	}
	wantAgreeing(t, "options", tg.GetRollMode(), tg.GetSources(), playv1.RollMode_ROLL_MODE_NORMAL, options...)
	got := c.mustAttack(t, c.bia, e, "Brisa", key, target, roll).GetRoll()
	wantAgreeing(t, "RollAttack", got.GetMode(), got.GetSources(), want, lines...)
}

// A trap is not a creature: a blurred character it attacks in a combat rolls one d20 and reads no Blur.
func TestATrapsAttackTakesNothingFromBlur(t *testing.T) {
	t.Parallel()
	r := newTrapRigOn(t, newBlurCave(t))
	trap := r.barkDart(t, "Dardo", 15)
	e := r.fight(t)
	e = r.passTo(t, e, "Pensantus")
	r.blur(t, e)
	r.mustBlur(t)
	r.h.roller.queue(11, 3, 3)
	res, err := r.fireByHand(t, trap, r.id(t, "Pensantus"))
	r.h.roller.drain()
	if err != nil {
		t.Fatalf("FireTrap() error = %v", err)
	}
	got := res.GetFiring().GetCaught()[0].GetAttacks()[0]
	if n := len(got.GetRoll().GetFaces()); n != 1 || got.GetMode() != playv1.RollMode_ROLL_MODE_NORMAL || carriesKind(got.GetSources(), targetEffectSource) {
		t.Errorf("the dart = %d d20, mode %v, sources %v; want one d20, normal and no source of the blur", n, got.GetMode(), got.GetSources())
	}
}

// Toren is invisible and his target perceives him: with the Inspiration the list is what he expects and it.
func TestTheInspirationOfAPerceivedInvisibleAttackerReadsAsTheModeRolled(t *testing.T) {
	t.Parallel()
	c, e := sensedFight(t, "monster:giant-bat")
	c.setConditions(t, e, "Toren", veilCondition)
	c.grantInspiration(t, c.toren.GetId())
	got := c.mustAttack(t, c.caio, e, "Toren", battleaxe, "Vigia", inAppWithFavor).GetRoll()
	wantAgreeing(t, "RollAttack", got.GetMode(), got.GetSources(), playv1.RollMode_ROLL_MODE_ADVANTAGE, invisibleLine, inspirationLine)
}

// An attacker spared from Blur spends the Inspiration: the line of the blur, false, cannot be made to agree and goes.
func TestTheInspirationOfAnAttackerSparedFromBlurReadsAsTheModeRolled(t *testing.T) {
	t.Parallel()
	c := newSpiderCave(t)
	e := c.bestiaryFight(t, false, beast{"Vigia", "monster:orc", 5, 7})
	e = c.passTo(t, e, "Pensantus")
	c.blur(t, e)
	c.mustBlur(t)
	c.grantInspiration(t, c.bri.GetId())
	e = c.passTo(t, e, "Brisa")
	c.spiderBites(t, e, "Pensantus", inAppWithFavor, playv1.RollMode_ROLL_MODE_ADVANTAGE,
		[]string{"TARGET_EFFECT DISADVANTAGE", "OTHER_SOURCE ADVANTAGE"}, []string{inspirationLine})
}

// A Blur the master hides and the attacker's blindsight beats is nothing the player knows: an empty list.
func TestAHiddenBlurThatASenseBeatsIsNoLineForThePlayer(t *testing.T) {
	t.Parallel()
	c := newSpiderCave(t)
	e := c.bestiaryFight(t, false, beast{"Vigia", "monster:orc", 5, 7})
	e = c.passTo(t, e, "Pensantus")
	c.blur(t, e)
	id := c.mustBlur(t).GetId()
	if _, err := c.rpcVisibility(t, c.master, e, id, func(r *playv1.SetLastingEffectVisibilityRequest) {
		t.Helper()
		r.PlayerVisible = false
	}); err != nil {
		t.Fatalf("SetLastingEffectVisibility() error = %v", err)
	}
	e = c.passTo(t, e, "Brisa")
	c.spiderBites(t, e, "Pensantus", inAppRoll, playv1.RollMode_ROLL_MODE_NORMAL, nil, nil)
}

// An NPC's Invisibility is named to who attacks it, so the player knows it: beaten by blindsight, one other source answers it.
func TestAnNPCsInvisibilityThatASenseBeatsReadsAsTheModeRolled(t *testing.T) {
	t.Parallel()
	c := newSpiderCave(t)
	e := c.bestiaryFight(t, false, beast{"Vigia", "monster:orc", 5, 7})
	e = c.passTo(t, e, "Pensantus")
	c.veil(t, e, "Vigia")
	c.mustVeil(t, "Vigia", veilKey)
	e = c.passTo(t, e, "Brisa")
	lines := []string{"INVISIBLE_TARGET DISADVANTAGE", "OTHER_SOURCE ADVANTAGE"}
	c.spiderBites(t, e, "Vigia", inAppRoll, playv1.RollMode_ROLL_MODE_NORMAL, lines, lines)
}
