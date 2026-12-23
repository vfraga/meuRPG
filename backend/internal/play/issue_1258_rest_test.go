package play

import (
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// #1258 on the routes past the listed targets. These tests need the database (MEURPG_TEST_DATABASE_URL).

func TestIssue1258_TheMastersAreaPreviewPastTheRangeIsNotRefused(t *testing.T) {
	t.Parallel()
	a, _ := rangeFight(t, 3)
	c := &cave{armed: a}
	pv, err := c.preview(t, a.master, npcMage, fireball, slotOfLevel(3), at(41, 5), nil) // 200 ft
	if err != nil {
		t.Fatalf("PreviewSpellArea() error = %v", err)
	}
	if o := pv.GetOrigin(); o.GetCol() != 41 || o.GetRow() != 5 {
		t.Errorf("origin = %v, want the point the master chose", o)
	}
}

// The rules of a teleport stay on the cast's line when a trap on the landing square writes a line of its own.
func TestIssue1258_ATeleportOntoATrapKeepsItsRulesOnTheCast(t *testing.T) {
	t.Parallel()
	r := newTrapRigOn(t, newMistyCave(t))
	r.trap(t, "Fosso Dourado", 5, 7, pit("1d6"))
	r.areaFight(t)
	call := func(confirmed ...playv1.MasterRule) error {
		_, err := r.castArea(t, r.master, "Pensantus", mistyStep, slotOfLevel(2), nil, nil,
			confirmingCast(func(c *playv1.CastSpellRequest) { c.Destination = at(5, 7) }, confirmed)) // 35 ft
		return err
	}
	wantMasterWarned(t, "Misty Step 35 ft", call(), brk(ruleSpellRange, 5, ""))
	r.h.roller.queue(4)
	if err := call(ruleSpellRange); err != nil {
		t.Fatalf("the confirmed cast error = %v", err)
	}
	if n := len(r.trapDamages(t)); n != 1 {
		t.Fatalf("the trap damages = %d, want the pit to have fired", n)
	}
	wantKept(t, "the master", r.loggedRules(t, r.master, r.get(t, r.master)), ruleSpellRange)
}

// A casting that takes time is asked about the range when it starts, not when it finishes, and keeps the rule.
func TestIssue1258_ALongCastIsAskedAtItsStartAlone(t *testing.T) {
	t.Parallel()
	a := newCastingParty(t)
	a.hurt(t, a.toren, 5)
	if _, err := a.master.play.SetCurrentMap(t.Context(), connect.NewRequest(&playv1.SetCurrentMapRequest{CampaignId: a.campaignID, MapId: a.mapID})); err != nil {
		t.Fatalf("SetCurrentMap() error = %v", err)
	}
	step := 10000 / gridColumns
	a.h.placeToken(a.mapID, a.bri.GetId(), 2*step+step/2, 5000)
	a.h.placeToken(a.mapID, a.toren.GetId(), 10*step+step/2, 5000) // 40 ft, past the 30 of Prayer of Healing
	var id string
	call := func(confirmed ...playv1.MasterRule) error {
		res, err := a.castOut(t, a.master, a.bri, prayerKey, slotOfLevel(2), false, []*charactersv1.Character{a.toren},
			func(r *playv1.CastSpellOutsideCombatRequest) { r.ConfirmedRules = confirmed })
		id = res.GetCast().GetId()
		return err
	}
	wantMasterWarned(t, "Prayer of Healing at 40 ft", call(), brk(ruleSpellRange, 10, a.toren.GetId()))
	if err := call(ruleSpellRange); err != nil {
		t.Fatalf("the confirmed cast error = %v", err)
	}
	wantKept(t, "the master, while casting", a.outsideRules(t, a.master), ruleSpellRange)
	if _, err := a.finish(t, a.master, id); err != nil {
		t.Fatalf("ConfirmCastTimePassed() error = %v", err)
	}
	wantKept(t, "the master", a.outsideRules(t, a.master), ruleSpellRange)
	wantKept(t, "the caster's player", a.outsideRules(t, a.bia), ruleSpellRange)
}
