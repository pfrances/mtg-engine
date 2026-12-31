package cards

import "mtg-engine/model"

func ripApart() *model.OracleCard {
	return model.Sorcery(face("Rip Apart", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.ChooseOne(
				model.NewMode("Rip Apart deals 3 damage to target creature or planeswalker.",
					model.On(model.TargetPermanent(creatureOrPlaneswalker()), func(ctx model.Ctx, targets []model.ObjectID) {
						ctx.Damage(ctx.Source(), 3, model.RecipientObjects(targets...)...)
					})),
				model.NewMode("Destroy target artifact or enchantment.",
					model.On(model.TargetPermanent(artifactOrEnchantment()), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Destroy(targets...) })),
			)},
		},
	}))
}
