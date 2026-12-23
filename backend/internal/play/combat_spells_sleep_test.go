package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// Sleep and Color Spray (SRD 5.1, RN-20): Sleep's unconsciousness lasts one minute (10 rounds) and ends on the sleeper that takes
// damage; Color Spray's blindness lasts until the start of the caster's next turn. Sleep passes over undead, the charm immune and
// Fey Ancestry; Color Spray over the unconscious and whoever cannot see. A creature passed over spends nothing of the pool; a player
// reads it as one the pool did not reach, and the master reads why. These tests need the database (MEURPG_TEST_DATABASE_URL).

const (
	wordsUndead    = "Sem efeito em mortos-vivos"
	wordsCharmFree = "Sem efeito em quem é imune a ser enfeitiçado"
	wordsCannotSee = "Sem efeito em quem não enxerga"
	// The trait's own words (races.json, trait:fey-ancestry).
	wordsFeyAncestry = "Vantagem em testes de resistência contra ficar enfeitiçado; magia não faz você dormir."
)

type squares = map[string][2]int32

// tableMonster is a monster a spell table adds besides the zombie and the animated armor.
type tableMonster struct{ name, key string }

var (
	ogreExtra   = tableMonster{"Ogro", "monster:ogre"} // 59 hit points: above the small pools
	mephitExtra = tableMonster{"Mefit", "monster:magma-mephit"}
	drowExtra   = tableMonster{"Drow", "monster:drow"}
	driderExtra = tableMonster{"Drider", "monster:drider"}
)

type spellTableOptions struct {
	races  map[string]string // Pensantus's and Toren's race, when not the default
	extra  []tableMonster
	elfNPC bool // an NPC the master wrote with the elf's race
}

// spellTable is a level 17 wizard (Pensantus), a cleric, a fighter, a goblin and its captain, a Zumbi (undead) and an Armadura (a
// construct immune to being charmed and to being blinded), on Pensantus's turn.
func spellTable(t *testing.T, o spellTableOptions) (*armed, *playv1.Encounter) {
	t.Helper()
	race := func(who, own string) string {
		if r, ok := o.races[who]; ok {
			return r
		}
		return own
	}
	a := newArmedWith(t, func(a *armed) {
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:fighter", race("Toren", "race:human"), 5,
			&rulesv1.AbilityScores{Strength: 16, Dexterity: 13, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 8}, []string{battleaxe}, nil)
		spells := []string{sleepSpell, colorSpray}
		a.pens = a.ana.caster(t, a.campaignID, "Pensantus", "class:wizard", race("Pensantus", "race:gnome"), 17,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 20, Wisdom: 10, Charisma: 8}, nil, []string{fireBolt}, spells, spells)
		a.bri = a.bia.caster(t, a.campaignID, "Brisa", "class:cleric", "race:human", 11,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 16, Constitution: 14, Intelligence: 10, Wisdom: 16, Charisma: 8}, []string{maceKey}, []string{spareDying}, nil,
			[]string{cureWounds})
	})
	p := plan{
		npcs: []*playv1.Participant{{CharacterId: a.goblin.GetId()}, {CharacterId: a.capitao.GetId()}}, npcRolls: []int{3, 2},
		players: map[string]int32{"Pensantus": 18, "Brisa": 16, "Toren": 14}, reveal: []string{"Goblin", "Capitão Goblin"}, setup: true,
		at: squares{"Pensantus": {3, 3}, "Brisa": {1, 1}, "Toren": {1, 2}, "Goblin": {5, 3}, "Capitão Goblin": {5, 4}},
	}
	if o.elfNPC {
		a.addElfNPC(t, &p)
	}
	e := a.start(t, p)
	monsters := append([]tableMonster{{"Zumbi", "monster:zombie"}, {"Armadura", "monster:animated-armor"}}, o.extra...)
	for i, m := range monsters {
		a.h.roller.queue(10)
		e = a.mustAddMonsters(t, e, func(r *playv1.AddMonstersRequest) {
			r.CreatureKey, r.Count, r.Name, r.Hidden = m.key, 1, m.name, new(false)
		}).GetEncounter()
		a.put(t, m.name, 18, int32(2*i)) // out of the way; the tests stand them where they matter
	}
	e = a.begin(t, e)
	e = a.passTo(t, e, "Pensantus")
	return a, e
}

