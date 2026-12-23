// Package rulewarn is the master's warning over plain values (#1257): the rules a master's call breaks, the ones the
// master confirmed and what the action's event keeps of them. A player's call is refused and collects nothing.
//
// A route notes each break where it checks the rule (Take), and asks once, after its checks and before anything is
// rolled, spent, written or held (Confirm, then Warning). A new rule is one value of the proto's MasterRule and one
// check that notes it: nothing here reads which rule it is.
package rulewarn

import (
	"cmp"
	"slices"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// Break is one rule a call breaks.
type Break struct {
	Rule playv1.MasterRule
	// Breaker is the combatant that breaks the rule, and Target the one it concerns (empty when about no target).
	Breaker, Target string
	// MissingFt is how far a distance is missed, and Limit the count the rule allows; 0 when the rule has none.
	MissingFt, Limit int32
}

// Collector holds the breaks of one change. The zero value is ready.
type Collector struct {
	breaks               []Break
	confirmed, inherited []playv1.MasterRule
	heir                 string // the breaker of the inherited rules
	coverOpen            bool
	coverKnowers         []string // who knows the total cover gone past (NoteCover)
}

// Take is one check's outcome. refusal is what a player gets for breaking the rule, nil when it is kept: a player gets it
// back unchanged, and for the master the break is noted and the checks go on.
func (c *Collector) Take(master bool, b Break, refusal error) error {
	if !master || refusal == nil {
		return refusal
	}
	c.Note(b)
	return nil
}

// TakeReaction is Take for a reaction already spent, which names no target.
func (c *Collector) TakeReaction(master bool, breaker string, refusal error) error {
	return c.Take(master, Break{Rule: playv1.MasterRule_MASTER_RULE_REACTION_USED, Breaker: breaker}, refusal)
}

// Note keeps a break, one for each rule and target: the first one noted stays.
func (c *Collector) Note(b Break) {
	if !slices.ContainsFunc(c.breaks, func(o Break) bool { return o.Rule == b.Rule && o.Target == b.Target }) {
		c.breaks = append(c.breaks, b)
	}
}

// Broke says a break of the rule was noted for the target.
func (c *Collector) Broke(rule playv1.MasterRule, target string) bool {
	return slices.ContainsFunc(c.breaks, func(b Break) bool { return b.Rule == rule && b.Target == target })
}

// NoteCover keeps who knows a total cover the call goes past: everybody when it is not restricted, else seenBy (user IDs).
func (c *Collector) NoteCover(restricted bool, seenBy []string) {
	c.coverOpen = c.coverOpen || !restricted
	c.coverKnowers = append(c.coverKnowers, seenBy...)
}

// CoverWithheld says the action went past a total cover that not every reader of its rules knows, and who does know it.
// An inherited total cover that nothing noted again is withheld.
func (c *Collector) CoverWithheld() (bool, []string) {
	if c.coverOpen || !slices.Contains(c.Past(), playv1.MasterRule_MASTER_RULE_TOTAL_COVER) {
		return false, nil
	}
	return true, c.coverKnowers
}

// WithoutCover is the rules without TOTAL_COVER, for a reader who does not know the cover.
func WithoutCover(rules []playv1.MasterRule) []playv1.MasterRule {
	return slices.DeleteFunc(slices.Clone(rules), func(r playv1.MasterRule) bool { return r == playv1.MasterRule_MASTER_RULE_TOTAL_COVER })
}

// Confirm adds the rules this request names to be gone past. One that nothing breaks is ignored.
func (c *Collector) Confirm(rules ...playv1.MasterRule) { c.confirmed = append(c.confirmed, rules...) }

// Inherit adds rules confirmed before this call (a held action that runs again, an offer being answered): they are not
// asked again nor named in a warning, and the action keeps them. breaker is who broke them.
func (c *Collector) Inherit(breaker string, rules ...playv1.MasterRule) {
	for _, r := range rules {
		if _, known := playv1.MasterRule_name[int32(r)]; known && r != playv1.MasterRule_MASTER_RULE_UNSPECIFIED {
			c.inherited, c.heir = append(c.inherited, r), breaker
		}
	}
}

// asked are the breaks a warning names, in the order of the enum.
func (c *Collector) asked() []Break {
	out := slices.DeleteFunc(slices.Clone(c.breaks), func(b Break) bool { return slices.Contains(c.inherited, b.Rule) })
	slices.SortStableFunc(out, func(a, b Break) int { return cmp.Compare(a.Rule, b.Rule) })
	return out
}

// Unconfirmed are the rules broken that nobody confirmed, each once, in the order of the enum.
func (c *Collector) Unconfirmed() []playv1.MasterRule {
	var out []playv1.MasterRule
	for _, b := range c.asked() {
		if !slices.Contains(c.confirmed, b.Rule) {
			out = append(out, b.Rule)
		}
	}
	return slices.Compact(out)
}

// Past are the rules the action went past, for its event: those broken and those inherited, each once, in the order of the enum.
func (c *Collector) Past() []playv1.MasterRule {
	out := slices.Clone(c.inherited)
	for _, b := range c.breaks {
		out = append(out, b.Rule)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// Breaker is the combatant that broke the rules of Past; empty when there are none.
func (c *Collector) Breaker() string {
	if len(c.breaks) > 0 {
		return c.breaks[0].Breaker
	}
	return c.heir
}

// Warning is what refuses the call: nil when every rule broken is confirmed or inherited, else every break of the call,
// those this request confirms included and those of inherited rules left out.
func (c *Collector) Warning() *playv1.MasterRuleWarning {
	if len(c.Unconfirmed()) == 0 {
		return nil
	}
	w := &playv1.MasterRuleWarning{}
	for _, b := range c.asked() {
		w.Rules = append(w.Rules, b.Rule)
		w.Breaks = append(w.Breaks, &playv1.MasterRuleBreak{Rule: b.Rule, TargetId: b.Target, MissingFt: b.MissingFt, Limit: b.Limit})
	}
	w.Rules = slices.Compact(w.Rules)
	return w
}

var economyRules = map[playv1.EncounterBlockedReason]playv1.MasterRule{
	playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_ACTION_USED:              playv1.MasterRule_MASTER_RULE_ACTION_USED,
	playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_BONUS_ACTION_USED:        playv1.MasterRule_MASTER_RULE_BONUS_ACTION_USED,
	playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_REACTION_USED:            playv1.MasterRule_MASTER_RULE_REACTION_USED,
	playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_ATTACKS_USED:             playv1.MasterRule_MASTER_RULE_ATTACKS_USED,
	playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_BONUS_ACTION_SPELL_LIMIT: playv1.MasterRule_MASTER_RULE_BONUS_ACTION_SPELL_LIMIT,
}

// TakeEconomy is Take for a refusal of the turn's economy, which names no target; reason is the refusal's, and one of
// another reason comes back unchanged. forPlayer says the master answers the die of a player's request, which passed this
// check when it was made: the refusal is dropped and nothing is noted.
func (c *Collector) TakeEconomy(master, forPlayer bool, breaker string, reason playv1.EncounterBlockedReason, refusal error) error {
	rule, ok := economyRules[reason]
	switch {
	case !ok:
		return refusal
	case forPlayer:
		return nil
	}
	return c.Take(master, Break{Rule: rule, Breaker: breaker}, refusal)
}

// Keep is the request to store for an action that waits and runs again later: when it has confirmed_rules, a copy that
// names the rules of Past alone, so that the later run keeps no rule that nothing broke.
func (c *Collector) Keep(msg proto.Message) proto.Message {
	field := msg.ProtoReflect().Descriptor().Fields().ByName("confirmed_rules")
	if field == nil || !msg.ProtoReflect().Has(field) {
		return msg
	}
	out := proto.Clone(msg)
	list := out.ProtoReflect().NewField(field).List()
	for _, r := range c.Past() {
		list.Append(protoreflect.ValueOfEnum(protoreflect.EnumNumber(r)))
	}
	out.ProtoReflect().Set(field, protoreflect.ValueOfList(list))
	return out
}
