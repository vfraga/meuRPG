package play

import (
	"fmt"
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// Which roads that cast end Invisibility: a summon by CastSummon and a confirmed Revivify do,
// a feature's summon (no spell) and a refused cast do not. These tests need the database
// (MEURPG_TEST_DATABASE_URL).

// castsHeard counts the hints that the casts or the effects changed which the master got during do.
func (a *armed) castsHeard(t *testing.T, do func()) int {
	t.Helper()
	var n int
	for _, ev := range a.masterHeard(t, do) {
		if ev.GetSpellCastsChanged() != nil {
			n++
		}
	}
	return n
}

// encounterHeard counts the hints that the combat changed which the master got during do.
func (a *armed) encounterHeard(t *testing.T, do func()) int {
	t.Helper()
	var n int
	for _, ev := range a.masterHeard(t, do) {
		if ev.GetEncounterChanged() != nil {
			n++
		}
	}
	return n
}

// masterHeard is what the master's stream got during do.
func (a *armed) masterHeard(t *testing.T, do func()) []*playv1.WatchGameSessionResponse {
	t.Helper()
	w := a.master.watch(t, a.campaignID)
	w.ready(t)
	do()
	a.master.markCurrentMap(t, a.campaignID, a.mapID, w)
	return w.beforeMarker(t)
}

// written is what a write moves: the session's hint number, its events and the combat's revision.
func (a *armed) written(t *testing.T) string {
	t.Helper()
	var seq, events int64
	if err := a.h.pool.QueryRow(t.Context(), `
		SELECT sum(hint_seq)::BIGINT, (SELECT count(*) FROM session_events WHERE game_session_id IN (SELECT id FROM game_sessions WHERE campaign_id = $1))
		FROM game_sessions WHERE campaign_id = $1`, a.campaignID).Scan(&seq, &events); err != nil {
		t.Fatalf("read what was written: %v", err)
	}
	return fmt.Sprintf("hint %d, events %d, revision %d", seq, events, a.get(t, a.master).GetRevision())
}

// wantRows checks the rows of Invisibility on the character.
func (a *armed) wantRows(t *testing.T, c *charactersv1.Character, want int) {
	t.Helper()
	if n := a.effectRows(t, c.GetId(), veilKey); n != want {
		t.Errorf("%s has %d rows of Invisibility, want %d", c.GetName(), n, want)
	}
}

// newVeiledSummoner is newSummoners with a Pensantus who also has Invisibility, cast on himself.
func newVeiledSummoner(t *testing.T) (*armed, *playv1.OutsideCast) {
	t.Helper()
	spells := []string{findFamiliar, animateDead, veilKey}
	a := newArmedWith(t, func(a *armed) {
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:fighter", "race:human", 5,
			&rulesv1.AbilityScores{Strength: 16, Dexterity: 13, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 8}, []string{battleaxe}, nil)
		a.pens = a.ana.caster(t, a.campaignID, "Pensantus", "class:wizard", "race:gnome", 9,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 16, Wisdom: 10, Charisma: 8}, nil, []string{fireBolt}, spells, spells)
	})
	veil := a.mustCastOut(t, a.ana, a.pens, veilKey, slotOfLevel(2), false, []*charactersv1.Character{a.pens}).GetCast()
	a.wantRows(t, a.pens, 1)
	return a, veil
}

// A summon by CastSummon is a cast, with a slot or as a ritual: the invisibility ends, the
// concentration with it, the hint goes once and a retry says nothing again.
func TestASummonByCastSummonEndsInvisibility(t *testing.T) {
	t.Parallel()
	for name, edit := range map[string]func(*playv1.CastSummonRequest){
		"with a slot": func(r *playv1.CastSummonRequest) {
			r.SpellKey, r.Ritual, r.Slot = animateDead, false, slotOfLevel(3)
			r.Summon = &playv1.SummonChoice{CreatureKeys: []string{"monster:skeleton"}}
		},
		"as a ritual": func(*playv1.CastSummonRequest) {},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, veil := newVeiledSummoner(t)
			req := a.summonRequest(newKey())
			edit(req)
			call := func() {
				if _, err := a.callSummon(a.ana, req); err != nil {
					t.Fatalf("CastSummon() error = %v", err)
				}
			}
			if n := a.castsHeard(t, call); n != 1 {
				t.Errorf("the master heard %d hints of the casts, want 1", n)
			}
			a.wantRows(t, a.pens, 0)
			a.wantCastEnded(t, veil.GetId())
			if n := a.castsHeard(t, call); n != 0 {
				t.Errorf("a retry told %d hints of the casts, want none", n)
			}
		})
	}
}

