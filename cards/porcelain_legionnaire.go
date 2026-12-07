package cards

import "mtg-engine/model"

// ({W/P} can be paid with either {W} or 2 life.)
// First strike.
func porcelainLegionnaire() *model.OracleCard {
	return creatureCard(model.CopiableValues{
		Name: "Porcelain Legionnaire", ManaCost: model.ManaCost{Phyrexian: model.Mana{model.ColorWhite: 1}, Generic: 2},
		Oracle: "({W/P} can be paid with either {W} or 2 life.)\nFirst strike",
		Types:  model.NewTypeSet(model.CardTypeArtifact), Subtypes: model.ListOf(phyrexian, "Soldier"),
		Keywords: keywords(model.KeywordFirstStrike), Power: 3, Toughness: 1,
	})
}
