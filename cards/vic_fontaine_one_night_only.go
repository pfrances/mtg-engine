package cards

import "mtg-engine/model"

func vicFontaineOneNightOnly() *model.OracleCard {
	return creatureCard(face("Vic Fontaine, One Night Only", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.DrawsNthCard(model.You(), 2), model.On(model.OneOrTwo(model.TargetPermanent(creature())), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{
					Objects: model.TheseObjects(targets),
					Mods: []model.Mod{
						model.ModifyPT{PT: model.Fixed(model.PT{Power: 2})},
						model.AddKeywords{Keywords: keywords(model.KeywordLifelink)},
					},
				})
			})).Paragraph(1),
		},
	}))
}
