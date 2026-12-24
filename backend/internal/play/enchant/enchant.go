// Package enchant is what a spell cast on a weapon (Magic Weapon) does to plain values: which weapons it may
// take, the bonus it puts on the attack lines and what its card says.
package enchant

import (
	"fmt"
	"slices"
	"strconv"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// IsWeaponSpell says the effect is cast on a weapon.
func IsWeaponSpell(def *rules.EffectDef) bool {
	return def != nil && slices.ContainsFunc(def.Modifiers, isBonus)
}

func isBonus(m rules.EffectModifier) bool { return m.Kind == rules.ModifierWeaponBonus }

// BonusAt is the bonus of a cast levelsAbove slot levels above the spell's own: +1, one more for each two
// levels, up to +3 (Magic Weapon: +2 from a 4th level slot, +3 from a 6th).
func BonusAt(levelsAbove int) int { return min(3, 1+max(levelsAbove, 0)/2) }

// BonusesFrom is the bonus at each slot level from the spell's own to the 9th.
func BonusesFrom(level int) []*playv1.WeaponBonusAtSlot {
	var out []*playv1.WeaponBonusAtSlot
	for slot := level; slot <= 9; slot++ {
		out = append(out, &playv1.WeaponBonusAtSlot{SlotLevel: conv.Int32(slot), Bonus: conv.Int32(BonusAt(slot - level))})
	}
	return out
}

// The reasons a target is out of a spell cast on a weapon.
const (
	NoWeaponPT    = "Sem arma que possa receber a magia"
	MasterPicksPT = "Só o mestre escolhe a arma de um NPC"
)

// Outside puts on each spell cast on a weapon its bonus at each slot, and takes out of its reach the targets
// with no weapon it may take. A caller who does not pick an NPC's weapon reads who does.
// The master, whom the reach only warns, reads this reason before the distance: the cast refuses it anyway.
func Outside(spells []*playv1.CastingSpell, targets []*playv1.CastingTarget, onWeapon func(key string) bool, picksAny bool) {
	why := map[string]string{}
	for _, t := range targets {
		switch {
		case t.GetNpc() && !picksAny:
			why[t.GetCharacterId()] = MasterPicksPT
		case !slices.ContainsFunc(t.GetWeaponChoices(), (*playv1.WeaponChoice).GetEligible):
			why[t.GetCharacterId()] = NoWeaponPT
		}
	}
	for _, sp := range spells {
		if !onWeapon(sp.GetSpell().GetKey()) {
			continue
		}
		sp.WeaponBonuses = BonusesFrom(int(sp.GetSpell().GetLevel()))
		for _, r := range sp.GetReach() {
			if text := why[r.GetCharacterId()]; text != "" && (picksAny || r.GetInRange()) {
				r.InRange, r.ReasonPt = false, text
			}
		}
	}
}

// Bonuses is the bonus on each weapon the modifiers give; the same weapon takes the larger one.
func Bonuses(mods []rules.EffectModifier) map[string]int {
	out := map[string]int{}
	for _, m := range mods {
		if isBonus(m) && m.WeaponKey != "" {
			out[m.WeaponKey] = max(out[m.WeaponKey], m.Value)
		}
	}
	return out
}

// OtherWeapon says a and b are the modifiers of one spell cast on different weapons: the two castings stand
// side by side instead of one replacing the other.
func OtherWeapon(a, b []rules.EffectModifier) bool {
	x, y := Bonuses(a), Bonuses(b)
	for key := range x {
		if _, same := y[key]; same {
			return false
		}
	}
	return len(x) > 0 && len(y) > 0
}

// Apply is the attack lines with the bonuses: the weapon attacks and damages with them, its damage is
// magical and no other spell may take it. The lines given are left as they are.
func Apply(attacks []link.Attack, bonus map[string]int) []link.Attack {
	if len(bonus) == 0 {
		return attacks
	}
	out := slices.Clone(attacks)
	for i, a := range out {
		if n := bonus[a.Key]; n > 0 && a.Carried {
			out[i].ToHit += n
			out[i].DiceBonus += n
			out[i].Magical, out[i].Enchantable = true, false
		}
	}
	return out
}

// ApplyOptions puts the bonuses on the attack options of a turn.
func ApplyOptions(opts *rulesv1.TurnOptions, bonus map[string]int) {
	for _, o := range opts.GetAttacks() {
		a := o.GetAttack()
		n := conv.Int32(min(max(bonus[a.GetKey()], 0), 3))
		if n == 0 {
			continue
		}
		a.AttackBonus += n
		a.Magical = true
		a.Damage = raise(a.DamageDice, n, a.Damage)
		a.VersatileDamage = raise(a.VersatileDamageDice, n, a.VersatileDamage)
	}
}

// raise adds n to the dice and writes them as the sheet shows them; text is kept when there are none.
func raise(d *rulesv1.DiceFormula, n int32, text string) string {
	if d == nil || text == "" {
		return text
	}
	d.Bonus += n
	if d.GetCount() == 0 {
		return strconv.Itoa(int(d.GetBonus()))
	}
	out := fmt.Sprintf("%dd%d", d.GetCount(), d.GetSides())
	if d.GetBonus() != 0 {
		out += fmt.Sprintf("%+d", d.GetBonus())
	}
	return out
}

// Choices are the carried weapons of a target, each saying whether the spell may take it. taken are the
// weapons another casting is on.
func Choices(attacks []link.Attack, taken map[string]int) []*playv1.WeaponChoice {
	var out []*playv1.WeaponChoice
	for _, a := range attacks {
		if !a.Carried || slices.ContainsFunc(out, func(c *playv1.WeaponChoice) bool { return c.GetKey() == a.Key }) {
			continue
		}
		out = append(out, &playv1.WeaponChoice{Key: a.Key, NamePt: a.Name, Eligible: a.Enchantable && taken[a.Key] == 0})
	}
	return out
}

// Pick is the name of the weapon among the choices, and whether the spell may take it.
func Pick(choices []*playv1.WeaponChoice, key string) (string, bool) {
	for _, c := range choices {
		if c.GetKey() == key {
			return c.GetNamePt(), c.GetEligible()
		}
	}
	return "", false
}

// PickEach is Pick over the n targets of a cast: every one must have the weapon and it may take the spell. No
// target is a refusal.
func PickEach(n int, key string, choices func(i int) ([]*playv1.WeaponChoice, error)) (name string, ok bool, err error) {
	for i := range n {
		of, err := choices(i)
		if err != nil {
			return "", false, err
		}
		if name, ok = Pick(of, key); !ok {
			break
		}
	}
	return name, ok, nil
}

// TagsPT names each weapon and its bonus on the card of the effect.
func TagsPT(mods []rules.EffectModifier) []string {
	var out []string
	for _, m := range mods {
		if isBonus(m) && m.WeaponKey != "" {
			out = append(out, fmt.Sprintf("%s: %+d no ataque e no dano, mágica", m.WeaponNamePT, m.Value))
		}
	}
	return out
}

// NotesPT says whose weapon the effect is on; none for an effect on no weapon.
func NotesPT(mods []rules.EffectModifier, bearer string) []string {
	if len(Bonuses(mods)) == 0 {
		return nil
	}
	return []string{"Vale para a arma de " + bearer + ". Se ela mudar de mãos, o mestre ajusta."}
}
