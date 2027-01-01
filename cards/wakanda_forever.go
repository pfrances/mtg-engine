package cards

import (
	"slices"

	"mtg-engine/model"
)

func wakandaForever() *model.OracleCard {
	return model.Sorcery(face("Wakanda Forever!", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				rest := revealTop(ctx, ctx.You(), 6)
				take := func(purpose model.Action) (model.ObjectID, bool) {
					var permanents []model.ObjectID
					for _, id := range rest {
						if ctx.Object(id).Types.IsPermanent() {
							permanents = append(permanents, id)
						}
					}
					card, ok := ctx.MayChoose(ctx.You(), model.Purpose{Action: purpose}, permanents)
					if ok {
						rest = slices.DeleteFunc(rest, func(id model.ObjectID) bool { return id == card })
					}
					return card, ok
				}
				if card, ok := take(model.ActionPutOntoBattlefield); ok {
					entering := model.Entering{Under: model.ControlOf(ctx.You()), Counters: model.CountersOf(model.CounterKindIndestructible, 1)}
					ctx.PutOntoBattlefield(entering, card)
				}
				if card, ok := take(model.ActionPutIntoHand); ok {
					ctx.PutIntoHand(card)
				}
				ctx.PutIntoGraveyard(rest...)
			})},
		},
	}))
}
