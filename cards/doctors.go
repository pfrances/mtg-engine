package cards

import "mtg-engine/model"

// The first ability is not implemented: Planechase is out of scope.
func susanForeman() *model.OracleCard {
	return model.Permanent(face("Susan Foreman", model.CopiableValues{
		Partners: []model.PartnerAbility{model.DoctorsCompanion()},
		Abilities: []model.Ability{
			model.AddsMana(one(green)),
		},
	}))
}

func theNinthDoctor() *model.OracleCard {
	return creatureCard(face("The Ninth Doctor", model.CopiableValues{
		Keywords: keywords(model.KeywordHaste),
		Abilities: []model.Ability{
			// Into the TARDIS
			model.Whenever(model.During(model.You(), model.StepUntap, model.BecomesUntapped(model.This())), model.Do(func(ctx model.Ctx) {
				ctx.AddStep(ctx.You(), model.StepUpkeep)
			})).Paragraph(2),
		},
	}))
}
