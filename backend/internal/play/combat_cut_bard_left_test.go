package play

import (
	"fmt"
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// A bard who cut a roll and leaves the combat before the roll is written changes nothing about the die: it stays off the roll, the
// line is completed with it under the name the bard had, and a second bard answers as before (RN-31; SRD 5.1, "Cutting Words").

// askingBard is an enemy lore bard who is asked about damage rolls and checks too.
func askingBard(t *testing.T, a *armed, name string) *charactersv1.Character {
	t.Helper()
	sheet := &charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Full{Full: &charactersv1.FullSheet{
		BaseScores: abilities(10, 14, 12, 10, 16), RaceKey: "race:human", Classes: []*charactersv1.ClassLevel{classLevel("class:bard", 3, "subclass:lore")},
		WeaponKeys: []string{rapier}, CuttingWordsAsk: charactersv1.CuttingWordsAsk_CUTTING_WORDS_ASK_ALL,
	}}}
	res, err := a.master.characters.CreateCharacter(t.Context(), connect.NewRequest(&charactersv1.CreateCharacterRequest{
		CampaignId: a.campaignID, Kind: charactersv1.CharacterKind_CHARACTER_KIND_ENEMY, Name: name, Sheet: sheet,
	}))
	if err != nil {
		t.Fatalf("CreateCharacter(%s) error = %v", name, err)
	}
	return res.Msg.GetCharacter()
}

// askingEnemyBards is Pipo's turn against two enemy bards, Bardo and Trova, who are asked about every roll, with a Goblin next to him
// for his contest. An enemy bard can leave a running combat.
func askingEnemyBards(t *testing.T) *twoBards {
	t.Helper()
	fighter := &rulesv1.AbilityScores{Strength: 16, Dexterity: 12, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 10}
	var bardo, trova *charactersv1.Character
	a := newArmedWith(t, func(a *armed) {
		a.toren = a.caio.hero(t, a.campaignID, "Pipo", "class:fighter", "race:halfling", 2, fighter, []string{battleaxe}, nil)
		a.pens = a.ana.hero(t, a.campaignID, "Toren", "class:fighter", "race:human", 2, fighter, []string{battleaxe}, nil)
		a.bri = a.bia.hero(t, a.campaignID, "Orla", "class:fighter", "race:human", 2, fighter, []string{battleaxe}, nil)
		bardo, trova = askingBard(t, a, "Bardo"), askingBard(t, a, "Trova")
	})
	e := a.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: bardo.GetId()}, {CharacterId: trova.GetId()}, {CharacterId: a.goblin.GetId()}}, npcRolls: []int{3, 2, 1},
		players: map[string]int32{"Pipo": 20, "Toren": 14, "Orla": 10}, reveal: []string{"Bardo", "Trova", "Goblin"},
		at: map[string][2]int32{"Pipo": {4, 3}, "Toren": {3, 4}, "Orla": {6, 6}, "Goblin": {3, 3}, "Bardo": {4, 4}, "Trova": {5, 4}},
	})
	return &twoBards{a: a, e: e, roller: "Pipo", others: a.bardTableReaders()}
}

// pipoRoll is one kind of roll of Pipo's that both bards cut.
type pipoRoll struct {
	name string
	// roll makes the roll, which waits for the two bards' answers.
	roll func(t *testing.T, tb *twoBards)
	// dice are the first and the second bard's.
	dice [2]int32
	// check reads what every reader has of the cut lines once the roll is written, and the roll itself: cuts name each
	// bard and die, with no totals.
	check func(t *testing.T, tb *twoBards, cuts []bardCut)
}

var pipoAttackRoll = pipoRoll{
	name: "an attack", dice: [2]int32{5, 3},
	roll: func(t *testing.T, tb *twoBards) {
		t.Helper()
		tb.a.mustAttack(t, tb.a.caio, tb.e, "Pipo", battleaxe, "Trova", d20(10))
	},
	check: func(t *testing.T, tb *twoBards, cuts []bardCut) {
		t.Helper()
		total := 15 // 10 + 5 against armor class 12: every die taken off makes it a miss
		for i := range cuts {
			cuts[i].before, cuts[i].after = total, total-int(cuts[i].die)
			total = cuts[i].after
		}
		tb.wantDone(t, "errou", cuts...)
		if n := tb.a.countOf(t, `SELECT count(*) FROM pending_damages`); n != 0 {
			t.Errorf("%d pending damage(s), want none: the dice are off the attack", n)
		}
	},
}

