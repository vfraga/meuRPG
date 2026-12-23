package characters

import (
	"slices"
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// An option the table switched off or retired is not in a player's invocation swap.
func TestTheInvocationSwapOfAPlayerLeavesOutWhatTheTableClosed(t *testing.T) {
	t.Parallel()
	tb := newLevelUpTable(t, 0)
	m := tb.master
	add := func(name string) string {
		return m.addEntry(t, tb.campaign, &rulesv1.TableOption{NamePt: name, Set: "invocation", DescPt: []string{"Texto."}}).GetKey()
	}
	open, off, retired := add("Aberta"), add("Desligada"), add("Aposentada")
	m.setOff(t, tb.campaign, true, off)
	if _, err := m.table.ArchiveTableEntry(t.Context(), connect.NewRequest(&rulesv1.ArchiveTableEntryRequest{CampaignId: tb.campaign, Key: retired})); err != nil {
		t.Fatalf("ArchiveTableEntry() error = %v", err)
	}
	const devils = testInvocation + "devils-sight"
	sheet := warlockSheet(5, "feature:pact-of-the-chain", devils, testInvocation+"beast-speech", testInvocation+"agonizing-blast")
	sheet.GetFull().Classes[0].Subclass = &charactersv1.ClassLevel_SubclassKey{SubclassKey: "subclass:fiend"}
	sheet.GetFull().ExperiencePoints = 14000
	c := tb.other.create(t, tb.campaign, charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, "Vexa", sheet)
	tb.h.lockSheets(tb.campaign)
	c = tb.other.get(t, tb.campaign, c.GetId())

	o, err := tb.options(tb.other, c)
	if err != nil {
		t.Fatalf("GetLevelUpOptions() error = %v", err)
	}
	swap := invocationSwapOf(t, o)
	var picks, pool []string
	for _, k := range swap.GetPicks() {
		picks = append(picks, k.GetKey())
	}
	for _, k := range swap.GetPool() {
		pool = append(pool, k.GetKey())
	}
	if !slices.Contains(picks, devils) || !slices.Contains(pool, testInvocation+"mire-the-mind") || !slices.Contains(pool, open) {
		t.Errorf("picks %v, pool %v; want Devil's Sight to give up, Mire the Mind and the table's to take", picks, pool)
	}
	if slices.Contains(pool, off) || slices.Contains(pool, retired) {
		t.Errorf("the pool %v holds what the table closed", pool)
	}
}
