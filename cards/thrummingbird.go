package cards

import (
	"mtg-engine/engine"
	"mtg-engine/model"
	"mtg-engine/trigger"
)

// Flying. Whenever Thrummingbird deals combat damage to a player, proliferate.
func thrummingbird() *engine.OracleCard {
	return engine.Permanent(engine.CopiableValues{
		Name: "Thrummingbird", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 1}, Generic: 1},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(phyrexian, "Bird", "Horror"),
		Keywords: model.NewKeywordSet(model.KeywordFlying), Power: 1, Toughness: 1,
		Triggered: []engine.TriggeredAbility{
			engine.Whenever(trigger.DealsCombatDamageToAPlayer(this()), engine.Ctx.Proliferate),
		},
	})
}
