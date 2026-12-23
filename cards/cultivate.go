package cards

import (
	"slices"

	"mtg-engine/model"
)

func cultivate() *model.OracleCard {
	return searchesForTwoBasicLands("Cultivate")
}

// searchesForTwoBasicLands returns the spell "Search your library for up to two basic land cards, reveal those cards, put one onto the battlefield tapped
// and the other into your hand, then shuffle". Nothing is revealed, as the engine has no hidden information to show.
// One found alone is the one put onto the battlefield, the caster having no other to choose.
// The two moves are two events, where one instruction moves both at once (608.2f): Ctx has no single event for two zones, and no card here tells the two apart.
func searchesForTwoBasicLands(name string) *model.OracleCard {
	return model.Sorcery(face(name, model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				found := ctx.Search(ctx.You(), 2, basicLand())
				if onto, ok := ctx.Choose(ctx.You(), model.Purpose{Action: model.ActionPutOntoBattlefield}, found); ok {
					ctx.PutOntoBattlefield(model.Entering{Tapped: true}, onto)
					ctx.PutIntoHand(slices.DeleteFunc(found, func(id model.ObjectID) bool { return id == onto })...)
				}
				ctx.Shuffle(ctx.You()) // 701.24a: even a search that finds nothing
			})},
		},
	}))
}
