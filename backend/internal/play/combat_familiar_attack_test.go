package play

import (
	"slices"
	"strings"
	"sync"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// The familiar of a warlock with the Pact of the Chain attacks only when its warlock, on the warlock's own turn, gives up one
// attack of the Attack action (SRD 5.1, "Pact of the Chain"): the call is RollAttack as a reaction, which spends the familiar's
// reaction and the warlock's attack. These tests need the database (MEURPG_TEST_DATABASE_URL).

const eldritchBlast = "spell:eldritch-blast"

// chainSetup is what changes between the tables: the warlock's classes and weapons, where she stands, and the mode.
type chainSetup struct {
	classes []*charactersv1.ClassLevel
	choices []string
	weapons []string
	warlock [2]int32
	theatre bool
	joint   bool // the warlock and the familiar share a turn
}

// loneWarlock has one attack in the Attack action, and stands next to the goblin.
func loneWarlock() chainSetup {
	return chainSetup{
		classes: []*charactersv1.ClassLevel{classLevel("class:warlock", 3, "")},
		weapons: []string{dagger, "equipment:handaxe"},
		warlock: [2]int32{4, 4},
	}
}

// twoAttackWarlock is a warlock with the two attacks of a fighter's Extra Attack.
func twoAttackWarlock() chainSetup {
	s := loneWarlock()
	s.classes = []*charactersv1.ClassLevel{classLevel("class:fighter", 5, ""), classLevel("class:warlock", 3, "")}
	s.choices = []string{"feature:fighter-fighting-style-defense"}
	return s
}

// chainTable is a fight where Brisa, a warlock with the Pact of the Chain, is on turn, and her imp Fagulha is next to the goblin.
type chainTable struct {
	*armed
	e   *playv1.Encounter
	key string // the imp's first attack
}

func newChainTable(t *testing.T, s chainSetup) *chainTable {
	t.Helper()
	a := newArmedWith(t, func(a *armed) {
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:fighter", "race:human", 2, abilities(16, 13, 14, 10, 8), []string{battleaxe}, nil)
		a.bri = a.bia.heroSheet(t, a.campaignID, "Brisa", &charactersv1.FullSheet{
			BaseScores: abilities(14, 14, 14, 10, 16), RaceKey: "race:human", Classes: s.classes, WeaponKeys: s.weapons,
			CantripKeys: []string{eldritchBlast}, FeatureChoiceKeys: append([]string{"feature:pact-of-the-chain"}, s.choices...),
		})
	})
	a.mustCastSummon(t, a.bia, a.bri, findFamiliar, nil, 0, []string{"monster:imp"}, "Fagulha")
	faces := map[string]int32{"Brisa": 20, "Toren": 12, "Fagulha": 2}
	if s.joint { // with Dexterity +2 and +3, both total 17
		faces["Brisa"], faces["Fagulha"] = 15, 14
	}
	p := plan{
		npcs:     []*playv1.Participant{{CharacterId: a.goblin.GetId()}},
		npcRolls: []int{3},
		players:  faces,
		reveal:   []string{"Goblin"},
		theatre:  s.theatre,
	}
	if !s.theatre {
		p.at = map[string][2]int32{"Toren": {3, 3}, "Goblin": {4, 3}, "Brisa": s.warlock, "Fagulha": {5, 3}}
	}
	c := &chainTable{armed: a, e: a.start(t, p)}
	if !s.joint { // the joint turn is the first one
		c.e = a.passTo(t, c.e, "Brisa")
	}
	c.key = a.mustOptions(t, a.bia, c.e, "Fagulha").GetOptions().GetAttacks()[0].GetAttack().GetKey()
	return c
}

// familiar is the imp's attack on the goblin, as u.
func (c *chainTable) familiar(t *testing.T, u *user, face int32) (*playv1.RollAttackResponse, error) {
	t.Helper()
	return c.attackAs(t, u, c.e, "Fagulha", c.key, "Goblin", d20(face), true)
}

func (c *chainTable) mustFamiliar(t *testing.T, face int32) *playv1.RollAttackResponse {
	t.Helper()
	res, err := c.familiar(t, c.bia, face)
	if err != nil {
		t.Fatalf("the familiar's attack error = %v", err)
	}
	return res
}

// warlockAttacks is Brisa's dagger on the goblin, a miss.
func (c *chainTable) warlockAttacks(t *testing.T) (*playv1.RollAttackResponse, error) {
	t.Helper()
	return c.attack(t, c.bia, c.e, "Brisa", dagger, "Goblin", d20(1))
}

// attackLines is how many attacks the combat log has.
func (c *chainTable) attackLines(t *testing.T) int {
	t.Helper()
	n := 0
	for _, r := range c.log(t, c.master, c.e).GetRounds() {
		for _, en := range r.GetEntries() {
			if en.GetKind() == playv1.CombatLogKind_COMBAT_LOG_KIND_ATTACK {
				n++
			}
		}
	}
	return n
}

// spent is what the warlock and the imp have spent.
type spent struct {
	action    bool
	attacks   int
	bonus     bool
	reaction  bool // the imp's
	logged    int
	impAction bool
}

func (c *chainTable) spentNow(t *testing.T) spent {
	t.Helper()
	e := c.get(t, c.master)
	brisa, imp := byLabel(t, e, "Brisa"), byLabel(t, e, "Fagulha")
	return spent{
		action: brisa.GetActionUsed(), attacks: c.attacksMade(t, "Brisa"), bonus: brisa.GetBonusActionUsed(),
		reaction: imp.GetReactionUsed(), logged: c.attackLines(t), impAction: imp.GetActionUsed(),
	}
}

// wantSpent fails unless the warlock and the imp have spent exactly this.
func (c *chainTable) wantSpent(t *testing.T, when string, want spent) {
	t.Helper()
	if got := c.spentNow(t); got != want {
		t.Errorf("%s: spent = %+v, want %+v", when, got, want)
	}
}

func TestPactFamiliarIsRefusedOffItsWarlocksTurn(t *testing.T) {
	t.Parallel()
	for _, on := range []string{"Toren", "Goblin"} {
		t.Run(on, func(t *testing.T) {
			t.Parallel()
			c := newChainTable(t, loneWarlock())
			c.e = c.passTo(t, c.e, on)
			_, err := c.familiar(t, c.bia, 15)
			wantBlockedBy(t, "the familiar's attack on another's turn", err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_FAMILIAR_NOT_OWNER_TURN)
			c.wantSpent(t, "after the refusal", spent{})
		})
	}
}

func TestPactFamiliarTakesTheWarlocksAttackAction(t *testing.T) {
	t.Parallel()
	c := newChainTable(t, loneWarlock())
	res := c.mustFamiliar(t, 15)
	if res.GetRoll().GetOutcome() != playv1.AttackOutcome_ATTACK_OUTCOME_HIT {
		t.Errorf("the familiar's attack = %v, want a hit", res.GetRoll())
	}
	after := spent{action: true, attacks: 1, reaction: true, logged: 1}
	c.wantSpent(t, "after the familiar's attack", after)

	_, err := c.familiar(t, c.bia, 15)
	wantBlockedBy(t, "a second attack of the familiar", err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_REACTION_USED)
	_, err = c.warlockAttacks(t)
	wantBlockedBy(t, "the warlock's attack after giving up her only one", err, blockedActionUsed)
	c.wantSpent(t, "after the refusals", after)
}

func TestPactFamiliarTakesOneOfTwoAttacks(t *testing.T) {
	t.Parallel()
	s := twoAttackWarlock()
	s.weapons = []string{dagger, battleaxe} // one light weapon alone: no second-weapon attack after her dagger
	c := newChainTable(t, s)
	c.mustFamiliar(t, 1)
	c.wantSpent(t, "after the familiar's attack", spent{action: true, attacks: 1, reaction: true, logged: 1})
	_, err := c.familiar(t, c.bia, 1)
	wantBlockedBy(t, "a second attack of the familiar", err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_REACTION_USED)
	if _, err := c.warlockAttacks(t); err != nil {
		t.Fatalf("the warlock's other attack error = %v", err)
	}
	after := spent{action: true, attacks: 2, reaction: true, logged: 2}
	c.wantSpent(t, "after the warlock's attack", after)
	_, err = c.warlockAttacks(t)
	wantCode(t, "a third attack", err, connect.CodeFailedPrecondition)
	c.wantSpent(t, "after the third", after)
}

func TestPactFamiliarTakesTheSecondOfTwoAttacksAndUndoGivesItBack(t *testing.T) {
	t.Parallel()
	c := newChainTable(t, twoAttackWarlock())
	if _, err := c.warlockAttacks(t); err != nil {
		t.Fatalf("the warlock's first attack error = %v", err)
	}
	c.mustFamiliar(t, 1)
	c.wantSpent(t, "after both", spent{action: true, attacks: 2, reaction: true, logged: 2})
	c.undoLast(t, c.e)
	c.wantSpent(t, "after the undo", spent{action: true, attacks: 1, logged: 1})
	if _, err := c.warlockAttacks(t); err != nil {
		t.Errorf("the attack given back to the warlock error = %v", err)
	}
}

func TestPactFamiliarIsRefusedOnceTheActionWentElsewhere(t *testing.T) {
	t.Parallel()
	cases := map[string]struct {
		use     func(t *testing.T, c *chainTable)
		attacks int
		logged  int
	}{
		"a cantrip": {attacks: 0, logged: 1, use: func(t *testing.T, c *chainTable) {
			t.Helper()
			if _, err := c.attack(t, c.bia, c.e, "Brisa", eldritchBlast, "Goblin", d20(1)); err != nil {
				t.Fatalf("Eldritch Blast error = %v", err)
			}
		}},
		"Dash": {use: func(t *testing.T, c *chainTable) {
			t.Helper()
			if _, err := c.action(t, c.bia, c.e, "Brisa", "standard:dash"); err != nil {
				t.Fatalf("Dash error = %v", err)
			}
		}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := loneWarlock()
			s.warlock = [2]int32{8, 8} // away from the goblin, so the cantrip rolls one die
			c := newChainTable(t, s)
			tc.use(t, c)
			_, err := c.familiar(t, c.bia, 15)
			wantBlockedBy(t, "the familiar's attack after "+name, err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_FAMILIAR_NO_ATTACK_LEFT)
			c.wantSpent(t, "after the refusal", spent{action: true, attacks: tc.attacks, logged: tc.logged})
		})
	}
}

