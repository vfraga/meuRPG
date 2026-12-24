package play

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/proto"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	"github.com/PuraFome/meuRPG/backend/internal/play/advantage"
	"github.com/PuraFome/meuRPG/backend/internal/play/floors"
	"github.com/PuraFome/meuRPG/backend/internal/play/heldmsg"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/lucky"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
)

// The gate: the one place a d20 that may wait for a question is rolled, kept, asked about and settled. The path that rolls (an
// attack, a check, a save) tells it what the roll is (rollSpec) and goes on with what comes back (gateResult): nothing, when the
// roll waits for nobody (the path rolls as it always did); the question to put to the player, when it waits (only the hold is
// written, and it moves the number once); or the settled d20, when the gate decided it (a lucky roller's d20 that showed no 1, or
// the answer to a question). The question is answered by running the path's own request again with the answer in the context
// (heldReply): the gate then finds the roll it kept and settles it.

// gateEnv is where the gate runs: the path's transaction and its queries, never the pool.
type gateEnv struct {
	tx  pgx.Tx
	q   *playdb.Queries
	now time.Time
	// c is the combat's change, nil out of one; the gate touches c.enc when a question starts to wait in
	// a store whose questions the combat's readers see.
	c *combatTx
	// h collects what the change tells the streams once it is saved: a held roll that is kept, answered or forgotten moves the
	// session's number and tells HeldRollsChanged through it (heldRowChanged). Nil where the path has no session's transaction to tell
	// through: it refuses to write a held roll or to forget one by its store, and a drop logs an error (dropped).
	h   *hints
	log *slog.Logger // where dropped reports a question nobody is told about; nil is the default logger
	// roster finds the player of a hold's character, to tell their stream (tellHeld); nil where no service is at hand.
	roster CombatRoster
	// untold says a drop has nobody to tell by design (the session of the roll is over), so dropped logs no error.
	untold bool
}

// combatGate is the environment of a path that runs in a combat's change.
func combatGate(c *combatTx) gateEnv {
	env := gateEnv{tx: c.tx, q: c.q, now: c.now, c: c, h: c.hints}
	if c.svc != nil {
		env.roster, env.log = c.svc.roster, c.svc.logger
	}
	return env
}

// outsideGate is the environment of a path that rolls in a transaction of its own, out of a combat's
// change, which tells through h. The hold is stamped with the clock's time.
func (s *Service) outsideGate(tx pgx.Tx, q *playdb.Queries, h *hints) gateEnv {
	return gateEnv{tx: tx, q: q, now: s.now(), h: h, roster: s.roster}
}

// stores is the held rolls' stores of the gate's transaction: a roll they keep, answer or forget is told (heldRowChanged).
func (env gateEnv) stores() heldStores { return heldStores{st: inspirationHoldStore{env.q}, env: env} }

// inspirationGate is the environment of a path in a combat's change whose rolls wait in inspiration_holds:
// the change's transaction, and the question does not move the combat's revision.
func (s *Service) inspirationGate(c *combatTx) gateEnv {
	env := combatGate(c)
	env.now = s.now()
	return env
}

// saveSpec is the saving throw of a player's combatant (an effect's, a concentration's), rolled by its player or by
// the master for them (E4-10: the master is asked in his own sheet, the player sees the same question, and the first
// answer wins). An NPC's and a creature's never wait for anybody.
func saveSpec(
	m authz.Membership, kind heldKind, reactor playdb.Combatant, key string, raw proto.Message,
	in rollInput, bonus int, mode combat.RollMode, traits link.Traits,
) rollSpec {
	return rollSpec{
		Kind: kind, Key: key, Request: raw, Roller: heldRoller{CampaignID: m.CampaignID, CharacterID: reactor.CharacterID, UserID: m.UserID},
		In: in, Modifier: bonus, Mode: mode, Lucky: traits.Lucky, Floor: floors.For(traits, rules.RollAppliesSave, false),
		MayAsk: reactor.Kind == kindPlayer && backedByCharacter(reactor) && playedBy(reactor, m),
	}
}

// playedBy says a player plays the combatant, and the caller is that player or the master.
func playedBy(c playdb.Combatant, m authz.Membership) bool {
	return c.UserID != nil && (m.Role == authz.RoleMaster || *c.UserID == m.UserID)
}

