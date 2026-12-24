package play

import (
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// A group check asked of a character whose part of the round is over waits for its question while the round turns: no end of a turn
// is Toren's, so none drops it (RN-31). The character's next roll drops the question of the earlier round and takes the Inspiration it
// spent back first, so that the same roll may spend it.

// spendOnGroup rolls Toren's group check in the app, spending the Inspiration or not.
func (f *favorFight) spendOnGroup(t *testing.T, checkID string, spend bool, faces ...int) *playv1.RollGroupCheckResponse {
	t.Helper()
	f.h.roller.queue(faces...)
	res, err := f.caio.contests.RollGroupCheck(t.Context(), connect.NewRequest(&playv1.RollGroupCheckRequest{
		CampaignId: f.campaignID, IdempotencyKey: newKey(), GroupCheckId: checkID, Roll: rollIn(), SpendFavor: spend,
	}))
	if err != nil {
		t.Fatalf("RollGroupCheck(spend %v) error = %v", spend, err)
	}
	return res.Msg
}

// torenGroupCheck asks a group check of Toren alone.
func (f *favorFight) torenGroupCheck(t *testing.T) string {
	t.Helper()
	return f.mustRequestGroup(t, func(r *playv1.RequestGroupCheckRequest) { r.CharacterIds = []string{f.toren.GetId()} }).GetId()
}

// turnRoundTo ends turns, as the master, until the label's part of a later round.
func (f *favorFight) turnRoundTo(t *testing.T, label string) {
	t.Helper()
	round := f.get(t, f.master).GetRound()
	for range 8 {
		now := f.get(t, f.master)
		if now.GetRound() > round && now.GetCurrentCombatantId() == f.id(t, label) {
			return
		}
		f.mustEndTurn(t, f.master, f.e)
	}
	t.Fatalf("%s never came on turn in a later round", label)
}

// roundOverRoll is the question a roll asks: by a die Toren holds, or by his Lucky trait on two 1s.
type roundOverRoll struct {
	name  string
	die   bool
	ones  []int
	plain []int // the d20 of the next roll without the Inspiration
	spent []int // the d20s of the next roll with it
}

var roundOverRolls = []roundOverRoll{
	{"a Bardic die", true, []int{2, 3}, []int{7}, []int{7, 9}},
	{"a Lucky 1", false, []int{1, 1}, []int{7}, []int{7, 9}},
}

func TestAQuestionOfAnEarlierRoundGoesWithTheNextRollAndGivesTheInspirationBack(t *testing.T) {
	t.Parallel()
	for _, q := range roundOverRolls {
		for _, spend := range []bool{false, true} {
			t.Run(q.name+map[bool]string{false: ", the next roll plain", true: ", the next roll spending it"}[spend], func(t *testing.T) {
				t.Parallel()
				q.run(t, spend)
			})
		}
	}
}

func (q roundOverRoll) run(t *testing.T, spend bool) {
	t.Helper()
	f := newHalflingFavorFight(t)
	f.mustEndTurn(t, f.master, f.e) // Toren's part of the round is over
	if q.die {
		f.giveCombatantDie(t, "Toren", f.e)
	}
	f.give(t, f.toren)
	check := f.torenGroupCheck(t)
	old := f.spendOnGroup(t, check, true, q.ones...).GetHeldRollOffer().GetHoldId()
	if old == "" || f.favorHolds(t) {
		t.Fatalf("the check asked %q (Inspiration there %v), want a question with the Inspiration spent", old, f.favorHolds(t))
	}
	f.turnRoundTo(t, "Toren")
	if !f.holdExists(t, old) {
		t.Fatalf("the hold %s went with the turns: the test does not reach the next roll", old)
	}

	f.mustCloseGroup(t, check)
	faces := q.plain
	if spend {
		faces = q.spent
	}
	f.spendOnGroup(t, f.torenGroupCheck(t), spend, faces...)

	if f.holdExists(t, old) {
		t.Errorf("the hold %s of the earlier round is still there", old)
	}
	if want := map[bool]int{false: 1, true: 0}[spend]; f.rows(t) != want {
		t.Errorf("Inspiration rows = %d, want %d: given back once, then spent only by a roll that asks for it", f.rows(t), want)
	}
}

// A weapon attack made as a reaction off the character's turn, with no offer and no window, cannot be made on the character's own
// turn: its question ends when that turn comes, the Inspiration goes back once, and the next attack rolls as any other.
func TestAFreeReactionsQuestionEndsWhenItsRollersTurnComes(t *testing.T) {
	t.Parallel()
	for _, q := range roundOverRolls {
		for _, spend := range []bool{false, true} {
			t.Run(q.name+map[bool]string{false: ", the next attack plain", true: ", the next attack spending it"}[spend], func(t *testing.T) {
				t.Parallel()
				q.runWeapon(t, spend)
			})
		}
	}
}

// swing is Toren's battleaxe at the Goblin with the d20 faces rolled in the app.
func (f *favorFight) swing(t *testing.T, asReaction, spend bool, faces ...int) *playv1.RollAttackResponse {
	t.Helper()
	f.h.roller.queue(faces...)
	res, err := f.attackAs(t, f.caio, f.e, "Toren", battleaxe, "Goblin", func(r *playv1.RollAttackRequest) { inAppRoll(r); r.SpendFavor = spend }, asReaction)
	if err != nil {
		t.Fatalf("RollAttack(spend %v) error = %v", spend, err)
	}
	return res
}

func (q roundOverRoll) runWeapon(t *testing.T, spend bool) {
	t.Helper()
	f := newHalflingFavorFight(t)
	f.mustEndTurn(t, f.master, f.e) // Toren is off his turn
	if q.die {
		f.giveCombatantDie(t, "Toren", f.e)
	}
	f.give(t, f.toren)
	old := f.swing(t, true, true, q.ones...).GetHeldRollOffer().GetHoldId()
	if old == "" || f.favorHolds(t) {
		t.Fatalf("the attack asked %q (Inspiration there %v), want a question with the Inspiration spent", old, f.favorHolds(t))
	}
	f.turnRoundTo(t, "Toren")
	if f.holdExists(t, old) || f.rows(t) != 1 {
		t.Fatalf("on Toren's turn the hold %s is there (%v) with %d Inspiration rows, want it gone and the one spent back", old, f.holdExists(t, old), f.rows(t))
	}

	faces := q.plain
	if spend {
		faces = q.spent
	}
	f.swing(t, false, spend, faces...)

	if f.holdExists(t, old) {
		t.Errorf("the hold %s of the earlier round is still there", old)
	}
	if want := map[bool]int{false: 1, true: 0}[spend]; f.rows(t) != want {
		t.Errorf("Inspiration rows = %d, want %d: given back once, then spent only by a roll that asks for it", f.rows(t), want)
	}
}
