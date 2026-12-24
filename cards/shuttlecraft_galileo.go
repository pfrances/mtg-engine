package cards

import "mtg-engine/model"

func shuttlecraftGalileo() *model.OracleCard {
	return model.Permanent(face("Shuttlecraft Galileo", model.CopiableValues{
		Abilities: append([]model.Ability{
			model.Whenever(model.Enters(model.A(youControl(land()))), model.Do(func(ctx model.Ctx) { ctx.CreateTokens(officerToken(), 1) })).Paragraph(1),
			model.Station(),
		}, model.Stations(model.StationSymbol{N: 6, Keywords: keywords(model.KeywordFlying), PT: ptBox("Shuttlecraft Galileo"), Abilities: []model.Ability{
			model.Whenever(model.Attacks(model.This()), model.On(model.UpTo(7, model.TargetPermanent(attackingCreature())), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordFlying)}}})
			})).Paragraph(3),
		}})...),
	}))
}
