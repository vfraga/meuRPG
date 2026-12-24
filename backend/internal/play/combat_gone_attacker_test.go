package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// The damage of a hit whose creature left the fight (#1623, #1587): the hit was made, so the same people roll, apply or
// discard its damage as before the creature left, on whoever's turn.

// wolvesIn is the summoners' fight with Sálvia's two wolves in it, on her turn.
func wolvesIn(t *testing.T) (*armed, *playv1.Encounter) {
	t.Helper()
	a := newSummoners(t)
	e := a.toSalvia(t, a.summonersFight(t))
	if _, err := a.summonWolves(t, a.bia, e, 11); err != nil {
		t.Fatalf("CastSpell() error = %v", err)
	}
	return a, e
}

// bitten is wolvesIn with a wolf's hit on target whose damage waits, and the damage's id.
func bitten(t *testing.T, target string) (*armed, *playv1.Encounter, string) {
	t.Helper()
	a, e := wolvesIn(t)
	a.standBeside(t, e, conjuredWolf, target)
	a.h.roller.queue(20, 20)
	id := a.mustAttackAsReaction(t, e, conjuredWolf, direWolfBite, target).GetPendingDamage().GetId()
	if id == "" {
		t.Fatal("the bite left no damage waiting, want a hit")
	}
	return a, e, id
}

// letGo ends Sálvia's concentration: the wolves leave the fight.
func (a *armed) letGo(t *testing.T, e *playv1.Encounter) {
	t.Helper()
	if _, err := a.conditions(t, a.bia, e, "Sálvia", nil, false, true); err != nil {
		t.Fatalf("end concentration error = %v", err)
	}
	if got := labels(a.get(t, a.master)); slices.Contains(got, conjuredWolf) {
		t.Fatalf("combatants = %v, want the wolves out", got)
	}
}

// biteLine is what u's log says of the damage of the wolf's bite, and who it says bit.
func (a *armed) biteLine(t *testing.T, u *user, e *playv1.Encounter) (playv1.PendingDamageStatus, string) {
	t.Helper()
	for _, r := range a.log(t, u, e).GetRounds() {
		for _, en := range r.GetEntries() {
			if en.GetKind() == playv1.CombatLogKind_COMBAT_LOG_KIND_ATTACK && en.GetKey() == direWolfBite {
				return en.GetDamage().GetStatus(), en.GetActorLabel()
			}
		}
	}
	t.Fatal("the log has no line of the wolf's bite")
	return 0, ""
}

// wantBite checks both.
func (a *armed) wantBite(t *testing.T, u *user, e *playv1.Encounter, want playv1.PendingDamageStatus, by string) {
	t.Helper()
	if got, who := a.biteLine(t, u, e); got != want || who != by {
		t.Errorf("the bite's line = %v of %q, want %v of %q", got, who, want, by)
	}
}

func TestTheDamageOfACreatureThatLeftIsRolledByTheSamePeople(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		who  func(*armed) *user
		roll func(*playv1.RollDamageRequest)
	}{
		{"its player, typed", func(a *armed) *user { return a.bia }, typedDamage(5)},
		{"its player, in the app", func(a *armed) *user { return a.bia }, inAppDamage},
		{"the master, typed", func(a *armed) *user { return a.master }, typedDamage(5)},
		{"the master, in the app", func(a *armed) *user { return a.master }, inAppDamage},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a, e, id := bitten(t, "Goblin")
			a.letGo(t, e)
			res, err := a.damage(t, tc.who(a), e, id, tc.roll)
			if err != nil {
				t.Fatalf("RollDamage() error = %v", err)
			}
			if got := res.GetPendingDamage().GetStatus(); got != playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_APPLIED {
				t.Errorf("the damage = %v, want it applied to the goblin", got)
			}
			if cur, _, _ := a.hp(t, "Goblin"); cur >= 7 {
				t.Errorf("the goblin has %d hit points, want fewer than 7", cur)
			}
			a.wantBite(t, a.master, e, playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_APPLIED, conjuredWolf)
		})
	}
}

