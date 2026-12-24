package play

import (
	"testing"

	"connectrpc.com/connect"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// An always-on spell_modifier bonus_damage of a table feature on cantrips, mostly on the ones that roll to hit
// (RollAttack). The names are invented.

// cantripCaster is who Pensantus is in newCantripTable.
type cantripCaster struct {
	class       string
	subLevel    int32 // the class level that gives the subclass
	level       int32
	raceKey     string
	cantripKeys []string
	bonusType   string // the damage type of the feature's bonus; empty is the cantrip's own
	dieSides    int32  // the bonus is one die of these sides; 0 is the fixed 3
	fighter     int32  // levels of Fighter he has besides (Action Surge at 2)
}

var (
	focusWizard  = cantripCaster{class: "class:wizard", subLevel: 2, level: 3, raceKey: "race:gnome", cantripKeys: []string{fireBolt, acidSplash}}
	focusWarlock = cantripCaster{class: "class:warlock", subLevel: 1, level: 5, raceKey: "race:human", cantripKeys: []string{blast}}
)

// bonus is the feature's effect: 3 fixed, or a die.
func (who cantripCaster) bonus() *rulesv1.TableEffect {
	e := &rulesv1.TableEffect{Type: "spell_modifier", AppliesTo: rules.SpellAppliesCantrip, SpellChange: rules.SpellChangeBonusDamage, Value: "3", DamageType: who.bonusType}
	if who.dieSides > 0 {
		e.Value, e.Dice, e.DiceSides = "", "1", who.dieSides
	}
	return e
}

// newCantripTable makes Pensantus with a table subclass whose feature adds 3 to the damage of his cantrips, always on.
func newCantripTable(t *testing.T, who cantripCaster) *armed {
	t.Helper()
	return newArmedWith(t, func(a *armed) {
		sub := &rulesv1.TableSubclass{
			NamePt: "Guardião do Foco", ClassKey: who.class, DescPt: []string{"Focos."},
			Levels: []*rulesv1.TableSubclassLevel{{Level: who.subLevel, Features: []*rulesv1.TableFeature{{
				NamePt: "Foco Ardente", DescPt: []string{"Opção de magia."},
				Effects: []*rulesv1.TableEffect{who.bonus()},
			}}}},
		}
		res, err := a.master.table.CreateTableEntry(t.Context(), connect.NewRequest(&rulesv1.CreateTableEntryRequest{
			CampaignId: a.campaignID, Body: &rulesv1.CreateTableEntryRequest_TableSubclass{TableSubclass: sub},
		}))
		if err != nil {
			t.Fatalf("CreateTableEntry() error = %v", err)
		}
		a.toren = a.caio.hero(t, a.campaignID, "Toren", "class:fighter", "race:human", 2, abilities(16, 13, 14, 10, 8), []string{battleaxe}, nil)
		cl := classLevel(who.class, who.level, res.Msg.GetEntry().GetKey())
		sheet := &charactersv1.CharacterSheet{Content: &charactersv1.CharacterSheet_Full{Full: &charactersv1.FullSheet{
			BaseScores: &rulesv1.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 16, Wisdom: 10, Charisma: 16},
			RaceKey:    who.raceKey, Classes: []*charactersv1.ClassLevel{cl}, CantripKeys: who.cantripKeys,
		}}}
		if who.fighter > 0 {
			full := sheet.GetFull()
			full.Classes = append(full.Classes, &charactersv1.ClassLevel{ClassKey: "class:fighter", Level: who.fighter})
		}
		made, err := a.ana.characters.CreateCharacter(t.Context(), connect.NewRequest(&charactersv1.CreateCharacterRequest{
			CampaignId: a.campaignID, Kind: charactersv1.CharacterKind_CHARACTER_KIND_PLAYER, Name: "Pensantus", Sheet: sheet,
		}))
		if err != nil {
			t.Fatalf("CreateCharacter(Pensantus) error = %v", err)
		}
		a.pens = made.Msg.GetCharacter()
		a.bri = a.bia.hero(t, a.campaignID, "Brisa", "class:fighter", "race:human", 2, abilities(10, 16, 14, 10, 8), []string{rapier}, nil)
	})
}

