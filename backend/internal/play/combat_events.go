package play

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/play/beside"
	"github.com/PuraFome/meuRPG/backend/internal/play/command"
	"github.com/PuraFome/meuRPG/backend/internal/play/contestrule"
	"github.com/PuraFome/meuRPG/backend/internal/play/copies"
	"github.com/PuraFome/meuRPG/backend/internal/play/damagesteps"
	"github.com/PuraFome/meuRPG/backend/internal/play/featurestate"
	"github.com/PuraFome/meuRPG/backend/internal/play/floors"
	"github.com/PuraFome/meuRPG/backend/internal/play/landing"
	"github.com/PuraFome/meuRPG/backend/internal/play/latejoin"
	"github.com/PuraFome/meuRPG/backend/internal/play/live"
	"github.com/PuraFome/meuRPG/backend/internal/play/mirror"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/seconddmg"
	"github.com/PuraFome/meuRPG/backend/internal/play/wall"
	"github.com/PuraFome/meuRPG/backend/internal/play/zonedef"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// The payload of the events the actions of a turn write (docs/data/README.md,
// session_events): IDs and numbers only, never a name or a free text
// (docs/privacy.md), at most 4 KiB. The combat log (combat_log.go) is
// built from these events, and the undo (combat_undo.go) puts back what they
// say was before, so they carry both.

// The values of a pending damage's status (pending_damages_status_valid).
const (
	pendingAwaitingReaction = "awaiting_reaction"
	pendingAwaitingRoll     = "awaiting_roll"
	pendingAwaitingGroupSum = "awaiting_group_sum"
	pendingRolled           = "rolled"
	pendingApplied          = "applied"
	pendingDiscarded        = "discarded"
)

// The outcomes of an attack roll, as stored in an event.
const (
	outcomeHit  = "hit"
	outcomeCrit = "critical"
	outcomeMiss = "miss"
)

// hpState is the hit points of a combatant at one moment: the numbers an
// undo puts back.
type hpState struct {
	HP       int32 `json:"hp"`
	Temp     int32 `json:"temp,omitempty"`
	Defeated bool  `json:"defeated,omitempty"`
	// Shape is the Wild Shape form the druid was in at that moment (nil: its own
	// shape): the beast's pool is a number an undo puts back, like the hit points
	// (MR-037). HP and Temp are the character's own, which wait while the form lasts.
	Shape *shapeState `json:"shape,omitempty"`
}

// shapeState is a druid's beast form and the beast's hit points.
type shapeState struct {
	Beast string `json:"beast"`
	HP    int32  `json:"hp"`
}

// keepAir notes where the combatant is before a change of its form.
func (ev *actionEvent) keepAir(who playdb.Combatant) {
	if ev.AirBefore == nil {
		ev.AirBefore = map[string]bool{}
	}
	ev.AirBefore[who.ID] = who.Airborne
}

// hpStateOf is a player's character's hit points, and its form, in its vitals.
func hpStateOf(v *playv1.CharacterVitals) hpState {
	out := hpState{HP: v.GetHitPointsCurrent(), Temp: v.GetHitPointsTemporary()}
	if w := v.GetWildShape(); w != nil {
		out.Shape = &shapeState{Beast: w.GetBeastKey(), HP: w.GetHitPointsCurrent()}
	}
	return out
}

// slotRef is the spell slot a spell spent: its level, and whether it was a
// pact magic slot. The undo gives it back.
type slotRef struct {
	Level int32 `json:"level"`
	Pact  bool  `json:"pact,omitempty"`
	// Resource is the resource of an innate spell's uses a day when the cast spent one of them and no slot.
	Resource string `json:"resource,omitempty"`
}

// deathState is a combatant's death save counts and whether its turn's save was
// rolled, and whether it was out of the fight (a confirmed death): what an undo
// puts back.
type deathState struct {
	Successes int32 `json:"successes,omitempty"`
	Failures  int32 `json:"failures,omitempty"`
	Rolled    bool  `json:"rolled,omitempty"`
	Dead      bool  `json:"dead,omitempty"`
}

func deathOf(c playdb.Combatant) *deathState {
	return &deathState{Successes: c.DeathSuccesses, Failures: c.DeathFailures, Rolled: c.DeathSaveRolled, Dead: c.Defeated}
}

// saveRoll is a target's saving throw against a spell, as the cast event keeps it.
type saveRoll struct {
	D20   int32 `json:"d20"`
	Bonus int32 `json:"bonus,omitempty"`
	Total int32 `json:"total"`
	DC    int32 `json:"dc"`
	Saved bool  `json:"saved,omitempty"`
	// countedRoll is the number the d20 counted as when a minimum raised it.
	// D20 is the face as it came up.
	countedRoll
	// The save rolled with advantage or disadvantage: the other d20, which die counts
	// (D20 is the one that does) and the mode; Auto says a stunned, paralyzed,
	// unconscious or petrified target failed a Strength or Dexterity save without rolling.
	D20B     int32  `json:"d20_b,omitempty"`
	Counted  int32  `json:"counted,omitempty"`
	RollMode string `json:"roll_mode,omitempty"`
	Auto     bool   `json:"auto,omitempty"`
	// Sculpted says the caster's Sculpt Spells spared the target: it succeeded with no roll.
	Sculpted bool `json:"sculpted,omitempty"`
	// Extra are the dice effects added to the roll (Bênção, Perdição).
	Extra []effectDie `json:"extra,omitempty"`
	// Lucky is the d20 the app rolled again for a halfling player's character after it showed a 1
	// (lucky.Auto): D20, D20B and Counted are the dice after it. Nil when none was.
	Lucky *luckyReroll `json:"lucky,omitempty"`
	// Unknown says the target is a basic-sheet NPC with no saving throw bonus:
	// the roll is d20 + 0 and the master may overrule it.
	Unknown bool `json:"bonus_unknown,omitempty"`
	// Resisted says the roll failed and the master made it a success with Legendary Resistance (Saved is
	// then true), and ResistedLeft the uses the creature has left; the master reads both, a player reads a
	// save that passed (combat_legendary_hold.go).
	Resisted     bool  `json:"resisted,omitempty"`
	ResistedLeft int32 `json:"resisted_left,omitempty"`
}

// claimBack is an effect row and the modifiers it had before another effect took its temporary hit points over.
type claimBack struct {
	ID   string          `json:"id"`
	Mods json.RawMessage `json:"mods"`
}

