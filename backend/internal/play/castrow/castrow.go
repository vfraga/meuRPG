// Package castrow is what the row of a cast made outside a combat keeps, over plain values: its audience, the timed
// duration of its spell, the rest that ends it and the dice faces; and who reads it.
package castrow

import (
	"slices"

	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
)

// Scene is the scene of a session now, as the audience of a cast reads it. It counts only while it is open.
type Scene struct {
	Open, Everyone bool
	Players        []string
}

// AtCast is the audience a cast keeps when it is made (RN-10): the players of a scene open to only some of them; with no
// scene open, or one open to everyone, none (a nil list). An empty list is nobody, and is not nil.
func AtCast(s Scene) []string {
	if !s.Open {
		return nil
	}
	return AtFinish([]string{}, s)
}

// AtFinish is the audience a long casting keeps when it finishes, from the one it has and the scene then. With no scene
// open it stays as it is. A scene open to some adds its players; one open to everyone keeps none; none kept stays so.
func AtFinish(kept []string, s Scene) []string {
	switch {
	case !s.Open:
		return kept
	case kept == nil || s.Everyone:
		return nil
	}
	out := append(append([]string{}, kept...), s.Players...)
	slices.Sort(out)
	return slices.Compact(out)
}

// Outside says the user is out of the audience of a cast: the one it keeps or, with none kept, the one of the scene open
// now, which the caller reads (outsideNow).
func Outside(kept []string, userID string, outsideNow bool) bool {
	if kept == nil {
		return outsideNow
	}
	return !slices.Contains(kept, userID)
}

// Readers is who reads a cast with an NPC in it, among the players: all of them, or these users, sorted. It is the audience
// the cast keeps (with none kept, the one of the scene open now) and the caster's own player, "" for an NPC.
func Readers(kept []string, sceneAll bool, inScene []string, casterUser string) (all bool, users []string) {
	switch {
	case kept == nil && sceneAll:
		return true, nil
	case kept == nil:
		kept = inScene
	}
	users = append([]string{}, kept...)
	if casterUser != "" {
		users = append(users, casterUser)
	}
	slices.Sort(users)
	return false, slices.Compact(users)
}

// Duration is the timed duration a cast records: nil when the spell has none.
func Duration(osp link.OutsideSpell) *int32 {
	if osp.DurationSeconds <= 0 {
		return nil
	}
	return new(conv.Int32(min(osp.DurationSeconds, 1<<30)))
}

// Rest is the rest that ends the spell, nil for none.
func Rest(osp link.OutsideSpell) *string {
	if osp.RestEnds == "" {
		return nil
	}
	return &osp.RestEnds
}

// Faces are the faces a cast rolled, never nil.
func Faces(f []int32) []int32 {
	if f == nil {
		return []int32{}
	}
	return f
}
