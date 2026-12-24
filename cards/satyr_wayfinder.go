package cards

import (
	"slices"

	"mtg-engine/model"
)

func satyrWayfinder() *model.OracleCard {
	return creatureCard(face("Satyr Wayfinder", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) {
				// Nothing is revealed, as the engine has no hidden information to show.
				top := ctx.LookAtTop(ctx.You(), 4)
				var lands []model.ObjectID
				for _, id := range top {
					if ctx.Object(id).Types.Has(model.CardTypeLand) {
						lands = append(lands, id)
					}
				}
				if chosen, ok := ctx.MayChoose(ctx.You(), model.Purpose{Action: model.ActionReturnToHand}, lands); ok {
					ctx.PutIntoHand(chosen)
					top = slices.DeleteFunc(top, func(id model.ObjectID) bool { return id == chosen })
				}
				ctx.PutIntoGraveyard(top...)
			})).Paragraph(1),
		},
	}))
}
