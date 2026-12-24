package play

import (
	"os"
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// Magic Weapon does not take a weapon an artificer's infusion already made magical. The artificer
// and its infusions come from the invented class of the characters module's test pack.

const (
	artificerClass = "class:engenhista-de-ligas@mesa"
	artificerPick  = "feature:class-engenhista-de-li-6d59b9--"
	bladeInfusion  = artificerPick + "gume-vivo@mesa"
)

// infusedToren is Toren as a level 6 artificer with a mace and a dagger.
func infusedToren(t *testing.T, a *armed) *charactersv1.Character {
	t.Helper()
	pack, err := os.ReadFile("../characters/testdata/pack_engenhista.json")
	if err != nil {
		t.Fatalf("read the pack: %v", err)
	}
	if _, err := a.master.table.ImportTableContent(t.Context(), connect.NewRequest(&rulesv1.ImportTableContentRequest{
		CampaignId: a.campaignID, PackJson: pack, Mode: rulesv1.TableImportMode_TABLE_IMPORT_MODE_APPLY, IdempotencyKey: newKey(),
	})); err != nil {
		t.Fatalf("ImportTableContent() error = %v", err)
	}
	return a.caio.armedSheet(t, a.campaignID, "Toren", charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, []string{maceKey, "equipment:dagger"}, func(f *charactersv1.FullSheet) {
		f.Classes = []*charactersv1.ClassLevel{classLevel(artificerClass, 6, "")}
		f.Background = &charactersv1.FullSheet_BackgroundKey{BackgroundKey: "background:acolyte"}
		f.Languages = []string{"Anão", "Élfico", "Gnômico"}
		f.FeatureChoiceKeys = []string{
			bladeInfusion, artificerPick + "couraca-de-petalas@mesa", artificerPick + "manto-de-cinza@mesa",
			artificerPick + "fundo-falso@mesa", artificerPick + "selo-de-casa@mesa",
		}
		f.SkillProficiencyKeys = []string{"skill:arcana", "skill:history"}
	})
}

func TestMagicWeaponRefusesAnInfusedWeapon(t *testing.T) {
	t.Parallel()
	a := newArmedWith(t, func(a *armed) {
		a.toren = infusedToren(t, a)
		weaponCasters(t, a)
	})
	if _, err := a.h.pool.Exec(t.Context(), `
		INSERT INTO character_infusions (campaign_id, artificer_character_id, holder_character_id, infusion_key, item_kind, item_key, since)
		VALUES ($1, $2, $2, $3, 'gear', $4, now())`, a.campaignID, a.toren.GetId(), bladeInfusion, maceKey); err != nil {
		t.Fatalf("keep an infusion on the mace: %v", err)
	}
	res, err := a.master.characters.GetCharacter(t.Context(), connect.NewRequest(&charactersv1.GetCharacterRequest{CampaignId: a.campaignID, CharacterId: a.toren.GetId()}))
	if err != nil {
		t.Fatalf("GetCharacter() error = %v", err)
	}
	if got := sheetLine(t, res.Msg.GetCharacter(), maceKey).GetMagicBonus(); got != 1 {
		t.Fatalf("fixture: the infused mace has a bonus of %d, want 1", got)
	}
	e := a.castersFight(t, 1)
	a.wantRefusedInCombat(t, e, a.ana, "Pensantus", maceKey)
}
