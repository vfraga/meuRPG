package effecttext

import (
	"testing"

	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

func modsDef(concentration bool, mods ...rules.EffectModifier) *rules.EffectDef {
	return &rules.EffectDef{Concentration: concentration, Modifiers: mods}
}

func TestCastLinePTWritesWhatTheSpellDidToATarget(t *testing.T) {
	t.Parallel()
	ward := rules.EffectModifier{Kind: rules.ModifierAttackedDisadvantage, CreatureTypes: []string{"aberration", "celestial", "elemental", "fey", "fiend", "undead"}}
	for name, tc := range map[string]struct {
		line CastLine
		want string
	}{
		"invisibility": {
			CastLine{Key: "spell:invisibility", Target: "Pensantus", Seconds: 3600, Def: modsDef(true)},
			"Pensantus está invisível por até 1 hora. Acaba para quem atacar ou conjurar.",
		},
		"greater invisibility": {
			CastLine{Key: "spell:greater-invisibility", Target: "Toren", Seconds: 60, Def: modsDef(true)},
			"Toren está invisível por até 1 minuto. Atacar ou conjurar não acaba com ela.",
		},
		"blur": {
			CastLine{Key: "spell:blur", Target: "Pensantus", Seconds: 60, Def: modsDef(true)},
			"Ataques contra Pensantus têm desvantagem por até 1 minuto. Não vale para quem não depende da visão.",
		},
		"mirror image": {
			CastLine{Key: "spell:mirror-image", Target: "Pensantus", Seconds: 60, Def: modsDef(false, rules.EffectModifier{Kind: rules.ModifierDuplicates, Value: 3})},
			"3 reflexos por 1 minuto.",
		},
		"magic weapon": {
			CastLine{Key: "spell:magic-weapon", Target: "Toren", Weapon: "Machado", Seconds: 3600, Def: modsDef(true, rules.EffectModifier{Kind: rules.ModifierWeaponBonus, Value: 2})},
			"Machado: +2 no ataque e no dano, mágica, por até 1 hora.",
		},
		"magic weapon with no weapon stored": {
			CastLine{Key: "spell:magic-weapon", Target: "Toren", Seconds: 3600, Def: modsDef(true, rules.EffectModifier{Kind: rules.ModifierWeaponBonus, Value: 1})}, "",
		},
		"barkskin": {
			CastLine{Key: "spell:barkskin", Target: "Toren", Seconds: 3600, Def: modsDef(true, rules.EffectModifier{Kind: rules.ModifierMinAC, Value: 16})},
			"CA mínima 16 por até 1 hora.",
		},
		"protection from evil and good": {
			CastLine{Key: "spell:protection-from-evil-and-good", Target: "Toren", Seconds: 600, Def: modsDef(true, ward)},
			"Aberrações, celestiais, elementais, fadas, ínferos e mortos-vivos atacam Toren com desvantagem e não podem enfeitiçar, amedrontar nem possuir, por até 10 minutos.",
		},
		"spider climb": {
			CastLine{Key: "spell:spider-climb", Target: "Toren", Seconds: 3600, Def: modsDef(true)},
			"Toren escala com o mesmo deslocamento com que anda, por até 1 hora. Paredes e tetos ficam com o mestre.",
		},
		"another spell": {CastLine{Key: "spell:bless", Target: "Toren", Seconds: 60, Def: modsDef(true)}, ""},
	} {
		if got := CastLinePT(tc.line); got != tc.want {
			t.Errorf("%s: CastLinePT() = %q, want %q", name, got, tc.want)
		}
	}
}

func TestCastLineOfReadsTheCatalogAtTheSlot(t *testing.T) {
	t.Parallel()
	c := srd(t)
	weapon := func(level int32) Cast {
		return Cast{Key: "spell:magic-weapon", Target: "Toren", Weapon: Enchanted{Name: "Machado", Level: level}, Held: true, Reads: true}
	}
	for name, tc := range map[string]struct {
		cast Cast
		want string
	}{
		"its own level": {weapon(2), "Machado: +1 no ataque e no dano, mágica, por até 1 hora."},
		"a 4th level":   {weapon(4), "Machado: +2 no ataque e no dano, mágica, por até 1 hora."},
		"a 6th level":   {weapon(6), "Machado: +3 no ataque e no dano, mágica, por até 1 hora."},
		"a mirror image": {
			Cast{Key: "spell:mirror-image", Target: "Pensantus", Held: true, Reads: true}, "3 reflexos por 1 minuto.",
		},
		"an NPC outside a combat": {
			Cast{Key: "spell:barkskin", Target: "Goblin", Held: true, Reads: true, NPCOutside: true},
			"O mestre aplica o efeito em Goblin: fora de combate o app não o guarda.",
		},
		"an NPC with another spell":     {Cast{Key: "spell:bless", Target: "Goblin", Held: true, Reads: true, NPCOutside: true}, ""},
		"a target it took no hold of":   {Cast{Key: "spell:barkskin", Target: "Toren", Reads: true}, ""},
		"a reader who may not":          {Cast{Key: "spell:barkskin", Target: "Toren", Held: true}, ""},
		"a key the reader may not read": {Cast{Target: "Toren", Held: true, Reads: true}, ""},
	} {
		if got := CastLineOf(c, tc.cast); got != tc.want {
			t.Errorf("%s: CastLineOf() = %q, want %q", name, got, tc.want)
		}
	}
}
