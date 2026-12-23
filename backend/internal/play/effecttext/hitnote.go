package effecttext

import (
	"cmp"
	"fmt"
	"strings"

	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// AbilityPT are the abilities in Portuguese, as an effect's words and tags name them.
var AbilityPT = map[string]string{"str": "Força", "dex": "Destreza", "con": "Constituição", "int": "Inteligência", "wis": "Sabedoria", "cha": "Carisma"}

// HitNote is a hit effect's own words on its part, built from the modifier: what the trigger means when it says
// something, the save of the target and the conditions of a failure with their length. A modifier with no save is
// the trigger's sentence alone (conditions without a save are never given, the server never gives them).
func HitNote(m rules.EffectModifier, names func(string) string) string {
	var note string
	switch m.Trigger {
	case rules.HitTriggerNextHit, rules.HitTriggerNextMeleeHit:
		note = "O efeito acaba com este golpe."
	case rules.HitTriggerEachHit:
		note = "O efeito vale em cada golpe enquanto durar."
	case rules.HitTriggerMarkedTarget:
		note = "O efeito vale nos golpes contra o alvo marcado."
	}
	ability := cmp.Or(AbilityPT[m.Save], names("ability:"+m.Save))
	if m.Save == "" || ability == "" { // a save that cannot be named is left out, never printed with a hole
		return note
	}
	save := "Depois do dano, o alvo faz um teste de resistência de " + ability
	var conds []string
	for _, k := range m.OnFailConditions {
		if n := names(k); n != "" {
			conds = append(conds, n)
		}
	}
	if len(conds) == 0 {
		return strings.TrimSpace(note + " " + save + ".")
	}
	length := "até o fim do próximo turno dele"
	if m.ConditionDuration == rules.ConditionDurationSpellEnd {
		length = "enquanto a magia durar"
	}
	return strings.TrimSpace(note + " " + fmt.Sprintf("%s; se falhar, fica %s %s.", save, JoinAnd(conds), length))
}

// JoinAnd lists the names in Portuguese: "Cego", "Cego e Caído", "Cego, Caído e Surdo".
func JoinAnd(items []string) string {
	n := len(items)
	if n == 0 {
		return ""
	}
	if n == 1 {
		return items[0]
	}
	return strings.Join(items[:n-1], ", ") + " e " + items[n-1]
}