// attackRoller is the attacker of a weapon attack as the gate sees it: its combatant, in the round, and its
// character when a character backs it (a creature or an NPC's copy shares one without being it).
func attackRoller(m authz.Membership, attacker playdb.Combatant, round int32) heldRoller {
	r := heldRoller{CampaignID: m.CampaignID, UserID: m.UserID, Combatant: &attacker, Round: round}
	if backedByCharacter(attacker) {
		r.CharacterID = attacker.CharacterID
	}
	return r
}

// attackRolled is the d20 of a weapon attack as the gate gave it, with the mode it was rolled with.
type attackRolled struct {
	// Held is the question to put to the player: nothing else is settled.
	Held   *heldOffer
	Choice modeChoice
	D20    d20Roll
	// ToHit is the bonus the roll was made with: the held roll's, when an answer settles it.
	ToHit int
	// Bonus is the Bardic Inspiration die the player rolled and added, as it was held; Lucky the die Lucky rolled again.
	Bonus *bonusUse
	Lucky *luckyReroll
	// Stroke is the use of Stroke of Luck on the attack: its path turns the miss into a hit.
	Stroke *strokeUse
}

// rollHeldAttack is the d20 of a weapon attack that may wait for a question: the mode is worked out without writing while the roll
// only waits (an answer settles it with the mode the roll was made with), the gate keeps the d20 or settles it, and the reason of
// the mode is written once the roll goes on, a lucky attacker's d20 with no 1 included. An answer settles the attack on the bonus
// it was made with, Cutting Words already off it.
func (s *Service) rollHeldAttack(
	ctx context.Context, c *combatTx, v combatViewer, req *playv1.RollAttackRequest, spec rollSpec,
	attacker, target playdb.Combatant, attackKey string, truth combat.RollMode, in rollInput, toHit int,
) (attackRolled, error) {
	env := combatGate(c)
	answer, answering := heldReplyOf(ctx)
	if answering {
		var err error
		if toHit, _, err = s.heldModifier(ctx, env, spec); err != nil {
			return attackRolled{}, err
		}
	}
	mayWait, err := s.heldMayWait(ctx, env, spec)
	if err != nil {
		return attackRolled{}, err
	}
	choice, err := s.chooseMode(ctx, c, v, attacker, target, attackKey, truth, modeAsk{
		want: req.GetRollMode(), reason: req.GetModeReason(), requestID: req.GetRollModeRequestId(), dry: mayWait, trusted: answering,
	})
	if err != nil {
		return attackRolled{}, err
	}
	spec.In, spec.Modifier, spec.Mode = in, toHit, choice.Mode
	if mayWait {
		spec.Request = pinnedAttack(req, choice)
	}
	rolled, err := s.heldGate(ctx, env, spec)
	if err != nil || rolled.Held != nil {
		return attackRolled{Held: rolled.Held}, err
	}
	if choice, err = s.keepReason(ctx, c, choice); err != nil {
		return attackRolled{}, err
	}
	out := attackRolled{Choice: choice, D20: rolled.Roll, ToHit: toHit, Lucky: rolled.Lucky, Stroke: rolled.Stroke}
	if rolled.Bonus != nil {
		out.Bonus = answer.die
	}
	return out, nil
}

// pinnedAttack is the request a held attack keeps: as it was sent, with the mode the roll was made with and its
// reason, so that the answer settles this roll and not another.
func pinnedAttack(raw *playv1.RollAttackRequest, choice modeChoice) *playv1.RollAttackRequest {
	pinned, _ := proto.Clone(raw).(*playv1.RollAttackRequest)
	pinned.RollMode, pinned.ModeReason = advantage.ModeToProto[choice.Mode], choice.Reason
	return pinned
}

