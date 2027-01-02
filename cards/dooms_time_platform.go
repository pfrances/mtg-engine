package cards

import "mtg-engine/model"

func doomsTimePlatform() *model.OracleCard {
	return model.Permanent(face("Doom's Time Platform", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.PlayerAttacks(model.You()), model.On(model.TargetCardIn(model.ZoneGraveyard, youOwn(nonland())), func(ctx model.Ctx, targets []model.ObjectID) {
				putTimeCountersAndGainSuspend(ctx, model.Became(ctx.Exile(targets...))...)
			})).Paragraph(1),
		},
	}))
}
