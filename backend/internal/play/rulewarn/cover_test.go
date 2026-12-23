package rulewarn

import (
	"slices"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

func TestATotalCoverGonePastIsWithheldFromWhoDoesNotKnowIt(t *testing.T) {
	t.Parallel()
	cover, spell := playv1.MasterRule_MASTER_RULE_TOTAL_COVER, playv1.MasterRule_MASTER_RULE_SPELL_RANGE
	var c Collector
	c.Note(Break{Rule: spell, Target: "a"})
	if hidden, _ := c.CoverWithheld(); hidden {
		t.Error("withheld with no cover gone past")
	}
	c.Note(Break{Rule: cover, Target: "a"})
	c.NoteCover(true, []string{"ana"})
	if hidden, seenBy := c.CoverWithheld(); !hidden || !slices.Equal(seenBy, []string{"ana"}) {
		t.Errorf("CoverWithheld() = %v, %v", hidden, seenBy)
	}
	c.NoteCover(false, nil)
	if hidden, _ := c.CoverWithheld(); hidden {
		t.Error("withheld though one cover is not restricted")
	}
	if got := WithoutCover(c.Past()); !slices.Equal(got, []playv1.MasterRule{spell}) {
		t.Errorf("WithoutCover() = %v", got)
	}
}
