package play

import (
	"testing"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	campaignsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/campaigns/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// What the release of a readied action rolls, as the answer tells it (#938): the effect's dice the table types, the attack roll,
// the pending damage and the cast the answer carries, and what the player is busy with while the window is marked.

// physicalRelease readies Toren's attack at a table with physical dice, puts Bless on him, and fires: the window his player answers.
func physicalRelease(t *testing.T) (*armed, *playv1.Encounter, *playv1.ReactionWindow) {
	t.Helper()
	a := newArmed(t)
	a.forceDice(t, campaignsv1.DiceMode_DICE_MODE_PHYSICAL)
	e := a.readyThenPass(t, nil)
	a.mustAddEffect(t, e, blessKey, []string{"Toren"}, a.rounds(t, 10, "Toren"))
	w := a.mustFire(t, e, "Toren")
	return a, e, w
}

// physicalSpellRelease is physicalRelease with the spell attack Pensantus readies (Fire Bolt, a pair of d20: a foe stands
// next to him), Bless on him.
func physicalSpellRelease(t *testing.T) (*armed, *playv1.Encounter, *playv1.ReactionWindow) {
	t.Helper()
	a := newCasters(t)
	a.forceDice(t, campaignsv1.DiceMode_DICE_MODE_PHYSICAL)
	e := a.readyForRelease(t, fireBolt, 0, "Goblin")
	a.mustAddEffect(t, e, blessKey, []string{"Pensantus"}, a.rounds(t, 10, "Pensantus"))
	w := a.mustFire(t, e, "Pensantus")
	return a, e, w
}

func withExtra(faces ...int32) func(*playv1.AnswerReactionRequest) {
	return func(r *playv1.AnswerReactionRequest) { r.ExtraDieFaces = faces }
}

type blessedRelease struct {
	name   string
	ready  func(t *testing.T) (*armed, *playv1.Encounter, *playv1.ReactionWindow)
	roll   func(*playv1.AnswerReactionRequest)
	player func(a *armed) *user
}

func blessedReleases() []blessedRelease {
	caio, ana := func(a *armed) *user { return a.caio }, func(a *armed) *user { return a.ana }
	master := func(a *armed) *user { return a.master }
	return []blessedRelease{
		{"a weapon attack by the player", physicalRelease, useTyped(15), caio},
		{"a weapon attack by the master", physicalRelease, useTyped(15), master},
		{"a spell attack by the player", physicalSpellRelease, useFaces(nil, 15, 15), ana},
		{"a spell attack by the master", physicalSpellRelease, useFaces(nil, 15, 15), master},
	}
}

// The die an effect adds (Bless) typed on the release reaches the attack: the roll lists it and the answer carries that roll.
func TestTheReleaseOfAReadiedAttackTakesTheDiceAnEffectAdds(t *testing.T) {
	t.Parallel()
	for _, row := range blessedReleases() {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()
			a, e, w := row.ready(t)
			res := a.mustAnswer(t, row.player(a), e, w.GetId(), func(r *playv1.AnswerReactionRequest) {
				row.roll(r)
				withExtra(3)(r)
			})
			extra := res.GetAttackRoll().GetD20().GetExtraDice()
			if len(extra) != 1 || extra[0].GetFace() != 3 || extra[0].GetFaces() != 4 || extra[0].GetSign() != 1 {
				t.Errorf("the extra dice of the released roll = %v, want one +d4 showing 3", extra)
			}
		})
	}
}

// A typed die that is missing or does not fit is refused: the window stays open and nothing is spent.
func TestAReleaseWithAWrongEffectDieIsRefusedAndSpendsNothing(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		faces []int32
		says  string
	}{
		"the die missing": {nil, "the roll takes 1 more die(s): type their faces in extra_die_faces"},
		"a 5 on a d4":     {[]int32{5}, "extra_die_faces[0] must be 1 to 4"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, e, w := physicalRelease(t)
			before := a.stateSnapshot(t)
			_, err := a.answerReaction(t, a.caio, e, w.GetId(), func(r *playv1.AnswerReactionRequest) {
				useTyped(15)(r)
				withExtra(c.faces...)(r)
			})
			wantRefusal(t, name, err, connect.CodeInvalidArgument, c.says)
			if !a.readiedOpen(t, "Toren") || a.readiedStatus(t, "Toren") != readiedWaiting {
				t.Errorf("the window is open %v and the row %q, want open and waiting", a.readiedOpen(t, "Toren"), a.readiedStatus(t, "Toren"))
			}
			if after := a.stateSnapshot(t); after != before {
				t.Errorf("the refusal changed the state:\nbefore:\n%s\nafter:\n%s", before, after)
			}
		})
	}
}

