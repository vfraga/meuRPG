package play

import (
	"cmp"
	"context"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/authz"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/play/enchant"
	"github.com/PuraFome/meuRPG/backend/internal/play/link"
	"github.com/PuraFome/meuRPG/backend/internal/play/playdb"
	"github.com/PuraFome/meuRPG/backend/internal/rules"
)

// A spell cast on a weapon (Magic Weapon, SRD 5.1) in a combat and outside one: the bonus the combat reads,
// the weapons each viewer may pick and the refusal of one that cannot take it. A player picks among the
// weapons of the player characters in reach; an NPC's weapons are the master's alone (RN-20).

func errWeaponNotEligible() error {
	return errEncounter(playv1.EncounterBlockedReason_ENCOUNTER_BLOCKED_REASON_WEAPON_NOT_ELIGIBLE, "this weapon cannot take the spell")
}

// weaponBonusesOf is the bonus on each weapon of a combatant, leaving out the effects exceptCaster put.
func (s *Service) weaponBonusesOf(ctx context.Context, tx pgx.Tx, who playdb.Combatant, exceptCaster string) (map[string]int, error) {
	if who.EncounterID == "" || who.ID == "" {
		return map[string]int{}, nil
	}
	states, err := s.readStates(ctx, tx, who.EncounterID)
	if err != nil {
		return nil, err
	}
	var mods []rules.EffectModifier
	for _, st := range effectsOn(states, who.ID) {
		if exceptCaster == "" || conv.OrZero(st.SourceID) != exceptCaster {
			mods = append(mods, effectModifiers(st)...)
		}
	}
	return enchant.Bonuses(mods), nil
}

// enchanted is the sheet with the bonuses of the spells on its weapons.
func (s *Service) enchanted(ctx context.Context, tx pgx.Tx, who playdb.Combatant, sheet link.Sheet) (link.Sheet, error) {
	if !slices.ContainsFunc(sheet.Attacks, func(a link.Attack) bool { return a.Carried }) {
		return sheet, nil
	}
	bonus, err := s.weaponBonusesOf(ctx, tx, who, "")
	if err != nil {
		return link.Sheet{}, err
	}
	sheet.Attacks = enchant.Apply(sheet.Attacks, bonus)
	return sheet, nil
}

// weaponsOf are the weapons of a combatant as the caster may pick them: the caster's own earlier casting
// does not hold a weapon, since this one replaces it.
func (s *Service) weaponsOf(ctx context.Context, tx pgx.Tx, campaignID string, t playdb.Combatant, casterID string) ([]*playv1.WeaponChoice, error) {
	if t.CharacterID == "" || isCreature(t) {
		return nil, nil
	}
	sheet, err := s.roster.CombatSheet(ctx, tx, campaignID, t.CharacterID)
	if err != nil {
		return nil, err
	}
	taken, err := s.weaponBonusesOf(ctx, tx, t, casterID)
	if err != nil {
		return nil, err
	}
	return enchant.Choices(sheet.Attacks, taken), nil
}

// checkWeapon refuses, before anything is spent, a spell cast on a weapon that a target cannot take, and
// keeps the weapon on the spell.
func (f *castFlow) checkWeapon(ctx context.Context) error {
	content, err := f.s.contentOf(ctx, f.c)
	if err != nil {
		return err
	}
	if def, ok := content.CombatSpellEffect(f.sp.Key); !ok || !enchant.IsWeaponSpell(def) {
		return nil
	}
	key := f.req.GetWeaponKey()
	name, ok, err := enchant.PickEach(len(f.targs), key, func(i int) ([]*playv1.WeaponChoice, error) {
		if t := f.targs[i]; f.v.picksAnyWeapon() || t.Kind == kindPlayer {
			return f.s.weaponsOf(ctx, f.c.tx, f.m.CampaignID, t, f.caster.ID)
		}
		return nil, nil
	})
	if err != nil || !ok {
		return cmp.Or(err, errWeaponNotEligible())
	}
	f.sp.WeaponKey, f.sp.WeaponName = key, name
	return nil
}

