package play

import (
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// Magic Weapon: the master's add names no weapon, so it takes no spell cast on one.

func TestMasterCannotAddMagicWeaponInACombat(t *testing.T) {
	t.Parallel()
	a := newEnchanters(t)
	e := a.castersFight(t, 1)
	a.enchant(t, e, 2, "Toren", battleaxe)
	w := newUndoWatch(t, a)
	before := w.picture(t)
	_, err := a.master.lasting.AddLastingEffect(t.Context(), connect.NewRequest(&playv1.AddLastingEffectRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), IdempotencyKey: newKey(), CatalogKey: magicWeaponKey, TargetIds: []string{a.id(t, "Toren")},
	}))
	wantCode(t, "AddLastingEffect(Magic Weapon)", err, connect.CodeInvalidArgument)
	if diff := difference(before, w.picture(t)); len(diff) != 0 {
		t.Errorf("the refused add changed %v", diff)
	}
}

func TestMasterCannotAddMagicWeaponOutsideACombat(t *testing.T) {
	t.Parallel()
	a := newEnchanters(t)
	a.mustCastOut(t, a.ana, a.pens, magicWeaponKey, slotOfLevel(2), false, []*charactersv1.Character{a.toren}, outsideOnWeapon(battleaxe))
	_, err := a.master.lasting.AddCharacterEffect(t.Context(), connect.NewRequest(&playv1.AddCharacterEffectRequest{
		CampaignId: a.campaignID, IdempotencyKey: newKey(), CatalogKey: magicWeaponKey, CharacterIds: []string{a.toren.GetId()},
	}))
	wantCode(t, "AddCharacterEffect(Magic Weapon)", err, connect.CodeInvalidArgument)
	if n := a.effectRows(t, a.toren.GetId(), magicWeaponKey); n != 1 {
		t.Errorf("Toren has %d rows of %s after the refused add, want the cast's one", n, magicWeaponKey)
	}
}
