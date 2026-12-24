package cards

import "mtg-engine/model"

func valorousStance() *model.OracleCard {
	tough := where(creature(), func(_ model.View, o model.Object) bool { return o.Toughness >= 4 })
	return model.Instant(face("Valorous Stance", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.ChooseOne(
				model.NewMode("Target creature gains indestructible until end of turn.", model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, creatures []model.ObjectID) {
					ctx.Create(model.UntilEndOfTurn, model.Continuous{
						Objects: model.TheseObjects(creatures),
						Mods:    []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordIndestructible)}},
					})
				})),
				model.NewMode("Destroy target creature with toughness 4 or greater.", model.On(model.TargetPermanent(tough), func(ctx model.Ctx, creatures []model.ObjectID) { ctx.Destroy(creatures...) })),
			)},
		},
	}))
}
