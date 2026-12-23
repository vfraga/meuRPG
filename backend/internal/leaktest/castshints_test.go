package leaktest

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

const (
	blessSpell = "spell:bless"
	armorSpell = "spell:mage-armor"
	castsHint  = "SpellCastsChanged"
	vitalsKind = "VitalsChanged"
)

// hintTable is one world watched by the four readers of the roads below: the master, the player of the caster (Ana), a
// player of the scene whose character the casts touch (Caio) and a player of neither (Duda).
type hintTable struct {
	*world
	duda    *person
	streams []*streamWatcher // master, Ana, Caio, Duda
}

// The readers of hintTable, as bits.
const (
	readsMaster = 1 << iota
	readsAna
	readsCaio
	readsDuda
)

func newHintTable(t *testing.T) *hintTable {
	t.Helper()
	w := newWorld(t)
	ctx := t.Context()
	h := &hintTable{world: w, duda: w.newPerson("Duda")}
	w.join(false, h.duda)
	must(w.master.combat.EndEncounter(ctx, rq(&playv1.EndEncounterRequest{CampaignId: w.campaign, EncounterId: w.encounter.GetId(), IdempotencyKey: newKey()})))
	_, _ = w.master.play.PutOnStage(ctx, rq(&playv1.PutOnStageRequest{CampaignId: w.campaign, CharacterId: w.healer.GetId()})) // it may be there already
	h.editSheet(w.pens.GetId(), func() *charactersv1.CharacterSheet {
		sheet := w.fullSheet("class:cleric", "race:human", 3)
		sheet.GetFull().PreparedSpellKeys = []string{blessSpell}
		sheet.GetFull().Classes[0].Subclass = &charactersv1.ClassLevel_SubclassKey{SubclassKey: "subclass:life"}
		return sheet
	})
	h.longRest()
	for _, p := range []*person{w.master, w.ana, w.caio, h.duda} {
		h.streams = append(h.streams, w.watchStream(p))
	}
	return h
}

func (h *hintTable) editSheet(characterID string, sheet func() *charactersv1.CharacterSheet) {
	ctx := h.t.Context()
	now := must(h.master.characters.GetCharacter(ctx, rq(&charactersv1.GetCharacterRequest{CampaignId: h.campaign, CharacterId: characterID}))).GetCharacter()
	must(h.master.characters.UpdateCharacter(ctx, rq(&charactersv1.UpdateCharacterRequest{
		CampaignId: h.campaign, CharacterId: now.GetId(), Revision: now.GetRevision(), Name: now.GetName(), Sheet: sheet(),
	})))
}

func (h *hintTable) rest(kind playv1.RestKind) {
	must(h.master.resources.TakeRest(h.t.Context(), rq(&playv1.TakeRestRequest{CampaignId: h.campaign, Kind: kind, IdempotencyKey: newKey()})))
}

func (h *hintTable) longRest() { h.rest(playv1.RestKind_REST_KIND_LONG) }

// castApart are the rules a master's cast outside a combat goes past when the map keeps the caster and the target apart.
var castApart = []playv1.MasterRule{playv1.MasterRule_MASTER_RULE_SPELL_RANGE, playv1.MasterRule_MASTER_RULE_TOTAL_COVER}

// bless has the master cast Bless for Ana's character, which concentrates on it.
func (h *hintTable) bless(targets ...string) string {
	return must(h.master.casting.CastSpellOutsideCombat(h.t.Context(), rq(&playv1.CastSpellOutsideCombatRequest{
		CampaignId: h.campaign, CasterCharacterId: h.pens.GetId(), SpellKey: blessSpell, Slot: &playv1.SpellSlot{Level: 1},
		TargetIds: targets, IdempotencyKey: newKey(), ConfirmedRules: castApart,
	}))).GetCast().GetId()
}

// blessBoth is a Bless on an NPC and on Caio's character, made with Caio alone in the scene.
func (h *hintTable) blessBoth() string {
	h.setSceneTo(h.caio)
	return h.bless(h.healer.GetId(), h.toren.GetId())
}

// effectOn is the id of the effect of the source on the character.
func (h *hintTable) effectOn(characterID, source string) string {
	res := must(h.master.lasting.ListCharacterEffects(h.t.Context(), rq(&playv1.ListCharacterEffectsRequest{CampaignId: h.campaign})))
	for _, e := range res.GetEffects() {
		if e.GetCharacterId() == characterID && e.GetSourceKey() == source {
			return e.GetId()
		}
	}
	h.t.Fatalf("no effect of %s on the character", source)
	return ""
}

func (h *hintTable) endEffect(characterID, source string, scope playv1.EffectEndScope) {
	must(h.master.lasting.EndLastingEffect(h.t.Context(), rq(&playv1.EndLastingEffectRequest{
		CampaignId: h.campaign, EffectId: h.effectOn(characterID, source), Scope: scope, IdempotencyKey: newKey(),
	})))
}

