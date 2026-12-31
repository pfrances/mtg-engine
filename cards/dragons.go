package cards

import "mtg-engine/model"

const subtypeDragon = "Dragon" // creature type (205.3m) several cards share

// dragon is "Dragon": any permanent with the creature type, a creature or not.
func dragon() model.ObjectFilter {
	return model.ObjectFilter{Subtypes: model.ListOf(subtypeDragon)}
}

// dragonsYouControl is "the number of Dragons you control", for the source of an entering ability's damage.
func dragonsYouControl(v model.View, _ model.ObjectID) int {
	return len(v.Permanents(youControl(dragon())))
}

// dragonSpellsCostLess is "Dragon spells you cast cost {n} less to cast.".
func dragonSpellsCostLess(n int) model.Static {
	return model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CostLess(n, model.CostFilterOf(youCastSpellOf(subtypeDragon)))}}}}
}

// dragonToken is a red Dragon creature token with flying, of the power and toughness given.
func dragonToken(size int) *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Dragon Token", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(subtypeDragon), Power: size, Toughness: size,
		ColorIndicator: model.NewColors(model.ColorRed), Keywords: keywords(model.KeywordFlying),
	})
}