func (a *armed) addElfNPC(t *testing.T, p *plan) {
	t.Helper()
	sheet := &charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Full{Full: &charactersv1.FullSheet{
		BaseScores: &rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 10, Wisdom: 10, Charisma: 8},
		RaceKey:    "race:elf", Classes: []*charactersv1.ClassLevel{{ClassKey: "class:fighter", Level: 1}}, WeaponKeys: []string{battleaxe},
	}}}
	res, err := a.master.characters.CreateCharacter(t.Context(), connect.NewRequest(&charactersv1.CreateCharacterRequest{
		CampaignId: a.campaignID, Kind: charactersv1.CharacterKind_CHARACTER_KIND_ENEMY, Name: "Elfo", Sheet: sheet,
	}))
	if err != nil {
		t.Fatalf("CreateCharacter() error = %v", err)
	}
	p.npcs, p.npcRolls, p.reveal = append(p.npcs, &playv1.Participant{CharacterId: res.Msg.GetCharacter().GetId()}), append(p.npcRolls, 1), append(p.reveal, "Elfo")
	p.at["Elfo"] = [2]int32{4, 3}
}

// poolFaces queues the d8 of Sleep at a slot level (5d8, and 2d8 more for each level above the 1st), all eights.
func (a *armed) poolFaces(level int32) {
	for range 5 + 2*(level-1) {
		a.h.roller.queue(8)
	}
}

// sleepOn casts Sleep by u on the targets, with the pool at its maximum for the slot level.
func (a *armed) sleepOn(t *testing.T, u *user, e *playv1.Encounter, level int32, labels ...string) *playv1.CastSpellResponse {
	t.Helper()
	a.poolFaces(level)
	return a.mustCast(t, u, e, "Pensantus", sleepSpell, slotOfLevel(level), a.at(t, labels...), poolInApp)
}

// sleeps says the combatant is unconscious by one Sleep effect.
func (a *armed) sleeps(t *testing.T, e *playv1.Encounter, label string) bool {
	t.Helper()
	held := a.effectsOf(t, e, label, sleepSpell)
	return len(held) == 1 && slices.Contains(held[0].GetConditionKeys(), unconsciousC) && hasCondition(a.get(t, a.master), t, label, unconsciousC)
}

// awake says the combatant has neither the Sleep effect nor the condition.
func (a *armed) awake(t *testing.T, e *playv1.Encounter, label string) bool {
	t.Helper()
	return len(a.effectsOf(t, e, label, sleepSpell)) == 0 && !hasCondition(a.get(t, a.master), t, label, unconsciousC)
}

func (a *armed) wantSleeping(t *testing.T, e *playv1.Encounter, when string, labels ...string) {
	t.Helper()
	for _, label := range labels {
		if !a.sleeps(t, e, label) {
			t.Errorf("%s: %s is not asleep by Sleep's effect", when, label)
		}
	}
}

func (a *armed) wantAwake(t *testing.T, e *playv1.Encounter, when string, labels ...string) {
	t.Helper()
	for _, label := range labels {
		if !a.awake(t, e, label) {
			t.Errorf("%s: %s still sleeps", when, label)
		}
	}
}

// endTurns ends turns, checking before each one, until Pensantus's turn of the round (or a later one) is on.
func (a *armed) endTurns(t *testing.T, e *playv1.Encounter, round int32, check func(*playv1.Encounter)) *playv1.Encounter {
	t.Helper()
	for range 100 {
		now := a.get(t, a.master)
		if now.GetRound() >= round && now.GetCurrentCombatantId() == a.id(t, "Pensantus") {
			return now
		}
		check(now)
		if _, err := a.endTurn(t, a.master, e, true); err != nil {
			t.Fatalf("EndTurn() error = %v", err)
		}
	}
	t.Fatalf("Pensantus never came on turn in round %d", round)
	return nil
}

