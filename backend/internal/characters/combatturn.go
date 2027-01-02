package characters

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"

	charactersv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/characters/v1"
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
	"github.com/PuraFome/meuRPG/backend/internal/characters/charactersdb"
	"github.com/PuraFome/meuRPG/backend/internal/platform/uid"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
)

// What a combat reads from a sheet while the turns run (MR-012, MR-014):
// the armor class and the attacks that an attack roll and its damage need
// (CombatSheet), and what the combatant can do now (CombatTurnOptions). Like
// the roster and the vitals, package play declares the interface and this
// Service implements it; the rules engine (package rules and its combat
// package) does every number, and this file only reads the sheet and copies.

// fighter reads a living character of the campaign for a combat: its kind
// and the derived sheet. A full sheet is derived by the rules; a basic one has
// no derivation, so one is built from its numbers (its attacks, armor class,
// speed) and the standard actions everyone has, and the rules' own
// combat.Options works for a minion as for a hero. `not_found` for a
// character that is not one of the campaign's living ones.
func (s *Service) fighter(ctx context.Context, tx pgx.Tx, campaignID, characterID string) (kind string, d rules.Derived, content *rules.Content, err error) {
	return s.fighterOf(ctx, tx, campaignID, characterID, false)
}

// fighterOf is fighter that also answers for a character that died when withDead
// is set: only the reads of a combat that ran use it (the log names the attacks of
// the dead, and their player's page reads the turn options, all disabled).
func (s *Service) fighterOf(ctx context.Context, tx pgx.Tx, campaignID, characterID string, withDead bool) (kind string, d rules.Derived, content *rules.Content, err error) {
	id, ok := uid.Canonical(characterID)
	if !ok {
		return "", rules.Derived{}, nil, errCharacterNotFound()
	}
	type row struct {
		ID, Kind       string
		Sheet          []byte
		WildShapeBeast *string
		ActiveStates   []byte
	}
	var found []row
	q := s.queriesIn(tx)
	if withDead {
		rows, err := q.ListCombatCharactersWithDead(ctx, charactersdb.ListCombatCharactersWithDeadParams{CampaignID: campaignID, Ids: []string{id}})
		if err != nil {
			return "", rules.Derived{}, nil, s.dbError(ctx, "read a character for a combat", err)
		}
		for _, r := range rows {
			found = append(found, row{ID: r.ID, Kind: r.Kind, Sheet: r.Sheet, WildShapeBeast: r.WildShapeBeast, ActiveStates: r.ActiveStates})
		}
	} else {
		rows, err := q.ListCombatCharacters(ctx, charactersdb.ListCombatCharactersParams{CampaignID: campaignID, Ids: []string{id}})
		if err != nil {
			return "", rules.Derived{}, nil, s.dbError(ctx, "read a character for a combat", err)
		}
		for _, r := range rows {
			found = append(found, row{ID: r.ID, Kind: r.Kind, Sheet: r.Sheet, WildShapeBeast: r.WildShapeBeast, ActiveStates: r.ActiveStates})
		}
	}
	rows := found
	if len(rows) == 0 {
		return "", rules.Derived{}, nil, errCharacterNotFound()
	}
	sheet, err := loadSheet(rows[0].ID, rows[0].Sheet)
	if err != nil {
		return "", rules.Derived{}, nil, s.dbError(ctx, "read a character for a combat", err)
	}
	content, err = s.contentFor(ctx, tx, campaignID)
	if err != nil {
		return "", rules.Derived{}, nil, s.dbError(ctx, "read rules content", err)
	}
	switch {
	case sheet.GetFull() != nil:
		d, err := s.fullFighter(ctx, q, content, sheet.GetFull(), rows[0].ID, rows[0].Kind, rows[0].WildShapeBeast, rows[0].ActiveStates)
		if err != nil {
			return "", rules.Derived{}, nil, s.dbError(ctx, "read the infusions of a character for a combat", err)
		}
		return rows[0].Kind, d, content, nil
	case sheet.GetBasic() != nil:
		return rows[0].Kind, basicDerived(content, sheet.GetBasic()), content, nil
	}
	return "", rules.Derived{}, nil, s.dbError(ctx, "read a character for a combat", fmt.Errorf("%w: the sheet of character %s has no content", errCorruptDocument, id))
}