var pipoDamageRoll = pipoRoll{
	name: "a damage", dice: [2]int32{2, 1},
	roll: func(t *testing.T, tb *twoBards) {
		t.Helper()
		tb.a.mustAttack(t, tb.a.caio, tb.e, "Pipo", battleaxe, "Trova", d20(19))
		tb.cut(t, tb.a.master, passAnswer)
		tb.cut(t, tb.a.master, passAnswer)
		tb.a.mustDamage(t, tb.a.caio, tb.e, tb.a.firstPending(t), typedDamage(6))
	},
	check: func(t *testing.T, tb *twoBards, cuts []bardCut) {
		t.Helper()
		status, got := tb.a.pendingOf(t, tb.a.firstPending(t))
		amount := int(got) // what is left, with every die back on it
		for _, c := range cuts {
			amount += int(c.die)
		}
		if status != "applied" || amount != 9 { // the typed 6 and +3; a player's damage lands by itself
			t.Errorf("the pending damage = %s for %d, want applied for 9 less the dice", status, got)
		}
		for _, c := range cuts {
			after := amount - int(c.die)
			tb.wantLine(t, "the master", tb.a.master, c.bard, fmt.Sprintf("%s%sd6 (%d) subtraído da jogada de dano de Pipo: %d → %d.", c.bard, cutWords, c.die, amount, after))
			for who, u := range tb.others {
				tb.wantLine(t, who, u, c.bard, c.bard+cutWords+"o dano de Pipo diminuiu.")
			}
			amount = after
		}
	},
}

var pipoCheckRoll = pipoRoll{
	name: "a check", dice: [2]int32{5, 3},
	roll: func(t *testing.T, tb *twoBards) {
		t.Helper()
		c := &cx{armed: tb.a, e: tb.e}
		if _, err := c.grapple(t, tb.a.caio, "Pipo", "Goblin", 10); err != nil {
			t.Fatalf("Pipo's grapple error = %v", err)
		}
	},
	check: func(t *testing.T, tb *twoBards, cuts []bardCut) {
		t.Helper()
		roll := (&cx{armed: tb.a, e: tb.e}).contestsOf(t)[0].GetInitiatorRoll()
		total := 10 + int(roll.GetModifier())
		for _, c := range cuts {
			after := total - int(c.die)
			tb.wantLine(t, "the master", tb.a.master, c.bard, fmt.Sprintf("%s%sd6 (%d) subtraído do teste de Pipo: %d → %d.", c.bard, cutWords, c.die, total, after))
			for who, u := range tb.others {
				tb.wantLine(t, who, u, c.bard, c.bard+cutWords+"o teste de Pipo diminuiu.")
			}
			total = after
		}
		if int(roll.GetTotal()) != total {
			t.Errorf("the check's total = %d, want %d: the dice are off it", roll.GetTotal(), total)
		}
	},
}

// firstBardCutsAndLeaves makes the roll, has the first bard cut it and takes that bard out of the combat.
func firstBardCutsAndLeaves(t *testing.T, tb *twoBards, r pipoRoll) bardCut {
	t.Helper()
	r.roll(t, tb)
	bard := tb.cut(t, tb.a.master, typedAnswer(r.dice[0]))
	tb.a.removeFromCombat(t, tb.e, bard)
	return bardCut{bard: bard, die: r.dice[0]}
}

func TestTheDieOfABardWhoLeftStaysOffWhenTheSecondBardAnswers(t *testing.T) {
	t.Parallel()
	for _, r := range []pipoRoll{pipoAttackRoll, pipoDamageRoll, pipoCheckRoll} {
		for _, secondCuts := range []bool{false, true} {
			t.Run(r.name+map[bool]string{false: ", the second passes", true: ", the second cuts"}[secondCuts], func(t *testing.T) {
				t.Parallel()
				tb := askingEnemyBards(t)
				cuts := []bardCut{firstBardCutsAndLeaves(t, tb, r)}
				if secondCuts {
					cuts = append(cuts, bardCut{bard: tb.cut(t, tb.a.master, typedAnswer(r.dice[1])), die: r.dice[1]})
				} else {
					tb.cut(t, tb.a.master, passAnswer)
				}
				r.check(t, tb, cuts)
			})
		}
	}
}

