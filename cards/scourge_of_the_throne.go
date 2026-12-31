package cards

import "mtg-engine/model"

func scourgeOfTheThrone() *model.OracleCard {
	attackingTheMostLife := func(v model.View, _ model.List[model.AttackerDeclared]) bool {
		p, ok := v.PlayerAttackedBy(v.Source())
		return ok && model.HasMostLife(v, p)
	}
	return creatureCard(face("Scourge of the Throne", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Dethrone().Paragraph(2),
			model.Whenever(model.AttacksForTheFirstTime(model.This()).If(attackingTheMostLife), model.Do(func(ctx model.Ctx) {
				ctx.Untap(ctx.Permanents(attackingCreature())...)
				ctx.AddPhases(model.PhaseCombat)
			})).Paragraph(3),
		},
	}))
}