// rollSpec is what a path tells the gate about a roll.
type rollSpec struct {
	Kind heldKind
	Key  string
	// Window says a reaction window held the request first (c.replay != nil): the question gets a key of
	// its own, and the roll is not refused for the questions that are open.
	Window bool
	// Request is the request the answer runs again, pinned by the caller (the mode and its reason) before the gate stores it.
	Request proto.Message
	Dice    []heldmsg.KeptDie // the dice the effects added to the roll, kept with the request
	Roller  heldRoller
	In      rollInput
	// Modifier, Mode and Floor are what the d20 is counted with: the bonus, advantage or disadvantage, and the lowest
	// number the die counts as (a table's roll_minimum, Reliable Talent).
	Modifier int
	Mode     combat.RollMode
	Floor    rollFloor
	// Lucky says the roller is a halfling: a d20 that shows a 1 asks even without a die.
	Lucky bool
	// Save is set by a path whose d20 is a saving throw of a player's character that may be rerolled with
	// Indomitable (held_indomitable.go): how the gate tells it failed.
	Save *saveRule
	// Stroke is set by a path whose d20 is an attack or an ability check of a player's character that may use Stroke of Luck
	// (held_stroke.go): how the gate tells the attack missed or the check failed.
	Stroke *strokeRule
	// NoDie says the roll draws no d20 (a saving throw that fails by itself): the gate answers the question the request made
	// or refuses while another roll of the roller waits, and otherwise gives nothing back.
	NoDie bool
	// MayAsk is the path's policy: false for the rolls that never wait for anybody (the master's rolls
	// out of a combat, an NPC's saves). E4-10 changes it.
	MayAsk bool
	// FavorSpent says the roll was made with the roller's Inspiration (favor_spend.go), which the hold remembers.
	FavorSpent bool
	// FavorPrompt is the refund prompt that spend opened (favorUse.Prompt), which the hold remembers: empty when it opened none.
	FavorPrompt string
}

// gateResult is what the gate gives back.
type gateResult struct {
	// Held says the question is to be put to the player: the path writes no result of its own (the gate wrote the held row: the number moves once and HeldRollsChanged is told) and answers with the question.
	Held *heldOffer
	// Settled says the gate decided the d20: Roll is it, with the floor applied and the die added
	// when the player used it (Bonus), and Lucky the die rolled again, which the path's event keeps.
	Settled bool
	Roll    d20Roll
	Bonus   *playv1.BonusDie
	Lucky   *luckyReroll
	// Used is the Bardic Inspiration die the row kept from an earlier answer, with who gave it; Indomitable is the
	// d20 the fighter rolled again, which replaces Lucky's.
	Used        *bonusUse
	Indomitable *indomitableUse
	// Stroke is the use of Stroke of Luck the player made on the roll: a check's Roll already counts the 20, an attack's
	// path turns the miss into a hit.
	Stroke *strokeUse
	// dice are the typed d20 of a check as gateCheck counted them, for finishCheck.
	dice []int
	// check is what a check's d20 was counted with, for finishCheck.
	check checkAs
}

// heldReply is the answer to a question, carried to the path that is run again.
type heldReply struct {
	holdID, key string
	// question is the question the answer is for.
	question questionKind
	// reroll is the die Lucky rolled again, nil when the player kept the 1.
	reroll *luckyReroll
	// die is the Bardic Inspiration die the player rolled and added, nil when they kept it.
	die *bonusUse
	// indomitable is how the saving throw is rolled again, nil when the player kept the roll.
	indomitable *rollInput
	// stroke says the player uses Stroke of Luck; false keeps the roll.
	stroke bool
	// dice are the dice the effects added to the roll when the question was asked, with their faces.
	dice []heldmsg.KeptDie
	// again says the player rolls the d20 again for the reroll question (held_reroll.go); false keeps the roll.
	again bool
	// as is who the path runs as when another than the roller answers (the master): the roller. Nil when the
	// answerer is the roller. Only answerHeld sets it, after checking that the caller may answer.
	as *authz.Membership
	// caller is who answered, when it is not the roller: the member the response is rendered for. Set with as.
	caller *authz.Membership
	// maker is who made the request of a path that runs as the answerer all the same (a weapon attack): its rules are
	// judged as theirs (combatViewer.mayGoPast). Nil when the answerer made it.
	maker *authz.Membership
}

type heldReplyKey struct{}

func withHeldReply(ctx context.Context, a heldReply) context.Context {
	return context.WithValue(ctx, heldReplyKey{}, a)
}

// heldReplyOf is the answer the context carries: the path is being run again for it.
func heldReplyOf(ctx context.Context) (heldReply, bool) {
	a, ok := ctx.Value(heldReplyKey{}).(heldReply)
	return a, ok
}

// answering is what a question needs to apply an answer: the environment, the path's spec and the
// roller's state.
type answering struct {
	s *Service
	gateEnv
	spec rollSpec
	st   rollerState
}