// fillWeaponChoices lists, on each target of a spell cast on a weapon, the weapons the viewer may pick.
func (s *Service) fillWeaponChoices(ctx context.Context, campaignID string, scene spellTargetScene, level int, st *playv1.SpellTargets) error {
	content, err := s.roster.RulesContent(ctx, nil, campaignID)
	if err != nil {
		return err
	}
	if def, ok := content.CombatSpellEffect(st.GetSpellKey()); !ok || !enchant.IsWeaponSpell(def) {
		return nil
	}
	st.WeaponBonuses = enchant.BonusesFrom(level)
	for _, tg := range st.Targets {
		i := slices.IndexFunc(scene.cs, func(o playdb.Combatant) bool { return o.ID == tg.GetCombatantId() })
		if i < 0 || (!scene.v.picksAnyWeapon() && (scene.cs[i].Kind != kindPlayer || tg.GetTooFar())) {
			continue
		}
		if tg.WeaponChoices, err = s.weaponsOf(ctx, nil, campaignID, scene.cs[i], scene.who.ID); err != nil {
			return err
		}
	}
	return nil
}

// weaponsOutside are the weapons of a character outside a combat as the caster may pick them.
func (s *Service) weaponsOutside(ctx context.Context, tx pgx.Tx, campaignID, characterID, casterID string) ([]*playv1.WeaponChoice, error) {
	sheet, err := s.roster.CombatSheet(ctx, tx, campaignID, characterID)
	if err != nil {
		return nil, err
	}
	q := s.queriesIn(tx)
	rows, err := q.ListCharacterEffects(ctx, []string{characterID})
	if err != nil {
		return nil, fmt.Errorf("list the character's effects: %w", err)
	}
	var mods []rules.EffectModifier
	for _, r := range rows {
		if conv.OrZero(r.SourceCharacterID) != casterID {
			mods = append(mods, modifiersOf(r.Modifiers)...)
		}
	}
	inFight, err := q.ListCombatEffectsOfCharacter(ctx, characterID)
	if err != nil {
		return nil, fmt.Errorf("list the effects in the combats: %w", err)
	}
	for _, st := range inFight {
		mods = append(mods, effectModifiers(st)...)
	}
	return enchant.Choices(sheet.Attacks, enchant.Bonuses(mods)), nil
}

// pickWeaponOutside is checkWeapon for a cast outside a combat.
func (s *Service) pickWeaponOutside(ctx context.Context, c *combatTx, m authz.Membership, plan *castPlan, key string) error {
	content, err := s.contentOf(ctx, c)
	if err != nil {
		return err
	}
	if def, ok := content.CombatSpellEffect(plan.spell); !ok || !enchant.IsWeaponSpell(def) {
		return nil
	}
	name, ok, err := enchant.PickEach(len(plan.g.targets), key, func(i int) ([]*playv1.WeaponChoice, error) {
		if t := plan.g.targets[i]; t.Player || viewerOf(m).picksAnyWeapon() {
			return s.weaponsOutside(ctx, c.tx, m.CampaignID, t.ID, plan.g.caster.ID)
		}
		return nil, nil
	})
	if err != nil || !ok {
		return cmp.Or(err, errWeaponNotEligible())
	}
	plan.osp.Spell.WeaponKey, plan.osp.Spell.WeaponName = key, name
	return nil
}

// fillOutsideWeapons lists, on the targets of GetCastOptions, the weapons the caller may pick, when the
// caster has a spell cast on one. A player reads those of the player characters not known to be beyond touch.
func (s *Service) fillOutsideWeapons(ctx context.Context, m authz.Membership, casterID string, out *playv1.GetCastOptionsResponse) error {
	content, err := s.roster.RulesContent(ctx, nil, m.CampaignID)
	if err != nil {
		return err
	}
	onWeapon := func(key string) bool {
		def, ok := content.CombatSpellEffect(key)
		return ok && enchant.IsWeaponSpell(def)
	}
	if !slices.ContainsFunc(out.Spells, func(sp *playv1.CastingSpell) bool { return onWeapon(sp.GetSpell().GetKey()) }) {
		return nil
	}
	all := viewerOf(m).picksAnyWeapon()
	for _, t := range out.Targets {
		if !all && (t.GetNpc() || (t.GetDistanceKnown() && t.GetDistanceFt() > touchFt)) {
			continue
		}
		if t.WeaponChoices, err = s.weaponsOutside(ctx, nil, m.CampaignID, t.GetCharacterId(), casterID); err != nil {
			return err
		}
	}
	enchant.Outside(out.Spells, out.Targets, onWeapon, all)
	return nil
}

// touchFt is the reach of a touch spell.
const touchFt = 5
