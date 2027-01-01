package play

import (
	"slices"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
)

// armorClass is the armor class a reaction's event kept, 0 for none.
func (r *reactionEvent) armorClass() int32 {
	if r == nil {
		return 0
	}
	return r.AC
}

// raiseArmorClass puts on the line of a hit Escudo stopped the armor class it was compared with then, which the
// master alone reads. An event that kept none leaves the line's own.
func (e *logEntry) raiseArmorClass(pending string, ac int32) {
	if ac == 0 {
		return
	}
	if e.ev.Pending == pending {
		e.ev.TargetAC = ac
	}
	for i := range e.ev.Hits {
		if e.ev.Hits[i].Pending == pending {
			e.ev.Hits[i].TargetAC = ac
		}
	}
}

// stopByShield is what Escudo does to the line of a hit it stopped: the damage is discarded and the armor class rises.
func (e *logEntry) stopByShield(pending string, ac int32) {
	e.setStatus(pending, playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_DISCARDED)
	e.stopped = append(e.stopped, pending)
	e.raiseArmorClass(pending, ac)
}

// awaitedAmount puts on an awaited damage's line the amount an attack's line gives this viewer, or the amount applied
// to who reads the target's hit points.
func (e *logEntry) awaitedAmount(c *logViewing, le *playv1.CombatLogEffect) {
	switch {
	case e.dmg != nil:
		le.Amount = e.attackDamage(c, false, &playv1.CombatLogEntry{}).GetAmount() // its other fields are not the line's
	case e.after != nil && e.applied == nil && c.v.readsStepsOf(c.target):
		le.Amount = *e.after // an effect's damage that waits for the master, or was discarded
	case e.applied != nil && c.v.readsHitPointsOf(c.target): // a zone's saving throw, once applied; the others read it as rolled (RN-20)
		le.Amount = e.applied.Amount
	}
}

// raiseOpenHits puts Escudo's 5 on the line of each other hit on the target that still waited and that it did not stop:
// each was compared again with the raised class (stopOtherHits), and no reaction was left to give the target another bonus.
func (b *logBuilder) raiseOpenHits(ev actionEvent) {
	for id, e := range b.byPending {
		target, ac := e.ev.Target, e.ev.TargetAC
		open := id == e.ev.Pending && e.dmg == nil && e.status != playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_DISCARDED
		if i := slices.IndexFunc(e.ev.Hits, func(h castHit) bool { return h.Pending == id }); i >= 0 {
			dl := e.pend[id]
			target, ac = e.ev.Hits[i].Target, e.ev.Hits[i].TargetAC
			open = dl != nil && dl.roll == nil && dl.status != playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_DISCARDED
		}
		if open && ac > 0 && id != ev.Pending && target == ev.Actor {
			e.raiseArmorClass(id, ac+combat.ShieldACBonus)
		}
	}
}
