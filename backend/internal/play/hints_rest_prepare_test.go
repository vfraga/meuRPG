package play

import (
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// A long rest that changes no number of a character still opens its window to prepare spells: the master and its player hear
// its vitals, in the first call and in the repeat of the key (#1125). The window to attune, which the rest opens for everybody,
// is not told: another player hears no vitals.
func TestTakeRestReplayTellsWhoseWindowToPrepareOpened(t *testing.T) {
	t.Parallel()
	r := newRestTable(t) // Doran (Caio's) prepares spells and nobody has spent anything
	if r.vitals(t, r.master, r.multiclassed).GetPrepareOpen() {
		t.Fatal("Doran's window to prepare is open before the rest: the test proves nothing")
	}
	req := &playv1.TakeRestRequest{CampaignId: r.campaign, Kind: playv1.RestKind_REST_KIND_LONG, IdempotencyKey: newKey()}
	g := newHintRig(t, r.h, r.campaign, r.master, map[string]*user{"Ana": r.ana, "Caio": r.caio})
	for _, phase := range []string{"the rest", "the repeat"} {
		if _, err := r.master.resource.TakeRest(t.Context(), connect.NewRequest(proto.Clone(req).(*playv1.TakeRestRequest))); err != nil {
			t.Fatalf("%s: TakeRest() error = %v", phase, err)
		}
		wantOnlyDoransVitals(t, phase, g.drain(), r.multiclassed.GetId())
	}
}

// wantOnlyDoransVitals fails unless the master and Caio heard Doran's vitals with the window to prepare open, and Ana no vitals.
func wantOnlyDoransVitals(t *testing.T, phase string, heard map[string][]*playv1.WatchGameSessionResponse, doran string) {
	t.Helper()
	for _, who := range []string{"master", "Caio"} {
		var got *playv1.CharacterVitals
		for _, ev := range heard[who] {
			if v := ev.GetVitalsChanged().GetVitals(); v.GetCharacterId() == doran {
				got = v
			}
		}
		if !got.GetPrepareOpen() {
			t.Errorf("%s: %s heard %v of Doran, want his vitals with the window to prepare open", phase, who, got)
		}
	}
	for _, ev := range heard["Ana"] {
		if v := ev.GetVitalsChanged().GetVitals(); v != nil {
			t.Errorf("%s: Ana heard the vitals of %s, want no vitals", phase, v.GetName())
		}
	}
}
