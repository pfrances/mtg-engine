package cards

import "mtg-engine/model"

func exorcise() *model.OracleCard {
	targets := model.Or(model.TargetPermanent(artifactOrEnchantment()), model.TargetPermanent(withPowerAtLeast(creature(), 4)))
	return model.Sorcery(face("Exorcise", model.CopiableValues{
		Abilities: []model.Ability{model.SpellAbility{Effect: model.On(targets, func(ctx model.Ctx, ids []model.ObjectID) { ctx.Exile(ids...) })}},
	}))
}
