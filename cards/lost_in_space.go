package cards

import "mtg-engine/model"

func lostInSpace() *model.OracleCard {
	return model.Instant(face("Lost in Space", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(artifactOrCreature()), func(ctx model.Ctx, targets []model.ObjectID) {
				for _, target := range targets {
					ownerPutsOnTopOrBottom(ctx, target)
				}
				ctx.Surveil(ctx.You(), 1)
			})},
		},
	}))
}

// ownerPutsOnTopOrBottom is "[the object]'s owner puts it on their choice of the top or bottom of their library.".
func ownerPutsOnTopOrBottom(ctx model.Ctx, id model.ObjectID) {
	at := ctx.ChooseLibraryPosition(ctx.Object(id).Owner, model.LibraryPositionTop, model.LibraryPositionBottom)
	ctx.PutIntoLibrary(model.LibraryPlacement{At: at}, id)
}
