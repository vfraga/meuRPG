package characters

import (
	"slices"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// The own numbers of a table creature (ability scores, speeds, size, text actions and Mending dice) as the table
// content keeps them and as a character's creature shows them. These tests need the database
// (MEURPG_TEST_DATABASE_URL).

const (
	cannonEntryKey  = "creature:canhao@mesa"
	warningShotName = "Disparo de Aviso"
	warningShotText = "O canhão estala alto."
)

func plainCannonBody() *rulesv1.TableCreature {
	return &rulesv1.TableCreature{NamePt: "Canhão", BaseKey: "monster:wolf"}
}

func fullCannonBody() *rulesv1.TableCreature {
	b := plainCannonBody()
	b.AbilityScores = &rulesv1.AbilityScores{Strength: 18, Dexterity: 18, Constitution: 18, Intelligence: 18, Wisdom: 18, Charisma: 18}
	b.Speeds = &rulesv1.TableCreatureSpeeds{WalkFt: proto.Int32(0), FlyFt: proto.Int32(30)}
	b.Size = rulesv1.CreatureSize_CREATURE_SIZE_LARGE
	b.TextActions = []*rulesv1.TableCreatureTextAction{{NamePt: warningShotName, TextPt: warningShotText}}
	b.MendingDice = "2d6"
	return b
}

func commandedSummonBody() *rulesv1.TableClassFeature {
	b := classFeatureSummonBody()
	b.Summon.TurnMode = rulesv1.TableSummonTurnMode_TABLE_SUMMON_TURN_MODE_OWNER_BONUS_ACTION
	b.Summon.CommandRangeFt, b.Summon.SlotMinLevel = 60, 1
	return b
}

func TestTheNumbersOfATableCreatureAreKeptThroughCreateGetAndEdit(t *testing.T) {
	t.Parallel()
	tb := newCreatureTable(t)
	made := tb.master.addEntry(t, tb.campaign, fullCannonBody())
	if got := bodyMessage(tb.master.entries(t, tb.campaign)[cannonEntryKey]); !proto.Equal(got, fullCannonBody()) || !proto.Equal(bodyMessage(made), fullCannonBody()) {
		t.Errorf("the entry = %v, want every field as sent", got)
	}
	changed := fullCannonBody()
	changed.MendingDice, changed.Speeds.SwimFt = "3d6", proto.Int32(10)
	tb.edit(t, cannonEntryKey, changed)
	if got := bodyMessage(tb.master.entries(t, tb.campaign)[cannonEntryKey]); !proto.Equal(got, changed) {
		t.Errorf("the edited entry = %v, want %v", got, changed)
	}
}

func TestACommandedSummonAndItsCreatureTravelInAPack(t *testing.T) {
	t.Parallel()
	pt := newPackTable(t)
	creature := pt.master.addEntry(t, pt.from, fullCannonBody())
	summon := commandedSummonBody()
	summon.Summon.CreatureKeys = []string{cannonEntryKey}
	feature := pt.master.addEntry(t, pt.from, summon)
	pt.apply(t, pt.to, pt.export(t, pt.from), "canhao-1")
	in := pt.entries(t, pt.to)
	for _, want := range []*rulesv1.TableEntry{creature, feature} {
		if got := in[want.GetKey()]; got == nil || !proto.Equal(bodyMessage(got), bodyMessage(want)) {
			t.Errorf("the imported %s = %v, want the exported one", want.GetKey(), got)
		}
	}
}

// cannonBlock reads the stat block of the character's creature.
func (tb *creatureTable) cannonBlock(t *testing.T, id string) *rulesv1.Creature {
	t.Helper()
	res, err := tb.owner.content.GetCreature(t.Context(), connect.NewRequest(&rulesv1.GetCreatureRequest{CampaignId: tb.campaign, Key: cannonEntryKey, CreatureId: id}))
	if err != nil {
		t.Fatalf("GetCreature() error = %v", err)
	}
	return res.Msg.GetCreature()
}

func checkCannonBlock(t *testing.T, got *rulesv1.Creature) {
	t.Helper()
	if len(got.GetAbilities()) != 6 || slices.ContainsFunc(got.GetAbilities(), func(a *rulesv1.CreatureAbilityScore) bool { return a.GetScore() != 18 || a.GetModifier() != 4 }) {
		t.Errorf("abilities = %v, want six scores of 18", got.GetAbilities())
	}
	if got.GetSpeedWalkFt() != 0 || got.GetSpeedFlyFt() != 30 || got.GetSummary().GetSize() != "Large" {
		t.Errorf("walk %d, fly %d, size %q; want 0, 30 and Large", got.GetSpeedWalkFt(), got.GetSpeedFlyFt(), got.GetSummary().GetSize())
	}
	i := slices.IndexFunc(got.GetActions(), func(a *rulesv1.CreatureAction) bool { return a.GetName() == warningShotName })
	if i < 0 || got.GetActions()[i].GetText() != warningShotText || got.GetActions()[i].GetHasAttack() {
		t.Errorf("actions = %v, want %q as a text", got.GetActions(), warningShotName)
	}
}

func (tb *creatureTable) giveCannon(t *testing.T, c *charactersv1.Character) *charactersv1.CharacterCreature {
	t.Helper()
	return tb.giveTo(t, c, cannonEntryKey)
}

func TestTheStatBlockOfACharactersCreatureShowsItsOwnNumbers(t *testing.T) {
	t.Parallel()
	tb := newCreatureTable(t)
	tb.master.addEntry(t, tb.campaign, fullCannonBody())
	checkCannonBlock(t, tb.cannonBlock(t, tb.giveCannon(t, tb.pc).GetId()))
}

func TestAnEditedEntryChangesTheCreatureAlreadyGiven(t *testing.T) {
	t.Parallel()
	tb := newCreatureTable(t)
	tb.master.addEntry(t, tb.campaign, plainCannonBody())
	id := tb.giveCannon(t, tb.pc).GetId()
	if got := tb.cannonBlock(t, id); got.GetSummary().GetSize() != "Medium" {
		t.Fatalf("before the edit the size = %q, want the wolf's Medium", got.GetSummary().GetSize())
	}
	tb.edit(t, cannonEntryKey, fullCannonBody())
	checkCannonBlock(t, tb.cannonBlock(t, id))
}
