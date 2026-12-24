package play

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"uuid"

	"connectrpc.com/connect"

	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/play/effectmods"
	"github.com/PuraFome/meuRPG/backend/internal/play/effecttext"
	"github.com/PuraFome/meuRPG/backend/internal/play/enchant"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
	"github.com/PuraFome/meuRPG/backend/internal/rules/reaction"
)

// Effects that last (RN-22, SRD 5.1: "Conditions", "Duration", "Concentration"): a
// spell, an action or something the master put on a combatant that stays for a while.
// An effect is a row of combatant_states of the kind 'effect' (the states of PM-07a
// share the table and the clock's columns), one for each target; the rows of one
// casting share a group and a source key, and the master reads them as one effect with
// several targets. The clock is the turn's (lasting_effects_clock.go), the saving
// throws they ask are reaction windows (lasting_effects_save.go), what a player may
// read is lasting_effects_view.go. This file keeps the rows: making them, ending them,
// and working out again what they leave on the combatant.

// The kind of the effects among the states, and the phases of a turn as the states keep
// them (combatant_states_phase_valid).
const (
	stateEffect   = "effect"
	phaseStartKey = "start_of_turn"
	phaseEndKey   = "end_of_turn"
)

// The kinds of session event the effects write (session_event_kinds, migration 00237).
const (
	eventLastingAdded      = "lasting_effect_added"
	eventLastingChanged    = "lasting_effect_changed"
	eventLastingEnded      = "lasting_effect_ended"
	eventLastingVisibility = "lasting_effect_visibility_changed"
	eventLastingSaved      = "lasting_effect_saved"
	eventLastingTriggered  = "lasting_effect_triggered"
	eventExhaustion        = "exhaustion_changed"
)

// The reasons an effect ended, as an event keeps them.
const (
	endDuration      = "duration"        // its time ran out
	endByMaster      = "ended_by_master" // the master ended it
	endSaved         = "saved"           // the target passed the saving throw that frees it
	endReplaced      = "replaced"        // the same spell was cast again (SRD, Combining Magical Effects)
	endBurned        = "burned"          // the web burned away
	endLeft          = "left"            // its target or its caster left the combat
	endCasterLeft    = "caster_left"     // internal: the caster left or died; the log keeps it as endLeft
	endIncapacitated = "incapacitated"   // the caster was incapacitated: no concentration
	endUsed          = "used"            // a roll spent it (Guidance, Resistance), or the bearer's attack or cast ended it (Invisibility)
)

// lastingEvent is the payload of an effect's event: keys, ids and numbers, never a name
// or a free text (docs/privacy.md). Players never get a line whose Hidden is set.
type lastingEvent struct {
	Key     string   `json:"key"`
	Change  string   `json:"change"`
	Targets []string `json:"targets,omitempty"`
	Caster  string   `json:"caster,omitempty"`
	Reason  string   `json:"reason,omitempty"`
	Ability string   `json:"ability,omitempty"`
	D20     int32    `json:"d20,omitempty"`
	Total   int32    `json:"total,omitempty"`
	DC      int32    `json:"dc,omitempty"`
	Amount  int32    `json:"amount,omitempty"`
	DType   string   `json:"damage_type,omitempty"`
	Level   int32    `json:"level,omitempty"`
	Before  int32    `json:"before,omitempty"`
	Rounds  int32    `json:"rounds,omitempty"`
	// Effects are the ids of the rows it concerns.
	Effects []string `json:"effects,omitempty"`
	// Seen is, for each NPC among Targets, who saw it when the line was written on a map with fog:
	// Fogged, and SeenMask over the event's CoverUsers. A line written without it has none.
	Seen []effectSeen `json:"seen,omitempty"`
	// OwnerOnly says only the targets' players read the line (an effect for its owner alone,
	// the owner-class conditions, exhaustion): the master reads it always.
	OwnerOnly bool `json:"owner_only,omitempty"`
	// Unused says an on-hit effect ended with its use still waiting (no hit spent it): the line is read from
	// the event, so it keeps saying so after the rows are gone, and the undo takes it away with the line.
	Unused bool `json:"unused,omitempty"`
	// Zone and Mark are, for a zone's damage with no save, the zone and the turn it marked the creature on: the undo takes the mark back.
	Zone string `json:"zone,omitempty"`
	Mark string `json:"mark,omitempty"`
	// Quiet is the answer to a save as a player who may not read its effect gets it (effecttext.UnreadResult).
	Quiet []byte `json:"quiet,omitempty"`
}

// effectSeen is the record of who saw one NPC target of an effect's line.
type effectSeen struct {
	Target string `json:"target_id"`
	fogSeen
}

// isEffect says a state is an effect that lasts.
func isEffect(st playdb.CombatantState) bool { return st.Kind == stateEffect }

// effectModifiers are the modifiers an effect makes.
// An aura (lasting_effects_aura.go) has none of its own: what it gives is read from the creatures it reaches,
// where withAuras puts it, so the bearer's row answers nothing here.
func effectModifiers(st playdb.CombatantState) []rules.EffectModifier {
	out := storedModifiers(st)
	if slices.ContainsFunc(out, func(m rules.EffectModifier) bool { return m.Kind == rules.ModifierAura }) {
		return nil
	}
	return out
}

