package heldmsg

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/anypb"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The kinds a held roll can have are the ones the database allows, and each is decided in Waits, so a kind added by a later
// migration fails here until it is.
func TestEveryKindOfHeldRollIsDecided(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob("../../../migrations/*.sql")
	if err != nil || len(files) == 0 {
		t.Fatalf("migrations = %d files, %v", len(files), err)
	}
	check := regexp.MustCompile(`inspiration_holds_kind_valid CHECK \(kind IN \(([^)]*)\)`)
	var list string
	for _, f := range files { // in order: the last definition that goes up is the one in force
		body, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		if m := check.FindSubmatch(body); m != nil {
			list = string(m[1])
		}
	}
	kinds := regexp.MustCompile(`'([a-z_]+)'`).FindAllStringSubmatch(list, -1)
	if len(kinds) < 15 {
		t.Fatalf("kinds of a held roll = %q, want the fifteen", list)
	}
	for _, k := range kinds {
		if _, decided := Waits(k[1], nil, "", Scene{Status: "active"}); !decided {
			t.Errorf("kind %q: Waits does not say what its question waits for", k[1])
		}
	}
	if waits, decided := Waits("a new kind", nil, "", Scene{Status: "active"}); !waits || decided {
		t.Errorf("an unknown kind = %v, %v; want it kept and not decided", waits, decided)
	}
}

// waitScene is a running combat with a roller in the turn ("r"), one off it ("o"), a target ("t"), a fallen one ("d"), one offer
// and the open windows.
func waitScene() Scene {
	return Scene{
		Status: "active", Offers: []string{"offer"},
		Windows: []Window{
			{ID: "w", Kind: "effect_save", Reactor: "r"},
			{ID: "m", Kind: "mount_save", Reactor: "r"},
			{ID: "ready", Kind: "readied", Reactor: "o", Key: "bolt"},
			{ID: "duel", Kind: "contest", Contest: "c", Reactor: "o"},
		},
		Fighters: map[string]Fighter{"r": {InTurn: true}, "o": {}, "t": {}, "d": {Defeated: true}},
	}
}

type waitCase struct {
	name, kind, roller string
	request            proto.Message
	change             func(*Scene)
	want               bool
}

// with changes one fighter of the scene.
func with(id string, f Fighter) func(*Scene) { return func(s *Scene) { s.Fighters[id] = f } }

// windows replaces the open windows.
func windows(w ...Window) func(*Scene) { return func(s *Scene) { s.Windows = w } }

func status(v string) func(*Scene) { return func(s *Scene) { s.Status = v } }

func attack(change func(*playv1.RollAttackRequest)) *playv1.RollAttackRequest {
	req := &playv1.RollAttackRequest{AttackerId: "r", TargetId: "t"}
	if change != nil {
		change(req)
	}
	return req
}

func cast(caster, target string) *playv1.CastSpellRequest {
	return &playv1.CastSpellRequest{CasterId: caster, SpellKey: "bolt", Targets: []*playv1.SpellTarget{{CombatantId: target}}}
}

func kept(t *testing.T, m proto.Message) proto.Message {
	t.Helper()
	a, err := anypb.New(m)
	if err != nil {
		t.Fatalf("anypb.New() error = %v", err)
	}
	return a
}

func checkWaits(t *testing.T, cases []waitCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			b, err := proto.Marshal(tc.request)
			if err != nil {
				t.Fatalf("Marshal() error = %v", err)
			}
			s := waitScene()
			if tc.change != nil {
				tc.change(&s)
			}
			if got, decided := Waits(tc.kind, b, tc.roller, s); got != tc.want || !decided {
				t.Errorf("Waits() = %v, %v; want %v", got, decided, tc.want)
			}
		})
	}
}

