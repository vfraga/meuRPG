package leaktest

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	campaignsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/campaigns/v1"
	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	mapsv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/maps/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// The quiet save (RN-10): a creature with Legendary Resistance that the caster's player does not see and that fails the
// save of an area spell. Two tables differ only in that trait, one of them with its uses spent: every read, answer and hint
// of the players and of the table screen is the same up to the master's answer, and the caster's turn ends in both.

// quietSaveRead is what one table gave: each player's and the screen's reads, answers and hints, and the master's window.
type quietSaveRead struct {
	read   map[string]string
	window *playv1.ReactionWindow
	// beforeAnswer and afterAnswer are what the players and the screen read around the master's answer to the window.
	beforeAnswer, afterAnswer map[string]string
}

// quietSaveTable is a combat on the caster's turn: the wizard, Toren, a seen creature and a hidden dragon.
type quietSaveTable struct {
	w                         *world
	encounter, caster, dragon string
	toren                     string
	text                      map[string]*strings.Builder
	// d20 is the face both saves of the cast roll.
	d20 int
}

func quietSaveWorld(t *testing.T) *world {
	t.Helper()
	w := &world{stack: newStack(t), secrets: newSecrets(), pts: map[string]*mapsv1.MapPoint{}, puzzles: map[string]*playv1.Puzzle{}, notes: map[string]string{}}
	ctx := t.Context()
	w.buildPeople()
	m := w.master
	w.imgMap = w.image("quiet-map-image", 240, 160)
	newMap := func(kind string) string {
		return must(m.maps.CreateMap(ctx, rq(&mapsv1.CreateMapRequest{CampaignId: w.campaign, Name: w.secrets.public(kind), ImageId: w.imgMap}))).GetMap().GetId()
	}
	w.fogMap, w.map2 = newMap("quiet-map-name"), newMap("quiet-other-map-name")
	must(m.maps.SetMapRevealed(ctx, rq(&mapsv1.SetMapRevealedRequest{CampaignId: w.campaign, MapId: w.fogMap, Revealed: true})))
	must(m.maps.SetMapGrid(ctx, rq(&mapsv1.SetMapGridRequest{CampaignId: w.campaign, MapId: w.fogMap, Columns: 24})))
	w.session = must(m.play.StartGameSession(ctx, rq(&playv1.StartGameSessionRequest{CampaignId: w.campaign}))).GetGameSession().GetId()
	must(m.play.SetCurrentMap(ctx, rq(&playv1.SetCurrentMapRequest{CampaignId: w.campaign, MapId: w.fogMap})))
	rules := must(m.campaigns.GetTableRules(ctx, rq(&campaignsv1.GetTableRulesRequest{CampaignId: w.campaign}))).GetRules()
	rules.HiddenAreaHits = campaignsv1.HiddenAreaHitRule_HIDDEN_AREA_HIT_RULE_KEEP_HIDDEN
	must(m.campaigns.SetTableRules(ctx, rq(&campaignsv1.SetTableRulesRequest{CampaignId: w.campaign, Rules: rules})))
	return w
}

func (q *quietSaveTable) read() *playv1.Encounter {
	return must(q.w.master.combat.GetEncounter(q.w.t.Context(), rq(&playv1.GetEncounterRequest{CampaignId: q.w.campaign}))).GetEncounter()
}

// newQuietSaveTable starts the combat and passes turns until the wizard's. With spent, the dragon's uses are all spent.
func newQuietSaveTable(t *testing.T, spent bool) *quietSaveTable {
	t.Helper()
	return newQuietTable(t, spent, false)
}

