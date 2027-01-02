package play

import playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"

// armorClass is the armor class a reaction's event kept, 0 for none.
func (r *reactionEvent) armorClass() int32 {
	if r == nil {
		return 0
	}
	return r.AC
}

// raiseArmorClass puts on the line of a hit the armor class it was compared with then, which the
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

// awaitedDamage fills the line of a damage the master settles after it (zoneTriggered): waiting or discarded (nobody can roll one whose creature
// is dismissed), and the amount an attack's line gives this viewer, or the amount applied to who reads the target's hit points; nothing
// else of the damage (RN-10).
func (e *logEntry) awaitedDamage(c *logViewing, le *playv1.CombatLogEffect) {
	if le != nil {
		waiting := e.status == playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_AWAITING_ROLL
		le.AwaitsRoll, le.Discarded = waiting && !c.target.Dismissed, waiting && c.target.Dismissed || e.status == playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_DISCARDED
		switch {
		case e.dmg != nil:
			le.Amount = e.attackDamage(c, false, &playv1.CombatLogEntry{}).GetAmount() // its other fields are not the line's
		case e.applied == nil && c.v.readsStepsOf(c.target):
			le.Amount = e.rolls.afterOf(e.ev.Pending, le.Amount) // an effect's damage that waits for the master, or was discarded
		case e.applied != nil && c.v.readsHitPointsOf(c.target): // a zone's saving throw, once applied; the others read it as rolled (RN-20)
			le.Amount = e.applied.Amount
		}
	}
}
