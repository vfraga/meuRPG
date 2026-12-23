package rulewarn

import (
	"errors"
	"slices"
	"testing"

	"google.golang.org/protobuf/proto"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

const (
	spellRange = playv1.MasterRule_MASTER_RULE_SPELL_RANGE
	cover      = playv1.MasterRule_MASTER_RULE_TOTAL_COVER
	used       = playv1.MasterRule_MASTER_RULE_ACTION_USED
)

func TestTake(t *testing.T) {
	t.Parallel()
	refusal := errors.New("too far")
	var c Collector
	if err := c.Take(false, Break{Rule: spellRange}, refusal); !errors.Is(err, refusal) || len(c.Past()) != 0 {
		t.Errorf("a player: error = %v, past = %v, want the refusal and nothing noted", err, c.Past())
	}
	if err := c.Take(true, Break{Rule: spellRange}, nil); err != nil || len(c.Past()) != 0 {
		t.Errorf("a rule kept: error = %v, past = %v, want nothing noted", err, c.Past())
	}
	if err := c.Take(true, Break{Rule: spellRange}, refusal); err != nil || !slices.Equal(c.Past(), []playv1.MasterRule{spellRange}) {
		t.Errorf("the master: error = %v, past = %v, want the break noted", err, c.Past())
	}
}

func TestOneBreakForEachRuleAndTargetInTheOrderOfTheEnum(t *testing.T) {
	t.Parallel()
	var c Collector
	c.Note(Break{Rule: used, Breaker: "me"})
	c.Note(Break{Rule: spellRange, Breaker: "me", Target: "a", MissingFt: 5})
	c.Note(Break{Rule: spellRange, Breaker: "me", Target: "a", MissingFt: 50})
	c.Note(Break{Rule: spellRange, Breaker: "me", Target: "b", MissingFt: 10})
	want := &playv1.MasterRuleWarning{Rules: []playv1.MasterRule{spellRange, used}, Breaks: []*playv1.MasterRuleBreak{
		{Rule: spellRange, TargetId: "a", MissingFt: 5}, {Rule: spellRange, TargetId: "b", MissingFt: 10}, {Rule: used},
	}}
	if got := c.Warning(); !proto.Equal(got, want) {
		t.Errorf("Warning() = %v, want %v", got, want)
	}
	if c.Breaker() != "me" {
		t.Errorf("Breaker() = %q", c.Breaker())
	}
}

func TestConfirmationCoversOnlyTheRulesItNames(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		confirmed, unconfirmed []playv1.MasterRule
	}{
		"none":                             {nil, []playv1.MasterRule{spellRange, used}},
		"one":                              {[]playv1.MasterRule{used}, []playv1.MasterRule{spellRange}},
		"unknown":                          {[]playv1.MasterRule{99, 0}, []playv1.MasterRule{spellRange, used}},
		"all, and one that nothing breaks": {[]playv1.MasterRule{spellRange, used, cover}, nil},
	} {
		var c Collector
		c.Note(Break{Rule: spellRange})
		c.Note(Break{Rule: used})
		c.Confirm(tc.confirmed...)
		if got := c.Unconfirmed(); !slices.Equal(got, tc.unconfirmed) {
			t.Errorf("%s: Unconfirmed() = %v, want %v", name, got, tc.unconfirmed)
		}
		if w := c.Warning(); (w == nil) != (len(tc.unconfirmed) == 0) || (w != nil && len(w.GetBreaks()) != 2) {
			t.Errorf("%s: Warning() = %v, want every break while one is unconfirmed", name, w)
		}
		if got := c.Past(); !slices.Equal(got, []playv1.MasterRule{spellRange, used}) {
			t.Errorf("%s: Past() = %v, want only the rules broken", name, got)
		}
	}
}

func TestInheritedRulesAreNotAskedButKept(t *testing.T) {
	t.Parallel()
	var c Collector
	c.Inherit("me", used, 0, 99)
	if got := c.Past(); !slices.Equal(got, []playv1.MasterRule{used}) || c.Breaker() != "me" || c.Warning() != nil {
		t.Errorf("Past() = %v, Breaker() = %q, Warning() = %v", got, c.Breaker(), c.Warning())
	}
	c.Note(Break{Rule: used})
	c.Note(Break{Rule: cover, Breaker: "me"})
	if w := c.Warning(); !slices.Equal(w.GetRules(), []playv1.MasterRule{cover}) || len(w.GetBreaks()) != 1 {
		t.Errorf("Warning() = %v, want the new rule alone", w)
	}
	c.Confirm(cover)
	if got := c.Past(); c.Warning() != nil || !slices.Equal(got, []playv1.MasterRule{cover, used}) {
		t.Errorf("Past() = %v, Warning() = %v, want both kept and no warning", got, c.Warning())
	}
}

func TestKeepNamesOnlyTheRulesPast(t *testing.T) {
	t.Parallel()
	var c Collector
	c.Note(Break{Rule: spellRange})
	req := &playv1.CastSpellRequest{SpellKey: "spell:x", ConfirmedRules: []playv1.MasterRule{spellRange, cover}}
	got, ok := c.Keep(req).(*playv1.CastSpellRequest)
	if !ok || got.GetSpellKey() != "spell:x" || !slices.Equal(got.GetConfirmedRules(), []playv1.MasterRule{spellRange}) {
		t.Errorf("Keep() = %v", got)
	}
	if len(req.GetConfirmedRules()) != 2 {
		t.Errorf("Keep() changed the request: %v", req)
	}
	for _, msg := range []proto.Message{&playv1.CastSpellRequest{}, &playv1.RollDamageRequest{}} {
		if c.Keep(msg) != msg {
			t.Errorf("Keep(%T) with no confirmed_rules made a copy", msg)
		}
	}
}

func TestTakeEconomy(t *testing.T) {
	t.Parallel()
	const spent = playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_ACTION_USED
	refusal := errors.New("used")
	var c Collector
	if err := c.TakeEconomy(false, false, "me", spent, refusal); !errors.Is(err, refusal) || len(c.Past()) != 0 {
		t.Errorf("a player: error = %v, past = %v, want the refusal and nothing noted", err, c.Past())
	}
	if err := c.TakeEconomy(true, false, "me", playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NO_SLOT, refusal); !errors.Is(err, refusal) || len(c.Past()) != 0 {
		t.Errorf("another reason: error = %v, past = %v, want it back", err, c.Past())
	}
	if err := c.TakeEconomy(false, true, "me", spent, refusal); err != nil || len(c.Past()) != 0 {
		t.Errorf("a player's die: error = %v, past = %v, want nothing", err, c.Past())
	}
	if err := c.TakeEconomy(true, false, "me", spent, refusal); err != nil || !slices.Equal(c.Past(), []playv1.MasterRule{used}) || c.Breaker() != "me" {
		t.Errorf("the master: error = %v, past = %v, want the break noted", err, c.Past())
	}
}
