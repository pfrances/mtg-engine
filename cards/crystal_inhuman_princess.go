package cards

import "mtg-engine/model"

func crystalInhumanPrincess() *model.OracleCard {
	return creatureCard(face("Crystal, Inhuman Princess", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.WheneverThat(model.Cast(model.You(), model.A(noncreature())), model.DoThat(func(ctx model.Ctx, cast model.List[model.SpellCast]) {
				c, _ := cast.First()
				ctx.Damage(ctx.Source(), ctx.Object(c.Spell).Colors.Count(), model.RecipientPlayers(ctx.Opponents()...)...)
			})).Paragraph(2),
			model.AddsMana(one(red)),
			model.AddsMana(one(green)),
			model.AddsMana(one(white)),
			model.AddsMana(one(blue)),
		},
	}))
}
