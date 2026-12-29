package cards

import "mtg-engine/model"

func fireblast() *model.OracleCard {
	mountains := model.ObjectFilter{Subtypes: model.ListOf("Mountain")}
	return model.Instant(face("Fireblast", model.CopiableValues{
		AlternativeCosts: []model.AlternativeCost{model.RatherThanPayingManaCost(model.Cost{SacrificeN: model.NamedCost{N: 2, Filter: &mountains}})},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.AnyTarget(), func(ctx model.Ctx, targets []model.Recipient) { ctx.Damage(ctx.Source(), 4, targets...) })},
		},
	}))
}