func TestSleepLastsTenRoundsUntilTheStartOfTheCastersTurn(t *testing.T) {
	t.Parallel()
	a := newCasters(t)
	e := a.castersFight(t, 1)
	a.stand(t, squares{"Pensantus": {1, 1}, "Toren": {1, 2}, "Brisa": {2, 1}})
	a.h.roller.queue(2, 4, 1, 5, 3)
	a.mustCast(t, a.ana, e, "Pensantus", sleepSpell, slotOfLevel(1), a.at(t, "Goblin"), poolInApp)
	a.wantSleeping(t, e, "after the cast", "Goblin")
	a.mustEndTurn(t, a.ana, e)
	now := a.endTurns(t, e, 11, func(cur *playv1.Encounter) {
		if !hasCondition(cur, t, "Goblin", unconsciousC) {
			t.Fatalf("the goblin woke in round %d, before the minute was over", cur.GetRound())
		}
	})
	if now.GetRound() != 11 {
		t.Fatalf("the round = %d, want 11", now.GetRound())
	}
	a.wantAwake(t, e, "on the caster's turn of round 11", "Goblin")
}

// twoSleepers is Sleep on two goblins, with Toren next to them.
func twoSleepers(t *testing.T) (*armed, *playv1.Encounter) {
	t.Helper()
	a := newCasters(t)
	e := a.castersFight(t, 2)
	a.stand(t, squares{"Pensantus": {1, 1}, "Brisa": {2, 1}, "Capitão Goblin": {14, 8}, "Toren": {6, 3}, "Goblin 1": {7, 3}, "Goblin 2": {7, 4}})
	a.sleepOn(t, a.ana, e, 1, "Goblin 1", "Goblin 2")
	return a, e
}

// landHit rolls the damage of a hit and, when it waits for the master, checks it with before and applies it.
func (a *armed) landHit(t *testing.T, u *user, e *playv1.Encounter, hit *playv1.RollAttackResponse, before func()) {
	t.Helper()
	if hit.GetPendingDamage() == nil {
		t.Fatalf("the attack = %v, want a hit", hit.GetRoll())
	}
	res := a.mustDamage(t, u, a.get(t, a.master), hit.GetPendingDamage().GetId(), inAppDamage)
	if res.GetPendingDamage().GetStatus() != playv1.PendingDamageStatus_PENDING_DAMAGE_STATUS_ROLLED {
		return
	}
	if before != nil {
		before()
	}
	if _, err := a.settle(t, a.master, e, hit.GetPendingDamage().GetId(), true); err != nil {
		t.Fatalf("ApplyPendingDamage() error = %v", err)
	}
}

func withAdvantage(r *playv1.RollAttackRequest) { r.D20Faces = []int32{15, 3} }

// torenHits has Toren hit a sleeping goblin and lands the damage.
func (a *armed) torenHits(t *testing.T, e *playv1.Encounter, target string) {
	t.Helper()
	a.passTo(t, e, "Toren")
	hit := a.mustAttack(t, a.caio, a.get(t, a.master), "Toren", battleaxe, target, withAdvantage)
	a.h.roller.queue(1, 1)
	a.landHit(t, a.caio, e, hit, nil)
}

func TestDamageWakesOnlyTheSleeperItHurts(t *testing.T) {
	t.Parallel()
	a, e := twoSleepers(t)
	a.wantSleeping(t, e, "after the cast", "Goblin 1", "Goblin 2")
	a.torenHits(t, e, "Goblin 1")
	a.wantAwake(t, e, "after the damage", "Goblin 1")
	a.wantSleeping(t, e, "after the damage to the other", "Goblin 2")
}

func TestTheUndoOfTheDamagePutsTheSleepBack(t *testing.T) {
	t.Parallel()
	a, e := twoSleepers(t)
	a.torenHits(t, e, "Goblin 1")
	a.wantAwake(t, e, "after the damage", "Goblin 1")
	a.undoLast(t, e)
	a.wantSleeping(t, e, "after the undo", "Goblin 1", "Goblin 2")
}

func TestTheMasterEndsOneSleepersEffectAndTheOtherSleepsOn(t *testing.T) {
	t.Parallel()
	a, e := twoSleepers(t)
	held := a.effectsOf(t, e, "Goblin 1", sleepSpell)
	if len(held) != 1 {
		t.Fatalf("the sleeping goblin's effects = %v, want the sleep", held)
	}
	if _, err := a.master.lasting.EndLastingEffect(t.Context(), connect.NewRequest(&playv1.EndLastingEffectRequest{
		CampaignId: a.campaignID, EncounterId: e.GetId(), IdempotencyKey: newKey(), EffectId: held[0].GetId(), Scope: playv1.EffectEndScope_EFFECT_END_SCOPE_THIS,
	})); err != nil {
		t.Fatalf("EndLastingEffect() error = %v", err)
	}
	a.wantAwake(t, e, "after the master ended it", "Goblin 1")
	a.wantSleeping(t, e, "after the master ended the other's", "Goblin 2")
}

