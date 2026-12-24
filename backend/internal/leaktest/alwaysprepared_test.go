package leaktest

import (
	"bytes"
	"slices"
	"testing"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	"github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1/charactersv1connect"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1/playv1connect"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// The mark of an always-prepared spell, the subclass it names, the number of counted prepared spells (#1705) and the
// lines of the sheet's magic items (#1017) are the derived sheet's: the owner's and the master's. Another player, a
// pending member and the table screen read none of them. The owner and the master are the positive controls.
func TestAPlayersAlwaysPreparedMarkAndItemLinesAreTheOwnersAndTheMastersAlone(t *testing.T) {
	w := newWorld(t)
	ctx := t.Context()
	m := w.master
	sheet := w.fullSheet("class:cleric", "race:human", 3)
	sheet.GetFull().Classes[0].Subclass = &charactersv1.ClassLevel_SubclassKey{SubclassKey: "subclass:life"}
	sheet.GetFull().PreparedSpellKeys = []string{"spell:aid", "spell:bless"}
	sheet.GetFull().MagicItems = []*charactersv1.SheetMagicItem{{Key: "item:ring-of-protection"}}
	toren := must(m.characters.UpdateCharacter(ctx, rq(&charactersv1.UpdateCharacterRequest{
		CampaignId: w.campaign, CharacterId: w.toren.GetId(), Revision: w.toren.GetRevision(), Name: w.toren.GetName(), Sheet: sheet,
	}))).GetCharacter()
	must(m.characters.SetAttunement(ctx, rq(&charactersv1.SetAttunementRequest{
		CampaignId: w.campaign, CharacterId: toren.GetId(), EntryId: "m1", Attuned: true,
	})))
	// Field names, not values: the subclass's and the item's names are public in the catalogs.
	needles := []string{`"alwaysPrepared":true`, `"alwaysPreparedSourcePt"`, `"preparedSpellsCounted"`, `"itemModifiers"`}
	for _, n := range needles {
		w.secrets.add(&canary{needle: n, kind: "sheet-spells-and-items", readers: names([]*person{w.caio})})
	}

	for _, p := range []*person{w.caio, m} {
		checkSpellsAndLines(t, w, p, toren.GetId())
	}
	for _, p := range []*person{w.ana, w.pending} {
		checkNothingOfTheSheet(t, w, p, toren.GetId())
	}
	checkTableScreen(t, w, newAnswers())
}

// checkSpellsAndLines is the positive control: p reads the marks, the count and the item's line, and each canary's
// needle is in the bytes of that answer.
func checkSpellsAndLines(t *testing.T, w *world, p *person, id string) {
	t.Helper()
	raw := p.call(charactersv1connect.CharacterServiceGetCharacterProcedure, &charactersv1.GetCharacterRequest{CampaignId: w.campaign, CharacterId: id})
	for _, c := range w.secrets.list {
		if c.kind == "sheet-spells-and-items" && !bytes.Contains(raw.body, []byte(c.needle)) {
			t.Errorf("%s: the sheet's answer does not hold %s, so the canary proves nothing", p.name, c)
		}
	}
	res := must(p.characters.GetCharacter(t.Context(), rq(&charactersv1.GetCharacterRequest{CampaignId: w.campaign, CharacterId: id})))
	d := res.GetCharacter().GetDerived()
	marked := 0
	for _, s := range d.GetSpells() {
		if s.GetAlwaysPrepared() && s.GetAlwaysPreparedSourcePt() == "Domínio da Vida" {
			marked++
		}
	}
	if marked != 4 || d.GetPreparedSpellsCounted() != 1 {
		t.Errorf("%s reads %d marked spells and %d counted, want 4 and 1", p.name, marked, d.GetPreparedSpellsCounted())
	}
	lines := d.GetItemModifiers()
	for _, target := range []string{"ac", "save.all"} {
		if !slices.ContainsFunc(lines, func(l *rulesv1.ItemModifier) bool {
			return l.GetTarget() == target && l.GetValue() == 1 && l.GetCounts() && l.GetSourceNamePt() == "Anel de proteção"
		}) {
			t.Errorf("%s reads the item lines %v, want the ring's +1 on %s", p.name, lines, target)
		}
	}
}

// checkNothingOfTheSheet looks for the canaries in what p gets from the encounter and the combat log (w.reads), the
// sheet's two reads and the live session.
func checkNothingOfTheSheet(t *testing.T, w *world, p *person, id string) {
	t.Helper()
	replies := append(w.reads(p),
		p.call(charactersv1connect.CharacterServiceGetCharacterProcedure, &charactersv1.GetCharacterRequest{CampaignId: w.campaign, CharacterId: id}),
		p.call(charactersv1connect.CharacterServiceListCharactersProcedure, &charactersv1.ListCharactersRequest{CampaignId: w.campaign}),
		p.call(playv1connect.PlayServiceGetLiveSessionProcedure, &playv1.GetLiveSessionRequest{CampaignId: w.campaign}))
	for _, r := range replies {
		for _, f := range w.inspect(p, r, nil) {
			t.Errorf("%s: %s\n\tanswer: %s", p.name, f, shorten(r.body))
		}
	}
}
