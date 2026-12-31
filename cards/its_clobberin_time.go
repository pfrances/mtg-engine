package cards

import "mtg-engine/model"

func itsClobberinTime() *model.OracleCard {
	return model.Sorcery(face("It's Clobberin' Time!", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordRebound),
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.ChooseOne(
				model.NewMode("Target creature you control deals damage equal to its power to target creature an opponent controls.",
					model.OnTwo(model.TargetPermanent(creatureYouControl()), model.TargetPermanent(anOpponentControls(creature())), func(ctx model.Ctx, yours, theirs []model.ObjectID) {
						if len(yours) == 1 && len(theirs) == 1 {
							ctx.Damage(yours[0], ctx.Object(yours[0]).Power, model.RecipientObject(theirs[0]))
						}
					})),
				model.NewMode("Destroy target artifact or enchantment.",
					model.On(model.TargetPermanent(artifactOrEnchantment()), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Destroy(targets...) })),
			)},
		},
	}))
}