// The damage on a player's character waits for the master after the roll: he applies it, or discards it before or after.
func TestTheDamageOfACreatureThatLeftIsSettledByTheMaster(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name          string
		rolled, apply bool
		want          playv1.PendingDamageStatus
	}{
		{"rolled and applied", true, true, playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_APPLIED},
		{"rolled and discarded", true, false, playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_DISCARDED},
		{"discarded before the roll", false, false, playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_DISCARDED},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a, e, id := bitten(t, "Toren")
			a.letGo(t, e)
			if tc.rolled {
				if _, err := a.damage(t, a.bia, e, id, typedDamage(6)); err != nil {
					t.Fatalf("RollDamage() error = %v", err)
				}
			}
			got, err := a.settle(t, a.master, e, id, tc.apply)
			if err != nil {
				t.Fatalf("settle error = %v", err)
			}
			if got.GetStatus() != tc.want {
				t.Errorf("the damage = %v, want %v", got.GetStatus(), tc.want)
			}
			a.wantBite(t, a.master, e, tc.want, conjuredWolf)
		})
	}
}

// opportunityBite has the goblin leave the wolf's reach on its own turn and the wolf's player hit it: the bite's damage.
func opportunityBite(t *testing.T) (*armed, *playv1.Encounter, string) {
	t.Helper()
	a, e := wolvesIn(t)
	c := &cave{armed: a}
	goblin := byLabel(t, a.get(t, a.master), "Goblin")
	a.standBeside(t, e, conjuredWolf, "Goblin")
	for a.get(t, a.master).GetCurrentCombatantId() != goblin.GetId() {
		a.mustEndTurn(t, a.master, e)
	}
	c.moveOffering(t, "Goblin", goblin.GetCol(), goblin.GetRow()-3) // north: the wolf, 2 x 2 squares, stands to the south
	wolf, offer := a.id(t, conjuredWolf), ""
	for _, o := range a.get(t, a.master).GetOpportunityOffers() {
		if o.GetReactorId() == wolf {
			offer = o.GetId()
		} else if err := c.skip(t, a.master, o.GetId()); err != nil {
			t.Fatalf("SkipOpportunity() error = %v", err)
		}
	}
	a.h.roller.queue(19, 19)
	hit, err := c.offerAttack(t, a.bia, conjuredWolf, direWolfBite, "Goblin", offer, inAppRoll)
	if err != nil || hit.GetPendingDamage() == nil {
		t.Fatalf("RollAttack() = (%v, %v), want a hit", hit, err)
	}
	return a, e, hit.GetPendingDamage().GetId()
}

// The turns wait for the damage of an opportunity attack, and pass once it is settled.
func TestTheTurnsPassOnceTheDamageOfACreatureThatLeftIsSettled(t *testing.T) {
	t.Parallel()
	for name, settle := range map[string]func(*testing.T, *armed, *playv1.Encounter, string) error{
		"rolled by its player": func(t *testing.T, a *armed, e *playv1.Encounter, id string) error {
			t.Helper()
			_, err := a.damage(t, a.bia, e, id, typedDamage(4))
			return err
		},
		"discarded by the master": func(t *testing.T, a *armed, e *playv1.Encounter, id string) error {
			t.Helper()
			_, err := a.settle(t, a.master, e, id, false)
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, e, id := opportunityBite(t)
			a.letGo(t, e)
			a.mustEndTurn(t, a.master, e) // the master ends the goblin's turn; the next one waits for the bite
			_, err := a.endTurn(t, a.master, e, false)
			wantEncounterBlocked(t, err, reasonOpportunityPending)
			if err := settle(t, a, e, id); err != nil {
				t.Fatalf("settle error = %v", err)
			}
			if _, err := a.endTurn(t, a.master, e, false); err != nil {
				t.Errorf("EndTurn() error = %v, want the turn to pass", err)
			}
		})
	}
}