// focusFight starts with Pensantus on turn and the Capitão (CA 18, 27 hit points) in sight, 30 ft away, nobody next to him.
func (a *armed) focusFight(t *testing.T) *playv1.Encounter {
	t.Helper()
	return a.start(t, plan{
		npcs:     []*playv1.Participant{{CharacterId: a.capitao.GetId(), Hidden: new(false)}},
		npcRolls: []int{1},
		players:  map[string]int32{"Pensantus": 20, "Toren": 15, "Brisa": 10},
		at:       map[string][2]int32{"Pensantus": {10, 3}, "Capitão Goblin": {4, 3}, "Toren": {3, 8}, "Brisa": {8, 8}},
	})
}

// loggedDamage is the damage amount of each of Pensantus's attacks in the log, in the log's order.
func (a *armed) loggedDamage(t *testing.T, e *playv1.Encounter) []int32 {
	t.Helper()
	var out []int32
	for _, r := range a.log(t, a.master, e).GetRounds() {
		for _, en := range r.GetEntries() {
			if en.GetKind() == playv1.CombatLogKind_COMBAT_LOG_KIND_ATTACK && en.GetActorLabel() == "Pensantus" {
				out = append(out, en.GetDamage().GetAmount())
			}
		}
	}
	return out
}

func wantPendingWithBonus(t *testing.T, p *playv1.PendingDamage, dice int32) {
	t.Helper()
	if p.GetDiceCount() != dice || p.GetDiceSides() != 10 || p.GetBonus() != 3 {
		t.Fatalf("pending damage = %dd%d%+d, want %dd10+3", p.GetDiceCount(), p.GetDiceSides(), p.GetBonus(), dice)
	}
}

func wantRolledWithBonus(t *testing.T, p *playv1.PendingDamage, amount int32) {
	t.Helper()
	if p.GetAmount() != amount || p.GetRoll().GetModifier() != 3 || p.GetRoll().GetTotal() != amount {
		t.Fatalf("damage = %d (roll %v), want %d with a modifier of 3", p.GetAmount(), p.GetRoll(), amount)
	}
}

func TestACantripsAttackLineAndTurnOptionsCarryTheAlwaysOnBonus(t *testing.T) {
	t.Parallel()
	g := newCantripTable(t, focusWizard)
	e := g.focusFight(t)
	var sheet *rulesv1.Attack
	for _, at := range g.pens.GetDerived().GetAttacks() {
		if at.GetKey() == fireBolt {
			sheet = at
		}
	}
	option := attackOption(g.mustOptions(t, g.ana, e, "Pensantus"), fireBolt).GetAttack()
	for name, at := range map[string]*rulesv1.Attack{"the sheet's line": sheet, "the turn's option": option} {
		d := at.GetDamageDice()
		if at.GetDamage() != "1d10+3" || d.GetCount() != 1 || d.GetSides() != 10 || d.GetBonus() != 3 || at.GetSpellDice() != "1d10" {
			t.Errorf("%s: damage %q (dice %v, spell dice %q), want 1d10+3 and plain dice 1d10", name, at.GetDamage(), d, at.GetSpellDice())
		}
	}
}