// newQuietTable is newQuietSaveTable with, when druid is set, Toren a druid who prepared Moonbeam.
func newQuietTable(t *testing.T, spent, druid bool) *quietSaveTable {
	t.Helper()
	q := &quietSaveTable{w: quietSaveWorld(t), d20: 1, text: map[string]*strings.Builder{"Ana": {}, "Caio": {}, "screen": {}}}
	w, ctx := q.w, t.Context()
	m := w.master
	spells := []string{"spell:fireball", "spell:grease"}
	wizard := must(w.ana.characters.CreateCharacter(ctx, rq(&charactersv1.CreateCharacterRequest{
		CampaignId: w.campaign, Kind: charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, Name: "Pensantus",
		Sheet: &charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Full{Full: &charactersv1.FullSheet{
			BaseScores: &rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 16, Wisdom: 10, Charisma: 8},
			RaceKey:    "race:gnome", Classes: []*charactersv1.ClassLevel{{ClassKey: "class:wizard", Level: 5}},
			KnownSpellKeys: spells, PreparedSpellKeys: spells,
		}}},
	}))).GetCharacter()
	var toren *charactersv1.Character
	if druid {
		toren = w.druid(t)
	} else {
		toren = w.pc(w.caio, "Toren", "race:human")
	}
	seen, _ := w.npc("quiet-seen", &charactersv1.BasicSheet{HitPointsMax: 80, ArmorClass: 12, SpeedFt: 30})
	shown, hide := false, true
	q.encounter = must(m.combat.StartEncounter(ctx, rq(&playv1.StartEncounterRequest{
		CampaignId: w.campaign, IdempotencyKey: newKey(), Name: w.secrets.public("quiet-encounter"),
		Participants: []*playv1.Participant{{CharacterId: seen.GetId(), Hidden: &shown}},
	}))).GetEncounter().GetId()
	must(m.combat.AddMonsters(ctx, rq(&playv1.AddMonstersRequest{
		CampaignId: w.campaign, EncounterId: q.encounter, CreatureKey: "monster:adult-blue-dragon", Count: 1, Name: "Vulto", Hidden: &hide, IdempotencyKey: newKey(),
	})))
	for _, c := range q.read().GetCombatants() {
		col, row := int32(10), int32(5)
		switch {
		case c.GetCharacterId() == wizard.GetId():
			q.caster, col = c.GetId(), 3
		case c.GetCharacterId() == toren.GetId():
			q.toren, col, row = c.GetId(), 2, 9
		case c.GetCharacterId() != seen.GetId():
			q.dragon, col = c.GetId(), 11
		}
		q.enter(t, c, col, row)
	}
	if q.dragon == "" {
		t.Fatal("no dragon in the combat")
	}
	if spent {
		if _, err := w.pool.Exec(ctx, `UPDATE combatants SET creature_spent = '{"legendary_resistance": 3}' WHERE id = $1`, q.dragon); err != nil {
			t.Fatalf("spend the uses: %v", err)
		}
	}
	q.begin(t)
	return q
}

// enter rolls a player's initiative and puts the combatant on its square.
func (q *quietSaveTable) enter(t *testing.T, c *playv1.Combatant, col, row int32) {
	t.Helper()
	m, ctx := q.w.master, t.Context()
	if c.GetKind() == playv1.CombatantKind_COMBATANT_KIND_PLAYER {
		must(m.combat.SubmitInitiative(ctx, rq(&playv1.SubmitInitiativeRequest{
			CampaignId: q.w.campaign, EncounterId: q.encounter, CombatantId: c.GetId(), IdempotencyKey: newKey(),
			Roll: &playv1.SubmitInitiativeRequest_D20Face{D20Face: 12},
		})))
	}
	must(m.combat.MoveCombatant(ctx, rq(&playv1.MoveCombatantRequest{CampaignId: q.w.campaign, EncounterId: q.encounter, CombatantId: c.GetId(), IdempotencyKey: newKey(), Col: col, Row: row})))
}

