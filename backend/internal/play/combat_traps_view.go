package play

import (
	"slices"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/advantage"
)

// hiddenFrom says the players' line of the firing leaves the creature out for the viewer, as the event kept it: the master
// had hidden it when the trap fired, or, on a fog map, the viewer was not among the ones who saw it then. (The log also leaves
// out a creature the master has hidden since: that one is read from the combatant, not from the event.)
func (cc trapCaughtEvent) hiddenFrom(v combatViewer) bool {
	return cc.Hidden || (cc.Fogged && !slices.Contains(cc.SeenBy, v.userID))
}

// addsNothingFor says the firing only adds creatures to an earlier firing (ExtendsID), and none of them is one the viewer is
// given: the event changes nothing the viewer reads, so it must not move any number or hint of theirs. A viewer with no id (the
// hint to the players as a whole) is given a creature only when no one is kept from it.
func (t *trapFireEvent) addsNothingFor(v combatViewer) bool {
	if t == nil || t.ExtendsID == "" || len(t.Caught) == 0 {
		return false
	}
	return !slices.ContainsFunc(t.Caught, func(cc trapCaughtEvent) bool { return !cc.hiddenFrom(v) })
}

// addsNothingForAnyPlayer is addsNothingFor for the players as a whole: no creature the firing adds is given to any of them.
func (t *trapFireEvent) addsNothingForAnyPlayer() bool {
	if t == nil || t.ExtendsID == "" || len(t.Caught) == 0 {
		return false
	}
	return !slices.ContainsFunc(t.Caught, func(cc trapCaughtEvent) bool { return !cc.Hidden && (!cc.Fogged || len(cc.SeenBy) > 0) })
}

// ---- what a trap's firing says, for the master and for the log ----

// trapView says what a viewer of a firing gets (RN-10, RN-20): the master all of
// it; a player the outcome words, their own character's (and creatures') dice, and
// nothing of a hidden combatant.
type trapView struct {
	master bool
	// owns says the viewer plays the target; hidden says a player does not get it.
	owns, hidden func(targetID string) bool
	// showDC says the viewer reads the DC of the save of a target they play: the table's rule
	// "os jogadores veem a CD dos testes de resistência".
	showDC bool
	label  func(targetID string) string
	// names writes a content key in Portuguese, for the sentences of the sources.
	names func(key string) string
	// status says where a damage is now (a master's apply moves it on); the
	// fallback is what the event knew.
	status func(pendingID string) (playv1.PendingDamageStatus, bool)
	// amount says what the master applied when it is not the rolled amount.
	amount  func(pendingID string) (applied, others int32, ok bool)
	waiting func(pendingID string) *int32
}

// firingProto is the trap's firing as the viewer gets it, built from its event.
func firingProto(ev *trapFireEvent, id, name string, v trapView) *playv1.TrapFiring {
	out := &playv1.TrapFiring{PointId: ev.PointID, Name: name, Id: id}
	for _, cc := range ev.Caught {
		if !v.master && v.hidden != nil && v.hidden(cc.Target) {
			continue // a combatant the players do not see stays out of their line
		}
		out.Caught = append(out.Caught, v.caughtProto(cc))
	}
	return out
}

// caughtProto is what the trap did to one creature, as the viewer reads it: the dice of the
// target's own player and the master's, the words of the outcome for everyone else.
func (v trapView) caughtProto(cc trapCaughtEvent) *playv1.TrapCaught {
	mine := v.master || (v.owns != nil && v.owns(cc.Target))
	t := &playv1.TrapCaught{TargetId: cc.Target, ConditionKeys: cc.Conditions}
	if mine || cc.Player { // an NPC's character is the master's secret
		t.CharacterId = cc.Character
	}
	if v.label != nil {
		t.TargetLabel = v.label(cc.Target)
	}
	for _, a := range cc.Attacks {
		t.Attacks = append(t.Attacks, v.attackProto(a, mine))
	}
	for _, sv := range cc.Saves {
		r := v.saveProto(sv, cc.SaveSources, mine)
		if t.Save == nil {
			t.Save = r
		}
		t.Saves = append(t.Saves, r)
	}
	for _, d := range cc.Damages {
		t.Damages = append(t.Damages, v.damageProto(d, mine))
	}
	return t
}