// heldBlocked refuses the roll while a question of the same roller is open, in either table, before a
// reaction window can hold the new one. The request that made the question (a retry), the answer itself and
// a roll a window already held pass; so does a roll that cannot wait.
func (s *Service) heldBlocked(ctx context.Context, env gateEnv, spec rollSpec) error {
	if _, answer := heldReplyOf(ctx); answer || spec.Window {
		return nil
	}
	st, err := s.rollerStateOf(ctx, env, spec.Roller)
	if err != nil || (!st.Holds && !spec.Lucky) {
		return err
	}
	open, err := newHeldStores(env.q).openOf(ctx, spec.Roller.in(st))
	if err != nil {
		return err
	}
	if i := slices.IndexFunc(open, func(h heldRoll) bool { return !h.fromSameRequest(spec.Key) && !h.stale(st) }); i >= 0 {
		return heldRefusal(open[i])
	}
	return nil
}

// heldMayWait says the roll may wait for a question in this call, which is chooseMode's dry run: the
// roll of a roller that holds a die, or of a lucky one (held only when a die shows a 1), or the Lucky
// answer of a roller that holds a die (held again for the die's question). Its mode is then worked out
// without writing, and keepReason writes the reason of a change of mode once the roll goes on after all.
func (s *Service) heldMayWait(ctx context.Context, env gateEnv, spec rollSpec) (bool, error) {
	st, err := s.rollerStateOf(ctx, env, spec.Roller)
	if err != nil {
		return false, err
	}
	if a, answer := heldReplyOf(ctx); answer {
		if a.question != askLucky && a.question != askReroll {
			return false, nil
		}
		return st.Holds || s.strokeAvailable(ctx, env, spec), nil
	}
	return st.Holds || spec.Lucky || s.strokeAvailable(ctx, env, spec) || s.rerollAvailable(ctx, env, spec), nil
}

// heldModifier is the bonus and the mode a held roll was made with, which the answer settles on: the bonus with a Cutting
// Words die already off it, and the mode its dice say (advantage.HeldMode).
func (s *Service) heldModifier(ctx context.Context, env gateEnv, spec rollSpec) (int, combat.RollMode, error) {
	a, _ := heldReplyOf(ctx)
	h, err := newHeldStores(env.q).byIDOf(ctx, holdRef{Campaign: spec.Roller.CampaignID, Encounter: encounterOf(spec.Roller), ID: a.holdID})
	if err != nil {
		return 0, spec.Mode, fmt.Errorf("find the held roll: %w", err)
	}
	return h.Modifier, advantage.HeldMode(h.Faces, h.Counted, spec.Mode), nil
}

// encounterOf is the combat of a roller that has a combatant.
func encounterOf(r heldRoller) string {
	if r.Combatant == nil {
		return ""
	}
	return r.Combatant.EncounterID
}

// heldGate is the d20 of a roll that may wait: the answer to a question it kept, else the question, else
// the settled d20 of a roll with nothing to ask, else nothing (the path rolls). A roll with no die (NoDie) stops at what
// gateStanding gives.
func (s *Service) heldGate(ctx context.Context, env gateEnv, spec rollSpec) (gateResult, error) {
	if !spec.MayAsk {
		return s.gateRoll(spec)
	}
	st, err := s.askerState(ctx, env, spec)
	if err != nil {
		return gateResult{}, err
	}
	ae := answering{s: s, gateEnv: env, spec: spec, st: st}
	a, answer := heldReplyOf(ctx)
	if answer {
		return s.gateAnswer(ctx, ae, a)
	}
	if ae.st.Rerolls, err = s.rerollsLeft(ctx, env, spec); err != nil {
		return gateResult{}, err
	}
	if spec.NoDie {
		res, _, err := s.gateStanding(ctx, ae)
		return res, err
	}
	if !st.Holds && !spec.Lucky && !st.Indom && !st.Stroke && len(ae.st.Rerolls) == 0 {
		return s.gateRoll(spec)
	}
	return s.gateAsk(ctx, ae)
}

