package characters

import (
	"testing"

	"github.com/jackc/pgx/v5"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// A long rest and exhaustion at 0 hit points (SRD 5.1: a character must have at least 1 hit point to
// gain a long rest's benefits). A test whose comment says "guard" fixes a rule that the others must
// not change.

// exhaustedParty is a party whose warlock has hp hit points, and whose warlock and wizard have one
// level of exhaustion each.
func exhaustedParty(t *testing.T, hp int32) *vitalsDBTable {
	t.Helper()
	tb := newVitalsDBTable(t)
	tb.h.adjustVitals(tb.campaign, tb.warlock.GetId(), &playv1.AdjustCharacterVitalsRequest{HitPointsCurrent: &hp})
	for _, id := range []string{tb.warlock.GetId(), tb.wizard.GetId()} {
		tb.restDBSet("exhaustion", func(tx pgx.Tx) error {
			_, _, err := tb.h.svc.SetExhaustion(t.Context(), tx, tb.campaign, id, 1)
			return err
		})
	}
	return tb
}

// wantExhaustion checks the levels of the warlock and of the wizard after the rest.
func wantExhaustion(t *testing.T, tb *vitalsDBTable, req *playv1.TakeRestRequest, warlock, wizard int32) {
	t.Helper()
	if _, err := tb.restDBTake(req); err != nil {
		t.Fatalf("TakeRest() error = %v", err)
	}
	for id, want := range map[string]int32{tb.warlock.GetId(): warlock, tb.wizard.GetId(): wizard} {
		v, err := tb.h.svc.GetVitals(t.Context(), tb.campaign, id)
		if err != nil {
			t.Fatalf("GetVitals() error = %v", err)
		}
		if got := v.GetExhaustionLevel(); got != want {
			t.Errorf("%s has exhaustion %d, want %d", v.GetName(), got, want)
		}
	}
}

func TestZeroHPALongRestKeepsTheExhaustionOfACharacterAtZero(t *testing.T) {
	t.Parallel()
	wantExhaustion(t, exhaustedParty(t, 0), &playv1.TakeRestRequest{Kind: playv1.RestKind_REST_KIND_LONG}, 1, 0)
}

// Guard: from 1 hit point on, a long rest takes a level; so does it after a heal from 0.
func TestZeroHPGuardALongRestEasesTheExhaustionAboveZero(t *testing.T) {
	t.Parallel()
	long := &playv1.TakeRestRequest{Kind: playv1.RestKind_REST_KIND_LONG}
	wantExhaustion(t, exhaustedParty(t, 1), long, 0, 0)
	tb := exhaustedParty(t, 0)
	hp := int32(5)
	tb.h.adjustVitals(tb.campaign, tb.warlock.GetId(), &playv1.AdjustCharacterVitalsRequest{HitPointsCurrent: &hp})
	wantExhaustion(t, tb, long, 0, 0)
}

// Guard: a long rest without food or drink, and a short rest, take no level from anybody.
func TestZeroHPGuardRestsThatEaseNoExhaustion(t *testing.T) {
	t.Parallel()
	for name, req := range map[string]*playv1.TakeRestRequest{
		"long, without food": {Kind: playv1.RestKind_REST_KIND_LONG, WithoutFoodOrDrink: true},
		"short":              {Kind: playv1.RestKind_REST_KIND_SHORT},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			wantExhaustion(t, exhaustedParty(t, 0), req, 1, 1)
		})
	}
}
