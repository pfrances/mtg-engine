package cards

import "mtg-engine/model"

// What several cards say of the power of the creatures you control.

// greatestPower is "the greatest power among creatures you control".
func greatestPower(v model.View) int {
	greatest := 0
	for _, id := range v.Permanents(creatureYouControl()) {
		greatest = max(greatest, v.Object(id).Power)
	}
	return greatest
}

// youControlACreatureWithPower is "you control a creature with power n or greater".
func youControlACreatureWithPower(v model.View, n int) bool {
	return len(v.Permanents(withPowerAtLeast(creatureYouControl(), n))) > 0
}

// totalPower is the total power of the creatures: the sum of their powers, negative ones included.
// powerOf is the total power of the objects as given, such as those kept as they were.
func powerOf(objects []model.Object) int {
	total := 0
	for _, o := range objects {
		total += o.Power
	}
	return total
}

// totalPower is the total power of the objects as they are.
func totalPower(v model.View, ids []model.ObjectID) int {
	total := 0
	for _, id := range ids {
		total += v.Object(id).Power
	}
	return total
}