// A player's character wakes when its damage lands, also when temporary hit points absorb all of it.
func TestAPlayersSleeperWakesWhenItsDamageLands(t *testing.T) {
	t.Parallel()
	for name, temp := range map[string]int32{"hurt": 0, "absorbed by temporary hit points": 20} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := newHPCasters(t)
			e := a.castersFight(t, 1)
			a.stand(t, squares{"Pensantus": {1, 1}, "Brisa": {2, 1}, "Capitão Goblin": {14, 8}, "Toren": {7, 3}, "Goblin": {14, 0}})
			a.correct(t, a.toren, func(r *playv1.AdjustCharacterVitalsRequest) { r.HitPointsTemporary = &temp })
			a.sleepOn(t, a.ana, e, 9, "Toren")
			a.wantSleeping(t, e, "after the cast", "Toren")
			a.put(t, "Goblin", 8, 3)
			a.passTo(t, e, "Goblin")
			hit := a.mustAttack(t, a.master, a.get(t, a.master), "Goblin", sword, "Toren", withAdvantage)
			a.h.roller.queue(1, 1)
			a.landHit(t, a.master, e, hit, func() { a.wantSleeping(t, e, "before the damage lands", "Toren") })
			a.wantAwake(t, e, "after the damage lands", "Toren")
		})
	}
}

// A magma mephit is immune to fire: the Fire Bolt's damage is reduced to 0.
func TestDamageReducedToZeroWakesNobody(t *testing.T) {
	t.Parallel()
	a, e := spellTable(t, spellTableOptions{extra: []tableMonster{mephitExtra}})
	a.stand(t, squares{"Pensantus": {1, 3}, "Capitão Goblin": {14, 8}, "Goblin": {14, 0}, "Mefit": {7, 3}})
	a.sleepOn(t, a.ana, e, 1, "Mefit")
	a.wantSleeping(t, e, "after the cast", "Mefit")
	hp, _, _ := a.hp(t, "Mefit")
	a.mustEndTurn(t, a.ana, a.get(t, a.master))
	a.passTo(t, e, "Pensantus")
	hit := a.mustAttack(t, a.ana, a.get(t, a.master), "Pensantus", fireBolt, "Mefit", withAdvantage)
	a.h.roller.queue(1, 1, 1, 1)
	a.landHit(t, a.ana, e, hit, nil)
	if now, _, _ := a.hp(t, "Mefit"); now != hp {
		t.Fatalf("the mephit has %d PV, want the %d it had: it is immune to fire", now, hp)
	}
	a.wantSleeping(t, e, "after damage reduced to 0", "Mefit")
}

// skipCase is a creature Sleep passes over, seen by a table with an ogre the pool does not reach.
type skipCase struct {
	name, target, why string
	races             map[string]string
}

var sleepSkips = []skipCase{
	{name: "undead", target: "Zumbi", why: wordsUndead},
	{name: "charm immune", target: "Armadura", why: wordsCharmFree},
	{name: "Fey Ancestry", target: "Toren", why: wordsFeyAncestry, races: map[string]string{"Toren": "race:elf"}},
}

// skipTable is a table with the goblin, the case's creature and the ogre together, and everybody else far.
func skipTable(t *testing.T, c skipCase) (*armed, *playv1.Encounter) {
	t.Helper()
	a, e := spellTable(t, spellTableOptions{races: c.races, extra: []tableMonster{ogreExtra}})
	at := squares{"Pensantus": {1, 3}, "Capitão Goblin": {14, 8}, "Goblin": {7, 3}, "Ogro": {8, 4}, "Zumbi": {14, 0}, "Armadura": {17, 4}}
	at[c.target] = [2]int32{7, 4}
	a.stand(t, at)
	return a, e
}

