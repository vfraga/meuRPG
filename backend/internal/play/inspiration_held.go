package play

import (
	"context"

	"google.golang.org/protobuf/proto"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	"github.com/PuraFome/meuRPG/backend/internal/play/floors"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/mirror"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// The held roll of the d20 rolls that are not a weapon attack (SRD 5.1, Bard 1: the creature
// "can wait until after it rolls the d20 before deciding to use the Bardic Inspiration die, but
// must decide before the GM says whether the roll succeeds"). They use the gate (held_gate.go) and
// inspiration_holds, whose die is the character's out of a combat and its combatant's in one
// (dieOf): the roll path asks the gate, which rolls the d20 and keeps it with the request before
// anything is written, the player is asked, and the answer runs the same request again with the d20
// already rolled. The paths that hold are the ones of a player's own
// character: the master's rolls, and the saves the app rolls for a target in a caster's call
// (a spell's saving throw, a hit rider's), do not wait for a die. The same holds ask the
// halfling's Lucky question first, die or not, when a d20 shows a 1 (inspiration_lucky.go).

// spellAttackPre is the d20 of a spell attack settled before the cast spent anything, when the
// answer to a Bardic Inspiration question brings it back: spellAttack takes the mode and the roll
// from here instead of rolling.
type spellAttackPre struct {
	target string
	truth  modeResult
	choice modeChoice
	step   gateResult
	// toHit is the bonus the d20 was made with: the held roll's when an answer settles it, with the die of a Cutting Words that a
	// reaction window took off already (the cast run again for the answer does not have the window's replay to take it off).
	toHit int
	// die is the combatant's die as it was before the answer used it, for the undo of the cast.
	die heldDie
	// duplicates is what the attack meets of the target's Mirror Image, nil for none.
	duplicates *mirror.Roll
}

// holdSpellAttack is asked by every cast before anything is spent, and has something to say about a cast
// with one spell attack. A caster that is a player's character and holds a die gets the d20 rolled and kept:
// it answers the question to put to the player (the question comes back), and the cast writes nothing. So
// does a lucky one (a halfling) whose d20 shows a 1, with the Lucky question; its d20 that shows no 1 is
// settled at once. The answer's run of the cast, and the settled d20, get the roll in modes.pre and answer
// no question; so does every cast that holds no die and is not lucky.
func (s *Service) holdSpellAttack(
	ctx context.Context, c *combatTx, m authz.Membership, req *playv1.CastSpellRequest, key string,
	caster playdb.Combatant, targs []playdb.Combatant, sp link.Spell, in rollInput, modes *spellModes,
	armor func(playdb.Combatant) (int, error),
) (*outsideAsk, error) {
	if !spellMayAsk(caster, m, sp, targs) {
		return nil, nil
	}
	target := targs[0]
	env := s.inspirationGate(c)
	spec := rollSpec{
		Kind: heldSpellAttack, Key: key, Window: c.replay != nil, Request: req, Roller: heldRoller{CampaignID: m.CampaignID, CharacterID: caster.CharacterID, UserID: m.UserID},
		In: in, Modifier: sp.ToHit, Lucky: modes.traits.Lucky, MayAsk: true, // a halfling: a d20 of 1 may be rolled again
		Floor: floors.For(modes.traits, rules.RollAppliesAttack, false),
	}
	// Stroke of Luck (held_stroke.go): the rogue of the 20th level is asked about a spell attack that missed.
	blind := len(effectDiceFor(modes.in.states, caster.ID, rules.RollAppliesAttack)) > 0
	spec.Stroke = attackStrokeRule(func() (int, error) { return armor(target) }, modes.traits.SpellCriticalRange, blind)
	_, forced := heldReplyOf(ctx)
	before, err := s.spellDieBefore(ctx, env, spec, forced)
	if err != nil || !s.spellMayWait(ctx, env, spec, before, forced) {
		return nil, err
	}
	met, err := s.heldDuplicates(ctx, c, &spec, req, caster, target, in, modes)
	if err != nil {
		return nil, err
	}
	// The mode is worked out as spellAttack does, without writing while the roll only waits and as the
	// roll was made with when it is settled.
	ask := modes.ask
	ask.dry, ask.trusted = !forced, forced
	truth, err := s.spellAttackTruth(ctx, c, modes, sp, caster, target, false)
	if err != nil {
		return nil, err
	}
	spec.FavorSpent, spec.FavorPrompt = modes.favor.Used, modes.favor.Prompt
	if spec.Modifier, err = s.spellToHit(ctx, env, spec, forced); err != nil {
		return nil, err
	}
	choice, err := s.chooseMode(ctx, c, modes.v, caster, target, sp.Key, truth.Mode, ask)
	if err != nil {
		return nil, err
	}
	spec.Mode = choice.Mode
	step, err := s.heldGate(ctx, env, spec)
	switch {
	case err != nil:
		return nil, err
	case step.Held != nil:
		return s.outsideAskOf(ctx, c.tx, step.Held), nil
	case step.Settled:
		pre := spellAttackPre{target: target.ID, truth: truth, choice: choice, step: step, toHit: spec.Modifier, die: before.Die, duplicates: met}
		if modes.pre, err = s.settledSpellAttack(ctx, c, pre, forced); err != nil {
			return nil, err
		}
	}
	return nil, nil // settled, or no die after all: the cast goes on
}

// spellMayWait says the spell attack's d20 may wait for a question, or brings the answer to one.
func (s *Service) spellMayWait(ctx context.Context, env gateEnv, spec rollSpec, before rollerState, forced bool) bool {
	return forced || before.Holds || spec.Lucky || s.strokeAvailable(ctx, env, spec) || s.rerollAvailable(ctx, env, spec)
}

// heldDuplicates rolls the duplicates' d20 of a spell attack that may wait, before the attack's: the request the hold keeps
// carries it, and Stroke of Luck reads the duplicate's armor class when the attack goes to it.
func (s *Service) heldDuplicates(ctx context.Context, c *combatTx, spec *rollSpec, req *playv1.CastSpellRequest, caster, target playdb.Combatant, in rollInput, modes *spellModes) (*mirror.Roll, error) {
	met, reads, err := s.rollDuplicates(ctx, c, modes.v, caster, target, modes.senses, in)
	if err != nil || met == nil {
		return nil, err
	}
	if duplicatesACRead(met, caster, reads) { // Stroke of Luck reads the armor class the attack misses
		spec.Stroke = attackStrokeRule(func() (int, error) { return met.ArmorClass, nil }, modes.traits.SpellCriticalRange, spec.Stroke.Blind)
	}
	pinned, _ := proto.Clone(req).(*playv1.CastSpellRequest) // the answer keeps this d20
	pinned.DuplicatePin = mirror.Pin(met)
	spec.Request = pinned
	return met, nil
}

// spellToHit is the bonus the spell attack is rolled with. An answer settles the roll on the bonus it was held with, which has the
// die of a Cutting Words already off it when a reaction window held the cast: the cast run again for the answer has no replay to take
// it off.
func (s *Service) spellToHit(ctx context.Context, env gateEnv, spec rollSpec, forced bool) (int, error) {
	if !forced {
		return spec.Modifier, nil
	}
	bonus, _, err := s.heldModifier(ctx, env, spec)
	return bonus, err
}

// settledSpellAttack is the d20 the cast goes on with. A lucky caster's d20 that showed no 1 goes on at once, and the reason of its
// mode is written now; an answer's was written when the roll was made.
func (s *Service) settledSpellAttack(ctx context.Context, c *combatTx, pre spellAttackPre, forced bool) (*spellAttackPre, error) {
	if forced {
		return &pre, nil
	}
	var err error
	pre.choice, err = s.keepReason(ctx, c, pre.choice)
	return &pre, err
}

// spellMayAsk says the cast has a spell attack that may wait: one against a single target, by a player's
// character (the NPCs roll without a die; the master's cast for a player's character asks, E4-10). A cast that waited for a
// reaction window asks too, when it is replayed: the question is kept as the window's own (rollSpec.Window).
func spellMayAsk(caster playdb.Combatant, m authz.Membership, sp link.Spell, targs []playdb.Combatant) bool {
	return sp.AttackType != "" && len(targs) == 1 &&
		caster.Kind == kindPlayer && backedByCharacter(caster) && playedBy(caster, m)
}

// spellDieBefore is the die the caster holds before the answer uses it, for the undo of the cast. An answer
// leaves the error to the gate, which reads the die again and reports it.
func (s *Service) spellDieBefore(ctx context.Context, env gateEnv, spec rollSpec, forced bool) (rollerState, error) {
	st, err := s.rollerStateOf(ctx, env, spec.Roller)
	if forced {
		return st, nil
	}
	return st, err
}

// luckyUsed is the d20 the cast's spell attack rolled again (Lucky, or a reroll rule), for the undo; nil when none.
func (m *spellModes) luckyUsed() *luckyReroll {
	if m == nil || m.pre == nil {
		return nil
	}
	return m.pre.step.Lucky
}

// strokeUsed is the use of Stroke of Luck the cast's spell attack made, for the undo; nil when none.
func (m *spellModes) strokeUsed() *strokeUse {
	if m == nil || m.pre == nil {
		return nil
	}
	return m.pre.step.Stroke
}

// dieUsed is the Bardic Inspiration die the cast's spell attack used, for the undo; nil when none.
func (m *spellModes) dieUsed() *resourceEvent {
	if m == nil || m.pre == nil || m.pre.step.Bonus == nil || m.pre.die.Combatant == nil {
		return nil
	}
	b, who := m.pre.step.Bonus, m.pre.die.Combatant
	return &resourceEvent{Kind: resBardicUse, Sides: b.Sides, Face: b.Face, FromID: deref(who.InspirationFrom), ExpiresRound: derefInt32(who.InspirationExpiresRound)}
}
