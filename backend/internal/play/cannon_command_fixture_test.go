package play

import (
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// The command of a creature with its owner's bonus action (#874): the helpers the command tests share.

const (
	cannonShot       = "Disparo"
	cannonText       = "Clarão"
	cannonTextBody   = "O canhão acende uma luz."
	cmdProne         = "condition:prone"
	cmdIncapacitated = "condition:incapacitated"

	blockedBonus    = playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_BONUS_ACTION_USED
	blockedOwner    = playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_COMMAND_OWNER_CANNOT_ACT
	blockedRange    = playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_COMMAND_OUT_OF_RANGE
	blockedCannot   = playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_CANNOT_ACT
	blockedNotTurn  = playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_NOT_YOUR_TURN
	blockedAction   = playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_ACTION_USED
	codeNone        = rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_UNSPECIFIED
	codeBonus       = rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_BONUS_ACTION_USED
	codeOwner       = rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_COMMAND_OWNER_CANNOT_ACT
	codeRange       = rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_COMMAND_OUT_OF_RANGE
	codeCannot      = rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_INCAPACITATED
	codeDone        = rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_COMMAND_DONE
	codeNotTurn     = rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_NOT_YOUR_TURN
	ruleBonusUsed   = playv1.MasterRule_MASTER_RULE_BONUS_ACTION_USED
	ruleCommandFar  = playv1.MasterRule_MASTER_RULE_COMMAND_RANGE
	cannonStartCol  = 11 // next to its owner, at (10,3)
	cannonStartLine = 3
)

// command is a fight with the cannon summoned before it and placed next to its owner, whose turn it is.
type ordered struct {
	*cannoneers
	e *playv1.Encounter
}

func newOrdered(t *testing.T, theatre bool) *ordered {
	t.Helper()
	f := newCannoneers(t)
	f.summonBefore(t)
	c := &ordered{cannoneers: f, e: f.start(t, f.cannonPlan(theatre))}
	if !theatre {
		f.putCannon(t, cannonStartCol, cannonStartLine)
	}
	return c
}

// textKey is the key of the cannon's action of text, as the option of that name carries it.
func (f *cannoneers) textKey(t *testing.T) string {
	t.Helper()
	a := textOption(f.mustOptions(t, f.master, f.get(t, f.master), "Canhão").GetOptions())
	if a.GetAction().GetNamePt() != cannonText {
		t.Fatalf("the cannon has no action of text %q: %v", cannonText, a)
	}
	return a.GetAction().GetKey()
}

// shotKey is the key of the cannon's ranged attack, as its master's options list it.
func (f *cannoneers) shotKey(t *testing.T) string {
	t.Helper()
	for _, a := range f.mustOptions(t, f.master, f.get(t, f.master), "Canhão").GetOptions().GetAttacks() {
		if a.GetAttack().GetNamePt() == cannonShot {
			return a.GetAttack().GetKey()
		}
	}
	t.Fatalf("the cannon has no attack %q", cannonShot)
	return ""
}

// stored is the rows the command writes: the owner's bonus action, and what the cannon was told and did.
type stored struct {
	OwnerBonus, Commanded, Acted bool
	MovedDft                     int32
}

func (f *cannoneers) storedOf(t *testing.T, cannonID string) stored {
	t.Helper()
	var s stored
	if err := f.h.pool.QueryRow(t.Context(), `SELECT bonus_action_used FROM combatants WHERE id = $1`, f.id(t, cannonOwner)).Scan(&s.OwnerBonus); err != nil {
		t.Fatalf("read the owner: %v", err)
	}
	if err := f.h.pool.QueryRow(t.Context(), `SELECT commanded, action_used, movement_used_dft FROM combatants WHERE id = $1`, cannonID).Scan(&s.Commanded, &s.Acted, &s.MovedDft); err != nil {
		t.Fatalf("read the cannon: %v", err)
	}
	return s
}

func (f *cannoneers) stored(t *testing.T) stored {
	t.Helper()
	return f.storedOf(t, f.cannonOf(t, f.master).GetId())
}

// wantCommand fails unless the stored owner's bonus action and the cannon's commanded are these.
func (f *cannoneers) wantCommand(t *testing.T, when string, bonus, commanded bool) {
	t.Helper()
	if got := f.stored(t); got.OwnerBonus != bonus || got.Commanded != commanded {
		t.Errorf("%s: owner's bonus action used %v, commanded %v; want %v, %v", when, got.OwnerBonus, got.Commanded, bonus, commanded)
	}
}

// useOwnersBonus spends the owner's bonus action on something else.
func (f *cannoneers) useOwnersBonus(t *testing.T) {
	t.Helper()
	f.execSQL(t, `UPDATE combatants SET bonus_action_used = true WHERE id = $1`, f.id(t, cannonOwner))
}

// walk is MoveCombatant of the cannon by u.
func (f *cannoneers) walk(t *testing.T, u *user, col, row int32) error {
	t.Helper()
	c := &cave{armed: f.armed}
	_, err := c.move(t, u, "Canhão", col, row)
	return err
}

// feet is SpendMovement of the cannon by u.
func (f *cannoneers) feet(t *testing.T, u *user, ft int32) error {
	t.Helper()
	_, err := f.spend(t, u, f.get(t, f.master), "Canhão", ft)
	return err
}

func (f *cannoneers) standCannon(t *testing.T, u *user) error {
	t.Helper()
	_, err := f.standUp(t, u, f.get(t, f.master), "Canhão")
	return err
}

// shoot attacks the goblin with the cannon, the app rolling a 15.
func (f *cannoneers) shoot(t *testing.T, u *user, key string, edit ...func(*playv1.RollAttackRequest)) (*playv1.RollAttackResponse, error) {
	t.Helper()
	f.h.roller.queue(15)
	return f.attack(t, u, f.get(t, f.master), "Canhão", key, "Goblin", func(r *playv1.RollAttackRequest) {
		r.Roll = &playv1.RollAttackRequest_RollInApp{RollInApp: true}
		for _, e := range edit {
			e(r)
		}
	})
}

// useText is "Usar": UseCreatureAction of the cannon's action of text alone, by u.
func (f *cannoneers) useText(t *testing.T, u *user, edit ...func(*playv1.UseCreatureActionRequest)) (*playv1.UseCreatureActionResponse, error) {
	t.Helper()
	return f.useAction(t, u, f.get(t, f.master), "Canhão", f.textKey(t), nil, edit...)
}

// moveOptionsErr is the error GetMoveOptions of the cannon answers u with.
func (f *cannoneers) moveOptionsErr(t *testing.T, u *user) error {
	t.Helper()
	c := &cave{armed: f.armed}
	_, err := c.options(t, u, "Canhão")
	return err
}

// optionCodes are the reasons of the cannon's attack and its action of text in the turn options u reads; codeNone when
// the option is enabled. The action of text may be listed among the standard or the feature actions.
func (f *cannoneers) optionCodes(t *testing.T, u *user) (shot, text rulesv1.DisabledReasonCode) {
	t.Helper()
	opts := f.mustOptions(t, u, f.get(t, f.master), "Canhão").GetOptions()
	found := false
	for _, a := range opts.GetAttacks() {
		if a.GetAttack().GetNamePt() == cannonShot {
			shot, found = a.GetReason().GetCode(), true
			if a.GetEnabled() != (shot == codeNone) {
				t.Errorf("the attack is enabled %v with the reason %v", a.GetEnabled(), shot)
			}
		}
	}
	if !found {
		t.Errorf("no attack %q in the options", cannonShot)
	}
	a := textOption(opts)
	if a == nil {
		t.Errorf("no action of text %q in the options", cannonText)
		return shot, codeNone
	}
	return shot, a.GetReason().GetCode()
}

func textOption(o *rulesv1.TurnOptions) *rulesv1.ActionOption {
	for _, list := range [][]*rulesv1.ActionOption{o.GetStandardActions(), o.GetFeatureActions()} {
		for _, a := range list {
			if a.GetTextPt() != "" {
				return a
			}
		}
	}
	return nil
}

// wantRefused fails unless the call was refused for what it asks, not for how it is written.
func wantRefused(t *testing.T, call string, err error) {
	t.Helper()
	switch connect.CodeOf(err) {
	case connect.CodeFailedPrecondition, connect.CodePermissionDenied:
	default:
		t.Errorf("%s error = %v, want a refusal", call, err)
	}
}