// storedModifiers are all the modifiers of the row, the aura's mark among them.
func storedModifiers(st playdb.CombatantState) []rules.EffectModifier {
	var out []rules.EffectModifier
	_ = json.Unmarshal(st.Modifiers, &out) // a value this package wrote
	return out
}

// effectsOn are the effects on a combatant, from the states of a combat.
func effectsOn(states map[string][]playdb.CombatantState, id string) []playdb.CombatantState {
	var out []playdb.CombatantState
	for _, st := range states[id] {
		if isEffect(st) {
			out = append(out, st)
		}
	}
	return out
}

// hasEffect says the combatant has an effect of the source key.
func hasEffect(states map[string][]playdb.CombatantState, id, key string) bool {
	return slices.ContainsFunc(states[id], func(st playdb.CombatantState) bool { return isEffect(st) && conv.OrZero(st.SourceKey) == key })
}

// durationSpec is how long a new effect lasts.
type durationSpec struct {
	Kind   string
	Rounds int32
	Anchor string // the combatant whose turn it is anchored to ("" for the default)
}

// effectSpec is an effect about to be made, for each of its targets.
type effectSpec struct {
	key        string
	sourceKind string
	def        *rules.EffectDef
	caster     *playdb.Combatant
	group      string
	targets    []playdb.Combatant
	dur        durationSpec
	// concentration says the caster's concentration holds it.
	concentration bool
	dc            *int32
	visible       *bool
	audience      string
	label         string
	// conditions and modifiers replace the definition's when set.
	conditions []string
	modifiers  []rules.EffectModifier
	follows    string
}

// nextTurnRound is the round of a combatant's next turn: this round when its turn has
// not come yet, the next one when it has (or is running). Before the combat begins its
// first turn is in round 1.
func nextTurnRound(enc playdb.Encounter, cs []playdb.Combatant, anchor string) int32 {
	round := max(enc.Round, 1)
	if enc.Status != statusActive {
		return round
	}
	runs := groupRuns(cs)
	groupOf := func(pred func(playdb.Combatant) bool) int {
		return slices.IndexFunc(runs, func(g []playdb.Combatant) bool { return slices.ContainsFunc(g, pred) })
	}
	at := groupOf(func(c playdb.Combatant) bool { return c.ID == anchor })
	current := groupOf(func(c playdb.Combatant) bool { return c.TurnState != turnIdle })
	if at > current {
		return round
	}
	return round + 1
}

// endsOf works out when an effect ends on its target's row: the round, the combatant
// whose turn it is and the phase; all nil for one with no end on the clock.
func endsOf(enc playdb.Encounter, cs []playdb.Combatant, d durationSpec, caster *playdb.Combatant, target playdb.Combatant) (round *int32, who, phase *string) {
	switch d.Kind {
	case rules.EffectDurationRounds:
		anchor := d.Anchor
		if anchor == "" {
			anchor = target.ID
			if caster != nil {
				anchor = caster.ID
			}
		}
		return new(max(enc.Round, 1) + d.Rounds), &anchor, new(phaseStartKey)
	case rules.EffectDurationUntilStartOfTurnOf, rules.EffectDurationUntilEndOfTurnOf:
		anchor := d.Anchor
		if anchor == "" {
			anchor = target.ID
		}
		phase := phaseStartKey
		if d.Kind == rules.EffectDurationUntilEndOfTurnOf {
			phase = phaseEndKey
		}
		return new(nextTurnRound(enc, cs, anchor)), &anchor, &phase
	}
	return nil, nil, nil
}

// endsAtOf is the clock of a row, for the pure arithmetic.
func endsAtOf(st playdb.CombatantState) combat.EndsAt {
	if st.EndsRound == nil {
		return combat.EndsAt{}
	}
	phase := combat.PhaseStart
	if conv.OrZero(st.EndsPhase) == phaseEndKey {
		phase = combat.PhaseEnd
	}
	return combat.EndsAt{Round: int(*st.EndsRound), CombatantID: conv.OrZero(st.EndsCombatantID), Phase: phase}
}

func (s *Service) contentOf(ctx context.Context, c *combatTx) (*rules.Content, error) {
	return s.roster.RulesContent(ctx, c.tx, c.session.CampaignID)
}

// addEffects makes the effect on each of its targets, ends the same spell on them when it
// was already there (SRD, "Combining Magical Effects": the effects of the same spell do not
// add up) and works out what the targets are now. It writes no event: the caller says what
// it did.
func (s *Service) addEffects(ctx context.Context, c *combatTx, cs []playdb.Combatant, spec effectSpec) ([]playdb.CombatantState, error) {
	if len(spec.targets) == 0 {
		return nil, nil
	}
	if spec.group == "" {
		spec.group = uuid.New().String()
	}
	conditions, mods := spec.conditionsAndModifiers()
	body, err := json.Marshal(append([]rules.EffectModifier{}, mods...))
	if err != nil {
		return nil, fmt.Errorf("encode the modifiers: %w", err)
	}
	var rows []playdb.CombatantState
	for _, target := range spec.targets {
		if spec.sourceKind == "spell" {
			if err := s.dropSameSpell(ctx, c, cs, target.ID, spec.key, spec.group, mods); err != nil {
				return nil, err
			}
		}
		row, err := c.q.InsertLastingEffect(ctx, spec.insertParams(c, cs, target, conditions, body))
		if err != nil {
			return nil, fmt.Errorf("make the effect: %w", err)
		}
		rows = append(rows, row)
	}
	ids := make([]string, len(spec.targets))
	for i, t := range spec.targets {
		ids[i] = t.ID
	}
	return rows, s.refreshCombatants(ctx, c, ids...)
}