func (h *hintTable) give(characterID, key string, visible bool) {
	must(h.master.lasting.AddCharacterEffect(h.t.Context(), rq(&playv1.AddCharacterEffectRequest{
		CampaignId: h.campaign, CharacterIds: []string{characterID}, CatalogKey: key, PlayerVisible: proto.Bool(visible), IdempotencyKey: newKey(),
	})))
}

func (h *hintTable) setHitPoints(characterID string, hp int32) {
	must(h.master.play.AdjustCharacterVitals(h.t.Context(), rq(&playv1.AdjustCharacterVitalsRequest{
		CampaignId: h.campaign, CharacterId: characterID, IdempotencyKey: newKey(),
		ExpectedRevision: h.master.revisionOf(h.world, characterID), HitPointsCurrent: proto.Int32(hp),
	})))
}

// byNature are the events a road tells besides the two hints under test, to readers it works out by its own rules: the
// combat's, the map's, the scene's and the stream's own.
var byNature = []string{
	"Heartbeat", "CurrentMapChanged", "EncounterChanged", "TurnChanged", "CombatLogChanged", "CombatantMoved", "TokenMoved",
	"VisionChanged", "MapChanged", "SceneChanged", "SceneCheckRolled", "StageChanged", "HeldRollsChanged",
	"CreaturesChanged",
}

// heard runs the road and returns, for each stream, what it got of it apart from byNature: the events by name, the vitals
// with the character's ID.
func (h *hintTable) heard(road func()) [][]string {
	h.settle(h.streams...)
	from := make([]int, len(h.streams))
	for i, sw := range h.streams {
		from[i] = sw.count()
	}
	road()
	h.settle(h.streams...)
	out := make([][]string, len(h.streams))
	for i, sw := range h.streams {
		for _, ev := range sw.since(from[i]) {
			kind := strings.TrimSuffix(strings.TrimPrefix(fmt.Sprintf("%T", ev.GetEvent()), "*playv1.WatchGameSessionResponse_"), "_")
			if kind == vitalsKind {
				kind += " " + ev.GetVitalsChanged().GetVitals().GetCharacterId()
			}
			if !slices.Contains(byNature, kind) {
				out[i] = append(out[i], kind)
			}
		}
	}
	return out
}

// onlyHint checks that the readers in who got the hint of the casts once and nothing else, and the others nothing; vitals
// apart, which go to the master and the character's player alone (checkVitals).
func (h *hintTable) onlyHint(t *testing.T, name string, who int, road func()) {
	t.Helper()
	heard := h.heard(road)
	h.checkVitals(t, name, heard)
	for i, got := range heard {
		got = slices.DeleteFunc(got, func(kind string) bool { return strings.HasPrefix(kind, vitalsKind) })
		var want []string
		if who&(1<<i) != 0 {
			want = []string{castsHint}
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: %s got %v, want %v", name, h.streams[i].p.name, got, want)
		}
	}
}

// checkVitals checks that each vitals hint the road told reached the master and the character's player, and nobody else.
func (h *hintTable) checkVitals(t *testing.T, name string, heard [][]string) {
	t.Helper()
	owners := map[string]int{h.pens.GetId(): readsAna, h.toren.GetId(): readsCaio}
	got := map[string]int{}
	for i, kinds := range heard {
		for _, kind := range kinds {
			if id, ok := strings.CutPrefix(kind, vitalsKind+" "); ok {
				got[id] |= 1 << i
			}
		}
	}
	for id, who := range got {
		if want := readsMaster | owners[id]; who != want {
			t.Errorf("%s: the vitals of %s reached the readers %04b, want %04b", name, id, who, want)
		}
	}
}

// The hint that the casts changed reaches who may read a cast or an effect that changed, once, by every road.
func TestRN10_TheHintOfAChangedCastGoesToWhoMayReadIt(t *testing.T) {
	t.Parallel()
	h := newHintTable(t)
	h.checkRoadsThatEndACast(t)
	h.checkRoadsOfAnEffect(t)
	h.checkNewConcentration(t)
	h.checkCombatRoads(t)
	h.checkArmorRoads(t)
	h.checkCarriedCast(t)
	h.checkSpentEffect(t)
	h.checkCasterNoPlayerSees(t)
	h.checkDieAtGameTime(t)
}

func (h *hintTable) advance() {
	must(h.master.lasting.AdvanceGameTime(h.t.Context(), rq(&playv1.AdvanceGameTimeRequest{CampaignId: h.campaign, Seconds: 6, IdempotencyKey: newKey()})))
}

