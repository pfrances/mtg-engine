package cards

import "mtg-engine/model"

func turnToFrog() *model.OracleCard {
	return model.Instant(face("Turn to Frog", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{
					model.SetCreatureTypes{Types: model.Fixed(model.ListOf("Frog"))},
					model.SetColors{Colors: model.NewColors(model.ColorBlue)},
					model.LoseAll{},
					model.SetPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})},
				}})
			})},
		},
	}))
}
