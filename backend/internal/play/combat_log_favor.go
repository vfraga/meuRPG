package play

import (
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/favorwords"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
)

// The lines about the Inspiration in the combat's log (RN-43): the pass the master accepted and the Inspiration he gave (FAVOR_PASSED; the
// grant is his alone: the line only gives him the undo of his last action, no player reads it), a pass he refused or the
// giver gave up (FAVOR_PASS_ANSWERED, which also reads the master's undo of an accepted pass to the receiver), and the Inspiration he gave
// back (FAVOR_REFUNDED). Each reader gets a sentence built for them: the master reads the names, the giver (or the roller) their own part,
// the receiver only that they have it now. Another player reads nothing; the audience is stamped in the event (favorInCombat), so a
// hidden combatant in it keeps the line the master's alone.

// favorLogLine is the handler of the events that are a line about the Inspiration.
func favorLogLine(kind playv1.CombatLogKind, variant string) logHandler {
	return func(_ *logBuilder, _ playdb.ListEncounterEventsRow, entry *logEntry) bool {
		entry.kind, entry.favor = kind, variant
		return true
	}
}

// favorUndoneLine is the line the master's undo of an accepted pass leaves for the receiver; the undo's event is its host.
func favorUndoneLine(e playdb.ListEncounterEventsRow) *logEntry {
	ev, err := readEvent(e.Payload)
	if err != nil || ev.UndoneKind != eventFavorPassed || ev.Round == 0 {
		return nil
	}
	return &logEntry{
		id: e.ID, at: e.CreatedAt, ev: ev, hosts: []string{e.ID}, actorUser: e.ActorUserID,
		kind: playv1.CombatLogKind_COMBAT_LOG_KIND_FAVOR_PASS_ANSWERED, favor: favorwords.LineUndone,
	}
}

// fillFavor writes the sentence this reader may read, and nothing for a reader the line says nothing to.
func (e *logEntry) fillFavor(c *logViewing, out *playv1.CombatLogEntry) bool {
	text := favorwords.Text(e.favor, c.v.master, c.v.owns(c.actor), c.v.owns(c.target), c.actor.Label, c.target.Label)
	if text == "" {
		return false
	}
	if e.favor == favorwords.LineUndone { // the sentence names nobody, and neither do the fields
		out.ActorId, out.ActorLabel = "", ""
	}
	out.Favor = &playv1.CombatLogFavor{TextPt: text}
	return true
}