func (h *hintTable) checkRoadsThatEndACast(t *testing.T) {
	t.Helper()
	ctx := t.Context()
	const cast = readsMaster | readsAna | readsCaio

	h.blessBoth()
	h.onlyHint(t, "a correction to 0 hit points", cast, func() { h.setHitPoints(h.pens.GetId(), 0) })
	h.setHitPoints(h.pens.GetId(), 5)

	h.blessBoth()
	h.onlyHint(t, "a rest", cast, func() { h.rest(playv1.RestKind_REST_KIND_SHORT) })

	id := h.blessBoth()
	h.onlyHint(t, "an ended spell", cast, func() {
		must(h.master.casting.EndActiveSpell(ctx, rq(&playv1.EndActiveSpellRequest{CampaignId: h.campaign, CastId: id, IdempotencyKey: newKey()})))
	})

	h.longRest()
	h.blessBoth()
	h.onlyHint(t, "an ended casting", cast, func() {
		h.endEffect(h.toren.GetId(), blessSpell, playv1.EffectEndScope_EFFECT_END_SCOPE_CONCENTRATION_GROUP)
	})
}

// The effect of Bless on a character is its owner's and the master's to read.
func (h *hintTable) checkRoadsOfAnEffect(t *testing.T) {
	t.Helper()
	const effect = readsMaster | readsCaio

	h.blessBoth()
	h.onlyHint(t, "game time", effect, func() {
		h.advance()
	})
	h.onlyHint(t, "one ended effect", effect, func() {
		h.endEffect(h.toren.GetId(), blessSpell, playv1.EffectEndScope_EFFECT_END_SCOPE_THIS)
	})
	h.onlyHint(t, "an added effect", effect, func() { h.give(h.toren.GetId(), blessSpell, true) })
	h.onlyHint(t, "an added hidden effect", readsMaster, func() { h.give(h.pens.GetId(), armorSpell, false) })
}

// The new concentration ends a cast made with Duda alone in the scene, and is made with Ana alone in it.
func (h *hintTable) checkNewConcentration(t *testing.T) {
	t.Helper()
	h.longRest()
	h.setSceneTo(h.duda)
	h.bless(h.healer.GetId())
	h.setSceneTo(h.ana)
	h.onlyHint(t, "a new concentration", readsMaster|readsAna|readsDuda, func() { h.bless(h.healer.GetId()) })
}

func (h *hintTable) checkCombatRoads(t *testing.T) {
	t.Helper()
	ctx := t.Context()
	const cast = readsMaster | readsAna | readsCaio
	h.longRest()
	h.blessBoth()
	var id string
	h.onlyHint(t, "a combat's start", cast, func() {
		revealed := false
		id = must(h.master.combat.StartEncounter(ctx, rq(&playv1.StartEncounterRequest{
			CampaignId: h.campaign, IdempotencyKey: newKey(), Name: "Emboscada", MapPointId: h.pts["battle"].GetId(),
			Participants: []*playv1.Participant{{CharacterId: h.healer.GetId(), Hidden: &revealed}},
		}))).GetEncounter().GetId()
	})
	h.onlyHint(t, "a combat's end", cast, func() {
		must(h.master.combat.EndEncounter(ctx, rq(&playv1.EndEncounterRequest{CampaignId: h.campaign, EncounterId: id, IdempotencyKey: newKey()})))
	})
}

// Donning armor ends Mage Armor: a hidden one is the master's alone to hear of, one for everyone is everyone's.
func (h *hintTable) checkArmorRoads(t *testing.T) {
	t.Helper()
	wear := func(characterID, class string, level int32) func() {
		return func() {
			h.editSheet(characterID, func() *charactersv1.CharacterSheet {
				sheet := h.fullSheet(class, "race:human", level)
				sheet.GetFull().ArmorKey = "equipment:leather-armor"
				if class == "class:cleric" {
					sheet.GetFull().PreparedSpellKeys = []string{blessSpell}
				}
				return sheet
			})
		}
	}
	h.longRest() // no effect with a clock is left
	h.give(h.pens.GetId(), armorSpell, false)
	h.onlyHint(t, "armor over a hidden effect", readsMaster, wear(h.pens.GetId(), "class:cleric", 3))
	h.give(h.toren.GetId(), armorSpell, true)
	h.onlyHint(t, "armor over an effect for everyone", readsMaster|readsAna|readsCaio|readsDuda, wear(h.toren.GetId(), "class:wizard", 1))
}

