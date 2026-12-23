package castrow

import (
	"slices"
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
)

func TestToldOf(t *testing.T) {
	t.Parallel()
	party := []link.Character{{ID: "c1", PlayerUserID: "u1"}, {ID: "c2", PlayerUserID: "u2"}, {ID: "c3"}}
	got := ToldOf(true, false, []string{"u2", "u9"}, party, []*playv1.CharacterVitals{{CharacterId: "c1"}, nil})
	if !got.Casts || got.Everyone || !slices.Equal(got.Hearers, []string{"c2"}) || !slices.Equal(got.Vitals, []string{"c1"}) {
		t.Errorf("ToldOf() = %+v", got)
	}
	if users := got.Users(party); !slices.Contains(users, "u2") || !slices.Contains(users, "u9") || slices.Contains(users, "u1") {
		t.Errorf("Users() = %v, want the player of c2 and the one with no character", users)
	}
	kept := &Told{Casts: true, Hearers: got.Hearers} // as the event keeps it
	if users := kept.Users(party); !slices.Equal(users, []string{"u2"}) {
		t.Errorf("Users() of a retry = %v", users)
	}
	if all := ToldOf(true, true, nil, party, nil); !all.Everyone || all.Hearers != nil {
		t.Errorf("ToldOf(everyone) = %+v", all)
	}
}
