package cards

import "mtg-engine/model"

func assimilationAssessor() *model.OracleCard {
	return creatureCard(face("Assimilation Assessor", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.On(model.TargetOpponent(), func(ctx model.Ctx, opponents []model.PlayerID) {
				ctx.Link(model.Became(ctx.Exile(ctx.Graveyard(opponents[0], model.ObjectFilter{})...))...)
			})).Paragraph(1),
			model.Whenever(model.Attacks(model.This()), model.Do(func(ctx model.Ctx) {
				if id, ok := ctx.Choose(ctx.You(), model.Purpose{Action: model.ActionPutOntoBattlefield}, linked(ctx, isCreatureCard)); ok {
					assimilate(ctx, id)
				}
			})).Paragraph(2),
		},
	}))
}
