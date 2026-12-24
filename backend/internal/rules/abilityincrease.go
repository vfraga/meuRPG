package rules

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// The Ability Score Improvement a class level reached and nothing paid (SRD 5.1, "Ability Score Improvement"; #1704)
// is a choice of the sheet, one for each such level. It is judged in points: each level owes 2, and what pays them is,
// in this order, a feat taken in its place (its own level) and the positive manual bonuses, less what such a feat wrote
// there and less the points of a table race that were placed there by hand. The points pay the levels in the order of
// the sheet's classes and levels, and a sheet is never asked for more than its abilities still take.
//
// An ability with a negative manual bonus takes no increase: the pick would only cancel the bonus. A feat may write
// there, and then what it wrote is not looked for in the other abilities.
//
// A pick goes to Build.ExtraAbilityBonuses and nowhere else: LayAbilityIncreases is the one function that writes it,
// for the preview (ChoicesWithPicks) and for the save.

// IncreasePick answers one increase choice: the choice's key and the option keys. One ability key takes all the points
// the choice misses, two take 1 each. A feat in place of the increase would be one more kind of option key.
type IncreasePick struct {
	ChoiceKey string
	Options   []string
}

// increaseField is the sheet field an increase is written to.
const increaseField = "full.extra_ability_bonuses"

// increaseLevel is a class level that gives an increase.
type increaseLevel struct {
	class, feature    string
	classIndex, level int // classIndex is the position in Build.Classes, from 1
}

// negativeBonusPT says why an ability with a negative manual bonus takes no increase.
const negativeBonusPT = "Tem bônus manual negativo. Tire-o antes de aumentar."

// raceFirstPT says why an increase is not saved before the race's bonuses.
const raceFirstPT = "Escolha antes os bônus da raça."

// increaseRoomFor is the points an ability can still take: up to its ceiling and to the largest manual bonus, and
// none while its manual bonus is negative.
func increaseRoomFor(own, ceiling, manual int) int {
	if manual < 0 {
		return 0
	}
	return max(min(ceiling-own, MaxManualBonus-manual), 0)
}

// increaseDue is an increase level that no feat took, with the points it misses and the manual ones that pay it.
type increaseDue struct {
	increaseLevel
	missing int
	paid    map[Ability]int
}

// increaseState is a due increase with what its choice shows: the own score of each ability before it, and the pick
// laid on it, when one was.
type increaseState struct {
	increaseDue
	before map[Ability]int
	room   map[Ability]int    // the points each ability can still take here
	why    map[Ability]string // why an ability takes none
	picked []string
	raised map[Ability]int
	// short is what the sheet with the picks laid on it still owes and no other choice shows (markShort).
	short int
}

func (c *content) increaseLevels(b Build) []increaseLevel {
	var out []increaseLevel
	for i, cl := range b.Classes {
		rows := c.classLevels[cl.Class]
		for level := 1; level <= cl.Level && level <= len(rows); level++ {
			if key := asiFeatureKey(rows[level-1]); key != "" {
				out = append(out, increaseLevel{class: cl.Class, feature: key, classIndex: i + 1, level: level})
			}
		}
	}
	return out
}

// increasesDue are the increase levels of b that owe points or that manual bonuses paid; abilities are the scores of b.
func (c *content) increasesDue(b Build, abilities []AbilityScore) []increaseDue {
	levels := c.increaseLevels(b)
	if len(levels) == 0 {
		return nil
	}
	free := positiveManual(b)
	c.takeRacePoints(b, free)
	taken := c.takeFeats(b, levels, free, abilities)
	room := 0
	for _, s := range abilities {
		own, ceiling := s.ownAndCeiling()
		room += increaseRoomFor(own, ceiling, b.ExtraAbilityBonuses[s.Ability])
	}
	var out []increaseDue
	for _, l := range levels {
		if taken[l.feature] {
			continue
		}
		d := increaseDue{increaseLevel: l, paid: takePoints(free, AllAbilities(), abilityScoreImprovementPoints, abilityScoreImprovementPoints)}
		d.missing = min(abilityScoreImprovementPoints-sumOfPoints(d.paid), room)
		room -= d.missing
		if d.missing > 0 || len(d.paid) > 0 {
			out = append(out, d)
		}
	}
	return out
}

