package cards

import "mtg-engine/model"

func intoTheTimeVortex() *model.OracleCard {
	return model.Sorcery(face("Into the Time Vortex", model.CopiableValues{
		Keywords: keywords(model.KeywordRebound),
		Abilities: []model.Ability{
			// The text has no instruction of its own: the spell resolves and does nothing.
			model.SpellAbility{Effect: model.Do(func(model.Ctx) {})},
			cascade().Paragraph(1),
		},
	}))
}
