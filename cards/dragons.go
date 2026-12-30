package cards

import "mtg-engine/model"

const subtypeDragon = "Dragon" // creature type (205.3m) several cards share

// dragon is "Dragon": any permanent with the creature type, a creature or not.
func dragon() model.ObjectFilter {
	return model.ObjectFilter{Subtypes: model.ListOf(subtypeDragon)}
}

// dragonSpellsCostLess is "Dragon spells you cast cost {n} less to cast.".
func dragonSpellsCostLess(n int) model.Static {
	return model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CostLess(n, youCastSpellOf(subtypeDragon))}}}}
}