func TestAFireBoltHitAddsTheAlwaysOnBonus(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name        string
		face        int32
		outcome     playv1.AttackOutcome
		dice        int32
		queued      []int
		roll        func(*playv1.RollDamageRequest)
		amount      int32
		refusedSums []int32 // typed sums outside the dice alone
	}{
		{"rolled in the app", 15, hit, 1, []int{4}, inAppDamage, 7, nil},
		{"typed dice", 15, hit, 1, nil, typedDamage(6), 9, []int32{0, 11}},
		{"a critical rolled in the app", 20, crit, 2, []int{4, 6}, inAppDamage, 13, nil},
		{"a critical with typed dice", 20, crit, 2, nil, typedDamage(12), 15, []int32{1, 21}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := newCantripTable(t, focusWizard)
			e := g.focusFight(t)
			pending := wantHit(t, tc.name, g.mustAttack(t, g.ana, e, "Pensantus", fireBolt, "Capitão Goblin", d20(tc.face)), tc.outcome)
			wantPendingWithBonus(t, pending, tc.dice)
			for _, sum := range tc.refusedSums {
				if _, err := g.damage(t, g.ana, e, pending.GetId(), typedDamage(sum)); connect.CodeOf(err) != connect.CodeInvalidArgument {
					t.Errorf("typed_sum %d = %v, want invalid_argument", sum, err)
				}
			}
			g.h.roller.queue(tc.queued...)
			wantRolledWithBonus(t, g.mustDamage(t, g.ana, e, pending.GetId(), tc.roll).GetPendingDamage(), tc.amount)
			if got := g.loggedDamage(t, e); len(got) != 1 || got[0] != tc.amount {
				t.Errorf("logged damage = %v, want [%d]", got, tc.amount)
			}
			if cur, _, _ := g.hp(t, "Capitão Goblin"); cur != 27-tc.amount {
				t.Errorf("the Capitão has %d PV, want %d", cur, 27-tc.amount)
			}
		})
	}
}

// Under "maximum plus a roll" the die's maximum is kept and the bonus is added once, not doubled.
func TestACriticalOfMaximumPlusARollKeepsTheBonusOnce(t *testing.T) {
	t.Parallel()
	g := newCantripTable(t, focusWizard)
	g.setRules(t, criticalIs(maxRoll))
	e := g.focusFight(t)
	pending := wantHit(t, "fire bolt", g.mustAttack(t, g.ana, e, "Pensantus", fireBolt, "Capitão Goblin", d20(20)), crit)
	wantCritical(t, "fire bolt", pending, playv1.CriticalDamageRule_CRITICAL_DAMAGE_RULE_MAX_PLUS_ROLL, 1, 10)
	g.h.roller.queue(4)
	wantRolled(t, "fire bolt", g.mustDamage(t, g.ana, e, pending.GetId(), inAppDamage).GetPendingDamage(), 17, []int32{4}, 13)
}

func TestEveryEldritchBlastBeamAddsTheAlwaysOnBonus(t *testing.T) {
	t.Parallel()
	g := newCantripTable(t, focusWarlock)
	e := g.focusFight(t)
	for _, face := range []int32{4, 5} {
		pending := wantHit(t, "beam", g.mustAttack(t, g.ana, e, "Pensantus", blast, "Capitão Goblin", d20(15)), hit)
		wantPendingWithBonus(t, pending, 1)
		g.h.roller.queue(int(face))
		wantRolledWithBonus(t, g.mustDamage(t, g.ana, e, pending.GetId(), inAppDamage).GetPendingDamage(), face+3)
	}
	if cur, _, _ := g.hp(t, "Capitão Goblin"); cur != 27-7-8 {
		t.Errorf("the Capitão has %d PV, want %d", cur, 27-7-8)
	}
}

