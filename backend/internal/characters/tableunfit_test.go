package characters

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// A table race whose trait lets the player choose one skill from a list: the sheets below pick it, and the master later
// changes the list.

type unfitTable struct {
	h              *harness
	master, player *user
	campaign       string
	race           *rulesv1.TableEntry
}

func skillTraitRace(from ...string) *rulesv1.TableRace {
	return &rulesv1.TableRace{
		NamePt: "Perito", Size: "Medium", SpeedFt: 30, AbilityBonuses: &rulesv1.AbilityScores{Constitution: 1},
		Traits: []*rulesv1.TableFeature{{NamePt: "Faro", Effects: []*rulesv1.TableEffect{{Type: "choice", Choice: "skill", Count: 1, From: from}}}},
	}
}

func newUnfitTable(t *testing.T, from ...string) *unfitTable {
	t.Helper()
	h := newHarness(t)
	master, player := h.newUser("Samuel"), h.newUser("Dona")
	campaign := h.newCampaign(master, "Mirathel", player)
	return &unfitTable{h: h, master: master, player: player, campaign: campaign, race: master.addEntry(t, campaign, skillTraitRace(from...))}
}

// sheet is Pensantus as the table's race, with these skills.
func (u *unfitTable) sheet(skills ...string) *charactersv1.CharacterSheet {
	s := pensantusSheet()
	f := s.GetFull()
	f.RaceKey, f.SubraceKey = u.race.GetKey(), ""
	f.SkillProficiencyKeys = skills
	return s
}

// narrow changes the trait's list.
func (u *unfitTable) narrow(t *testing.T, from ...string) {
	t.Helper()
	u.race = u.master.updateEntry(t, u.campaign, u.race, skillTraitRace(from...))
}

func (u *user) updateEntry(t *testing.T, campaign string, e *rulesv1.TableEntry, body proto.Message) *rulesv1.TableEntry {
	t.Helper()
	res, err := u.table.UpdateTableEntry(t.Context(), connect.NewRequest(updateReq(campaign, e.GetKey(), e.GetRevision(), body)))
	if err != nil {
		t.Fatalf("UpdateTableEntry() error = %v", err)
	}
	return res.Msg.GetEntry()
}

// wantUnfit fails unless err refuses the field with the sentence of a pick no list allows.
func wantUnfit(t *testing.T, err error, field, name string) {
	t.Helper()
	ce, ok := errors.AsType[*connect.Error](err)
	if !ok || ce.Code() != connect.CodeInvalidArgument {
		t.Fatalf("error = %v, want invalid_argument", err)
	}
	if !strings.Contains(ce.Message(), field) || !strings.Contains(ce.Message(), name) || !strings.Contains(ce.Message(), "não está em nenhuma das") {
		t.Errorf("message = %q, want field %s and the name %s", ce.Message(), field, name)
	}
}

func TestACharacterWithAPickNoListAllowsIsNotCreated(t *testing.T) {
	t.Parallel()
	u := newUnfitTable(t, "skill:survival")
	_, err := u.player.api.CreateCharacter(t.Context(), connect.NewRequest(&charactersv1.CreateCharacterRequest{
		CampaignId: u.campaign, Kind: charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, Name: "Pensantus", Sheet: u.sheet("skill:investigation", "skill:insight", "skill:nature"),
	}))
	wantUnfit(t, err, "sheet.full.skill_proficiency_keys[2]", "Natureza")
	u.player.create(t, u.campaign, charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, "Pensantus", u.sheet("skill:investigation", "skill:insight", "skill:survival"))
}

func TestAnUpdateWithANewPickNoListAllowsIsRefused(t *testing.T) {
	t.Parallel()
	u := newUnfitTable(t, "skill:survival")
	pc := u.player.create(t, u.campaign, charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, "Pensantus", u.sheet("skill:investigation", "skill:insight", "skill:survival"))
	_, err := u.player.update(t, pc, "Pensantus", u.sheet("skill:investigation", "skill:insight", "skill:nature"))
	wantUnfit(t, err, "sheet.full.skill_proficiency_keys[2]", "Natureza")
	// The preview of a draft never refuses a pick that does not fit (S1): the save does.
	res, err := u.player.preview(t, u.campaign, pc.GetId(), charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, u.sheet("skill:investigation", "skill:insight", "skill:nature"))
	if err != nil {
		t.Fatalf("preview of a draft with a pick no list allows = %v, want it answered", err)
	}
	if res.GetDerived().GetHitPointsMax() <= 0 || len(res.GetDerived().GetSpellcasting()) == 0 {
		t.Errorf("the preview answers hit points %d and %d spellcasting blocks, want the numbers of the draft", res.GetDerived().GetHitPointsMax(), len(res.GetDerived().GetSpellcasting()))
	}
}