func TestAnAttackQuestionWaitsWhileTheAttackCanBeMade(t *testing.T) {
	t.Parallel()
	const w = "weapon_attack"
	offered := attack(func(r *playv1.RollAttackRequest) { r.OpportunityOfferId = "OFFER" })
	caught := attack(func(r *playv1.RollAttackRequest) { r.CatchWindowId = "W" })
	reaction := attack(func(r *playv1.RollAttackRequest) { r.AsReaction = true })
	checkWaits(t, []waitCase{
		{"a common attack", w, "r", attack(nil), nil, true},
		{"the target is hidden or in the fog", w, "r", attack(nil), with("t", Fighter{}), true},
		{"the target is a player's character at 0", w, "r", attack(nil), with("t", Fighter{Down: true}), true},
		{"the target is defeated", w, "r", attack(func(r *playv1.RollAttackRequest) { r.TargetId = "D" }), nil, false},
		{"the target left", w, "r", attack(func(r *playv1.RollAttackRequest) { r.TargetId = "x" }), nil, false},
		{"the roller is down", w, "r", attack(nil), with("r", Fighter{Down: true}), false},
		{"the roller cannot act", w, "r", attack(nil), with("r", Fighter{CannotAct: true}), false},
		{"a reaction of one that cannot act", w, "r", reaction, with("r", Fighter{CannotAct: true}), true},
		{"a reaction of one that is down", w, "r", reaction, with("r", Fighter{Down: true}), false},
		{"a free reaction whose roller is on turn", w, "r", reaction, nil, false},
		{"a free reaction whose roller is off the turn", w, "o", reaction, nil, true},
		{"the roller is defeated", w, "d", attack(nil), nil, false},
		{"the roller left", w, "x", attack(nil), nil, false},
		{"its offer waits", w, "r", offered, nil, true},
		{"its offer is over", w, "r", offered, func(s *Scene) { s.Offers = nil }, false},
		{"its window is open", w, "r", caught, nil, true},
		{"its window closed", w, "r", caught, func(s *Scene) { s.Windows = nil }, false},
		{"another window closed", w, "r", attack(nil), func(s *Scene) { s.Windows = nil }, true},
		{"the combat ended", w, "r", attack(nil), status("ended"), false},
		{"a creature's, the combat ended", w, "r", offered, status("ended"), false},
	})
}

func TestASpellAttackQuestionWaitsWhileTheSpellCanBeCast(t *testing.T) {
	t.Parallel()
	const k = "spell_attack"
	noWindow := func(s *Scene) { s.Windows = nil }
	checkWaits(t, []waitCase{
		{"an own-turn cast", k, "r", cast("r", "t"), noWindow, true},
		{"the target is defeated", k, "r", cast("r", "d"), nil, false},
		{"the target left", k, "r", cast("r", "x"), nil, false},
		{"the caster cannot act", k, "r", cast("r", "t"), with("r", Fighter{InTurn: true, CannotAct: true}), false},
		{"a release with its window open", k, "o", cast("o", "t"), nil, true},
		{"a release with its window closed", k, "o", cast("o", "t"), noWindow, false},
		{"a window of another spell", k, "o", cast("o", "t"), func(s *Scene) { s.Windows = []Window{{Kind: "readied", Reactor: "o", Key: "other"}} }, false},
	})
}

func TestAQuestionOfAWindowWaitsWhileItsWindowIsOpen(t *testing.T) {
	t.Parallel()
	noWindow := func(s *Scene) { s.Windows = nil }
	handed := func(s *Scene) {
		for i := range s.Windows {
			s.Windows[i].MasterOnly = true
		}
	}
	checkWaits(t, []waitCase{
		{"a concentration save", "concentration_save", "r", &playv1.ResolveConcentrationSaveRequest{WindowId: "W"}, nil, true},
		{"its concentration save window closed", "concentration_save", "r", &playv1.ResolveConcentrationSaveRequest{WindowId: "w"}, noWindow, false},
		{"an effect's save", "effect_save", "r", &playv1.RollEffectSaveRequest{WindowId: "w"}, nil, true},
		{"another window of the kind", "effect_save", "r", &playv1.RollEffectSaveRequest{WindowId: "x"}, nil, false},
		{"a Counterspell", "counterspell_check", "r", &playv1.AnswerReactionRequest{WindowId: "w"}, nil, true},
		{"its Counterspell window closed", "counterspell_check", "r", &playv1.AnswerReactionRequest{WindowId: "w"}, noWindow, false},
		{"a rider's mount save", "mount_save", "r", &playv1.RollMountSaveRequest{RiderId: "R"}, nil, true},
		{"another rider's", "mount_save", "o", &playv1.RollMountSaveRequest{RiderId: "o"}, nil, false},
		{"a request of no window", "effect_save", "r", &playv1.RollEffectSaveRequest{}, noWindow, true},
		{"a concentration save left to the master", "concentration_save", "r", &playv1.ResolveConcentrationSaveRequest{WindowId: "w"}, handed, false},
		{"an effect's save left to the master", "effect_save", "r", &playv1.RollEffectSaveRequest{WindowId: "w"}, handed, false},
		{"a mount save left to the master", "mount_save", "r", &playv1.RollMountSaveRequest{RiderId: "r"}, handed, false},
		{"the master's own roll of a save left to them", "effect_save", "r", &playv1.RollEffectSaveRequest{WindowId: "w"}, func(s *Scene) {
			handed(s)
			s.ByMaster = true
		}, true},
		{"a window of another reactor", "effect_save", "o", &playv1.RollEffectSaveRequest{WindowId: "w"}, nil, false},
	})
}

