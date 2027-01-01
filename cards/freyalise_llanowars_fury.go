package cards

import "mtg-engine/model"

func freyaliseLlanowarsFury() *model.OracleCard {
	return model.Permanent(face("Freyalise, Llanowar's Fury", model.CopiableValues{
		MayBeCommander: true,
		Abilities: []model.Ability{
			model.LoyaltyAbility(2, model.Do(func(ctx model.Ctx) { ctx.CreateTokens(elfDruidToken(), 1) })),
			model.LoyaltyAbility(-2, model.On(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeEnchantment)}),
				func(ctx model.Ctx, targets []model.ObjectID) { ctx.Destroy(targets...) })),
			model.LoyaltyAbility(-6, model.Do(func(ctx model.Ctx) {
				ctx.Draw(len(ctx.Permanents(youControl(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Colors: model.NewColors(model.ColorGreen)}))), ctx.You())
			})),
		},
	}))
}

// elfDruidToken is a "1/1 green Elf Druid creature token with "{T}: Add {G}."".
func elfDruidToken() model.Token {
	const tapForGreen = "{T}: Add {G}."
	return model.CreatureToken(1, 1, model.NewColors(model.ColorGreen), "Elf", "Druid").WithAbilities(tapForGreen, model.AddsMana(one(green)))
}
