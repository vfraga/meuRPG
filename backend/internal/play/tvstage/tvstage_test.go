package tvstage

import (
	"testing"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

const (
	kIdle   = playv1.TableScreenKind_TABLE_SCREEN_KIND_IDLE
	kMap    = playv1.TableScreenKind_TABLE_SCREEN_KIND_MAP
	kImage  = playv1.TableScreenKind_TABLE_SCREEN_KIND_IMAGE
	kScene  = playv1.TableScreenKind_TABLE_SCREEN_KIND_SCENE
	kCombat = playv1.TableScreenKind_TABLE_SCREEN_KIND_COMBAT

	nNone     = playv1.TableScreenNotice_TABLE_SCREEN_NOTICE_UNSPECIFIED
	nPinEnded = playv1.TableScreenNotice_TABLE_SCREEN_NOTICE_PIN_ENDED
	nScene    = playv1.TableScreenNotice_TABLE_SCREEN_NOTICE_SCENE_NOT_FOR_ALL
	nFog      = playv1.TableScreenNotice_TABLE_SCREEN_NOTICE_MAP_NEEDS_GROUP_VISION
)

// everything is a session that has all five items, the scene open to the whole table and the map in plain sight.
func everything() Facts {
	return Facts{ImageToTable: true, CombatActive: true, SceneOpen: true, SceneForAll: true, HasMap: true}
}

func TestMapOnTV(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ fog, group, want bool }{
		{false, false, true},
		{false, true, true},
		{true, false, false},
		{true, true, true},
	} {
		if got := MapOnTV(c.fog, c.group); got != c.want {
			t.Errorf("MapOnTV(fog %v, group vision %v) = %v, want %v", c.fog, c.group, got, c.want)
		}
	}
}

func TestTVNeverShowsTheConversation(t *testing.T) {
	t.Parallel()
	if ShowsConversation {
		t.Error("the Conversa must not go to the TV")
	}
}

func TestResolveMirrorOrder(t *testing.T) {
	t.Parallel()
	f := everything()
	steps := []struct {
		name  string
		drop  func(*Facts)
		want  playv1.TableScreenKind
		notes playv1.TableScreenNotice
	}{
		{"all five: the image wins", func(*Facts) {}, kImage, nNone},
		{"no image: the combat", func(f *Facts) { f.ImageToTable = false }, kCombat, nNone},
		{"no combat: the scene", func(f *Facts) { f.CombatActive = false }, kScene, nNone},
		{"no scene: the map", func(f *Facts) { f.SceneOpen = false }, kMap, nNone},
		{"no map: idle", func(f *Facts) { f.HasMap = false }, kIdle, nNone},
	}
	for _, s := range steps {
		s.drop(&f)
		got := Resolve(Choice{Mirror: true}, f)
		if got.Kind != s.want || got.Notice != s.notes {
			t.Errorf("%s: stage = %v/%v, want %v/%v", s.name, got.Kind, got.Notice, s.want, s.notes)
		}
	}
}

func TestResolveMirrorSkipsWhatTheTableDoesNotSee(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		facts Facts
		want  playv1.TableScreenKind
		note  playv1.TableScreenNotice
	}{
		{"a scene for some players, a map: the map, with the notice", Facts{SceneOpen: true, HasMap: true}, kMap, nScene},
		{"a scene for some players, nothing else: idle, with the notice", Facts{SceneOpen: true}, kIdle, nScene},
		{"a scene for some players under a combat: the combat, no notice", Facts{SceneOpen: true, CombatActive: true}, kCombat, nNone},
		{"a fogged map, no group vision: idle, with the notice", Facts{HasMap: true, FogOn: true}, kIdle, nFog},
		{"a fogged map with group vision: the map", Facts{HasMap: true, FogOn: true, GroupVision: true}, kMap, nNone},
		{"both: the scene's notice", Facts{SceneOpen: true, HasMap: true, FogOn: true}, kIdle, nScene},
		{"nothing", Facts{}, kIdle, nNone},
	}
	for _, c := range cases {
		got := Resolve(Choice{Mirror: true}, c.facts)
		if got.Kind != c.want || got.Notice != c.note {
			t.Errorf("%s: stage = %v/%v, want %v/%v", c.name, got.Kind, got.Notice, c.want, c.note)
		}
	}
}

func TestResolveEachPin(t *testing.T) {
	t.Parallel()
	for _, pin := range []playv1.TableScreenKind{kIdle, kMap, kImage, kScene, kCombat} {
		got := Resolve(Choice{Pin: pin}, everything())
		if got.Kind != pin || got.Notice != nNone {
			t.Errorf("pin %v with everything on: stage = %v/%v, want the pin", pin, got.Kind, got.Notice)
		}
	}
}

