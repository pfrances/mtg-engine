package cards

import "mtg-engine/model"

// Prototype {1}{B}{B} — 3/3.
// Menace, lifelink.
// Ward—Pay life equal to this creature's power.
func phyrexianFleshgorger() *model.OracleCard {
	return prototypeOf(model.Permanent(face("Phyrexian Fleshgorger", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordMenace, model.KeywordLifelink),
		Abilities: []model.Ability{
			model.WardPayLife(func(v model.View) int { return v.Object(v.Source()).Power }).Paragraph(3),
		},
	})))
}