func TestAStoredSheetThatNoLongerFitsStillSaves(t *testing.T) {
	t.Parallel()
	u := newUnfitTable(t, "skill:nature", "skill:survival")
	pc := u.player.create(t, u.campaign, charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, "Pensantus", u.sheet("skill:investigation", "skill:insight", "skill:nature"))
	u.narrow(t, "skill:survival") // the held pick is in no list now
	got := u.player.get(t, u.campaign, pc.GetId())
	saved, err := u.player.update(t, got, "Pensantus, o Sábio", got.GetSheet())
	if err != nil {
		t.Fatalf("saving the untouched sheet under another name: %v", err)
	}
	if saved.GetName() != "Pensantus, o Sábio" {
		t.Errorf("name = %q", saved.GetName())
	}
}

// typedLegacySheet is a tiefling fighter of the 5th level who typed the Infernal Legacy's spells in the class's lists.
func typedLegacySheet(typed bool) *charactersv1.CharacterSheet {
	s := hillDwarfSheet(5)
	f := s.GetFull()
	f.RaceKey, f.SubraceKey, f.ToolProficiencies = "race:tiefling", "", nil
	if typed {
		f.CantripKeys = []string{"spell:thaumaturgy"}
		f.KnownSpellKeys = []string{"spell:hellish-rebuke", "spell:darkness"}
	}
	return payIncreases(s)
}

// wantTypedLegacyIssues says the sheet raises spell_not_on_list at the typed cantrip and the first typed known spell, and still
// lists the three granted spells; or, with none, that no spell issue is left.
func wantTypedLegacyIssues(t *testing.T, step string, c *charactersv1.Character, want bool) {
	t.Helper()
	at := map[string]bool{}
	for _, is := range c.GetDerived().GetIssues() {
		if is.GetCode() == "spell_not_on_list" {
			at[is.GetField()] = true
		}
	}
	for _, field := range []string{"full.cantrip_keys[0]", "full.known_spell_keys[0]"} {
		if at[field] != want {
			t.Errorf("%s: spell_not_on_list at %s = %v, want %v (issues %v)", step, field, at[field], want, c.GetDerived().GetIssues())
		}
	}
	var granted []string
	for _, g := range c.GetDerived().GetGrantedSpells() {
		granted = append(granted, g.GetSpell().GetKey())
	}
	for _, key := range []string{"spell:thaumaturgy", "spell:hellish-rebuke", "spell:darkness"} {
		if !slices.Contains(granted, key) {
			t.Errorf("%s: granted spells %v lack %s", step, granted, key)
		}
	}
}

// TestASheetThatTypedTheInfernalLegacysSpellsShowsTheClassIssuesAndStillSavesUntilTheyGo: a typed copy of a granted spell is an
// ordinary typed spell (RN-35), so the fighter's sheet reads the off-list issues; it still opens and saves under another name,
// the issues staying, and a save without the typed keys clears them while the trait's three spells stay granted.
func TestASheetThatTypedTheInfernalLegacysSpellsShowsTheClassIssuesAndStillSavesUntilTheyGo(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	master, player := h.newUser("Samuel"), h.newUser("Dona")
	campaign := h.newCampaign(master, "Mirathel", player)
	pc := player.create(t, campaign, charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, "Zariel", typedLegacySheet(true))
	got := player.get(t, campaign, pc.GetId())
	wantTypedLegacyIssues(t, "the stored sheet", got, true)
	saved, err := player.update(t, got, "Zariel, o Infernal", got.GetSheet())
	if err != nil {
		t.Fatalf("saving the untouched sheet under another name: %v", err)
	}
	if saved.GetName() != "Zariel, o Infernal" {
		t.Errorf("name = %q", saved.GetName())
	}
	wantTypedLegacyIssues(t, "after the rename", saved, true)
	cleared, err := player.update(t, saved, "Zariel, o Infernal", typedLegacySheet(false))
	if err != nil {
		t.Fatalf("saving the sheet without the typed spells: %v", err)
	}
	wantTypedLegacyIssues(t, "without the typed keys", player.get(t, campaign, cleared.GetId()), false)
}