func (q *quietSaveTable) begin(t *testing.T) {
	t.Helper()
	m, ctx := q.w.master, t.Context()
	must(m.combat.BeginCombat(ctx, rq(&playv1.BeginCombatRequest{CampaignId: q.w.campaign, EncounterId: q.encounter, IdempotencyKey: newKey()})))
	for range 20 { // until the wizard's turn
		cur := q.read()
		if cur.GetCurrentCombatantId() == q.caster {
			break
		}
		must(m.combat.EndTurn(ctx, rq(&playv1.EndTurnRequest{CampaignId: q.w.campaign, EncounterId: q.encounter, IdempotencyKey: newKey(), ExpectedCombatantId: cur.GetCurrentCombatantId(), ExpectedRound: cur.GetRound()})))
	}
}

func (q *quietSaveTable) say(who, what string) { _, _ = q.text[who].WriteString(what + "\n") }

// answered is a call's answer, or its error.
func answered[T any](res *connect.Response[T], err error) string {
	if err != nil {
		return err.Error()
	}
	msg, _ := any(res.Msg).(proto.Message)
	return jsonOf(msg)
}

// options are the caster's turn options, with the damage on the seen creature first: the damages of one cast have one
// time, so the API orders them by their random ids.
func (q *quietSaveTable) options(t *testing.T, p *person) *playv1.GetTurnOptionsResponse {
	t.Helper()
	out := must(p.combat.GetTurnOptions(t.Context(), rq(&playv1.GetTurnOptionsRequest{CampaignId: q.w.campaign, EncounterId: q.encounter, CombatantId: q.caster})))
	slices.SortStableFunc(out.GetPendingDamages(), func(a, b *playv1.PendingDamage) int {
		switch q.dragon {
		case b.GetTargetId():
			return -1
		case a.GetTargetId():
			return 1
		}
		return 0
	})
	return out
}

func (q *quietSaveTable) readAll(t *testing.T) {
	t.Helper()
	w, ctx := q.w, t.Context()
	for _, p := range []*person{w.ana, w.caio} {
		q.say(p.name, jsonOf(must(p.combat.GetEncounter(ctx, rq(&playv1.GetEncounterRequest{CampaignId: w.campaign})))))
		q.say(p.name, jsonOf(must(p.combat.ListCombatLog(ctx, rq(&playv1.ListCombatLogRequest{CampaignId: w.campaign, EncounterId: q.encounter})))))
	}
	q.say("Ana", jsonOf(q.options(t, w.ana)))
	q.say("screen", jsonOf(must(w.master.screen.GetTableScreen(ctx, rq(&playv1.GetTableScreenRequest{CampaignId: w.campaign})))))
}

// cast casts Fireball on the two creatures, which both roll the face of q.d20, and keeps the master's window.
func (q *quietSaveTable) cast(t *testing.T, out *quietSaveRead) {
	t.Helper()
	w, ctx := q.w, t.Context()
	w.scriptD20(q.d20)
	w.scriptD20(q.d20)
	req := &playv1.CastSpellRequest{
		CampaignId: w.campaign, EncounterId: q.encounter, CasterId: q.caster, SpellKey: "spell:fireball", Slot: &playv1.SpellSlot{Level: 3}, IdempotencyKey: newKey(),
		Area: &playv1.CastSpellRequest_Origin{Origin: &playv1.SpellOrigin{Col: 10, Row: 5}},
	}
	for range 2 { // the answer, and the retried one
		q.say("Ana", jsonOf(must(w.ana.combat.CastSpell(ctx, rq(req)))))
	}
	for _, rw := range q.read().GetReactionWindows() {
		if rw.GetKind() == playv1.ReactionKind_REACTION_KIND_LEGENDARY_RESISTANCE {
			out.window = rw
		}
	}
}