func TestEveryEldritchBlastBeamAddsAPartOfAnotherType(t *testing.T) {
	t.Parallel()
	who := focusWarlock
	who.bonusType = "damage-type:cold"
	g := newCantripTable(t, who)
	e := g.focusFight(t)
	for _, face := range []int32{4, 5} {
		pending := wantHit(t, "beam", g.mustAttack(t, g.ana, e, "Pensantus", blast, "Capitão Goblin", d20(15)), hit)
		if p := pending.GetParts(); len(p) != 2 || p[1].GetFlat() != 3 || pending.GetBonus() != 0 {
			t.Fatalf("pending damage = %v, want the force dice and a cold part of 3", pending)
		}
		g.h.roller.queue(int(face))
		if got := g.mustDamage(t, g.ana, e, pending.GetId(), inAppDamage).GetPendingDamage().GetAmount(); got != face+3 {
			t.Errorf("damage = %d, want %d", got, face+3)
		}
	}
	if cur, _, _ := g.hp(t, "Capitão Goblin"); cur != 27-7-8 {
		t.Errorf("the Capitão has %d PV, want %d", cur, 27-7-8)
	}
}

func TestTypedDiceOfACantripsHitLeaveTheBonusPartFixed(t *testing.T) {
	t.Parallel()
	g := newCantripTable(t, coldFocus)
	e := g.focusFight(t)
	pending := wantHit(t, "fire bolt", g.mustAttack(t, g.ana, e, "Pensantus", fireBolt, "Capitão Goblin", d20(15)), hit)
	if _, err := g.damage(t, g.ana, e, pending.GetId(), typedParts(&playv1.TypedPart{PartKey: partWeapon, Sum: 11})); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Errorf("a typed 11 on a d10 = %v, want invalid_argument", err)
	}
	rolled := g.mustDamage(t, g.ana, e, pending.GetId(), typedParts(&playv1.TypedPart{PartKey: partWeapon, Sum: 6})).GetPendingDamage()
	if rolled.GetAmount() != 9 {
		t.Errorf("damage = %d, want the 6 typed and 3 of cold", rolled.GetAmount())
	}
}

// The options of table features are a player's: an NPC with a full sheet of the same subclass has the plain line,
// the plain roll and the plain cast.
func TestAnNPCOfTheSameSubclassGetsNoAlwaysOnBonus(t *testing.T) {
	t.Parallel()
	g := newCantripTable(t, focusWizard)
	made, err := g.master.characters.CreateCharacter(t.Context(), connect.NewRequest(&charactersv1.CreateCharacterRequest{
		CampaignId: g.campaignID, Kind: charactersv1.CharacterKind_CHARACTER_KIND_ENEMY, Name: "Nádia", Sheet: g.pens.GetSheet(),
	}))
	if err != nil {
		t.Fatalf("CreateCharacter(Nádia) error = %v", err)
	}
	npc := made.Msg.GetCharacter()
	preview, err := g.master.characters.PreviewCharacter(t.Context(), connect.NewRequest(&charactersv1.PreviewCharacterRequest{
		CampaignId: g.campaignID, CharacterId: npc.GetId(), Sheet: npc.GetSheet(),
	}))
	if err != nil {
		t.Fatalf("PreviewCharacter(Nádia) error = %v", err)
	}
	wantPlainLines(t, "the sheet", npc.GetDerived().GetAttacks())
	wantPlainLines(t, "the preview", preview.Msg.GetDerived().GetAttacks())

	e := g.start(t, plan{
		npcs:     []*playv1.Participant{{CharacterId: npc.GetId(), Hidden: new(false)}, {CharacterId: g.capitao.GetId(), Hidden: new(false)}},
		npcRolls: []int{20, 1},
		players:  map[string]int32{"Pensantus": 10, "Toren": 8, "Brisa": 5},
		at:       map[string][2]int32{"Nádia": {10, 3}, "Capitão Goblin": {4, 3}, "Pensantus": {10, 8}, "Toren": {3, 8}, "Brisa": {8, 8}},
	})
	option := attackOption(g.mustOptions(t, g.master, e, "Nádia"), fireBolt).GetAttack()
	wantPlainLines(t, "the turn's option", []*rulesv1.Attack{option})

	pending := wantHit(t, "fire bolt", g.mustAttack(t, g.master, e, "Nádia", fireBolt, "Capitão Goblin", d20(15)), hit)
	g.h.roller.queue(4)
	if got := g.mustDamage(t, g.master, e, pending.GetId(), inAppDamage).GetPendingDamage(); got.GetAmount() != 4 || got.GetRoll().GetModifier() != 0 {
		t.Errorf("damage = %v, want a plain 4", got)
	}
}

