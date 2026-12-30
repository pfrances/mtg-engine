package cards

import (
	"slices"

	"mtg-engine/model"
)

func lootExuberantExplorer() *model.OracleCard {
	return creatureCard(face("Loot, Exuberant Explorer", model.CopiableValues{
		Abilities: []model.Ability{
			additionalLandPlays(1),
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(4, green, green), Tap: true},
				Effect: model.Do(func(ctx model.Ctx) {
					top := ctx.LookAtTop(ctx.You(), 6)
					lands := len(ctx.Permanents(youControl(land())))
					fitting := slices.DeleteFunc(slices.Clone(top), func(id model.ObjectID) bool {
						o := ctx.Object(id)
						return !o.Types.Has(model.CardTypeCreature) || o.ManaValue() > lands
					})
					if chosen, ok := ctx.MayChoose(ctx.You(), model.Purpose{Action: model.ActionPutOntoBattlefield}, fitting); ok {
						ctx.Reveal(chosen)
						ctx.PutOntoBattlefield(model.Entering{}, chosen)
						top = slices.DeleteFunc(top, func(id model.ObjectID) bool { return id == chosen })
					}
					ctx.PutIntoLibrary(onTheBottomInARandomOrder(), top...)
				}),
			},
		},
	}))
}