// The goblin walks out of the reach of all three: Toren is offered an opportunity attack and the familiar is not.
func TestPactFamiliarHasNoOpportunityAttackOnAMap(t *testing.T) {
	t.Parallel()
	c := newChainTable(t, loneWarlock())
	c.e = c.passTo(t, c.e, "Goblin")
	if _, err := c.master.combat.MoveCombatant(t.Context(), connect.NewRequest(&playv1.MoveCombatantRequest{
		CampaignId: c.campaignID, EncounterId: c.e.GetId(), CombatantId: c.id(t, "Goblin"), IdempotencyKey: newKey(), Col: 4, Row: 0,
	})); err != nil {
		t.Fatalf("MoveCombatant(Goblin) error = %v", err)
	}
	reactors := c.offeredReactors(t)
	if !slices.Contains(reactors, "Toren") || slices.Contains(reactors, "Fagulha") {
		t.Errorf("offered reactors = %v, want Toren among them and not Fagulha", reactors)
	}
}

func TestPactFamiliarCannotBeOfferedAnOpportunityAttackWithoutAMap(t *testing.T) {
	t.Parallel()
	s := loneWarlock()
	s.theatre = true
	c := newChainTable(t, s)
	c.e = c.passTo(t, c.e, "Goblin")
	c.mustOffer(t, c.e, "Goblin", "Toren")
	_, err := c.offer(t, c.master, c.e, "Goblin", "Fagulha")
	wantCode(t, "OfferOpportunity to the familiar", err, connect.CodeFailedPrecondition)
	if got := c.offeredReactors(t); !slices.Equal(got, []string{"Toren"}) {
		t.Errorf("offered reactors = %v, want Toren alone", got)
	}
}