func positiveManual(b Build) map[Ability]int {
	out := map[Ability]int{}
	for a, v := range b.ExtraAbilityBonuses {
		if v > 0 {
			out[a] = v
		}
	}
	return out
}

func sumOfPoints(points map[Ability]int) int {
	n := 0
	for _, v := range points {
		n += v
	}
	return n
}

// takePoints takes up to want points from free, over the abilities of from in their order, up to each from one of
// them, and returns what it took.
func takePoints(free map[Ability]int, from []Ability, want, each int) map[Ability]int {
	out := map[Ability]int{}
	for _, a := range from {
		if n := min(free[a], each, want); n > 0 {
			out[a] = n
			free[a] -= n
			want -= n
		}
	}
	return out
}

// takeRacePoints takes from free the points of a table race that the sheet placed in the manual bonuses, before they
// were picks: the race is paid first.
func (c *content) takeRacePoints(b Build, free map[Ability]int) {
	if c.racePlacedPoints(b.Race, b.Subrace) == 0 {
		return
	}
	i := c.legacyBonusSet(b.Race, b.ExtraAbilityBonuses, scopedOf(b.FeatureChoices))
	if i < 0 {
		return
	}
	used := map[Ability]bool{}
	for _, v := range c.raceBonusSets(b.Race)[i] { // largest first
		from := slices.DeleteFunc(AllAbilities(), func(a Ability) bool { return used[a] || free[a] < v })
		if len(from) > 0 {
			a := slices.MaxFunc(from, func(x, y Ability) int { return cmp.Compare(free[x], free[y]) })
			free[a] -= v
			used[a] = true
		}
	}
}

// takeFeats says which increase levels a feat took, and takes from free what those feats wrote there.
func (c *content) takeFeats(b Build, levels []increaseLevel, free map[Ability]int, abilities []AbilityScore) map[string]bool {
	taken := map[string]bool{}
	for _, feat := range slices.Sorted(maps.Keys(b.FeatSlots)) {
		slot := b.FeatSlots[feat]
		if !slices.Contains(b.Feats, feat) || !slices.ContainsFunc(levels, func(l increaseLevel) bool { return l.feature == slot }) {
			continue
		}
		taken[slot] = true
		if f := c.feats[feat]; f != nil {
			if inc := c.featEntry(f).Increase; inc != nil {
				takeFeatPoints(b, inc, free, abilities)
			}
		}
	}
	return taken
}

// takeFeatPoints takes from free the least a feat with this increase can have written in the manual bonuses: its value
// for each ability it raises, less those of its list at the ceiling or with a negative bonus, and never more than the
// positive bonuses on its own list. A penalty the feat brought back to exactly 0 cannot be told from the sheet: it is
// counted as an ability the feat did not write (the manual bonus is the way out).
func takeFeatPoints(b Build, inc *FeatIncrease, free map[Ability]int, abilities []AbilityScore) {
	count := inc.Count
	for _, s := range abilities {
		own, ceiling := s.ownAndCeiling()
		if slices.Contains(inc.From, s.Ability) && (own >= ceiling || b.ExtraAbilityBonuses[s.Ability] < 0) {
			count--
		}
	}
	// The abilities with the fewest points first: a whole increase stays together.
	from := slices.Clone(inc.From)
	slices.SortStableFunc(from, func(x, y Ability) int { return cmp.Compare(free[x], free[y]) })
	takePoints(free, from, max(count, 0)*inc.Value, inc.Value)
}

// LayAbilityIncreases returns b with the picks added to its manual ability bonuses, and a problem for each pick it did
// not lay. The picks are laid in the order of the sheet's increase levels, whatever their order, so that each one finds
// the room the ones before it left. It never changes b nor its feature choices.
func (c *Content) LayAbilityIncreases(b Build, picks []IncreasePick) (Build, []ChoiceProblem) {
	laid, _, problems := c.c.layIncreases(b, picks)
	// Saved while the race's bonuses are open, the increase would be read as them.
	if len(picks) > 0 && c.c.racePlacedOpen(b) {
		p := increaseProblem(ChoiceProblemRaceFirst, picks[0].ChoiceKey, 0)
		p.LabelPT = raceFirstPT
		problems = append([]ChoiceProblem{p}, problems...)
	}
	return laid, problems
}

