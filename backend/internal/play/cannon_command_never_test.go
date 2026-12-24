package play

import (
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
)

// What the commanded creature never has: no standard action, readied action, grapple, shove, Help or Haste's extra action.

func TestCannonCommandedListsNoneOfWhatItNeverHas(t *testing.T) {
	t.Parallel()
	c := newOrdered(t, false)
	c.putCannon(t, 5, 3) // next to the goblin, so a contest has someone in reach
	c.mustAddEffect(t, c.e, "spell:haste", []string{"Canhão"}, c.rounds(t, 3, cannonOwner))
	for who, u := range map[string]*user{"owner": c.ana, "master": c.master} {
		res := c.mustOptions(t, u, c.get(t, c.master), "Canhão")
		for _, a := range res.GetOptions().GetStandardActions() {
			if a.GetTextPt() == "" {
				t.Errorf("%s: standard action %v listed", who, a.GetAction().GetKey())
			}
		}
		if res.GetExtraAction() != nil {
			t.Errorf("%s: extra_action = %v, want none", who, res.GetExtraAction())
		}
		if len(res.GetContestAttackOptions()) != 0 {
			t.Errorf("%s: contest_attack_options = %v, want none", who, res.GetContestAttackOptions())
		}
	}
}

type neverCall func(t *testing.T, c *ordered, arena *cx) error

// neverCalls are the calls of what the creature does not have.
func neverCalls() map[string]neverCall {
	calls := map[string]neverCall{
		"Ready": func(t *testing.T, c *ordered, _ *cx) error {
			t.Helper()
			_, err := c.ready(t, c.ana, &playv1.ReadyActionRequest{
				CampaignId: c.campaignID, EncounterId: c.e.GetId(), CombatantId: c.id(t, "Canhão"), IdempotencyKey: newKey(),
				TriggerText: readyTrigger, Kind: playv1.ReadiedKind_READIED_KIND_ATTACK, ActionKey: c.shotKey(t), TargetCombatantId: c.id(t, "Goblin"),
			})
			return err
		},
		"Grapple": func(t *testing.T, c *ordered, arena *cx) error {
			t.Helper()
			_, err := arena.grapple(t, c.ana, "Canhão", "Goblin", 10)
			return err
		},
		"Shove": func(t *testing.T, c *ordered, arena *cx) error {
			t.Helper()
			_, err := arena.startContest(t, c.ana, func(r *playv1.StartContestRequest) {
				r.InitiatorId, r.TargetId, r.Purpose = c.id(t, "Canhão"), c.id(t, "Goblin"), playv1.ContestPurpose_CONTEST_PURPOSE_SHOVE
			})
			return err
		},
		"Help": func(t *testing.T, c *ordered, arena *cx) error {
			t.Helper()
			_, err := arena.helpCheck(t, c.ana, "Canhão", cannonOwner, "skill:perception")
			return err
		},
		"Hide": func(t *testing.T, c *ordered, _ *cx) error {
			t.Helper()
			_, err := c.action(t, c.ana, c.e, "Canhão", actionHide)
			return err
		},
		"Haste": func(t *testing.T, c *ordered, _ *cx) error {
			t.Helper()
			_, err := c.ana.combat.TakeAction(t.Context(), connect.NewRequest(&playv1.TakeActionRequest{
				CampaignId: c.campaignID, EncounterId: c.e.GetId(), CombatantId: c.id(t, "Canhão"), ActionKey: actionDash,
				IdempotencyKey: newKey(), UseExtraAction: true,
			}))
			return err
		},
		"Mount": func(t *testing.T, c *ordered, _ *cx) error {
			t.Helper()
			_, err := c.ana.combat.MountCombatant(t.Context(), connect.NewRequest(&playv1.MountCombatantRequest{
				CampaignId: c.campaignID, EncounterId: c.e.GetId(), RiderId: c.id(t, "Canhão"), MountId: c.id(t, "Toren"), IdempotencyKey: newKey(),
			}))
			return err
		},
		"Dismount": func(t *testing.T, c *ordered, _ *cx) error {
			t.Helper()
			_, err := c.ana.combat.DismountCombatant(t.Context(), connect.NewRequest(&playv1.DismountCombatantRequest{
				CampaignId: c.campaignID, EncounterId: c.e.GetId(), RiderId: c.id(t, "Canhão"), Col: cannonStartCol, Row: cannonStartLine, IdempotencyKey: newKey(),
			}))
			return err
		},
	}
	for _, key := range []string{actionDash, actionDodge, actionDisengage} {
		calls[key] = func(t *testing.T, c *ordered, _ *cx) error {
			t.Helper()
			_, err := c.action(t, c.ana, c.e, "Canhão", key)
			return err
		}
	}
	return calls
}

// A fresh fight for each call, so that none hides behind what an earlier one spent.
func TestCannonCommandedIsRefusedWhatItNeverHas(t *testing.T) {
	t.Parallel()
	for name, call := range neverCalls() {
		t.Run(name, func(t *testing.T) {
			t.Helper()
			t.Parallel()
			c := newOrdered(t, false)
			c.putCannon(t, 5, 3)
			c.mustAddEffect(t, c.e, "spell:haste", []string{"Canhão"}, c.rounds(t, 3, cannonOwner))
			err := call(t, c, &cx{armed: c.armed, e: c.e})
			wantBlockedBy(t, name, err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_CREATURE_ACTION_UNAVAILABLE)
			if got := c.stored(t); got.OwnerBonus || got.Commanded || got.Acted || got.MovedDft != 0 {
				t.Errorf("after %s: stored = %+v, want nothing spent", name, got)
			}
		})
	}
}

// It still answers a contest and a saving throw.
func TestCannonCommandedAnswersAContestAndASave(t *testing.T) {
	t.Parallel()
	c := newOrdered(t, false)
	c.putCannon(t, 5, 3)
	c.turnOf(t, "Goblin")
	arena := &cx{armed: c.armed, e: c.get(t, c.master)}
	res, err := arena.grapple(t, c.master, "Goblin", "Canhão", 10)
	if err != nil {
		t.Fatalf("the goblin grapples the cannon: %v", err)
	}
	arena.mustRespond(t, c.ana, res.GetContest().GetId(), playv1.ContestSkill_CONTEST_SKILL_ATHLETICS, 12)

	c.turnOf(t, "Sálvia")
	area := &cave{armed: c.armed}
	got := area.mustCastArea(t, c.bia, "Sálvia", greaseKey, slotOfLevel(1), at(5, 3), nil)
	id := c.cannonOf(t, c.master).GetId()
	for _, tg := range got.GetCast().GetTargets() {
		if tg.GetCombatantId() == id && tg.GetSave() != nil {
			return
		}
	}
	t.Errorf("the cannon rolled no saving throw: %v", got.GetCast().GetTargets())
}
