package cards

import "mtg-engine/model"

func ussDefiantToughLittleShip() *model.OracleCard {
	return model.Permanent(face("U.S.S. Defiant, Tough Little Ship", model.CopiableValues{
		Abilities: append([]model.Ability{
			model.Whenever(model.Enters(model.This()), model.On(model.UpTo(1, model.TargetPermanent(artifactOrEnchantment())), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Destroy(targets...)
			})).Paragraph(1),
			model.Station(),
		}, model.Stations(model.StationSymbol{N: 5, Keywords: keywords(model.KeywordFlying, model.KeywordHexproof), PT: ptBox("U.S.S. Defiant, Tough Little Ship")})...),
	}))
}