func (c *chainTable) offeredReactors(t *testing.T) []string {
	t.Helper()
	var out []string
	for _, o := range c.get(t, c.master).GetOpportunityOffers() {
		out = append(out, o.GetReactorLabel())
	}
	return out
}

func TestPactFamiliarCannotReadyAnAttack(t *testing.T) {
	t.Parallel()
	c := newChainTable(t, loneWarlock())
	c.e = c.passTo(t, c.e, "Fagulha")
	for who, u := range map[string]*user{"its player": c.bia, "the master": c.master} {
		_, err := c.ready(t, u, &playv1.ReadyActionRequest{
			CampaignId: c.campaignID, EncounterId: c.e.GetId(), CombatantId: c.id(t, "Fagulha"), IdempotencyKey: newKey(),
			TriggerText: readyTrigger, Kind: playv1.ReadiedKind_READIED_KIND_ATTACK, ActionKey: c.key, TargetCombatantId: c.id(t, "Goblin"),
		})
		wantCode(t, "a readied attack of the familiar, by "+who, err, connect.CodeFailedPrecondition)
	}
	if got := c.readiedStatus(t, "Fagulha"); got != "" {
		t.Errorf("the familiar's readied actions = %q, want none", got)
	}
	if byLabel(t, c.get(t, c.master), "Fagulha").GetActionUsed() {
		t.Error("a refused readied attack spent the familiar's action")
	}
}

