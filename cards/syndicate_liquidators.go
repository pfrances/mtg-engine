package cards

import "mtg-engine/model"

func syndicateLiquidators() *model.OracleCard {
	return creatureCard(face("Syndicate Liquidators", model.CopiableValues{
		Keywords:  keywords(model.KeywordTrample),
		Abilities: []model.Ability{landfallTwoCounters().Paragraph(2)},
	}))
}

// landfallTwoCounters is "Landfall — Whenever a land you control enters, put two +1/+1 counters on target creature you control.".
func landfallTwoCounters() model.TriggeredAbility {
	return model.Whenever(model.Enters(model.A(youControl(land()))), model.On(model.TargetPermanent(creatureYouControl()), func(ctx model.Ctx, targets []model.ObjectID) {
		for _, target := range targets {
			ctx.PutCounters(model.CounterKindPlusOnePlusOne, 2, target)
		}
	}))
}