// The pool is 7d8 = 56: the goblin (7) leaves 49, enough for the creature passed over, and the ogre (59) does not fit.
func TestTheMasterReadsWhySleepPassedOverACreature(t *testing.T) {
	t.Parallel()
	for _, c := range sleepSkips {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			a, e := skipTable(t, c)
			res := a.sleepOn(t, a.master, e, 2, "Goblin", c.target, "Ogro")
			a.wantSleeping(t, e, "after the cast", "Goblin")
			a.wantAwake(t, e, "after the cast", c.target, "Ogro")
			got := a.targetOf(t, e, res, c.target)
			if !notAffected(got) || got.GetNoEffectReasonMaster() != c.why {
				t.Errorf("%s = %v, %q; want not affected and %q", c.target, got.GetEffect().GetOutcome(), got.GetNoEffectReasonMaster(), c.why)
			}
			if left := a.targetOf(t, e, res, "Ogro").GetEffect().GetPoolLeft(); left != 49 {
				t.Errorf("pool left at the ogre = %d, want 49: a creature passed over spends nothing", left)
			}
		})
	}
}

func notAffected(r *playv1.SpellTargetResult) bool {
	return r.GetEffect().GetOutcome() == playv1.SpellEffectOutcome_SPELL_EFFECT_OUTCOME_NOT_AFFECTED
}

var bareNotAffected = &playv1.SpellEffectResult{Outcome: playv1.SpellEffectOutcome_SPELL_EFFECT_OUTCOME_NOT_AFFECTED}

// sameAnswer wants the caster's answer for the two targets equal but for the id, with nothing but "not affected".
func (a *armed) sameAnswer(t *testing.T, e *playv1.Encounter, res *playv1.CastSpellResponse, skipped, unreached string) {
	t.Helper()
	got := proto.CloneOf(a.targetOf(t, e, res, skipped))
	want := proto.CloneOf(a.targetOf(t, e, res, unreached))
	got.CombatantId, want.CombatantId = "", ""
	if !proto.Equal(got, want) || !proto.Equal(got.GetEffect(), bareNotAffected) {
		t.Errorf("the caster's player reads %v for %s and %v for %s; want both only not affected", got, skipped, want, unreached)
	}
}

// sameLine wants a player's log to tell the two targets apart by their names only.
func (a *armed) sameLine(t *testing.T, u *user, e *playv1.Encounter, skipped, unreached string) {
	t.Helper()
	lines := map[string]*playv1.CombatLogSpellTarget{}
	for _, tg := range spellEntry(t, a.log(t, u, e)).GetSpell().GetTargets() {
		line := proto.CloneOf(tg)
		line.TargetId, line.TargetLabel = "", ""
		lines[tg.GetTargetLabel()] = line
	}
	got, want := lines[skipped], lines[unreached]
	if got == nil || !proto.Equal(got, want) || !proto.Equal(got.GetEffect(), bareNotAffected) {
		t.Errorf("a player's log reads %v for %s and %v for %s; want both only not affected", got, skipped, want, unreached)
	}
}

func TestAPlayerReadsASkippedCreatureAsOneThePoolDidNotReach(t *testing.T) {
	t.Parallel()
	for _, c := range sleepSkips {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			a, e := skipTable(t, c)
			res := a.sleepOn(t, a.ana, e, 2, "Goblin", c.target, "Ogro")
			a.sameAnswer(t, e, res, c.target, "Ogro")
			for _, u := range []*user{a.ana, a.bia} {
				a.sameLine(t, u, e, c.target, "Ogro")
			}
			if c.target != "Toren" {
				a.sameLine(t, a.caio, e, c.target, "Ogro")
				return
			}
			for _, tg := range spellEntry(t, a.log(t, a.caio, e)).GetSpell().GetTargets() { // Toren's own player reads the trait
				if want := map[string]string{"Toren": c.why}[tg.GetTargetLabel()]; tg.GetNoEffectReason() != want {
					t.Errorf("Toren's player reads %q for %s, want %q", tg.GetNoEffectReason(), tg.GetTargetLabel(), want)
				}
			}
		})
	}
}

