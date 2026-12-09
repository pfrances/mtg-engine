package cards

import "mtg-engine/model"

func turnToFrog() *model.OracleCard {
	return model.PartlyWired(model.Instant(face("Turn to Frog", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{
					model.SetCreatureTypes{Types: model.ListOf("Frog")},
					model.LoseAll{},
					model.SetPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})},
				}})
			})},
		},
	})), "the blue color it gives: the engine has no effect that changes a color (105.3, 613.1e, #136)")
}
