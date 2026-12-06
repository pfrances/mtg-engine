package cards

import "mtg-engine/model"

// Prototype {1}{B}{B} — 3/3.
// Menace, lifelink.
// Ward—Pay life equal to this creature's power.
// TODO: the engine has no ward yet.
func phyrexianFleshgorger() *model.OracleCard {
	return model.Prototype(model.Permanent(model.CopiableValues{
		Name: "Phyrexian Fleshgorger", ManaCost: model.ManaCost{Generic: 7},
		Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature), Subtypes: model.ListOf(phyrexian, "Wurm"),
		Keywords: model.NewKeywordSet(model.KeywordMenace, model.KeywordLifelink), Power: 7, Toughness: 5,
	}), model.ManaCost{Symbols: model.Mana{model.ColorBlack: 2}, Generic: 1}, 3, 3)
}