// wantNoReasonForTheOwner wants the master's log to say why the spell passed Toren over, and Toren's own player's none.
func (a *armed) wantNoReasonForTheOwner(t *testing.T, e *playv1.Encounter, why string) {
	t.Helper()
	for _, c := range []struct {
		u    *user
		want string
	}{{a.master, why}, {a.caio, ""}} {
		targets := spellEntry(t, a.log(t, c.u, e)).GetSpell().GetTargets()
		i := slices.IndexFunc(targets, func(tg *playv1.CombatLogSpellTarget) bool { return tg.GetTargetLabel() == "Toren" })
		if i < 0 || targets[i].GetNoEffectReason() != c.want {
			t.Errorf("the log's targets = %v, want %q on Toren", targets, c.want)
		}
	}
}

// Heroism's immunity is rewritten to the charmed one: no character of the table has it by its sheet.
func TestACharmImmuneCharactersPlayerReadsNoReason(t *testing.T) {
	t.Parallel()
	a, e := spellTable(t, spellTableOptions{})
	a.stand(t, squares{"Toren": {6, 3}, "Capitão Goblin": {14, 8}})
	a.mustAddEffect(t, e, heroismKey, []string{"Toren"}, nil)
	a.execSQL(t, `UPDATE combatant_states SET modifiers = '[{"kind":"condition_immunity","conditions":["condition:charmed"]}]' WHERE source_key = 'spell:heroism'`)
	a.sleepOn(t, a.ana, e, 9, "Toren")
	a.wantAwake(t, e, "after the cast", "Toren")
	a.wantNoReasonForTheOwner(t, e, wordsCharmFree)
}

func TestABlindedCharactersPlayerReadsNoReason(t *testing.T) {
	t.Parallel()
	a, e := sprayTable(t)
	a.stand(t, squares{"Goblin": {14, 0}})
	a.stand(t, squares{"Toren": {4, 3}}) // alone in the cone
	a.setConditions(t, e, "Toren", blindedC)
	a.spray(t, a.master, e, "Toren")
	a.wantNoReasonForTheOwner(t, e, wordsCannotSee)
}

// elfTable is spellTable with Toren an elf and Pensantus a half-elf, both with Fey Ancestry, next to the goblin.
func elfTable(t *testing.T) (*armed, *playv1.Encounter) {
	t.Helper()
	a, e := spellTable(t, spellTableOptions{races: map[string]string{"Toren": "race:elf", "Pensantus": "race:half-elf"}})
	a.stand(t, squares{"Pensantus": {6, 2}, "Toren": {6, 3}, "Goblin": {7, 3}, "Capitão Goblin": {14, 8}, "Zumbi": {14, 0}, "Armadura": {17, 4}})
	return a, e
}

// The 9th-level pool (168) would cover the goblin and both elves. Pensantus's player owns the half-elf and reads the trait's words
// about her own character, and nothing about Toren.
func TestAnElfsOwnPlayerReadsTheTraitAboutHerCharacterOnly(t *testing.T) {
	t.Parallel()
	a, e := elfTable(t)
	res := a.sleepOn(t, a.ana, e, 9, "Pensantus", "Toren", "Goblin")
	a.wantSleeping(t, e, "after the cast", "Goblin")
	a.wantAwake(t, e, "after the cast", "Pensantus", "Toren")
	for label, want := range map[string]string{"Pensantus": wordsFeyAncestry, "Toren": ""} {
		got := a.targetOf(t, e, res, label)
		if !notAffected(got) || got.GetNoEffectReasonMaster() != want {
			t.Errorf("%s = %v, %q; want not affected and %q", label, got.GetEffect().GetOutcome(), got.GetNoEffectReasonMaster(), want)
		}
	}
}

// Fey Ancestry is against magic that puts to sleep, not against unconsciousness: another source still works on an elf.
func TestAnotherSourceOfUnconsciousnessStillWorksOnAnElf(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		do   func(*testing.T, *armed, *playv1.Encounter)
		want func(*testing.T, *playv1.Encounter) bool
	}{
		"the master's condition": {
			do: func(t *testing.T, a *armed, e *playv1.Encounter) {
				t.Helper()
				a.setConditions(t, e, "Toren", unconsciousC)
			},
			want: func(t *testing.T, e *playv1.Encounter) bool {
				t.Helper()
				return hasCondition(e, t, "Toren", unconsciousC)
			},
		},
		"0 hit points": {
			do: func(t *testing.T, a *armed, _ *playv1.Encounter) {
				t.Helper()
				a.correct(t, a.toren, hpIs(0))
			},
			want: func(_ *testing.T, e *playv1.Encounter) bool {
				return combatantState(e, "Toren") == playv1.CombatantState_COMBATANT_STATE_DOWN
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, e := elfTable(t)
			a.sleepOn(t, a.ana, e, 9, "Pensantus", "Toren", "Goblin")
			a.wantAwake(t, e, "after Sleep", "Toren")
			tc.do(t, a, e)
			if !tc.want(t, a.get(t, a.master)) {
				t.Error("the elf did not fall unconscious by another source")
			}
		})
	}
}