// trapD20Roll is the d20 of a roll as the API says it: one die, or the pair of a roll with
// advantage or disadvantage in the order they were rolled, and which of them counts.
func trapD20Roll(d20, other, counted, modifier, total int32) *playv1.DiceRoll {
	if other == 0 {
		return diceRoll(1, 20, []int32{d20}, modifier, total, false)
	}
	r := diceRoll(2, 20, pairOf(d20, other, counted), modifier, total, false)
	r.CountedIndex = counted
	return r
}

// attackProto is one attack of the trap: the outcome for everyone, the dice and the circumstances
// for the target's player and the master, the armor class for the master alone.
func (v trapView) attackProto(a trapAttackEvent, mine bool) *playv1.TrapAttackRoll {
	r := &playv1.TrapAttackRoll{Outcome: outcomeToProto[a.Outcome]}
	if mine {
		r.Roll = trapD20Roll(a.D20, a.D20B, a.Counted, a.Modifier, a.Total)
		r.Mode, r.Sources = advantage.ModeToProto[advantage.ModeOfKey(a.Mode)], shownRecs(a.Sources, v.names, v.master)
	}
	if v.master {
		r.TargetArmorClass = a.TargetAC
	}
	return r
}

// saveProto is one saving throw against the trap: the outcome for everyone, the dice and the
// circumstances for the target's player and the master, the DC for the master alone.
func (v trapView) saveProto(sv saveRoll, sources []sourceRec, mine bool) *playv1.TrapSaveRoll {
	r := &playv1.TrapSaveRoll{Outcome: playv1.SaveOutcome_SAVE_OUTCOME_FAILED}
	if sv.Saved {
		r.Outcome = playv1.SaveOutcome_SAVE_OUTCOME_SAVED
	}
	if mine {
		if !sv.Auto {
			r.Roll = trapD20Roll(sv.D20, sv.D20B, sv.Counted, sv.Bonus, sv.Total)
			r.Roll.Rerolled = sv.Lucky.Proto() // "Sortudo: 1 → 14": the d20 the app rolled again, with the dice
			sv.Mark(r.Roll)
		}
		r.Mode, r.AutoFailed, r.Sources = advantage.ModeToProto[advantage.ModeOfKey(sv.RollMode)], sv.Auto, shownRecs(sources, v.names, v.master)
		r.Sources = append(r.Sources, effectDieSources(sv.Extra, v.names, v.master)...)
	}
	if v.master {
		r.Dc, r.BonusKnown = sv.DC, !sv.Unknown
	} else if mine && v.showDC {
		r.Dc = sv.DC
	}
	return r
}

// damageProto is one damage part done to the creature: where it is now, its amount (what the master
// applied, once applied) and the dice for the target's own player and the master. The others read an
// NPC's damage as rolled when its modifiers changed it (d.Shown), and a character's applied one without
// the modifiers kept from them (actionEvent.forOthers).
func (v trapView) damageProto(d trapDamageEvent, mine bool) *playv1.TrapDamageDone {
	status := playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_ROLLED
	if d.Applied {
		status = playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_APPLIED
	}
	if now, ok := v.statusOf(d.Pending); ok {
		status = now
	}
	if !mine && d.Shown > 0 {
		d.Amount = d.Shown // an NPC's modifiers are kept from this reader (RN-20): as rolled
	} else if v.amount != nil {
		if applied, others, ok := v.amount(d.Pending); ok {
			d.Amount = applied // the master changed it before applying
			if !mine {
				d.Amount = others
			}
		}
	}
	if mine {
		d.Amount = v.afterSteps(d.Pending, d.Amount)
	}
	row := &playv1.TrapDamageDone{
		DamageId: d.Pending, Status: status, Amount: d.Amount, DamageTypeKey: d.Type, DamageTypePt: damageTypePT[d.Type], Half: d.Half, Critical: d.Critical,
		TargetDefeated: d.Applied && d.After != nil && d.After.Defeated,
	}
	if mine {
		row.Roll = diceRoll(d.DiceCount, d.DiceSides, d.Faces, d.Bonus+d.CriticalMax, d.RollTotal, false)
	}
	return row
}

func (v trapView) statusOf(pendingID string) (playv1.PendingDamageStatus, bool) {
	if v.status == nil {
		return 0, false
	}
	return v.status(pendingID)
}

// afterSteps is the amount of a damage that waits for the master, or was discarded, after its steps: who reads the steps
// reads it.
func (v trapView) afterSteps(pendingID string, rolled int32) int32 {
	if v.waiting != nil {
		if n := v.waiting(pendingID); n != nil {
			return *n
		}
	}
	return rolled
}
