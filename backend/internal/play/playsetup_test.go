package play

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"

	campaignsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/campaigns/v1"
	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	"github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1/charactersv1connect"
	mapsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/choicetest"
	"github.com/PuraFome/meuRPG/backend/internal/platform/scenariotest"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
	"github.com/PuraFome/meuRPG/backend/internal/rules/grid"
)

// The setup builder of the play scenarios' runner turns the setup of a side into a campaign.
// With combat true, it also begins the combat.

const (
	choiceRounds = 12 // the rounds of the loop that fills the choices a player's sheet may not leave open
	squarePx     = 50 // the image of a map is this many pixels a square
	initiativeD  = 20
)

var defaultScores = map[string]int{"str": 15, "dex": 14, "con": 13, "int": 12, "wis": 10, "cha": 8}

const defaultBackground = "background:acolyte"

// playFailure is a failure of the scenario's run; playFail panics with it and guard returns it.
type playFailure struct{ msg string }

func playFail(format string, args ...any) { panic(playFailure{fmt.Sprintf(format, args...)}) }

// guard runs f and returns what it failed with.
func guard(f func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			pf, ok := r.(playFailure)
			if !ok {
				panic(r)
			}
			err = errors.New(pf.msg)
		}
	}()
	f()
	return nil
}

// playRun is one side of a scenario in a fresh campaign of the harness.
type playRun struct {
	h       *harness
	ctx     context.Context
	side    scenariotest.PlaySide
	master  *user
	players map[string]*user                   // the player of each party label
	chars   map[string]*charactersv1.Character // the character of each party and basic label
	camp    string
	mapID   string
	encID   string
	ids     map[string]string // the combatant of each label
	rolls   []*playv1.AttackRoll
	checks  []ownedRoll[*playv1.CheckRoll]           // the ability checks a Hide made
	saves   []ownedRoll[*playv1.DeathSave]           // the death saves the act rolled
	hitDie  *ownedRoll[*playv1.SpendHitDiceResponse] // the last hit die the act spent
	casts   map[string]string                        // the id of each cast outside a combat, by the act's label
	logSeen map[string]bool                          // the ids of the log entries before the act
	actErr  error
	held    int                // the held roll questions the runner declined
	later   []scenariotest.Act // the steps of the side that come after the one being played
}

// ownedRoll is a roll the act made, with the label of whose it is.
type ownedRoll[T any] struct {
	who  string
	roll T
}

// rollsOf are the rolls of the label among the owned ones, oldest first.
func rollsOf[T any](owned []ownedRoll[T], who string) []T {
	var out []T
	for _, o := range owned {
		if o.who == who {
			out = append(out, o.roll)
		}
	}
	return out
}

// forgetRolls drops the rolls the steps before the act made, so that a read sees only the act's.
func (p *playRun) forgetRolls() {
	p.rolls, p.checks, p.saves, p.hitDie = nil, nil, nil, nil
}

// playCall makes an rpc call that must succeed and returns its response.
func playCall[Q, R any](p *playRun, rpc func(context.Context, *connect.Request[Q]) (*connect.Response[R], error), req *Q) *R {
	res, err := rpc(p.ctx, connect.NewRequest(req))
	if err != nil {
		playFail("%T: %v", req, err)
	}
	return res.Msg
}

// playUpper is a word of a key as an enum member is written: "damage-type:slashing" is "SLASHING".
func playUpper(key string) string {
	_, word, found := strings.Cut(key, ":")
	if !found {
		word = key
	}
	return strings.ToUpper(strings.ReplaceAll(word, "-", "_"))
}

// int32Of is the number as an int32; a number the type cannot hold fails the run.
func int32Of(n int) int32 {
	if n < math.MinInt32 || n > math.MaxInt32 {
		playFail("the number %d does not fit an int32", n)
	}
	return int32(n)
}

// int32Ptr is the number a pointer holds as a pointer to an int32, nil when it holds none.
func int32Ptr(v *int) *int32 {
	if v == nil {
		return nil
	}
	return proto.Int32(int32Of(*v))
}

// intOf is the number a pointer holds, 0 when it holds none.
func intOf(v *int) int {
	if v == nil {
		return 0
	}
	return *v
}

// keyNumber is the number a key writes after its prefix: "d10" is 10 and "2" is 2.
func keyNumber(key, prefix string) int32 {
	n, err := strconv.Atoi(strings.TrimPrefix(key, prefix))
	if err != nil {
		playFail("the key %q is no number after %q", key, prefix)
	}
	return int32Of(n)
}

