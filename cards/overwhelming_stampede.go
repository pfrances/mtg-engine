package cards

import "mtg-engine/model"

func overwhelmingStampede() *model.OracleCard {
	return model.Sorcery(face("Overwhelming Stampede", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				x := greatestPower(ctx) // once, as it resolves (608.2h), and for the creatures you control then (611.2c)
				ctx.Create(model.UntilEndOfTurn, model.Continuous{
					Objects: model.TheseObjects(ctx.Permanents(creatureYouControl())),
					Mods: []model.Mod{
						model.AddKeywords{Keywords: keywords(model.KeywordTrample)},
						model.ModifyPT{PT: model.Fixed(model.PT{Power: x, Toughness: x})},
					},
				})
			})},
		},
	}))
}