// racePlacedOpen says a table race still has bonuses for the player to place, in no pick and not in the manual bonuses.
func (c *content) racePlacedOpen(b Build) bool {
	if c.racePlacedPoints(b.Race, b.Subrace) == 0 {
		return false
	}
	scoped := scopedOf(b.FeatureChoices)
	if c.legacyBonusSet(b.Race, b.ExtraAbilityBonuses, scoped) >= 0 {
		return false
	}
	picks := c.racePicksOf(b.Race, scoped)
	return picks.set < 0 || len(picks.bonuses()) < len(c.raceBonusSets(b.Race)[picks.set])
}

// ChoicesWithPicks is Choices of the sheet with the picks laid on it, as the save lays them: each increase choice shows
// its pick, over what b's own manual bonuses already pay. A race placed by hand is read from b's own bonuses, never
// from the picks. A preview with nothing open is a sheet the save leaves with nothing open: what the sheet with the
// picks would still owe stays missing, but for the race's open bonuses, which the preview shows as their own choice.
func (c *Content) ChoicesWithPicks(b Build, picks []IncreasePick) (ChoiceSet, []ChoiceProblem) {
	laid, states, problems := c.c.layIncreases(b, picks)
	// With the race's bonuses open the save is refused anyway, and the picks are not read as them.
	if !c.c.racePlacedOpen(b) {
		c.c.markShort(laid, states)
	}
	return c.c.choiceSetOf(laid, b.ExtraAbilityBonuses, states), problems
}

// markShort puts on the last picked increase what laid, the sheet with the picks, still owes beyond the choices with
// no pick: the saved sheet is judged with nothing to tell a pick from a bonus placed by hand.
func (c *content) markShort(laid Build, states []increaseState) {
	last, unpicked := -1, 0
	for i, st := range states {
		if st.picked == nil {
			unpicked += st.missing
		} else {
			last = i
		}
	}
	if last < 0 {
		return
	}
	owes := 0
	for _, due := range c.increasesDue(laid, derive(laid, c).Abilities) {
		owes += due.missing
	}
	states[last].short = max(owes-unpicked, 0)
}

func (c *content) layIncreases(b Build, picks []IncreasePick) (Build, []increaseState, []ChoiceProblem) {
	if len(c.increaseLevels(b)) == 0 && len(picks) == 0 {
		return b, nil, nil
	}
	abilities := derive(b, c).Abilities
	score, ceiling := map[Ability]int{}, map[Ability]int{}
	for _, s := range abilities {
		score[s.Ability], ceiling[s.Ability] = s.ownAndCeiling()
	}
	laid := b.clone()
	rest := slices.Clone(picks)
	var states []increaseState
	var problems []ChoiceProblem
	for _, due := range c.increasesDue(b, abilities) {
		st := newIncreaseState(due, laid.ExtraAbilityBonuses, score, ceiling)
		i := slices.IndexFunc(rest, func(p IncreasePick) bool { return p.ChoiceKey == due.feature })
		if i >= 0 && due.missing > 0 {
			options := rest[i].Options
			rest = slices.Delete(rest, i, i+1)
			if !st.lay(options, &laid, score) {
				problems = append(problems, increaseProblem(ChoiceProblemNotOffered, due.feature, due.missing))
			}
		}
		states = append(states, st)
	}
	for _, p := range rest {
		problems = append(problems, increaseProblem(ChoiceProblemNotOpen, p.ChoiceKey, 0))
	}
	return laid, states, problems
}