func abilityScores(m map[string]int) *rulesv1.AbilityScores {
	return &rulesv1.AbilityScores{
		Strength: int32Of(m["str"]), Dexterity: int32Of(m["dex"]), Constitution: int32Of(m["con"]),
		Intelligence: int32Of(m["int"]), Wisdom: int32Of(m["wis"]), Charisma: int32Of(m["cha"]),
	}
}

// build sets the side's situation up: the campaign, its characters, the map and the combat.
func (p *playRun) build() {
	s := p.side.Setup
	if s.Combat == nil {
		playFail("the setup does not say whether it is a combat")
	}
	p.h.roller.strictReset()
	p.h.roller.queueDice()
	p.startCampaign(s)
	p.setTableRules(s.TableRules)
	p.createCharacters(s)
	if !*s.Combat {
		p.buildOutside(s)
		return
	}
	p.buildMap(s.Map)
	p.startEncounter(s)
	p.prepareCombatants(s)
	p.submitInitiatives(s)
	p.placeCombatants(s)
	res := playCall(p, p.master.combat.BeginCombat, &playv1.BeginCombatRequest{CampaignId: p.camp, EncounterId: p.encID, IdempotencyKey: newKey()})
	p.ids = combatantIDs(res.GetEncounter())
}

func (p *playRun) startCampaign(s scenariotest.PlaySetup) {
	p.master = p.h.newUser("master")
	p.players = map[string]*user{}
	var users []*user
	for _, m := range s.Party {
		p.players[m.Label] = p.h.newUser(m.Label)
		users = append(users, p.players[m.Label])
	}
	p.camp = p.h.newCampaign(p.master, "scenario", users...)
	playCall(p, p.master.play.StartGameSession, &playv1.StartGameSessionRequest{CampaignId: p.camp})
}

// setTableRules changes the rules the scenario names and keeps the others.
func (p *playRun) setTableRules(named map[string]any) {
	if len(named) == 0 {
		return
	}
	rules := playCall(p, p.master.campaigns.GetTableRules, &campaignsv1.GetTableRulesRequest{CampaignId: p.camp}).GetRules()
	m := rules.ProtoReflect()
	for _, k := range slices.Sorted(maps.Keys(named)) {
		setRule(m, k, named[k])
	}
	playCall(p, p.master.campaigns.SetTableRules, &campaignsv1.SetTableRulesRequest{CampaignId: p.camp, Rules: rules})
}

// setRule sets one rule of the table: a flag, or the member of an enum named by its lower-case word.
func setRule(m protoreflect.Message, key string, val any) {
	fd := m.Descriptor().Fields().ByName(protoreflect.Name(key))
	if fd == nil {
		playFail("table_rules.%s is no rule of the table", key)
	}
	if b, ok := val.(bool); ok {
		m.Set(fd, protoreflect.ValueOfBool(b))
		return
	}
	word := "_" + strings.ToUpper(fmt.Sprint(val))
	values := fd.Enum().Values()
	for i := range values.Len() {
		if strings.HasSuffix(string(values.Get(i).Name()), word) {
			m.Set(fd, protoreflect.ValueOfEnum(values.Get(i).Number()))
			return
		}
	}
	playFail("table_rules.%s has no member %v", key, val)
}

// rawCharacters is the characters client of a user without the interceptor that fills open choices.
func (h *harness) rawCharacters(u *user) charactersv1connect.CharacterServiceClient {
	c := &http.Client{Transport: userTransport{userID: u.id, next: h.server.Client().Transport}}
	return charactersv1connect.NewCharacterServiceClient(c, h.server.URL)
}

func (p *playRun) createCharacters(s scenariotest.PlaySetup) {
	p.chars = map[string]*charactersv1.Character{}
	for _, m := range s.Party {
		p.chars[m.Label] = p.createMember(m)
	}
	for _, c := range s.Creatures {
		if c.Basic != nil {
			p.chars[c.Label] = p.createBasic(c)
		}
	}
}

func (p *playRun) createMember(m scenariotest.PartyMember) *charactersv1.Character {
	u := p.players[m.Label]
	raw := p.h.rawCharacters(u)
	sheet := &charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Full{Full: fullSheet(m)}}
	p.fillChoices(raw, sheet)
	res := playCall(p, raw.CreateCharacter, &charactersv1.CreateCharacterRequest{
		CampaignId: p.camp, Kind: charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, Name: m.Label, Sheet: sheet,
	})
	return res.GetCharacter()
}

