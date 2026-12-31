package cards

import (
	"slices"

	"mtg-engine/model"
)

func expressiveIteration() *model.OracleCard {
	return model.Sorcery(face("Expressive Iteration", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				rest := ctx.LookAtTop(ctx.You(), 3)
				take := func(purpose model.Action) []model.ObjectID {
					card, ok := ctx.Choose(ctx.You(), model.Purpose{Action: purpose}, rest)
					if !ok {
						return nil
					}
					rest = slices.DeleteFunc(rest, func(id model.ObjectID) bool { return id == card })
					return []model.ObjectID{card}
				}
				ctx.PutIntoHand(take(model.ActionPutIntoHand)...)
				ctx.PutIntoLibrary(model.LibraryPlacement{At: model.LibraryPositionBottom}, take(model.ActionPutOnBottom)...)
				exiled := model.Became(ctx.Exile(take(model.ActionExile)...))
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Rules: playFromExile(model.TheseObjects(exiled))})
			})},
		},
	}))
}