func TestAPickThatFitsByMovingAHeldPickIsAccepted(t *testing.T) {
	t.Parallel()
	u := newUnfitTable(t, "skill:investigation")
	// The wizard's list has investigation too: the trait takes it so that the class takes medicine.
	pc := u.player.create(t, u.campaign, charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, "Pensantus", u.sheet("skill:investigation", "skill:insight"))
	if _, err := u.player.update(t, pc, "Pensantus", u.sheet("skill:investigation", "skill:insight", "skill:medicine")); err != nil {
		t.Fatalf("a pick that fits when a held one moves is refused: %v", err)
	}
}

const (
	thievesTools = "proficiency:thieves-tools"
	herbalismKit = "proficiency:herbalism-kit"
	smithsTools  = "proficiency:smiths-tools"
	glassTools   = "proficiency:glassblowers-tools"
)

func toolEffect(count int32, from ...string) *rulesv1.TableEffect {
	return &rulesv1.TableEffect{Type: "choice", Choice: "tool", Count: count, From: from}
}

// toolRace has a trait with two tool choices, each with its own list.
func toolRace(second *rulesv1.TableEffect) *rulesv1.TableRace {
	return &rulesv1.TableRace{
		NamePt: "Marujo", Size: "Medium", SpeedFt: 30, AbilityBonuses: &rulesv1.AbilityScores{Constitution: 1},
		Traits: []*rulesv1.TableFeature{{NamePt: "Rede do cais", DescPt: []string{"Texto de teste."}, Effects: []*rulesv1.TableEffect{toolEffect(1, thievesTools, herbalismKit), second}}},
	}
}

func (u *unfitTable) traitOf(t *testing.T, race *rulesv1.TableEntry) string {
	t.Helper()
	return u.master.entries(t, u.campaign)[race.GetKey()].GetTableRace().GetTraits()[0].GetKey()
}

func (u *unfitTable) toolSheet(t *testing.T, race *rulesv1.TableEntry, picks ...string) *charactersv1.CharacterSheet {
	t.Helper()
	s := pensantusSheet()
	f := s.GetFull()
	f.RaceKey, f.SubraceKey = race.GetKey(), ""
	owner := u.traitOf(t, race)
	f.FeatureChoiceKeys = nil
	for _, p := range picks {
		f.FeatureChoiceKeys = append(f.FeatureChoiceKeys, rules.ScopedChoice(rules.ToolPickKey(owner), p))
	}
	return s
}

func TestAnExpertiseNoListAllowsIsRefusedWithItsOwnSentence(t *testing.T) {
	t.Parallel()
	u := newUnfitTable(t, "skill:nature")
	pc := u.player.create(t, u.campaign, charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, "Pensantus", u.sheet("skill:investigation", "skill:insight", "skill:nature"))
	u.race = u.master.updateEntry(t, u.campaign, u.race, expertiseTraitRace("skill:athletics"))
	withExpertise := u.sheet("skill:investigation", "skill:insight", "skill:nature")
	withExpertise.GetFull().ExpertiseSkillKeys = []string{"skill:investigation"}
	_, err := u.player.update(t, pc, "Pensantus", withExpertise)
	wantUnfitSentence(t, err, "sheet.full.expertise_skill_keys[0]", "A especialização em Investigação não está em nenhuma das listas")
}

func TestAToolNoChoiceOffersIsRefusedWithItsOwnSentence(t *testing.T) {
	t.Parallel()
	u := newUnfitTable(t, "skill:nature")
	bg := u.master.addEntry(t, u.campaign, toolRace(toolEffect(1, smithsTools)))
	tool := u.player.create(t, u.campaign, charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, "Ferreira", u.toolSheet(t, bg, thievesTools, smithsTools))
	_, err := u.player.update(t, tool, "Ferreira", u.toolSheet(t, bg, thievesTools, glassTools))
	wantUnfitSentence(t, err, "sheet.full.feature_choice_keys[1]", "não está em nenhuma das escolhas de ferramenta do personagem")
}

