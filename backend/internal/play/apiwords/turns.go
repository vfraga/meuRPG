package apiwords

import (
	"strings"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// SunTrait is the sunlight trait the stat block of a monster has, none for a key that is not one.
func SunTrait(content *rules.Content, monsterKey string) playv1.SunlightTrait {
	d, ok := content.MonsterDerived(monsterKey)
	if !ok {
		return playv1.SunlightTrait_SUNLIGHT_TRAIT_UNSPECIFIED
	}
	for _, f := range d.Features {
		switch {
		case strings.HasSuffix(f.Key, "#sunlight-weakness"):
			return playv1.SunlightTrait_SUNLIGHT_TRAIT_WEAKNESS
		case strings.HasSuffix(f.Key, "#sunlight-sensitivity"):
			return playv1.SunlightTrait_SUNLIGHT_TRAIT_SENSITIVITY
		}
	}
	return playv1.SunlightTrait_SUNLIGHT_TRAIT_UNSPECIFIED
}