// keepDie has Pipo's player keep the die the roll asks about.
func keepDie(t *testing.T, tb *twoBards) {
	t.Helper()
	offers := tb.a.listHeldRolls(t, tb.a.caio)
	if len(offers) != 1 || offers[0].GetDie() == nil {
		t.Fatalf("Pipo's questions = %v, want the die's", offers)
	}
	if _, err := tb.a.answerHeldRoll(t, tb.a.caio, offers[0].GetHoldId(), dieAnswer(false)); err != nil {
		t.Fatalf("AnswerHeldRoll() error = %v", err)
	}
}

// Pipo holds a Bardic die, so he is asked about the attack once both bards answered.
func TestTheDieOfABardWhoLeftBeforeTheRollersAnswerStaysOff(t *testing.T) {
	t.Parallel()
	for _, secondAnswersFirst := range []bool{false, true} {
		t.Run(map[bool]string{false: "leaves before the second bard answers", true: "leaves after the second bard passed"}[secondAnswersFirst], func(t *testing.T) {
			t.Parallel()
			tb := askingEnemyBards(t)
			tb.a.giveCombatantDie(t, "Pipo", tb.e)
			pipoAttackRoll.roll(t, tb)
			bard := tb.cut(t, tb.a.master, typedAnswer(5))
			if secondAnswersFirst {
				tb.cut(t, tb.a.master, passAnswer)
				tb.a.removeFromCombat(t, tb.e, bard)
			} else {
				tb.a.removeFromCombat(t, tb.e, bard)
				tb.wantWaiting(t, bardCut{bard: bard, die: 5})
				tb.cut(t, tb.a.master, passAnswer)
			}
			tb.wantWaiting(t, bardCut{bard: bard, die: 5})
			keepDie(t, tb)
			pipoAttackRoll.check(t, tb, []bardCut{{bard: bard, die: 5}})
		})
	}
}

// Pipo is asked about Lucky on each kind of check; Bardo, who cut it, leaves before the answer.
func TestTheDieOfABardWhoLeftStaysOffTheCheckThatAsksItsRoller(t *testing.T) {
	t.Parallel()
	for _, p := range pipoChecks {
		t.Run(p.name, func(t *testing.T) {
			t.Parallel()
			cc := pipoAgainstBardo(t)
			p.send(t, cc, 1)
			w := cc.c.windowOf(t, cc.bard, playv1.ReactionKind_REACTION_KIND_CUTTING_WORDS)
			if w == nil {
				t.Fatalf("no Cutting Words window for %s", p.name)
			}
			cc.c.mustAnswer(t, cc.bard, cc.c.e, w.GetId(), typedAnswer(cutDie))
			cc.c.removeFromCombat(t, cc.c.e, w.GetReactorLabel())
			offers := cc.c.listHeldRolls(t, cc.asker)
			if len(offers) != 1 {
				t.Fatalf("the roller's questions = %v, want one", offers)
			}
			if _, err := cc.c.answerHeldRoll(t, cc.asker, offers[0].GetHoldId(), luckyAnswer(15)); err != nil {
				t.Fatalf("AnswerHeldRoll() error = %v", err)
			}
			roll := p.read(t, cc)
			total := 15 + int(roll.GetModifier()) - cutDie
			if int(roll.GetTotal()) != total {
				t.Errorf("the check's total = %d, want %d: the bard's die is off it", roll.GetTotal(), total)
			}
			cc.c.wantLines(t, cc.c.e, cc.others,
				fmt.Sprintf("%s%sd6 (%d) subtraído do teste de Pipo: %d → %d.", w.GetReactorLabel(), cutWords, cutDie, total+cutDie, total),
				w.GetReactorLabel()+cutWords+"o teste de Pipo diminuiu.")
		})
	}
}