// fullSheet maps a party member's sheet setup as the sheet runner does, with the same defaults.
func fullSheet(m scenariotest.PartyMember) *charactersv1.FullSheet {
	scores, background := defaultScores, defaultBackground
	if m.Scores != nil {
		scores = m.Scores
	}
	if m.Background != "" {
		background = m.Background
	}
	f := &charactersv1.FullSheet{
		BaseScores: abilityScores(scores), RaceKey: m.Race, SubraceKey: m.Subrace,
		Background:           &charactersv1.FullSheet_BackgroundKey{BackgroundKey: background},
		Classes:              classLevels(m.Classes),
		SkillProficiencyKeys: m.Choices.Skills, ExpertiseSkillKeys: m.Choices.Expertise, CantripKeys: m.Choices.Cantrips,
		KnownSpellKeys: m.Choices.SpellsKnown, PreparedSpellKeys: m.Choices.SpellsPrepared,
		FeatureChoiceKeys: featureChoices(m.Choices), ArmorKey: m.Armor, Shield: m.Shield, WeaponKeys: m.Weapons, FeatKeys: m.Feats,
	}
	if m.Choices.AbilityBonuses != nil {
		f.ExtraAbilityBonuses = abilityScores(m.Choices.AbilityBonuses)
	}
	addGear(f, m.Setup)
	return f
}

func classLevels(classes []scenariotest.Class) []*charactersv1.ClassLevel {
	var out []*charactersv1.ClassLevel
	for _, c := range classes {
		cl := &charactersv1.ClassLevel{ClassKey: c.Class, Level: int32Of(c.Level)}
		if c.Subclass != "" {
			cl.Subclass = &charactersv1.ClassLevel_SubclassKey{SubclassKey: c.Subclass}
		}
		out = append(out, cl)
	}
	return out
}

func addGear(f *charactersv1.FullSheet, s scenariotest.Setup) {
	for _, m := range s.WeaponMarks {
		f.WeaponMarks = append(f.WeaponMarks, &charactersv1.WeaponMark{WeaponKey: m.Weapon, Silvered: m.Silvered, Adamantine: m.Adamantine, Magical: m.Magical})
	}
	for _, i := range s.ItemBonuses {
		f.ItemBonuses = append(f.ItemBonuses, &charactersv1.ItemBonus{Key: i.Key, Bonus: int32Of(i.Bonus)})
	}
	for _, i := range s.MagicItems {
		f.MagicItems = append(f.MagicItems, &charactersv1.SheetMagicItem{Key: i.Key, Attuned: i.Attuned})
	}
}

// featureChoices are the option picks, then the language and tool picks, written as the engine reads them.
func featureChoices(c scenariotest.Choices) []string {
	out := append([]string(nil), c.Features...)
	for _, kind := range []struct {
		key   func(string) string
		picks map[string][]string
	}{{rules.LanguagePickKey, c.Languages}, {rules.ToolPickKey, c.Tools}} {
		for _, owner := range slices.Sorted(maps.Keys(kind.picks)) {
			for _, pick := range kind.picks[owner] {
				out = append(out, rules.ScopedChoice(kind.key(owner), pick))
			}
		}
	}
	return out
}

// fillChoices takes the defaults for the choices the server refuses when open.
// A default is the first option, in the order the choice lists them, with no reason against it.
// The advisory choices stay open.
func (p *playRun) fillChoices(raw charactersv1connect.CharacterServiceClient, sheet *charactersv1.CharacterSheet) {
	for range choiceRounds {
		res := playCall(p, raw.PreviewChoices, &charactersv1.PreviewChoicesRequest{
			CampaignId: p.camp, Kind: charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, Sheet: sheet,
		})
		if !takeDefaults(res.GetGroups(), sheet.GetFull()) {
			return
		}
	}
}

// takeDefaults takes the picks of every open choice of one preview and says whether it took any.
func takeDefaults(groups []*charactersv1.ChoiceGroup, full *charactersv1.FullSheet) bool {
	taken := false
	for _, g := range groups {
		for _, ch := range g.GetChoices() {
			switch {
			case ch.GetKind() == charactersv1.ChoiceKind_CHOICE_KIND_ABILITY_SCORE_IMPROVEMENT:
				taken = choicetest.TradeForIncrease(ch, full) || taken
			case ch.GetMissing() > 0 && !ch.GetAdvisory():
				taken = takeFirstOptions(ch, full) || taken
			}
		}
	}
	return taken
}