// goOn is what the players do with the window open: the damage is rolled and applied, the turn ends and Caio acts.
func (q *quietSaveTable) goOn(t *testing.T) {
	t.Helper()
	w, ctx := q.w, t.Context()
	pendings := func(p *person) []*playv1.PendingDamage {
		return q.options(t, p).GetPendingDamages()
	}
	for _, p := range pendings(w.ana) {
		if p.GetStatus() == playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_AWAITING_ROLL {
			q.say("Ana", answered(w.ana.combat.RollDamage(ctx, rq(&playv1.RollDamageRequest{ // one roll covers the area: a later one is refused
				CampaignId: w.campaign, EncounterId: q.encounter, PendingDamageId: p.GetId(), IdempotencyKey: newKey(), Roll: &playv1.RollDamageRequest_RollInApp{RollInApp: true},
			}))))
		}
	}
	for _, p := range pendings(w.master) {
		_, _ = w.master.combat.ApplyPendingDamage(ctx, rq(&playv1.ApplyPendingDamageRequest{CampaignId: w.campaign, EncounterId: q.encounter, PendingDamageId: p.GetId(), IdempotencyKey: newKey()})) // one applied already is refused
	}
	q.say("Ana", answered(w.ana.combat.EndTurn(ctx, rq(&playv1.EndTurnRequest{CampaignId: w.campaign, EncounterId: q.encounter, IdempotencyKey: newKey(), ExpectedCombatantId: q.caster}))))
	q.say("Caio", answered(w.caio.combat.TakeAction(ctx, rq(&playv1.TakeActionRequest{CampaignId: w.campaign, EncounterId: q.encounter, CombatantId: q.toren, ActionKey: "standard:dodge", IdempotencyKey: newKey()}))))
}

var readRevision = regexp.MustCompile(`"revision":\s*"?-?\d+"?`)

// reads is what the players and the screen read now, with the ids and the revision taken out: every
// action of the combat moves the revision on.
func (q *quietSaveTable) reads(t *testing.T) map[string]string {
	t.Helper()
	kept := q.text
	q.text = map[string]*strings.Builder{"Ana": {}, "Caio": {}, "screen": {}}
	q.readAll(t)
	out := map[string]string{}
	for name, b := range q.text {
		out[name] = normalizeRead(readRevision.ReplaceAllString(b.String(), `"revision":0`))
	}
	q.text = kept
	return out
}

// answer lets the window's failed save stand, after the damage of the area was rolled.
func (q *quietSaveTable) answer(t *testing.T, out *quietSaveRead) {
	t.Helper()
	if out.window == nil {
		return
	}
	w, ctx := q.w, t.Context()
	out.beforeAnswer = q.reads(t)
	must(w.master.combat.AnswerReaction(ctx, rq(&playv1.AnswerReactionRequest{
		CampaignId: w.campaign, EncounterId: q.encounter, WindowId: out.window.GetId(), IdempotencyKey: newKey(), Answer: playv1.ReactionChoice_REACTION_CHOICE_PASS,
	})))
	out.afterAnswer = q.reads(t)
}

// quietSaveRun casts Fireball at a seen creature and a hidden dragon, which both fail the save.
func quietSaveRun(t *testing.T, spent bool) quietSaveRead {
	t.Helper()
	return newQuietSaveTable(t, spent).run(t)
}

// run is the cast and what follows it, as each player and the screen read it.
func (q *quietSaveTable) run(t *testing.T) quietSaveRead {
	t.Helper()
	out := quietSaveRead{read: map[string]string{}}
	got := q.w.hiddenOnlyEvents(func() {
		q.cast(t, &out)
		q.readAll(t)
		q.goOn(t)
		q.readAll(t)
		q.answer(t, &out)
	})
	for name, b := range q.text {
		if name != "screen" {
			b.WriteString(strings.Join(got[name], "\n"))
		}
		out.read[name] = normalizeRead(b.String())
	}
	// A map's revision is made of random ids: each is named by the order it first appears in.
	seen := map[string]int{}
	out.read["screen"] = readRevision.ReplaceAllStringFunc(out.read["screen"], func(r string) string {
		if _, ok := seen[r]; !ok {
			seen[r] = len(seen) + 1
		}
		return "<revision" + strconv.Itoa(seen[r]) + ">"
	})
	return out
}

