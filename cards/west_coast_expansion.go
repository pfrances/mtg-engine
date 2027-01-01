package cards

import "mtg-engine/model"

func westCoastExpansion() *model.OracleCard {
	heroSpell := func(_ model.View, c model.Casting) bool { return c.Spell.Subtypes.Has(subtypeHero) }
	return model.Sorcery(face("West Coast Expansion", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Draw(ctx.X(), ctx.You())
				if ctx.X() >= 5 {
					ctx.MayCastOneWithoutPaying(ctx.Hand(ctx.You(), model.ObjectFilter{}), heroSpell, model.AtLeast(0))
				}
			})},
		},
	}))
}
