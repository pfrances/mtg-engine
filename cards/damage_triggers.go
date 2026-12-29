package cards

import "mtg-engine/model"

// thisIsDealtDamage is "this creature is dealt damage", once for the damage dealt to it at one time, however many sources deal it (603.2c).
// It determines the amounts dealt.
func thisIsDealtDamage() model.TriggerCondition[model.Group[struct{}, int]] {
	return model.InGroups(func(v model.View, e model.DamageDealt) (struct{}, int, bool) {
		id, ok := e.To.Object()
		return struct{}{}, e.Amount, ok && id == v.Source()
	})
}
