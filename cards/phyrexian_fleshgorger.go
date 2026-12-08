package cards

import "mtg-engine/model"

// Prototype {1}{B}{B} — 3/3.
// Menace, lifelink.
// Ward—Pay life equal to this creature's power.
func phyrexianFleshgorger() *model.OracleCard {
	return model.Prototype(model.Permanent(model.CopiableValues{
		Name: "Phyrexian Fleshgorger", ManaCost: model.ManaCost{Generic: 7},
		Oracle: "Prototype {1}{B}{B} — 3/3 (You may cast this spell with different mana cost, color, and size. It keeps its abilities and types.)\n" +
			"Menace, lifelink\nWard—Pay life equal to this creature's power.",
		Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature), Subtypes: model.ListOf(phyrexian, "Wurm"),
		Keywords: model.NewKeywordSet(model.KeywordMenace, model.KeywordLifelink), Power: 7, Toughness: 5,
		Abilities: []model.Ability{
			model.WardPayLife(func(v model.View) int { return v.Object(v.Source()).Power }).Paragraph(3),
		},
	}), model.ManaCost{Symbols: model.Mana{model.ColorBlack: 2}, Generic: 1}, 3, 3)
}
