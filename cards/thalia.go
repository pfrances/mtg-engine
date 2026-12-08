package cards

import "mtg-engine/model"

// First strike
// Noncreature spells cost {1} more to cast.
func thaliaGuardianOfThraben() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Thalia, Guardian of Thraben", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}, Generic: 1},
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types:      model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(human, "Soldier"), Power: 2, Toughness: 1,
		Keywords: model.NewKeywordSet(model.KeywordFirstStrike),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CostMore(1, func(_ model.View, c model.Casting) bool { return !c.Spell.Types.Has(model.CardTypeCreature) })}}}},
		},
	})
}