func takeFirstOptions(ch *charactersv1.Choice, full *charactersv1.FullSheet) bool {
	need, taken := int(ch.GetMissing()), false
	for _, o := range ch.GetOptions() {
		if need == 0 {
			break
		}
		if o.GetStoredKey() == "" || o.GetReasonPt() != "" || o.GetNeedsText() || slices.Contains(ch.GetPicked(), o.GetKey()) || slices.Contains(full.FeatureChoiceKeys, o.GetStoredKey()) {
			continue
		}
		full.FeatureChoiceKeys = append(full.FeatureChoiceKeys, o.GetStoredKey())
		need--
		taken = true
	}
	return taken
}

func (p *playRun) createBasic(c scenariotest.Creature) *charactersv1.Character {
	b := c.Basic
	size := b.Size
	if size == "" {
		size = "medium"
	}
	sheet := &charactersv1.BasicSheet{
		HitPointsMax: int32Of(b.HP), ArmorClass: int32Of(b.AC), SpeedFt: int32Of(b.SpeedFt), InitiativeBonus: int32Of(b.InitiativeBonus),
		Size: rulesv1.CreatureSize(rulesv1.CreatureSize_value["CREATURE_SIZE_"+strings.ToUpper(size)]),
	}
	for _, a := range b.Attacks {
		sheet.Attacks = append(sheet.Attacks, basicAttack(a))
	}
	res := playCall(p, p.master.characters.CreateCharacter, &charactersv1.CreateCharacterRequest{
		CampaignId: p.camp, Kind: charactersv1.CharacterKind_CHARACTER_KIND_MINION, Name: c.Label,
		Sheet: &charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Basic{Basic: sheet}},
	})
	return res.GetCharacter()
}

func basicAttack(a scenariotest.BasicAttack) *charactersv1.BasicAttack {
	var count, sides int32
	if _, err := fmt.Sscanf(a.Dice, "%dd%d", &count, &sides); err != nil {
		playFail("attack %s: dice %q: %v", a.Name, a.Dice, err)
	}
	return &charactersv1.BasicAttack{
		Name: a.Name, AttackBonus: int32Of(a.Bonus), DamageDiceCount: count, DamageDiceSides: sides, DamageBonus: int32Of(a.DamageBonus),
		DamageType: charactersv1.DamageType(charactersv1.DamageType_value["DAMAGE_TYPE_"+playUpper(a.Type)]), RangeFt: int32Of(a.RangeFt),
	}
}

// buildOutside finishes a setup with no combat: the vitals are set and each condition is an effect until dismissed.
func (p *playRun) buildOutside(s scenariotest.PlaySetup) {
	for _, m := range s.Party {
		p.setVitals(m)
	}
	p.addConditionEffects(s.Party)
}

// addConditionEffects adds each condition key once, to every character that has it.
func (p *playRun) addConditionEffects(party []scenariotest.PartyMember) {
	holders := map[string][]string{}
	for _, m := range party {
		for _, key := range m.Conditions {
			holders[key] = append(holders[key], p.chars[m.Label].GetId())
		}
	}
	for _, key := range slices.Sorted(maps.Keys(holders)) {
		playCall(p, p.master.lasting.AddCharacterEffect, &playv1.AddCharacterEffectRequest{
			CampaignId: p.camp, IdempotencyKey: newKey(), CharacterIds: holders[key], CatalogKey: key,
			DurationKind: playv1.EffectDurationKind_EFFECT_DURATION_KIND_UNTIL_DISMISSED,
		})
	}
}

func (p *playRun) buildMap(m *scenariotest.PlayMap) {
	if m == nil {
		return
	}
	p.mapID = p.h.newMapOf(p.camp, m.Columns, m.Columns*squarePx, m.Rows*squarePx)
	for _, l := range mapPaints(m) {
		p.paint(l)
	}
	p.setFog(m)
	for _, l := range m.Lights {
		x, y := p.center(l.At)
		playCall(p, p.h.mapsAs(p.master).CreateMapPoint, &mapsv1.CreateMapPointRequest{
			CampaignId: p.camp, MapId: p.mapID, Kind: mapsv1.MapPointKind_MAP_POINT_KIND_LIGHT, Name: "light", XBp: x, YBp: y,
			Light: &mapsv1.LightSpec{BrightFt: int32Of(l.BrightFt), DimFt: int32Of(l.DimFt)}, IdempotencyKey: newKey(),
		})
	}
	playCall(p, p.master.play.SetCurrentMap, &playv1.SetCurrentMapRequest{CampaignId: p.camp, MapId: p.mapID})
}