func TestAQuietLegendaryResistanceReadsAsNoneToThePlayers(t *testing.T) {
	var with, without quietSaveRead
	t.Run("with the trait", func(t *testing.T) { with = quietSaveRun(t, false) })
	t.Run("without it", func(t *testing.T) { without = quietSaveRun(t, true) })
	for name := range with.read {
		if with.read[name] != without.read[name] {
			t.Errorf("%s reads the two tables differently:\n--- with the trait\n%s\n--- without\n%s", name, with.read[name], without.read[name])
		}
	}
	for name, before := range with.beforeAnswer {
		if after := with.afterAnswer[name]; after != before {
			t.Errorf("%s reads the answer:\n--- before\n%s\n--- after\n%s", name, before, after)
		}
	}
	for name, read := range with.read {
		if strings.Contains(read, `"holdsNothing"`) {
			t.Errorf("%s reads a window that holds nothing", name)
		}
	}
	if with.window != nil && !with.window.GetHoldsNothing() {
		t.Error("the master's window does not say it holds nothing")
	}
	offers := with.window.GetLegendaryResistance().GetOffers()
	if len(offers) != 1 || offers[0].GetD20() != 1 || offers[0].GetDc() == 0 || offers[0].GetUsesLeft() != 3 {
		t.Errorf("the master's window offers %v, want the dragon's 1 with its DC and 3 uses", offers)
	}
	if without.window != nil {
		t.Errorf("the table without the trait has a window: %v", without.window)
	}
}

// revealedPassRun is quietSaveRun with both saves passing, under the table's rule that reveals what an area hits.
func revealedPassRun(t *testing.T, spent bool) quietSaveRead {
	t.Helper()
	q := newQuietSaveTable(t, spent)
	m, ctx := q.w.master, t.Context()
	rules := must(m.campaigns.GetTableRules(ctx, rq(&campaignsv1.GetTableRulesRequest{CampaignId: q.w.campaign}))).GetRules()
	rules.HiddenAreaHits = campaignsv1.HiddenAreaHitRule_HIDDEN_AREA_HIT_RULE_REVEAL
	must(m.campaigns.SetTableRules(ctx, rq(&campaignsv1.SetTableRulesRequest{CampaignId: q.w.campaign, Rules: rules})))
	q.d20 = 20
	return q.run(t)
}

func TestAPassedSaveUnderTheRevealRuleReadsAlikeWithOrWithoutTheTrait(t *testing.T) {
	var with, without quietSaveRead
	t.Run("with the trait", func(t *testing.T) { with = revealedPassRun(t, false) })
	t.Run("without it", func(t *testing.T) { without = revealedPassRun(t, true) })
	for name := range with.read {
		if with.read[name] != without.read[name] {
			t.Errorf("%s reads the two tables differently:\n--- with the trait\n%s\n--- without\n%s", name, with.read[name], without.read[name])
		}
	}
	if !strings.Contains(with.read["Ana"], "Vulto") {
		t.Error("the caster's player never reads the creature the rule reveals")
	}
	if with.window != nil || without.window != nil {
		t.Errorf("a passed save opened a window: %v, %v", with.window, without.window)
	}
}