// fullFighter derives a full sheet for a combat, with the live infusion records of the character: a druid in Wild Shape
// fights as the beast (MR-037), and only a player's character keeps states, since they live in its vitals.
func (s *Service) fullFighter(ctx context.Context, q *charactersdb.Queries, content *rules.Content, full *charactersv1.FullSheet, id, kind string, beast *string, active []byte) (rules.Derived, error) {
	infusions, err := s.holderInfusions(ctx, q, id)
	if err != nil {
		return rules.Derived{}, err
	}
	d := derive(content, full, beast, active, id, infusions, kind != kindPlayer)
	d.ArmorUntrained = armorTrainingOf(d, kind, beast)
	if kind != kindPlayer {
		d = withoutStates(d)
	}
	return d, nil
}

// withoutStates is the derived sheet of a character that cannot have temporary states: no
// state and no card to start one.
func withoutStates(d rules.Derived) rules.Derived {
	d.States = nil
	d.Actions = slices.DeleteFunc(slices.Clone(d.Actions), func(a rules.Action) bool { return a.State != "" })
	return d
}

// basicAttackPrefix starts the key of an attack of a basic sheet.
const basicAttackPrefix = "basic:"

// basicDerived is the little of rules.Derived that a combat reads, for a
// basic sheet: the numbers as written, its attacks with a key of their own
// ("basic:0", "basic:1"...), then the stat block's attacks that never fit on the
// sheet (neverFit), and the standard actions.
func basicDerived(content *rules.Content, b *charactersv1.BasicSheet) rules.Derived {
	d := rules.Derived{
		ArmorClass:      int(b.GetArmorClass()),
		HitPointsMax:    int(b.GetHitPointsMax()),
		SpeedWalkFt:     int(b.GetSpeedFt()),
		Initiative:      int(b.GetInitiativeBonus()),
		StandardActions: content.StandardActions(), AttacksPerAction: 1,
	}
	// A sheet made from a creature makes as many attacks per Attack action as the
	// creature's Multiattack says (MR-042); the three attacks it holds are the
	// ones it picks from.
	if m, ok := content.MonsterDerived(b.GetMonsterKey()); ok {
		d.AttacksPerAction = max(m.AttacksPerAction, 1)
	}
	creature, _ := content.MonsterDerived(b.GetMonsterKey())
	// Its saving throws are the stat block's (the ability modifier plus the
	// proficiency the creature lists); a basic sheet with no creature has none.
	d.SavingThrows = creature.SavingThrows
	d.StatBlockConditionImmunities = creature.StatBlockConditionImmunities
	// And its senses, which it sees with in a combat.
	d.Senses = creature.Senses
	// Its skills, ability scores and passive Perception are the stat block's too: the
	// contests (Athletics, Acrobatics) and hiding (Stealth, passive Perception) read them.
	d.Skills, d.Abilities, d.PassivePerception = creature.Skills, creature.Abilities, creature.PassivePerception
	// The traits of the stat block (Pack Tactics) are the NPC's too, and so is its type.
	d.Features = withCreatureType(content, b.GetMonsterKey(), creature.Features)
	// Its Spellcasting and Innate Spellcasting traits are the NPC's own spells (MR-042): prepared spells with
	// slots, and innate ones at will or with uses a day, cast with the stat block's DC and attack bonus.
	if caster, ok := content.MonsterCaster(b.GetMonsterKey()); ok {
		d.Spellcasting, d.Spells, d.GrantedSpells, d.Resources = []rules.Spellcasting{caster.Spellcasting}, caster.Spells, caster.Granted, caster.Resources
		d.SpellSlots = caster.Slots
		d.TotalLevel = caster.Level // the level its cantrips scale with
	}
	for i, a := range b.GetAttacks() {
		typeKey := "damage-type:" + strings.ToLower(strings.TrimPrefix(a.GetDamageType().String(), "DAMAGE_TYPE_"))
		dice := rules.DiceFormula{Count: int(a.GetDamageDiceCount()), Sides: int(a.GetDamageDiceSides()), Bonus: int(a.GetDamageBonus())}
		attack := rules.Attack{
			Key: fmt.Sprintf("%s%d", basicAttackPrefix, i), Name: a.GetName(), NamePT: a.GetName(), Kind: "weapon",
			AttackBonus: int(a.GetAttackBonus()), DamageDice: dice, Damage: diceText(dice),
			DamageType: typeKey, DamageTypeNamePT: content.NamePT(typeKey), RangeFt: int(a.GetRangeFt()),
		}
		shapeBasicAttack(&attack, creature, a)
		d.Attacks = append(d.Attacks, attack)
	}
	d.Attacks = withNeverFit(content, creature, d.Attacks)
	return d
}