// The master releases a readied spell attack with the faces the player rolled at the table.
func TestTheMasterReleasesAReadiedSpellAttackWithTypedFaces(t *testing.T) {
	t.Parallel()
	a := newCasters(t)
	a.forceDice(t, campaignsv1.DiceMode_DICE_MODE_PHYSICAL)
	e := a.readyForRelease(t, fireBolt, 0, "Goblin")
	w := a.mustFire(t, e, "Pensantus")
	res := a.mustAnswer(t, a.master, e, w.GetId(), useFaces(nil, 12, 3))
	if !res.GetResult().GetUsed() || a.readiedStatus(t, "Pensantus") != readiedFired {
		t.Fatalf("the use's result = %v, row %q", res.GetResult(), a.readiedStatus(t, "Pensantus"))
	}
	a.wantFaces(t, e, []int32{12, 3})
}

// The extra dice are refused where the answer rolls no attack, and the refusal leaves the window and the row as they were.
func TestTheDiceAnEffectAddsAreRefusedWhereTheAnswerRollsNoAttack(t *testing.T) {
	t.Parallel()
	rows := []struct {
		name  string
		setup func(t *testing.T) (*armed, *playv1.Encounter, *playv1.ReactionWindow, *user, string)
		set   func(*playv1.AnswerReactionRequest)
	}{
		{"a pass", func(t *testing.T) (*armed, *playv1.Encounter, *playv1.ReactionWindow, *user, string) {
			t.Helper()
			a, e, w := physicalRelease(t)
			return a, e, w, a.caio, "Toren"
		}, func(r *playv1.AnswerReactionRequest) {
			r.Answer = playv1.ReactionChoice_REACTION_CHOICE_PASS
			withExtra(3)(r)
		}},
		{"a readied cast", func(t *testing.T) (*armed, *playv1.Encounter, *playv1.ReactionWindow, *user, string) {
			t.Helper()
			a := newCasters(t)
			e := a.readyForRelease(t, magicMissileSpell, 1, "Capitão Goblin")
			w := a.mustFire(t, e, "Pensantus")
			return a, e, w, a.ana, "Pensantus"
		}, func(r *playv1.AnswerReactionRequest) {
			useSpellAnswer(r)
			withExtra(3)(r)
		}},
		{"another readied action", func(t *testing.T) (*armed, *playv1.Encounter, *playv1.ReactionWindow, *user, string) {
			t.Helper()
			a := newArmed(t)
			e := a.threeAndAGoblin(t)
			a.mustReady(t, a.caio, &playv1.ReadyActionRequest{
				CampaignId: a.campaignID, EncounterId: e.GetId(), CombatantId: a.id(t, "Toren"), IdempotencyKey: newKey(),
				TriggerText: readyTrigger, Kind: playv1.ReadiedKind_READIED_KIND_OTHER, ActionKey: "standard:dodge",
			})
			e = a.mustEndTurn(t, a.master, e)
			w := a.mustFire(t, e, "Toren")
			return a, e, w, a.caio, "Toren"
		}, func(r *playv1.AnswerReactionRequest) {
			r.Answer = playv1.ReactionChoice_REACTION_CHOICE_USE
			withExtra(3)(r)
		}},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()
			a, e, w, by, who := row.setup(t)
			before := a.stateSnapshot(t)
			_, err := a.answerReaction(t, by, e, w.GetId(), row.set)
			if connect.CodeOf(err) != connect.CodeInvalidArgument {
				t.Fatalf("extra_die_faces on %s: error = %v, want invalid_argument", row.name, err)
			}
			if !a.readiedOpen(t, who) || a.readiedStatus(t, who) != readiedWaiting {
				t.Errorf("the window is open %v and the row %q, want open and waiting", a.readiedOpen(t, who), a.readiedStatus(t, who))
			}
			if after := a.stateSnapshot(t); after != before {
				t.Errorf("the refusal changed the state:\nbefore:\n%s\nafter:\n%s", before, after)
			}
		})
	}
}

