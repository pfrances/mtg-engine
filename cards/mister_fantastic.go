package cards

import "mtg-engine/model"

func misterFantastic() *model.OracleCard {
	return creatureCard(face("Mister Fantastic", model.CopiableValues{
		Keywords: keywords(model.KeywordReach, model.KeywordVigilance),
		Abilities: []model.Ability{
			model.Whenever(model.BeginningOf(model.You(), model.StepBeginningOfCombat).If(youveCastANoncreatureSpell[model.StepBegan]), model.Do(drawACard)).Paragraph(2),
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(0, red, green, white, blue), Tap: true},
				Effect: model.On(model.TargetTriggeredAbility(youControl(model.ObjectFilter{})), func(ctx model.Ctx, targets []model.ObjectID) {
					for _, id := range targets {
						ctx.CopyAbilityWithNewTargets(id) // twice
						ctx.CopyAbilityWithNewTargets(id)
					}
				}),
			},
		},
	}))
}