// shapeBasicAttack says whether an attack of a basic sheet is melee or ranged, and how far it
// goes. With no long range, up to 10 ft is a melee attack with that reach (SRD 5.1: a reach is not
// a range). For an attack the creature's stat block also has, the typed distance still decides, and the block
// fills in only what the sheet does not say: whether it is magical, whether a melee one can be thrown (a
// spear) and the long range of a ranged or thrown one.
func shapeBasicAttack(attack *rules.Attack, creature rules.Derived, a *charactersv1.BasicAttack) {
	ft := int(a.GetRangeFt())
	attack.LongRangeFt = int(a.GetLongRangeFt())
	if from, ok := creatureAttackNamed(creature, a.GetName()); ok {
		attack.Magical = from.Magical
		attack.Added, attack.BonusTrait = from.Added, from.BonusTrait
		// The typed distance decides; a melee attack the block gives a long range is a throw.
		attack.Melee = ft <= meleeRangeFt || from.Melee && (ft <= max(maxReachFt, from.ReachFt) || from.LongRangeFt > 0)
		if attack.LongRangeFt > 0 {
			return
		}
		if !attack.Melee || from.Melee { // a melee one of the block has a long range only when it can be thrown
			attack.LongRangeFt = from.LongRangeFt
		}
		if attack.Melee && ft > meleeRangeFt && ft <= maxReachFt {
			attack.ReachFt = ft
		}
		return
	}
	attack.Melee = ft <= maxReachFt && attack.LongRangeFt == 0
	if attack.Melee && ft > meleeRangeFt {
		attack.ReachFt = ft
	}
}

// creatureAttackNamed is the attack of the creature's stat block that a basic
// sheet's attack of that name was made from (the sheet cuts a name at its
// limit).
func creatureAttackNamed(creature rules.Derived, name string) (rules.Attack, bool) {
	for _, a := range creature.Attacks {
		if a.NamePT == name || cutAttackName(a.NamePT) == name {
			return a, true
		}
	}
	return rules.Attack{}, false
}

// diceText writes a formula as the sheet shows it: "1d6+2", "2d8-1".
func diceText(f rules.DiceFormula) string {
	text := fmt.Sprintf("%dd%d", f.Count, f.Sides)
	switch {
	case f.Bonus > 0:
		return fmt.Sprintf("%s+%d", text, f.Bonus)
	case f.Bonus < 0:
		return fmt.Sprintf("%s%d", text, f.Bonus)
	}
	return text
}

// CombatSheet implements play.CombatRoster: what an attack needs from a
// character's sheet. It takes no caller: it runs after play's authorization
// check, and its armor class never goes to a player.
func (s *Service) CombatSheet(ctx context.Context, tx pgx.Tx, campaignID, characterID string) (link.Sheet, error) {
	_, d, content, err := s.fighterOf(ctx, tx, campaignID, characterID, true)
	if err != nil {
		return link.Sheet{}, err
	}
	out := link.Sheet{ArmorClass: d.ArmorClass, Senses: senseRanges(d.Senses), Metamagic: rules.MetamagicKnown(d.Features), Traits: traitsOf(content, d), DexMod: abilityMod(d, rules.DEX)}
	for _, a := range d.Abilities {
		if a.Ability == rules.CHA {
			out.ChaMod = a.Modifier
		}
	}
	if level, ok := lastClassLevel(d, "class:bard"); ok {
		out.BardicDie = content.BardicInspirationDie(level)
	}
	for _, a := range d.Attacks {
		out.Attacks = append(out.Attacks, combatAttack(a))
	}
	for _, a := range d.StandardActions {
		out.Actions = append(out.Actions, link.Action{Key: a.Key, Name: a.NamePT})
	}
	out.AttacksPerAction = max(d.AttacksPerAction, 1)
	out.CriticalRange, out.TwoWeaponFighting, out.BrutalCriticalDice, out.SavageAttacks = d.CriticalRange, d.TwoWeaponFighting, d.BrutalCriticalDice, d.SavageAttacks
	for _, a := range d.Actions {
		out.FeatureActions = append(out.FeatureActions, featureActionOf(d, a))
	}
	out.Hooks = hooksOf(content, d.Hooks)
	out.FighterLevel, _ = lastClassLevel(d, "class:fighter")
	out.MonkLevel, _ = lastClassLevel(d, "class:monk")
	if out.ClericLevel, _ = lastClassLevel(d, "class:cleric"); out.ClericLevel > 0 {
		for _, a := range d.Abilities {
			if a.Ability == rules.WIS {
				out.ChannelDC = 8 + d.ProficiencyBonus + a.Modifier // the Channel Divinity save DC (SRD 5.1, Cleric)
			}
		}
	}
	return out, nil
}