// castHit is what a cast did to one target.
type castHit struct {
	Target string `json:"target_id"`
	Darts  int32  `json:"darts,omitempty"`
	// A spell attack: the d20, the bonus, the total and the outcome.
	Outcome  string      `json:"outcome,omitempty"`
	D20      int32       `json:"d20,omitempty"`
	Modifier int32       `json:"modifier,omitempty"`
	Total    int32       `json:"total,omitempty"`
	Extra    []effectDie `json:"extra,omitempty"`
	Physical bool        `json:"physical,omitempty"`
	Save     *saveRoll   `json:"save,omitempty"`
	// countedRoll is the number the spell attack's d20 counted as when a minimum raised it.
	// D20 is the face as it came up.
	countedRoll
	// Pushed is the forced move a failed save made (combat_forced.go): nil when the target
	// stayed where it was.
	Pushed *forcedMove `json:"pushed,omitempty"`
	// BonusSides and BonusFace are the Bardic Inspiration die the player added to the spell
	// attack after the d20 (the total already holds it).
	BonusSides int32 `json:"bonus_sides,omitempty"`
	BonusFace  int32 `json:"bonus_face,omitempty"`
	// Lucky is the spell attack's d20 the halfling's Lucky rolled again after it showed a 1
	// (inspiration_lucky.go): D20, D20B and Counted are the dice after it. Nil when none was.
	Lucky *luckyReroll `json:"lucky,omitempty"`
	// Stroke is the use of Stroke of Luck on the spell attack (held_stroke.go): the miss that became a hit.
	Stroke *strokeUse `json:"stroke,omitempty"`
	// Duplicate is what the spell attack met of its target's Mirror Image, nil when it met none.
	Duplicate *mirror.Roll `json:"duplicate,omitempty"`
	// A spell attack made with advantage or disadvantage: the other d20, which die
	// counts (D20 is the one that does), the mode and the suggestion.
	D20B          int32  `json:"d20_b,omitempty"`
	Counted       int32  `json:"counted,omitempty"`
	RollMode      string `json:"roll_mode,omitempty"`
	SuggestedMode string `json:"suggested_mode,omitempty"`
	ReasonID      string `json:"reason_id,omitempty"`
	// Pending is the pending damage or heal the cast opened for the target.
	Pending string `json:"pending_id,omitempty"`
	// More are the other pending damages the cast opened for the target, one for
	// each further damage type of the spell, in the spell's order.
	More []string `json:"more_pending_ids,omitempty"`
	// The cover the target had against the caster for a spell attack or a Dexterity
	// save (see actionEvent.Cover), and, for a spell attack, the armor class the
	// total was compared with (the master's alone).
	Cover       string `json:"cover,omitempty"`
	CoverSource string `json:"cover_source,omitempty"`
	CoverBonus  int32  `json:"cover_bonus,omitempty"`
	TargetAC    int32  `json:"target_ac,omitempty"`
	// On a map with the fog of war, a cover the map gave is told to a player only if
	// they knew its squares and saw its creatures: see actionEvent.CoverRestricted.
	// A cast keeps them as a bit of the event's CoverUsers (CoverSeenMask) so that the
	// ids are not repeated for each of ten targets; an older event keeps the list.
	CoverRestricted bool     `json:"cover_restricted,omitempty"`
	CoverSeenBy     []string `json:"cover_seen_by,omitempty"`
	CoverSeenMask   uint64   `json:"cover_seen_mask,omitempty"`
	// HiddenAtCast says the target was a hidden creature when an area spell hit it:
	// the players' view of the cast never lists it, even after it is revealed, and
	// the master's marks it.
	HiddenAtCast bool `json:"hidden_at_cast,omitempty"`
	// waits: a failed save of this target waits quietly (combat_quiet_save.go). byHit: the hit puts the effect. Not stored.
	waits, byHit bool
	// Fogged says the target is an NPC that a map with the fog of war made visible to some
	// players only, and SeenMask (bits of the event's CoverUsers) says to which, as they stood
	// when the spell hit: the players' line lists the target only to them.
	fogSeen

	// A spell that lasts (RN-22): whether its effect took hold of the target
	// (lastingApplied) or the spell did nothing to it (lastingNoEffect), and why, which
	// the master reads and, with NoEffectOwn, the target's own player.
	Lasting     string `json:"lasting,omitempty"`
	NoEffectWhy string `json:"no_effect_why,omitempty"`
	// NoEffectOwn says the target's own player reads NoEffectWhy too (Fey Ancestry).
	NoEffectOwn bool `json:"no_effect_own,omitempty"`

	// A spell that reads hit points (combat_spells_hp.go): whether it reached the
	// target (the fx* values below), why not, the target's hit points when it did,
	// its place in the pool's order and what was left of the pool after it, and the
	// hit points regained by a heal.
	Fx       string `json:"fx,omitempty"`
	FxReason string `json:"fx_reason,omitempty"`
	HPBefore int32  `json:"hp_before,omitempty"`
	Order    int32  `json:"order,omitempty"`
	Left     int32  `json:"left,omitempty"`
	Healed   *int32 `json:"healed,omitempty"`
	// Gain is what Aid gave the target (the gain* values): its maximum, or, for a
	// target that was at 0 hit points, the current hit points that woke it up.
	Gain string `json:"gain,omitempty"`
	// HPAfter and MaxAfter are the target's hit points and maximum after Aid, and
	// BonusBefore the bonus it had before (an undo puts it back).
	HPAfter     *int32 `json:"hp_after,omitempty"`
	MaxAfter    *int32 `json:"max_after,omitempty"`
	BonusBefore *int32 `json:"bonus_before,omitempty"`
	// What an undo puts back: the hit points and death saves when the spell
	// changed them (a heal, a death, Estabilizar), the conditions when it
	// changed them.
	Restore *hpState `json:"restore,omitempty"`
	// Claims are the effect rows of the target whose temp_hp claim the cast took over: the undo writes
	// their modifiers back.
	Claims []claimBack `json:"claims,omitempty"`
	// MaxBefore is the maximum hit points an NPC had before a spell raised them
	// (Ajuda), for the undo.
	MaxBefore   *int32      `json:"max_before,omitempty"`
	DeathBefore *deathState `json:"death_before,omitempty"`
	CondSet     bool        `json:"cond_set,omitempty"`
	CondBefore  []string    `json:"cond_before,omitempty"`
	// Revivify (revivify.go): the character that lives again (empty for an NPC), the hit
	// points it came back with and the round it died in.
	Revived      string `json:"revived_character_id,omitempty"`
	RevivedAfter int32  `json:"revived_hp,omitempty"`
	DeathRound   *int32 `json:"death_round,omitempty"`
}

// fogSeen is the record of who saw an NPC a line names (a hit of a spell, a target of an effect, a save or a heal of
// Channel Divinity) when the line was written on a map with the fog of war: Fogged says the NPC was in the fog, and
// SeenMask, bits of the event's CoverUsers, says to which players it was in sight. combatTx.markSeen sets the bits;
// combatTx.markNPC (the entries of a Channel Divinity action and the targets of an effect) and the stamp of a placed cast
// (its hits) set Fogged. unseenBy reads it.
type fogSeen struct {
	Fogged   bool   `json:"fogged,omitempty"`
	SeenMask uint64 `json:"seen_mask,omitempty"`
}

// unseenBy says the target was an NPC in the fog that this player did not see when the line was written.
func (s fogSeen) unseenBy(users []string, userID string) bool {
	if !s.Fogged {
		return false
	}
	j := slices.Index(users, userID)
	return j < 0 || s.SeenMask&(1<<j) == 0
}

// What a spell that reads hit points did to a target, as a cast event stores it.
const (
	fxAffected   = "affected"
	fxUnaffected = "unaffected"
)

// damageHit is what a damage roll did to one pending damage of a cast: the
// amount that landed (half for a target that saved), and the numbers an undo
// puts back.
type damageHit struct {
	Pending     string      `json:"pending_id"`
	Target      string      `json:"target_id"`
	Amount      int32       `json:"amount"`
	Shown       int32       `json:"shown,omitempty"` // the damage a player who is not the target's reads
	Half        bool        `json:"half,omitempty"`
	Applied     bool        `json:"applied,omitempty"`
	Before      *hpState    `json:"before,omitempty"`
	After       *hpState    `json:"after,omitempty"`
	DeathBefore *deathState `json:"death_before,omitempty"`
	// ConcentrationDC is the save DC a damage that landed threatens a
	// concentration with (RN-22), 0 when it does not.
	ConcentrationDC int32 `json:"concentration_dc,omitempty"`
}

