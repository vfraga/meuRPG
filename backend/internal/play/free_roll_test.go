package play

import (
	"testing"
	"uuid"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/freeroll"
)

const (
	modeNormal       = playv1.FreeRollMode_FREE_ROLL_MODE_UNSPECIFIED
	modeAdvantage    = playv1.FreeRollMode_FREE_ROLL_MODE_ADVANTAGE
	modeDisadvantage = playv1.FreeRollMode_FREE_ROLL_MODE_DISADVANTAGE
)

// The free dice roller (MR-052): what the service decides with no database, who is told of a roll,
// who may read it and the key. The rules of a roll are play/freeroll's.

func TestFreeRollAudience(t *testing.T) {
	t.Parallel()
	table := freeroll.Event{Total: 11}
	secret := table
	secret.Secret, secret.ByMaster = true, true

	if aud, ok := freeRollAudience(table); !ok || !aud.Everyone {
		t.Errorf("a table roll: audience %+v, %v, want everyone", aud, ok)
	}
	if aud, ok := freeRollAudience(secret); ok || aud.Everyone || aud.Players || aud.UserID != "" {
		t.Errorf("a secret roll: audience %+v, %v, want the stream told nothing at all (RN-10)", aud, ok)
	}

	master, player := viewer{master: true, userID: "m"}, viewer{userID: "p"}
	for _, c := range []struct {
		name string
		ev   freeroll.Event
		v    viewer
		want bool
	}{
		{"a player reads a table roll", table, player, true},
		{"the master reads a table roll", table, master, true},
		{"the master reads their secret roll", secret, master, true},
		{"a player never reads a secret roll", secret, player, false},
	} {
		if got := freeRollVisibleTo(c.ev, c.v); got != c.want {
			t.Errorf("%s: freeRollVisibleTo = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestFreeRollKeyIsAUUIDOfTheMemberAndTheKey(t *testing.T) {
	t.Parallel()
	one := freeroll.Key("11111111-1111-4111-8111-111111111111", "uma chave qualquer, de até 64 caracteres")
	if _, err := uuid.Parse(one); err != nil {
		t.Fatalf("freeroll.Key() = %q, want a UUID (the column's type): %v", one, err)
	}
	if again := freeroll.Key("11111111-1111-4111-8111-111111111111", "uma chave qualquer, de até 64 caracteres"); again != one {
		t.Errorf("the same member and key gave %q and %q, want one UUID", one, again)
	}
	if other := freeroll.Key("22222222-2222-4222-8222-222222222222", "uma chave qualquer, de até 64 caracteres"); other == one {
		t.Error("two members with the same key got the same UUID, want each member's own")
	}
	if other := freeroll.Key("11111111-1111-4111-8111-111111111111", "outra"); other == one {
		t.Error("two keys of one member got the same UUID")
	}
}