// featureActionOf is the combat's view of an action a feature grants: its economy, its resource and cost, and
// what it heals or gives; the card of a state also says how many rounds the state lasts.
func featureActionOf(d rules.Derived, a rules.Action) link.FeatureAction {
	fa := link.FeatureAction{
		Key: a.Key, Name: a.NamePT, Economy: a.Economy, Resource: a.Resource, Pool: poolResources[a.Resource], Standard: a.Standard,
		State: a.State, StateActive: a.StateActive,
		Cost: a.Cost, CostMax: a.CostMax, GivesSlot: a.GivesSlot, SpendsSlot: a.SpendsSlot, TempHP: a.Result.TempHP, TempHPPerPoint: a.Result.TempHPPerPoint,
		HealPerPoint: link.Dice{Count: a.Result.HealPerPoint.Count, Sides: a.Result.HealPerPoint.Sides, Bonus: a.Result.HealPerPoint.Bonus},
	}
	if h := a.Result.Heal; h != nil {
		fa.Heal = &link.Dice{Count: h.Count, Sides: h.Sides, Bonus: h.Bonus}
	}
	fa.Use = featureUseOfAction(a.Use)
	if i := slices.IndexFunc(d.States, func(s rules.State) bool { return s.Key == a.State }); a.State != "" && i >= 0 {
		fa.StateRounds = d.States[i].DurationRounds
	}
	return fa
}

// featureUseOfAction is the use an action declares as the combat reads it, nil for an action taken with TakeAction.
func featureUseOfAction(u *rules.ActionUse) *link.FeatureUse {
	if u == nil {
		return nil
	}
	out := &link.FeatureUse{
		Scope: u.Scope, Uses: u.Uses, TargetMin: u.Targets.Min, TargetMax: u.Targets.Max, TargetWho: u.Targets.Who, TargetRangeFt: u.Targets.RangeFt,
		TempHP: u.Result.TempHP, HasEffect: u.HasEffect, EffectRounds: u.EffectRounds,
	}
	for _, c := range u.Choices {
		out.Choices = append(out.Choices, link.FeatureChoice{Key: c.Key, TextPT: c.TextPT})
	}
	if t := u.Trigger; t != nil {
		out.Trigger = &link.FeatureTrigger{Kinds: slices.Clone(t.Kinds), RangeFt: t.RangeFt}
	}
	if h := u.Result.Heal; h != nil {
		out.Heal = &link.Dice{Count: h.Count, Sides: h.Sides, Bonus: h.Bonus}
	}
	return out
}

// hooksOf is the combat's view of the character's on_event effects, with the name of the feature that has each.
func hooksOf(content *rules.Content, hooks []rules.EventHook) []link.Hook {
	var out []link.Hook
	for _, h := range hooks {
		lh := link.Hook{
			Event: h.Event, Source: h.Source, SourceNamePT: content.NamePT(h.Source), HealPercentMax: h.HealPercentMax, TempHP: h.TempHP,
			Restore: h.Restore, RestoreCount: h.RestoreCount, Spends: h.Spends, SpendCount: h.SpendCount,
		}
		if h.Heal != nil {
			lh.Heal = &link.Dice{Count: h.Heal.Count, Sides: h.Heal.Sides, Bonus: h.Heal.Bonus}
		}
		out = append(out, lh)
	}
	return out
}

// lastClassLevel is the level of the class on the sheet, the last entry when the
// class is there twice, and whether it is there at all.
func lastClassLevel(d rules.Derived, classKey string) (level int, ok bool) {
	for _, cl := range d.Classes {
		if cl.ClassKey == classKey {
			level, ok = cl.Level, true
		}
	}
	return level, ok
}