// conditionsAndModifiers are the conditions and the modifiers of the effect: the spec's own
// replace the definition's when set.
func (spec effectSpec) conditionsAndModifiers() ([]string, []rules.EffectModifier) {
	conditions, mods := spec.conditions, spec.modifiers
	if spec.def != nil {
		if conditions == nil {
			conditions = spec.def.Conditions
		}
		if mods == nil {
			mods = spec.def.Modifiers
		}
	}
	return conditions, mods
}

// visibilityOf says whether the players see the effect and, as the database keeps it, whose it is.
func (spec effectSpec) visibilityOf() (visible bool, audience string) {
	audience = rules.EffectVisibilityPublic
	if spec.def != nil && spec.def.Visibility != "" {
		audience = spec.def.Visibility
	}
	if spec.audience != "" {
		audience = spec.audience
	}
	visible = true
	if spec.visible != nil {
		visible = *spec.visible
	}
	masterOnly, stored := effecttext.StoredAudience(audience)
	return visible && !masterOnly, stored
}

// insertParams is the row of the effect on one target.
func (spec effectSpec) insertParams(c *combatTx, cs []playdb.Combatant, target playdb.Combatant, conditions []string, body []byte) playdb.InsertLastingEffectParams {
	visible, audience := spec.visibilityOf()
	var label *string
	if spec.label != "" {
		label = &spec.label
	}
	var casterID *string
	if spec.caster != nil {
		casterID = &spec.caster.ID
	}
	enc, order := c.timedFrom(cs)
	round, who, phase := endsOf(enc, order, spec.dur, spec.caster, target)
	p := playdb.InsertLastingEffectParams{
		EncounterID: c.enc.ID, CombatantID: target.ID, StartedRound: max(enc.Round, 1), CreatedAt: c.now,
		GroupID: &spec.group, SourceKey: &spec.key, SourceKind: &spec.sourceKind, Concentration: spec.concentration,
		ConditionKeys: append([]string{}, conditions...), Modifiers: body, DurationKind: &spec.dur.Kind,
		PlayerVisible: visible, Audience: audience, SourceID: casterID,
		EndsRound: round, EndsCombatantID: who, EndsPhase: phase, SaveDc: spec.dc, PlayerLabel: label,
	}
	if spec.follows != "" {
		p.FollowsKey = &spec.follows
	}
	if spec.def != nil {
		setSavesAndTrigger(&p, spec.def)
	}
	return p
}

// setSavesAndTrigger puts on the row the saving throws and the damage per turn the definition asks.
func setSavesAndTrigger(p *playdb.InsertLastingEffectParams, def *rules.EffectDef) {
	if def.EndSave != nil {
		p.EndSaveAbility = &def.EndSave.Ability
	}
	if def.StartSave != nil {
		p.StartSaveAbility = &def.StartSave.Ability
		if def.StartSave.OnFail != "" {
			p.OnFailEffect = &def.StartSave.OnFail
		}
	}
	if t := def.Trigger; t != nil {
		p.TriggerDice, p.TriggerDamageType, p.TriggerMaxTriggers = &t.Dice, &t.DamageType, new(int32(t.MaxTriggers)) //nolint:gosec // a small number of the file
	}
}

// dropSameSpell ends, on a target, the effect of the same spell another casting left
// (SRD 5.1, "Combining Magical Effects": the effects of the same spell cast several times
// do not combine). A spell on a weapon replaces only the casting on the same weapon: the target is the weapon.
func (s *Service) dropSameSpell(ctx context.Context, c *combatTx, cs []playdb.Combatant, target, key, group string, mods []rules.EffectModifier) error {
	rows, err := c.q.ListLastingEffects(ctx, c.enc.ID)
	if err != nil {
		return fmt.Errorf("list the effects: %w", err)
	}
	old := slices.DeleteFunc(rows, func(st playdb.CombatantState) bool {
		return st.CombatantID != target || conv.OrZero(st.SourceKey) != key || conv.OrZero(st.GroupID) == group || enchant.OtherWeapon(mods, effectModifiers(st))
	})
	return s.endEffectRows(ctx, c, cs, old, endReplaced)
}