// actionEvent is the payload of every event of this slice, and of the 6.3
// move: one shape, each kind fills what it needs. Reading an event back
// (the log, the undo) decodes the same struct, so a field absent from the
// payload is its zero value.
type actionEvent struct {
	// Beside is who the event put beside whom or took away, in a combat without a map (combat_beside.go).
	Beside *beside.Fact `json:"beside,omitempty"`
	// Distance is how far the target was taken to be, in a combat without a map (distance.Aim.Key).
	Distance string `json:"distance,omitempty"`
	// Round is the combat's round when it happened.
	Round int32 `json:"round,omitempty"`
	// Duplicate is what a weapon attack met of its target's Mirror Image, nil when it met none.
	Duplicate *mirror.Roll `json:"duplicate,omitempty"`
	// Secret says a hidden combatant was in it when it happened: the players
	// never get its line of the log, even after the master reveals the
	// combatant (RN-10, RN-20).
	Secret bool   `json:"secret,omitempty"`
	Aimed  string `json:"aimed_id,omitempty"` // the creature a Help with an attack is against
	// AttackerHidden says the master had hidden the attacker of the blow a reaction
	// answered: the line is the reactor's player's and the master's alone, even after a
	// reveal, or it would tell the others a hidden NPC attacked (RN-10).
	AttackerHidden bool `json:"attacker_hidden,omitempty"`
	// Fogged says the event happened on a map with the fog of war on, with an NPC
	// in it, and SeenBy lists the players (user IDs) who saw every NPC in it when it
	// happened: the log gives the line to them and to nobody else, and never works it
	// out again from what is seen later (MR-036, combat_fog_stamp.go). An event without
	// Fogged follows the older rule alone.
	Fogged bool     `json:"fogged,omitempty"`
	SeenBy []string `json:"seen_by,omitempty"`
	// Actor is who did it (attacker, mover, the one that took the action or
	// whose hit points changed), Target who it was done to.
	Actor  string `json:"combatant_id,omitempty"`
	Target string `json:"target_id,omitempty"`
	// Joined says Actor came into the running fight (#1625): the line of the log. Kept is what is kept of that fight.
	Joined bool `json:"joined,omitempty"`
	latejoin.Kept
	// NowHidden is the new state of the combatant a combatant_hidden_set event is about,
	// and says that the one a combatant_removed event names was hidden.
	NowHidden bool `json:"hidden,omitempty"`
	// Pending is the pending damage the attack opened and its damage follows.
	Pending string `json:"pending_id,omitempty"`
	// NoDamage says the hit has nothing to roll (emptyHit): Pending is the row the reactions to the hit hang on, never one to roll, and
	// the attack's line says nothing of a damage (combat_attack_empty.go).
	NoDamage bool `json:"no_damage,omitempty"`
	// DrainOf is the pending damage a drain spell's heal came from.
	// The undo of that damage takes the heal back with it.
	DrainOf string `json:"drain_of,omitempty"`
	// Key is the attack or the action.
	Key string `json:"key,omitempty"`
	// Order is what an act of a commanded creature found of its order (#874): the undo puts it back.
	Order *command.Told `json:"order,omitempty"`

	// The attack roll: the d20, the bonus, the total and the outcome.
	D20      int32  `json:"d20,omitempty"`
	Modifier int32  `json:"modifier,omitempty"`
	Total    int32  `json:"total,omitempty"`
	Physical bool   `json:"physical,omitempty"`
	Outcome  string `json:"outcome,omitempty"`
	// CriticalMax says the table's critical rule was "máximo mais uma rolagem" when
	// the attack was rolled (RN-24): the answer of a retry says the same.
	CriticalMaxRule bool `json:"critical_max_rule,omitempty"`
	// Lucky is the d20 the halfling's Lucky rolled again after it showed a 1 (combat_lucky.go):
	// D20, D20B and Counted are the dice after it, and this keeps the 1 it replaced and where,
	// so the log says "Sortudo: 1 → 14". Nil when there was no Lucky question or the 1 was kept.
	Lucky *luckyReroll `json:"lucky,omitempty"`
	// Indomitable is the saving throw the fighter rolled again (held_indomitable.go): D20 and the dice after it are
	// the new roll, and this keeps the d20 it replaced, so the log says "Indomitável: 4 → 15". One use of the
	// feature was spent; the undo of a death save gives it back. Nil when the save was not rerolled.
	Indomitable *indomitableUse `json:"indomitable,omitempty"`
	// Stroke is the use of Stroke of Luck on the roll (held_stroke.go): an attack's miss that became a hit, or a check's d20
	// that counted as 20 (D20 and the dice after it hold the 20 then, and this keeps the d20 it replaced). One use of
	// the feature was spent; the undo of an attack gives it back. Nil when the roll was not changed.
	Stroke *strokeUse `json:"stroke,omitempty"`
	// Favor says the roll was made with the roller's Inspiration (favor_spend.go): the undo of the roll gives it back, and the
	// log says so to the master and the roller's player. The spend is part of this event, never an event of its own.
	Favor bool `json:"favor,omitempty"`
	// FavorPrompt is the id of the refund prompt the spend opened (favorUse.Prompt), empty when it opened none. The undo of the roll reads it
	// from here and closes that prompt and no other: a key finds none reliably (the key the event is written under is not the spend's, since a
	// window's replay writes none and the answer to a question writes its own, and two spends of one character can share a key).
	FavorPrompt string `json:"favor_prompt,omitempty"`
	// FavorLost says why the Inspiration the roller asked for was not spent (a favorLost* value): the replay of a roll a reaction window held
	// found it gone or adding nothing, and the roll was made without it. The log says so to the master and the roller's player.
	FavorLost string `json:"favor_lost,omitempty"`
	// D20Reroll is the uses the d20 rolled again by a reroll rule spent on a weapon attack, a cast's spell attack or a
	// saving throw (held_reroll.go); the undo of an attack or a cast gives them back. Nil when none were spent.
	D20Reroll *damageRerollUse `json:"d20_reroll,omitempty"`
	// PowerAttack is the trade of attack roll for damage the attack made (combat_attack_power.go): the roll's Modifier
	// already holds its penalty, so a resend finds the same and the undo needs nothing more. Nil for an attack with no trade.
	PowerAttack *powerAttackEvent `json:"power_attack,omitempty"`
	// TargetAC is the armor class the total was compared with: only the
	// master's answer carries it (RN-20), and a retry reads it back from here.
	TargetAC int32 `json:"target_ac,omitempty"`

	// countedRoll says the d20 of an attack or a save counted as another number than it came up (a table's roll_minimum).
	// D20 and the faces stay as they came up.
	// Total uses the number it counted as.
	countedRoll

	// Floor and FloorBy are the lowest number each d20 of an ability check counted as, and the content key of the feature
	// that gave it (a table's roll_minimum, Reliable Talent on a skill the character is proficient in).
	// Both are empty for a check with no floor.
	Floor   int32  `json:"floor,omitempty"`
	FloorBy string `json:"floor_by,omitempty"`
	// ReliableTalent is what an event stored before Floor said of a check made with Reliable Talent: each d20 of 9 or
	// lower counted as 10. It is read, never written.
	ReliableTalent bool `json:"reliable_talent,omitempty"`

	// The damage roll: the dice, their faces, the total and the type. Applied
	// says an NPC took it at once.
	// DiceCount counts every die rolled, ExtraDice among them: the last ExtraDice
	// faces are the ones a feature added to a critical hit (Brutal Critical).
	DiceCount int32 `json:"dice_count,omitempty"`
	ExtraDice int32 `json:"extra_dice,omitempty"`
	// SavageDice is how many of the ExtraDice are the half-orc's Savage Attacks (0 or
	// 1); the rest are Brutal Critical's.
	SavageDice int32   `json:"savage_dice,omitempty"`
	DiceSides  int32   `json:"dice_sides,omitempty"`
	Faces      []int32 `json:"faces,omitempty"`
	Amount     int32   `json:"amount,omitempty"`
	DamageType string  `json:"damage_type,omitempty"`
	Critical   bool    `json:"critical,omitempty"`
	Applied    bool    `json:"applied,omitempty"`
	// CriticalMax is what a critical hit added to the damage without rolling (the
	// dice's maximum, under the table's rule "máximo mais uma rolagem"): part of
	// Modifier, kept apart so the log can say where it came from.
	CriticalMax int32 `json:"critical_max,omitempty"`

	// FallCuts are the fall damages a monk's Slow Fall took points off, with their
	// amounts before: an undo puts them back. Amount is how many points it took off.
	FallCuts []fallCut `json:"fall_cuts,omitempty"`
	// Channel is what a Channel Divinity action did: the hit points Preserve Life gave each creature, or the saving
	// throw of each undead against Turn Undead (combat_channel.go).
	Channel *channelEvent `json:"channel,omitempty"`
	// Relentless says the half-orc's Relentless Endurance turned the damage that would
	// have dropped the target to 0 into 1 hit point, and spent the use: an undo gives
	// it back.
	Relentless bool `json:"relentless,omitempty"`

	// Before and After are the target's hit points around a damage or the
	// master's hand.
	Before *hpState `json:"before,omitempty"`
	After  *hpState `json:"after,omitempty"`
	// Holds is the hit points each combatant had when the action ended, for those whose hit points it
	// changed (combatant ID to state): an undo checks them before it writes the "before" back
	// (combat_undo_holds.go). HPKept says the event kept them, so that its undo writes the hit points of
	// those it holds and no other. Events without holds are not checked.
	Holds  map[string]hpState `json:"holds,omitempty"`
	HPKept bool               `json:"hp_kept,omitempty"`

	// EffectEnd is the effect a combat_effect_ended event is about.
	EffectEnd *effectEnd `json:"effect_end,omitempty"`

	// A spell cast (spell_cast) and a reaction: the cast, the slot spent, what it
	// did to each target and the concentration it set or ended; a feature action:
	// the resource a use of which was spent. For a damage roll of a cast, Settled
	// is every pending damage the one roll settled.
	CastID string `json:"cast_id,omitempty"`
	// DieCast is the casting a cantrip's die belongs to: its beams share it.
	DieCast string   `json:"cast,omitempty"`
	Slot    *slotRef `json:"slot,omitempty"`
	// Weapon is the name of the weapon the spell was cast on (Magic Weapon), for the line of the cast's result.
	Weapon string `json:"weapon,omitempty"`
	// CastLevel is the level a cast with no slot was made at when it is not the spell's own: the cast level of the
	// grant it went through. The undo gives back no slot for it; the replay of the cast reads the spell at it.
	CastLevel int32 `json:"cast_level,omitempty"`
	// SlotCounted says an NPC's cast counted Slot on the combatant, so its undo gives it
	// back; an NPC's cast without it spent nothing and gives nothing back.
	SlotCounted bool `json:"slot_counted,omitempty"`
	// GrantUse is the resource a cast through a limited granted_spell effect spent a use of, for the undo.
	GrantUse string `json:"grant_use,omitempty"`
	// GrantCost is the uses the cast spent when more than one (an absent cost is one).
	GrantCost  int32       `json:"grant_cost,omitempty"`
	Resource   string      `json:"resource,omitempty"`
	Hits       []castHit   `json:"hits,omitempty"`
	CoverUsers []string    `json:"cover_users,omitempty"` // the players the hits' CoverSeenMask counts, bit by bit
	Settled    []damageHit `json:"settled,omitempty"`
	// Second is the second creature of a weapon cantrip's damage roll; its hit is among Settled.
	Second *seconddmg.Roll `json:"second,omitempty"`
	// TempBeforeSecond are the temporary hit points the hit took off the second creature before its damage landed
	// (an effect the hit ended): the undo gives them back after that damage's "before".
	TempBeforeSecond []tempCleared `json:"temp_before_second,omitempty"`
	// Rolls is what the answer to a kept save landed with a roll its cast had already made, one for each pending damage, each
	// as a damage roll writes it (its dice, and Settled): the log reads them on the cast's line, and an undo takes them back.
	Rolls []actionEvent `json:"rolls,omitempty"`
	// Placed says the server worked out who an area spell hit, from the point or the
	// direction the caster chose (AreaCol and AreaRow, Dx and Dy): the line of the
	// cast is the players', with the hits on the hidden left out, instead of being
	// the master's alone because a hidden creature is in it. The answer of a retry
	// draws the area again from them.
	Placed  bool  `json:"placed,omitempty"`
	Listed  bool  `json:"listed,omitempty"` // a combat without a map: the zone keeps who is inside
	AreaCol int32 `json:"area_col,omitempty"`
	AreaRow int32 `json:"area_row,omitempty"`
	Dx      int32 `json:"dx,omitempty"`
	Dy      int32 `json:"dy,omitempty"`
	// Wall is the wall a Wall of Fire cast laid, for the same redrawing.
	Wall *wall.Spec `json:"wall,omitempty"`
	// RevealedHits says the cast made appear the hidden creatures its hits name
	// (HiddenAtCast), without listing them again: a cast of forty hits would carry their ids
	// twice and pass the table's 16 KiB. Revealed is the list of an answer to the master's
	// question (ResolveHiddenReveal), which has no hits, and of an event written before
	// RevealedHits. PendingReveal is the question the cast opened for the master. They are
	// what an undo of the cast puts back (revealedIDs).
	RevealedHits bool `json:"revealed_hits,omitempty"`
	// revealChoice is the cast's choice on the hidden creatures it hits, for a zone's catch; it is not stored.
	revealChoice  *bool
	Revealed      []string `json:"revealed,omitempty"`
	PendingReveal string   `json:"pending_reveal,omitempty"`
	// RevealLines are the IDs of the "revealed" lines (combatant_hidden_set) the cast
	// wrote for the creatures of Revealed, before its own event: its undo, which hides
	// them again, takes the lines back with it (UndoneAlso), so that the master's log
	// keeps no line for a creature hidden again and the lines do not stop the undo chain.
	RevealLines []string `json:"reveal_lines,omitempty"`
	// ByArea says a combatant_hidden_set event revealed the creature because of an
	// area spell (the table's rule, the master's choice or his answer): the players
	// get its line, "foi revelado".
	ByArea      bool `json:"by_area,omitempty"`
	Heal        bool `json:"heal,omitempty"`
	Concentrate bool `json:"concentrate,omitempty"`
	// PointsSpent is how many uses of Resource a feature action of the table's content or a Wild Shape start spent (0: one for an event without it), TempTried says the
	// action gave temporary hit points and TempGained how many the target kept of them (they do not stack): an undo
	// gives the uses back and puts the target's hit points as Before has them.
	PointsSpent int32 `json:"points_spent,omitempty"`
	TempTried   bool  `json:"temp_tried,omitempty"`
	TempGained  int32 `json:"temp_gained,omitempty"`
	// Hook is the on_event hook of the character that ran in this event (a failed death save, dropping to 0 hit
	// points): what it gave and what it spent, which an undo gives back.
	Hook *hookEvent `json:"hook,omitempty"`
	// ConcBefore is the spell the caster concentrated on before (empty: none),
	// and ConcEnded the one the cast stopped (the same, when it replaced it).
	ConcBefore string `json:"conc_before,omitempty"`
	ConcEnded  string `json:"conc_ended,omitempty"`
	// MarksBefore are the Hunter's Marks a cast took off (a new Hunter's Mark on another
	// target moves the caster's mark): the undo of the cast, which takes the new mark off,
	// puts these back.
	MarksBefore []markState `json:"marks_before,omitempty"`
	// A spell that reads hit points: its kind (rules.SpellKind*), the condition it
	// gives, the limit of a threshold and the pool roll, which uses DiceCount,
	// DiceSides, Faces, Total and Physical above.
	FxKind      string `json:"fx_kind,omitempty"`
	FxCondition string `json:"fx_condition,omitempty"`
	// Material says the caster confirmed the diamonds of Revivify, which the spell consumes.
	Material bool  `json:"material,omitempty"`
	FxLimit  int32 `json:"fx_limit,omitempty"`
	// Escudo: the +5 the target had before, the reaction and what it did.
	ACBonusBefore int32 `json:"ac_bonus_before,omitempty"`
	Stopped       bool  `json:"stopped,omitempty"`
	// AlsoStopped are the other hits on the same target that the Escudo's armor
	// class stopped too, with the status each one had.
	AlsoStopped []stoppedHit `json:"also_stopped,omitempty"`
	// Extra Attack and the opportunity attack.
	AttacksBefore int32 `json:"attacks_before,omitempty"`
	AsReaction    bool  `json:"as_reaction,omitempty"`
	// Gave is what a familiar's attack took from its warlock (Pact of the Chain).
	Gave *command.Given `json:"gave,omitempty"`
	// AsBonus says the attack was a bonus action attack (Two-Weapon Fighting,
	// Martial Arts, Flurry of Blows). AttackKeyBefore and FlurryBefore are the
	// attack of the action and the Flurry strikes left before the event.
	AsBonus         bool   `json:"as_bonus,omitempty"`
	AttackKeyBefore string `json:"attack_key_before,omitempty"`
	FlurryBefore    int32  `json:"flurry_before,omitempty"`
	// MeleeHit says the attack's hit marked the attacker's turn with a melee weapon hit
	// (markMeleeHit, combat_maneuvers.go), and MeleeHitBefore is the mark it replaced
	// (empty: none). The undo of the attack puts that one back, not none: a second hit of
	// the turn taken back leaves the first one's mark, and the grapple maneuver with it.
	MeleeHit       bool   `json:"melee_hit,omitempty"`
	MeleeHitBefore string `json:"melee_hit_before,omitempty"`

	// A death save, or damage at 0 hit points: the counts before and after,
	// the outcome and the failures the damage caused.
	Death         *deathState `json:"death,omitempty"`
	DeathBefore   *deathState `json:"death_before,omitempty"`
	DeathOutcome  string      `json:"death_outcome,omitempty"`
	FailuresAdded int32       `json:"failures_added,omitempty"`
	// DeathHidden says the table hid the death saves when this event was written
	// (RN-24): the owner and the master read its rolls and failures, nobody else, and
	// a later change of the rule never rewrites it, as the fog's SeenBy does not.
	DeathHidden bool `json:"death_hidden,omitempty"`
	// The master applied another amount than the rolled one (Rolled), and the
	// damage threatened a concentration (ConcentrationDC).
	Overridden bool  `json:"overridden,omitempty"`
	Rolled     int32 `json:"rolled,omitempty"`
	// Sent says the master sent a number where a player who is not the target's would work out another: he reads it.
	Sent            bool  `json:"sent,omitempty"`
	ConcentrationDC int32 `json:"concentration_dc,omitempty"`
	// The conditions the master set (Conditions, with CondSet true even when
	// empty) and the ones there were.
	CondSet    bool     `json:"cond_set,omitempty"`
	Conditions []string `json:"conditions,omitempty"`
	CondBefore []string `json:"cond_before,omitempty"`
	// The same two lists as a player who does not own the creature reads them (tellConditions).
	CondTold       []string `json:"cond_told,omitempty"`
	CondToldBefore []string `json:"cond_told_before,omitempty"`

	// An effect that lasts began, changed, ended or asked a saving throw (RN-22).
	Lasting *lastingEvent `json:"lasting,omitempty"`
	// Extra are the dice effects added to the roll (Bênção, Perdição).
	Extra []effectDie `json:"extra,omitempty"`
	// Restore are the effects the action ended: its undo puts them back. EndedLines are
	// the IDs of the "ended" lines (lasting_effect_ended) the action wrote for them,
	// before its own event: its undo takes them back with it (UndoneAlso), so that no
	// log still says the effects ended and the lines do not stop the undo chain.
	Restore    []playdb.CombatantState `json:"restore,omitempty"`
	EndedLines []string                `json:"ended_lines,omitempty"`
	// EndedConcentrations are those the action ended, by incapacitating their casters (loseToIncapacity) or by
	// leaving their casting with nobody (releaseEmptyConcentration): its undo puts them back.
	EndedConcentrations []endedConcentration `json:"ended_concentrations,omitempty"`
	// EndedZones are the areas that ended with a concentration the action ended (endZonesOf): its undo gives them back.
	// Sent to nobody.
	EndedZones []string `json:"ended_zones,omitempty"`
	// Fell are the combatants the action's falls put Prone on: its undo takes it off, and its log line names those the
	// reader may read (fellRead).
	Fell []string `json:"fell,omitempty"`
	// Relabeled are the copies the action showed for the first time or gave another number, by their ids and
	// numbers: its undo gives them back. Sent to nobody.
	Relabeled []copies.Record `json:"relabeled,omitempty"`
	// FollowUps are the effects the ended ones left behind (Haste's lethargy), and
	// FollowUpLines the IDs of their "added" lines, written before the action's own event:
	// its undo, which puts the ended effects back, takes these away, rows and lines.
	FollowUps []effectRef `json:"follow_ups,omitempty"`
	// TempCleared are the temporary hit points the ended effects took off their targets
	// (Heroism's): the undo gives them back.
	TempCleared   []tempCleared `json:"temp_cleared,omitempty"`
	FollowUpLines []string      `json:"follow_up_lines,omitempty"`
	// MadeHold are the quiet windows the change made hold: the undo makes them quiet again.
	MadeHold []string `json:"made_hold,omitempty"`
	// ExtraUsed says the action spent the extra action of an effect (Velocidade).
	ExtraUsed bool `json:"extra_used,omitempty"`
	// SpendCost is how many of the actor's allowance of legendary actions the event spent (an
	// attack, a move or a text option made as a legendary action), and SpendName the stat block's
	// name of the option, kept on the text option's event alone: the undo gives the cost back, and
	// the master's line names the option. No player-visible payload carries a word that says the
	// spend was legendary (RN-20, RN-29), so the field names say only what was spent.
	SpendCost int32  `json:"spend_cost,omitempty"`
	SpendName string `json:"spend_name,omitempty"`
	// Resisted says the actor's saving throw failed and the master made it a success, and ResistLeft
	// how many uses of the trait the creature had left then. The event keeps the roll that failed and
	// says "succeeded" in everything a player reads; the master's line alone tells the rest. The
	// field names follow the same rule as above.
	Resisted   bool  `json:"resisted,omitempty"`
	ResistLeft int32 `json:"resist_left,omitempty"`
	// LimitKey is the key in the actor's creature_spent that the use of a limited action of its stat block
	// spent one of: the undo gives the use back.
	LimitKey string `json:"limit_key,omitempty"`
	// FiguresBefore is the list of damage figures the actor had before the attack changed it (its undo puts it back),
	// nil when the attack changed none.
	FiguresBefore *[]string `json:"figures_before,omitempty"`
	// RechargeFace is the d6 the server rolled for the Recharge action Key at the start of its creature's
	// turn, Recharged whether it made the action available again, and RechargeName the action's name. The
	// master reads the event alone.
	RechargeFace int32  `json:"recharge_face,omitempty"`
	Recharged    bool   `json:"recharged,omitempty"`
	RechargeName string `json:"recharge_name,omitempty"`

	// What the undo of an action puts back.
	ActionBefore   bool `json:"action_before,omitempty"`
	BonusBefore    bool `json:"bonus_before,omitempty"`
	ReactionBefore bool `json:"reaction_before,omitempty"`
	DashedBefore   bool `json:"dashed_before,omitempty"`
	// SpellCastBefore and BonusSpellBefore are the kinds of spell cast before a
	// cast (the bonus action spell limit).
	SpellCastBefore  bool   `json:"spell_cast_before,omitempty"`
	BonusSpellBefore bool   `json:"bonus_spell_before,omitempty"`
	PrevStatus       string `json:"prev_status,omitempty"`
	// ClosedWindows are the reaction windows the action closed, which its undo opens again (effectsBack): the saving throws
	// of a creature that left the area that asked them; the monk's question about the fall that Slow Fall or Feather Fall
	// closed; and those that waited on the hit the master discarded (its Shield, or the master's check), which close with
	// the discard (settleReactions finds their trigger gone), so that the hit waits for their answer again. A discard
	// written before this keeps none, and its undo lets the hit go on to its roll.
	ClosedWindows []string `json:"closed_windows,omitempty"`
	// ProtectedBy are the shield-bearers whose Protection gave an attack roll disadvantage:
	// the undo of the attack gives their reaction back.
	ProtectedBy []string `json:"protected_by,omitempty"`
	// CutGroup is the group of the reaction hold behind a roll, on the event that ended it: the log joins the Cutting Words lines of
	// that group to this event (combat_cut_pending.go). CutTotal is the total of a check a die came off, or a cut damage as it was
	// rolled, which the event says nowhere else: only the master's Cutting Words line reads it.
	CutGroup string `json:"cut_group,omitempty"`
	CutTotal int32  `json:"cut_total,omitempty"`
	// Parried is the Parry the server used on its own to turn the attack's hit into a miss (combat_parry_auto.go): its
	// line is written before the attack's own event, and the undo of the attack gives the reaction back.
	Parried *parryUsed `json:"parried,omitempty"`
	// Ammo is the kind of ammunition the attack took (a piece, given back when the attack is undone) and AmmoLine the
	// id of the `ammunition_spent` event it wrote before its own: the undo takes the line back with the attack (linesBefore).
	Ammo     string `json:"ammo,omitempty"`
	AmmoLine string `json:"ammo_line,omitempty"`
	// ParryAsk is the mode the master set on a monster (monster_reaction_mode_set): true asks the master for its Parry.
	ParryAsk bool `json:"parry_ask,omitempty"`
	// SunlightOn, SunlightScope and SunlightSquares are the sunlight the master set (sunlight_set): on or off, where
	// it reaches and how many squares are sunlit.
	SunlightOn      bool   `json:"sunlight_on,omitempty"`
	SunlightScope   string `json:"sunlight_scope,omitempty"`
	SunlightSquares int    `json:"sunlight_squares,omitempty"`
	// Readied is the readied action of action_readied, readied_fired and readied_lost (ready.go).
	Readied *readiedEvent `json:"readied,omitempty"`
	// Mode is how the master changed an NPC's hit points ("damage", "heal",
	// "set"), and Delta the change.
	Mode  string `json:"mode,omitempty"`
	Delta int32  `json:"delta,omitempty"`

	// A move: the square, what it cost the combatant and how far it went, in feet
	// (rounded down) and in tenths of a foot, which is the exact number (RN-21;
	// older events have only the feet).
	Col         int32 `json:"col,omitempty"`
	Row         int32 `json:"row,omitempty"`
	CostFt      int32 `json:"cost_ft,omitempty"`
	CostDFt     int32 `json:"cost_dft,omitempty"`
	DistanceFt  int32 `json:"distance_ft,omitempty"`
	DistanceDFt int32 `json:"distance_dft,omitempty"`
	// SpentDFt is the movement a walk, or a spend without a map, really took, in tenths of a foot: the path's
	// cost (which already holds the extra feet of swimming, climbing and crawling) times the factor of a
	// drag, which Dragging names; Crawling says the cost has the crawl in it.
	// Zero when the move spent nothing (the master's free move) or was written before.
	SpentDFt int32 `json:"spent_dft,omitempty"`
	Dragging bool  `json:"dragging,omitempty"`
	Crawling bool  `json:"crawling,omitempty"`
	OnTurn   bool  `json:"on_turn,omitempty"`
	// A jump: its kind ("long", "high"), the height of a high one, and whether a
	// long one landed in difficult terrain (the master's log reminds the
	// Acrobatics check, D3). From is where the combatant stood and what it had
	// walked: the undo puts it back.
	Jump             string     `json:"jump,omitempty"`
	HeightDFt        int32      `json:"height_dft,omitempty"`
	LandingDifficult bool       `json:"landing_difficult,omitempty"`
	JumpRunning      bool       `json:"jump_running,omitempty"`
	From             *moveState `json:"from,omitempty"`
	// Landed says the creature was in the air and landed where it stands, with no distance.
	Landed bool `json:"landed,omitempty"`
	// StoppedEarly says a creature the mover did not see cut the move short.
	StoppedEarly bool `json:"stopped_early,omitempty"`
	// LockedDoor says a locked door stopped the move (RN-26); a replay of the move
	// under the same key says it again.
	LockedDoor bool `json:"locked_door,omitempty"`

	// Opportunity attacks (MR-034, RN-21). MoveID is set on a move that made
	// offers (they share it: the undo of the move deletes them). OfferID is the
	// offer an event is about: opportunity_offered (Actor the mover, Target the
	// reactor, Col and Row the square the mover left the reach at), the
	// opportunity attack (attack_rolled) and its answer without an attack
	// (reaction_declined, Skipped when it was the master's "Seguir sem esperar").
	// ReturnedFrom is where the mover stood when an opportunity attack's damage
	// dropped it to 0 hit points and it went back to the square it left the reach
	// at: the undo puts it there again.
	MoveID string `json:"move_id,omitempty"`
	// FeatureWindows are the FEATURE windows a move opened (feature_window.go): the undo of the move takes the ones nobody answered away.
	FeatureWindows []string   `json:"feature_windows,omitempty"`
	OfferID        string     `json:"offer_id,omitempty"`
	Skipped        bool       `json:"skipped,omitempty"`
	ReturnedFrom   *moveState `json:"returned_from,omitempty"`
	// ReturnBlocked says there was no room on the square to go back to, so the mover stayed.
	ReturnBlocked bool `json:"return_blocked,omitempty"`
	// ByHand says the master made the offer (OfferOpportunity, a combat without a
	// grid): it has no square and its undo is a withdrawal. Withdrawn says the
	// reaction_declined event is the master taking an offer back.
	ByHand    bool `json:"by_hand,omitempty"`
	Withdrawn bool `json:"withdrawn,omitempty"`

	// The Disengage action, which an undo of the action takes back.
	DisengagedBefore bool `json:"disengaged_before,omitempty"`
	// JumpDoubled says the action was Step of the Wind, which doubled the jump
	// distance of the turn; JumpDoubledBefore is whether it already was, for the undo.
	JumpDoubled       bool `json:"jump_doubled,omitempty"`
	JumpDoubledBefore bool `json:"jump_doubled_before,omitempty"`
	SurgedBefore      bool `json:"surged_before,omitempty"`
	// RunBefore is the running start (tenths of a foot) an action, an attack or a
	// spell broke: the undo puts it back.
	RunBefore int32 `json:"run_before,omitempty"`

	// The side an NPC was set to ("party", "enemy") and the one before, and the
	// cover the master marked ("none", "half", "three_quarters", "total") and the
	// one before.
	Side       string `json:"side,omitempty"`
	SideBefore string `json:"side_before,omitempty"`
	// NameSeen is what the master chose about the name of a concentration.
	NameSeen        *bool  `json:"name_seen,omitempty"`
	CoverMark       string `json:"cover_mark,omitempty"`
	CoverMarkBefore string `json:"cover_mark_before,omitempty"`

	// The cover the target had against an attack: its degree ("half",
	// "three_quarters", "total"), where it came from ("map", "mark") and the armor
	// class it added (TargetAC already includes it).
	Cover       string `json:"cover,omitempty"`
	CoverSource string `json:"cover_source,omitempty"`
	CoverBonus  int32  `json:"cover_bonus,omitempty"`
	// On a map with the fog of war, a cover the map gave is the master's and, among
	// the players, the one of CoverSeenBy (user IDs) alone: the others knew neither the
	// squares nor the creatures that made it, and read no cover (combat_fog_cover.go).
	CoverRestricted bool     `json:"cover_restricted,omitempty"`
	CoverSeenBy     []string `json:"cover_seen_by,omitempty"`

	// An undo: the event it took back.
	Undone     string `json:"undone_id,omitempty"`
	UndoneKind string `json:"undone_kind,omitempty"`
	// UndoneAlso are the older events taken back with it: the other parts of a
	// trap's firing that was written as several events, the concentration a damage
	// ended at 0 hit points, and the lines the action wrote before its own event for
	// what its undo puts back (linesBefore).
	UndoneAlso []string `json:"undone_also,omitempty"`

	// The character's creatures (MR-037): the owner's character, the creatures a
	// casting made (Created, with their MonsterKeys) and the ones it dismissed
	// (Dismissed: a concentration the cast replaced or ended, with the initiative
	// their group had, which an undo gives back), where they came from (Source),
	// whether it was a ritual and why a creature was dismissed (Reason). IDs and
	// keys only.
	OwnerCharacter string     `json:"character_id,omitempty"`
	Created        []string   `json:"creature_ids,omitempty"`
	SteedNote      string     `json:"steed_note,omitempty"` // the line a cast with also_steed says about the steed
	MonsterKeys    []string   `json:"monster_keys,omitempty"`
	Dismissed      []string   `json:"dismissed_ids,omitempty"`
	Unseated       []unseat   `json:"unseated,omitempty"` // the riders a dismissal took off their mounts, for the undo to seat again
	Join           *joinUndo  `json:"join,omitempty"`     // the controlled mount a ride put in the rider's initiative or took out of it, for the undo
	SummonRoll     *groupRoll `json:"summon_roll,omitempty"`
	Source         string     `json:"source,omitempty"`
	Ritual         bool       `json:"ritual,omitempty"`
	Reason         string     `json:"reason,omitempty"`

	// Wild Shape and the familiar's eyes (MR-037, MR-036): the beast's key, the damage
	// the beast's fall carried over to the character, the form before a change an
	// undo puts back (ShapeBefore, with ShapeSet true even when it was the
	// character's own shape), the creature the player looks through and "start" or
	// "stop", the conditions the sight gave, and the combat the change was made in
	// (empty outside one). IDs, keys and numbers only.
	Beast       string      `json:"beast,omitempty"`
	Carried     int32       `json:"carried_damage,omitempty"`
	ShapeSet    bool        `json:"shape_set,omitempty"`
	ShapeBefore *shapeState `json:"shape_before,omitempty"`
	// AirBefore says, for each combatant whose form the action changed, whether it was in the air: the undo puts it back.
	AirBefore map[string]bool `json:"air_before,omitempty"`
	// Stay says a started form was the same beast again (a use spent, the clock reset, nothing
	// else changed), with the game time the clock had left, in seconds, for the undo.
	Stay        bool     `json:"stay,omitempty"`
	StayLeft    int32    `json:"stay_left,omitempty"`
	Creature    string   `json:"creature_id,omitempty"`
	Sight       string   `json:"sight,omitempty"`
	SightConds  []string `json:"sight_conditions,omitempty"`
	EncounterID string   `json:"encounter_id,omitempty"`
	// Spent says the change spent the combatant's action or bonus action (the
	// economy fields above are then what an undo puts back).
	Spent bool `json:"spent,omitempty"`
	// A trap that fired (`trap_triggered`, MR-035): what it did and what an undo
	// puts back. A search (`trap_searched`) keeps its roll in the same fields as an
	// attack (D20, Modifier, Total, Physical), Key the skill ("perception" or
	// "investigation") and Found the traps it revealed (point IDs).
	Trap *trapFireEvent `json:"trap,omitempty"`
	// Monsters is what AddMonsters did: the parameters (for a retry to be checked
	// against) and the new combatants (the master's log line).
	Monsters *monstersEvent `json:"monsters,omitempty"`
	// D20B is the second d20 of a Perception search with disadvantage, and of an
	// attack roll made with advantage or disadvantage (D20 is then the die that counts).
	D20B  int32    `json:"d20_b,omitempty"`
	Found []string `json:"found,omitempty"`
	// SaveSources are the circumstances of a death save's mode (RollMode), D20B its other d20.
	SaveSources []sourceRec `json:"save_sources,omitempty"`

	// The mode of a d20 roll (combat_advantage.go, combat_rollmode.go). Counted is the
	// index (0 or 1) of the die that counts among the two, in the order they were
	// rolled; RollMode the mode the roll had and SuggestedMode the server's suggestion
	// ("normal", "advantage" or "disadvantage"; empty is normal). A mode that is not the
	// suggestion keeps its reason apart (ReasonID, a combat_reasons row, or RequestID,
	// the answered request): free text never goes in an event. Requested is the mode a
	// player asked the master for; Canceled says the request was taken back.
	// CriticalOnHit says a hit was a critical hit by the target's condition.
	Counted       int32  `json:"counted,omitempty"`
	RollMode      string `json:"roll_mode,omitempty"`
	SuggestedMode string `json:"suggested_mode,omitempty"`
	Requested     string `json:"requested_mode,omitempty"`
	ReasonID      string `json:"reason_id,omitempty"`
	RequestID     string `json:"request_id,omitempty"`
	Canceled      bool   `json:"canceled,omitempty"`
	CritOnHit     bool   `json:"crit_on_hit,omitempty"`
	ByMaster      bool   `json:"by_master,omitempty"`

	// The damage by parts (combat_parts.go): what each part rolled, the once-per-turn
	// marks of the attacker before the roll (an undo puts them back) and the steps
	// that resistance took the damage through.
	Parts []partRoll `json:"parts,omitempty"`
	// AwaitsSum is the damage type whose sum a removal of a part of a typed group left the damage waiting for
	// (RemoveDamagePart), and PartLabel the name of the part taken out, for the line of the removal. The removal
	// takes the damage roll back as an undo does: Undone and UndoneAlso name the events it took back. On the event of a damage
	// roll it is the damage type whose sum the roll took, when the damage waited for it: the undo of the roll puts the wait back.
	AwaitsSum string `json:"awaits_sum,omitempty"`
	PartLabel string `json:"part_label,omitempty"`
	// PartHidden says the part taken out is one the other players could not read in the roll line: they read "Outra fonte" for it.
	PartHidden bool `json:"part_hidden,omitempty"`
	// PartsBefore is the list of parts the hit offered, which the roll rewrote with the choice
	// made: the undo of the roll puts it back, so the damage is offered as it was.
	PartsBefore json.RawMessage `json:"parts_before,omitempty"`
	// ManeuverSpent are the resources the parts spent, one use each (a table maneuver), and the power attack's resource; an undo gives them back.
	ManeuverSpent []string `json:"maneuver_spent,omitempty"`
	// DamageReroll is the use of a reroll rule the damage roll spent (combat_damage_reroll.go); an undo gives it back.
	DamageReroll *damageRerollUse `json:"damage_reroll,omitempty"`
	// CountedDice are the dice of a damage roll with no parts that a table minimum raised, next to Faces as they came up.
	// A roll with parts keeps them in each part (damage_floor.go).
	CountedDice []countedDie `json:"counted_dice,omitempty"`
	// OnceBefore is what events written before the feature state hold (read by the undo, never written now).
	OnceBefore *onceMarks `json:"once_before,omitempty"`
	// FeatureBefore are the entries of the attacker's feature state before the roll, one for each key it marked (nil: no entry
	// that held); an undo puts them back.
	FeatureBefore map[string]*featurestate.Entry `json:"feature_before,omitempty"`
	Steps         []damagesteps.Group            `json:"steps,omitempty"`
	// Shown is the damage as rolled, before the target's modifiers and with every die the
	// roll made: what a player who is not the target's reads.
	Shown int32 `json:"shown,omitempty"`
	// Ignored are the sources of the steps the master left out when he applied the damage.
	Ignored []string `json:"ignored,omitempty"`

	// A state that began or ended (state_changed; the action that began it): its kind
	// ("rage", "dodging", "reckless", "hunters_mark_target"), whether it began, why it
	// ended, and the state row an action's undo takes away.
	StateKind    string `json:"state_kind,omitempty"`
	StateStarted bool   `json:"state_started,omitempty"`
	StateReason  string `json:"state_reason,omitempty"`
	StateID      string `json:"state_id,omitempty"`
	// StateLines are the lines of the table states an action began or ended by choice,
	// written before its own event: its undo takes them back with it (linesBefore).
	StateLines []string `json:"state_lines,omitempty"`
	// StateName is the Portuguese name of the feature that defines a table state (the "table"
	// kind) whose line this is; Key is the state's key. StatesBefore are the character's
	// states before an action that began or ended one (StatesChanged): an undo puts them back.
	StateName     string     `json:"state_name,omitempty"`
	StatesBefore  []stateRec `json:"states_before,omitempty"`
	StatesChanged bool       `json:"states_changed,omitempty"`
	// Rider is an answered monk rider (hit_rider).
	Rider *riderEvent `json:"rider,omitempty"`
	// Feature is what a use of a feature that declares a use did (UseFeature, features.go), on a feature_used event.
	Feature *featureUseEvent `json:"feature,omitempty"`
	// CreatureAct is the action of a stat block an NPC used (UseCreatureAction): the event is a spell_cast whose key is
	// the action's, so that the log, the undo and the fog read it as they read a cast.
	CreatureAct *creatureActionEvent `json:"creature_action,omitempty"`

	// HidBefore is the hiding an attack or a cast ended, which its undo gives back
	// (combat_hide.go).
	HidBefore []hideSnap `json:"hid_before,omitempty"`
	HelpUsed  []string   `json:"help_used,omitempty"`
	// EffectsSpent are the effects an attack roll used up (Zombaria Viciosa on the attacker, Guiding Bolt on the target),
	// which its undo gives back (lasting_effects_once.go).
	EffectsSpent []string `json:"effects_spent,omitempty"`
	// EffectsAdded are the effects a damage roll put on its target (the conditions of a spell's failed save), and EffectLines
	// the lines it wrote about them and about the save: the undo of the roll takes them away.
	EffectsAdded []string `json:"effects_added,omitempty"`
	EffectLines  []string `json:"effect_lines,omitempty"`
	// Dragged is the creature a grappler dragged along in a move, and where it stood (the
	// move's undo puts it back).
	Dragged     string     `json:"dragged_id,omitempty"`
	DraggedFrom *moveState `json:"dragged_from,omitempty"`
	// Teleport is where a teleport spell put the caster, and where it stood: the undo puts it back.
	Teleport *teleportEvent `json:"teleport,omitempty"`
	landing.Miss
	// MoveUsed is, on the dismount a teleport writes, whether the rider had used its mount or dismount before the cast.
	MoveUsed bool `json:"mount_move_used,omitempty"`
	// Contest is what a contest or a special action says of the event: grapple, shove,
	// escape, Hide, Help, surprise (combat_contests_core.go).
	Contest *contestrule.Event `json:"contest,omitempty"`
	// Res is what a class resource flow did (Lay on Hands, Flexible Casting,
	// Bardic Inspiration): see combat_resources.go.
	Res *resourceEvent `json:"res,omitempty"`
	// TableUses are the resources the options of a cast's table features spent, one use each (the undo
	// gives them back).
	TableUses []string `json:"table_uses,omitempty"`
	// Die is the Bardic Inspiration die a spell attack of the cast used (resBardicUse), kept apart
	// from Res because a Metamagic casting already uses that one: the undo of the cast holds the die
	// again.
	Die *resourceEvent `json:"die,omitempty"`
	// Reaction is what a reaction window did (PM-04), or marks the event that
	// stands for a held action (combat_reaction_hold.go).
	Reaction *reactionEvent `json:"reaction,omitempty"`
	// ZoneMove is what the undo of a move of an area by hand puts back. An area that moved by itself has none, and is not
	// undone by itself. ByZoneMove marks the lines the catches of a move by hand left: they go with it.
	ZoneMove   *zoneMoveUndo `json:"zone_move,omitempty"`
	ByZoneMove bool          `json:"by_zone_move,omitempty"`
	// ZoneMembers is what the master's edit of who is in an area did: its line and its answer.
	ZoneMembers *zonedef.Edit `json:"zone_members,omitempty"`
	// RulesPassed are the rules the master went past in this action, and RuleBreaker the combatant that broke them (#1257).
	RulesPassed []playv1.MasterRule `json:"rules_passed,omitempty"`
	// RulesCoverRestricted says the total cover of RulesPassed is read only by who knows it: RulesCoverSeenBy (user IDs).
	RulesCoverRestricted bool     `json:"rules_cover_restricted,omitempty"`
	RulesCoverSeenBy     []string `json:"rules_cover_seen_by,omitempty"`
	RuleBreaker          string   `json:"rule_breaker_id,omitempty"`
	// OwnBefore is own_conditions as the action found it, for the combatants it changed: its undo puts it back.
	OwnBefore map[string][]string `json:"own_before,omitempty"`
	// EndedHolds are the grapples the action ended, as their rows were: its undo puts them back (#1476).
	EndedHolds []playdb.CombatHold `json:"ended_holds,omitempty"`
}

