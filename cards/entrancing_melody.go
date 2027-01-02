package cards

import "mtg-engine/model"

func entrancingMelody() *model.OracleCard {
	return model.Sorcery(face("Entrancing Melody", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(
				model.TargetPermanent(where(creature(), func(v model.View, o model.Object) bool { return o.ManaValue() == v.X() })),
				func(ctx model.Ctx, targets []model.ObjectID) {
					ctx.Create(model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{model.GainControl{}}})
				})},
		},
	}))
}
