package statblock

import "github.com/PuraFome/meuRPG/backend/internal/play/link"

// LightMelee counts the light melee weapons the sheet carries, one per weapon.
func LightMelee(sheet link.Sheet) int {
	n := 0
	for _, a := range sheet.Attacks {
		if a.Melee && a.Light && !a.Spell {
			n++
		}
	}
	return n
}