// askerState is what the gate knows of the roller before the roll: the die it holds, and Indomitable's and Stroke of
// Luck's uses left (the reroll rules are read by rerollsLeft in heldGate, before the d20 is rolled, and not for an answer).
func (s *Service) askerState(ctx context.Context, env gateEnv, spec rollSpec) (rollerState, error) {
	st, err := s.rollerStateOf(ctx, env, spec.Roller)
	if err != nil {
		return st, err
	}
	if st.Indom, err = s.indomitableLeft(ctx, env, spec); err != nil {
		return st, err
	}
	if st.Stroke, err = s.strokeLeft(ctx, env, spec); err != nil {
		return st, err
	}
	if st.Stroke && spec.Stroke.Prepare != nil {
		return st, spec.Stroke.Prepare()
	}
	return st, nil
}

// gateD20 rolls the d20 of a roll, counted as the spec says: the floor applied, the faces as they
// came up.
func (s *Service) gateD20(spec rollSpec) (d20Roll, error) {
	roll, err := s.d20With(spec.In, spec.Modifier, spec.Mode)
	if err != nil {
		return d20Roll{}, err
	}
	return floorD20(roll, spec.Modifier, spec.Floor), nil
}

// gateRoll is the d20 of a roll that waits for nobody: rolled here and settled, for the paths that take
// the gate's roll. The group check (rollCheck) and the trap search (the second die of a Perception search)
// roll their own, and get nothing back.
func (s *Service) gateRoll(spec rollSpec) (gateResult, error) {
	if heldRegistry[spec.Kind].ownRoll || spec.NoDie {
		return gateResult{}, nil
	}
	roll, err := s.gateD20(spec)
	return gateResult{Settled: true, Roll: roll}, err
}

// gateStanding is what a new roll meets before anything is drawn or decided: the question the request with this key made,
// which a retry reads again (found), or the refusal while another roll of the roller waits (gateOpen).
func (s *Service) gateStanding(ctx context.Context, ae answering) (gateResult, bool, error) {
	spec := ae.spec
	stores := ae.stores()
	h, found, err := stores.byKeyOf(ctx, spec.Kind, spec.Roller.in(ae.st), spec.Key)
	if err != nil {
		return gateResult{}, false, err
	}
	if found {
		// A retry of the request that kept the question: no row changes, so the number stands, and the streams are told again with it.
		return gateResult{Held: new(askedBy(h, ae.st))}, true, ae.heldRowReplayed(ctx, h)
	}
	return gateResult{}, false, s.gateOpen(ctx, ae, stores)
}

// gateAsk rolls the d20 of a roll that may wait and keeps it when a question is to be asked. A retry of the
// request that made a question finds it, and rolls nothing again.
func (s *Service) gateAsk(ctx context.Context, ae answering) (gateResult, error) {
	spec := ae.spec
	if res, found, err := s.gateStanding(ctx, ae); found || err != nil {
		return res, err
	}
	// The hold keeps the faces as they came up; the total counts the d20 by the floor (the offer
	// shows it), and a Lucky answer counts the new d20 again.
	roll, err := s.gateD20(spec)
	if err != nil {
		return gateResult{}, err
	}
	// A lucky roller without a die is asked only about a 1: any other roll goes on at once.
	luckyAt := lucky.IndexOf(roll.Faces, spec.Lucky)
	ask, _ := ae.asksAtOnce(roll, luckyAt)
	strokeAsk, _ := ae.asksStrokeAtOnce(roll, luckyAt)
	if !ae.st.Holds && luckyAt == nil && !ask && !strokeAsk && ae.rerollAt(roll, luckyAt) == nil {
		return gateResult{Settled: true, Roll: roll}, nil
	}
	return s.gateInsert(ctx, ae, ae.stores(), roll, luckyAt)
}

// gateOpen is one question at a time: a roll of the same roller that waits for its answer refuses this one,
// and one whose question went stale is forgotten when it is in the table this roll writes. The tables read
// are the kind's refusedBy.
func (s *Service) gateOpen(ctx context.Context, ae answering, stores heldStores) error {
	def := heldRegistry[ae.spec.Kind]
	open, err := stores.openOf(ctx, ae.spec.Roller.in(ae.st))
	if err != nil {
		return err
	}
	if def.ownKindOnly {
		open = slices.DeleteFunc(open, func(h heldRoll) bool { return h.Kind != ae.spec.Kind })
	}
	for _, h := range open {
		switch {
		case !h.stale(ae.st):
			return heldRefusal(h)
		default:
			if err := stores.forget(ctx, h); err != nil {
				return fmt.Errorf("forget the old held roll: %w", err)
			}
		}
	}
	return nil
}

