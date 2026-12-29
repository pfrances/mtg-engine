package cards

import "mtg-engine/model"

func scavengerGrounds() *model.OracleCard {
	desert := model.ObjectFilter{Subtypes: model.ListOf("Desert")}
	return model.Permanent(face("Scavenger Grounds", model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(model.Mana{model.ColorColorless: 1}),
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(2), Tap: true, SacrificeN: model.NamedCost{N: 1, Filter: &desert}},
				Effect: model.Do(func(ctx model.Ctx) {
					var all []model.ObjectID
					for _, p := range ctx.Players() {
						all = append(all, ctx.Graveyard(p, model.ObjectFilter{})...)
					}
					ctx.Exile(all...)
				}),
			},
		},
	}))
}