// A window that is not a readied one refuses the dice too: an answer never drops what it carries.
func TestTheDiceAnEffectAddsAreRefusedOnAnotherKindOfWindow(t *testing.T) {
	t.Parallel()
	r, re := reactorFight(t, rogueFive)
	hit := r.mustAttack(t, r.master, re, "Goblin", sword, "Reator", d20(15))
	r.mustDamage(t, r.master, re, hit.GetPendingDamage().GetId(), typedDamage(6))
	w := r.windowOf(t, r.ana, playv1.ReactionKind_REACTION_KIND_UNCANNY_DODGE)
	if w == nil {
		t.Fatal("the rogue has no Uncanny Dodge window")
	}
	before := r.stateSnapshot(t)
	_, err := r.answerReaction(t, r.ana, re, w.GetId(), func(req *playv1.AnswerReactionRequest) {
		req.Answer = playv1.ReactionChoice_REACTION_CHOICE_USE
		withExtra(3)(req)
	})
	if connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Fatalf("extra_die_faces on an Uncanny Dodge window: error = %v, want invalid_argument", err)
	}
	if r.windowOf(t, r.ana, playv1.ReactionKind_REACTION_KIND_UNCANNY_DODGE) == nil {
		t.Error("the refusal closed the window")
	}
	if after := r.stateSnapshot(t); after != before {
		t.Errorf("the refusal changed the state:\nbefore:\n%s\nafter:\n%s", before, after)
	}
}

// The answer of a release carries the roll the attack made and the pending damage of a hit: the weapon attack of a readied
// attack, and the spell attack a readied cantrip holds.
func TestTheAnswerOfAReleaseCarriesTheAttackRollAndTheDamageItOwes(t *testing.T) {
	t.Parallel()
	rows := []struct {
		name  string
		ready func(t *testing.T) (*armed, *playv1.Encounter, *playv1.ReactionWindow, *user)
		by    func(face int32) func(*playv1.AnswerReactionRequest)
	}{
		{"a weapon attack", func(t *testing.T) (*armed, *playv1.Encounter, *playv1.ReactionWindow, *user) {
			t.Helper()
			a := newArmed(t)
			e := a.readyThenPass(t, nil)
			w := a.mustFire(t, e, "Toren")
			return a, e, w, a.caio
		}, useTyped},
		{"a spell attack", func(t *testing.T) (*armed, *playv1.Encounter, *playv1.ReactionWindow, *user) {
			t.Helper()
			a := newCasters(t)
			e := a.readyForRelease(t, fireBolt, 0, "Goblin")
			w := a.mustFire(t, e, "Pensantus")
			return a, e, w, a.ana
		}, func(face int32) func(*playv1.AnswerReactionRequest) {
			return useFaces(nil, face, face) // a pair: the spell attack's nearby foe asks for two d20
		}},
	}
	for _, row := range rows {
		for _, hit := range []bool{true, false} {
			face, name := int32(2), row.name+" that misses"
			if hit {
				face, name = 15, row.name+" that hits"
			}
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				a, e, w, by := row.ready(t)
				wantReleasedAttack(t, a.mustAnswer(t, by, e, w.GetId(), row.by(face)), face, hit)
			})
		}
	}
}

// wantReleasedAttack checks what the answer of a released attack carries: the roll of the typed face and, on a hit, the
// damage it owes.
func wantReleasedAttack(t *testing.T, res *playv1.AnswerReactionResponse, face int32, hit bool) {
	t.Helper()
	roll := res.GetAttackRoll()
	if faces := roll.GetD20().GetFaces(); len(faces) == 0 || faces[0] != face {
		t.Fatalf("the answer's attack roll = %v, want the roll of the typed %d", roll, face)
	}
	if roll.GetAttackerId() == "" || roll.GetTargetId() == "" {
		t.Errorf("the roll names no attacker or target: %v", roll)
	}
	if (roll.GetOutcome() == playv1.AttackOutcome_ATTACK_OUTCOME_HIT) != hit {
		t.Errorf("outcome = %v with hit %v", roll.GetOutcome(), hit)
	}
	wantOwedDamage(t, res, hit)
	if res.GetCast() != nil {
		t.Errorf("a released attack carries a cast: %v", res.GetCast())
	}
}

