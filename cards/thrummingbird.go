package cards

import "mtg-engine/model"

// Flying. Whenever Thrummingbird deals combat damage to a player, proliferate.
func thrummingbird() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Thrummingbird", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 1}, Generic: 1},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(phyrexian, "Bird", "Horror"),
		Power: 1, Toughness: 1,
		Abilities: model.AbilitiesOf(
			model.KeywordFlying,
			model.Whenever(model.DealsCombatDamageToAPlayer(this()), model.Ctx.Proliferate),
		),
	})
}