// gateInsert keeps the d20 with the request, so the answer settles this roll and not another, and gives
// the question.
func (s *Service) gateInsert(ctx context.Context, ae answering, stores heldStores, roll d20Roll, luckyAt *int32) (gateResult, error) {
	def := heldRegistry[ae.spec.Kind]
	req := ae.spec.Request
	if ae.c != nil { // the rules of the change alone: a confirmation that nothing needed is not kept for the answer
		req = ae.c.warn.Keep(req)
	}
	body, err := def.pinned(req, roll.Faces)
	if err != nil {
		return gateResult{}, fmt.Errorf("keep the request: %w", err)
	}
	body = heldmsg.Join(string(ae.spec.Kind), body, ae.spec.Dice)
	h, err := stores.insert(ctx, ae.gateEnv, ae.newRoll(body, roll, luckyAt))
	if err != nil {
		return gateResult{}, err
	}
	// The question may be part of what the combat's readers see: its revision moves.
	if err := stores.asked(ctx, ae.gateEnv, h); err != nil {
		return gateResult{}, err
	}
	return gateResult{Held: new(askedBy(h, ae.st))}, nil
}

// newRoll is the roll to keep: the d20 as it came up and where it was rolled.
func (ae answering) newRoll(body []byte, roll d20Roll, luckyAt *int32) heldRoll {
	spec, r := ae.spec, ae.spec.Roller.in(ae.st)
	h := heldRoll{
		CampaignID: r.CampaignID, CharacterID: r.CharacterID, UserID: r.UserID, Key: spec.Key, Kind: spec.Kind, Window: spec.Window,
		Physical: roll.Physical, Request: body, Faces: roll.Faces, Counted: roll.Index, Modifier: spec.Modifier, Total: roll.Total, CountedBy: roll.CountedBy,
		LuckyIndex: luckyAt, FavorSpent: spec.FavorSpent, FavorPrompt: spec.FavorPrompt,
	}
	h.IndomAsk, h.IndomFailed = ae.asksAtOnce(roll, luckyAt)
	h.StrokeAsk, h.StrokeFailed = ae.asksStrokeAtOnce(roll, luckyAt)
	ae.rerollAt(roll, luckyAt).keep(&h)
	if r.Combatant != nil && spec.Kind != heldInitiative { // it names no combatant and no round: it never goes stale with one
		h.CombatantID, h.EncounterID, h.Round = r.Combatant.ID, r.Combatant.EncounterID, &r.Round
		if h.CharacterID == "" {
			// A creature or the copy of an NPC is not backed by its character, but carries one, and the row needs it.
			h.CharacterID = r.Combatant.CharacterID
		}
	}
	return h
}

// gateAnswer settles the roll the answer is for: the question being answered is applied, and then the next
// question's offer, or the settled d20.
func (s *Service) gateAnswer(ctx context.Context, ae answering, a heldReply) (gateResult, error) {
	if a.die != nil && !ae.st.Holds && checksTheAnswer(ae.spec.Kind) {
		return gateResult{}, errDieGone()
	}
	stores := ae.stores()
	h, err := stores.byIDOf(ctx, holdRef{Campaign: ae.spec.Roller.CampaignID, Encounter: encounterOf(ae.spec.Roller), ID: a.holdID})
	if err != nil {
		return gateResult{}, fmt.Errorf("find the held roll: %w", err)
	}
	if err := h.answerable(ae.st, a.key); err != nil {
		return gateResult{}, err
	}
	if res, own, err := s.gateOwnAnswer(ctx, ae, h, a); own {
		return res, err
	}
	switch {
	case a.question == askDie && h.DieAnswerKey != nil && *h.DieAnswerKey == a.key:
		return gateResult{Held: new(askedBy(h, ae.st))}, ae.heldRowReplayed(ctx, h) // the die's answer again, while Indomitable's question waits
	case a.question != askLucky:
		return s.gateSettle(ctx, ae, h, a)
	}
	return s.gateLuckyAnswer(ctx, ae, h, a)
}