func wantOwedDamage(t *testing.T, res *playv1.AnswerReactionResponse, hit bool) {
	t.Helper()
	p := res.GetPendingDamage()
	if (p != nil) != hit {
		t.Errorf("pending damage = %v with hit %v", p, hit)
	}
	if hit && p.GetId() == "" {
		t.Error("the pending damage has no id to roll")
	}
}

// A readied cast answers with the cast, and no attack roll or damage.
func TestTheAnswerOfAReadiedCastCarriesTheCast(t *testing.T) {
	t.Parallel()
	a := newCasters(t)
	e := a.readyForRelease(t, magicMissileSpell, 1, "Capitão Goblin")
	w := a.mustFire(t, e, "Pensantus")
	res := a.mustAnswer(t, a.ana, e, w.GetId(), withTargets(darts(a, t, "Capitão Goblin", 3)))
	if res.GetCast() == nil || res.GetCast().GetSpellKey() != magicMissileSpell {
		t.Errorf("the answer's cast = %v, want the Magic Missile", res.GetCast())
	}
	if res.GetAttackRoll() != nil || res.GetPendingDamage() != nil {
		t.Errorf("a released cast carries an attack roll %v or a pending damage %v", res.GetAttackRoll(), res.GetPendingDamage())
	}
}

// A pass rolls nothing: the answer carries none of it.
func TestTheAnswerOfAPassCarriesNoRoll(t *testing.T) {
	t.Parallel()
	a := newArmed(t)
	e := a.readyThenPass(t, nil)
	w := a.mustFire(t, e, "Toren")
	res := a.mustAnswer(t, a.caio, e, w.GetId(), func(r *playv1.AnswerReactionRequest) { r.Answer = playv1.ReactionChoice_REACTION_CHOICE_PASS })
	if res.GetAttackRoll() != nil || res.GetPendingDamage() != nil || res.GetCast() != nil {
		t.Errorf("a pass carries %v, %v, %v", res.GetAttackRoll(), res.GetPendingDamage(), res.GetCast())
	}
}

// A readied attack that hits off its readier's turn owes damage: the readier's player rolls it, and so does the master.
func TestTheDamageOfAReadiedHitIsRolledOffTheReadiersTurn(t *testing.T) {
	t.Parallel()
	for _, who := range []string{"the readier's player", "the master"} {
		t.Run(who, func(t *testing.T) {
			t.Parallel()
			a := newArmed(t)
			e := a.readyThenPass(t, nil)
			w := a.mustFire(t, e, "Toren")
			res := a.mustAnswer(t, a.caio, e, w.GetId(), useTyped(15))
			p := res.GetPendingDamage()
			if p.GetId() == "" {
				t.Fatalf("the hit owes no damage: %v", res)
			}
			u := a.caio
			if who == "the master" {
				u = a.master
			}
			if _, err := a.damage(t, u, e, p.GetId(), typedDamage(6)); err != nil {
				t.Fatalf("RollDamage by %s off Toren's turn: %v", who, err)
			}
		})
	}
}

func (a *armed) markBusy(t *testing.T, u *user, e *playv1.Encounter, windowID string, busy playv1.ReactionBusy) error {
	t.Helper()
	_, err := u.combat.MarkReactionRolling(t.Context(), connect.NewRequest(&playv1.MarkReactionRollingRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), WindowId: windowID, Busy: busy,
	}))
	return err
}

// wantBusy checks what the master and the reactor's player read of the mark: what the player is busy with, that the
// window is marked while that is named, and how long the wait has run.
func (a *armed) wantBusy(t *testing.T, when string, busy playv1.ReactionBusy, waitedMs int64) {
	t.Helper()
	for _, u := range []*user{a.master, a.ana} {
		win := a.windowOf(t, u, kindReadied)
		if win == nil {
			t.Fatalf("%s: %s reads no READIED window", when, u.id)
		}
		marked := busy != playv1.ReactionBusy_REACTION_BUSY_UNSPECIFIED
		if win.GetBusy() != busy || win.GetRolling() != marked || (marked && win.GetWaitedMs() != waitedMs) {
			t.Errorf("%s: %s reads busy %v, rolling %v, waited %d ms; want %v, %v and %d", when, u.id, win.GetBusy(), win.GetRolling(), win.GetWaitedMs(), busy, marked, waitedMs)
		}
	}
}

