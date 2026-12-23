package cards

import "mtg-engine/model"

func dissentersDeliverance() *model.OracleCard {
	return model.Instant(face("Dissenter's Deliverance", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact)}), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Destroy(targets...) })},
			model.Cycling(model.Cost{Mana: cost(0, model.ColorGreen)}),
		},
	}))
}
