package cards

import "mtg-engine/model"

func unification() *model.OracleCard {
	return model.Permanent(face("Unification", model.CopiableValues{
		Abilities: []model.Ability{
			model.Chapter(1, model.On(model.UpTo(1, model.TargetPermanent(creature())), drawTwoThenShuffleIn)).Paragraph(2),
			model.Chapter(2, model.Do(putASpacecraftFromHandOrGraveyard)).Paragraph(3),
			model.Chapter(3, model.On(model.TargetOpponent(), func(ctx model.Ctx, opponents []model.PlayerID) {
				ctx.Draw(2, append([]model.PlayerID{ctx.You()}, opponents...)...)
			})).Paragraph(4),
		},
	}))
}

// drawTwoThenShuffleIn has the owner of the creature, if one was targeted, draw two cards, then shuffle it into their library.
func drawTwoThenShuffleIn(ctx model.Ctx, creatures []model.ObjectID) {
	for _, id := range creatures {
		owner := ctx.Object(id).Owner
		ctx.Draw(2, owner)
		ctx.PutIntoLibrary(model.LibraryPlacement{At: model.LibraryPositionTop}, id)
		ctx.Shuffle(owner)
	}
}

// putASpacecraftFromHandOrGraveyard is "you may put a Spacecraft card from your hand or graveyard onto the battlefield".
func putASpacecraftFromHandOrGraveyard(ctx model.Ctx) {
	spacecraft := model.ObjectFilter{Subtypes: model.ListOf("Spacecraft")}
	cards := append(ctx.Hand(ctx.You(), spacecraft), ctx.Graveyard(ctx.You(), spacecraft)...)
	ctx.PutOntoBattlefield(model.Entering{}, ctx.ChooseSome(ctx.You(), model.Purpose{Action: model.ActionPutOntoBattlefield}, 0, 1, cards)...)
}