// center is a square's center in basis points, as a map token wants it.
func (p *playRun) center(sq [2]int) (x, y int32) {
	m := p.side.Setup.Map
	xBP, yBP := grid.Grid{Columns: m.Columns, Rows: m.Rows}.CenterOf(grid.Square{Col: sq[0], Row: sq[1]})
	return int32Of(xBP), int32Of(yBP)
}

// layerPaint is the squares of one layer that get one value.
type layerPaint struct {
	layer   mapsv1.MapLayer
	value   int32
	squares [][2]int
}

var (
	coverValues   = map[string]int32{"half": int32(grid.CoverHalf), "three_quarters": int32(grid.CoverThreeQuarters)}
	surfaceValues = map[string]int32{"water": int32(grid.SurfaceWater), "climbable": int32(grid.SurfaceClimb)}
	lightValues   = map[string]int32{
		"dark": int32(mapsv1.LightLevel_LIGHT_LEVEL_DARK), "dim": int32(mapsv1.LightLevel_LIGHT_LEVEL_DIM), "bright": int32(mapsv1.LightLevel_LIGHT_LEVEL_BRIGHT),
	}
)

// mapPaints lists what the map's layers paint.
func mapPaints(m *scenariotest.PlayMap) []layerPaint {
	out := []layerPaint{
		{mapsv1.MapLayer_MAP_LAYER_DIFFICULT_TERRAIN, 1, m.Difficult},
		{mapsv1.MapLayer_MAP_LAYER_WALL, 1, m.Walls},
		{mapsv1.MapLayer_MAP_LAYER_NO_PASS, 1, m.NoPass},
	}
	for _, c := range m.Cover {
		out = append(out, layerPaint{mapsv1.MapLayer_MAP_LAYER_COVER, coverValues[c.Degree], [][2]int{c.At}})
	}
	for _, s := range m.Surface {
		out = append(out, layerPaint{mapsv1.MapLayer_MAP_LAYER_SURFACE, surfaceValues[s.Kind], [][2]int{s.At}})
	}
	for _, d := range m.Doors {
		value := mapsv1.DoorState_value["DOOR_STATE_"+strings.ToUpper(d.State)]
		out = append(out, layerPaint{mapsv1.MapLayer_MAP_LAYER_DOORS, value, [][2]int{d.At}})
	}
	if m.Light != nil {
		for _, s := range m.Light.Squares {
			out = append(out, layerPaint{mapsv1.MapLayer_MAP_LAYER_LIGHT, lightValues[s.Level], [][2]int{s.At}})
		}
	}
	return out
}

func (p *playRun) paint(l layerPaint) {
	if len(l.squares) == 0 {
		return
	}
	req := &mapsv1.PaintMapCellsRequest{CampaignId: p.camp, MapId: p.mapID, Layer: l.layer, Value: l.value}
	for _, sq := range l.squares {
		req.Squares = append(req.Squares, &mapsv1.MapSquare{Col: int32Of(sq[0]), Row: int32Of(sq[1])})
	}
	playCall(p, p.h.mapsAs(p.master).PaintMapCells, req)
}

// setFog sets what the map's fog and base light say; a map that says nothing of them keeps the maps' own.
func (p *playRun) setFog(m *scenariotest.PlayMap) {
	if m.Fog == nil && m.Light == nil {
		return
	}
	var on, group bool
	if m.Fog != nil {
		on, group = m.Fog.On, m.Fog.GroupVision
	}
	base := mapsv1.LightLevel(lightValues["dark"])
	if m.Light != nil && m.Light.Base != "" {
		base = mapsv1.LightLevel(lightValues[m.Light.Base])
	}
	playCall(p, p.h.mapsAs(p.master).SetMapFog, &mapsv1.SetMapFogRequest{CampaignId: p.camp, MapId: p.mapID, FogEnabled: &on, BaseLight: &base, GroupVision: &group})
}

// monsterGroups splits the bestiary creatures: the first entry of each key goes in the start, the others join later.
func monsterGroups(creatures []scenariotest.Creature) (first, later []scenariotest.Creature) {
	seen := map[string]bool{}
	for _, c := range creatures {
		switch {
		case c.Monster == "":
		case seen[c.Monster]:
			later = append(later, c)
		default:
			seen[c.Monster] = true
			first = append(first, c)
		}
	}
	return first, later
}