// combatAttack is one attack of the derived sheet as the combat reads it.
func combatAttack(a rules.Attack) link.Attack {
	name := a.NamePT
	if name == "" {
		name = a.Name
	}
	dice := a.DamageDice
	if a.Grip == rules.GripTwoHands {
		dice = a.VersatileDice // the grip picks the dice the attack rolls, the same ones the rail shows
	}
	return link.Attack{
		Key: a.Key, Name: name, Save: a.SaveDC > 0, Spell: a.Kind == "spell", SpellAttackType: a.SpellAttackType, ToHit: a.AttackBonus,
		DiceCount: dice.Count, DiceSides: dice.Sides, DiceBonus: dice.Bonus,
		DamageType: a.DamageType, RangeFt: a.RangeFt, LongRangeFt: a.LongRangeFt, Melee: a.Melee, ReachFt: a.ReachFt,
		Beams: a.Beams, Light: a.Light, Unarmed: a.Key == rules.UnarmedStrikeKey, MartialArts: a.MartialArts, AbilityMod: a.AbilityMod,
		Ability: string(a.Ability), Finesse: a.Finesse, TwoHanded: a.InBothHands(), Weapon: a.Kind == "weapon",
		Magical: a.Magical, Silvered: a.Silvered, Adamantine: a.Adamantine, Properties: slices.Clone(a.Properties), Proficient: a.Proficient,
		Ammunition: a.AmmunitionKey, CastSpellKey: a.CastSpellKey, WeaponKey: a.WeaponKey, CantripAdds: a.CantripAdds,
		Bonuses: a.DamageBonuses, Carried: a.Carried, Enchantable: a.Mundane, Added: a.Added, BonusTrait: a.BonusTrait,
	}
}

// poolResources are the resources that count points, not uses: Cura pelas mãos
// has 5 points for each paladin level, and one use of the action spends however
// many the player chooses, so the combat leaves the pool to the master.
var poolResources = map[string]bool{"lay_on_hands": true}

// CombatTurnOptions implements play.CombatRoster: what the character can do
// now, from the sheet, what it used this turn and, for a player's character,
// the spell slots already spent (a player's character's vitals, the count on the combatant for an NPC).
func (s *Service) CombatTurnOptions(ctx context.Context, tx pgx.Tx, campaignID, characterID string, turn link.Turn) (*rulesv1.TurnOptions, error) {
	kind, d, content, err := s.fighterOf(ctx, tx, campaignID, characterID, true)
	if err != nil {
		return nil, err
	}
	d = withDeclaredSpell(d, content, link.DeclaredSpell(ctx))
	var usage combat.Usage
	if kind == "player" {
		v, err := s.getVitals(ctx, tx, campaignID, characterID, true)
		if err != nil {
			return nil, err
		}
		usage = usageOf(v)
	} else {
		// An NPC's slots and daily uses are counted on the combatant, not in vitals.
		usage = combat.Usage{SlotsUsed: turn.Spent.SlotsUsed, PactSlotsUsed: turn.Spent.PactSlotsUsed, ResourcesUsed: turn.Spent.ResourcesUsed}
	}
	// The speed of this combat, copied when the combatant joined, rules.
	d.SpeedWalkFt = turn.SpeedFt
	opts := combat.Options(d, combat.TurnState{
		ActionUsed: turn.ActionUsed, BonusActionUsed: turn.BonusActionUsed, ReactionUsed: turn.ReactionUsed,
		MovementUsedFt: turn.MovementUsedFt, Dashed: turn.Dashed, AttacksMade: turn.AttacksMade, AttacksReplaced: turn.AttacksReplaced, LastAttackKey: turn.AttackKey, FlurryLeft: turn.FlurryLeft, FrenzyReady: turn.FrenzyReady, ActionSurged: turn.ActionSurged, SpellCast: turn.SpellCast, BonusSpellCast: turn.BonusSpellCast, Shots: turn.Shots,
	}, usage)
	out := turnOptionsToProto(opts)
	if kind == "player" {
		if err := s.fillAmmunitionLeft(ctx, tx, campaignID, characterID, d, out); err != nil {
			return nil, err
		}
	}
	if d.ArmorUntrained.Any() {
		refuseSpellOptions(out)
	}
	offerFrenzy(d, out)
	// The movement is kept in tenths of a foot (RN-21): the feet fields are those
	// rounded down, so the two never disagree.
	speed := turn.SpeedFt * 10
	if turn.Dashed {
		speed *= 2
	}
	left := max(speed-turn.MovementUsedDFt, 0)
	out.Economy.Movement = &rulesv1.MovementLeft{
		SpeedFt: i32(speed / 10), UsedFt: i32(turn.MovementUsedDFt / 10), LeftFt: i32(left / 10),
		SpeedDft: i32(speed), UsedDft: i32(turn.MovementUsedDFt), LeftDft: i32(left),
	}
	out.Jumps = turnJumps(d, turn)
	return out, nil
}