func TestAToolOnAListWithNoRoomLeftIsRefusedWithTheSentenceOfNoRoom(t *testing.T) {
	t.Parallel()
	u := newUnfitTable(t, "skill:nature")
	bg := u.master.addEntry(t, u.campaign, toolRace(toolEffect(1, smithsTools)))
	tool := u.player.create(t, u.campaign, charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, "Ferreira", u.toolSheet(t, bg, thievesTools, smithsTools))
	// The first list takes one of its two tools and the second takes smiths: herbalism is on a list that has no room.
	_, err := u.player.update(t, tool, "Ferreira", u.toolSheet(t, bg, thievesTools, smithsTools, herbalismKit))
	wantUnfitSentence(t, err, "sheet.full.feature_choice_keys[2]", "Não há vaga para a ferramenta")
	wantUnfitSentence(t, err, "sheet.full.feature_choice_keys[2]", "as listas que a oferecem já estão preenchidas pelas outras ferramentas marcadas. Desmarque uma delas para marcar")
}

func expertiseTraitRace(from ...string) *rulesv1.TableRace {
	r := skillTraitRace("skill:nature")
	r.Traits = append(r.Traits, &rulesv1.TableFeature{NamePt: "Estudo", Effects: []*rulesv1.TableEffect{{Type: "choice", Choice: "expertise", Count: 1, From: from}}})
	return r
}

func wantUnfitSentence(t *testing.T, err error, field, sentence string) {
	t.Helper()
	ce, ok := errors.AsType[*connect.Error](err)
	if !ok || ce.Code() != connect.CodeInvalidArgument || !strings.Contains(ce.Message(), field) || !strings.Contains(ce.Message(), sentence) {
		t.Errorf("error = %v, want invalid_argument at %s with %q", err, field, sentence)
	}
}

// A pick made when completing the choices is refused as it is on a save: the choice offers the tool, but no source takes it
// together with the picks the sheet holds (the first list lists it and its one slot is taken).
func TestCompletingChoicesRefusesAToolNoSourceTakesWithTheHeldPicks(t *testing.T) {
	t.Parallel()
	u := newUnfitTable(t, "skill:nature")
	bg := u.master.addEntry(t, u.campaign, toolRace(toolEffect(1, smithsTools)))
	pc := u.player.create(t, u.campaign, charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, "Ferreira", u.toolSheet(t, bg, thievesTools, smithsTools))
	if h := u.h.lockSheets(u.campaign); h != 1 {
		t.Fatalf("locked %d sheets", h)
	}
	// The master adds a pick to the second choice: the sheet has one open.
	u.master.updateEntry(t, u.campaign, bg, toolRace(toolEffect(2, smithsTools, glassTools)))
	owner := u.traitOf(t, bg)
	_, err := (&choiceTable{h: u.h, campaign: u.campaign}).complete(u.player, u.player.get(t, u.campaign, pc.GetId()), pick(rules.ToolPickKey(owner), herbalismKit))
	var ce *connect.Error
	if !errors.As(err, &ce) || ce.Code() != connect.CodeInvalidArgument || !strings.Contains(ce.Message(), "Não há vaga para a ferramenta") {
		t.Errorf("error = %v, want the refusal of a tool on a list with no room", err)
	}
}

// A sheet a package brings holds its picks: it imports though no list of its table takes one of them, where the same sheet
// made now is refused, and the master reads the issue about it.
func TestAnImportedSheetThatDoesNotFitImportsAndTheMasterReadsTheIssue(t *testing.T) {
	t.Parallel()
	u := newUnfitTable(t, "skill:survival")
	content, err := u.h.svc.contentFor(t.Context(), nil, u.campaign)
	if err != nil {
		t.Fatal(err)
	}
	master := authz.Membership{CampaignID: u.campaign, Role: authz.RoleMaster}
	sheet := u.sheet("skill:investigation", "skill:insight", "skill:nature")
	player := authz.Membership{CampaignID: u.campaign, Role: authz.RolePlayer}
	if _, err := checkNewSheet(content, player, kindPlayer, proto.CloneOf(sheet)); err == nil {
		t.Fatal("a sheet a player makes now with a pick no list allows is accepted")
	}
	if _, err := checkNewSheet(content, master, kindPlayer, proto.CloneOf(sheet)); err != nil {
		t.Fatalf("the master's sheet made now is refused: %v", err)
	}
	checked, err := checkImportedSheet(content, master, kindPlayer, proto.CloneOf(sheet))
	if err != nil {
		t.Fatalf("the imported sheet is refused: %v", err)
	}
	var found bool
	for _, is := range rules.Derive(buildOf(checked.GetFull()), content).Issues {
		found = found || is.Code == rules.IssuePickFit
	}
	if !found {
		t.Error("the master's derivation of the imported sheet has no fit issue")
	}
}

