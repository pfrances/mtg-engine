package cards

import (
	"slices"

	"mtg-engine/model"
)

func hullBreach() *model.OracleCard {
	destroy := func(ctx model.Ctx, targets []model.ObjectID) { ctx.Destroy(targets...) }
	return model.Sorcery(face("Hull Breach", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.ChooseOne(
				model.NewMode("Destroy target artifact.", model.On(model.TargetPermanent(artifact()), destroy)),
				model.NewMode("Destroy target enchantment.", model.On(model.TargetPermanent(enchantment()), destroy)),
				model.NewMode("Destroy target artifact and target enchantment.",
					model.OnTwo(model.TargetPermanent(artifact()), model.TargetPermanent(enchantment()), func(ctx model.Ctx, artifacts, enchantments []model.ObjectID) {
						ctx.Destroy(slices.Compact(slices.Concat(artifacts, enchantments))...) // one permanent may be both targets (115.3)
					})),
			)},
		},
	}))
}