// The trait is on an NPC's sheet and on a stat block too: the master reads a reason, a player only "not affected".
func TestSleepPassesOverAnNPCWithFeyAncestry(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		opts   spellTableOptions
		target string
		words  string // the master's reason; "" when any reason does
	}{
		"an elf NPC": {spellTableOptions{elfNPC: true}, "Elfo", wordsFeyAncestry},
		"a drow":     {spellTableOptions{extra: []tableMonster{drowExtra}}, "Drow", ""},
		"a drider":   {spellTableOptions{extra: []tableMonster{driderExtra}}, "Drider", ""},
	} {
		for _, viewer := range []string{"master", "player"} {
			t.Run(name+" for the "+viewer, func(t *testing.T) {
				t.Parallel()
				a, e := spellTable(t, tc.opts)
				a.stand(t, squares{"Pensantus": {1, 3}, "Capitão Goblin": {14, 8}, "Zumbi": {14, 0}, "Armadura": {17, 4}, "Goblin": {7, 3}, tc.target: {7, 4}})
				u := map[string]*user{"master": a.master, "player": a.ana}[viewer]
				got := a.targetOf(t, e, a.sleepOn(t, u, e, 9, "Goblin", tc.target), tc.target)
				a.wantAwake(t, e, "after the cast", tc.target)
				wantSkipReason(t, viewer, got, tc.words)
			})
		}
	}
}

func wantSkipReason(t *testing.T, viewer string, got *playv1.SpellTargetResult, words string) {
	t.Helper()
	why := got.GetNoEffectReasonMaster()
	switch {
	case !notAffected(got):
		t.Errorf("the %s reads %v, want not affected", viewer, got.GetEffect().GetOutcome())
	case viewer == "player" && why != "":
		t.Errorf("the player reads the reason %q", why)
	case viewer == "master" && (why == "" || (words != "" && why != words)):
		t.Errorf("the master reads %q, want %q", why, words)
	}
}

// sprayTable is a table with the goblin alone in Pensantus's cone.
func sprayTable(t *testing.T) (*armed, *playv1.Encounter) {
	t.Helper()
	a, e := spellTable(t, spellTableOptions{})
	a.stand(t, squares{"Goblin": {4, 3}, "Zumbi": {3, 8}, "Armadura": {9, 9}, "Capitão Goblin": {9, 8}})
	return a, e
}

// spray casts Color Spray on the targets, with the pool at its maximum (6d10 = 60).
func (a *armed) spray(t *testing.T, u *user, e *playv1.Encounter, labels ...string) *playv1.CastSpellResponse {
	t.Helper()
	a.h.roller.queue(10, 10, 10, 10, 10, 10)
	return a.mustCast(t, u, e, "Pensantus", colorSpray, slotOfLevel(1), a.at(t, labels...), poolInApp)
}

// wantSprayBlind wants the combatant blinded by one Color Spray effect.
func (a *armed) wantSprayBlind(t *testing.T, e *playv1.Encounter, when, label string) {
	t.Helper()
	a.wantEffects(t, e, when, label, colorSpray, 1)
	if !hasCondition(a.get(t, a.master), t, label, blindedC) {
		t.Errorf("%s: %s is not blinded", when, label)
	}
}

func TestColorSprayEndsAtTheStartOfTheCastersNextTurn(t *testing.T) {
	t.Parallel()
	a, e := sprayTable(t)
	a.spray(t, a.ana, e, "Goblin")
	a.wantSprayBlind(t, e, "after the cast", "Goblin")
	a.mustEndTurn(t, a.ana, a.get(t, a.master))
	now := a.endTurns(t, e, 2, func(cur *playv1.Encounter) {
		if !hasCondition(cur, t, "Goblin", blindedC) {
			t.Fatalf("the goblin could see again in round %d, before the caster's next turn", cur.GetRound())
		}
	})
	if hasCondition(now, t, "Goblin", blindedC) {
		t.Error("the goblin is still blind on the caster's next turn")
	}
	a.wantEffects(t, e, "on the caster's next turn", "Goblin", colorSpray, 0)
}

