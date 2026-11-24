package cards

import "mtg-engine/model"

// All creatures lose all abilities and have base power and toughness 1/1.
func humility() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Humility", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 2}, Generic: 2}, Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: model.AbilitiesOf(model.Continuously(creature(), model.LosesAllAbilities(), model.HasBasePT(1, 1))),
	})
}