func TestASkillOnAListWithNoRoomLeftIsRefusedWithTheSentenceOfNoRoom(t *testing.T) {
	t.Parallel()
	// The wizard takes two of its list, the trait takes one and lists only survival: a third wizard skill is on a list, and has no room.
	u := newUnfitTable(t, "skill:survival")
	_, err := u.player.api.CreateCharacter(t.Context(), connect.NewRequest(&charactersv1.CreateCharacterRequest{
		CampaignId: u.campaign, Kind: charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, Name: "Pensantus", Sheet: u.sheet("skill:investigation", "skill:insight", "skill:medicine"),
	}))
	wantUnfitSentence(t, err, "sheet.full.skill_proficiency_keys[2]", "Não há vaga para a perícia Medicina: as listas que a oferecem já estão preenchidas pelas outras perícias marcadas. Desmarque uma delas para marcar Medicina.")
}

func TestAnExpertiseOnAListWithNoRoomLeftIsRefusedWithItsOwnSentenceOfNoRoom(t *testing.T) {
	t.Parallel()
	u := newUnfitTable(t, "skill:nature")
	race := skillTraitRace("skill:nature")
	for _, from := range [][]string{{"skill:investigation", "skill:insight"}, {"skill:nature"}} {
		race.Traits = append(race.Traits, &rulesv1.TableFeature{NamePt: "Estudo", Effects: []*rulesv1.TableEffect{{Type: "choice", Choice: "expertise", Count: 1, From: from}}})
	}
	u.race = u.master.updateEntry(t, u.campaign, u.race, race)
	s := u.sheet("skill:investigation", "skill:insight", "skill:nature")
	s.GetFull().ExpertiseSkillKeys = []string{"skill:investigation", "skill:insight"}
	_, err := u.player.api.CreateCharacter(t.Context(), connect.NewRequest(&charactersv1.CreateCharacterRequest{
		CampaignId: u.campaign, Kind: charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, Name: "Pensantus", Sheet: s,
	}))
	wantUnfitSentence(t, err, "sheet.full.expertise_skill_keys[1]", "Não há vaga para a especialização em Intuição: as listas que a oferecem já estão preenchidas pelas outras especializações marcadas. Desmarque uma delas para marcar a especialização em Intuição.")
}

func TestACallerWhoMayNotSeeTheSheetGetsThePermissionAnswerBeforeTheFit(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	master, owner, other := h.newUser("Samuel"), h.newUser("Dona"), h.newUser("Bia")
	campaign := h.newCampaign(master, "Mirathel", owner, other)
	race := master.addEntry(t, campaign, skillTraitRace("skill:survival"))
	u := &unfitTable{h: h, master: master, player: owner, campaign: campaign, race: race}
	pc := owner.create(t, campaign, charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, "Pensantus", u.sheet("skill:investigation", "skill:insight", "skill:survival"))
	unfit := u.sheet("skill:investigation", "skill:insight", "skill:nature")
	_, err := other.update(t, pc, "Pensantus", unfit)
	wantCode(t, "another player's UpdateCharacter() with an unfit pick", err, connect.CodeNotFound)
	_, err = other.preview(t, campaign, pc.GetId(), charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, unfit)
	wantCode(t, "another player's PreviewCharacter() with an unfit pick", err, connect.CodeNotFound)
	_, err = owner.update(t, pc, "Pensantus", unfit)
	wantUnfit(t, err, "sheet.full.skill_proficiency_keys[2]", "Natureza")
}

// A player's sheet a package brings holds its picks too: it imports though no list of its table takes one, where the same
// sheet a player makes now is refused.
func TestAnImportedSheetOfAPlayerHoldsItsPicks(t *testing.T) {
	t.Parallel()
	u := newUnfitTable(t, "skill:survival")
	content, err := u.h.svc.contentFor(t.Context(), nil, u.campaign)
	if err != nil {
		t.Fatal(err)
	}
	player := authz.Membership{CampaignID: u.campaign, Role: authz.RolePlayer}
	sheet := u.sheet("skill:investigation", "skill:insight", "skill:nature")
	if _, err := checkNewSheet(content, player, kindPlayer, proto.CloneOf(sheet)); err == nil {
		t.Fatal("a sheet a player makes now with a pick no list allows is accepted: the row measures nothing")
	}
	if _, err := checkImportedSheet(content, player, kindPlayer, proto.CloneOf(sheet)); err != nil {
		t.Errorf("the player's imported sheet is refused: %v", err)
	}
}
