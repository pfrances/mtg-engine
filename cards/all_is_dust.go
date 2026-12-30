package cards

import "mtg-engine/model"

func allIsDust() *model.OracleCard {
	colored := where(model.ObjectFilter{}, func(_ model.View, o model.Object) bool { return o.Colors() != 0 })
	return model.Sorcery(face("All Is Dust", model.CopiableValues{
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
			// Each player sacrifices all of theirs: as many as there are in all is at least that many.
			ctx.SacrificeChosen(len(ctx.Permanents(colored)), colored, ctx.Players()...)
		})}},
	}))
}
