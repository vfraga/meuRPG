package heldmsg

import (
	"slices"
	"strings"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/anypb"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// Window is an open reaction window: its id, its kind, its reactor, the contest it waits for ("" when it waits for none) and the
// key of the attack or spell that opened it. MasterOnly is a window the reactor's player may not answer: a save left to the
// master, or a hidden creature's.
type Window struct {
	ID, Kind, Reactor, Contest, Key string
	MasterOnly                      bool
}

// answeredBy says the window is open for whoever asked to answer, of the combatant. The question a player asked waits for
// nothing once the window is the master's alone, though it stays; the one the master asked (byMaster) waits.
func (w Window) answeredBy(combatant string, byMaster bool) bool {
	return (!w.MasterOnly || byMaster) && (combatant == "" || strings.EqualFold(w.Reactor, combatant))
}

// Fighter is what a question reads of a combatant. Down is a player's character at 0 hit points, Dying one that owes death saving
// throws, CannotAct a condition or effect that takes the actions away, InTurn one that may act in the running turn, Grappled one
// that a grapple holds, Unrolled one with no initiative. Down and Dying are only read of a roller.
type Fighter struct{ Defeated, Down, Dying, CannotAct, InTurn, Grappled, Unrolled bool }

// Scene is the combat as it is: its status ("setup", "active" or one that is over), the opportunity offers that wait, the open
// windows and the combatants that are in it, by id in lower case.
type Scene struct {
	Status   string
	Offers   []string
	Windows  []Window
	Fighters map[string]Fighter
	// ByMaster says the question being judged was asked by the master, rolling for the roller.
	ByMaster bool
}

// question is a held roll: the request it keeps and its roller's combatant ("" when it has none).
type question struct {
	request []byte
	roller  string
}

// waitsFor says, for each kind of held roll, whether a running combat still has what the question waits for.
var waitsFor = map[string]func(question, Scene) bool{
	"weapon_attack":      attackWaits,
	"spell_attack":       castWaits,
	"concentration_save": saveWindowWaits(func() windowRequest { return &playv1.ResolveConcentrationSaveRequest{} }),
	"effect_save":        saveWindowWaits(func() windowRequest { return &playv1.RollEffectSaveRequest{} }),
	"counterspell_check": saveWindowWaits(func() windowRequest { return &playv1.AnswerReactionRequest{} }),
	"mount_save":         mountSaveWaits,
	"contest_check":      contestWaits,
	"death_save":         func(q question, s Scene) bool { return s.fighter(q.roller).Dying },
	"initiative":         initiativeWaits,
	"scene_check":        always,
	"group_check":        always,
	"trap_search":        turnRollWaits,
	"hint_try":           always,
	"hide_check":         turnRollWaits,
	"npc_check":          always,
}

// initiativeWaits says the combatant the initiative is rolled for has none yet: it came into the running fight (#1625). Its
// hold names no combatant, so the request does.
func initiativeWaits(q question, s Scene) bool {
	var req playv1.SubmitInitiativeRequest
	return proto.Unmarshal(q.request, &req) != nil || s.fighter(req.GetCombatantId()).Unrolled
}

// always is the rule of a roll that asks nothing of a combat: a combat neither refuses its answer nor ends what it is for (a
// check of the master's side is settled by the start of a combat itself).
func always(question, Scene) bool { return true }

// turnRollWaits is the rule of a roll that is an action of the roller's turn, a Hide and a trap search: the roller is in the
// turn and able to act. A search made out of the combat has no roller in it.
func turnRollWaits(q question, s Scene) bool {
	f := s.fighter(q.roller)
	return q.roller == "" || (f.InTurn && !f.Down && !f.CannotAct)
}

// Waits says whether the open question of a held roll of the kind still waits for something in the combat, and whether the kind
// was decided at all. A request that does not read names nothing, so the question stays.
func Waits(kind string, request []byte, roller string, s Scene) (waits, decided bool) {
	rule, decided := waitsFor[kind]
	switch {
	case !decided || s.Status == "setup":
		return true, decided
	case s.Status != "active" || (roller != "" && !s.stands(roller)):
		return false, true
	}
	return rule(question{request: request, roller: roller}, s), true
}

func (s Scene) fighter(id string) Fighter { return s.Fighters[strings.ToLower(id)] }

// stands says the combatant is in the combat and not defeated. An id that names nobody is not asked about.
func (s Scene) stands(id string) bool {
	f, in := s.Fighters[strings.ToLower(id)]
	return id == "" || (in && !f.Defeated)
}

func (s Scene) open(match func(Window) bool) bool { return slices.ContainsFunc(s.Windows, match) }

func (s Scene) openWindow(id string) bool {
	return s.open(func(w Window) bool { return strings.EqualFold(w.ID, id) })
}

// attackWaits says the weapon attack can still be made: its offer and its window wait, its target stands, a free reaction's
// roller is off turn, and its roller is not down nor, on its own turn, unable to act. A reaction and a legendary action end with a roller that is down, and no condition
// is read for them: the offers and the windows go with a reactor that cannot react.
func attackWaits(q question, s Scene) bool {
	var req playv1.RollAttackRequest
	if proto.Unmarshal(q.request, &req) != nil {
		return true
	}
	offer, catch := req.GetOpportunityOfferId(), req.GetCatchWindowId()
	if offer != "" && !slices.ContainsFunc(s.Offers, func(id string) bool { return strings.EqualFold(id, offer) }) {
		return false
	}
	if (catch != "" && !s.openWindow(catch)) || !s.stands(req.GetTargetId()) {
		return false
	}
	offTurn := req.GetAsReaction() || offer != "" || catch != "" || req.GetLegendaryOption() != ""
	roller := s.fighter(q.roller)
	if freeReaction(&req) && roller.InTurn {
		return false // a reaction with no offer and no window is refused on the roller's own turn
	}
	return !roller.Down && (offTurn || !roller.CannotAct)
}

// freeReaction says the attack is a reaction with no offer and no window.
func freeReaction(req *playv1.RollAttackRequest) bool {
	return req.GetAsReaction() && req.GetOpportunityOfferId() == "" && req.GetCatchWindowId() == ""
}

// castWaits says the spell attack can still be cast: its targets stand, and either the READIED window that holds its spell is
// open or its caster is in the turn and able to act. A cast off the caster's turn is only the release of a readied spell.
func castWaits(q question, s Scene) bool {
	var req playv1.CastSpellRequest
	if proto.Unmarshal(q.request, &req) != nil {
		return true
	}
	if slices.ContainsFunc(req.GetTargets(), func(t *playv1.SpellTarget) bool { return !s.stands(t.GetCombatantId()) }) {
		return false
	}
	released := s.open(func(w Window) bool {
		return w.Kind == "readied" && strings.EqualFold(w.Reactor, req.GetCasterId()) && w.Key == req.GetSpellKey()
	})
	caster := s.fighter(q.roller)
	return released || (caster.InTurn && !caster.Down && !caster.CannotAct)
}

type windowRequest interface {
	proto.Message
	GetWindowId() string
}

// saveWindowWaits is the rule of a roll that answers a window by its id: a saving throw or a Counterspell. The window is open
// and the roller's own player may answer it.
func saveWindowWaits(empty func() windowRequest) func(question, Scene) bool {
	return func(q question, s Scene) bool {
		req := empty()
		if proto.Unmarshal(q.request, req) != nil || req.GetWindowId() == "" {
			return true
		}
		return s.open(func(w Window) bool {
			return strings.EqualFold(w.ID, req.GetWindowId()) && w.answeredBy(q.roller, s.ByMaster)
		})
	}
}

// mountSaveWaits says a mount save window of the rider is open: its request names no window.
func mountSaveWaits(q question, s Scene) bool {
	var req playv1.RollMountSaveRequest
	if proto.Unmarshal(q.request, &req) != nil || req.GetRiderId() == "" {
		return true
	}
	return s.open(func(w Window) bool { return w.Kind == "mount_save" && w.answeredBy(req.GetRiderId(), s.ByMaster) })
}

// contestWaits reads a held contest, which keeps its request as an Any since both rolls wait as the same kind: the defender's
// waits while the window of its contest is the defender's own to answer (the master's own question while that window is open,
// though it asks nobody once the roll is left to him), the initiator's while its target stands, it can act
// and, in an escape, it is still grappled.
func contestWaits(q question, s Scene) bool {
	var kept anypb.Any
	if proto.Unmarshal(q.request, &kept) != nil {
		return true
	}
	msg, err := kept.UnmarshalNew()
	if err != nil {
		return true
	}
	switch req := msg.(type) {
	case *playv1.RespondContestRequest:
		return s.open(func(w Window) bool {
			return strings.EqualFold(w.Contest, req.GetContestId()) && (s.ByMaster || w.answeredBy(q.roller, false))
		})
	case *playv1.StartContestRequest:
		initiator := s.fighter(q.roller)
		if req.GetPurpose() == playv1.ContestPurpose_CONTEST_PURPOSE_ESCAPE && !initiator.Grappled {
			return false
		}
		return s.stands(req.GetTargetId()) && !initiator.Down && !initiator.CannotAct
	}
	return true
}