func TestResolvePinFallsToIdleWithItsNotice(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		pin   playv1.TableScreenKind
		facts Facts
		note  playv1.TableScreenNotice
	}{
		{"the image stopped", kImage, Facts{CombatActive: true}, nPinEnded},
		{"the combat ended", kCombat, Facts{ImageToTable: true}, nPinEnded},
		{"no scene open", kScene, Facts{}, nPinEnded},
		{"the scene is for some players", kScene, Facts{SceneOpen: true}, nScene},
		{"no map", kMap, Facts{}, nPinEnded},
		{"the map is fogged", kMap, Facts{HasMap: true, FogOn: true}, nFog},
	}
	for _, c := range cases {
		got := Resolve(Choice{Pin: c.pin}, c.facts)
		if got.Kind != kIdle || got.Notice != c.note {
			t.Errorf("%s: stage = %v/%v, want idle/%v", c.name, got.Kind, got.Notice, c.note)
		}
	}
	// The pin comes back when its item does: nothing was reset.
	if got := Resolve(Choice{Pin: kCombat}, Facts{CombatActive: true}); got.Kind != kCombat {
		t.Errorf("a new combat under the old pin: stage = %v, want the combat", got.Kind)
	}
}

func TestResolveIgnoresAPinWhileMirroringAndAnInvalidPin(t *testing.T) {
	t.Parallel()
	if got := Resolve(Choice{Mirror: true, Pin: kCombat}, Facts{HasMap: true}); got.Kind != kMap {
		t.Errorf("mirror with a stale combat pin: stage = %v, want the map", got.Kind)
	}
	for _, pin := range []playv1.TableScreenKind{playv1.TableScreenKind_TABLE_SCREEN_KIND_UNSPECIFIED, 99} {
		if got := Resolve(Choice{Pin: pin}, everything()); got.Kind != kIdle || got.Notice != nNone {
			t.Errorf("pin %v: stage = %v/%v, want idle with no notice", pin, got.Kind, got.Notice)
		}
	}
}

func TestOptionsSayWhyAnItemCannotBePicked(t *testing.T) {
	t.Parallel()
	got := map[playv1.TableScreenKind]*playv1.TableScreenOption{}
	for _, o := range Options(Facts{SceneOpen: true, HasMap: true, FogOn: true}) {
		got[o.GetKind()] = o
	}
	want := map[playv1.TableScreenKind]playv1.TableScreenUnavailable{
		kIdle:   playv1.TableScreenUnavailable_TABLE_SCREEN_UNAVAILABLE_UNSPECIFIED,
		kMap:    playv1.TableScreenUnavailable_TABLE_SCREEN_UNAVAILABLE_NEEDS_GROUP_VISION,
		kImage:  playv1.TableScreenUnavailable_TABLE_SCREEN_UNAVAILABLE_NO_IMAGE,
		kScene:  playv1.TableScreenUnavailable_TABLE_SCREEN_UNAVAILABLE_SCENE_NOT_FOR_ALL,
		kCombat: playv1.TableScreenUnavailable_TABLE_SCREEN_UNAVAILABLE_NO_COMBAT,
	}
	if len(got) != len(want) {
		t.Fatalf("options = %d, want %d", len(got), len(want))
	}
	for kind, why := range want {
		o := got[kind]
		if o.GetUnavailable() != why || o.GetAvailable() != (why == playv1.TableScreenUnavailable_TABLE_SCREEN_UNAVAILABLE_UNSPECIFIED) {
			t.Errorf("option %v = available %v, %v; want reason %v", kind, o.GetAvailable(), o.GetUnavailable(), why)
		}
	}
}

func TestPinColumnIsTheEnumNumber(t *testing.T) {
	t.Parallel()
	if len(pinColumns) != len(pinnable) {
		t.Fatalf("pinColumns has %d items, pinnable %d", len(pinColumns), len(pinnable))
	}
	for _, kind := range pinnable {
		column, ok := pinColumns[kind]
		if !ok || int32(column) != int32(kind) {
			t.Errorf("pinColumns[%v] = %d, want %d", kind, column, int32(kind))
		}
	}
}

func TestAwaitsInitiative(t *testing.T) {
	for kind, want := range map[playv1.CombatantKind]bool{
		playv1.CombatantKind_COMBATANT_KIND_PLAYER:      true,
		playv1.CombatantKind_COMBATANT_KIND_CREATURE:    true,
		playv1.CombatantKind_COMBATANT_KIND_NPC:         false,
		playv1.CombatantKind_COMBATANT_KIND_UNSPECIFIED: false,
	} {
		if got := AwaitsInitiative(&playv1.Combatant{Kind: kind}); got != want {
			t.Errorf("AwaitsInitiative(%v without one) = %v, want %v", kind, got, want)
		}
		if AwaitsInitiative(&playv1.Combatant{Kind: kind, Initiative: new(int32(0))}) {
			t.Errorf("AwaitsInitiative(%v with a 0) = true, want false", kind)
		}
	}
}

// A creature commanded with its owner's bonus action has no initiative of its own to wait for (#874).
func TestAwaitsInitiativeOfACommandedCreature(t *testing.T) {
	c := &playv1.Combatant{Kind: playv1.CombatantKind_COMBATANT_KIND_CREATURE, ActsOnOwnerBonus: true}
	if AwaitsInitiative(c) {
		t.Errorf("AwaitsInitiative(a commanded creature) = true, want false")
	}
}
