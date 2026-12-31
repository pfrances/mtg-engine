package cards

import "mtg-engine/model"

func carnelianOrbOfDragonkind() *model.OracleCard {
	red := model.AddsMana(one(model.ColorRed))
	red.Terms.Grant = &model.ManaGrant{On: dragonCreatureSpells, Until: model.UntilEndOfTurn, Mods: []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordHaste)}}}
	return manaRock("Carnelian Orb of Dragonkind", red)
}
