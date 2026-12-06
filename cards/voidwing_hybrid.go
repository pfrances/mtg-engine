package cards

import "mtg-engine/model"

// Flying. Toxic 1. When you proliferate, return Voidwing Hybrid from your graveyard to your hand.
func voidwingHybrid() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Voidwing Hybrid", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 1, model.ColorBlack: 1}},
		Oracle: "Flying\nToxic 1 (Players dealt combat damage by this creature also get a poison counter.)\nWhen you proliferate, return this card from your graveyard to your hand.",
		Types:  model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(phyrexian, "Bat"),
		Keywords: model.NewKeywordSet(model.KeywordFlying), Toxic: 1, Power: 2, Toughness: 1,
		Triggered: []model.TriggeredAbility{
			model.Whenever(model.Proliferate(model.You()), model.Do(func(ctx model.Ctx) {
				ctx.ReturnToHand(ctx.Source())
			})).Paragraph(3).
				FunctioningIn(model.ZoneGraveyard),
		},
	})
}