func TestTheOtherQuestionsWaitForWhatTheirRollIsFor(t *testing.T) {
	t.Parallel()
	answer := kept(t, &playv1.RespondContestRequest{ContestId: "C"})
	start := kept(t, &playv1.StartContestRequest{TargetId: "t"})
	noWindow := func(s *Scene) { s.Windows = nil }
	save := &playv1.RollDeathSaveRequest{CombatantId: "r"}
	escape := kept(t, &playv1.StartContestRequest{Purpose: playv1.ContestPurpose_CONTEST_PURPOSE_ESCAPE})
	search := &playv1.SearchForTrapsRequest{}
	checkWaits(t, []waitCase{
		{"the defender's answer", "contest_check", "o", answer, nil, true},
		{"the defender's contest is over", "contest_check", "o", answer, noWindow, false},
		{"another contest's window is open", "contest_check", "o", answer, windows(Window{ID: "duel", Kind: "contest", Contest: "other", Reactor: "o"}), false},
		{"the defender's roll was left to the master", "contest_check", "o", answer, windows(Window{ID: "duel", Kind: "contest", Contest: "c"}), false},
		{"the master's own roll of a defense left to them", "contest_check", "o", answer, func(s *Scene) {
			s.Windows, s.ByMaster = []Window{{ID: "duel", Kind: "contest", Contest: "c"}}, true
		}, true},
		{"the master's question once the contest is over", "contest_check", "o", answer, func(s *Scene) {
			s.Windows, s.ByMaster = nil, true
		}, false},
		{"the contest waits for another one", "contest_check", "o", answer, windows(Window{ID: "duel", Kind: "contest", Contest: "c", Reactor: "r"}), false},
		{"an escape of a grappled creature", "contest_check", "r", escape, with("r", Fighter{InTurn: true, Grappled: true}), true},
		{"the grapple it escapes is over", "contest_check", "r", escape, nil, false},
		{"the initiator's contest", "contest_check", "r", start, noWindow, true},
		{"the initiator's target fell", "contest_check", "r", start, with("t", Fighter{Defeated: true}), false},
		{"the initiator is down", "contest_check", "r", start, with("r", Fighter{Down: true}), false},
		{"a death save", "death_save", "r", save, with("r", Fighter{Down: true, Dying: true}), true},
		{"the character is up again", "death_save", "r", save, nil, false},
		{"an initiative in the set-up", "initiative", "", &playv1.SubmitInitiativeRequest{}, status("setup"), true},
		{"an initiative once the combat runs", "initiative", "", &playv1.SubmitInitiativeRequest{}, nil, false},
		{"a scene check in the set-up", "scene_check", "", &playv1.RollSceneCheckRequest{}, status("setup"), true},
		{"a group check", "group_check", "", &playv1.RollGroupCheckRequest{}, nil, true},
		{"a Hide", "hide_check", "r", &playv1.RollAttackRequest{}, noWindow, true},
		{"a trap search of a turn", "trap_search", "r", search, noWindow, true},
		{"a trap search out of the combat", "trap_search", "", search, nil, true},
		{"a Hide of one that is down", "hide_check", "r", search, with("r", Fighter{InTurn: true, Down: true}), false},
		{"a trap search of one that cannot act", "trap_search", "r", search, with("r", Fighter{InTurn: true, CannotAct: true}), false},
		{"a Hide off the turn", "hide_check", "o", search, nil, false},
		{"a scene check of one that cannot act", "scene_check", "r", &playv1.RollSceneCheckRequest{}, with("r", Fighter{CannotAct: true}), true},
		{"a hint try of one that is down", "hint_try", "r", &playv1.TryPuzzleHintRequest{}, with("r", Fighter{Down: true}), true},
	})
}

// A request that does not read names nothing, so its question stays.
func TestAQuestionWithAnUnreadableRequestStays(t *testing.T) {
	t.Parallel()
	for _, k := range []string{"weapon_attack", "spell_attack", "concentration_save", "effect_save", "counterspell_check", "mount_save", "contest_check"} {
		if waits, decided := Waits(k, []byte{0xff}, "r", waitScene()); !waits || !decided {
			t.Errorf("kind %q: Waits() = %v, %v; want the question kept", k, waits, decided)
		}
	}
}