// A concentration broken in a fight ends its cast when the combat does.
func (h *hintTable) checkCarriedCast(t *testing.T) {
	t.Helper()
	ctx := t.Context()
	h.longRest()
	h.blessBoth()
	encounter := must(h.master.combat.StartEncounter(ctx, rq(&playv1.StartEncounterRequest{
		CampaignId: h.campaign, IdempotencyKey: newKey(), Name: "Emboscada", MapPointId: h.pts["battle"].GetId(),
		Participants: []*playv1.Participant{{CharacterId: h.healer.GetId()}},
	}))).GetEncounter()
	i := slices.IndexFunc(encounter.GetCombatants(), func(c *playv1.Combatant) bool { return c.GetCharacterId() == h.pens.GetId() })
	must(h.master.combat.EndConcentration(ctx, rq(&playv1.EndConcentrationRequest{
		CampaignId: h.campaign, EncounterId: encounter.GetId(), CombatantId: encounter.GetCombatants()[i].GetId(), IdempotencyKey: newKey(),
	})))
	h.onlyHint(t, "a carried cast closed at the combat's end", readsMaster|readsAna|readsCaio, func() {
		must(h.master.combat.EndEncounter(ctx, rq(&playv1.EndEncounterRequest{CampaignId: h.campaign, EncounterId: encounter.GetId(), IdempotencyKey: newKey()})))
	})
}

// A check takes the die of Guidance, or a saving throw that of Resistance, and the effect ends.
func (h *hintTable) checkSpentEffect(t *testing.T) {
	t.Helper()
	ctx := t.Context()
	h.longRest()
	h.setSceneTo(h.caio)
	h.give(h.toren.GetId(), "spell:guidance", true)
	h.give(h.toren.GetId(), "spell:resistance", true)
	actions := must(h.caio.play.GetOpenScene(ctx, rq(&playv1.GetOpenSceneRequest{CampaignId: h.campaign}))).GetScene().GetActions()
	h.onlyHint(t, "a spent effect", readsMaster|readsCaio, func() {
		must(h.caio.play.RollSceneCheck(ctx, rq(&playv1.RollSceneCheckRequest{
			CampaignId: h.campaign, ActionId: actions[0].GetId(), IdempotencyKey: newKey(), Roll: &playv1.RollSceneCheckRequest_RollInApp{RollInApp: true},
		})))
	})
}

// The cast of an NPC that is off the stage is the master's to read; its effect on Toren, by Caio too.
func (h *hintTable) checkCasterNoPlayerSees(t *testing.T) {
	t.Helper()
	ctx := t.Context()
	const hearers = readsMaster | readsCaio
	h.editSheet(h.casterNPC.GetId(), func() *charactersv1.CharacterSheet {
		sheet := h.fullSheet("class:cleric", "race:human", 3)
		sheet.GetFull().PreparedSpellKeys = []string{blessSpell}
		sheet.GetFull().Classes[0].Subclass = &charactersv1.ClassLevel_SubclassKey{SubclassKey: "subclass:life"}
		return sheet
	})
	bless := func() string {
		return must(h.master.casting.CastSpellOutsideCombat(ctx, rq(&playv1.CastSpellOutsideCombatRequest{
			CampaignId: h.campaign, CasterCharacterId: h.casterNPC.GetId(), SpellKey: blessSpell, Slot: &playv1.SpellSlot{Level: 1},
			TargetIds: []string{h.toren.GetId()}, IdempotencyKey: newKey(), ConfirmedRules: castApart,
		}))).GetCast().GetId()
	}
	h.longRest()
	h.setSceneTo(h.duda)
	var id string
	h.onlyHint(t, "a cast by an NPC off the stage", hearers, func() { id = bless() })
	h.onlyHint(t, "its end", hearers, func() {
		must(h.master.casting.EndActiveSpell(ctx, rq(&playv1.EndActiveSpellRequest{CampaignId: h.campaign, CastId: id, IdempotencyKey: newKey()})))
	})
	bless()
	h.onlyHint(t, "its end by a rest", hearers, func() { h.rest(playv1.RestKind_REST_KIND_SHORT) })
}

// Game time counts down the die Toren, a bard, gave to Ana's character, which everyone hears.
func (h *hintTable) checkDieAtGameTime(t *testing.T) {
	t.Helper()
	h.longRest()
	h.editSheet(h.toren.GetId(), func() *charactersv1.CharacterSheet {
		sheet := h.fullSheet("class:bard", "race:human", 3)
		sheet.GetFull().Classes[0].Subclass = &charactersv1.ClassLevel_SubclassKey{SubclassKey: "subclass:lore"}
		return sheet
	})
	h.longRest()
	must(h.caio.resources.GiveBardicInspirationOutside(t.Context(), rq(&playv1.GiveBardicInspirationOutsideRequest{
		CampaignId: h.campaign, TargetCharacterId: h.pens.GetId(), IdempotencyKey: newKey(),
	})))
	h.onlyHint(t, "game time over a die", readsMaster|readsAna|readsCaio|readsDuda, h.advance)
}
