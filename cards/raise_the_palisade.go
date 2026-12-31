package cards

import "mtg-engine/model"

func raiseThePalisade() *model.OracleCard {
	return model.Sorcery(face("Raise the Palisade", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) { ctx.ReturnToHand(creaturesNotOfAChosenType(ctx)...) })},
		},
	}))
}
