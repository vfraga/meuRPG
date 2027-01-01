package play

import (
	"slices"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
)

// hostSecond puts the second damage of an event on the attack's entry, so that its apply and discard land there.
func (b *logBuilder) hostSecond(host *logEntry, ev actionEvent) {
	i := slices.IndexFunc(ev.Settled, func(h damageHit) bool { return ev.Second != nil && h.Pending == ev.Second.Pending })
	if i < 0 {
		return
	}
	two, hit := ev.Second, ev.Settled[i]
	status := playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_ROLLED
	if hit.Applied {
		status = playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_APPLIED
	}
	roll := &actionEvent{DiceCount: two.Count, DiceSides: two.Sides, Modifier: two.Bonus, Faces: two.Faces, Total: two.Total, Physical: two.Physical, DamageType: two.DamageType, CountedDice: two.Counted}
	host.second, host.pend = two, map[string]*damageLog{two.Pending: {status: status, hit: hit, roll: roll, rerolled: two.RerolledProto()}}
	b.byPending[two.Pending] = host
}

// secondWasRead says the reader may ever have the second creature: a player does not have one that was hidden when it
// was rolled, or that they did not see then.
func (e *logEntry) secondWasRead(v combatViewer) bool {
	two := e.second
	return two != nil && v.sees(playdb.Combatant{Hidden: two.Hidden}) && (actionEvent{Fogged: two.Fogged, SeenBy: two.SeenBy}).seenByViewer(v)
}

// readsSecond says the reader's line has the second creature now: who is the creature as it stands, when it is there.
func (e *logEntry) readsSecond(v combatViewer, who playdb.Combatant, known bool) bool {
	return known && e.secondWasRead(v) && v.sees(playdb.Combatant{Hidden: who.Hidden})
}

// fillSecond adds the second creature to the attack's line of a reader who may have it.
func (e *logEntry) fillSecond(c *logViewing, out *playv1.CombatLogEntry) {
	if e.second == nil {
		return
	}
	if who, known := c.byID[e.second.Target]; e.readsSecond(c.v, who, known) {
		out.SecondCreature = &playv1.CombatLogSecondCreature{TargetId: who.ID, TargetLabel: who.Label, Damage: e.pend[e.second.Pending].view(c.v, e.rolls, c.actor, who)}
	}
}
