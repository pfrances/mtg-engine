package cards

import "mtg-engine/model"

func nykthosParagon() *model.OracleCard {
	return creatureCard(face("Nykthos Paragon", model.CopiableValues{
		Abilities: []model.Ability{
			model.WheneverThat(model.GainsLife(model.You()), func(gained model.GainedLife) model.Effect {
				return model.Do(func(ctx model.Ctx) {
					ctx.PutCounters(model.CounterKindPlusOnePlusOne, gained.Amount, ctx.Permanents(creatureYouControl())...)
				}).MayOnceEachTurn(model.Purpose{Action: model.ActionPutCounters}, controlsACreature)
			}).Paragraph(1),
		},
	}))
}

func controlsACreature(v model.View) bool { return len(v.Permanents(creatureYouControl())) > 0 }
