package cards

import "mtg-engine/model"

func chronostutter() *model.OracleCard {
	return model.Instant(face("Chronostutter", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.PutIntoLibrary(model.LibraryPlacement{At: model.NthFromTop(2)}, targets...)
			})},
		},
	}))
}
