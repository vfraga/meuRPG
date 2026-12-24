package play

import (
	"context"

	"github.com/PuraFome/meuRPG/backend/internal/platform/dice"
	"github.com/PuraFome/meuRPG/backend/internal/play/floors"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
)

// The table's roll_minimum on the damage dice (#757): a die of damage that shows less than the minimum counts as the
// minimum, and a die smaller than the minimum (a d4 under 6) counts as its own highest face. The app applies it to every
// die it rolled, whether the part the die belongs to counts toward the total or not (a player reads the dice of a
// conditional part as counted, whatever the target is, so skipping one would tell what the target is), and after the
// rerolls: the reroll runs on the face that came up, the floor on the die that stays. The faces stay as they came up.
// A typed sum has no faces, so nothing is floored.

// countedDie is floors.Die, the name the events and the damage parts keep.
type countedDie = floors.Die

// recount counts the dice of the part by the floor again, from the faces as they came up: the part's sum is what they
// count as. Doing it again gives the same, so it follows a reroll too. A part with no faces (a typed sum) is left alone.
func (pr *partRoll) recount(f rollFloor) {
	if len(pr.Faces) == 0 {
		return
	}
	pr.Sum, pr.CountedDice = floors.CountDamageDice(pr.Faces, pr.Sides, f)
}

// attackerTraits are the traits of the attacker's sheet, read once for the roll.
func (f *damageFlow) attackerTraits(ctx context.Context) (link.Traits, error) {
	if f.traitsRead {
		return f.traits, nil
	}
	sheet, err := f.s.sheetOf(ctx, f.c.tx, f.m.CampaignID, f.attacker)
	if err != nil {
		return link.Traits{}, err
	}
	f.traits, f.traitsRead = sheet.Traits, true
	return f.traits, nil
}

// floorDamage counts the dice just rolled by the attacker's minimums. It runs before a reaction window may hold the
// damage, so the windows decide on what the roll counts, and the replay of a held roll lands it as it was kept.
func (f *damageFlow) floorDamage(ctx context.Context) error {
	if !f.mayCountDice() {
		return nil
	}
	traits, err := f.attackerTraits(ctx)
	if err != nil {
		return err
	}
	if f.minimums = traits.RollMinimums; len(f.minimums) > 0 {
		f.recountDice()
	}
	return nil
}

// recountDice counts every die of the roll by the floor again, from the faces as they came up, and works the totals out
// from what they count as. It runs after the roll and after a reroll.
func (f *damageFlow) recountDice() {
	if f.pr != nil {
		for i := range f.pr.rolls {
			pr := &f.pr.rolls[i]
			pr.recount(floors.ForDamage(f.minimums, pr.DamageType))
		}
		f.pr.byType, f.pr.total = map[string]int{}, 0
		f.pr.sumUp()
		f.roll = f.pr.legacy()
		return
	}
	faces := faces32(f.roll.Faces)
	sum, counted := floors.CountDamageDice(faces, clamp32(f.expr.Sides, 0, 100), floors.ForDamage(f.minimums, f.p.DamageType))
	f.counted = counted
	f.roll.Total = int(sum) + f.roll.Modifier
}

// floorRebuke counts the dice of the fire a Hellish Rebuke rolled by the minimums of the reactor, a player's character:
// the same rules as the damage roll, the fire being damage-type:fire. It answers the roll with the total of what they
// count as, and the dice the floor changed.
func (s *Service) floorRebuke(ctx context.Context, c *combatTx, reactor playdb.Combatant, roll dice.Result) (dice.Result, []countedDie, error) {
	if !strokeMayApply(reactor) || len(roll.Faces) == 0 {
		return roll, nil, nil
	}
	sheet, err := s.sheetOf(ctx, c.tx, c.session.CampaignID, reactor)
	if err != nil {
		return roll, nil, err
	}
	sum, counted := floors.CountDamageDice(faces32(roll.Faces), clamp32(roll.Expr.Sides, 0, 100), floors.ForDamage(sheet.Traits.RollMinimums, "damage-type:fire"))
	roll.Total = int(sum) + roll.Modifier
	return roll, counted, nil
}