// The same with the dragon concentrating: the master answers the kept save, then the save its damage asks, and the reads
// around both are compared.
func TestTheSaveAfterAKeptSave_IsTheMastersToAnswer(t *testing.T) {
	q := newQuietSaveTable(t, false)
	w, ctx := q.w, t.Context()
	if _, err := w.pool.Exec(ctx, `UPDATE combatants SET concentration_spell = 'spell:web' WHERE id = $1`, q.dragon); err != nil {
		t.Fatalf("make the dragon concentrate: %v", err)
	}
	out := quietSaveRead{}
	q.cast(t, &out)
	q.goOn(t)
	var after map[string]string
	got := w.hiddenOnlyEvents(func() {
		q.answer(t, &out)
		save := q.concentrationSave(t)
		must(w.master.combat.ResolveConcentrationSave(ctx, rq(&playv1.ResolveConcentrationSaveRequest{
			CampaignId: w.campaign, EncounterId: q.encounter, WindowId: save.GetId(), IdempotencyKey: newKey(),
			Roll: &playv1.ResolveConcentrationSaveRequest_D20Face{D20Face: 1},
		})))
		after = q.reads(t) // the reads are made with the session open
	})
	sameReads(t, out.beforeAnswer, out.afterAnswer, "the answer")
	sameReads(t, out.beforeAnswer, after, "the save")
	for _, name := range []string{"Ana", "Caio"} {
		if len(got[name]) != 0 {
			t.Errorf("%s hears of the answer or the save: %v", name, got[name])
		}
	}
}

// concentrationSave is the master's open concentration save, which holds nothing.
func (q *quietSaveTable) concentrationSave(t *testing.T) *playv1.ReactionWindow {
	t.Helper()
	for _, rw := range q.read().GetReactionWindows() {
		if rw.GetKind() == playv1.ReactionKind_REACTION_KIND_CONCENTRATION_SAVE && rw.GetHoldsNothing() {
			return rw
		}
	}
	t.Fatalf("windows = %v, want the dragon's concentration save, holding nothing", q.read().GetReactionWindows())
	return nil
}

// sameReads compares what each reader reads after the step with what it read before.
func sameReads(t *testing.T, before, after map[string]string, step string) {
	t.Helper()
	for name, b := range before {
		if after[name] != b {
			t.Errorf("%s reads %s:\n--- before\n%s\n--- after\n%s", name, step, b, after[name])
		}
	}
}

// druid is Caio's druid of level 3 with Moonbeam prepared.
func (w *world) druid(t *testing.T) *charactersv1.Character {
	t.Helper()
	return must(w.caio.characters.CreateCharacter(t.Context(), rq(&charactersv1.CreateCharacterRequest{
		CampaignId: w.campaign, Kind: charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, Name: "Toren",
		Sheet: &charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Full{Full: &charactersv1.FullSheet{
			BaseScores: &rulesv1.AbilityScores{Strength: 12, Dexterity: 12, Constitution: 14, Intelligence: 10, Wisdom: 16, Charisma: 10},
			RaceKey:    "race:human", Classes: []*charactersv1.ClassLevel{{ClassKey: "class:druid", Level: 3}},
			PreparedSpellKeys: []string{"spell:moonbeam"},
		}}},
	}))).GetCharacter()
}

// passTurns has the master end turns until the combatant's.
func (q *quietSaveTable) passTurns(t *testing.T, id string) {
	t.Helper()
	for range 8 {
		cur := q.read()
		if cur.GetCurrentCombatantId() == id {
			return
		}
		must(q.w.master.combat.EndTurn(t.Context(), rq(&playv1.EndTurnRequest{CampaignId: q.w.campaign, EncounterId: q.encounter, IdempotencyKey: newKey(), ExpectedCombatantId: cur.GetCurrentCombatantId(), ExpectedRound: cur.GetRound()})))
	}
	t.Fatal("the turn never came")
}

// layZone casts the area over the dragon: Grease, which catches at the cast, or Moonbeam, which catches it as its turn starts.
func (q *quietSaveTable) layZone(t *testing.T, grease bool) {
	t.Helper()
	p, who, spell, level := q.w.ana, q.caster, "spell:grease", int32(1)
	if !grease {
		p, who, spell, level = q.w.caio, q.toren, "spell:moonbeam", 2
		q.passTurns(t, who)
	}
	q.say(p.name, answered(p.combat.CastSpell(t.Context(), rq(&playv1.CastSpellRequest{
		CampaignId: q.w.campaign, EncounterId: q.encounter, CasterId: who, SpellKey: spell, Slot: &playv1.SpellSlot{Level: level}, IdempotencyKey: newKey(),
		Area: &playv1.CastSpellRequest_Origin{Origin: &playv1.SpellOrigin{Col: 11, Row: 5}},
	}))))
	if !grease {
		q.passTurns(t, q.dragon)
	}
}

