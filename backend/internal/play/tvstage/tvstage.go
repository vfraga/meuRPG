// Package tvstage decides what the table screen, the TV at the table, shows, over plain values. The
// decision is in three single places:
//   - Resolve: which screen (the mirror order, the pin and its fallbacks);
//   - MapOnTV: whether a map's content may go to the TV;
//   - ShowsConversation: whether the Conversa goes to the TV.
package tvstage

import (
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// ShowsConversation is false: the Conversa (RN-36) never goes to the TV, and the narration to
// the whole table is not shown on it either.
const ShowsConversation = false

// Facts is what Resolve needs to know of the session, already read.
type Facts struct {
	// ImageToTable: the session shows an image whose audience is the whole table.
	ImageToTable bool
	// CombatActive: a combat is in progress.
	CombatActive bool
	// SceneOpen: a scene is open.
	SceneOpen bool
	// SceneForAll: the open scene is open to the whole table. Meaningful only with SceneOpen.
	SceneForAll bool
	// HasMap: the session has a current map.
	HasMap bool
	// FogOn and GroupVision are the current map's. Meaningful only with HasMap.
	FogOn       bool
	GroupVision bool
}

// Choice is the master's stored choice.
type Choice struct {
	Mirror bool
	Pin    playv1.TableScreenKind
}

// Pick is the screen Resolve chose and why it is not the one asked for.
type Pick struct {
	Kind   playv1.TableScreenKind
	Notice playv1.TableScreenNotice
}

// MapOnTV says whether a map's content may go to the TV: not when the fog of war is on and "Visão do
// grupo" is off, because the TV would show what no player sees together (RN-10).
func MapOnTV(fogOn, groupVision bool) bool { return !fogOn || groupVision }

// unavailable says why the TV cannot show the item now, or UNSPECIFIED when it can. The idle
// screen is always available.
func unavailable(kind playv1.TableScreenKind, f Facts) playv1.TableScreenUnavailable {
	switch kind {
	case playv1.TableScreenKind_TABLE_SCREEN_KIND_IMAGE:
		if !f.ImageToTable {
			return playv1.TableScreenUnavailable_TABLE_SCREEN_UNAVAILABLE_NO_IMAGE
		}
	case playv1.TableScreenKind_TABLE_SCREEN_KIND_COMBAT:
		if !f.CombatActive {
			return playv1.TableScreenUnavailable_TABLE_SCREEN_UNAVAILABLE_NO_COMBAT
		}
	case playv1.TableScreenKind_TABLE_SCREEN_KIND_SCENE:
		if !f.SceneOpen {
			return playv1.TableScreenUnavailable_TABLE_SCREEN_UNAVAILABLE_NO_SCENE
		}
		if !f.SceneForAll {
			return playv1.TableScreenUnavailable_TABLE_SCREEN_UNAVAILABLE_SCENE_NOT_FOR_ALL
		}
	case playv1.TableScreenKind_TABLE_SCREEN_KIND_MAP:
		if !f.HasMap {
			return playv1.TableScreenUnavailable_TABLE_SCREEN_UNAVAILABLE_NO_MAP
		}
		if !MapOnTV(f.FogOn, f.GroupVision) {
			return playv1.TableScreenUnavailable_TABLE_SCREEN_UNAVAILABLE_NEEDS_GROUP_VISION
		}
	}
	return playv1.TableScreenUnavailable_TABLE_SCREEN_UNAVAILABLE_UNSPECIFIED
}

// pinnable lists the items the master can pick, in the order the panel shows them.
var pinnable = []playv1.TableScreenKind{
	playv1.TableScreenKind_TABLE_SCREEN_KIND_IDLE,
	playv1.TableScreenKind_TABLE_SCREEN_KIND_MAP,
	playv1.TableScreenKind_TABLE_SCREEN_KIND_IMAGE,
	playv1.TableScreenKind_TABLE_SCREEN_KIND_SCENE,
	playv1.TableScreenKind_TABLE_SCREEN_KIND_COMBAT,
}

// Options are the items of the master's panel and whether each can be picked now.
func Options(f Facts) []*playv1.TableScreenOption {
	out := make([]*playv1.TableScreenOption, 0, len(pinnable))
	for _, k := range pinnable {
		why := unavailable(k, f)
		out = append(out, &playv1.TableScreenOption{
			Kind:        k,
			Available:   why == playv1.TableScreenUnavailable_TABLE_SCREEN_UNAVAILABLE_UNSPECIFIED,
			Unavailable: why,
		})
	}
	return out
}

// Resolve decides which screen the TV shows.
//
// Mirror, first that exists: the image shown to the whole table, the combat, the scene open to the
// whole table, the map the TV may show, the idle screen. The master's own tabs do not count.
// A scene open to only some players, or a map hidden by the fog, is skipped with a notice.
//
// Pin: the pinned item when it can be shown; otherwise the idle screen, with the notice that says
// why. The choice is never written by this function.
func Resolve(c Choice, f Facts) Pick {
	if c.Mirror {
		return mirrorStage(f)
	}
	return pinnedStage(c.Pin, f)
}

func mirrorStage(f Facts) Pick {
	switch {
	case f.ImageToTable:
		return Pick{Kind: playv1.TableScreenKind_TABLE_SCREEN_KIND_IMAGE}
	case f.CombatActive:
		return Pick{Kind: playv1.TableScreenKind_TABLE_SCREEN_KIND_COMBAT}
	case f.SceneOpen && f.SceneForAll:
		return Pick{Kind: playv1.TableScreenKind_TABLE_SCREEN_KIND_SCENE}
	}
	notice := playv1.TableScreenNotice_TABLE_SCREEN_NOTICE_UNSPECIFIED
	if f.SceneOpen { // not for all, or it would have been chosen above
		notice = playv1.TableScreenNotice_TABLE_SCREEN_NOTICE_SCENE_NOT_FOR_ALL
	}
	if f.HasMap {
		if MapOnTV(f.FogOn, f.GroupVision) {
			return Pick{Kind: playv1.TableScreenKind_TABLE_SCREEN_KIND_MAP, Notice: notice}
		}
		if notice == playv1.TableScreenNotice_TABLE_SCREEN_NOTICE_UNSPECIFIED {
			notice = playv1.TableScreenNotice_TABLE_SCREEN_NOTICE_MAP_NEEDS_GROUP_VISION
		}
	}
	return Pick{Kind: playv1.TableScreenKind_TABLE_SCREEN_KIND_IDLE, Notice: notice}
}

func pinnedStage(pin playv1.TableScreenKind, f Facts) Pick {
	idle := Pick{Kind: playv1.TableScreenKind_TABLE_SCREEN_KIND_IDLE}
	if pin == playv1.TableScreenKind_TABLE_SCREEN_KIND_IDLE || !ValidPin(pin) {
		return idle
	}
	switch unavailable(pin, f) {
	case playv1.TableScreenUnavailable_TABLE_SCREEN_UNAVAILABLE_UNSPECIFIED:
		return Pick{Kind: pin}
	case playv1.TableScreenUnavailable_TABLE_SCREEN_UNAVAILABLE_SCENE_NOT_FOR_ALL:
		idle.Notice = playv1.TableScreenNotice_TABLE_SCREEN_NOTICE_SCENE_NOT_FOR_ALL
	case playv1.TableScreenUnavailable_TABLE_SCREEN_UNAVAILABLE_NEEDS_GROUP_VISION:
		idle.Notice = playv1.TableScreenNotice_TABLE_SCREEN_NOTICE_MAP_NEEDS_GROUP_VISION
	default:
		idle.Notice = playv1.TableScreenNotice_TABLE_SCREEN_NOTICE_PIN_ENDED
	}
	return idle
}

// The values of game_sessions.tv_pin: the enum's own numbers, which the column check allows (1 to 5).
const (
	pinIdle int16 = iota + 1
	pinMap
	pinImage
	pinScene
	pinCombat
)

// pinColumns is the column value of each item the master can pin.
var pinColumns = map[playv1.TableScreenKind]int16{
	playv1.TableScreenKind_TABLE_SCREEN_KIND_IDLE:   pinIdle,
	playv1.TableScreenKind_TABLE_SCREEN_KIND_MAP:    pinMap,
	playv1.TableScreenKind_TABLE_SCREEN_KIND_IMAGE:  pinImage,
	playv1.TableScreenKind_TABLE_SCREEN_KIND_SCENE:  pinScene,
	playv1.TableScreenKind_TABLE_SCREEN_KIND_COMBAT: pinCombat,
}

// PinColumn gives the column value of the item, and false when the master cannot pin it.
func PinColumn(kind playv1.TableScreenKind) (int16, bool) {
	column, ok := pinColumns[kind]
	return column, ok
}

// ValidPin says whether kind is one the master can pin.
func ValidPin(kind playv1.TableScreenKind) bool {
	for _, k := range pinnable {
		if k == kind {
			return true
		}
	}
	return false
}

// AwaitsInitiative says whether the table reads of a combatant of a running combat that its initiative is missing: a
// player's character or a creature of one, never one its owner's bonus action commands. An NPC's
// initiative never reaches the players, and neither does the lack of it.
func AwaitsInitiative(c *playv1.Combatant) bool {
	return c.Initiative == nil && !c.GetActsOnOwnerBonus() && (c.GetKind() == playv1.CombatantKind_COMBATANT_KIND_PLAYER || c.GetKind() == playv1.CombatantKind_COMBATANT_KIND_CREATURE)
}
