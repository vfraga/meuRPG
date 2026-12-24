package command

import (
	"testing"

	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
)

func turnOf(actionUsed bool, made int) combat.TurnState {
	return combat.TurnState{ActionUsed: actionUsed, AttacksMade: made}
}

func TestFamiliar(t *testing.T) {
	t.Parallel()
	const (
		yes      = rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_UNSPECIFIED
		spent    = rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_REACTION_USED
		offTurn  = rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_FAMILIAR_NOT_OWNER_TURN
		noAttack = rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_FAMILIAR_NO_ATTACK_LEFT
	)
	ready := func(per int, turn combat.TurnState) Warlock {
		return Warlock{OnTurn: true, Able: true, PerAction: per, Turn: turn}
	}
	cantrip := ready(2, turnOf(true, 1))
	cantrip.Cantrip = true
	unable := ready(1, turnOf(false, 0))
	unable.Able = false
	cases := []struct {
		name     string
		reaction bool
		taken    bool // an effect takes the familiar's reactions away
		w        Warlock
		want     rulesv1.DisabledReasonCode
	}{
		{"action free", false, false, ready(1, turnOf(false, 0)), yes},
		{"an attack of two left", false, false, ready(2, turnOf(true, 1)), yes},
		{"the familiar's reaction is used", true, false, ready(1, turnOf(false, 0)), spent},
		{"an effect takes its reactions away", false, true, ready(1, turnOf(false, 0)), spent},
		{"not in the combat", false, false, Warlock{}, offTurn},
		{"off turn", false, false, Warlock{Able: true, PerAction: 1}, offTurn},
		{"unable to act", false, false, unable, noAttack},
		{"the one attack made", false, false, ready(1, turnOf(true, 1)), noAttack},
		{"both attacks made", false, false, ready(2, turnOf(true, 2)), noAttack},
		{"the action went to something else", false, false, ready(2, turnOf(true, 0)), noAttack},
		{"the action went to a cantrip with beams", false, false, cantrip, noAttack},
	}
	for _, c := range cases {
		if got := Familiar(c.reaction, c.taken, c.w); got != c.want {
			t.Errorf("%s: Familiar() = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestRefusal(t *testing.T) {
	t.Parallel()
	for code, want := range map[rulesv1.DisabledReasonCode]bool{
		rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_REACTION_USED:           true,
		rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_FAMILIAR_NOT_OWNER_TURN: true,
		rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_FAMILIAR_NO_ATTACK_LEFT: true,
		rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_COMBATANT_DOWN:          false,
		rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_UNSPECIFIED:             false,
	} {
		if reason, _, ok := Refusal(code); ok != want || ok != (reason != 0) {
			t.Errorf("Refusal(%v) = %v, %v, want %v", code, reason, ok, want)
		}
	}
}

func TestOffer(t *testing.T) {
	t.Parallel()
	opts := &rulesv1.TurnOptions{Attacks: []*rulesv1.AttackOption{{}}}
	Offer(opts, rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_REACTION_USED)
	if a := opts.Attacks[0]; a.GetEnabled() || a.GetReason().GetCode() != rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_REACTION_USED {
		t.Errorf("refused attack = %v", a)
	}
	Offer(opts, rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_UNSPECIFIED)
	if a := opts.Attacks[0]; !a.GetEnabled() || a.GetReason() != nil {
		t.Errorf("allowed attack = %v", a)
	}
}