// refreshCombatants works out again what the effects leave on each combatant: the
// conditions (the ones set by hand stay, the effects' come and go), the armor class, the
// speed, and whether it can act and move; and the exhaustion it carries (a character's is
// its vitals').
func (s *Service) refreshCombatants(ctx context.Context, c *combatTx, ids ...string) error {
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return err
	}
	rows, err := c.q.ListLastingEffects(ctx, c.enc.ID)
	if err != nil {
		return fmt.Errorf("list the effects: %w", err)
	}
	var players []string // the characters whose base armor class is worked out again
	for _, id := range ids {
		i := slices.IndexFunc(cs, func(o playdb.Combatant) bool { return o.ID == id })
		if i < 0 {
			continue
		}
		if err := s.refreshOne(ctx, c, cs, rows, i); err != nil {
			return err
		}
		if cs[i].Kind == kindPlayer {
			players = append(players, cs[i].CharacterID)
		}
	}
	return s.syncArmorBase(ctx, c, players...)
}

// effectState is what the effects leave on one combatant.
type effectState struct {
	conds, derived               []string
	mods                         []rules.EffectModifier
	ac, acMin, pct, addFt        int
	noAction, noReaction, noMove bool
	climb                        bool // a climbing speed equal to the walking one (Spider Climb)
}

// refreshOne works out again the combatant cs[i] and writes what changed.
func (s *Service) refreshOne(ctx context.Context, c *combatTx, cs []playdb.Combatant, rows []playdb.CombatantState, i int) error {
	cb := cs[i]
	level, err := s.exhaustionOfCombatant(ctx, c, cb)
	if err != nil {
		return err
	}
	st := effectStateOf(cb, level, rows)
	if st.conds, err = keepHeldRestraint(ctx, c, cb, st.conds); err != nil {
		return err
	}
	if err := s.refreshMageArmor(ctx, c, cs, i, st.mods); err != nil {
		return err
	}
	if st.sameAs(cb) {
		return nil
	}
	if err := c.q.SetCombatantEffectState(ctx, playdb.SetCombatantEffectStateParams{
		ID: cb.ID, Conditions: st.conds, EffectConditions: st.derived, EffectAcBonus: int32(st.ac), EffectSpeedPct: int32(st.pct), EffectNoAction: st.noAction, EffectNoReaction: st.noReaction, EffectNoMove: st.noMove, EffectSpeedAddFt: int32(st.addFt), EffectAcMin: int32(st.acMin), EffectClimb: st.climb, //nolint:gosec // small numbers
	}); err != nil {
		return fmt.Errorf("work out the effects' state: %w", err)
	}
	cs[i].Conditions, cs[i].EffectConditions = st.conds, st.derived
	if err := s.dropStatesIfIncapacitated(ctx, c, cs[i]); err != nil {
		return err
	}
	if err := s.dropConcentrationIfIncapacitated(ctx, c, cs[i]); err != nil {
		return err
	}
	if slices.Contains(st.conds, condProne) && !slices.Contains(cb.Conditions, condProne) {
		return s.riderProne(ctx, c, cb.ID) // a rider or a mount an effect knocked prone owes its save or its dismount
	}
	return nil
}

// exhaustionOfCombatant is the level of exhaustion a combatant carries: a character's is its
// vitals', and the combatant's copy is made again when it is out of date.
func (s *Service) exhaustionOfCombatant(ctx context.Context, c *combatTx, cb playdb.Combatant) (int, error) {
	level := int(cb.ExhaustionLevel)
	if cb.Kind != kindPlayer {
		return level, nil
	}
	vit, err := s.vitals.GetVitalsTx(ctx, c.tx, c.session.CampaignID, cb.CharacterID)
	if err != nil {
		if connect.CodeOf(err) != connect.CodeNotFound {
			return level, err
		}
		return level, nil
	}
	level = int(vit.GetExhaustionLevel())
	if int32(level) != cb.ExhaustionLevel { //nolint:gosec // 0 to 6
		if err := c.q.SetCombatantExhaustionLevel(ctx, playdb.SetCombatantExhaustionLevelParams{ID: cb.ID, ExhaustionLevel: int32(level)}); err != nil { //nolint:gosec // 0 to 6
			return level, fmt.Errorf("copy the exhaustion: %w", err)
		}
	}
	return level, nil
}

// effectStateOf works out what the effects and the exhaustion leave on a combatant.
func effectStateOf(cb playdb.Combatant, level int, rows []playdb.CombatantState) effectState {
	var st effectState
	st.derived, st.mods = effectsOfCombatant(cb.ID, rows)
	if level > 0 && !slices.Contains(st.derived, "condition:exhaustion") {
		st.derived = append(st.derived, "condition:exhaustion")
	}
	base := slices.DeleteFunc(slices.Clone(cb.Conditions), func(k string) bool { return slices.Contains(cb.EffectConditions, k) })
	st.conds = slices.Clone(base)
	for _, k := range st.derived {
		if !slices.Contains(st.conds, k) {
			st.conds = append(st.conds, k)
		}
	}
	st.pct = combat.SpeedPercent(st.mods)
	if combat.ExhaustionAt(level).SpeedHalved {
		st.pct /= 2
	}
	st.ac, st.acMin = combat.ArmorClassBonus(st.mods), combat.MinArmorClass(st.mods)
	st.addFt = combat.SpeedAddFt(st.mods)
	st.noAction = slices.ContainsFunc(st.mods, func(m rules.EffectModifier) bool { return m.Kind == rules.ModifierNoAction })
	st.noReaction = slices.ContainsFunc(st.mods, func(m rules.EffectModifier) bool { return m.Kind == rules.ModifierNoReaction })
	st.climb = slices.ContainsFunc(st.mods, func(m rules.EffectModifier) bool { return m.Kind == rules.ModifierClimbAsWalk })
	// Speed 0 (exhaustion 5, the lethargy) is no movement; a percentage of 0 is never stored.
	st.noMove = ex0(level) || slices.ContainsFunc(st.mods, func(m rules.EffectModifier) bool { return m.Kind == rules.ModifierNoMove })
	if st.derived == nil {
		st.derived = []string{}
	}
	if st.conds == nil {
		st.conds = []string{}
	}
	return st
}

