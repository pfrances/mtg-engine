package cards

import "mtg-engine/model"

func fellGravship() *model.OracleCard {
	return model.Permanent(face("Fell Gravship", model.CopiableValues{
		Abilities: append([]model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) {
				ctx.Mill(3, ctx.You())
				if card, ok := ctx.Choose(ctx.You(), model.Purpose{Action: model.ActionReturnToHand}, ctx.Graveyard(ctx.You(), creatureOrSpacecraft())); ok {
					ctx.ReturnToHand(card)
				}
			})).Paragraph(1),
			model.Station(),
		}, model.Stations(
			model.StationSymbol{N: 8, Keywords: model.NewKeywordSet(model.KeywordFlying, model.KeywordLifelink), PT: ptBox("Fell Gravship")},
		)...),
	}))
}
