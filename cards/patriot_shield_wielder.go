package cards

import "mtg-engine/model"

func patriotShieldWielder() *model.OracleCard {
	return creatureCard(face("Patriot, Shield Wielder", model.CopiableValues{
		Abilities: []model.Ability{
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(2), Tap: true},
				Effect: model.On(model.TargetPermanent(another(creatureYouControl())), func(ctx model.Ctx, targets []model.ObjectID) {
					ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{
						model.ModifyPT{PT: model.Fixed(model.PT{Power: 2})},
						model.AddKeywords{Keywords: keywords(model.KeywordHexproof)},
					}})
				}),
			},
		},
	}))
}
