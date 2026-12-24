package cards

import "mtg-engine/model"

func shatteredLandscape() *model.OracleCard {
	wanted := basicLand()
	wanted.Subtypes = model.ListOf("Mountain", "Plains", "Swamp")
	return model.Permanent(face("Shattered Landscape", model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(one(model.ColorColorless)),
			model.ActivatedAbility{
				Cost: model.Cost{Tap: true, SacrificeSelf: true},
				Effect: model.Do(func(ctx model.Ctx) {
					ctx.PutOntoBattlefield(model.Entering{Tapped: true}, ctx.Search(ctx.You(), 1, wanted)...)
					ctx.Shuffle(ctx.You()) // 701.24a: even a search that finds nothing
				}),
			},
			model.Cycling(model.Cost{Mana: cost(0, red, white, black)}),
		},
	}))
}
