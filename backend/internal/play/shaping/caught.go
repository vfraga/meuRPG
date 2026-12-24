package shaping

import (
	"slices"

	maplink "github.com/PuraFome/meuRPG/backend/internal/maps/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// CharactersCaught are the living characters a trap catches: the ones named, or, with none
// named (nil), the ones whose tokens stand in the area.
func CharactersCaught(living []link.Character, at map[string]grid.Square, trap maplink.Trap, targetIDs []string) []link.Character {
	var caught []link.Character
	for _, ch := range living {
		sq, onMap := at[ch.ID]
		switch {
		case targetIDs == nil && onMap && trap.Covers(sq):
			caught = append(caught, ch)
		case slices.Contains(targetIDs, ch.ID):
			caught = append(caught, ch)
		}
	}
	return caught
}

// OutsideWho is the creature at place i of the outcomes, a character or, after the characters, a
// creature, and the character its line is under. A creature is a line only (no stored hit
// points), under its owner's character, who reads it and whose player owns it.
func OutsideWho(caught []link.Character, creatures []maplink.MapCreature, i int) (link.Character, string) {
	if i < len(caught) {
		return caught[i], caught[i].ID
	}
	cr := creatures[i-len(caught)]
	return link.Character{ID: cr.ID}, cr.OwnerCharacterID
}