// The hit is listed to the master and, with the options of the character whose creature it was, to its player. Nobody
// else reads it, and a stranger is told what a damage nobody made is told.
func TestTheDamageOfACreatureThatLeftIsListedToItsPlayerAndTheMaster(t *testing.T) {
	t.Parallel()
	a, e, id := bitten(t, "Goblin")
	a.letGo(t, e)
	for _, tc := range []struct {
		who   string
		u     *user
		label string
		want  bool
	}{
		{"the master", a.master, "Sálvia", true},
		{"the master, with another's options", a.master, "Toren", true},
		{"its player", a.bia, "Sálvia", true},
		{"another player", a.caio, "Toren", false},
	} {
		opts, err := a.options(t, tc.u, e, tc.label)
		if err != nil {
			t.Fatalf("GetTurnOptions(%s) error = %v", tc.who, err)
		}
		i := slices.IndexFunc(opts.GetPendingDamages(), func(p *playv1.PendingDamage) bool { return p.GetId() == id })
		if (i >= 0) != tc.want {
			t.Errorf("%s reads the damage = %t, want %t", tc.who, i >= 0, tc.want)
			continue
		}
		if i >= 0 && opts.GetPendingDamages()[i].GetActionNamePt() == "" {
			t.Errorf("%s reads the damage with no action name, want the bite's", tc.who)
		}
	}
	_, gone := a.damage(t, a.caio, e, id, typedDamage(5))
	_, never := a.damage(t, a.caio, e, "00000000-0000-4000-8000-000000000000", typedDamage(5))
	if connect.CodeOf(gone) == connect.CodeOf(nil) || connect.CodeOf(gone) != connect.CodeOf(never) {
		t.Errorf("another player's RollDamage() error = %v, want the answer of a damage that is not there: %v", gone, never)
	}
}

// The undo takes back the roll, then what ended the concentration: the wolves are back with the hit still to roll.
func TestTheUndoBringsTheCreatureBackWithItsDamageOpen(t *testing.T) {
	t.Parallel()
	a, e, id := bitten(t, "Goblin")
	a.letGo(t, e)
	if _, err := a.damage(t, a.bia, e, id, typedDamage(5)); err != nil {
		t.Fatalf("RollDamage() error = %v", err)
	}
	a.undoLast(t, e)
	if cur, _, _ := a.hp(t, "Goblin"); cur != 7 {
		t.Errorf("the goblin has %d hit points after the undo of the roll, want 7", cur)
	}
	a.undoLast(t, e)
	if got := labels(a.get(t, a.master)); !slices.Contains(got, conjuredWolf) {
		t.Fatalf("combatants = %v, want the wolves back", got)
	}
	opts, err := a.options(t, a.bia, e, conjuredWolf)
	if err != nil {
		t.Fatalf("GetTurnOptions() error = %v", err)
	}
	if ps := opts.GetPendingDamages(); len(ps) != 1 || ps[0].GetId() != id || ps[0].GetStatus() != playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_AWAITING_ROLL {
		t.Errorf("the wolf's damages = %v, want the bite's, still to roll", ps)
	}
	if _, err := a.damage(t, a.bia, e, id, typedDamage(5)); err != nil {
		t.Errorf("RollDamage() after the undo error = %v", err)
	}
}

// The other ways a creature leaves with its damage open.

func (a *armed) recast(t *testing.T, e *playv1.Encounter) {
	t.Helper()
	if _, err := a.summonWolves(t, a.master, e, 4, ruleActionUsed); err != nil {
		t.Fatalf("CastSpell() error = %v", err)
	}
}

func (a *armed) fellSalvia(t *testing.T, e *playv1.Encounter) {
	t.Helper()
	a.standBeside(t, e, "Goblin", "Sálvia")
	a.h.roller.queue(19)
	hit := a.mustAttackAsReaction(t, e, "Goblin", sword, "Sálvia").GetPendingDamage().GetId()
	if _, err := a.damage(t, a.master, e, hit, typedDamage(5)); err != nil {
		t.Fatalf("RollDamage() error = %v", err)
	}
	if _, err := a.master.combat.ApplyPendingDamage(t.Context(), connect.NewRequest(&playv1.ApplyPendingDamageRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), PendingDamageId: hit, IdempotencyKey: newKey(), Amount: new(int32(40)),
	})); err != nil {
		t.Fatalf("ApplyPendingDamage() error = %v", err)
	}
}

func (a *armed) fellWolf(t *testing.T, e *playv1.Encounter) {
	t.Helper()
	if _, err := a.adjustHP(t, e, conjuredWolf, damageHP(37)); err != nil {
		t.Fatalf("AdjustCombatantHitPoints() error = %v", err)
	}
}

