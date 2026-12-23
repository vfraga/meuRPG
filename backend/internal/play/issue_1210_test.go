package play

import (
	"strings"
	"testing"

	"connectrpc.com/connect"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/play/rulewarn"
)

// #1210: a spell attack may take its own caster as the target. SRD 5.1, Spellcasting, "Targeting Yourself": a spell
// whose target is "a creature" may be aimed at the caster unless it names a hostile creature or one other than the caster.
// Fire Bolt and Guiding Bolt say only "a creature", so the caster is a target they can take, and the attack is rolled
// against the caster's own armor class. A weapon attack on oneself is a different matter and stays refused. These tests
// need the database (MEURPG_TEST_DATABASE_URL), except TestIssue1210_ACasterOnlyAttackSpellWithNoTargetIsRefusedNotAimed (aimAtCaster), which needs none.

// ownTargetTable is a sorcerer (Pensantus, Fire Bolt), a cleric (Brisa, Guiding Bolt) and a fighter (Toren, a battleaxe)
// in the usual start of threeAndAGoblin: Toren, Pensantus, the goblin, then Brisa.
func ownTargetTable(t *testing.T) (*armed, *playv1.Encounter) {
	t.Helper()
	a := newArmedWith(t, func(a *armed) {
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:fighter", "race:human", 2,
			&rulesv1.AbilityScores{Strength: 16, Dexterity: 13, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 8}, []string{battleaxe}, nil)
		a.pens = a.ana.caster(t, a.campaignID, "Pensantus", "class:sorcerer", "race:human", 3,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 10, Wisdom: 10, Charisma: 16}, nil,
			[]string{fireBolt}, []string{magicMissileSpell, shieldSpell}, nil)
		a.bri = a.bia.caster(t, a.campaignID, "Brisa", "class:cleric", "race:human", 3,
			&rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 14, Intelligence: 10, Wisdom: 16, Charisma: 8}, []string{maceKey},
			nil, nil, []string{guidingBolt})
	})
	e := a.threeAndAGoblin(t)
	return a, e
}

// armorClassOf is the armor class the master reads on a combatant.
func (a *armed) armorClassOf(t *testing.T, label string) int32 {
	t.Helper()
	return byLabel(t, a.get(t, a.master), label).GetArmorClass()
}

// A sorcerer rolls Fire Bolt at its own character: the roll is made against its own armor class (on main:
// invalid_argument, "an attacker cannot be its own target").
func TestIssue1210_FireBoltAtItsOwnCaster(t *testing.T) {
	t.Parallel()
	a, _ := ownTargetTable(t)
	e := a.turnOf(t, "Pensantus")
	res, err := a.attack(t, a.ana, e, "Pensantus", fireBolt, "Pensantus", d20(15))
	if err != nil {
		t.Fatalf("Fire Bolt at its own caster error = %v, want the attack rolled", err)
	}
	// Only the master reads the armor class the roll was compared with (RN-20): its log entry of the attack.
	entry := a.logEntryWith(t, a.master, e, func(en *playv1.CombatLogEntry) bool { return en.GetAttackRoll() != nil && en.TargetArmorClass != nil })
	if entry == nil {
		t.Fatalf("the master's log has no attack roll with an armor class")
	}
	if got, want := entry.GetTargetArmorClass(), a.armorClassOf(t, "Pensantus"); got != want {
		t.Errorf("the roll is against armor class %d, want the caster's own %d", got, want)
	}
	if res.GetRoll().GetD20() == nil {
		t.Errorf("no d20 in the roll: %v", res.GetRoll())
	}
}

