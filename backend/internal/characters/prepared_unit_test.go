package characters

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// The parts of SetPreparedSpells that need no database.

// heldSheet is a level 3 cleric with no domain and the list prepared. Magic Missile is off the cleric's list, so a sheet
// that holds it has a warning about it.
func heldSheet(prepared ...string) *charactersv1.FullSheet {
	return prepareSheet("class:cleric", "", 3, prepared, nil).GetFull()
}

// warningOf is the identity of the sheet's warning about the spell at the place i of its list.
func warningOf(t *testing.T, content *rules.Content, sheet *charactersv1.FullSheet, i int) string {
	t.Helper()
	field := "full." + preparedField + "[" + strconv.Itoa(i) + "]"
	for _, is := range rules.Derive(buildOf(sheet), content).AllIssues() {
		if is.Field == field {
			return is.ID()
		}
	}
	t.Fatalf("the sheet has no warning at %s", field)
	return ""
}

func TestAKnownWarningMovesWithItsSpellAndAnUnacknowledgedOneStaysSo(t *testing.T) {
	t.Parallel()
	content := loadRules(t)
	stored := heldSheet(spCure, spBless, spWord, spMissile)
	moved := []string{spBless, spWord, spMissile}

	next := heldSheet(moved...)
	if got := preparedKnownIssues(content, stored, next); len(got) != 0 {
		t.Errorf("a warning nobody acknowledged moved and is now known: %v", got)
	}

	stored.KnownIssues = []string{warningOf(t, content, stored, 3)}
	next = heldSheet(moved...)
	next.KnownIssues = slices.Clone(stored.KnownIssues)
	want := []string{warningOf(t, content, next, 2)}
	if got := preparedKnownIssues(content, stored, next); !slices.Equal(got, want) {
		t.Errorf("a known warning whose spell moved = %v, want %v", got, want)
	}

	next = heldSheet(spBless, spWord)
	next.KnownIssues = slices.Clone(stored.KnownIssues)
	if got := preparedKnownIssues(content, stored, next); len(got) != 0 {
		t.Errorf("the warning of a spell that left is still known: %v", got)
	}
}

func TestPreparingToleratesAnOldProblemOnAHeldSpellOnly(t *testing.T) {
	t.Parallel()
	content := loadRules(t)
	m := authz.Membership{Role: authz.RolePlayer}
	stored := heldSheet(spCure, spMissile)
	if err := judgePrepared(content, m, "id", stored, heldSheet(spBless, spMissile), buildOf(stored)); err != nil {
		t.Errorf("an old problem on a held spell: %v", err)
	}
	without := heldSheet(spCure)
	if err := judgePrepared(content, m, "id", without, heldSheet(spCure, spMissile), buildOf(without)); err == nil {
		t.Error("the same problem on a new pick was taken")
	}
}

func TestPreparingKeepsAHeldSpellTheTableClosedAndRefusesANewPick(t *testing.T) {
	t.Parallel()
	const archived = "spell:velha@mesa"
	content, err := loadRules(t).With(rules.Overlay{Revision: 1, Off: []string{spAid}, Spells: []rules.TableSpell{{
		TableEntry: rules.TableEntry{Key: archived, NamePT: "Velha", Archived: true},
		Level:      1, School: "school:evocation",
		CastingTime: rules.TableCastingTime{Amount: 1, Unit: rules.CastAction},
		Range:       rules.TableRange{Kind: rules.RangeRanged, DistanceFt: 60},
		Duration:    rules.TableDuration{Kind: rules.DurationInstantaneous},
		Components:  rules.TableComponents{Verbal: true},
		Classes:     []string{"class:cleric"}, DescPT: []string{"Texto de teste."},
		Target: rules.SpellTarget{Kind: rules.TargetCreature},
	}}})
	if err != nil {
		t.Fatalf("With() error = %v", err)
	}
	m := authz.Membership{Role: authz.RolePlayer}
	for _, closed := range []string{archived, spAid} {
		held := heldSheet(spCure, closed)
		if err := judgePrepared(content, m, "id", held, heldSheet(spBless, closed), buildOf(held)); err != nil {
			t.Errorf("%s held: %v", closed, err)
		}
		without := heldSheet(spCure)
		if err := judgePrepared(content, m, "id", without, heldSheet(spCure, closed), buildOf(without)); err == nil {
			t.Errorf("%s newly picked was taken", closed)
		}
	}
}

func TestAPreparedRequestIsBounded(t *testing.T) {
	t.Parallel()
	read := func(keys []string) error {
		_, err := readPreparedRequest(&charactersv1.SetPreparedSpellsRequest{
			CharacterId: "0190b3f0-0000-7000-8000-000000000001", Revision: 1, PreparedSpellKeys: keys,
		})
		return err
	}
	many := make([]string, rules.MaxPreparedSpells+1)
	for i := range many {
		many[i] = "spell:s" + strconv.Itoa(i)
	}
	longest := "spell:" + strings.Repeat("a", maxSpellKeyLength-len("spell:"))
	if err := read(append([]string{longest}, many[:rules.MaxPreparedSpells-1]...)); err != nil {
		t.Errorf("%d keys, one of %d characters: %v", rules.MaxPreparedSpells, len(longest), err)
	}
	if read(many) == nil {
		t.Errorf("%d keys were taken", len(many))
	}
	if read([]string{longest + "a"}) == nil {
		t.Errorf("a key of %d characters was taken", len(longest)+1)
	}
}

// One spell can hold two warnings of one code (off the class list, not in the grimoire): each has its own identity,
// which does not change with the spell's place in the list.
func TestTwoWarningsOfOneCodeOnOneSpellHaveTheirOwnKeys(t *testing.T) {
	t.Parallel()
	issue := func(place, message string) rules.Issue {
		return rules.Issue{Code: "spell_not_on_list", Field: "full." + preparedField + place, Message: message}
	}
	first := heldSheet(spMissile, spBless)
	offList := preparedIssueKey(first, issue("[0]", "off the list"))
	if inBook := preparedIssueKey(first, issue("[0]", "not in the grimoire")); inBook == offList {
		t.Errorf("both warnings have the key %q", offList)
	}
	if moved := preparedIssueKey(heldSheet(spBless, spMissile), issue("[1]", "off the list")); moved != offList {
		t.Errorf("the key of a warning whose spell moved = %q, want %q", moved, offList)
	}
}
