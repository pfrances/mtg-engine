package cards

import "mtg-engine/model"

func fracture() *model.OracleCard {
	return model.Instant(face("Fracture", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(
				model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeEnchantment, model.CardTypePlaneswalker)}),
				func(ctx model.Ctx, targets []model.ObjectID) { ctx.Destroy(targets...) })},
		},
	}))
}