// markState is a Hunter's Mark as its row was (combatant_states, of the kind
// hunters_mark_target): the caster that made it, the target it is on and the round and
// time it began, for the undo that puts it back with its ID.
type markState struct {
	ID        string    `json:"id"`
	Source    string    `json:"source"`
	Target    string    `json:"target"`
	Round     int32     `json:"round"`
	CreatedAt time.Time `json:"created_at"`
}

// tempCleared is the temporary hit points an ended effect took off a combatant.
type tempCleared struct {
	Combatant string `json:"combatant"`
	Temp      int32  `json:"temp"`
}

// effectRef is an effect that lasts (a combatant_states row of the kind 'effect') and
// the combatant it is on.
type effectRef struct {
	ID     string `json:"id"`
	Target string `json:"target"`
}

// linesBefore are the lines the action wrote before its own event about what its undo
// puts back: the "ended" lines of the effects it ended, the "added" lines of what those
// left behind, the "revealed" lines of the creatures it revealed and the lines of the
// table states it began or ended. The undo takes them
// back with the action (UndoneAlso), so that no log keeps them and they do not stop the
// undo chain.
func (ev actionEvent) linesBefore() []string {
	lines := slices.Concat(ev.EndedLines, ev.FollowUpLines, ev.RevealLines, ev.StateLines, ev.EffectLines)
	if ev.Parried != nil {
		lines = append(lines, ev.Parried.Event) // the Parry's line goes with the attack it turned into a miss
	}
	if ev.AmmoLine != "" {
		lines = append(lines, ev.AmmoLine) // the shot's line goes with the attack that fired it
	}
	if ev.Readied != nil && ev.Readied.Line != "" {
		lines = append(lines, ev.Readied.Line) // the readied action's line goes with the action its use ran
	}
	return lines
}