// The removal of the bard is the step to undo. Once the other bard answers, the held roll closes the way back: what the
// removed bard answered is out of reach, the undo is refused and no window of theirs opens.
func TestTheUndoAfterABardLeftOpensNoWindowOfTheirs(t *testing.T) {
	t.Parallel()
	tb := askingEnemyBards(t)
	firstBardCutsAndLeaves(t, tb, pipoAttackRoll)
	if id := tb.a.log(t, tb.a.master, tb.e).GetUndoableEventId(); id == "" {
		t.Error("nothing to undo after the removal, want the removal")
	}
	tb.cut(t, tb.a.master, passAnswer)
	if id := tb.a.log(t, tb.a.master, tb.e).GetUndoableEventId(); id != "" {
		t.Errorf("the undoable event after the second bard's answer = %q, want none", id)
	}
	wantBlockedBy(t, "the undo after the answer", tb.a.undo(t, tb.a.master, tb.e, newKey()), playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NOTHING_TO_UNDO)
	if w := tb.a.windowOf(t, tb.a.master, playv1.ReactionKind_REACTION_KIND_CUTTING_WORDS); w != nil {
		t.Errorf("after the refused undo, a Cutting Words window of %q is open, want none", w.GetReactorLabel())
	}
}

// twoCounterMages is Pensantus casting Acid Arrow at the Goblin, seen by two wizards of the master's who have Counterspell.
func twoCounterMages(t *testing.T) *twoBards {
	t.Helper()
	var mago, maga *charactersv1.Character
	a := newArmedWith(t, func(a *armed) {
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:fighter", "race:human", 2, scores16(), []string{battleaxe}, nil)
		a.pens = a.ana.caster(t, a.campaignID, "Pensantus", "class:wizard", "race:gnome", 3,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 16, Wisdom: 10, Charisma: 8}, nil, []string{fireBolt},
			[]string{acidArrow}, []string{acidArrow})
		a.bri = a.bia.hero(t, a.campaignID, "Brisa", "class:fighter", "race:human", 2, scores16(), []string{rapier}, nil)
		mago, maga = counterMage(t, a, "Mago"), counterMage(t, a, "Maga")
	})
	e := a.start(t, plan{
		npcs:     []*playv1.Participant{{CharacterId: mago.GetId()}, {CharacterId: maga.GetId()}, {CharacterId: a.goblin.GetId()}},
		npcRolls: []int{3, 2, 1},
		players:  map[string]int32{"Toren": 18, "Pensantus": 10, "Brisa": 1}, reveal: []string{"Mago", "Maga", "Goblin"},
		at: map[string][2]int32{"Toren": {3, 3}, "Goblin": {4, 3}, "Mago": {5, 5}, "Maga": {6, 5}, "Pensantus": {10, 3}, "Brisa": {4, 9}},
	})
	return &twoBards{a: a, e: a.passTo(t, e, "Pensantus"), roller: "Pensantus", others: a.spellReaders()}
}

// A Counterspell that took leaves the second wizard nothing to counter, and the spell stays failed after its caster leaves.
func TestACounterspellOfACasterWhoLeftStaysTaken(t *testing.T) {
	t.Parallel()
	tb := twoCounterMages(t)
	if _, err := tb.a.castKey(t, tb.a.ana, tb.e, "Pensantus", acidArrow, slotOfLevel(2), tb.a.at(t, "Goblin"), d20Face(19), newKey()); err != nil {
		t.Fatalf("CastSpell() error = %v", err)
	}
	first := tb.a.windowOf(t, tb.a.master, playv1.ReactionKind_REACTION_KIND_COUNTERSPELL)
	if first == nil {
		t.Fatal("no Counterspell window")
	}
	tb.counter(t)
	tb.a.removeFromCombat(t, tb.e, first.GetReactorLabel())
	if w := tb.a.windowOf(t, tb.a.master, playv1.ReactionKind_REACTION_KIND_COUNTERSPELL); w != nil {
		t.Errorf("a Counterspell window of %q is open, want none: the spell failed already", w.GetReactorLabel())
	}
	if n := tb.a.countOf(t, `SELECT count(*) FROM pending_damages`); n != 0 {
		t.Errorf("%d pending damage(s), want none: the spell was countered", n)
	}
	wantMasterPassesTheTurn(t, tb.a, tb.e)
}
