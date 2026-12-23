package play

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	mapsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1"
	"github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1/mapsv1connect"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// The fights of the random player: the classes of the party, the creatures it may meet and what
// is special about each. The seed draws the spells and the creatures.

// undoFight is the template of a fight.
type undoFight struct {
	name      string
	theatre   bool
	party     func(p *undoPlayer) []undoHeroSpec
	creatures func(p *undoPlayer) []string
	// lowHitPoints starts the party at 1 to 4 hit points.
	lowHitPoints bool
	// table runs before the party is made: it adds the table's own content.
	table func(p *undoPlayer)
	// before runs with the session open and the map set, before the combat starts.
	before func(p *undoPlayer)
	// setup runs with the combat in SETUP, before anyone is placed.
	setup func(p *undoPlayer)
	// prepared are spells a class of the party always takes, besides those the seed draws.
	prepared map[string]string
}

type undoHeroSpec struct {
	class string
	level int32
}

// undoHero is a character of the party.
type undoHero struct {
	id, name, class string
	level           int32
	owner           *user
}

// undoCasting says how a class picks its spells.
type undoCasting int

const (
	castsNothing undoCasting = iota
	castsFull
	castsHalf
	castsPact
)

// undoClass is what a class gets on its sheet.
type undoClass struct {
	subclass   string
	subclassAt int32
	scores     [6]int32 // str, dex, con, int, wis, cha
	armor      string
	shield     bool
	weapons    []string
	casting    undoCasting
	cantrips   int    // at level 1
	firstOne   string // a cantrip that damages, always taken
	known      func(level int32) int
	prepared   func(level int32) int
	book       bool     // a wizard's spell book: the known spells hold the prepared ones
	choices    []string // picks the sheet must have, besides those choicetest makes
}

func undoClasses() map[string]undoClass {
	wis := func(level int32) int { return 3 + int(level) }
	return map[string]undoClass{
		"class:fighter":   {subclass: "subclass:champion", subclassAt: 3, scores: [6]int32{16, 13, 15, 10, 12, 8}, armor: "equipment:chain-mail", shield: true, weapons: []string{"equipment:longsword", "equipment:javelin"}},
		"class:rogue":     {subclass: "subclass:thief", subclassAt: 3, scores: [6]int32{10, 16, 14, 12, 10, 13}, armor: "equipment:leather-armor", weapons: []string{rapier, "equipment:shortbow"}},
		"class:barbarian": {subclass: "subclass:berserker", subclassAt: 3, scores: [6]int32{16, 14, 15, 8, 10, 10}, weapons: []string{"equipment:greataxe", "equipment:javelin"}},
		"class:monk":      {subclass: "subclass:open-hand", subclassAt: 3, scores: [6]int32{10, 16, 14, 10, 15, 8}, weapons: []string{"equipment:shortsword", "equipment:dart"}},
		"class:wizard": {
			subclass: "subclass:evocation", subclassAt: 2, scores: [6]int32{8, 14, 14, 16, 12, 10}, weapons: []string{"equipment:quarterstaff"},
			casting: castsFull, cantrips: 3, firstOne: fireBolt, prepared: wis, book: true,
		},
		"class:cleric": {
			subclass: "subclass:life", subclassAt: 1, scores: [6]int32{13, 10, 14, 8, 16, 12}, armor: "equipment:scale-mail", shield: true, weapons: []string{"equipment:mace"},
			casting: castsFull, cantrips: 3, firstOne: "spell:sacred-flame", prepared: wis,
		},
		"class:sorcerer": {
			subclass: "subclass:draconic", subclassAt: 1, scores: [6]int32{8, 14, 14, 10, 12, 16}, weapons: []string{"equipment:dagger"},
			casting: castsFull, cantrips: 4, firstOne: fireBolt, known: func(level int32) int { return int(level) + 1 },
		},
		"class:druid": {
			subclass: "subclass:land", subclassAt: 2, scores: [6]int32{10, 14, 14, 10, 16, 8}, armor: "equipment:leather-armor", shield: true, weapons: []string{"equipment:quarterstaff"},
			casting: castsFull, cantrips: 2, firstOne: "spell:produce-flame", prepared: wis,
		},
		"class:ranger": {
			subclass: "subclass:hunter", subclassAt: 3, scores: [6]int32{12, 16, 14, 10, 14, 8}, armor: "equipment:scale-mail", weapons: []string{"equipment:longbow", "equipment:shortsword"},
			casting: castsHalf, known: func(level int32) int { return int(level)/2 + 2 },
		},
		"class:warlock": {
			subclass: "subclass:fiend", subclassAt: 1, scores: [6]int32{8, 14, 14, 12, 10, 16}, armor: "equipment:leather-armor", weapons: []string{"equipment:dagger"},
			casting: castsPact, cantrips: 2, firstOne: "spell:eldritch-blast", known: func(level int32) int { return int(level) + 1 },
		},
		"class:paladin": {
			subclass: "subclass:devotion", subclassAt: 3, scores: [6]int32{16, 10, 14, 8, 10, 14}, armor: "equipment:chain-mail", shield: true, weapons: []string{"equipment:longsword", "equipment:javelin"},
			casting: castsHalf, prepared: func(level int32) int { return 2 + int(level)/2 },
		},
		"class:bard": {
			subclass: "subclass:lore", subclassAt: 3, scores: [6]int32{8, 14, 14, 12, 10, 16}, armor: "equipment:leather-armor", weapons: []string{rapier},
			casting: castsFull, cantrips: 2, firstOne: "spell:vicious-mockery", known: func(level int32) int { return int(level) + 3 },
		},
	}
}