// revealedIDs are the hidden creatures the event made appear: its list, and the targets of
// its hits that were hidden when the cast was made when RevealedHits says they were revealed.
func (ev actionEvent) revealedIDs() []string {
	ids := slices.Clone(ev.Revealed)
	if !ev.RevealedHits {
		return ids
	}
	for _, h := range ev.Hits {
		if h.HiddenAtCast {
			ids = append(ids, h.Target)
		}
	}
	return ids
}

// readEvent decodes an event's payload. A payload of this module never fails
// to decode; an event that does is skipped by its readers.
func readEvent(payload []byte) (actionEvent, error) {
	var ev actionEvent
	if err := json.Unmarshal(payload, &ev); err != nil {
		return actionEvent{}, fmt.Errorf("read an event payload: %w", err)
	}
	return ev, nil
}

// secretOf says whether a hidden combatant is one of the combatants.
func secretOf(cs ...playdb.Combatant) bool {
	return slices.ContainsFunc(cs, func(c playdb.Combatant) bool { return c.Hidden })
}

// touchesHidden says whether the attacker or the target of any of the
// pending damages is hidden now.
func touchesHidden(cs []playdb.Combatant, pending []playdb.PendingDamage) bool {
	hidden := map[string]bool{}
	for _, c := range cs {
		hidden[c.ID] = c.Hidden
	}
	return slices.ContainsFunc(pending, func(p playdb.PendingDamage) bool { return hidden[conv.OrZero(p.AttackerID)] || hidden[p.TargetID] })
}

