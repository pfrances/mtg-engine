package cards

import "mtg-engine/model"

func witchsClinic() *model.OracleCard {
	return model.Permanent(face("Witch's Clinic", model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(model.Mana{model.ColorColorless: 1}),
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(2), Tap: true},
				Effect: model.On(model.TargetPermanent(commander()), func(ctx model.Ctx, targets []model.ObjectID) {
					ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordLifelink)}}})
				}),
			},
		},
	}))
}