// gateLuckyAnswer applies the Lucky answer: it writes the new d20 in the roll first; a roller that holds a die is
// asked about it next, on the new roll, and nothing else is settled.
func (s *Service) gateLuckyAnswer(ctx context.Context, ae answering, h heldRoll, a heldReply) (gateResult, error) {
	again := h.LuckyAnswerKey != nil && *h.LuckyAnswerKey == a.key // the same answer a second time: the row is as the first left it
	h, err := (luckyQuestion{}).apply(ctx, ae, h, a)
	if err != nil {
		return gateResult{}, err
	}
	if !(dieQuestion{}).pending(h, ae.st) {
		return s.gateSettle(ctx, ae, h, a)
	}
	if again {
		return gateResult{Held: new(askedBy(h, ae.st))}, ae.heldRowReplayed(ctx, h)
	}
	if err := ae.stores().asked(ctx, ae.gateEnv, h); err != nil {
		return gateResult{}, err
	}
	return gateResult{Held: new(askedBy(h, ae.st))}, nil
}

// gateOwnAnswer applies the answer to a question that settles the roll on its own: Indomitable's, Stroke of Luck's or the
// reroll's. It says false for any other question.
func (s *Service) gateOwnAnswer(ctx context.Context, ae answering, h heldRoll, a heldReply) (gateResult, bool, error) {
	var res gateResult
	var err error
	switch a.question {
	case askIndomitable:
		res, err = s.gateIndomitableAnswer(ctx, ae, h, a)
	case askStroke:
		res, err = s.gateStrokeAnswer(ctx, ae, h, a)
	case askReroll:
		res, err = s.gateRerollAnswer(ctx, ae, h, a)
	default:
		return res, false, nil
	}
	return res, true, err
}

// answerable refuses an answer to a roll another answer settled, a reroll question of any kind while the switch is off,
// and, in a table that checks its answers, one whose question went stale.
func (h heldRoll) answerable(st rollerState, key string) error {
	if h.AnswerKey != nil && *h.AnswerKey != key {
		return connect.NewError(connect.CodeFailedPrecondition, errors.New("the roll was answered already"))
	}
	if h.AnswerKey == nil && st.RerollsOff && rerollAsks(h) {
		return connect.NewError(connect.CodeFailedPrecondition, errors.New("the roll waited too long: the reroll is switched off"))
	}
	if h.AnswerKey == nil && h.checksTheAnswer() && h.stale(st) {
		return connect.NewError(connect.CodeFailedPrecondition, errors.New("the roll waited too long: its round is over"))
	}
	return nil
}

// gateSettle is the d20 of a roll whose questions are answered, with the die added when the player used
// it: the roll is closed under the answer's key.
func (s *Service) gateSettle(ctx context.Context, ae answering, h heldRoll, a heldReply) (gateResult, error) {
	modifier := ae.spec.Modifier
	roll := d20Roll{Faces: h.Faces, Index: int(clamp32(h.Counted, 0, len(h.Faces)-1)), Physical: h.Physical}
	roll = floorD20(roll, modifier, ae.spec.Floor)
	die := a.die
	if h.DieUsed != nil { // answered before Indomitable's question, which kept the roll open
		die = h.DieUsed
	}
	if asked, ok, err := s.gateIndomitableNext(ctx, ae, h, a, roll, die); ok || err != nil {
		return asked, err
	}
	if asked, ok, err := s.gateStrokeNext(ctx, ae, h, a, roll, die); ok || err != nil {
		return asked, err
	}
	closed, err := (dieQuestion{}).apply(ctx, ae, h, a)
	if err != nil {
		return gateResult{}, err
	}
	out := gateResult{Settled: true, Roll: roll, Lucky: rerolledOf(closed), Indomitable: indomitableOf(closed), Stroke: strokeOf(closed, ae.spec)}
	if out.Indomitable != nil && luckyOf(closed) != nil { // the new roll replaces the one Lucky made: so does what it showed
		out.Lucky = nil // (a reroll rule's use is spent and stays told)
	}
	if die != nil {
		if out.Indomitable == nil { // a reroll leaves the die with the roll it was added to: it is spent, not added again
			out.Roll.Total += int(die.Face)
		}
		out.Bonus = &playv1.BonusDie{SourceKey: bardicInspirationFt, Sides: die.Sides, Face: die.Face, Used: true}
		if h.DieUsed != nil {
			out.Used = h.DieUsed
		}
	}
	return out, nil
}
