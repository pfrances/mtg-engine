package cards

import "mtg-engine/model"

func proteusStaff() *model.OracleCard {
	return model.Permanent(face("Proteus Staff", model.CopiableValues{
		Abilities: []model.Ability{
			model.ActivatedAbility{
				Cost:         model.Cost{Mana: cost(2, model.ColorBlue), Tap: true},
				SorcerySpeed: true,
				Effect: model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
					for _, id := range targets {
						proteus(ctx, id)
					}
				}),
			},
		},
	}))
}

// proteus puts the creature on the bottom of its owner's library, then has its controller reveal the library down to its first creature card, which they put onto
// the battlefield, and the rest on the bottom.
func proteus(ctx model.Ctx, id model.ObjectID) {
	controller := ctx.Object(id).Controller
	bottom := model.LibraryPlacement{At: model.LibraryPositionBottom}
	ctx.PutIntoLibrary(bottom, id)
	found, rest := revealUntilOne(ctx, controller, isCreatureCard)
	ctx.PutOntoBattlefield(model.Entering{Under: model.ControlOf(controller)}, found...)
	ctx.PutIntoLibrary(bottom, rest...)
}