func (a *armed) sendWolfAway(t *testing.T, _ *playv1.Encounter) {
	t.Helper()
	wolf := byLabel(t, a.get(t, a.master), conjuredWolf).GetCreatureId()
	if _, err := a.bia.characters.DismissCreature(t.Context(), connect.NewRequest(&charactersv1.DismissCreatureRequest{CampaignId: a.campaignID, CreatureId: wolf})); err != nil {
		t.Fatalf("DismissCreature() error = %v", err)
	}
}

func (a *armed) letGoAndEnd(t *testing.T, e *playv1.Encounter) {
	t.Helper()
	a.letGo(t, e)
	if _, err := a.master.combat.EndEncounter(t.Context(), connect.NewRequest(&playv1.EndEncounterRequest{CampaignId: a.campaignID, EncounterId: e.GetId(), IdempotencyKey: newKey()})); err != nil {
		t.Fatalf("EndEncounter() error = %v", err)
	}
}

// A creature that left with its row kept, and one that stays at 0 hit points, keep the damage to roll.
func TestTheDamageStaysOpenHoweverTheCreatureLeft(t *testing.T) {
	t.Parallel()
	for name, leave := range map[string]func(*armed, *testing.T, *playv1.Encounter){
		"another cast replaces it": (*armed).recast, "its caster falls to 0": (*armed).fellSalvia, "it falls to 0 itself": (*armed).fellWolf,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, e, id := bitten(t, "Goblin")
			wolf := a.id(t, conjuredWolf)
			leave(a, t, e)
			here := slices.ContainsFunc(a.get(t, a.master).GetCombatants(), func(c *playv1.Combatant) bool { return c.GetId() == wolf })
			if stays := name == "it falls to 0 itself"; here != stays {
				t.Fatalf("the wolf is in the fight = %t, want %t", here, stays)
			}
			if _, err := a.damage(t, a.bia, e, id, typedDamage(5)); err != nil {
				t.Fatalf("RollDamage() error = %v", err)
			}
			a.wantBite(t, a.master, e, playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_APPLIED, conjuredWolf)
		})
	}
}

// Where nothing is left to roll with, the row gone or the fight over, the damage is discarded and the log says so.
func TestTheDamageIsDiscardedInTheLogWithTheCreaturesRowOrTheFight(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		leave func(*armed, *testing.T, *playv1.Encounter)
		by    string
	}{
		"its player sends it away": {(*armed).sendWolfAway, ""},
		"the fight ends after it":  {(*armed).letGoAndEnd, conjuredWolf},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, e, _ := bitten(t, "Goblin")
			tc.leave(a, t, e)
			a.wantBite(t, a.master, e, playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_DISCARDED, tc.by)
		})
	}
}

// A target the master hid after the hit stays unknown to the creature's player once the creature left: the master settles it.
func TestTheHiddenTargetOfACreatureThatLeftIsTheMastersAlone(t *testing.T) {
	t.Parallel()
	a, e, id := bitten(t, "Goblin")
	a.setHidden(t, e, "Goblin")
	_, before := a.damage(t, a.bia, e, id, typedDamage(5))
	a.letGo(t, e)
	_, after := a.damage(t, a.bia, e, id, typedDamage(5))
	if before == nil || after == nil || before.Error() != after.Error() {
		t.Errorf("RollDamage() error = %v before it left and %v after, want the same", before, after)
	}
	opts, err := a.options(t, a.bia, e, "Sálvia")
	if err != nil {
		t.Fatalf("GetTurnOptions() error = %v", err)
	}
	if got := opts.GetPendingDamages(); len(got) != 0 {
		t.Errorf("its player reads %v, want no damage on a target they do not see", got)
	}
	if _, err := a.damage(t, a.master, e, id, typedDamage(5)); err != nil {
		t.Errorf("RollDamage() as the master error = %v", err)
	}
}