// effectsOfCombatant are the conditions (each once) and the modifiers the effects on a combatant give.
func effectsOfCombatant(id string, rows []playdb.CombatantState) (derived []string, mods []rules.EffectModifier) {
	for _, row := range rows {
		if row.CombatantID != id {
			continue
		}
		for _, k := range row.ConditionKeys {
			if !slices.Contains(derived, k) {
				derived = append(derived, k)
			}
		}
		mods = append(mods, effectModifiers(row)...)
	}
	return derived, mods
}

// sameAs says the combatant already holds this state.
func (st effectState) sameAs(cb playdb.Combatant) bool {
	return slices.Equal(st.conds, cb.Conditions) && slices.Equal(st.derived, cb.EffectConditions) && int(cb.EffectAcBonus) == st.ac &&
		int(cb.EffectSpeedPct) == st.pct && cb.EffectNoAction == st.noAction && cb.EffectNoReaction == st.noReaction &&
		cb.EffectNoMove == st.noMove && int(cb.EffectSpeedAddFt) == st.addFt && int(cb.EffectAcMin) == st.acMin && cb.EffectClimb == st.climb
}

// refreshMageArmor keeps the base armor class the effects give (Mage Armor), which the combat's
// rolls read, on the combatant cs[i].
func (s *Service) refreshMageArmor(ctx context.Context, c *combatTx, cs []playdb.Combatant, i int, mods []rules.EffectModifier) error {
	cb := cs[i]
	want := int32(combat.BaseAC(mods)) //nolint:gosec // 0 to 60
	if (cb.MageArmorAc == nil && want == 0) || (cb.MageArmorAc != nil && *cb.MageArmorAc == want) {
		return nil
	}
	var value *int32
	if want > 0 {
		value = &want
	}
	if err := c.q.SetCombatantMageArmorAC(ctx, playdb.SetCombatantMageArmorACParams{ID: cb.ID, MageArmorAc: value}); err != nil {
		return fmt.Errorf("work out the base armor class: %w", err)
	}
	cs[i].MageArmorAc = value
	return nil
}

// dropConcentrationIfIncapacitated ends the concentration of a caster that cannot act (SRD,
// Concentration: incapacitated).
func (s *Service) dropConcentrationIfIncapacitated(ctx context.Context, c *combatTx, cb playdb.Combatant) error {
	if cb.ConcentrationSpell == nil || !(combat.Creature{Conditions: cb.Conditions}).Incapacitated() {
		return nil
	}
	return s.loseConcentration(ctx, c, cb)
}

// casting is the rows of one casting of an effect: they share a group and a source key.
type casting struct {
	key, group string
	rows       []playdb.CombatantState
}

// castingsOf groups rows by casting, in the order of their first rows.
func castingsOf(rows []playdb.CombatantState) []*casting {
	var castings []*casting
	for _, st := range rows {
		i := slices.IndexFunc(castings, func(k *casting) bool { return k.group == conv.OrZero(st.GroupID) && k.key == conv.OrZero(st.SourceKey) })
		if i < 0 {
			castings = append(castings, &casting{key: conv.OrZero(st.SourceKey), group: conv.OrZero(st.GroupID)})
			i = len(castings) - 1
		}
		castings[i].rows = append(castings[i].rows, st)
	}
	return castings
}

