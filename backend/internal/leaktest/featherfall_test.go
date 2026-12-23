package leaktest

import (
	"slices"
	"testing"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	mapsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// The creatures a Feather Fall saved are the other side of its line (RN-10): with all of them hidden, then or now, the line and
// its live hint are the reactor's own player's and the master's; with one in the open the others read the line with that one.

const featherLine = "usou Queda Suave"

// featherSheet is a wizard who has Feather Fall ready.
func (w *world) featherSheet() *charactersv1.CharacterSheet {
	sheet := w.fullSheet("class:wizard", "race:human", 1)
	sheet.GetFull().KnownSpellKeys = []string{"spell:feather-fall"}
	sheet.GetFull().PreparedSpellKeys = []string{"spell:feather-fall"}
	return sheet
}

// setHidden hides a combatant from the players or shows it.
func (w *world) setHidden(c *playv1.Combatant, hidden bool) {
	w.t.Helper()
	must(w.master.combat.SetCombatantHidden(w.t.Context(), rq(&playv1.SetCombatantHiddenRequest{
		CampaignId: w.campaign, EncounterId: w.encounter.GetId(), CombatantId: c.GetId(), IdempotencyKey: newKey(), Hidden: hidden,
	})))
}

// fallWithAWizard is a combat where the creatures fall in a pit, each on its square, and somebody who has Feather Fall sees them
// from the square at: Toren, or an NPC wizard in the open when npc says so. It returns the window that asks for the reaction.
func (w *world) fallWithAWizard(npc bool, at [2]int32, falling ...placement) *playv1.ReactionWindow {
	w.t.Helper()
	ctx := w.t.Context()
	m := w.master
	reactor := w.combatant(w.toren)
	if npc {
		mage := must(m.characters.CreateCharacter(ctx, rq(&charactersv1.CreateCharacterRequest{
			CampaignId: w.campaign, Kind: charactersv1.CharacterKind_CHARACTER_KIND_ENEMY, Name: "Guarda da ponte", Sheet: w.featherSheet(),
		}))).GetCharacter()
		shown := false
		w.scriptD20(ownFace)
		w.encounter = must(m.combat.AddCombatants(ctx, rq(&playv1.AddCombatantsRequest{
			CampaignId: w.campaign, EncounterId: w.encounter.GetId(), IdempotencyKey: newKey(), Participants: []*playv1.Participant{{CharacterId: mage.GetId(), Hidden: &shown}},
		}))).GetEncounter()
		reactor = w.combatantOf(w.encounter, mage.GetId())
	} else {
		must(m.characters.UpdateCharacter(ctx, rq(&charactersv1.UpdateCharacterRequest{
			CampaignId: w.campaign, CharacterId: w.toren.GetId(), Revision: w.toren.GetRevision(), Name: w.toren.GetName(), Sheet: w.featherSheet(),
		})))
	}
	w.placeForced(m, w.encounter.GetId(), append([]placement{{reactor.GetId(), at[0], at[1]}}, falling...)...)
	var ids []string
	for _, f := range falling {
		ids = append(ids, f.id)
	}
	pit := w.point(w.fogMap, mapsv1.MapPointKind_MAP_POINT_KIND_TRAP, "Fosso do teste", "um fosso fundo", 10, 14, func(r *mapsv1.CreateMapPointRequest) {
		r.Trap = &mapsv1.TrapSpec{
			NoticeDc: trapNotice, FindDc: trapFind, AreaSize: 1, Trigger: rulesv1.TrapTrigger_TRAP_TRIGGER_MANUAL, PresetKey: "trap:simple-pit",
			Effect: &rulesv1.TrapEffect{Damage: []*rulesv1.TrapDamage{{Dice: "1d6", DamageTypeKey: "damage-type:bludgeoning"}}},
		}
	})
	must(m.play.FireTrap(ctx, rq(&playv1.FireTrapRequest{
		CampaignId: w.campaign, MapId: w.fogMap, PointId: pit.GetId(), TargetIds: ids, IdempotencyKey: newKey(),
	})))
	win := windowOfKind(m, w, playv1.ReactionKind_REACTION_KIND_FEATHER_FALL)
	if win == nil {
		w.t.Fatal("nobody is asked for a Feather Fall")
	}
	return win
}

// featherReads is what a person reads of a Feather Fall's line: whether they have it and which labels it names.
func (w *world) featherReads(p *person, labels ...string) (line bool, named []string) {
	w.t.Helper()
	for _, e := range w.logOfPerson(p) {
		text := e.GetReactionTextPt()
		if !contains([]byte(text), featherLine) {
			continue
		}
		line = true
		if contains([]byte(text), "ninguém") {
			w.t.Errorf("%s reads that nobody was saved: %q", p.name, text)
		}
		for _, l := range labels {
			if contains([]byte(text), l) {
				named = append(named, l)
			}
		}
	}
	return line, named
}

// featherCase is a Feather Fall over one or two creatures and who reads its line then.
type featherCase struct {
	npc         bool // the reactor is the master's wizard, else Toren
	saves       int  // how many of the two it saves
	before      int  // how many of the saved are hidden when it is cast
	later       int  // how many of the saved the master hides after it (the others are shown)
	table, told bool // the other players read a line, and are told of it at the answer
	names       int  // how many of the saved that line names (the last ones)
}

func TestRN10_AFeatherFallsLineFollowsTheRuleForTheHiddenItSaved(t *testing.T) {
	for name, tc := range map[string]featherCase{
		"one in the open":                    {npc: true, saves: 1, table: true, told: true, names: 1},
		"one hidden before":                  {npc: true, saves: 1, before: 1},
		"one of two hidden before":           {npc: true, saves: 2, before: 1, table: true, told: true, names: 1},
		"a player's own, one hidden later":   {saves: 1, later: 1, told: true},
		"a player's own, one of two later":   {saves: 2, later: 1, table: true, told: true, names: 1},
		"a player's own, both hidden later":  {saves: 2, later: 2, told: true},
		"a player's own, both in the open":   {saves: 2, table: true, told: true, names: 2},
		"the master's, both hidden before":   {npc: true, saves: 2, before: 2},
		"the master's, one hidden each time": {npc: true, saves: 2, before: 1, later: 2, told: true},
	} {
		t.Run(name, func(t *testing.T) { tc.check(t) })
	}
}

func (tc featherCase) check(t *testing.T) {
	t.Helper()
	w := newWorld(t)
	pair := []*playv1.Combatant{w.combatant(w.seenNPC), w.combatant(w.bandit)}
	for _, c := range pair {
		w.setHidden(c, false)
	}
	w.withoutFog()
	win := w.fallWithAWizard(tc.npc, [2]int32{11, 14}, placement{pair[0].GetId(), 12, 14}, placement{pair[1].GetId(), 13, 14})
	saved := pair[2-tc.saves:]
	w.hideFirst(saved, tc.before)
	if told := tc.answer(w, win, saved); told != tc.told {
		t.Errorf("Ana is told the log changed = %v, want %v", told, tc.told)
	}
	w.hideFirst(saved, tc.later) // the ones hidden before are shown now, which gives no line back
	tc.checkReaders(t, w, saved)
}

// hideFirst hides the first n of the creatures from the players and shows the others.
func (w *world) hideFirst(cs []*playv1.Combatant, n int) {
	w.t.Helper()
	for i, c := range cs {
		w.setHidden(c, i < n)
	}
}

// answer casts the Feather Fall over the creatures and says whether Ana is told that the log changed.
func (tc featherCase) answer(w *world, win *playv1.ReactionWindow, saved []*playv1.Combatant) bool {
	w.t.Helper()
	who := w.master
	if !tc.npc {
		who = w.caio
	}
	return w.castFeather(who, win, saved)
}

// castFeather has the person cast the Feather Fall of the window over the creatures and says whether Ana is told that the log
// changed.
func (w *world) castFeather(who *person, win *playv1.ReactionWindow, saved []*playv1.Combatant) bool {
	w.t.Helper()
	var ids []string
	for _, c := range saved {
		ids = append(ids, c.GetId())
	}
	ana := w.watchStream(w.ana)
	w.settle(ana)
	n := ana.count()
	must(who.combat.AnswerReaction(w.t.Context(), rq(&playv1.AnswerReactionRequest{
		CampaignId: w.campaign, EncounterId: w.encounter.GetId(), WindowId: win.GetId(), Answer: playv1.ReactionChoice_REACTION_CHOICE_USE,
		Slot: &playv1.SpellSlot{Level: 1}, CreatureIds: ids, IdempotencyKey: newKey(),
	})))
	w.settle(ana)
	return slices.ContainsFunc(ana.since(n), func(ev *playv1.WatchGameSessionResponse) bool { return ev.GetCombatLogChanged() != nil })
}

// checkReaders checks who reads the line and which of the saved it names to each.
func (tc featherCase) checkReaders(t *testing.T, w *world, saved []*playv1.Combatant) {
	t.Helper()
	var labels []string
	for _, c := range saved {
		labels = append(labels, c.GetLabel())
	}
	shown := labels[len(labels)-tc.names:]
	for _, r := range []struct {
		p    *person
		line bool
		want []string
	}{{w.ana, tc.table, shown}, {w.caio, tc.table || !tc.npc, shown}, {w.master, true, labels}} {
		if line, named := w.featherReads(r.p, labels...); line != r.line || !slices.Equal(named, r.want) {
			t.Errorf("%s reads the line = %v naming %q, want %v naming %q", r.p.name, line, named, r.line, r.want)
		}
	}
}
