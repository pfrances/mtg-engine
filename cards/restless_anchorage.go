package cards

import "mtg-engine/model"

func restlessAnchorage() *model.OracleCard {
	return restlessLand("Restless Anchorage", white, blue, model.ManaCost{Generic: 1, Symbols: model.Mana{white: 1, blue: 1}}, "Bird", model.PT{Power: 2, Toughness: 3},
		model.AddKeywords{Keywords: keywords(model.KeywordFlying)}, model.Do(func(ctx model.Ctx) { ctx.CreateTokens(model.MapToken(), 1) }))
}