// endEffectRows ends effects: it closes the saving throws they ask, takes the rows away,
// gives what follows (the lethargy a Velocidade leaves, the web that burns away freeing
// its prisoners), writes a line for each casting that ended and works out what the
// targets are now. The rows are all of the encounter's.
func (s *Service) endEffectRows(ctx context.Context, c *combatTx, cs []playdb.Combatant, rows []playdb.CombatantState, reason string) error {
	if len(rows) == 0 {
		return nil
	}
	content, err := s.contentOf(ctx, c)
	if err != nil {
		return err
	}
	followUp := reason
	if reason == endCasterLeft {
		reason = endLeft // the log and the windows know one reason for a leaver
	}
	touched := map[string]bool{}
	for _, k := range castingsOf(rows) {
		if err := s.endCasting(ctx, c, cs, content, k, reason, followUp, touched); err != nil {
			return err
		}
	}
	ids := make([]string, 0, len(touched))
	for id := range touched {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return s.refreshCombatants(ctx, c, ids...)
}

// endCasting ends the rows of one casting: the windows they asked, the rows, what follows and
// the line of the log. touched collects the combatants that lost a row.
func (s *Service) endCasting(ctx context.Context, c *combatTx, cs []playdb.Combatant, content *rules.Content, k *casting, reason, followUp string, touched map[string]bool) error {
	var targets, ids []string
	for _, st := range k.rows {
		c.endedEffects = append(c.endedEffects, st)
		if err := s.closeEffectWindows(ctx, c, st, reason); err != nil {
			return err
		}
		if err := c.q.DeleteLastingEffect(ctx, st.ID); err != nil {
			return fmt.Errorf("end the effect: %w", err)
		}
		targets, ids = append(targets, st.CombatantID), append(ids, st.ID)
		touched[st.CombatantID] = true
	}
	if err := s.afterEffectEnded(ctx, c, cs, content, k.rows, followUp); err != nil {
		return err
	}
	first := k.rows[0]
	hidden := s.effectHiddenFrom(first, targetsOf(cs, targets))
	unused, err := endedUnused(ctx, c, k.rows)
	if err != nil {
		return err
	}
	line, err := insertEventID(ctx, c, eventLastingEnded, &c.actorUserID, nil, actionEvent{
		Round: c.enc.Round, Secret: hidden, Actor: conv.OrZero(first.SourceID), Target: targets[0],
		Lasting: &lastingEvent{Key: k.key, Change: "ended", Targets: targets, Reason: reason, Effects: ids, OwnerOnly: first.Audience != audienceAll, Unused: unused},
	})
	if err != nil {
		return err
	}
	// The change's own event names the line, so that its undo, which puts the rows
	// back, takes the line back too (write, UndoLastAction).
	c.endedLines = append(c.endedLines, line)
	return nil
}

// endedUnused says a casting that ends holds an on-hit effect (a weapon_hit_damage of any trigger) that no hit used. A
// next_hit and a next_melee_hit are spent by the hit that uses them; an each_hit and a marked_target are never spent, so
// they count as used when a damage that was rolled (or applied) took a part from the row (the roll keeps the row's id).
func endedUnused(ctx context.Context, c *combatTx, rows []playdb.CombatantState) (bool, error) {
	for _, st := range rows {
		mod, ok := effectmods.HitModifier(effectModifiers(st))
		if !ok {
			continue
		}
		if consumesHit(mod.Trigger) {
			if st.SpentAt == nil {
				return true, nil
			}
			continue
		}
		var used bool
		const q = `SELECT EXISTS (SELECT 1 FROM pending_damages WHERE encounter_id = $1 AND status IN ('rolled', 'applied') AND part_rolls @> $2::jsonb)`
		if err := c.tx.QueryRow(ctx, q, c.enc.ID, mustJSON([]map[string]string{{"effect": st.ID}})).Scan(&used); err != nil {
			return false, fmt.Errorf("find the hits that used the effect: %w", err)
		}
		if !used {
			return true, nil
		}
	}
	return false, nil
}

// targetsOf are the combatants of ids.
func targetsOf(cs []playdb.Combatant, ids []string) []playdb.Combatant {
	var out []playdb.Combatant
	for _, id := range ids {
		if i := slices.IndexFunc(cs, func(c playdb.Combatant) bool { return c.ID == id }); i >= 0 {
			out = append(out, cs[i])
		}
	}
	return out
}

// afterEffectEnded does what follows an effect that ended on its targets.
func (s *Service) afterEffectEnded(ctx context.Context, c *combatTx, cs []playdb.Combatant, content *rules.Content, rows []playdb.CombatantState, reason string) error {
	key := conv.OrZero(rows[0].SourceKey)
	if key == wildShapeEffect {
		return s.formClockEnded(ctx, c, cs, rows, reason)
	}
	def, ok := s.effectDef(content, key)
	if !ok {
		return nil
	}
	if reason == endLeft || reason == endReplaced {
		return nil
	}
	for _, st := range rows {
		if err := s.afterEffectRowEnded(ctx, c, cs, content, def, key, st); err != nil {
			return err
		}
	}
	return nil
}

// afterEffectRowEnded does what follows one row of an effect that ended: what the effect leaves
// (Haste's lethargy), the temporary hit points it gave (SRD 5.1, Heroism) and the effects it burns.
func (s *Service) afterEffectRowEnded(ctx context.Context, c *combatTx, cs []playdb.Combatant, content *rules.Content, def *rules.EffectDef, key string, st playdb.CombatantState) error {
	if def.OnEnd != "" {
		if err := s.leaveOnEnd(ctx, c, cs, content, def, key, st); err != nil {
			return err
		}
	}
	// The temporary hit points the spell gave go with it (SRD 5.1, Heroism). Those of temp_hp go only if the
	// target has no more than the row says it set (giveEffectTempHP): more came from somewhere else.
	if i := slices.IndexFunc(cs, func(o playdb.Combatant) bool { return o.ID == st.CombatantID }); i >= 0 {
		mods := effectModifiers(st)
		limit := combat.TempHPClaim(mods)
		turn := slices.ContainsFunc(mods, func(m rules.EffectModifier) bool { return m.Kind == rules.ModifierTurnTempHP })
		if turn {
			limit = 0
		}
		if turn || limit > 0 {
			if err := s.clearTempHP(ctx, c, cs[i], limit); err != nil {
				return err
			}
		}
	}
	if len(def.EndsEffectsOf) == 0 {
		return nil
	}
	all, err := c.q.ListLastingEffects(ctx, c.enc.ID)
	if err != nil {
		return fmt.Errorf("list the effects: %w", err)
	}
	burned := slices.DeleteFunc(all, func(o playdb.CombatantState) bool {
		return o.CombatantID != st.CombatantID || !slices.Contains(def.EndsEffectsOf, conv.OrZero(o.SourceKey)) || o.ID == st.ID
	})
	return s.endEffectRows(ctx, c, cs, burned, endBurned)
}

// leaveOnEnd makes what the effect leaves on a target that is still in the fight.
func (s *Service) leaveOnEnd(ctx context.Context, c *combatTx, cs []playdb.Combatant, content *rules.Content, def *rules.EffectDef, key string, st playdb.CombatantState) error {
	next, ok := content.CombatEffect(def.OnEnd)
	i := slices.IndexFunc(cs, func(o playdb.Combatant) bool { return o.ID == st.CombatantID })
	if !ok || i < 0 || cs[i].Defeated {
		return nil
	}
	var caster *playdb.Combatant
	if j := slices.IndexFunc(cs, func(o playdb.Combatant) bool { return o.ID == conv.OrZero(st.SourceID) }); j >= 0 {
		caster = &cs[j]
	}
	return s.leaveFollowUp(ctx, c, cs, effectSpec{
		key: def.OnEnd, sourceKind: "feature", def: next, caster: caster, targets: []playdb.Combatant{cs[i]},
		dur: durationSpec{Kind: next.Duration.Kind}, follows: key,
	})
}

// leaveFollowUp makes what an effect that ended leaves on its target (Haste's lethargy)
// and its "added" line, and notes both in the change (followUps): the change's undo, which
// puts the ended effect back, takes them away.
func (s *Service) leaveFollowUp(ctx context.Context, c *combatTx, cs []playdb.Combatant, spec effectSpec) error {
	made, err := s.addEffects(ctx, c, cs, spec)
	if err != nil {
		return err
	}
	line, err := s.addedEventID(ctx, c, cs, made, spec.key)
	if err != nil {
		return err
	}
	for _, st := range made {
		c.followUps = append(c.followUps, effectRef{ID: st.ID, Target: st.CombatantID})
	}
	if line != "" {
		c.followUpLines = append(c.followUpLines, line)
	}
	return nil
}

// effectDef is the catalog entry of an effect's key: a spell's or an app effect's.
func (s *Service) effectDef(content *rules.Content, key string) (*rules.EffectDef, bool) {
	if d, ok := content.CombatSpellEffect(key); ok {
		return d, true
	}
	return content.CombatEffect(key)
}

// addedEvent writes the line of an effect that began: one for the casting.
func (s *Service) addedEvent(ctx context.Context, c *combatTx, cs []playdb.Combatant, rows []playdb.CombatantState, key string) error {
	_, err := s.addedEventID(ctx, c, cs, rows, key)
	return err
}

// addedEventID is addedEvent that returns the line's ID (empty when there are no rows and
// so no line), for a change whose own event names it.
func (s *Service) addedEventID(ctx context.Context, c *combatTx, cs []playdb.Combatant, rows []playdb.CombatantState, key string) (string, error) {
	if len(rows) == 0 {
		return "", nil
	}
	var targets, ids []string
	for _, st := range rows {
		targets, ids = append(targets, st.CombatantID), append(ids, st.ID)
	}
	first := rows[0]
	var rounds int32
	if first.EndsRound != nil {
		rounds = max(*first.EndsRound-max(c.enc.Round, 1), 0)
	}
	return insertEventID(ctx, c, eventLastingAdded, &c.actorUserID, nil, actionEvent{
		Round: c.enc.Round, Secret: s.effectHiddenFrom(first, targetsOf(cs, targets)), Actor: conv.OrZero(first.SourceID), Target: targets[0],
		Lasting: &lastingEvent{Key: key, Change: "added", Targets: targets, Caster: conv.OrZero(first.SourceID), Rounds: rounds, Effects: ids, OwnerOnly: first.Audience != audienceAll},
	})
}

// effectHiddenFrom says the players do not read a casting's lines: the master hides it,
// it is for its targets' players alone and one of them is not a player's character, or a
// target is hidden from them.
func (s *Service) effectHiddenFrom(st playdb.CombatantState, targets []playdb.Combatant) bool {
	if !st.PlayerVisible {
		return true
	}
	for _, t := range targets {
		if t.Hidden || (st.Audience == "owner" && !inParty(t)) {
			return true
		}
	}
	return false
}

// endConcentrationEffects ends the effects a caster's concentration holds (all of its
// castings): the caster stopped concentrating.
func (s *Service) endConcentrationEffects(ctx context.Context, c *combatTx, caster playdb.Combatant, reason string) error {
	if err := s.endZonesOf(ctx, c, caster, zoneEndConcentration); err != nil { // the areas it keeps on the map go with it
		return err
	}
	rows, err := c.q.ListLastingEffects(ctx, c.enc.ID)
	if err != nil {
		return fmt.Errorf("list the effects: %w", err)
	}
	held := slices.DeleteFunc(rows, func(st playdb.CombatantState) bool { return !st.Concentration || conv.OrZero(st.SourceID) != caster.ID })
	if len(held) == 0 {
		return nil
	}
	cs, err := listCombatants(ctx, c)
	if err != nil {
		return err
	}
	return s.endEffectRows(ctx, c, cs, held, reason)
}

// errEffectNotFound is the not_found of an effect that is not in the combat: the same for
// one that never was (RN-10).
func errEffectNotFound() error {
	return connect.NewError(connect.CodeNotFound, errors.New("effect not found"))
}

// windowReasonOf is how a window closes when its effect ended for the reason.
func windowReasonOf(reason string) reaction.Reason {
	if reason == endConcentration || reason == endIncapacitated {
		return reaction.ReasonCasterLostConcentration
	}
	return reaction.ReasonEffectEnded
}

// abilitiesOfKind are the abilities the effects on a combatant give through the modifiers of the kind.
func abilitiesOfKind(states map[string][]playdb.CombatantState, id, kind string) []string {
	var out []string
	for _, st := range effectsOn(states, id) {
		for _, m := range effectModifiers(st) {
			if m.Kind == kind {
				out = append(out, m.Abilities...)
			}
		}
	}
	return out
}

// effectSaveAdvantage are the abilities the effects on a combatant give advantage on the saving
// throws of (Velocidade: Destreza).
func effectSaveAdvantage(states map[string][]playdb.CombatantState, id string) []string {
	return abilitiesOfKind(states, id, rules.ModifierSaveAdvantage)
}

// effectAttackAdvantage is the key of the first effect on a combatant that gives its attack rolls
// advantage (a table spell's), "" for none.
func effectAttackAdvantage(states map[string][]playdb.CombatantState, id string) string {
	for _, st := range effectsOn(states, id) {
		if st.SpentAt == nil && combat.HasAttackAdvantage(effectModifiers(st)) {
			return conv.OrZero(st.SourceKey)
		}
	}
	return ""
}

// effectAttackedAdvantage is the key of the unspent effect that gives the attacks against a combatant advantage.
func effectAttackedAdvantage(states map[string][]playdb.CombatantState, id string) string {
	for _, st := range effectsOn(states, id) {
		if st.SpentAt == nil && combat.HasAttackedAdvantage(effectModifiers(st)) {
			return conv.OrZero(st.SourceKey)
		}
	}
	return ""
}

// effectAttackDisadvantage is the key of the effect on a combatant that gives its attack rolls
// disadvantage (Zombaria Viciosa), "" for none. A spent one gives it no more: the attack roll it was
// for was made (spendAttackEffects). spares is the combatant the effect does not cover when it
// spares its source (a goad), "" for none.
func effectAttackDisadvantage(states map[string][]playdb.CombatantState, id string) (key, spares string) {
	for _, st := range effectsOn(states, id) {
		if st.SpentAt != nil {
			continue
		}
		i := slices.IndexFunc(effectModifiers(st), func(m rules.EffectModifier) bool { return m.Kind == rules.ModifierAttackDisadvantage })
		if i < 0 {
			continue
		}
		if effectModifiers(st)[i].ExceptSource {
			spares = conv.OrZero(st.SourceID)
		}
		return conv.OrZero(st.SourceKey), spares
	}
	return "", ""
}

// effectAttackedDisadvantage are the keys of the effects on a combatant that give the attack rolls against it
// disadvantage whatever the attacker's type (Blur).
func effectAttackedDisadvantage(states map[string][]playdb.CombatantState, id string) []string {
	var out []string
	for _, st := range effectsOn(states, id) {
		if slices.ContainsFunc(effectModifiers(st), func(m rules.EffectModifier) bool {
			return m.Kind == rules.ModifierAttackedDisadvantage && len(m.CreatureTypes) == 0
		}) {
			out = append(out, conv.OrZero(st.SourceKey))
		}
	}
	return out
}

// effectWards are the wards of the effects on a combatant (Protection from Evil and Good).
func effectWards(states map[string][]playdb.CombatantState, id string) []combat.Ward {
	var out []combat.Ward
	for _, st := range effectsOn(states, id) {
		out = append(out, combat.WardsOf(conv.OrZero(st.SourceKey), effectModifiers(st))...)
	}
	return out
}

// effectCheckAdvantage are the abilities the effects on a combatant give advantage on the ability
// checks of (Aprimorar Habilidade).
func effectCheckAdvantage(states map[string][]playdb.CombatantState, id string) []string {
	return abilitiesOfKind(states, id, rules.ModifierCheckAdvantage)
}

// ex0 says the level of exhaustion takes the speed to 0 (SRD 5.1, Conditions: level 5).
func ex0(level int) bool { return combat.ExhaustionAt(level).SpeedZero }

// effectModsOf are the modifiers of every effect on a combatant.
func effectModsOf(states map[string][]playdb.CombatantState, id string) []rules.EffectModifier {
	var out []rules.EffectModifier
	for _, st := range effectsOn(states, id) {
		out = append(out, effectModifiers(st)...)
	}
	return out
}
