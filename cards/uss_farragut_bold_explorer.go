package cards

import "mtg-engine/model"

func ussFarragutBoldExplorer() *model.OracleCard {
	return model.Permanent(face("U.S.S. Farragut, Bold Explorer", model.CopiableValues{
		Abilities: append([]model.Ability{
			model.Whenever(model.Enters(model.A(youControl(land()))), model.Do(putACreatureToGoUnderTheLibrary)).Paragraph(1),
			model.Station(),
		}, model.Stations(model.StationSymbol{N: 7, Keywords: keywords(model.KeywordFlying), PT: ptBox("U.S.S. Farragut, Bold Explorer")})...),
	}))
}

// putACreatureToGoUnderTheLibrary may put a creature card from the hand onto the battlefield with haste, and has it put on the bottom of the library at the next
// end step, which draws a card when it is (603.7c, 603.12).
func putACreatureToGoUnderTheLibrary(ctx model.Ctx) {
	card, ok := ctx.MayChoose(ctx.You(), model.Purpose{Action: model.ActionPutOntoBattlefield}, ctx.Hand(ctx.You(), creature()))
	if !ok {
		return
	}
	for _, put := range ctx.PutOntoBattlefield(model.Entering{}, card) {
		if put.To != model.ZoneBattlefield {
			continue // a replacement put it elsewhere (614.1a)
		}
		ctx.Create(model.UntilEndOfGame, model.Continuous{
			Objects: model.TheseObjects{put.Became},
			Mods:    []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordHaste)}},
		})
		ctx.CreateDelayedTrigger(model.Whenever(model.BeginningOf(model.APlayer(), model.StepEnd), putUnderTheLibraryToDraw(put.Became)))
	}
}

// putUnderTheLibraryToDraw is "put it on the bottom of your library. When you do, draw a card." (603.12).
func putUnderTheLibraryToDraw(permanent model.ObjectID) model.Effect {
	draw := model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) })
	return model.Reflexive(func(trigger func(model.Ctx)) model.Effect {
		return model.Do(func(ctx model.Ctx) {
			for _, put := range ctx.PutIntoLibrary(model.LibraryPlacement{At: model.LibraryPositionBottom}, permanent) {
				if put.To == model.ZoneLibrary {
					trigger(ctx)
				}
			}
		})
	}, "when you do", draw)
}
