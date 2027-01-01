package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// hiddenEvents are the events of creatures hidden or shown, as "key key key" of each payload, oldest first.
func (a *armed) hiddenEvents(t *testing.T) []string {
	t.Helper()
	var out []string
	if err := a.h.pool.QueryRow(t.Context(), `SELECT coalesce(array_agg((SELECT string_agg(k, ' ' ORDER BY k) FROM jsonb_object_keys(payload) k) ORDER BY seq), '{}')
		FROM session_events WHERE kind = 'combatant_hidden_set'`).Scan(&out); err != nil {
		t.Fatalf("read the events: %v", err)
	}
	return out
}

func TestRN10_ABandIsShownInOneChange(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.monsterSetup(t, false)
	band := a.mustAddMonsters(t, e, func(r *playv1.AddMonstersRequest) { r.Count = 3 }).GetCombatantIds()
	toren := byLabel(t, e, "Toren").GetId()
	send := func(key, one string, hidden bool, ids ...string) (*playv1.Encounter, error) {
		res, err := a.master.combat.SetCombatantHidden(t.Context(), connect.NewRequest(&playv1.SetCombatantHiddenRequest{
			CampaignId: a.campaignID, EncounterId: e.GetId(), IdempotencyKey: key, CombatantId: one, CombatantIds: ids, Hidden: hidden,
		}))
		if err != nil {
			return nil, err
		}
		return res.Msg.GetEncounter(), nil
	}
	a.refusedBands(t, e, band, toren, send)

	if _, err := send(newKey(), band[0], false); err != nil {
		t.Fatalf("SetCombatantHidden(one) error = %v", err)
	}
	single := a.hiddenEvents(t)
	before := a.get(t, a.master)
	key := newKey()
	got, err := send(key, "", false, band...)
	if err != nil {
		t.Fatalf("SetCombatantHidden(a band) error = %v", err)
	}
	if got.GetRevision() != before.GetRevision()+1 {
		t.Errorf("the band made revision %d from %d, want one change", got.GetRevision(), before.GetRevision())
	}
	for _, c := range got.GetCombatants() {
		if slices.Contains(band, c.GetId()) && c.GetHidden() {
			t.Errorf("%s is still hidden", c.GetLabel())
		}
	}
	// The one shown already is skipped; each of the others has the event of a single call.
	if events := a.hiddenEvents(t); len(events) != 3 || events[1] != single[0] || events[2] != single[0] {
		t.Errorf("the events = %q, want 3 shaped as %q", events, single[0])
	}
	if _, err := send(key, "", false, band...); err != nil || len(a.hiddenEvents(t)) != 3 {
		t.Errorf("the band again = %v with %d events, want the same answer", err, len(a.hiddenEvents(t)))
	}
}

func TestRN10_ABandThatIsThereAlreadyChangesNothing(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.monsterSetup(t, false)
	band := a.mustAddMonsters(t, e, func(r *playv1.AddMonstersRequest) { r.Count = 2 }).GetCombatantIds()
	before := a.get(t, a.master)
	res, err := a.master.combat.SetCombatantHidden(t.Context(), connect.NewRequest(&playv1.SetCombatantHiddenRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), IdempotencyKey: newKey(), CombatantIds: band, Hidden: true,
	}))
	if err != nil {
		t.Fatalf("SetCombatantHidden(hidden already) error = %v", err)
	}
	if got := res.Msg.GetEncounter().GetRevision(); got != before.GetRevision() || len(a.hiddenEvents(t)) != 0 {
		t.Errorf("revision %d from %d and %d events, want no change", got, before.GetRevision(), len(a.hiddenEvents(t)))
	}
}

// refusedBands checks that one combatant that cannot be shown refuses the whole band, and that nothing is written.
func (a *armed) refusedBands(t *testing.T, e *playv1.Encounter, band []string, toren string, send func(key, one string, hidden bool, ids ...string) (*playv1.Encounter, error)) {
	t.Helper()
	before := a.get(t, a.master)
	for name, tc := range map[string]struct {
		one  string
		ids  []string
		code connect.Code
	}{
		"both":                 {one: band[0], ids: band[1:], code: connect.CodeInvalidArgument},
		"neither":              {code: connect.CodeInvalidArgument},
		"41 ids":               {ids: slices.Repeat(band[:1], 41), code: connect.CodeInvalidArgument},
		"one twice":            {ids: []string{band[0], band[1], band[0]}, code: connect.CodeInvalidArgument},
		"a player's among":     {ids: []string{band[0], toren}, code: connect.CodeInvalidArgument},
		"one not in the fight": {ids: []string{band[0], newKey()}, code: connect.CodeNotFound},
	} {
		_, err := send(newKey(), tc.one, false, tc.ids...)
		wantCode(t, name, err, tc.code)
	}
	after := a.get(t, a.master)
	if after.GetRevision() != before.GetRevision() || len(a.hiddenEvents(t)) != 0 {
		t.Fatalf("the refusals left revision %d (was %d) and %d events", after.GetRevision(), before.GetRevision(), len(a.hiddenEvents(t)))
	}
}
