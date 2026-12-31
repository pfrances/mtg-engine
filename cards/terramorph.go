package cards

import "mtg-engine/model"

func terramorph() *model.OracleCard {
	return model.Sorcery(face("Terramorph", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordRebound),
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) { searchesForABasicLand(ctx, ctx.You(), false) })},
		},
	}))
}