func TestPactFamiliarHoldsTheMasterToTheRule(t *testing.T) {
	t.Parallel()
	c := newChainTable(t, loneWarlock())
	c.e = c.passTo(t, c.e, "Goblin")
	_, err := c.familiar(t, c.master, 15)
	wantBlockedBy(t, "the master off the warlock's turn", err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_FAMILIAR_NOT_OWNER_TURN)
	c.wantSpent(t, "after the refusal off turn", spent{})

	c.e = c.passTo(t, c.e, "Brisa")
	if _, err := c.action(t, c.bia, c.e, "Brisa", "standard:dash"); err != nil {
		t.Fatalf("Dash error = %v", err)
	}
	_, err = c.familiar(t, c.master, 15)
	wantBlockedBy(t, "the master after the warlock's Dash", err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_FAMILIAR_NO_ATTACK_LEFT)
	c.wantSpent(t, "after the refusal", spent{action: true})
}

func TestPactFamiliarAttackUndoGivesBothBack(t *testing.T) {
	t.Parallel()
	c := newChainTable(t, loneWarlock())
	c.mustFamiliar(t, 15)
	c.wantSpent(t, "after the familiar's attack", spent{action: true, attacks: 1, reaction: true, logged: 1})
	c.undoLast(t, c.e)
	c.wantSpent(t, "after the undo", spent{})
	if left := c.attacksLeft(t, c.e, "Brisa"); left != 1 {
		t.Errorf("the warlock's attacks left after the undo = %d, want 1", left)
	}
	c.mustFamiliar(t, 1)
	c.wantSpent(t, "after attacking again", spent{action: true, attacks: 1, reaction: true, logged: 1})
}

// Two light weapons would give a second attack with the bonus action after a weapon attack; the familiar's attack is none.
func TestPactFamiliarAttackOpensNoSecondWeaponAttack(t *testing.T) {
	t.Parallel()
	c := newChainTable(t, loneWarlock())
	c.mustFamiliar(t, 1)
	opts := c.mustOptions(t, c.bia, c.e, "Brisa")
	for _, key := range []string{dagger, "equipment:handaxe"} {
		if o := attackOption(opts, key); o == nil || o.GetEnabled() {
			t.Errorf("the option of %s = %v, want it listed and disabled", key, o)
		}
		_, err := c.attack(t, c.bia, c.e, "Brisa", key, "Goblin", d20(1))
		wantCode(t, "a weapon attack of the warlock, "+key, err, connect.CodeFailedPrecondition)
	}
	c.wantSpent(t, "after the refusals", spent{action: true, attacks: 1, reaction: true, logged: 1})
}

// The warlock's own light attack opens the second-weapon attack, alone or after the familiar's.
func TestPactFamiliarLeavesTheSecondWeaponAttackToTheWarlocksOwn(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		setup    chainSetup
		familiar bool
	}{"her one attack": {setup: loneWarlock()}, "her other attack, after the familiar's": {setup: twoAttackWarlock(), familiar: true}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := newChainTable(t, tc.setup)
			if tc.familiar {
				c.mustFamiliar(t, 1)
			}
			if _, err := c.warlockAttacks(t); err != nil {
				t.Fatalf("the warlock's attack error = %v", err)
			}
			if _, err := c.attack(t, c.bia, c.e, "Brisa", "equipment:handaxe", "Goblin", d20(1)); err != nil {
				t.Errorf("the second-weapon attack error = %v", err)
			}
			if !byLabel(t, c.get(t, c.master), "Brisa").GetBonusActionUsed() {
				t.Error("the second-weapon attack must spend the bonus action")
			}
		})
	}
}

