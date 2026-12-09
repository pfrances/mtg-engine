package cards

import (
	"slices"

	"mtg-engine/model"
)

// Trample, toxic 1.
// Whenever one or more creatures you control deal combat damage to one or more players, proliferate.
// Corrupted — At the beginning of your end step, if an opponent has three or more poison counters, draw a card, then you may put a land card from your hand onto the battlefield.
func contaminantGrafter() *model.OracleCard {
	return model.Permanent(face("Contaminant Grafter", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordTrample),
		Abilities: []model.Ability{
			model.Toxic(1),
			model.Whenever(model.DealCombatDamage(model.OneOrMore(creature()).ControlledBy(model.You()), model.OneOrMorePlayers()), model.Do(model.Ctx.Proliferate)).Paragraph(2),
			model.Whenever(
				model.BeginningOf(model.You(), model.StepEnd).If(func(v model.View, _ model.StepBegan) bool {
					return slices.ContainsFunc(v.Opponents(), func(p model.PlayerID) bool { return v.PoisonCounters(p) >= 3 })
				}),
				model.Do(func(ctx model.Ctx) {
					ctx.Draw(1, ctx.You())
					if land, ok := ctx.MayChoose(ctx.You(), model.Purpose{Action: model.ActionPutOntoBattlefield}, ctx.Hand(ctx.You(), land())); ok {
						ctx.PutOntoBattlefield(land)
					}
				})).Paragraph(3),
		},
	}))
}