// hpOf is a combatant's hit points as the undo stores them.
func hpOf(c playdb.Combatant) hpState {
	return hpState{HP: conv.OrZero(c.HpCurrent), Temp: conv.OrZero(c.HpTemp), Defeated: c.Defeated}
}

// pendingOf returns the damage the combatant's attacks still hold open:
// still to roll, or rolled and waiting for the master.
func (c *combatTx) pendingOf(ctx context.Context, attackerID string) ([]playdb.PendingDamage, error) {
	open, err := c.q.ListOpenPendingDamages(ctx, c.enc.ID)
	if err != nil {
		return nil, fmt.Errorf("list the pending damage: %w", err)
	}
	// A hit with no damage is nothing to pass over: its windows hold the turn.
	return slices.DeleteFunc(open, func(p playdb.PendingDamage) bool { return emptyHit(p) || conv.OrZero(p.AttackerID) != attackerID }), nil
}

// linesSeenBy is who may see at least one of the lines a change wrote, on a map with
// the fog of war: the union of their seen_by. It says scoped false when there is no
// line or one of them is for every player (it has no NPC out of sight in it), and the
// hint then goes to all of them.
func linesSeenBy(lines []actionEvent) (seers []string, scoped bool) {
	if len(lines) == 0 {
		return nil, false
	}
	for _, ev := range lines {
		if !ev.Fogged {
			return nil, false
		}
		for _, u := range ev.SeenBy {
			if !slices.Contains(seers, u) {
				seers = append(seers, u)
			}
		}
	}
	return seers, true
}

