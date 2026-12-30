package cards

import "mtg-engine/model"

func avacynAngelOfHorror() *model.OracleCard {
	return creatureCard(face("Avacyn, Angel of Horror", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying, model.KeywordDeathtouch),
		Abilities: []model.Ability{
			model.WheneverThat(model.Dies(model.A(thisOr(nontoken(creatureYouControl())))), returnAtTheNextEndStep).Paragraph(2),
		},
	}))
}

// returnAtTheNextEndStep is "return that card to the battlefield under your control at the beginning of the next end step" (603.7).
// The card is the one the creature became as it died: one that has moved since is a new object, which stays where it is (400.7).
func returnAtTheNextEndStep(died model.List[model.LeftZone]) model.Effect {
	return model.Do(func(ctx model.Ctx) {
		left, ok := died.First()
		if !ok {
			return
		}
		ctx.CreateDelayedTrigger(model.Whenever(model.BeginningOf(model.APlayer(), model.StepEnd), model.Do(func(ctx model.Ctx) {
			ctx.PutOntoBattlefield(model.Entering{Under: model.ControlOf(ctx.You())}, left.Became)
		})))
	})
}