func (p *playRun) startEncounter(s scenariotest.PlaySetup) {
	first, later := monsterGroups(s.Creatures)
	req := &playv1.StartEncounterRequest{
		CampaignId: p.camp, IdempotencyKey: newKey(), Name: "Scenario", MonsterHitPoints: playv1.MonsterHitPoints_MONSTER_HIT_POINTS_AVERAGE,
		MonstersHidden: proto.Bool(false), Mode: playv1.EncounterMode_ENCOUNTER_MODE_THEATRE,
	}
	if s.Map != nil {
		req.Mode = playv1.EncounterMode_ENCOUNTER_MODE_GRID
	}
	for _, m := range s.Party {
		req.Participants = append(req.Participants, &playv1.Participant{CharacterId: p.chars[m.Label].GetId(), Count: 1, Hidden: proto.Bool(false)})
	}
	for _, c := range s.Creatures {
		if c.Basic != nil {
			req.Participants = append(req.Participants, &playv1.Participant{CharacterId: p.chars[c.Label].GetId(), Count: 1, Hidden: proto.Bool(c.Hidden)})
		}
	}
	for _, c := range first {
		req.Monsters = append(req.Monsters, &playv1.MonsterGroup{CreatureKey: c.Monster, Count: 1, Name: c.Label})
	}
	p.queueInitiativeDice(len(s.Creatures) - monstersOf(s.Creatures) + len(first))
	e := playCall(p, p.master.combat.StartEncounter, req).GetEncounter()
	p.encID, p.ids = e.GetId(), combatantIDs(e)
	for _, c := range later {
		p.queueInitiativeDice(1)
		playCall(p, p.master.combat.AddMonsters, &playv1.AddMonstersRequest{
			CampaignId: p.camp, EncounterId: p.encID, IdempotencyKey: newKey(), CreatureKey: c.Monster, Count: 1, Name: c.Label,
			HitPoints: playv1.MonsterHitPoints_MONSTER_HIT_POINTS_AVERAGE, Hidden: proto.Bool(c.Hidden),
		})
	}
	p.ids = combatantIDs(p.encounter())
	p.hideFirstMonsters(first)
	p.checkSetupDice()
}

// monstersOf counts the bestiary creatures.
func monstersOf(creatures []scenariotest.Creature) int {
	n := 0
	for _, c := range creatures {
		if c.Monster != "" {
			n++
		}
	}
	return n
}

// queueInitiativeDice queues the d20 each creature that joins rolls for its initiative: the app sets it again.
func (p *playRun) queueInitiativeDice(n int) {
	for range n {
		p.h.roller.queueDice(scriptedDie{sides: initiativeD, face: 10})
	}
}

// checkSetupDice fails when the dice of the runner's own setup were not all rolled, or others were.
func (p *playRun) checkSetupDice() {
	if problems := p.h.roller.strictProblems(); len(problems) > 0 {
		playFail("the setup's own dice: %s", strings.Join(problems, "; "))
	}
}

func combatantIDs(e *playv1.Encounter) map[string]string {
	out := map[string]string{}
	for _, c := range e.GetCombatants() {
		out[c.GetLabel()] = c.GetId()
	}
	return out
}

// encounter is the combat as the master reads it.
func (p *playRun) encounter() *playv1.Encounter {
	return playCall(p, p.master.combat.GetEncounter, &playv1.GetEncounterRequest{CampaignId: p.camp}).GetEncounter()
}

// id is the combatant of a label.
func (p *playRun) id(label string) string {
	id, ok := p.ids[label]
	if !ok {
		playFail("no combatant %q in the combat", label)
	}
	return id
}

// prepareCombatants does what differs from the start, in the order of a setup, before the initiatives.
func (p *playRun) prepareCombatants(s scenariotest.PlaySetup) {
	for _, c := range s.Creatures {
		if c.Side == "party" {
			playCall(p, p.master.combat.SetCombatantSide, &playv1.SetCombatantSideRequest{
				CampaignId: p.camp, EncounterId: p.encID, CombatantId: p.id(c.Label), IdempotencyKey: newKey(), Side: playv1.CombatantSide_COMBATANT_SIDE_PARTY,
			})
		}
	}
	for _, m := range s.Party {
		p.setConditions(m)
	}
	for _, label := range s.Surprised {
		playCall(p, p.master.contests.SetSurprised, &playv1.SetSurprisedRequest{
			CampaignId: p.camp, EncounterId: p.encID, IdempotencyKey: newKey(), CombatantId: p.id(label), Surprised: true,
		})
	}
	p.setSunlight(s.Map)
	for _, m := range s.Party {
		p.setVitals(m)
		p.setLight(m)
	}
}

