package cards

import "mtg-engine/model"

func hellkiteCharger() *model.OracleCard {
	return creatureCard(face("Hellkite Charger", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying, model.KeywordHaste),
		Abilities: []model.Ability{
			model.Whenever(model.Attacks(model.This()), model.Do(func(ctx model.Ctx) {
				if ctx.MayPayMana(ctx.You(), cost(5, red, red)) {
					ctx.Untap(ctx.Permanents(attackingCreature())...)
					ctx.AddPhases(model.PhaseCombat)
				}
			})).Paragraph(2),
		},
	}))
}