// wantPlainLines checks that no line of the cantrips carries the option.
func wantPlainLines(t *testing.T, where string, attacks []*rulesv1.Attack) {
	t.Helper()
	plain := map[string]string{fireBolt: "1d10", acidSplash: "1d6"}
	for _, at := range attacks {
		if want, ok := plain[at.GetKey()]; ok && (at.GetDamage() != want || len(at.GetBonusParts()) != 0) {
			t.Errorf("%s: %s = %q with parts %v, want a plain %s", where, at.GetKey(), at.GetDamage(), at.GetBonusParts(), want)
		}
	}
}

func TestAnNPCsCastGetsNoAlwaysOnBonus(t *testing.T) {
	t.Parallel()
	g := newCantripTable(t, focusWizard)
	made, err := g.master.characters.CreateCharacter(t.Context(), connect.NewRequest(&charactersv1.CreateCharacterRequest{
		CampaignId: g.campaignID, Kind: charactersv1.CharacterKind_CHARACTER_KIND_ENEMY, Name: "Nádia", Sheet: g.pens.GetSheet(),
	}))
	if err != nil {
		t.Fatalf("CreateCharacter(Nádia) error = %v", err)
	}
	e := g.start(t, plan{
		npcs:     []*playv1.Participant{{CharacterId: made.Msg.GetCharacter().GetId(), Hidden: new(false)}, {CharacterId: g.capitao.GetId(), Hidden: new(false)}},
		npcRolls: []int{20, 1},
		players:  map[string]int32{"Pensantus": 10, "Toren": 8, "Brisa": 5},
		at:       map[string][2]int32{"Nádia": {10, 3}, "Capitão Goblin": {4, 3}, "Pensantus": {10, 8}, "Toren": {3, 8}, "Brisa": {8, 8}},
	})
	g.h.roller.queue(2) // the Capitão's save
	cast := g.mustCast(t, g.master, e, "Nádia", acidSplash, nil, g.at(t, "Capitão Goblin"), noCastRoll)
	if p := pendingOf(cast, "damage-type:acid"); p == nil || p.GetDiceCount() != 1 || p.GetDiceSides() != 6 || p.GetBonus() != 0 {
		t.Fatalf("pending damages = %v, want one plain 1d6 of acid", cast.GetCast().GetPendingDamages())
	}
}

func TestTheUndoOfACantripsDamageWithTheBonusRollsItAgainWithIt(t *testing.T) {
	t.Parallel()
	g := newCantripTable(t, focusWizard)
	e := g.focusFight(t)
	pending := wantHit(t, "fire bolt", g.mustAttack(t, g.ana, e, "Pensantus", fireBolt, "Capitão Goblin", d20(15)), hit)
	g.undoes(t, "the damage of Fire Bolt", func() {
		g.h.roller.queue(4)
		wantRolledWithBonus(t, g.mustDamage(t, g.ana, e, pending.GetId(), inAppDamage).GetPendingDamage(), 7)
	})
	if cur, _, _ := g.hp(t, "Capitão Goblin"); cur != 27 {
		t.Errorf("the Capitão has %d PV after the undo, want 27", cur)
	}
	g.h.roller.queue(5)
	wantRolledWithBonus(t, g.mustDamage(t, g.ana, e, pending.GetId(), inAppDamage).GetPendingDamage(), 8)
}