// withDeclaredSpell lists as prepared the spell of a cast already declared (link.Declaring), when the list was changed
// since (the turn options, and the reads that finish a casting outside a combat). Nothing changes for "", a spell the content does not have, or one no class of the sheet could cast any more.
func withDeclaredSpell(d rules.Derived, content *rules.Content, key string) rules.Derived {
	det, ok := content.SpellDetails(key)
	if !ok || !content.ClassCouldCast(d, key) {
		return d
	}
	d.Spells = slices.Clone(d.Spells)
	i := slices.IndexFunc(d.Spells, func(s rules.CharacterSpell) bool { return s.Spell.Key == key })
	if i < 0 {
		d.Spells = append(d.Spells, rules.CharacterSpell{Spell: det.Spell, Prepared: true})
	} else {
		d.Spells[i].Prepared = true
	}
	return d
}

// turnJumps are the jump limits of a turn, for a character and for a creature with a stat block alike: from the numbers
// the combatant has on it, which are what MoveCombatant and SpendMovement enforce. Nil with no ability scores (a basic
// sheet has no Strength to jump with).
func turnJumps(d rules.Derived, turn link.Turn) *rulesv1.JumpLimits {
	if len(d.Abilities) == 0 {
		return nil
	}
	jumps := combat.FromRunning(turn.JumpLongDFt, turn.JumpLongBonusDFt, turn.JumpHighDFt).WithStepOfTheWind(turn.JumpDoubled)
	return &rulesv1.JumpLimits{
		LongRunningDft: i32(jumps.Long(true)), LongStandingDft: i32(jumps.Long(false)),
		HighRunningDft: i32(jumps.High(true)), HighStandingDft: i32(jumps.High(false)),
		RunningStart: combat.HasRunningStart(turn.LastMoveDFt),
	}
}

// offerFrenzy marks the Berserker's Rage as asking whether to frenzy (SRD 5.1, Path of the Berserker).
func offerFrenzy(d rules.Derived, out *rulesv1.TurnOptions) {
	if !rules.HasFeature(d, "feature:frenzy") {
		return
	}
	for _, a := range out.GetFeatureActions() {
		if a.GetAction().GetKey() == "feature:rage" {
			a.OffersFrenzy = true
		}
	}
}

// fillAmmunitionLeft says on each attack line of a weapon that fires ammunition how many pieces the character has left
// (the line has none for a kind the character has no count for). The options go to the character's player and the master alone, which is who may read the stock.
func (s *Service) fillAmmunitionLeft(ctx context.Context, tx pgx.Tx, campaignID, characterID string, d rules.Derived, out *rulesv1.TurnOptions) error {
	ammoOf := map[string]string{}
	for _, a := range d.Attacks {
		if a.AmmunitionKey != "" {
			ammoOf[a.Key] = a.AmmunitionKey
		}
	}
	for _, o := range out.GetAttacks() {
		key, ok := ammoOf[o.GetAttack().GetKey()]
		if !ok {
			continue
		}
		o.Attack.AmmunitionKey = key
		left, counted, err := s.AmmunitionLeft(ctx, tx, campaignID, characterID, key)
		if err != nil {
			return err
		}
		if counted {
			o.Attack.AmmunitionLeft = &left
		}
	}
	return nil
}

// usageOf reads the slots a character has spent from its vitals.
func usageOf(v *playv1.CharacterVitals) combat.Usage {
	var u combat.Usage
	for _, slot := range v.GetSpellSlots() {
		if l := int(slot.GetLevel()); l >= 1 && l <= len(u.SlotsUsed) {
			u.SlotsUsed[l-1] = int(slot.GetUsed())
		}
	}
	u.PactSlotsUsed = int(v.GetPactSlots().GetUsed())
	for _, r := range v.GetResources() {
		if u.ResourcesUsed == nil {
			u.ResourcesUsed = map[string]int{}
		}
		u.ResourcesUsed[r.GetKey()] = int(r.GetUsed())
	}
	return u
}

var reasonToProto = map[string]rulesv1.DisabledReasonCode{
	combat.ReasonActionUsed:          rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_ACTION_USED,
	combat.ReasonBonusActionUsed:     rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_BONUS_ACTION_USED,
	combat.ReasonReactionUsed:        rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_REACTION_USED,
	combat.ReasonNoSlot:              rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_NO_SLOT,
	combat.ReasonNoUses:              rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_NO_USES,
	combat.ReasonAlreadyUsedThisTurn: rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_ALREADY_USED_THIS_TURN,
	combat.ReasonReactionOnlyWhenHit: rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_REACTION_ONLY_WHEN_HIT,
	combat.ReasonReactionOnly:        rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_REACTION_ONLY,
	combat.ReasonTooLong:             rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_CASTING_TIME_TOO_LONG,
	combat.ReasonAttacksUsed:         rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_ATTACKS_USED,
	combat.ReasonAttackActionFirst:   rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_ATTACK_ACTION_FIRST,
	combat.ReasonWeaponLoading:       rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_WEAPON_LOADING,

	combat.ReasonBonusActionSpellLimit: rulesv1.DisabledReasonCode_DISABLED_REASON_CODE_BONUS_ACTION_SPELL_LIMIT,
}

