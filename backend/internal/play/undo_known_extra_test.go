package play

import (
	"slices"
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/undotest"
)

// Snapshot scenarios (undoWatch) of three undos whose effect also shows in a later call.

// leftByACastWhoseWallHurtsAnNPCAtOnce is what the undo of TestUndoOfACastWhoseWallHurtsAnNPCAtOnce leaves.
var leftByACastWhoseWallHurtsAnNPCAtOnce = slices.Concat(
	deltaOf("+", "ana bia caio master", "", `log R1 EFFECT id=# Pensantus>Ogro key=spell:wall-of-fire effect=COMBAT_LOG_EFFECT_CHANGE_SAVE_FAILED/zone_cast`),
	deltaOf("+", "ana bia caio master", "combat.combatants[3].", `state=COMBATANT_STATE_HURT`),
	deltaOf("+", "db", "combatants[#].", `hp_current=34`),
	deltaOf("+", "db", "pending_damages[#].", `
		after_steps=<nil> | amount=25 | applied_amount=<nil> | attack_armor_class=<nil> | attack_key=effect | attack_total=<nil>
		attacker_id=<nil> | awaited_damage_type_key= | cast_id=<nil> | counted_dice=[] | critical=false | critical_max=0
		critical_max_rule=false | damage_type=damage-type:fire | dice_bonus=0 | dice_count=5 | dice_sides=8
		effect_source_key=spell:wall-of-fire | encounter_id=# | extra_dice=0 | faces[0]=5 | faces[1]=5 | faces[2]=5 | faces[3]=5
		faces[4]=5 | figure=<nil> | half=false | healing=false | landed_before=<nil> | part_rolls=[] | parts=[] | physical=false | roll_total=25
		savage_dice=0 | status=applied | steps=[] | taken=<nil> | target_id=# | trap_point_id=<nil>`),
	deltaOf("+", "master", "combat.combatants[3].", `hitPointsCurrent=34`),
	deltaOf("-", "ana bia caio master", "combat.combatants[3].", `state=COMBATANT_STATE_UNHURT`),
	deltaOf("-", "db", "combatants[#].", `hp_current=59`),
	deltaOf("-", "master", "combat.combatants[3].", `hitPointsCurrent=59`),
)

// The master lays a Wall of Fire with the ogre standing where it burns, and the ogre takes the
// damage at once. The undo of the cast takes the wall away and leaves the damage, with its line.
func TestUndoOfACastWhoseWallHurtsAnNPCAtOnce(t *testing.T) {
	t.Parallel()
	c := wallCave(t)
	c.wallFight(t)
	w := newUndoWatch(t, c.armed)
	before := hitPointsOf(t, c.armed, "Ogro")
	var after int32

	w.run(t, "a Wall of Fire laid on an NPC", leftByACastWhoseWallHurtsAnNPCAtOnce, func() {
		c.h.roller.queue(5, 5, 5, 5, 5, 5) // the ogre's Dexterity save, then 5d8
		if _, err := c.castArea(t, c.master, "Pensantus", wallOfFireKey, slotOfLevel(4), at(7, 8), nil, northWall(playv1.WallSide_WALL_SIDE_LEFT)); err != nil {
			t.Fatalf("CastSpell() as the master error = %v", err)
		}
		after = hitPointsOf(t, c.armed, "Ogro")
		if after >= before {
			t.Fatalf("the ogre has %d hit points after the cast, want fewer than %d", after, before)
		}
	})
	if got := hitPointsOf(t, c.armed, "Ogro"); got != after {
		t.Errorf("the ogre's hit points after the undo = %d, want the %d the wall left", got, after)
	}
}