// A cleric casts Guiding Bolt at itself: the attack is rolled against its own armor class (on main: invalid_argument,
// "a spell attack is not aimed at its caster").
func TestIssue1210_GuidingBoltAtItsOwnCaster(t *testing.T) {
	t.Parallel()
	a, _ := ownTargetTable(t)
	e := a.turnOf(t, "Brisa")
	res, err := a.cast(t, a.bia, e, "Brisa", guidingBolt, slotOfLevel(1), a.at(t, "Brisa"), d20Face(15))
	if err != nil {
		t.Fatalf("Guiding Bolt at its own caster error = %v, want the attack rolled", err)
	}
	got := a.targetOf(t, e, res, "Brisa")
	if got.GetAttackRoll() == nil || got.GetOutcome() == playv1.AttackOutcome_ATTACK_OUTCOME_UNSPECIFIED {
		t.Errorf("the cast's result for the caster = %v, want an attack roll and an outcome", got)
	}
	if used := usedSlots(a.vitals(t, a.bri), 1); used != 1 {
		t.Errorf("1st-level slots used = %d, want 1", used)
	}
}

// The turn options list the caster among the targets of its Fire Bolt row, and the other creatures stay listed.
func TestIssue1210_TheCasterIsListedAsATargetOfItsFireBolt(t *testing.T) {
	t.Parallel()
	a, _ := ownTargetTable(t)
	e := a.turnOf(t, "Pensantus")
	opts := a.mustOptions(t, a.ana, e, "Pensantus")
	if targetOf(opts, fireBolt, "Goblin") == nil {
		t.Fatalf("Fire Bolt lists no goblin: %v", opts.GetAttackTargets())
	}
	if tg := targetOf(opts, fireBolt, "Pensantus"); tg == nil || tg.GetUntargetable() {
		t.Errorf("Fire Bolt's target for the caster = %v, want a listed, targetable row", tg)
	}
}

// Contrast: a weapon attack at its own wielder stays refused (the SRD says nothing of striking oneself).
func TestIssue1210_AWeaponAttackAtItsWielderStaysRefused(t *testing.T) {
	t.Parallel()
	a, e := ownTargetTable(t)
	_, err := a.attack(t, a.caio, e, "Toren", battleaxe, "Toren", d20(15))
	wantCode(t, "a battleaxe attack at its wielder", err, connect.CodeInvalidArgument)
}

// A spell that reaches its caster alone and makes an attack roll is not aimed at its caster by itself, and a cast that
// names nobody is refused with the usual reason; a spell with no attack roll still is aimed at its caster. Naming the
// caster is allowed. These checks need no database.
func TestIssue1210_ACasterOnlyAttackSpellWithNoTargetIsRefusedNotAimed(t *testing.T) {
	t.Parallel()
	caster := playdb.Combatant{ID: "c"}
	attackSpell := link.Spell{CasterOnly: true, AttackType: "ranged"}
	plainSpell := link.Spell{CasterOnly: true}

	f := &castFlow{caster: caster, sp: attackSpell}
	f.aimAtCaster()
	if len(f.targs) != 0 || len(f.targets) != 0 {
		t.Errorf("an attack spell with no target was aimed at its caster: %v", f.targs)
	}
	f = &castFlow{caster: caster, sp: plainSpell}
	f.aimAtCaster()
	if len(f.targs) != 1 || f.targs[0].ID != caster.ID {
		t.Errorf("a spell with no attack roll was not aimed at its caster: %v", f.targs)
	}

	err := checkTargetCount(&rulewarn.Collector{}, combatViewer{}, attackSpell, caster, nil, nil, 0, 1)
	wantCode(t, "a caster-only attack spell with no target", err, connect.CodeInvalidArgument)
	if err == nil || !strings.Contains(err.Error(), "needs a target") {
		t.Errorf("error = %v, want the reason \"this spell needs a target\"", err)
	}
	if err := checkTargetCount(&rulewarn.Collector{}, combatViewer{}, attackSpell, caster, []playdb.Combatant{caster}, nil, 0, 1); err != nil {
		t.Errorf("a caster-only attack spell that names its caster = %v, want it taken", err)
	}
	if err := checkTargetCount(&rulewarn.Collector{}, combatViewer{}, plainSpell, caster, nil, nil, 0, 1); err != nil {
		t.Errorf("a caster-only spell with no attack roll and no target = %v, want it taken", err)
	}
}
