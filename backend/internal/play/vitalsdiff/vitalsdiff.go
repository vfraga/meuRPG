// Package vitalsdiff is what a change of a character's vitals is, over plain values: the changes a heal and a damage on a
// beast form ask for, the states one ended, and the payload of the event of a correction (the numbers before and after).
package vitalsdiff

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"

	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	"github.com/PuraFome/meuRPG/backend/internal/platform/conv"
	"github.com/PuraFome/meuRPG/backend/internal/rules/combat"
)

// Numbers are the numbers a session event keeps about a character's
// vitals: no names, no free text (docs/privacy.md).
type Numbers struct {
	HitPointsCurrent   int32   `json:"hit_points_current"`
	HitPointsTemporary int32   `json:"hit_points_temporary"`
	SpellSlotsUsed     []int32 `json:"spell_slots_used,omitempty"` // index 0 is spell level 1
	PactSlotsUsed      int32   `json:"pact_slots_used,omitempty"`
	HitDiceUsed        int32   `json:"hit_dice_used"`
	// ResourcesUsed are the uses spent of the class and race resources, by
	// resource key.
	ResourcesUsed map[string]int32 `json:"resources_used,omitempty"`
	// The beast of a Wild Shape form and its hit points (MR-037), when there is one.
	WildShapeBeast string `json:"wild_shape_beast,omitempty"`
	WildShapeHP    int32  `json:"wild_shape_hp,omitempty"`
}

func numbersOf(v *playv1.CharacterVitals) Numbers {
	n := Numbers{
		HitPointsCurrent:   v.GetHitPointsCurrent(),
		HitPointsTemporary: v.GetHitPointsTemporary(),
		PactSlotsUsed:      v.GetPactSlots().GetUsed(),
		HitDiceUsed:        v.GetHitDiceUsed(),
		WildShapeBeast:     v.GetWildShape().GetBeastKey(),
		WildShapeHP:        v.GetWildShape().GetHitPointsCurrent(),
	}
	for _, r := range v.GetResources() {
		if r.GetUsed() > 0 {
			if n.ResourcesUsed == nil {
				n.ResourcesUsed = map[string]int32{}
			}
			n.ResourcesUsed[r.GetKey()] = r.GetUsed()
		}
	}
	for _, slot := range v.GetSpellSlots() {
		level := int(slot.GetLevel())
		if level < 1 || level > 9 {
			continue // never: the characters module sends levels 1 to 9
		}
		for len(n.SpellSlotsUsed) < level {
			n.SpellSlotsUsed = append(n.SpellSlotsUsed, 0)
		}
		n.SpellSlotsUsed[level-1] = slot.GetUsed()
	}
	return n
}

// Payload is a character_vitals_adjusted event's payload: the numbers
// before and after, so the history can tell what the master changed and,
// later, undo it.
func Payload(before, after *playv1.CharacterVitals) ([]byte, error) {
	b, err := json.Marshal(struct {
		Before Numbers `json:"before"`
		After  Numbers `json:"after"`
	}{numbersOf(before), numbersOf(after)})
	if err != nil {
		return nil, fmt.Errorf("encode the event payload: %w", err)
	}
	return b, nil
}

// HealRequest is the change of a player's character's vitals that a heal of amount makes, and the hit points it regains: up to
// the maximum, and in a beast form the healing is the beast's (MR-037). Both the combat's heal and the heal outside a combat
// write it, so they agree.
func HealRequest(now *playv1.CharacterVitals, amount int32) (*playv1.AdjustCharacterVitalsRequest, int32) {
	if w := now.GetWildShape(); w != nil {
		r := combat.ApplyHeal(int(w.GetHitPointsCurrent()), int(w.GetHitPointsMax()), int(amount))
		return &playv1.AdjustCharacterVitalsRequest{WildShapeHitPointsCurrent: new(clamp(r.HP))}, clamp(r.Healed)
	}
	r := combat.ApplyHeal(int(now.GetHitPointsCurrent()), int(now.GetHitPointsMax()), int(amount))
	return &playv1.AdjustCharacterVitalsRequest{HitPointsCurrent: new(clamp(r.HP))}, clamp(r.Healed)
}

// EndedBetween are the states the vitals had before and no longer have after.
func EndedBetween(before, after *playv1.CharacterVitals) []*playv1.ActiveState {
	var out []*playv1.ActiveState
	for _, st := range before.GetActiveStates() {
		if !slices.ContainsFunc(after.GetActiveStates(), func(a *playv1.ActiveState) bool { return a.GetKey() == st.GetKey() }) {
			out = append(out, st)
		}
	}
	return out
}

// BeastDamageRequest is the vitals change a damage makes on a druid in a beast
// form (RN-02, SRD): the beast's pool takes it, with no temporary hit points; when
// the beast falls (left 0), what is left (carried) goes to the druid's own pool
// and temporary hit points. It does not end the form.
func BeastDamageRequest(now *playv1.CharacterVitals, amount int32) (req *playv1.AdjustCharacterVitalsRequest, left, carried int32) {
	w := now.GetWildShape()
	left = clamp(combat.ApplyDamage(int(w.GetHitPointsCurrent()), 0, int(amount)).HP)
	req = &playv1.AdjustCharacterVitalsRequest{WildShapeHitPointsCurrent: &left}
	if left == 0 {
		carried = max(amount-w.GetHitPointsCurrent(), 0)
		if carried > 0 {
			dmg := combat.ApplyDamage(int(now.GetHitPointsCurrent()), int(now.GetHitPointsTemporary()), int(carried))
			hp, temp := clamp(dmg.HP), clamp(dmg.TempHP)
			req.HitPointsCurrent, req.HitPointsTemporary = &hp, &temp
		}
	}
	return req, left, carried
}

// clamp keeps a number of hit points between 0 and the largest int32.
func clamp(n int) int32 { return conv.Int32(min(max(n, 0), math.MaxInt32)) }

// IsDown says whether the vitals are of a character at 0 hit points.
func IsDown(v *playv1.CharacterVitals) bool {
	return v.GetHitPointsMax() > 0 && v.GetHitPointsCurrent() == 0
}

// SlotUsedAfter is the count of used slots after a spend or a give-back; false when a spend
// finds none free. A give-back above the total is cut to it, and never goes below 0.
func SlotUsedAfter(current, total, delta int32) (int32, bool) {
	used := current + delta
	if used > total {
		if delta >= 0 {
			return 0, false
		}
		used = total
	}
	return max(used, 0), true
}
