package cards

import "mtg-engine/model"

func franklinRichardsAscendant() *model.OracleCard {
	return creatureCard(face("Franklin Richards, Ascendant", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.BeginningOf(model.You(), model.StepBeginningOfCombat).If(youveCastANoncreatureSpell[model.StepBegan]), model.Do(func(ctx model.Ctx) {
				discover(ctx, 6)
			})).Paragraph(1),
		},
	}))
}
