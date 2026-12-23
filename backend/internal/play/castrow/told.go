package castrow

import (
	"slices"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
)

// Told is who a write of effects told, as its keyed event keeps it, so that a retry tells the same: in characters, never
// users.
type Told struct {
	// Casts says the hint of the casts went out, to the master and to Hearers, or to every player.
	Casts    bool     `json:"casts,omitempty"`
	Everyone bool     `json:"everyone,omitempty"`
	Hearers  []string `json:"hearers,omitempty"` // the characters whose players heard the hint
	Vitals   []string `json:"vitals,omitempty"`  // the characters whose vitals changed
	users    []string // the players of the first call, which are not kept: one may play no character
}

// ToldOf is the Told of a write: whether it has a hint, who of the players hears it (everyone, or users, as characters of
// the party) and the vitals it changed.
func ToldOf(casts, everyone bool, users []string, party []link.Character, vitals []*playv1.CharacterVitals) *Told {
	t := &Told{Casts: casts, Everyone: everyone, users: users}
	for _, ch := range party {
		if !everyone && slices.Contains(users, ch.PlayerUserID) {
			t.Hearers = append(t.Hearers, ch.ID)
		}
	}
	for _, v := range vitals {
		if v != nil {
			t.Vitals = append(t.Vitals, v.GetCharacterId())
		}
	}
	return t
}

// Users are the players who hear: the ones of the first call and the ones of Hearers, as the party has them now.
func (t *Told) Users(party []link.Character) []string {
	users := slices.Clone(t.users)
	for _, ch := range party {
		if ch.PlayerUserID != "" && slices.Contains(t.Hearers, ch.ID) {
			users = append(users, ch.PlayerUserID)
		}
	}
	return users
}