// An effect that takes the familiar's reactions away takes its attack, the master's call included.
func TestPactFamiliarWithoutReactionsDoesNotAttack(t *testing.T) {
	t.Parallel()
	c := newChainTable(t, loneWarlock())
	c.execSQL(t, `UPDATE combatants SET effect_no_reaction = TRUE WHERE id = $1`, c.id(t, "Fagulha"))
	o := c.mustOptions(t, c.bia, c.e, "Fagulha").GetOptions().GetAttacks()[0]
	if o.GetEnabled() || o.GetReason().GetCode() != rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_REACTION_USED {
		t.Errorf("the familiar's attack = %v %v, want disabled, REACTION_USED", o.GetEnabled(), o.GetReason())
	}
	for who, u := range map[string]*user{"its player": c.bia, "the master": c.master} {
		_, err := c.familiar(t, u, 15)
		wantBlockedBy(t, "the familiar's attack, by "+who, err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_REACTION_USED)
	}
	c.wantSpent(t, "after the refusals", spent{})
}

// A paralyzed familiar's attack keeps the sentences of the effect, on its warlock's turn.
func TestPactFamiliarThatCannotActSaysWhy(t *testing.T) {
	t.Parallel()
	c := newChainTable(t, loneWarlock())
	if _, err := c.conditions(t, c.master, c.e, "Fagulha", []string{"condition:paralyzed"}, true, false); err != nil {
		t.Fatalf("SetCombatantConditions() error = %v", err)
	}
	for who, u := range map[string]*user{"its player": c.bia, "the master": c.master} {
		r := c.mustOptions(t, u, c.e, "Fagulha").GetOptions().GetAttacks()[0].GetReason()
		if r.GetCode() != rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_INCAPACITATED || r.GetTextPt() == "" || (r.GetTextMasterPt() != "") != (u == c.master) {
			t.Errorf("%s reads the reason %v, want INCAPACITATED with its sentences", who, r)
		}
	}
}

func TestPactFamiliarAttacksInATurnSharedWithItsWarlock(t *testing.T) {
	t.Parallel()
	s := loneWarlock()
	s.joint = true
	c := newChainTable(t, s)
	if got := group(c.e); !strings.Contains(got, "Brisa") || !strings.Contains(got, "Fagulha") {
		t.Fatalf("on turn = %q, want Brisa and Fagulha together", got)
	}
	c.mustFamiliar(t, 1)
	c.wantSpent(t, "after the familiar's attack", spent{action: true, attacks: 1, reaction: true, logged: 1})
}

func TestPactFamiliarIsRefusedOnceItsWarlocksPartEnded(t *testing.T) {
	t.Parallel()
	s := loneWarlock()
	s.joint = true
	c := newChainTable(t, s)
	c.e = c.mustEndPart(t, c.bia, c.e, "Brisa")
	_, err := c.familiar(t, c.bia, 15)
	wantBlockedBy(t, "the familiar's attack after the warlock's part", err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_FAMILIAR_NOT_OWNER_TURN)
	c.wantSpent(t, "after the refusal", spent{})
}

func TestPactFamiliarAttacksAgainAfterActionSurge(t *testing.T) {
	t.Parallel()
	c := newChainTable(t, twoAttackWarlock())
	for range 2 {
		if _, err := c.warlockAttacks(t); err != nil {
			t.Fatalf("the warlock's attack error = %v", err)
		}
	}
	_, err := c.familiar(t, c.bia, 15)
	wantBlockedBy(t, "the familiar's attack after the Attack action", err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_FAMILIAR_NO_ATTACK_LEFT)
	if _, err := c.feature(t, c.bia, c.e, "Brisa", actionSurgeKey, noTakeRoll); err != nil {
		t.Fatalf("Action Surge error = %v", err)
	}
	c.mustFamiliar(t, 1)
	if left := c.attacksLeft(t, c.e, "Brisa"); left != 1 {
		t.Errorf("the warlock's attacks left = %d, want 1", left)
	}
}