// npcsBackAtALongRest are the NPCs the master's preview of a long rest names as recovering uses.
func npcsBackAtALongRest(t *testing.T, a *armed) []string {
	t.Helper()
	res, err := a.master.resource.GetRestPreview(t.Context(), connect.NewRequest(&playv1.GetRestPreviewRequest{CampaignId: a.campaignID, Kind: playv1.RestKind_REST_KIND_LONG}))
	if err != nil {
		t.Fatalf("GetRestPreview(long) error = %v", err)
	}
	var out []string
	for _, n := range res.Msg.GetNpcsBack() {
		out = append(out, n.GetName())
	}
	return out
}

// leftByACastThatSpentTheFirstSlotOfAHandMadeNPC is what the undo of TestUndoOfACastThatSpentTheFirstSlotOfAHandMadeNPC leaves.
var leftByACastThatSpentTheFirstSlotOfAHandMadeNPC = slices.Concat(
	deltaOf("+", "db", "", `npc_spell_use[.character_id=#,.creature_spent={},.slots_used.1=0]={}`),
	deltaOf("+", "db", "combatants[#].", `slots_used.1=0`),
	deltaOf("-", "db", "combatants[#].", `slots_used={}`),
)

// A hand-made Mage that has spent nothing casts Magic Missile with a slot, beside a hand-made
// Goblin that never casts. The undo of the cast leaves a count of zero, and the
// master's preview of a long rest names the Mage among those that recover something.
func TestUndoOfACastThatSpentTheFirstSlotOfAHandMadeNPC(t *testing.T) {
	t.Parallel()
	a, mage := handMadeMage(t)
	e := a.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: mage}, {CharacterId: a.goblin.GetId()}}, npcRolls: []int{1, 1},
		players: map[string]int32{"Toren": 18, "Pensantus": 10, "Brisa": 5},
		reveal:  []string{"Mago", "Goblin"},
		at:      map[string][2]int32{"Toren": {6, 5}, "Pensantus": {5, 5}, "Brisa": {5, 6}, "Mago": {7, 5}, "Goblin": {12, 8}},
	})
	e = a.passTo(t, e, "Mago")
	if got := a.storedUse(t, mage); got != "" {
		t.Fatalf("the NPC's count before the cast = %s, want none", got)
	}
	if got := npcsBackAtALongRest(t, a); len(got) != 0 {
		t.Fatalf("the NPCs a long rest gives something back to before the cast = %q, want none", got)
	}
	w := newUndoWatch(t, a)

	w.run(t, "the first slot a hand-made NPC spends", leftByACastThatSpentTheFirstSlotOfAHandMadeNPC, func() {
		a.mustCast(t, a.master, e, "Mago", magicMissileSpell, slotOfLevel(1), []*playv1.SpellTarget{darts(a, t, "Toren", 3)}, noCastRoll)
		if got := a.storedUse(t, mage); got != `{"1": 1}` {
			t.Fatalf("the NPC's count after the cast = %s, want one slot", got)
		}
	})
	if got := npcsBackAtALongRest(t, a); !slices.Equal(got, []string{"Mago"}) {
		t.Errorf("the NPCs a long rest gives something back to after the undo = %q, want the Mage, who spent nothing", got)
	}
}

// tallStance is the stance of stanceEffects that also raises the maximum hit points by 10.
func tallStance() []*rulesv1.TableEffect {
	return slices.Concat(stanceEffects("10", "dismiss"), []*rulesv1.TableEffect{
		{Type: "modifier", Target: "hp.max", Mode: "add", Value: "10", When: `active("postura")`},
	})
}

// storedHitPoints are the current hit points written for Toren, none when never set.
func (r *stanceRig) storedHitPoints(t *testing.T) []int32 {
	t.Helper()
	var out []int32
	rows, err := r.a.h.pool.Query(t.Context(), `SELECT hit_points_current FROM character_vitals WHERE character_id = $1 AND hit_points_current IS NOT NULL`, r.a.toren.GetId())
	if err != nil {
		t.Fatalf("Query(character_vitals) error = %v", err)
	}
	defer rows.Close()
	for rows.Next() {
		var hp int32
		if err := rows.Scan(&hp); err != nil {
			t.Fatalf("Scan() error = %v", err)
		}
		out = append(out, hp)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("character_vitals rows error = %v", err)
	}
	return out
}

