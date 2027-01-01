package cards

import "mtg-engine/model"

func restlessSpire() *model.OracleCard {
	firstStrikeInYourTurn := model.Static{Condition: duringYourTurn, Effect: model.Continuous{
		Objects: model.Matching{Filter: this()},
		Mods:    []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordFirstStrike)}},
	}}
	return restlessLand("Restless Spire", blue, red, model.ManaCost{Symbols: model.Mana{blue: 1, red: 1}}, "Elemental", model.PT{Power: 2, Toughness: 1},
		model.GrantAbility{Ability: firstStrikeInYourTurn}, model.Do(func(ctx model.Ctx) { ctx.Scry(ctx.You(), 1) }))
}
