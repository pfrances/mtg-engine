package cards

import "mtg-engine/model"

func thoughtcast() *model.OracleCard {
	return model.Sorcery(face("Thoughtcast", model.CopiableValues{
		Cast: affinityFor(artifact()),
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) { ctx.Draw(2, ctx.You()) })},
		},
	}))
}