func (k undoClass) maxSpellLevel(level int32) int {
	switch k.casting {
	case castsFull:
		return int(level+1) / 2
	case castsPact:
		return min(int(level+1)/2, 5)
	case castsHalf:
		if level < 2 {
			return 0
		}
		return int(level-1)/4 + 1
	}
	return 0
}

// drawSpells draws n of the class's spells of the levels, in the order of the list.
func (p *undoPlayer) drawSpells(class string, n int, levels []int, without string) []string {
	var keys []string
	for _, s := range p.a.h.content.ListSpells(rules.SpellFilter{Class: class, Levels: levels}) {
		if s.Key != without {
			keys = append(keys, s.Key)
		}
	}
	return sample(p, keys, n)
}

// drawSheet is a sheet of the class at the level.
func (p *undoPlayer) drawSheet(class string, level int32) *charactersv1.CharacterSheet {
	k := undoClasses()[class]
	sub := ""
	if level >= k.subclassAt {
		sub = k.subclass
		if own := p.subclass[class]; own != "" {
			sub = own
		}
	}
	full := &charactersv1.FullSheet{
		BaseScores: &rulesv1.AbilityScores{Strength: k.scores[0], Dexterity: k.scores[1], Constitution: k.scores[2], Intelligence: k.scores[3], Wisdom: k.scores[4], Charisma: k.scores[5]},
		RaceKey:    "race:human", Classes: []*charactersv1.ClassLevel{classLevel(class, level, sub)},
		ArmorKey: k.armor, Shield: k.shield, WeaponKeys: k.weapons, FeatureChoiceKeys: styleOf(class, level, k.choices),
	}
	if k.cantrips > 0 {
		n := k.cantrips + min(int(level)/4, 1) + int(level)/10
		full.CantripKeys = append([]string{k.firstOne}, p.drawSpells(class, n-1, []int{0}, k.firstOne)...)
	}
	p.drawLeveled(full, k, class, level)
	if extra := p.prepared[class]; extra != "" && !slices.Contains(full.PreparedSpellKeys, extra) {
		full.PreparedSpellKeys[0] = extra
	}
	if class == "class:warlock" && level >= 3 {
		full.FeatureChoiceKeys = append(full.FeatureChoiceKeys, "feature:pact-of-the-chain")
	}
	return &charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Full{Full: full}}
}

func (p *undoPlayer) drawLeveled(full *charactersv1.FullSheet, k undoClass, class string, level int32) {
	top := k.maxSpellLevel(level)
	if top == 0 {
		return
	}
	var levels []int
	for l := 1; l <= top; l++ {
		levels = append(levels, l)
	}
	switch {
	case k.book:
		n := k.prepared(level)
		full.KnownSpellKeys = p.drawSpells(class, n+4, levels, "")
		full.PreparedSpellKeys = sample(p, full.KnownSpellKeys, n)
	case k.prepared != nil:
		full.PreparedSpellKeys = p.drawSpells(class, k.prepared(level), levels, "")
	default:
		full.KnownSpellKeys = p.drawSpells(class, k.known(level), levels, "")
	}
}

