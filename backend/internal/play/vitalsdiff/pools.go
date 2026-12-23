package vitalsdiff

import (
	playv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/play/v1"
	rulesv1 "github.com/PuraFome/meuRPG/backend/gen/meurpg/rules/v1"
)

// PoolLeft is the points a resource has left in a character's vitals, and its key's usage.
func PoolLeft(v *playv1.CharacterVitals, key string) (left int32, found bool) {
	for _, r := range v.GetResources() {
		if r.GetKey() == key {
			return r.GetTotal() - r.GetUsed(), true
		}
	}
	return 0, false
}

// PoolName is the Portuguese name of the resource pool key, "" for a pool the character does not have.
func PoolName(v *playv1.CharacterVitals, key string) string {
	for _, r := range v.GetResources() {
		if r.GetKey() == key {
			return r.GetNamePt()
		}
	}
	return ""
}

// PoolRecharge is when the resource pool key comes back, RECHARGE_UNSPECIFIED for a pool the character does not have.
func PoolRecharge(v *playv1.CharacterVitals, key string) rulesv1.Recharge {
	for _, r := range v.GetResources() {
		if r.GetKey() == key {
			return r.GetRecharge()
		}
	}
	return rulesv1.Recharge_RECHARGE_UNSPECIFIED
}