// What the player is busy with is kept beside the mark: a mark that names nothing is the map, a change of it updates it
// without moving the wait, and the clear takes both off. The master and the reactor's player read it; another player reads
// no window.
func TestTheMarkOfAReadiedWindowKeepsWhatThePlayerIsBusyWith(t *testing.T) {
	t.Parallel()
	a := newCasters(t)
	e := a.readyForRelease(t, magicMissileSpell, 1, "Capitão Goblin")
	w := a.mustFire(t, e, "Pensantus")
	const (
		unspecified = playv1.ReactionBusy_REACTION_BUSY_UNSPECIFIED
		onMap       = playv1.ReactionBusy_REACTION_BUSY_MAP
		onDice      = playv1.ReactionBusy_REACTION_BUSY_DICE
	)
	mark := func(busy playv1.ReactionBusy) {
		t.Helper()
		if err := a.markBusy(t, a.ana, e, w.GetId(), busy); err != nil {
			t.Fatalf("the mark of %v: %v", busy, err)
		}
	}
	a.wantBusy(t, "before any mark", unspecified, 0)
	mark(unspecified) // an old client names nothing
	a.wantBusy(t, "a mark that names nothing", onMap, 0)
	a.h.clock.advance(5 * time.Second)
	mark(onDice)
	a.wantBusy(t, "the switch to the dice, the wait counted from the first mark", onDice, 5000)
	a.h.clock.advance(2 * time.Second)
	mark(onMap)
	a.wantBusy(t, "the switch back", onMap, 7000)
	if err := a.clearRolling(t, a.ana, e, w.GetId()); err != nil {
		t.Fatalf("the clear: %v", err)
	}
	a.wantBusy(t, "after the clear", unspecified, 0)
	if got := a.windowOf(t, a.caio, kindReadied); got != nil {
		t.Errorf("another player reads the window %v", got)
	}
}

// A release whose roll a reaction window holds has rolled nothing: the answer carries no attack roll and no damage.
func TestTheReleaseHeldByAReactionWindowCarriesNoRoll(t *testing.T) {
	t.Parallel()
	for name, build := range map[string]func(t *testing.T) (*armed, *playv1.Encounter){
		"Cutting Words": func(t *testing.T) (*armed, *playv1.Encounter) {
			t.Helper()
			return reactorFight(t, loreBard)
		},
		"Protection": func(t *testing.T) (*armed, *playv1.Encounter) {
			t.Helper()
			return protectionFight(t, protector())
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, e := build(t)
			a.readyGoblinAttack(t, e)
			e = a.mustEndTurn(t, a.master, e)
			w := a.mustFire(t, e, "Goblin")
			key := newKey()
			release := func() *playv1.AnswerReactionResponse {
				t.Helper()
				return a.mustAnswer(t, a.master, e, w.GetId(), func(r *playv1.AnswerReactionRequest) {
					useTyped(15)(r)
					r.CreatureIds, r.IdempotencyKey = []string{a.id(t, "Toren")}, key
				})
			}
			for what, res := range map[string]*playv1.AnswerReactionResponse{"the release": release(), "its retry": release()} {
				if res.GetAttackRoll() != nil || res.GetPendingDamage() != nil || res.GetResult().GetUsed() {
					t.Errorf("%s = roll %v, damage %v, used %v; want none while the roll waits", what, res.GetAttackRoll(), res.GetPendingDamage(), res.GetResult().GetUsed())
				}
			}
		})
	}
}