// createHero draws sheets until the app takes one.
func (p *undoPlayer) createHero(owner *user, name string, spec undoHeroSpec) *undoHero {
	var err error
	for range 30 {
		var res *connect.Response[charactersv1.CreateCharacterResponse]
		res, err = owner.characters.CreateCharacter(p.t.Context(), connect.NewRequest(&charactersv1.CreateCharacterRequest{
			CampaignId: p.a.campaignID, Kind: charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, Name: name, Sheet: p.drawSheet(spec.class, spec.level),
		}))
		if err == nil {
			return &undoHero{id: res.Msg.GetCharacter().GetId(), name: name, class: spec.class, level: spec.level, owner: owner}
		}
		p.st.redraws++
	}
	p.t.Fatalf("CreateCharacter(%s %s %d) error = %v", name, spec.class, spec.level, err)
	return nil
}

// of is the party of a template that fixes the three classes and the level.
func of(level int32, classes ...string) func(*undoPlayer) []undoHeroSpec {
	return func(*undoPlayer) []undoHeroSpec {
		out := make([]undoHeroSpec, len(classes))
		for i, c := range classes {
			out[i] = undoHeroSpec{class: c, level: level}
		}
		return out
	}
}

// drawnFrom is two or three creatures of the list.
func drawnFrom(keys ...string) func(*undoPlayer) []string {
	return func(p *undoPlayer) []string { return sample(p, keys, 2+p.rng.IntN(2)) }
}

// undoFights are the fights, by name.
func undoFights() []undoFight {
	return []undoFight{
		{name: "armas", table: (*undoPlayer).warcries, party: of(5, "class:fighter", "class:rogue", "class:barbarian"), creatures: drawnFrom("monster:knight", "monster:ogre", "monster:goblin")},
		{name: "magia", party: of(5, "class:wizard", "class:cleric", "class:sorcerer"), creatures: drawnFrom("monster:ogre", "monster:ghoul", "monster:cult-fanatic", "monster:priest")},
		{
			name: "natureza", party: of(5, "class:druid", "class:ranger", "class:warlock"), creatures: drawnFrom("monster:giant-spider", "monster:wolf", "monster:dire-wolf"),
			before: (*undoPlayer).bindFamiliar,
		},
		{name: "ki", party: of(5, "class:monk", "class:paladin", "class:bard"), creatures: drawnFrom("monster:bandit-captain", "monster:thug", "monster:wight")},
		{name: "lenda", party: of(11, "class:fighter", "class:wizard", "class:cleric"), creatures: func(p *undoPlayer) []string {
			return []string{one(p, []string{"monster:unicorn", "monster:adult-black-dragon"}), "monster:kobold"}
		}},
		{name: "montaria", party: of(5, "class:paladin", "class:fighter", "class:rogue"), creatures: func(*undoPlayer) []string {
			return []string{"monster:ogre", "monster:wolf", "monster:warhorse"}
		}, before: (*undoPlayer).mountsAndTrap, setup: (*undoPlayer).tameWarhorse, prepared: map[string]string{"class:paladin": "spell:find-steed"}},
		{name: "teatro", theatre: true, party: anyThree(5, 5), creatures: anyTwo()},
		{name: "baixo", party: anyThree(1, 3), creatures: anyTwo(), lowHitPoints: true},
	}
}

// anyThree are three classes drawn from all of them, at a level drawn between the two.
func anyThree(low, high int32) func(*undoPlayer) []undoHeroSpec {
	return func(p *undoPlayer) []undoHeroSpec {
		var classes []string
		for c := range undoClasses() {
			classes = append(classes, c)
		}
		slices.Sort(classes)
		level := low + toInt32(p.rng.IntN(int(high-low)+1))
		var out []undoHeroSpec
		for _, c := range sample(p, classes, 3) {
			out = append(out, undoHeroSpec{class: c, level: level})
		}
		return out
	}
}

// anyTwo are two creatures of the lists of the other fights.
func anyTwo() func(*undoPlayer) []string {
	all := []string{
		"monster:knight", "monster:ogre", "monster:goblin", "monster:ghoul", "monster:cult-fanatic", "monster:priest",
		"monster:giant-spider", "monster:wolf", "monster:dire-wolf", "monster:bandit-captain", "monster:thug", "monster:wight",
	}
	return func(p *undoPlayer) []string { return sample(p, all, 2) }
}