// The damage a cast rolls is what it was before the sheet's line carried the option: the bonus is on it once.
func TestACantripWithASavingThrowAddsTheAlwaysOnBonusOnce(t *testing.T) {
	t.Parallel()
	g := newCantripTable(t, focusWizard)
	e := g.focusFight(t)
	for _, at := range g.pens.GetDerived().GetAttacks() {
		if at.GetKey() == acidSplash && at.GetDamage() != "1d6+3" {
			t.Errorf("the sheet's line = %q, want 1d6+3", at.GetDamage())
		}
	}
	g.h.roller.queue(2) // the Capitão's save
	cast := g.mustCast(t, g.ana, e, "Pensantus", acidSplash, nil, g.at(t, "Capitão Goblin"), noCastRoll)
	p := pendingOf(cast, "damage-type:acid")
	if p == nil || len(cast.GetCast().GetPendingDamages()) != 1 || p.GetDiceCount() != 1 || p.GetDiceSides() != 6 || p.GetBonus() != 3 {
		t.Fatalf("pending damages = %v, want one of 1d6+3 acid", cast.GetCast().GetPendingDamages())
	}
	g.h.roller.queue(4)
	wantRolledWithBonus(t, g.mustDamage(t, g.ana, e, p.GetId(), inAppDamage).GetPendingDamage(), 7)
}

var coldFocus = cantripCaster{class: "class:wizard", subLevel: 2, level: 3, raceKey: "race:gnome", cantripKeys: []string{fireBolt}, bonusType: "damage-type:cold"}

// loggedParts are the parts of the damage of Pensantus's last attack in the log.
func (a *armed) loggedParts(t *testing.T, e *playv1.Encounter) (parts []*playv1.DamagePartRoll) {
	t.Helper()
	for _, r := range a.log(t, a.master, e).GetRounds() {
		for _, en := range r.GetEntries() {
			if en.GetKind() == playv1.CombatLogKind_COMBAT_LOG_KIND_ATTACK && en.GetActorLabel() == "Pensantus" {
				parts = en.GetDamage().GetParts()
			}
		}
	}
	return parts
}

// wantColdBonusOnTheLines checks the sheet's line and the turn option: plain fire dice and a cold part of 3.
func (a *armed) wantColdBonusOnTheLines(t *testing.T, e *playv1.Encounter) {
	t.Helper()
	var sheet *rulesv1.Attack
	for _, at := range a.pens.GetDerived().GetAttacks() {
		if at.GetKey() == fireBolt {
			sheet = at
		}
	}
	option := attackOption(a.mustOptions(t, a.ana, e, "Pensantus"), fireBolt).GetAttack()
	for name, at := range map[string]*rulesv1.Attack{"the sheet's line": sheet, "the turn's option": option} {
		parts := at.GetBonusParts()
		if at.GetDamage() != "1d10" || len(parts) != 1 || parts[0].GetAmount() != 3 || parts[0].GetDamageTypeKey() != "damage-type:cold" || parts[0].GetDamageTypePt() == "" {
			t.Errorf("%s: damage %q, bonus parts %v, want 1d10 and 3 of cold", name, at.GetDamage(), parts)
		}
	}
}

// coldCase is one Raio de Fogo of the caster with the cold focus, and what it deals.
type coldCase struct {
	name      string
	mod       *rulesv1.TableCreatureDamageMod // of the creature hit; nil hits the Capitão
	face      int32
	outcome   playv1.AttackOutcome
	faces     []int
	fire, all int32
}

func TestACantripsBonusOfAnotherTypeIsAPartOfItsOwn(t *testing.T) {
	t.Parallel()
	for _, tc := range []coldCase{
		{"a hit", nil, 15, hit, []int{4}, 4, 7},
		{"a critical", nil, 20, crit, []int{4, 6}, 10, 13},
		{"a target that resists the cantrip's type", creatureMod("resist", "damage-type:fire"), 15, hit, []int{5}, 5, 5},
		{"a target that resists the bonus's type", creatureMod("resist", "damage-type:cold"), 15, hit, []int{4}, 4, 5},
		{"a target immune to the bonus's type", creatureMod("immune", "damage-type:cold"), 15, hit, []int{4}, 4, 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			wantColdShot(t, tc)
		})
	}
}

