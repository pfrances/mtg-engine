package cards

import "mtg-engine/model"

func royalTalonFighterJet() *model.OracleCard {
	soldiers := model.Do(func(ctx model.Ctx) {
		ctx.CreateTokens(soldierToken(), countersOnSource(model.CounterKindPlusOnePlusOne)(ctx))
	})
	return model.Permanent(face("Royal Talon Fighter Jet", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.EntersWithXCounters("This Vehicle enters with X +1/+1 counters on it.", model.CounterKindPlusOnePlusOne),
			model.Whenever(model.Enters(model.This()), soldiers).Paragraph(3),
			model.Whenever(model.Attacks(model.This()), soldiers).Paragraph(3),
			model.Crew(2),
		},
	}))
}