// A CastSummon with no slot free casts nothing: the invisibility stays.
func TestARefusedCastSummonKeepsInvisibility(t *testing.T) {
	t.Parallel()
	a, _ := newVeiledSummoner(t)
	a.correct(t, a.pens, func(r *playv1.AdjustCharacterVitalsRequest) {
		r.SpellSlotsUsed = []*playv1.SpellSlotsUsed{{Level: 3, Used: 3}}
	})
	if _, err := a.castSummon(t, a.ana, a.pens, animateDead, slotOfLevel(3), 0, []string{"monster:skeleton"}); err == nil {
		t.Fatal("CastSummon() with no slot free succeeded")
	}
	a.wantRows(t, a.pens, 1)
}

// newVeiledVigil is newVigil with Brisa a wizard who casts Invisibility on Ilaria.
func newVeiledVigil(t *testing.T) (*armed, *playv1.OutsideCast) {
	t.Helper()
	a := newArmedWith(t, func(a *armed) {
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:fighter", "race:human", 4,
			&rulesv1.AbilityScores{Strength: 16, Dexterity: 13, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 8}, []string{battleaxe}, nil)
		a.pens = a.ana.ilaria(t, a.campaignID)
		a.bri = a.bia.caster(t, a.campaignID, "Brisa", "class:wizard", "race:human", 5,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 16, Wisdom: 10, Charisma: 8}, nil, []string{fireBolt},
			[]string{veilKey}, []string{veilKey})
	})
	if _, err := a.master.characters.MarkCharacterDead(t.Context(), connect.NewRequest(&charactersv1.MarkCharacterDeadRequest{CampaignId: a.campaignID, CharacterId: a.toren.GetId()})); err != nil {
		t.Fatalf("MarkCharacterDead() error = %v", err)
	}
	veil := a.mustCastOut(t, a.bia, a.bri, veilKey, slotOfLevel(2), false, []*charactersv1.Character{a.pens}).GetCast()
	a.wantRows(t, a.pens, 1)
	return a, veil
}

// askRevivify is Ilaria asking for Revivify on Toren.
func (a *armed) askRevivify(t *testing.T) *playv1.RevivifyRequest {
	t.Helper()
	req, err := a.ask(a.ana, a.pens, a.toren, newKey())
	if err != nil {
		t.Fatalf("RequestRevivify() error = %v", err)
	}
	return req
}

func TestAskingForRevivifyKeepsInvisibility(t *testing.T) {
	t.Parallel()
	a, _ := newVeiledVigil(t)
	a.askRevivify(t)
	a.wantRows(t, a.pens, 1)
}

func TestARevivifyTheMasterRefusesKeepsInvisibility(t *testing.T) {
	t.Parallel()
	a, _ := newVeiledVigil(t)
	req := a.askRevivify(t)
	if _, err := a.answerRevivify(t, a.master, req.GetId(), false, newKey()); err != nil {
		t.Fatalf("ConfirmRevivifyTime(false) error = %v", err)
	}
	a.wantRows(t, a.pens, 1)
}

// A confirmation the rules refuse (Toren's player made another character, RN-03) casts nothing.
func TestAConfirmationTheRulesRefuseKeepsInvisibility(t *testing.T) {
	t.Parallel()
	a, _ := newVeiledVigil(t)
	req := a.askRevivify(t)
	a.caio.hero(t, a.campaignID, "Nuvem", "class:fighter", "race:human", 1,
		&rulesv1.AbilityScores{Strength: 16, Dexterity: 13, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 8}, []string{battleaxe}, nil)
	_, err := a.answerRevivify(t, a.master, req.GetId(), true, newKey())
	wantCode(t, "ConfirmRevivifyTime with another living character", err, connect.CodeFailedPrecondition)
	a.wantRows(t, a.pens, 1)
}

