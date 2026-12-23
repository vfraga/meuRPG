package effecttext

import (
	"strings"

	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// ModifierTagsPT are the tags the modifiers of an effect add to the file's: the ability an
// Aprimorar Habilidade was cast for.
func ModifierTagsPT(key string, mods []rules.EffectModifier) []string {
	if isTableKey(key) {
		return nil // a table spell's tags already name the abilities (EffectTagsPT)
	}
	var out []string
	for _, m := range mods {
		if m.Kind != rules.ModifierCheckAdvantage {
			continue
		}
		for _, a := range m.Abilities {
			out = append(out, "Vantagem em testes de "+AbilityPT[a])
		}
	}
	return out
}

// enhanceNotesPT are what an Aprimorar Habilidade gives besides the advantage, which the app does
// not count and the master narrates (SRD 5.1, Enhance Ability).
var enhanceNotesPT = map[string]string{
	"con": "Resistência do Urso: 2d6 PV temporários, perdidos quando a magia acaba (o mestre concede).",
	"str": "Força do Touro: a capacidade de carga dobra.",
	"dex": "Graça do Gato: não sofre dano de queda de até 6 m se não estiver incapacitado.",
}

// NarratedNotesPT are the lines of what the effect gives that the table plays by narration.
func NarratedNotesPT(key string, mods []rules.EffectModifier) []string {
	if isTableKey(key) {
		return nil // the notes are the SRD spell's own
	}
	var out []string
	for _, m := range mods {
		if m.Kind != rules.ModifierCheckAdvantage {
			continue
		}
		for _, a := range m.Abilities {
			if note := enhanceNotesPT[a]; note != "" {
				out = append(out, note)
			}
		}
	}
	return out
}

// isTableKey says the key is a spell, option or other entry the table wrote ("...@mesa").
func isTableKey(key string) bool { return strings.HasSuffix(key, "@mesa") }
