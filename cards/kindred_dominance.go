package cards

import "mtg-engine/model"

func kindredDominance() *model.OracleCard {
	return model.Sorcery(face("Kindred Dominance", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) { ctx.Destroy(creaturesNotOfAChosenType(ctx)...) })},
		},
	}))
}