// hitPointsOfToren are Toren's current and maximum hit points.
func (r *stanceRig) hitPointsOfToren(t *testing.T) [2]int32 {
	t.Helper()
	v := r.a.vitals(t, r.a.toren)
	return [2]int32{v.GetHitPointsCurrent(), v.GetHitPointsMax()}
}

// leftByDamageThatFirstSetTheHitPoints is what the undo of TestUndoOfDamageThatFirstSetTheHitPoints leaves.
var leftByDamageThatFirstSetTheHitPoints = slices.Concat(
	deltaOf("+", "db", "character_vitals[#].", `
		armor_class_base=<nil> | armor_class_min=<nil> | attunement_open=false | death_failures=0 | death_successes=0 | exhaustion_level=0 | familiar_sight_conditions=[]
		familiar_sight_creature_id=<nil> | familiar_sight_in_combat=false | hit_dice_used=0 | hit_dice_used_by_die={}
		hit_points_current=44 | hit_points_max_bonus=0 | hit_points_temporary=0 | pact_slots_used=0 | prepare_open=false | resources_used={}
		spell_slots_created=[] | spell_slots_used[0]=0 | spell_slots_used[1]=0 | spell_slots_used[2]=0 | spell_slots_used[3]=0
		spell_slots_used[4]=0 | spell_slots_used[5]=0 | spell_slots_used[6]=0 | spell_slots_used[7]=0 | spell_slots_used[8]=0`),
)

// Toren, whose hit points were never set, takes a damage. Its undo stores the number that was his
// maximum: when a table state raises the maximum he is short of full, and a second Toren with no
// damage and no undo is full.
func TestUndoOfDamageThatFirstSetTheHitPoints(t *testing.T) {
	t.Parallel()
	r := newStanceRig(t, tallStance())
	// Not newUndoWatch: it writes every character's hit points, and this case needs Toren's never set.
	w := &undoWatch{a: r.a, names: undotest.NewNames()}
	e := r.a.passTo(t, r.a.get(t, r.a.master), "Goblin")
	id := r.a.mustAttack(t, r.a.master, e, "Goblin", sword, "Toren", d20(20)).GetPendingDamage().GetId()
	r.a.h.roller.queue(1, 1)
	r.a.mustDamage(t, r.a.master, e, id, inAppDamage)
	if got := r.storedHitPoints(t); len(got) != 0 {
		t.Fatalf("Toren's stored hit points before the damage = %v, want never set", got)
	}
	before := r.hitPointsOfToren(t)

	w.run(t, "the first damage to a character", leftByDamageThatFirstSetTheHitPoints, func() {
		if _, err := r.a.settle(t, r.a.master, e, id, true); err != nil {
			t.Fatalf("ApplyPendingDamage() error = %v", err)
		}
		if got := r.hitPointsOfToren(t); got[0] >= before[0] || got[0] == 0 {
			t.Fatalf("Toren's hit points after the damage = %v, want hurt and standing (before %v)", got, before)
		}
	})
	if _, err := r.a.settle(t, r.a.master, e, id, false); err != nil {
		t.Fatalf("discarding the damage error = %v", err)
	}
	r.a.passTo(t, r.a.get(t, r.a.master), "Toren")
	r.mustToggle(t, stanceName, false)
	if got := r.hitPointsOfToren(t); got != [2]int32{44, 54} {
		t.Errorf("Toren's current and maximum hit points with the state on = %v, want 44 of 54: short of full", got)
	}

	control := newStanceRig(t, tallStance())
	control.mustToggle(t, stanceName, false)
	if got := control.hitPointsOfToren(t); got != [2]int32{54, 54} {
		t.Errorf("the undamaged Toren's current and maximum hit points with the state on = %v, want 54 of 54", got)
	}
}