func TestDamageDoesNotEndColorSpray(t *testing.T) {
	t.Parallel()
	a, e := sprayTable(t)
	a.spray(t, a.ana, e, "Goblin")
	a.put(t, "Toren", 5, 3)
	a.passTo(t, e, "Toren")
	hit := a.mustAttack(t, a.caio, a.get(t, a.master), "Toren", battleaxe, "Goblin", withAdvantage)
	a.h.roller.queue(1)
	a.landHit(t, a.caio, e, hit, nil)
	a.wantSprayBlind(t, e, "after the damage", "Goblin")
}

// The Zumbi (22) is blinded and 38 are left; the Capitão (27), already blinded, and the Armadura (33), with no sight to lose, are
// passed over. The goblin is unconscious, with the lowest hit points: it comes first.
func TestColorSprayPassesOverTheUnconsciousAndThoseWhoCannotSee(t *testing.T) {
	t.Parallel()
	a, e := spellTable(t, spellTableOptions{})
	a.stand(t, squares{"Goblin": {4, 3}, "Capitão Goblin": {5, 3}, "Zumbi": {6, 3}, "Armadura": {5, 4}})
	a.setConditions(t, e, "Goblin", unconsciousC)
	a.setConditions(t, e, "Capitão Goblin", blindedC)
	res := a.spray(t, a.master, e, "Goblin", "Capitão Goblin", "Zumbi", "Armadura")
	a.wantSprayBlind(t, e, "after the cast", "Zumbi")
	for label, want := range map[string]struct {
		why  string
		left int32
	}{"Goblin": {"", 60}, "Capitão Goblin": {wordsCannotSee, 38}, "Armadura": {wordsCannotSee, 38}} {
		got := a.targetOf(t, e, res, label)
		if !notAffected(got) || got.GetNoEffectReasonMaster() != want.why || got.GetEffect().GetPoolLeft() != want.left {
			t.Errorf("%s = %v, reason %q, pool left %d; want passed over, %q and %d left",
				label, got.GetEffect().GetOutcome(), got.GetNoEffectReasonMaster(), got.GetEffect().GetPoolLeft(), want.why, want.left)
		}
		a.wantEffects(t, e, "after the cast", label, colorSpray, 0)
	}
}

func TestTheUndoOfAPoolSpellTakesEverythingBack(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		cast  func(*testing.T, *armed, *playv1.Encounter) *playv1.CastSpellResponse
		check func(*testing.T, *armed, *playv1.Encounter)
	}{
		"Sleep": {
			cast: func(t *testing.T, a *armed, e *playv1.Encounter) *playv1.CastSpellResponse {
				t.Helper()
				return a.sleepOn(t, a.ana, e, 1, "Goblin", "Zumbi")
			},
			check: func(t *testing.T, a *armed, e *playv1.Encounter) {
				t.Helper()
				a.wantSleeping(t, e, "after the cast", "Goblin")
				a.wantAwake(t, e, "after the cast", "Zumbi")
			},
		},
		"Color Spray": {
			cast: func(t *testing.T, a *armed, e *playv1.Encounter) *playv1.CastSpellResponse {
				t.Helper()
				return a.spray(t, a.ana, e, "Goblin", "Zumbi")
			},
			check: func(t *testing.T, a *armed, e *playv1.Encounter) {
				t.Helper()
				a.wantSprayBlind(t, e, "after the cast", "Goblin")
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, e := spellTable(t, spellTableOptions{})
			// The sphere and the cone hold the goblin and the zombie alone.
			a.stand(t, squares{"Goblin": {4, 3}, "Zumbi": {5, 3}, "Toren": {1, 6}, "Armadura": {14, 8}, "Capitão Goblin": {14, 0}})
			w := newUndoWatch(t, a)
			w.run(t, name, nil, func() {
				tc.cast(t, a, e)
				tc.check(t, a, e)
			})
		})
	}
}