// heroOf is the character of the class, or nil.
func (p *undoPlayer) heroOf(class string) *undoHero {
	for _, h := range p.heroes {
		if h.class == class {
			return h
		}
	}
	return nil
}

// summon casts a summoning spell outside the combat for the character; a refusal is counted.
func (p *undoPlayer) summon(h *undoHero, spell, form, kind string, ritual bool, slot *playv1.SpellSlot) {
	err := undoCall(p, h.owner.play.CastSummon, &playv1.CastSummonRequest{
		CampaignId: p.a.campaignID, CharacterId: h.id, SpellKey: spell, Ritual: ritual, Slot: slot, IdempotencyKey: newKey(),
		Summon: &playv1.SummonChoice{CreatureKeys: []string{form}, CreatureType: kind},
	})
	if err != nil {
		p.refusedPick(undoPick{source: "setup", name: "CastSummon " + spell}, err)
	}
}

// bindFamiliar gives the warlock a familiar of the Pact of the Chain.
func (p *undoPlayer) bindFamiliar() {
	p.summon(p.heroOf("class:warlock"), "spell:find-familiar", one(p, []string{"monster:imp", "monster:pseudodragon", "monster:sprite"}), "", true, nil)
}

// mountsAndTrap gives the paladin a steed and lays four traps that fire on entering their square.
func (p *undoPlayer) mountsAndTrap() {
	t, a := p.t, p.a
	p.summon(p.heroOf("class:paladin"), "spell:find-steed", "monster:warhorse", "fey", false, &playv1.SpellSlot{Level: 2})
	msvc, server := a.h.mapsServiceOn(t, a.h.content)
	t.Cleanup(server.Close)
	a.h.svc.SetTraps(msvc)
	msvc.SetTrapFirer(a.h.svc)
	maps := mapsv1connect.NewMapServiceClient(&http.Client{Transport: userTransport{userID: a.master.id, next: server.Client().Transport}}, server.URL)
	for _, sq := range sample(p, [][2]int{{0, 3}, {2, 1}, {2, 5}, {3, 3}, {4, 2}, {4, 5}, {7, 4}}, 4) {
		p.layTrap(maps, sq[0], sq[1])
	}
}

// layTrap lays a trap that knocks prone who enters the square.
func (p *undoPlayer) layTrap(maps mapsv1connect.MapServiceClient, col, row int) {
	t, a := p.t, p.a
	_, err := maps.CreateMapPoint(t.Context(), connect.NewRequest(&mapsv1.CreateMapPointRequest{
		CampaignId: a.campaignID, MapId: a.mapID, Kind: mapsv1.MapPointKind_MAP_POINT_KIND_TRAP, Name: "Fosso",
		XBp: toInt32((2*col + 1) * 10000 / 16), YBp: toInt32((2*row + 1) * 10000 / 16),
		Trap: &mapsv1.TrapSpec{
			NoticeDc: 15, FindDc: 15, AreaSize: 1, Trigger: rulesv1.TrapTrigger_TRAP_TRIGGER_ENTER,
			Effect: &rulesv1.TrapEffect{
				Save: &rulesv1.TrapSaveEffect{
					Ability: rulesv1.Ability_ABILITY_DEXTERITY, Dc: 13, AppliesTo: rulesv1.TrapSaveApplies_TRAP_SAVE_APPLIES_CAUGHT,
					OnFail: &rulesv1.TrapOnFail{Condition: &rulesv1.TrapCondition{ConditionKey: "condition:prone"}},
					OnPass: rulesv1.TrapPassOutcome_TRAP_PASS_OUTCOME_NONE,
				},
				Targets: rulesv1.TrapTargets_TRAP_TARGETS_AREA,
			},
		},
	}))
	if err != nil {
		t.Fatalf("CreateMapPoint(trap) error = %v", err)
	}
}

