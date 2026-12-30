package cards

import "mtg-engine/model"

func elspethSunsChampion() *model.OracleCard {
	return model.Permanent(face("Elspeth, Sun's Champion", model.CopiableValues{
		Abilities: []model.Ability{
			model.LoyaltyAbility(1, model.Do(func(ctx model.Ctx) { ctx.CreateTokens(soldierToken(), 3) })),
			model.LoyaltyAbility(-3, destroyAll(withPowerAtLeast(creature(), 4))),
			model.LoyaltyAbility(-7, model.Do(func(ctx model.Ctx) { ctx.GetEmblem(ctx.You(), elspethSunsChampionEmblem()) })),
		},
	}))
}

func elspethSunsChampionEmblem() model.Emblem {
	const text = "Creatures you control get +2/+2 and have flying."
	return model.NewEmblem(text, model.Static{Effect: model.Continuous{
		Objects: model.Matching{Filter: creatureYouControl()},
		Mods: []model.Mod{
			model.ModifyPT{PT: model.Fixed(model.PT{Power: 2, Toughness: 2})},
			model.AddKeywords{Keywords: keywords(model.KeywordFlying)},
		},
	}})
}
