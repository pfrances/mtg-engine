package cards

import "mtg-engine/model"

func ussDefiantMirrorMigrant() *model.OracleCard {
	return model.Permanent(face("U.S.S. Defiant, Mirror Migrant", model.CopiableValues{
		Keywords: keywords(model.KeywordFlash),
		Abilities: append([]model.Ability{
			model.Whenever(model.Enters(model.This()), model.On(model.UpTo(1, model.TargetPermanent(creatureYouControl())), func(ctx model.Ctx, creatures []model.ObjectID) {
				ctx.PhaseOut(append([]model.ObjectID{ctx.Source()}, creatures...)...)
			})).Paragraph(2),
			model.Station(),
		}, model.Stations(model.StationSymbol{N: 8, Keywords: keywords(model.KeywordFlying), PT: ptBox("U.S.S. Defiant, Mirror Migrant")})...),
	}))
}
