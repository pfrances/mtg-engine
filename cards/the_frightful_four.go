package cards

import "mtg-engine/model"

func theFrightfulFour() *model.OracleCard {
	return creatureCard(face("The Frightful Four", model.CopiableValues{
		Keywords: keywords(model.KeywordMenace),
		Abilities: []model.Ability{
			model.WheneverThat(model.CastNth(model.AnOpponent(), 1, noncreature()), model.DoThat(func(ctx model.Ctx, casts model.List[model.SpellCast]) {
				for cast := range casts.All {
					spell := ctx.Object(cast.Spell)
					ctx.LoseLife(spell.ManaValue(), spell.Controller)
				}
			})).Paragraph(2),
		},
	}))
}
