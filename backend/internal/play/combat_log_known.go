package play

import (
	"context"
	"slices"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
)

// combatantsKnown says the actor, the target and the creature a Help is aimed at, when the entry names them, are still in the
// combat. A reaction's line stands without its target, an effect's without its caster.
func (e *logEntry) combatantsKnown(byID map[string]playdb.Combatant) bool {
	in := func(id string) bool {
		_, ok := byID[id]
		return id == "" || ok
	}
	return (in(e.ev.Actor) || e.casterLine()) && (in(e.ev.Target) || e.kind == playv1.CombatLogKind_COMBAT_LOG_KIND_REACTION) && in(e.ev.Aimed)
}

// combatantsOfLog are the combatants the log's lines are read with: the combat's, the dismissed creatures too (their lines
// survive a concentration ending), and those the master took out, so their earlier lines keep the name.
func combatantsOfLog(ctx context.Context, q *playdb.Queries, encounterID string, events []playdb.ListEncounterEventsRow) ([]playdb.Combatant, error) {
	cs, err := q.ListCombatantsWithDismissed(ctx, encounterID)
	for _, e := range events {
		cs = withLeft(cs, e.Kind, e.Payload)
	}
	return cs, err
}

// leaver is what a removal keeps of each combatant whose row goes: what its lines and numbers are read with.
type leaver struct {
	ID               string  `json:"id"`
	Label            string  `json:"label"`
	Kind             string  `json:"kind"`
	CharacterID      string  `json:"character_id,omitempty"`
	UserID           *string `json:"user_id,omitempty"`
	CreatureID       *string `json:"creature_id,omitempty"`
	MonsterKey       *string `json:"monster_key,omitempty"`
	SummonAttack     *string `json:"summon_attack,omitempty"`
	Hidden           bool    `json:"hidden,omitempty"`
	ActsOnOwnerBonus bool    `json:"acts_on_owner_bonus,omitempty"`
}

// leaversOf is what the event of a removal keeps of who leaves the running fight; nothing in setup, where no line was read yet.
func leaversOf(enc playdb.Encounter, leaving []playdb.Combatant) []leaver {
	if enc.Status != statusActive {
		return nil
	}
	out := make([]leaver, 0, len(leaving))
	for _, c := range leaving {
		out = append(out, leaver{ID: c.ID, Label: c.Label, Kind: c.Kind, CharacterID: c.CharacterID, UserID: c.UserID, Hidden: c.Hidden, CreatureID: c.CreatureID, MonsterKey: c.MonsterKey, SummonAttack: c.SummonAttack, ActsOnOwnerBonus: c.ActsOnOwnerBonus})
	}
	return out
}

// withLeft adds to cs who the event took out of the running fight (none for any other event).
func withLeft(cs []playdb.Combatant, kind string, payload []byte) []playdb.Combatant {
	if kind != eventCombatantRemoved {
		return cs
	}
	ev, _ := readEvent(payload)                   // one that cannot be read is empty: nobody left
	if ev.Gone == nil && ev.LeftCharacter != "" { // written before the list: a player's character alone
		ev.Gone = []leaver{{ID: ev.Actor, Label: ev.Left, Kind: kindPlayer, UserID: ev.LeftUser, CharacterID: ev.LeftCharacter}}
	}
	for _, l := range ev.Gone {
		switch at := slices.IndexFunc(cs, func(o playdb.Combatant) bool { return o.ID == l.ID }); {
		case at < 0:
			cs = append(cs, l.combatant())
		case cs[at].EncounterID == "": // an earlier removal's, undone since: the later one says it
			cs[at] = l.combatant()
		} // and a row of the fight, back by an undo, says it itself
	}
	return cs
}

// combatant is the leaver as a combatant with no row: it names no encounter.
func (l leaver) combatant() playdb.Combatant {
	return playdb.Combatant{ID: l.ID, Label: l.Label, Kind: l.Kind, CharacterID: l.CharacterID, UserID: l.UserID, Hidden: l.Hidden, CreatureID: l.CreatureID, MonsterKey: l.MonsterKey, SummonAttack: l.SummonAttack, ActsOnOwnerBonus: l.ActsOnOwnerBonus}
}

// combatantLeftLine is the line of a combatant the master took out of the running fight (#1662): everybody's, and the
// master's alone for one he kept hidden. A removal that says no name (a dismissed creature, a combat in setup) is no line.
func combatantLeftLine(_ *logBuilder, _ playdb.ListEncounterEventsRow, entry *logEntry) bool {
	entry.kind, entry.masterOnly = playv1.CombatLogKind_COMBAT_LOG_KIND_COMBATANT_LEFT, entry.ev.NowHidden
	entry.ev.Actor = "" // it is gone: the line reads the name the event keeps
	return entry.ev.Left != ""
}

// fillLeft names who left from the event: its row is gone.
func (e *logEntry) fillLeft(_ *logViewing, out *playv1.CombatLogEntry) bool {
	out.ActorLabel, out.LeftWith = e.ev.Left, e.ev.LeftWith
	return true
}

// correctedLine is the line of a corrected initiative (#1668): the master's alone for an NPC.
func correctedLine(_ *logBuilder, _ playdb.ListEncounterEventsRow, entry *logEntry) bool {
	entry.kind, entry.masterOnly = playv1.CombatLogKind_COMBAT_LOG_KIND_INITIATIVE_CORRECTED, entry.ev.Secret
	return entry.ev.Corrected != nil
}

// fillInitiative says from what total to what the initiative was corrected.
func (e *logEntry) fillInitiative(_ *logViewing, out *playv1.CombatLogEntry) bool {
	k := e.ev.Corrected
	out.Initiative = &playv1.CombatLogInitiative{From: k.From, To: k.To, Round: k.Round, TakenBack: k.TakenBack, Together: k.Together}
	return true
}

// masterLine is the handler of an event that is a line of the kind for the master alone.
func masterLine(kind playv1.CombatLogKind) logHandler {
	return func(_ *logBuilder, _ playdb.ListEncounterEventsRow, entry *logEntry) bool {
		entry.kind, entry.masterOnly = kind, true
		return true
	}
}
