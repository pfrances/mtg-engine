package cards

import "mtg-engine/model"

func duelistsHeritage() *model.OracleCard {
	doubleStrikes := model.On(model.TargetPermanent(attackingCreature()), func(ctx model.Ctx, targets []model.ObjectID) {
		if ctx.May(ctx.You(), model.Purpose{}) {
			ctx.Create(model.UntilEndOfTurn, model.Continuous{
				Objects: model.TheseObjects(targets),
				Mods:    []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordDoubleStrike)}},
			})
		}
	})
	return model.Permanent(face("Duelist's Heritage", model.CopiableValues{
		Abilities: []model.Ability{model.Whenever(model.PlayerAttacks(model.APlayer()), doubleStrikes).Paragraph(1)},
	}))
}