// The confirmation casts the spell: the invisibility ends then, and the next fight starts with
// no advantage for the caster.
func TestAConfirmedRevivifyEndsInvisibility(t *testing.T) {
	t.Parallel()
	a, veil := newVeiledVigil(t)
	req := a.askRevivify(t)
	key := newKey()
	confirm := func() {
		if _, err := a.answerRevivify(t, a.master, req.GetId(), true, key); err != nil {
			t.Fatalf("ConfirmRevivifyTime(true) error = %v", err)
		}
	}
	if n := a.castsHeard(t, confirm); n != 1 {
		t.Errorf("the master heard %d hints of the casts, want 1", n)
	}
	a.wantRows(t, a.pens, 0)
	a.wantCastEnded(t, veil.GetId())
	if n := a.castsHeard(t, confirm); n != 0 {
		t.Errorf("a retry told %d hints of the casts, want none", n)
	}

	e := a.start(t, plan{
		npcs:     []*playv1.Participant{{CharacterId: a.goblin.GetId()}},
		npcRolls: []int{3},
		players:  map[string]int32{"Toren": 18, "Ilaria": 12, "Brisa": 1},
		reveal:   []string{"Goblin"},
		at:       map[string][2]int32{"Toren": {3, 3}, "Ilaria": {3, 4}, "Goblin": {4, 3}, "Brisa": {8, 8}},
	})
	a.wantVeil(t, "Ilaria", veilKey, false)
	e = a.passTo(t, e, "Ilaria")
	a.h.roller.queue(2)
	res := a.mustAttack(t, a.ana, e, "Ilaria", maceKey, "Goblin", inAppRoll)
	if got := res.GetRoll().GetMode(); got == playv1.RollMode_ROLL_MODE_ADVANTAGE {
		t.Errorf("Ilaria's attack after the cast = %v, want no advantage", got)
	}
}

// vigilFight starts the fight of the vigil with the players named, by their initiative.
func (a *armed) vigilFight(t *testing.T, players map[string]int32, at map[string][2]int32) *playv1.Encounter {
	t.Helper()
	return a.start(t, plan{
		npcs:     []*playv1.Participant{{CharacterId: a.goblin.GetId()}},
		npcRolls: []int{3},
		players:  players,
		reveal:   []string{"Goblin"},
		at:       at,
	})
}

// confirmInAFight confirms the request with the master's answer while Ilaria is in a fight: the invisibility is her
// combatant's by then, and ends there with its concentration. The combat is told once. A retry of the key writes nothing, and
// tells the combat again only when it has the target (again: 1), never for the caster alone (again: 0).
func (a *armed) confirmInAFight(t *testing.T, req *playv1.RevivifyRequest, again int) {
	t.Helper()
	key := newKey()
	confirm := func() {
		if _, err := a.answerRevivify(t, a.master, req.GetId(), true, key); err != nil {
			t.Fatalf("ConfirmRevivifyTime(true) error = %v", err)
		}
	}
	if n := a.encounterHeard(t, confirm); n != 1 {
		t.Errorf("the master heard %d hints of the combat, want 1", n)
	}
	a.wantVeil(t, "Ilaria", veilKey, false)
	if got := byLabel(t, a.get(t, a.master), "Brisa").GetConcentrationSpell(); got != "" {
		t.Errorf("Brisa concentrates on %q, want nothing: the spell holds nobody", got)
	}
	if n := a.encounterHeard(t, confirm); n != again {
		t.Errorf("a retry told %d hints of the combat, want %d", n, again)
	}
	before := a.written(t) // with no listener: the marker that ends one is a write of its own
	confirm()
	if after := a.written(t); after != before {
		t.Errorf("after a retry: %s, want %s", after, before)
	}
}

// The master answers when the caster and the target are in a fight.
func TestARevivifyConfirmedInAFightEndsInvisibility(t *testing.T) {
	t.Parallel()
	a, _ := newVeiledVigil(t)
	req := a.askRevivify(t)
	if _, err := a.master.characters.ReviveCharacter(t.Context(), connect.NewRequest(&charactersv1.ReviveCharacterRequest{
		CampaignId: a.campaignID, CharacterId: a.toren.GetId(), IdempotencyKey: newKey(),
	})); err != nil {
		t.Fatalf("ReviveCharacter() error = %v", err)
	}
	e := a.vigilFight(t, map[string]int32{"Toren": 18, "Ilaria": 12, "Brisa": 1},
		map[string][2]int32{"Toren": {3, 3}, "Ilaria": {3, 4}, "Goblin": {4, 3}, "Brisa": {8, 8}})
	a.dies(t, e, "Toren", a.toren)
	a.mustVeil(t, "Ilaria", veilKey)
	a.confirmInAFight(t, req, 1)
}

// The same with the target out of the fight: only the caster, standing or defeated in it, has effects there.
func TestARevivifyConfirmedWithOnlyTheCasterInAFight(t *testing.T) {
	t.Parallel()
	for name, defeated := range map[string]bool{"standing": false, "defeated": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, _ := newVeiledVigil(t)
			req := a.askRevivify(t)
			a.vigilFight(t, map[string]int32{"Ilaria": 12, "Brisa": 1},
				map[string][2]int32{"Ilaria": {3, 4}, "Goblin": {4, 3}, "Brisa": {8, 8}})
			if defeated {
				a.execSQL(t, `UPDATE combatants SET defeated = true WHERE id = $1`, a.id(t, "Ilaria"))
			}
			a.mustVeil(t, "Ilaria", veilKey)
			a.confirmInAFight(t, req, 0)
		})
	}
}