// warcries gives the fighter a subclass of the table whose features are used with UseFeature: a heal, a state with
// a choice, a mark, and a reaction with a trigger.
func (p *undoPlayer) warcries() {
	ally := &rulesv1.FeatureTargets{Min: 1, Max: 2, Who: rulesv1.FeatureTargetWho_FEATURE_TARGET_WHO_ALLY, RangeFt: 30}
	enemy := &rulesv1.FeatureTargets{Min: 1, Max: 1, Who: rulesv1.FeatureTargetWho_FEATURE_TARGET_WHO_ENEMY, RangeFt: 10}
	self := &rulesv1.FeatureTargets{Who: rulesv1.FeatureTargetWho_FEATURE_TARGET_WHO_SELF}
	shield := &rulesv1.TableSpellEffect{Modifiers: []*rulesv1.TableEffectModifier{{Kind: rulesv1.TableEffectModifierKind_TABLE_EFFECT_MODIFIER_KIND_TEMP_HP, Value: 3}}}
	halo := useOf(rulesv1.UseScope_USE_SCOPE_COMBAT, "4", enemy, nil)
	halo.Trigger = &rulesv1.FeatureTrigger{Kinds: []rulesv1.FeatureTriggerKind{whenItStarts, whenItMoves}, RangeFt: 10}
	features := []*rulesv1.TableFeature{
		grantFeature("Brado", "bonus_action", "", useOf(rulesv1.UseScope_USE_SCOPE_COMBAT, "4", ally, &rulesv1.FeatureApplies{Heal: "1d6", TempHp: "2"})),
		grantFeature("Postura", "action", "", useOf(rulesv1.UseScope_USE_SCOPE_TURN, "1", self, &rulesv1.FeatureApplies{Effect: shield, EffectRounds: 3}, "fogo", "gelo")),
		grantFeature("Marca", "free", "", useOf(rulesv1.UseScope_USE_SCOPE_COMBAT, "3", enemy, nil)),
		grantFeature("Halo", "reaction", "", halo),
	}
	res, err := p.a.master.table.CreateTableEntry(p.t.Context(), connect.NewRequest(&rulesv1.CreateTableEntryRequest{
		CampaignId: p.a.campaignID, Body: &rulesv1.CreateTableEntryRequest_TableSubclass{TableSubclass: &rulesv1.TableSubclass{
			NamePt: "Mestre dos Brados", ClassKey: "class:fighter", DescPt: []string{"Brados."},
			Levels: []*rulesv1.TableSubclassLevel{{Level: 3, Features: features}},
		}},
	}))
	if err != nil {
		p.t.Fatalf("CreateTableEntry() error = %v", err)
	}
	p.subclass = map[string]string{"class:fighter": res.Msg.GetEntry().GetKey()}
}

// tameWarhorse puts the warhorse of the creatures on the party's side, as a mount.
func (p *undoPlayer) tameWarhorse() {
	for _, c := range p.combatants() {
		if c.GetMonsterKey() != "monster:warhorse" || c.GetKind() != playv1.CombatantKind_COMBATANT_KIND_NPC {
			continue
		}
		campaign, enc := p.a.campaignID, p.e.GetId()
		p.mustDo("SetCombatantSide", undoCall(p, p.a.master.combat.SetCombatantSide, &playv1.SetCombatantSideRequest{
			CampaignId: campaign, EncounterId: enc, CombatantId: c.GetId(), Side: playv1.CombatantSide_COMBATANT_SIDE_PARTY, IdempotencyKey: newKey(),
		}))
		p.mustDo("SetCombatantMount", undoCall(p, p.a.master.combat.SetCombatantMount, &playv1.SetCombatantMountRequest{
			CampaignId: campaign, EncounterId: enc, CombatantId: c.GetId(), Kind: "controlled", IdempotencyKey: newKey(),
		}))
	}
}

// newUndoPlayer makes the campaign, the party and the fight of a seed, in combat.
func newUndoPlayer(t *testing.T, f undoFight, seed uint64, out *undoOut) *undoPlayer {
	t.Helper()
	p := &undoPlayer{t: t, fight: f.name, seed: seed, rng: undoRand(seed, f.name), out: out, st: newUndoStats(), theatre: f.theatre, owners: map[string]*user{}, prepared: f.prepared}
	h := buildHarness(t, harnessOptions{watched: true, sharedRoller: true})
	h.roller.source = p.rng.split()
	p.watch = h.watch
	a := &armed{h: h, master: h.newUser("Samuel"), caio: h.newUser("Caio"), ana: h.newUser("Ana"), bia: h.newUser("Bia")}
	a.campaignID = h.newCampaign(a.master, "Mirathel", a.caio, a.ana, a.bia)
	p.a = a
	if f.table != nil {
		f.table(p)
	}
	players := []*user{a.caio, a.ana, a.bia}
	names := []string{"Toren", "Pensantus", "Brisa"}
	for i, spec := range f.party(p) {
		hero := p.createHero(players[i], names[i], spec)
		p.heroes = append(p.heroes, hero)
		p.owners[hero.id] = hero.owner
	}
	a.master.start(t, a.campaignID)
	if !f.theatre {
		a.mapID = h.newMapOf(a.campaignID, 8, 400, 400)
		if _, err := a.master.play.SetCurrentMap(t.Context(), connect.NewRequest(&playv1.SetCurrentMapRequest{CampaignId: a.campaignID, MapId: a.mapID})); err != nil {
			t.Fatalf("SetCurrentMap() error = %v", err)
		}
	}
	if f.before != nil {
		f.before(p)
	}
	p.startFight(f)
	return p
}