// quietZoneRun lays the area over the hidden dragon and, when the master is asked, lets the save fail after the turn went on.
// The other table has the dragon away from the area: a save rolled at once writes a hidden event, which takes a number.
func quietZoneRun(t *testing.T, away, grease bool) quietSaveRead {
	t.Helper()
	q := newQuietTable(t, false, !grease)
	w, ctx := q.w, t.Context()
	if away {
		must(w.master.combat.MoveCombatant(ctx, rq(&playv1.MoveCombatantRequest{CampaignId: w.campaign, EncounterId: q.encounter, CombatantId: q.dragon, IdempotencyKey: newKey(), Col: 20, Row: 13})))
	} else {
		must(w.master.combat.MoveCombatant(ctx, rq(&playv1.MoveCombatantRequest{CampaignId: w.campaign, EncounterId: q.encounter, CombatantId: q.dragon, IdempotencyKey: newKey(), Col: 12, Row: 5})))
	}
	out := quietSaveRead{read: map[string]string{}}
	got := w.hiddenOnlyEvents(func() {
		q.layZone(t, grease)
		for _, rw := range q.read().GetReactionWindows() {
			if rw.GetKind() == playv1.ReactionKind_REACTION_KIND_EFFECT_SAVE {
				out.window = rw
			}
		}
		q.readAll(t)
		q.goOn(t)
		q.readAll(t)
		if out.window == nil {
			return
		}
		out.beforeAnswer = q.reads(t)
		must(w.master.lasting.RollEffectSave(ctx, rq(&playv1.RollEffectSaveRequest{
			CampaignId: w.campaign, EncounterId: q.encounter, WindowId: out.window.GetId(), IdempotencyKey: newKey(),
			Roll: &playv1.RollEffectSaveRequest_D20Face{D20Face: 1},
		})))
		out.afterAnswer = q.reads(t)
	})
	for name, b := range q.text {
		b.WriteString(strings.Join(got[name], "\n"))
		out.read[name] = normalizeRead(readRevision.ReplaceAllString(b.String(), `"revision":0`))
	}
	return out
}

func TestAQuietZoneSaveAgainstATableWithNothingInTheArea(t *testing.T) {
	for name, grease := range map[string]bool{"Grease at the cast": true, "Moonbeam at the start of a turn": false} {
		t.Run(name, func(t *testing.T) {
			var with, without quietSaveRead
			t.Run("in the area", func(t *testing.T) { with = quietZoneRun(t, false, grease) })
			t.Run("away from it", func(t *testing.T) { without = quietZoneRun(t, true, grease) })
			sameZoneReads(t, with, without)
		})
	}
}

// sameZoneReads compares the two tables, and the table with the dragon in the area around the answer.
func sameZoneReads(t *testing.T, with, without quietSaveRead) {
	t.Helper()
	for who := range with.read {
		if with.read[who] != without.read[who] {
			t.Errorf("%s reads the two tables differently:\n--- in the area\n%s\n--- away from it\n%s", who, with.read[who], without.read[who])
		}
	}
	for who, before := range with.beforeAnswer {
		if after := with.afterAnswer[who]; after != before {
			t.Errorf("%s reads the answer:\n--- before\n%s\n--- after\n%s", who, before, after)
		}
	}
	if with.window == nil || !with.window.GetHoldsNothing() {
		t.Errorf("the master's window = %v, want one that holds nothing", with.window)
	}
	if without.window != nil {
		t.Errorf("the table without the trait has a window: %v", without.window)
	}
}