func TestPactFamiliarIsRefusedWhileItsWarlockCannotAct(t *testing.T) {
	t.Parallel()
	for name, stop := range map[string]func(t *testing.T, c *chainTable){
		"down": func(t *testing.T, c *chainTable) {
			t.Helper()
			c.correct(t, c.bri, func(r *playv1.AdjustCharacterVitalsRequest) { r.HitPointsCurrent = new(int32(0)) })
		},
		"incapacitated": func(t *testing.T, c *chainTable) {
			t.Helper()
			if _, err := c.conditions(t, c.master, c.e, "Brisa", []string{"condition:incapacitated"}, true, false); err != nil {
				t.Fatalf("SetCombatantConditions() error = %v", err)
			}
		},
		"surprised": func(t *testing.T, c *chainTable) {
			t.Helper()
			c.execSQL(t, `INSERT INTO combat_surprised (combatant_id, encounter_id, created_at) SELECT id, encounter_id, now() FROM combatants WHERE id = $1`, c.id(t, "Brisa"))
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := newChainTable(t, loneWarlock())
			stop(t, c)
			_, err := c.familiar(t, c.bia, 15)
			wantBlockedBy(t, "the familiar's attack with its warlock "+name, err, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_FAMILIAR_NO_ATTACK_LEFT)
			c.wantSpent(t, "after the refusal", spent{})
		})
	}
}

// familiarCall is the request of the imp's attack on the goblin with the key.
func (c *chainTable) familiarCall(t *testing.T, key string) *playv1.RollAttackRequest {
	t.Helper()
	req := &playv1.RollAttackRequest{
		CampaignId: c.campaignID, EncounterId: c.e.GetId(), AttackerId: c.id(t, "Fagulha"), AttackKey: c.key,
		TargetId: c.id(t, "Goblin"), IdempotencyKey: key, AsReaction: true,
	}
	d20(1)(req)
	return req
}

func TestPactFamiliarAttackRetriedIsOneAttack(t *testing.T) {
	t.Parallel()
	c := newChainTable(t, twoAttackWarlock())
	req := c.familiarCall(t, newKey())
	first, err := c.bia.combat.RollAttack(t.Context(), connect.NewRequest(req))
	if err != nil {
		t.Fatalf("RollAttack() error = %v", err)
	}
	again, err := c.bia.combat.RollAttack(t.Context(), connect.NewRequest(req))
	if err != nil {
		t.Fatalf("RollAttack() again error = %v", err)
	}
	if !proto.Equal(first.Msg.GetRoll(), again.Msg.GetRoll()) {
		t.Errorf("the retry = %v, want the first roll %v", again.Msg.GetRoll(), first.Msg.GetRoll())
	}
	c.wantSpent(t, "after the retry", spent{action: true, attacks: 1, reaction: true, logged: 1})
}

func TestPactFamiliarAttacksOnceOfTwoCallsAtOnce(t *testing.T) {
	t.Parallel()
	c := newChainTable(t, twoAttackWarlock())
	reqs := []*playv1.RollAttackRequest{c.familiarCall(t, newKey()), c.familiarCall(t, newKey())}
	errs := make([]error, len(reqs))
	var wg sync.WaitGroup
	for i, req := range reqs {
		wg.Go(func() { _, errs[i] = c.bia.combat.RollAttack(t.Context(), connect.NewRequest(req)) })
	}
	wg.Wait()
	refused := errs[0]
	if refused == nil {
		refused = errs[1]
	}
	if (errs[0] == nil) == (errs[1] == nil) {
		t.Fatalf("errors = %v, want one call accepted and one refused", errs)
	}
	wantBlockedBy(t, "the other call", refused, playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_REACTION_USED)
	c.wantSpent(t, "after both", spent{action: true, attacks: 1, reaction: true, logged: 1})
}