// publishLogChanged tells the streams to read the combat log again: the
// master's always, the players' only when the change touches a line they may
// see.
//
// On a map with the fog of war, a line that was stamped with who could see it goes
// only to those players (actionEvent.SeenBy), so a player does not even hear that
// something happened out of their sight.
func (s *Service) publishLogChanged(ctx context.Context, campaignID, encounterID string, players bool) {
	s.publishLogChange(ctx, campaignID, encounterID, players, false)
}

// publishLogChange is publishLogChanged with full: the write rewrote the log (an undo), so the master's app reads all of it again.
// The players' copy never carries full: the master's undo of an action a player could not see (secret, or out of their sight) must
// not tell that player anything that an ordinary change does not. A player's own read (ListCombatLog with since_seq) answers with the
// whole log when an undo they may see happened.
func (s *Service) publishLogChange(ctx context.Context, campaignID, encounterID string, players, full bool) {
	s.sayLogChange(ctx, s.sayOf(ctx), campaignID, encounterID, players, full)
}

// sayLogChange is publishLogChange through say: an after-commit step of Service.tx tells it with the session's number.
func (s *Service) sayLogChange(ctx context.Context, say sayFn, campaignID, encounterID string, players, full bool) {
	say(campaignID, live.Event{Audience: live.Audience{Master: true}, Message: combatLogChangedMessage(encounterID, full)})
	msg := combatLogChangedMessage(encounterID, false)
	if !players {
		return
	}
	if memo := fogMemoOf(ctx); memo != nil {
		if seers, scoped := linesSeenBy(memo.lines); scoped {
			for _, u := range seers {
				say(campaignID, live.Event{Audience: live.Audience{UserID: u}, Message: combatLogChangedMessage(encounterID, false)})
			}
			return
		}
	}
	say(campaignID, live.Event{Audience: live.Audience{Players: true}, Message: msg})
}

