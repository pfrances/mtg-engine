package cards

import (
	"slices"

	"mtg-engine/model"
)

func breenaTheDemagogue() *model.OracleCard {
	return model.Permanent(face("Breena, the Demagogue", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordFlying),
		Abilities: []model.Ability{
			model.WheneverThat(
				model.PlayerAttacks(model.APlayer(), model.AnOpponent()).If(func(v model.View, attacks model.List[model.AttackerDeclared]) bool {
					a, _ := attacks.First()
					opponent, _ := a.Attacked.Player()
					return slices.ContainsFunc(v.Opponents(), func(another model.PlayerID) bool { return v.Life(opponent) > v.Life(another) })
				}),
				model.DoThat(func(ctx model.Ctx, attacks model.List[model.AttackerDeclared]) {
					a, _ := attacks.First()
					ctx.Draw(1, a.Player)
					if creature, ok := ctx.Choose(ctx.You(), model.Purpose{Action: model.ActionPutCounters, Counter: model.CounterKindPlusOnePlusOne}, ctx.Permanents(creatureYouControl())); ok {
						ctx.PutCounters(model.CounterKindPlusOnePlusOne, 2, creature)
					}
				})).Paragraph(2),
		},
	}))
}
