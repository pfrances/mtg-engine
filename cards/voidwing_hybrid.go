package cards

import "mtg-engine/model"

// Flying. Toxic 1. When you proliferate, return Voidwing Hybrid from your graveyard to your hand.
func voidwingHybrid() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Voidwing Hybrid", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 1, model.ColorBlack: 1}},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(phyrexian, "Bat"),
		Keywords: model.NewKeywordSet(model.KeywordFlying), Toxic: 1, Power: 2, Toughness: 1,
		Triggered: []model.TriggeredAbility{
			// It functions in the graveyard, the zone its effect moves the card from (113.6m).
			model.Whenever(youProliferate(), func(ctx model.Ctx, _ model.Proliferated) {
				ctx.ReturnToHand(ctx.Source())
			}).FunctioningIn(model.ZoneGraveyard),
		},
	})
}
