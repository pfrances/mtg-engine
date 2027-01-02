package cards

import "mtg-engine/model"

// fetchLand is a land with "{T}, Sacrifice this land:" the effect, its only ability.
func fetchLand(name string, effect func(model.Ctx)) *model.OracleCard {
	return model.Permanent(face(name, model.CopiableValues{
		Abilities: []model.Ability{
			model.ActivatedAbility{Cost: model.Cost{Tap: true, SacrificeSelf: true}, Effect: model.Do(effect)},
		},
	}))
}

func expanse(name string) *model.OracleCard {
	return fetchLand(name, func(ctx model.Ctx) { searchesForABasicLand(ctx, ctx.You(), true) })
}

func evolvingWilds() *model.OracleCard { return expanse("Evolving Wilds") }

func vibrantCityscape() *model.OracleCard { return expanse("Vibrant Cityscape") }