var bonusRuleToProto = map[combat.BonusKind]rulesv1.BonusAttackRule{
	combat.BonusNone:        rulesv1.BonusAttackRule_BONUS_ATTACK_RULE_UNSPECIFIED,
	combat.BonusTwoWeapon:   rulesv1.BonusAttackRule_BONUS_ATTACK_RULE_OFF_HAND,
	combat.BonusMartialArts: rulesv1.BonusAttackRule_BONUS_ATTACK_RULE_MARTIAL_ARTS,
	combat.BonusFlurry:      rulesv1.BonusAttackRule_BONUS_ATTACK_RULE_FLURRY_OF_BLOWS,
	combat.BonusFrenzy:      rulesv1.BonusAttackRule_BONUS_ATTACK_RULE_FRENZY,
	combat.BonusTrait:       rulesv1.BonusAttackRule_BONUS_ATTACK_RULE_TRAIT,
}

// turnOptionsToProto copies package combat's TurnOptions into the API's.
func turnOptionsToProto(o combat.TurnOptions) *rulesv1.TurnOptions {
	slot := func(s combat.Slot) *rulesv1.EconomyState {
		return &rulesv1.EconomyState{Used: s.Used, Available: s.Available}
	}
	out := &rulesv1.TurnOptions{Economy: &rulesv1.TurnEconomy{
		Action: slot(o.Economy.Action), BonusAction: slot(o.Economy.BonusAction), Reaction: slot(o.Economy.Reaction),
		Movement:         &rulesv1.MovementLeft{SpeedFt: i32(o.Economy.Movement.SpeedFt), UsedFt: i32(o.Economy.Movement.UsedFt), LeftFt: i32(o.Economy.Movement.LeftFt)},
		AttacksPerAction: i32(o.Economy.AttacksPerAction), AttacksLeft: i32(o.Economy.AttacksLeft),
		AttacksReplaced: i32(o.Economy.AttacksReplaced),
	}}
	for _, a := range o.Attacks {
		out.Attacks = append(out.Attacks, &rulesv1.AttackOption{
			Attack: attackToProto(a.Attack), Enabled: a.Enabled, Reason: reasonProto(a.Reason),
			BonusRule: bonusRuleToProto[a.Bonus], BonusAttacksLeft: i32(a.FlurryLeft), BonusDropsModifier: a.DropsModifier, BeamsLeft: i32(a.BeamsLeft),
			MagicBonus: i32(a.Attack.MagicBonus), WholeAction: a.Attack.Added,
		})
	}
	for _, sp := range o.Spells {
		so := &rulesv1.SpellOption{
			Spell: spellToProto(sp.Spell), Economy: economyToProto[sp.Economy], Enabled: sp.Enabled, Reason: reasonProto(sp.Reason),
		}
		if text := weaponCantripReasonPT(sp); text != "" {
			so.Reason.TextPt = text
		}
		for _, c := range sp.Slots {
			so.Slots = append(so.Slots, &rulesv1.SlotChoice{Level: i32(c.Level), Pact: c.Pact, Free: i32(c.Free), Total: i32(c.Total)})
		}
		if g := sp.Grant; g != nil {
			so.Grant = &rulesv1.SpellGrantOption{
				SourceKey: g.Source, SourceNamePt: g.SourcePT, AtWill: g.AtWill, Resource: g.Resource, UsesLeft: i32(g.UsesLeft),
				UsesCost: i32(g.Cost), NoMaterialComponents: g.NoMaterialComponents, CastLevel: i32(g.CastLevel),
				AlsoWithSlot: g.AlsoWithSlot, Ability: string(g.Ability), AttackBonus: i32(g.AttackBonus), SaveDc: i32(g.SaveDC),
			}
		}
		out.Spells = append(out.Spells, so)
	}
	for _, a := range o.StandardActions {
		out.StandardActions = append(out.StandardActions, actionOptionToProto(a))
	}
	for _, a := range o.FeatureActions {
		out.FeatureActions = append(out.FeatureActions, actionOptionToProto(a))
	}
	return out
}