// wantColdShot fires the case's cantrip and checks the lines, the pending damage, the roll, the log and the
// hit points lost.
func wantColdShot(t *testing.T, tc coldCase) {
	t.Helper()
	g := newCantripTable(t, coldFocus)
	target, e := g.coldFight(t, tc.mod)
	g.wantColdBonusOnTheLines(t, e)
	before, _, _ := g.hp(t, target)
	pending := wantHit(t, tc.name, g.mustAttack(t, g.ana, e, "Pensantus", fireBolt, target, d20(tc.face)), tc.outcome)
	if p := pending.GetParts(); len(p) != 2 || p[1].GetFlat() != 3 || p[1].GetDamageTypeKey() != "damage-type:cold" || pending.GetBonus() != 0 {
		t.Fatalf("pending damage = %v, want the fire dice and a cold part of 3", pending)
	}
	g.h.roller.queue(tc.faces...)
	rolled := g.mustDamage(t, g.ana, e, pending.GetId(), inAppDamage).GetPendingDamage()
	wantColdParts(t, "the roll", rolled.GetPartRolls(), tc.fire)
	wantColdParts(t, "the log", g.loggedParts(t, e), tc.fire)
	if after, _, _ := g.hp(t, target); before-after != tc.all {
		t.Errorf("%s lost %d PV, want %d", target, before-after, tc.all)
	}
}

// wantColdParts checks the parts of a rolled damage: the fire dice and the fixed 3 of cold.
func wantColdParts(t *testing.T, where string, rolls []*playv1.DamagePartRoll, fire int32) {
	t.Helper()
	if len(rolls) != 2 || rolls[0].GetSum() != fire-rolls[0].GetFlat() || rolls[1].GetFlat() != 3 || rolls[1].GetDamageTypeKey() != "damage-type:cold" {
		t.Errorf("%s: parts = %v, want %d of fire and 3 of cold", where, rolls, fire)
	}
}

func creatureMod(kind, damageType string) *rulesv1.TableCreatureDamageMod {
	return &rulesv1.TableCreatureDamageMod{Kind: kind, DamageTypes: []string{damageType}}
}

// coldFight is focusFight, or a fight without a map against a table creature with that damage modifier.
func (a *armed) coldFight(t *testing.T, mod *rulesv1.TableCreatureDamageMod) (target string, e *playv1.Encounter) {
	t.Helper()
	if mod == nil {
		return "Capitão Goblin", a.focusFight(t)
	}
	entry, err := a.master.table.CreateTableEntry(t.Context(), connect.NewRequest(&rulesv1.CreateTableEntryRequest{
		CampaignId: a.campaignID, Body: &rulesv1.CreateTableEntryRequest_TableCreature{TableCreature: &rulesv1.TableCreature{
			NamePt: "Lobo de Cinza", BaseKey: "monster:wolf", HitPoints: tableResistantHP, DamageMods: []*rulesv1.TableCreatureDamageMod{mod},
		}},
	}))
	if err != nil {
		t.Fatalf("CreateTableEntry(creature) error = %v", err)
	}
	e = a.start(t, plan{
		npcs: []*playv1.Participant{{CharacterId: a.capitao.GetId()}}, npcRolls: []int{1},
		players: map[string]int32{"Pensantus": 20, "Toren": 15, "Brisa": 10}, setup: true, theatre: true,
	})
	a.h.roller.queue(1)
	res := a.mustAddMonsters(t, e, func(r *playv1.AddMonstersRequest) {
		r.CreatureKey, r.Count, r.Hidden = entry.Msg.GetEntry().GetKey(), 1, new(false)
	})
	for _, c := range res.GetEncounter().GetCombatants() {
		if c.GetId() == res.GetCombatantIds()[0] {
			target = c.GetLabel()
		}
	}
	return target, a.begin(t, a.get(t, a.master))
}
