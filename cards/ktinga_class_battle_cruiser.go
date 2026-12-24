package cards

import "mtg-engine/model"

func ktingaClassBattleCruiser() *model.OracleCard {
	takeOff := model.On(model.OneOrTwo(model.TargetPermanent(klingonOrWarrior(youControl(model.ObjectFilter{})))), func(ctx model.Ctx, targets []model.ObjectID) {
		ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordFlying)}}})
	})
	return model.Permanent(face("K't'inga-Class Battle Cruiser", model.CopiableValues{
		Abilities: append([]model.Ability{
			model.Whenever(model.Enters(model.This()), takeOff).Paragraph(1),
			model.Whenever(model.Attacks(model.This()), takeOff).Paragraph(1),
			model.Station(),
		}, model.Stations(model.StationSymbol{N: 4, Keywords: keywords(model.KeywordFlying), PT: ptBox("K't'inga-Class Battle Cruiser")})...),
	}))
}