func actionOptionToProto(a combat.ActionOption) *rulesv1.ActionOption {
	o := &rulesv1.ActionOption{Action: actionToProto(a.Action), Enabled: a.Enabled, Reason: reasonProto(a.Reason), UsesLeft: i32(a.UsesLeft)}
	useOptionToProto(o, a.Action.Use)
	return o
}

// useOptionToProto fills what an action that declares a use (rules.Action.ViaUseFeature) tells the player: that it
// is taken with UseFeature, the scope of its limit, the targets it asks for and the choices it offers. It leaves
// `uses_left` and `enabled` alone: the uses left in a turn, round or combat scope are the combatant's state, which
// the play module reads from combatants.feature_state and sets with rules.ActionUse.Left(spent) after this.
func useOptionToProto(o *rulesv1.ActionOption, u *rules.ActionUse) {
	if u == nil {
		return
	}
	o.ViaUseFeature = true
	o.UseScope = useScopeToProto[u.Scope]
	o.TargetMin, o.TargetMax, o.TargetRangeFt = i32(u.Targets.Min), i32(u.Targets.Max), i32(u.Targets.RangeFt)
	o.TargetWho = featureWhoToProto[u.Targets.Who]
	for _, c := range u.Choices {
		o.Choices = append(o.Choices, &rulesv1.FeatureChoice{Key: c.Key, TextPt: c.TextPT})
	}
	o.UseQuestionPt = u.ChoiceLabel
	if u.Trigger != nil {
		for _, k := range u.Trigger.Kinds {
			o.TriggerKinds = append(o.TriggerKinds, featureTriggerKindToProto[k])
		}
	}
}

var (
	useScopeToProto = map[string]rulesv1.UseScope{
		rules.UseScopeTurn: rulesv1.UseScope_USE_SCOPE_TURN, rules.UseScopeRound: rulesv1.UseScope_USE_SCOPE_ROUND, rules.UseScopeCombat: rulesv1.UseScope_USE_SCOPE_COMBAT,
	}
	featureTriggerKindToProto = map[string]rulesv1.FeatureTriggerKind{
		rules.FeatureTriggerStartsTurn: rulesv1.FeatureTriggerKind_FEATURE_TRIGGER_KIND_ENEMY_STARTS_TURN_WITHIN,
		rules.FeatureTriggerMoves:      rulesv1.FeatureTriggerKind_FEATURE_TRIGGER_KIND_ENEMY_MOVES_WITHIN,
	}
	featureWhoToProto = map[string]rulesv1.FeatureTargetWho{
		rules.FeatureWhoSelf: rulesv1.FeatureTargetWho_FEATURE_TARGET_WHO_SELF, rules.FeatureWhoAlly: rulesv1.FeatureTargetWho_FEATURE_TARGET_WHO_ALLY,
		rules.FeatureWhoEnemy: rulesv1.FeatureTargetWho_FEATURE_TARGET_WHO_ENEMY, rules.FeatureWhoAny: rulesv1.FeatureTargetWho_FEATURE_TARGET_WHO_ANY,
	}
)

// reasonProto is nil for an enabled option.
func reasonProto(r *combat.Reason) *rulesv1.DisabledReason {
	if r == nil {
		return nil
	}
	return &rulesv1.DisabledReason{Code: reasonToProto[r.Code], MinLevel: i32(r.MinLevel), Recharge: rechargeToProto[r.Recharge]}
}

// weaponCantripReasonPT is the sentence of a cantrip made with a weapon that has no attack line, "" for any other
// option: the API has no code for these reasons.
func weaponCantripReasonPT(sp combat.SpellOption) string {
	if sp.Reason == nil {
		return ""
	}
	name := cmp.Or(sp.Spell.NamePT, sp.Spell.Name)
	switch {
	case sp.Reason.Code == combat.ReasonBeastForm:
		return "Sem magias na forma de fera. Volte à forma normal para conjurar."
	case sp.Reason.Code == combat.ReasonNoMeleeWeapon:
		return name + " precisa de uma arma corpo a corpo na mão."
	case sp.Reason.Code != combat.ReasonNoWeaponAttack:
		return ""
	case sp.Grant != nil && !sp.Grant.AtWill:
		return "O app ainda não faz o ataque de " + name + " com usos limitados."
	}
	return name + " não tem ataque nesta ficha: nenhuma classe sua a conjura."
}
