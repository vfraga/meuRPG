package combat

import (
	"slices"

	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// Effects that last (RN-22): the pure part. The play module reads the combat
// and the rows; the arithmetic of what a condition does, of exhaustion and of
// the turn clock is here, tested without a database. Every rule is SRD 5.1:
// "Conditions", "Duration" and "Concentration".

// ---- exhaustion ----

// MaxExhaustion is the level that kills (SRD, Conditions: Exhaustion).
const MaxExhaustion = 6

// Exhaustion is what a level of exhaustion does; each level adds to the ones
// below it (the creature suffers the effect of its current level and every
// lower one).
type Exhaustion struct {
	// DisadvantageOnChecks is level 1: disadvantage on ability checks.
	DisadvantageOnChecks bool
	// SpeedHalved is level 2.
	SpeedHalved bool
	// DisadvantageOnAttacksAndSaves is level 3: attack rolls and saving throws.
	DisadvantageOnAttacksAndSaves bool
	// MaxHPHalved is level 4.
	MaxHPHalved bool
	// SpeedZero is level 5.
	SpeedZero bool
	// Dead is level 6.
	Dead bool
}

// The level of exhaustion at which each effect begins (SRD 5.1, Conditions: the table of
// exhaustion).
const (
	levelChecks          = 1
	levelSpeedHalved     = 2
	levelAttacksAndSaves = 3
	levelMaxHPHalved     = 4
	levelSpeedZero       = 5
)

// ExhaustionAt returns the effects of a level, 0 to 6 (anything else is
// clamped into it).
func ExhaustionAt(level int) Exhaustion {
	level = min(max(level, 0), MaxExhaustion)
	return Exhaustion{
		DisadvantageOnChecks:          level >= levelChecks,
		SpeedHalved:                   level >= levelSpeedHalved,
		DisadvantageOnAttacksAndSaves: level >= levelAttacksAndSaves,
		MaxHPHalved:                   level >= levelMaxHPHalved,
		SpeedZero:                     level >= levelSpeedZero,
		Dead:                          level >= MaxExhaustion,
	}
}

// ExhaustedMaxHP is the hit point maximum under a level of exhaustion: halved
// (rounded down, at least 1) from level 4 on.
func ExhaustedMaxHP(maximum, level int) int {
	if !ExhaustionAt(level).MaxHPHalved || maximum <= 1 {
		return maximum
	}
	return max(maximum/halved, 1)
}

// halved is the divisor of a speed or a maximum that is halved.
const halved = 2

// ExhaustedSpeedFt is the speed under a level of exhaustion: halved at level 2
// (rounded down), 0 at level 5.
func ExhaustedSpeedFt(speedFt, level int) int {
	switch e := ExhaustionAt(level); {
	case e.SpeedZero:
		return 0
	case e.SpeedHalved:
		return speedFt / halved
	}
	return speedFt
}

// ---- modifiers ----

// EffectDie is a die an effect adds to (Sign 1) or takes from (Sign -1) a roll.
type EffectDie struct {
	// Source is the effect it comes from (its key), Faces the die ("4" is a d4).
	Source string
	Faces  int
	Sign   int
	// Once says the die is spent by the roll it is added to (Guidance, Resistance).
	Once bool
}

// Signed is the die's face with its sign: the number added to the roll.
func (d EffectDie) Signed(face int) int { return d.Sign * face }

// EffectDice are the dice the modifiers add to a roll of the kind appliesTo
// (rules.RollAppliesAttack or rules.RollAppliesSave). A creature under two
// blessings rolls a d4 for each: the caller removes the repeated spell
// (SRD, "Combining Magical Effects": the same spell's effects do not combine).
func EffectDice(source string, modifiers []rules.EffectModifier, appliesTo string) []EffectDie {
	var out []EffectDie
	for _, m := range modifiers {
		if m.Kind == rules.ModifierRollDie && slices.Contains(m.AppliesTo, appliesTo) {
			out = append(out, EffectDie{Source: source, Faces: m.Die, Sign: m.Sign, Once: m.Once})
		}
	}
	return out
}

// ArmorClassBonus is what the modifiers add to the armor class.
func ArmorClassBonus(modifiers []rules.EffectModifier) int {
	n := 0
	for _, m := range modifiers {
		if m.Kind == rules.ModifierACBonus {
			n += m.Value
		}
	}
	return n
}

// SpeedPercent is the speed, in percent of the normal one, the modifiers leave:
// 100 with none. An increase and a reduction both apply (Haste and Slow give 100);
// two of one side do not stack (the same spell does not combine), so only the
// highest increase and the lowest reduction count.
func SpeedPercent(modifiers []rules.EffectModifier) int {
	up, down := rules.FullSpeedPercent, rules.FullSpeedPercent
	for _, m := range modifiers {
		if m.Kind == rules.ModifierSpeedMultiplier {
			up, down = max(up, m.Value), min(down, m.Value)
		}
	}
	return up * down / rules.FullSpeedPercent
}

// SaveAdvantage says the modifiers give advantage on a saving throw of the ability.
func SaveAdvantage(modifiers []rules.EffectModifier, ability string) bool {
	return slices.ContainsFunc(modifiers, func(m rules.EffectModifier) bool {
		return m.Kind == rules.ModifierSaveAdvantage && slices.Contains(m.Abilities, ability)
	})
}

// ---- the turn clock ----

// A phase of a turn: where in a combatant's turn an effect ends or acts.
const (
	PhaseStart = "start"
	PhaseEnd   = "end"
)

// EndsAt is when an effect ends: the round, the combatant whose turn it is
// anchored to ("" for the start of the round) and the phase of that turn. The
// server works it out when the effect is made; "Resta N rodadas" is the
// difference to it.
type EndsAt struct {
	Round       int
	CombatantID string
	Phase       string
}

// Timed says there is an end on the clock.
func (e EndsAt) Timed() bool { return e.Round > 0 }

// RoundsLeft is how many rounds are left until the effect ends, from the round
// that is running: 0 when it ends in this round or is not timed.
func (e EndsAt) RoundsLeft(round int) int {
	if !e.Timed() {
		return 0
	}
	return max(e.Round-round, 0)
}

// EndsAtStartOf is the end of a duration in rounds: it ends at the start of the
// anchor's turn rounds after the casting (one minute is ten rounds). The anchor
// is the caster: cast in round 1, a minute ends in round 11 on the caster's turn.
func EndsAtStartOf(castRound, rounds int, anchor string) EndsAt {
	return EndsAt{Round: castRound + rounds, CombatantID: anchor, Phase: PhaseStart}
}

// ExpiresAtStart says the effect ends as the turn of the group starts in
// round: its anchor is in the group and the round has come, or the round has
// passed and the anchor never got there (it left the fight, or was out of the
// order). An effect with no anchor ends at the start of its round.
func (e EndsAt) ExpiresAtStart(group []string, round int) bool {
	if !e.Timed() || e.Phase != PhaseStart || round < e.Round {
		return false
	}
	return e.CombatantID == "" || round > e.Round || slices.Contains(group, e.CombatantID)
}

// ExpiresAtEnd says the effect ends as the part of the turn of member ends in
// round: its anchor is the member, the phase is the end and the round has come.
func (e EndsAt) ExpiresAtEnd(member string, round int) bool {
	return e.Timed() && e.Phase == PhaseEnd && e.CombatantID == member && round >= e.Round
}

// ---- who may be a Hold Person target ----

// IsHumanoid says an SRD creature type is humanoid ("humanoid"). A creature the
// master wrote by hand, with no type, is taken as one: a character and an NPC
// made at the table are people unless the master says otherwise.
func IsHumanoid(creatureType string) bool {
	return creatureType == "" || creatureType == "humanoid"
}

// SpeedAddFt is the feet the modifiers add to the walking speed (Longstrider).
func SpeedAddFt(modifiers []rules.EffectModifier) int {
	n := 0
	for _, m := range modifiers {
		if m.Kind == rules.ModifierSpeedAdd {
			n += m.Value
		}
	}
	return n
}

// CheckBonus is what the modifiers add to the checks of the skill (Pass without Trace).
func CheckBonus(modifiers []rules.EffectModifier, skill string) int {
	n := 0
	for _, m := range modifiers {
		if m.Kind == rules.ModifierCheckBonus && m.Skill == skill {
			n += m.Value
		}
	}
	return n
}

// BaseAC is the base armor class the modifiers give (Mage Armor), 0 for none: the highest one,
// since two castings of the same spell do not combine (SRD 5.1, "Combining Magical Effects").
func BaseAC(modifiers []rules.EffectModifier) int {
	n := 0
	for _, m := range modifiers {
		if m.Kind == rules.ModifierBaseAC {
			n = max(n, m.Value)
		}
	}
	return n
}

// HasCheckAdvantage says the modifiers give advantage on an ability check of the ability (Enhance Ability).
func HasCheckAdvantage(modifiers []rules.EffectModifier, ability string) bool {
	return slices.ContainsFunc(modifiers, func(m rules.EffectModifier) bool {
		return m.Kind == rules.ModifierCheckAdvantage && slices.Contains(m.Abilities, ability)
	})
}

// ImmuneTo says the modifiers make the creature immune to the condition (Heroism: frightened).
func ImmuneTo(modifiers []rules.EffectModifier, condition string) bool {
	return slices.ContainsFunc(modifiers, func(m rules.EffectModifier) bool {
		return m.Kind == rules.ModifierConditionImmunity && slices.Contains(m.Conditions, condition)
	})
}

// TurnTempHP is the temporary hit points the modifiers give at the start of a turn: the
// highest, since they do not stack (SRD 5.1, "Temporary Hit Points").
func TurnTempHP(modifiers []rules.EffectModifier) int {
	n := 0
	for _, m := range modifiers {
		if m.Kind == rules.ModifierTurnTempHP {
			n = max(n, m.Value)
		}
	}
	return n
}

// ---- table spells' lasting effects ----

// RollBonus is what the modifiers add, flat, to a roll of the kind appliesTo
// (rules.RollAppliesAttack, ...Save or ...Check): the sum of the roll_bonus ones. ability is the ability of a saving
// throw, which a bonus with save_abilities is for; "" for a roll of no ability.
func RollBonus(modifiers []rules.EffectModifier, appliesTo, ability string) int {
	n := 0
	for _, m := range modifiers {
		if m.Kind == rules.ModifierRollBonus && slices.Contains(m.AppliesTo, appliesTo) && (len(m.SaveAbilities) == 0 || slices.Contains(m.SaveAbilities, ability)) {
			n += m.Value
		}
	}
	return n
}

// TempHP is the temporary hit points the modifiers give when the effect lands: the highest, since they
// do not stack (SRD 5.1, "Temporary Hit Points").
func TempHP(modifiers []rules.EffectModifier) int {
	n := 0
	for _, m := range modifiers {
		if m.Kind == rules.ModifierTempHP {
			n = max(n, m.Value)
		}
	}
	return n
}

// TempHPClaim is the temporary hit points the effect set on its target, which its end may take back: the claim
// the engine kept on the temp_hp modifier, or its value for a row with none, and nothing when it set none.
func TempHPClaim(modifiers []rules.EffectModifier) int {
	n := 0
	for _, m := range modifiers {
		switch {
		case m.Kind != rules.ModifierTempHP || m.Unclaimed:
		case m.Claim > 0:
			n = max(n, m.Claim)
		default:
			n = max(n, m.Value)
		}
	}
	return n
}

// Resistances are the resistance modifiers among the modifiers, in order.
func Resistances(modifiers []rules.EffectModifier) []rules.EffectModifier {
	var out []rules.EffectModifier
	for _, m := range modifiers {
		if m.Kind == rules.ModifierResistance {
			out = append(out, m)
		}
	}
	return out
}

// nonmagicalBPS are the damage types rules.DamageTypeNonmagicalBPS covers.
var nonmagicalBPS = []string{"damage-type:bludgeoning", "damage-type:piercing", "damage-type:slashing"}

// DamageKinds says which of the resistance kinds (rules.ResistanceKind*) the modifiers put on a damage
// type ("damage-type:fire"); magical says whether the damage comes from a magical source, which
// nonmagical_bps does not cover. A creature may be both resistant and vulnerable: the caller halves,
// then doubles (SRD 5.1, "Damage Resistance and Vulnerability").
func DamageKinds(modifiers []rules.EffectModifier, damageType string, magical bool) (resist, immune, vulnerable bool) {
	for _, m := range Resistances(modifiers) {
		if !covers(m.DamageTypes, damageType, magical) {
			continue
		}
		switch m.ResistanceKind {
		case rules.ResistanceKindImmune:
			immune = true
		case rules.ResistanceKindVulnerable:
			vulnerable = true
		default:
			resist = true
		}
	}
	return resist, immune, vulnerable
}

func covers(types []string, damageType string, magical bool) bool {
	for _, t := range types {
		switch {
		case t == rules.DamageTypeAll, t == damageType:
			return true
		case t == rules.DamageTypeNonmagicalBPS && !magical && slices.Contains(nonmagicalBPS, damageType):
			return true
		}
	}
	return false
}

// HasAttackAdvantage says the modifiers give the creature's attack rolls advantage.
func HasAttackAdvantage(modifiers []rules.EffectModifier) bool {
	return slices.ContainsFunc(modifiers, func(m rules.EffectModifier) bool {
		return m.Kind == rules.ModifierAttackAdvantage
	})
}

// RegainsNoHitPoints says the modifiers stop the creature from regaining hit points.
func RegainsNoHitPoints(modifiers []rules.EffectModifier) bool {
	return slices.ContainsFunc(modifiers, func(m rules.EffectModifier) bool {
		return m.Kind == rules.ModifierNoHealing
	})
}

// HasAttackedAdvantage says the modifiers give the attack rolls against the creature advantage.
func HasAttackedAdvantage(modifiers []rules.EffectModifier) bool {
	return slices.ContainsFunc(modifiers, func(m rules.EffectModifier) bool {
		return m.Kind == rules.ModifierAttackedAdvantage
	})
}

// EffectResistances are the modifiers the resistance effects among the modifiers make, from the
// effect source (its key), for the damage steps. nonmagical_bps becomes the three physical types
// limited to nonmagical attacks.
func EffectResistances(source string, modifiers []rules.EffectModifier) []Modifier {
	var out []Modifier
	for _, m := range Resistances(modifiers) {
		mod := Modifier{Kind: StepResistance, Source: source, DamageTypes: m.DamageTypes}
		switch m.ResistanceKind {
		case rules.ResistanceKindImmune:
			mod.Kind = StepImmunity
		case rules.ResistanceKindVulnerable:
			mod.Kind = StepVulnerability
		}
		if slices.Contains(m.DamageTypes, rules.DamageTypeNonmagicalBPS) {
			mod.DamageTypes, mod.Qualifier = slices.Clone(nonmagicalBPS), QualifierNonmagical
		}
		out = append(out, mod)
	}
	return out
}

// Ward is what a lasting effect keeps off its bearer from creatures of some types (Protection from Evil and Good):
// their attack rolls have disadvantage, and the conditions they give do not land. Key is the effect's source key.
type Ward struct {
	Key               string
	Types, Conditions []string
}

// WardsOf are the wards among the modifiers of the effect of the key.
func WardsOf(key string, modifiers []rules.EffectModifier) []Ward {
	var out []Ward
	for _, m := range modifiers {
		if len(m.CreatureTypes) > 0 {
			out = append(out, Ward{Key: key, Types: m.CreatureTypes, Conditions: m.Conditions})
		}
	}
	return out
}

// Against says the ward holds against a creature of the type. A creature with no type is none of them.
func (w Ward) Against(creatureType string) bool { return slices.Contains(w.Types, creatureType) }

// WardKeeping is the first ward that holds against the type and names one of the conditions.
func WardKeeping(wards []Ward, creatureType string, conditions ...string) (Ward, bool) {
	for _, w := range wards {
		if w.Against(creatureType) && slices.ContainsFunc(conditions, func(k string) bool { return slices.Contains(w.Conditions, k) }) {
			return w, true
		}
	}
	return Ward{}, false
}

// AddAbilityEffects puts on the creature the abilities the modifiers give advantage or disadvantage on.
func AddAbilityEffects(c *Creature, mods []rules.EffectModifier) {
	for _, m := range mods {
		switch m.Kind {
		case rules.ModifierSaveAdvantage:
			c.SaveAdvantage = append(c.SaveAdvantage, m.Abilities...)
		case rules.ModifierCheckAdvantage:
			c.CheckAdvantage = append(c.CheckAdvantage, m.Abilities...)
		case rules.ModifierSaveDisadvantage:
			c.SaveDisadvantage = append(c.SaveDisadvantage, m.Abilities...)
		case rules.ModifierCheckDisadvantage:
			c.CheckDisadvantage = append(c.CheckDisadvantage, m.Abilities...)
		}
	}
}