func (p *playRun) hideFirstMonsters(first []scenariotest.Creature) {
	for _, c := range first {
		if c.Hidden {
			playCall(p, p.master.combat.SetCombatantHidden, &playv1.SetCombatantHiddenRequest{
				CampaignId: p.camp, EncounterId: p.encID, CombatantId: p.id(c.Label), IdempotencyKey: newKey(), Hidden: true,
			})
		}
	}
}

func (p *playRun) setConditions(m scenariotest.PartyMember) {
	if len(m.Conditions) == 0 {
		return
	}
	playCall(p, p.master.combat.SetCombatantConditions, &playv1.SetCombatantConditionsRequest{
		CampaignId: p.camp, EncounterId: p.encID, CombatantId: p.id(m.Label), IdempotencyKey: newKey(), Conditions: &playv1.ConditionList{Keys: m.Conditions},
	})
}

func (p *playRun) setSunlight(m *scenariotest.PlayMap) {
	if m == nil || m.Sunlight == nil {
		return
	}
	req := &playv1.SetSunlightRequest{CampaignId: p.camp, EncounterId: p.encID, IdempotencyKey: newKey(), On: true, Scope: playv1.SunlightScope_SUNLIGHT_SCOPE_MAP}
	if m.Sunlight.Scope == "squares" {
		req.Scope = playv1.SunlightScope_SUNLIGHT_SCOPE_SQUARES
		for _, sq := range m.Sunlight.Squares {
			req.AddSquares = append(req.AddSquares, &playv1.SunlightSquare{Col: int32Of(sq[0]), Row: int32Of(sq[1])})
		}
	}
	playCall(p, p.master.combat.SetSunlight, req)
}

// setVitals applies a member's hit points, spent counts and exhaustion with the master's calls.
func (p *playRun) setVitals(m scenariotest.PartyMember) {
	if req := vitalsRequest(m); req != nil {
		req.CampaignId, req.CharacterId, req.IdempotencyKey = p.camp, p.chars[m.Label].GetId(), newKey()
		req.ExpectedRevision = p.revision(req.CharacterId)
		playCall(p, p.master.play.AdjustCharacterVitals, req)
	}
	if m.Exhaustion > 0 {
		playCall(p, p.master.lasting.SetExhaustion, &playv1.SetExhaustionRequest{
			CampaignId: p.camp, IdempotencyKey: newKey(), EncounterId: p.encID, Level: int32Of(m.Exhaustion),
			Subject: &playv1.SetExhaustionRequest_CharacterId{CharacterId: p.chars[m.Label].GetId()},
		})
	}
}

// vitalsRequest is the correction a member's setup asks for, or nil.
// It sends every field the setup names, a 0 included.
func vitalsRequest(m scenariotest.PartyMember) *playv1.AdjustCharacterVitalsRequest {
	req := &playv1.AdjustCharacterVitalsRequest{}
	asked := false
	if m.HP != nil {
		req.HitPointsCurrent, asked = proto.Int32(int32Of(*m.HP)), true
	}
	if m.TempHP != nil {
		req.HitPointsTemporary, asked = proto.Int32(int32Of(*m.TempHP)), true
	}
	if m.Spent != nil && spentInto(req, m.Spent) {
		asked = true
	}
	if !asked {
		return nil
	}
	return req
}

// spentInto puts the spent counts the setup names into the request and says whether it named any: `spent: {}` names none.
func spentInto(req *playv1.AdjustCharacterVitalsRequest, s *scenariotest.PlaySpent) bool {
	set := len(s.SpellSlots) > 0 || s.PactSlots != nil || len(s.Resources) > 0 || len(s.HitDice) > 0
	for _, level := range slices.Sorted(maps.Keys(s.SpellSlots)) {
		req.SpellSlotsUsed = append(req.SpellSlotsUsed, &playv1.SpellSlotsUsed{Level: keyNumber(level, ""), Used: int32Of(s.SpellSlots[level])})
	}
	if s.PactSlots != nil {
		req.PactSlotsUsed = proto.Int32(int32Of(*s.PactSlots))
	}
	for _, key := range slices.Sorted(maps.Keys(s.Resources)) {
		req.ResourcesUsed = append(req.ResourcesUsed, &playv1.ResourceUsed{Key: strings.TrimPrefix(key, "resource:"), Used: int32Of(s.Resources[key])})
	}
	if len(s.HitDice) > 0 {
		req.HitDiceUsedByDie = map[int32]int32{}
	}
	for die, n := range s.HitDice {
		req.HitDiceUsedByDie[keyNumber(die, "d")] = int32Of(n)
	}
	return set
}

