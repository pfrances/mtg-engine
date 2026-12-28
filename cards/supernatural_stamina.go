package cards

import "mtg-engine/model"

func supernaturalStamina() *model.OracleCard {
	returns := model.WheneverThat(model.Dies(model.This()), model.DoThat(func(ctx model.Ctx, died model.List[model.LeftZone]) {
		if left, ok := died.First(); ok {
			ctx.PutOntoBattlefield(model.Entering{Under: model.OwnersControl{}, Tapped: true}, left.Became)
		}
	}))
	return model.Instant(face("Supernatural Stamina", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{
					model.ModifyPT{PT: model.Fixed(model.PT{Power: 2})}, model.GrantAbility{Ability: returns},
				}})
			})},
		},
	}))
}
