package cards

import "mtg-engine/model"

func rhonassMonument() *model.OracleCard {
	return model.Permanent(face("Rhonas's Monument", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CostLess(1, model.CostFilterOf(creatureSpellYouCast(green)))}}}},
			model.Whenever(model.Cast(model.You(), model.A(creature())), model.On(model.TargetPermanent(creatureYouControl()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{
					model.ModifyPT{PT: model.Fixed(model.PT{Power: 2, Toughness: 2})},
					model.AddKeywords{Keywords: keywords(model.KeywordTrample)},
				}})
			})).Paragraph(2),
		},
	}))
}