// lineOf is the one attack line u reads.
func (c *chainTable) lineOf(t *testing.T, u *user) *playv1.CombatLogEntry {
	t.Helper()
	lines := logLinesOf(t, c.armed, u, c.e, playv1.CombatLogKind_COMBAT_LOG_KIND_ATTACK)
	if len(lines) != 1 {
		t.Fatalf("attack lines = %d, want 1", len(lines))
	}
	return lines[0]
}

// hideWarlock sets the flag in the table: no call hides a player's combatant.
func (c *chainTable) hideWarlock(t *testing.T, hidden bool) {
	t.Helper()
	c.execSQL(t, `UPDATE combatants SET hidden = $1 WHERE id = $2`, hidden, c.id(t, "Brisa"))
}

// A reader who does not see the warlock reads the familiar's line with nothing given up, and nothing else changed.
func TestPactFamiliarLineOfAHiddenWarlock(t *testing.T) {
	t.Parallel()
	c := newChainTable(t, loneWarlock())
	c.mustFamiliar(t, 1)
	want := proto.CloneOf(c.lineOf(t, c.caio))
	if want.GetAttackGivenUpBy() != "Brisa" {
		t.Fatalf("another player reads given up by %q, want the warlock, who they see", want.GetAttackGivenUpBy())
	}
	want.AttackGivenUpBy = ""
	c.hideWarlock(t, true)
	for who, u := range map[string]*user{"the master": c.master, "the warlock's player": c.bia} {
		if got := c.lineOf(t, u).GetAttackGivenUpBy(); got != "Brisa" {
			t.Errorf("%s reads given up by %q, want it still", who, got)
		}
	}
	if got := c.lineOf(t, c.caio); !proto.Equal(got, want) {
		t.Errorf("another player reads %v, want %v", got, want)
	}
}

// A warlock hidden when the familiar attacked is not named later, once shown, to who did not see them then.
func TestPactFamiliarLineOfAWarlockHiddenAtTheAttack(t *testing.T) {
	t.Parallel()
	c := newChainTable(t, loneWarlock())
	c.hideWarlock(t, true)
	c.mustFamiliar(t, 1)
	c.hideWarlock(t, false)
	if got := c.lineOf(t, c.caio).GetAttackGivenUpBy(); got != "" {
		t.Errorf("another player reads given up by %q, want nothing", got)
	}
}

// The familiar's line names its warlock as who gave up the attack, and calls it no opportunity attack.
func TestPactFamiliarAttackNamesTheWarlockInTheLog(t *testing.T) {
	t.Parallel()
	c := newChainTable(t, loneWarlock())
	c.mustFamiliar(t, 1)
	for who, u := range map[string]*user{"the master": c.master, "the warlock's player": c.bia} {
		lines := logLinesOf(t, c.armed, u, c.e, playv1.CombatLogKind_COMBAT_LOG_KIND_ATTACK)
		if len(lines) != 1 {
			t.Fatalf("%s reads %d attack lines, want 1", who, len(lines))
		}
		line := lines[0]
		if line.GetAttackGivenUpBy() != "Brisa" || line.GetAsReaction() {
			t.Errorf("%s reads given up by %q, as reaction %v, want Brisa and false", who, line.GetAttackGivenUpBy(), line.GetAsReaction())
		}
	}
}

// The familiar's attacks are enabled exactly while its warlock can give one up, and else say why.
func TestPactFamiliarOptionsFollowTheWarlock(t *testing.T) {
	t.Parallel()
	c := newChainTable(t, loneWarlock())
	want := func(when string, code rulesv1.DisabledReasonCode) {
		t.Helper()
		o := c.mustOptions(t, c.bia, c.e, "Fagulha").GetOptions().GetAttacks()[0]
		if o.GetEnabled() != (code == rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_UNSPECIFIED) || o.GetReason().GetCode() != code {
			t.Errorf("%s: the familiar's attack = %v %v, want %v", when, o.GetEnabled(), o.GetReason(), code)
		}
	}
	want("on the warlock's turn", rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_UNSPECIFIED)
	if _, err := c.warlockAttacks(t); err != nil {
		t.Fatalf("the warlock's attack error = %v", err)
	}
	want("after the warlock's one attack", rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_FAMILIAR_NO_ATTACK_LEFT)
	c.e = c.passTo(t, c.e, "Goblin")
	want("on another's turn", rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_FAMILIAR_NOT_OWNER_TURN)
}