// newVeiledGuardian is newFeatureSummoners with Sálvia a wizard who casts Invisibility on the
// guardian.
func newVeiledGuardian(t *testing.T, castingTime ...*rulesv1.TableSpellCastingTime) *featureSummoners {
	t.Helper()
	f := newFeatureSummonersWith(t, func(a *armed) *charactersv1.Character {
		return a.bia.caster(t, a.campaignID, "Sálvia", "class:wizard", "race:human", 5,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 16, Wisdom: 10, Charisma: 8}, nil, []string{fireBolt},
			[]string{veilKey}, []string{veilKey})
	}, castingTime...)
	f.mustCastOut(t, f.bia, f.bri, veilKey, slotOfLevel(2), false, []*charactersv1.Character{f.gaia})
	f.wantRows(t, f.gaia, 1)
	return f
}

// castFeatureOutside is CastSpellOutsideCombat of the guardian's feature summon.
func (f *featureSummoners) castFeatureOutside(t *testing.T, opts *charactersv1.SummonSpellOptions, summon *playv1.SummonChoice) *playv1.OutsideCast {
	t.Helper()
	res, err := f.ana.casting.CastSpellOutsideCombat(t.Context(), connect.NewRequest(&playv1.CastSpellOutsideCombatRequest{
		CampaignId: f.campaignID, CasterCharacterId: f.gaia.GetId(), SpellKey: opts.GetSpellKey(), GrantedBy: opts.GetGrantedBy(),
		Summon: summon, IdempotencyKey: newKey(),
	}))
	if err != nil {
		t.Fatalf("CastSpellOutsideCombat() error = %v", err)
	}
	return res.Msg.GetCast()
}

// A feature's summon spends a use of its own and is no spell: the invisibility stays.
func TestAFeatureSummonKeepsInvisibilityOutsideACombat(t *testing.T) {
	t.Parallel()
	for name, cast := range map[string]func(*testing.T, *featureSummoners, *charactersv1.SummonSpellOptions){
		"CastSummon": func(t *testing.T, f *featureSummoners, opts *charactersv1.SummonSpellOptions) {
			t.Helper()
			if _, err := f.castFeature(t, f.ana, opts, 2); err != nil {
				t.Fatalf("CastSummon() error = %v", err)
			}
		},
		"CastSpellOutsideCombat": func(t *testing.T, f *featureSummoners, opts *charactersv1.SummonSpellOptions) {
			t.Helper()
			f.castFeatureOutside(t, opts, &playv1.SummonChoice{CreatureKeys: wolves(2)})
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newVeiledGuardian(t)
			cast(t, f, f.featureOptions(t))
			f.wantRows(t, f.gaia, 1)
		})
	}
}

// A feature's summon that takes a minute keeps it at the start and at the finish.
func TestALongFeatureSummonKeepsInvisibility(t *testing.T) {
	t.Parallel()
	f := newVeiledGuardian(t, &rulesv1.TableSpellCastingTime{Unit: rulesv1.CastingTimeUnit_CASTING_TIME_UNIT_MINUTE, Amount: 1})
	cast := f.castFeatureOutside(t, f.featureOptions(t), nil)
	f.wantRows(t, f.gaia, 1)
	if _, err := f.finish(t, f.master, cast.GetId(), func(r *playv1.ConfirmCastTimePassedRequest) {
		r.Summon = &playv1.SummonChoice{CreatureKeys: wolves(2)}
	}); err != nil {
		t.Fatalf("ConfirmCastTimePassed() error = %v", err)
	}
	f.wantRows(t, f.gaia, 1)
}

func TestAFeatureSummonKeepsInvisibilityInACombat(t *testing.T) {
	t.Parallel()
	f := newVeiledGuardian(t)
	opts := f.featureOptions(t)
	e := f.featureFight(t)
	f.mustVeil(t, "Pensantus", veilKey)
	f.h.roller.queue(4, 16)
	if _, err := f.cast(t, f.ana, e, "Pensantus", opts.GetSpellKey(), nil, nil, func(r *playv1.CastSpellRequest) {
		r.GrantedBy = opts.GetGrantedBy()
		r.Roll = &playv1.CastSpellRequest_RollInApp{RollInApp: true}
		r.Summon = &playv1.SummonChoice{CreatureKeys: wolves(2)}
	}); err != nil {
		t.Fatalf("CastSpell() error = %v", err)
	}
	f.wantVeil(t, "Pensantus", veilKey, true)
}
