package cards

import (
	"slices"

	"mtg-engine/model"
)

func thickestInTheThicket() *model.OracleCard {
	greatest := model.BeginningOf(model.You(), model.StepEnd).If(func(v model.View, _ model.StepBegan) bool {
		all := v.Permanents(creature())
		return slices.ContainsFunc(v.Permanents(creatureYouControl()), func(yours model.ObjectID) bool {
			power := v.Object(yours).Power // a comparison uses a negative power as it is (107.1b)
			return !slices.ContainsFunc(all, func(id model.ObjectID) bool { return v.Object(id).Power > power })
		})
	})
	return model.Permanent(face("Thickest in the Thicket", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
				for _, t := range targets {
					ctx.PutCounters(model.CounterKindPlusOnePlusOne, max(0, ctx.Object(t).Power), t)
				}
			})).Paragraph(1),
			model.Whenever(greatest, model.Do(func(ctx model.Ctx) { ctx.Draw(2, ctx.You()) })).Paragraph(2),
		},
	}))
}
