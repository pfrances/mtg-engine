package cards

import "mtg-engine/model"

func theEldestReborn() *model.OracleCard {
	return model.Permanent(face("The Eldest Reborn", model.CopiableValues{
		Abilities: []model.Ability{
			model.Chapter(1, model.Do(func(ctx model.Ctx) { ctx.SacrificeChosen(1, creatureOrPlaneswalker(), ctx.Opponents()...) })).Paragraph(2),
			model.Chapter(2, model.Do(func(ctx model.Ctx) { ctx.Discard(model.Discarding{N: 1}, ctx.Opponents()...) })).Paragraph(3),
			model.Chapter(3, model.On(model.TargetCardIn(model.ZoneGraveyard, creatureOrPlaneswalker()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.PutOntoBattlefield(model.Entering{}, targets...)
			})).Paragraph(4),
		},
	}))
}
