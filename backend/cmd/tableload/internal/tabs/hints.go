package tabs

import (
	"google.golang.org/protobuf/reflect/protoreflect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// The web files the rows mirror, under web/src/app.
const (
	webEvents = "pages/live-session/live-session-events.ts"
	webStream = "core/play/live-stream.ts"
	webNone   = "pages/live-session/live-session-events.ts (no read)"
)

type message = playv1.WatchGameSessionResponse

// Hint is one row: what a tab does after that hint, and the web file it
// mirrors.
type Hint struct {
	Mirrors string
	apply   func(*Tab, *message)
}

// reads is a row that reads the same things whatever the hint says.
func reads(mirrors string, what ...Read) Hint {
	return Hint{Mirrors: mirrors, apply: func(t *Tab, _ *message) { t.read(what...) }}
}

func nothing() Hint { return Hint{Mirrors: webNone, apply: func(*Tab, *message) {}} }

// Hints maps every case of the stream's event to what the page reads for it.
// What a panel only patches in place reads nothing.
var Hints = map[protoreflect.Name]Hint{
	"ready": {webStream, func(t *Tab, m *message) {
		t.seen.Store(m.GetReady().GetSessionSeq())
		t.readAll(nil)
	}},
	"heartbeat": {webStream, func(t *Tab, m *message) { t.heartbeat(m.GetHeartbeat().GetSessionSeq()) }},
	"vitals_changed": {webEvents, func(t *Tab, m *message) {
		t.coalesced(&t.favor, Favor)
		if t.isMaster {
			t.scheduleCounts()
		}
		v := m.GetVitalsChanged().GetVitals()
		if seen := v.GetFamiliarSight().GetCreatureId(); seen != t.familiar[v.GetCharacterId()] {
			t.familiar[v.GetCharacterId()] = seen
			t.scheduleVision()
		}
	}},
	"session_ended": {webStream, func(t *Tab, _ *message) { t.ended = true }},
	"current_map_changed": {webEvents, func(t *Tab, m *message) {
		t.current = m.GetCurrentMapChanged().GetMapId()
		t.readID(Map, t.current)
		t.master(Maps)
	}},
	"map_changed": {webEvents, func(t *Tab, m *message) {
		t.read(TrapDamages)
		if id := m.GetMapChanged().GetMapId(); id == t.page.Copy().MapID {
			t.readID(Map, id)
			t.read(Traps)
			t.scheduleVision()
		}
		t.master(Maps)
	}},
	"token_moved": {webEvents, func(t *Tab, m *message) {
		t.scheduleVision()
		if moved := m.GetTokenMoved(); !t.page.Copy().Tokens[moved.GetCharacterId()] {
			t.readID(Map, moved.GetMapId())
		}
	}},
	"vision_changed": {webEvents, visionChanged},
	"shown_image_changed": {webEvents, func(t *Tab, m *message) {
		if url := m.GetShownImageChanged().GetImage().GetUrl(); url != "" {
			t.readID(Image, url)
		}
	}},
	"left_images_changed": reads(webEvents, LeftImages),
	"encounter_changed":   {webEvents, encounterChanged},
	"turn_changed":        {webEvents, turnChanged},
	"combatant_moved": {webEvents, func(t *Tab, m *message) {
		moved, c := m.GetCombatantMoved(), t.page.Copy()
		if !c.Theatre {
			t.scheduleVision()
		}
		if c.EncounterID != moved.GetEncounterId() || c.Theatre || !c.Combatants[moved.GetCombatantId()] {
			t.read(Encounter)
			return
		}
		t.combatChanged(moved.GetCombatantId() == c.Own)
	}},
	"combat_log_changed": {webEvents, func(t *Tab, m *message) {
		if m.GetCombatLogChanged().GetFull() {
			t.page.FullLog()
		}
		t.touchLog()
		if !t.page.Copy().Theatre {
			t.read(TrapDamages)
		}
	}},
	"xp_changed": {webEvents, func(t *Tab, _ *message) {
		if t.isMaster {
			t.readID(Map, t.page.Copy().MapID)
		}
	}},
	"scene_changed":      reads(webEvents, Scene),
	"scene_check_rolled": reads(webEvents, Scene),
	"stage_changed":      reads(webEvents, Scene),
	"notes_changed":      reads(webEvents, Notes, Puzzles),
	"creatures_changed":  nothing(), // the creature panels' own reads are not mirrored
	"trap_noticed":       reads(webEvents, Traps),
	"puzzle_changed":     {webEvents, func(t *Tab, m *message) { t.readID(Puzzle, m.GetPuzzleChanged().GetPuzzleId()) }},
	"content_changed": {webEvents, func(t *Tab, _ *message) {
		if !t.isMaster {
			t.read(Sheet)
		}
	}},
	"hidden_hit_pending":     nothing(),
	"reaction_window_opened": reads(webEvents, Encounter),
	"reaction_window_closed": reads(webEvents, Encounter),
	"spell_casts_changed": {webEvents, func(t *Tab, _ *message) {
		if !t.isMaster {
			t.read(Casts) // the armor class Mage Armor gives
		}
	}},
	"group_check_changed":         reads(webEvents, GroupCheck),
	"revivify_changed":            {webEvents, func(t *Tab, _ *message) { t.master(Revivify) }},
	"character_changes_requested": nothing(),
	"character_resubmitted":       nothing(),
	"character_infusions_changed": nothing(),
	"character_revived":           reads(webEvents, LiveSession),
	"calling_you":                 nothing(),
	"held_rolls_changed":          reads(webEvents, HeldRolls),
	"session_message_added":       nothing(),
	"master_typing":               nothing(),
	"free_roll_rolled":            nothing(),
	"attack_hit":                  nothing(),
	"table_screen_changed":        nothing(),
}

func visionChanged(t *Tab, m *message) {
	c := t.page.Copy()
	if m.GetVisionChanged().GetMapId() != c.MapID {
		return
	}
	t.readID(Map, c.MapID)
	t.scheduleVision()
	if c.EncounterID == "" {
		return
	}
	t.page.FullLog()
	t.touchLog()
	if !t.isMaster && !c.Theatre {
		t.read(Encounter)
	}
}

func encounterChanged(t *Tab, m *message) {
	change, c := m.GetEncounterChanged(), t.page.Copy()
	noMap := change.GetMode() == playv1.EncounterMode_ENCOUNTER_MODE_THEATRE || (change.GetMode() == 0 && c.Theatre)
	if !noMap {
		t.scheduleVision()
	}
	if change.GetRevision() == 0 && c.EncounterID != "" {
		t.page.FullLog()
		t.touchLog()
	}
	if c.EncounterID != change.GetEncounterId() || change.GetRevision() == 0 || change.GetRevision() > c.Revision {
		t.read(Encounter)
	}
	if !noMap {
		t.read(TrapDamages)
	}
}

// turnChanged is combat-state.ts's applyTurn: the next revision is applied in
// place, an older one says nothing and a gap reads. The page also reads when a
// down combatant's turn starts, which this does not mirror.
func turnChanged(t *Tab, m *message) {
	turn, c := m.GetTurnChanged(), t.page.Copy()
	switch r := turn.GetRevision(); {
	case c.EncounterID != turn.GetEncounterId() || r > c.Revision+1:
		t.read(Encounter)
	case r == c.Revision+1:
		t.page.Advance(r, turn.GetCurrentCombatantId())
		t.combatChanged(false)
	}
}
