package cards

import "mtg-engine/model"

// Flying.
func thrummingbird() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Thrummingbird", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 1}, Generic: 1},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(phyrexian, "Bird", "Horror"),
		Keywords: model.NewKeywordSet(model.KeywordFlying), Power: 1, Toughness: 1,
		Triggered: []model.TriggeredAbility{model.NewTriggeredAbility(thrummingbirdProliferates{})},
	})
}

// Whenever Thrummingbird deals combat damage to a player, proliferate.
type thrummingbirdProliferates struct {
	model.DealsCombatDamageToAPlayer[this]
	proliferates[model.PlayerDamaged]
}