// reactors is the summoners' fight with who can react to a hit, a wizard with Escudo Arcano and a rogue with Esquiva
// Sobrenatural, and the wolf's bite on target.
func reactors(t *testing.T, target string) (*armed, *playv1.Encounter, *playv1.PendingDamage) {
	t.Helper()
	a := newArmedWith(t, func(a *armed) {
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:rogue", "race:human", 5,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 16, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 8}, []string{"equipment:shortsword"}, nil)
		a.pens = a.ana.caster(t, a.campaignID, "Pensantus", "class:wizard", "race:gnome", 9,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 16, Wisdom: 10, Charisma: 8}, nil, []string{fireBolt},
			[]string{shieldSpell}, []string{shieldSpell})
		a.bri = a.bia.caster(t, a.campaignID, "Sálvia", "class:druid", "race:human", 5,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 12, Constitution: 14, Intelligence: 10, Wisdom: 16, Charisma: 8}, nil, nil, nil,
			[]string{conjureAnimals})
	})
	e := a.toSalvia(t, a.summonersFight(t))
	if _, err := a.summonWolves(t, a.bia, e, 11); err != nil {
		t.Fatalf("CastSpell() error = %v", err)
	}
	a.standBeside(t, e, conjuredWolf, target)
	a.h.roller.queue(14, 14)
	return a, e, a.mustAttackAsReaction(t, e, conjuredWolf, direWolfBite, target).GetPendingDamage()
}

// A hit that waits for a reaction when its creature leaves goes on to its damage once the reaction is answered.
func TestAHitThatWaitsForAReactionGoesOnAfterItsCreatureLeft(t *testing.T) {
	t.Parallel()
	a, e, hit := reactors(t, "Pensantus")
	if hit.GetStatus() != playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_AWAITING_REACTION {
		t.Fatalf("the hit = %v, want it waiting for Escudo Arcano", hit)
	}
	a.letGo(t, e)
	a.mustAnswer(t, a.ana, e, a.windowOf(t, a.ana, playv1.ReactionKind_REACTION_KIND_SHIELD).GetId(), passAnswer)
	if _, err := a.damage(t, a.bia, e, hit.GetId(), typedDamage(5)); err != nil {
		t.Fatalf("RollDamage() error = %v", err)
	}
	if got, err := a.settle(t, a.master, e, hit.GetId(), true); err != nil || got.GetStatus() != playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_APPLIED {
		t.Errorf("ApplyPendingDamage() = (%v, %v), want it applied", got, err)
	}
}

// The damage of a creature in the fight asks the rogue for Esquiva Sobrenatural; of one that left it asks nobody.
func TestNobodyIsAskedForAReactionToACreatureThatLeft(t *testing.T) {
	t.Parallel()
	for _, gone := range []bool{false, true} {
		a, e, hit := reactors(t, "Toren")
		if gone {
			a.letGo(t, e)
		}
		if _, err := a.damage(t, a.bia, e, hit.GetId(), typedDamage(5)); err != nil {
			t.Fatalf("RollDamage() error = %v", err)
		}
		var windows int
		if err := a.h.pool.QueryRow(t.Context(), `SELECT count(*) FROM reaction_windows WHERE kind <> 'opportunity'`).Scan(&windows); err != nil {
			t.Fatalf("count the windows: %v", err)
		}
		if (windows == 0) != gone {
			t.Errorf("with the wolf gone = %t the damage opened %d windows", gone, windows)
		}
	}
}

// The question a hit opened before its creature left still says who attacked and with what, to its player and to the master.
func TestTheWindowOfACreatureThatLeftStillNamesIt(t *testing.T) {
	t.Parallel()
	a, e, _ := reactors(t, "Pensantus")
	named := func(u *user) []string {
		w := a.windowOf(t, u, playv1.ReactionKind_REACTION_KIND_SHIELD)
		old := a.get(t, u).GetReactionPrompts()
		if len(old) != 1 {
			t.Fatalf("%d reaction prompts, want the one of Escudo Arcano", len(old))
		}
		p := w.GetShield()
		return []string{p.GetAttackerLabel(), p.GetAttackNamePt(), old[0].GetAttackerLabel(), old[0].GetAttackNamePt(), w.GetTrigger().GetActorLabel()}
	}
	player, master := named(a.ana), named(a.master)
	if player[0] != conjuredWolf || master[4] != conjuredWolf {
		t.Fatalf("before the wolves leave: player reads %q, master %q", player, master)
	}
	a.letGo(t, e)
	if got := named(a.ana); !slices.Equal(got, player) {
		t.Errorf("after the wolves left the player reads %q, want %q", got, player)
	}
	if got := named(a.master); !slices.Equal(got, master) {
		t.Errorf("after the wolves left the master reads %q, want %q", got, master)
	}
}
