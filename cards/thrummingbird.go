package cards

import "mtg-engine/model"

// Flying. Whenever Thrummingbird deals combat damage to a player, proliferate.
func thrummingbird() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Thrummingbird", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 1}, Generic: 1},
		Oracle: "Flying\nWhenever this creature deals combat damage to a player, proliferate. (Choose any number of permanents and/or players, then give each another counter of each kind already there.)",
		Types:  model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(phyrexian, "Bird", "Horror"),
		Keywords: model.NewKeywordSet(model.KeywordFlying), Power: 1, Toughness: 1,
		Triggered: []model.TriggeredAbility{
			model.Whenever(model.DealCombatDamage(model.This(), model.APlayer()), model.Do(model.Ctx.Proliferate)).Paragraph(2),
		},
	})
}
