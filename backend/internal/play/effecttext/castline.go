package effecttext

import (
	"fmt"
	"strings"

	"github.com/PuraFome/meuRPG/backend/internal/play/effectmods"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// The line the result of a cast says about each target (RN-22): what the spell did to it, in Portuguese. Its numbers
// come from the catalog's effect at the cast's slot, never from the effect's row, so a retry says what the cast did.

// Enchanted is what a stored cast keeps about a spell cast on a weapon (Magic Weapon): the weapon's name and the
// level the spell was cast at.
type Enchanted struct {
	Name  string `json:"name"`
	Level int32  `json:"level,omitempty"`
}

// EnchantedOf is what a cast keeps of its weapon, nil for a cast on no weapon.
func EnchantedOf(weapon string, level int) *Enchanted {
	if weapon == "" {
		return nil
	}
	return &Enchanted{Name: weapon, Level: int32(min(max(level, 0), 9))}
}

// Value is the weapon of a stored cast, empty for a cast that kept none.
func (e *Enchanted) Value() Enchanted {
	if e == nil {
		return Enchanted{}
	}
	return *e
}

// Cast is a stored cast on one target, as one reader may read it.
type Cast struct {
	// Key is the spell, empty when the reader may not read it.
	Key    string
	Target string
	// Weapon is the weapon and, for a spell on a weapon, the level of the cast (0: the spell's own).
	Weapon Enchanted
	// Held says the spell's effect took hold of the target.
	Held bool
	// Reads says the reader is the master or the target's player, Casts that it is the caster's player: nobody else
	// reads the line (RN-20).
	Reads, Casts bool
	// NPCOutside says the target is an NPC of a cast outside a combat, which keeps no effect.
	NPCOutside bool
}

// CastLineOf is the line of a cast's result on one target, "" for a reader who may not read it, a target the spell
// did nothing to and a spell that has no line.
func CastLineOf(content *rules.Content, c Cast) string {
	if !c.Held || (!c.Reads && !c.Casts) {
		return ""
	}
	def, ok := content.CombatSpellEffect(c.Key)
	if !ok {
		return ""
	}
	details, ok := content.SpellDetails(c.Key)
	if !ok {
		return ""
	}
	seconds, _ := content.SpellEffectSeconds(c.Key)
	line := CastLinePT(CastLine{
		Key: c.Key, Target: c.Target, Weapon: c.Weapon.Name, Seconds: seconds,
		Def: effectmods.DefAtSlot(def, int(c.Weapon.Level)-details.Spell.Level),
	})
	if line != "" && c.NPCOutside {
		return "O mestre aplica o efeito em " + c.Target + ": fora de combate o app não o guarda."
	}
	return line
}

// CastLine is what the line of a spell's effect is written from.
type CastLine struct {
	Key, Target, Weapon string
	// Def is the spell's effect as the cast's slot scales it.
	Def     *rules.EffectDef
	Seconds int
}

// CastLinePT writes what the spell did to the target; "" for a spell with no line.
func CastLinePT(l CastLine) string {
	length := "por " + rules.DurationPT(l.Seconds)
	if l.Def.Concentration {
		length = "por até " + rules.DurationPT(l.Seconds)
	}
	switch l.Key {
	case "spell:invisibility":
		return fmt.Sprintf("%s está invisível %s. Acaba para quem atacar ou conjurar.", l.Target, length)
	case "spell:greater-invisibility":
		return fmt.Sprintf("%s está invisível %s. Atacar ou conjurar não acaba com ela.", l.Target, length)
	case "spell:blur":
		return fmt.Sprintf("Ataques contra %s têm desvantagem %s. Não vale para quem não depende da visão.", l.Target, length)
	case "spell:spider-climb":
		return fmt.Sprintf("%s escala com o mesmo deslocamento com que anda, %s. Paredes e tetos ficam com o mestre.", l.Target, length)
	case "spell:mirror-image", "spell:magic-weapon", "spell:barkskin", "spell:protection-from-evil-and-good":
		return modifierLinePT(l, length)
	}
	return ""
}

// modifierLinePT is the line of a spell whose words hold a value of its effect.
func modifierLinePT(l CastLine, length string) string {
	for _, m := range l.Def.Modifiers {
		switch {
		case m.Kind == rules.ModifierDuplicates:
			return fmt.Sprintf("%d reflexos %s.", m.Value, length)
		case m.Kind == rules.ModifierMinAC:
			return fmt.Sprintf("CA mínima %d %s.", m.Value, length)
		case m.Kind == rules.ModifierWeaponBonus && l.Weapon != "":
			return fmt.Sprintf("%s: %+d no ataque e no dano, mágica, %s.", l.Weapon, m.Value, length)
		case m.Kind == rules.ModifierAttackedDisadvantage && len(m.CreatureTypes) > 0:
			return fmt.Sprintf("%s atacam %s com desvantagem e não podem enfeitiçar, amedrontar nem possuir, %s.", creatureTypesPT(m.CreatureTypes), l.Target, length)
		}
	}
	return ""
}

// creatureTypePluralPT are the plurals of the creature types' names a ward lists.
var creatureTypePluralPT = map[string]string{
	"aberration": "aberrações", "celestial": "celestiais", "elemental": "elementais", "fey": "fadas",
	"fiend": "ínferos", "undead": "mortos-vivos",
}

// creatureTypesPT lists the types as a sentence starts them: "Aberrações, fadas e mortos-vivos". A type with no
// plural here is named as the catalog names one.
func creatureTypesPT(types []string) string {
	words := make([]string, 0, len(types))
	for _, t := range types {
		word, ok := creatureTypePluralPT[t]
		if !ok {
			word = rules.CreatureTypeNamePT(t)
		}
		words = append(words, word)
	}
	list := words[0]
	if n := len(words); n > 1 {
		list = strings.Join(words[:n-1], ", ") + " e " + words[n-1]
	}
	first := []rune(list)
	return strings.ToUpper(string(first[:1])) + string(first[1:])
}