// combatLogChangedMessage is the hint that the combat's log changed.
func combatLogChangedMessage(encounterID string, full bool) *playv1.WatchGameSessionResponse {
	return &playv1.WatchGameSessionResponse{Event: &playv1.WatchGameSessionResponse_CombatLogChanged_{
		CombatLogChanged: &playv1.WatchGameSessionResponse_CombatLogChanged{EncounterId: encounterID, Full: full},
	}}
}

// stoppedHit is a pending damage that a later Escudo stopped: its id and the
// status the undo puts back.
type stoppedHit struct {
	Pending    string `json:"pending"`
	PrevStatus string `json:"prev_status"`
}

// jsonUnmarshal decodes a stored JSON column.
func jsonUnmarshal(raw []byte, v any) error {
	if len(raw) == 0 {
		return errors.New("empty")
	}
	return json.Unmarshal(raw, v)
}

// creatureActionEvent is what a creature's action says beyond the cast it is written as: its name, the
// condition a failed save gives (the targets that got it are the hits with CondSet), the stat block's words
// for how long it lasts and its text. The DC and the bonus are the hits' saves, the master's alone.
type creatureActionEvent struct {
	Name string `json:"name"`
	// Reminder: the action rolls nothing; it spent the action and wrote the line.
	Reminder      bool   `json:"reminder,omitempty"`
	ConditionKey  string `json:"condition_key,omitempty"`
	ConditionName string `json:"condition_name,omitempty"`
	Duration      string `json:"duration,omitempty"`
	RepeatSave    bool   `json:"repeat_save,omitempty"`
	Text          string `json:"text,omitempty"`
}

// floor is the floor the check was rolled with.
func (ev actionEvent) floor() rollFloor {
	if ev.Floor == 0 && ev.ReliableTalent {
		return rollFloor{Value: rules.ReliableTalentFloor, Source: floors.ReliableTalentSource}
	}
	return rollFloor{Value: int(ev.Floor), Source: ev.FloorBy}
}

// grantCostOf is the GrantCost an event keeps for a cast that spent uses: 0 (absent) for the usual one.
func grantCostOf(uses int32) int32 {
	if uses > 1 {
		return uses
	}
	return 0
}

// forOthers is the amount of a master's apply as a player who is not the target's reads it: the number the master
// sent, else the roll through the modifiers that player reads (RN-10).
func (ev *actionEvent) forOthers() int32 {
	if ev.Overridden || ev.Sent || len(ev.Steps) == 0 {
		return ev.Amount
	}
	return damagesteps.ForOthers(ev.Rolled, ev.Steps, ev.Ignored)
}
