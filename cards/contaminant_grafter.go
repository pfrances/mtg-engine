package cards

import (
	"slices"

	"mtg-engine/engine"
	"mtg-engine/model"
	"mtg-engine/trigger"
)

// Trample, toxic 1.
// Whenever one or more creatures you control deal combat damage to one or more players, proliferate.
// Corrupted — At the beginning of your end step, if an opponent has three or more poison counters, draw a card, then you may put a land card from your hand onto the battlefield.
func contaminantGrafter() *engine.OracleCard {
	return engine.Permanent(engine.CopiableValues{
		Name: "Contaminant Grafter", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1}, Generic: 4},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(phyrexian, druid),
		Keywords: model.NewKeywordSet(model.KeywordTrample), Toxic: 1, Power: 5, Toughness: 5,
		Triggered: []engine.TriggeredAbility{
			engine.Whenever(
				engine.OncePer(func(v engine.View, e model.DamageDealt) (struct{}, bool) {
					_, toPlayer := e.To.Player()
					return struct{}{}, e.Combat && toPlayer && creatureYouControl().Matches(v, v.Object(e.Source))
				}).Described("whenever one or more creatures you control deal combat damage to one or more players"),
				engine.Ctx.Proliferate,
			),
			engine.Whenever(
				trigger.BeginningOfYour(model.StepEnd).If(func(v engine.View, _ model.StepBegan) bool {
					return slices.ContainsFunc(v.Opponents(), func(p model.PlayerID) bool { return v.PoisonCounters(p) >= 3 })
				}),
				func(ctx engine.Ctx) {
					ctx.Draw(1, ctx.You())
					if land, ok := ctx.MayChoose(ctx.You(), ctx.Hand(ctx.You(), land())); ok {
						ctx.PutOntoBattlefield(land)
					}
				},
			),
		},
	})
}