// startFight puts the creatures in a combat, rolls the initiative, places everyone and begins.
func (p *undoPlayer) startFight(f undoFight) {
	t, a := p.t, p.a
	creatures := f.creatures(p)
	req := &playv1.StartEncounterRequest{CampaignId: a.campaignID, IdempotencyKey: newKey(), Name: "Emboscada na estrada"}
	for _, k := range creatures {
		req.Monsters = append(req.Monsters, &playv1.MonsterGroup{CreatureKey: k, Count: 1})
	}
	if f.theatre {
		req.Mode = playv1.EncounterMode_ENCOUNTER_MODE_THEATRE
	}
	res, err := a.master.combat.StartEncounter(t.Context(), connect.NewRequest(req))
	if err != nil {
		t.Fatalf("StartEncounter(%v) error = %v", creatures, err)
	}
	p.e = res.Msg.GetEncounter()
	for _, c := range p.combatants() {
		// A creature a character summoned rolls its own initiative.
		if c.Initiative == nil {
			a.submitFaceKeepingTheD20(t, p.e, c.GetLabel(), toInt32(1+p.rng.IntN(20)))
		}
	}
	for _, c := range p.combatants() {
		if c.GetHidden() {
			p.mustDo("SetCombatantHidden", undoCall(p, a.master.combat.SetCombatantHidden, &playv1.SetCombatantHiddenRequest{
				CampaignId: a.campaignID, EncounterId: p.e.GetId(), CombatantId: c.GetId(), IdempotencyKey: newKey(),
			}))
		}
	}
	p.refreshSetup()
	if f.setup != nil {
		f.setup(p)
		p.refreshSetup()
	}
	if !f.theatre {
		p.place()
	}
	p.e = a.begin(t, p.e)
	if f.lowHitPoints {
		p.lower()
	}
	p.writeHeader(creatures)
}

func (p *undoPlayer) mustDo(call string, err error) {
	if err != nil {
		p.t.Fatalf("%s error = %v", call, err)
	}
}

func (p *undoPlayer) refreshSetup() { p.e = p.a.get(p.t, p.a.master) }

// place puts the party in the columns 1 to 3 and the creatures in 4 to 6, on squares drawn.
func (p *undoPlayer) place() {
	for _, c := range p.combatants() {
		first := int32(1)
		if isFoe(c) {
			first = 4
		}
		var err error
		for range 40 {
			col, row := first+toInt32(p.rng.IntN(3)), toInt32(1+p.rng.IntN(6))
			err = undoCall(p, p.a.master.combat.MoveCombatant, &playv1.MoveCombatantRequest{
				CampaignId: p.a.campaignID, EncounterId: p.e.GetId(), CombatantId: c.GetId(), IdempotencyKey: newKey(), Col: col, Row: row,
			})
			if err == nil {
				break
			}
		}
		p.mustDo("MoveCombatant("+c.GetLabel()+")", err)
	}
}

// lower leaves the party with 1 to 4 hit points.
func (p *undoPlayer) lower() {
	p.refreshSetup()
	for _, c := range p.combatants() {
		if c.GetKind() == playv1.CombatantKind_COMBATANT_KIND_PLAYER {
			p.mustDo("AdjustCharacterVitals", p.setHitPoints(c, "setup", toInt32(1+p.rng.IntN(4))).do())
		}
	}
}

func (p *undoPlayer) writeHeader(creatures []string) {
	var party []string
	for _, h := range p.heroes {
		party = append(party, fmt.Sprintf("%s %s %d", h.name, strings.TrimPrefix(h.class, "class:"), h.level))
	}
	p.out.write(p.t, map[string]any{"type": "header", "fight": p.fight, "seed": p.seed, "party": slices.Clone(party), "creatures": creatures})
}