// newIncreaseState is a due increase over the running scores and manual bonuses, with no pick.
func newIncreaseState(due increaseDue, manual, score, ceiling map[Ability]int) increaseState {
	st := increaseState{increaseDue: due, before: maps.Clone(score), room: map[Ability]int{}, why: map[Ability]string{}}
	for _, a := range AllAbilities() {
		st.room[a] = min(due.missing, increaseRoomFor(score[a], ceiling[a], manual[a]))
		if st.room[a] == 0 {
			st.why[a] = blockedIncreasePT(score[a], ceiling[a], manual[a])
		}
	}
	return st
}

// blockedIncreasePT says why an ability takes no points of an increase.
func blockedIncreasePT(score, ceiling, manual int) string {
	switch {
	case manual < 0:
		return negativeBonusPT
	case score >= ceiling:
		return fmt.Sprintf("Já está em %d.", score)
	}
	return fmt.Sprintf("O bônus manual já está em %s.", signed(MaxManualBonus))
}

// lay adds what the option keys raise to the sheet and to the running scores; false when they are not an answer.
func (st *increaseState) lay(options []string, laid *Build, score map[Ability]int) bool {
	st.raised = raisedBy(options, st.missing, st.room)
	if st.raised == nil {
		return false
	}
	st.picked = abilityOptions(st.raised)
	if laid.ExtraAbilityBonuses == nil {
		laid.ExtraAbilityBonuses = map[Ability]int{}
	}
	for a, n := range st.raised {
		laid.ExtraAbilityBonuses[a] += n
		score[a] += n
	}
	return true
}

// raisedBy is what the option keys raise on a choice that misses this many points, nil when they are not an answer
// to it.
func raisedBy(options []string, missing int, room map[Ability]int) map[Ability]int {
	if len(options) == 0 || missing%len(options) != 0 {
		return nil
	}
	each := missing / len(options)
	out := map[Ability]int{}
	for _, k := range options {
		index, isAbility := strings.CutPrefix(k, abilityPrefix)
		a, ok := ability(index)
		if !isAbility || !ok || out[a] != 0 || room[a] < each {
			return nil
		}
		out[a] = each
	}
	return out
}

// abilityOptions are the option keys of the abilities raised, in the order of the abilities.
func abilityOptions(raised map[Ability]int) []string {
	var out []string
	for _, a := range AllAbilities() {
		if raised[a] > 0 {
			out = append(out, abilityValue(a))
		}
	}
	return out
}

func increaseProblem(code, choiceKey string, missing int) ChoiceProblem {
	return ChoiceProblem{Code: code, ChoiceKey: choiceKey, Field: increaseField, Required: missing}
}

// increases adds the choice of each due increase to the group of its class level.
func (cb *choiceBuilder) increases(states []increaseState) {
	c := cb.c
	for _, st := range states {
		g := cb.group(ChoiceOriginClass, st.class, st.level, st.classIndex)
		ch := cb.addChoice(g, &Choice{
			Key: st.feature, FeatureKey: st.feature, Kind: ChoiceKindAbilityIncrease, TitlePT: c.namePT(st.feature),
			Picks: st.missing + st.short, Picked: st.picked, PaidPT: c.paidText(st.paid), short: st.short,
		})
		if ch.Picks == 0 {
			continue
		}
		var results []string
		for _, a := range AllAbilities() {
			score := st.before[a]
			o := ChoiceOption{
				Key: abilityValue(a), NamePT: c.namePT(string(a)), Score: score, Room: st.room[a],
				ScoreModifiers: []int{modifier(score), modifier(score + 1), modifier(score + 2)},
				ReasonPT:       st.why[a],
			}
			ch.Options = append(ch.Options, o)
			if n := st.raised[a]; n > 0 {
				results = append(results, fmt.Sprintf("%s %d → %d", o.NamePT, score, score+n))
			}
		}
		if len(results) > 0 {
			ch.ResultPT = joinList(results) + "."
		}
	}
}

// paidText is what the manual bonuses pay of an increase ("Sabedoria +2"), "" for nothing.
func (c *content) paidText(paid map[Ability]int) string {
	var parts []string
	for _, a := range AllAbilities() {
		if n := paid[a]; n > 0 {
			parts = append(parts, fmt.Sprintf("%s %s", c.namePT(string(a)), signed(n)))
		}
	}
	return joinList(parts)
}
