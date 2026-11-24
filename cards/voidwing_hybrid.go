package cards

import (
	"mtg-engine/engine"
	"mtg-engine/model"
	"mtg-engine/trigger"
)

// Flying. Toxic 1. When you proliferate, return Voidwing Hybrid from your graveyard to your hand.
func voidwingHybrid() *engine.OracleCard {
	return engine.Permanent(engine.CopiableValues{
		Name: "Voidwing Hybrid", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 1, model.ColorBlack: 1}},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(phyrexian, "Bat"),
		Keywords: model.NewKeywordSet(model.KeywordFlying), Toxic: 1, Power: 2, Toughness: 1,
		Triggered: []engine.TriggeredAbility{
			engine.Whenever(trigger.YouProliferate(), func(ctx engine.Ctx) {
				ctx.ReturnToHand(ctx.Source())
			}).FunctioningIn(model.ZoneGraveyard), // the zone its effect moves the card from (113.6m)
		},
	})
}