// A release sent again under its key answers with the same attack roll, damage and cast.
func TestARetriedReleaseAnswersTheSame(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		ready func(t *testing.T) (*armed, *playv1.Encounter, *playv1.ReactionWindow, *user)
		set   func(t *testing.T, a *armed) func(*playv1.AnswerReactionRequest)
	}{
		"an attack": {func(t *testing.T) (*armed, *playv1.Encounter, *playv1.ReactionWindow, *user) {
			t.Helper()
			a := newArmed(t)
			e := a.readyThenPass(t, nil)
			w := a.mustFire(t, e, "Toren")
			return a, e, w, a.caio
		}, func(*testing.T, *armed) func(*playv1.AnswerReactionRequest) { return useTyped(15) }},
		"a cast": {func(t *testing.T) (*armed, *playv1.Encounter, *playv1.ReactionWindow, *user) {
			t.Helper()
			a := newCasters(t)
			e := a.readyForRelease(t, magicMissileSpell, 1, "Capitão Goblin")
			w := a.mustFire(t, e, "Pensantus")
			return a, e, w, a.ana
		}, func(t *testing.T, a *armed) func(*playv1.AnswerReactionRequest) {
			t.Helper()
			return withTargets(darts(a, t, "Capitão Goblin", 3))
		}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, e, w, by := c.ready(t)
			set, key := c.set(t, a), newKey()
			release := func() *playv1.AnswerReactionResponse {
				t.Helper()
				return a.mustAnswer(t, by, e, w.GetId(), func(r *playv1.AnswerReactionRequest) {
					set(r)
					r.IdempotencyKey = key
				})
			}
			first, again := release(), release()
			if first.GetAttackRoll() == nil && first.GetCast() == nil {
				t.Fatalf("the release answered with neither a roll nor a cast: %v", first)
			}
			if !proto.Equal(first.GetAttackRoll(), again.GetAttackRoll()) || !proto.Equal(first.GetCast(), again.GetCast()) ||
				!proto.Equal(first.GetPendingDamage(), again.GetPendingDamage()) {
				t.Errorf("the retry = %v, %v, %v; want %v, %v, %v", again.GetAttackRoll(), again.GetCast(), again.GetPendingDamage(),
					first.GetAttackRoll(), first.GetCast(), first.GetPendingDamage())
			}
		})
	}
}

// On a window that is not a readied one the mark is a die: what the client says it is busy with is not kept.
func TestTheMarkOfAnotherKindOfWindowNamesNoBusy(t *testing.T) {
	t.Parallel()
	r, re := reactorFight(t, rogueFive)
	hit := r.mustAttack(t, r.master, re, "Goblin", sword, "Reator", d20(15))
	r.mustDamage(t, r.master, re, hit.GetPendingDamage().GetId(), typedDamage(6))
	w := r.windowOf(t, r.ana, playv1.ReactionKind_REACTION_KIND_UNCANNY_DODGE)
	if w == nil {
		t.Fatal("the rogue has no Uncanny Dodge window")
	}
	for _, busy := range []playv1.ReactionBusy{playv1.ReactionBusy_REACTION_BUSY_UNSPECIFIED, playv1.ReactionBusy_REACTION_BUSY_DICE} {
		if err := r.markBusy(t, r.ana, re, w.GetId(), busy); err != nil {
			t.Fatalf("the mark of %v: %v", busy, err)
		}
		for _, u := range []*user{r.master, r.ana} {
			got := r.windowOf(t, u, playv1.ReactionKind_REACTION_KIND_UNCANNY_DODGE)
			if !got.GetRolling() || got.GetBusy() != playv1.ReactionBusy_REACTION_BUSY_UNSPECIFIED {
				t.Errorf("after the mark of %v: rolling %v, busy %v; want rolling and no busy", busy, got.GetRolling(), got.GetBusy())
			}
		}
	}
}

// A busy the enum does not have is refused and changes nothing.
func TestAMarkWithAnUnknownBusyIsRefused(t *testing.T) {
	t.Parallel()
	a := newCasters(t)
	e := a.readyForRelease(t, magicMissileSpell, 1, "Capitão Goblin")
	w := a.mustFire(t, e, "Pensantus")
	if err := a.markBusy(t, a.ana, e, w.GetId(), playv1.ReactionBusy(7)); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Errorf("busy 7: error = %v, want invalid_argument", err)
	}
	a.wantBusy(t, "after the refused mark", playv1.ReactionBusy_REACTION_BUSY_UNSPECIFIED, 0)
}
