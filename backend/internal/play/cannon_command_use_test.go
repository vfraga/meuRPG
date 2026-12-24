package play

import (
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// "Usar": an action of the entry that the app does not roll, one line in the log and nothing else.

// creatureLines are the lines of the creature's actions in the log as u reads it.
func (c *ordered) creatureLines(t *testing.T, u *user) []*playv1.CombatLogCreatureAction {
	t.Helper()
	var out []*playv1.CombatLogCreatureAction
	for _, r := range c.log(t, u, c.get(t, c.master)).GetRounds() {
		for _, en := range r.GetEntries() {
			if en.GetCreatureAction() != nil {
				out = append(out, en.GetCreatureAction())
			}
		}
	}
	return out
}

func TestCannonCommandUseWritesOneLineWithTheTextForItsOwner(t *testing.T) {
	t.Parallel()
	c := newOrdered(t, false)
	key := c.textKey(t)
	res, err := c.useText(t, c.ana)
	if err != nil {
		t.Fatalf("UseCreatureAction: %v", err)
	}
	if r := res.GetResult(); !r.GetReminder() || len(r.GetTargets()) != 0 || len(r.GetPendingDamages()) != 0 || res.GetArea() != nil {
		t.Errorf("result = %v, want a reminder with no target, save, damage or area", r)
	}
	for who, tc := range map[string]struct {
		u    *user
		text string
	}{"master": {c.master, cannonTextBody}, "owner": {c.ana, cannonTextBody}, "other player": {c.caio, ""}} {
		lines := c.creatureLines(t, tc.u)
		if len(lines) != 1 {
			t.Errorf("%s reads %d lines, want 1", who, len(lines))
			continue
		}
		if got := lines[0]; got.GetActionNamePt() != cannonText || got.GetText() != tc.text {
			t.Errorf("%s reads %q with the text %q, want %q with %q", who, got.GetActionNamePt(), got.GetText(), cannonText, tc.text)
		}
	}
	for who, u := range map[string]*user{"master": c.master, "owner": c.ana} {
		a := textOption(c.mustOptions(t, u, c.get(t, c.master), "Canhão").GetOptions())
		if a == nil || a.GetTextPt() != cannonTextBody || a.GetAction().GetKey() != key {
			t.Errorf("%s: option of the action = %v, want the key %s with its text", who, a, key)
		}
	}
}

// The line of a commanded creature's action of text says what it used, and is no reminder of a spent action.
func TestCannonCommandUseLineIsNoReminder(t *testing.T) {
	t.Parallel()
	c := newOrdered(t, false)
	if _, err := c.useText(t, c.ana); err != nil {
		t.Fatalf("UseCreatureAction: %v", err)
	}
	for who, u := range map[string]*user{"master": c.master, "owner": c.ana, "other player": c.caio} {
		if lines := c.creatureLines(t, u); len(lines) != 1 || lines[0].GetReminder() {
			t.Errorf("%s reads %v, want one line that is no reminder", who, lines)
		}
	}
}

// The same call again is the same action: the event is read back, one line, nothing spent twice.
func TestCannonCommandUseIsReadBackFromItsEvent(t *testing.T) {
	t.Parallel()
	c := newOrdered(t, false)
	req := &playv1.UseCreatureActionRequest{
		CampaignId: c.campaignID, EncounterId: c.e.GetId(), CombatantId: c.id(t, "Canhão"), ActionKey: c.textKey(t), IdempotencyKey: newKey(),
	}
	for range 2 {
		res, err := c.ana.combat.UseCreatureAction(t.Context(), connect.NewRequest(req))
		if err != nil {
			t.Fatalf("UseCreatureAction: %v", err)
		}
		if !res.Msg.GetResult().GetReminder() || res.Msg.GetResult().GetActionKey() != req.GetActionKey() {
			t.Errorf("result = %v", res.Msg.GetResult())
		}
	}
	if n := len(c.creatureLines(t, c.ana)); n != 1 {
		t.Errorf("lines = %d, want 1", n)
	}
}

// A player uses the action of text alone: no other action of the stat block, and no other player.
func TestCannonCommandUseIsOnlyTheTextActionOfItsOwner(t *testing.T) {
	t.Parallel()
	c := newOrdered(t, false)
	for _, key := range []string{c.cannonKey + "#multiattack", c.cannonKey + "#slam"} {
		_, err := c.useAction(t, c.ana, c.get(t, c.master), "Canhão", key, nil)
		wantRefused(t, "UseCreatureAction("+key+") by the owner", err)
	}
	_, err := c.useText(t, c.caio)
	wantCode(t, "UseCreatureAction by another player", err, connect.CodePermissionDenied)
	c.wantCommand(t, "after the refusals", false, false)
}