// revision is the revision of a character's vitals, which an adjustment must name.
func (p *playRun) revision(characterID string) *int32 {
	for _, v := range playCall(p, p.master.play.GetLiveSession, &playv1.GetLiveSessionRequest{CampaignId: p.camp}).GetVitals() {
		if v.GetCharacterId() == characterID {
			return proto.Int32(v.GetRevision())
		}
	}
	return nil
}

// setLight puts a token under the character's square and gives it the light it carries.
func (p *playRun) setLight(m scenariotest.PartyMember) {
	if m.Carries == "" {
		return
	}
	x, y := p.center(*m.At)
	p.h.placeToken(p.mapID, p.chars[m.Label].GetId(), int(x), int(y))
	playCall(p, p.h.mapsAs(p.players[m.Label]).SetCarriedLight, &mapsv1.SetCarriedLightRequest{
		CampaignId: p.camp, MapId: p.mapID, CharacterId: p.chars[m.Label].GetId(), LightKey: m.Carries,
	})
}

// submitInitiatives sets each combatant's initiative with a typed face, so that the turns fall in the order.
func (p *playRun) submitInitiatives(s scenariotest.PlaySetup) {
	bonus := map[string]int{}
	for _, c := range p.encounter().GetCombatants() {
		bonus[c.GetLabel()] = int(c.GetInitiativeBonus())
	}
	faces, err := initiativeFaces(s.Order, bonus, halflingsOf(s))
	if err != nil {
		playFail("%v", err)
	}
	for _, label := range s.Order {
		res := playCall(p, p.master.combat.SubmitInitiative, &playv1.SubmitInitiativeRequest{
			CampaignId: p.camp, EncounterId: p.encID, CombatantId: p.id(label), IdempotencyKey: newKey(),
			Roll: &playv1.SubmitInitiativeRequest_D20Face{D20Face: int32Of(faces[label])},
		})
		if res.GetHeldRollOffer() != nil {
			playFail("the initiative of %s opened a held roll", label)
		}
	}
}

func halflingsOf(s scenariotest.PlaySetup) map[string]bool {
	out := map[string]bool{}
	for _, m := range s.Party {
		out[m.Label] = m.Race == "race:halfling"
	}
	return out
}

// initiativeFaces picks, for each label of the order, the highest face whose total is below the one before it.
// A halfling never gets a 1, which opens a held roll.
// No such face is a setup error.
func initiativeFaces(order []string, bonus map[string]int, halfling map[string]bool) (map[string]int, error) {
	prev, faces := math.MaxInt, map[string]int{}
	for _, label := range order {
		face := highestFace(bonus[label], prev, halfling[label])
		if face == 0 {
			return nil, fmt.Errorf("initiative: no face from 1 to 20 puts %s (bonus %d) below the total %d before it", label, bonus[label], prev)
		}
		faces[label], prev = face, face+bonus[label]
	}
	return faces, nil
}

func highestFace(bonus, below int, halfling bool) int {
	lowest := 1
	if halfling {
		lowest = 2
	}
	for face := initiativeD; face >= lowest; face-- {
		if face+bonus < below {
			return face
		}
	}
	return 0
}

// placeCombatants puts each combatant on its square, forced, in the setup.
func (p *playRun) placeCombatants(s scenariotest.PlaySetup) {
	for _, m := range s.Party {
		p.place(m.Label, m.At)
	}
	for _, c := range s.Creatures {
		p.place(c.Label, c.At)
	}
}

func (p *playRun) place(label string, at *[2]int) {
	if at == nil {
		return
	}
	playCall(p, p.master.combat.MoveCombatant, &playv1.MoveCombatantRequest{
		CampaignId: p.camp, EncounterId: p.encID, CombatantId: p.id(label), IdempotencyKey: newKey(),
		Col: int32Of(at[0]), Row: int32Of(at[1]), Forced: true,
	})
}
